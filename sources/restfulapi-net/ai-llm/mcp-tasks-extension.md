<!-- 来源: https://restfulapi.net/mcp-tasks-extension/ | 分类: AI / LLM | 原站标题: MCP Tasks for Long-Running Tool Calls | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP Tasks for Long-Running Tool Calls

**MCP tasks let an MCP server answer a long tool call with a task handle instead of the final result, so the client can poll for the status and fetch the result when the work is done.** Tasks are defined by the official Tasks extension of the [Model Context Protocol](https://modelcontextprotocol.io/extensions/tasks/overview) (MCP), with the identifier *io.modelcontextprotocol/tasks*, and they work with protocol version 2026-07-28.

We use MCP tasks for tool calls that take longer than a client or a proxy waits for one response, such as a data export, a CI pipeline, a batch import or a job that waits for a human approval. The client keeps each request short, and the work continues on the server between the requests.

## 1. What Are MCP Tasks?

The following example shows an MCP server that exports one year of invoices. The client calls the tool, and instead of the export result the server returns a task with the status *working*.

```json
// --> tools/call {"name": "export_invoices", "arguments": {"year": 2025}}
// <-- result
{
  "resultType": "task",
  "taskId": "MnXVEpN00KcqmbDZE3T8fw",
  "status": "working",
  "createdAt": "2026-10-10T05:38:38Z",
  "lastUpdatedAt": "2026-10-10T05:38:38Z",
  "ttlMs": 600000,
  "pollIntervalMs": 1000,
  "statusMessage": "Export started."
}
```

Notice the field *resultType* with the value *task*, which tells the client that the result is a task handle and not a normal tool result. We follow a task from *working* to a final status, including polling, cancellation and a question to the user in the middle of the work, compare MCP tasks with the HTTP 202 pattern and run a Python server and client.

An MCP task is a record on the server that tracks one long-running request. The task has a random *taskId*, a *status*, timestamps and a lifetime, and when the work is done the task holds the same result that the request would have returned without a task. The client reads the task with *tasks/get* as often as it needs, so no single HTTP request has to stay open until the work finishes.

### 1.1. Why Do Long Tool Calls Fail Without Tasks?

A normal MCP tool call is one JSON-RPC request with one response. When the tool needs ten minutes, the client or a proxy in between stops waiting long before the result arrives, and the [Tasks overview](https://modelcontextprotocol.io/extensions/tasks/overview) also names a client that restarts in the middle of the work.

Suppose an accounting app asks an AI assistant to export all invoices of last year. The export takes several minutes, and the reverse proxy in front of the MCP server closes idle requests after 60 seconds (our example value). Without tasks, the proxy returns an error such as [HTTP 504 Gateway Timeout](https://restfulapi.net/http-status-504-gateway-timeout/), the client never sees the file name, and a retry starts the whole export again.

With tasks, the first request can return promptly with a *taskId*, and each later *tasks/get* request is short as well. A client that restarts keeps polling with the same *taskId*, because the task lives on the server and not in the connection.

### 1.2. Where Did Tasks Come From?

Tasks first appeared as an experimental feature of the core specification in version 2025-11-25. The 2026-07-28 release [moved tasks into an official extension](https://modelcontextprotocol.io/specification/2026-07-28/changelog) and changed the design in [SEP-2663](https://modelcontextprotocol.io/seps/2663-tasks-extension), so older tutorials still show methods that no longer work.

| Topic | 2025-11-25 (experimental) | 2026-07-28 Tasks extension |
| --- | --- | --- |
| Opt-in | The client adds a *task* parameter to each *tools/call*, and the tool declares *execution.taskSupport* | The client declares the extension in its capabilities, and the server decides per request |
| Result of the call | A task, only when the client asked for one | Either the normal result or a task with *resultType* *task* |
| Final result | *tasks/result*, which blocks until the work ends | *tasks/get* returns the result in the task when the status is *completed* |
| Input in the middle of a task | Through the blocking *tasks/result* request | *tasks/get* shows *inputRequests*, and the client answers with *tasks/update* |
| Listing tasks | *tasks/list* | Removed |

Under the Tasks extension, a client that calls *tasks/result* gets error *-32601* (Method not found), and the server ignores a *task* parameter on *tools/call*.

## 2. How Do MCP Tasks Work?

A task goes through five steps, and the fifth one happens only when the server needs an answer from the user.

1. The client declares support for the extension on the request.

2. The server answers a long *tools/call* with a task.

3. The client polls the task with *tasks/get*.

4. The client reads the final result from the task when the status is *completed*.

5. When the status is *input_required*, the client answers the questions with *tasks/update* and keeps polling.

![Sequence diagram between an MCP client and an MCP server. The client sends tools/call export_invoices for the year 2025 and declares the io.modelcontextprotocol/tasks extension in _meta. The server returns resultType task with a taskId, status working, ttlMs 600000, pollIntervalMs 1000, createdAt and lastUpdatedAt. The client repeats tasks/get every pollIntervalMs and gets status working with the message Exported 4 of 12 months. A later tasks/get returns status input_required with an include_emails form in inputRequests. The client sends tasks/update with inputResponses and gets an empty acknowledgement. The last tasks/get returns status completed with the tool result. A note says each request is short, so no HTTP timeout is hit, and tasks/cancel asks the server to stop.](../images/c126182a50-mcp-tasks-polling-sequence.png)

The tools/call request returns a task at once, and short tasks/get polls carry the work to the final result.

### 2.1. Declare the Tasks Extension

A client that can handle tasks adds the extension under *extensions* in the client capabilities, which every 2026-07-28 request carries in *_meta* because the protocol has no session handshake. The server lists the same extension in its [server/discover](https://modelcontextprotocol.io/specification/2026-07-28/server/discover) result.

```json
"_meta": {
  "io.modelcontextprotocol/protocolVersion": "2026-07-28",
  "io.modelcontextprotocol/clientCapabilities": {
    "extensions": {"io.modelcontextprotocol/tasks": {}},
    "elicitation": {"form": {}}
  }
}
```

The empty object means “supported”, because the extension defines no settings yet. The *elicitation* entry is a separate core capability that a task needs for the status *input_required*. The server MUST NOT return a task to a client that did not declare the extension on that request, and when the server cannot run the request without a task, it returns error *-32021* (Missing Required Client Capability) with HTTP 400 over Streamable HTTP.

```json
{"code": -32021, "message": "Missing required client capability",
 "data": {"requiredCapabilities": {"extensions": {"io.modelcontextprotocol/tasks": {}}}}}
```

### 2.2. The Server Decides When to Create a Task

**The client cannot ask for a task, because the server decides per request.** The same tool can return the normal result for a small job and a task for a large one, so a client that declared the extension MUST be ready for both result shapes and tells them apart by *resultType*, which is *complete* or *task*.

In the 2026-07-28 extension, only [tools/call](https://modelcontextprotocol.io/seps/2663-tasks-extension) supports tasks. The server MUST store the task before it sends the task to the client, so the first *tasks/get* always finds the task. When the tool needs an answer before the work starts, the server SHOULD ask first with an *InputRequiredResult* and create the task after the retry, and [Section 5](#5-how-does-a-task-ask-the-user-for-input) covers questions in the middle of a task.

### 2.3. What Does a Task Contain?

The *tools/call* result and every *tasks/get* result carry the common task fields, and the [status lifecycle](#3-mcp-task-status-lifecycle) has its own section. The last three rows appear only in *tasks/get* results and notifications.

| Field | Meaning |
| --- | --- |
| *taskId* | Random identifier of the task, used in all *tasks/* requests |
| *statusMessage* | Optional text for people, such as “Exported 4 of 12 months.” |
| *createdAt*, *lastUpdatedAt* | ISO 8601 timestamps |
| *ttlMs* | Lifetime in milliseconds from *createdAt*, or *null* for unlimited. The value MAY change during the task. |
| *pollIntervalMs* | Suggested time between two *tasks/get* requests. The value MAY change during the task. |
| *inputRequests* | Questions for the client, only with status *input_required* |
| *result* | The final tool result, only with status *completed* |
| *error* | The JSON-RPC error, only with status *failed* |

After the TTL ends, the server MAY mark the task as *failed* and delete it later, so the client reads the result before the TTL runs out.

## 3. MCP Task Status Lifecycle

A new task typically has the status *working*, and every task ends in one of three terminal statuses. A terminal status never changes again, so the client stops polling when it sees one.

| Status | Meaning | What the client does |
| --- | --- | --- |
| *working* | The server is processing the request | Waits *pollIntervalMs* and polls again |
| *input_required* | The server needs input before it can continue, and goes back to *working* after the answer | Answers *inputRequests* with *tasks/update*, then polls again |
| *completed* | The work finished, and *result* holds the tool result | Uses the result |
| *failed* | A JSON-RPC error stopped the work, and *error* holds it (the server may also fail a task after its TTL) | Reports the error, or starts a new call |
| *cancelled* | The server stopped the work after *tasks/cancel* | Stops polling |

![State diagram. A tools/call that returns resultType task starts in the status working. From working the task moves to input_required when the server needs input, and back to working when tasks/update answers. From working it ends in completed with a result that may have isError, in failed with a JSON-RPC error, or in cancelled after tasks/cancel, which is cooperative. A note says completed, failed and cancelled are terminal, the client polls with tasks/get, and a task may still end as completed or failed after tasks/cancel.](../images/7446632441-mcp-task-status-lifecycle.png)

A task works, may pause for input, and ends as completed, failed or cancelled, and a terminal status never changes.

### 3.1. Failed vs Completed With isError

The status *failed* is only for JSON-RPC errors, such as an internal error when a storage system is down. A tool that runs to the end but reports a problem in its result, with *isError* set to *true*, ends as *completed*, and the *isError* result sits in *result*. **The extension forbids *failed* for tool errors, so the client always checks *isError* in a completed result as well.**

The following example is the end of a failed task from our demo. The 2019 archive is offline, so the job stops with an internal error and the task carries that error.

```json
{"status": "failed",
 "statusMessage": "Export stopped at 2019-04, the archive did not respond.",
 "error": {"code": -32603, "message": "Archive storage for 2019 is unavailable"}}
```

## 4. How Does the Client Poll an MCP Task?

The client sends *tasks/get* with the *taskId* and waits *pollIntervalMs* between two requests. Clients [SHOULD honor *pollIntervalMs*](https://modelcontextprotocol.io/seps/2663-tasks-extension), and servers MAY rate-limit clients that poll faster. Clients SHOULD also store task ids durably, so polling can continue after a crash.

```json
// --> tasks/get {"taskId": "MnXVEpN00KcqmbDZE3T8fw"}
// <-- result
{"taskId": "MnXVEpN00KcqmbDZE3T8fw", "status": "working",
 "createdAt": "2026-10-10T05:38:38Z", "lastUpdatedAt": "2026-10-10T05:38:39Z",
 "ttlMs": 600000, "pollIntervalMs": 1000,
 "statusMessage": "Exported 2 of 12 months.", "resultType": "complete"}
```

The *tasks/get* result has *resultType* *complete*, because the request itself succeeded, while the *status* field describes the task. A *tasks/get* request with an unknown or expired *taskId* returns error *-32602* (Invalid params).

Over Streamable HTTP, the client also sends the *Mcp-Method* header with the method name and the *Mcp-Name* header with the *taskId*, so a load balancer can route every *tasks/* request to the server instance that holds the task.

### 4.1. Can the Server Push Updates Instead of Polling?

Yes, but polling stays the default. A client can open a [subscriptions/listen](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/subscriptions) request with the task ids in *taskIds*, and the server MAY send *notifications/tasks* with the full task each time the status changes. The acknowledgement lists the task ids the server agreed to report, so the client keeps polling the others. Progress goes into *statusMessage*, because the extension does not support *notifications/progress* for tasks.

## 5. How Does a Task Ask the User for Input?

A task can pause and ask the client a question, for example a confirmation through [elicitation](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation). The server sets the status to *input_required* and puts the questions into *inputRequests*, in the same format as the [multi round-trip requests](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/mrtr) of the core protocol. The client answers with *tasks/update*, and the server acknowledges with an empty result.

The following example is the question from our export task and the client’s answer. The task asks whether the file may contain customer email addresses, and the user says no.

```json
// <-- tasks/get result (shortened)
{"status": "input_required",
 "inputRequests": {
   "include_emails": {
     "method": "elicitation/create",
     "params": {
       "mode": "form",
       "message": "The 2025 export has reached July. Include customer email addresses in the file?",
       "requestedSchema": {"type": "object",
         "properties": {"include": {"type": "boolean", "title": "Include customer emails"}},
         "required": ["include"]}}}}}

// --> tasks/update
{"taskId": "MnXVEpN00KcqmbDZE3T8fw",
 "inputResponses": {"include_emails": {"action": "accept", "content": {"include": false}}}}
```

Each key in *inputRequests* MUST be unique for the whole life of the task, so the client recognizes a question it already answered when the question appears in two polls. The acknowledgement of *tasks/update* is eventually consistent, so the next *tasks/get* can still show *input_required* for a short time.

## 6. How Do We Cancel an MCP Task?

The client sends *tasks/cancel* with the *taskId*, and the server acknowledges with an empty result. Cancellation is cooperative, which means the server stops the work when it can, for example by checking a cancel flag between steps as our demo does after each month. The task can still end as *completed* or *failed* if the work finished first, and the core notification *notifications/cancelled* MUST NOT be used for tasks.

## 7. Security Rules for MCP Tasks

A *taskId* gives access to stored results, so the extension treats it as sensitive. Servers MUST generate task ids with enough randomness that nobody can guess them, for example with Python’s *secrets.token_urlsafe(16)*. Servers MUST also check authentication and authorization on every *tasks/get*, *tasks/update* and *tasks/cancel* request, so a user who learns another user’s *taskId* still cannot read the task.

In our demo each task stores the user from the bearer token. When another user asks for the task, the server answers with the same *-32602* error as for an unknown task, so the response does not reveal that the task exists. The extension also says that hosts MUST treat *inputRequests* with the same caution as a normal elicitation, because a task is not a more trusted channel.

## 8. MCP Tasks vs the HTTP 202 Accepted Pattern

REST APIs solve the same problem with [HTTP 202 Accepted](https://restfulapi.net/http-status-202-accepted/) and a status resource that the client polls with GET, as described in [REST API design for long-running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/). MCP tasks follow the same idea, but the protocol defines the fields and the methods, so compatible clients have a common way to interpret a job handle and its lifecycle. Authorization, storage and the work itself remain application responsibilities.

| Aspect | HTTP 202 pattern | MCP task |
| --- | --- | --- |
| Job handle | A status URL, often in the *Location* header | A *taskId* read with *tasks/get* |
| Ask the user in the middle of the job | Needs its own API design | Status *input_required* and *tasks/update* |
| Caching of the status | HTTP caching and status codes | None, every poll is a JSON-RPC request |
| Who can read the status | Any HTTP client | A client that declares the Tasks extension |

![Comparison table of MCP tasks in protocol 2026-07-28 and the REST pattern of HTTP 202 with a status URL. To start the job, tools/call returns resultType task and the server decides per request, while a POST returns HTTP 202 Accepted and the API design decides per endpoint. The job handle is a taskId in the JSON result that is random and bound to the caller, versus a Location header or a link in the body that points to a status monitor resource. Status checks use tasks/get on the same JSON-RPC endpoint, versus GET on the status resource where HTTP caching and status codes apply. The poll interval is pollIntervalMs in the task, versus a Retry-After header by API convention. Asking the user uses status input_required and tasks/update, while REST has no standard way. Cancel is a cooperative tasks/cancel, versus DELETE on the status resource by convention.](../images/1ca9f2a009-mcp-tasks-vs-http-202-accepted.png)

Both patterns poll a job handle, but MCP tasks also define how the job asks the user a question.

## 9. MCP Tasks Example in Python

The following example is an MCP server for an accounting app with one tool, *export_invoices*, and a client that runs every task case. The server speaks protocol 2026-07-28 over Streamable HTTP with FastAPI 0.143.0 and Uvicorn 0.54.0 on Python 3.13, and the client uses only the standard library. An export of one month returns the normal result, and an export of a whole year returns a task that asks about customer emails in July. The full code is in the [mcp-tasks-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-tasks-example).

| File | What it does |
| --- | --- |
| *server.py* | The *invoice-exports* server, with *export_invoices*, *tasks/get*, *tasks/update* and *tasks/cancel*, tasks bound to the user of the bearer token, and a background job per task |
| *client.py* | Sends every request with the 2026-07-28 *_meta* fields and routing headers, polls tasks and answers the input request |
| *run_demo.sh* | Starts the server on port 8000, runs the client and stops the server |
| *OUTPUTS.txt* | The full output of the demo |

### 9.1. Key Code of the Export Server

The server returns a task only when the client declared the extension on the request. The server stores the task before it answers and starts the export as a background job, which asks about customer emails only when the request declared *elicitation*.

```python
if TASKS_EXT not in capabilities.get("extensions", {}):
    return error(request_id, -32021, "Missing required client capability",
                 {"requiredCapabilities": {"extensions": {TASKS_EXT: {}}}})
created = now()
task = {"taskId": secrets.token_urlsafe(16), "owner": user, "status": "working",
        "statusMessage": "Export started.", "createdAt": created, "lastUpdatedAt": created,
        "ttlMs": TASK_TTL_MS, "pollIntervalMs": POLL_INTERVAL_MS, "answers": {}, "cancelRequested": False}
tasks[task["taskId"]] = task  # stored before the response, so tasks/get works at once
can_elicit = "elicitation" in capabilities
task["job"] = asyncio.get_running_loop().create_task(run_year_export(task, year, can_elicit))
return result(request_id, {**public_view(task), "resultType": "task"})
```

The function *run_year_export()* exports one month per step, checks the cancel flag before each step and waits for *tasks/update* in July. The function *find_task()* returns the same “Task not found” error for an unknown id and for a task of another user.

### 9.2. How to Run the Export Demo

The script *run_demo.sh* starts the server, runs the client and stops the server, and it needs Python 3.10 or later and curl. On Windows, run the commands in Git Bash or WSL.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/mcp-tasks-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
./run_demo.sh
```

The first cases show the two result shapes of the same tool. One month returns the export result in the *tools/call* response, and a whole year without the extension in *_meta* returns HTTP 400 with error *-32021*.

```text
======== 2. A small export finishes inside the tools/call request
--> tools/call {"name": "export_invoices", "arguments": {"year": 2026, "month": 9}}
<-- HTTP 200 result {"content": [{"type": "text", "text": "Exported 1184 invoices to invoices-2026-09.csv."}],
                     "structuredContent": {...}, "isError": false, "resultType": "complete"}

======== 3. A year export needs the tasks extension
--> tools/call {"name": "export_invoices", "arguments": {"year": 2025}}
<-- HTTP 400 error {"code": -32021, "message": "Missing required client capability", ...}
```

With the extension declared, the client gets a task, reads the task once with *tasks/get* and then polls it. The client prints one line each time the status or the status message changes, answers the email question once and stops at the status *completed*.

```text
    tasks/get -> working: Exported 2 of 12 months.
    tasks/get -> working: Exported 5 of 12 months.
    tasks/get -> input_required: Waiting for the user to decide about customer emails.
    input request 'include_emails': The 2025 export has reached July. Include customer email addresses in the file?
--> tasks/update {"taskId": "MnXVEpN00KcqmbDZE3T8fw", "inputResponses": {"include_emails": {"action": "accept", "content": {"include": false}}}}
<-- HTTP 200 result {"resultType": "complete"}

    tasks/get -> working: Exported 8 of 12 months.
    tasks/get -> working: Exported 10 of 12 months.
    tasks/get -> completed: Exported 12 of 12 months.
```

The final *tasks/get* result holds the tool result in *result*, in the same shape that the *tools/call* request returns without a task.

```json
{"taskId": "MnXVEpN00KcqmbDZE3T8fw", "status": "completed",
 "statusMessage": "Exported 12 of 12 months.",
 "result": {
   "content": [{"type": "text", "text": "Exported 14208 invoices to invoices-2025.csv."}],
   "structuredContent": {"file": "invoices-2025.csv", "rows": 14208, "customerEmails": false},
   "isError": false},
 "resultType": "complete"}
```

```text
======== 5. Another user cannot read the task
--> tasks/get {"taskId": "MnXVEpN00KcqmbDZE3T8fw"}
<-- HTTP 200 error {"code": -32602, "message": "Failed to retrieve task: Task not found"}

======== 6. Cancel a running task
--> tasks/cancel {"taskId": "0WxAXlWcC_FqQlB3YVFnkA"}
<-- HTTP 200 result {"resultType": "complete"}

    tasks/get -> working: Exported 2 of 12 months.
    tasks/get -> cancelled: Cancelled after 3 of 12 months.
```

The task ids and timestamps change on every run, and *OUTPUTS.txt* in the example folder holds the full output.

The demo keeps task records in memory. A client can reconnect while that server process is alive, but restarting the process loses those records. For crash recovery, persist the task and its ownership before acknowledging creation, and execute the work in a durable job system.

Persisting a handle does not prevent duplicate jobs when the creation response is lost. Deduplicate job creation using an application-level operation identifier, and check an existing job before starting another export. Cancellation is also a request, not proof that the job stopped; read the final status before reporting cancellation as complete.

### 9.3. How to Use Tasks With a Real Host

A host uses tasks only when it supports protocol 2026-07-28 and the Tasks extension. As of October 2026, the official [extension support matrix](https://modelcontextprotocol.io/extensions/client-matrix) has no column for Tasks, and the official [Python SDK v2](https://py.sdk.modelcontextprotocol.io/whats-new/) does not implement the extension yet, although it serves 2026-07-28 and older hosts at once. For hosts without Tasks, we return a job id from a normal tool and add a second tool such as *get_job_status*. Our demo server returns the normal result for short jobs and error *-32021* for long ones to a host without Tasks. To wrap an existing job system, we return its job id as the *taskId* only if the id is random and checked against the caller on every request.

## 10. Conclusion

MCP tasks turn a long tool call into a short *tools/call* that returns a task, followed by short *tasks/get* polls until the status is *completed*, *failed* or *cancelled*. The server decides per request whether to create a task, and a task can ask the user for input with *input_required* and *tasks/update*. For the REST version of the same pattern, see [HTTP 202 Accepted](https://restfulapi.net/http-status-202-accepted/), and for building the server itself, see [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/).

## 11. References

- [MCP Tasks extension overview](https://modelcontextprotocol.io/extensions/tasks/overview)

- [SEP-2663, Tasks Extension](https://modelcontextprotocol.io/seps/2663-tasks-extension)

- [MCP specification 2026-07-28, Changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog)

- [MCP specification 2026-07-28, Multi Round-Trip Requests](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/mrtr)

- [MCP specification 2026-07-28, Elicitation](https://modelcontextprotocol.io/specification/2026-07-28/client/elicitation)

- [MCP Extensions overview](https://modelcontextprotocol.io/extensions/overview)

- [MCP extension support matrix](https://modelcontextprotocol.io/extensions/client-matrix)

- [RFC 9110, Section 15.3.3, 202 Accepted](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.3)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-tasks-example)
