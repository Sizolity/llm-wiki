<!-- 来源: https://restfulapi.net/openapi-to-mcp-server/ | 分类: AI / LLM | 原站标题: From OpenAPI to an MCP Server: Generated vs Curated Tools | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# From OpenAPI to an MCP Server: Generated vs Curated Tools

**OpenAPI to MCP conversion turns an OpenAPI document into an MCP server by mapping each API operation to an MCP tool, an action that a model can call.** The *operationId* becomes the tool name, the description becomes the tool description, and the parameters and request body become the tool’s input schema.

We use the conversion to give an AI agent access to a REST API that already has an OpenAPI document. Generators such as FastMCP convert the document in one function call, but the generated tools copy the REST endpoints one to one and need curation before a model works with them.

## 1. How OpenAPI Maps to MCP Tools

The following example is one generated tool for *DELETE /tickets/{ticket_id}*, as the model reads it in the *tools/list* result of a FastMCP server.

```json
{
  "name": "deleteTicket",
  "description": "Deletes the ticket and all of its comments. This cannot be undone.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "ticket_id": {"type": "string", "description": "Ticket id, for example T-1004."}
    },
    "required": ["ticket_id"]
  }
}
```

Notice that only the description warns that the delete cannot be undone. The tool omits *destructiveHint*, so its definition does not explicitly classify the deletion. Omission is not evidence that a tool is safe, and the host still needs an approval policy for writes.

An MCP server describes its tools in the response to a *tools/list* request. Each [tool](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#tool) has a *name*, a *description*, an *inputSchema* (a JSON Schema for the arguments), an optional *outputSchema* and optional *annotations* such as *readOnlyHint* and *destructiveHint*. An [OpenAPI Operation Object](https://spec.openapis.org/oas/v3.1.1.html#operation-object) already holds most of this information in other fields, which is why generators can do the conversion without help.

Both generators we tried, FastMCP and openapi-mcp-generator, follow the same mapping on our example Helpdesk API, an OpenAPI 3.1 document with 11 operations. They differ in how they handle the request body, the output schema and the credentials.

| OpenAPI field | MCP tool field | In the Helpdesk example |
| --- | --- | --- |
| *operationId* | *name* | Copied as is, for example *listTickets*, *deleteTicket*. |
| *description*, else *summary* | *description* | FastMCP copies the text, and openapi-mcp-generator appends `(Tags: tickets)`. |
| *parameters* (path, query, header) | *inputSchema* properties | Path parameters become required arguments, and enums and limits stay. |
| *requestBody* schema | *inputSchema* properties | FastMCP flattens body fields to the top level, and openapi-mcp-generator nests them under *requestBody*. |
| *responses* (2xx schema) | *outputSchema* | FastMCP only. Every *$ref* is inlined. |
| *securitySchemes*, *security* | none | FastMCP ignores them, and openapi-mcp-generator reads a token from an environment variable. |
| HTTP method | *annotations* | Neither generator set any annotation, so DELETE looks like GET. |

The last two rows matter most for safety. The credentials stay in the MCP server’s HTTP client and never reach the model, which is correct. The model-facing tool definition may omit the HTTP method, although the generated implementation still needs that method to call the API. An HTTP method alone is also not enough to express the operation’s business risk.

![Diagram mapping the fields of the OpenAPI operation POST /tickets/{ticket_id}/comments (operationId, summary and description, parameters, requestBody, 2xx responses, tags) to MCP tool fields (name, description, inputSchema, outputSchema, _meta tags), with servers and securitySchemes kept in the MCP server's HTTP client](../images/baf36c6a2a-openapi-operation-to-mcp-tool-mapping.png)

Most OpenAPI fields map to a tool field; the server URL and credentials stay in the MCP server, and the HTTP method is lost.

## 2. When to Generate and When to Curate MCP Tools

Generation and curation are not opposites. In our example, the curated server is still generated from the OpenAPI document for its two simple read tools, and hand-written only where a task spans several calls or writes data. **Generate first to see the API as the model sees it, and curate before any model can call a tool that writes data.**

| Situation | Approach |
| --- | --- |
| Prototype or internal demo on a read-only API | Generate everything, filter by tag and method |
| The API changes every week | Generate from the document with an *x-mcp-tool* allow list, so new operations stay hidden until marked |
| The model must finish jobs that span several endpoints | Hand-written task-level tools on top of the generated ones |
| Operations that delete data, move money or email customers | Leave them out, or hand-write them with a confirmation step |
| Public MCP server for many users and hosts | Curate the full list and test it with real models before release |

Whichever way we go, we fix the OpenAPI document first, because clear *operationId* values, descriptions that state business rules, enums and examples improve every tool built from it. When the document changes, a runtime converter such as FastMCP picks up the change at the next server start, and a code generator needs a regeneration step in the build pipeline.

## 3. Generate an MCP Server from the OpenAPI Document

A generator is the fastest way to see what our API looks like to a model, because vague descriptions or missing enums show up in the generated tool list.

### 3.1. OpenAPI to MCP Generators Compared

Runtime converters read the OpenAPI document when the server starts, so the tools change when the document changes. Code generators write a project that we own and edit, which makes curation easier but means regenerating after API changes. We checked these options in October 2026.

| Tool | Kind | Version | Notes |
| --- | --- | --- | --- |
| [FastMCP *from_openapi()*](https://gofastmcp.com/integrations/openapi) | Runtime, Python | 4.1.0 | Filters by method, path and tag, renames, edits each tool. We ran it. |
| [openapi-mcp-generator](https://www.jsdelivr.com/package/npm/openapi-mcp-generator) | Code generator, TypeScript | 4.1.0 | Reads an `x-mcp: true` or `x-mcp: false` extension, reads tokens from environment variables. We ran it. |
| [AWS Labs OpenAPI MCP Server](https://awslabs.github.io/mcp/servers/openapi-mcp-server) | Runtime, Python | 1.1.6 | Include and exclude tags, several auth types. Not run. |
| Speakeasy, Stainless | Commercial SDK generators | n/a | Generate an MCP server next to client SDKs. Not run. |

### 3.2. The Generated Server with FastMCP

The generated server passes the parsed YAML and our own HTTP client to *FastMCP.from_openapi()*. We need our own client because FastMCP does not read *securitySchemes*, so a client that FastMCP creates sends no credentials and the first tool call gets [HTTP 401](https://restfulapi.net/http-status-401-unauthorized/).

```text
import os
import sys
from pathlib import Path

import httpx2
import yaml
from fastmcp import FastMCP

spec = yaml.safe_load((Path(__file__).parent / "openapi.yaml").read_text())

# The MCP server calls the API with its own token, read from the environment.
api_client = httpx2.AsyncClient(
    base_url=os.environ.get("HELPDESK_API_URL", spec["servers"][0]["url"]),
    headers={"Authorization": f"Bearer {os.environ['HELPDESK_API_TOKEN']}"},
    timeout=10,
)

mcp = FastMCP.from_openapi(openapi_spec=spec, client=api_client, name="helpdesk-generated")

if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "http":
        mcp.run(transport="http", host="127.0.0.1", port=8001, show_banner=False)
    else:
        mcp.run(show_banner=False)
```

The script *compare_tools.py* starts the server, sends *tools/list* and measures each tool definition as compact JSON. Every operation became a tool, including the two admin operations.

```text
$ python compare_tools.py
== generated: 11 tools, 8,476 bytes, 2,083 tokens
   listTickets             1359 bytes   335 tokens  hints: none
   createTicket            1029 bytes   253 tokens  hints: none
   getTicket                858 bytes   214 tokens  hints: none
   deleteTicket             319 bytes    78 tokens  hints: none
   updateTicket            1099 bytes   270 tokens  hints: none
   listComments             752 bytes   183 tokens  hints: none
   addComment              1245 bytes   298 tokens  hints: none
   getCustomer              503 bytes   125 tokens  hints: none
   listAgents               452 bytes   113 tokens  hints: none
   purgeClosedTickets       392 bytes    94 tokens  hints: none
   getAuditLog              468 bytes   120 tokens  hints: none
```

### 3.3. A Second Generator on the Same Document

To check that these results are not specific to one library, we ran openapi-mcp-generator on the same *openapi.yaml*. The generator writes a TypeScript project, which we built with Node.js 22 and listed with the script *check_ts_server.py*.

```text
$ npx openapi-mcp-generator@4.1.0 --input openapi.yaml --output helpdesk-mcp
$ cd helpdesk-mcp && npm install && npm run build && cd ..
$ python check_ts_server.py helpdesk-mcp/build/index.js
protocol: 2025-11-25
11 tools, 3,940 bytes, 938 tokens
names: ['listTickets', 'createTicket', 'getTicket', 'deleteTicket', 'updateTicket', 'listComments', 'addComment', 'getCustomer', 'listAgents', 'purgeClosedTickets', 'getAuditLog']
> addComment {"ticket_id": "T-1003"}
  is_error=False
  Invalid arguments for tool 'addComment': requestBody (invalid_type): Required
```

We get the same 11 names in less than half the size, because this generator sends no *outputSchema*. The project depends on the TypeScript SDK 1.32.0, so it negotiated the older protocol version 2025-11-25 and still works with hosts on that version. The last line shows a problem, because the server rejected the arguments but returned `is_error=False`, so the host passes the rejection to the model as a successful result.

## 4. Where Generated Tools Go Wrong

Both generated servers work, and every call in our run reached the API with the right method, path and token. The problems appear when a model has to choose between the tools and fill in their arguments.

### 4.1. Tool Count and Token Cost

A host that includes the complete tool list in every model request pays for those definitions even when no tool is called. Hosts with tool search or on-demand loading can reduce that cost. Our 11 generated tools take 2,083 tokens, about 190 per tool, so an API with 200 operations would add roughly 38,000 tokens to every request (our estimate, not a measurement). More tools also means more similar names, such as *listTickets*, *listComments* and *listAgents*.

### 4.2. CRUD-Shaped Tools That Copy the Endpoints

REST operations are small and composable, which suits code. Suppose a user asks about the state of ticket T-1005 and its customer. With the generated tools, the model has to call *getTicket*, *getCustomer* and *listComments*, and each extra call is one more chance to pick the wrong tool or copy a wrong id. [Designing REST APIs for AI Agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/) covers the same problem from the API side.

### 4.3. Large Schemas, $ref and oneOf

A tool schema has no *components* section to point into, and the MCP specification sets [rules for resolving *$ref*](https://modelcontextprotocol.io/specification/2026-07-28/basic), so FastMCP inlines every *$ref*. Our *Ticket* schema appears in full in four output schemas. A *oneOf* body is harder, and FastMCP turns it into one flat object, because its docs call flat arguments the shape that tool-calling models fill most reliably. Our *addComment* body is either a public reply or an internal note, with *kind* as the discriminator.

```yaml
post:
  operationId: addComment
  requestBody:
    required: true
    content:
      application/json:
        schema:
          oneOf:
            - $ref: '#/components/schemas/PublicReply'
            - $ref: '#/components/schemas/InternalNote'
          discriminator:
            propertyName: kind
```

FastMCP merged both variants into one object, and the price is in the *required* list (descriptions removed).

```json
{
  "type": "object",
  "properties": {
    "ticket_id": {"type": "string"},
    "kind": {"anyOf": [{"type": "string", "const": "public_reply"},
                       {"type": "string", "const": "internal_note"}]},
    "body": {"type": "string"},
    "notify_customer": {"type": "boolean", "default": true},
    "mention": {"type": "array", "items": {"type": "string"}}
  },
  "required": ["ticket_id"]
}
```

Only *ticket_id* is required, although both variants require *kind* and *body*. The FastMCP docs say the discriminator stays required, but in our run with version 4.1.0 it did not. A call with only a ticket id passed the MCP server’s validation and failed at the API with [HTTP 422](https://restfulapi.net/http-status-422-unprocessable-content/), as the next output shows. The TypeScript generator kept the *oneOf* under one *requestBody* argument with its required fields, which is stricter but harder for a model to fill.

```text
$ python call_tools.py
== generated server
> listTickets {"status": "open"}
  10 tickets, next_cursor=MTA=
> addComment {"ticket_id": "T-1003"}
  is_error=True
  Error calling tool 'addComment': HTTP error 422: Unprocessable Content - {'type': 'about:blank', 'title': 'Unprocessable Content', 'status': 422, 'detail': 'Send kind (public_reply or internal_note) and a non-empty body.'}
> deleteTicket {"ticket_id": "T-1024"}
  is_error=False
  (empty result)
> getTicket {"ticket_id": "T-1024"}
  is_error=True
  Error calling tool 'getTicket': HTTP error 404: Not Found - {'type': 'about:blank', 'title': 'Not Found', 'status': 404, 'detail': 'Ticket T-1024 does not exist.'}
```

### 4.4. Pagination Left to the Model

Our API has 12 open tickets, but *listTickets* returned 10 and a *next_cursor* of *MTA=*. The description says “Use next_cursor to get the next page”, and the model has to notice that and call the tool again. If it does not, it answers with 10 of the 12 tickets and has no reason to think anything is missing. [Cursor pagination](https://restfulapi.net/api-pagination-sorting-filtering/) is right for REST clients, but for a model the tool should follow the cursor itself up to a limit.

### 4.5. DELETE and Other Risky Operations

In the same output, *deleteTicket* deleted T-1024 with no question asked, and the tool returned an empty result because the API answered HTTP 204. The next call got [HTTP 404](https://restfulapi.net/http-status-404-not-found/), so the ticket and its comments are gone. Any model connected to the server can call *purgeClosedTickets* in the same way. The [MCP security rules](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#security-considerations) ask clients to prompt the user before sensitive operations, and the host must enforce its own policy rather than assuming an unannotated tool is safe.

Annotations alone do not protect the API. Clients must treat annotations from untrusted servers as hints, and a confused model can still call a destructive tool. The safe default is to leave destructive and admin operations out of the MCP server, and keep the permission checks in the REST API.

### 4.6. Auth Secrets

The MCP server calls the API with its own credentials, and the model never sees them. Never add the token as a tool argument, because the model would see it, and it could end up in a log or in another tool’s input.

A stdio server gets only the environment variables that its host passes to it. The stdio client of the MCP Python SDK passes a short default list such as *PATH* and *HOME*, so our server failed with `KeyError: 'HELPDESK_API_TOKEN'` although the variable was set in the shell. In a host config, we put the token in the *env* block.

```text
{"mcpServers": {"helpdesk": {
  "command": "python",
  "args": ["/path/to/curated_server.py"],
  "env": {"HELPDESK_API_TOKEN": "dev-token-123"}
}}}
```

A shared token is fine for a demo. For a remote server with many users, each user needs their own token, and FastMCP does not forward the incoming *Authorization* header to the API. [OAuth for AI Agents](https://restfulapi.net/oauth-for-ai-agents/) covers per-user tokens for agents and MCP servers.

## 5. Curate the Tool List from the Same Document

Curating means deciding which jobs the model should do and shaping one tool per job. We go from the cheapest change to the most work, and the curated server in the example uses the last three steps together.

### 5.1. Filter by Tag or HTTP Method

A *RouteMap* in FastMCP matches operations by method, path pattern or tag, and *MCPType.EXCLUDE* drops them. Two rules remove the admin operations and every DELETE, and *mcp_names* renames tools by *operationId*.

```text
mcp = FastMCP.from_openapi(
    openapi_spec=spec,
    client=api_client,
    name="helpdesk-filtered",
    route_maps=[
        RouteMap(tags={"admin"}, mcp_type=MCPType.EXCLUDE),
        RouteMap(methods=["DELETE"], mcp_type=MCPType.EXCLUDE),
    ],
    mcp_names={"listTickets": "list_tickets", "getTicket": "get_ticket"},
)
```

```text
== filtered: 8 tools, 7,301 bytes, 1,792 tokens
   list_tickets            1361 bytes   336 tokens  hints: none
   createTicket            1029 bytes   253 tokens  hints: none
   get_ticket               860 bytes   214 tokens  hints: none
   updateTicket            1099 bytes   270 tokens  hints: none
   listComments             752 bytes   183 tokens  hints: none
   addComment              1245 bytes   298 tokens  hints: none
   getCustomer              503 bytes   125 tokens  hints: none
   listAgents               452 bytes   113 tokens  hints: none
```

Filtering is a small change, and it removes the two riskiest groups of tools. The remaining tools still copy the endpoints, though, and the *addComment* schema and the pagination problem stay as they were.

### 5.2. Mark Tools in the OpenAPI Document with an x- Extension

The OpenAPI Specification allows [specification extensions](https://spec.openapis.org/oas/v3.1.1.html#specification-extensions), which are fields that start with *x-*, hold any JSON value and are ignored by tools that do not know them. We added an *x-mcp-tool* object with a name and a model-facing description to each operation we want as a tool. An operation without it stays hidden, so a new endpoint never shows up in the MCP server by accident.

```text
  /customers/{customer_id}:
    get:
      operationId: getCustomer
      tags: [customers]
      summary: Get a customer
      ...
      x-mcp-tool:
        name: get_customer
        description: Get a customer's name, plan and contact email by customer id, for example C-201.
```

The curated server excludes every operation with a catch-all *RouteMap*. FastMCP calls *route_map_fn* for every route after the route maps, including the excluded ones, and its return value wins, so the marked operations come back as tools. A *mcp_component_fn* replaces the description and sets *readOnlyHint* for GET operations.

```python
def only_flagged(route: HTTPRoute, mcp_type: MCPType) -> MCPType:
    return MCPType.TOOL if "x-mcp-tool" in route.extensions else MCPType.EXCLUDE

def apply_x_mcp(route: HTTPRoute, tool: OpenAPITool) -> None:
    tool.description = route.extensions["x-mcp-tool"]["description"]
    tool.annotations = ToolAnnotations(readOnlyHint=route.method == "GET")

mcp = FastMCP.from_openapi(
    openapi_spec=spec,
    client=api_client,
    name="helpdesk-curated",
    route_maps=[RouteMap(mcp_type=MCPType.EXCLUDE)],
    route_map_fn=only_flagged,
    mcp_component_fn=apply_x_mcp,
    mcp_names=tool_names,
)
```

Keeping the marks in the OpenAPI document means the decision is reviewed in the same pull request as the endpoint. We did not call the extension *x-mcp*, because openapi-mcp-generator already reads *x-mcp* as a true or false flag.

### 5.3. Merge Steps into Task-Level Tools

Task-level tools are written by hand and call several endpoints for one job. They share a helper, *call_api()*, which sends the request with the same *api_client* and turns an HTTP error into a *ToolError* with the API’s *detail* text. The tool *find_tickets* follows *next_cursor* up to *max_results* and returns short rows.

```python
filters = {"status": status, "priority": priority, "assignee": assignee, "customer_id": customer_id}
params = {k: v for k, v in filters.items() if v}
rows, cursor = [], None
while len(rows) < max_results:
    page = await call_api("GET", "/tickets", params={**params, **({"cursor": cursor} if cursor else {})})
    rows += page["items"]
    cursor = page["next_cursor"]
    if not cursor:
        break
return FoundTickets(
    tickets=[TicketRow(**t) for t in rows[:max_results]],
    more_available=len(rows) > max_results or cursor is not None,
)
```

The tool returns a Pydantic model, so FastMCP builds a small *outputSchema* from our fields instead of the full *Ticket* schema. A second tool, *get_ticket_overview*, answers the T-1005 question from [Section 4.2](#4-2-crud-shaped-tools-that-copy-the-endpoints) with one call instead of three, and *find_tickets* returns all 12 open tickets with *more_available* set to false.

```text
== curated server
> find_tickets {"status": "open"}
  12 tickets, more_available=False
> get_ticket_overview {"ticket_id": "T-1005"}
  is_error=False
  {"ticket":{"id":"T-1005","subject":"Webhook calls stopped","status":"open","priority":"normal","assignee":null,"customer_id":"C-201"},"customer_name":"Northwind Traders","customer_plan":"enterprise","comments":[...]}
```

The API log shows that the tool fetched the second page itself.

```text
INFO:     127.0.0.1:47240 - "GET /tickets?status=open HTTP/1.1" 200 OK
INFO:     127.0.0.1:47240 - "GET /tickets?status=open&cursor=MTA%3D HTTP/1.1" 200 OK
```

### 5.4. A Confirmation Code for Write Tools

A write tool needs a hint for the host and a step that shows a summary before anything is written. The tool *close_ticket* carries *destructiveHint* and works in two calls. The first call writes nothing and returns a summary with a confirmation code, an HMAC of the ticket id and the resolution, and only a second call with that code closes the ticket. The tool also sets *idempotentHint* to false, because a retry after a failed PATCH would post a second note.

```python
CONFIRM_SECRET = secrets.token_bytes(32)

def confirmation_code(ticket_id: str, resolution: str) -> str:
    message = f"{ticket_id}|{resolution}".encode()
    return hmac.new(CONFIRM_SECRET, message, hashlib.sha256).hexdigest()[:12]

# Inside close_ticket(ticket_id, resolution, confirmation=None), after reading the ticket
code = confirmation_code(ticket_id, resolution)
if confirmation is None:
    return CloseResult(
        status="needs_confirmation",
        message=f"{ticket_id} '{ticket['subject']}' ({ticket['status']}, {ticket['priority']}) "
                f"will be closed with the note: {resolution}. Ask the user to confirm.",
        confirmation=code,
    )
if not hmac.compare_digest(confirmation, code):
    raise ToolError("Wrong confirmation code. Call close_ticket without a confirmation first.")
```

```text
> reply_to_customer {"ticket_id": "T-1003", "message": "We corrected the VAT number on your invoice."}
  is_error=False
  {"id":"T-1003","subject":"Export to CSV times out","status":"pending","priority":"low","assignee":"A-3","customer_id":"C-203"}
> close_ticket {"ticket_id": "T-1005", "resolution": "Webhook URL fixed", "confirmation": "123456abcdef"}
  is_error=True
  Wrong confirmation code. Call close_ticket without a confirmation first.
> close_ticket {"ticket_id": "T-1005", "resolution": "Webhook URL fixed"}
  {"status": "needs_confirmation", "message": "T-1005 'Webhook calls stopped' (open, normal) will be closed with the note: Webhook URL fixed. Ask the user to confirm.", "confirmation": "6231d0fbb275"}
> close_ticket {"ticket_id": "T-1005", "resolution": "Webhook URL fixed", "confirmation": "6231d0fbb275"}
  is_error=False
  {"status":"closed","message":"T-1005 is closed.","confirmation":null}
> deleteTicket {"ticket_id": "T-1023"}
  is_error=True
  Unknown tool: 'deleteTicket'
```

We can see that a guessed code fails, the first real call changes nothing, and the second call closes the ticket. The other write tool, *reply_to_customer*, emails a public reply, so it carries *openWorldHint*, and *deleteTicket* does not exist on the curated server at all.

![Sequence diagram: the model calls close_ticket without a code, the server reads the ticket and returns a summary with a confirmation code, the user agrees, and the second call with the code posts an internal note and patches the status to closed](../images/c9e37ad707-close-ticket-confirmation-sequence.png)

The first close_ticket call only reads the ticket and returns a code; nothing is written until a second call sends that code back.

**The confirmation code forces the summary step, but the human check belongs to the host, because the model can send the code back without asking anybody.** The MCP specification asks clients to prompt the user before sensitive operations, and MCP 2026-07-28 lets a server answer a tool call with an [input_required result](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#input-required-tool-results) that carries an [elicitation](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation) request, so the host asks the user outside the model. We use elicitation when the host supports it, keep the confirmation code for hosts that do not, and keep the REST API’s own permission checks in every case.

Treat the code as a binding between the previewed parameters and the submitted write. It does not establish who approved the write. A production workflow records approval in trusted host or server code and binds it to the authenticated user, ticket, resolution and an expiry. A model must not be able to approve its own request by echoing the code.

Regeneration should run the same contract checks as a hand-written change: list the exposed tools, compare their schemas, reject newly exposed admin routes, and exercise pagination and errors. Review a diff of the generated tool catalog whenever the OpenAPI document or converter version changes.

## 6. Generated vs Curated Tools, Side by Side

All numbers come from *compare_tools.py* and *check_ts_server.py* against the same *openapi.yaml*. The curated server has about half the tools and 38% fewer tokens than the generated FastMCP server.

```text
== curated: 6 tools, 5,376 bytes, 1,296 tokens
   find_tickets            1346 bytes   333 tokens  hints: readOnly
   get_ticket_overview     1096 bytes   262 tokens  hints: readOnly
   reply_to_customer        818 bytes   193 tokens  hints: openWorld
   close_ticket             910 bytes   207 tokens  hints: destructive
   get_customer             607 bytes   148 tokens  hints: readOnly
   list_agents              599 bytes   153 tokens  hints: readOnly
```

The bigger change is in what the tools do, which the comparison of all four servers shows.

|  | Generated (FastMCP) | Generated (TypeScript) | Filtered | Curated |
| --- | --- | --- | --- | --- |
| Tools | 11 | 11 | 8 | 6 |
| Tool list size | 8,476 bytes, 2,083 tokens | 3,940 bytes, 938 tokens | 7,301 bytes, 1,792 tokens | 5,376 bytes, 1,296 tokens |
| Names | operationIds | operationIds | 2 renamed | task names |
| DELETE and admin tools | yes | yes | no | no |
| Annotations | none | none | none | on all 6 tools |
| Pagination | model follows the cursor | model follows the cursor | model follows the cursor | tool follows the cursor |
| Calls to answer the T-1005 question | 3 | 3 | 3 | 1 |
| Confirmation before writes | no | no | no | yes |

The TypeScript server is the smallest because it sends no output schemas, and our curated *find_tickets* is still 333 tokens because Pydantic writes every optional filter as an *anyOf* with *null*.

![Side-by-side lists: 11 generated tools (8,476 bytes, 2,083 tokens) on the left and 6 curated tools (5,376 bytes, 1,296 tokens) on the right, with lines showing which operations feed each curated tool and four operations not exposed](../images/3152df5c1e-generated-vs-curated-mcp-tool-list.png)

Seven operations feed six curated tools; delete, purge, audit log and create are not exposed at all.

## 7. How to Run the OpenAPI to MCP Server Example

The example is a Helpdesk API with tickets, comments, customers and agents, described by one OpenAPI 3.1 document with 11 operations. The document uses the features that make conversion hard, such as *$ref* to shared schemas, a *oneOf* body with a discriminator, cursor pagination, bearer authentication, an *admin* tag and the *x-mcp-tool* extension. The REST API is a FastAPI app with 24 tickets in memory that returns errors as [Problem Details](https://restfulapi.net/rest-api-error-handling/). All files and the full run log are in the [openapi-to-mcp-server-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/openapi-to-mcp-server-example).

| File | What it does |
| --- | --- |
| *openapi.yaml* | The OpenAPI 3.1 document with 11 operations |
| *helpdesk_api.py* | The FastAPI app that implements the document |
| *generated_server.py* | Every operation becomes a tool with *FastMCP.from_openapi()* |
| *filtered_server.py* | Generated, without the *admin* operations and without DELETE |
| *curated_server.py* | Only operations marked with *x-mcp-tool*, plus four hand-written task-level tools |
| *compare_tools.py* | Lists the tools of the three servers and measures their size in bytes and tokens |
| *call_tools.py* | Calls the same jobs on the generated and the curated server |
| *check_ts_server.py* | Lists and calls the TypeScript server that openapi-mcp-generator creates |

We used Python 3.13, fastmcp 4.1.0 (which installs the official mcp SDK 2.3.0 and uses MCP protocol version 2026-07-28), httpx2 2.13.1, FastAPI 0.143.0, Uvicorn 0.54.0, PyYAML 6.0.3 and tiktoken 0.14.0. The token counts use the *o200k_base* encoding, and other models split text differently, so we read them as relative sizes.

Every terminal needs the activated venv and *HELPDESK_API_TOKEN*, because the API checks the bearer token and the test clients pass the same value to each MCP server in the *env* argument. On Windows, use `.venv\Scripts\activate` and `set` instead of `source` and `export`.

```text
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt

# Terminal 1: the Helpdesk API (uses dev-token-123 when HELPDESK_API_TOKEN is not set)
source .venv/bin/activate
export HELPDESK_API_TOKEN=dev-token-123
uvicorn helpdesk_api:app --port 8080

# Terminal 2: the test clients start each MCP server over stdio
source .venv/bin/activate
export HELPDESK_API_TOKEN=dev-token-123
python compare_tools.py
python call_tools.py
```

The outputs in sections 3 to 6 come from these two scripts and from *check_ts_server.py*. Restart the API before running *call_tools.py* again, because the calls delete T-1024, reply on T-1003 and close T-1005.

## 8. Conclusion

An OpenAPI document maps cleanly to MCP tools, and a generator gives us a working server in minutes. That server mirrors the REST API, though. On our Helpdesk API it exposed a DELETE tool with no hint, required only one of three needed fields and left pagination to the model. We treat the generated list as a draft, filter it, mark the operations we want in the document, write task-level tools for real jobs and confirm every write.

## 9. References

The MCP links point to version 2026-07-28 of the specification, the current version in October 2026. The FastMCP links match version 4.1.0.

- [MCP specification 2026-07-28, Tools (tool definition, names, annotations, security considerations)](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [MCP specification 2026-07-28, Overview ($ref resolution, JSON Schema usage)](https://modelcontextprotocol.io/specification/2026-07-28/basic)

- [MCP specification 2026-07-28, Elicitation](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation)

- [OpenAPI Specification 3.1.1, Section 4.8.10 (Operation Object)](https://spec.openapis.org/oas/v3.1.1.html#operation-object)

- [OpenAPI Specification 3.1.1, Section 4.9 (Specification Extensions)](https://spec.openapis.org/oas/v3.1.1.html#specification-extensions)

- [FastMCP documentation, OpenAPI integration](https://gofastmcp.com/integrations/openapi)

- [fastmcp 4.1.0 on PyPI](https://pypi.org/project/fastmcp/4.1.0/)

- [openapi-mcp-generator package and README (jsDelivr)](https://www.jsdelivr.com/package/npm/openapi-mcp-generator)

- [AWS Labs OpenAPI MCP Server](https://awslabs.github.io/mcp/servers/openapi-mcp-server)

- [Jeremiah Lowin, Stop Converting Your REST APIs to MCP](https://www.jlowin.dev/blog/stop-converting-rest-apis-to-mcp)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/openapi-to-mcp-server-example)
