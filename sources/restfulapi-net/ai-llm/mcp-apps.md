<!-- 来源: https://restfulapi.net/mcp-apps/ | 分类: AI / LLM | 原站标题: MCP Apps, Interactive UI in MCP | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP Apps, Interactive UI in MCP

**MCP Apps are the official way to build MCP UI, which means an MCP tool can return an interactive HTML view that the host (the chat application the user works in) shows inside the conversation instead of only text.** The feature is an extension of the [Model Context Protocol](https://modelcontextprotocol.io/extensions/apps/overview) (MCP) with the identifier *io.modelcontextprotocol/ui*, and the view runs in a sandboxed iframe that exchanges messages with the host over *postMessage*.

We use MCP Apps when text is a poor fit for the answer, for example a table the user wants to sort, a form with many options, a chart, a map or an approval step with buttons. The model still calls a normal tool, and the host renders the tool’s view next to the model’s reply.

## 1. What Are MCP Apps?

The following example is a tool definition from an inventory MCP server. The tool returns the stock of a warehouse, and the field *_meta.ui.resourceUri* points to the HTML view that shows the stock as a table.

```json
{
  "name": "show_inventory",
  "description": "Show the stock of one warehouse, with items below their reorder level marked.",
  "inputSchema": {"type": "object", "properties": {"warehouse": {"type": "string"}}, "required": ["warehouse"]},
  "_meta": {"ui": {"resourceUri": "ui://inventory/dashboard", "visibility": ["model", "app"]}}
}
```

Notice the *ui://* address, which names an MCP resource that holds the HTML of the view. We follow the view from the server to the screen and read the messages between the view and the host. We also compare MCP Apps with MCP-UI, AG-UI and A2UI, and run a Python server with a small test host in a real browser.

An MCP App is a pair of two MCP building blocks, a tool and a UI resource. The tool does the work and returns data, and the [UI resource](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp) is one HTML document that turns the data into an interactive view. The host reads the resource, renders it in a sandboxed iframe and passes the tool’s input and result to it.

Before MCP Apps, the host alone decided how a tool result looked. MCP Apps give that choice to the server author, while the host keeps control of security and of what the view may do.

### 1.1. Why Not Send a Link to a Web App?

A link to a normal web app takes the user out of the chat, and the web app needs its own API, login and state. An MCP App stays in the conversation, calls tools of the same MCP server through the host, and can [update the model’s context](https://modelcontextprotocol.io/extensions/apps/overview) so the model knows what the user did in the view.

Suppose a support agent asks an AI assistant which items in the Berlin warehouse need restocking. A text answer lists the low SKUs. An MCP App shows a table with the low items marked in red and a Restock button per row, and the model learns about the restock in its next turn without the user typing it.

### 1.2. Is MCP-UI the Same as MCP Apps?

MCP-UI was a community project for interactive UI in MCP, and [SEP-1865](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp) built the official MCP Apps extension on the approaches of MCP-UI and OpenAI’s Apps SDK. The [MCP-UI site](https://mcpui.dev/) states that MCP-UI is “now standardized into MCP Apps”, and its packages such as *@mcp-ui/client* and *@mcp-ui/server* implement the MCP Apps specification. Many search results for “MCP UI” still show the older MCP-UI pattern, where the tool result carries the UI resource itself, so check that a tutorial uses *_meta.ui.resourceUri* and a *ui://* resource as MCP Apps define them.

## 2. How Does an MCP App Reach the User?

The server declares the view in two places. The tool points to the view with *_meta.ui.resourceUri*, a field in the tool’s metadata object *_meta*, and the server serves the view as a resource under that *ui://* address. The host connects the two at run time.

![Diagram with an MCP server on the left and a host chat app on the right. The server has the tool show_inventory with _meta.ui.resourceUri ui://inventory/dashboard and visibility model and app, the app-only tool restock_item, and the resource ui://inventory/dashboard with mimeType text/html;profile=mcp-app, one HTML document and _meta.ui.csp. The host calls the tool with tools/call, reads the resource with resources/read and forwards tools/call requests from the view. In the host, the model calls show_inventory and the text content is shown as the fallback. The view runs in a sandboxed iframe with a restrictive CSP and exchanges seven steps with the host: ui/initialize, the result with hostInfo, hostCapabilities and hostContext, ui/notifications/initialized, tool-input and tool-result notifications, tools/call restock_item when the user clicks Restock, a visibility check and forward, and ui/update-model-context. All messages are JSON-RPC 2.0 over window.postMessage.](../images/758da78f42-mcp-apps-architecture-mcp-ui.png)

The tool names a ui:// resource, the host renders that HTML in a sandboxed iframe, and the view talks to the host over postMessage.

### 2.1. The UI Resource

A UI resource is a normal MCP resource with three rules. The URI MUST start with *ui://*, the *mimeType* MUST be *text/html;profile=mcp-app*, and the content MUST be a valid HTML5 document in *text* or as a base64 *blob*. The resource can carry *_meta.ui* settings, such as *csp* for allowed external origins, *prefersBorder* for a border around the view, and [permissions](https://modelcontextprotocol.io/extensions/apps/overview) for extra browser features such as the camera or the microphone.

```json
// resources/read {"uri": "ui://inventory/dashboard"}
{"contents": [{
   "uri": "ui://inventory/dashboard",
   "mimeType": "text/html;profile=mcp-app",
   "text": "<!DOCTYPE html><html lang=\"en\">...</html>",
   "_meta": {"ui": {"csp": {"connectDomains": [], "resourceDomains": []}, "prefersBorder": true}}}]}
```

The host MUST read the view with *resources/read*, and it MAY fetch and cache the view before the tool is called. Because the tool metadata already names the view, the server MAY leave UI resources out of *resources/list*.

### 2.2. The Tool and Its Visibility

The field *_meta.ui.visibility* says who may call a tool. The value *model* means the model sees and calls the tool, and the value *app* means the view may call it. The default is both values. The host MUST NOT show a tool to the model when *model* is missing, and it MUST reject a call from a view when *app* is missing.

| Visibility | Who calls the tool | Example |
| --- | --- | --- |
| `["model", "app"]` (default) | The model and the view | *show_inventory*, which opens the view and can also refresh it |
| `["app"]` | Only the view, from the same server | *restock_item*, used by a Restock button |
| `["model"]` | Only the model | *export_report*, which the view may not call |

App-only tools keep the model’s tool list short, because a button action such as “restock this row” does not need to be a choice for the model. A view can never call an app-only tool of another server.

### 2.3. Text Fallback for Hosts Without MCP Apps

A host that does not support MCP Apps ignores *_meta.ui* and shows the tool result as usual. **Tools MUST return meaningful *content* even when a view exists, so we write the text in *content* to answer the question on its own and put the data for the view in *structuredContent*.**

In our example, *show_inventory* returns “Berlin has 3 items. Below reorder level: MS-02, HD-07.” as text, and the item list as *structuredContent*. The text provides a readable fallback, while the view renders the list. A host may also expose structured data to the model; do not assume that only the text is visible to it.

## 3. How Do the View and the Host Exchange Messages?

The view and the host exchange JSON-RPC 2.0 messages over [window.postMessage](https://developer.mozilla.org/en-US/docs/Web/API/Window/postMessage). The specification calls this a dialect of MCP, because some methods are the same as in MCP, such as *tools/call* and *resources/read*, and most others start with *ui/*. The wire messages can be implemented without an SDK, although the official package *@modelcontextprotocol/ext-apps* (version 2.0.3 in October 2026) wraps the messages in an *App* class.

### 3.1. The Start of a View

The view starts the conversation. The view sends *ui/initialize*, gets the host’s information, and confirms with a notification. Only after that confirmation does the host send the tool data.

| Step | Message | Content |
| --- | --- | --- |
| 1 | View to host, *ui/initialize* | *appInfo*, *appCapabilities* (for example the display modes the view supports), *protocolVersion* |
| 2 | Host to view, result | *hostInfo*, *hostCapabilities* (for example *serverTools*), *hostContext* (theme, display mode, container size) |
| 3 | View to host, *ui/notifications/initialized* | No content |
| 4 | Host to view, *ui/notifications/tool-input* | The tool arguments, sent once |
| 5 | Host to view, *ui/notifications/tool-result* | The *CallToolResult* (the normal result of *tools/call*), or *ui/notifications/tool-cancelled* if the call was cancelled |

The following example is the start of our view, written without an SDK. The function *request()* posts a JSON-RPC request to the parent window and resolves when the host answers with the same *id*.

```javascript
const init = await request("ui/initialize", {
  appInfo: { name: "inventory-view", version: "1.0.0" },
  appCapabilities: { availableDisplayModes: ["inline"] },
  protocolVersion: "2026-01-26",
});
notify("ui/notifications/initialized", {});
```

The value *2026-01-26* is the version of the MCP Apps specification, not of the core MCP protocol. The host MAY also stream partial arguments with *ui/notifications/tool-input-partial* while the model is still writing the tool call.

### 3.2. What Can a View Ask the Host?

A view sends requests to the host, and the host decides whether to allow each one. The host can ask the user for consent or refuse a request, and the view gets a JSON-RPC error in that case.

| Request | What it does |
| --- | --- |
| *tools/call* | Calls a tool of the same server through the host, subject to the visibility rules |
| *resources/read* | Reads a resource of the server through the host |
| *ui/update-model-context* | Gives the model context for its next turn, for example what the user changed |
| *ui/message* | Adds a message to the conversation, as the user |
| *ui/open-link* | Asks the host to open a URL in the browser |
| *ui/request-display-mode* | Asks for *inline*, *fullscreen* or *pip* (picture-in-picture) |

The host also sends the notification *ui/notifications/host-context-changed* when the theme changes, and the request *ui/resource-teardown*, which the view answers before the host removes it. A view whose size is flexible reports its size with *ui/notifications/size-changed*. Calls to *tools/call* and *resources/read* work only when the host declared *serverTools* and *serverResources* in its capabilities.

## 4. Security Model of MCP Apps

An MCP App runs HTML from an MCP server inside the host, so the host treats the view as untrusted code and every action of the view goes through *postMessage* to the host. The host follows these rules.

- The view runs in a sandboxed iframe that cannot read the host page, its cookies or its local storage.

- Without a *csp* field on the resource, the host MUST use a restrictive default Content Security Policy that blocks all network requests (`connect-src 'none'`) and allows scripts and styles only from the view itself or inline.

- The host MUST NOT allow origins that the resource did not declare, so a view lists API origins for *fetch()* and WebSocket in *connectDomains*, and origins of scripts, images, styles and fonts in *resourceDomains*.

- A host that is a web page MUST render the view through a sandbox proxy on a different origin, and the proxy loads the view with the CSP.

- The host MUST NOT send messages to the view before it gets *ui/notifications/initialized*, and it MAY block view messages or ask the user before it forwards them to the server.

## 5. MCP Apps vs MCP-UI vs AG-UI vs A2UI

Four names come up when we search for UI for AI agents, and they solve different problems. The question that decides is where the UI lives, inside a chat host or in the agent’s own app.

| Protocol | Who defines it | Where the UI renders | What travels on the wire | Use when |
| --- | --- | --- | --- | --- |
| MCP Apps | The official MCP extension *io.modelcontextprotocol/ui* ([SEP-1865](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp)) | A sandboxed iframe inside the host chat | An HTML resource, then JSON-RPC over *postMessage* | A tool needs an interactive view in a chat host |
| MCP-UI | A community project, [“now standardized into MCP Apps”](https://mcpui.dev/) | The same iframe, in current versions | Older versions put the UI resource into the tool result | We read older tutorials or use the *@mcp-ui/client* host components |
| AG-UI | [AG-UI](https://docs.ag-ui.com/introduction), from CopilotKit’s partnership with LangChain and CrewAI | The agent’s own frontend app | A stream of events, such as text chunks, tool calls and state updates | An agent backend talks to its own web app |
| A2UI | [A2UI](https://a2ui.org/introduction/what-is-a2ui/), from Google | Native components of the client, such as React or Flutter | A JSON list of components, no executable code | An agent wants screens that match the client app’s own styling |

![Comparison table. MCP Apps is the official MCP extension io.modelcontextprotocol/ui from the MCP project (SEP-1865), uses an HTML document in a ui:// resource, runs in a sandboxed iframe inside the host chat, and connects an MCP server to the host chat app. MCP-UI is the project that led to MCP Apps and now provides its SDKs, by Ido Salomon and contributors, with the same format and placement. AG-UI is the Agent-User Interaction event protocol by CopilotKit with LangChain and CrewAI, a stream of events for text, tool calls and state, sent to your own frontend app for example over HTTP with SSE, connecting an agent backend to its user-facing app. A2UI is a declarative UI protocol by Google with CopilotKit contributions, a JSON list of components that is data and not code, rendered with native components of the client such as React or Flutter, connecting an agent to any client for example over A2A or AG-UI.](../images/28e3289d31-mcp-apps-vs-mcp-ui-vs-ag-ui-vs-a2ui.png)

MCP Apps put a server’s view inside the host chat, while AG-UI and A2UI serve agents that have their own frontend.

AG-UI places itself next to MCP and A2A (the Agent2Agent protocol), so one app can use all three. Google’s [A2UI and MCP Apps post](https://developers.googleblog.com/a2ui-and-mcp-apps/) recommends native rendering for standard elements and the iframe of MCP Apps for highly tailored views.

## 6. MCP UI Example With MCP Apps in Python

The following example is an inventory MCP server with one MCP App and a minimal test host that renders the view in a browser. The server uses FastAPI 0.143.0 and Uvicorn 0.54.0 on Python 3.13 over the Streamable HTTP transport, the view is plain HTML and JavaScript, and a Playwright 1.63.0 script clicks in the view with Chromium and prints every message. The full code is in the [mcp-apps-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-apps-example).

| File | What it does |
| --- | --- |
| *server.py* | The MCP server (core protocol 2026-07-28, see [Section 6.3](#6-3-how-to-use-the-mcp-app-in-a-real-host) for older hosts) with *show_inventory*, the app-only *restock_item*, the model-only *export_report* and the resource *ui://inventory/dashboard* |
| *view.html* | The view, which speaks the MCP Apps messages over *postMessage* without an SDK |
| *host.html* | A minimal test host, served at */host*, that calls the tool, reads the resource and renders the view in an iframe with `sandbox="allow-scripts"` and the default CSP |
| *run_demo.sh*, *requirements.txt* | The demo script and the pinned packages |
| *browser_check.py* | Opens the test host in headless Chromium, clicks Restock and Export, prints the host log and saves a screenshot |
| *OUTPUTS.txt* | The full output of the demo |

The test host is a development tool, not a real host. A typical AI host lets a model request the initial tool, and a web host also loads the view through a sandbox proxy.

### 6.1. Key Code of the Inventory Server

The server returns the text fallback and the data for the view in one tool result, and it serves the view with the MCP Apps media type.

```python
def inventory_result(warehouse: str) -> dict:
    items = list(STOCK[warehouse].values())
    low = [i["sku"] for i in items if i["stock"] < i["reorderAt"]]
    text = f"{warehouse.title()} has {len(items)} items. Below reorder level: {', '.join(low) or 'none'}."
    # content is the text fallback for the model and for hosts without MCP Apps support,
    # structuredContent is the data the view renders
    return {"content": [{"type": "text", "text": text}],
            "structuredContent": {"warehouse": warehouse, "items": items}, "isError": False}
```

The test host enforces the visibility rule before it forwards a call from the view to the server. A tool without *app* in its visibility gets an error and never reaches the server.

Visibility controls which interface may invoke the tool. It does not authorize a stock change for a particular user. The server must check the caller’s warehouse permissions and validate the requested quantity even when the call came from a button in an approved view.

Keep credentials outside the HTML resource. The host mediates tool calls, so the view should request an operation through the bridge rather than receive a bearer token or provider API key. Treat a model-generated argument, a tool result and a message from the iframe as separate untrusted inputs.

```javascript
const target = tools.find(t => t.name === msg.params.name);
if (!target || !visibility(target).includes("app")) {  // the spec requires this check
  send({ jsonrpc: "2.0", id: msg.id, error: { code: -32000, message: "Tool " + msg.params.name + " is not available to apps" } });
  write("host: refused " + msg.params.name + " (visibility " + JSON.stringify(target ? visibility(target) : []) + ")");
  return;
}
```

### 6.2. How to Run the MCP App Demo

The script *run_demo.sh* starts the server, runs the browser check and stops the server, and it also needs curl. On Windows, run the commands in Git Bash and activate the environment with `source .venv/Scripts/activate`. To click through the view yourself, start the server with `uvicorn server:app --port 8000` and open *http://127.0.0.1:8000/host*.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/mcp-apps-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
playwright install chromium
./run_demo.sh
```

The output is the log of the test host. We can see that the model’s tool list does not contain *restock_item*, that the view starts with *ui/initialize*, and that the host refuses the model-only tool.

```text
host -> server: server/discover, extensions = ["io.modelcontextprotocol/ui"]
host: tools shown to the model = ["show_inventory","export_report"]
host -> server: tools/call show_inventory -> Berlin has 3 items. Below reorder level: MS-02, HD-07.
host -> server: resources/read ui://inventory/dashboard -> mimeType text/html;profile=mcp-app, 4342 characters
view -> host: ui/initialize
view -> host: ui/notifications/initialized
host -> view: ui/notifications/tool-input, ui/notifications/tool-result
view -> host: tools/call restock_item
host -> server: tools/call restock_item -> MS-02 stock is 58.
view -> host: ui/update-model-context
host: model context for the next turn = User restocked MS-02 in berlin. Items below reorder level: HD-07.
view -> host: tools/call export_report
host: refused export_report (visibility ["model"])
view status line: Export refused by host: Tool export_report is not available to apps
```

The screenshot from the same run shows the text fallback above the view, the restocked mouse no longer marked as low, and the refusal message of the export button.

![Browser screenshot of the minimal test host. The user asks which items in Berlin need restocking, and the assistant line shows the text result Berlin has 3 items, below reorder level MS-02 and HD-07. Below it the inventory view shows a table with Keyboard 42, Mouse 58 and Headset 3, where the headset row is marked as low, a Restock +50 button per row, and an Export CSV button. The status line says Export refused by host, tool export_report is not available to apps.](../images/27493724c2-mcp-apps-test-host-screenshot.png)

The demo shows the text fallback, the view after a restock, and the host refusing a model-only tool.

### 6.3. How to Use the MCP App in a Real Host

A host shows the view only when it supports MCP Apps and declares *io.modelcontextprotocol/ui* in the client capabilities of each request. The [extension support matrix](https://modelcontextprotocol.io/extensions/client-matrix) lists MCP Apps support in Claude (web), Claude Desktop, VS Code GitHub Copilot, Microsoft 365 Copilot, ChatGPT, Cursor, Goose, Postman, MCPJam, Archestra.AI and PostHog Code as of October 2026. Our demo server accepts only protocol 2026-07-28, so for a real host we build the server with the official [Python SDK v2](https://py.sdk.modelcontextprotocol.io/whats-new/), which serves 2026-07-28 and older hosts at once and has a built-in Apps extension, as in [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/).

## 7. Conclusion

MCP Apps give MCP tools an interactive view. The tool names a *ui://* resource in *_meta.ui.resourceUri*, the host renders that HTML in a sandboxed iframe with a strict CSP, and the view exchanges JSON-RPC messages with the host over *postMessage*. Visibility decides which tools the model sees and which ones only the view may call, and the text in *content* keeps the tool useful in hosts without MCP Apps. For the difference between MCP and a normal HTTP API, see [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/).

## 8. References

- [MCP Apps overview](https://modelcontextprotocol.io/extensions/apps/overview)

- [Build an MCP App](https://modelcontextprotocol.io/extensions/apps/build)

- [SEP-1865, MCP Apps, Interactive User Interfaces for MCP](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp)

- [MCP Apps API documentation](https://apps.extensions.modelcontextprotocol.io/)

- [MCP extension support matrix](https://modelcontextprotocol.io/extensions/client-matrix)

- [MCP-UI documentation](https://mcpui.dev/)

- [AG-UI documentation](https://docs.ag-ui.com/introduction)

- [A2UI documentation](https://a2ui.org/introduction/what-is-a2ui/)

- [MDN, Window.postMessage()](https://developer.mozilla.org/en-US/docs/Web/API/Window/postMessage)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-apps-example)
