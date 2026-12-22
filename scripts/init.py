#!/usr/bin/env python3
"""初始化 / 修复本地 wiki 工作区。

可重复运行（幂等）：
  1. 确认 git 仓库存在（否则 git init）
  2. 创建 wiki/、sources/、assets/、inbox/ 等目录及 .gitkeep
  3. 补齐缺失的 .gitignore / .gitattributes
  4. 检查脚本与钩子文件，设置可执行权限
  5. 设置 git config core.hooksPath .githooks
  6. 生成 index.md、log.md 视图
  7. 运行一次全量机械检查

用法: python scripts/init.py
"""

from __future__ import annotations

import os
import stat
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

DATA_DIRS = ("wiki", "sources", "assets", "inbox")
WORK_DIRS = ("scripts", ".githooks")
HOOKS = ("pre-commit", "commit-msg", "post-commit")
REQUIRED_FILES = (
    "scripts/wiki_check.py",
    "scripts/wiki_views.py",
    ".githooks/pre-commit",
    ".githooks/commit-msg",
    ".githooks/post-commit",
)

GITIGNORE_FALLBACK = """# 可读视图：由 scripts/wiki_views.py 生成，不纳入版本控制
/index.md
/log.md

# Agent 工具内部数据（记忆、缓存），不纳入版本控制
.workbuddy/

# inbox 是待处理中转站，处理后的资料进入 sources/
/inbox/*
!/inbox/.gitkeep

# PDF 提取工具：本地虚拟环境与模型权重（位于 scripts/pdf/），不纳入版本控制
/scripts/pdf/.venv*/
/scripts/pdf/models/

# 临时与系统文件
*.tmp
__pycache__/
*.pyc
/web/*.exe
/web/wiki-web
.DS_Store
Thumbs.db
"""

GITATTRIBUTES_FALLBACK = """* text=auto eol=lf

*.png binary
*.jpg binary
*.jpeg binary
*.gif binary
*.webp binary
*.pdf binary
"""


def info(message: str) -> None:
    print(f"[init] {message}", flush=True)


def fail(message: str) -> int:
    print(f"[init] 错误：{message}", file=sys.stderr, flush=True)
    return 1


def run_git(*args: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["git", "-C", str(ROOT), *args],
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
    )


def ensure_git_repo() -> str | None:
    git = run_git("--version")
    if git.returncode != 0:
        return "找不到 git 命令，请先安装 Git 并加入 PATH。"

    if not (ROOT / ".git").exists():
        result = subprocess.run(
            ["git", "init"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
        )
        if result.returncode != 0:
            return f"git init 失败：{result.stderr.strip() or result.stdout.strip()}"
        info("已初始化 git 仓库")
    return None


def ensure_directories() -> None:
    for name in (*DATA_DIRS, *WORK_DIRS):
        directory = ROOT / name
        directory.mkdir(parents=True, exist_ok=True)
        if name in DATA_DIRS and not any(directory.iterdir()):
            (directory / ".gitkeep").touch()
    info("目录已就绪：" + "、".join(f"{name}/" for name in DATA_DIRS))


def ensure_config_files() -> None:
    gitignore = ROOT / ".gitignore"
    if not gitignore.exists():
        gitignore.write_text(GITIGNORE_FALLBACK, encoding="utf-8", newline="\n")
        info("已创建缺失的 .gitignore")
    gitattributes = ROOT / ".gitattributes"
    if not gitattributes.exists():
        gitattributes.write_text(GITATTRIBUTES_FALLBACK, encoding="utf-8", newline="\n")
        info("已创建缺失的 .gitattributes")


def ensure_required_files() -> list[str]:
    return [rel for rel in REQUIRED_FILES if not (ROOT / rel).is_file()]


def make_hooks_executable() -> str | None:
    for hook in HOOKS:
        path = ROOT / ".githooks" / hook
        try:
            mode = path.stat().st_mode
            path.chmod(mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
        except OSError as exc:
            if os.name != "nt":
                return f"无法设置 {path} 可执行权限：{exc}"
    return None


def enable_hooks() -> str | None:
    result = run_git("config", "core.hooksPath", ".githooks")
    if result.returncode != 0:
        return f"设置 core.hooksPath 失败：{result.stderr.strip() or result.stdout.strip()}"
    info("已启用 git hooks：core.hooksPath=.githooks")
    return None


def run_script(relative_path: str, *args: str) -> int:
    result = subprocess.run([sys.executable, str(ROOT / relative_path), *args], cwd=ROOT)
    return result.returncode


def main() -> int:
    info(f"工作区：{ROOT}")

    error = ensure_git_repo()
    if error:
        return fail(error)

    ensure_directories()
    ensure_config_files()

    missing = ensure_required_files()
    if missing:
        return fail("缺少必要文件：" + "、".join(missing))

    error = make_hooks_executable()
    if error:
        return fail(error)

    error = enable_hooks()
    if error:
        return fail(error)

    if run_script("scripts/wiki_views.py") != 0:
        return fail("生成 index.md / log.md 失败")

    info("运行初始机械检查…")
    if run_script("scripts/wiki_check.py", "--full") != 0:
        return fail("初始检查未通过，请修复上述错误后重新运行 python scripts/init.py")

    info("初始化完成，可直接读写 wiki/ 并正常 git commit。")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
