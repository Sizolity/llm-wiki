#!/usr/bin/env python3
"""把 EPUB 提取为符合本工作区格式的 Markdown 提取稿（只读输入文件）。

EPUB 本质是 ZIP 包：OPF 描述元数据与阅读顺序，NCX 给出目录，正文为 XHTML。
本脚本按 NCX 目录把正文拆成多个 md，保留章节来源注释与 `<!-- section N -->` 标记，
并把正文引用的图片集中复制到 <out>/images/，改写为 ../images/<file> 相对路径。

用法（在仓库根目录，使用 scripts/pdf/.venv_doc 的 Python，因其带 bs4/lxml）：
    scripts/pdf/.venv_doc/Scripts/python.exe scripts/epub_extract.py \
        <input.epub> --out sources/<book-slug> [--split <spec.json>]

--split 可选：JSON 文件，指定输出文件与 NCX 章节序号范围，格式：
    [{"path": "chapters/00-front-matter.md", "start": 1, "end": 2, "desc": "前置内容"}]
序号为 NCX navPoint 的 1-based 顺序；省略时每个 navPoint 单独输出一个文件。
"""
from __future__ import annotations

import argparse
import html
import json
import posixpath
import re
import warnings
import zipfile
from pathlib import Path

from bs4 import BeautifulSoup, XMLParsedAsHTMLWarning, NavigableString, Tag

warnings.filterwarnings("ignore", category=XMLParsedAsHTMLWarning)

NS = {"opf": "http://www.idpf.org/2007/opf", "dc": "http://purl.org/dc/elements/1.1/"}


def clean_text(text: str) -> str:
    text = text.replace("\u00a0", " ").replace("\u3000", " ")
    text = re.sub(r"[ \t]+", " ", text)
    return text.strip()


def inline_text(node: Tag | NavigableString) -> str:
    """把 XHTML 行内节点转为 Markdown 行内文本。"""
    if isinstance(node, NavigableString):
        return clean_text(str(node))
    name = node.name.lower()
    if name in ("sup", "sub"):
        inner = "".join(inline_text(c) for c in node.children)
        return clean_text(inner)
    if name in ("b", "strong"):
        # Calibre 常把西文/标题拆成逐字符 <b>，合并同风格连续节点以免产生破碎的强调标记
        if not node.find(["i", "em", "a", "img", "sup", "sub"]):
            inner = clean_text(node.get_text(""))
            return f"**{inner}**" if inner else ""
        inner = "".join(inline_text(c) for c in node.children).strip()
        return f"**{inner}**" if inner else ""
    if name in ("i", "em"):
        if not node.find(["b", "strong", "a", "img", "sup", "sub"]):
            inner = clean_text(node.get_text(""))
            return f"*{inner}*" if inner else ""
        inner = "".join(inline_text(c) for c in node.children).strip()
        return f"*{inner}*" if inner else ""
    if name == "br":
        return "  \n"
    if name == "a":
        return "".join(inline_text(c) for c in node.children)
    if name == "img":
        classes = node.get("class") or []
        if "epub-footnote" in classes:
            return ""  # 脚注记号已由 [^n] 替代
        src = node.get("src", "")
        if not src:
            return ""
        resolved = posixpath.normpath(posixpath.join(CURRENT_BASE_DIR, src))
        all_images.append(resolved)
        return f"![{node.get('alt', '').strip()}]({resolved})"
    return "".join(inline_text(c) for c in node.children)


def merge_style_runs(soup: BeautifulSoup):
    """合并 Calibre 逐字符拆分的相邻 <b>/<i> 兄弟节点。"""
    for parent in list(soup.find_all(True)):
        run: list[Tag] = []

        def flush():
            if len(run) > 1:
                first = run[0]
                first.string = "".join(c.get_text("") for c in run)
                for c in run[1:]:
                    c.decompose()
            run.clear()

        for child in list(parent.children):
            if (
                isinstance(child, Tag)
                and child.name in ("b", "strong", "i", "em")
                and not child.find(["b", "strong", "i", "em", "a", "img", "sup", "sub"])
            ):
                if run and run[0].name != child.name:
                    flush()
                run.append(child)
            elif isinstance(child, NavigableString) and not clean_text(str(child)):
                continue
            else:
                flush()
        flush()


def collect_blocks(soup: BeautifulSoup, images: list[str], base_dir: str):
    """遍历 body，按顺序产出 Markdown 块列表。"""
    global CURRENT_BASE_DIR, all_images
    CURRENT_BASE_DIR = base_dir
    body = soup.body
    if body is None:
        return []
    blocks: list[str] = []
    for el in body.find_all(["h1", "h2", "h3", "p", "img", "aside"], recursive=True):
        # 跳过被父级 aside 包含的 img 等
        if el.name == "img" and el.find_parent("aside"):
            continue
        if el.name == "img" and el.find_parent(["h1", "h2", "h3", "p", "sup"]):
            continue
        name = el.name.lower()
        if name in ("h1", "h2", "h3"):
            title = clean_text(el.get_text("", strip=True))
            if title:
                blocks.append(f"{'#' * int(name[1])} {title}")
        elif name == "p":
            # 处理脚注引用：sup > a[href^="#footnote-"] 内的图是脚注记号，替换为 [^n]
            for sup in el.find_all("sup"):
                a = sup.find("a", href=re.compile(r"^#footnote-"))
                if a is None:
                    continue
                fid = a["href"].lstrip("#")
                note = footnotes_by_id.get(fid)
                if note is None:
                    continue
                num = footnote_nums.setdefault(fid, len(footnote_nums) + 1)
                sup.replace_with(f"[^{num}]")
            text = "".join(inline_text(c) for c in el.children)
            text = re.sub(r"[ \t]+", " ", text).strip()
            if text:
                blocks.append(text)
        elif name == "img":
            classes = el.get("class") or []
            if "epub-footnote" in classes:
                continue
            src = el.get("src", "")
            if src:
                resolved = posixpath.normpath(posixpath.join(base_dir, src))
                images.append(resolved)
                alt = el.get("alt", "").strip()
                blocks.append(f"![{alt}]({resolved})")
        elif name == "aside":
            pass  # 脚注定义已由 footnotes_by_id 预先收集
    return blocks


def build_footnote_map(footnotes: list[tuple[str, str]]):
    """按正文首次引用顺序给脚注编号，并返回定义列表。"""
    return {fid: text for fid, text in footnotes}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("input", type=Path, help="输入 EPUB 文件")
    ap.add_argument("--out", type=Path, required=True, help="输出目录（sources/<book-slug>）")
    ap.add_argument("--split", type=Path, help="章节合并规则 JSON（可选）")
    args = ap.parse_args()

    global footnotes_by_id, footnote_nums
    footnotes_by_id = {}
    footnote_nums = {}

    z = zipfile.ZipFile(args.input)
    container = z.read("META-INF/container.xml")
    opf_path = re.search(rb'full-path="([^"]+)"', container).group(1).decode("utf-8")
    opf_dir = posixpath.dirname(opf_path)
    opf = BeautifulSoup(z.read(opf_path), "xml")

    def meta(tag):
        el = opf.find("dc:" + tag)
        return clean_text(el.get_text()) if el else ""

    manifest = {}
    for item in opf.find_all("item"):
        manifest[item.get("id")] = item.get("href")

    ncx_id = opf.find("spine").get("toc")
    ncx_path = posixpath.normpath(posixpath.join(opf_dir, manifest[ncx_id]))
    ncx = BeautifulSoup(z.read(ncx_path), "xml")
    navpoints = ncx.find_all("navPoint")
    spine_ids = [ref.get("idref") for ref in opf.find("spine").find_all("itemref")]
    id_to_href = {i: manifest[i] for i in spine_ids if i in manifest}

    # NCX 的 content src 指向 XHTML 文件，建立章节标题 -> 文件顺序映射
    chapters = []
    for idx, np in enumerate(navpoints, 1):
        label = clean_text(np.find("navLabel").get_text())
        src = np.find("content").get("src")
        # src 相对 ncx_path 所在目录
        href = posixpath.normpath(posixpath.join(posixpath.dirname(ncx_path), src.split("#")[0]))
        chapters.append({"num": idx, "title": label, "href": href})

    # 确定每个 NCX 章节对应的 spine 内容区间（到下一个章节之前）
    href_to_spine = {v: k for k, v in id_to_href.items()}
    spine_order = [i for i in spine_ids if i in id_to_href]
    chapter_start = {}
    for ch in chapters:
        if ch["href"] in href_to_spine:
            chapter_start[spine_order.index(href_to_spine[ch["href"]])] = ch["num"]
    starts = sorted(chapter_start)
    chapter_spines = {}
    for k, pos in enumerate(starts):
        end = starts[k + 1] if k + 1 < len(starts) else len(spine_order)
        chapter_spines[chapter_start[pos]] = spine_order[pos:end]
    # 封面等位于首个 NCX 章节之前的 spine 项，并入第 1 章
    first_start = starts[0] if starts else len(spine_order)
    if first_start > 0:
        chapter_spines[chapters[0]["num"]] = spine_order[:first_start] + chapter_spines.get(chapters[0]["num"], [])

    # 预先解析所有章节的脚注，建立 id -> 文本 映射
    for ch in chapters:
        for sid in chapter_spines.get(ch["num"], []):
            href = id_to_href[sid]
            path = posixpath.normpath(posixpath.join(opf_dir, href))
            soup = BeautifulSoup(z.read(path), "lxml")
            for aside in soup.find_all("aside"):
                fid = aside.get("id")
                if fid:
                    footnotes_by_id[fid] = clean_text(aside.get_text(" ", strip=True))

    global all_images
    all_images = []
    chapter_mds: dict[int, str] = {}
    for ch in chapters:
        footnote_nums = {}
        parts: list[str] = [f"<!-- section {ch['num']} · {ch['title']} -->"]
        for sid in chapter_spines.get(ch["num"], []):
            href = id_to_href[sid]
            path = posixpath.normpath(posixpath.join(opf_dir, href))
            soup = BeautifulSoup(z.read(path), "lxml")
            merge_style_runs(soup)
            # 封面 svg <image xlink:href> 处理
            for im in soup.find_all("image"):
                xlink = im.get("xlink:href") or im.get("{http://www.w3.org/1999/xlink}href")
                if xlink:
                    all_images.append(posixpath.normpath(posixpath.join(posixpath.dirname(path), xlink)))
                    parts.append(f"![封面]({xlink})")
            blocks = collect_blocks(soup, all_images, posixpath.dirname(path))
            parts.extend(blocks)
        # 脚注定义附于章节末尾
        defs = [f"[^{n}]: {footnotes_by_id[fid]}" for fid, n in footnote_nums.items()]
        if defs:
            parts.extend(["", *defs])
        chapter_mds[ch["num"]] = "\n\n".join(p for p in parts if p.strip()).strip() + "\n"

    # 确定拆分方案
    if args.split:
        spec = json.loads(args.split.read_text(encoding="utf-8"))
    else:
        spec = [
            {"path": f"chapters/{ch['num']:02d}-{slugify(ch['title'])}.md", "start": ch["num"], "end": ch["num"], "desc": ch["title"]}
            for ch in chapters
        ]

    img_dir = args.out / "images"
    img_dir.mkdir(parents=True, exist_ok=True)
    src_stem = args.input.stem
    written = 0
    for item in spec:
        dest = args.out / item["path"]
        dest.parent.mkdir(parents=True, exist_ok=True)
        header = f"<!-- 来源: {src_stem}.epub | EPUB 目录: {item['start']}-{item['end']} | {item['desc']} -->"
        chunks = [header, ""]
        for num in range(item["start"], item["end"] + 1):
            md = chapter_mds.get(num, "")
            if not md:
                continue
            chunks.append(md.rstrip())
            chunks.append("")
        dest.write_text("\n".join(chunks).rstrip() + "\n", encoding="utf-8", newline="\n")
        written += 1

    # 复制图片并改写相对路径
    img_map: dict[str, str] = {}
    for src in sorted(set(all_images)):
        name = posixpath.basename(src)
        data = z.read(src)
        (img_dir / name).write_bytes(data)
        img_map[src] = name
        img_map[posixpath.basename(src)] = name

    for item in spec:
        dest = args.out / item["path"]
        text = dest.read_text(encoding="utf-8")

        def repl(m):
            alt, src = m.group(1), m.group(2)
            name = img_map.get(src) or img_map.get(posixpath.basename(src))
            return f"![{alt}](../images/{name})" if name else m.group(0)

        text = re.sub(r"!\[([^\]]*)\]\(([^)\s]+)\)", repl, text)
        dest.write_text(text, encoding="utf-8", newline="\n")

    print(json.dumps({
        "title": meta("title"), "creator": meta("creator"), "publisher": meta("publisher"),
        "language": meta("language"), "date": [d.get_text() for d in opf.find_all("dc:date")],
        "identifier": [d.get_text() for d in opf.find_all("dc:identifier")],
        "description": meta("description"), "chapters": len(chapters),
        "files": written, "images": len(set(all_images)),
    }, ensure_ascii=False, indent=2))


def slugify(title: str) -> str:
    s = re.sub(r"[^\w\u4e00-\u9fff]+", "-", title).strip("-").lower()
    return s[:60] or "section"


footnotes_by_id: dict[str, str] = {}
footnote_nums: dict[str, int] = {}
CURRENT_BASE_DIR: str = ""
all_images: list[str] = []

if __name__ == "__main__":
    main()
