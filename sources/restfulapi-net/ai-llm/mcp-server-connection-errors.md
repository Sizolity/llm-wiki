<!-- 来源: https://restfulapi.net/mcp-server-connection-errors/ | 分类: AI / LLM | 原站标题: MCP Server Connection Errors and How to Fix Them | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP Server Connection Errors and How to Fix Them

**An MCP server connection error means the host, the app that runs the AI model (such as Claude Desktop, Cursor, VS Code or Claude Code), could not start an MCP server or complete a request to it. The server may appear disconnected, its tools may be missing, or a particular call may fail.** The error text names the step that failed, so reading the exact message is the fastest way to the fix.

We see the error when we add a server to the host’s MCP configuration file and the server stays red, disconnected or without tools. For stdio, start with the process and its standard error output. For HTTP, check network connectivity first, then the status code and response body. A local server can use either transport.

## 1. How Does a Host Connect to an MCP Server?

The following example is the output of *check.mjs*, a small Node.js client from our example project that starts a server the way a host does. The configured command *order-desk-server* is not installed on the machine.

```text
$ node check.mjs missing-command
[transport error] spawn order-desk-server ENOENT    # the operating system found no such program
[missing-command] Error: spawn order-desk-server ENOENT
```

Notice that the server never ran, so its own logs are empty and the fix is in the configuration, not in the server code.

A host connects to an MCP server in one of two ways, which MCP calls transports. Most connection errors belong to one transport, so the first question is which transport the server uses.

| Transport | Who starts the server | How messages travel | What usually breaks |
| --- | --- | --- | --- |
| stdio | The host starts the server as a child process from *command*, *args* and *env* in its configuration file | One JSON-RPC message per line on the server’s stdin and stdout, logs on stderr | The program is not found, the process exits, or the server writes plain text to stdout |
| Streamable HTTP | The server already runs, for example at *https://api.example.com/mcp* | One HTTP POST per message, answered with JSON or a server-sent events (SSE) stream | Wrong URL, rejected token or *Origin*, wrong headers or protocol version, or a proxy that blocks the request |

MCP 2026-07-28 removed the *initialize* handshake and the *Mcp-Session-Id* header, so every request carries its protocol version in *_meta*. Hosts and servers of both eras are in use, and a version mismatch often looks like a connection problem, so check both versions early.

![Diagram with two rows of four steps. The stdio row: step 1 start the command fails with spawn npx ENOENT, fix with an absolute path or cmd /c; step 2 server keeps running fails with MCP error -32000 Connection closed, fix by reading stderr and setting env; step 3 parse each stdout line fails with Unexpected token is not valid JSON, fix by logging to stderr only; step 4 answer in time fails with MCP error -32001 Request timed out, fix with a faster tool or a longer timeout. The Streamable HTTP row: step 1 reach host and port fails with fetch failed ECONNREFUSED; step 2 path, method and token fails with 404, 405, 401 or 403; step 3 check the headers fails with 406 for Accept or 400 -32020; step 4 version and _meta fails with 400 -32022 or 400 -32602.](../images/83268c4226-mcp-server-connection-error-failure-points.png)

Each error message belongs to one step of the connection, so the first error in the host log shows where to look.

## 2. MCP Error Messages and What They Mean

**Three checks find the cause of most connection errors.** We run them in this order.

1. Read the first error in the host’s MCP log ([Section 9](#9-where-are-the-mcp-config-files-and-logs-in-each-host)).

2. Run the exact *command* and *args* from the configuration in a terminal.

3. Test the server with MCP Inspector ([Section 10](#10-how-do-i-test-an-mcp-server-with-mcp-inspector)).

The exact wording differs between hosts and SDK versions, but each common message maps to one failed step and one first fix.

| Error message | Transport | What failed | First fix |
| --- | --- | --- | --- |
| *spawn npx ENOENT*, *spawn uvx ENOENT* | stdio | The host found no program with that name | [Use the absolute path of the command](#3-1-why-does-spawn-npx-enoent-happen) |
| *MCP error -32000: Connection closed* | stdio | The server process exited | [Read the server’s stderr log](#4-fix-mcp-error-32000-connection-closed) |
| `Unexpected token 'L', "Loading or"... is not valid JSON` | stdio | The server wrote plain text to stdout | [Log to stderr](#5-why-does-text-on-stdout-break-a-stdio-server) |
| *MCP error -32001: Request timed out* | both | No response before the client’s timeout | [Find the slow or lost response](#6-fix-mcp-error-32001-request-timed-out) |
| *fetch failed* with *ECONNREFUSED* | HTTP | Nothing listens on that host and port | [Start the server or fix the port](#7-streamable-http-errors-and-their-status-codes) |
| HTTP 401, HTTP 403 | HTTP | Missing or invalid token, missing scope, or a rejected *Origin* header | [Check the token and the origin](#7-2-http-401-and-http-403) |
| HTTP 404, HTTP 405 | HTTP | Wrong URL, wrong method, or an unknown MCP method | [Check the endpoint path](#7-streamable-http-errors-and-their-status-codes) |
| HTTP 406 | HTTP | The *Accept* header misses a media type | [Send both media types](#7-3-http-400-with-a-json-rpc-error-code) |
| HTTP 400 with -32020, -32022 or -32602 | HTTP | Headers, protocol version or *_meta* are wrong | [Match the headers to the body](#7-3-http-400-with-a-json-rpc-error-code) |

[JSON-RPC 2.0](https://www.jsonrpc.org/specification#error_object) reserves the codes -32000 to -32099 for implementation-defined errors. The TypeScript SDK uses -32000 for a closed connection and -32001 for its own request timer, so both errors come from the client and not from the server.

## 3. Fix “spawn npx ENOENT” and Other Startup Errors

A startup error means the server process never ran. The host log shows the error right after the host reads its configuration, and the server’s own log file is empty or missing.

### 3.1. Why Does spawn npx ENOENT Happen?

Node.js hosts start a stdio server with [*child_process.spawn()*](https://nodejs.org/api/child_process.html#child_processspawncommand-args-options), which looks the name in *command* up in the *PATH* it passes to the child process. The error code *ENOENT* (“no such file or directory”) usually means the operating system could not find the executable. An invalid working directory can produce the same error, so check that path too when the executable is present.

The program can exist on our machine and still be missing for the host, for three reasons.

- The host has a different *PATH* than our terminal. A desktop app started from the Dock, the Start menu or a launcher does not run *~/.zshrc* or *~/.bashrc*, so a Node.js installed with nvm or a Python tool installed with pyenv can be missing.

- On Windows, *npx* is a batch file named *npx.cmd*, and [.bat and .cmd files](https://nodejs.org/api/child_process.html#spawning-bat-and-cmd-files-on-windows) do not run without a shell, so a host that spawns *npx* or *uvx* directly fails.

- The package is not installed at all, or *command* has a typo.

On macOS and Linux, put the absolute path of the program in *command*. We get the path from the same terminal where the command works with `which npx`. An *npx* installed with nvm starts *node* through the *PATH*, so when the host still fails with *env: node: No such file or directory*, add the folder of that Node.js version to *PATH* in the server’s *env* key as well.

```json
{
  "mcpServers": {
    "orders": {
      "command": "/Users/maria/.nvm/versions/node/v22.22.0/bin/npx",
      "args": ["-y", "@example/orders-mcp-server"]
    }
  }
}
```

On Windows, an absolute path to *npx.cmd* is still a *.cmd* file, so start the command through *cmd.exe*. Set *command* to `cmd` and put `/c` and the original command in *args*, for example `"args": ["/c", "npx", "-y", "@example/orders-mcp-server"]`. The command `where npx` shows which *npx* the terminal uses.

The MCP documentation describes one more Windows case for Claude Desktop. When the log shows *ENOENT* with a path that still contains the text *APPDATA* in curly braces, [add the expanded value of %APPDATA% to the server’s *env* key](https://modelcontextprotocol.io/docs/2026-07-28/develop/connect-local-servers), for example `"APPDATA": "C:\\Users\\maria\\AppData\\Roaming\\"`.

### 3.2. Relative Paths and the Working Directory

A host starts a stdio server from a working directory that we do not control. The [MCP debugging guide](https://modelcontextprotocol.io/docs/2026-07-28/tools/debugging) notes that the working directory “may be undefined (like / on macOS)”, and Claude Code [resolves relative paths](https://code.claude.com/docs/en/debug-your-config) in *command* and *args* against the directory Claude Code was started from, not the location of *.mcp.json*.

Use absolute paths for scripts, data folders and *.env* files. In Claude Code, a server can also read the project root from the [environment variable *CLAUDE_PROJECT_DIR*](https://code.claude.com/docs/en/mcp), which Claude Code sets for every server it starts.

### 3.3. Mistakes in the Configuration File

A host that cannot parse its configuration file either ignores the server or shows a generic error. The file name and the top-level key differ per host, as the table in [Section 9](#9-where-are-the-mcp-config-files-and-logs-in-each-host) shows, so check three things first.

- The file is valid JSON. A trailing comma or a missing quote makes the whole file invalid, and `python -m json.tool` finds the line.

- The top-level key matches the host. Claude Desktop, Cursor and Claude Code read *mcpServers*, whereas VS Code reads *servers*, and Claude Code [never loads servers](https://code.claude.com/docs/en/debug-your-config) under *servers* in *.mcp.json*.

- The host was restarted or the server was reconnected after the edit. Some hosts read the file only at startup, so quit the app completely, not only its window.

## 4. Fix “MCP error -32000: Connection closed”

*Connection closed* means the client reached the end of the server’s output stream before the exchange finished. The process may have crashed or exited normally; the message alone does not establish which. The host sees the end of the server’s output stream and fails every request that was waiting.

The cause is in the server, so the server’s standard error output holds the answer. The usual causes are a missing environment variable, a missing dependency, a wrong Python or Node.js version, or an exception at import time. Our example server exits when the variable *ORDER_API_KEY* is not set.

```text
$ node check.mjs missing-key
[server stderr] ERROR ORDER_API_KEY is not set, exiting
[missing-key] SdkError: Connection closed
```

A stdio server does not get all environment variables of our shell. The TypeScript SDK, which many hosts use, passes only a short default list such as *HOME*, *PATH* and *USER*, so an API key exported in the terminal is missing, and we add it to the *env* key of the server’s entry.

```json
{
  "mcpServers": {
    "order-desk": {
      "command": "/usr/local/bin/python3",
      "args": ["/Users/maria/mcp/order_server.py"],
      "env": { "ORDER_API_KEY": "replace-with-your-key" }
    }
  }
}
```

The fastest test is to run the exact *command* and *args* from the configuration in a terminal. A server that crashes prints its stack trace there, and a working stdio server waits for input without printing anything to standard output. Press Ctrl+C to stop it.

## 5. Why Does Text on stdout Break a stdio Server?

The stdio transport uses standard output for MCP messages only, and the server MUST NOT write anything else there. A `print()` call in Python or a `console.log()` call in Node.js writes to stdout, so a startup banner or a debug line ends up in the stream that the host parses as JSON.

The TypeScript SDK 1.x reports each line that is not JSON as an error and keeps reading, while the 2.x client SDK skips such lines. **Text without a line break at the end merges with the next JSON message, so the client cannot parse the line, the response is lost and the request times out.**

![Sequence diagram between a host and a stdio MCP server. At startup the server writes Loading order cache to stdout with no newline. The host sends a tools/list request with id 1 on stdin. The server writes the JSON response with id 1 and a newline to stdout. The host reads one line, Loading order cache followed by the JSON, which is not valid JSON, so the response is lost. The host waits until its timeout of 60 seconds by default and reports MCP error -32001 Request timed out. The fix box says to write logs to stderr, with logging.basicConfig(stream=sys.stderr) or print with file=sys.stderr in Python and console.error in Node.js.](../images/648159a628-mcp-stdio-stdout-text-request-timed-out.png)

Text without a newline merges with the next JSON message, so the client drops the line and the request times out.

Our example server reproduces the worst case. The server prints `Loading order cache...` with no newline before it starts serving, and the first request never gets its response.

```text
$ TIMEOUT_MS=10000 node check.mjs stdout-text
[server stderr] INFO order-desk ready (fault=stdout)
[stdout-text] SdkError: Request timed out
```

The fix is to send all logs to standard error, with `logging` configured for `stream=sys.stderr` in Python or with `console.error()` in Node.js. The Python SDK 2.x redirects stray stdout writes to stderr while the server is serving, but code that runs before `mcp.run()`, such as an import or a banner, still writes to the real stdout.

## 6. Fix “MCP error -32001: Request timed out”

*Request timed out* is a client-side error. The client sent a request, started a timer, and gave up when no response arrived in time. The TypeScript SDK sets the default to 60 seconds (*DEFAULT_REQUEST_TIMEOUT_MSEC = 60000*), and each host can choose its own value.

A timeout has one of four causes.

1. The tool is slow, for example a large database query or a slow upstream API.

2. The response was lost, for example because of text on stdout as we saw in [Section 5](#5-why-does-text-on-stdout-break-a-stdio-server).

3. The server waits for something that never comes, such as a password prompt, a browser login or a lock held by a second copy of the server.

4. The first start is slow, because `npx -y` or `uvx` downloads the package before the server starts.

For a slow first start, install the package once in a terminal so the host finds it in the cache, or raise the host’s startup timeout. In Claude Code, [`MCP_TIMEOUT=10000 claude`](https://code.claude.com/docs/en/mcp) sets a 10-second startup timeout, and a *timeout* field in milliseconds in a server’s *.mcp.json* entry sets the tool call timeout for that server. The MCP Inspector CLI gives up on a connection after 15,000 ms.

For a slow tool, measure the tool with MCP Inspector first. When a tool needs minutes by design, run the work as a background job and return a job ID that the client checks later, instead of holding one request open. The MCP Tasks extension standardizes that pattern.

A timeout does not prove that the server stopped working. If a cancellation, payment or deployment request times out, check its status before sending it again. Reuse an idempotency key when the service supports one; otherwise, a retry can repeat a change that already succeeded.

Keep the first error and the matching server log entry when asking for help. Include the host and SDK versions, transport, command or endpoint path, and the time of the failure. Remove bearer tokens, API keys, personal data and secrets from the logs before sharing them.

## 7. Streamable HTTP Errors and Their Status Codes

A remote server returns an HTTP status code for every failed request, and since MCP 2026-07-28 most of the codes come with a JSON-RPC error in the body. The status code tells us which layer rejected the request, and the body tells us which rule it broke.

We sent one correct and eight broken requests to our example server (Python SDK 2.3.0). The Fix column says what to change on the client or the server.

| Request | Status | Body | Fix |
| --- | --- | --- | --- |
| Correct *tools/list* request | HTTP 200 | The tool list | – |
| *Accept* lists only *application/json* | HTTP 406 | Empty | Send `Accept: application/json, text/event-stream` |
| *MCP-Protocol-Version* header differs from *_meta* | HTTP 400 | `-32020`, header does not match | Copy the version, method and name from the body into the headers |
| Protocol version *2027-01-01* | HTTP 400 | `-32022`, `"supported":["2026-07-28"]` | Retry with a version from *supported* |
| No *_meta* in *params* | HTTP 400 | `-32602`, *_meta* must carry the required keys | Send the protocol version and client capabilities in *_meta* |
| *Origin: https://evil.example* | HTTP 403 | *Invalid Origin header* | Allow the client’s origin on the server |
| GET on the MCP endpoint | HTTP 405 | Empty, *Allow: POST* | Use POST, the old GET stream is gone |
| POST to the old path */sse* | HTTP 404 | *Not Found* | Use the */mcp* endpoint, because */sse* belongs to the old HTTP+SSE transport of MCP 2024-11-05 |
| Unknown method *orders/list* | HTTP 404 | `-32601`, *Method not found* | Call a method the server implements |

The table gives one fix per status code. The subsections below cover the cases where the same status code has several causes.

### 7.1. fetch failed and Connection Refused

The message *fetch failed* with *ECONNREFUSED* means no process listens on that host and port. Check that the server runs, that the port in the URL matches the server’s port, and that a server inside Docker or WSL is published on an address the host can reach. A server that binds to 127.0.0.1, as the specification recommends for local servers, is not reachable from another machine.

### 7.2. HTTP 401 and HTTP 403

[HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) means the request had no token or an invalid one. A server that uses [MCP authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization) adds a *WWW-Authenticate* header, and the host starts an OAuth login. When the login never starts, check that the host supports MCP authorization, or set the token as an *Authorization* header in the server’s entry if the host allows headers.

[HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/) means either a valid token without the needed scope, reported with `error="insufficient_scope"`, or a rejected *Origin* header. A browser-based client, such as the web UI of MCP Inspector, sends an *Origin* header, so the server must allow that origin.

### 7.3. HTTP 400 With a JSON-RPC Error Code

HTTP 400 Bad Request carries the most specific errors, and the JSON-RPC code in the body tells them apart.

- The code `-32020` (HeaderMismatch) means *MCP-Protocol-Version*, *Mcp-Method* or *Mcp-Name* is missing or does not match the body, often because a proxy or a hand-written client changed the body.

- The code `-32022` (UnsupportedProtocolVersion) means the server does not support the requested version and lists the supported ones in *data.supported*. Update the host, or build the server with the official SDK v2, which [serves 2026-07-28 and older hosts at once](https://py.sdk.modelcontextprotocol.io/whats-new/).

- The code `-32602` (Invalid params) means the request has no *_meta* with the protocol version and the client capabilities.

- The code `-32600` with “Missing session ID” came from our Python server for a request without a 2026-07-28 *MCP-Protocol-Version* header, which the server handled with the older rules.

A browser-based client can also fail on CORS. When the server does not send the CORS headers that the browser expects, the browser blocks the response and the client sees only a network error, as the [CORS guide](https://restfulapi.net/cors-explained/) explains.

## 8. Why Are Tools Missing When the Server Is Connected?

A server can show as connected and still list no tools or fewer tools than expected. The connection works in that case, and the problem is in the tool list.

- The server registers its tools in code that fails or does not run. Run *tools/list* with MCP Inspector to see what the server returns.

- The host kept an old tool list. Reconnect the server, for example from the */mcp* menu in Claude Code, or restart the host.

- The host rejected a tool definition. The specification recommends tool names of 1 to 128 characters from A-Z, a-z, 0-9, underscore, hyphen and dot.

- The host has not approved the server yet. Claude Code asks for a one-time approval of project servers in *.mcp.json*.

## 9. Where Are the MCP Config Files and Logs in Each Host?

Every host keeps its servers in its own file and writes connection errors to its own log, and the log often shows more than the message in the chat window. The locations come from each vendor’s documentation as of October 2026.

| Host | Config file | Top-level key | Logs and status |
| --- | --- | --- | --- |
| Claude Desktop | *claude_desktop_config.json* in *~/Library/Application Support/Claude* on macOS or *%APPDATA%\Claude* on Windows ([docs](https://modelcontextprotocol.io/docs/2026-07-28/develop/connect-local-servers)) | *mcpServers* | *~/Library/Logs/Claude* or *%APPDATA%\Claude\logs*. The file *mcp.log* has connection events, and *mcp-server-NAME.log* has the stderr output of one server. |
| Cursor | *.cursor/mcp.json* in the project or *~/.cursor/mcp.json* | *mcpServers* | Output panel, then **MCP Logs** in the dropdown ([docs](https://cursor.com/docs/context/mcp)) |
| VS Code | *.vscode/mcp.json* | *servers* | Command **MCP: List Servers**, select the server, then **Show Output** ([docs](https://code.visualstudio.com/docs/agent-customization/mcp-servers)) |
| Claude Code | *.mcp.json* at the repository root | *mcpServers* | `claude mcp list` shows the status of each server, `claude mcp get NAME` shows an *Issue:* line, and `claude --debug=mcp` writes the server’s stderr to *~/.claude/debug/* ([docs](https://code.claude.com/docs/en/debug-your-config)) |

On macOS, `tail -n 20 -F ~/Library/Logs/Claude/mcp*.log` follows the Claude Desktop logs while we restart the server. A remote Streamable HTTP server keeps its logs on the server side, because the host does not capture the stderr of a process it did not start.

## 10. How Do I Test an MCP Server With MCP Inspector?

[MCP Inspector](https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector) is the official test client for MCP servers. It starts a stdio server or connects to a URL the same way a host does, so it tells us whether the server works on its own.

The [CLI mode](https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector/cli) runs one request and exits. We ran Inspector 2.10.1 against a stdio server that exits and against a URL where no server listens, and the option `-e` sets an environment variable for the server.

```bash
npx -y @modelcontextprotocol/inspector@2.10.1 --cli python servers/order_server.py \
  -e ORDER_DESK_FAULT=missing-key --method tools/list
# ERROR ORDER_API_KEY is not set, exiting
# {"error":{"code":"error","message":"Connection closed"}}

npx -y @modelcontextprotocol/inspector@2.10.1 --cli http://127.0.0.1:8009/mcp \
  --transport http --method tools/list
# {"error":{"code":"unreachable","message":"fetch failed","cause":"connect ECONNREFUSED 127.0.0.1:8009"}}
```

A working server prints the result as JSON and exits with code 0, as in the following call to the HTTP server.

```bash
npx -y @modelcontextprotocol/inspector@2.10.1 --cli http://127.0.0.1:8000/mcp --transport http \
  --method tools/call --tool-name get_order_status --tool-arg order_id=A-1001
# {"content": [{"type": "text", "text": "Order A-1001 shipped on 2026-10-08."}], ..., "isError": false}
```

The CLI exits with a stable code for each failure class, so a script or a CI job can branch on the exit code without parsing the message.

- Exit code 3 means the server requires authentication.

- Exit code 4 means the server is unreachable.

- Exit code 5 means the tool returned an error.

When Inspector connects and lists tools, that particular command, environment and discovery path work. Compare those settings with the host’s configuration, *PATH*, environment and protocol version. A successful listing does not test every tool or the host’s authorization flow. When Inspector fails too, fix the server first.

## 11. Reproducing MCP Server Connection Errors With an Example Project

We build a small order-desk MCP server with one tool, *get_order_status*, and a Node.js client that starts or connects to the server the way a host does. An environment variable turns on one common mistake at a time, so we see the real error for each mistake and can test the fix. The full project is on [GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-server-connection-errors-example).

The project uses Python 3.10 or later with the official SDK *mcp* 2.3.0 (protocol version 2026-07-28), Node.js 20 or later with *@modelcontextprotocol/client* 2.3.1, and curl.

| File | What it does |
| --- | --- |
| *servers/order_server.py* | stdio server. *ORDER_DESK_FAULT* turns on *stdout*, *missing-key* or *slow* |
| *servers/http_server.py* | The same tool over Streamable HTTP at *http://127.0.0.1:8000/mcp* |
| *client/check.mjs* | Runs one scenario with the TypeScript client SDK and prints the error |
| *http_probe.sh* | Sends one correct and eight broken HTTP requests with curl |

### 11.1. The Server With Faults

The server logs to stderr, which is correct. The two faults in the following snippet are the mistakes from [Section 4](#4-fix-mcp-error-32000-connection-closed) and [Section 5](#5-why-does-text-on-stdout-break-a-stdio-server).

```python
FAULT = os.environ.get("ORDER_DESK_FAULT", "none")

logging.basicConfig(stream=sys.stderr, level=logging.INFO, format="%(levelname)s %(message)s")
log = logging.getLogger("order-desk")

if FAULT == "stdout":
    # The bug: plain text on stdout, with no newline after it
    print("Loading order cache... ", end="", flush=True)

if FAULT == "missing-key" and not os.environ.get("ORDER_API_KEY"):
    log.error("ORDER_API_KEY is not set, exiting")
    sys.exit(1)
```

### 11.2. The Client That Acts Like a Host

Each scenario is the same set of fields a host reads from its configuration file, *command*, *args* and *env*. The *env* object is added to the SDK’s short default environment, which is why the server gets *ORDER_API_KEY* only from the *missing-key-fixed* scenario.

```javascript
const scenarios = {
  "missing-key-fixed": {
    command: python,
    args: [server],
    env: { ORDER_DESK_FAULT: "missing-key", ORDER_API_KEY: "test-key-123" },
  },
};
const transport = params.url
  ? new StreamableHTTPClientTransport(new URL(params.url))
  : new StdioClientTransport({ ...params, stderr: "pipe" });
```

### 11.3. Run the Scenarios

Install the dependencies once, and run the stdio scenarios from the *client* folder. The client starts the server itself.

```bash
python -m venv .venv && source .venv/bin/activate
pip install -r requirements.txt
cd client && npm install
node check.mjs good
node check.mjs missing-key
node check.mjs missing-key-fixed
```

The *good* and *missing-key-fixed* runs list the tool and call the tool, and the *missing-key* run fails with *Connection closed*. In the *missing-key-fixed* run the fault is on, and the server starts because the scenario sets *ORDER_API_KEY*.

```text
$ node check.mjs missing-key-fixed
[server stderr] INFO order-desk ready (fault=missing-key)
tools: get_order_status
[server stderr] INFO get_order_status A-1001
result: Order A-1001 shipped on 2026-10-08.
```

![Terminal output of five runs of node check.mjs. The good run lists the tool get_order_status and returns Order A-1001 shipped on 2026-10-08. The missing-command run fails with spawn order-desk-server ENOENT. The stdout-text run with TIMEOUT_MS=10000 fails with SdkError Request timed out. The missing-key run shows the server log ERROR ORDER_API_KEY is not set, exiting and fails with SdkError Connection closed. The http-wrong-path run fails with SdkHttpError Error POSTing to endpoint Not Found.](../images/caf5ea09a2-mcp-connection-errors-terminal-output.png)

The same server produces ENOENT, Connection closed, a timeout or HTTP 404, depending on which mistake is turned on.

For the HTTP scenarios, start `python servers/http_server.py` in a second terminal and run `./http_probe.sh`. The script prints the status code and the start of the body for every request in the table of [Section 7](#7-streamable-http-errors-and-their-status-codes), for example the following two lines for the unsupported version.

```text
== 4. version the server does not support
HTTP 400
{"jsonrpc":"2.0","id":1,"error":{"code":-32022,"message":"Unsupported protocol version","data":{"supported":["2026-07-28"],"requested":"2027-01-01"}}}
```

## 12. Conclusion

An MCP server connection error points to one step of the connection. For a stdio server, *ENOENT* means the host found no program, *Connection closed* means the program exited, and a timeout means a response was slow or lost. For a Streamable HTTP server, the status code names the layer that rejected the request and the JSON-RPC code names the rule. To build a server that avoids these mistakes, follow [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/).

## 13. References

- [MCP specification 2026-07-28, stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio)

- [MCP specification 2026-07-28, Streamable HTTP transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http)

- [MCP specification 2026-07-28, changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog)

- [MCP specification 2026-07-28, server/discover](https://modelcontextprotocol.io/specification/2026-07-28/server/discover)

- [MCP documentation, Debugging](https://modelcontextprotocol.io/docs/2026-07-28/tools/debugging)

- [MCP documentation, Connect to local MCP servers](https://modelcontextprotocol.io/docs/2026-07-28/develop/connect-local-servers)

- [MCP Inspector](https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector) and [Inspector CLI](https://modelcontextprotocol.io/docs/2026-07-28/tools/inspector/cli)

- [Node.js, child_process](https://nodejs.org/api/child_process.html)

- [JSON-RPC 2.0 specification](https://www.jsonrpc.org/specification)

- [Claude Code, MCP](https://code.claude.com/docs/en/mcp) and [Debug your configuration](https://code.claude.com/docs/en/debug-your-config)

- [Cursor, Model Context Protocol](https://cursor.com/docs/context/mcp)

- [VS Code, MCP servers](https://code.visualstudio.com/docs/agent-customization/mcp-servers)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-server-connection-errors-example)
