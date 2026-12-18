# 项目约定

## 工具链（强制）

改完代码**必须**跑完（顺序是先 fix 后 fmt）：

```powershell
xmake tidy
```

提交前**必须**跑完，且必须全绿：

```powershell
xmake verify
```

`verify` 依次执行：`gofmt -l`（无输出才通过）、`go mod tidy -diff`、
全量 golangci-lint（含 govet + staticcheck + unused + 独有规则，与 `xmake lint` 同一配置）、
`go test`。

其它任务（详见 [docs/toolchain.md](../docs/toolchain.md)）：

- `xmake archview`：架构视图（默认本地服务 `127.0.0.1:8788`；`--out` 导出单文件 HTML，`--diff=REF` 标改动，`--no-crap` 跳过指标）
- `xmake deps`：依赖分析（goda 包依赖树）
- `xmake vuln`：依赖漏洞（govulncheck，需联网）
- `xmake mutate`：变异测试（gremlins，慢，不进门禁）
- `xmake gotest` / `xmake fmt` / `xmake fix` / `xmake vet` / `xmake staticcheck` / `xmake lint`：单项

规则：

- 不要让 lint 变绿靠注释屏蔽；要么改代码，要么在 `.golangci.yml` 里写清理由。
- 静态检查统一由 golangci-lint 承载：`xmake vet` 是只开 `govet` 的聚焦任务，`xmake staticcheck` 是只开 `staticcheck` + `unused` 的聚焦任务，`xmake lint` / `xmake verify` 跑全量。
- 不要直接调用 `go vet`、standalone `staticcheck` 或 `go tool golangci-lint` 作为额外入口；xmake 任务是唯一自动化入口。
- 不要随意改动 `.golangci.yml` 里对齐 standalone 行为的 settings（`govet` 禁用 `inline`、`staticcheck.checks` 排除项、`issues` 不按行去重且不限量），改动会让结果偏离原 `go vet` / staticcheck 语义。
- 新增的第三方命令不要装到全局，用 `go get -tool <pkg>` 记进 `go.mod`，
  经 xmake 任务以 `go tool <name>` 调用，保证版本随仓库固定。
- PATH 里不保留项目工具的同名全局可执行文件（staticcheck、golangci-lint、goda、govulncheck、gremlins）。
- 模块 Go 版本为 `go 1.27.5`。

## 代码

- 只注释需要解释的地方：说清"为什么"，不复述"做了什么"。
- 不留未接线的代码（没有调用方的导出函数、没有消费者的接口）。
