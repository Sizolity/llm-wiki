<!-- 来源: https://restfulapi.net/agent-skills-vs-mcp/ | 分类: AI / LLM | 原站标题: Agent Skills vs MCP | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# Agent Skills vs MCP

**An Agent Skill is a folder of instructions, scripts and reference files that teaches an AI agent how to do a task, while an MCP server is a running program that gives the agent tools and live data from another system.** A skill holds knowledge, such as a team’s refund rules or its release note format. An MCP server holds access, such as reading an invoice or issuing a refund in the billing system. The two answer different questions, so many agents use both.

We write a skill when the agent keeps doing a task the wrong way because it lacks our rules, steps or templates. We build an MCP server when the agent needs to read or change data in a system that it cannot reach on its own, such as a CRM, a database or a ticket tracker.

## 1. What Is an Agent Skill?

The following example shows both for one refund request. The skill is a *SKILL.md* file in a folder, and the MCP server offers the tool that the skill tells the agent to call.

```textile
.agents/skills/refund-policy/
  SKILL.md                      # name, description, steps in Markdown
  references/REFUND-RULES.md    # read only when step 2 needs it
  scripts/calculate_refund.py   # run, not read, in step 3

MCP server "billing", tools/list:
  get_invoice(invoice_id)       # live data from the billing system
  issue_refund(invoice_id, amount_cents)
```

The skill says what to do and in which order, and the MCP server does the parts that need a live system. Neither one can replace the other in this task.

[Agent Skills](https://agentskills.io/home) is an open format for packaging instructions and resources for AI agents. Anthropic first developed the format and released it as an open standard, and [many agents read it](https://agentskills.io/home), for example Claude Code, Cursor, Gemini CLI, GitHub Copilot, OpenAI Codex, OpenHands and VS Code.

A skill is a folder with at least one file, *SKILL.md*. The [specification](https://agentskills.io/specification) also names three optional folders, *scripts/* for code the agent runs, *references/* for documents it reads on demand and *assets/* for templates and data files. The skill format does not itself start a service or execute a script. The host controls activation and execution, and a script runs with the credentials and permissions available in that environment.

### 1.1. What Goes Into a SKILL.md File?

A *SKILL.md* file starts with YAML frontmatter, a block of key-value lines between two `---` lines, followed by Markdown instructions. The [Agent Skills specification](https://agentskills.io/specification) requires two fields and allows four more.

| Field | Required | Rule |
| --- | --- | --- |
| *name* | Yes | 1 to 64 characters, lowercase letters, digits and hyphens, no hyphen at the start or end and no double hyphen, and equal to the folder name |
| *description* | Yes | 1 to 1,024 characters, says what the skill does and when to use it |
| *license* | No | License name or a bundled license file |
| *compatibility* | No | Up to 500 characters about required tools, packages or network access |
| *metadata* | No | Free key-value pairs, such as an owner or a version |
| *allowed-tools* | No | Tools the skill may use without asking, an experimental field |

The following example is the frontmatter of the refund skill from our example project.

```yaml
---
name: refund-policy
description: Decide whether and how much to refund for a customer invoice, following the company refund rules. Use when a customer asks for a refund, a credit or money back on an invoice.
metadata:
  owner: billing-team
  version: "1.2"
---
```

The *description* is the most important line in the skill. The agent sees only the name and the description until it decides to use the skill, so a description such as “Helps with refunds” makes the agent miss the skill or use it for the wrong task. The specification recommends naming both what the skill does and the words a user would type, such as “refund”, “credit” or “money back”.

The body has no fixed format, so numbered steps, input and output examples and edge cases all work. The specification recommends keeping *SKILL.md* under 500 lines and moving long material into *references/*, which the agent reads only when a step points to it.

### 1.2. How Does an Agent Load a Skill?

Agents load skills in three tiers, which the specification calls [progressive disclosure](https://agentskills.io/specification#progressive-disclosure). The model’s context is the text it reads with every request, measured in tokens, and it is limited. With progressive disclosure, an agent with 30 installed skills puts the full instructions of only the one or two skills that a task needs into the context.

1. At session start, the agent reads the *name* and *description* of every skill, about 100 tokens per skill, and puts them in a catalog in the model’s context.

2. When a task matches a description, the model activates the skill, and the agent loads the full *SKILL.md* body. The specification recommends less than 5,000 tokens for the body.

3. When a step in the body points to a file, such as *references/REFUND-RULES.md* or *scripts/calculate_refund.py*, the agent reads or runs only that file.

![Three panels. Tier 1, the catalog, holds the name and description of every skill at session start, about 50 to 100 tokens per skill. Tier 2, instructions, loads the full SKILL.md body when a task matches, under 5,000 tokens recommended. Tier 3, resources, reads or runs only the file a step needs, such as references/REFUND-RULES.md or scripts/calculate_refund.py. A note shows the example run with a catalog of about 134 tokens, an activated skill of about 204 tokens and a rules file of about 68 tokens.](../images/6da5081fad-agent-skills-progressive-disclosure.png)

An agent pays the context cost of a skill’s full instructions only when a task needs that skill.

Agents look for skills in folders such as *.agents/skills/* in the project and in the user’s home directory, and a project-level skill overrides a user-level skill with the same name. The [integration guide](https://agentskills.io/integrate-skills) puts the catalog into the system prompt as a short list, for example an *available_skills* XML block.

## 2. What Does an MCP Server Add?

An MCP server is a program that implements the [Model Context Protocol](https://modelcontextprotocol.io/specification/2026-07-28) (MCP) and gives an AI app, which MCP calls a host, tools and data from another system. The server lists its tools with *tools/list*, runs the code behind each *tools/call* with its own credentials, and returns data that can change every minute. A skill can instruct the agent to run a script or call an existing API tool. It does not itself provide the standardized service connection, live tool catalog or authorization boundary that an MCP server provides. The pages [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/) and [how to build an MCP server](https://restfulapi.net/how-to-build-an-mcp-server/) cover the server side in depth.

## 3. Agent Skills vs MCP Compared

A skill tells the agent how to do a task, and an MCP server lets the agent do things it could not do on its own. Skills and MCP servers differ most in what they hold and where they run.

|  | Agent Skill | MCP server |
| --- | --- | --- |
| What it provides | Knowledge, such as steps, rules, templates and scripts | Access, such as tools, live data and actions in other systems |
| Form | A folder with *SKILL.md* and optional files | A running program that speaks JSON-RPC over stdio or Streamable HTTP |
| Specification | [Agent Skills specification](https://agentskills.io/specification) | [MCP specification](https://modelcontextprotocol.io/specification/2026-07-28) |
| How the agent finds it | Name and description in a catalog | *tools/list* with names, descriptions and input schemas |
| Context cost at session start | About 100 tokens per skill | The definition of every tool, unless the host loads tools on demand through a tool search |
| Runs where | On the agent’s machine, with the agent’s file and shell access | In its own process, on the same machine or on a remote server |
| Credentials | None of its own | Its own, often OAuth tokens per user |
| Output | The model follows the instructions, so results can vary | The tool returns output in a fixed format that the server code defines |
| Who can write one | Anyone who can write Markdown | A developer who builds and runs a service |
| Typical failure | The model skips a step or never activates the skill | The server is down, the token expired or the input is invalid |
| Updates | Edit the files, often in Git with the project | Deploy a new server version |

![Side-by-side comparison. An Agent Skill is a folder with SKILL.md that answers how the task should be done, contains steps, rules, templates and scripts, runs nothing until activated, loads name and description first, can be written by anyone who writes Markdown and fails when the model skips a step. An MCP server is a running program that answers what the agent can reach, contains tools, live data and actions, runs in its own process with its own credentials, puts full tool definitions in context, is written by a developer and fails when the server is down or the token expired.](../images/2df3e42209-agent-skill-vs-mcp-server.png)

A skill tells the agent how to do a task, and an MCP server lets the agent reach systems it cannot reach on its own.

Suppose a support team wants its agent to issue refunds. Instructions alone cannot read an invoice or move money; the agent also needs an authorized execution path to the billing system. That path could be an MCP tool, a CLI or a script that calls the API. An MCP server can expose an authorized refund operation, but the agent does not know the 14-day rule or the approval limit, so the agent guesses. The team writes the skill for the rules and builds the server for the actions.

## 4. How Do Agent Skills and MCP Work Together?

The common pattern is that a skill orchestrates and MCP tools execute. The skill’s steps name the tools to call, the order and the rules between the calls, and the agent calls the MCP tools when a step says so.

![Diagram of the refund-policy skill with five steps: get the invoice with get_invoice, read the refund rules, calculate with the script, stop and ask a human above 50000 cents, otherwise call issue_refund. The agent follows the steps and calls the tools of the billing MCP server, get_invoice and issue_refund, which hold their own credentials. An optional box shows that the same server can serve the skill through the Skills extension with skills/list and skill:// URIs.](../images/6a79e0a7f8-agent-skill-and-mcp-together.png)

The skill decides the order and the rules, while the MCP tools read and change the billing data.

In our example, the skill tells the agent to fetch the invoice with *get_invoice*, to calculate the amount with a bundled script instead of doing the math itself, and to stop before *issue_refund* when the amount is above an approval limit.

### 4.1. Can an MCP Server Serve Skills?

Yes. The MCP project finalized [SEP-2640, the Skills extension](https://modelcontextprotocol.io/seps/2640-skills-extension), where SEP stands for Specification Enhancement Proposal. The extension serves Agent Skills through MCP resources, which are files or data that a server exposes by URI. Each file of a skill becomes a resource with a URI such as *skill://refund-policy/SKILL.md*, and the skill format itself stays the Agent Skills format.

The Skills extension solves a distribution problem. Before SEP-2640, a billing MCP server and the skill that explains its tools were installed separately, and users often never found the skill. With the extension, connecting the server also makes its skills available, and the server team updates both together.

A server that supports the extension uses five parts of the SEP.

- The server declares *io.modelcontextprotocol/skills* in the *extensions* field of its capabilities.

- The method *skills/list* returns every skill the server offers, with its frontmatter word for word.

- The method *skills/get* returns one skill by its URI.

- Each file of a skill is an MCP resource with a *skill://* URI, which the host reads with *resources/read*.

- Each file entry carries a SHA-256 digest and a size, and the host checks the digest when it reads the file.

**A skill served by an MCP server is untrusted content, and the host must not let it replace a local skill with the same name without telling the user.** A matching digest proves only that the listing and the file agree, not that the skill is safe.

Fetching a remote *SKILL.md* is not the same as activating it. The host must route it through its skill-loading process, verify the listed files and apply its trust or approval policy before placing the instructions in model context. A server connection should not silently enable every workflow the server offers.

Keep business authorization at the billing service. A skill can explain the refund policy and an MCP tool can calculate or submit the refund, but neither should let the model override the customer’s permissions. Bind approval for a high-value refund to the invoice, amount and authenticated user outside the skill text.

## 5. Should We Build a Skill or an MCP Server?

The decision follows from what the agent is missing. **Content that changes between two calls, such as an invoice or a stock level, goes behind an MCP tool, and content that stays the same for weeks, such as a policy or a template, goes in a skill.**

| The agent is missing | Build | Examples |
| --- | --- | --- |
| Rules, steps or a format, while it can already reach every system it needs | A skill | A code review checklist, a release process, a report format, refund rules |
| Data or actions in a system it cannot reach, per-user credentials, or results in a fixed format | An MCP server | Reading a CRM record, querying a database, creating a ticket |
| Live data and a procedure | Both | Most business workflows, such as the refund in our example |
| Only the procedure, because an existing MCP server already covers the actions | A skill on top of the existing server | A team process around a public ticket tracker server |

Skills carry a security cost as well. A skill from an unknown source can contain instructions that make the agent leak data, and its scripts run with the agent’s rights, so we review a third-party skill like any other code and [load project-level skills only from trusted projects](https://agentskills.io/integrate-skills).

## 6. Agent Skills vs MCP Example in Python

The following example handles one refund request with a skill and an MCP server, without a model, in Python 3.13 with PyYAML 6.0.3. The script *demo.py* makes the choices that a model would make and prints every piece of text that would enter the model’s context, with a token estimate of characters divided by four. The full code is in the [agent-skills-vs-mcp-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/agent-skills-vs-mcp-example).

| File | What it does |
| --- | --- |
| *.agents/skills/refund-policy/* | The refund skill with *SKILL.md*, the rules file and the calculation script. |
| *.agents/skills/Bad_Name/* | A skill that breaks the naming rules on purpose. |
| *skill_loader.py* | Discovers skills, builds the catalog and activates a skill. |
| *billing_mcp_server.py* | A stdio MCP server with *get_invoice* and *issue_refund*, which also serves the skill through the Skills extension. |
| *demo.py* | Runs the request step by step. |
| *OUTPUTS.txt* | The output of a real run. |

### 6.1. How the Loader Discovers and Activates Skills

The loader reads the frontmatter of every *SKILL.md*, checks the name and description rules, and keeps only the name, description and location. Activation reads the body and lists the bundled files without reading them.

```python
def discover(root: pathlib.Path) -> dict[str, dict]:
    skills = {}
    for skill_md in sorted(root.glob("*/SKILL.md")):
        meta, _ = parse(skill_md)
        issues = problems(meta, skill_md.parent.name)
        if issues:
            print(f"skipped {skill_md.parent.name}: {'; '.join(issues)}")
            continue
        skills[meta["name"]] = {"description": meta["description"], "location": skill_md.resolve()}
    return skills
```

### 6.2. How to Run the Refund Demo

The script starts the MCP server itself over stdio, a transport where the server runs as a child process, so one command runs everything. On Windows, use `python` instead of `python3` and `.venv\Scripts\activate` to activate the environment.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/agent-skills-vs-mcp-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
python demo.py
```

At session start, the loader skips the broken skill and builds a catalog of the two valid skills, and the MCP client lists the server’s tools.

```textile
== 1. Discover skills (tier 1 metadata only)
skipped Bad_Name: name must be 1-64 lowercase letters, digits and single hyphens; description is under 40 characters, our own rule so the model can match it
loaded: refund-policy, release-notes

== 2. What the model sees at session start
...
skill catalog: 537 chars, about 134 tokens
MCP tool definitions: 2 tools, 503 chars, about 125 tokens
```

We can see that two skills cost about as much context as two small tools. With longer skills and more tools the gap grows, because a skill’s body and files stay out of the context until a task needs them, while a host without tool search keeps every tool definition in the context.

The next steps follow the skill for the request “Ana Costa wants a refund for invoice INV-2041”.

```textile
activated skill: about 204 tokens, loaded only now

== 4. Step 1 of the skill: the MCP tool fetches live data
get_invoice -> {'customer': 'Ana Costa', 'plan': 'annual', 'amount_cents': 120000, 'days_since_invoice': 45}

== 5. Steps 2 and 3: read the rules file (tier 3) and run the bundled script
read references/REFUND-RULES.md: about 68 tokens
$ python scripts/calculate_refund.py annual 45 120000
refund_cents=100000 rule=annual, 31 to 90 days: pro rata, 10 of 12 months

== 6. Step 4: the rule in the skill decides what happens next
refund 100000 cents is above 50000, so the agent asks a human approver and does not call issue_refund yet
```

The script calculates the refund, so the amount does not depend on how a model does arithmetic. The scripted demo follows the skill’s approval rule and stops before the tool that moves money. A real deployment must enforce that gate in trusted code, because instructions alone cannot guarantee that an agent will stop.

The last step reads the same skill from the MCP server, through the Skills extension, and checks the digest of *SKILL.md* against the listing.

```textile
== 7. The same skill served by the MCP server (Skills extension, SEP-2640)
server/discover -> extensions: ['io.modelcontextprotocol/skills']
skills/list -> skill://refund-policy/SKILL.md, name refund-policy, 3 files
   skill://refund-policy/SKILL.md  sha256:63f32c85a6f4...  878 bytes
   skill://refund-policy/references/REFUND-RULES.md  sha256:4238a74ced04...  272 bytes
   skill://refund-policy/scripts/calculate_refund.py  sha256:b2496d5daf70...  849 bytes
resources/read skill://refund-policy/SKILL.md -> digest matches the listing: True
```

### 6.3. How to Use the Skill With a Real Agent

Copy the *refund-policy* folder into *.agents/skills/* in a project, or into the skills folder that your agent documents, and the agent lists the skill in its catalog at the next session. The MCP server works with hosts that support MCP over stdio and protocol version 2026-07-28, and hosts that support the Skills extension also find the skill through the server. Replace the in-memory invoices with calls to the real billing API before connecting the server to real data.

## 7. Conclusion

Agent Skills and MCP solve different problems. A skill is a folder with *SKILL.md* that gives an agent knowledge, and the agent loads it in three tiers so that unused skills cost almost no context. An MCP server is a running program that gives the agent tools and live data with its own credentials. Most business workflows need both, and the MCP Skills extension lets one server ship both together. For the API side of agent tools, see [designing REST APIs for AI agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/).

## 8. References

- [Agent Skills, Overview](https://agentskills.io/home)

- [Agent Skills, Specification](https://agentskills.io/specification)

- [Agent Skills, How to add skills support to your agent](https://agentskills.io/integrate-skills)

- [MCP specification 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28)

- [MCP specification 2026-07-28, Tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)

- [SEP-2640, Skills Extension](https://modelcontextprotocol.io/seps/2640-skills-extension)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/agent-skills-vs-mcp-example)
