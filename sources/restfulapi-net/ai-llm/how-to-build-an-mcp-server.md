<!-- 来源: https://restfulapi.net/how-to-build-an-mcp-server/ | 分类: AI / LLM | 原站标题: How to Build an MCP Server, Step by Step | 发布: 2026-10-07 | 更新: 2026-10-22 -->

# How to Build an MCP Server, Step by Step

**An MCP server is a program that gives AI apps tools to call and data to read through the [Model Context Protocol](https://modelcontextprotocol.io/specification/2026-07-28) (MCP).** A compatible MCP host can discover those features through the protocol, subject to its support for tools, resources, prompts and the chosen transport. **To build an MCP server, we write ordinary functions and register them with an MCP SDK.** We also pick how the host reaches the server: as a child process over stdio or as a web endpoint over Streamable HTTP. The SDK reads our type hints and docstrings and generates the JSON Schema and protocol messages that the host needs.

Our running example is a **task tracker server written in Python with the official *mcp* SDK 2.3.0 and a SQLite database**. We add tools with structured output and clear errors, static and templated resources, a prompt and progress updates, and we run the same server over both transports. We test it with the MCP Inspector and a small Python client and connect it to a host with a config file. Section 12 shows four common mistakes and what each one looks like at runtime.

If you already have a REST API and want an MCP server in front of it, [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/) covers that case with an orders API. Here we start from a database, and we also use the resource and prompt features that the orders example leaves out.

## 1. What an MCP Server Does

MCP has three roles. The host is the AI application the user works in, such as a chat app or an IDE, and it runs one MCP client for each MCP server it uses. The server offers features that its client can list and call, and the host passes the results to the model or to the user, as the [MCP architecture](https://modelcontextprotocol.io/specification/2026-07-28/architecture) describes.

A server can offer three kinds of features, and each kind has a different intended controller: the model, the application or the user. Hosts choose how to expose them in their interface. The owner matters when we design the server, because a tool must make sense to a model, whereas a prompt must make sense to a person picking it from a menu.

| Feature | Who decides when it is used | Example in our server |
| --- | --- | --- |
| Tools | The model, during a conversation | *search_tasks*, *complete_task* |
| Resources | The host app, for example when the user attaches context | *tasks://projects/APP/summary* |
| Prompts | The user, for example from a slash-command menu | *weekly_update* |

Every message is a [JSON-RPC 2.0](https://www.jsonrpc.org/specification) request, response or notification. Since protocol version 2026-07-28, each request is self-contained: it carries its protocol version and client capabilities in *_meta*, and the old *initialize* handshake and sessions are gone (see the [2026-07-28 changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog)). For us, a tool call must not depend on an earlier call on the same connection. If a tool needs state, it takes an ID such as *task_id* as an argument.

In the diagram, one host talks to two servers through two clients. Our task tracker runs as a child process over stdio, and a second server could run anywhere over HTTP.

![Diagram of an MCP host with an LLM and two MCP clients; client 1 connects over stdio to the task-tracker MCP server that offers tools, resources and a prompt, client 2 connects over Streamable HTTP to another MCP server](../images/69c58b27f7-mcp-host-client-server-task-tracker.png)

The host runs one MCP client per server; tools are chosen by the model, resources by the app and prompts by the user.

## 2. Set Up the Python Project

We use the official [MCP Python SDK](https://py.sdk.modelcontextprotocol.io/) 2.3.0, which needs Python 3.10 or later. The SDK uses protocol version 2026-07-28 and still answers older clients that use the *initialize* handshake, so one server works with current and older hosts. The complete project, including the *db.py* script that creates the database, is in the [example repository on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/how-to-build-an-mcp-server-example).

The following example is a task tracker for two software projects, APP and WEB, with six tasks stored in SQLite. The server needs no network access and no API keys. Clone the repository (or download the folder), change into *how-to-build-an-mcp-server-example*, and create the environment and the database:

```text
python3 -m venv .venv
source .venv/bin/activate
pip install mcp==2.3.0
python db.py
```

The script *db.py* prints one line when the database is ready:

```text
Created tasks.db with 2 projects and 6 tasks
```

Many older tutorials import *FastMCP* from *mcp.server.fastmcp*. In *mcp* 2.x that class is called *MCPServer*, and the old import fails with a hint. The hint names *mcp.server.mcpserver*, and the shorter *from mcp.server import MCPServer* that we use imports the same class:

```text
$ python -c "from mcp.server.fastmcp import FastMCP"
ModuleNotFoundError: No module named 'mcp.server.fastmcp'. This is mcp 2.x, where FastMCP was renamed to MCPServer (from mcp.server.mcpserver import MCPServer) and other APIs changed; see the migration guide at https://py.sdk.modelcontextprotocol.io/v2/migration/#fastmcp-renamed-to-mcpserver or pin 'mcp<2' to keep running v1 code.
```

The separate *fastmcp* package on PyPI is a different project with its own API. Its examples do not work with the official SDK, and the reverse is also true.

## 3. Write the First Tool

A tool is a function the model can ask the host to invoke through its MCP client. We start with the server object and one read-only tool, and we look at what the SDK generates from our code.

### 3.1. Create the Server Object

The class *MCPServer* holds the server name, an optional version, the instructions that hosts can pass to the model, and every feature we register. The top of *server.py* also sends all log output to stderr, because on stdio the stdout stream carries the protocol messages.

```text
import json
import logging
import sys
from datetime import date
from typing import Annotated, Literal

import anyio
from pydantic import BaseModel, Field

from mcp.server import MCPServer
from mcp.server.mcpserver import Context
from mcp.server.mcpserver.exceptions import ResourceNotFoundError, ToolError
from mcp.types import ToolAnnotations

import db

# stdout belongs to the protocol on stdio, so every log line goes to stderr.
logging.basicConfig(
    stream=sys.stderr,
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s: %(message)s",
)
log = logging.getLogger("task-tracker")

mcp = MCPServer(
    "task-tracker",
    version="1.0.0",
    instructions="Task tracker for small software projects. "
    "Project keys are short uppercase codes such as APP or WEB.",
)
```

### 3.2. Let Type Hints Build the Input Schema

The decorator *@mcp.tool()* registers a function as a tool. The SDK uses the function name as the tool name and the docstring as the description. It builds the input schema from the parameters, so the type hints are the contract that the model reads.

```text
Status = Literal["todo", "in_progress", "done"]


class Task(BaseModel):
    id: int
    project: str
    title: str
    status: Status
    assignee: str | None
    due_date: date | None


@mcp.tool(annotations=ToolAnnotations(readOnlyHint=True))
def search_tasks(
    project: Annotated[str, Field(description="Project key, for example APP")],
    status: Status | None = None,
    assignee: Annotated[str | None, Field(description="Username, for example maria")] = None,
    limit: Annotated[int, Field(ge=1, le=50)] = 20,
) -> list[Task]:
    """Find tasks in one project. Filter by status and assignee.
    Results are ordered by due date, tasks without a due date last."""
    sql = "SELECT * FROM tasks WHERE project = ?"
    params: list = [project]
    if status:
        sql += " AND status = ?"
        params.append(status)
    if assignee:
        sql += " AND assignee = ?"
        params.append(assignee)
    sql += " ORDER BY due_date IS NULL, due_date, id LIMIT ?"
    params.append(limit)
    with db.connect() as conn:
        require_project(conn, project)
        rows = conn.execute(sql, params).fetchall()
    log.info("search_tasks project=%s status=%s -> %d rows", project, status, len(rows))
    return [Task(**dict(row)) for row in rows]
```

The helper *require_project()* rejects unknown project keys, and section 5 shows it. We can see what the SDK generated in the *tools/list* response. The *Literal* type became an enum, and the *Field* limits became *minimum* and *maximum* in the [JSON Schema](https://restfulapi.net/json-schema/) (trimmed):

```text
"inputSchema": {
  "type": "object",
  "properties": {
    "project": {"description": "Project key, for example APP", "title": "Project", "type": "string"},
    "status": {
      "anyOf": [{"enum": ["todo", "in_progress", "done"], "type": "string"}, {"type": "null"}],
      "default": null,
      "title": "Status"
    },
    "limit": {"default": 20, "maximum": 50, "minimum": 1, "title": "Limit", "type": "integer"}
  },
  "required": ["project"]
}
```

The model reads this schema before it calls the tool, so the enum tells it the three valid status values, and the SDK rejects any other value before our code runs. The *readOnlyHint* annotation tells the host that the tool changes nothing, and a host can use annotations when it decides whether to ask the user first. Hosts treat annotations as untrusted hints, so the server still checks every input itself.

The second tool, *create_task*, follows the same pattern. Its *date* type becomes a string with *format: date* in the schema, and *min_length* stops an empty title:

```text
@mcp.tool()
def create_task(
    project: Annotated[str, Field(description="Project key, for example APP")],
    title: Annotated[str, Field(min_length=3, max_length=200)],
    assignee: str | None = None,
    due_date: date | None = None,
) -> Task:
    """Create a task with status todo and return it."""
```

### 3.3. Return Structured Output

When a tool function has a return type, the SDK also generates an *outputSchema*. The [tools specification](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#structured-content) says that a tool returning structured content SHOULD also return the same JSON as text, for clients that read only *content*. The SDK sends both: *structuredContent* for programs and a text block for models and older clients.

Two details of the structured result matter when we read it in a client. The SDK wraps a list return in an object with a single *result* field. Protocol versions before 2026-07-28 required *structuredContent* to be a JSON object, and the wrapper keeps the result valid for those older clients. Each list item also becomes its own text block in *content*, so the one-task result in section 4.2 has one text block.

## 4. Test the Tool with the MCP Inspector

The [MCP Inspector](https://modelcontextprotocol.io/docs/tools/inspector) is the official test client for MCP servers. Version 2.9.0 needs Node.js 22.19 or later and has a web UI and a CLI mode. We use both before we connect any host, because hosts show little detail when a server fails.

### 4.1. Click Through the Inspector UI

The Inspector starts our server as a child process and prints a local URL with an access token:

```text
npx -y @modelcontextprotocol/inspector@2.9.0 python server.py
```

In the Tools tab, the Inspector builds a form from each input schema. The *Project* field is marked required, *Status* is a drop-down with the three enum values, and the READ-ONLY badge comes from *readOnlyHint*.

![MCP Inspector 2.9.0 web UI connected to the task-tracker server, showing the search_tasks tool form with Project set to APP, Status set to todo and Limit set to 5](../images/6547f5bd94-mcp-inspector-task-tracker-tool-form.png)

The Inspector builds the form from the tool’s input schema: a required Project field, an enum drop-down for Status and a READ-ONLY badge from readOnlyHint.

### 4.2. Script Checks with the Inspector CLI

The CLI mode sends one request, prints the JSON result and exits, so we can run it in a terminal or in CI. By default, ad-hoc CLI runs use the older handshake. The flag *–protocol-era modern* makes the CLI use protocol version 2026-07-28.

```text
npx -y @modelcontextprotocol/inspector@2.9.0 --cli python server.py --protocol-era modern \
  --method tools/call --tool-name search_tasks --tool-arg project=WEB status=todo
```

```text
2026-10-04 18:39:40,585 INFO task-tracker: search_tasks project=WEB status=todo -> 1 rows
{
  "_meta": {
    "io.modelcontextprotocol/serverInfo": {
      "name": "task-tracker",
      "version": "1.0.0"
    }
  },
  "content": [
    {
      "type": "text",
      "text": "{\n  \"id\": 6,\n  \"project\": \"WEB\",\n  \"title\": \"Migrate blog to static site\",\n  \"status\": \"todo\",\n  \"assignee\": \"dev\",\n  \"due_date\": null\n}"
    }
  ],
  "structuredContent": {
    "result": [
      {
        "id": 6,
        "project": "WEB",
        "title": "Migrate blog to static site",
        "status": "todo",
        "assignee": "dev",
        "due_date": null
      }
    ]
  },
  "isError": false
}
```

Notice the first line. The server wrote its log line to stderr, and the Inspector showed it above the result without mixing it into the protocol stream.

## 5. Return Errors the Model Can Act On

MCP has two error paths, and they reach different readers. A tool execution error is a normal result with *isError: true*, and the [spec](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#error-handling) says clients SHOULD pass it to the model so it can correct itself and retry. A protocol error is a JSON-RPC *error* object for a broken request, and the client decides whether the model ever sees it.

In the Python SDK, we raise *ToolError* for every failure we expect. The helper that *search_tasks* calls lists the valid keys in its message, so the model can retry with a correct one:

```text
def require_project(conn, project: str) -> None:
    """Raise a ToolError the model can act on when the project key is unknown."""
    row = conn.execute("SELECT 1 FROM projects WHERE key = ?", (project,)).fetchone()
    if row is None:
        keys = [r["key"] for r in conn.execute("SELECT key FROM projects ORDER BY key")]
        raise ToolError(f"Unknown project '{project}'. Known project keys: {', '.join(keys)}.")
```

Inside *complete_task*, a missing task and a finished task each raise a *ToolError*:

```text
@mcp.tool(annotations=ToolAnnotations(idempotentHint=True))
def complete_task(task_id: int) -> Task:
    """Mark a task as done. Fails if the task does not exist or is already done."""
    with db.connect() as conn:
        row = conn.execute("SELECT * FROM tasks WHERE id = ?", (task_id,)).fetchone()
        if row is None:
            raise ToolError(f"Task {task_id} does not exist. Use search_tasks to find task IDs.")
        if row["status"] == "done":
            raise ToolError(f"Task {task_id} is already done. No change was made.")
        conn.execute("UPDATE tasks SET status = 'done' WHERE id = ?", (task_id,))
        row = conn.execute("SELECT * FROM tasks WHERE id = ?", (task_id,)).fetchone()
    log.info("complete_task id=%d", task_id)
    return Task(**dict(row))
```

The *idempotentHint* annotation indicates that a repeat call with the same *task_id* has no further effect on the data. It does not promise the same response, so the second call changes nothing and reports that the task is already done. Task 4 is already done in the sample data, so the call fails with our message and *isError: true*. The Inspector CLI also exits with code 5, which makes the failure visible to a CI script:

```text
$ npx -y @modelcontextprotocol/inspector@2.9.0 --cli python server.py --protocol-era modern \
  --method tools/call --tool-name complete_task --tool-arg task_id=4
{
  "_meta": { ... },
  "content": [
    {
      "type": "text",
      "text": "Error executing tool complete_task: Task 4 is already done. No change was made."
    }
  ],
  "isError": true
}
{"error":{"code":"tool_is_error","message":"Tool 'complete_task' returned isError:true."}}
```

Other failures take other paths in *MCPServer* 2.3.0:

| What happens | What the client gets |
| --- | --- |
| We raise *ToolError(“…”)* | *isError: true* with our message after “Error executing tool complete_task:” |
| Arguments fail the schema, for example *limit=100* | *isError: true* with the Pydantic message “Input should be less than or equal to 50” |
| Any other exception, for example a SQLite error | *isError: true* with only “Error executing tool <name>”; the traceback goes to the server log |
| The tool name does not exist | *isError: true* with “Unknown tool: delete_everything” (the spec lists this case as a protocol error) |
| A resource URI does not exist | A JSON-RPC error with code -32602 |

Write *ToolError* messages for the model, not for a log file. Say what was wrong and what to do next, as “Use search_tasks to find task IDs” does, and keep stack traces and SQL out of the message. The same rule applies to good [REST API error responses](https://restfulapi.net/rest-api-error-handling/).

## 6. Expose Read-Only Data as Resources

A resource is read-only data that the host can load into the conversation, identified by a URI. The host decides when to read it, for example when the user attaches it, so resources suit context such as a project summary rather than actions.

The decorator *@mcp.resource()* decides the kind from the URI. A fixed URI registers a static resource. A URI with a variable such as *{key}* registers a resource template in [RFC 6570](https://www.rfc-editor.org/rfc/rfc6570.html) syntax, and the SDK checks at startup that the template variables match the function parameters.

```text
@mcp.resource("tasks://projects", mime_type="application/json")
def list_projects() -> str:
    """All projects with their key, name and owner."""
    with db.connect() as conn:
        rows = conn.execute("SELECT key, name, owner FROM projects ORDER BY key").fetchall()
    return json.dumps([dict(row) for row in rows])


@mcp.resource("tasks://projects/{key}/summary", mime_type="text/markdown")
def project_summary(key: str) -> str:
    """A short Markdown summary of one project's open tasks."""
    with db.connect() as conn:
        project = conn.execute("SELECT * FROM projects WHERE key = ?", (key,)).fetchone()
        if project is None:
            raise ResourceNotFoundError(f"No project with key '{key}'")
        rows = conn.execute(
            "SELECT * FROM tasks WHERE project = ? AND status != 'done' ORDER BY due_date IS NULL, due_date",
            (key,),
        ).fetchall()
    lines = [f"# {project['name']} ({key})", f"Owner: {project['owner']}", ""]
    for row in rows:
        due = row["due_date"] or "no due date"
        lines.append(f"- #{row['id']} {row['title']} [{row['status']}] {row['assignee'] or 'unassigned'}, due {due}")
    return "\n".join(lines)
```

Static resources appear in *resources/list*, whereas templates appear in *resources/templates/list*, so a client that only calls the first method never sees our summary template. Reading one URI from the template returns the Markdown text:

```text
$ npx -y @modelcontextprotocol/inspector@2.9.0 --cli python server.py --protocol-era modern \
  --method resources/read --uri tasks://projects/APP/summary
{
  "_meta": {
    "io.modelcontextprotocol/serverInfo": {
      "name": "task-tracker",
      "version": "1.0.0"
    }
  },
  "contents": [
    {
      "uri": "tasks://projects/APP/summary",
      "mimeType": "text/markdown",
      "text": "# Mobile app 2.0 (APP)\nOwner: maria\n\n- #2 Fix crash on Android 15 startup [todo] omar, due 2026-10-09\n- #1 Add login with passkeys [in_progress] maria, due 2026-10-15\n- #3 Write release notes [todo] unassigned, due 2026-10-20"
    }
  ],
  "cacheScope": "private",
  "ttlMs": 0
}
```

The fields *ttlMs* and *cacheScope* are new in 2026-07-28 and tell the client how long it may cache the result. For an unknown key, *ResourceNotFoundError* becomes the JSON-RPC error -32602 that the [resources specification](https://modelcontextprotocol.io/specification/2026-07-28/server/resources#error-handling) requires, instead of an empty *contents* array. We use the custom scheme *tasks://* because the spec reserves *https://* for data that the client can fetch from the web by itself.

## 7. Add a Prompt Template

A prompt is a message template that the user picks, for example from a slash-command menu in the host. The server defines the text, and the user fills in the arguments.

```text
@mcp.prompt(title="Weekly status update")
def weekly_update(project: str) -> str:
    """Draft a weekly status update for one project."""
    return (
        f"Write a short weekly status update for project {project}. "
        f"Call project_report for {project} first, then search_tasks with status in_progress. "
        "List finished work, work in progress and overdue tasks with their owners. "
        "Keep it under 150 words."
    )
```

The SDK turns the returned string into one user message. Our prompt names the tools the model should call, including *project_report* from section 8, so the user can start a reusable workflow from one menu entry. The prompt guides the model; it does not guarantee a particular sequence of tool calls. This run uses the HTTP transport from section 9, so we start *python server.py –http* in a second terminal first:

```text
$ npx -y @modelcontextprotocol/inspector@2.9.0 --cli http://127.0.0.1:8040/mcp --protocol-era modern \
  --method prompts/get --prompt-name weekly_update --prompt-args project=WEB
{
  ...
  "description": "Draft a weekly status update for one project.",
  "messages": [
    {
      "role": "user",
      "content": {
        "type": "text",
        "text": "Write a short weekly status update for project WEB. Call project_report for WEB first, then search_tasks with status in_progress. List finished work, work in progress and overdue tasks with their owners. Keep it under 150 words."
      }
    }
  ]
}
```

## 8. Report Progress and Write Logs

A tool that runs for more than a second or two gives the user no feedback until it returns. MCP lets the server send [progress notifications](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/progress) while the tool runs, but only when the client asked for them with a *progressToken* in the request.

The *project_report* tool returns a *ProjectReport* model and reads the database through two small helpers:

```text
class ProjectReport(BaseModel):
    project: str
    total: int
    by_status: dict[str, int]
    overdue: list[Task]


def _count_by_status(project: str) -> dict[str, int]:
    with db.connect() as conn:
        require_project(conn, project)
        rows = conn.execute(
            "SELECT status, COUNT(*) AS n FROM tasks WHERE project = ? GROUP BY status ORDER BY status",
            (project,),
        ).fetchall()
    return {row["status"]: row["n"] for row in rows}


def _overdue(project: str, today: str) -> list[Task]:
    with db.connect() as conn:
        rows = conn.execute(
            "SELECT * FROM tasks WHERE project = ? AND status != 'done' AND due_date < ? ORDER BY due_date",
            (project, today),
        ).fetchall()
    return [Task(**dict(row)) for row in rows]
```

The tool itself takes a *Context* parameter. The SDK injects it by type and leaves it out of the input schema, and *ctx.report_progress()* does nothing when the client did not ask for progress.

```text
@mcp.tool(annotations=ToolAnnotations(readOnlyHint=True))
async def project_report(
    project: str,
    ctx: Context,
    today: Annotated[date | None, Field(description="Report date, defaults to today")] = None,
) -> ProjectReport:
    """Summarize one project: task counts per status and the overdue open tasks."""
    report_date = (today or date.today()).isoformat()
    await ctx.report_progress(0, 2, "Counting tasks")
    # sqlite3 blocks, so run it in a worker thread and keep the event loop free.
    by_status = await anyio.to_thread.run_sync(_count_by_status, project)
    await ctx.report_progress(1, 2, "Finding overdue tasks")
    overdue = await anyio.to_thread.run_sync(_overdue, project, report_date)
    await ctx.report_progress(2, 2, "Done")
    return ProjectReport(
        project=project, total=sum(by_status.values()), by_status=by_status, overdue=overdue
    )
```

The test client in section 10 passes a progress callback, and it prints each notification before the result arrives:

```text
  progress 0/2: Counting tasks
  progress 1/2: Finding overdue tasks
  progress 2/2: Done
project_report -> {'project': 'APP', 'total': 4, 'by_status': {'done': 1, 'in_progress': 1, 'todo': 2}, 'overdue': [{'id': 2, 'project': 'APP', 'title': 'Fix crash on Android 15 startup', 'status': 'todo', 'assignee': 'omar', 'due_date': '2026-10-09'}]}
```

MCP also has a logging feature, which the SDK exposes as *ctx.info()* and similar methods. Protocol 2026-07-28 [deprecated MCP logging](https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/logging), and a server may send log notifications only for requests that ask for them. The spec recommends stderr for stdio servers or OpenTelemetry, so we keep the Python *logging* module pointed at stderr, which works on both transports.

## 9. Choose a Transport: stdio or Streamable HTTP

The transport decides how the host reaches the server, and the server code stays the same. Our *server.py* picks one at startup:

```text
if __name__ == "__main__":
    if "--http" in sys.argv:
        mcp.run("streamable-http", host="127.0.0.1", port=8040)
    else:
        mcp.run()
```

With [stdio](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio), the host starts *python server.py* as a child process and writes one JSON message per line to its stdin. With [Streamable HTTP](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http), the server runs as its own process, and every client message is a POST to one endpoint, */mcp*. The server answers with either plain JSON or a short [server-sent events](https://restfulapi.net/streaming-llm-responses-server-sent-events/) stream that carries progress notifications before the final result.

![Side-by-side diagram: with stdio the host starts python server.py as a child process and exchanges JSON lines over stdin and stdout while logs go to stderr; with Streamable HTTP several clients POST to /mcp and get JSON or an SSE stream back](../images/5551fe499b-mcp-stdio-vs-streamable-http-transport.png)

stdio keeps one local client and a clean stdout; Streamable HTTP serves many clients and needs Origin checks and authentication.

Two questions decide the transport: who runs the server, and how many clients share it.

| Question | stdio | Streamable HTTP |
| --- | --- | --- |
| Who starts the server | The host, as a child process | We do, as a service |
| Clients per server process | One | Many |
| Network exposure | None | An HTTP endpoint, so it needs auth |
| Credentials | Environment variables in the host config | Tokens on each request, see [MCP Server Authorization](https://restfulapi.net/mcp-server-authorization/) |
| Good fit | Local files, local databases, CLIs | Team or remote servers, many users |

Pick stdio when the server works with files or tools on the user’s machine. Pick Streamable HTTP when one server serves many users, and plan authentication and rate limits before the first deploy.

A local HTTP server has one more risk. A web page in the user’s browser can reach *127.0.0.1* through DNS rebinding. For that reason the spec requires servers to check the *Origin* header and reply HTTP 403 when it is invalid. The SDK does this by default when it binds to *127.0.0.1*. The *MCP-Protocol-Version* and *Mcp-Method* headers in the request copy the protocol version and method from the JSON body, so proxies can route without parsing it:

```text
$ curl -s -i http://127.0.0.1:8040/mcp -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' -H 'Origin: https://evil.example' \
  -H 'MCP-Protocol-Version: 2026-07-28' -H 'Mcp-Method: tools/list' \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}'
HTTP/1.1 403 Forbidden
date: Sun, 04 Oct 2026 18:40:09 GMT
server: uvicorn
content-length: 21

Invalid Origin header
```

## 10. Test Both Transports with a Python Client

A small client script checks a whole flow, and we can keep it as a smoke test next to the server. The class *Client* from the SDK starts the server as a subprocess when we pass *StdioServerParameters*, and it uses Streamable HTTP when we pass a URL.

```text
import asyncio
import sys

from mcp import Client, StdioServerParameters


def server_target(mode: str):
    if mode == "http":
        return "http://127.0.0.1:8040/mcp"
    return StdioServerParameters(command=sys.executable, args=["server.py"])


async def show_progress(progress: float, total: float | None, message: str | None) -> None:
    print(f"  progress {progress:.0f}/{total:.0f}: {message}")


async def main(mode: str) -> None:
    async with Client(server_target(mode)) as client:
        print("protocol:", client.protocol_version)
        print("server:", client.server_info.name, client.server_info.version)

        tools = await client.list_tools()
        print("tools:", [tool.name for tool in tools.tools])

        result = await client.call_tool("search_tasks", {"project": "APP", "status": "todo"})
        print("search_tasks ->", result.structured_content)

        result = await client.call_tool("complete_task", {"task_id": 4})
        print("complete_task(4) -> is_error:", result.is_error, "|", result.content[0].text)

        result = await client.call_tool(
            "project_report",
            {"project": "APP", "today": "2026-10-10"},
            progress_callback=show_progress,
        )
        print("project_report ->", result.structured_content)

        resource = await client.read_resource("tasks://projects/WEB/summary")
        print("resource ->")
        print(resource.contents[0].text)

        prompt = await client.get_prompt("weekly_update", {"project": "WEB"})
        print("prompt ->", prompt.messages[0].content.text)


if __name__ == "__main__":
    asyncio.run(main(sys.argv[1] if len(sys.argv) > 1 else "stdio"))
```

Over stdio, the server’s stderr reaches the client’s terminal, so the two log lines appear between the results:

```text
$ python client.py stdio
protocol: 2026-07-28
server: task-tracker 1.0.0
tools: ['search_tasks', 'create_task', 'complete_task', 'project_report']
2026-10-04 18:39:34,937 INFO task-tracker: search_tasks project=APP status=todo -> 2 rows
search_tasks -> {'result': [{'id': 2, 'project': 'APP', 'title': 'Fix crash on Android 15 startup', 'status': 'todo', 'assignee': 'omar', 'due_date': '2026-10-09'}, {'id': 3, 'project': 'APP', 'title': 'Write release notes', 'status': 'todo', 'assignee': None, 'due_date': '2026-10-20'}]}
2026-10-04 18:39:34,997 INFO mcp.server.mcpserver.server: Tool 'complete_task' failed: 'Error executing tool complete_task: Task 4 is already done. No change was made.'
complete_task(4) -> is_error: True | Error executing tool complete_task: Task 4 is already done. No change was made.
  progress 0/2: Counting tasks
  ...
```

For HTTP, we start *python server.py –http* in one terminal and run *python client.py http* in another. The output has the same results and progress lines, and the log lines appear in the server’s terminal next to uvicorn’s request lines instead. The failed *complete_task* call shows up there as HTTP 200, because on Streamable HTTP a tool error is a successful HTTP exchange whose JSON-RPC result has *isError: true*.

## 11. Connect the Server to an MCP Host

A common host config format is a JSON file with an *mcpServers* object, where each key is a server name. The example keeps it in *mcp.json*. For a stdio server we give the command and its arguments, and for an HTTP server we give the URL:

```text
{
  "mcpServers": {
    "task-tracker": {
      "command": "/path/to/how-to-build-an-mcp-server-example/.venv/bin/python",
      "args": ["/path/to/how-to-build-an-mcp-server-example/server.py"]
    },
    "task-tracker-http": {
      "type": "http",
      "url": "http://127.0.0.1:8040/mcp"
    }
  }
}
```

Use absolute paths, and point *command* at the Python inside the virtual environment. The host starts the process without our shell, so a bare *python* may resolve to a different interpreter on the host’s PATH. If that interpreter lacks the *mcp* package, the server exits before sending a protocol message.

Some desktop apps and IDEs use this shape. VS Code uses a *servers* object instead of *mcpServers*, so its configuration cannot be copied unchanged from this example. The file name and location differ per host, and some hosts use a different top-level key, so check the host’s MCP docs. After editing the file, restart the host or reload its MCP servers, because hosts read the file at startup. The Inspector reads the same format, which gives us a quick check of the file, with the real paths filled in, before any host sees it:

```text
$ npx -y @modelcontextprotocol/inspector@2.9.0 --cli --config mcp.json --server task-tracker --method prompts/list
{
  "prompts": [
    {
      "name": "weekly_update",
      "title": "Weekly status update",
      "description": "Draft a weekly status update for one project.",
      "arguments": [
        {
          "name": "project",
          "required": true
        }
      ]
    }
  ]
}
```

## 12. Common Mistakes When Building an MCP Server

The first mistake fails with a parse error, and the second makes the server slow under parallel calls. The other two produce no error at all and only show up as a model that picks the wrong tool or the wrong arguments.

### 12.1. Printing to stdout in a stdio Server

The stdio transport says the server [must not write anything to stdout](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio) that is not an MCP message. A single *print()* at startup breaks that rule:

```text
mcp = MCPServer("print-demo")

print("Starting print-demo server")  # wrong: stdout carries JSON-RPC messages
```

The client reads the text as a protocol message and fails to parse it:

```text
$ python print_client.py
Failed to parse JSONRPC message from server
...
pydantic_core._pydantic_core.ValidationError: 1 validation error for union[JSONRPCRequest,JSONRPCNotification,JSONRPCResponse,JSONRPCError]
  Invalid JSON: expected value at line 1 column 1 [type=json_invalid, input_value='Starting print-demo server', input_type=str]
```

The SDK client logs the error and continues, but a stricter host can drop the connection. SDK 2.3.0 redirects stdout to stderr while the stdio transport runs, so a *print()* inside a tool lands in the log. Code that runs before *mcp.run()* gets no such protection, and other SDKs may not redirect at all, so use *logging* to stderr everywhere.

### 12.2. Blocking Calls Inside async Tools

The SDK runs a plain *def* tool in a worker thread, but it runs an *async def* tool on the event loop. A blocking call such as *time.sleep* or a *sqlite3* query inside an *async def* tool stops every other request until it finishes. The demo server has the same one-second tool written three ways:

```text
@mcp.tool()
async def blocking_in_async() -> str:
    """Wrong: time.sleep blocks the event loop."""
    time.sleep (1)
    return "done"


@mcp.tool()
async def awaited_in_async() -> str:
    """Right: await a non-blocking call."""
    await anyio.sleep (1)
    return "done"


@mcp.tool()
def blocking_in_sync() -> str:
    """Right: the SDK runs a plain def tool in a worker thread."""
    time.sleep (1)
    return "done"
```

The client in *mistakes/blocking_client.py* sends three parallel calls to each tool over HTTP and times them:

```text
$ python blocking_client.py
blocking_in_async: 3 parallel calls took 3.5 s
awaited_in_async: 3 parallel calls took 1.2 s
blocking_in_sync: 3 parallel calls took 1.2 s
```

The blocking version runs the calls one after another, so three users wait three times as long. Use plain *def* for tools that call blocking libraries, or wrap the blocking part in *anyio.to_thread.run_sync()* as *project_report* does.

### 12.3. Vague Tool Names and Descriptions

The model uses the tool’s name, description and schema together with the conversation and host instructions to choose a call. A tool written in a hurry gives it almost nothing to work with:

```text
@mcp.tool()
def tasks(p: str, s: str = "") -> list[dict]:
    """Get tasks."""
    return []
```

```text
{
  "name": "tasks",
  "description": "Get tasks.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "p": {"title": "P", "type": "string"},
      "s": {"default": "", "title": "S", "type": "string"}
    },
    "required": ["p"]
  }
}
```

The model must guess what *p* and *s* mean. The *search_tasks* tool in section 3.2 has a verb in its name and a description that says what it filters and how it sorts. Its parameters have descriptions with examples, and the status is an enum. Tool names SHOULD be 1 to 128 characters long and use only ASCII letters, digits, hyphens, dots and the underline character, per the [tool naming rules](https://modelcontextprotocol.io/specification/2026-07-28/server/tools#tool-names). The same advice applies to API design in general, see [Designing REST APIs for AI Agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/).

### 12.4. Too Many Tools

Hosts often send the available tool definitions to the model, although some load or search for tools on demand. Every definition included in a request uses context tokens. It also adds one more option that the model can confuse with another, so a long list of thin, similar tools makes a wrong pick more likely. Generating one tool per REST endpoint is the usual way to end up there.

Group tools around tasks the user wants done, not around tables or endpoints. Our server has one *search_tasks* tool with filters instead of separate tools for each status, and one *project_report* tool instead of three count queries. If you generate a server from an OpenAPI document, [From OpenAPI to an MCP Server](https://restfulapi.net/openapi-to-mcp-server/) shows how to trim and rename the generated tools.

## 13. Conclusion

An MCP server is a set of plain functions with good type hints and docstrings, registered on *MCPServer*. Tools let the model act, resources give the host read-only context, and prompts give the user ready-made workflows. The class *ToolError* turns expected failures into messages the model can use, and the transport is a one-line choice at startup. Test every change with the Inspector CLI and a small client before a host sees it. On stdio, keep stdout for protocol messages only, and in every server keep the tool list short and well described.

## 14. References

The specification pages are for protocol version 2026-07-28, and the SDK and Inspector pages match the versions in our requirements file, so start with those when a newer release changes a class name.

- [Model Context Protocol specification, version 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28)

- [MCP 2026-07-28 changelog (stateless requests, logging deprecation)](https://modelcontextprotocol.io/specification/2026-07-28/changelog)

- [MCP specification: Tools (structured content, error handling, tool names)](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [MCP specification: Resources and resource templates](https://modelcontextprotocol.io/specification/2026-07-28/server/resources)

- [MCP specification: Prompts](https://modelcontextprotocol.io/specification/2026-07-28/server/prompts)

- [MCP specification: Progress](https://modelcontextprotocol.io/specification/2026-07-28/basic/patterns/progress)

- [MCP specification: stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio)

- [MCP specification: Streamable HTTP transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/streamable-http)

- [MCP Python SDK documentation](https://py.sdk.modelcontextprotocol.io/) and [mcp 2.3.0 on PyPI](https://pypi.org/project/mcp/2.3.0/)

- [MCP Python SDK v2 migration guide (FastMCP renamed to MCPServer)](https://py.sdk.modelcontextprotocol.io/v2/migration/)

- [MCP Inspector documentation](https://modelcontextprotocol.io/docs/tools/inspector)

- [RFC 6570: URI Template](https://www.rfc-editor.org/rfc/rfc6570.html)

- [JSON-RPC 2.0 specification](https://www.jsonrpc.org/specification)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/how-to-build-an-mcp-server-example)
