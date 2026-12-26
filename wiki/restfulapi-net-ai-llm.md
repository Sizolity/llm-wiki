# REST API Tutorial：AI 与 MCP（AI / LLM）

> 原站「AI / LLM」分类的全部 22 篇文章，按原站侧边栏顺序编号。

原站「AI / LLM」分类聚焦大模型与智能体生态中的 API 设计，主体是模型上下文协议（MCP）及相关协议与网关。

## 主题分组

以下按原站侧边栏顺序分组列出本分类文章，编号与文末参考条目一一对应：

- **Agent 接口、MCP 基础与流式响应**：[1]、[2]、[3]、[4]、[5]、[6]。
- **兼容接口、协议比较、授权与限流**：[7]、[8]、[9]、[10]、[11]、[12]。
- **MCP 进阶、安全与网关**：[13]、[14]、[15]、[16]、[17]、[18]。
- **OpenAPI 转换、传输、文档与排障**：[19]、[20]、[21]、[22]。

## 本地收录

本分类的提取稿位于 `sources/restfulapi-net/ai-llm/`，图片统一存于 `sources/restfulapi-net/images/`；完整目录层级与提取方式见[文章合集][p-restfulapi-net]。

## 相关页面

- [REST API Tutorial（restfulapi.net）文章合集][p-restfulapi-net]

## 参考

1. [Designing REST APIs for AI Agents: A Practical Guide][c-designing-rest-apis-for-ai-agents]（侧边栏：REST APIs for AI Agents）
2. [MCP vs REST API: Turning a REST API into an MCP Server][c-mcp-vs-rest-api]（侧边栏：MCP vs REST API）
3. [How to Build an MCP Server, Step by Step][c-how-to-build-an-mcp-server]（侧边栏：How to Build an MCP Server）
4. [OAuth for AI Agents: Securing Agent Access to REST APIs][c-oauth-for-ai-agents]（侧边栏：OAuth for AI Agents）
5. [Streaming LLM Responses in REST APIs with Server-Sent Events][c-streaming-llm-responses-server-sent-events]（侧边栏：Streaming LLM Responses）
6. [Token-Based Rate Limiting for LLM and AI Agent APIs][c-token-based-rate-limiting-llm-apis]（侧边栏：Token-Based Rate Limiting for LLM）
7. [What Is an OpenAI-Compatible API][c-openai-compatible-api]
8. [Agent Skills vs MCP][c-agent-skills-vs-mcp]
9. [MCP Tools vs Resources vs Prompts][c-mcp-tools-resources-prompts]
10. [A2A Protocol Explained (A2A vs MCP)][c-a2a-protocol]（侧边栏：A2A Protocol – A2A vs MCP）
11. [MCP Tasks for Long-Running Tool Calls][c-mcp-tasks-extension]（侧边栏：MCP for Long-Running Tool Calls）
12. [Responses API vs Chat Completions API][c-responses-api-vs-chat-completions]
13. [MCP Server Authorization with OAuth: Spec and Python Example][c-mcp-server-authorization]（侧边栏：MCP Server Auth with OAuth）
14. [MCP Apps, Interactive UI in MCP][c-mcp-apps]（侧边栏：Interactive UI in MCP）
15. [Agent Client Protocol (ACP) Explained][c-agent-client-protocol]（侧边栏：Agent Client Protocol）
16. [MCP Security Risks and Best Practices][c-mcp-security]（侧边栏：MCP Security Risks）
17. [MCP vs CLI for AI Agents][c-mcp-vs-cli]（侧边栏：MCP vs CLI）
18. [AI Gateway vs MCP Gateway][c-ai-gateway-vs-mcp-gateway]
19. [From OpenAPI to an MCP Server: Generated vs Curated Tools][c-openapi-to-mcp-server]（侧边栏：From OpenAPI to MCP Server）
20. [MCP Transports, stdio vs Streamable HTTP (2026 Stateless Spec)][c-mcp-transports-stdio-vs-streamable-http]（侧边栏：MCP Transports, stdio vs Streamable HTTP）
21. [llms.txt for API Documentation][c-llms-txt]
22. [MCP Server Connection Errors and How to Fix Them][c-mcp-server-connection-errors]（侧边栏：MCP Server Connection Errors）

[p-restfulapi-net]: ./restfulapi-net.md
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
