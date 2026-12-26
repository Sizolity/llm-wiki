<!-- 来源: https://restfulapi.net/mcp-tools-resources-prompts/ | 分类: AI / LLM | 原站标题: MCP Tools vs Resources vs Prompts | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP Tools vs Resources vs Prompts

**MCP tools, resources and prompts are the three kinds of features an MCP server offers to a client, and the main difference between them is who decides when each one is used.** Their intended control models are model-selected tools, application-managed resources and user-selected prompts. The host app, the AI application the user works in, mediates all three and chooses how to expose them. All three are part of the [Model Context Protocol](https://modelcontextprotocol.io/specification/2026-07-28) (MCP), and a server can offer any mix of them.

We pick a primitive for every capability we add to an MCP server. A function that books or cancels something becomes a tool, a document or record that gives the model context becomes a resource, and a reusable instruction such as “draft a reply to this customer” becomes a prompt.

## 1. What Are MCP Primitives?

The following example shows the three requests a client sends to one travel-booking MCP server. Each request is a [JSON-RPC 2.0](https://www.jsonrpc.org/specification) call (a JSON message with a *method*, *params* and an *id*), and each one is started by a different actor.

```json
{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
 "params": {"name": "get_booking", "arguments": {"booking_id": "B-2041"}}}

{"jsonrpc": "2.0", "id": 2, "method": "resources/read",
 "params": {"uri": "docs://policies/cancellation"}}

{"jsonrpc": "2.0", "id": 3, "method": "prompts/get",
 "params": {"name": "draft_cancellation_reply", "arguments": {"booking_id": "B-2042"}}}
```

Notice that a tool is called by name with arguments, a resource is read by its URI, and a prompt returns messages for the model. We compare the three on the wire, give a decision guide, cover elicitation in 2026-07-28 and end with a runnable Python server and client.

An MCP server is a program that gives an AI app access to an outside system, for example a booking database or a ticket tracker. The AI app is called the host, and the host runs one MCP client for each server it connects to. The server offers its features through three [server primitives](https://modelcontextprotocol.io/specification/2026-07-28/server), which are tools, resources and prompts.

All three server primitives follow the same pattern. The client lists what the server offers with a *list* method (*tools/list*, *resources/list*, *prompts/list*) and uses one item with a second method (*tools/call*, *resources/read*, *prompts/get*). The difference is in what each primitive returns and in who triggers the second call.

### 1.1. Who Decides When Each Primitive Is Used?

The specification describes each primitive with a control model, which says who triggers it.

| Primitive | Control | Who triggers it | Typical example |
| --- | --- | --- | --- |
| Tool | Model-controlled | The model picks a tool and its arguments during a conversation | Look up a booking, cancel a booking, run a query |
| Resource | Application-controlled (application-driven) | The host app picks which data to attach as context | A policy document, a file, a database schema |
| Prompt | User-controlled | The user picks the prompt, for example as a slash command | “Draft a cancellation reply” |

- [Tools are model-controlled](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#user-interaction-model), so the model calls them during the conversation, and the host SHOULD let a human confirm or deny an action such as a cancellation.

- [Resources are application-driven](https://modelcontextprotocol.io/specification/2026-07-28/server/resources#user-interaction-model), so the host attaches them with a file picker or with its own rules. The model does not open the resource connection itself, so when the model must reach the data, the server adds a read tool that returns a *resource_link*.

- [Prompts are user-controlled](https://modelcontextprotocol.io/specification/2026-07-28/server/prompts#user-interaction-model), so the user starts them, often as a slash command such as */draft_cancellation_reply*, while the server writes the prompt text.

![Diagram of a host app with an MCP client above an MCP server called travel-desk. The model picks a tool and its arguments and sends tools/call get_booking with booking_id B-2041. The host app attaches data as context and sends resources/read for docs://policies/cancellation. The user picks a prompt like a slash command and sends prompts/get draft_cancellation_reply with booking_id B-2042. In the server, tools are model-controlled, run code, may change data and return content blocks and structuredContent. Resources are application-controlled data identified by a URI that return text or base64 blob contents. Prompts are user-controlled message templates with arguments that return messages for the model.](../images/c4448b157c-mcp-tools-resources-prompts-control-model.png)

The model calls tools, the host app reads resources, and the user picks prompts, all from the same MCP server.

### 1.2. How Does a Client Discover the Primitives?

A client learns which primitives a server supports by calling [server/discover](https://modelcontextprotocol.io/specification/2026-07-28/server/discover), which returns a *capabilities* object such as `{"tools": {}, "resources": {}, "prompts": {}}`. MCP 2026-07-28 has no *initialize* handshake, so every request carries its protocol version and client capabilities in *_meta*. After discovery, the client calls the *list* method of each primitive, and a list MAY differ by the authorization on the request, so a server can hide tools that the caller’s token does not allow.

## 2. MCP Tools

A tool is a function that the server runs when the model asks for it, such as a database query or an API call. The idea is the same as [function calling](https://restfulapi.net/llm-function-calling-rest-api/) in LLM APIs. The host passes the tool definitions to the model, the model returns a tool name with arguments, and the host sends a [tools/call](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) request to the server.

### 2.1. What Does a Tool Definition Contain?

Each tool in the *tools/list* result has a *name*, a *description* and an *inputSchema*, which is a JSON Schema for the arguments (draft 2020-12 when no *$schema* is given). The model reads the description to decide when to call the tool, so the description should say what the tool does and what a valid argument looks like.

The *title* is a display name for people, and the *outputSchema* is a JSON Schema for the structured result. The *annotations* field holds hints such as *readOnlyHint* and *destructiveHint*, which a host can use to decide when to ask the user for confirmation. The specification says clients MUST treat annotations as untrusted unless the server is trusted, because a malicious server can mark a destructive tool as read-only.

The following example is the *get_booking* tool from our travel server. The tool reads one booking, so it declares *readOnlyHint*, and it declares an *outputSchema* because it returns structured data.

```json
{
  "name": "get_booking",
  "title": "Get booking",
  "description": "Return one hotel booking by its id, for example B-2041.",
  "inputSchema": {
    "type": "object",
    "properties": {"booking_id": {"type": "string"}},
    "required": ["booking_id"],
    "additionalProperties": false
  },
  "outputSchema": {"type": "object", "properties": {"...": "..."}},
  "annotations": {"readOnlyHint": true}
}
```

### 2.2. What Does a Tool Return?

A tool result holds a *content* array of blocks. A block can be text, an image or audio (both base64), a *resource_link* that points to a resource by URI, or an embedded resource that carries the resource contents inline. When the tool declares an *outputSchema*, the server MUST also return *structuredContent* that matches the schema, and for older clients the specification recommends the same JSON as a text block. The field *structuredContent* is data that the server produces, which is different from [LLM Structured Outputs](https://restfulapi.net/llm-structured-outputs-json-schema/), where the model generates JSON that follows a schema.

The following example is the result of *get_booking* for booking *B-2041*. The text block repeats the JSON for clients that ignore *structuredContent*, and the *resource_link* tells the client where the full receipt is.

```json
{
  "content": [
    {"type": "text", "text": "{\"booking_id\": \"B-2041\", \"traveler\": \"Ana Silva\", ...}"},
    {"type": "resource_link", "uri": "bookings://B-2041/receipt",
     "name": "booking-receipt", "mimeType": "text/plain"}
  ],
  "structuredContent": {
    "booking_id": "B-2041", "traveler": "Ana Silva", "hotel": "Harbor View Lisbon",
    "check_in": "2026-11-12", "nights": 3, "total_eur": 486.0, "status": "confirmed"
  },
  "isError": false,
  "resultType": "complete"
}
```

A *resource_link* keeps the tool result small, because the client reads the linked resource only when it needs the contents. An embedded resource puts the contents into the result, which costs context tokens on every call but saves the second request. The field *resultType* is new in 2026-07-28 and is *complete* for every ordinary result.

### 2.3. How Do Tools Report Errors?

Tools have [two kinds of errors](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#error-handling). A protocol error is a JSON-RPC error for a request the server cannot process, such as an unknown tool name or a malformed request. A tool execution error is a normal result with *isError* set to *true*, used for problems the model can fix, such as a wrong booking id or a date in the past.

The following example shows both errors from our server. The first call uses a booking id that does not exist, and the second call uses a tool name that the server does not have.

```json
// tools/call get_booking {"booking_id": "B-9999"}
{"content": [{"type": "text",
  "text": "No booking with id 'B-9999'. Booking ids look like B-2041."}],
 "isError": true, "resultType": "complete"}

// tools/call book_flight {}
{"error": {"code": -32602, "message": "Unknown tool: book_flight"}}
```

**Put the fix into the error text of an *isError* result, because clients SHOULD pass that text to the model so the model can retry with a corrected argument, while passing a JSON-RPC error to the model is optional.**

### 2.4. How Do Tools Keep State Between Calls?

The 2026-07-28 specification [removed protocol-level sessions](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#stateful-tools), so a tool that creates something, such as a shopping cart, returns a handle like *bsk_a1b2c3*, and later calls pass the handle as a normal argument. The server checks on every call that the caller may use the handle, and it returns a tool execution error for an expired handle so the model can create a new one.

## 3. MCP Resources

A [resource](https://modelcontextprotocol.io/specification/2026-07-28/server/resources) is a piece of data that the server exposes under a [URI](https://www.rfc-editor.org/rfc/rfc3986.html), such as a file, a document, a database schema or one record. Resources are meant as context for the model, but the protocol has no rule that stops a *resources/read* handler from changing data, so keeping reads free of side effects is the server’s job.

Suppose a support agent in a travel app opens a chat about a cancellation. The host app can attach the cancellation policy as a resource before the model answers, so the model applies the current policy text instead of guessing.

### 3.1. How Do We List and Read Resources?

The *resources/list* result names each resource with a *uri*, a *name* and optional *title*, *description*, *mimeType* and *size*. The client reads one resource with *resources/read*, and the result holds a *contents* array where each entry has either a *text* field or a base64 *blob* field.

The following example reads the policy document from our server. The result tells the client that it can cache the contents for one hour (*ttlMs* 3600000) in a shared cache (*cacheScope* *public*).

```json
// resources/read {"uri": "docs://policies/cancellation"}
{
  "contents": [{
    "uri": "docs://policies/cancellation",
    "mimeType": "text/markdown",
    "text": "# Cancellation policy\n- Free cancellation up to 7 days before check-in.\n- Later cancellations pay one night.\n"
  }],
  "ttlMs": 3600000,
  "cacheScope": "public",
  "resultType": "complete"
}
```

Resources, templates and content blocks can also carry [annotations](https://modelcontextprotocol.io/specification/2026-07-28/server/resources#annotations) (*audience*, a *priority* from 0.0 to 1.0, and *lastModified*), which a host uses to decide which resources to put into the model’s context first. A client that wants change notifications lists the URIs in *resourceSubscriptions* on one long-lived [subscriptions/listen](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/subscriptions) request, which replaces *resources/subscribe* in 2026-07-28.

### 3.2. What Are Resource Templates?

A resource template describes many resources with one [URI template](https://www.rfc-editor.org/rfc/rfc6570.html), for example *bookings://{booking_id}/receipt*. The client gets templates with *resources/templates/list*, fills in the variable and reads the result with a normal *resources/read*. A server that supports [completion](https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/completion) can suggest values for the variable while the user types.

When the URI does not exist, the server returns error *-32602* (Invalid Params), and clients SHOULD also accept the older code *-32002*. The server never answers an unknown URI with an empty *contents* array, because an empty array means an existing resource with no content.

```json
// resources/read {"uri": "bookings://B-7777/receipt"}
{"error": {"code": -32602, "message": "Resource not found",
           "data": {"uri": "bookings://B-7777/receipt"}}}
```

## 4. MCP Prompts

A prompt is a message template that the server offers and the user starts on purpose. The [prompts page of the specification](https://modelcontextprotocol.io/specification/2026-07-28/server/prompts) defines *prompts/list*, which returns each prompt with a *name*, an optional *description* and an optional list of *arguments*, and *prompts/get*, which fills in the arguments and returns a list of *messages*. The host adds the messages to the conversation with the model.

A prompt is the right choice when a team wants the same instruction every time. For example, a support team wants every cancellation email to follow the policy and name the fee, so the server owner writes the prompt once and every support agent runs it with a booking id.

The following example is the result of *prompts/get* for *draft_cancellation_reply* with *booking_id* *B-2042* and *tone* *formal*. The second message embeds the policy resource, so the model gets the instruction and the current policy in one step.

```json
{
  "description": "Cancellation reply",
  "messages": [
    {"role": "user", "content": {"type": "text",
      "text": "Write a formal email to Ravi Menon about cancelling booking B-2042 (Old Town Prague, check-in 2026-12-01). Apply the policy below and state the fee."}},
    {"role": "user", "content": {"type": "resource", "resource": {
      "uri": "docs://policies/cancellation", "mimeType": "text/markdown",
      "text": "# Cancellation policy\n- Free cancellation up to 7 days before check-in.\n- Later cancellations pay one night.\n"}}}
  ],
  "resultType": "complete"
}
```

A message has the role *user* or *assistant*, and its content can be text, an image, audio, a *resource_link* or an embedded resource. For a missing required argument or an unknown prompt name, the server should return error *-32602*. An MCP prompt is not a system prompt, because the user starts it and the messages enter the conversation as normal messages.

## 5. MCP Tools vs Resources vs Prompts, Which One to Use?

The choice depends on who starts the call and on whether the call changes data. We ask three questions in order and stop at the first yes.

1. If the capability changes data, or the model picks the arguments at run time, we make it a tool.

2. If it is read-only data with a stable address that the app or the user attaches, we make it a resource, or a resource template when the address contains a variable.

3. If it is an instruction that the user starts on purpose, we make it a prompt.

![Decision tree with three questions. If the capability changes something or the model needs to choose the arguments at run time, use a tool such as cancel_booking or get_booking. Otherwise, if it is read-only data with a stable address that the app or the user attaches as context, use a resource, or a resource template if the URI has a variable. Otherwise, if it is a reusable instruction that a user starts on purpose, use a prompt such as draft_cancellation_reply. If none applies, keep it in server configuration. A side box adds two checks. If the model must reach the data on its own or the host shows only tools, add a read tool that returns a resource_link. If the server needs a user answer in the middle of a call, use elicitation inside the tool.](../images/3ff95e7cfe-mcp-tool-resource-prompt-decision-tree.png)

Ask the three questions in order, and use a tool with a resource_link when the model must reach the data on its own.

**A lookup where the model picks the key, such as *get_booking* with a booking id from the conversation, is a tool even though it only reads data.** The same record fits as a resource when the app or the user attaches it, for example from a list of open bookings. Every extra tool definition included in a model request uses context tokens. A host can reduce that cost by selecting tools or loading definitions on demand.

The same policy document can support all three primitives without duplicating the business rule. Expose it as a resource, include or link it from a prompt, and let a read tool return its URI when the model needs to discover it. Keep one authoritative policy source so the views do not disagree after an update.

Test the catalogs separately. A connected client that lists only *resources/list* will not discover URI templates; it also needs *resources/templates/list*. Likewise, a prompt being listed does not mean the host has run it or that its suggested tools were invoked.

The primitives also differ in how the client addresses them, in what they return and in how they report errors, using the 2026-07-28 method names.

|  | Tools | Resources | Prompts |
| --- | --- | --- | --- |
| Triggered by | The model | The host app (often after a user choice) | The user |
| Identified by | Name | URI or URI template | Name |
| Methods | *tools/list*, *tools/call* | *resources/list*, *resources/read*, *resources/templates/list* | *prompts/list*, *prompts/get* |
| Input | Arguments that match *inputSchema* | The URI | Arguments as a map of strings |
| Output | Content blocks, optional *structuredContent* | *contents* with text or base64 *blob* | *messages* for the model |
| May change data | Yes, so a human should confirm | Should not, and the server keeps reads free of side effects | Not by design, because the result is a list of messages |
| Errors | *isError* result or JSON-RPC error | *-32602* for an unknown URI | *-32602* for a bad name or argument |
| Can ask the user mid-request ([Section 6.1](#6-1-how-does-elicitation-work-in-2026-07-28)) | Yes, with *InputRequiredResult* | Yes, with *InputRequiredResult* | Yes, with *InputRequiredResult* |

## 6. Elicitation, Sampling and Roots in MCP 2026-07-28

MCP also defines [client features](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation), which a server asks the client for while it handles a request. In 2026-07-28 elicitation is the only client feature that is not deprecated, and all of them travel inside the result of the original request.

### 6.1. How Does Elicitation Work in 2026-07-28?

In 2026-07-28 the server does not send its own request to the client in the middle of a tool call. It ends the first request with an *InputRequiredResult*, which has *resultType* *input_required*, the questions in *inputRequests* and an opaque *requestState* ([multi round-trip requests](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/mrtr)). The client asks the user and sends the original request again with a new JSON-RPC id, the answers in *inputResponses* and the unchanged *requestState*.

The following example is the first answer of our *cancel_booking* tool. The tool asks the user to confirm the cancellation with a form, and the *requestState* holds the call details signed with an HMAC key.

```json
{
  "resultType": "input_required",
  "inputRequests": {
    "confirm_cancel": {
      "method": "elicitation/create",
      "params": {
        "mode": "form",
        "message": "Cancel Old Town Prague from 2026-12-01 for Ravi Menon?",
        "requestedSchema": {
          "type": "object",
          "properties": {
            "confirm": {"type": "boolean", "title": "Yes, cancel this booking"},
            "reason": {"type": "string", "title": "Reason",
                       "enum": ["change of plans", "found a better price", "other"]}
          },
          "required": ["confirm"]
        }
      }
    }
  },
  "requestState": "eyJjYWxsIjoidG9vbHMvY2FsbDpjYW5jZWxfYm9va2luZzpCLTIwNDIi...d60185c11a1a0163d3c62d77df898b31"
}
```

**The server MUST protect the integrity of *requestState*, for example with an HMAC (a keyed hash), when the state affects authorization or business logic, because the client sends it back and could change it.** When the signed state also names the user, the original request and an expiry, any server instance can handle the retry without shared storage.

![Sequence diagram with the user, the MCP client and the MCP server. The client sends tools/call cancel_booking with id 1 and declares the elicitation form capability in _meta. The server answers with resultType input_required, an elicitation/create form request named confirm_cancel in inputRequests, and a signed, expiring requestState, and keeps no state. The client shows the form to the user, and the user accepts with confirm set to true. The client sends tools/call cancel_booking again with id 2, the same arguments, inputResponses.confirm_cancel and the unchanged requestState. The server checks the HMAC and expiry and returns resultType complete with the text Booking B-2042 is cancelled. A note says a client without the elicitation capability gets error -32021, and a changed requestState is rejected.](../images/76d1b1a47d-mcp-elicitation-multi-round-trip-request.png)

The server asks with InputRequiredResult and the client retries the same call with the answers and the unchanged requestState.

Elicitation has two modes, and the user answers both of them with *accept*, *decline* or *cancel*. The server handles each action, for example by leaving the booking unchanged on *decline*.

| Mode | Data passes through the client? | Use for |
| --- | --- | --- |
| Form | Yes | A flat object with string, number, boolean and enum fields, such as a confirmation |
| URL | No, only the URL | Passwords, API keys, access tokens and payment credentials, which servers [MUST NOT collect with form mode](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation#user-interaction-model) |

A client declares elicitation support in *_meta* on each request, for example `{"elicitation": {"form": {}}}`. A server MUST NOT send an elicitation request that the client did not declare, and when the request cannot be processed without it, the server returns error *-32021* with the missing capability in *data.requiredCapabilities*.

### 6.2. Are Sampling and Roots Deprecated?

Yes. The 2026-07-28 specification [deprecates Roots, Sampling and Logging](https://modelcontextprotocol.io/specification/2026-07-28/deprecated). The three features still work, but new implementations SHOULD NOT adopt them, and they become eligible for removal in the first revision released on or after 2027-07-28.

| Feature | What it did | Migration in 2026-07-28 |
| --- | --- | --- |
| Sampling | The server asked the client’s model for a completion with *sampling/createMessage* | Call an LLM provider API from the server |
| Roots | The server asked which directories and files the client works in with *roots/list* | Pass directories or files as tool arguments, resource URIs or server configuration |
| Logging | The server sent log messages to the client | Log to *stderr* on stdio, or use OpenTelemetry |

## 7. MCP Tools, Resources and Prompts Example in Python

The following example is a travel-booking MCP server with all three primitives and a client that calls every method the way a host app would. Both programs use only the Python 3.13 standard library and speak protocol 2026-07-28 over the [stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio), so we can read each request and result body. The full code is in the [mcp-tools-resources-prompts-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-tools-resources-prompts-example).

| File | What it does |
| --- | --- |
| *server.py* | The *travel-desk* server with the tools *get_booking* and *cancel_booking*, the resource *docs://policies/cancellation*, the template *bookings://{booking_id}/receipt*, and the prompt *draft_cancellation_reply* |
| *client.py* | Starts *server.py* as a child process and sends every request with the *_meta* fields of 2026-07-28 |
| *run_demo.sh* | Runs *client.py* |
| *OUTPUTS.txt* | The full output of the demo |

### 7.1. Key Code of the Travel Server

The tool *cancel_booking* asks for confirmation before it changes anything. The first call returns an *InputRequiredResult* with a signed *requestState*, and the retry is accepted only when the state is valid and the user confirmed.

```python
call_id = f"tools/call:cancel_booking:{booking['booking_id']}"
state = params.get("requestState")
answer = params.get("inputResponses", {}).get("confirm_cancel")
if state is None or answer is None:
    return result(request_id, {
        "resultType": "input_required",
        "inputRequests": {"confirm_cancel": {"method": "elicitation/create", "params": confirm_form(booking)}},
        "requestState": seal_state({"call": call_id, "exp": int(time.time()) + STATE_TTL_SECONDS})})
if open_state(state, call_id) is None:
    return error(request_id, -32602, "Invalid or expired requestState")
if answer.get("action") != "accept" or not answer.get("content", {}).get("confirm"):
    return result(request_id, {"content": [text_block(
        f"The user did not confirm ({answer.get('action')}). Booking {booking['booking_id']} is unchanged.")],
        "isError": False})
booking["status"] = "cancelled"
```

The functions *seal_state()* and *open_state()* sign the state with HMAC-SHA256 and check the tag, the call id and the expiry. A real server loads the HMAC key from its configuration instead of the constant in *server.py*.

### 7.2. How to Run the Travel Server Demo

The client starts the server as a child process, so one command runs the whole demo with Python 3.10 or later. On Windows, use `python` instead of `python3`.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/mcp-tools-resources-prompts-example
python3 client.py
```

The second part of the output lists the tools, after the *server/discover* result. The client prints which tool has an *outputSchema* and which annotations each tool declares.

```text
======== 2. Tools: the model picks and calls them
tool get_booking: outputSchema=True, annotations={'readOnlyHint': True}
tool cancel_booking: outputSchema=False, annotations={'destructiveHint': True}
```

The last part runs the elicitation flow four times. The call without the elicitation capability fails with *-32021*, the first call with the capability returns the form we saw in [Section 6.1](#6-1-how-does-elicitation-work-in-2026-07-28), a retry with a changed *requestState* is rejected, and the retry with the real state cancels the booking.

```text
--> tools/call {"name": "cancel_booking", "arguments": {"booking_id": "B-2042"}}
<-- {"error": {"code": -32021,
      "message": "Server requires the elicitation capability for this request",
      "data": {"requiredCapabilities": {"elicitation": {}}}}}

--> tools/call {... "inputResponses": {"confirm_cancel": {"action": "accept", ...}}, "requestState": "eyJj...0000"}
<-- {"error": {"code": -32602, "message": "Invalid or expired requestState"}}

--> tools/call {... "inputResponses": {"confirm_cancel": {"action": "accept", ...}}, "requestState": "eyJj...8b31"}
<-- {"content": [{"type": "text", "text": "Booking B-2042 is cancelled. Reason: change of plans."}],
     "isError": false, "resultType": "complete"}

status of B-2042 after the retry: cancelled
```

The *requestState* value changes on every run because it holds the expiry time. The file *OUTPUTS.txt* in the example folder holds the full output.

### 7.3. How to Connect the Server to a Real Host

A host starts a stdio server as a child process, so the host configuration names the command `python3 server.py` in the example folder. The demo server accepts only 2026-07-28 requests and rejects the older *initialize* request. For a real server we use the official [Python SDK v2](https://py.sdk.modelcontextprotocol.io/whats-new/), which serves 2026-07-28 hosts and older hosts that still send *initialize* at the same time. Its *MCPServer* class declares the same three primitives with `@mcp.tool()`, `@mcp.resource()` and `@mcp.prompt()`, as shown in [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/).

## 8. Conclusion

MCP tools, resources and prompts differ first in who triggers them. A capability that changes data or needs arguments from the model belongs in a tool, read-only data with an address belongs in a resource, and a reusable instruction that the user starts belongs in a prompt. For how MCP compares with a normal HTTP API, see [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/).

## 9. References

- [MCP specification 2026-07-28, Server features overview](https://modelcontextprotocol.io/specification/2026-07-28/server)

- [MCP specification 2026-07-28, Tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [MCP specification 2026-07-28, Resources](https://modelcontextprotocol.io/specification/2026-07-28/server/resources)

- [MCP specification 2026-07-28, Prompts](https://modelcontextprotocol.io/specification/2026-07-28/server/prompts)

- [MCP specification 2026-07-28, Elicitation](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation)

- [MCP specification 2026-07-28, Multi Round-Trip Requests](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/mrtr)

- [MCP specification 2026-07-28, Deprecated features](https://modelcontextprotocol.io/specification/2026-07-28/deprecated)

- [MCP specification 2026-07-28, Changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog)

- [RFC 6570, URI Template](https://www.rfc-editor.org/rfc/rfc6570.html)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-tools-resources-prompts-example)
