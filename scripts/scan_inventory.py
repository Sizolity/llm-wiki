"""只读盘点 PDF：页数、文本层抽样、分类（digital_native / scanned / mixed）。

对源文件只做只读打开，不修改、不移动、不删除。分类结果用于选择提取路线与 OXR profile。
"""
from __future__ import annotations

import argparse
import json
import re
import sys
import time
from pathlib import Path

import pymupdf

SAMPLE_PAGES = 6
TEXT_PAGE_MIN_CHARS = 50


def sample_indices(n_pages: int, k: int = SAMPLE_PAGES) -> list[int]:
    if n_pages <= k:
        return list(range(n_pages))
    step = (n_pages - 1) / (k - 1)
    idx = sorted({round(i * step) for i in range(k)})
    return idx


def scan_file(path: Path) -> dict:
    rec: dict = {"name": path.name, "path": str(path.resolve()), "size_mb": round(path.stat().st_size / 1e6, 2)}
    t0 = time.time()
    doc = pymupdf.open(path)
    try:
        rec["pages"] = doc.page_count
        rec["encrypted"] = bool(doc.is_encrypted)
        meta = doc.metadata or {}
        rec["title"] = (meta.get("title") or "").strip()[:120]
        rec["producer"] = (meta.get("producer") or "").strip()[:80]
        idx = sample_indices(doc.page_count)
        rec["sampled"] = len(idx)
        pages_with_text = 0
        char_counts: list[int] = []
        cjk_counts: list[int] = []
        for i in idx:
            page = doc[i]
            text = page.get_text("text") or ""
            n = len(text.strip())
            char_counts.append(n)
            cjk_counts.append(len(re.findall(r"[\u4e00-\u9fff]", text)))
            if n >= TEXT_PAGE_MIN_CHARS:
                pages_with_text += 1
        ratio = pages_with_text / len(idx)
        rec["text_page_ratio"] = round(ratio, 3)
        rec["sample_chars"] = char_counts
        rec["sample_cjk"] = cjk_counts
        rec["avg_chars"] = round(sum(char_counts) / len(char_counts), 1)
        if ratio >= 0.8:
            rec["class"] = "digital_native"
        elif ratio <= 0.2:
            rec["class"] = "scanned"
        else:
            rec["class"] = "mixed"
        rec["page_w"] = round(doc[0].rect.width, 1)
        rec["page_h"] = round(doc[0].rect.height, 1)
    finally:
        doc.close()
    rec["scan_ms"] = round((time.time() - t0) * 1000, 1)
    return rec


def collect_pdfs(paths: list[str], recursive: bool) -> list[Path]:
    found: list[Path] = []
    for raw in paths:
        p = Path(raw)
        if p.is_dir():
            pattern = "**/*.pdf" if recursive else "*.pdf"
            found.extend(sorted(q for q in p.glob(pattern) if q.is_file()))
        elif p.is_file():
            found.append(p)
        else:
            print(f"跳过不存在的路径：{raw}", file=sys.stderr)
    unique: dict[str, Path] = {}
    for p in found:
        unique.setdefault(str(p.resolve()).lower(), p)
    return sorted(unique.values(), key=lambda x: str(x))


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="只读盘点 PDF：页数、文本层抽样、分类（digital_native / scanned / mixed）")
    ap.add_argument("paths", nargs="+", help="PDF 文件或目录")
    ap.add_argument("--out", default="", help="输出 JSON 路径（缺省不写文件）")
    ap.add_argument("--recursive", action="store_true", help="递归扫描子目录")
    args = ap.parse_args(argv)

    pdfs = collect_pdfs(args.paths, args.recursive)
    records = []
    for p in pdfs:
        try:
            r = scan_file(p)
        except Exception as e:  # noqa: BLE001
            r = {"name": p.name, "path": str(p.resolve()), "error": f"{type(e).__name__}: {e}"}
        records.append(r)
        print(f"{r.get('class', 'ERROR'):15s} {r.get('pages', 0):>5} pages  {r.get('size_mb', 0):>8} MB  {r['name'][:80]}", flush=True)

    counts: dict[str, int] = {}
    for r in records:
        counts[r.get("class", "error")] = counts.get(r.get("class", "error"), 0) + 1
    data = {"inputs": args.paths, "count": len(records), "class_counts": counts, "files": records}
    if args.out:
        out_path = Path(args.out)
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(json.dumps(data, ensure_ascii=False, indent=1), encoding="utf-8")
        print(f"inventory -> {out_path}")
    print("counts:", counts)
    return 0


if __name__ == "__main__":
    sys.exit(main())
