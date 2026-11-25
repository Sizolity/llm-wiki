# LLM Wiki MVP 实现契约

**状态：** POC/MVP 实现基线  
**更新日期：** 2026-11-25  
**范围：** 将[产品概念](./llm-wiki-product-concept.md)和[MVP 范围](./llm-wiki-mvp-scope.md)转成数据、运行、工具、提交恢复及验收约定。  
**重要边界：** 本契约定义当前 POC 的简单编排与 Agent-compatible Tools，不定义最终 Agent Runtime。  
**实现状态：** 本文为设计基线；当前代码中的页面创建仍以 LLM 直接建主题页为主，将按“两层内容模型”与维护不变量 R1–R5 收敛。

## 1. POC 运行原则

- 当前验证采用固定 Go 流程，不引入通用 Agent Runtime，不实现模型多轮 tool-calling 循环。
- Wiki/Source 能力封装为领域 Tools；当前固定流程和未来 Agent Runtime 复用同一组工具边界。
- LLM 一次调用返回结构化结果，其中 `analysis` 与 `actions` 分开；Go 侧验证并按顺序调用 Tools。
- Wiki 候选检索由应用侧完成，不要求 LLM 自行检索。POC 使用受限的本地标题/正文关键词检索，并将候选 Page 的当前修订交给 LLM。
- 这些约定只为当前流程验证服务，不应演变为“ingest/lint 是唯一流程”或限制未来 Runtime 编排。

## 2. 数据与运行契约

以下是逻辑记录及关系；SQLite 表名、列名和索引可在实现时确定。

### 2.1 逻辑记录

| 记录 | 主要职责和关系 |
|---|---|
| **Source** | 原始来源的稳定身份、名称和启用状态。用户显式选择新增来源或为已有来源添加版本，不按文件名猜身份。 |
| **SourceVersion** | 不可变的来源快照；关联 Source，记录版本号、内容哈希、文件位置和创建时间。完全相同的已处理快照按同一 Source 身份去重；不同 Source 的相同内容仍是不同来源依据。 |
| **Page** | Wiki Page，以路径作为 MVP 身份；分为文档页（一源一页）与主题页（跨来源综合）。记录层类型、当前状态（正常/软归档）和当前修订；改名保留旧路径重定向。 |
| **PageRevision** | 不可变的完整 Markdown 正文修订；关联 Page，可关联来源版本、维护运行/动作、前一修订及内容哈希。人工编辑也产生新修订。 |
| **MaintenanceRun** | 一次持久化运行。摄入运行关联 SourceVersion；后续定向调查是一个新的 Run，并可关联原 FollowUp。记录触发原因、状态、时间和摘要。 |
| **MaintenanceAction** | Run 中有序的独立动作。记录 Tool 类型、输入目标、依赖、状态、错误及产生的 PageRevision。一个结构动作是一个原子边界。 |
| **ChangeSet** | 一次运行产生的相关动作与修订的分组；记录依赖与影响范围，是跨页一致性与回退单位，不等同于全局事务。 |
| **Assessment** | LLM 对来源快照与 Wiki Page（或待创建 Page 目标）的关联判断；不是 Page、Action 或待办。包含可并存的贡献关系、知识状态/时间范围、质量/结构观察和依据引用。 |
| **FollowUp** | 本轮结束后仍需要具体行动/决策的持久化事项；可关联一个或多个 Assessment、Action、Run、SourceVersion 和 Page。 |
| **MaintenanceEvent** | 系统追加的维护事件记录，描述触发、运行阶段、动作结果、修订、FollowUp 创建/处理等。既有事件不可由 LLM 覆盖。 |
| **FollowUpIndex** | 从持久化 FollowUp/事件记录派生的查询视图；由系统生成并可重建，不由 LLM 直接编辑。 |
| **CommitJournal** | 单 Page 写入及 Rename/Merge 等多文件原子操作的暂存、备份、影响范围及恢复状态。 |

Page 分两层：**文档页**一源一页，由摄入自动创建/更新；**主题页**按独立来源阈值或用户显式请求建立，跨来源综合。页面身份稳定，改名保留旧路径重定向，当前内容以最后写入为准。这些不变量与提交粒度见[产品概念 §2.7](./llm-wiki-product-concept.md)。

### 2.2 核心关联

```text
Source 1 ── * SourceVersion
SourceVersion * ── * PageRevision
MaintenanceRun 1 ── * MaintenanceAction
MaintenanceRun 1 ── * ChangeSet
ChangeSet 1 ── * MaintenanceAction
ChangeSet 1 ── * PageRevision
MaintenanceRun 1 ── * Assessment
MaintenanceAction * ── * PageRevision
Assessment 0..* ── * FollowUp
FollowUp 0..* ── * MaintenanceRun
MaintenanceEvent ──关联── Run / Action / Assessment / FollowUp / Revision
```

### 2.3 状态

**Run 状态**

- `queued`：来源快照及运行记录已持久化，等待单 Worker。
- `running`：Worker 正在处理。
- `completed`：计划有效且所有动作均成功/安全跳过；也允许只有 Assessment/FollowUp、没有动作。
- `partial`：计划有效，但至少一项 Action 被阻断或失败；无论是否有其他 Action 成功，已提交的结果都保留。
- `failed`：无法产生可执行的有效计划，或运行级故障导致无法继续处理；不是单个 Action 失败的替代状态。
- `skipped_duplicate`：同一来源身份下的同一已处理快照；有提交/日志记录，但不调用 LLM。

**Action 状态**

- `planned`、`succeeded`、`blocked`、`failed`、`skipped`。`skipped` 仅用于执行前验证发现目标状态已满足且无需新 Revision 的幂等动作；依赖它的动作只有在目标状态已验证满足时才可继续。
- 顺序执行动作；失败只阻断依赖该动作的后续动作。无依赖的动作可继续。

**FollowUp 状态**

- `pending`、`in_progress`、`resolved`、`deferred`、`dismissed`。
- 常规转移：`pending` → `in_progress` / `resolved` / `deferred` / `dismissed`；`in_progress` → `pending` / `resolved` / `deferred` / `dismissed`；`deferred` → `pending` / `in_progress` / `resolved` / `dismissed`。`resolved` 或 `dismissed` 仅可由用户显式重新打开至 `pending`。每次转移需追加事件并记录操作者（MVP 为本地用户）与时间。
- FollowUp 不阻塞原 Run；用户启动调查时新建关联 Run。

### 2.4 Assessment 表达

- 粒度为 **SourceVersion ↔ Page**；MVP 不做声明级对象或段落级锚点。
- **贡献关系**采用已对齐的集合：`extends`（补充/扩展）、`supports`（佐证）、`qualifies`（限定/修正）、`contradicts`（挑战/矛盾）、`supersedes`（替代/更新）、`duplicate`（重复/无新贡献）、`unrelated`（无关/暂不纳入）。可并存，不要求每对 Source/Page 只能选一个。
- **知识状态/时间范围**与贡献关系分开表达，例如证据分歧、适用时期变化、待核实/依据不足。
- **内容/结构问题**使用可扩展类型而非封闭枚举；首版可覆盖依据缺失、疑似重复 Page、链接/结构问题等常见情况。
- Assessment 需引用本次上下文中的来源快照和 Page；MVP 只要求 Page 级来源依据。
- Finding/Assessment 是语义判断，不是事件日志条目。日志记录它何时被产生/处理；判断可不产生 Action，也不自动产生 FollowUp。

## 3. LLM 输出与 Agent-compatible Tools

### 3.1 单次响应结构

POC 使用一次 LLM 调用，响应中分析和操作分开：

```json
{
  "analysis": {
    "summary": "New evidence qualifies the current explanation.",
    "assessments": [
      {
        "source_refs": ["source-version:sv-1"],
        "page_ref": "page:climate-models",
        "relations": ["qualifies"],
        "observations": [
          {
            "type": "time_scope",
            "summary": "The result applies to observations collected after 2020.",
            "valid_from": "2020-01-01",
            "valid_to": null
          }
        ],
        "evidence_refs": ["source-version:sv-1"],
        "summary": "The current page needs a time-scope clarification."
      }
    ],
    "follow_up_candidates": [
      {
        "type": "investigation",
        "question": "Does the earlier measurement method explain the difference?",
        "reason": "The two sources use different methods and neither explains the discrepancy.",
        "source_refs": ["source-version:sv-1"],
        "page_refs": ["page:climate-models"],
        "assessment_refs": [0]
      }
    ]
  },
  "actions": [
    {
      "id": "action-1",
      "type": "update_page",
      "depends_on": [],
      "input": {
        "page_ref": "page:climate-models",
        "base_revision_ref": "revision:climate-models:r4",
        "content": "# Climate models\n\n...",
        "source_refs": ["source-version:sv-1"]
      }
    }
  ]
}
```

- 顶层只允许 `analysis` 和 `actions`。`analysis` 必须包含 `summary`、`assessments`、`follow_up_candidates`；三者均可为空集合/字符串，但字段不可缺失或为 `null`。Action 的 `input` 按类型校验，禁止未声明字段。
- 应用在提示上下文中给候选 Page、修订、SourceVersion 分配不透明引用（例如 `page:climate-models`）。模型只能引用这些令牌；不能自行伪造数据库 ID。新 Page 通过 `create_page` 的路径引用，不伪造 Page 引用。
- Assessment 字段：`source_refs`（至少一个本次上下文中的来源版本）、`page_ref`（候选 Page 引用或本计划 `create_page` 的目标路径）、`relations`（一个或多个 `extends` / `supports` / `qualifies` / `contradicts` / `supersedes` / `duplicate` / `unrelated`）、`observations`（可为空；每项含可扩展 `type`、`summary`，可选 ISO 日期 `valid_from` / `valid_to`）、`evidence_refs`（非空，且必须属于该 Assessment 的 `source_refs`）。`page_ref` 指向新 Page 时，必须能唯一映射到本计划中一个有效的 `create_page`。
- FollowUp 候选字段：`type`（`investigation`、`user_decision`、`maintenance_action` 之一）、非空 `question` 和 `reason`、`source_refs` / `page_refs`（至少有一类非空且全部可解析）、`assessment_refs`（指向本响应 `assessments` 的从零开始索引，可为空）。无需跟进的发现留在 Assessment，不得仅因存在观察项而自动建 FollowUp。系统校验后生成持久化 ID 和 `pending` 状态。
- `actions` 是按数组顺序执行的领域 Tool 意图；每项含唯一的计划内 `id`、`type`、`depends_on`（计划内 Action ID 数组）和按类型判别的 `input`。不接受模型自报执行成功、Revision ID、状态或任意文件路径。
- 每种 Action 的输入字段及前置条件见下表。路径是规范化的 Wiki 相对路径，不含绝对路径、`.` / `..`、分隔符穿越或 Wiki 目录外路径。`source_refs` 必须解析到本次运行的不可变 SourceVersion。
- 全量响应先做 JSON 解码、类型/必需字段/未知字段、引用、路径、Action ID、依赖图和目标冲突校验。依赖只能指向数组中较早的 Action；禁止环、重复 ID、同一 Page 的多次变更，以及与结构操作影响范围重叠的其他变更。任何一项不合法，则整份计划不执行、不创建 Assessment/FollowUp、不写 Wiki；Run 和失败事件仍记录明确错误。

### 3.2 Action 意图

首版 Action 类型（`input` 只接受表内列出的字段）：

| Tool 意图 | 必要输入 | 执行器负责的验证/副作用 |
|---|---|---|
| `create_page` | `path`、完整 Markdown `content`、非空 `source_refs` | 路径通过应用的规范化/安全校验、目标不存在且不与本计划其他创建/改名目标冲突；正文非空；来源引用属于当前运行；创建 Page 和初始 Revision。 |
| `update_page` | `page_ref`、`base_revision_ref`、完整 `content`、非空 `source_refs` | Page 必须存在且未归档，Page 和 Revision 引用必须来自本次上下文；提交时当前 Revision 仍匹配；创建完整新 Revision。 |
| `rename_page` | `page_ref`、`base_revision_ref`、`new_path` | 源 Page 必须存在且未归档，Page/Revision 引用来自本次上下文；新路径通过规范化校验、不同于原路径且无冲突；执行时重新发现全部已知入链并校验其基准 Revision，再更新链接；原路径保留为重定向/别名。 |
| `archive_page` | `page_ref`、`base_revision_ref` | Page 必须存在且未归档，Page/Revision 引用来自本次上下文且 Revision 仍匹配；软归档并保留历史/依据；正常列表/搜索隐藏，但原路径仍可直接访问并显示归档状态。 |
| `merge_pages` | `source_page_ref`、`source_base_revision_ref`、`target_page_ref`、`target_base_revision_ref`、完整 `content`、非空 `source_refs` | 源/目标必须是不同、存在且未归档的主题页；文档页不参与合并；两者引用来自本次上下文且 Revision 仍匹配；执行时重算所有指向源 Page 的已知入链并校验其 Revision；整合内容/依据、更新入链、软归档源 Page 并保留旧路径重定向与历史。 |

数组顺序就是执行顺序；`depends_on` 进一步声明失败传播关系，前置 Action 未成功时依赖 Action 标为 `blocked`，无依赖 Action 可继续。执行前重新检查所有前置条件，不能只信任 LLM 上下文。Tool 成功后返回真实结果（Revision、路径、更新链接数量等），由 Go 流程持久化；模型不能指定最终 ID。若 Rename/Merge 会影响计划中其他 Action 的目标或链接范围，整份计划在执行前判为冲突，不尝试猜测执行顺序。

### 3.3 Tools 清单

- 读取：`ReadSourceSnapshot`、`ListPages`、`SearchPages`、`ReadPage`。
- 写入：`CreatePage`、`UpdatePage`、`RenamePage`、`ArchivePage`、`MergePages`。
- 未决事项：`CreateFollowUp`、`UpdateFollowUp`。
- UI 中的 Markdown 编辑也调用 `UpdatePage`，以共享修订校验和事件记录。
- 搜索在 POC 由固定 Go 流程调用；同一 `SearchPages` Tool 可在未来由 Runtime 调用。
- 不提供通用 `write_file(path, content)` Tool。

## 4. 运行与提交/恢复流程

### 4.1 来源摄入运行

1. **接收与校验：** 校验扩展名、大小和非空内容；由用户显式选择新增 Source 或为既有 Source 添加版本。
2. **快照与去重：** 计算内容哈希。同一 Source 身份下，只要相同快照已有版本（无论其 Run 已排队、运行中、已完成或失败），新提交都不再创建 SourceVersion 或调用 LLM，而创建关联既有版本的 `skipped_duplicate` Run 和事件。不同 Source 的同哈希内容不去重。
3. **持久化：** 新快照先写入同一数据目录的临时文件并校验哈希，再与 SourceVersion、`queued` Run 一起提交；只有数据库提交成功后才允许 Worker 读取。若进程在文件和数据库提交之间中断，启动恢复必须清理可确认无引用的临时/孤立快照，且不得留下可领取但无快照的 Run。
4. **领取运行：** 单 Worker 将 Run 标为 `running`。进程中断留下的运行可明确标成失败/待人工重试，不静默丢弃。
5. **同步文档页：** 按 R1 为本次来源创建或更新文档页（元数据、快照链接；摘要可选），不判断主题边界；该步骤是确定性的，不依赖 LLM。
6. **准备上下文：** 应用读取不可变来源快照，以本地关键词搜索选出候选 Page；捕获这些 Page 的路径、内容和基准 Revision。应用负责检索，不让 LLM 扫描整个库。
7. **生成计划：** 单次 LLM 调用返回 `analysis` 和有序 `actions`。
8. **校验并记录计划：** 按 3.1 校验整个响应。校验通过后，持久化 Assessment、用于本次 Run 恢复的 FollowUp 候选及全部 `planned` Action，再开始执行；候选只有在本轮结束确认仍需后续行动/决策时才创建为 FollowUp。校验失败则不产生这些记录。
9. **执行动作：** 按序调用领域 Tools。每个 Action 在执行前重验自己的 expected revisions 和运行时前置条件；每次成功提交后立即持久化 Revision、Action 结果和事件，不能等整轮结束才写。
10. **校验实际结果：** 验证目标路径、正文哈希、修订、来源引用和链接更新与 Tool 结果一致。结果校验失败时，该 Action 不得标为成功；依赖项阻断，其他独立 Action 可继续。
11. **记录并结束：** 将符合持久化条件的 FollowUp 候选创建为 FollowUp，刷新/重建 FollowUpIndex；最后根据所有 Action 终态更新 Run 并展示结果。任何已成功 Action 的 Revision 和事件均保留。

### 4.2 普通 Page 写入

- 文档页由摄入自动创建/更新，不判断主题边界；主题页只按独立来源阈值或用户显式请求创建。
- `CreatePage` 要求目标路径不存在。
- `UpdatePage` 使用完整新正文形成新 Revision，并要求目标的 expected revision 与当前 Revision 一致。
- 改名是移动并保留旧路径重定向/别名；文档页不参与合并。
- 人工编辑同样产生 PageRevision，但不自动触发新的 LLM Run。
- 若 LLM 分析期间目标 Page 被人工或其他 Run 修改，拒绝旧基准写入；为冲突建立 FollowUp，其他无冲突 Action 继续。

### 4.3 Page 提交日志与恢复

- 所有 Markdown Page 写入（Create/Update/人工编辑）和多 Page 结构操作都使用 SQLite `CommitJournal`；单页写入是单路径 journal，Rename/Merge 是多路径 journal。
- 先将新正文写入同一文件系统内的暂存文件并校验哈希；再持久化 journal（动作 ID、旧/新路径、基准 Revision/哈希、暂存文件、旧文件备份及状态）；之后替换目标文件，最后在 SQLite 事务中更新 Page/PageRevision/Action/Event 并将 journal 标为 `committed`。
- 文件替换或 SQLite 提交失败时，依据备份恢复该 Action 涉及的全部旧文件，并将 journal 标为 `rolled_back`、Action 标为 `failed`。若恢复本身失败，保留 journal 和备份、显式报告需要恢复，不得伪装成回滚成功；相关 Run 失败并阻止有依赖的动作。
- 启动恢复扫描未完成 journal：`committed` 只清理暂存/备份；未提交的恢复旧文件并将 Action 标为失败/可重试。没有 journal 的孤立暂存文件可清理；无法确认归属的文件不得自动删除。
- Wiki 文件、journal、SQLite 数据库和备份必须位于同一受管理的数据目录；原子替换的文件系统限制由实现验证。不得声称此流程覆盖磁盘损坏、外部程序绕过应用直接改文件等故障。

### 4.4 Rename/Merge 原子操作

1. 准备动作影响清单：源/目标 Page、全部已知入链 Page、各自当前 Revision。
2. 校验路径冲突、链接目标和全部基准 Revision；任一目标/内容归属/影响范围不明确则阻断动作并创建用户决策类 FollowUp。
3. 将所有新正文写入暂存区；在 SQLite 写入包含旧/新路径、基准/目标哈希、备份位置和动作 ID 的 `CommitJournal`。
4. 逐一替换受影响的 Markdown 文件；更新 Revision 和动作状态、追加事件，标记 journal 已提交。
5. 任一步失败则依据 journal 恢复该结构动作相关文件至原状；不可留下半改名/半合并状态。与该操作无依赖的其他 Action 可继续。
6. 进程重启时检查未完成 journal：已提交的完成清理；未提交的恢复旧文件并将 Action 标为失败/可重试。

路径是 Page 身份：重命名后新路径成为身份，已知内部链接更新，旧路径保留重定向/别名。单独软归档保留原路径直接访问；合并时源 Page 归档、保留重定向，入链改到目标。

### 4.5 错误分类与重试

| 情况 | 结果 |
|---|---|
| LLM 输出无法解析、结构无效或引用不存在 | 不执行任何 Action，不创建 Assessment/FollowUp；Run 标为失败，记录明确错误事件。 |
| Action 前置条件不满足（目标冲突、修订过期、范围不明确） | 该 Action 标为 `blocked`；生成具体 FollowUp；阻断依赖项，其他独立 Action 可继续。 |
| 文件/SQLite/API 等执行故障 | 当前 Action 的 journal 回滚后标为 `failed`；保留已成功提交的独立 Action；有效计划中的 Action 故障使 Run 标为 `partial`，有效计划生成前的运行级故障标为 `failed`；允许用户手动重试。 |
| 手动重试 Action | 只重试失败 Action；被阻断 Action 需先解决其前置条件再显式重试；不重放已成功 Action。重试前重新验证基准 Revision 和目标条件。条件变化时不复用旧动作覆盖现状，改建并发/决策 FollowUp，必要时以最新状态开启新 Run。 |
| Page 写入或结构操作期间文件/进程故障 | 用 `CommitJournal` 回滚该单个 Action；保持其他独立 Action 的结果；重启时按 journal 恢复并明确记录终态。回滚无法完成时保留 journal/备份并报告人工恢复，不得将 Run 伪报为已恢复。 |

Run 与 FollowUp 生命周期分离：主 Run 不等待用户决策。主 Run 在当前可执行工作结束后标记终态；用户启动 FollowUp 调查时新建一个关联 Run。

## 5. 验收样例

以下样例是验收意图；测试 fixture 可用虚构主题和资料，不依赖真实领域数据。

| # | 输入/前置条件 | 验收结果 |
|---|---|---|
| 1. 新资料补充既有主题 | 已有主题 Page 和来源 A；提交来源 B，新增互补信息 | Run 完成；创建或更新 B 的文档页；已有主题页更新而非另建，产生新 Revision 并关联 B 的 SourceVersion。 |
| 2. 同快照重复提交 | 对同一 Source 再次提交相同哈希 | 建立 `skipped_duplicate` Run 和事件；LLM 调用次数、Wiki Revision 数不增加。 |
| 3. 来源新版本与时间变化 | 为来源 A 添加新版本，内容改变一项有时间范围的信息 | 创建新 SourceVersion 并全量运行；当前 Page 表达适用期/变化，旧 Revision 和来源依据仍可追溯。 |
| 4. 证据分歧 | 新来源与现有主题页对同一主题给出不一致表述 | Assessment 记录双方关系/来源；主题页并列呈现差异，不静默选边；只有确有待决定/调查行动时才创建 FollowUp。 |
| 5. 结构前置条件不明 | 模型建议合并主题页，但目标 Page 不唯一或影响范围无法确定 | 不执行 Merge；文档页不参与合并；不改 Page/入链；生成用户决策类 FollowUp，Run 可结束而不等待。 |
| 6. Rename/Merge 原子提交 | 多个 Page 有入链，触发改名/合并；注入一个文件替换故障 | 成功时所有已知链接正确更新、旧路径保留重定向、源 Page 按策略归档、日志记录结果；故障时该结构动作涉及文件全部恢复为旧状态。 |
| 7. 并发人工编辑 | LLM 分析后、UpdatePage 提交前用户保存了新 Revision | expected revision 校验失败；不覆盖人工内容；为受影响 Page 创建 FollowUp，其他独立动作可完成。 |
| 8. 计划/动作失败 | LLM 输出不合法；另一个运行有两个独立 Action，其中一项失败 | 不合法计划零写入并失败；独立 Action 部分成功时保留已提交 Revision，Run 为 `partial`，失败动作可手动重试。 |
| 9. 未决事项调查 | 打开一项可行动 FollowUp，补充指导并启动定向调查 | 创建关联新 Run；过程和处理状态追加进日志；调查结果可更新 Page 或继续保持待决；索引自动更新。 |
| 10. 页面与对话体验 | 用户网页内编辑 Markdown 并提交；随后进行只读问答 | 编辑生成 Revision 和日志事件但不自动启动 LLM；问答基于 Wiki 内容并返回 Page/来源链接，不改写 Wiki。 |

## 6. UI POC 流程重点

采用搜索优先的信息架构，不使用常驻三栏工作台。高频动作（找、读）占据主区域，低频动作（Run 日志、来源追溯）收进状态入口。

- **首页（`/`）：** 搜索框兼提问入口。输入时即时返回 Page 命中；`⌘Enter` 或点击 Ask 进入问答线程。空态显示“继续阅读”、收件箱摘要和全页索引入口。
- **阅读页（`/pages/{slug}`）：** 正文优先，目录在宽屏侧栏、窄屏收进浮层；页尾显示来源依据、相关 Page 和“就本页提问”。
- **问答线程（`/threads/{id}`）：** 左侧为线程列表，右侧为消息流；回答内联 Page 引用，支持连续追问和流式输出。答案只读，不改写 Wiki。
- **收件箱（`/inbox`）：** 未决事项、冲突和失败 Run 的待处理队列，按类型筛选；详情中可 Investigate / Resolve / Defer / Dismiss。
- **全局入口：** 顶栏提供“添加资料”和收件箱徽标；文件可拖放到任意页面；Run 与事件通过状态芯片打开活动抽屉查看。
- **编辑：** 阅读页内切换 Markdown 编辑，保存生成 Revision 与事件，不自动触发 LLM。

桌面线框见[设计图（draw.io）](./diagrams/llm-wiki-design.drawio)的“首页 / 问答线程 / 阅读页 / 收件箱 / 移动端”页。

UI POC 使用固定 Go 编排及上述 Tools；该实现顺序不从 MVP 总范围中移除后续功能。

## 7. 尚留实现阶段的工程选择

这些不改变产品范围或本契约的外部行为，可在编码时由工程实现并经测试确认：

- SQLite 的具体表/索引命名和迁移方式。
- 单 Worker 的启动、停止与中断运行恢复细节。
- Markdown 内部链接语法解析器的具体实现；至少支持应用生成的内部链接，重命名/合并前无法识别的内部链接必须阻断操作并显式报告。
- 文件暂存目录、备份清理策略和 Windows 文件替换细节。
- 页面路径 slug 规范化、大小上限和 LLM prompt 的具体措辞。
