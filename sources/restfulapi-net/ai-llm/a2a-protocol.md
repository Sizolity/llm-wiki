<!-- 来源: https://restfulapi.net/a2a-protocol/ | 分类: AI / LLM | 原站标题: A2A Protocol Explained (A2A vs MCP) | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# A2A Protocol Explained (A2A vs MCP)

**The A2A (Agent2Agent) protocol is an open standard that lets one AI agent find another agent, send it a task, and get back status updates and results over HTTP, without either agent seeing the other’s prompts, tools or memory.** Google created A2A in 2025, the [Agentic AI Foundation](https://aaif.io/) at the Linux Foundation maintains it next to MCP, and version 1.0 of the specification defines the messages, the task lifecycle and three wire formats (JSON-RPC 2.0, gRPC and HTTP+JSON).

We use A2A when an agent needs help from an agent that another team, department or company runs, such as a travel-booking agent that asks a finance team’s agent whether an expense fits the travel policy. Inside one agent, we keep using function calls or MCP for tools, because A2A connects agents to agents, not agents to tools.

## 1. What Is the A2A Protocol?

The following example shows discovery when the client starts without a cached Agent Card. The client agent reads the remote agent’s Agent Card from a well-known URL, and the card lists the skills and the endpoint to call. The card is shortened, and the full card also has a *description*, a *version*, the default input and output media types and skill *tags*.

```bash
curl http://127.0.0.1:9999/.well-known/agent-card.json
```

```json
{
  "name": "Expense Policy Agent",
  "supportedInterfaces": [{"url": "http://127.0.0.1:9999/a2a", "protocolBinding": "JSONRPC", "protocolVersion": "1.0"}],
  "capabilities": {"streaming": true, "pushNotifications": false},
  "skills": [
    {"id": "check-expense", "name": "Check an expense", "description": "Checks one expense against the policy limit. Needs the receipt id."},
    {"id": "audit-report", "name": "Audit a monthly report", "description": "Audits all expenses of a month and streams progress."}
  ]
}
```

Notice that the card describes what the agent can do and how to reach it, but nothing about how the agent works inside. The client sends its request to the URL in *supportedInterfaces* and gets back a task.

A2A is a protocol between two agents that do not share code. One agent, the client, sends a message to another agent, the server, and the server answers either with a message or with a task that tracks the work. The [A2A specification](https://a2a-protocol.org/latest/specification/) calls the agents “opaque”, which means the client sees only the inputs and outputs, never the model, prompts or tools behind them.

A2A defines the operations once and maps them to three protocol bindings. The JSON-RPC binding sends [JSON-RPC 2.0](https://www.jsonrpc.org/specification) requests over HTTP, the gRPC binding uses protocol buffers, and the HTTP+JSON binding uses REST-style URLs such as *POST /message:send*. An agent lists the bindings it supports in its Agent Card, and the client picks the first one it can use.

### 1.1. How Does an Agent Find Another Agent?

An A2A server must publish an Agent Card, a JSON document with the agent’s name, description, version, endpoints, capabilities, skills and security requirements. The standard location is [the well-known URI](https://a2a-protocol.org/latest/specification/#82-discovery-mechanisms) *https://{server_domain}/.well-known/agent-card.json*, and clients can also find cards in registries or get the card URL by configuration.

The card has four parts that a client reads before the first request.

- The *supportedInterfaces* array lists each endpoint with its *url*, *protocolBinding* (*JSONRPC*, *GRPC* or *HTTP+JSON*) and *protocolVersion*, in order of preference.

- The *capabilities* object says whether the agent supports *streaming*, *pushNotifications* and an *extendedAgentCard*, a second card with more details that only authenticated clients can read.

- The *skills* array describes the tasks the agent accepts, each with an *id*, *name*, *description*, *tags* and *examples*, so a client agent’s model can decide which agent fits a request.

- The *securitySchemes* and *securityRequirements* fields declare how clients authenticate, with scheme types such as API keys, HTTP authentication with bearer tokens, [OAuth 2.0](https://restfulapi.net/oauth-for-ai-agents/), OpenID Connect and mutual TLS.

Agent Cards change rarely, so the specification recommends *Cache-Control* with *max-age* and an *ETag* on the card endpoint, which lets clients send [conditional requests](https://restfulapi.net/http-status-304-not-modified/) with *If-None-Match*. A card can also carry *signatures* that let a client check that nobody changed the card on the way.

### 1.2. What Are Tasks, Messages and Artifacts?

A message is one turn of the conversation. Each message has a *messageId*, a *role* of *ROLE_USER* for the client or *ROLE_AGENT* for the server, and a list of *parts*. A part holds one piece of content, either *text*, *raw* bytes encoded in Base64, a *url* to a file, or structured *data* as a JSON value, with an optional *mediaType*.

A task is the unit of work that the server creates for a request. A task has an *id*, a *contextId* that groups related tasks and messages, a *status* with a *state*, a *history* of messages, and *artifacts*. An artifact is a result of the task, such as a report or a JSON object, and it is built from parts like a message.

Suppose a travel-booking agent asks the expense agent to check a hotel bill of 180 EUR but forgets the receipt id. The expense agent does not fail the task. The expense agent moves the task to *TASK_STATE_INPUT_REQUIRED* with a status message that asks for the receipt, and the client sends a second message with the same *taskId* to continue.

The [TaskState enum](https://a2a-protocol.org/latest/specification/#413-taskstate) has eight states besides *TASK_STATE_UNSPECIFIED*.

| State | Meaning | Final |
| --- | --- | --- |
| *TASK_STATE_SUBMITTED* | The server accepted the task | No |
| *TASK_STATE_WORKING* | The agent is processing the task | No |
| *TASK_STATE_INPUT_REQUIRED* | The agent needs more input from the client | No, interrupted |
| *TASK_STATE_AUTH_REQUIRED* | The agent needs authentication to continue | No, interrupted |
| *TASK_STATE_COMPLETED* | The task finished with a result | Yes |
| *TASK_STATE_FAILED* | The task finished with an error | Yes |
| *TASK_STATE_CANCELED* | The client canceled the task | Yes |
| *TASK_STATE_REJECTED* | The agent decided not to do the task | Yes |

![State diagram of an A2A task. SUBMITTED leads to WORKING, or directly to an interrupted or final state. WORKING can move to INPUT_REQUIRED when the agent asks for input and back to WORKING when the client sends a message with the same taskId, and to AUTH_REQUIRED and back. WORKING ends in one of the final states COMPLETED, FAILED, CANCELED or REJECTED, and the agent can also reject a submitted task at once. All state names start with TASK_STATE_, and a task in a final state accepts no more messages or cancel requests.](../images/9b3be96e2b-a2a-task-lifecycle.png)

A task can pause for input or authentication any number of times, but a final state ends the task.

### 1.3. What Does an A2A Request Look Like?

With the JSON-RPC binding, every operation is a JSON-RPC 2.0 request to the URL from the Agent Card, and version 1.0 uses PascalCase method names. **The client must send the *A2A-Version* header on every request, because a server reads a missing or empty header as version 0.3, and a server that supports only 1.0 answers with a *VersionNotSupportedError*.**

The following example is a *SendMessage* request and the response from the example agent, shortened to the main fields. The response holds either a *task* or a *message*. By default, *SendMessage* waits until the task reaches a final or interrupted state, and a client that sets *returnImmediately* in the request configuration gets the task right after the server creates it and follows it with *GetTask*.

```http
POST /a2a HTTP/1.1
Content-Type: application/json
A2A-Version: 1.0

{"jsonrpc": "2.0", "id": "1", "method": "SendMessage",
 "params": {"message": {"messageId": "msg-1", "role": "ROLE_USER",
                        "parts": [{"text": "Check expense: hotel 180 EUR"}]}}}
```

```json
{"jsonrpc": "2.0", "id": "1", "result": {"task": {
  "id": "task-1ce5d4f4", "contextId": "ctx-36c920b8",
  "status": {"state": "TASK_STATE_INPUT_REQUIRED",
             "message": {"role": "ROLE_AGENT", "parts": [{"text": "Please send the receipt id (for example R-1234)."}]}}}}}
```

The [method mapping table](https://a2a-protocol.org/latest/specification/#53-method-mapping-reference) of the specification lists eleven operations. The six core operations have the following names in the JSON-RPC and HTTP+JSON bindings.

| Operation | JSON-RPC method | HTTP+JSON endpoint |
| --- | --- | --- |
| Send a message | *SendMessage* | *POST /message:send* |
| Send a message and stream updates | *SendStreamingMessage* | *POST /message:stream* |
| Read a task | *GetTask* | *GET /tasks/{id}* |
| List tasks | *ListTasks* | *GET /tasks* |
| Cancel a task | *CancelTask* | *POST /tasks/{id}:cancel* |
| Subscribe to updates of an existing task | *SubscribeToTask* | *POST /tasks/{id}:subscribe* |

Errors use the JSON-RPC 2.0 error object, with A2A-specific codes from -32001 to -32099 and details in *error.data*. For example, *TaskNotFoundError* is -32001, *TaskNotCancelableError* is -32002 and *VersionNotSupportedError* is -32009, and the HTTP+JSON binding maps the same errors to [HTTP 404](https://restfulapi.net/http-status-404-not-found/) or [HTTP 400](https://restfulapi.net/http-status-400-bad-request/).

### 1.4. How Does A2A Deliver Updates for Long Tasks?

A2A gives the client three ways to follow a task that takes a while. The choice depends on how long the task runs and whether the client can keep a connection open.

| Method | When to use | How the client gets updates |
| --- | --- | --- |
| Polling with *GetTask* | Short tasks, or a client that cannot keep a connection open | The client calls *GetTask* with the task id until the task reaches a final or interrupted state. |
| Streaming with *SendStreamingMessage* | Tasks of seconds to minutes with progress that a user should see | The server answers with *Content-Type: text/event-stream* and sends one [server-sent event](https://restfulapi.net/streaming-llm-responses-server-sent-events/) per *task*, *message*, *statusUpdate* or *artifactUpdate*. An *artifactUpdate* can send an artifact in pieces with *append* and *lastChunk*, and a client that lost the connection reconnects with *SubscribeToTask*. |
| Push notifications with a *TaskPushNotificationConfig* | Tasks of minutes or hours | The client registers a webhook URL, and the server posts updates to that URL with the credentials from the configuration. |

![Sequence diagram between a client agent and a remote A2A server. The client fetches /.well-known/agent-card.json and gets skills, supportedInterfaces and capabilities. It sends SendMessage with Check expense hotel 180 EUR and the header A2A-Version 1.0, and gets a task in TASK_STATE_INPUT_REQUIRED asking for the receipt id. It sends SendMessage Receipt R-5512 with the same taskId and contextId, and gets the task in TASK_STATE_COMPLETED with the policy-check artifact. It sends SendStreamingMessage Audit expenses for October and receives server-sent events, a task in TASK_STATE_WORKING, three artifactUpdate events and a statusUpdate with TASK_STATE_COMPLETED. GetTask reads a task later and CancelTask on a finished task returns error -32002.](../images/375127e55e-a2a-json-rpc-conversation.png)

A client discovers the agent once, continues an interrupted task with its taskId, and streams long work over server-sent events.

**A server that accepts webhook URLs should validate them, because an attacker could otherwise make the server call internal systems (server-side request forgery).** The specification recommends the check, and it requires the server to send the credentials from the push configuration with each webhook request.

## 2. A2A vs MCP

A2A and MCP solve different problems, and the [A2A documentation](https://a2a-protocol.org/latest/topics/a2a-and-mcp/) describes them as complementary. The [Model Context Protocol](https://restfulapi.net/mcp-vs-rest-api/) (MCP) connects one agent to its tools and data sources, and the agent’s model decides which tool to call. A2A connects an agent to another agent, which decides on its own how to do the task.

| Topic | MCP | A2A |
| --- | --- | --- |
| Connects | An agent to tools, resources and prompts | An agent to another agent |
| The other side is | A tool with a JSON Schema for its inputs | An opaque agent with its own model, tools and rules |
| Discovery | The MCP client asks the server for its tools | The Agent Card at */.well-known/agent-card.json* |
| Unit of work | A tool call with arguments and a result | A task with states, history and artifacts |
| Multi-turn | A tool call can ask for input over several round trips, then returns one result | A task can pause for input many times and keeps a history and a *contextId* |
| Long work | Progress notifications, and polling with the optional tasks extension | Streaming, polling or push notifications |
| Wire format | JSON-RPC 2.0 over stdio or Streamable HTTP | JSON-RPC 2.0, gRPC or HTTP+JSON over HTTP |
| Governance | [Agentic AI Foundation](https://www.anthropic.com/news/donating-the-model-context-protocol-and-establishing-of-the-agentic-ai-foundation) at the Linux Foundation (created by Anthropic) | Agentic AI Foundation at the Linux Foundation (created by Google) |

![Two team boundaries. In the travel team, a travel-booking agent uses MCP to reach a flight search MCP server and a hotel booking MCP server, which shows MCP as vertical, adding tools to one agent. The travel-booking agent sends an A2A task across to the finance team's Expense Policy Agent and gets status and artifacts back. The finance agent uses its own MCP server for the policy database, and the client agent sees only the Agent Card and the task results, not the finance agent's tools or data. A2A is horizontal and connects agents across team and company boundaries.](../images/33ffca9b18-a2a-vs-mcp.png)

MCP gives one agent its tools, while A2A lets an agent hand a task to another team’s agent without seeing its tools.

A real system uses both protocols. The travel-booking agent calls its booking tools through MCP and sends the expense check to the finance team’s agent through A2A, and the finance agent reads the policy database through its own MCP server. The client agent never sees the finance agent’s tools, which keeps the implementation behind that team’s boundary. Messages and artifacts can still expose policy or customer data, so the finance agent must authorize what it returns.

## 3. When Should We Use A2A?

A2A adds an Agent Card, a task store (a database of task objects) and a second protocol to the system, so the cost is worth paying only when the other side is a real agent.

| Situation | Use |
| --- | --- |
| The other agent belongs to another team or company, and we call it without access to its prompts, tools or data | A2A |
| The work takes minutes or hours, needs follow-up questions, or produces several results that arrive in pieces | A2A |
| Many client agents built with different frameworks call the same agent | A2A, because one Agent Card and task model replace a custom integration per client |
| The capability is a function with clear inputs and outputs, such as reading an invoice or converting a currency | An MCP tool, or a REST endpoint with an OpenAPI description |
| Both agents run in the same application and framework | A direct function call or the framework’s own hand-over between agents |

## 4. What Changed in A2A 1.0?

Many tutorials and SDK examples were written for version 0.3, so their field names differ from the current specification. The 1.0 specification has a migration appendix that also covers the removed *kind* field and the moved extended card flag.

| Topic | Version 0.3 | Version 1.0 |
| --- | --- | --- |
| JSON-RPC methods | *message/send*, *message/stream*, *tasks/get*, *tasks/cancel* | *SendMessage*, *SendStreamingMessage*, *GetTask*, *CancelTask* |
| Task states | `"working"`, `"input-required"`, `"completed"` | *TASK_STATE_WORKING*, *TASK_STATE_INPUT_REQUIRED*, *TASK_STATE_COMPLETED* |
| Type of a part or event | A *kind* field, such as `"kind": "text"` | The field name itself, such as *text*, *data* or *artifactUpdate* |
| Endpoints in the Agent Card | *url*, *preferredTransport* and *additionalInterfaces* | *supportedInterfaces* with *protocolBinding* and *protocolVersion* |
| Extended card flag | Top-level *supportsExtendedAgentCard* | *capabilities.extendedAgentCard* |
| Version negotiation | No header | *A2A-Version* header, where a missing or empty value means 0.3 |

The [A2A Python SDK](https://pypi.org/project/a2a-sdk/) 1.x supports version 1.0 and has a migration guide from 0.3. A server can keep a 0.3 interface next to the 1.0 interface during the migration, because the Agent Card lists each interface with its *protocolVersion*.

## 5. A2A Protocol Example in Python

The following example is an Expense Policy Agent from a finance team that other agents call over A2A 1.0, built with Python 3.13, FastAPI 0.143.0, Uvicorn 0.54.0 and a2a-sdk 1.2.2. The agent is written at the wire level, so every JSON field is visible, and its logic is a few fixed rules instead of a model. Two clients call the agent, one with plain HTTP and one with the official A2A Python SDK, which parses the example responses using the SDK’s protocol types. That is useful interoperability coverage, not a complete conformance test. The full code is in the [a2a-protocol-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/a2a-protocol-example).

| File | What it does |
| --- | --- |
| *expense_agent.py* | The A2A server on port 9999, with the Agent Card, *SendMessage*, *SendStreamingMessage*, *GetTask* and *CancelTask* over JSON-RPC, and the A2A error codes |
| *client.py* | Calls every operation with plain HTTP and prints the JSON |
| *sdk_client.py* | Sends one message with the a2a-sdk client |
| *run_demo.sh* | Starts the agent, runs both clients and stops the agent |
| *OUTPUTS.txt* | The output of a real run |

### 5.1. Key Code in the Agent

The JSON-RPC endpoint checks the *A2A-Version* header first and then dispatches on the method name. A missing or empty header means version 0.3, which the example agent does not support.

```python
@app.post("/a2a")
async def a2a(request: Request):
    body = await request.json()
    request_id, method, params = body.get("id"), body.get("method"), body.get("params", {})
    version = request.headers.get("A2A-Version") or "0.3"  # a missing or empty header means 0.3 (spec 3.6.2)
    if version != "1.0":
        return rpc_error(request_id, "VersionNotSupportedError",
                         {"reason": "VERSION_NOT_SUPPORTED", "metadata": {"requested": version, "supported": "1.0"}})

    if method == "SendMessage":
        if params["message"].get("taskId") and params["message"]["taskId"] not in tasks:
            return rpc_error(request_id, "TaskNotFoundError", {"reason": "TASK_NOT_FOUND"})
        task = start_or_continue(params)
        check_expense(task, params["message"])
        return rpc_result(request_id, {"task": task})
```

The check moves the task to *TASK_STATE_INPUT_REQUIRED* when no receipt id appears in the task history. With a receipt, the task completes with an artifact that has a *data* part for programs and a *text* part for people.

```python
if receipt is None:
    task["status"] = {"state": "TASK_STATE_INPUT_REQUIRED", "timestamp": now(),
                      "message": agent_message("Please send the receipt id (for example R-1234).",
                                               task["contextId"], task["id"])}
    return
approved = int(amount.group(1)) <= LIMITS_EUR[category]
task["artifacts"] = [{"artifactId": new_id("art"), "name": "policy-check", "parts": [
    {"data": {"category": category, "amountEur": int(amount.group(1)), "limitEur": LIMITS_EUR[category],
              "receipt": receipt.group(0), "approved": approved}, "mediaType": "application/json"},
    {"text": f"{category} {amount.group(1)} EUR is {'within' if approved else 'over'} the "
             f"{LIMITS_EUR[category]} EUR limit."}]}]
task["status"] = {"state": "TASK_STATE_COMPLETED", "timestamp": now()}
```

### 5.2. How to Run the Agent and Both Clients

The script *run_demo.sh* starts the agent, runs both clients and stops the agent. On Windows, run the commands in Git Bash or WSL.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/a2a-protocol-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
./run_demo.sh
```

The plain HTTP client first sends a message without *A2A-Version*, and the agent answers with error -32009 because it reads the missing header as version 0.3.

```json
{"jsonrpc": "2.0", "id": "6e228fcd", "error": {"code": -32009, "message": "Protocol version not supported",
  "data": [{"@type": "type.googleapis.com/google.rpc.ErrorInfo", "domain": "a2a-protocol.org",
            "reason": "VERSION_NOT_SUPPORTED", "metadata": {"requested": "0.3", "supported": "1.0"}}]}}
```

With the header, the first message stops in *TASK_STATE_INPUT_REQUIRED*, and the follow-up with the same *taskId* completes the task. The client then reads the task with *GetTask* and *historyLength* 1, so the response holds only the last message of the history, a cancel request for the finished task returns error -32002, and the audit request streams one event per step.

```text
== SendMessage, missing receipt
state: TASK_STATE_INPUT_REQUIRED | agent says: Please send the receipt id (for example R-1234).

== GetTask: TASK_STATE_COMPLETED | history items: 1

== SendStreamingMessage (one line per SSE event)
Content-Type: text/event-stream; charset=utf-8
task            TASK_STATE_WORKING
artifactUpdate  12 expenses checked.
artifactUpdate  1 hotel night over the limit (240 EUR).
artifactUpdate  Total 1,830 EUR.
statusUpdate    TASK_STATE_COMPLETED
```

The SDK client reads the Agent Card, picks the JSON-RPC interface, sends *A2A-Version: 1.0*, and parses the task into protocol buffer objects. The numbers in the *data* part come back as floats, because the SDK stores JSON values in the protocol buffer type *Value* (the protobuf type for any JSON value), which has only one number type, a double.

```text
SDK SendMessage -> state: TASK_STATE_COMPLETED
artifact data: {'approved': False, 'category': 'taxi', 'limitEur': 80.0, 'receipt': 'R-7781', 'amountEur': 95.0}
artifact text: taxi 95 EUR is over the 80 EUR limit.
```

### 5.3. How to Build a Production Agent

For a real agent, use the server side of the [A2A Python SDK](https://pypi.org/project/a2a-sdk/) or the SDK for your language instead of hand-written JSON-RPC, and call a model and tools inside the request handler. Add a security scheme to the Agent Card and check the credentials on every request, store tasks in a database instead of memory, and keep the receipt and policy data on the server side, where client agents cannot read the data through the protocol.

Bind each task and artifact to the authenticated caller. A task ID groups work; it is not a credential. Apply the same access checks when a client polls, continues a task, subscribes to events or downloads the result, and validate any webhook destination before making outbound requests.

Treat the remote agent’s result as data from another system. A completed task means the remote workflow finished, not that its conclusion is factually correct or authorized for every downstream use. Validate the returned fields and keep local approval rules before acting on a recommendation that moves money or changes records.

## 6. Conclusion

The A2A protocol lets agents from different teams and vendors work together without sharing their internals. A client agent finds the remote agent through its Agent Card, sends messages with *SendMessage*, and follows a task through its states, with results in artifacts and updates over polling, streaming or push notifications. MCP connects an agent to its tools and A2A connects agents to each other, so most multi-agent systems use both. When reading older A2A examples, check the version, because 1.0 renamed the methods, the states and the type fields. For the design of the APIs that agents call, see [designing REST APIs for AI agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/).

## 7. References

- [A2A Protocol Specification (latest, version 1.0)](https://a2a-protocol.org/latest/specification/)

- [A2A Protocol Specification, version 0.3.0](https://a2a-protocol.org/v0.3.0/specification/)

- [A2A project overview](https://a2a-protocol.org/latest/)

- [A2A and MCP](https://a2a-protocol.org/latest/topics/a2a-and-mcp/)

- [Google Developers Blog, A2A launch](https://developers.googleblog.com/en/a2a-a-new-era-of-agent-interoperability/)

- [A2A Python SDK on PyPI](https://pypi.org/project/a2a-sdk/)

- [JSON-RPC 2.0 Specification](https://www.jsonrpc.org/specification)

- [Model Context Protocol](https://modelcontextprotocol.io/)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/a2a-protocol-example)
