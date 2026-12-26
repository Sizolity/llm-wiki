<!-- 来源: https://restfulapi.net/agent-client-protocol/ | 分类: AI / LLM | 原站标题: Agent Client Protocol (ACP) Explained | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# Agent Client Protocol (ACP) Explained

**The Agent Client Protocol (ACP) is an open standard for communication between code editors and AI coding agents. The editor starts the agent as a subprocess and both sides exchange JSON-RPC 2.0 messages over standard input and output, so compatible editors and agents can work together without a separate integration for each pair.** Zed created ACP in August 2025, JetBrains joined it, and agents such as Gemini CLI, GitHub Copilot CLI, Claude Agent, Codex CLI and Goose work with it, natively or through an adapter.

We use ACP to run the coding agent of our choice inside the editor of our choice, and to build an agent or an editor plugin once for every ACP editor or agent.

## 1. What Is the Agent Client Protocol?

The following example is the first message an editor sends to an ACP agent and the agent’s answer, taken from the small Python agent and mini editor in the example section. The editor offers file access, and the agent names itself and its features.

```json
// editor -> agent
{"jsonrpc": "2.0", "id": 0, "method": "initialize",
 "params": {"protocolVersion": 1,
            "clientCapabilities": {"fs": {"readTextFile": true, "writeTextFile": true}},
            "clientInfo": {"name": "mini-editor", "version": "1.0.0"}}}

// agent -> editor
{"jsonrpc": "2.0", "id": 0,
 "result": {"protocolVersion": 1, "agentCapabilities": {"loadSession": false},
            "agentInfo": {"name": "timeout-agent", "version": "1.0.0"}}}
```

Notice that the protocol version is a plain integer, 1, and that both sides list what they support before any work starts. We follow the message flow from *initialize* to the end of a prompt turn, compare ACP with MCP and A2A, and finish with a Python agent and a mini editor that show every message on the wire.

The [Agent Client Protocol](https://agentclientprotocol.com/get-started/introduction) defines how a client (in most cases a code editor or IDE) and an agent (a program that uses a language model to change code) exchange messages.

### 1.1. Which Problem Does ACP Solve?

Before ACP, every editor built its own integration for every agent, so 5 editors and 10 agents meant up to 50 integrations. ACP replaces those pairs with one protocol, and an editor implements the client side once while an agent implements the agent side once.

The idea is the same as the [Language Server Protocol](https://microsoft.github.io/language-server-protocol/) (LSP), which lets one language server for Go or Rust provide completion and diagnostics in every editor. ACP aims to do the same for coding agents.

### 1.2. Who Maintains ACP and Which Version Is Current?

Zed [introduced ACP](https://zed.dev/blog/bring-your-own-agent-to-zed) on August 27, 2025, and JetBrains [joined in October 2025](https://zed.dev/blog/jetbrains-on-acp). The specification and the official SDKs for Python, TypeScript, Rust, Kotlin and Java live at [agentclientprotocol.com](https://agentclientprotocol.com/).

ACP numbers its versions with one integer that changes only for breaking changes, and new features arrive as optional capabilities inside the same version. Version 1 is the stable version in October 2026, so a new agent or editor targets version 1, and an agent answers *initialize* with the version the editor asked for if it supports it, or with its own latest version otherwise.

The [first draft of version 2](https://agentclientprotocol.com/announcements/acp-v2-draft) was published on July 20, 2026. Version 2 replaces the *oldText*/*newText* diff with structured file changes, lets *session/update* notifications arrive outside a prompt turn, and makes the *session/prompt* response return the id of the user message instead of marking the end of the turn. The diff format and the turn end in this article are version 1 behavior, and the ACP team asks implementers to keep supporting version 1 next to version 2.

### 1.3. Is ACP the Same as IBM’s Agent Communication Protocol?

No. IBM’s Agent Communication Protocol, also shortened to ACP, was a REST-based protocol for agent-to-agent messaging, and it [merged into A2A](https://lfaidata.foundation/communityblog/2025/08/29/acp-joins-forces-with-a2a-under-the-linux-foundations-lf-ai-data/) in August 2025. Pages that talk about editors and coding agents mean the Agent Client Protocol.

## 2. How Does an Editor Talk to an Agent?

An ACP connection has three phases. The editor initializes the connection, creates a session for a project folder, and sends prompts one turn at a time, and during a turn the agent streams its progress and can call the editor to read a file or to ask the user for permission.

![Sequence diagram between an editor (ACP client) and an agent running as a subprocess. Initialize: the editor sends initialize with protocolVersion 1 and file system capabilities, the agent returns protocolVersion 1, agentCapabilities and agentInfo. Session: the editor sends session/new with cwd and mcpServers, the agent returns a sessionId. Prompt turn: the editor sends session/prompt add timeouts to weather.py; the agent sends a session/update plan notification; the agent calls fs/read_text_file on the editor and gets the content including unsaved changes; the agent sends a session/update tool_call with an edit and a diff; the agent calls session/request_permission and the editor returns the selected option allow; the agent calls fs/write_text_file; the agent sends session/update tool_call_update completed and a message chunk; the agent returns the result of session/prompt with stopReason end_turn. JSON-RPC 2.0 over stdin and stdout, and dashed arrows are notifications.](../images/4e12c6c7eb-agent-client-protocol-prompt-turn-sequence.png)

The editor drives the session, and during a turn the agent calls back into the editor for files and permission.

### 2.1. JSON-RPC Over stdio, in Both Directions

ACP messages follow [JSON-RPC 2.0](https://www.jsonrpc.org/specification), where a response repeats the *id* of its request and a notification has no *id* and gets no response.

In the [stdio transport](https://agentclientprotocol.com/protocol/v1/transports), the editor starts the agent as a subprocess and writes one JSON-RPC message per line to the agent’s standard input, and the agent answers on standard output. A remote transport over HTTP or WebSocket is still a draft in October 2026.

Both sides send requests, which is the main difference from a plain request-response API. While the editor’s *session/prompt* request is open, the agent calls *fs/read_text_file* or *session/request_permission* on the editor, and because each side numbers its own requests, an editor request with *id* 0 and an agent request with *id* 0 are two different requests.

### 2.2. Initialization and Capabilities

The editor sends [*initialize*](https://agentclientprotocol.com/protocol/v1/initialization) with the latest protocol version it supports and its capabilities, and the agent answers with the version it chose and its own capabilities. If the editor does not support that version, the editor closes the connection and tells the user.

Capabilities decide which methods each side may call, and a missing capability counts as unsupported. For example, an agent must not call *fs/read_text_file* unless the editor sent `"readTextFile": true`, and an editor must not call *session/load* unless the agent sent `"loadSession": true`.

### 2.3. Sessions, the Working Folder and MCP Servers

A session is one conversation with its own context and history, and one agent process can run several sessions at the same time. The editor creates a session with *session/new* and passes the absolute path of the working folder and the MCP servers the agent should connect to. The agent answers with a session ID that every later message carries.

```json
{"jsonrpc": "2.0", "id": 1, "method": "session/new",
 "params": {"cwd": "/home/maria/projects/weather", "mcpServers": []}}

{"jsonrpc": "2.0", "id": 1, "result": {"sessionId": "sess_9296069b2156"}}
```

The *mcpServers* list is how ACP and MCP fit together. The user configures MCP servers once in the editor, and the editor passes that configuration to whichever agent runs the session.

### 2.4. The Prompt Turn and Session Updates

The editor sends the user’s message with [*session/prompt*](https://agentclientprotocol.com/protocol/v1/prompt-turn), as a list of content blocks. ACP reuses MCP’s content format here, so a text block is `{"type": "text", "text": "..."}` in both protocols.

```json
{"jsonrpc": "2.0", "id": 2, "method": "session/prompt",
 "params": {"sessionId": "sess_9296069b2156",
            "prompt": [{"type": "text", "text": "add timeouts to weather.py"}]}}
```

The agent does not answer right away. It sends *session/update* notifications while it works, and it answers the *session/prompt* request only when the turn is over.

Each *session/update* carries a *sessionUpdate* field that names its type, and the editor renders each type in its own way.

| sessionUpdate | What the editor shows |
| --- | --- |
| *agent_message_chunk* | A piece of the answer text |
| *agent_thought_chunk* | A piece of the agent’s reasoning |
| *plan* | The agent’s step list with the status of each step |
| *tool_call*, *tool_call_update* | An action, such as a file edit, and its progress |
| *usage_update* | Context use and cost |

The final response to *session/prompt* carries a *stopReason*. In the example at the end of this article, the turn ends with `{"stopReason": "end_turn"}`.

| stopReason | Meaning |
| --- | --- |
| *end_turn* | The model finished the turn |
| *max_tokens* | The model reached its token limit |
| *max_turn_requests* | The agent reached its limit of model requests in one turn |
| *refusal* | The agent will not do the requested work |
| *cancelled* | The editor sent *session/cancel* |

### 2.5. Tool Calls and Permission Requests

An ACP tool call is an action the agent reports to the editor, such as reading a file, editing a file or running a command. The agent sends it as a *tool_call* update with a title, a kind such as *read*, *edit* or *execute*, and a status that moves from *pending* to *in_progress* and to *completed* or *failed*, and an edit can carry a diff that the editor shows as a diff view. When the agent’s permission policy requires approval, it calls *session/request_permission* with options of the kinds *allow_once*, *allow_always*, *reject_once* and *reject_always*, and the editor returns the option the user chose.

```json
// agent -> editor
{"jsonrpc": "2.0", "id": 1, "method": "session/request_permission",
 "params": {"sessionId": "sess_9296069b2156",
            "toolCall": {"toolCallId": "call_0032165c"},
            "options": [{"optionId": "allow", "name": "Allow once", "kind": "allow_once"},
                        {"optionId": "reject", "name": "Reject", "kind": "reject_once"}]}}

// editor -> agent
{"jsonrpc": "2.0", "id": 1, "result": {"outcome": {"outcome": "selected", "optionId": "allow"}}}
```

The agent’s request has id 1, like the editor’s earlier *session/new* request, which is fine because each side numbers its own requests. **Permission prompts depend on the agent honoring the result and its execution policy. ACP does not sandbox the process or stop it from writing to disk directly, so the process still needs appropriate OS-level restrictions.**

### 2.6. Files and Terminals Through the Editor

An agent can read and write files on disk by itself, but ACP also lets it go through the editor. The method *fs/read_text_file* returns the file including unsaved changes in the editor, *fs/write_text_file* lets the editor track and show every change, and all file paths in ACP must be absolute. When the editor sent `"terminal": true` in its capabilities, the agent can run a command in an editor terminal with *terminal/create* and read the result with *terminal/output* and *terminal/wait_for_exit*, so the user sees the command and its output in the editor.

## 3. ACP Methods at a Glance

ACP version 1 splits its [methods](https://agentclientprotocol.com/protocol/v1/overview) by the side that implements them. Later additions such as *logout* and *elicitation/create* are optional capabilities, so a side offers them only when it lists the matching capability.

| Implemented by | Method | Purpose |
| --- | --- | --- |
| Agent | *initialize* | Agree on the version and exchange capabilities |
| Agent | *authenticate*, *logout* | Log in to the agent’s service, if it requires a login |
| Agent | *session/new*, *session/load* | Start a session, or reload a saved one if *loadSession* is supported |
| Agent | *session/prompt* | Run one turn with the user’s message |
| Agent | *session/set_mode* | Switch the agent’s mode, such as an ask mode or a code mode |
| Agent (notification) | *session/cancel* | Stop the current turn |
| Editor | *session/request_permission* | Ask the user to allow or reject a tool call |
| Editor | *fs/read_text_file*, *fs/write_text_file* | Read and write files through the editor |
| Editor | *terminal/create*, *terminal/output*, *terminal/wait_for_exit*, *terminal/kill*, *terminal/release* | Run and manage commands in an editor terminal |
| Editor | *elicitation/create* | Ask the user for structured input, such as a form |
| Editor (notification) | *session/update* | Receive the agent’s messages, plan, tool calls and usage |

## 4. ACP vs MCP vs A2A

ACP, MCP and A2A all send JSON-RPC messages between AI programs, but each one connects a different pair. ACP connects the editor to the agent, the [Model Context Protocol](https://restfulapi.net/mcp-vs-rest-api/) (MCP) connects the agent to tools and data, and A2A connects one agent to another agent over HTTP.

![Diagram. An editor (ACP client) such as Zed, JetBrains IDEs, Neovim, Emacs or VS Code connects over ACP, stdio and JSON-RPC, to a coding agent such as Gemini CLI, Copilot CLI, Claude Agent, Codex or Goose. The coding agent connects over MCP, stdio or HTTP, to MCP servers such as GitHub, a database, docs or an issue tracker. The coding agent connects over A2A, HTTP and tasks, to a remote agent of another team or company. The editor passes its MCP server list in session/new.](../images/06d9a7117b-acp-vs-mcp-vs-a2a-layers.png)

ACP connects the editor to the agent, MCP connects the agent to tools, and A2A connects the agent to other agents.

| Question | ACP | MCP | A2A |
| --- | --- | --- | --- |
| Who talks to whom | Editor and coding agent | Agent (host) and tool server | Agent and remote agent |
| Typical transport | stdio, the editor starts the agent | stdio or Streamable HTTP | HTTP (JSON-RPC, gRPC or REST), streaming with SSE |
| Unit of work | A session with prompt turns | A tool call, resource read or prompt | A task with messages and artifacts |
| What the user sees | Messages, plans, diffs and permission prompts in the editor | Tool results inside the agent’s answer | The results the client agent passes on |
| Started by, maintained by | Zed, with JetBrains | Anthropic in 2024, now at the Agentic AI Foundation (Linux Foundation) | Google in 2025, now at the Agentic AI Foundation (Linux Foundation) |

The three protocols work together in one setup. The editor runs a coding agent over ACP, the agent calls an issue tracker and a database through MCP servers that the editor configured, and the agent can hand a task to another company’s agent over A2A.

## 5. Which Editors and Agents Support ACP?

Editors support ACP either natively or through a plugin or extension. The [ACP client list](https://agentclientprotocol.com/get-started/clients) has the full set, including desktop apps and terminal clients.

| Editor | How it supports ACP |
| --- | --- |
| [Zed](https://zed.dev/docs/ai/external-agents) | Built in |
| JetBrains IDEs | Through [AI Assistant](https://www.jetbrains.com/help/ai-assistant/acp.html) |
| Neovim | Plugins such as CodeCompanion and avante.nvim |
| Emacs | The agent-shell package |
| Visual Studio Code, Visual Studio | Extensions |
| Sublime Text, Qt Creator, Obsidian | Listed in the ACP client list |

The [ACP agent list](https://agentclientprotocol.com/get-started/agents) names more than 40 agents. Some speak ACP natively, and others run through an adapter that translates their own SDK to ACP.

| Agent | How it speaks ACP |
| --- | --- |
| Gemini CLI | Built in, started with [`gemini --acp`](https://geminicli.com/docs/cli/acp-mode/) |
| GitHub Copilot CLI | Built in, started with [`copilot --acp`](https://docs.github.com/en/copilot/reference/acp-server) (public preview) |
| Claude Agent | Through Zed’s Claude Agent SDK adapter |
| Codex CLI | Through ACP’s codex-acp adapter |
| Cursor (its CLI agent), Goose, OpenCode, OpenHands, Cline, Junie, Kiro CLI, Qwen Code | Own ACP support, no adapter listed |

The [ACP Registry](https://agentclientprotocol.com/get-started/registry) is a curated list of agents that Zed and JetBrains IDEs install with one click. For an agent that is not in the registry, both editors accept a custom entry with *command*, *args* and *env*, as [Section 6.3](#6-3-run-the-example) shows.

## 6. ACP Example in Python With an Agent and a Mini Editor

The following example has both sides of ACP. The agent, *timeout_agent.py*, reads a Python file through the editor, shows a plan and a diff, asks for permission and adds *timeout=10* to every *requests.get()* call. The mini editor, *mini_editor.py*, starts the agent, prints every JSON-RPC message, serves file reads and writes, and asks the user before the agent writes. The full project is on [GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/acp-example).

The agent has no language model, so it runs without an API key, and it follows the same message flow a real coding agent follows. A real agent sends one *tool_call* update for each tool its model calls and maps the model’s text to *agent_message_chunk* updates. The project uses Python 3.10 or later and the official ACP Python SDK *agent-client-protocol* 0.12.1, which implements protocol version 1. The SDK 1.0 is in pre-release (1.0.0rc2), so pin 0.12.1 until 1.0 is final.

| File | What it does |
| --- | --- |
| *timeout_agent.py* | The ACP agent, a subclass of the SDK’s *Agent* |
| *mini_editor.py* | The ACP client that plays the editor, a subclass of the SDK’s *Client* |
| *samples/weather.py* | The file the agent changes, copied into a fresh *workspace* folder on every run |

### 6.1. The Agent Side

The agent implements *initialize*, *session/new* and *session/prompt*. Inside the prompt turn, it calls the editor through the connection it got in *on_connect*. In the snippet, *path* is the absolute path of the file named in the prompt, and *add_timeouts()* is a regular-expression helper that returns the new text and the number of changed calls.

```python
old_text = (await self.client.read_text_file(session_id=session_id, path=path)).content
new_text, changed = add_timeouts(old_text)

call_id = "call_" + uuid.uuid4().hex[:8]
await self.client.session_update(session_id, start_edit_tool_call(
    call_id, f"Add timeouts in {found.group(0)}", path, new_text))
await self.client.session_update(session_id, update_tool_call(
    call_id, content=[tool_diff_content(path, new_text, old_text)]))

answer = await self.client.request_permission(
    session_id=session_id,
    tool_call=update_tool_call(call_id),
    options=[
        PermissionOption(option_id="allow", name="Allow once", kind="allow_once"),
        PermissionOption(option_id="reject", name="Reject", kind="reject_once"),
    ],
)
```

### 6.2. The Editor Side

The mini editor starts the agent as a subprocess with *spawn_agent_process*, sends *initialize* with its file capabilities, creates a session for the workspace folder and sends one prompt.

```python
async with spawn_agent_process(MiniEditor(), sys.executable, str(agent), observers=[show_wire]) as (conn, proc):
    init = await conn.initialize(
        protocol_version=PROTOCOL_VERSION,
        client_capabilities=ClientCapabilities(fs=FileSystemCapabilities(read_text_file=True, write_text_file=True)),
        client_info=Implementation(name="mini-editor", title="Mini Editor", version="1.0.0"),
    )
    session = await conn.new_session(cwd=str(WORKSPACE.resolve()), mcp_servers=[])
    result = await conn.prompt(session_id=session.session_id, prompt=[text_block(prompt)])
```

### 6.3. Run the Example

Install the SDK and run the mini editor. Without `--yes`, the editor waits for us to type *allow* or *reject*.

```bash
python -m venv .venv && source .venv/bin/activate
pip install -r requirements.txt
python mini_editor.py --yes "add timeouts to weather.py"
```

The terminal shows the turn as an editor would, with the raw JSON-RPC lines between the steps. The diff appears before the permission prompt, and the file changes only after the user allows it.

![Terminal output of python mini_editor.py --yes add timeouts to weather.py. The editor sends initialize, connects to timeout-agent with ACP protocol version 1, shows the user message, a two-step plan, a pending tool call Add timeouts in weather.py, the session/request_permission request, a diff that adds timeout=10 to two requests.get calls, the permission answer allow, the fs/write_text_file request, the tool call completed, the agent message Added timeout=10 to 2 requests.get() calls in weather.py, and the final result with stopReason end_turn.](../images/55a1892189-acp-mini-editor-terminal-output.png)

The real run shows the plan, the diff and the permission step before the agent writes the file.

The text part of the same run, with the wire messages trimmed, reads as follows.

```textile
Connected to timeout-agent, ACP protocol version 1
USER: add timeouts to weather.py
PLAN: [in_progress] Read weather.py
PLAN: [pending] Add timeout=10 to requests.get() calls
TOOL call_5d8c1b8c: Add timeouts in weather.py (pending)
DIFF weather.py:
  - response = requests.get(f"https://api.example.com/weather?city={city}")
  + response = requests.get(f"https://api.example.com/weather?city={city}", timeout=10)
  ...
PERMISSION: allow (Allow once), reject (Reject) -> allow (--yes)
TOOL call_5d8c1b8c: (completed)
AGENT: Added timeout=10 to 2 requests.get() calls in weather.py.
Turn ended: end_turn
```

When we run without `--yes` and type *reject*, the agent marks the tool call as *failed*, says “No changes made.” and still ends the turn with *end_turn*.

A rejection must leave the proposed change unapplied. A real agent should report the refused operation clearly and continue only with work the user still authorized. Granting a reusable permission also needs a defined scope; an approval for one file should not silently authorize every later command.

The timeout-editing helper illustrates the protocol, not a general Python refactoring engine. Regular expressions do not understand every multiline call, alias or existing timeout expression. For a production editor agent, use syntax-aware edits and run the project’s checks before presenting the resulting diff.

To run the same agent in a real editor, add it as a custom agent with the absolute paths of the Python interpreter and *timeout_agent.py*. In Zed, the entry goes under *agent_servers* in *settings.json*, and JetBrains IDEs read the same *agent_servers* object from *~/.jetbrains/acp.json* (without the *type* field).

```json
{
  "agent_servers": {
    "Timeout Agent": {
      "type": "custom",
      "command": "/home/maria/acp-example/.venv/bin/python",
      "args": ["/home/maria/acp-example/timeout_agent.py"],
      "env": {}
    }
  }
}
```

In Zed, the command *dev: open acp logs* shows every message between the editor and the agent, which is the same view our mini editor prints.

## 7. Conclusion

The Agent Client Protocol gives compatible editors and coding agents a shared integration contract. Both sides exchange JSON-RPC messages over stdio in both directions, the agent streams messages, plans, tool calls and diffs with *session/update*, and the editor keeps control of permissions, files and terminals. ACP sits between the user and the agent, while MCP sits between the agent and its tools. To build the tool side, follow [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/).

## 8. References

- [Agent Client Protocol, Introduction](https://agentclientprotocol.com/get-started/introduction)

- [ACP v1, Overview](https://agentclientprotocol.com/protocol/v1/overview)

- [ACP v1, Initialization](https://agentclientprotocol.com/protocol/v1/initialization)

- [ACP v1, Prompt Turn](https://agentclientprotocol.com/protocol/v1/prompt-turn)

- [ACP v1, Tool Calls](https://agentclientprotocol.com/protocol/v1/tool-calls)

- [ACP v1, File System](https://agentclientprotocol.com/protocol/v1/file-system) and [Terminals](https://agentclientprotocol.com/protocol/v1/terminals)

- [ACP v1, Transports](https://agentclientprotocol.com/protocol/v1/transports)

- [ACP v2 is available in Draft](https://agentclientprotocol.com/announcements/acp-v2-draft)

- [ACP Python SDK](https://agentclientprotocol.com/libraries/python)

- [Zed, External Agents](https://zed.dev/docs/ai/external-agents)

- [JetBrains AI Assistant, Agent Client Protocol](https://www.jetbrains.com/help/ai-assistant/acp.html)

- [Language Server Protocol](https://microsoft.github.io/language-server-protocol/)

- [JSON-RPC 2.0 specification](https://www.jsonrpc.org/specification)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/acp-example)
