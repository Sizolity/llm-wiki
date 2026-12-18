#!/usr/bin/env python3
"""校验 wiki 页面规范与提交信息。

用法:
    python scripts/wiki_check.py --staged              # pre-commit：校验暂存区快照，有错阻断
    python scripts/wiki_check.py --full                # 按需：校验工作区并输出清洁提示
    python scripts/wiki_check.py --commit-msg <file>   # commit-msg：校验提交信息前缀

退出码: 0 通过；1 有阻断错误。
"""

from __future__ import annotations

import argparse
import posixpath
import re
import subprocess
import sys
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parent.parent

FENCE_RE = re.compile(r"^\s*(`{3,}|~{3,})")
INLINE_CODE_RE = re.compile(r"`[^`]*`")
HEADING_RE = re.compile(r"^(#{1,6})\s+(.*?)\s*#*\s*$")
DEF_RE = re.compile(r"^\[([^\]]+)\]:\s*(.+?)\s*$")
USAGE_RE = re.compile(r"(!?)\[([^\]]*)\]\[([^\]]+)\]")
INLINE_LINK_RE = re.compile(r"!?\[[^\]]*\]\([^)]*\)")
AUTOLINK_RE = re.compile(r"<https?://[^>]+>")
CITATION_RE = re.compile(r"\[(\d+)\](?!\s*[\(\[:])")
REF_ENTRY_RE = re.compile(r"^(\d+)\.\s+\S")
TODO_RE = re.compile(r"\b(?:TODO|TBD|FIXME)\b")
LABEL_RE = re.compile(r"^(p|a|u|i|c)-[a-z0-9]+(?:-[a-z0-9]+)*$")

COMMIT_PREFIXES = ("ingest", "update", "remove", "fix", "chore", "rules")
COMMIT_MSG_RE = re.compile(
    r"^(ingest|update|remove|fix|chore|rules)(\([^)]+\))?:\s+\S"
)
FOOTER_H2_TITLES = {"相关页面", "参考", "外部链接"}
REFERENCE_SECTION_TITLES = {"参考"}
EXTERNAL_LINKS_SECTION = "外部链接"
FOOTER_ORDER = {"相关页面": 0, "参考": 1, "外部链接": 2}
LIST_ITEM_RE = re.compile(r"^\s*(?:[-*+]|\d+\.)\s+\S")


def has_text_content(line: str) -> bool:
    """判断一行去掉链接、引用、列表符号后是否仍有可读文字。"""
    cleaned = USAGE_RE.sub(" ", line)
    cleaned = CITATION_RE.sub(" ", cleaned)
    cleaned = re.sub(r"^\s*(?:[-*+]|\d+\.)\s+", " ", cleaned)
    cleaned = re.sub(r"^>\s*", " ", cleaned)
    return bool(re.search(r"[0-9A-Za-z\u4e00-\u9fff]", cleaned))


def run_git(*args: str) -> str:
    result = subprocess.run(
        ["git", "-C", str(ROOT), "-c", "core.quotepath=false", *args],
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )
    if result.returncode != 0:
        message = result.stderr.strip() or result.stdout.strip() or "git 命令失败"
        raise RuntimeError(message)
    return result.stdout


def git_show_index(path: str) -> str:
    result = subprocess.run(
        ["git", "-C", str(ROOT), "show", f":{path}"],
        capture_output=True,
    )
    if result.returncode != 0:
        message = result.stderr.decode("utf-8", errors="replace").strip()
        raise RuntimeError(message or f"无法读取暂存文件: {path}")
    return result.stdout.decode("utf-8", errors="replace")


class Snapshot:
    def list_wiki_pages(self) -> list[str]:
        raise NotImplementedError

    def exists(self, path: str) -> bool:
        raise NotImplementedError

    def read_text(self, path: str) -> str:
        raise NotImplementedError


class StagedSnapshot(Snapshot):
    def __init__(self) -> None:
        output = run_git("ls-files", "-z")
        self._files = {item for item in output.split("\0") if item}
        self._cache: dict[str, str] = {}

    def list_wiki_pages(self) -> list[str]:
        return sorted(
            path
            for path in self._files
            if path.startswith("wiki/")
            and path.endswith(".md")
            and "/" not in path[len("wiki/") :]
        )

    def exists(self, path: str) -> bool:
        return path in self._files

    def read_text(self, path: str) -> str:
        if path not in self._cache:
            self._cache[path] = git_show_index(path)
        return self._cache[path]


class WorkingTreeSnapshot(Snapshot):
    def list_wiki_pages(self) -> list[str]:
        wiki_dir = ROOT / "wiki"
        if not wiki_dir.is_dir():
            return []
        return sorted(
            path.relative_to(ROOT).as_posix()
            for path in wiki_dir.glob("*.md")
            if path.is_file() and not path.name.startswith(".")
        )

    def exists(self, path: str) -> bool:
        return (ROOT / path).is_file()

    def read_text(self, path: str) -> str:
        return (ROOT / path).read_text(encoding="utf-8", errors="replace")


def heading_texts(text: str) -> set[str]:
    texts: set[str] = set()
    in_fence = False
    for line in text.replace("\r\n", "\n").replace("\r", "\n").splitlines():
        if FENCE_RE.match(line):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        match = HEADING_RE.match(line)
        if match:
            texts.add(match.group(2).strip())
    return texts


def resolve_relative(page_path: str, target: str) -> str | None:
    if not target or target.startswith("/") or re.match(r"^[A-Za-z]:", target):
        return None
    joined = posixpath.join(posixpath.dirname(page_path), target)
    normalized = posixpath.normpath(joined)
    if (
        normalized in ("", ".", "..")
        or normalized.startswith("../")
        or normalized.startswith("/")
    ):
        return None
    return normalized


def analyze_page(
    page_path: str, text: str, snapshot: Snapshot
) -> tuple[list[str], list[str], dict[str, Any]]:
    errors: list[str] = []
    warnings: list[str] = []

    def err(line_no: int | None, message: str) -> None:
        prefix = f"{page_path}:{line_no}" if line_no else page_path
        errors.append(f"{prefix}: {message}")

    def warn(line_no: int | None, message: str) -> None:
        prefix = f"{page_path}:{line_no}" if line_no else page_path
        warnings.append(f"{prefix}: {message}")

    normalized_text = text.lstrip("\ufeff").replace("\r\n", "\n").replace("\r", "\n")
    lines = normalized_text.splitlines()

    if lines and lines[0].strip() == "---":
        err(1, "不允许 front matter；页面直接从 H1 开始")

    headings: list[tuple[int, str, int]] = []
    definitions: dict[str, tuple[str, int]] = {}
    usages: list[dict[str, Any]] = []
    citations: list[tuple[int, int]] = []
    ref_entries: list[tuple[int, int]] = []
    in_ref_section = False
    in_external_section = False
    in_fence = False
    in_html_comment = False
    first_content_checked = False
    body_chunks: list[str] = []
    content_line_numbers: set[int] = set()
    current_h2: str | None = None
    body_text_found = False

    for line_no, raw in enumerate(lines, 1):
        stripped = raw.strip()

        if in_fence:
            if FENCE_RE.match(raw):
                in_fence = False
                continue
            if stripped:
                content_line_numbers.add(line_no)
                if (
                    current_h2 is None or current_h2 not in FOOTER_H2_TITLES
                ) and has_text_content(raw):
                    body_text_found = True
            continue

        if not stripped:
            continue

        if FENCE_RE.match(raw):
            in_fence = True
            continue

        if in_html_comment:
            if "-->" in stripped:
                in_html_comment = False
            continue
        if stripped.startswith("<!--"):
            if "-->" not in stripped:
                in_html_comment = True
            continue

        sanitized = INLINE_CODE_RE.sub(lambda m: " " * len(m.group(0)), raw)
        if not first_content_checked:
            first_content_checked = True
            if not re.match(r"^#\s+\S", raw):
                err(line_no, "页面第一行必须为 H1 标题")

        heading = HEADING_RE.match(raw)
        if heading:
            level = len(heading.group(1))
            title = heading.group(2).strip()
            if headings and level > headings[-1][0] + 1:
                err(
                    line_no,
                    f"标题层级跳跃：H{headings[-1][0]} → H{level}，请逐级使用 H2 / H3",
                )
            if INLINE_LINK_RE.search(sanitized) or USAGE_RE.search(sanitized):
                err(line_no, "标题中不得使用链接")
            headings.append((level, title, line_no))
            if level > 3:
                err(line_no, f"标题层级为 H{level}，最多允许 H3")
            if level == 2:
                current_h2 = title
                in_ref_section = title in REFERENCE_SECTION_TITLES
                in_external_section = title == EXTERNAL_LINKS_SECTION
            continue

        definition = DEF_RE.match(sanitized.strip())
        if definition:
            label = definition.group(1).strip()
            target = definition.group(2).strip()
            if label in definitions:
                err(line_no, f"label `{label}` 重复定义")
            else:
                definitions[label] = (target, line_no)
            continue

        content_line_numbers.add(line_no)
        if current_h2 is None:
            if not raw.lstrip().startswith(">") and has_text_content(sanitized):
                body_text_found = True
        elif current_h2 not in FOOTER_H2_TITLES and has_text_content(sanitized):
            body_text_found = True

        if in_ref_section:
            ref_match = REF_ENTRY_RE.match(sanitized.strip())
            if ref_match:
                ref_entries.append((int(ref_match.group(1)), line_no))
        elif not in_external_section:
            body_chunks.append(sanitized)

        if INLINE_LINK_RE.search(sanitized):
            err(line_no, "正文不得使用内联链接/图片，请改用 [文字][label] 引用式写法")
        if AUTOLINK_RE.search(sanitized):
            err(line_no, "正文不得使用尖括号自动链接，请改用 [文字][label] 引用式写法")

        for match in USAGE_RE.finditer(sanitized):
            is_image = bool(match.group(1))
            label = match.group(3).strip()
            usages.append(
                {
                    "line": line_no,
                    "is_image": is_image,
                    "alt": match.group(2).strip(),
                    "label": label,
                    "in_refs": in_ref_section,
                    "in_external": in_external_section,
                    "end": match.end(),
                    "line_text": sanitized,
                }
            )

        if not in_ref_section:
            for match in CITATION_RE.finditer(sanitized):
                citations.append((int(match.group(1)), line_no))

        for _ in TODO_RE.finditer(sanitized):
            err(line_no, "发现 TODO/TBD/FIXME 占位标记，未完成内容不应提交")

    if not first_content_checked:
        err(None, "页面为空")
        return errors, warnings, {"title": page_path, "linked": set(), "summary": False}

    if not body_text_found:
        err(
            None,
            "缺少正文：页面至少需要一段正文内容（标题、摘要、链接条目和定义不算）",
        )

    for idx, (level, title, line_no) in enumerate(headings):
        if level < 2:
            continue
        end_line = len(lines) + 1
        for next_level, _, next_line in headings[idx + 1 :]:
            if next_level <= level:
                end_line = next_line
                break
        if not any(
            line_no < content_line < end_line for content_line in content_line_numbers
        ):
            err(line_no, f"小节「{title}」没有正文内容")

    h1s = [(title, line_no) for level, title, line_no in headings if level == 1]
    if len(h1s) != 1:
        err(None, f"页面必须有且只有一个 H1 标题，当前有 {len(h1s)} 个")

    title = h1s[0][0] if h1s else page_path
    h1_line = h1s[0][1] if h1s else None

    footer_started = False
    last_footer_index = -1
    for level, heading_title, line_no in headings:
        if level != 2:
            continue
        if heading_title in FOOTER_ORDER:
            footer_started = True
            footer_index = FOOTER_ORDER[heading_title]
            if footer_index < last_footer_index:
                err(line_no, "收尾章节顺序应为 ## 相关页面 → ## 参考 → ## 外部链接")
            last_footer_index = max(last_footer_index, footer_index)
        elif footer_started:
            err(line_no, f"收尾章节之后不应再出现正文小节「{heading_title}」")

    has_summary = False
    if h1_line is not None:
        i = h1_line  # lines index after the H1 line
        while i < len(lines) and not lines[i].strip():
            i += 1
        if i < len(lines) and lines[i].lstrip().startswith(">"):
            has_summary = True
            while i < len(lines) and lines[i].lstrip().startswith(">"):
                i += 1
            if i < len(lines) and lines[i].strip():
                err(i + 1, "摘要引用块后需要空一行，再写导言正文")
    if not has_summary:
        warn(None, "缺少标题下的引用块摘要（可选，但索引可读性更好）")

    page_anchors = {heading_title for _, heading_title, _ in headings}
    linked_targets: set[str] = set()
    used_labels: set[str] = set()

    for label, (target, line_no) in definitions.items():
        if not LABEL_RE.match(label):
            err(
                line_no,
                f"label `{label}` 不符合小写 kebab-case 且带 p-/a-/u-/i-/c- 前缀",
            )
            continue

        prefix = label.split("-", 1)[0]

        if prefix == "a":
            if not target.startswith("#") or len(target) <= 1:
                err(line_no, f"`{label}` 的 a- 目标必须为 #标题")
            else:
                anchor = target[1:]
                if anchor not in page_anchors:
                    err(line_no, f"`{label}` 指向的锚点 #{anchor} 在本页不存在")
            continue

        if prefix == "u":
            if not re.match(r"^https?://\S+$", target):
                err(line_no, f"`{label}` 的 u- 目标必须为 http(s):// 外部地址")
            continue

        if prefix == "p":
            if "#" in target:
                err(line_no, f"`{label}` 的 p- 目标不应带锚点（页内跳转用 a-）")
                continue
            path_part, anchor = target, ""
        elif prefix == "i":
            path_part, anchor = target, ""
        else:  # c
            path_part, _, anchor = target.partition("#")

        resolved = resolve_relative(page_path, path_part)
        if resolved is None:
            err(line_no, f"`{label}` 的相对路径非法或越出工作区: {target}")
            continue

        if prefix == "p":
            if not resolved.startswith("wiki/") or not resolved.endswith(".md"):
                err(line_no, f"`{label}` 的 p- 目标必须指向 wiki/ 下的 .md 页面")
            elif not snapshot.exists(resolved):
                err(line_no, f"`{label}` 指向的页面不存在: {path_part}")
            else:
                linked_targets.add(resolved)
        elif prefix == "i":
            if not resolved.startswith("assets/"):
                err(line_no, f"`{label}` 的 i- 目标必须指向 assets/ 下的文件")
            elif not snapshot.exists(resolved):
                err(line_no, f"`{label}` 指向的图片不存在: {resolved}")
        else:  # c
            if not resolved.startswith("sources/"):
                err(line_no, f"`{label}` 的 c- 目标必须指向 sources/ 下的来源文件")
            elif not snapshot.exists(resolved):
                err(line_no, f"`{label}` 指向的来源不存在: {resolved}")
            elif anchor:
                if not resolved.endswith(".md"):
                    err(line_no, f"`{label}` 的 # 锚点只能用于 Markdown 来源")
                elif anchor not in heading_texts(snapshot.read_text(resolved)):
                    err(line_no, f"`{label}` 指向的来源锚点 #{anchor} 不存在")

    ref_entry_lines = {line_no for _, line_no in ref_entries}
    for usage in usages:
        label = usage["label"]
        line_no = usage["line"]
        if label not in definitions:
            err(line_no, f"使用了未定义的 label `{label}`")
            continue

        used_labels.add(label)

        if label.startswith("i-") and not usage["is_image"]:
            err(line_no, f"`{label}` 是图片 label，必须用 ![替代文字][label] 引用")
        if usage["is_image"] and not label.startswith("i-"):
            err(line_no, f"图片必须使用 i- 前缀的 label，当前为 `{label}`")
        if usage["is_image"] and not usage.get("alt"):
            err(line_no, f"图片 label `{label}` 缺少替代文字")

        if label.startswith("c-"):
            if not usage["in_refs"]:
                err(line_no, f"`{label}` 来源链接只能出现在 ## 参考 条目中")
            elif line_no not in ref_entry_lines:
                err(line_no, f"`{label}` 来源链接必须位于 ## 参考 的有序列表条目中")

        if label.startswith("u-"):
            if not usage["in_external"]:
                err(line_no, f"`{label}` 外部链接只能出现在 ## 外部链接 的列表条目中")
            elif not LIST_ITEM_RE.match(usage["line_text"]):
                err(line_no, f"`{label}` 外部链接必须写在列表条目中（- [说明][label]）")

    if not any(not usage["is_image"] for usage in usages):
        err(None, "缺少链接：页面至少需要一个链接（页面、锚点、来源或外部链接均可）")

    for label, (_, line_no) in definitions.items():
        if label not in used_labels:
            err(line_no, f"label `{label}` 已定义但正文未使用")

    for num, line_no in ref_entries:
        if not any(
            usage["line"] == line_no and usage["label"].startswith("c-")
            for usage in usages
        ):
            err(line_no, f"引用条目 {num}. 缺少 c- 来源链接")

    body_numbers = [number for number, _ in citations]
    entry_numbers = [number for number, _ in ref_entries]

    if body_numbers:
        unique_order: list[int] = []
        for number in body_numbers:
            if number not in unique_order:
                unique_order.append(number)
        if unique_order != list(range(1, len(unique_order) + 1)):
            err(
                None,
                "正文引用编号应按首次出现顺序从 1 连续编号，实际顺序为 "
                + ", ".join(str(n) for n in unique_order),
            )
        if entry_numbers != sorted(unique_order) or len(entry_numbers) != len(unique_order):
            err(
                None,
                f"正文引用编号 {sorted(set(body_numbers))} 与 ## 参考 条目 {entry_numbers} 不一致",
            )
    elif entry_numbers:
        err(None, "存在 ## 参考 条目但正文没有 [N] 引用")

    if entry_numbers and entry_numbers != list(range(1, len(entry_numbers) + 1)):
        err(None, f"## 参考 条目编号应从 1 连续递增，当前为 {entry_numbers}")

    return errors, warnings, {
        "title": title,
        "linked": linked_targets,
        "summary": has_summary,
        "body": "\n".join(body_chunks),
    }


def check_commit_message(message_file: str) -> int:
    path = Path(message_file)
    if not path.is_absolute() and not path.exists():
        candidate = ROOT / message_file
        if candidate.exists():
            path = candidate
    try:
        content = path.read_text(encoding="utf-8", errors="replace")
    except OSError as exc:
        print(f"无法读取提交信息文件：{exc}", file=sys.stderr)
        return 1

    subject = ""
    for line in content.splitlines():
        stripped = line.strip()
        if stripped and not stripped.startswith("#"):
            subject = stripped
            break

    if not subject:
        print("提交信息不能为空。", file=sys.stderr)
        return 1

    if subject.startswith("Merge ") or subject.startswith('Revert "') or subject.startswith("Revert "):
        return 0

    if not COMMIT_MSG_RE.match(subject):
        print(
            "提交信息不符合约定：需以 "
            + " / ".join(f"`{p}:`" for p in COMMIT_PREFIXES)
            + " 之一开头并附带说明，例如 `ingest: markdown-extra`。",
            file=sys.stderr,
        )
        return 1
    return 0


def run_check(staged: bool, full: bool) -> int:
    try:
        snapshot: Snapshot = StagedSnapshot() if staged else WorkingTreeSnapshot()
    except RuntimeError as exc:
        if staged:
            print(f"检查失败：无法读取暂存区：{exc}", file=sys.stderr)
            return 1
        snapshot = WorkingTreeSnapshot()

    pages = snapshot.list_wiki_pages()
    errors: list[str] = []
    warnings: list[str] = []
    infos: dict[str, dict[str, Any]] = {}

    seen_slugs: dict[str, str] = {}
    for page in pages:
        slug = posixpath.basename(page)[:-3].casefold()
        if slug in seen_slugs:
            errors.append(f"{page}: 与 {seen_slugs[slug]} 存在重复 slug（忽略大小写）")
        else:
            seen_slugs[slug] = page

        try:
            text = snapshot.read_text(page)
        except Exception as exc:  # noqa: BLE001
            errors.append(f"{page}: 无法读取内容：{exc}")
            continue

        page_errors, page_warnings, info = analyze_page(page, text, snapshot)
        errors.extend(page_errors)
        warnings.extend(page_warnings)
        infos[page] = info

    # 仅在按需完整检查时给出清洁提示，避免 pre-commit 噪声。
    if full:
        inbound: dict[str, set[str]] = {page: set() for page in pages}
        for page, info in infos.items():
            for target in info["linked"]:
                if target in inbound and target != page:
                    inbound[target].add(page)

        for page in pages:
            info = infos[page]
            if not inbound[page]:
                warnings.append(f"{page}: 没有其他页面链接到本页（孤岛页）")
            if not (info["linked"] - {page}):
                warnings.append(f"{page}: 没有指向其他 wiki 页面的链接（无出链）")

        titles = {page: infos[page]["title"] for page in pages if page in infos}
        for page in pages:
            if page not in infos:
                continue
            linked = infos[page]["linked"]
            body = infos[page]["body"]
            for target_page, target_title in titles.items():
                if target_page == page or target_page in linked:
                    continue
                if len(target_title.strip()) < 2:
                    continue
                pattern = re.escape(target_title.strip())
                if target_title[0].isascii() and target_title[0].isalnum():
                    pattern = r"(?<![A-Za-z0-9])" + pattern
                if target_title[-1].isascii() and target_title[-1].isalnum():
                    pattern = pattern + r"(?![A-Za-z0-9])"
                if re.search(pattern, body, flags=re.IGNORECASE):
                    warnings.append(
                        f"{page}: 正文提到了「{target_title}」但未链接到 {target_page}（交叉引用候选）"
                    )

        inbox_dir = ROOT / "inbox"
        if inbox_dir.is_dir():
            leftovers = sorted(
                path.relative_to(ROOT).as_posix()
                for path in inbox_dir.rglob("*")
                if path.is_file() and path.name != ".gitkeep"
            )
            if leftovers:
                warnings.append(
                    f"inbox/: 还有 {len(leftovers)} 个未处理文件（"
                    + "、".join(leftovers)
                    + "）"
                )

    if errors:
        print("检查未通过：", file=sys.stderr)
        for item in errors:
            print(f"  - {item}", file=sys.stderr)
        return 1

    if full:
        if warnings:
            print("提示（不阻断）：")
            for item in sorted(warnings):
                print(f"  - {item}")
        print(f"检查通过：{len(pages)} 个页面，{len(warnings)} 条提示。")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="校验 wiki 页面与提交信息")
    parser.add_argument("--staged", action="store_true", help="校验暂存区快照（pre-commit）")
    parser.add_argument("--full", action="store_true", help="校验工作区并输出清洁提示")
    parser.add_argument("--commit-msg", metavar="FILE", help="校验提交信息文件（commit-msg）")
    args = parser.parse_args()

    if args.commit_msg:
        return check_commit_message(args.commit_msg)
    return run_check(staged=args.staged, full=args.full or not args.staged)


if __name__ == "__main__":
    raise SystemExit(main())
