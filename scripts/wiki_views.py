#!/usr/bin/env python3
"""从 wiki/ 与 git 历史生成可读视图 index.md、log.md。

用法:
    python scripts/wiki_views.py            # 重新生成两个视图
    python scripts/wiki_views.py --quiet    # 成功时不输出消息（供 post-commit 使用）

视图不纳入版本控制，可随时覆盖重建；不要手工编辑。
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
WIKI_DIR = ROOT / "wiki"

FENCE_RE = re.compile(r"^\s*(```|~~~)")
H1_RE = re.compile(r"^#\s+(.+?)\s*#*\s*$")
COMMIT_PREFIX_RE = re.compile(r"^(ingest|update|remove|fix|chore|rules)(\([^)]*\))?:\s+\S")

STATUS_LABELS = {
    "A": "新增",
    "M": "修改",
    "D": "删除",
    "T": "类型变更",
}


def read_page_meta(path: Path) -> tuple[str, str]:
    """提取页面 H1 标题与标题后的首个引用块摘要。"""
    lines = path.read_text(encoding="utf-8", errors="replace").splitlines()
    title: str | None = None
    h1_index: int | None = None
    in_fence = False

    for idx, line in enumerate(lines):
        if FENCE_RE.match(line):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        match = H1_RE.match(line)
        if match:
            title = match.group(1).strip()
            h1_index = idx
            break

    if title is None:
        title = path.stem

    summary = ""
    if h1_index is not None:
        i = h1_index + 1
        while i < len(lines) and not lines[i].strip():
            i += 1
        quoted: list[str] = []
        while i < len(lines) and lines[i].lstrip().startswith(">"):
            content = lines[i].lstrip()[1:].strip()
            if content:
                quoted.append(content)
            i += 1
        summary = " ".join(quoted)

    return title, summary


def render_index() -> str:
    pages: list[tuple[str, str, str]] = []
    if WIKI_DIR.is_dir():
        for path in sorted(WIKI_DIR.glob("*.md")):
            if path.name.startswith("."):
                continue
            title, summary = read_page_meta(path)
            pages.append((title, path.relative_to(ROOT).as_posix(), summary))

    pages.sort(key=lambda item: (item[0].lower(), item[1]))

    lines = [
        "# Wiki 索引",
        "",
        "> 由脚本从 `wiki/` 自动生成，请勿手动编辑。",
        "",
    ]
    if pages:
        for title, rel_path, summary in pages:
            line = f"- [{title}]({rel_path})"
            if summary:
                line += f" — {summary}"
            lines.append(line)
    else:
        lines.append("（暂无页面）")
    lines.append("")
    return "\n".join(lines)


def git(*args: str) -> str:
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


LOG_PATH_PREFIXES = ("wiki/", "sources/", "assets/", "scripts/", ".githooks/")
LOG_ROOT_FILES = {"AGENT.md", "README.md", "LICENSE"}
LOG_IGNORED_PREFIXES = (".workbuddy/",)


def commit_changes(commit_hash: str) -> list[tuple[str, str]]:
    output = git("show", "--name-status", "--format=", "--no-renames", commit_hash)
    changes: list[tuple[str, str]] = []
    for raw in output.splitlines():
        line = raw.strip()
        if not line:
            continue
        parts = line.split("\t")
        if len(parts) < 2:
            continue
        changes.append((parts[0], parts[-1]))
    return changes


def is_log_relevant(changes: list[tuple[str, str]]) -> bool:
    for _, path in changes:
        if path in LOG_ROOT_FILES or path.startswith(LOG_PATH_PREFIXES):
            return True
    return False


def render_commit_files(changes: list[tuple[str, str]]) -> list[str]:
    entries: list[str] = []
    for status, path in changes:
        label = STATUS_LABELS.get(status[0], status)
        entries.append(f"- {label} `{path}`")
    return entries


def render_log() -> str:
    lines = [
        "# 操作日志",
        "",
        "> 由脚本从 git 提交历史自动生成，请勿手动编辑。",
        "",
    ]

    try:
        output = git(
            "log",
            "--date=short",
            "--pretty=format:%H%x1f%ad%x1f%s",
            "--no-merges",
        )
    except RuntimeError:
        output = ""

    selected: list[tuple[str, str, str, list[tuple[str, str]]]] = []
    for raw in output.splitlines():
        parts = raw.split("\x1f")
        if len(parts) != 3:
            continue
        commit_hash, date, subject = parts
        if not COMMIT_PREFIX_RE.match(subject):
            continue
        try:
            changes = commit_changes(commit_hash)
        except RuntimeError:
            continue
        changes = [
            (status, path)
            for status, path in changes
            if not path.startswith(LOG_IGNORED_PREFIXES)
        ]
        if not is_log_relevant(changes):
            continue
        selected.append((commit_hash, date, subject, changes))

    if not selected:
        lines.append("（暂无记录）")
        lines.append("")
        return "\n".join(lines)

    current_date: str | None = None
    for _, date, subject, changes in selected:
        if date != current_date:
            current_date = date
            lines.append(f"## {date}")
            lines.append("")
        lines.append(f"- `{subject}`")
        for entry in render_commit_files(changes):
            lines.append(f"  {entry}")
        lines.append("")

    if lines and lines[-1] != "":
        lines.append("")
    return "\n".join(lines)


def write_atomic(path: Path, content: str) -> None:
    tmp = path.with_name(path.name + ".tmp")
    tmp.write_text(content, encoding="utf-8", newline="\n")
    tmp.replace(path)


def main() -> int:
    parser = argparse.ArgumentParser(description="生成 index.md 与 log.md 可读视图")
    parser.add_argument("--quiet", action="store_true", help="成功时不输出消息")
    args = parser.parse_args()

    try:
        index_content = render_index()
        log_content = render_log()
        write_atomic(ROOT / "index.md", index_content)
        write_atomic(ROOT / "log.md", log_content)
    except Exception as exc:  # noqa: BLE001 - 视图生成失败只报告，不中断提交
        print(f"视图生成失败：{exc}", file=sys.stderr)
        return 1

    if not args.quiet:
        print("已生成 index.md、log.md")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
