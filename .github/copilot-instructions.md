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
`go vet`、`go tool staticcheck`、`golangci-lint`、`go test`。

其它任务（详见 [docs/toolchain.md](../docs/toolchain.md)）：

- `xmake arch`：环检查（架构边界 / 低层独占规则测试）
- `xmake deps`：依赖分析（goda 包依赖树）
- `xmake vuln`：依赖漏洞（govulncheck，需联网）
- `xmake mutate`：变异测试（gremlins，慢，不进门禁）
- `xmake gotest` / `xmake fmt` / `xmake fix` / `xmake vet` / `xmake staticcheck` / `xmake lint`：单项

规则：

- 不要让 lint 变绿靠注释屏蔽；要么改代码，要么在 `.golangci.yml` 里写清理由。
- 新增的第三方命令不要装到全局，用 `go get -tool <pkg>` 记进 `go.mod`，
  以 `go tool <name>` 调用，保证版本随仓库固定。
- 模块 Go 版本为 `go 1.27.5`；升级 Go 版本时需同步重装 golangci-lint
  （它要求自身构建用的 Go 不低于项目 Go 版本）。

## 代码

- 只注释需要解释的地方：说清"为什么"，不复述"做了什么"。
- 不留未接线的代码（没有调用方的导出函数、没有消费者的接口）。
