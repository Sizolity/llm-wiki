# LLM Wiki 项目长期记忆

## 用户明确的项目决策

- **暂缓应用层开发（2026-12-08）**：底层设计与搭建尚未完成，直接开发应用层会陷入频繁变更和不稳定。当前工作聚焦底层设计、架构边界与契约，不做应用层代码实现。
- **设计图不使用层级编号**：不要在 draw.io 设计图中使用 L0/L1/L2… 之类的层级标号；按模块职责与依赖方向组织表达。
- **修改设计图不要用脚本批量编辑**：依据 drawio-skill 手工定点编辑 XML，保留既有几何与样式，不要用脚本批量改写。
- **格式设计用示例模板表达，不写独立规范文档（2026-12-11）**：设计 Page 一类文件的格式时，用户要的是能直接体现格式、覆盖各类内容块的模板文件，而不是另写一份规范说明。
- **Page 模板格式（2026-12-11 最终）**：已固化为项目级 skill `.workbuddy/skills/llm-wiki-page/SKILL.md`，写/审 Page 时加载。四部分（标题=文件名、目录、内容、引用）；正文链接一律 `[文字][label]` + 末尾 HTML 注释分区块定义（p-/a-/u-/i-/c- 前缀）；引用=正文 `[N]`、文末 `1. 来源`，不跳转；外部链接附 `↗` 字符（不用图片）；`@image#N:` 仅用于来源截图定位；元信息暂时不用。名词：链接=嵌入(文件)+锚点(文件内)+外部链接，引用=参考文献引用。图片排版有 5 种可选方法（A 独立/B 两列表格/C 多列/D 图注/E 定义列表），由用户按内容选，不预设。`wiki-example/index.md` 用户要求单独设计，不要再改。
- **核心设计更新（2026-12-16，覆盖上条相关约定）**：Page 元信息允许写在开头 HTML 注释 `<!-- wiki-meta ... id: ... -->`（PageID 随文件走，旧地址由 Git 历史按 PageID 路径变化还原）；页面按 H1 自由分区，不再保留 `目录/内容/引用` 固定骨架，目录可由大纲派生，标题层级与排版规范不做解析器强校验；Citation 仅保留 `revision ↔ source locator`，无摘要/来源版本/漂移；引用/关系分类按 Target 客观形态 + 上下文/写法 + Label 前缀意图，冲突记 Problem。核心代码已落地：公开出口 `wiki/`（产品层只导入它），实现层 `internal/{core,parse,resolve,assemble}` 加低层适配 `internal/{osfs,git}`。**包路径与架构约定（2026-12-17，用户纠正：核心领域与工具必须分开；cli=嵌入外部命令行执行器不是应用CLI；不做Web）**：`internal/core` 只依赖 std，只放六个核心概念 Page/Revision/Content/Citation/Source/Relationship（Source 显式概念，Path/ID 为不透明非空值）；`internal/tools` 通用公共工具（CleanPath/JoinPath/BaseName，独占 std path）；`internal/cli` 嵌入外部命令执行器（argv 无 shell，独占 os/exec，CommandError，供 git 等调用，不是应用入口）；`internal/os` OS 交互工具（根目录受限文件读写/原子替换/遍历/环境，独占 os/io/fs/filepath）；`internal/git`→cli+os+tools；行为/格式契约：`parse` 拥有页面格式（`.md`、meta ID 语法、标题回退）→tools+goldmark；`resolve` 拥有链接分类与 Snapshot/FileKind →core+parse+tools；`assemble`→core+resolve；`wiki` 公开契约（Snapshot/Diagnostic/Span/FileKind/BuildResult/错误/诊断码）与原子契约 ParsePage/ResolveLinks/AssembleRevision + Build 组合。**架构依赖不以固定白名单测试固化（2026-12-17 用户删除 architecture_test）**：靠设计边界与代码评审；archview.json 仅可视化辅助。`archview.json`：`[tools,core,cli] → [os,parse] → [git,resolve] → [assemble] → [wiki] → [workspace]`。核心契约已实现：wiki `PageStore`/`StoredPage` + `ReadPage`/`ReadRevisions`/`CommitRevision`/`MovePage` + workflow `BuildDraft`/`CreatePage`/`RevisePage`/`RenamePage`/`RenamePageAndRepairLinks`/`RepairMovedLinks`（PageCatalog/RevisionIDs 端口）；生产适配器 `internal/workspace`（Git 工作树 + `.wiki/` 索引历史，单次 git 提交，失败回滚 + Git 索引清理，RWMutex 进程内并发 + .wiki/lock 文件锁与陈旧锁回收；Revision 可选 CreatedAt/Actor + Clock 端口）。不做未发布 schema 版本迁移（用户纠正 v1/v2 迁移不需要）。

## 设计图文件（拆分后）

- `docs/diagrams/llm-wiki-ui.drawio`：UI 页（搜索 / 问答 / 阅读 / 收件箱）。
- `docs/diagrams/llm-wiki-architecture.drawio`：服务端架构页（模块职责、依赖方向、状态归属、包结构）。
- 旧的单文件 `docs/diagrams/llm-wiki-design.drawio` 已删除，引用已改到上面两个文件。

## 设计现状（需与用户核对的漂移）

- 架构图仍画着 Agent Runtime 一整层和 `internal/agent` 包，但项目结构文档与实现契约都声明 `internal/agent`/Worker 已移除，问答客户端独立为 `internal/llm`（旁路，不导入任何内部包）；layercheck 矩阵已去掉 L2、加上 llm。
- 架构图 pkg_rules 仍写 `app → agent`、`agent → knowledge/log`，与项目结构 §2 的现行矩阵不一致。
- 设计图与文档都保留 L0–L4 的层级措辞（文档正文、契约 §1.1、project-structure §2），仅设计图可见标号已按用户要求移除。

- **架构收敛（2026-12-17 最新，覆盖之前模块布局）**：模块为 core / document（合并 parse+resolve+assemble）/ utils（原 tools，tools 名称留给 Agent tool）/ os（合并 cli：文件+环境+外部命令执行）/ git / wiki / workspace。workspace 不再有 .wiki 元数据目录/索引/文件锁/RWMutex/记录版本迁移：工作树页面 Markdown + Git 提交历史（commit message 内 `Wiki-Meta: {json}` 存 op/page_id/revision_id/path/created_at/actor），操作由单 goroutine 串行任务队列执行，一次任务一次原子读写；旧地址可复用；失败回滚工作树文件 + git reset。架构约束不写白名单测试；代码注释只写具体行为，项目约束放 docs/llm-wiki-core-architecture.md。
