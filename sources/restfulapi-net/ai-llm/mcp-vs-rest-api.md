<!-- 来源: https://restfulapi.net/mcp-vs-rest-api/ | 分类: AI / LLM | 原站标题: MCP vs REST API: Turning a REST API into an MCP Server | 发布: 2026-10-02 | 更新: 2026-10-22 -->

# MCP vs REST API: Turning a REST API into an MCP Server

MCP vs REST API usually means deciding whether your REST API also needs an interface for AI applications. The Model Context Protocol (MCP) lets those applications discover and call tools through a standard protocol. A REST API exposes resources, such as orders, that clients access through methods such as GET and POST.

**Keep the REST API for applications and services; add an MCP server when compatible AI applications need to discover and use its capabilities.** The MCP server can call the existing REST API rather than replace it. Our Python example exposes three order tools, calls them from a test client, and connects them to an AI agent.

## 1. What MCP Is, in REST Terms

Anthropic introduced MCP in November 2024 and [donated it](https://www.anthropic.com/news/donating-the-model-context-protocol-and-establishing-of-the-agentic-ai-foundation) to the Agentic AI Foundation under the Linux Foundation in December 2025. This example uses version 2026-07-28 of the [MCP specification](https://modelcontextprotocol.io/specification/2026-07-28). Three components work together when an AI application calls a tool.

- The *host* is the AI application the user talks to, such as Claude Desktop, Claude Code, or an IDE agent. It manages interactions with a large language model (LLM), which can run locally or through a remote service.

- The *MCP client* is the component inside the host that communicates with a server. It retrieves tool definitions, sends approved calls, and receives results.

- The *MCP server* exposes capabilities to clients. In our example, each tool calls one endpoint of the Orders REST API.

An MCP server can expose three kinds of capability:

- *Tools* are functions the application can invoke, often after the model chooses a tool and its arguments.

- *Resources* expose data at a Uniform Resource Identifier (URI), an address the client uses to request that data.

- *Prompts* are reusable message templates that a host can offer to the user.

Tools are enough for this example because the agent needs to find, read, and cancel orders. The host makes tool definitions available to the model, then the MCP client sends the selected call; the model does not open the connection itself.

![Diagram: an AI application with an LLM and an MCP client calls the MCP server with POST /mcp tools/call. The MCP server calls the Orders REST API with GET /orders. A web app keeps calling the REST API directly.](../images/e5b6fe99dd-mcp-server-in-front-of-rest-api.png)

The MCP server is a thin adapter for AI clients. Web apps and partners keep calling the REST API directly.

MCP exchanges messages using [JSON-RPC 2.0](https://www.jsonrpc.org/specification), a format for calling a named operation and returning its result. Requests name a *method*, such as *tools/list* or *tools/call*, and can include arguments in *params*. Responses contain a *result* or an *error*; they do not repeat the request’s method field.

A transport defines how those messages move between the client and server. With *stdio*, the host starts a server process and exchanges JSON messages through its standard input and output streams. With *Streamable HTTP* in protocol version 2026-07-28, the client sends requests to one endpoint, such as */mcp*, using POST. The server returns a JSON response or a Server-Sent Events (SSE) stream that carries events for the request.

Protocol version 2026-07-28 makes requests self-contained. Each request carries protocol metadata in its *_meta* object inside *params*, rather than depending on the earlier *initialize* handshake or *Mcp-Session-Id* session mechanism. This makes it easier to route requests to different server instances, provided those instances have access to the required application data.

A client can call *server/discover* to read the server’s supported versions and capabilities. Servers that support older protocol versions can still use the corresponding session behavior for those clients. Sampling, Roots, and Logging were deprecated in this revision; older integrations may still use them.

## 2. MCP vs REST API: The Main Differences

The main difference is how the client learns what it can do. A REST integration usually follows an API contract supplied through documentation or an OpenAPI description. An MCP client can retrieve tool definitions at runtime, and the host can present them to a model for tool selection. REST APIs can also be called by agents; MCP standardizes the discovery and invocation interface those agents use.

| Topic | REST API | MCP server |
| --- | --- | --- |
| Who calls it | Any HTTP client, including application or agent code | An MCP client, often acting on a model’s tool selection |
| How calls are found | An API contract, commonly documented with OpenAPI | Tool definitions retrieved with *tools/list* |
| URLs and methods | Resource URLs and HTTP methods such as GET, POST, PUT, PATCH, and DELETE | One POST endpoint with Streamable HTTP 2026-07-28; process streams with stdio |
| Message format | Any JSON shape (or other media types) | JSON-RPC 2.0 |
| Errors | HTTP status codes and a response body | Tool failures in *isError* results, JSON-RPC errors, or HTTP transport errors |
| Caching | HTTP response caching with *Cache-Control* and validators such as *ETag* | List-result hints such as *ttlMs* and *cacheScope*; not a general cache for tool execution |
| State | Requests do not depend on stored client session context | Self-contained requests in 2026-07-28; older revisions have different session rules |
| Authentication | Chosen by the API, such as API keys, tokens, or mutual TLS | The HTTP authorization framework is based on OAuth 2.1; stdio credentials come from the environment |
| Versioning | URL or header versions that you choose | Protocol version on every request: in *_meta*, and over HTTP also in the *MCP-Protocol-Version* header |
| Built for | Apps, services and partners | AI assistants and agents |

With Streamable HTTP, the method name moves into the JSON-RPC body rather than selecting an HTTP verb or path. A successfully delivered tool result can also contain a failure, so an HTTP 200 response alone does not tell us whether the tool succeeded.

### 2.1. The Same Lookup on Both Wires

We sent the same lookup for a missing order to both servers from the example in Section 4. The REST API answered with [HTTP 404 Not Found](https://restfulapi.net/http-status-404-not-found/). The MCP server answered with HTTP 200, because the JSON-RPC message itself was fine, and marked the result with *isError: true*. The host can pass that error text to the model so it can choose a useful next action.

![Side by side: the REST API answers GET /orders/ord_9999 with HTTP 404 Not Found, while the MCP server answers the same lookup with HTTP 200 OK and isError true.](../images/78fff6f32d-rest-404-vs-mcp-iserror.png)

In this example, the REST API returns HTTP 404 for the missing order. The MCP server delivers an HTTP 200 response whose tool result has *isError: true*. The diagram omits *_meta*; HTTP and protocol failures can still use other error responses.

The MCP request is also longer. It carries three headers that copy values from the body: *MCP-Protocol-Version*, *Mcp-Method* and *Mcp-Name*. Version 2026-07-28 added them so that gateways and rate limiters can route a call without parsing the JSON. The server checks that the headers match the body and rejects the request when they differ, as the troubleshooting table in Section 8 shows.

## 3. When to Add an MCP Server to a REST API

**Add an MCP server when several compatible AI applications need a common way to discover and use your API.** You expose the tools once, while each host supplies an MCP client. Check the host’s supported transport, protocol version, and authorization flow; implementing MCP does not guarantee that every host supports the same combination.

If you control one agent that needs only a few endpoints, direct *function calling* may be enough. You describe the available functions in the model request, and your application executes the selected REST call. MCP can supply the tools behind that same interaction, but adds a protocol endpoint or process to operate. Choose it when shared discovery and reuse justify that additional work.

![Decision tree: if no AI agents use the API, keep REST only. If your own agent calls a few endpoints, use function calling. If many AI apps should use it, add an MCP server. Otherwise start with REST.](../images/ec34533ab5-do-you-need-an-mcp-server.png)

Add an MCP server when many different AI applications should use your API without custom code for each one.

In this design, the REST API stays in place. Web applications, mobile applications, and partners keep calling it directly, and the MCP server becomes another client. An MCP server can also call a database or another service; wrapping REST is the design we use here.

## 4. Build an MCP Server for an */orders* REST API

Let’s build an example with three Python files. *orders_api.py* is a small REST API for orders. *orders_mcp.py* is the MCP server that wraps it. *try_client.py* lists the tools and calls them, the same way an AI application would. You can get all the files, with a README and the run commands, from the [restfulapi-examples repository on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-vs-rest-api-example).

The official [MCP Python SDK](https://py.sdk.modelcontextprotocol.io/) handles protocol messages, tool schemas, and transports. Our code defines the tools and the REST requests they make. The example uses *mcp* 2.2.0 and protocol version 2026-07-28; the package versions are pinned below.

### 4.1. Set Up the Project

Create a project folder and save these versions in *requirements.txt*. A virtual environment keeps the project’s packages separate from other Python installations. The pinned *mcp* 2.2.0 package declares Python 3.10 or newer; use Python 3.11 for this example. Newer SDK releases may have a higher minimum, so keep the pins when following the commands below.

```text
mcp==2.2.0
fastapi==0.142.2
uvicorn==0.54.0
httpx==0.28.1
```

Create and activate the environment, then install the packages. These commands use a Unix shell; in Windows PowerShell, use *python -m venv .venv* and *./.venv/Scripts/Activate.ps1* for the first two lines.

```text
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

### 4.2. Write the REST API

The REST API has three endpoints: list orders with optional filters, get one order, and cancel a pending order. It keeps the orders in memory, so every restart brings back the same three orders. Cancelling a shipped order returns [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/), which matters later when we look at errors.

```text
"""A small REST API for orders. Run: uvicorn orders_api:app --port 8080"""
from fastapi import FastAPI, HTTPException, Query
from pydantic import BaseModel

app = FastAPI(title="Orders API", version="1.0.0")

class Order(BaseModel):
    id: str
    customer: str
    status: str
    total: float


ORDERS = {
    "ord_1001": Order(id="ord_1001", customer="Asha", status="shipped", total=59.90),
    "ord_1002": Order(id="ord_1002", customer="Ben", status="pending", total=120.00),
    "ord_1003": Order(id="ord_1003", customer="Asha", status="pending", total=18.50),
}


@app.get("/orders", response_model=list[Order])
def list_orders(status: str | None = Query(None), customer: str | None = Query(None)):
    result = list(ORDERS.values())
    if status:
        result = [o for o in result if o.status == status]
    if customer:
        result = [o for o in result if o.customer.lower() == customer.lower()]
    return result


@app.get("/orders/{order_id}", response_model=Order)
def get_order(order_id: str):
    if order_id not in ORDERS:
        raise HTTPException(status_code=404, detail=f"Order {order_id} not found")
    return ORDERS[order_id]


@app.post("/orders/{order_id}/cancel", response_model=Order)
def cancel_order(order_id: str):
    order = get_order(order_id)
    if order.status != "pending":
        raise HTTPException(status_code=409, detail=f"Only pending orders can be cancelled; {order_id} is {order.status}")
    order.status = "cancelled"
    return order
```

Start the API on port 8080 and request the pending orders from a second terminal. This endpoint returns a JSON array containing Ben’s order and Asha’s pending order. REST itself does not require array responses; this is the contract of our list endpoint.

```text
# Terminal 1
$ uvicorn orders_api:app --port 8080

# Terminal 2
$ curl -s "http://127.0.0.1:8080/orders?status=pending"
[{"id":"ord_1002","customer":"Ben","status":"pending","total":120.0},{"id":"ord_1003","customer":"Asha","status":"pending","total":18.5}]
```

### 4.3. Write the MCP Server

The MCP server is a Python program. The *mcp.tool()* decorator, placed above a function, registers that function as a tool. The SDK uses the function name, its docstring (the description in triple quotes), and its type hints (the declared argument and return types) to build the tool definition.

That definition includes a JSON Schema, a machine-readable description of the accepted arguments. The host can make it available to the model when selecting tools. Inside each function, *httpx*, a Python HTTP client, sends the corresponding request to the REST API.

```text
"""MCP server that wraps the Orders REST API.

Run over stdio:            python orders_mcp.py
Run over Streamable HTTP:  python orders_mcp.py http
"""
import os
import sys
from typing import Annotated, Literal

import httpx
from pydantic import BaseModel, Field

from mcp.server import MCPServer
from mcp.server.mcpserver.exceptions import ToolError
from mcp.types import ToolAnnotations

API_BASE = os.environ.get("ORDERS_API_URL", "http://127.0.0.1:8080")

mcp = MCPServer("orders")


class Order(BaseModel):
    id: str
    customer: str
    status: str
    total: float


async def call_api(method: str, path: str, params: dict | None = None):
    async with httpx.AsyncClient(base_url=API_BASE, timeout=10) as http:
        resp = await http.request(method, path, params=params)
    if resp.status_code >= 400:
        # ToolError passes this text to the model. Other exceptions are hidden.
        detail = resp.json().get("detail", resp.text)
        raise ToolError(f"HTTP {resp.status_code}: {detail}")
    return resp.json()


@mcp.tool(annotations=ToolAnnotations(readOnlyHint=True))
async def find_orders(
    status: Literal["pending", "shipped", "cancelled"] | None = None,
    customer: Annotated[str | None, Field(description="Customer name, for example Asha")] = None,
) -> list[Order]:
    """Find orders. Both filters are optional."""
    params = {k: v for k, v in {"status": status, "customer": customer}.items() if v}
    return [Order(**o) for o in await call_api("GET", "/orders", params)]


@mcp.tool(annotations=ToolAnnotations(readOnlyHint=True))
async def get_order(order_id: str) -> Order:
    """Get one order by its id, for example ord_1002."""
    return Order(**await call_api("GET", f"/orders/{order_id}"))


@mcp.tool(annotations=ToolAnnotations(destructiveHint=True, idempotentHint=False))
async def cancel_order(order_id: str) -> Order:
    """Cancel a pending order. Shipped orders cannot be cancelled.
    Ask the user to confirm before calling this tool."""
    return Order(**await call_api("POST", f"/orders/{order_id}/cancel"))


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "http":
        mcp.run(transport="streamable-http")
    else:
        mcp.run()
```

The model receives the tool definitions, not these Python function bodies. Five parts of the code determine what the client can discover and what happens when a tool runs:

- Tool names are verbs that a person would use: *find_orders*, *get_order* and *cancel_order*. These names describe the action more clearly than the generated operation IDs in Section 5.1.

- The *status* filter is a *Literal* type (a fixed list of allowed values), so the input schema lists the three allowed values. A model can still propose an invalid value such as “open”, but the SDK rejects it before the function runs.

- *get_order* and *cancel_order* return one *Order*; *find_orders* returns a list. The SDK derives an *outputSchema*, which describes the return value, and can provide it as both text content and *structuredContent*, the JSON result client code can read directly.

- The annotations mark the two read tools with *readOnlyHint* and *cancel_order* with *destructiveHint*. A host can use these hints to ask the user before a risky call.

- *call_api()* converts the example API’s JSON error responses into a *ToolError*. Its message reaches the client as a tool failure. Unexpected exceptions are sanitized by the SDK, so their internal details stay on the server. A non-JSON error response would need additional handling in a production adapter.

The *cancel_order* docstring describes the cancellation rule and asks for confirmation. These are instructions for the host and model, not an access-control mechanism. The example API enforces the pending-order rule, but does not authenticate users or verify a confirmation. Keep both servers on localhost; a deployed version needs authorization and an enforced approval flow.

### 4.4. Run the Server and Call the Tools

The same server runs over both transports. With stdio, the client starts the server itself. With Streamable HTTP, we start the server first, and it listens on *http://127.0.0.1:8000/mcp*. The test client uses the SDK’s *Client* class, which picks the transport from its argument: a URL means HTTP, and *StdioServerParameters* means a child process.

```text
"""List the tools of the orders MCP server and call two of them.

python try_client.py         -> starts orders_mcp.py over stdio
python try_client.py http    -> connects to http://127.0.0.1:8000/mcp
"""
import asyncio
import json
import sys

from mcp import Client, StdioServerParameters


async def main() -> None:
    if len(sys.argv) > 1 and sys.argv[1] == "http":
        server = "http://127.0.0.1:8000/mcp"
    else:
        server = StdioServerParameters(command=sys.executable, args=["orders_mcp.py"])

    async with Client(server) as client:
        print("protocol:", client.protocol_version)

        tools = await client.list_tools()
        for tool in tools.tools:
            print("tool:", tool.name, "-", tool.description.splitlines()[0])

        result = await client.call_tool("find_orders", {"status": "pending"})
        print("find_orders:", json.dumps(result.structured_content))

        result = await client.call_tool("cancel_order", {"order_id": "ord_1001"})
        print("cancel_order: is_error =", result.is_error)
        print("  ", result.content[0].text)


asyncio.run(main())
```

Keep the REST API running on port 8080. Activate the same virtual environment in each terminal, start the MCP server in a second terminal, and run the client in a third one. The output lists three tools, returns two pending orders, and reports the rejected cancellation of a shipped order.

```text
# Terminal 2
$ python orders_mcp.py http

# Terminal 3
$ python try_client.py http
protocol: 2026-07-28
tool: find_orders - Find orders. Both filters are optional.
tool: get_order - Get one order by its id, for example ord_1002.
tool: cancel_order - Cancel a pending order. Shipped orders cannot be cancelled.
find_orders: {"result": [{"id": "ord_1002", "customer": "Ben", "status": "pending", "total": 120.0}, {"id": "ord_1003", "customer": "Asha", "status": "pending", "total": 18.5}]}
cancel_order: is_error = True
   Error executing tool cancel_order: HTTP 409: Only pending orders can be cancelled; ord_1001 is shipped
```

Running *python try_client.py* without an argument starts the server over stdio and prints the same lines. For protocol version 2026-07-28, the requests carry the version metadata rather than using the earlier initialization handshake. The SDK wrapped the list in a *result* key, and the HTTP 409 from the REST API reached the client as readable text, thanks to *ToolError*.

### 4.5. Look at the Raw MCP Request

A direct curl request shows the message that the SDK otherwise builds for us. A *tools/call* request is a POST with three MCP headers and a JSON-RPC body. The *_meta* object inside *params* carries the protocol version and the client capabilities.

```text
curl -s -i http://127.0.0.1:8000/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2026-07-28' \
  -H 'Mcp-Method: tools/call' \
  -H 'Mcp-Name: get_order' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_order","arguments":{"order_id":"ord_1002"},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}'
```

The server answered with a single JSON object. We added line breaks and replaced the escaped JSON text in *content* with the words “(the order as JSON text)”, because it repeats the order data.

```text
HTTP/1.1 200 OK
content-type: application/json

{"jsonrpc":"2.0","id":1,"result":{
  "content":[{"text":"(the order as JSON text)","type":"text"}],
  "isError":false,
  "resultType":"complete",
  "structuredContent":{"id":"ord_1002","customer":"Ben","status":"pending","total":120.0},
  "_meta":{"io.modelcontextprotocol/serverInfo":{"name":"orders","version":""}}}}
```

Every result carries *resultType* since version 2026-07-28. The value *complete* means the call is finished. The value *input_required* means the server needs another round of input before it can finish, for example to request user input. The cancellation tool above does not implement that flow; its confirmation request is only in the docstring.

### 4.6. Connect a Real AI Agent

The recorded agent example uses [Claude Code](https://code.claude.com/docs/en/mcp) 2.1.287 in headless mode: it receives one prompt from the command line and exits after answering. Save this HTTP server configuration in *mcp-config.json*. Other hosts can use different configuration files and supported options.

```text
{"mcpServers": {"orders": {"type": "http", "url": "http://127.0.0.1:8000/mcp"}}}
```

The *allowedTools* flag preapproves these three tools for this run. Hosts apply their own permission rules, so an interactive session does not necessarily ask before every call. Here, even *cancel_order* is preapproved; its docstring asks the model for confirmation, but neither the flag nor the server code enforces a separate user approval.

```text
claude -p "Which orders are still pending? Then cancel ord_1001." \
  --mcp-config mcp-config.json --strict-mcp-config \
  --allowedTools "mcp__orders__find_orders,mcp__orders__get_order,mcp__orders__cancel_order"
```

The agent called two tools and then stopped. First it called *find_orders* with *status* set to *pending*. Then it called *get_order* for *ord_1001*. The returned order was already shipped, and the agent did not call *cancel_order*. This behavior is consistent with the tool description, although the trace alone does not prove which instruction determined the model’s choice.

![Sequence diagram of a real run: the user asks for pending orders and to cancel ord_1001. The agent calls find_orders and get_order, the MCP server calls the REST API, and the agent skips cancel_order because the order has shipped.](../images/ecd23cdb7b-mcp-agent-run-sequence.png)

The recorded run contains two read calls and no cancellation call for the shipped order.

The final answer (with its Markdown formatting removed) and the REST API log confirm it. Only two GET requests reached the API, and no cancel request was sent.

```text
Two orders are pending:
- ord_1002: Ben, total 120
- ord_1003: Asha, total 18.50

I didn't cancel ord_1001. It has already shipped (Asha, total 59.90), and shipped orders can't be cancelled.

If you meant a different order, such as ord_1002 or ord_1003, tell me which one. I'll ask you to confirm before I cancel it.

# REST API log
INFO:     127.0.0.1:42038 - "GET /orders?status=pending HTTP/1.1" 200 OK
INFO:     127.0.0.1:42048 - "GET /orders/ord_1001 HTTP/1.1" 200 OK
```

In a second run, we asked the agent to cancel *ord_1003* and confirmed in the same message. It called *cancel_order* once, and the REST API logged *POST /orders/ord_1003/cancel* with HTTP 200. Model behavior can vary, so these recorded runs illustrate possible behavior rather than guarantee that a model will always follow the description.

For Claude Desktop and other hosts that start servers over stdio, the config uses a *command* and *args* instead of a *url*. We did not test this config, so check your host’s documentation for the file location.

```text
{"mcpServers": {"orders": {"command": "python", "args": ["/path/to/orders_mcp.py"], "env": {"ORDERS_API_URL": "http://127.0.0.1:8080"}}}}
```

To click through the tools without a model, use the [MCP Inspector](https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector). It shows each tool’s schema, lets you call it with your own arguments and displays the raw result. Start it with *npx @modelcontextprotocol/inspector* (it needs Node.js).

## 5. How to Turn REST Endpoints into Good Tools

The host chooses which tool definitions to make available to the model. A large, overlapping set makes selection harder and uses more of the model’s context, the input it can consider in one request. **Start with tools that describe the tasks the user wants to perform.** One tool can call several endpoints when those calls form a single task.

### 5.1. Why Generated Tools Are a Weak Start

Tools such as [FastMCP’s OpenAPI integration](https://gofastmcp.com/integrations/openapi) turn an OpenAPI file into MCP tools with one line of code. This gives us a starting point, but generated names and descriptions may need editing. Our FastAPI app produced the operation IDs and summaries in this table, and a generator would use them as tool names and descriptions.

| Endpoint | Generated operationId | Generated summary |
| --- | --- | --- |
| GET /orders | list_orders_orders_get | List Orders |
| GET /orders/{order_id} | get_order_orders__order_id__get | Get Order |
| POST /orders/{order_id}/cancel | cancel_order_orders__order_id__cancel_post | Cancel Order |

The names repeat the URL, and the summaries say nothing about filters, allowed values or the rule that shipped orders cannot be cancelled. If you generate tools, fix the OpenAPI file first. Give every operation a clear *operationId* and *description*, list allowed values with *enum*, and review the resulting names and input schemas. The *operationId* identifies an operation in the OpenAPI document; it does not have to repeat its URL.

### 5.2. Design Rules for Agent-Friendly Tools

These rules come from the MCP specification, from our test runs and from common practice. Our guide on [designing REST APIs for AI agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/) covers the REST side of the same ideas.

- Name each tool after the task, with a verb: *find_orders*, not *orders_get*. The spec recommends names of 1 to 128 characters that use only letters, digits and the symbols _ – and . (no spaces).

- Write the description for a new colleague. Say what the tool does, what each filter means and any rule the model must respect, such as “ask the user before calling”.

- Put limits into the input schema with enums, formats and required fields. The schema describes the accepted arguments, and the SDK validates them before your function runs. Business rules, such as whether an order can be cancelled, still belong in application code.

- Return small results. Send only the fields the model needs and cap list sizes, because every returned token fills the model’s context window.

- Combine endpoints when one task needs several calls. A *get_order_with_items* tool can call two endpoints and return one answer.

- Keep write tools few and clearly marked. Use *destructiveHint* and a description that asks for confirmation, and keep the real permission check in the REST API.

- Return the tools in the same order every time. The spec asks for a deterministic order, so hosts can cache the list.

## 6. Errors: HTTP Status Codes vs isError

Within JSON-RPC, MCP distinguishes protocol errors from tool execution errors. The distinction tells the host whether a call failed at the protocol level or returned a tool failure; it does not guarantee that a model can recover. HTTP can also reject a request before tool execution, for example with HTTP 401 or HTTP 403.

- A ***protocol error*** is a JSON-RPC error object, used when the request itself is broken, for example when a header does not match the body.

- A *tool execution error* is a tool result with *isError: true*. It can describe an execution failure or invalid arguments rejected before the function runs.

The [tools section of the spec](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) lists API failures, invalid input and business rule errors as tool execution errors, and says clients should show them to the model so it can correct itself.

When the upstream REST API rejects an operation, return a tool failure with a clear, safe explanation. Include the HTTP status code and the relevant reason, rather than relying on the code alone to tell the model what to do. The table maps common REST errors to the message a tool should return. The REST half of this mapping is explained in our page on [designing error responses](https://restfulapi.net/rest-api-error-handling/).

| REST API response | What the tool result should say |
| --- | --- |
| HTTP 400 or HTTP 422 with field errors | Which field is wrong and which values are allowed |
| HTTP 401 or HTTP 403 | Whether authentication is required or the operation is forbidden, without exposing tokens or internal details |
| HTTP 404 | That the resource is unavailable; suggest a lookup tool only when the caller may discover those resources |
| HTTP 409 | The business rule, as in our cancel example |
| HTTP 429 | That the limit was reached, including a delay from *Retry-After* when the API supplies one |
| HTTP 500, HTTP 503 or a timeout | That the service could not complete the request; retry a write only when duplicate effects are prevented |

One trap is specific to the Python SDK, and we hit it in our first version. When a tool raises an ordinary exception, the SDK hides its message and the model sees only “Error executing tool cancel_order”. Raise *ToolError* with a safe message for an expected tool failure. SDK validation failures can also produce readable tool errors; protocol exceptions take a separate path. Let other exceptions stay hidden, because their text can contain stack traces or internal URLs.

## 7. Security for an MCP Server in Front of Your API

An AI application can receive untrusted text inside tool results, such as an order note supplied by a customer. If it follows that text as an instruction, the customer may influence which action the agent takes. This is *prompt injection*, and it can affect agents using REST directly as well as MCP. Keep tool results separate from application instructions and enforce permissions outside the model.

- Check the *Origin* header and bind local servers to *127.0.0.1*. The [Streamable HTTP rules](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http) require servers to reject an invalid *Origin* with HTTP 403 to stop DNS rebinding attacks, where a web page in the user’s browser tries to reach a server on localhost. The Python SDK does this by default on localhost: our request with *Origin: https://evil.example* got an HTTP 403 response.

- Protect remote servers with OAuth. Authorization is optional at the protocol level; a remote server exposing private data or write operations needs access controls. When using the standard HTTP authorization framework, the [MCP authorization rules](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization) are based on OAuth 2.1, and the server must publish OAuth Protected Resource Metadata ([RFC 9728](https://www.rfc-editor.org/rfc/rfc9728.html)). Stdio servers should read credentials from environment variables instead.

- Never pass the user’s token through. The spec says an MCP server must not accept or forward tokens that were not issued for it. When the MCP server calls your REST API, it uses its own credentials or a token issued for the REST API. Our [REST API authentication](https://restfulapi.net/rest-api-authentication/) guide covers the options.

- Keep authorization in the REST API. Clients must treat tool annotations such as *readOnlyHint* as untrusted hints, so the REST API must still check who may cancel which order.

- Require approval for destructive actions. Hosts should let users review and deny sensitive calls, but the exact prompts depend on their permission settings. A description or *destructiveHint* alone cannot prove that approval happened.

- Rate limit tool calls. An agent can call a tool in a loop far faster than a person, and the spec requires servers to rate limit tool calls. Your [API throttling](https://restfulapi.net/rest-api-throttling/) rules still apply behind it.

- Record the caller, tool name, outcome, and a request identifier so you can audit an action. Redact credentials and sensitive argument values instead of recording every argument verbatim. Our guide to [logging and auditing](https://restfulapi.net/logging-and-auditing-in-rest-apis/) explains what to record.

## 8. Troubleshooting Common MCP Server Errors

Most problems with a new MCP server come from headers, transports or hidden error messages. We triggered the first four errors on purpose against the example server, and the table quotes the real messages. The last two are common problems we did not reproduce.

| What you see | Cause | Fix |
| --- | --- | --- |
| HTTP 400 with “Bad Request: Missing session ID” | The request had no *MCP-Protocol-Version* header, so the SDK fell back to the 2025 rules: it answered with JSON-RPC code -32600 and even sent an *mcp-session-id* header | Send *MCP-Protocol-Version: 2026-07-28* on every POST |
| HTTP 400 with code -32020, “mcp-name header does not match the request body” | *Mcp-Name* said *cancel_order*, but the body called *get_order* | Build the headers from the body; SDK clients do this for you |
| HTTP 403 with “Invalid Origin header” | The request came with an *Origin* that the server does not allow | Allow your own origins in the transport security settings; do not turn the check off |
| A tool error that only says “Error executing tool cancel_order” | The tool raised a normal exception, so the SDK hid the message | Raise *ToolError* with a message for the model |
| A stdio server hangs, or the client reports invalid JSON | Something wrote to stdout, which may carry only MCP messages | Write logs and debug output to stderr |
| The agent does not see a new tool | The host still uses its cached tool list | Reconnect the server or restart the host |

## 9. Conclusion

Keep REST for the resource API and use MCP when compatible AI applications need shared tool discovery and invocation. In this example, the MCP server adapts three order operations without changing the REST endpoints. Tool descriptions guide selection, schemas validate arguments, and the REST API enforces the cancellation rule. Production access controls and approval checks must work even when a model ignores the description.

The three Python files separate the resource API, MCP adapter, and protocol client. The Claude Desktop configuration remains untested. Try changing one tool description and comparing the selected calls, while keeping the REST API’s permission and business-rule checks independent of the model.

## 10. References

These references describe protocol version 2026-07-28 and the SDK used by the example.

- [MCP specification, version 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28)

- [Key changes in version 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/changelog)

- [MCP Streamable HTTP transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http)

- [MCP stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio)

- [MCP tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [MCP authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)

- [MCP Python SDK documentation](https://py.sdk.modelcontextprotocol.io/)

- [MCP Inspector](https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector)

- [Source code for this article on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-vs-rest-api-example)

- [JSON-RPC 2.0 specification](https://www.jsonrpc.org/specification)

- [RFC 9728: OAuth 2.0 Protected Resource Metadata](https://www.rfc-editor.org/rfc/rfc9728.html)

- [Anthropic: Donating MCP and establishing the Agentic AI Foundation](https://www.anthropic.com/news/donating-the-model-context-protocol-and-establishing-of-the-agentic-ai-foundation)

- [Claude Code: connect to MCP servers](https://code.claude.com/docs/en/mcp)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-vs-rest-api-example)
