# 提取与校验说明

本文件夹收录 REST API Tutorial（https://restfulapi.net/）侧边栏列出的全部文章，按原站侧边栏分类组织为 6 个子目录，另附站点目录、共享图片与本说明。

## 目录结构

```text
sources/restfulapi-net/
├── site-index.md              # 原站侧边栏分类与全部文章入口（含 HTTP 状态码子菜单层级）
├── extraction.md              # 本说明
├── images/                    # 全书共享图片素材（251 个 PNG/SVG/JPG）
├── learn-rest/                # Learn REST：3 篇
├── guides/                    # Guides：22 篇
├── tech-how-to/               # Tech – How To：20 篇
├── faqs/                      # FAQs：3 篇
├── resources/                 # Resources：34 篇（含 HTTP 状态码子菜单 24 篇）
└── ai-llm/                    # AI / LLM：22 篇
```

共 104 个侧边栏入口、103 篇独立文章：「Designing REST APIs for AI Agents」同时出现在 Guides 与 AI / LLM 两个分类，仅保存一份文件（`tech-how-to/designing-rest-apis-for-ai-agents.md`），在站点目录中注明重复入口。每个提取稿开头保留来源 URL、分类、原站标题、发布日期与更新日期注释，正文以原站标题为 H1；图片统一以 `../images/<file>` 相对路径引用。

## 提取方式

- 2026 年 12 月 26 日从首页 HTML 解析 `.inside-left-sidebar` 侧边栏，得到 6 个分类与 104 个文章入口；通过 WordPress REST API（`/wp-json/wp/v2/posts`、`/pages`）获取对应文章的结构化正文 HTML（全部 103 篇命中，无遗漏）。
- 用 BeautifulSoup 递归把正文 HTML 转为 Markdown：标题、段落、列表、引用、代码块（带语言标记）、表格、图片与图注均按语义转换；正文中的内嵌链接保持原样，不转成引用式链接。
- 原站图片全部下载到 `images/` 并按 URL 哈希去重，共 251 个文件；逐篇核对引用，251 个文件全部被正文引用，无失效路径、无远端图片 URL 残留。

## 已知留白

- 提取稿保留原站英文原文与行文风格，未按中文 wiki 风格改写；部分代码样例内含原始 HTML 片段（如 SSE 示例中的完整页面），属正文内容，不是转换残留。
- WordPress 正文不含侧边栏、评论区、相关文章与站点导航；若需核对页面在线版本，可按文件头的来源 URL 访问原站。
