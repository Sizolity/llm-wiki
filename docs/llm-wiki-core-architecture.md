# LLM Wiki 核心架构设计（当前实现）

**日期：** 2026-12-17
**范围：** 核心库与工作区存储；不做应用 CLI、Web 或界面层。`os` 中的外部命令执行只服务于内部调用（主要是 git）。

---

## 1. 模块划分

| 模块 | 职责 | 备注 |
|---|---|---|
| `internal/core` | 六个核心概念、不变量、领域计算、可选 `RevisionMeta`（CreatedAt/Actor） | 只依赖标准库 |
| `internal/document` | 页面 Markdown 解析（路径/元信息/标题/链接/锚点）、链接分类、核心值组装、链接目标改写 | 合并原 parse/resolve/assemble |
| `internal/utils` | 无状态通用工具：相对路径校验/拼接/计算（`CleanPath`/`JoinPath`/`RelPath`/`BaseName`） | 原 `internal/tools` 改名，避免与 Agent tool 概念冲突 |
| `internal/os` | 根目录受限文件读写/原子替换/移动/遍历、环境读取、外部命令执行（argv、无 shell、stdout/stderr、退出码错误） | 合并原 os + cli |
| `internal/git` | init/open、树与文件读取、提交、历史；通过 `internal/os` 执行 git 与读取环境 | 单一 Git 适配器 |
| `internal/workspace` | 工作区存储实现：工作树页面文件 + Git 版本 + 串行任务队列 | 实现 `wiki.PageStore`/`PageRevisionStore`/`PageCatalog`/`Snapshot` |
| `wiki` | 公共领域值别名、DTO/诊断/错误、端口、原子契约入口、workflow | 上层只依赖此包 |

依赖关系（设计约束，不配固定白名单测试，靠评审保持）：

```text
internal/core      -> std
internal/utils     -> std
internal/document  -> core, utils, goldmark
internal/os        -> utils, std(os/io/fs/path/filepath/os/exec)
internal/git       -> os, utils
wiki               -> core, document, utils
internal/workspace -> wiki, core, document, git, os
```

约束记录在此文档而不是包注释里：核心不感知路径/格式/存储；`document` 不读文件/不调进程；`os` 不感知 Wiki 领域；`git` 不感知 Wiki 领域；`workspace` 是唯一存储实现，领域规则不进入它；`internal/utils` 只放无状态无 IO 工具，Agent 侧 tool 另行组织。

---

## 2. 六个核心概念

严格限定为：**Page、Revision、Content、Citation、Source、Relationship**。Path/ID/FileKind/Actor/RevisionMeta/诊断等都是值类型或 DTO，不是新增概念。

| 概念 | 形态 | 语义 |
|---|---|---|
| **Page** | 聚合根/实体 | 稳定 PageID + 当前 RevisionID + 当前地址；改址不换身份 |
| **Revision** | 不可变快照 | ID、所属 Page、Content、Citations、可选 RevisionMeta；只追加 |
| **Content** | 值对象 | 不可变原始字节 + SHA-256 摘要 |
| **Citation** | 值对象（随 Revision 冻结） | Revision → Source 的引用关联；去重排序 |
| **Source** | 值对象 | 引用材料定位值（本地路径或 URL），核心不保管来源内容 |
| **Relationship** | 派生值 | Page 之间有向链接关系，目前只有 `link` |

不变量：Page 身份稳定；Revision 只追加；Citations 冻结在 Revision；Relationship 与 Citation 分离；Address 迁移不等于重建；非法状态无法通过核心构造器产生。

核心属性扩展流程：只改 `Revision`/构造器/访问器（例：`RevisionMeta` 通过 `NewRevision` 尾部可选参数加入），保持旧签名调用兼容。

---

## 3. 公共契约

### 原子契约

| 契约 | 作用 |
|---|---|
| `ParsePage` | 页面地址 + 原始字节 → 不透明 `ParsedPage`（含诊断） |
| `ResolveLinks` | `ParsedPage` + `Snapshot` → 不透明 `ResolvedPage`（分类与诊断） |
| `AssembleRevision` | `ResolvedPage` + 原始字节 + RevisionID + 可选 `RevisionMeta` → Page/Revision/Relationships |
| `ReadPage` | 按当前地址读取 `StoredPage` |
| `ReadRevisions` | 按 PageID 读取历史修订，最新在前 |
| `ReadRevision` | 读取指定 PageID + RevisionID 的精确历史快照（可选端口） |
| `CommitRevision` | 创建（base 空）或修订（base 当前修订）并原子提交 |
| `MovePage` | 迁移页面地址，身份与当前修订不变 |

### Workflow

- `BuildDraft`：纯构建草稿（ParsePage → ResolveLinks → AssembleRevision）
- `CreatePage` / `RevisePage`：BuildDraft + CommitRevision
- `RenamePage`：MovePage
- `RenamePageAndRepairLinks`：MovePage + `RepairMovedLinks`
- `RepairMovedLinks`：逐页改写指向旧地址的链接，幂等，可只重试修复步骤

### 端口

- `Snapshot`：`PageByPath` / `FileKind` / `HasAnchor`
- `PageStore`：`ReadPage` / `ReadRevisions` / `CommitSnapshot` / `MoveAddress`
- `PageRevisionStore`（可选）：`ReadRevision`
- `PageCatalog`：`ListPages`
- `RevisionIDs`：`NextRevisionID`
- `Clock`：`Now` + `NewRevisionMetaAt`

稳定错误：`ErrInvalid`、`ErrInvalidPath`、`ErrNotText`、`ErrNotFound`、`ErrStale`、`ErrPathTaken`、`ErrPageMismatch`。

---

## 4. 工作区设计

工作区不维护任何 `.wiki/` 元数据目录或索引文件。唯一数据是工作树里的 Markdown 页面和 Git 历史：

```text
<worktree>/<page path>.md   页面文件（页面 meta ID 确定身份；路径用于寻址）
<worktree>/.git             查看/历史/提交由 Git 管理
```

每次写操作 = 一个串行队列任务 = 一次文件变更 + 一次 Git commit：

- **地址**：页面路径寻址；页面内 `wiki-meta id` 确定唯一身份。
- **修订历史**：Git commit message 中的单行 `Wiki-Meta: {...}` JSON 记录操作类型、PageID、RevisionID、路径、可选 CreatedAt/Actor。
- **当前修订**：当前页面文件内容 + 该 PageID 最新 revision commit 的元数据。
- **历史读取**：`ReadRevisions`/`ReadRevision` 从 Git commit 历史中筛选该 PageID 的 revision 记录并读取对应提交的文件内容。
- **移动**：移动工作树文件并提交 move commit；页面身份与当前 Revision 不变；旧地址可重新使用，历史修订保留当时路径。
- **失败回滚**：写文件/移动后 Git 提交失败时恢复原工作树文件；`git.Commit` 内部重置暂存区。
- **并发**：写入假设无并发需求；`workspace` 用单 goroutine 串行任务队列执行每次读写操作；不使用 RWMutex、文件锁或 `.wiki/lock`。多实例同时写同一工作树的串行化由调用方保证。

---

## 5. 扩展与风险

- 新增核心属性只扩展 `core` 构造器/访问器与 `wiki` 可选参数/输出，workspace 无需版本迁移；workspace 若需要持久化新属性，直接扩展当前 commit metadata JSON 字段。
- 当前 schema 未发布，不做版本号/schema 迁移；将来出现真实已存储数据兼容需求再设计。
- 核心属性/行为扩展保持既有契约签名兼容；破坏性变化新增契约或字段。
- 当前已知限制：
  - 历史修订的 Citations/Relationships 在读取时基于当前快照重算，不单独持久化历史派生关系；
  - 链接分类/页面扫描每次按需遍历工作树，未做缓存；
  - 工作区队列只覆盖单实例；多进程/多实例并发写需外部保证；
  - Git commit message 中的 `Wiki-Meta` 是当前定义，新增字段时读取端需容错处理缺省字段。
- 代码注释规范：只写具体行为、约束或易错点，不写与包作用无关的说明；项目级约束集中在本文档和 `docs/toolchain.md`。
