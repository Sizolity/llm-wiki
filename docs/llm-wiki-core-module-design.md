# LLM Wiki 核心业务模块设计

**状态：** 设计基线（经多轮对齐后定稿）；核心层已落地于 `internal/wiki/core`
**更新日期：** 2026-12-09
**范围：** 只设计核心业务模块。不含表现层、不含存储实现、不含运行与发布。

---

## 1. 这个模块是什么

它是 Wiki 的**核心业务逻辑**，以库的形式被其他模块调用。将来的 HTTP 层、CLI、维护运行时都只是它的消费者。

因此它：

- 不含 `net/http`、路由、模板、JSON 绑定
- 不含 SQL、Git、文件系统调用
- 不含"数据库是权威还是 Git 是权威"这类判断
- 不做来源版本管理、不做回收、不做任务调度

它唯一的职责是：**保证六个概念在任何调用路径下都遵守同一组不变量。**

### 1.1 设计原则

五条判据，后面所有取舍都以它们为准。

| # | 原则 | 具体含义 |
|---|---|---|
| P1 | **只允许两类东西** | 不可变的事实（修订）与可计算的结论（派生查询）。任何"为了以后方便"而存下来的状态，都是不稳定的来源 |
| P2 | **概念承载信息与行为** | 行为按概念性质给：聚合根给状态演进规则，值对象给语义判断，派生值不给行为 |
| P3 | **原子操作只做三件事** | 取/存、跨对象检查、委托给概念。**不构造内部状态、不读取内部字段** |
| P4 | **按变化频率分层** | 一处东西该放哪层，取决于它的变化频率，而不是它的实现有多复杂 |
| P5 | **要稳定且具体，不要通用** | 通用性体现在"不提及 Markdown、文件、SQL、HTTP"，不体现在"能适配任意知识库" |

P3 是让"业务行为"与"对象具体实现"解耦的关键，§9 会用代码对照说明。

---

## 2. 分层与依赖

### 2.1 三层

```text
        其他模块（HTTP、CLI、将来的维护运行时）
                     │  只导入 wiki/
                     ▼
        ┌──────────────────────────────────────────────┐
        │  wiki/                        编排 · 对外入口  │
        │    用例：Ingest · Rename · Edit                │
        │    派生：Inbox · CitationStatus · Sources …    │
        │    视图 · 错误 · SourceReader 端口             │
        ├──────────────────────────────────────────────┤
        │  internal/wiki/core/          核心业务逻辑     │
        │    六个概念 · 五条不变量                        │
        │    三个写入操作 · 三个读取操作                  │
        │    PageStore / Clock / IDs 端口                │
        └──────────────────────────────────────────────┘
                     ▲  实现 core 的端口
                     │
        internal/infra/wiki_store/     实体 ↔ 存储的转换
                     │
                     ▼
        internal/{db, fs, git, errs}   已有的 OS 边界
```

| 包 | 放什么 | 谁依赖它 | 变更影响 |
|---|---|---|---|
| `internal/wiki/core` | 概念载体、不变量、原子操作、`PageStore` | `wiki`、适配器 | 内部重构不影响任何消费者 |
| `wiki` | 用例顺序、派生查询、视图、错误 | 系统其他模块 | 需保持兼容 |
| `internal/infra/wiki_store` | 实体 ↔ 行/文件转换、身份解析、比较交换 | 只有装配代码 | 换存储技术只改这里 |

**`core` 与 `wiki` 都不导入项目内其他包**，连 `internal/errs` 也不导入——领域错误语义不应被 OS 边界的语义改写。

**为什么 `core` 不对外**：其他模块若直接调原子操作，"流程怎么拼"就会分散到系统各处；将来改流程要改所有调用点。`wiki` 是唯一入口，流程演进收敛在一个包里。

### 2.2 包名

| 路径 | 包名 | 理由 |
|---|---|---|
| `wiki/` | `wiki` | 对外包，消费者直接写 `wiki.PageView` |
| `internal/wiki/core/` | `core` | 避免出现两个都叫 `wiki` 的包，导入时无需别名 |
| `internal/infra/wiki_store/` | `wiki_store` | 适配器 |

**必须说明**：Go 的 `internal/` 只限制**模块外**导入，同模块内的包仍可导入 `internal/wiki/core`。所以"其他模块不直接依赖核心"**无法靠目录强制**，只能靠依赖检查工具拦截（`tools/layercheck` 一类：只允许 `wiki` 与适配器导入 `core`）。`wiki/` 与 `internal/wiki/` 的区分是辨识性与约定。

### 2.3 Go 的具体技术

**隐式接口是这件事在 Go 里成本很低的原因。** 适配器不需要声明"我实现了 `core.PageStore`"就能满足它。

```go
// internal/infra/wiki_store/store.go
package wiki_store

type Store struct {
    db    db.DB
    files fs.FS
    git   git.Git
}

// 编译期确认契约，避免运行时才发现少了一个方法。
var _ core.PageStore = (*Store)(nil)
```

代码规范（会写进 lint 要求）：

- **接口定义在需要它的包里**：`PageStore` 在 `core`，`SourceReader` 在 `wiki`。实现包不导出任何接口。
- **接口只描述需要什么**，不描述怎么存：端口里不出现 SQL、commit、事务、文件路径、锁。
- **接受接口、返回具体类型**：端口参数用接口，`New(...)` 返回 `*Core` / `*Wiki`。
- **接口保持小**：`PageStore` 4 个方法，`SourceReader` 2 个。
- **领域类型只出现在端口与 `core` 内**：适配器看不到视图类型，消费者看不到 `core` 的聚合内部。

---

## 3. 六个概念

### 3.1 载体与行为密度

六个概念是**高度抽象的对象**，都需要类型承载（即使不持久化），但**行为密度不同**——这一点必须尊重，否则会给值对象编造方法，或给它配一个"××Service"。

| 概念 | 载体形态 | 内部信息 | 行为 | 核心存储 |
|---|---|---|---|---|
| **Page** | 聚合根 | 身份、当前修订 | `Accepts`、`Revise`、`Move` | 是 |
| **Revision** | 不可变记录 | 地址、正文、引用、操作者、时间 | 无（由 Page 产出） | 是（随页面） |
| **Content** | 值对象 | 字节 | `Title`、`Relationships`、`RewriteLinks`、`Equal` | 随修订 |
| **Citation** | 值对象 + 集合语义 | 来源定位、摘要、页内锚点 | `NewCitation`、`State`、`Equal`、`With` | 随修订 |
| **Source** | 值对象 | 定位、摘要 | 无（比较由 `Citation.State` 承担） | **否** |
| **Relationship** | 派生值 | 起止页面、类型 | 无 | **否** |

**没有哪个概念是缺失的**，区别只在"是否落存储"与"是否由核心定义规则"。

### 3.2 结构

```go
// —— Page：聚合根 ——
type Page struct {
    ID      PageID
    Current Revision        // 只持有末端；历史由端口按需读取
}

// —— Revision：页面在某一时刻的完整状态 ——
type Revision struct {
    ID        RevisionID
    PageID    PageID
    Number    int           // 只增
    Path      Path          // 该时刻的地址
    Content   Content
    Citations Citations
    Cause     Cause
    CreatedAt time.Time
}

// —— Content：字节 + 语义 ——
type Content struct{ body, digest string }

// —— Citation：一次「依据使用」 ——
type Citation struct {
    Source Source   // 定位 + 当时摘要；摘要可为空（未记录确切字节）
    Anchor string   // 可选：页内被支持的位置
}
type Citations []Citation

// —— Source：本地材料的确切字节状态（核心不保管字节） ——
type Source struct {
    Locator string
    Digest  string
}

// —— Relationship：由正文派生 ——
type Relationship struct {
    From Path
    To   Path
    Kind RelationKind
}

// —— Cause：谁改的 ——
type Cause struct{ Actor Actor }   // user / llm
```

三项刻意的删除，各有理由：

| 删除 | 理由 |
|---|---|
| `Page.Paths`（历史地址） | 地址进了修订，地址历史是修订历史的投影。两个历史并存必然互相矛盾 |
| `Page.State`（active/archived） | 归档是"移动到归档前缀"，是一次修订，不是状态字段；核心不知道前缀含义（§5） |
| `Page.Origin`（创建来源） | 等于首个修订的 `Cause.Actor`，可算不存 |

### 3.3 行为

```go
// —— 地址 ——

// ParsePath 校验并构造一个页面地址：拒绝空段、"." / ".."、控制字符、
// 以及 \ < > : " | ? * 等在磁盘上有歧义的字符。
func ParsePath(raw string) (Path, error)

// —— Page ——

// NewPage 建立一个还没有任何修订的页面。
// 校验地址与身份；此时页面还不能被读取。
func NewPage(id PageID, path Path) (*Page, error)

// Accepts 报告基准修订是否仍是当前修订。
// 写入前用它判断是否发生了"读到旧版本再写入"。
func (p *Page) Accepts(base RevisionID) bool

// Revise 应用新的正文与引用集合，追加一个修订。
// 仅当正文摘要与引用集合都未变时报告 changed=false。
func (p *Page) Revise(id RevisionID, content Content, cites Citations,
    cause Cause, at time.Time) (Revision, bool, error)

// Move 追加一个地址不同的修订，正文与引用保持不变。
func (p *Page) Move(id RevisionID, to Path, cause Cause, at time.Time) (Revision, error)

// —— Content ——

func NewContent(body string) Content
func (c Content) Body() string
func (c Content) Digest() string
func (c Content) Title() string
func (c Content) Equal(other Content) bool
func (c Content) Relationships(from Path) []Relationship
func (c Content) RewriteLinks(from, to Path) (Content, bool)

// —— Citation ——

// NewCitation 构造一条引用。locator 必须非空且是安全的相对路径；
// digest 可以是空字符串（表示写入时来源不可用，只指认了文件）。
// 摘要在写入时必须来自系统读取，不接受外部传入的任意值。
func NewCitation(locator, digest, anchor string) (Citation, error)

// State 报告这份引用相对当前来源是否仍然成立。
// 摘要为空 → CitationUnrecorded；current 为 nil 或指向另一份材料 → CitationMissing；
// 摘要一致 → CitationIntact；有差异 → CitationChanged。
// 只有这一个入口，避免"自己比摘要"式的第二套判断。
func (c Citation) State(current *Source) CitationState

func (c Citations) Equal(other Citations) bool
func (c Citations) Normalize() Citations
func (c Citations) With(cite Citation) Citations
// —— Source ——

// Addresses 从修订历史还原页面用过的地址，最新在前，当前地址在首位。
// 地址历史是修订历史的投影，因此不需要单独存储。
func Addresses(revisions []Revision) []Path
```

创建也走 `Revise`（`Number` 从 0 开始），因此不存在绕过 R3 的第二条写入路径。

### 3.4 值语义

**Content 的身份就是内容摘要。**

```go
func NewContent(body string) Content {
    normalized := normalizeBody(body)          // CRLF→LF、去行尾空格、单尾换行
    sum := sha256.Sum256([]byte(normalized))
    return Content{body: normalized, digest: hex.EncodeToString(sum[:])}
}
```

两个 Content 相等当且仅当摘要相同，因此"这段内容变了没有"是一次比较，而不是一个需要维护的脏标记。

**Citation 是集合**：顺序与重复无意义。

```go
type Citations []Citation

func (c Citations) Equal(other Citations) bool   // 归一化后逐项比较
func (c Citations) With(cite Citation) Citations // 追加一条，去重，不改接收者
```

**Relationship 由正文派生，不落库**：

```go
func (c Content) Relationships(from Path) []Relationship {
    // MVP 认两种语法：[[path]] 与 [text](path.md#anchor)
    // 返回去重后的有向边；目标不必存在（悬空链接合法）
}
```

链接语法必须只有一份定义——改名时的链接改写与图查询都调它，否则两处会分叉。

**关系只有一种类型。** MVP 的 `Kind` 只有一个取值 `link`；不区分"正文链接"与"嵌入"，因为嵌入会改变模型的性质（见 §6.5）。字段存在只是为了将来加类型时不改调用方签名。

---

## 4. 什么必须记住，什么必须计算

| 概念 | 必须存储 | 由计算得出 |
|---|---|---|
| Page | 身份、当前修订 | — |
| Revision | 地址、正文、引用、操作者、时间、序号 | — |
| Content | 正文字节 | 摘要、标题、链接、关系 |
| Citation | 来源定位、摘要、锚点 | — |
| Source | **不存**（只读本地目录） | 摘要（读取时算） |
| Relationship | **不存** | 从全部正文求和 |

四条派生结论，每条都消灭一类不一致：

| 派生什么 | 消灭的问题 |
|---|---|
| 摘要从字节算 | 不存在"内容与摘要不一致" |
| 标题从正文算 | 不存在"标题字段与正文不符" |
| 地址历史从修订算 | 不存在"两个历史互相矛盾" |
| 关系从正文算 | 不存在"链接图与正文不同步" |
| 漂移状态从摘要比 | 不存在"失效标记忘了更新" |

---

## 5. 地址与生命周期

### 5.1 地址在修订里

```go
type Revision struct {
    ...
    Path Path       // 该时刻的地址
}
```

由此得到一条统一规则：

> **页面任何一个可观察状态变了，就是一次新修订。** 改正文是，改引用是，改地址也是。

这正是 R3 已有的"只改引用也产生新修订"的推广，不是新规则。

| 业务动作 | 操作 | 说明 |
|---|---|---|
| 改内容 | `RevisePage` | 地址不变 |
| 只改引用 | `RevisePage` | 正文原样传回 |
| 改名 / 换命名空间 | `MovePage` | 追加一个地址不同的修订 |
| 归档 | `MovePage` 到归档前缀 | 核心不知道前缀含义 |
| 发布 / 恢复 | `MovePage` 移回来 | 同一个操作 |
| 撤销 / 回退 | `RevisePage`（用旧正文） | 不需要专门的回退操作 |

六个分属不同层的动作，落到两个操作上。

### 5.2 地址永久归属

> **一个地址一旦被某个页面使用过，就永久属于它。其他页面不能创建或移动到该地址。**

理由：若新页面能接管旧地址，所有指向旧地址的链接会**静默指向另一个页面**——比死链更糟，因为它改变了链接的含义。

三个直接结果：

| 结果 | 说明 |
|---|---|
| 旧地址始终可解析 | `ReadPage("old-name")` 返回同一个页面；重定向无需单独表 |
| 不需要"曾经用过就不能再用"的回收策略 | 因为根本不回收 |
| 跨页流程允许部分完成 | 改名后即便链接还没改完，导航仍然正确 |

**实现方式**：检查"地址是否被占用"就是调 `PageStore.Load(该地址)`——它的契约包含"跟随历史地址"。所以核心不需要额外的占用查询，也不需要 Page 持有历史地址集合。

### 5.3 没有删除

R4：不提供物理删除。产品上的"删除"映射到"移动到归档前缀"。

能删掉的页面等于让 R1/R3 在事后失效。真正销毁数据是运维动作（移除工作区），不属于业务操作。

---

## 6. 来源与引用

### 6.1 定位：来源是核心概念，不是核心的基础数据

LLM Wiki 的产品前提是**用户把材料放在本机、系统只读不改**。因此：

> **字节由文件系统保管，系统不是它的主人。** 核心要记住的不是字节，而是"这一版依据了哪个确切字节状态"。

判据只有一条：**核心不变式是否要求"源"的身份被守护。**

| R1 依据可追溯 | 只要求"能指认到确切的字节状态"——摘要足够，不需要身份 |
|---|---|
| 同一来源被多次引用需一致性维护 | 同一份字节同一个摘要，天然唯一 |
| 来源可信度变化触发复核 | 没有可信度评级 |
| 来源失效需要修补 | 已捕获的快照不会失效——而这里根本没有快照 |

四条一条不成立，所以**不做版本管理、不复制字节、不建来源表**。

### 6.2 版本管理为什么不是核心特性

| 需求 | 需要版本对象吗 |
|---|---|
| 指认到确切的字节状态 | **不需要**，摘要就是那个指认 |
| 判断来源变了没有 | **不需要**，当时的摘要 vs 现在的摘要 |
| 浏览一份材料的历史 | 需要——但**用户的文件系统与版本控制已经提供了** |

系统再实现一遍版本历史，等于在用户的备份之外再造一个更弱的副本。而它的成本是五项：

| 成本 | 说明 |
|---|---|
| 一个新聚合 + 两套身份 | `Source` 与 `SourceVersion`，还要维护"当前版本" |
| 每次摄取要分类 | "这是新来源还是新版本？"——只能靠路径猜，猜错就接出一条假的版本链 |
| 回收问题 | 副本无引用后是否删除；删了可能毁掉证据 |
| Citation 变重 | 必须指向版本而非来源，否则旧修订随来源更新会"改变依据" |
| 备份范围扩大 | 用户要备份的不再是一个目录，而是目录 + 系统副本 |

**但它必须是可扩展的**：将来若要做，最小落点是一张追加表（`locator, digest, captured_at`），因为 `Citation` 已经同时带了定位与摘要——加表不改模型。

### 6.3 引用只做关联

Citation 只连接"某个修订"与"某份来源的某个字节状态"，**不做更复杂的关系映射**：

| 字段 | 是否保留 | 由谁产生 | 理由 |
|---|---|---|---|
| `Source.Locator` | **必须** | 系统（来自摄取路径） | 指认哪份材料 |
| `Source.Digest` | **必须**（可为空） | **系统计算**，不由 LLM 给出 | 指认确切字节状态 |
| `Anchor`（页内位置） | 保留，可空 | LLM 或人 | 需要判断"依据支持了哪一段" |
| 来源内定位（页码/段落） | **不做** | — | 本地文件按整份摄取，核心既不读也不校验，留着是空头承诺 |
| 被支持的原句 | **不做** | — | 可由 `Anchor` + 当时正文还原；且 LLM 生成的"哪句依据哪份"并不可靠 |

这张表也是"哪些能固定计算、哪些需要 LLM 参与"的分界：

- **机械字段**（定位、摘要）由系统产生，LLM 不参与，因此不可能写错
- **判断字段**（`Anchor`）由 LLM 或人给出，可以缺失，缺失不影响引用成立

推论：**LLM 只说"依据了哪个文件"，摘要由系统在写入时读出来。** 因此 `RevisePage` 接收的是构造好的 `Citation` 值，而不是几个字符串——摘要是可信的，不需要运行时格式校验。若写入时来源不可用，摘要留空，该引用以 `unrecorded` 状态存在（见 §6.4）。

### 6.4 漂移判断

```go
type CitationState string

const (
    CitationIntact      CitationState = "intact"       // 摘要一致
    CitationChanged     CitationState = "changed"      // 文件在，内容变了
    CitationMissing     CitationState = "missing"      // 文件不在了
    CitationUnrecorded  CitationState = "unrecorded"   // 写入时来源不可用，未记录摘要
)

// State 报告这份引用相对当前来源是否仍然成立。
func (c Citation) State(current *Source) CitationState
```

四种状态各自对应一个可行动的事实，"未记录摘要"必须单独存在——它表示**只指认了文件、没有指认字节**，可追溯性弱于其他三种。把它混进 `changed` 会让"内容变了"这个信号失真。

**规则在概念里，遍历在应用层。** 应用层列出页面、对每条引用问一次 `State`，得到徽标或"需要重新维护的页面"。核心的方法表不因为这件事增加。

写入时**不校验**引用的来源是否存在：LLM 的产出不应因为引用暂时取不到而整次失败。未解决的引用是可见的问题（`unrecorded` / `missing`），不是写入的硬错误。

### 6.5 嵌入为什么不在 MVP

"正文链接"与"嵌入"（transclusion）在渲染上差别很大，而这个差别会动摇模型：

| | 正文链接 | 嵌入 |
|---|---|---|
| 读页面 A 时 | 只看到 A 的正文 | 看到 A 的正文**加上 B 的当前内容** |
| A 的修订快照覆盖什么 | A 的完整呈现 | **只有 A 的正文**，呈现依赖 B 当前处于哪一版 |
| B 改名 / 归档 | A 里的链接失效或重定向 | A 的呈现内容随之改变 |

也就是说，**嵌入让一个页面的呈现依赖另一个页面的当前状态**，而我们的模型承诺"修订是完整快照"。要引入嵌入，必须同时接受一条新的声明：**快照只覆盖正文，渲染结果可随他页变化。**

MVP 不做嵌入，理由与"不做来源版本管理"同类：它带来的新不变量（呈现的可复现性）会牵动模型，而它并非当前的核心价值。字段 `Kind` 预留给它，但取值只有一个。

---

## 7. 不变量

| 不变量 | 落点 | 由什么保证 |
|---|---|---|
| **R1 依据可追溯** | `Citation.Source` 是定位 + 摘要 | 指认到确切字节状态，与来源后续变化无关 |
| **R2 身份稳定** | 地址永久归属；改名是一次修订 | 页面只有一条身份，旧地址始终解析到它 |
| **R3 修订不可变** | `Page.Revise` 是唯一写入路径 | 正文摘要**与**引用集合一起比较；只改引用也产生新修订 |
| **R4 不物理删除** | 没有删除操作 | 操作面本身不提供破坏性入口 |
| **R5 关系与引用分离** | `Relationship` 由正文派生；`Citation` 随修订冻结 | 关系可以重算，证据不能 |

R5 值得单独说明，因为容易混淆：

| | Relationship | Citation |
|---|---|---|
| 连接什么 | 页面 → 页面（内部） | 修订 → 外部载体 |
| 来源 | 从正文**推导** | 记录系统外的**事实** |
| 能否重建 | 能，逐字节一致 | **不能**，删了就永久丢失 |
| 存储 | 不存 | 必须存，随修订冻结 |

**删掉全部链接图，Wiki 仍然完整；删掉全部引用，Wiki 就变成没有依据的断言集合。**

---

## 8. 原子操作

### 8.1 清单

| 操作 | CRUD 语义 | 改变什么 | 前置条件 |
|---|---|---|---|
| `CreatePage` | 增 | 建立身份 + 首个修订 | 地址未被任何页面占用 |
| `RevisePage` | 改（表达为增） | 追加一个修订 | 页面存在、基准匹配 |
| `MovePage` | 改（表达为增） | 追加一个地址不同的修订 | 页面存在、基准匹配、新地址未被占用 |
| `ReadPage` | 查 | — | 地址存在（含历史地址） |
| `ReadRevisions` | 查 | — | 页面存在 |

**三个写入里没有一个是"覆写"**：都是追加。这是 R3 在操作层的直接体现。

核心**不提供"枚举全部页面"的操作**。它的三个写入都只需要"按地址取一个页面"，不需要扫全表；而枚举属于查询与遍历，见 §9.3。

### 8.2 为什么 CRUD 在这里退化

| CRUD | 本模型 |
|---|---|
| 增 | `CreatePage`（增身份）、`RevisePage`/`MovePage`（增状态） |
| 改 | **就是增**——"编辑不消灭历史，只增加历史" |
| 删 | **不存在**——R4，只有"移动到归档前缀"（也是增） |
| 查 | 三个读取操作 |

CRUD 依然是正确的语义词汇，但**操作单位是聚合根**，不是每个概念。若按字面理解成"六个概念 × 四个动作"，会得到一层数据访问代码：`Content.Update()`、`Citation.Delete()` 这类方法没有语义，还会让规则重新散落。

### 8.3 硬约束：原子操作只做三件事

> 1. 通过端口**取出 / 存回**载体
> 2. **跨对象的检查**（用载体的行为去问，而不是读字段）
> 3. **委托**给载体完成状态变化
>
> **不许构造内部状态，不许读取内部字段。**

对照一下差别：

```go
// ✗ 错：操作了解对象内部，自己拼装状态
rev := Revision{
    ID: ids.New("rev"), PageID: page.ID, Number: page.Current.Number + 1,
    Path: page.Current.Path, Content: NewContent(in.Body),
    Citations: normalize(in.Citations), Cause: cause, CreatedAt: now,
}
page.Current = rev
```

```go
// ✓ 对：操作只表达意图，载体自己决定怎么变
rev, changed, err := page.Revise(ids.New("rev"), NewContent(in.Body), cites, cause, now)
```

第二种写法下，`Revision` 的内部布局变化**只影响 `Page.Revise` 一处**；字段增删不会波及任何操作。

为什么还需要第 2 条（跨对象检查）：有一类约束**不属于任何单个对象**——"地址唯一"就是，单个页面不知道自己之外有没有别的页面。这类检查只能由操作做，但它依然是**用行为问**：

```go
func (c *Core) MovePage(ctx context.Context, in MovePageInput) (Page, error) {
    page, err := c.pages.Load(ctx, in.From)                 // 取出
    if err != nil {
        return Page{}, err
    }
    if !page.Accepts(in.Base) {                             // 问行为
        return Page{}, ErrStale
    }
    // 地址归属：交给端口契约（Load 跟随历史地址）。
    // 命中的若是本页自己，说明是移回自己的旧地址，允许。
    switch owner, err := c.pages.Load(ctx, in.To); {
    case err == nil && owner.ID != page.ID:
        return Page{}, ErrPathTaken
    case err != nil && !errors.Is(err, ErrNotFound):
        return Page{}, err
    }
    if _, err := page.Move(c.ids.New("rev"), in.To, in.Cause, c.clock.Now()); err != nil {  // 委托
        return Page{}, err
    }
    if err := c.pages.Save(ctx, page, in.Base); err != nil {  // 存回
        return Page{}, err
    }
    return *page, nil
}
```

整段代码没有一处读 `page.Current.Content`，没有一处构造 `Revision`。它只问了三句话：**你还认这个基准吗？这个地址有人占吗？请你移动。**

### 8.4 签名

```go
package core

type Core struct{ /* 端口未导出 */ }

func New(pages PageStore, clock Clock, ids IDs) *Core

// —— 写入（3） ——
func (c *Core) CreatePage(ctx context.Context, in CreatePageInput) (Page, error)
func (c *Core) RevisePage(ctx context.Context, in RevisePageInput) (Page, error)
func (c *Core) MovePage(ctx context.Context, in MovePageInput) (Page, error)

// —— 读取（2） ——
func (c *Core) ReadPage(ctx context.Context, path string) (Page, error)
func (c *Core) ReadRevisions(ctx context.Context, path string) ([]Revision, error)
```

```go
type CreatePageInput struct {
    Path      string
    Body      string
    Citations []Citation    // 必须显式提供：nil 报错，空切片表示明确没有依据
    Cause     Cause
}

type RevisePageInput struct {
    Path      string
    Base      string        // 调用方读到的修订 ID
    Body      string
    Citations []Citation    // 同上
    Cause     Cause
}

type MovePageInput struct {
    From  string
    To    string
    Base  string
    Cause Cause
}
```

两条输入约定，都是为了消除脚枪：

| 约定 | 防止什么 |
|---|---|
| `Citations` 为 `nil` 时**报错**，空切片才表示"明确没有依据" | 只改正文时忘了带回引用 → **静默清空全部依据** |
| 地址不在 `RevisePageInput` 里，改名必须走 `MovePage` | 调用方手里是改名前的快照时，**把页面移回旧地址** |

`Citations` 是**构造好的值**而非字符串：摘要只能来自系统读取，见 §6.3。

`Base` 不是可选项：它让"读到旧版本再写入"在类型层面无法被忘记。

---

## 9. 应用层（`wiki/`）

### 9.1 职责

| 类型 | 内容 |
|---|---|
| **用例（顺序）** | `Ingest`、`Rename`、`Edit`：把原子操作按顺序拼接，决定失败后如何继续 |
| **派生查询（遍历）** | `Inbox`、`CitationStatus`、`Sources`、`ReadSource`、`Links`、`Backlinks` |
| **视图** | `PageView`、`RevisionView`、`SourceStatus`、`Inbox`、`LinkView` … |
| **错误** | 从 `core` 归一化后对外暴露的哨兵与 `InvalidError` |
| **端口** | `SourceReader` |

内部按用例分文件（`ingest.go`、`rename.go`、`inbox.go`），**不拆子包**——否则消费者要分别导入多个包，"唯一入口"就破了。

### 9.2 规则 vs 遍历

这是应用层与核心的分界：

| | 内容 | 归属 |
|---|---|---|
| **规则** | 哪些组合合法、哪些必须被拒绝 | **核心**（写成概念的行为） |
| **遍历** | 扫描、连接、分组、排序、判断"下一步" | **应用层** |

两个例子：

| 事例 | 归属 | 若放错会怎样 |
|---|---|---|
| 正文相同但引用不同 → 必须产生新修订 | **核心** | 放应用层，两个调用方两种行为，R3 就废了 |
| 改名时先移动、再遍历改写入链 | **应用层** | 放核心，流程一变就得改核心 |

### 9.3 端口：SourceReader 与 PageReader

核心不读来源、也不枚举页面，但这两件事在系统里必须有唯一的定义，否则每个消费者都要自己扫目录、自己扫全表。

```go
// SourceReader 只读地暴露用户的本地来源目录。
//
// 核心不保管字节、不写它、不做版本链。它只负责回答"现在有什么"。
// List 返回目录里的全部材料及其当前摘要；Read 读取一份的当前字节，
// Locator 必须落在来源目录之内，越界或不存在返回 ErrNotFound。
type SourceReader interface {
    List(ctx context.Context) ([]SourceEntry, error)
    Read(ctx context.Context, locator string) (SourceEntry, []byte, error)
}

type SourceEntry struct {
    Locator    string    // 相对来源目录的路径
    Title      string    // 展示用（通常来自文件名）
    Digest     string    // 当前字节摘要
    CapturedAt time.Time // 文件修改时间
}

// PageReader 按条件分批取页面。空条件 + 分页等价于"列出全部"。
//
// 没有"一次取出全部页面"的方法：任何存储实现上那都是一次全表载入。
// 反链、关系图、收件箱都在这里按批拉取，内存占用只与批大小有关。
type PageReader interface {
    Query(ctx context.Context, q PageQuery) (PageBatch, error)
}

type PageQuery struct {
    Prefix      string // 地址前缀过滤，用于命名空间筛选
    TitleLike   string // 标题包含，用于搜索
    WithContent bool   // 是否带正文：反链与关系计算需要，列表页不需要
    Limit       int    // 必须 > 0；适配器可下调上限
    Cursor      string // 上一批返回的位置，空表示从头
}

type PageBatch struct {
    Pages []core.Page // WithContent 为 false 时 Current.Content 为空
    Next  string      // 空表示没有更多
}
```

三个要点：

- **对外只有一个 `Search`**（§9.4）——"列出全部"是它的空条件形式，不是另一个方法。给同一个能力起两个名字，就会有两套分页语义。
- **`WithContent` 显式暴露代价**：列表页不需要正文，反链需要。把它做成参数，调用方就得为开销负责；隐藏它则会让"列个标题"悄悄载入全库。
- **端口定义在 `wiki`**（谁用谁定义）。它们在应用层被用来构造 `core.Source` 与派生结果——**规则在概念里，扫描在端口后面**。

### 9.4 派生查询

```go
// Inbox 给出维护的起点：依据已失效的页面 + 尚未摄入的材料。
func (w *Wiki) Inbox(ctx context.Context) (Inbox, error)

type Inbox struct {
    StalePages     []PageSummary
    PendingSources []SourceStatus
}

// CitationStatus 给出某页面当前修订每条引用的状态（渲染徽标用）。
func (w *Wiki) CitationStatus(ctx context.Context, path string) ([]CitationStatusView, error)

// Sources 列出本地材料及其使用情况。
func (w *Wiki) Sources(ctx context.Context) ([]SourceStatus, error)

// ReadSource 读取某份材料的当前字节（含当前摘要）。
func (w *Wiki) ReadSource(ctx context.Context, locator string) (SourceView, []byte, error)

// Links / Backlinks 给出链接图的一侧。
func (w *Wiki) Links(ctx context.Context, path string) ([]LinkView, error)
func (w *Wiki) Backlinks(ctx context.Context, path string) ([]LinkView, error)
```

两个设计要点：

**① `Inbox` 是一次零参数调用**，内部要做的事很多（枚举页面、取每条引用、读来源目录、算摘要、比对、分组），但它的形态随产品变化，所以必须在外层——每加一类待处理只改这个结构，不动核心。

**② 反链需要页面的地址集**，而 `core.Page` 只持有当前修订。地址集来自 `ReadRevisions`（历史里出现过的 `Path`）。这仍然是一次遍历，属于应用层。

### 9.5 用例：改名

```go
func (w *Wiki) Rename(ctx context.Context, in RenameInput) (RenameResult, error) {
    from, to, err := parsePaths(in.From, in.To)   // core.ParsePath，两个都校验
    if err != nil {
        return RenameResult{}, err
    }
    moved, err := w.core.MovePage(ctx, core.MovePageInput{
        From: in.From, To: in.To, Base: in.Base, Cause: in.Cause,
    })
    if err != nil {
        return RenameResult{}, err
    }

    pages, err := w.core.ListPages(ctx)
    if err != nil {
        return RenameResult{Moved: w.viewPage(moved)}, err
    }
    var rewritten []string
    for _, page := range pages {
        if page.ID == moved.ID {
            continue
        }
        content, changed := page.Current.Content.RewriteLinks(from, to)
        if !changed {
            continue
        }
        if _, err := w.core.RevisePage(ctx, core.RevisePageInput{
            Path:      string(page.Current.Path),
            Base:      string(page.Current.ID),
            Body:      content.Body(),
            Citations: citationsOf(page),
            Cause:     in.Cause,
        }); err != nil {
            // 部分完成是安全的：旧地址仍解析到同一页面，导航未断。
            return RenameResult{Moved: w.viewPage(moved), Rewritten: rewritten, Pending: err.Error()}, nil
        }
        rewritten = append(rewritten, string(page.Current.Path))
    }
    return RenameResult{Moved: w.viewPage(moved), Rewritten: rewritten}, nil
}
```

**移动是原子的，改链接不是——而且不需要是。** 中途失败时地址已经迁移，旧地址仍能解析，只是部分页面还指着旧地址；重试即可收敛。

### 9.6 用例：摄入

```go
func (w *Wiki) Ingest(ctx context.Context, in IngestInput) (IngestResult, error) {
    // 1. 读本地材料当前状态（幂等：同一份字节同一摘要）
    source, _, err := w.ReadSource(ctx, in.Locator)
    if err != nil {
        return IngestResult{}, err
    }

    // 2. 摘要是系统算出来的，不由调用方或 LLM 提供
    cite, err := core.NewCitation(source.Locator, source.Digest, in.Anchor)
    if err != nil {
        return IngestResult{}, err
    }

    // 3. 决定地址：默认从文件名推导，可被调用方覆盖
    path := in.Path
    if path == "" {
        path = string(core.PagePathForFilename(in.Locator))
    }

    // 4. 不存在就建，存在就加引用
    page, err := w.core.ReadPage(ctx, path)
    switch {
    case errors.Is(err, ErrNotFound):
        _, err = w.core.CreatePage(ctx, core.CreatePageInput{
            Path: path, Body: in.Body, Citations: []core.Citation{cite}, Cause: in.Cause,
        })
    case err != nil:
        return IngestResult{}, err
    default:
        _, err = w.core.RevisePage(ctx, core.RevisePageInput{
            Path:      path,
            Base:      string(page.Current.ID),
            Body:      page.Current.Content.Body(),   // 正文不变，只加依据
            Citations: append(citationsOf(page), cite),
            Cause:     in.Cause,
        })
    }
    if err != nil {
        return IngestResult{}, err
    }
    return IngestResult{Source: source}, nil
}
```

`Body` 的内容策略（写什么、写多长）由调用方决定；**"一段粘贴的信息"先在编排层落成本地文件再引用**——这样"所有来源都是本地文件"这条保持成立，核心不为它开分支。

---

## 10. 原子性与并发

### 10.1 核心不管理原子性，核心使它不必要

| 机制 | 作用 |
|---|---|
| 一次操作只改一个聚合 | 不存在"两个聚合必须同时生效"，也就不需要协调者 |
| 追加而不覆写 | 中途失败最多多出一条历史，不会留下半截状态 |
| 地址永久归属、旧地址始终可解析 | 多步流程部分完成时导航仍然正确 → **部分完成是安全的，所以不必原子** |
| 基准修订比较交换 | 并发写入只有一个能成功，第二个拿到 `ErrStale` |

### 10.2 端口契约

```go
// PageStore 保存页面聚合。
//
// Load 必须跟随历史地址：传入当前地址或任何历史地址，都返回同一个页面。
// 地址不存在时返回 ErrNotFound。
//
// History 返回某页面的全部修订，最新在前。
//
// Save 持久化这个聚合，且必须比较交换：页面当前的末端修订不等于 base 时
// 返回 ErrStale，不得覆盖；base 为空表示创建，此时页面必须不存在。
// 整次调用对调用方是一个不可分割的步骤：要么全部生效，要么全部不生效。
//
// 端口不提供枚举：核心只用"按地址取一个"，批量查询由应用层的
// PageReader 承担（§9.3）。
type PageStore interface {
    Load(ctx context.Context, path string) (*Page, error)
    History(ctx context.Context, id PageID) ([]Revision, error)
    Save(ctx context.Context, page *Page, base RevisionID) error
}

// Clock 与 IDs 是端口而不是直接调用 time.Now / 随机数：
// 原子操作在测试中因此得到确定的时间与标识。
type Clock interface{ Now() time.Time }
type IDs interface{ New(prefix string) string }
```

**抽象到什么程度**：端口里没有 `Begin`、`Commit`、`Rollback`、`Lock`、`Tx`。核心只声明"这一步要么都成、要么都不成"；用单写者队列、数据库事务、还是先写文件再更索引，全在适配器里。**核心不知道磁盘存在。**

这条契约也是 LSP 的落点：两个适配器都实现 `PageStore`，只要有一个不遵守"基准不匹配就失败"，核心的不变量就破——所以契约必须显式写下来，而不是靠实现者领会。

### 10.3 竞态

| 竞态 | 由谁解决 | 方式 |
|---|---|---|
| 两个调用同时基于同一修订写入 | 适配器 | `Save` 比较交换，第二个返回 `ErrStale` |
| 同一地址被同时创建 / 移动 | 适配器 | 唯一约束，映射为 `ErrPathTaken` |

`core` 与 `wiki` 都**没有可变状态**：每次调用从端口取载体、算完交回。因此并发调用是安全的，前提是适配器满足契约。核心不引入锁、不引入协程、不做批处理并行化；并行是调用方的选择，因为每个原子操作只影响一个聚合。

### 10.4 测试策略

端口的存在让测试不需要真实存储：

| 被测对象 | 依赖 | 方式 |
|---|---|---|
| `core` 的概念与不变量 | 无 | 纯单元测试：构造载体、调用行为、断言状态（`Revise` 的 changed、`Move` 的地址、`State` 的三态） |
| `core` 的原子操作 | 内存版 `PageStore` + 固定 `Clock`/`IDs` | 断言"基准不匹配 → `ErrStale`""地址已占用 → `ErrPathTaken`" |
| `wiki` 的用例与派生查询 | 内存版两个端口 | 断言顺序与结果：改名后旧地址仍可读、`Inbox` 能同时给出失效页面与未摄入材料 |
| 适配器 | 真实的 `db`/`fs`/`git` | 契约测试：同一组用例跑在内存实现与真实实现上，结果必须一致 |

这正是 LSP 那条契约的可执行形式：**两个适配器跑同一组契约测试**，只要有一个不满足，测试就红。

---

## 11. 对外契约

### 11.1 视图

`wiki/` 只暴露视图，`core` 的聚合不外泄。

```go
type PageView struct {
    ID         string
    Path       string
    Title      string
    Paths      []string        // 历史地址（由修订历史推导）
    Revision   RevisionView
}

type RevisionView struct {
    ID        string
    Number    int
    Body      string
    Digest    string
    Citations []CitationView
    Actor     string
    CreatedAt time.Time
}

type CitationView struct {
    Locator string
    Digest  string
    Anchor  string
}

type PageSummary struct {
    ID        string
    Path      string
    Title     string
    Revision  RevisionSummary   // 只带 id、序号、时间
    Citations int
}

type SourceView struct {
    Locator    string
    Title      string
    Digest     string
    CapturedAt time.Time
}

type SourceStatus struct {
    Source  SourceView
    Usages  int          // 被多少当前修订引用
    Intact  int          // 其中摘要一致的数量
    Pending bool         // 没有任何修订引用
}

type LinkView struct{ From, To, Kind string }
```

理由：

- 消费者**不该能拿到聚合**，否则它迟早会去改字段、绕过 `Revise`。
- 视图与领域字段**不必一一对应**：`PageSummary` 只带引用数量，列表页不需要明细；`SourceStatus.Intact` 是算出来的。
- 字段用基础类型（`string`、`int`）而非 `Path`、`RevisionID`，消费者因此不必处理命名类型。
- `core.PagePathForFilename` 是唯一需要跨层使用的领域函数：接受字符串、返回 `Path`，应用层再转成字符串放进视图。

### 11.2 错误

```go
// 在 wiki/ 中对外暴露；core 的同名错误在此归一化。
var (
    ErrNotFound  = errors.New("wiki: not found")
    ErrStale     = errors.New("wiki: the page changed since it was read")
    ErrPathTaken = errors.New("wiki: the path belongs to another page")
)

// InvalidError 报告违反值规则，用 errors.As 取细节。
type InvalidError struct{ Field, Reason string }
```

模块不知道 HTTP 存在，状态码映射在消费者一侧：`ErrStale → 409`、`InvalidError → 400`、`ErrNotFound → 404`。

---

## 12. 为什么是这套划分

### 12.1 SOLID 的落点

| 原则 | 落点 | 评价 |
|---|---|---|
| **S** 单一职责 | Page 管状态演进；Content 管字节语义；原子操作管取存 + 跨对象检查；应用管顺序 | 完全成立，也是把 `Inbox`、`CitationStatus` 移出核心的依据 |
| **O** 开闭 | 新功能落在应用层，或给模型加字段 | **部分成立**：加字段仍是"修改"，能做到的是**扩展点都是增量的**，不重排结构 |
| **L** 里氏替换 | 端口的契约就是替换契约 | 完全成立（见 §10.2） |
| **I** 接口隔离 | `PageStore`（4）与 `SourceReader`（2）分开；应用层看不到 `PageStore` | 完全成立 |
| **D** 依赖倒置 | 端口由使用方定义，适配器实现 | 完全成立 |

### 12.2 为什么不做完整 DDD

不是"项目小"，而是**复杂度分布特殊**：

| 维度 | 本领域 |
|---|---|
| 规模复杂度（子域多、团队多、语言冲突） | 接近零：一个知识空间、一套词汇、一个团队、单机 |
| 一致性复杂度（版本、证据、身份互相牵制） | 很高：五条不变量条条会互相踩 |

战略 DDD 解决前者，战术 DDD 解决后者。

| 模式 | 是否需要 | 依据 |
|---|---|---|
| 聚合 | **要** | Page + Revision + Citation + 地址必须一致地变化 |
| 值对象 | **要** | Content / Citation 的归一化、摘要、集合相等 |
| 端口反转 | **要** | 硬性要求 |
| 限界上下文 / 上下文映射 | 不要 | 只有一个知识空间 |
| 领域事件 | 不要 | 变更记录是追加日志，不驱动行为 |
| 事件溯源 | 不要 | 版本控制已提供 |
| 领域服务 | 不要 | 跨页面操作是"查询 + 批量调用"，不是规则 |
| 规约 | 不要 | 五条不变量固定且简单 |
| 工作单元 | 不要 | 一次操作一个聚合；地址永不回收，故无需跨聚合原子性 |
| 来源实体化 | 不要 | 见 §6 |

### 12.3 为什么不做"深模块"打分

深模块（接口复杂度 vs 隐藏功能）作为尺子会误导：它奖励"实现多、接口少"，而那正好诱使**把工作流塞进核心**（`Inbox` 看起来就是最"深"的方法）。

替代判据是 P4：**一处东西该放哪层，取决于它的变化频率。** 核心只放"词汇 + 非法状态"，它们只在产品方向变化时才改。

### 12.4 稳定性的两个来源

| 来源 | 内容 |
|---|---|
| **SOLID** | 决定"行为放在哪"——归属清晰，改动不扩散 |
| **存/派生判断（P1）** | 决定"有没有状态需要维护"——状态越少，需要保持一致的东西越少 |

二者缺一不可。只讲 SOLID 而不问"这个状态能不能算"，`Inbox`、`Paths`、来源副本都会以"职责清晰"的名义留下来。

---

## 13. 扩展落点

| 未来的需求 | 落点 | 动核心吗 |
|---|---|---|
| 收件箱多一类待处理 | `wiki.Inbox` 结构 | **否** |
| 徽标规则改变 | `wiki.CitationStatus` | **否** |
| 反链加索引 / 缓存 | `wiki` + 适配器 | **否** |
| 来源版本管理 | `wiki.Sources` + 新存储 | **否**（`Citation` 已带定位与摘要） |
| 多用户 / 权限 | 新不变量 | **是**（产品方向变化） |
| 引用精确到来源内位置 | `Citation` 加字段 | 是（词汇扩展，不改语义） |
| 新的链接语法 | `Content` 内的解析规则 | 是（同上） |
| 内容块编辑 | `RevisePage` 的输入形态 | 是（同上） |
| 页面嵌入（transclusion） | `Relationship.Kind` + 渲染语义 | 是（新增"呈现可随他页变化"的声明） |

前四行是绝大多数未来需求，都不动核心。

**稳定性测试的结论**：只有"引入新的不变量"（权限、协作、多空间）才会破坏模型，而那属于产品方向改变，此时重构是合理的。

---

## 14. 已知边界

| 边界 | 说明 | 应对 |
|---|---|---|
| 来源字节可能被用户改写或删除 | 旧修订的依据**无法复现** | 这是"本地优先"的必然结果；兜底在用户自己的备份或版本控制。系统不做第二权威 |
| `Sources` / `Inbox` 是全量扫描 | 读目录、读全部页面、算摘要 | 单机、百级文件下可接受；若变慢，加缓存，**不改接口** |
| `ListPages` 返回完整内容 | 反链与关系计算需要全部正文 | 已改为应用层 `PageReader.Query` 按批拉取（§9.3）；摘要视图与缓存是适配器职责 |
| 地址空间单调消耗 | 永久归属，不回收 | 换取"链接永不指向别的页面" |
| 同一条目无版本链 | 来源更新就是另一个摘要 | 需要时可加追加表，不改模型 |
| Go 的 `internal/` 不阻止同模块导入 | 分层靠约定 + 检查工具 | `tools/layercheck` 拦截 |
| 不做"通用知识库框架" | 只服务本产品 | 见 §12.3 |

---

## 15. 与现有代码的关系

| 现状 | 处理 |
|---|---|
| `internal/{db, fs, git, errs}` | **保留**，仍是 OS 边界；它们的实现不导入 `core` |
| `internal/wiki/core/` | **已落地**：`doc.go` `model.go` `content.go` `citation.go` `page.go` `port.go` `core.go` + 模型与操作测试 |
| `internal/model/`（草稿：`Paths`、`PageState`、`Origin`、`SourceID` + `Versions`） | **已删除**，由 `internal/wiki/core/` 取代，不存在重复定义 |
| 已删除的 `internal/agent`、`store`、`app`、`delivery` | 本设计不含；将来的编排与适配器按 §2 重建 |

---

## 16. 已决与仍待决

### 16.1 本轮已决

| 议题 | 结论 |
|---|---|
| `Relationship.Kind` 的取值 | **只有 `link` 一种**。不区分"正文链接"与"嵌入"：嵌入会让一个页面的呈现依赖他页当前状态，与"修订是完整快照"冲突（§6.5） |
| 锚点是否进关系 | **不在本模块考虑**。`Relationship` 只记 `From/To/Kind`；"哪些页面引用了我的某一节"是读侧索引能力，不是不变量 |
| `Citation` 是否校验 | **机械字段由系统产生，因此不需要运行时格式校验**（§6.3） |
| 引用计数口径 | **不在本模块**。核心给的是引用集合；"引用了几份材料"如何统计属于视图层 |
| 标题与地址的同步检查 | **不属于核心**。二者不同步不是非法状态 |
| 未决事项（FollowUp） | **不在本模块**。它接近 Wiki 的讨论区，是用户与 LLM 协作的场所，应由独立的协作层设计 |
| `ListPages` 无界枚举 | **删除**。核心不提供枚举（§8.1）；批量查询改为应用层 `PageReader.Query`，带过滤与游标分页（§9.3）；对外只保留一个 `Search` |

### 16.2 仍待决

1. **`Search` 的过滤能力边界**：`Prefix` 与 `TitleLike` 是当前最小集。全文检索是进同一个 `PageQuery`，还是另开索引端口——取决于将来是否需要"按正文找页面"。
2. **`Inbox` 的成本上限**：它是全量扫描。页面与来源增长到需要增量更新时，落点应在适配器维护索引，而不是给核心或应用层加缓存状态。
3. **`PageReader` 的排序契约**：游标必须与排序绑定，否则翻页会漏项。按地址排序稳定且可预测，但列表页可能想按更新时间排——这需要在签名的注释里写死。
