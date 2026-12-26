<!-- 来源: https://restfulapi.net/ai-gateway-vs-mcp-gateway/ | 分类: AI / LLM | 原站标题: AI Gateway vs MCP Gateway | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# AI Gateway vs MCP Gateway

**An AI gateway is a proxy between our apps and LLM providers that controls model calls, and an MCP gateway is a proxy between AI agents and MCP servers that controls tool calls.** Both sit in the request path and apply keys, limits, policies and logs in one place, but they handle different traffic. The AI gateway sees prompts, models and tokens. The MCP gateway sees tools, arguments and the identity of the agent that calls them.

We use an AI gateway when several apps or teams call LLM providers and we need one set of keys, budgets and fallbacks. We use an MCP gateway when agents connect to many MCP servers and we need one place to decide which team may call which tool. A company that builds agents often ends up with both.

## 1. What Is an AI Gateway?

The following example shows the request that each gateway receives from the same support agent. The first request asks a model for text, and the second asks an MCP server to run a tool.

```textile
# AI gateway: a model call
POST /v1/chat/completions
Authorization: Bearer vk-support-123
{"model": "fast", "messages": [{"role": "user", "content": "Customer says the invoice total is wrong."}]}

# MCP gateway: a tool call
POST /mcp
Authorization: Bearer mcp-support-token
MCP-Protocol-Version: 2026-07-28
Mcp-Method: tools/call
Mcp-Name: crm__search_customers
{"jsonrpc": "2.0", "id": 2, "method": "tools/call",
 "params": {"name": "crm__search_customers", "arguments": {"query": "Ana"}}}
```

Notice what each gateway decides. The AI gateway picks a provider for the alias *fast*, a model name that the gateway maps to a real provider and model, and counts tokens against the team’s budget. The MCP gateway checks whether the support team may call *crm__search_customers* and forwards the call to the CRM server with the gateway’s own credential.

**An AI gateway is a reverse proxy for LLM traffic.** Our apps send model requests to the gateway instead of sending them to OpenAI, Anthropic or Google, and the gateway forwards each request to a provider that it chooses. Most AI gateways accept the [OpenAI Chat Completions format](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create), so an app switches to the gateway by changing the base URL and the API key.

The gateway holds the real provider keys, and each team or app gets its own key for the gateway, often called a virtual key. A leaked virtual key can be revoked without rotating the provider key, and the gateway knows which team sent each request.

### 1.1. What Does an AI Gateway Do?

Most AI gateways cover routing with fallback, token budgets, cost tracking, caching and guardrails. The comparison in [Section 3](#3-how-do-ai-gateways-and-mcp-gateways-differ-from-an-api-gateway) shows the limits, logs and caching, and two tasks need a closer look.

- The app asks for a model alias, such as *fast*, and the gateway maps the alias to a provider and model. When the provider returns an error or times out, the gateway tries the next provider in the list, which can keep the app available during some provider failures. Fallback still depends on a healthy compatible provider and the application’s data-handling policy.

- The gateway can mask personal data in prompts or block answers that break a content policy, so every app gets the same rules without its own code.

Suppose a company has three teams that call two LLM providers from five services. Without a gateway, each service stores provider keys, handles provider outages and reports its own costs. With a gateway, the services share one endpoint, and the platform team changes a provider in one place.

### 1.2. Why Does an AI Gateway Limit Tokens Instead of Requests?

An LLM provider bills by tokens, and a one-line question and a request with a 50-page document are both one request, so AI gateways often apply token budgets alongside request and concurrency limits, as [token-based rate limiting for LLM APIs](https://restfulapi.net/token-based-rate-limiting-llm-apis/) explains. When the budget is used up, the gateway returns [HTTP 429 Too Many Requests](https://restfulapi.net/http-status-429-too-many-requests/) with a *Retry-After* header, as [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html#section-4) allows.

## 2. What Is an MCP Gateway?

The [Model Context Protocol](https://restfulapi.net/mcp-vs-rest-api/) (MCP) is a protocol that lets an AI app discover and call tools, which are functions that an MCP server offers, such as *search_customers*. Messages are JSON-RPC requests, small JSON objects that name a method such as *tools/call*.

**An MCP gateway is a proxy that sits between MCP clients, such as an IDE or an agent platform, and many MCP servers.** The clients connect to one gateway endpoint instead of one endpoint per server, and the gateway forwards each MCP request to the right server. The gateway is itself an MCP server for the clients and an MCP client for the servers behind it.

Without a gateway, every developer configures every [MCP server](https://restfulapi.net/how-to-build-an-mcp-server/) in every tool, with its own credentials. Nobody has a full list of the servers in use, and nobody can see which agent called which tool.

### 2.1. What Does an MCP Gateway Do?

An MCP gateway works on tools, not on tokens. The tool policy and the audit log appear in the comparison in [Section 3](#3-how-do-ai-gateways-and-mcp-gateways-differ-from-an-api-gateway), and three more jobs need a closer look.

- The gateway calls *tools/list* on every server behind it and returns one merged list. Most gateways prefix each tool name with the server name, such as *crm__search_customers*, so two servers with a tool called *search* do not collide.

- The gateway checks the client’s token and calls the servers behind it with its own credentials. **The gateway never forwards the client’s token, because under the [MCP authorization rules](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization#token-handling) that token was issued for the gateway and not for the servers.** When a server needs the end user’s identity, the gateway gets a separate token for that server, for example with OAuth token exchange, as [OAuth for AI agents](https://restfulapi.net/oauth-for-ai-agents/) explains.

- Some gateways start local servers that talk over stdio (the standard input and output of a process) in containers and offer them to remote clients over [Streamable HTTP](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http).

In our example, two teams get different tool lists from the same two servers.

![Diagram of an MCP gateway that calls tools/list on a crm server and a tickets server with its own token, prefixes the tool names, and filters them by team. The support team sees crm__search_customers and tickets__get_ticket. The admin team also sees crm__delete_customer. The list is returned with cacheScope private, and calls to hidden tools get the error -32602 Unknown tool.](../images/885f94a62f-mcp-gateway-tool-catalog-per-team.png)

The merged tool list depends on the caller, so the gateway marks it as private and hides tools outside the team policy.

Suppose a company runs 15 internal MCP servers for CRM, tickets, billing and deployments, and 200 developers use them from their IDEs. With a gateway, a new developer adds one endpoint and gets the tools of the developer’s team, and the security team removes a risky tool for everyone in one change.

### 2.2. How Does the 2026-07-28 MCP Specification Help Gateways?

MCP 2026-07-28 removed the *Mcp-Session-Id* header and moved the protocol version into each request, so a gateway can send each request to any server instance without tracking sessions. A *tools/call* request also names the method and the tool in the [Mcp-Method and Mcp-Name headers](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http#standard-request-headers), so a gateway can route, rate limit and log by tool without parsing the body, and a server [rejects a request](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http#server-validation) whose headers do not match the body with HTTP 400 and error *-32020*. Every *tools/list* result carries *ttlMs* and *cacheScope* ([caching rules](https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/caching)), and a gateway that filters tools per team marks its merged list `"private"`, so a shared cache never gives one team’s list to another.

## 3. How Do AI Gateways and MCP Gateways Differ From an API Gateway?

A classic API gateway, such as one in front of our REST services, routes HTTP requests by path and method and limits requests per second. AI gateways and MCP gateways follow the same pattern, but each one has to understand a different part of the request.

![Diagram of three gateways. Web and mobile apps call REST and gRPC services through an API gateway that routes by path and limits requests per second. An AI agent calls LLM providers through an AI gateway that routes by model alias, limits tokens and money, and logs cost per team. The same agent calls MCP servers for CRM, tickets, billing and deployments through an MCP gateway that routes by tool name, allows tools per team and logs every call, using its own token toward the servers.](../images/31f9b7ca14-api-gateway-ai-gateway-mcp-gateway.png)

Each gateway understands a different kind of request, so it limits and logs a different unit.

The routing key and the unit for limits are the rows that decide which gateway a request needs.

|  | API gateway | AI gateway | MCP gateway |
| --- | --- | --- | --- |
| Traffic | Client apps to REST or gRPC services | Apps and agents to LLM providers | MCP clients and agents to MCP servers |
| Typical endpoint | Many paths, such as *GET /orders/42* | *POST /v1/chat/completions* | *POST /mcp* |
| Routing key | Path, method, host | Model name or alias | Tool name (*Mcp-Name*) and server prefix |
| Unit for limits | Requests per second | Tokens per minute, money per day | Tool calls per minute, per tool |
| Access control | API key or OAuth scope per route | Virtual key per team, allowed models | Allowed tools per team, user or agent |
| What it logs | Status code, latency | Tokens, cost, provider, model | Tool, arguments, caller, result |
| Failure handling | Retry, circuit breaker | Fallback to another provider or model | Error for the tool call, no fallback to another tool |
| Caching | HTTP responses | Answers to repeated prompts | Tool lists (*ttlMs*, *cacheScope*) |
| Response size and time | Small, milliseconds | Long, streamed, seconds | Small to large, depends on the tool |

The last two rows explain why a classic API gateway is not enough on its own. A model answer can take 30 seconds and arrive as a [server-sent event stream](https://restfulapi.net/streaming-llm-responses-server-sent-events/), and an API gateway with a 10-second timeout cuts it off. A tool call can delete data, so the MCP gateway has to know the tool and the caller, not only the URL.

## 4. AI Gateway vs MCP Gateway in One Agent Request

One user request to an agent passes through both gateways several times. The agent calls the model, the model asks for a tool, the agent calls the tool, and the agent sends the tool result back to the model.

![Sequence diagram of one agent request. The agent sends the question to the AI gateway, which routes it to provider alpha. The model asks for a tool call, the agent sends POST /mcp with Mcp-Name crm__search_customers to the MCP gateway, which calls the CRM server with its own token and returns the result. The agent sends the question and the tool result through the AI gateway again and gets the final answer. The AI gateway logs two model calls with tokens and cost, and the MCP gateway logs one tool call with its arguments.](../images/8200474e0c-agent-request-through-ai-and-mcp-gateway.png)

The AI gateway sees the prompts and tokens, while the MCP gateway sees the tool call and decides whether it is allowed.

For example, a support agent answers the question “Why is Ana’s invoice wrong?”. The AI gateway logs two model calls with 1,800 tokens for the support team. The MCP gateway logs one call to *crm__search_customers* with the argument `"Ana"`. A security review later needs the MCP gateway log, and a cost review needs the AI gateway log.

## 5. Which AI Gateways and MCP Gateways Are Available?

Our list covers open source projects and hosted services that publish their documentation, in alphabetical order. Each product gets new features every few months, so we name what the documentation says the product covers and test the features with our own traffic. **LiteLLM, Kong AI Gateway and agentgateway cover both gateway types, so one product can serve both roles.**

| Product | Type | Covers | Notes from the documentation |
| --- | --- | --- | --- |
| [agentgateway](https://agentgateway.dev/) | Open source, self-hosted | LLM, MCP, A2A | A Linux Foundation project with one data plane for LLM, MCP and agent-to-agent traffic. |
| [Cloudflare AI Gateway](https://developers.cloudflare.com/ai-gateway/) | Hosted | LLM | Analytics, logging, caching, rate limiting, retries and model fallback. |
| [Docker MCP Gateway](https://docs.docker.com/ai/mcp-catalog-and-toolkit/mcp-gateway/) | Open source, self-hosted | MCP | Runs MCP servers in isolated containers and injects their credentials. |
| [Kong AI Gateway](https://developer.konghq.com/ai-gateway/) | Self-hosted or hosted | LLM, MCP, A2A | One endpoint for LLM, MCP and agent-to-agent (A2A) traffic, with access control. |
| [LiteLLM](https://docs.litellm.ai/docs/simple_proxy) | Open source, self-hosted | LLM, MCP | OpenAI-compatible endpoint for many providers, virtual keys, spend tracking and MCP access by key or team. |
| [OpenRouter](https://openrouter.ai/docs/quickstart) | Hosted | LLM | One OpenAI-compatible API for many providers, with [model fallbacks](https://openrouter.ai/docs/guides/routing/model-fallbacks). |

The main trade-off is between self-hosted and hosted gateways. A self-hosted gateway, such as LiteLLM or agentgateway, runs on our own servers, so we control the gateway deployment and operate the service. Prompts still leave our network when the selected model provider is external. A hosted gateway, such as OpenRouter or Cloudflare AI Gateway, runs as a service, so we operate nothing, but every prompt passes through a third party.

## 6. Do We Need an AI Gateway or an MCP Gateway?

A gateway adds one network hop, one more service to run and one more place that can fail. For one app that calls one model, a client library with retries is enough, and a gateway pays off in these cases.

- We need an AI gateway when more than one team or service calls LLM providers, when we must report costs per team, when we want to switch providers without changing code, or when a provider outage must not stop our app.

- We need an MCP gateway when agents use more than a few MCP servers, when different teams may use different tools, when we must keep an audit log of tool calls, or when developers install MCP servers on their own and nobody knows which servers are in use.

- We may need both roles when a production platform has model-governance and tool-governance requirements. The AI gateway controls cost and model access, and the MCP gateway controls what the agents can do.

- We need neither yet when one developer uses one model and two local MCP servers for personal work.

Before we pick a product, we decide where prompts and tool arguments may go. A hosted gateway sees every prompt and every tool argument, which can conflict with rules for personal or customer data.

Give each boundary its own credential and audit identity. A request passing through two gateways should remain traceable to the same user and operation, but the model provider and each MCP server should receive only the credential intended for them. Do not use a correlation ID as proof of identity.

Fallback needs a clear stopping point. After partial streamed output or a tool action, starting another provider can duplicate work or change the answer midstream. Define which failures are retryable, whether another provider may receive the prompt, and how the client recognizes a failed or incomplete attempt.

## 7. AI Gateway and MCP Gateway Example in Python

The following example builds a small AI gateway and a small MCP gateway in one FastAPI app, with fake backends, so it runs without any API key. The file *backends.py* plays two LLM providers, *alpha* and *beta*, and two MCP servers, *crm* and *tickets*, and the file *gateway.py* holds both gateways on port 8000. We used Python 3.13, FastAPI 0.143.0 and Uvicorn 0.54.0, and the full code is in the [ai-gateway-vs-mcp-gateway-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/ai-gateway-vs-mcp-gateway-example).

| File | What it does |
| --- | --- |
| *gateway.py* | The AI gateway on *POST /v1/chat/completions* and the MCP gateway on *POST /mcp*. |
| *backends.py* | Two fake LLM providers and two fake MCP servers on port 9001. |
| *demo.py* | Sends one request to a gateway and prints the result. |
| *run_demo.sh* | Starts both apps and runs every case. |
| *OUTPUTS.txt* | The full output of *run_demo.sh*. |

### 7.1. How the AI Gateway Routes and Limits Requests

Each virtual key belongs to a team, with the model aliases the team may use and a token budget per minute. The alias *fast* maps to two providers in order, so the second one takes over when the first one fails.

```python
VIRTUAL_KEYS = {  # demo keys, a real gateway stores hashed keys in a database
    "vk-support-123": {"team": "support", "models": {"fast"}, "tokens_per_minute": 40},
    "vk-analytics-456": {"team": "analytics", "models": {"fast", "smart"}, "tokens_per_minute": 2000},
}
ROUTES = {  # alias -> providers in order of preference
    "fast": [("alpha", "alpha-mini"), ("beta", "beta-small")],
    "smart": [("beta", "beta-large")],
}
```

The gateway tries the providers in order and skips a provider that answers with HTTP 5xx. After a successful call, the gateway adds the real token count to the team’s usage and logs the cost.

```python
for provider, model in ROUTES[alias]:
    status, reply = post_json(f"{BACKEND}/{provider}/v1/chat/completions", {**body, "model": model},
                              {"Authorization": f"Bearer provider-key-for-{provider}"})
    if status >= 500:
        log({"gateway": "ai", "team": account["team"], "model": alias, "provider": provider,
             "result": f"{status}, trying next provider"})
        continue
    tokens = reply["usage"]["total_tokens"]
    USAGE[key] = (start, used + tokens)
```

### 7.2. How the MCP Gateway Filters Tools per Team

The MCP gateway merges the tools of both servers, prefixes each name with the server name, and keeps only the tools that the caller’s team may use. The merged list depends on the caller, so the gateway marks it as private.

```python
POLICY = {  # team -> tools it may see and call, "*" means every tool
    "support": {"crm__search_customers", "tickets__get_ticket"},
    "admin": {"*"},
}

for server in MCP_SERVERS:
    for tool in backend_call(server, "tools/list", {})["tools"]:
        name = f"{server}__{tool['name']}"
        if allowed(team, name):
            tools.append({**tool, "name": name})
# The list depends on the caller, so shared caches must not reuse it.
result = {"resultType": "complete", "tools": tools, "ttlMs": 60000, "cacheScope": "private"}
```

Before a call, the gateway checks that the tool exists on the server and that the team may use it. Both failures get the same JSON-RPC error, *-32602* with “Unknown tool”, which is the error code the MCP specification uses for unknown tools, so a team cannot find out which hidden tools exist. The function *backend_call()* sends every request to the MCP servers with the gateway’s own service token, never with the client’s token.

### 7.3. How to Start the Gateways and Send Test Requests

The script *run_demo.sh* starts the backends on port 9001 and the gateways on port 8000 and runs every case, and it needs curl. Windows users run the script in Git Bash or WSL.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/ai-gateway-vs-mcp-gateway-example
python3 -m venv .venv
source .venv/bin/activate        # Windows: .venv\Scripts\activate
pip install -r requirements.txt
./run_demo.sh
```

The first AI gateway cases send two requests with the alias *fast*. Before the second request, the script makes the provider *alpha* fail with HTTP 503.

```textile
$ python demo.py chat vk-support-123 fast 'Customer says the invoice total is wrong.'
HTTP 200
X-Gateway-Provider: alpha
answer: [alpha/alpha-mini] Summary: Customer says the invoice total is wrong
usage: {'prompt_tokens': 11, 'completion_tokens': 18, 'total_tokens': 29}

$ python demo.py chat vk-support-123 fast 'Refund request for order 1042.'
HTTP 200
X-Gateway-Provider: beta
answer: [beta/beta-small] Summary: Refund request for order 1042.
usage: {'prompt_tokens': 8, 'completion_tokens': 15, 'total_tokens': 23}
```

The app sent the same request both times, and only the *X-Gateway-Provider* header shows that *beta* answered the second one. The check before each call estimates only the prompt, so the answer’s tokens can push the usage past the budget. After two calls, the support team has used 52 tokens of a 40-token budget, and the third request gets HTTP 429.

```textile
$ python demo.py chat vk-support-123 fast 'Please summarize the full conversation history of this customer account for me.'
HTTP 429
Retry-After: 12
error: {'message': 'token budget for this minute is used up', 'type': 'rate_limit_error'}
```

The value of *Retry-After* is the number of seconds until the next minute starts, so it changes from run to run. A request for the alias *smart* gets HTTP 403, because the support key does not include that model.

The MCP gateway cases list the tools for two teams and call one allowed and one hidden tool. JSON-RPC errors travel inside an HTTP 200 response, and the demo prints only the *error* member of the last response, so the HTTP status alone does not show that the hidden tool call failed.

```textile
$ python demo.py tools mcp-support-token
HTTP 200
tools: crm__search_customers, tickets__get_ticket
cacheScope: private

$ python demo.py tools mcp-admin-token
HTTP 200
tools: crm__search_customers, crm__delete_customer, tickets__get_ticket
cacheScope: private

$ python demo.py call mcp-support-token crm__search_customers '{"query": "Ana"}'
HTTP 200
{"resultType": "complete", "content": [{"type": "text", "text": "crm.search_customers ran with {'query': 'Ana'}"}], "isError": false}

$ python demo.py call mcp-support-token crm__delete_customer '{"id": "c-7"}'
HTTP 200
{"code": -32602, "message": "Unknown tool: crm__delete_customer"}
```

The gateway log shows both gateways side by side. The AI gateway records the provider, tokens and cost of each model call, and the MCP gateway records the caller, tool and arguments of each tool call.

```textile
{"gateway": "ai", "team": "support", "model": "fast", "provider": "alpha", "tokens": 29, "cost_usd": "0.000012"}
{"gateway": "ai", "team": "support", "model": "fast", "provider": "alpha", "result": "503, trying next provider"}
{"gateway": "ai", "team": "support", "model": "fast", "provider": "beta", "tokens": 23, "cost_usd": "0.000014"}
{"gateway": "ai", "team": "support", "model": "fast", "result": "429", "used": 52}
{"gateway": "mcp", "team": "support", "tool": "crm__search_customers", "arguments": {"query": "Ana"}, "result": "ok"}
{"gateway": "mcp", "team": "support", "tool": "crm__delete_customer", "result": "denied"}
```

### 7.4. How to Use Real Providers and Servers

Replace the URLs in *ROUTES* and *MCP_SERVERS* with real provider endpoints and MCP servers, and load the provider keys and the service token from a secret store. Replace the demo tokens with OAuth tokens issued for the gateway, as described in [OAuth for AI agents](https://restfulapi.net/oauth-for-ai-agents/). For production traffic, a maintained gateway from [Section 5](#5-which-ai-gateways-and-mcp-gateways-are-available) also covers streaming, retries with timeouts, and storage for keys and usage, which this example leaves out.

## 8. Conclusion

An AI gateway and an MCP gateway both centralize keys, limits and logs, but for different traffic. The AI gateway handles model calls with model aliases, token budgets and provider fallback, and the MCP gateway handles tool calls with per-team tool policies, its own backend credentials and an audit log. A production agent platform can implement those roles in one product, separate services, or application code, according to its scale and requirements. For the API design side of agents, see [designing REST APIs for AI agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/).

## 9. References

- [MCP specification 2026-07-28, Streamable HTTP transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http)

- [MCP specification 2026-07-28, Caching](https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/caching)

- [MCP specification 2026-07-28, Authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)

- [MCP specification 2026-07-28, Tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [OpenAI API reference, Create chat completion](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)

- [RFC 6585, Additional HTTP Status Codes (429 Too Many Requests)](https://www.rfc-editor.org/rfc/rfc6585.html#section-4)

- [LiteLLM, AI Gateway](https://docs.litellm.ai/docs/simple_proxy)

- [LiteLLM, MCP Gateway](https://docs.litellm.ai/docs/mcp)

- [OpenRouter, Quickstart](https://openrouter.ai/docs/quickstart)

- [Cloudflare AI Gateway documentation](https://developers.cloudflare.com/ai-gateway/)

- [Docker MCP Gateway documentation](https://docs.docker.com/ai/mcp-catalog-and-toolkit/mcp-gateway/)

- [agentgateway](https://agentgateway.dev/)

- [Kong AI Gateway documentation](https://developer.konghq.com/ai-gateway/)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/ai-gateway-vs-mcp-gateway-example)
