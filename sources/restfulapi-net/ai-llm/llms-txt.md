<!-- 来源: https://restfulapi.net/llms-txt/ | 分类: AI / LLM | 原站标题: llms.txt for API Documentation | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# llms.txt for API Documentation

**An llms.txt file is a Markdown file at a fixed URL, such as /llms.txt or /docs/llms.txt, that gives AI agents a short summary of a site and a list of links to clean Markdown versions of its important pages.** For API documentation, it tells a coding agent where the authentication guide, the API reference and the error rules are, so an agent that supports or is directed to the index can find the relevant Markdown pages without parsing the full documentation site.

The format comes from a [proposal by Jeremy Howard](https://llmstxt.org/) (September 2024, version 2 in August 2026). It is a convention, not an IETF standard, and many API companies publish one for their developer docs (see [Section 4](#4-what-to-put-in-an-llms-txt-for-an-api)).

## 1. What Is llms.txt?

The following example is part of the llms.txt that our example project generates for a small orders API from its OpenAPI document, when we publish the docs at https://docs.acme.example.

```markdown
# Acme Orders API

> REST API for creating and tracking orders in the Acme shop. Base URL https://api.acme.example/v1, API version 2026-09-01.

Important notes for agents:

- Every request needs an Authorization: Bearer header with an API key.
- POST /orders requires an Idempotency-Key header. Reuse the same key when you retry.

## API reference

- [Orders](https://docs.acme.example/docs/orders.md): Create, read and cancel orders.
- [Customers](https://docs.acme.example/docs/customers.md): Read customer profiles and their order history.

## Optional

- [Changelog](https://docs.acme.example/docs/changelog.md): Changes by date
```

An agent that helps a developer, such as Claude Code, Cursor or a chat assistant with web access, often needs one fact from a docs site, for example how to authenticate. An HTML page wraps that fact in navigation, scripts and layout. If the HTML is passed to the model without effective extraction, navigation and layout consume context tokens, and its context window (the amount of text a model can read at once) fills up with noise. The llms.txt file gives the agent a curated starting point, written in Markdown that a model reads well.

The file sits next to other files that tell machines about a site, and each one has a different job.

| File | Who reads it | What it says |
| --- | --- | --- |
| */robots.txt* | Crawlers | Which paths a bot may fetch |
| */sitemap.xml* | Search engines | Every indexable page |
| */llms.txt* | AI agents, at the moment they need information | A summary and a short, curated list of LLM-friendly pages |
| *openapi.yaml* | Code generators, API tools and agents | The exact operations, parameters and schemas of one API |

The [llms.txt proposal](https://llmstxt.org/) expects the file to be used “on demand, when an agent needs information about a topic while assisting a user”, which is why the file stays small and points to other files.

## 2. The llms.txt Format

The format is plain Markdown in a fixed order, so both a model and a simple parser can read it. Only the first heading is required.

![An llms.txt file for the Acme Orders API with five labeled parts. 1, the H1 # Acme Orders API, the only required part. 2, a blockquote summary with the base URL. 3, notes without headings, such as Every request needs an Authorization Bearer header and POST /orders requires an Idempotency-Key header. 4, an H2 file list named API reference with links to orders.md and customers.md, each with notes. 5, an Optional section with a link to changelog.md. The file is served at /docs/llms.txt and every link points to a Markdown page.](../images/877bedb1e0-llms-txt-anatomy-api-docs.png)

Only the H1 is required, and every H2 section is a list of links to Markdown pages.

1. An H1 with the name of the project or site. This is the only required part.

2. A blockquote (`> ...`) with a short summary that a reader needs to understand the rest of the file.

3. Any Markdown except headings, such as paragraphs and lists, with more detail. API docs put agent instructions here.

4. Zero or more H2 sections, each a “file list” of links. Every list item is a Markdown link in the form `- [name](url)`, optionally followed by `: notes`.

5. By convention, an H2 named *Optional* holds secondary links that an agent can skip when it needs a shorter context.

The rules around the file matter as much as its content.

| Rule | What the proposal says |
| --- | --- |
| Location | At */llms.txt* or at any path, such as */docs/llms.txt*. A file covers the pages under its path, and agents use the most specific file, so */docs/llms.txt* wins over */llms.txt* for a page under */docs/*. |
| Markdown pages | Each important page gets a Markdown version at the same URL with *.md* appended (*page.html.md*) or with the extension replaced (*page.md*). |
| Links | The links in llms.txt point to the Markdown versions, not to the HTML pages. |
| Discovery | Pages can point to their Markdown version with `rel="alternate" type="text/markdown"` and to the llms.txt that describes them with `rel="describedby"`, as an HTML *<link>* element or an HTTP *Link* header. |
| Media type | The proposal names none. Our example serves llms.txt and the pages as *text/markdown; charset=utf-8*. |

The discovery rule is new in [version 2 of the proposal](https://llmstxt.org/changes.html) (August 2026). A docs server can add the header in its web server or CDN configuration without changing any page.

```http
Link: </docs/orders.md>; rel="alternate"; type="text/markdown", </docs/llms.txt>; rel="describedby"
```

Version 2 also removed the *llms_txt2ctx* tool from the proposal, which used to merge an llms.txt and its linked pages into one big text. Without that tool, the *Optional* section is a plain convention.

**Agents read llms.txt, then follow only the links they need, so every link should point to a page that is useful on its own.**

## 3. What Is llms-full.txt?

An llms-full.txt file is a single Markdown file with the full text of the documentation, which docs platforms such as [Mintlify](https://www.mintlify.com/docs/ai/llmstxt) generate next to llms.txt.

|  | llms.txt | llms-full.txt |
| --- | --- | --- |
| Content | Summary and links | The text of all pages in one file |
| Size | A few KB | Often hundreds of KB or more |
| Defined by | The llms.txt proposal | Docs platforms, by convention |
| Best for | Agents that fetch pages on demand | Pasting a whole small docs site into a model’s context |

Publish llms-full.txt only when the whole docs site fits in a model’s context window. A large API reference in one file costs more tokens than the agent needs for one question.

## 4. What to Put in an llms.txt for an API

A coding agent that calls an API needs the facts it gets wrong most often. Put those facts in the notes under the summary, where the agent reads them before any link.

- The base URL and the current API version.

- How to authenticate, for example *Authorization: Bearer* with an API key.

- Rules that break code when they are missed, such as a required *Idempotency-Key* header or amounts in the smallest currency unit.

- Pagination style (cursor or page number) and rate limits.

Then link the pages in sections that match how a developer works, for example *Guides*, *API reference* and *SDKs*. Put the changelog, older API versions and the OpenAPI document under *Optional*. One link per topic page is enough, so the file stays small even for a large API. The [REST API documentation](https://restfulapi.net/rest-api-documentation/) guide covers what those pages should contain.

Real API companies use the format in different ways, and each of their files is a useful model.

| File | What it does well |
| --- | --- |
| [docs.stripe.com/llms.txt](https://docs.stripe.com/llms.txt) | Opens with instructions for agents, such as checking the npm registry for the latest SDK version, and links *.md* pages |
| [vercel.com/llms.txt](https://vercel.com/llms.txt) | Has a blockquote summary, “How agents should use Vercel” guidance and an *Optional* section |
| [platform.claude.com/llms.txt](https://platform.claude.com/llms.txt) | Links hundreds of *.md* pages and points to an llms-full.txt |
| [developers.cloudflare.com/llms.txt](https://developers.cloudflare.com/llms.txt) | Acts as a top-level index that links one llms.txt per product |
| [twilio.com/docs/llms.txt](https://www.twilio.com/docs/llms.txt) | Covers every Twilio product in one large file with a short summary |

Keep secrets and private URLs out of the file. Everything in llms.txt is public, and an agent may repeat it to any user.

The file is documentation, not an access-control mechanism. A link in *Optional* remains a public link, and leaving an endpoint out of the index does not protect it. Apply authentication and authorization to the API and any private documentation independently.

Generate the index in the same build that publishes the documentation. Validate that each linked page exists, describes the deployed API version, and uses the correct base URL. When a page moves, update the index or keep a redirect so an agent does not generate code from a stale guide.

## 5. Do AI Tools Read llms.txt?

Some coding agents and documentation integrations use *llms.txt*. Publishing the file does not require any agent, crawler or search engine to fetch it, and support depends on the tool and its configuration.

| Source | What it shows |
| --- | --- |
| [Google Search AI optimization guide](https://developers.google.com/search/docs/fundamentals/ai-optimization-guide) (July 2026) | “Google Search itself doesn’t use them”, about AI text files and Markdown files |
| [Ahrefs study](https://ahrefs.com/blog/llmstxt-study/) of 137,210 domains (May 2026 traffic) | 97% of the llms.txt files got no requests in the month. Of all llms.txt requests, GPTBot made 4.51% and ClaudeBot 0.8%, and the Claude Code agent made more requests than any AI bot except GPTBot and one indexer |
| [Chrome Lighthouse](https://developer.chrome.com/docs/lighthouse/agentic-browsing/llms-txt) | Its agentic browsing audit (checks for sites that AI agents use) flags an llms.txt that returns a server error and marks a missing file as not applicable |
| [The llms.txt proposal](https://llmstxt.org/) (v2) | Reports that coding agents use the files reliably and that the AI labs publish llms.txt files for their own docs |

The data matches how the file was designed. A search crawler indexes HTML pages, whereas a coding agent fetches documentation while it writes code. In practice, an agent reads llms.txt when a developer gives it the URL, when a tool or docs integration is configured with it, or when a page links to it, and no major AI search engine has said that it fetches llms.txt by default.

- **Publish llms.txt** if developers use coding agents with your API. The cost is a generated file and Markdown versions of pages that many docs platforms create already.

- **Do not expect** better Google rankings or more AI search citations from it.

- **Measure** in your own access logs which user agents request */llms.txt* and the *.md* pages.

## 6. llms.txt vs Markdown Pages vs OpenAPI vs an MCP Server

The llms.txt file is one of several ways to make API docs useful for agents, and the options work together.

| Option | What the agent gets | Use it for |
| --- | --- | --- |
| llms.txt | An index with links and key notes | Pointing agents to the right page fast |
| Markdown pages (*.md*) | Clean text of one page | Every guide and reference page that llms.txt links |
| OpenAPI document | Exact operations, parameters and schemas | Generating clients and validating calls |
| MCP server | Tools the agent can call, such as a docs search | Large docs, live data or actions, as in [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/) |

The API itself matters as much as its docs. Clear error bodies, stable names and examples help an agent more than any index file, as [Designing REST APIs for AI Agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/) explains.

![Four steps. 1, a developer asks the agent to create an order with the Acme API. 2, the agent fetches GET /docs/llms.txt, about 1 KB with a summary, notes and links. 3, the agent follows one link, GET /docs/orders.md, clean Markdown with no HTML to strip. 4, the agent writes the code with Bearer auth, an Idempotency-Key and amounts in cents. The agent skips the other pages, the Optional section unless the task needs it, and HTML navigation, scripts and layout. Pages can point to their llms.txt with a Link header with rel describedby.](../images/cceeb203a3-how-coding-agent-uses-llms-txt.png)

The agent reads a 1 KB index, then fetches only the Markdown page the task needs.

## 7. Generate llms.txt From an OpenAPI Document in Python

The following example builds the llms.txt, the Markdown pages and an llms-full.txt for a small orders API from its OpenAPI document, serves them with the right headers and validates the result. The full project is on [GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/llms-txt-example). It uses Python 3.10 or later, PyYAML 6.0.3 and *llms-txt* 0.0.7, the parser from Answer.AI that implements the proposal.

| File | What it does |
| --- | --- |
| *openapi.yaml* | The Acme Orders API with two tags, Orders and Customers |
| *guides/* | Hand-written Markdown guides for authentication, errors and the changelog |
| *generate.py* | Writes *site/docs/llms.txt*, *llms-full.txt* and one *.md* page per tag |
| *serve.py* | Serves *site/* with *Content-Type: text/markdown* and a *Link* header |
| *validate.py* | Checks the structure, parses the file and requests every link |

### 7.1. Build the File From the OpenAPI Document

The generator writes one Markdown page per OpenAPI tag (a named group of operations, such as Orders), then lists the pages in llms.txt. The key part is the link list, where each link points to a *.md* page and carries the tag description as its note.

```python
llms += ["", "## API reference", ""]
llms += [f"- [{t['name']}]({BASE}/docs/{slug(t['name'])}.md): {t['description']}" for t in spec["tags"]]
llms += [
    "",
    "## Optional",
    "",
    f"- [Changelog]({BASE}/docs/changelog.md): Changes by date",
    f"- [OpenAPI document]({BASE}/docs/openapi.yaml): The full machine-readable API description",
]
(OUT / "llms.txt").write_text("\n".join(llms))
```

### 7.2. Run, Serve and Validate

Install the packages and generate the files. Without an argument, *generate.py* uses the base URL *http://127.0.0.1:8000*, so the links work with the local server.

```bash
pip install -r requirements.txt
python generate.py
python serve.py                    # in a second terminal
```

Then validate the file and look at the headers of one page.

```bash
python validate.py http://127.0.0.1:8000/docs/llms.txt
curl -I http://127.0.0.1:8000/docs/orders.md
```

The validator fetches the file, checks that every line under an H2 is a `- [name](url)` item, parses it with *llms-txt* and requests each link.

![Terminal output. python validate.py fetches the llms.txt with HTTP 200, text/markdown, 994 bytes and 118 words, shows the title Acme Orders API and the summary, and lists three sections, Guides, API reference and Optional, with two links each. Every link returns HTTP 200, the Markdown pages as text/markdown and the OpenAPI document as application/yaml, and the result is OK. Then curl -I on orders.md shows HTTP 200, Content-type text/markdown charset utf-8, and Link /docs/llms.txt rel describedby.](../images/5bbd8e3879-llms-txt-validator-output.png)

The validator parses the file and requests every link, and the server marks each page as Markdown with a link back to llms.txt.

The *curl -I* call shows the two headers that *serve.py* adds to every Markdown page, the *text/markdown* content type and the *Link* header that points back to llms.txt.

We also ran the validator against [vercel.com/llms.txt](https://vercel.com/llms.txt) and found one strict-format issue worth knowing.

- Lines under *When to use Vercel* are list items without links, which the format does not allow under an H2, and the *llms-txt* parser raises an error on them.

- A model reads the file without trouble, but a tool that parses llms.txt does not.

- Keep instructions above the first H2, and use H2 sections only for link lists.

## 8. Conclusion

The llms.txt file is a small Markdown index that points AI agents to clean Markdown pages of your docs. Generate it from your OpenAPI document in the docs build, so it changes with every release, and publish it for developers who work with coding agents rather than for search rankings.

## 9. References

- [The /llms.txt file, proposal v2](https://llmstxt.org/) and [Changes](https://llmstxt.org/changes.html)

- [Google Search, AI optimization guide](https://developers.google.com/search/docs/fundamentals/ai-optimization-guide)

- [Chrome Lighthouse, llms.txt audit](https://developer.chrome.com/docs/lighthouse/agentic-browsing/llms-txt)

- [Ahrefs, llms.txt study](https://ahrefs.com/blog/llmstxt-study/)

- [Mintlify, llms.txt](https://www.mintlify.com/docs/ai/llmstxt)

- [llms-txt Python package](https://pypi.org/project/llms-txt/)

- [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/llms-txt-example)
