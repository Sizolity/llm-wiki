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
├── docs/             # 设计文档（web-render-design.md）
├── web/              # 只读 Web 渲染器（Go + htmx 独立模块）
├── index.md          # 可读视图：页面目录（生成物，不提交）
├── log.md            # 可读视图：操作日志（生成物，不提交）
├── inbox/            # 待处理素材，处理后清空
├── wiki/             # 知识页面
├── sources/          # 原始资料，只读
├── assets/           # 图片与附件
├── scripts/          # 初始化、校验、视图脚本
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

`web/` 是独立的 Go 模块，只读地把 `wiki/` 渲染成网页（`net/http` + `goldmark` + `html/template` + 本地 vendored htmx）。不写任何文件、不生成 `index.md` / `log.md`、没有编辑入口；内容文件变化后刷新页面即可见。

```bash
cd web
go run . -root .. -addr 127.0.0.1:8080
go test ./...
```

路由：`/` 首页目录、`/wiki/{slug}` 页面阅读（正文 / 目录 / 链入页面）、`/sources/{path}` 来源资料、`/assets/{path}` 附件、`/search?q=` 搜索。仅支持 `GET` / `HEAD`；htmx 用于站内局部导航与实时搜索，禁用 JavaScript 时仍可完整阅读。设计说明见 [`docs/web-render-design.md`](./docs/web-render-design.md)。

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
