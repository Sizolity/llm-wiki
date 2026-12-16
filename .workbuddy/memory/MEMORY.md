# LLM Wiki 项目长期记忆

## 用户明确的项目决策

- **暂缓应用层开发（2026-12-08）**：底层设计与搭建尚未完成，直接开发应用层会陷入频繁变更和不稳定。当前工作聚焦底层设计、架构边界与契约，不做应用层代码实现。
- **设计图不使用层级编号**：不要在 draw.io 设计图中使用 L0/L1/L2… 之类的层级标号；按模块职责与依赖方向组织表达。
- **修改设计图不要用脚本批量编辑**：依据 drawio-skill 手工定点编辑 XML，保留既有几何与样式，不要用脚本批量改写。
- **格式设计用示例模板表达，不写独立规范文档（2026-12-11）**：设计 Page 一类文件的格式时，用户要的是能直接体现格式、覆盖各类内容块的模板文件，而不是另写一份规范说明。
- **Page 模板格式（2026-12-11 最终）**：已固化为项目级 skill `.workbuddy/skills/llm-wiki-page/SKILL.md`，写/审 Page 时加载。四部分（标题=文件名、目录、内容、引用）；正文链接一律 `[文字][label]` + 末尾 HTML 注释分区块定义（p-/a-/u-/i-/c- 前缀）；引用=正文 `[N]`、文末 `1. 来源`，不跳转；外部链接附 `↗` 字符（不用图片）；`@image#N:` 仅用于来源截图定位；元信息暂时不用。名词：链接=嵌入(文件)+锚点(文件内)+外部链接，引用=参考文献引用。图片排版有 5 种可选方法（A 独立/B 两列表格/C 多列/D 图注/E 定义列表），由用户按内容选，不预设。`wiki-example/index.md` 用户要求单独设计，不要再改。
- **核心设计更新（2026-12-16，覆盖上条相关约定）**：Page 元信息允许写在开头 HTML 注释 `<!-- wiki-meta ... id: ... -->`（PageID 随文件走，旧地址由 Git 历史按 PageID 路径变化还原）；页面按 H1 自由分区，不再保留 `目录/内容/引用` 固定骨架，目录可由大纲派生，标题层级与排版规范不做解析器强校验；Citation 仅保留 `revision ↔ source locator`，无摘要/来源版本/漂移；引用/关系分类按 Target 客观形态 + 上下文/写法 + Label 前缀意图，冲突记 Problem。核心代码已落地：公开出口 `wiki/`（产品层只导入它），实现层 `internal/{core,parse,resolve,assemble}`，单向依赖由 `wiki/architecture_test.go` 守护；旧 `internal/config`、`internal/ingest`、`internal/workspace` 已清理。**包路径约定（2026-12-16）：禁止 `internal/wiki` 嵌套；外部产品层从 `wiki` 包使用核心能力。** 基础设施适配独立为 `internal/osfs`（仅 std+paths；受限根目录、拒绝 symlink、原子写、稳定读、Walk，唯一可导入 os/io/fs/filepath 的生产包）与 `internal/git`（经 osfs 做目录/环境，唯一可导入 os/exec 的生产包；无 shell 调本地 git，init/open/head/tree/read/commits/commit）；共享工具集中为 `internal/paths`（唯一路径策略/清理/解析/标题，唯一可导入 path 的生产包）与 `internal/validate`（Token 词法校验）。低层边界由 `wiki/architecture_test.go` 的 TestLowLevelBoundaries 强制；core 不再带 Path.String/Dir 等杂项工具方法。

## 设计图文件（拆分后）

- `docs/diagrams/llm-wiki-ui.drawio`：UI 页（搜索 / 问答 / 阅读 / 收件箱）。
- `docs/diagrams/llm-wiki-architecture.drawio`：服务端架构页（模块职责、依赖方向、状态归属、包结构）。
- 旧的单文件 `docs/diagrams/llm-wiki-design.drawio` 已删除，引用已改到上面两个文件。

## 设计现状（需与用户核对的漂移）

- 架构图仍画着 Agent Runtime 一整层和 `internal/agent` 包，但项目结构文档与实现契约都声明 `internal/agent`/Worker 已移除，问答客户端独立为 `internal/llm`（旁路，不导入任何内部包）；layercheck 矩阵已去掉 L2、加上 llm。
- 架构图 pkg_rules 仍写 `app → agent`、`agent → knowledge/log`，与项目结构 §2 的现行矩阵不一致。
- 设计图与文档都保留 L0–L4 的层级措辞（文档正文、契约 §1.1、project-structure §2），仅设计图可见标号已按用户要求移除。
