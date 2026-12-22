# LLM Wiki

一个由 Agent 驱动的本地 wiki：用结构化文件夹、Markdown 与 git 维护知识，不依赖应用、数据库或服务端。

## 理念

- **Agent 是引擎**：录入、关联、查询与维护由 Agent 按 `AGENT.md` 执行。
- **文件即接口**：`wiki/` 存整理后的知识，`sources/` 存只读原始资料，`assets/` 存图片附件。
- **git 即历史**：每次操作对应一个可审查、可回滚的提交；废弃内容用 `git rm` 删除，历史可追溯。
- **约定即共识**：结构、流程、规则与页面写作规范集中在 `AGENT.md`。
- **可维护优先**：`index.md`、`log.md` 是脚本生成的可读视图，不纳入版本控制，随时可重建。

## 工作区结构

```text
.
├── AGENT.md          # 工作区最高约定：结构、流程、规则、写作规范
├── README.md         # 本文件
├── LICENSE           # MIT 许可证
├── docs/             # 设计文档（web-render-design.md、pdf-ingest.md）
├── web/              # 只读 Web 渲染器（Go + htmx 独立模块）
├── index.md          # 可读视图：页面目录（生成物，不提交）
├── log.md            # 可读视图：操作日志（生成物，不提交）
├── inbox/            # 待处理素材，处理后清空
├── wiki/             # 知识页面
├── sources/          # 原始资料，只读（书籍按 sources/<book-slug>/ 文件夹管理，见 AGENT.md §5.7）
├── assets/           # 图片与附件
├── scripts/          # 初始化、校验、视图脚本
│   └── pdf/          # PDF 提取工具包（oxr_pipeline.py、_v2/、oxr_src/、oxr_local/、tools/，以及本地 models/ 与 .venv_*）
└── .githooks/        # git 钩子：pre-commit / commit-msg / post-commit
```

## 快速开始

环境要求：Python 3.10+、Git。

```bash
git clone https://github.com/Sizolity/llm-wiki.git
cd llm-wiki
python scripts/init.py
```

`init.py` 会创建缺失目录与 `.gitkeep`、补齐 `.gitignore` / `.gitattributes`、启用 `.githooks`、生成 `index.md` / `log.md` 并跑一次机械检查；可重复运行。

之后在 `wiki/<slug>.md` 写页面，使用普通 `git commit` 提交即可。推荐运行 `python scripts/init.py` 后直接开始写作，钩子会自动校验与刷新视图。

## 页面示例

最小页面由标题、至少一段正文与至少一个链接组成；`## 参考` 与 `## 外部链接` 均可选、有一个即可。

````markdown
# 概念名

一段文字说明概念及其关键信息[1]。

## 参考

1. [来源说明][c-source]

[c-source]: ../sources/source.md
````

完整规则见 [`AGENT.md`](./AGENT.md)，写作风格参考中文维基百科格式手册与 MediaWiki 文档风格指南。

## Web 只读渲染

`web/` 是独立的 Go 模块，只读地把 `wiki/` 与 `sources/` 渲染成网页（`net/http` + `goldmark` + `html/template` + 本地 vendored 的 htmx 与 KaTeX）。不写任何文件、不生成 `index.md` / `log.md`、没有编辑入口；内容文件变化后刷新页面即可见。Markdown 中的 `$...$` / `$$...$$` 公式在服务端先提取保护、再由浏览器端 KaTeX 渲染，不依赖 CDN；`[^n]` 脚注由 goldmark 脚注扩展渲染为可跳转的上标引用与页末脚注列表；来源文件中的原始 HTML `<table>` 经白名单净化后渲染（其他原始 HTML 仍被阻断）。

```bash
cd web
go run . -root .. -addr 127.0.0.1:8080
go test ./...
```

路由：`/` 首页目录、`/wiki/{slug}` 页面阅读（正文 / 目录 / 链入页面）、`/sources/{path}` 来源资料、`/assets/{path}` 附件、`/search?q=` 搜索。仅支持 `GET` / `HEAD`；htmx 用于站内局部导航与实时搜索，禁用 JavaScript 时仍可完整阅读。设计说明见 [`docs/web-render-design.md`](./docs/web-render-design.md)。

## PDF 提取与识别

`scripts/pdf/` 是从 `oxr_toolkit` 移植的 OXR PDF 提取工具包，用于把 `sources/` 中的 PDF 或单页图片转成 Markdown，再由 Agent 整理为 wiki 页面（只读输入文件）。唯一入口为 `scripts/pdf/oxr_pipeline.py`；`scripts/pdf/_v2/` 中的 RapidDoc v2 实现由入口在 `hybrid` / `v2` 模式自动调用。`scripts/pdf/oxr_src/` 是官方 OXR 管线与 D-FINE 版面服务代码，`scripts/pdf/oxr_local/` 是 `--engine local` 加载模型权重所需的模型结构封装。

- 工具选择：默认 OXR（`--mode oxr`，一般用 `--engine api` 完成任务）；v2 仅在内容简单、无公式/表格/图示或需要提速的场景使用，混合文档可用 `hybrid`；本地运行按 `--recommend` 的硬件检测结果选择 `--load full` / `--load cpu_gpu` / `--preset low_vram` / `--engine vllm`（完整约定见 `AGENT.md` §5.8）。
- `--mode oxr|hybrid|v2`：全量 OXR / v2 打底 + OXR 复杂页精修 / 仅 RapidDoc v2。
- `--engine local|vllm|api`：本地 GPU / 远端 vLLM / 官方 API（默认免费镜像；一般用 API，敏感文档用 local/vllm）。
- `--profile paper|math_book|book_scan|notes_thesis|exam_paper|code_tech|form_single|default`：按文档类型选择参数预设（`auto` = `math_book`）。

书籍类来源按整本书建立 `sources/<book-slug>/` 文件夹：原件放根目录，提取稿按目录与章节结构拆分为多份 md（`chapters/` 与 `reference/`），全书共享图片统一放在根下的 `images/`；不要把整本书写成单个 md 或散放在 `sources/` 根目录（完整规则见 `AGENT.md` §5.7）。

模型权重（`scripts/pdf/models/OXR-1.0/`）、虚拟环境（`scripts/pdf/.venv_oxr/`、`scripts/pdf/.venv_doc/`）为本地目录，已由 `.gitignore` 排除，不纳入版本控制。提取中间产物默认写入系统临时目录的一次性目录（可用 `--out` 指定），整理完成后删除，不在仓库内保留固定 `out/`。安装步骤、路线选择、命令示例与限制见 [`docs/pdf-ingest.md`](./docs/pdf-ingest.md)。

```bash
# 默认：OXR + API（一般用 API 完成任务，无需本地 GPU/layout 服务）
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/sample.pdf --pages 1-3 --profile paper --mode oxr --engine api

# 本地运行：先检测硬件并获取推荐搭配，再启动 layout 服务按显卡空闲显存选择 full/cpu_gpu
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py --recommend
powershell -ExecutionPolicy Bypass -File scripts/pdf/tools/start_layout.ps1
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/sample.pdf --pages 1-3 --profile paper --mode oxr --load auto

# 仅在场景合适时：扫描书混合模式（v2 打底 + OXR 精修复杂页）
scripts/pdf/.venv_oxr/Scripts/python.exe scripts/pdf/oxr_pipeline.py sources/sample.pdf --pages 1-3 --mode hybrid --profile book_scan --gpu
```

## 自动化

- **`pre-commit`** → `scripts/wiki_check.py --staged`：校验暂存区全部 wiki 页面；格式、链接、引用或最小内容不通过则阻止提交。
- **`commit-msg`** → 校验提交前缀：`ingest:` / `update:` / `remove:` / `fix:` / `chore:` / `rules:`。
- **`post-commit`** → `scripts/wiki_views.py --quiet`：成功后重写 `index.md`、`log.md`。
- **`python scripts/wiki_check.py --full`**：按需全量检查，输出不阻断的清洁提示（孤岛页、无出链、`inbox/` 残留、缺摘要、交叉引用候选）。
- **`python scripts/wiki_views.py`**：按需重建视图。
- **`python scripts/init.py`**：初始化或修复工作区。

不设统一提交入口、定时审计者或常驻守护进程；hook 可被 `--no-verify` 绕过，不是安全边界，可靠性来自必经环节自动校验与 git 历史。

## 清洁检查

1. **提交阻断**：`pre-commit` 校验固定格式与最小内容要求。
2. **确定性提示**：`--full` 给出结构线索与启发式候选，不阻断提交。
3. **语义体检**：Agent 按需执行，检查页面矛盾、过时结论、缺概念页、缺交叉引用与知识缺口，输出带证据的只读报告。

## 许可证

[MIT](./LICENSE) © 2026 Sizolity
