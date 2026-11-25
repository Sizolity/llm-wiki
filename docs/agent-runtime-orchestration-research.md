# LLM Wiki 的 Agent 运行时与编排模式调查

**日期：** 2026-11-25  
**目的：** 在继续实现 MVP 前，厘清“工作流、Agent、运行时、skills/tools、持久化执行”各自解决的问题，并调查知识库持续维护类任务可借鉴的业内做法。  
**范围说明：** 本文以公开的官方文档和工程文章为依据。不同框架术语并不完全统一；本文给出可用于本项目讨论的分层词汇，不宣称存在一种适用于所有产品的唯一标准架构。

## 1. 结论摘要

这不是“工作流”与“Agent 运行框架”之间的二选一。它们通常处于不同层次：

- **持久化执行/任务运行时（durable execution / job runtime）**负责运行生命周期：排队、运行、暂停、恢复、超时、取消、重试、状态与事件记录。
- **工作流编排（workflow orchestration）**负责把业务不变量和确定性步骤组织起来，例如快照、基准版本读取、校验、提交和审计。
- **Agent loop / Agent harness**负责任务内部需要动态判断的部分：读哪些上下文、使用哪些领域工具、何时继续调查、何时提交结构化结果或停止。
- **Tools、skills 和 prompts**分别是受控能力、可复用的任务知识/指令，以及运行时输入的一部分；它们不是持久化队列或执行引擎本身。

适合 LLM Wiki 的候选描述是：

> **事件驱动的持久化维护运行时，内部运行有界 Agent loop；确定性应用服务负责校验并提交 LLM 提出的维护动作。**

更简短地说，可以称为 **durable agentic maintenance runtime**，或 **hybrid workflow–agent orchestration**。后一个是描述性的架构称呼，不是某个统一标准产品名。

长期运行不必意味着启动一个永不停止、自行循环的 Agent 进程。更可靠、也更易观测的模型通常是：事件创建持久化的维护运行；worker 执行有限的一次运行；需要等待用户或重试时保存状态并暂停；之后通过同一运行或关联的新运行继续。

## 2. 术语与架构层次

### 2.1 Workflow 与 Agentic system

Anthropic 将 **workflow** 描述为由预先定义的代码路径编排 LLM 与工具；**agent** 则由 LLM 动态决定过程和工具使用。两者都属于 agentic systems。Workflow 更可预测；Agent 更适合需要模型动态决策的任务，但会增加延迟、费用和控制难度。Anthropic 建议使用满足需求的最简单方案，不应为了“用 Agent”而引入不必要的自主性。

这意味着“业务越多，流程图就必然无限膨胀”并非 workflow 的定义性问题。常见风险来自把所有领域规则、分支和异常塞进一个不可拆分的巨大流程实现。可维护性可通过小型可复用步骤、清晰领域服务和显式状态管理改善；需要动态判断的部分也不必硬编码成穷举分支。

### 2.2 持久化执行与 Agent runtime

**Agent runtime**通常描述驱动模型调用、工具执行、循环/交接和输出处理的执行环境。单次 `run` 可以执行完就退出；runtime 本身不一定提供跨进程持久化、失败恢复、定时器或可靠重试。

**Durable execution**描述在进程中断、worker 重启或任务等待外部输入后，工作仍能从持久化状态继续的能力。Temporal 将 Workflow Execution 的事件历史作为恢复依据，并将外部 I/O、LLM 调用和数据库操作放入 Activities；LangGraph 用 checkpointer 保存图/线程状态，并支持暂停、等待输入及恢复。

因此，“Agent 能跨多轮聊天记住上下文”与“正在执行的维护任务可在应用重启后继续”是两种不同的持久化需求：

- 对话历史/会话状态：服务交互连续性。
- 运行 checkpoint / job state：维护事务的执行连续性。
- Wiki/source 数据：产品领域的长期事实来源。

不要用对话 session 或向量记忆代替运行记录和 Wiki 修订。

### 2.3 Tools、skills 与 prompts

- **Tool**：Agent 可以调用的、具有明确输入/输出契约的操作能力，例如搜索 Page、读取来源快照、提交经过校验的页面更新。
- **Skill**：可加载的任务指令、知识、流程提示或工具使用约定；它帮助 Agent 知道如何工作，但本身不提供队列持久化、事务保证或权限隔离。
- **Prompt/instructions**：单次或特定 Agent 的行为约束和目标；不应承载所有业务状态的唯一副本。
- **Policy/guard**：应用层规则，校验操作是否被允许、目标版本是否仍有效、修改是否满足前置条件。

Claude Agent SDK 的文档展示了把 agent loop、工具、权限、hooks、subagents、MCP、sessions、skills 等能力放在运行环境周围；OpenAI Agents SDK 则清楚展示 Agent runner 的循环：调用模型，识别最终输出、工具调用或 handoff，再继续运行。这些能力说明“运行框架 + tools/skills”是成熟实现中的一层，但不能据此推断该框架就自动成为可靠的业务任务引擎。

## 3. 业界资料呈现的共同做法

### 3.1 从低复杂度开始，不默认多 Agent

Anthropic 的 Agentic Systems 文章区分固定工作流和动态 Agent，并建议从最简单方案开始。Microsoft Azure Architecture Center 的 Agent orchestration 指南同样把架构复杂度分成直接模型调用、带工具的单 Agent、多 Agent 编排，建议采用能可靠满足要求的最低复杂度；多 Agent 会引入额外协调、延迟、成本和故障模式。

结论：LLM Wiki 首版没有证据需要多个常驻 Agent 互相协商。一个维护 Agent/Agent loop 加上按需启动的专门调查运行，足以验证核心场景。

### 3.2 把执行状态与长期知识分开

LangGraph 区分：

- checkpointer：单个 thread/run 的状态快照，用于对话连续性、人工介入和故障恢复；
- store：跨 thread 的应用级长期数据，例如事实、偏好和共享知识。

这是很有用的概念分层。LLM Wiki 的 Wiki Page、来源快照和修订历史是知识库事实；run checkpoint 是“这次维护做到哪了”；未决事项是本轮结束后仍要处理的产品领域对象。三者可能由同一个 SQLite 数据库或存储服务承载，但语义不能合并。

### 3.3 Durable workflow 将不确定的外部工作与确定性状态管理分层

Temporal 将 Workflow 用于可恢复的执行编排，将外部 I/O、LLM 调用、数据库查询和文件操作放入 Activities。活动应尽可能幂等；失败可按策略重试，较大的任务拆成更小的活动以便恢复和重试。

对 LLM Wiki 的启示不是必须采用 Temporal，而是：模型调用是有成本且可能失败的外部副作用；不能假设应用进程一直活着，也不应把它和文件写入揉成一个无法恢复的大函数。可以用一个轻量本地任务表实现 MVP 所需的最小持久化运行语义，再在需要时换成更强的 durable execution engine。

### 3.4 人工介入应是可暂停/恢复的运行语义

LangGraph 的 interrupt 会保存当前执行状态，等待外部输入后通过同一个 thread ID 恢复。OpenAI Agents SDK 也展示可以从 paused run state 继续执行。由此可把“需要用户决策”理解为明确的暂停点或结束本次运行并创建未决事项，而不是让 HTTP 请求等待，也不是让某个常驻 Agent 无限轮询。

LLM Wiki 已定义的未决事项还有独立领域意义：本轮运行可以结束，而问题仍保持待处理；用户之后可以启动定向调查，形成一个与该事项关联的新维护运行。

### 3.5 动态 Agent 适合开放式调查，不代表所有步骤都应动态化

固定步骤适合稳定、可校验、必须一致的行为；动态工具选择适合资料复杂、影响范围未知的调查。Anthropic 将 prompt chaining、routing、parallelization、orchestrator-workers、evaluator-optimizer 和 agent loop 作为不同的组合模式，而不是要求一套庞大固定流程覆盖所有任务。

据此，LLM Wiki 可把“读上下文、发现相关 Page、判断贡献关系、提出维护动作”交给受约束的 Agent loop；把来源快照创建、版本比较基准、输入校验、并发版本保护、实际写入、修订/日志追加交给确定性应用服务。

## 4. 候选模式比较

| 模式 | 优点 | 主要风险 | 对 LLM Wiki 的适配 |
|---|---|---|---|
| 大型静态业务工作流 | 路径和审计清晰；适用于固定步骤 | 把所有内容类型、异常、领域规则塞进流程后难以维护；动态调查容易变成分支爆炸 | 不宜作为唯一业务逻辑容器 |
| 单个完全自主、持续循环的 Agent | 处理路径灵活；新增工具/知识后可扩展 | 难以预测停止条件、成本和副作用；进程状态、失败恢复、重复执行与审计需要额外补建；Agent 可能漂移目标 | 不建议作为唯一运行内核 |
| 多 Agent 固定团队/群聊 | 可并行专业分工、独立检查 | 协调、上下文、成本、延迟和部分失败复杂度提高；MVP 的必要性不足 | 留作后续专项任务模式 |
| **持久化任务运行时 + 有界 Agent loop + 确定性提交层** | 运行生命周期可追踪；动态判断保留；副作用可验证、可幂等处理；skills/tools 可扩展 | 需要明确结构化输出、任务状态和能力边界 | **推荐作为候选基线** |

动态工作流（例如运行时根据任务生成子任务/协调子 Agent）也是一种新兴模式，适合开放式研究、批量审查、并行验证等复杂高价值任务。Anthropic 的相关工程文章也指出它成本较高，最适合复杂、结构化或大量并行场景。它不应默认成为每份来源摄入的主流程。

## 5. 建议用于本项目的名词

建议在概念和实现中使用以下词汇，避免把“Agent”一词同时用来指运行进程、业务任务和持久化状态：

| 名词 | 本项目中的含义 |
|---|---|
| **Maintenance Event** | 来源版本新增、人工发起调查等领域触发事实 |
| **Maintenance Run** | 一次持久化执行实例，有输入、范围、策略版本、进度、结果和关联记录 |
| **Run State / Checkpoint** | 某个运行可恢复的执行状态，不等同于知识内容 |
| **Agent Loop** | 在单次运行内，模型基于上下文选择领域工具、观察结果并迭代，直到给出结构化提案或停止 |
| **Maintenance Proposal** | LLM 提出的创建/更新/重命名/归档/合并等结构化意图，尚未等于已提交的事实 |
| **Application/Commit Service** | 校验权限、目标版本、路径、链接影响及幂等性后实际提交动作 |
| **Follow-up Item** | 本轮结束后仍需具体调查、用户决策或维护动作的领域事项 |
| **Skill** | 可版本化加载的领域工作指引；不承担运行状态和数据库真相 |
| **Tool** | 暴露给 Agent 的有限领域操作接口；不是任意文件系统权限的同义词 |

整体可以称为 **事件驱动、可恢复的 Agentic Maintenance Runtime**。需要强调的是，这个组合名称是本项目的架构描述；业界更常分别使用 durable execution、workflow orchestration、agent loop/harness、tool calling 等术语。

## 6. 对已确认 MVP 的建议映射

这里是对 [MVP 范围](./llm-wiki-mvp-scope.md)的实现映射，不改变其产品范围：

1. **事件入口：** 新来源或来源新版本提交后，先持久化来源快照和一个 queued Maintenance Run，再向用户返回运行入口。
2. **Runtime：** 单 worker 从 SQLite 领取运行；采用明确的运行状态、租约/处理中恢复策略及用户手动重试。MVP 不需要分布式队列或常驻多 Agent。
3. **Run context：** 固定该运行读取的来源快照 ID 和开始分析时各目标 Page 的 revision/hash；避免运行中悄悄切换输入基准。
4. **Agent loop：** 以有限工具集读取来源、搜索/读取 Page、查看关系并形成维护提案；限制最大迭代/模型调用，保留错误和结构化结果。
5. **领域指引：** 将“文档页一源一页、主题页的独立来源阈值、来源贡献关系、分歧/时间变化处理、停止条件”等放在版本化的 skill/prompt 和验证规则中；可按任务类别加载，不建立一个不断累积的万能提示词。
6. **Proposal/commit 分离：** LLM 输出类型化提案；应用层验证路径安全、操作前置条件、基准 revision 和链接影响。验证成功后执行文件/SQLite 更新，并追加修订与维护日志；不满足条件时生成用户决策类 follow-up。
7. **独立恢复语义：** LLM/API 故障是 Run 的失败/重试；证据分歧是知识发现；仍需用户决定是 Follow-up；三者不能共用一个 status 字段。
8. **定向调查：** 用户从 follow-up 启动有界的研究 Run，并把结论作为候选提案/发现关联回原事项；调查不应在后台永久循环。

MVP 可以先使用 Go 中简单、显式的运行状态机和单 worker，不需要先引入一个庞大 Agent framework。后续当暂停/恢复、并发执行、超长任务、可靠重试等要求超过自建成本时，再评估 LangGraph、Temporal 或其他 durable runtime；它们是可比较的实现选项，不是本产品概念的组成部分。

## 7. 来源与进一步阅读

### Agent 与编排模式

- Anthropic, [Building effective agents](https://www.anthropic.com/research/building-effective-agents) — 区分 workflow 与 agent，给出常见组合模式并建议从简单方案开始。文章页面注明工具生态内容主要描述 2024 年经验，术语分类与原则可参考，具体工具现状需另核。
- Microsoft Azure Architecture Center, [AI agent orchestration patterns](https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/ai-agent-design-patterns) — 从直接模型调用、单 Agent 工具使用到多 Agent 编排的复杂度阶梯。
- Microsoft Semantic Kernel, [Agent orchestration](https://learn.microsoft.com/en-us/semantic-kernel/frameworks/agent/agent-orchestration/) — sequential、concurrent、handoff、group chat、magentic 等编排模式；文档指出其 orchestration 功能处于实验阶段（需留意随版本变化）。
- Anthropic, [A harness for every task: Dynamic workflows in Claude Code](https://claude.com/blog/a-harness-for-every-task-dynamic-workflows-in-claude-code) — 动态创建 task-specific harness 的实践及其适用复杂、高价值任务的边界。

### Runtime、状态与恢复

- LangChain, [LangGraph persistence](https://docs.langchain.com/oss/python/langgraph/persistence) — checkpointer（线程/运行状态）与 store（跨运行的应用长期数据）区分。
- LangChain, [LangGraph interrupts](https://docs.langchain.com/oss/python/langgraph/interrupts) — 持久化暂停，等待外部输入后恢复。
- Temporal, [Workflow](https://docs.temporal.io/workflows) — 通过事件历史恢复工作流状态，外部交互应由 Activities 执行。
- Temporal, [Activities](https://docs.temporal.io/activities) — 可重试、建议幂等的外部工作单元，包含 LLM 调用、数据库和文件 I/O 等用例。
- OpenAI Agents SDK, [Running agents](https://openai.github.io/openai-agents-python/running_agents/) — runner 的 model → tool/handoff → continue → final-output 循环。
- OpenAI Agents SDK, [Sessions](https://openai.github.io/openai-agents-python/sessions/) — 对话 session 的持久化历史、SQLite 实现和 run 恢复示例；该 session 概念不等同于知识库。
- Claude Agent SDK, [Overview](https://code.claude.com/docs/en/agent-sdk/overview) — Agent loop、工具、权限、hooks、subagents、MCP、sessions 和 skills 等运行环境能力。

### Wiki 后台维护

- MediaWiki, [Job queue](https://www.mediawiki.org/wiki/Manual:Job_queue) 与 [Domain events](https://www.mediawiki.org/wiki/Manual:Domain_events) — 变更事件与异步任务队列分工；事件监听和可重试后台工作的边界。更多细节见[Wiki 维护调查报告](./wiki-maintenance-research.md)。
