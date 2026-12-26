# REST API Tutorial（restfulapi.net）文章合集

> 按原站侧边栏六个分类收录的 REST、HTTP、API 设计与 AI Agent/MCP 主题文章合集。

REST API Tutorial（https://restfulapi.net/）是以 REST 架构风格、HTTP 语义与 API 设计实践为主题的技术博客。本工作区按原站侧边栏的六个分类，完整收录其列出的 104 个文章入口，对应 103 篇独立文章；其中「Designing REST APIs for AI Agents」同时列在 Guides 与 AI / LLM 两个分类，仅保留一份提取稿[1]、[2]。

## 分类导航

| 原站分类 | 主题 | 文章数 | wiki 页面 |
| --- | --- | --- | --- |
| Learn REST | REST 基础 | 3 | [REST API Tutorial：REST 基础][p-restfulapi-net-learn-rest] |
| Guides | 设计指南 | 22 | [REST API Tutorial：设计指南][p-restfulapi-net-guides] |
| Tech – How To | 实践教程 | 20 | [REST API Tutorial：实践教程][p-restfulapi-net-tech-how-to] |
| FAQs | 常见问题 | 3 | [REST API Tutorial：常见问题][p-restfulapi-net-faqs] |
| Resources | 参考资料 | 34 | [REST API Tutorial：参考资料][p-restfulapi-net-resources] |
| AI / LLM | AI 与 MCP | 22 | [REST API Tutorial：AI 与 MCP][p-restfulapi-net-ai-llm] |

## 本地收录

文章全文按原站分类存入 `sources/restfulapi-net/<分类>/`：包括 `learn-rest/`、`guides/`、`tech-how-to/`、`faqs/`、`resources/` 与 `ai-llm/`，每篇保留来源 URL、分类、原站标题与发布日期注释；正文由 WordPress REST API 获取的结构化 HTML 转换而来，表格、代码块与内嵌链接按语义转写，原站图片统一下载到 `images/` 并以相对路径引用[2]。完整入口层级见站点目录[1]。

## 参考

1. [站点目录：侧边栏分类与文章清单][c-site-index]
2. [提取与校验说明][c-extraction]

## 外部链接

- [REST API Tutorial 原站][u-site]

[c-site-index]: ../sources/restfulapi-net/site-index.md
[c-extraction]: ../sources/restfulapi-net/extraction.md
[u-site]: https://restfulapi.net/
[p-restfulapi-net-learn-rest]: ./restfulapi-net-learn-rest.md
[p-restfulapi-net-guides]: ./restfulapi-net-guides.md
[p-restfulapi-net-tech-how-to]: ./restfulapi-net-tech-how-to.md
[p-restfulapi-net-faqs]: ./restfulapi-net-faqs.md
[p-restfulapi-net-resources]: ./restfulapi-net-resources.md
[p-restfulapi-net-ai-llm]: ./restfulapi-net-ai-llm.md
