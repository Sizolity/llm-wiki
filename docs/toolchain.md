# 工具链

自动化入口唯一：根目录的 `xmake.lua`，由 xmake v3.1.3 执行（本机安装在
`C:\Users\huchao\xmake`，已在用户 PATH 中）。
xmake 在这里**不做构建**：编译仍由 Go 工具链自己完成，xmake 只做跨平台的
任务编排。子命令都通过 `os.execv` 直接调用可执行文件、不经过 shell，因此
Windows 与 Unix 行为一致。

```powershell
xmake tidy      # 编码之后：go fix + gofmt（会改文件）
xmake verify    # 提交之前：只读检查，全绿才算完
```

所有检查、分析、测试都通过 xmake 任务触发；底层工具（golangci-lint、goda 等）
不作为额外的命令行入口对外提供。

## 任务一览

| 任务 | 做什么 | 改文件 | 何时用 |
|---|---|---|---|
| `tidy` | `go fix ./...` → `gofmt -l -w .` | 是 | 编码之后 |
| `fmt` | `gofmt -l -w .` | 是 | 只排版 |
| `fix` | `go fix ./...` | 是 | 只做语言版本迁移 |
| `vet` | golangci-lint 的 `govet` linter（`--enable-only govet`，规则等价于 `go vet`） | 否 | 排查 vet 类疑点 |
| `staticcheck` | golangci-lint 的 `staticcheck` + `unused` linter（等价于 standalone staticcheck） | 否 | 语义缺陷、未使用代码 |
| `lint` | golangci-lint 全量：govet + staticcheck + unused + errcheck/bodyclose/ineffassign/misspell/unconvert/wastedassign | 否 | 完整静态检查 |
| `gotest` | `go test ./...` | 否 | 跑测试 |
| `verify` | fmt 检查 + mod tidy 检查 + 全量 lint（含 vet/staticcheck）+ test | 否 | 提交之前 |
| `archview` | 架构视图：`go tool archview`（默认本地服务；`--out` 导出单文件 HTML） | 否 | 浏览/评审模块架构 |
| `deps` | `go tool goda tree "karo/..."` | 否 | 依赖分析 |
| `vuln` | `go tool govulncheck ./...` | 否 | 依赖漏洞（需联网） |
| `mutate` | `go tool gremlins unleash ./...`（可带包路径，`--diff=REF`、`--workers=N`） | 否 | 变异测试（慢） |

`gotest` 不叫 `test`，因为 `xmake test` 是 xmake 自带的内置命令。
`vet` / `staticcheck` / `lint` 是同一个 golangci-lint 引擎的不同 linter 组合，
区别只在 `--enable-only` 选哪些 linter。

## 为什么是这两个组合

`tidy` 只做**会改文件**的两件事，`verify` 只做**不改文件**的检查。混在一起会
出现"检查顺手改了代码"的情况，那样看到的绿色不代表提交的内容。

### tidy：先 fix，后 fmt

顺序不能反。

`go fix` 会把旧写法改写成新写法——例如 `strings.Split` 循环改成
`strings.SplitSeq`、`fmt.Sprintf` 改成 `fmt.Appendf`、`for i := 0; i < n; i++`
改成 `for i := range n`。改写出来的代码缩进与换行未必符合 gofmt，所以必须让
`gofmt` 收尾。

反过来先 fmt 再 fix，fix 的产物会没有格式保证。

### verify：四项 + 测试

| 步骤 | 命令 | 检查什么 |
|---|---|---|
| 格式 | `gofmt -l .` | 有输出即失败，列出待格式化文件 |
| 依赖 | `go mod tidy -diff` | go.mod / go.sum 是否与实际导入一致 |
| 静态 | `go tool golangci-lint run` | 由 golangci-lint 统一承载：`govet`（等价 `go vet`）、`staticcheck` + `unused`（等价 standalone staticcheck）、`errcheck`、`bodyclose`、`ineffassign`、`misspell`、`unconvert`、`wastedassign` |
| 行为 | `go test ./...` | 测试 |

## 工具职责边界

| 工具 | 管 | 不管 |
|---|---|---|
| `gofmt` | 排版 | 语义、风格偏好 |
| `go fix` | 语言版本迁移（modernize） | 设计问题 |
| golangci-lint 的 `govet` linter | 编译器视角的正确性（对应 `go vet`） | 未使用代码、语义缺陷、风格 |
| golangci-lint 的 `staticcheck` + `unused` linter | 语义缺陷、死代码、可疑写法（对应 standalone staticcheck） | 类型错误（编译器已管） |
| golangci-lint 的其余 linter | `errcheck`、`bodyclose`、`ineffassign`、`misspell`、`unconvert`、`wastedassign` | 依赖方向、架构边界 |

### 为什么统一到 golangci-lint

之前 `go vet` 与 `staticcheck` 是独立步骤，与 golangci-lint 的对应 linter 重复。
现在改为 golangci-lint 一个引擎承载全部静态检查，xmake 任务仍是唯一入口
（`vet`/`staticcheck` 用 `--enable-only` 聚焦，`lint`/`verify` 跑全量），不再直接调用
`go vet` 或 standalone staticcheck，也不把它们作为额外入口。

`.golangci.yml` 里做了几项对齐，使 linter 行为等价于原独立工具：

- `govet.disable: [inline]`：golangci 的 govet 默认多带一个 `go fix` 的 `inline`
  analyzer，`go vet` 不跑它；禁用后 analyzer 集合与 `go vet` 一致。
- `staticcheck.checks`：`all` 去掉 8 个 NonDefault 检查（`SA9003`、`ST1000`、`ST1003`、
  `ST1016`、`ST1020`、`ST1021`、`ST1022`、`ST1023`）并去掉 `QF*`——standalone
  staticcheck 默认不跑 quickfix analyzer。
- `unused` 的默认参数与 honnef `unused.DefaultOptions` 一致（含 `ExportedIsUsed`）。
- `issues.uniq-by-line: false`、`max-issues-per-linter: 0`、`max-same-issues: 0`：
  避免 golangci 默认的按行去重与数量上限吞掉诊断。

残余差异：golangci-lint v2.16.0 的 `govet` analyzer 来自其依赖的 x/tools，版本与
Go 1.27.5 自带的 vendored x/tools 不完全相同；合成违规模块上逐条输出一致，极端
边界仍可能有细微行为差异。staticcheck 两侧同为 honnef.co/go/tools v0.8.2，规则一致。

## 测试、变异测试、环检查、依赖分析

### 测试：`xmake gotest`

`go test ./...`。架构约束由设计边界与代码评审维护，不用固定测试白名单固化。

### 变异测试：`xmake mutate`

工具是 **gremlins v0.9.1**（`go tool gremlins`）。它先收集覆盖率，再对**被覆盖的**代码做小改动
（条件取反、边界 ±1、算术互换等），逐个跑测试看能否抓住——抓住叫 KILLED，
没抓住叫 LIVED，后者说明测试有缺口。

```powershell
xmake mutate                              # 全量 ./...
xmake mutate ./internal/core              # 只变异指定包（可写多个路径）
xmake mutate --workers=8                  # 并行 worker 数
xmake mutate --diff=HEAD                  # 只变异相对 HEAD 变更的行（开发中常用）
```

输出给出每个变异体的状态与 Test efficacy / Mutator coverage。它**不进
`verify`**：全量运行慢，按需跑。

### 架构约束：设计边界与评审

Go 编译器本身禁止包级循环导入。架构依赖靠设计边界与代码评审判断，不用固定的
包白名单测试锁定：

- `internal/core` 只依赖标准库，只放六个领域概念、关系与计算，不知道路径/格式/工作区规则；
- `internal/core` 只依赖标准库，持有六个核心概念；
- `internal/document` 负责页面格式解析、链接分类和核心值组装（合并原 parse/resolve/assemble）；
- `internal/utils`（无状态公共工具）、`internal/os`（文件/环境/外部命令执行，合并原 os+cli）、`internal/git`（Git 操作，经 os 调 git）是工具/适配器；
- `wiki` 是公共契约/端口/workflow 入口；`internal/workspace` 是基于工作树页面与 Git 历史的存储实现，内部用串行任务队列串行执行每次读写。

### 架构视图：`xmake archview`

工具是 **archview v0.4.1**（`go tool archview`）：只读扫描当前模块，在浏览器里展示
包、类型、字段、方法、常量、变量及它们之间的引用/实现/嵌入关系与类型级调用图。
不改写项目文件。

```powershell
xmake archview                              # 本地服务 http://127.0.0.1:8788
xmake archview --out=archview.html          # 导出单文件 HTML 后退出
xmake archview --diff=HEAD                  # 标出工作区相对 HEAD 的改动（改动卡片标橙）
xmake archview --watch                      # 源码变化时自动重载页面
xmake archview --addr=127.0.0.1:8799        # 改监听地址（默认仅回环）
xmake archview --edn=view.edn               # 导出 uml-viewer 拓扑 IR
xmake archview --no-crap                    # 跳过 CRAP 指标（不跑 go-crap 与测试）
```

- **分层视图**：根目录 `archview.json` 配置 `layers`（由内到外列出包），包从内层依赖
  外层时画红边。这只是可视化辅助，不代表强制门禁。
- **CRAP 指标**：由 `go-crap v0.5.1`（go.mod tool）计算，首次扫描会跑一次测试（约
  十秒，之后按源码指纹缓存到用户缓存目录）。`xmake archview` 通过
  `go tool -n go-crap` 解析出固定版本的可执行路径传给 archview，不依赖 PATH 上的
  全局 `go-crap`。
- 不进 `verify`：它是交互式查看器，CRAP 采集还会跑测试。

### 依赖分析：`xmake deps` / `xmake vuln`

- **goda v0.10.2**（go.mod tool 固定）：`xmake deps` 输出模块内包依赖树
  （`go tool goda tree "karo/..."`）。goda 还支持 `list`、`cut`、`graph` 等表达式
  查询；需要时扩展 `xmake deps` 的参数即可，不单独增加命令入口。渲染图需要
  Graphviz 的 `dot`（本机未装）。
- **govulncheck v1.11.0**（Go 官方，go.mod tool 固定）：`xmake vuln` 检查依赖中
  真正被调用到的已知漏洞；需要网络访问漏洞库。**不进 `verify`**。

## 社区推荐工具（2026-12 调研）

| 类别 | 社区常用 | 说明 / 本项目取舍 |
|---|---|---|
| 变异测试 | **gremlins**、go-mutesting / mutago、ooze、gomutants | gremlins 维护活跃（v0.9.1）、有 Windows 预编译包、支持 `--diff`/`--test-selection`/缓存；**已采用**。go-mutesting 系（Avito → mutago）偏命令行简化；ooze 是库式自定义变异体；gomutants 是新工具。 |
| 环检查 / 架构边界 | **go-arch-lint**、depguard（golangci-lint 内置）、import-boss、go-cleanarch、goda | go-arch-lint 用 YAML 声明分层依赖，v1.19.3；depguard 适合单包 allow/deny 名单；import-boss 来自 Kubernetes。**本项目未引入**：依赖边界由设计约定与代码评审维护；且 `go get -tool go-arch-lint` 会把生产依赖 goldmark 从 1.4.13 顶到 1.5.3、带进 d2/gonum 等大量间接依赖。 |
| 依赖分析 | **goda**、go mod graph + modgraphviz、godepgraph、govulncheck、go-licenses、deps.dev | goda 支持 `reach()`/`shared()`/`cut` 等表达式查询包级依赖，**已采用**；`go mod graph` 是模块级图（配合 modgraphviz 出图）；godepgraph 输出 DOT/Mermaid；govulncheck 查漏洞，**已采用**；go-licenses 列许可证。 |

## 工具版本固定

- 模块 Go 版本：`go 1.27.5`（gremlins v0.9.1 要求 `go >= 1.27.0`）。本机基础安装是
  Go 1.26.3，`GOTOOLCHAIN=auto` 在模块内会自动切换到已缓存的 go1.27.5。
- 随 Go 发行版提供：`gofmt`、`go fix`。
- 记入 `go.mod` 的 `tool` 指令，由 xmake 任务通过 `go tool <name>` 调用：
  `github.com/golangci/golangci-lint/v2/cmd/golangci-lint`（承载 govet / staticcheck /
  unused 及补充规则）、`github.com/Sizolity/archview/cmd/archview`（架构视图）、
  `github.com/padiazg/go-crap`（archview 的 CRAP 指标计算）、`github.com/loov/goda`、
  `golang.org/x/vuln/cmd/govulncheck`、`github.com/go-gremlins/gremlins/cmd/gremlins`。
  staticcheck 不再是独立 tool：honnef.co/go/tools 作为 golangci-lint 的间接依赖存在。
  版本随仓库固定，换机器、换 CI 一致。
- 所有第三方工具只通过 `go tool <name>` 调用，不在 PATH 里保留同名全局可执行文件，
  也不直接作为命令行入口（统一经 xmake 任务）。
  `go tool golangci-lint` 用当前模块的 Go 版本构建，不存在"工具构建 Go 版本低于项目"的问题。

## 环境注意

本机默认 `GOPROXY=https://proxy.golang.org,direct` 在当前网络下返回 502，
下载类命令需要可用的代理，例如：

```powershell
go env -w GOPROXY=https://goproxy.cn,direct
```

## 单独跑某一项

`xmake` 的任务都可以单独调用，例如只看静态检查：

```powershell
xmake staticcheck
```

排查某个包或某个规则时，调整 `xmake.lua` / `.golangci.yml` 后仍通过 xmake 任务
执行；xmake 是唯一自动化入口，不把底层工具命令当作额外入口。
