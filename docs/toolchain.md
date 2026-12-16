# 工具链

自动化入口是根目录的 `xmake.lua`，由 xmake v3.1.3 执行（本机安装在
`C:\Users\huchao\xmake`，已在用户 PATH 中）。
xmake 在这里**不做构建**：编译仍由 Go 工具链自己完成，xmake 只做跨平台的
任务编排。子命令都通过 `os.execv` 直接调用可执行文件、不经过 shell，因此
Windows 与 Unix 行为一致。

```powershell
xmake tidy      # 编码之后：go fix + gofmt（会改文件）
xmake verify    # 提交之前：只读检查，全绿才算完
```

## 任务一览

| 任务 | 做什么 | 改文件 | 何时用 |
|---|---|---|---|
| `tidy` | `go fix ./...` → `gofmt -l -w .` | 是 | 编码之后 |
| `fmt` | `gofmt -l -w .` | 是 | 只排版 |
| `fix` | `go fix ./...` | 是 | 只做语言版本迁移 |
| `vet` | `go vet ./...` | 否 | 排查静态疑点 |
| `staticcheck` | `go tool staticcheck ./...` | 否 | 语义级缺陷 |
| `lint` | `golangci-lint run` | 否 | 聚合 lint |
| `gotest` | `go test ./...` | 否 | 跑测试 |
| `verify` | fmt 检查 + mod tidy 检查 + vet + staticcheck + lint + test | 否 | 提交之前 |
| `arch` | 环检查：架构边界与低层独占规则测试 | 否 | 依赖规则变动时 |
| `deps` | `go tool goda tree "karo/..."` | 否 | 依赖分析 |
| `vuln` | `go tool govulncheck ./...` | 否 | 依赖漏洞（需联网） |
| `mutate` | `go tool gremlins unleash ./...`（可带包路径，`--diff=REF`、`--workers=N`） | 否 | 变异测试（慢） |

`gotest` 不叫 `test`，因为 `xmake test` 是 xmake 自带的内置命令。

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

### verify：五项 + 测试

| 步骤 | 命令 | 检查什么 |
|---|---|---|
| 格式 | `gofmt -l .` | 有输出即失败，列出待格式化文件 |
| 依赖 | `go mod tidy -diff` | go.mod / go.sum 是否与实际导入一致 |
| 静态 | `go vet ./...` | 编译器能看到但不算错误的疑点：格式化动词、锁复制、结构体标签 |
| 静态 | `go tool staticcheck ./...` | 语义级缺陷与无用代码（SA / S / ST / QF 全部检查） |
| 静态 | `golangci-lint run` | 聚合：errcheck、bodyclose、misspell、unconvert、wastedassign，外加内置 standard |
| 行为 | `go test ./...` | 测试（含 `wiki/architecture_test.go` 的依赖规则） |

## 工具职责边界

四个工具不是同一件事的四种说法，各管一段：

| 工具 | 管 | 不管 |
|---|---|---|
| `gofmt` | 排版 | 语义、风格偏好 |
| `go fix` | 语言版本迁移（modernize） | 设计问题 |
| `go vet` | 编译器视角的正确性 | 未使用代码、风格 |
| `staticcheck` | 语义缺陷、死代码、可疑写法 | 类型错误（编译器已管） |
| `golangci-lint` | 上述之外的具体规则，可配 | 依赖方向、架构边界 |

**关于重叠**：`go vet` 与 golangci 内置的 govet、`staticcheck` 与 golangci 的
staticcheck 有重叠。保留重叠是有意的——`go tool staticcheck` 用的是 go.mod
里固定的版本，不受 golangci 集成的版本滞后影响；而 golangci 提供了 errcheck、
bodyclose 这些官方工具链里没有的规则。

## 测试、变异测试、环检查、依赖分析

### 测试：`xmake gotest`

`go test ./...`。架构规则测试也在其中（`wiki` 包的 `architecture_test.go`），
所以 `xmake verify` 已经覆盖。

### 变异测试：`xmake mutate`

工具是 **gremlins v0.9.1**（`go tool gremlins`）。它先收集覆盖率，再对**被覆盖的**代码做小改动
（条件取反、边界 ±1、算术互换等），逐个跑测试看能否抓住——抓住叫 KILLED，
没抓住叫 LIVED，后者说明测试有缺口。

```powershell
xmake mutate                              # 全量 ./...
xmake mutate ./internal/validate          # 只变异指定包（可写多个路径）
xmake mutate --workers=8                  # 并行 worker 数
xmake mutate --diff=HEAD                  # 只变异相对 HEAD 变更的行（开发中常用）
```

输出给出每个变异体的状态与 Test efficacy / Mutator coverage。它**不进
`verify`**：全量运行慢，按需跑。

### 环检查：`xmake arch`

Go 编译器本身禁止包级循环导入（编译/测试不通过）。除此之外，本项目在
`wiki/architecture_test.go` 里固化了规则：

- `TestPackageDependencies`：`packageRules` 规定每个包允许导入的包，保证依赖
  方向单向、无反向依赖；
- `TestLowLevelBoundaries`：`os`、`io/fs`、`path/filepath` 只归 `internal/osfs`，
  `os/exec` 只归 `internal/git`，`path` 只归 `internal/paths`。

`xmake arch` 是这两个测试的聚焦入口（`go test ./... -run '^(TestPackageDependencies|TestLowLevelBoundaries)$' -count=1 -v`）。
规则只有这一份，不另配 YAML，避免与测试各说各话。

### 依赖分析：`xmake deps` / `xmake vuln`

- **goda v0.10.2**（go.mod tool 固定）：`xmake deps` 输出模块内包依赖树
  （`go tool goda tree "karo/..."`）。需要其他视角时可直接用 goda 子命令：
  `go tool goda list "karo/wiki:import"`、`go tool goda cut "karo/...:all"`、
  `go tool goda graph ...`（渲染图需要 Graphviz 的 `dot`，本机未装）。
- **govulncheck v1.11.0**（Go 官方，go.mod tool 固定）：`xmake vuln` 检查依赖中
  真正被调用到的已知漏洞；需要网络访问漏洞库。**不进 `verify`**。

## 社区推荐工具（2026-12 调研）

| 类别 | 社区常用 | 说明 / 本项目取舍 |
|---|---|---|
| 变异测试 | **gremlins**、go-mutesting / mutago、ooze、gomutants | gremlins 维护活跃（v0.9.1）、有 Windows 预编译包、支持 `--diff`/`--test-selection`/缓存；**已采用**。go-mutesting 系（Avito → mutago）偏命令行简化；ooze 是库式自定义变异体；gomutants 是新工具。 |
| 环检查 / 架构边界 | **go-arch-lint**、depguard（golangci-lint 内置）、import-boss、go-cleanarch、goda | go-arch-lint 用 YAML 声明分层依赖，v1.19.3；depguard 适合单包 allow/deny 名单；import-boss 来自 Kubernetes。**本项目未引入**：已有 `architecture_test.go` 单点维护规则；且 `go get -tool go-arch-lint` 会把生产依赖 goldmark 从 1.4.13 顶到 1.5.3、带进 d2/gonum 等大量间接依赖。 |
| 依赖分析 | **goda**、go mod graph + modgraphviz、godepgraph、govulncheck、go-licenses、deps.dev | goda 支持 `reach()`/`shared()`/`cut` 等表达式查询包级依赖，**已采用**；`go mod graph` 是模块级图（配合 modgraphviz 出图）；godepgraph 输出 DOT/Mermaid；govulncheck 查漏洞，**已采用**；go-licenses 列许可证。 |

## 工具版本固定

- 模块 Go 版本：`go 1.27.5`（gremlins v0.9.1 要求 `go >= 1.27.0`）。本机基础安装是
  Go 1.26.3，`GOTOOLCHAIN=auto` 在模块内会自动切换到已缓存的 go1.27.5。
- 随 Go 发行版提供：`gofmt`、`go fix`、`go vet`。
- 记入 `go.mod` 的 `tool` 指令，用 `go tool <name>` 调用：
  `honnef.co/go/tools/cmd/staticcheck`、`github.com/loov/goda`、
  `golang.org/x/vuln/cmd/govulncheck`、`github.com/go-gremlins/gremlins/cmd/gremlins`。
  版本随仓库固定，换机器、换 CI 一致。
- 全局工具：`golangci-lint` 2.16.0（用 go1.27.5 构建；尚未进 go.mod，作为已知项保留。
  它要求自身构建用的 Go 不低于项目 Go 版本，升级项目 Go 时需同步重装）。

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

排查某个包时直接调工具即可，脚本只是把顺序固定下来，不替代工具本身。
