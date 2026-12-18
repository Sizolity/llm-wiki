-- 项目自动化入口：用 xmake task 编排 Go 工具链（替代 scripts/dev.ps1）。
--
-- 这里不定义 target：编译仍由 go 工具链自己完成，xmake 只做跨平台的任务运行器。
-- 外部命令一律用 os.execv 直接调用可执行文件，不经过 shell，Windows 与 Unix 行为一致。
--
-- 两组主入口：
--   xmake tidy    编码之后运行：go fix -> gofmt（会改文件）
--   xmake verify  提交之前运行：只读检查，全绿才算完
--
-- 单项任务（fmt/fix/vet/staticcheck/lint/test）用于排查某个环节；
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
        description = "vet 检查（经 golangci-lint 的 govet linter，规则等价于 go vet）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> vet (golangci-lint govet)")
        os.execv("go", {"tool", "golangci-lint", "run", "--enable-only", "govet"})
    end)

task("staticcheck")
    set_menu {
        usage = "xmake staticcheck",
        description = "staticcheck 检查（经 golangci-lint 的 staticcheck + unused linter，规则等价于 standalone staticcheck）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> staticcheck (golangci-lint staticcheck + unused)")
        os.execv("go", {"tool", "golangci-lint", "run", "--enable-only", "staticcheck", "--enable-only", "unused"})
    end)

task("lint")
    set_menu {
        usage = "xmake lint",
        description = "全量静态检查（golangci-lint：govet + staticcheck + unused + 独有规则，配置见 .golangci.yml）"
    }
    on_run(function ()
        os.cd(os.projectdir())
        cprint("${cyan}==> golangci-lint")
        os.execv("go", {"tool", "golangci-lint", "run"})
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
        description = "提交之前：fmt 检查 + mod tidy 检查 + 全量 lint（含 vet/staticcheck）+ 测试（只读）"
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

        cprint("${cyan}==> golangci-lint (vet + staticcheck + unused + extra rules)")
        os.execv("go", {"tool", "golangci-lint", "run"})

        cprint("${cyan}==> go test")
        os.execv("go", {"test", "./..."})

        cprint("${green}verify: ok")
    end)

task("archview")
    set_menu {
        usage = "xmake archview [options]",
        description = "架构视图：go tool archview（默认 http://127.0.0.1:8788；--out 导出单文件 HTML；--diff=REF 标改动）",
        options = {
            {'a', "addr", "kv", nil, "监听地址，默认 127.0.0.1:8788"},
            {'o', "out", "kv", nil, "把自包含页面写到该文件后退出（单文件导出）"},
            {'e', "edn", "kv", nil, "把 uml-viewer 拓扑 IR 写到该文件后退出"},
            {'d', "diff", "kv", nil, "把工作区相对该 git ref 的改动标在函数/类型上，例如 HEAD"},
            {'w', "watch", "k", nil, "轮询源码变化并自动重载页面"},
            {nil, "no-crap", "k", nil, "跳过 CRAP 指标（不运行 go-crap 与测试）"}
        }
    }
    on_run(function ()
        os.cd(os.projectdir())
        import("core.base.option")
        local argv = {"tool", "archview"}
        local function add_flag(flag, name)
            local v = option.get(name)
            if v and v ~= "" then
                table.insert(argv, flag)
                table.insert(argv, tostring(v))
            end
        end
        add_flag("-addr", "addr")
        add_flag("-out", "out")
        add_flag("-edn", "edn")
        add_flag("-diff", "diff")
        if option.get("watch") then
            table.insert(argv, "-watch")
        end
        if option.get("no-crap") then
            table.insert(argv, "-no-crap")
        else
            -- CRAP 指标由 go-crap 计算；解析 go tool 固定的 go-crap 路径，
            -- 不依赖 PATH 上的全局命令。
            local crap = os.iorunv("go", {"tool", "-n", "go-crap"})
            table.insert(argv, "-crap-cmd")
            table.insert(argv, crap:trim())
        end
        local shown = {}
        for i = 3, #argv do
            table.insert(shown, argv[i])
        end
        cprint("${cyan}==> go tool archview %s", table.concat(shown, " "))
        os.execv("go", argv)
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
            {nil, "paths", "vs", nil, "只变异指定包路径，例如 ./internal/core；默认 ./..."}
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
