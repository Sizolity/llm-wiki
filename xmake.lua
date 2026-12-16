-- 项目自动化入口：用 xmake task 编排 Go 工具链（替代 scripts/dev.ps1）。
--
-- 这里不定义 target：编译仍由 go 工具链自己完成，xmake 只做跨平台的任务运行器。
-- 外部命令一律用 os.execv 直接调用可执行文件，不经过 shell，Windows 与 Unix 行为一致。
--
-- 两组主入口：
--   xmake tidy    编码之后运行：go fix -> gofmt（会改文件）
--   xmake verify  提交之前运行：只读检查，全绿才算完
--
-- 单项任务（fmt/fix/vet/staticcheck/lint/test/arch）用于排查某个环节；
-- mutate / deps / vuln 是独立的分析任务，不进入 verify（慢或需要网络）。

set_project("karo")

-- 所有任务都从项目根目录开始，避免从子目录调用 xmake 时路径跑偏。
-- 每个 on_run 都是独立脚本域，不引用 xmake.lua 顶层的 local 变量/函数。

task("fmt")
    set_menu {
        usage = "xmake fmt",
        description = "gofmt 格式化全部 Go 文件（会改文件）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> gofmt -w")
        os.execv("gofmt", {"-l", "-w", "."})
    end)

task("fix")
    set_menu {
        usage = "xmake fix",
        description = "go fix 按当前语言版本改写旧写法（会改文件）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> go fix")
        os.execv("go", {"fix", "./..."})
    end)

task("tidy")
    set_menu {
        usage = "xmake tidy",
        description = "编码之后：go fix 后 gofmt（会改文件，顺序不能反）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        -- 顺序不能反：go fix 的改写产物不保证符合 gofmt，必须让 gofmt 收尾。
        cprint("${cyan}==> go fix")
        os.execv("go", {"fix", "./..."})
        cprint("${cyan}==> gofmt -w")
        os.execv("gofmt", {"-l", "-w", "."})
        cprint("${green}tidy: ok")
    end)

task("vet")
    set_menu {
        usage = "xmake vet",
        description = "go vet 静态检查"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> go vet")
        os.execv("go", {"vet", "./..."})
    end)

task("staticcheck")
    set_menu {
        usage = "xmake staticcheck",
        description = "go tool staticcheck（版本随 go.mod 固定）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> staticcheck")
        os.execv("go", {"tool", "staticcheck", "./..."})
    end)

task("lint")
    set_menu {
        usage = "xmake lint",
        description = "golangci-lint run（配置见 .golangci.yml）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> golangci-lint")
        os.execv("golangci-lint", {"run"})
    end)

task("gotest")
    set_menu {
        usage = "xmake gotest",
        description = "go test ./...（xmake 自带 xmake test，故任务名为 gotest）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> go test")
        os.execv("go", {"test", "./..."})
    end)

task("verify")
    set_menu {
        usage = "xmake verify",
        description = "提交之前：fmt 检查 + mod tidy 检查 + vet + staticcheck + lint + 测试（只读）"
    }
    on_run(function ()
        os.cd(os.projectdir())

        cprint("${cyan}==> gofmt (check)")
        local unformatted = os.iorunv("gofmt", {"-l", "."})
        if unformatted and unformatted:trim() ~= "" then
            cprint("${red}these files need gofmt - run: xmake fmt")
            print(unformatted)
            raise("gofmt check failed")
        end

        cprint("${cyan}==> go mod tidy (check)")
        os.execv("go", {"mod", "tidy", "-diff"})

        cprint("${cyan}==> go vet")
        os.execv("go", {"vet", "./..."})

        cprint("${cyan}==> staticcheck")
        os.execv("go", {"tool", "staticcheck", "./..."})

        cprint("${cyan}==> golangci-lint")
        os.execv("golangci-lint", {"run"})

        cprint("${cyan}==> go test")
        os.execv("go", {"test", "./..."})

        cprint("${green}verify: ok")
    end)

task("arch")
    set_menu {
        usage = "xmake arch",
        description = "环检查：跑架构边界与低层独占规则测试（依赖方向 / 禁止反向依赖）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        -- 规则在 wiki/architecture_test.go：packageRules 约束分层依赖方向，
        -- TestLowLevelBoundaries 约束 os / io/fs / path/filepath / os/exec 的唯一归属。
        -- 这些测试也在 xmake verify 的 go test 里跑，这里提供聚焦入口。
        cprint("${cyan}==> architecture / cycle check")
        os.execv("go", {
            "test", "./...",
            "-run", "^(TestPackageDependencies|TestLowLevelBoundaries)$",
            "-count=1", "-v"
        })
    end)

task("deps")
    set_menu {
        usage = "xmake deps",
        description = "依赖分析：go tool goda 输出模块内包依赖树"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> goda tree karo/...")
        os.execv("go", {"tool", "goda", "tree", "karo/..."})
    end)

task("vuln")
    set_menu {
        usage = "xmake vuln",
        description = "依赖漏洞分析：go tool govulncheck（需要访问漏洞库网络）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> govulncheck")
        os.execv("go", {"tool", "govulncheck", "./..."})
    end)

task("mutate")
    set_menu {
        usage = "xmake mutate [options] [paths...]",
        description = "变异测试：gremlins unleash（慢；可带包路径，--diff=REF 只变异相对 REF 变更的行）",
        options = {
            {'d', "diff", "kv", nil, "只变异相对该 git ref 变更的行，例如 HEAD"},
            {'w', "workers", "kv", nil, "并行 worker 数（gremlins --workers）"},
            {nil, "paths", "vs", nil, "只变异指定包路径，例如 ./internal/validate；默认 ./..."}
        }
    }
    on_run(function ()
        os.cd(os.projectdir())
        import("core.base.option")

        local argv = {"tool", "gremlins", "unleash"}
        local paths = option.get("paths")
        if paths and #paths > 0 then
            for _, p in ipairs(paths) do
                table.insert(argv, p)
            end
        else
            table.insert(argv, "./...")
        end
        local diff = option.get("diff")
        if diff then
            table.insert(argv, "--diff")
            table.insert(argv, diff)
        end
        local workers = option.get("workers")
        if workers then
            table.insert(argv, "--workers")
            table.insert(argv, tostring(workers))
        end

        cprint("${cyan}==> go tool gremlins %s", table.concat(argv, " "))
        os.execv("go", argv)
    end)
