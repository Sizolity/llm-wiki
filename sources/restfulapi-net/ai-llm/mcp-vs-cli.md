<!-- 来源: https://restfulapi.net/mcp-vs-cli/ | 分类: AI / LLM | 原站标题: MCP vs CLI for AI Agents | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP vs CLI for AI Agents

**MCP vs CLI is the choice between two ways an AI agent can use an external service. With a CLI, the agent runs a command-line program through a shell tool and reads the text it prints. With MCP, the agent calls typed tools that an MCP server describes, and the host app runs each call for the agent.** Both ways let a model act on real systems, and they differ in what enters the model’s context, who holds the credentials and where the code runs.

We compare the two when we give a coding agent such as Claude Code, Cursor or Codex access to a service like GitHub, a cloud account or an internal API, and when we decide whether our own service should ship a CLI, an MCP server or both.

## 1. How Does an AI Agent Use a CLI?

The following example is the same request made both ways against a small order service from our example project. The question is “What is the total of the paid orders of customer C-5?”.

```text
# CLI: the agent sends one command string to its shell tool
$ python orders_cli.py list --customer C-5 --status paid --fields id,total --json
[{"id": "ORD-1003", "total": 326.0}, {"id": "ORD-1015", "total": 371.9}, {"id": "ORD-1029", "total": 563.7}, {"id": "ORD-1031", "total": 141.9}]

# MCP: the agent calls the tool list_orders with JSON arguments
{"name": "list_orders", "arguments": {"customer_id": "C-5", "status": "paid", "fields": ["id", "total"]}}
```

Both calls return the same four orders, which add up to 1403.5 EUR. Notice that the CLI call is free text that the agent composes, while the MCP call names a tool and passes arguments that match a schema the server published. We look at how each way works, what each costs in tokens, and how authentication and permissions differ, and we end with a decision guide and a runnable example that measures both ways.

An agent uses a CLI through one generic tool, a shell (often called *bash* or *terminal*). The model writes a command string, the agent runs it in a shell on the machine, and the model reads the standard output, the standard error and the exit code. The agent does not need any integration code for a program, because an allowed program on the *PATH* can be invoked through the shell tool. The agent’s sandbox and permission policy can restrict which programs and paths are reachable.

### 1.1. How Does the Agent Know Which Command to Run?

A model learns popular command-line tools such as *git*, *gh*, *kubectl* and *docker* from its training data, so it can often write a correct command without reading any documentation. For a tool the model has not seen, such as our *orders* program, the agent runs `orders --help` and `orders list --help`, and each help page costs tokens only when the agent asks for it.

The following example is the help text of our CLI, which the agent reads once to learn the subcommands and options.

```text
$ python orders_cli.py list --help
usage: orders list [-h] [--customer CUSTOMER]
                   [--status {open,paid,shipped,cancelled}] [--fields FIELDS]
                   [--json]

options:
  -h, --help            show this help message and exit
  --customer CUSTOMER   Customer ID, for example C-5.
  --status {open,paid,shipped,cancelled}
  --fields FIELDS       Comma-separated fields to print, for example id,total.
  --json                Print JSON instead of a table.
```

### 1.2. Pipes, Filters and Exit Codes

A CLI result is text, so the agent can shrink it before the model reads it, either by piping it through *jq*, *grep* or *head* or by asking the program for fewer fields with `--fields id,total`. A command line that chains several programs does the work of several tool calls in one step.

The exit code tells the agent whether the command worked. Our CLI exits with code 1 and prints *error: order ORD-1001 is cancelled and cannot be cancelled* to standard error when the agent cancels a cancelled order.

## 2. How Does an AI Agent Use an MCP Server?

An agent uses an MCP server through the [Model Context Protocol](https://modelcontextprotocol.io/specification/2026-07-28). The host (the app that runs the model, such as Claude Code, Cursor or Codex) asks the server for its tools with *tools/list*, puts the definitions into the model’s context and sends *tools/call* when the model picks a tool. The server runs either as a local process over standard input and output (the stdio transport) or as a remote service over HTTP, and [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/) explains the protocol in more detail.

### 2.1. Tool Definitions and Structured Calls

Each [tool definition](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) has a name, a description and an *inputSchema* in JSON Schema, which tells the model the argument names, types and allowed values. The following example is part of the definition of our *list_orders* tool, as the Python SDK generates it from the function signature.

```json
{
  "name": "list_orders",
  "description": "List orders, optionally filtered by customer ID (for example C-5) and status.\nPass fields, for example [\"id\", \"total\"], to return only those fields.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "customer_id": {"anyOf": [{"type": "string"}, {"type": "null"}], "default": null},
      "status": {"anyOf": [{"enum": ["open", "paid", "shipped", "cancelled"], "type": "string"}, {"type": "null"}], "default": null},
      "fields": {"anyOf": [{"items": {"type": "string"}, "type": "array"}, {"type": "null"}], "default": null}
    }
  }
}
```

Because the schema lists the allowed *status* values, a call with `status: "pending"` fails before the service code runs, and our Python server returns a result with *isError* set to true and the allowed values, so the model can correct the call. A tool can also declare an *outputSchema* and return *structuredContent*, so the agent gets JSON data instead of text it has to parse.

### 2.2. What the Host Controls

The host sits between the model and every MCP server. The host decides which servers and tools the model sees, asks the user before running a tool if its settings say so, and holds the credentials for remote servers, so the token never appears in the model’s context.

![Two panels. CLI through a shell tool: the model, which knows git, gh and kubectl from training data, writes a command string; the agent's shell tool, one generic tool for every program, runs orders list --customer C-5 --json on the same machine with the user's rights; credentials are the user's local login such as the gh token, AWS profile and SSH keys; stdout text, stderr and the exit code go back to the model, filtered first with pipes, jq or --fields. MCP server: the model sees tool definitions from tools/list and emits a tool name with JSON arguments; the host checks the schema and asks the user if needed, then sends tools/call; the MCP server runs as a local stdio process or a remote HTTP service and can check each user's rights; credentials are held by the host as an OAuth token per user and server; content blocks, structuredContent and isError go back to the model, with a size set by the tool's design.](../images/b35c104455-mcp-vs-cli-how-an-agent-reaches-a-service.png)

A CLI runs on the agent’s machine with the user’s own login, while an MCP host checks each call and keeps the credentials away from the model.

## 3. MCP vs CLI Compared

The two ways differ less in what they can do and more in where the work happens and who controls it.

| Question | CLI through a shell tool | MCP server |
| --- | --- | --- |
| How the agent learns the interface | Training data, then `--help` on demand | Tool definitions from *tools/list*, loaded at the start by default |
| Context cost before the first call | Close to zero for known tools | Every definition of every connected server, unless the host defers them |
| Shape of a call | A command string | A tool name and JSON arguments checked against a schema |
| Shape of a result | Text on stdout and an exit code | Text or other content, optional JSON in *structuredContent*, and *isError* for failures |
| Combining steps | Pipes and shell scripts in one call | One tool per call, or code mode ([Section 4.3](#4-3-progressive-discovery-and-code-mode)) |
| Credentials | The user’s local login (*gh auth login*, *~/.aws*) | Held by the host, OAuth per user and server for remote servers |
| Where it runs | On the machine that runs the agent | Local process or remote service |
| Fits a web or mobile agent | Only if a backend runs the CLI in a sandbox for each user | Yes, through a remote server |

## 4. MCP vs CLI Token Cost

An agent pays for tokens twice, once for the instructions in the context (tool definitions or help text) and once for the results the tools return.

### 4.1. Tool Definitions Are Loaded Up Front

A host that follows the simple approach puts every tool definition of every connected server into the model’s context before the user’s first message. Anthropic’s tool search documentation describes a [typical multi-server setup](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool) with GitHub, Slack, Sentry, Grafana and Splunk that “can consume ~55k tokens in definitions before Claude does any work”, and the same page notes that tool selection degrades past 30 to 50 tools.

A CLI has no such fixed cost. The model knows *gh* already, and for an unknown program the help text enters the context only when the agent runs it. **For a few small MCP servers the up-front cost is small, and for dozens of servers with hundreds of tools it can use a large part of the context window.**

### 4.2. Result Size Depends on the Interface, Not the Protocol

We measured both ways on our order service with OpenAI’s *o200k_base* encoding from tiktoken, used here as a neutral counter. Our MCP server has three tools, and our CLI has the same three commands over the same code.

![Bar chart of tokens for the task total of C-5's paid orders, measured with tiktoken o200k_base. MCP tool definitions for 3 tools 356, MCP list_orders with full orders 824, MCP list_orders with fields id and total 84, CLI help pages 185, CLI list table output 68, CLI list with fields id,total and json 69, code mode script plus printed sum 37. Every way gives the same answer, 1403.5 EUR.](../images/2a0b60cd5b-mcp-vs-cli-token-cost-measured.png)

The biggest cost is the full default result, and a fields option brings MCP and the CLI to about the same size.

The gap in results comes from what each interface returns by default, not from the protocol. The full *list_orders* result returns every field of four orders as indented JSON, and a *fields* argument brings the MCP result to about the size of the CLI output. **For the whole task, the MCP definitions sit in the context from the first message, whereas the CLI help enters the context only when the agent runs it.**

| Path | Definitions or help text | Result | Whole task |
| --- | --- | --- | --- |
| MCP with *fields* | 356 tokens (3 tool definitions) | 84 tokens | 440 tokens |
| CLI with `--fields id,total --json` | 185 tokens (2 help pages) | 69 tokens | 254 tokens |

A model that already knows a CLI, such as *git*, skips the help pages and pays only for the output.

### 4.3. Progressive Discovery and Code Mode

MCP hosts have two ways to cut these costs, one for the definitions and one for the results, and the [MCP client best practices](https://modelcontextprotocol.io/docs/2026-07-28/develop/clients/client-best-practices) describe both.

- Progressive discovery keeps the definitions out of the context and gives the model a search tool, so the host loads only the definitions the task needs, much like an agent that runs `--help` on demand. The best practices suggest switching once the definitions pass a threshold such as 1% to 5% of the context window, and both [OpenAI](https://developers.openai.com/api/docs/guides/tools-tool-search) and [Anthropic](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool) offer a built-in tool search. For the 55,000-token setup above, Anthropic reports that its tool search “typically reduces this by over 85 percent”.

- Code mode (programmatic tool calling) lets the model write a short script that calls the tools as functions, a sandbox runs the script, and only the final result goes back to the model. Anthropic reported a case where [code execution with MCP](https://www.anthropic.com/engineering/code-execution-with-mcp) reduced token use “from 150,000 tokens to 2,000 tokens”, and Cloudflare’s [Code Mode MCP server](https://blog.cloudflare.com/code-mode-mcp/) covers more than 2,500 API endpoints with two tools, *search()* and *execute()*, in about 1,000 tokens, against 1.17 million tokens for one tool per endpoint.

Code mode makes MCP behave more like a CLI with pipes, because the script filters the data before the model sees it, and in our example the code mode row is 37 tokens. Code mode needs a sandbox for the generated code, and the host [keeps the credentials outside the sandbox](https://modelcontextprotocol.io/docs/2026-07-28/develop/clients/client-best-practices) and adds them when it forwards each call.

## 5. Security and Authentication

The security question is “with whose permissions does the agent act, and what can it reach?”. The answer differs more between local and remote setups than between MCP and CLI.

### 5.1. A CLI Runs With the User’s Permissions

Unless it runs under a narrower service account or sandbox, a command inherits the rights of the user who started the agent, so it can use the *gh* token, the cloud profile or the SSH key on the machine. A prompt injection (instructions hidden in a web page, file or issue that the model reads) can make the agent run a command the user never asked for.

Agents limit shell access with allow and deny rules that match the command text, and such rules are hard to write tightly. For example, a rule that allows any *git* command ending in *main* also allows `git -c core.fsmonitor=PROGRAM diff main`, and the [core.fsmonitor setting](https://git-scm.com/docs/git-config) makes git run a program of the caller’s choice. **Run shell-using agents in a sandbox or container with only the credentials the task needs.**

### 5.2. MCP Moves Credentials to the Host or the Server

A remote MCP server gets an OAuth access token that the host got for one user and one server, with the scopes (named permissions, such as *orders:read*) that the server asked for. A well-designed host keeps the token out of model context, and the server checks the user’s rights on every call, so MCP fits agents that act for many users, as [OAuth for AI agents](https://restfulapi.net/oauth-for-ai-agents/) explains.

A local stdio MCP server is a program on the user’s machine with the user’s rights, the same as a CLI. Clients [MUST treat tool annotations as untrusted](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) unless the server is trusted, and a malicious server can put instructions in its tool descriptions, so we install MCP servers only from trusted sources, as we would any CLI.

### 5.3. Limit What the Agent Can Change

Both ways need a rule that lets the agent read freely and asks before it changes data. For a CLI, the allow rule matches a command prefix such as `python orders_cli.py list`, and the agent still asks before `orders_cli.py cancel`. For MCP, the rule names one tool, such as *list_orders* on the *orders* server, which is more exact than matching command text, and *cancel_order* keeps its confirmation prompt. Each agent writes these rules in its own settings format, so we check the permission documentation of the agent we use.

Structured arguments make a permission rule easier to target, but they do not make its implementation correct. An MCP tool named *get_order* can still perform a write, and a CLI can use a dedicated read-only credential. Review the operation behind either interface and enforce its permissions at the service.

Compare the full task with the same data and output fields. Count definitions or help that the host actually sends, the tool results, retries, and any generated filtering code. A single result-size measurement is useful for tuning this example, but it does not establish that one protocol is always cheaper.

## 6. When to Use a CLI and When to Use MCP

Many agents use both, for example a coding agent that runs *git* through its shell tool and connects to an MCP server for the issue tracker. The useful question is which one fits a given task, user and environment.

A CLI fits better when the agent has a shell and acts for one person.

- The agent runs on a developer’s machine or in CI, next to a shell.

- The tool is a popular CLI the model already knows, such as *git*, *gh*, *kubectl* or *terraform*.

- The task chains several steps or filters large output, which pipes do in one call.

- The person who runs the agent is the only one affected by its actions.

An MCP server fits better when the agent has no shell, acts for many users or must work in several hosts.

- The agent has no shell, for example a chat app, a web app or a mobile app.

- The agent acts for many users, and each user needs their own login and rights.

- The service needs typed arguments, structured results or user confirmation before an action.

- The same tools must work in several hosts, such as Claude, ChatGPT, VS Code and Cursor.

![Decision tree. Question 1, does the agent have a shell on the machine? No leads to a remote MCP server for a chat, web or mobile agent. Yes leads to question 2, does the agent act for other users? Yes leads to an MCP server with OAuth, one token per user and server. No leads to question 3, does the model know the CLI, or does the task chain steps and filter large output? Yes leads to a CLI through the shell tool, in a sandbox with a least-privilege login. No leads to an MCP server with typed tools and structured results, using progressive discovery or code mode for many tools.](../images/bca7fa28ac-mcp-vs-cli-decision-guide.png)

No shell or many users point to MCP, and a known CLI on a developer machine points to the shell.

If we build the service, we can ship both from one core, as our example does. The CLI serves developers and coding agents, and the MCP server serves hosts without a shell and multi-user agents. To give a coding agent a new CLI, we install the program on the *PATH* and mention it with an example command in the agent’s instruction file, such as *AGENTS.md*, or in an Agent Skills file. The [REST API for AI agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/) guide covers how to design the API under both.

## 7. How to Measure MCP vs CLI Token Use in Python

The following example is a small order service with 40 sample orders, exposed once as a CLI and once as an MCP server over the same Python functions. A measurement script runs the same task through both and counts the tokens each way puts into the model’s context. The project uses Python 3.10 or later, the official MCP Python SDK *mcp* 2.3.0 (protocol 2026-07-28) and tiktoken 0.14.0, and the full code is in the [mcp-vs-cli-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-vs-cli-example).

| File | What it does |
| --- | --- |
| *orders_core.py* | 40 sample orders and the functions *list_orders*, *get_order* and *cancel_order* |
| *orders_cli.py* | The CLI, with `--help`, `--json` and `--fields` |
| *orders_mcp_server.py* | The MCP server with the tools *list_orders*, *get_order* and *cancel_order* |
| *measure.py* | Runs the task both ways and prints the token counts |

### 7.1. One Core, Two Interfaces

The MCP tool calls the same function as the CLI command. The *fields* argument is the change that brought the MCP result from 824 to 84 tokens.

```python
@mcp.tool()
def list_orders(
    customer_id: str | None = None,
    status: Status | None = None,
    fields: list[str] | None = None,
) -> list[dict]:
    """List orders, optionally filtered by customer ID (for example C-5) and status.
    Pass fields, for example ["id", "total"], to return only those fields."""
    orders = orders_core.list_orders(customer_id, status)
    if fields:
        orders = [{f: o[f] for f in fields} for o in orders]
    return orders
```

### 7.2. Counting the Tokens

The measurement script connects to the MCP server like a host, counts the tool definitions as the model sees them (name, description and input schema), and counts the text of each result.

```python
async with Client(server) as client:
    listed = await client.list_tools()
    definitions = json.dumps([
        {"name": t.name, "description": t.description, "input_schema": t.input_schema}
        for t in listed.tools
    ])
    rows.append(("MCP", "tool definitions (3 tools), in context from the start", tokens(definitions)))
```

### 7.3. Run the Measurement

Install the two packages and run the CLI and the script.

```bash
python -m venv .venv && source .venv/bin/activate
pip install -r requirements.txt
python orders_cli.py list --customer C-5 --status paid
python measure.py
```

The CLI prints a four-line table, and the script prints one row per measurement. Both ways give the same answer, 1403.5 EUR.

```text
MCP        tool definitions (3 tools), in context from the start          356 tokens
MCP        list_orders result (full orders)                               824 tokens
MCP        list_orders result with fields=[id, total]                      84 tokens
CLI        orders --help + orders list --help, when the model runs them   185 tokens
CLI        list output (table)                                             68 tokens
CLI        list output with --fields id,total --json                       69 tokens
Code mode  script written by the model + printed result                    37 tokens

answer via MCP: 1403.5 EUR, via CLI: 1403.5 EUR
```

The numbers depend on the tokenizer, so a Claude or Gemini model counts differently, and the ratios between the rows are what we compare. To try the server in a real host, add *orders_mcp_server.py* to the host’s MCP configuration with absolute paths, as [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/) shows.

## 8. Conclusion

A familiar CLI gives a shell-based agent a composable interface with on-demand help. Its actual rights come from the execution account, credentials and sandbox. An MCP server gives typed tools, structured results and host-held credentials, and it works for agents without a shell and for agents that act for many users. Progressive discovery, code mode and a *fields* option close most of the token gap. For how MCP compares with a plain HTTP API, see [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/).

## 9. References

- [Model Context Protocol specification 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28)

- [MCP specification, Tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [MCP specification, Authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)

- [MCP documentation, Client best practices](https://modelcontextprotocol.io/docs/2026-07-28/develop/clients/client-best-practices)

- [Anthropic, Code execution with MCP](https://www.anthropic.com/engineering/code-execution-with-mcp)

- [Anthropic, Tool search tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool)

- [Cloudflare, Code Mode, give agents an entire API in 1,000 tokens](https://blog.cloudflare.com/code-mode-mcp/)

- [OpenAI, Tool search](https://developers.openai.com/api/docs/guides/tools-tool-search)

- [Git documentation, git-config](https://git-scm.com/docs/git-config)

- [tiktoken](https://pypi.org/project/tiktoken/)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-vs-cli-example)
