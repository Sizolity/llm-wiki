# Wiki Web 渲染设计

> 状态：已实现（v1，代码位于 `web/`；默认方案已确认）。目标：只读地把 `wiki/` 中的 Markdown 渲染成可浏览的网页，不产生额外写入，不提供编辑入口。

## 1. 目标与边界

- **只读**：所有 HTTP 路由仅支持 `GET` / `HEAD`；不写任何文件（不生成 HTML、不更新 `index.md` / `log.md`、不写缓存、不建数据库、不执行 git 写入）。
- **无编辑入口**：没有登录、表单提交（搜索除外，GET）、编辑、删除、新建、上传接口。
- **数据唯一来源**：直接读取工作区的 `wiki/`、`sources/`、`assets/`。内容修改后刷新页面即可生效，不依赖构建产物。
- **技术栈**：Go + `net/http` + `html/template` + `github.com/yuin/goldmark`；前端只使用本地 vendored 的 htmx 与 KaTeX（无 Node 构建、无前端框架、不依赖 CDN）。静态资源与模板通过 `//go:embed` 打包进单个二进制。
- **不引入**：不修改 `AGENT.md` 规定的页面格式、不参与页面校验写入、不替代 `scripts/` 的职责。

## 2. 页面与路由

| 路由 | 作用 | 说明 |
|---|---|---|
| `GET /` | 首页 | 实时扫描 `wiki/*.md`，按 H1 标题排序展示页面目录、摘要与搜索框；不读取 `index.md` 作为数据源 |
| `GET /wiki/{slug}` | 页面阅读 | 渲染 `wiki/{slug}.md`；展示正文、目录（由 H2/H3 生成）、链入页面（反向链接） |
| `GET /sources/{path...}` | 来源阅读 | `.md` 按同一规则渲染；其他文件原样只读输出（支持浏览器预览/下载）；支持 `#锚点` |
| `GET /assets/{path...}` | 图片与附件 | 只读静态文件服务，支持 `Last-Modified` / `ETag`，不列目录 |
| `GET /static/{path...}` | 应用静态资源 | 内置 CSS、vendor 的 htmx |
| `GET /search?q=` | 搜索结果页 | 非 htmx 请求返回完整页面；htmx 请求只返回结果片段 |
| 其他方法 | — | 返回 `405 Method Not Allowed`，`Allow: GET, HEAD` |

路由约定：

- `slug` 只接受 `[a-z0-9]+(?:-[a-z0-9]+)*`，对应 `wiki/<slug>.md`。
- 所有路径访问限制在工作区根目录内，拒绝 `..`、绝对路径、指向目录外的符号链接；只读取普通文件。
- URL 中的中文/特殊字符按标准 URL 编码处理，Go 侧统一解码后再校验。

## 3. 代码结构

在 `web/` 建独立 Go 模块，保持小而扁平的包结构，暂不拆多层：

```text
web/
├── go.mod
├── main.go          # 参数解析、启动 HTTP 服务、优雅退出
├── store.go         # 只读文件扫描：页面元数据、摘要、标题、链接、反向链接、搜索
├── render.go        # goldmark 配置与 AST 渲染改写
├── handlers.go      # 路由、模板数据、htmx 片段选择、错误页
├── templates/       # layout / home / page / source / search / fragment
├── static/          # app.css、htmx.min.js、math.js、katex/（本地 KaTeX）
└── *_test.go        # 单元与 HTTP 测试
```

启动参数：

- `-addr`：默认 `127.0.0.1:8080`。
- `-root`：工作区根目录，默认当前目录或 `..`（运行 `web/` 时指向仓库根）；启动时校验 `wiki/` 存在。

数据流：请求 → `store` 只读扫描/解析 → `render` 把 Markdown 转 HTML 并改写链接 → `html/template` 输出。v1 每次请求直接读盘，不落盘缓存；如果页面数量增大，后续仅可加进程内 mtime 缓存，仍然不写磁盘。

## 4. Markdown 渲染规则

使用 `goldmark`（CommonMark + GFM 表格扩展），关闭原始 HTML（`html.WithUnsafe` 不开）与 linkify，保证页面里的 HTML/脚本不会被原样输出。

### 4.1 链接与资源改写

统一按当前 Markdown 文件在仓库中的相对路径解析目标，再映射到 Web 路由：

| Markdown 目标 | 渲染后 URL | 处理 |
|---|---|---|
| `wiki/*.md`（含 `./xxx.md`、`../wiki/xxx.md`） | `/wiki/<slug>` + 保留 `#anchor` | 页面链接 `p-` |
| `sources/*.md` | `/sources/<path>` + 保留 `#anchor` | `c-` 来源链接，仅出现在参考条目 |
| `sources/*`（非 md） | `/sources/<path>` | 原文件只读输出 |
| `assets/*` | `/assets/<path>` | `i-` 图片、附件 |
| `#标题` | `#标题` | 页内锚点 `a-`，依赖标题 id 生成 |
| `http(s)://...` / `mailto:...` | 原 URL | 外部链接加 `rel="noopener noreferrer"`，可选 `target="_blank"` 与外部样式标识 |

- 只允许 `http`、`https`、`mailto`、相对路径与 `#` 片段；拒绝 `javascript:` 等危险 scheme。
- `p-` / `c-` / `i-` 使用 reference-style 定义；goldmark 原生解析 reference link，渲染在 AST 节点层按解析后的目标改写，避免正文替换误伤代码块。
- 资源不存在或路径越界时：链接保留文字但禁用跳转，返回 404 或显示内联提示；服务端只记录日志，不写文件。

### 4.2 标题与锚点

- 为每个 H1–H3 生成 `id`，取标题纯文本（去掉行内代码等格式）作为值，与 Markdown 中的 `#标题文本` 锚点写法一致。
- 同一页面重复标题时，首个保持原标题 id，后续追加 `-2`、`-3`；链接 `a-` 规则本身要求被引用的标题在页面内唯一。
- 页面 `<title>` 使用 H1 标题；页面内 `<h1>` 照常输出，保持原文结构。

### 4.3 引用标记

- 正文中的 `[N]` 在普通文本节点中渲染为 `<sup class="cite">[N]</sup>`，不包成链接（遵循 `AGENT.md` 中“引用不做跳转”的约定）。
- 代码块、行内代码、链接文字内的 `[N]` 不处理。
- `## 参考` 中的 `1. [来源][c-slug]` 正常渲染为可点击的来源链接。

### 4.4 来源文件

- `.md` 来源走同一套渲染器，页面顶部加“来源资料”标识与返回首页链接；`#锚点` 能在来源页内跳转。
- 非 Markdown 来源（PDF、图片等）直接以原内容类型只读返回，浏览器可预览或下载。

### 4.5 数学公式

- 在 goldmark 解析前由 `prepareMath` 提取 `$...$`（行内）与 `$$...$$`（独立公式）片段，替换为纯字母数字占位符：LaTeX 中的 `\\`、`\{`、`_`、`*` 不会被 Markdown 转义或当作强调语法，解析后再注入 `<span class="math-inline|math-display" data-math-tex="...">`。
- 行内 `$` 遵循防误判规则：开头 `$` 后不能是空白或 `$`，结尾 `$` 前不能是空白且后面不能紧跟数字或 `$`；形如 `$5`、`$100` 的金额不当作公式。行内代码与围栏代码块中的 `$` 不提取。
- 浏览器端使用本地 vendored 的 KaTeX（`/static/katex/`，含字体与 `LICENSE`）由 `static/math.js` 渲染 `data-math-tex` 元素；htmx 局部换页后在 `htmx:afterSwap` 重新渲染新内容。未启用 JavaScript 时保留原始 TeX 文本作为回退；无法解析的公式由 KaTeX 显示错误源码而不阻断页面。

### 4.6 脚注

- 启用 goldmark `extension.Footnote`：正文 `[^n]` 渲染为带 `footnote-ref` 类的上标链接（`#fn:n`），文末定义渲染为 `<div class="footnotes" role="doc-endnotes">` 脚注列表并带回链；样式见 `static/app.css` 的 Footnotes 段。来源文件中的脚注定义需与正文引用使用同一编号。

### 4.7 原始 HTML 表格

- PDF 提取稿（如 OXR 输出）中的表格是原始 HTML `<table>...</table>` 块；渲染器保持关闭 goldmark 原始 HTML，但在解析前把这些表格替换为占位符，按白名单净化后在正文中重新注入：仅保留 `table` / `thead` / `tbody` / `tfoot` / `tr` / `td` / `th` 标签与数字型 `colspan` / `rowspan` 属性，文本做实体转义，其他标签（`script`、`img`、事件属性等）全部丢弃。
- 表格单元格内的 `$...$` 公式仍在净化后由 KaTeX 渲染；`AnalyzeMarkdown` 的纯文本（目录/搜索）用表格文本替代占位符。其他原始 HTML 仍被阻断，不开放 `html.WithUnsafe`。

## 5. 前端与 htmx 交互

### 5.1 布局

- 桌面：左侧/顶部导航（站点名、首页、搜索框），主内容区 `main#content`；文章右侧或文末展示本页目录与链入页面（若存在）。
- 移动：单列，目录可折叠；基础阅读不依赖 JavaScript。
- 风格：系统字体、OKLCH 或中性色 CSS 变量、自动适配 `prefers-color-scheme`；代码块、表格、引用块、提示、图片响应式处理。

### 5.2 htmx 渐进增强

- **站内导航**：
  - 链接同时保留普通 `href` 与 `hx-get` 属性；`hx-target="#content"`、`hx-push-url="true"`。
  - 服务端检测 `HX-Request: true`：仅返回 `content` 片段；普通请求返回完整布局。无 JS 时普通跳转照常工作。
  - 带 `#片段` 的链接走普通完整跳转，以保留浏览器锚点定位；不带片段的 `/wiki/`、`/sources/` 链接才加 htmx 属性。
  - 浏览器后退/前进通过 htmx history 或整页刷新恢复；片段内可用 `hx-swap-oob` 更新 `<title>`。
- **搜索**：
  - 搜索框 `<input name="q">` 触发 `hx-get="/search" hx-trigger="input changed delay:200ms"`，目标 `#search-results`。
  - htmx 请求返回结果列表片段（标题、摘要/命中片段）；按 Enter 走普通 GET `/search?q=...` 进入完整搜索结果页。
  - 空查询清空结果；无结果时显示提示，不报错。
- **不需要 JS 的部分**：页面渲染、目录、链入页面、普通链接、搜索表单提交。

### 5.3 模板拆分

```text
templates/
├── layout.html        # <html>、头部、搜索框、#content 容器
├── home.html          # 页面目录列表
├── page.html          # 渲染后的正文 + 目录 + 链入页面
├── source.html        # 来源阅读页
├── search.html        # 完整搜索结果页
└── fragments.html     # content 片段、搜索结果片段（或拆成独立文件）
```

模板用 `html/template`；仅渲染后的 Markdown HTML 以受控的 `template.HTML` 注入，其余字段全部自动转义。

## 6. 搜索与反向链接

- **页面索引**：启动/每次请求从 `wiki/*.md` 读取，提取 slug、H1、摘要引用块、H2/H3 标题、链接目标。
- **搜索**：大小写不敏感的子串匹配；范围 v1 为 wiki 页面正文 + 标题 + 摘要；按“标题命中 > 标题/摘要命中 > 正文命中”排序，返回标题、摘要与上下文片段，客户端之外全部在服务端生成并转义；结果限制 50 条。
- **反向链接**：解析 `p-` 链接目标，计算每页的链入页面列表，在页面底部/侧栏显示；不需要持久化索引，每次按当前文件重算（页面量小）。
- **目录**：从渲染前的 H2/H3 标题生成嵌套目录，链接到本页标题 id；没有 H2 的页面不显示目录区块。

## 7. 可靠性与安全

- 只读由代码结构保证：`store` 只使用 `os.ReadDir` / `os.Open` / `io.Reader`，不调用写文件 API；不生成 `index.md` / `log.md`。
- 所有用户输入（路径、查询串）都经过白名单/长度限制后使用；`html/template` 负责转义。
- Markdown 原始 HTML 关闭；外链 scheme 白名单；`go:embed` 只读模板与静态资源。
- 404、500 使用统一简单错误页；服务端日志只写标准错误输出。
- 文件不存在或被删除时返回 404，不创建任何占位文件；运行中修改 Markdown，下次刷新即可见。

## 8. 测试与验收

- `web/render_test.go`：内链/来源/图片/外链 URL 改写、锚点 id、引用上标、代码块不处理、危险 scheme 与原始 HTML 被拦截。
- `web/store_test.go`：页面扫描、摘要提取、搜索排序、反向链接、忽略 `.gitkeep` 与非法 slug。
- `web/handlers_test.go`：各路由 200/404/405，htmx 请求返回片段、普通请求返回完整 HTML，搜索 GET 参数，路径越界拒绝。
- **只读验收**：请求前后对比工作区文件列表与 mtime/hash，确认无任何新增或修改文件；不请求写方法也能正常浏览。
- 手动验收：`cd web && go test ./...`；`go run . -root .. -addr 127.0.0.1:8080` 打开首页/页面/来源/图片/搜索，禁用 JS 仍可阅读。

## 9. 实施顺序

1. `web/` 模块 + goldmark 渲染器 + 渲染测试。
2. 只读 `store`（扫描、摘要、链接、反向链接、搜索）+ 测试。
3. 路由与模板（首页、页面、来源、静态资源）+ 405/404 测试。
4. htmx 站内导航与搜索片段 + CSS 排版与响应式。
5. 只读验收测试、README 补充启动说明。

## 10. 已确认决策

1. 路由采用 `/wiki/{slug}`、`/sources/{path}`、`/assets/{path}`。
2. 引用 `[N]` 保持纯上标不跳转，遵循“不做跳转”的约定。
3. 搜索范围 v1 仅 wiki 页面，不搜索 `sources/`。
4. 首页按标题排序，不做最近更新或目录分组。
