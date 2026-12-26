<!-- 来源: https://restfulapi.net/mcp-transports-stdio-vs-streamable-http/ | 分类: AI / LLM | 原站标题: MCP Transports, stdio vs Streamable HTTP (2026 Stateless Spec) | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP Transports, stdio vs Streamable HTTP (2026 Stateless Spec)

**An MCP transport is the channel that carries Model Context Protocol messages between a client and a server, and the specification defines two of them, stdio and Streamable HTTP.** With stdio, the client starts the server as a child process and exchanges one JSON message per line over the process’s standard input and output. With Streamable HTTP, the client sends every message as an HTTP POST to one endpoint, and the server answers with JSON or with a stream of server-sent events.

We use stdio for MCP servers that run on the same machine as the AI app, such as a file system tool that an IDE starts. We use Streamable HTTP for MCP servers that run as a shared service, such as a company CRM server that many users reach over the network.

## 1. What Is an MCP Transport?

The following example sends the same tool call over both transports to the small order server from our example project. The JSON-RPC message is identical, and only the framing changes, which is how a transport marks where one message ends and the next one starts. Our client trims the *_meta* field with the protocol version from the printed messages.

```textile
# stdio: one line on the server's stdin, one line back on its stdout
>> {"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": {"name": "get_order_status", "arguments": {"order_id": "A-1001"}}}
<< {"jsonrpc": "2.0", "id": 3, "result": {"resultType": "complete", "content": [{"type": "text", "text": "shipped"}], "isError": false}}

# Streamable HTTP: an HTTP POST with routing headers, an HTTP response
>> POST /mcp  Mcp-Method: tools/call Mcp-Name: get_order_status
<< HTTP 200 application/json
   {"jsonrpc": "2.0", "id": 3, "result": {"resultType": "complete", "content": [{"type": "text", "text": "shipped"}], "isError": false}}
```

Notice that the request has no session ID and no handshake before it. Since the 2026-07-28 revision of the specification, every MCP request carries its own protocol version, so a client can send a tool call as its first message over either transport.

MCP messages are [JSON-RPC 2.0](https://www.jsonrpc.org/specification) requests, responses and notifications. A transport, which the specification also calls a binding, defines how these messages are framed and delivered, how a client cancels a request, and how the connection ends. [The specification states](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports) that protocol semantics are identical on every transport, so choosing a transport does not change what *tools/list* means. The tools visible to a caller can still depend on authorization and server configuration.

The 2026-07-28 revision moved all protocol metadata into the message body. Every request carries its protocol version and client capabilities in the *_meta* object of its parameters, with keys such as *io.modelcontextprotocol/protocolVersion*. The transport adds no session state of its own, which makes both transports simpler than in earlier revisions.

### 1.1. How Does the stdio Transport Work?

In the [stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio), the client, which runs inside the host app such as an IDE, launches the MCP server as a subprocess, with a command such as *python stdio_server.py* or *npx some-server*. The client writes requests to the server’s standard input, and the server writes responses and notifications to its standard output.

The rules are short.

- Each message is one line of JSON without raw newlines.

- The server writes only MCP messages to stdout. Logs go to stderr, and the client does not treat stderr output as an error.

- The client cancels a request with a *notifications/cancelled* message, because all requests share the same two streams.

- The client shuts the server down by closing its stdin, and terminates a server that does not exit in time, for example with SIGTERM and then SIGKILL.

- After an unexpected exit, the client should restart the server and reconnect. It can retry lost reads, but it must establish whether a write already succeeded before repeating that write.

The most common stdio bug is a *print()* call or a library log line that writes to stdout. The client reads a line that is not JSON, and the connection fails. **A stdio server must send every log line to stderr.**

### 1.2. How Does the Streamable HTTP Transport Work?

In the [Streamable HTTP transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http), the server offers one endpoint, such as *https://mcp.example.com/mcp*. Every client message is a separate HTTP POST to that endpoint with one JSON-RPC message in the body, and the *Accept* header must list both *application/json* and *text/event-stream*.

For each request, the server picks one of two response types, and the client must accept both. A single JSON object with *Content-Type: application/json* fits a short operation. A [server-sent events (SSE)](https://restfulapi.net/streaming-llm-responses-server-sent-events/) stream that belongs to that one request fits a long operation, with progress notifications first and the final response last. The image shows both cases next to the stdio flow.

![Two sequence diagrams. On the left, a client starts a stdio server process, writes a tools/call line to its stdin, and reads three progress notifications and the response from its stdout. The client cancels with notifications/cancelled and shuts the server down by closing stdin, and the server logs to stderr. On the right, a client sends POST tools/call with Mcp-Method and Mcp-Name headers and gets 200 application/json, then sends a tools/call with a progressToken and gets a text/event-stream with progress events and the response. Closing the stream cancels the request, and subscriptions/listen opens a long-lived stream for change notifications.](../images/4c308e666a-mcp-stdio-vs-streamable-http-message-flow.png)

Both transports carry the same JSON-RPC messages, but stdio uses lines on two pipes while Streamable HTTP uses one POST per message.

Every POST also carries headers that copy fields of the body. The header *MCP-Protocol-Version* holds the protocol version, *Mcp-Method* holds the method, and *Mcp-Name* holds the tool, prompt or resource name, so gateways can route and rate limit without parsing JSON. The server rejects a request whose headers do not match the body with HTTP 400 and the JSON-RPC error `-32020` (HeaderMismatch).

Streamable HTTP is reachable over the network, so the server must validate the *Origin* header and answer an unknown origin with [HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/), which blocks DNS rebinding from web pages. A local HTTP server should also listen on *127.0.0.1* only, and a remote server should require authentication, in most cases an OAuth access token as described in the [MCP authorization specification](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization).

A client cancels an HTTP request that streams its answer by closing the SSE response stream of that request. Change notifications, such as *notifications/tools/list_changed*, come on a separate long-lived stream that the client opens with a *subscriptions/listen* request.

## 2. stdio vs Streamable HTTP Compared

The two transports carry the same messages, but they differ in who starts the server, who can reach it and how the server scales. The comparison applies to the 2026-07-28 revision.

|  | stdio | Streamable HTTP |
| --- | --- | --- |
| Who starts the server | The client, as a child process | The server runs on its own, for example in a container |
| Clients per server process | One | Many |
| Where it runs | Same machine as the client | Anywhere on the network |
| Message framing | One JSON message per line | One HTTP POST per message |
| Response | Lines on stdout | JSON object or SSE stream per request |
| Authentication | None in the protocol, the process runs with the user’s rights | Recommended, in most cases an OAuth 2.1 bearer token on every request |
| Scaling | One process per client | Any number of instances behind a load balancer, since requests are stateless |
| Typical use | Local tools for one user, such as files, Git or a local database | Shared services for many users, such as CRM, tickets or deployments |

![Comparison of deployments. With stdio, an IDE on one laptop and a chat app on another laptop each start their own Git server as a child process, with no port and no token. With Streamable HTTP, 300 clients reach a load balancer that spreads requests over three server instances, with an OAuth token on every request and an Origin check, and any instance can answer any request because the protocol is stateless since 2026-07-28.](../images/9406cd8e61-mcp-stdio-vs-streamable-http-deployment.png)

A stdio server serves one client on one machine, while a Streamable HTTP server serves many clients from any number of instances.

Suppose a team builds an MCP server for its ticket system. During development, each developer runs the server over stdio from the IDE, which needs no network setup and no tokens. In production, the same server code runs over Streamable HTTP behind the company’s OAuth login, so 300 support agents share three instances and nobody installs anything.

## 3. What Changed in the 2026-07-28 Stateless Specification?

The 2026-07-28 revision removed connection-level state from MCP. The [changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog) lists six changes that affect transports.

- No more *initialize* handshake. Every request carries its protocol version and client capabilities in *_meta*, and a client can send a tool call as its first message.

- A new method, *server/discover*, returns the server’s supported versions, capabilities and identity. Servers must implement it, and clients may call it first.

- No more protocol-level sessions. Streamable HTTP dropped the *Mcp-Session-Id* header, and a server that needs state across calls returns an ID, such as a cart ID, in a tool result.

- No more standalone GET stream for server messages. Change notifications use *subscriptions/listen*. SSE streams cannot be resumed with *Last-Event-ID*, so a client re-sends a request whose stream broke, with a new request ID.

- Servers no longer send their own JSON-RPC requests to clients. When a server needs input, such as a user confirmation, it returns an *InputRequiredResult*, and the client retries the original request with the answer.

- The *Mcp-Method* and *Mcp-Name* headers are required on Streamable HTTP POST requests.

A request for a version that the server does not support gets the error *-32022* (*UnsupportedProtocolVersionError*) with the list of supported versions, and [the client picks one of them](https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning#protocol-version-negotiation) and retries. On Streamable HTTP, this error comes with HTTP 400.

![Side-by-side comparison of Streamable HTTP in revisions 2025-03-26 to 2025-11-25 and in revision 2026-07-28. The older revisions start with initialize, use the Mcp-Session-Id header with sticky load balancing, open a standalone SSE stream with GET, resume streams with Last-Event-ID and use only the MCP-Protocol-Version header. Revision 2026-07-28 accepts any request first with the version in _meta, has no session, uses subscriptions/listen and InputRequiredResult, re-sends lost requests with a new ID, and requires Mcp-Method and Mcp-Name headers checked against the body.](../images/59f3fb8e45-mcp-streamable-http-2025-vs-2026-07-28.png)

The 2026-07-28 revision removed the handshake, the session and the GET stream, so every POST stands on its own.

The stateless model changes how we deploy HTTP servers. Before 2026-07-28, a load balancer needed sticky sessions, a setting that sends all requests with the same *Mcp-Session-Id* to the same instance, or the instances needed a shared session store. Under the 2026-07-28 rules, requests no longer require a connection-scoped MCP session. Any instance can answer a request only if it can also reach the application data and job state that the request needs.

## 4. How to Migrate to Streamable HTTP and the Stateless Specification

Most servers in use today were written for one of three older setups. The steps depend on which setup the server uses today.

### 4.1. How to Migrate From the HTTP+SSE Transport

The HTTP+SSE transport from protocol version 2024-11-05 used two endpoints, a GET endpoint that opened an SSE stream and a separate POST endpoint for client messages. The transport [has been deprecated since 2025-03-26](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http#http+sse-transport-2024-11-05), and the [deprecated registry](https://modelcontextprotocol.io/specification/2026-07-28/deprecated) sets its earliest removal to three months after SEP-2596 reaches Final. **Do not start a new server on HTTP+SSE, because new clients may drop the transport.**

1. Add one MCP endpoint, such as */mcp*, that accepts POST requests and answers with JSON or with an SSE stream per request.

2. Move every message that the server sent on the long-lived SSE stream to the response of the request it belongs to.

3. Keep the old GET and POST endpoints running during the transition, so older clients still work.

4. Remove the old endpoints once our clients use the new endpoint.

The specification also describes the fallback for clients that must talk to both kinds of server. The client sends a POST first, and when the server answers HTTP 400, 404 or 405 without a modern JSON-RPC error, the client tries a GET to find the old SSE endpoint.

### 4.2. How to Migrate From 2025-11-25 Streamable HTTP

A server written for revisions 2025-03-26 to 2025-11-25 already has the right endpoint, so the changes are inside the protocol.

- Stop requiring *initialize*. Read the protocol version from *_meta* or the *MCP-Protocol-Version* header, and answer unknown versions with `-32022`.

- Implement *server/discover*.

- Stop issuing *Mcp-Session-Id*. Move session state into explicit IDs that tools return and receive as arguments, bound to the user from the access token.

- Answer GET and DELETE on the endpoint with HTTP 405, and ignore *Mcp-Session-Id* and *Last-Event-ID* from older clients.

- Validate *Mcp-Method* and *Mcp-Name* against the body.

- Replace server-to-client requests, such as elicitation (a question to the user), with *InputRequiredResult* replies.

A dual-version server, one that also serves older clients, keeps the old behavior for requests that use an older protocol version. The [versioning page](https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning) has a compatibility matrix for such servers. The official MCP Python SDK v2 [serves both revisions at once](https://py.sdk.modelcontextprotocol.io/whats-new/), so its *streamable_http_app()* answers a 2025-era client’s *initialize* and a 2026-era client’s requests from the same endpoint.

### 4.3. How to Move a Server From stdio to Streamable HTTP

A stdio server becomes an HTTP server without changes to its tool code, because the message handling is the same. We add the HTTP endpoint and authentication, bind to the right interface, and move any secrets that the stdio server read from the user’s environment into the server’s own configuration. With the Python SDK v2, the switch is one argument, `mcp.run()` for stdio and `mcp.run(transport="streamable-http", port=8000)` for HTTP, as the [running your server](https://py.sdk.modelcontextprotocol.io/run/) page shows. Our example in [Section 6](#6-mcp-stdio-vs-streamable-http-example-in-python) runs the same *core.py* behind both transports.

The transport switch also changes the trust boundary. A shared service must obtain the caller’s identity from verified credentials rather than from a customer ID supplied by the model. Keep per-user authorization in the tools and the underlying API even when all requests enter through one endpoint.

For multiple HTTP instances, store shared business state in a database or job service. Protocol statelessness removes the MCP session dependency; it does not copy an in-memory cart, export or task from one process to another. Route explicit state handles to storage that every permitted instance can access.

## 5. Which MCP Transport Should We Choose?

The choice follows from who starts the server and how many people use it. A server that runs on the user’s machine needs no open port when the host starts it over stdio.

| Situation | Transport |
| --- | --- |
| One user, the server needs local files, Git repositories or local programs, and the host starts and stops it | stdio |
| Many users share the server, the server holds credentials that users must not see, or it runs in a container or cloud service | Streamable HTTP, behind OAuth |
| A local server must serve several local apps at once | Streamable HTTP on 127.0.0.1 with an *Origin* check and a token |
| A new server | Never HTTP+SSE, which is deprecated |

## 6. MCP stdio vs Streamable HTTP Example in Python

We build a small order server with two tools, *get_order_status* and *export_orders*, served over both transports. The file *core.py* holds the request handling and does not know which transport carries the messages. We wrote the two bindings without an MCP SDK so that every message on the wire is visible. The full code is in the [mcp-transports-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-transports-example).

The example uses Python 3.13, FastAPI 0.143.0 and uvicorn 0.54.0, and *run_demo.sh* also needs curl.

| File | What it does |
| --- | --- |
| *core.py* | Handles *server/discover*, *tools/list* and *tools/call*, and yields progress notifications for *export_orders*. |
| *stdio_server.py* | The stdio binding. |
| *http_server.py* | The Streamable HTTP binding on port 8000, with header checks and SSE responses. |
| *client.py* | Sends the same requests over both transports and prints the wire traffic. |
| *run_demo.sh* | Runs all cases. |
| *OUTPUTS.txt* | The output of *run_demo.sh*. |

### 6.1. How the stdio Binding Works

The stdio binding is a loop over stdin. Each line is one request, and each reply goes out as one line on stdout. The loop ends when the client closes stdin, which is the shutdown signal.

```python
print("orders-demo stdio server started", file=sys.stderr, flush=True)
for line in sys.stdin:  # ends when the client closes stdin, which is the shutdown signal
    line = line.strip()
    if not line:
        continue
    message = json.loads(line)
    if "id" not in message:  # a notification, such as notifications/cancelled
        continue
    for reply in handle(message):
        sys.stdout.write(json.dumps(reply) + "\n")
        sys.stdout.flush()
```

### 6.2. How the Streamable HTTP Binding Works

The HTTP binding checks that the routing headers match the body. It answers with an SSE stream when the request asks for progress with a *progressToken*, a value in *_meta* that the server repeats in each progress notification, and with a single JSON object otherwise.

```python
expected = {"MCP-Protocol-Version": params.get("_meta", {}).get("io.modelcontextprotocol/protocolVersion"),
            "Mcp-Method": message.get("method")}
if message.get("method") in ("tools/call", "prompts/get", "resources/read"):
    expected["Mcp-Name"] = params.get("name") or params.get("uri")
for header, value in expected.items():
    if request.headers.get(header) != value:
        return rpc_error(400, -32020, f"Header mismatch: {header}", message.get("id"))

if "progressToken" in params.get("_meta", {}):
    # The client wants progress, so the reply is an SSE stream scoped to this one request.
    def events():
        for reply in handle(message):
            yield f"event: message\ndata: {json.dumps(reply)}\n\n"
    return StreamingResponse(events(), media_type="text/event-stream", headers={"X-Accel-Buffering": "no"})
```

The header *X-Accel-Buffering: no* tells nginx not to buffer the stream, which the specification recommends for SSE responses.

### 6.3. How to Run the Server Over stdio and HTTP

The script *run_demo.sh* runs the stdio client, starts the HTTP server on *127.0.0.1:8000*, and runs the HTTP client and the error cases. The script is a Bash script, so on Windows we start it from Git Bash or WSL.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/mcp-transports-example
python3 -m venv .venv
source .venv/bin/activate        # Windows: .venv\Scripts\activate
pip install -r requirements.txt
./run_demo.sh
```

The stdio run sends four requests. The fourth one asks for progress, so three *notifications/progress* lines arrive before the response, about 0.3 seconds apart.

```textile
>> {"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": {"name": "export_orders", "arguments": {}, "_meta": {"progressToken": "export-1", "...": "..."}}}
<< [ 0.3s] {"jsonrpc": "2.0", "method": "notifications/progress", "params": {"progressToken": "export-1", "progress": 1, "total": 3, "message": "exported part 1 of 3"}}
<< [ 0.6s] {"jsonrpc": "2.0", "method": "notifications/progress", "params": {"progressToken": "export-1", "progress": 2, "total": 3, "message": "exported part 2 of 3"}}
<< [ 0.9s] {"jsonrpc": "2.0", "method": "notifications/progress", "params": {"progressToken": "export-1", "progress": 3, "total": 3, "message": "exported part 3 of 3"}}
<< [ 0.9s] {"jsonrpc": "2.0", "id": 4, "result": {"resultType": "complete", "content": [{"type": "text", "text": "order_id,status\nA-1001,shipped\nA-1002,packing"}], "isError": false}}
server exited with code 0, stderr: ['orders-demo stdio server started', 'stdin closed, exiting']
```

The last line shows the stdio lifecycle. The client closed stdin, the server exited with code 0, and its two log lines went to stderr, not into the message stream.

Over Streamable HTTP, the same request gets an SSE response, and the events arrive at the same times. Each event on the wire is an `event: message` line followed by a `data:` line with the JSON, and our client prints the `data:` part.

```textile
>> POST /mcp  Mcp-Method: tools/call Mcp-Name: export_orders
<< HTTP 200 text/event-stream; charset=utf-8
   [ 0.3s] data: {"jsonrpc": "2.0", "method": "notifications/progress", "params": {"progressToken": "export-1", "progress": 1, "total": 3, "message": "exported part 1 of 3"}}
...
   [ 0.9s] data: {"jsonrpc": "2.0", "id": 4, "result": {"resultType": "complete", "content": [{"type": "text", "text": "order_id,status\nA-1001,shipped\nA-1002,packing"}], "isError": false}}
```

The error cases show how a 2026-07-28 HTTP server treats wrong and old-style requests.

```textile
== Mcp-Name header says one tool, the body calls another
<< HTTP 400
   {"jsonrpc":"2.0","error":{"code":-32020,"message":"Header mismatch: Mcp-Name"},"id":5}
== Request for protocol version 2025-11-25
<< HTTP 400
   {"jsonrpc":"2.0","id":6,"error":{"code":-32022,"message":"Unsupported protocol version","data":{"supported":["2026-07-28"],"requested":"2025-11-25"}}}
== GET /mcp, the old standalone SSE stream
<< HTTP 405, Allow: POST
== An old client sends Mcp-Session-Id
<< HTTP 200, Mcp-Session-Id in response: False
```

We can see that the server ignores the old session header and answers the request normally, without minting a session of its own. The *-32022* error lists the supported versions, so a dual-version client knows which version to retry with.

### 6.4. How to Connect a Real MCP Client

A host that supports protocol version 2026-07-28 can use both servers, with the command `python stdio_server.py` for stdio or the URL *http://127.0.0.1:8000/mcp* for Streamable HTTP. Our hand-written example rejects older hosts that start with *initialize*. A server built with the official SDK v2 has no such gap, because the SDK answers 2026-07-28 hosts and older hosts at the same time.

## 7. Conclusion

MCP has two standard transports that carry the same JSON-RPC messages. The stdio transport fits local tools for one user, and Streamable HTTP fits shared servers behind authentication. The 2026-07-28 revision made both transports stateless, so HTTP servers scale without sticky sessions. To build the tools themselves, see [how to build an MCP server](https://restfulapi.net/how-to-build-an-mcp-server/), and for the difference to plain REST APIs, see [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/).

## 8. References

- [MCP specification 2026-07-28, Transports overview](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports)

- [MCP specification 2026-07-28, stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio)

- [MCP specification 2026-07-28, Streamable HTTP transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http)

- [MCP specification 2026-07-28, Key changes](https://modelcontextprotocol.io/specification/2026-07-28/changelog)

- [MCP specification 2026-07-28, Versioning](https://modelcontextprotocol.io/specification/2026-07-28/basic/versioning)

- [MCP specification 2026-07-28, Discovery](https://modelcontextprotocol.io/specification/2026-07-28/server/discover)

- [MCP specification 2026-07-28, Progress](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/progress)

- [MCP specification 2026-07-28, Authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)

- [JSON-RPC 2.0 Specification](https://www.jsonrpc.org/specification)

- [WHATWG HTML Standard, Server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-transports-example)
