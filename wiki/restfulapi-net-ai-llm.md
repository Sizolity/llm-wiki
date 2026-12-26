# REST API Tutorial：AI 与 MCP（AI / LLM）

> 原站「AI / LLM」分类下的全部文章索引与主题概览，共 22 个入口。

原站「AI / LLM」分类聚焦大模型与智能体生态中的 API 设计，主体是模型上下文协议（MCP）：MCP 与 REST API、CLI 的对比、服务器构建步骤、工具/资源/提示三类原语、stdio 与 Streamable HTTP 传输、OAuth 授权、安全风险、长任务扩展、交互式 UI 与连接错误排查[1]。

其余文章覆盖 A2A 协议、Agent Client Protocol、AI 网关与 MCP 网关、OpenAPI 转 MCP 服务器、OpenAI 兼容 API、Responses API 与 Chat Completions 对比、SSE 流式输出、按 token 限流，以及面向 API 文档的 llms.txt[1]。

本分类的侧边栏目录与提取说明分别见 [1]、[2]。

## 文章清单

下表按原站侧边栏顺序列出本分类的全部文章；编号与文末参考条目一一对应[1]。

| 原站文章 | 引用 |
| --- | --- |
| Designing REST APIs for AI Agents: A Practical Guide | [3] |
| MCP vs REST API: Turning a REST API into an MCP Server | [4] |
| How to Build an MCP Server, Step by Step | [5] |
| OAuth for AI Agents: Securing Agent Access to REST APIs | [6] |
| Streaming LLM Responses in REST APIs with Server-Sent Events | [7] |
| Token-Based Rate Limiting for LLM and AI Agent APIs | [8] |
| What Is an OpenAI-Compatible API | [9] |
| Agent Skills vs MCP | [10] |
| MCP Tools vs Resources vs Prompts | [11] |
| A2A Protocol Explained (A2A vs MCP) | [12] |
| MCP Tasks for Long-Running Tool Calls | [13] |
| Responses API vs Chat Completions API | [14] |
| MCP Server Authorization with OAuth: Spec and Python Example | [15] |
| MCP Apps, Interactive UI in MCP | [16] |
| Agent Client Protocol (ACP) Explained | [17] |
| MCP Security Risks and Best Practices | [18] |
| MCP vs CLI for AI Agents | [19] |
| AI Gateway vs MCP Gateway | [20] |
| From OpenAPI to an MCP Server: Generated vs Curated Tools | [21] |
| MCP Transports, stdio vs Streamable HTTP (2026 Stateless Spec) | [22] |
| llms.txt for API Documentation | [23] |
| MCP Server Connection Errors and How to Fix Them | [24] |

## 本地收录

本分类的提取稿位于 `sources/restfulapi-net/ai-llm/`，图片统一存于 `sources/restfulapi-net/images/`；提取方式、图片数量与已知留白见 [2]。文章在原站侧边栏中的位置与层级见 [1]。

## 相关页面

- [REST API Tutorial（restfulapi.net）文章合集][p-restfulapi-net]

## 参考

1. [站点目录：侧边栏分类与文章清单][c-site-index]
2. [提取与校验说明][c-extraction]
3. [Designing REST APIs for AI Agents: A Practical Guide][c-designing-rest-apis-for-ai-agents]（AI / LLM，原站 tech-how-to/designing-rest-apis-for-ai-agents.md）
4. [MCP vs REST API: Turning a REST API into an MCP Server][c-mcp-vs-rest-api]（AI / LLM，原站 ai-llm/mcp-vs-rest-api.md）
5. [How to Build an MCP Server, Step by Step][c-how-to-build-an-mcp-server]（AI / LLM，原站 ai-llm/how-to-build-an-mcp-server.md）
6. [OAuth for AI Agents: Securing Agent Access to REST APIs][c-oauth-for-ai-agents]（AI / LLM，原站 ai-llm/oauth-for-ai-agents.md）
7. [Streaming LLM Responses in REST APIs with Server-Sent Events][c-streaming-llm-responses-server-sent-events]（AI / LLM，原站 ai-llm/streaming-llm-responses-server-sent-events.md）
8. [Token-Based Rate Limiting for LLM and AI Agent APIs][c-token-based-rate-limiting-llm-apis]（AI / LLM，原站 ai-llm/token-based-rate-limiting-llm-apis.md）
9. [What Is an OpenAI-Compatible API][c-openai-compatible-api]（AI / LLM，原站 ai-llm/openai-compatible-api.md）
10. [Agent Skills vs MCP][c-agent-skills-vs-mcp]（AI / LLM，原站 ai-llm/agent-skills-vs-mcp.md）
11. [MCP Tools vs Resources vs Prompts][c-mcp-tools-resources-prompts]（AI / LLM，原站 ai-llm/mcp-tools-resources-prompts.md）
12. [A2A Protocol Explained (A2A vs MCP)][c-a2a-protocol]（AI / LLM，原站 ai-llm/a2a-protocol.md）
13. [MCP Tasks for Long-Running Tool Calls][c-mcp-tasks-extension]（AI / LLM，原站 ai-llm/mcp-tasks-extension.md）
14. [Responses API vs Chat Completions API][c-responses-api-vs-chat-completions]（AI / LLM，原站 ai-llm/responses-api-vs-chat-completions.md）
15. [MCP Server Authorization with OAuth: Spec and Python Example][c-mcp-server-authorization]（AI / LLM，原站 ai-llm/mcp-server-authorization.md）
16. [MCP Apps, Interactive UI in MCP][c-mcp-apps]（AI / LLM，原站 ai-llm/mcp-apps.md）
17. [Agent Client Protocol (ACP) Explained][c-agent-client-protocol]（AI / LLM，原站 ai-llm/agent-client-protocol.md）
18. [MCP Security Risks and Best Practices][c-mcp-security]（AI / LLM，原站 ai-llm/mcp-security.md）
19. [MCP vs CLI for AI Agents][c-mcp-vs-cli]（AI / LLM，原站 ai-llm/mcp-vs-cli.md）
20. [AI Gateway vs MCP Gateway][c-ai-gateway-vs-mcp-gateway]（AI / LLM，原站 ai-llm/ai-gateway-vs-mcp-gateway.md）
21. [From OpenAPI to an MCP Server: Generated vs Curated Tools][c-openapi-to-mcp-server]（AI / LLM，原站 ai-llm/openapi-to-mcp-server.md）
22. [MCP Transports, stdio vs Streamable HTTP (2026 Stateless Spec)][c-mcp-transports-stdio-vs-streamable-http]（AI / LLM，原站 ai-llm/mcp-transports-stdio-vs-streamable-http.md）
23. [llms.txt for API Documentation][c-llms-txt]（AI / LLM，原站 ai-llm/llms-txt.md）
24. [MCP Server Connection Errors and How to Fix Them][c-mcp-server-connection-errors]（AI / LLM，原站 ai-llm/mcp-server-connection-errors.md）

[p-restfulapi-net]: ./restfulapi-net.md
[c-site-index]: ../sources/restfulapi-net/site-index.md
[c-extraction]: ../sources/restfulapi-net/extraction.md
[c-designing-rest-apis-for-ai-agents]: ../sources/restfulapi-net/tech-how-to/designing-rest-apis-for-ai-agents.md
[c-mcp-vs-rest-api]: ../sources/restfulapi-net/ai-llm/mcp-vs-rest-api.md
[c-how-to-build-an-mcp-server]: ../sources/restfulapi-net/ai-llm/how-to-build-an-mcp-server.md
[c-oauth-for-ai-agents]: ../sources/restfulapi-net/ai-llm/oauth-for-ai-agents.md
[c-streaming-llm-responses-server-sent-events]: ../sources/restfulapi-net/ai-llm/streaming-llm-responses-server-sent-events.md
[c-token-based-rate-limiting-llm-apis]: ../sources/restfulapi-net/ai-llm/token-based-rate-limiting-llm-apis.md
[c-openai-compatible-api]: ../sources/restfulapi-net/ai-llm/openai-compatible-api.md
[c-agent-skills-vs-mcp]: ../sources/restfulapi-net/ai-llm/agent-skills-vs-mcp.md
[c-mcp-tools-resources-prompts]: ../sources/restfulapi-net/ai-llm/mcp-tools-resources-prompts.md
[c-a2a-protocol]: ../sources/restfulapi-net/ai-llm/a2a-protocol.md
[c-mcp-tasks-extension]: ../sources/restfulapi-net/ai-llm/mcp-tasks-extension.md
[c-responses-api-vs-chat-completions]: ../sources/restfulapi-net/ai-llm/responses-api-vs-chat-completions.md
[c-mcp-server-authorization]: ../sources/restfulapi-net/ai-llm/mcp-server-authorization.md
[c-mcp-apps]: ../sources/restfulapi-net/ai-llm/mcp-apps.md
[c-agent-client-protocol]: ../sources/restfulapi-net/ai-llm/agent-client-protocol.md
[c-mcp-security]: ../sources/restfulapi-net/ai-llm/mcp-security.md
[c-mcp-vs-cli]: ../sources/restfulapi-net/ai-llm/mcp-vs-cli.md
[c-ai-gateway-vs-mcp-gateway]: ../sources/restfulapi-net/ai-llm/ai-gateway-vs-mcp-gateway.md
[c-openapi-to-mcp-server]: ../sources/restfulapi-net/ai-llm/openapi-to-mcp-server.md
[c-mcp-transports-stdio-vs-streamable-http]: ../sources/restfulapi-net/ai-llm/mcp-transports-stdio-vs-streamable-http.md
[c-llms-txt]: ../sources/restfulapi-net/ai-llm/llms-txt.md
[c-mcp-server-connection-errors]: ../sources/restfulapi-net/ai-llm/mcp-server-connection-errors.md
