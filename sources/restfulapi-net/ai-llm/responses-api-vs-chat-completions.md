<!-- 来源: https://restfulapi.net/responses-api-vs-chat-completions/ | 分类: AI / LLM | 原站标题: Responses API vs Chat Completions API | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# Responses API vs Chat Completions API

**The Responses API and the Chat Completions API are the two OpenAI endpoints for generating model output, and they differ in their request and response model, tool support and options for carrying conversation state.** With Chat Completions (*POST /v1/chat/completions*), the client sends the whole list of messages on every request and gets back a list of choices. With the Responses API (*POST /v1/responses*), the client sends new input items, the server can store each response, and the next request points at the stored response by its id.

We use Chat Completions for simple text generation, for existing code and for the many providers that copy its request format. We use the Responses API for agents that call several tools in one request, use built-in tools such as web search or file search, or run reasoning models over many turns.

## 1. What Is the Chat Completions API?

The following example asks the same question in both styles. Each request goes to a local stub server from the example project, which returns the documented fields of each API.

```python
# Chat Completions: we send the history, we read choices[0]
completion = client.chat.completions.create(model=MODEL, messages=messages + [follow_up])
print(completion.choices[0].message.content)
# The delivery date for order A-1001 is 2026-10-14.

# Responses: we send only the new input and the id of the previous response
# (previous is the response that answered the tool result)
response = client.responses.create(model=MODEL, instructions=INSTRUCTIONS,
                                   previous_response_id=previous.id, input="When will it arrive?")
print(response.output_text)
# The delivery date for order A-1001 is 2026-10-14.
```

The answer is the same. The difference is in the request, because the Chat Completions call carries five earlier messages, while the Responses call carries one short string and an id.

The [Chat Completions API](https://developers.openai.com/api/reference/resources/chat) takes a list of messages and returns the next assistant message. Each message has a *role*, such as *developer* or *system* for application guidance, according to the selected model, *user*, *assistant* or *tool*, and a *content* field. The response holds a *choices* array, and each choice holds one *message* plus a *finish_reason* such as *stop* or *tool_calls*.

The Chat Completions API is stateless from the client’s point of view. The model sees only the messages in the current request, so the client appends every user message, assistant reply and tool result to its own list and sends the whole list again on the next turn. After a support chat reaches 40 messages, the next request sends all 40 messages plus the new one.

The following example is the response for the message “Hi” from the stub server in our example project, shortened to the main fields of the [Chat Completions reference](https://developers.openai.com/api/reference/resources/chat).

```json
{
  "id": "chatcmpl-018",
  "object": "chat.completion",
  "model": "stub-model-1",
  "choices": [
    {
      "index": 0,
      "message": {
        "role": "assistant",
        "content": "Hello! Send me an order id, for example A-1001, and I will check its status.",
        "refusal": null,
        "annotations": []
      },
      "finish_reason": "stop"
    }
  ],
  "usage": {"prompt_tokens": 12, "completion_tokens": 15, "total_tokens": 27}
}
```

We read the text from *choices[0].message.content*. The request parameter *n* asks for several choices in one call, which is the reason the response wraps one message in an array.

## 2. What Is the Responses API?

The [Responses API](https://developers.openai.com/api/reference/resources/responses) is the newer OpenAI endpoint that OpenAI describes as an evolution of Chat Completions. A request has an *input* field, which is either a plain string or a list of items, and an optional *instructions* field for system-level guidance. The response has an *output* array of items and a *status* field.

### 2.1. What Are Items in the Responses API?

An item is one typed unit of model context. A *message* is one item type, a *function_call* is another, and a *function_call_output* is a third. Reasoning models also return *reasoning* items, and built-in tools return their own items, such as a web search call.

One Chat Completions assistant message can hold text and a *tool_calls* array at the same time. The Responses API splits the text and each tool call into separate items, each with its own *type* and *id*, so the client loops over *output* and handles each item by its *type*.

The following example is the response for “Hi” from the same stub server, shortened to the main fields. The request in *wire.sh* sets *store* to *false*, which is the reason the response shows *false* instead of the default.

```json
{
  "id": "resp_019",
  "object": "response",
  "status": "completed",
  "instructions": "You answer questions about orders.",
  "model": "stub-model-1",
  "output": [
    {
      "type": "message",
      "id": "msg_020",
      "status": "completed",
      "role": "assistant",
      "content": [
        {
          "type": "output_text",
          "text": "Hello! Send me an order id, for example A-1001, and I will check its status.",
          "annotations": []
        }
      ]
    }
  ],
  "previous_response_id": null,
  "store": false,
  "text": {"format": {"type": "text"}},
  "usage": {"input_tokens": 6, "output_tokens": 15, "total_tokens": 21}
}
```

In this response, the text is in *output[0].content[0].text*. Do not assume that position for every response: tool and reasoning items may appear before a message. The OpenAI SDKs add a helper property *output_text* that joins the text of all *output_text* parts, so we read *response.output_text*. The token fields also changed names, from *prompt_tokens* and *completion_tokens* to *input_tokens* and *output_tokens*.

### 2.2. How Does the Responses API Keep Conversation State?

The Responses API stores each response on the server by default. The [store parameter](https://developers.openai.com/api/reference/resources/responses/methods/create) defaults to *true*, and OpenAI keeps a stored response for 30 days. The next request sends *previous_response_id* with the id of the stored response, and the server adds the earlier input and output items to the new request.

For example, a user of a support assistant asks about order A-1001, and the model calls a tool and answers. On turn two the user asks “When will it arrive?” and the client sends only the new question plus *previous_response_id*. The model still knows which order the user means, because the server added turn one to the context.

**All earlier input tokens in the chain are [billed as input tokens](https://developers.openai.com/api/docs/guides/conversation-state) on every turn, so *previous_response_id* makes the request smaller but does not reduce the tokens we pay for.** The parameter also does not carry over the top-level *instructions* of the earlier response, so we send *instructions* on every request.

![Three turns of an order-support conversation. Chat Completions requests grow from 2 messages to 4 messages to 6 messages. Responses requests stay small, an input string, then a function_call_output with previous_response_id, then an input string with previous_response_id. On turn 3 the model reads the same context in both APIs, instructions, question, tool call, tool result, answer and new question. Notes say every earlier input token is billed again as input on each turn and that previous_response_id does not carry over instructions.](../images/6494aa03e8-responses-api-conversation-state.png)

The previous_response_id parameter makes the request smaller, but the model still reads and bills the whole chain on every turn.

OpenAI offers four ways to keep the conversation. They differ in who stores the history and in how long the history stays at OpenAI.

| State option | Who keeps the history | Billing | When to use |
| --- | --- | --- | --- |
| *previous_response_id* | OpenAI, 30 days per stored response | The whole chain is billed as input on every turn | Multi-turn chats and tool loops of a few turns |
| *conversation* (Conversations API) | OpenAI, in a conversation object that has no 30-day limit | The conversation items are billed as input on every turn | Long-lived chats that a user returns to over days |
| `store: false` with encrypted reasoning items | Our app, which sends back every item, including the encrypted reasoning items | Every item we send is billed as input | Zero Data Retention organizations, or apps that must not keep prompts at OpenAI |
| Client-managed items | Our app, which appends the returned *output* items to the next *input* | Every item we send is billed as input | Porting Chat Completions code with few changes |

A request that sets the *conversation* parameter gets the items of that [conversation](https://developers.openai.com/api/docs/guides/conversation-state) prepended to its input, and the server adds the new items when the response completes. The *conversation* parameter cannot be used together with *previous_response_id*. With *store* set to *false*, we add *reasoning.encrypted_content* to the [include parameter](https://developers.openai.com/api/reference/resources/responses/methods/create) and send every returned reasoning item back on the next request, and OpenAI enforces `store: false` for organizations with Zero Data Retention.

We delete a stored response before the 30 days end with *DELETE /v1/responses/{response_id}*. When a chain grows past the context window of the model, the [conversation state guide](https://developers.openai.com/api/docs/guides/conversation-state) points to compaction with the *context_management* parameter.

### 2.3. What Do Built-in Tools Add?

The Responses API includes tools managed by OpenAI and integrations with tools that run elsewhere. The built-in tools include [web search](https://developers.openai.com/api/docs/guides/tools-web-search), file search, computer use, code interpreter, image generation and [remote MCP servers](https://developers.openai.com/api/docs/guides/tools-connectors-mcp). We add a built-in tool to the *tools* array, for example `{"type": "web_search"}`, and supported hosted tools can run during that request. Custom functions and tools executed in our environment still require our application to perform the action and return its result.

The Chat Completions *tools* parameter accepts only function tools and custom tools, which our own code runs. Search models on Chat Completions take a separate *web_search_options* parameter, and Chat Completions has no built-in file search, code interpreter or remote MCP tools.

## 3. Responses API vs Chat Completions Side by Side

Most differences follow from one design choice. Chat Completions treats each request as a full transcript, and the Responses API treats each request as the next step in a chain of typed items that the server can store.

| Topic | Chat Completions | Responses API |
| --- | --- | --- |
| Endpoint | *POST /v1/chat/completions* | *POST /v1/responses* |
| Input | *messages* array | *input*, a string or an array of items |
| System guidance | A *developer* or *system* message | Top-level *instructions*, or a message item |
| Output | *choices[].message* | *output[]* items, plus the SDK helper *output_text* |
| Multiple candidates | Parameter *n* | Not available (send separate requests) |
| Conversation state | Client resends all messages | *previous_response_id*, the Conversations API, or client-managed items |
| Stored by default | Yes for new accounts | Yes (*store* defaults to *true*) |
| Function definition | Nested under *function* | Flat, *name* and *parameters* at the top level |
| Tool call in output | *message.tool_calls[]* | *function_call* item with *call_id* |
| Tool result in input | Message with role *tool* and *tool_call_id* | *function_call_output* item with *call_id* |
| Structured Outputs | *response_format* | *text.format* |
| Streaming | *chat.completion.chunk* objects, ends with *data: [DONE]* | Named semantic events, ends with *response.completed* |
| Built-in tools | None (search models use *web_search_options*) | Web search, file search, code interpreter, computer use, image generation, remote MCP |
| Token usage fields | *prompt_tokens*, *completion_tokens* | *input_tokens*, *output_tokens* |

![Side-by-side comparison of one follow-up turn. Chat Completions sends POST /v1/chat/completions with six messages, the developer message, the user question about order A-1001, the assistant tool call, the tool result, the assistant answer and the new question, and reads choices[0].message.content. The Responses API sends POST /v1/responses with instructions, previous_response_id resp_010 and only the new question as input, and reads typed output items such as message, function_call, reasoning and web_search_call, or the SDK helper output_text. Responses are stored by default for at least 30 days.](../images/049fd9a034-responses-api-vs-chat-completions.png)

Chat Completions sends the whole transcript on every turn, while the Responses API sends only the new input and points at the stored response.

[Structured Outputs](https://restfulapi.net/llm-structured-outputs-json-schema/) moved from *response_format* to *text.format*, and the schema fields moved up one level. The Chat Completions parameter wraps the schema in a *json_schema* object, while *text.format* holds *name*, *schema* and *strict* next to *type*.

```python
# Chat Completions
response_format = {"type": "json_schema",
                   "json_schema": {"name": "order_status", "schema": schema, "strict": True}}

# Responses API
text = {"format": {"type": "json_schema", "name": "order_status", "schema": schema, "strict": True}}
```

A reply that still fails to parse, for example because the model stopped at the token limit, needs the same handling in both APIs, which our guide to fixing invalid JSON from an LLM covers.

## 4. How Do Function Calls Differ?

[Function calling](https://restfulapi.net/llm-function-calling-rest-api/) follows the same loop in both APIs, which is a function call from the model, our code running the function, and the result going back. Only the position of each piece in the JSON changes.

The function definition is nested in Chat Completions and flat in the Responses API. In Chat Completions, the *type* field sits outside a *function* object that holds the details. In the Responses API, *type*, *name* and *parameters* sit side by side.

```python
# Chat Completions
chat_tool = {"type": "function",
             "function": {"name": "get_order_status", "parameters": schema, "strict": True}}

# Responses API
responses_tool = {"type": "function", "name": "get_order_status", "parameters": schema, "strict": True}
```

The default for *strict* also differs. In Chat Completions, functions are non-strict unless we set *strict* to *true*. In the Responses API, a tool without *strict* is tried in strict mode first, and the API falls back to non-strict mode when the schema cannot be made strict.

The tool call and the tool result are separate items in the Responses API. The model returns a *function_call* item with a *call_id*, and we send a *function_call_output* item with the same *call_id*. In Chat Completions, the call is inside *message.tool_calls* with an *id*, and the result is a message with role *tool* and a matching *tool_call_id*.

```python
# Chat Completions: append the assistant message, then a tool message
messages.append(choice.message.model_dump(exclude_none=True))
messages.append({"role": "tool", "tool_call_id": tool_call.id, "content": json.dumps(result)})

# Responses API: send only the result and point at the response that asked for it
client.responses.create(model=MODEL, instructions=INSTRUCTIONS, tools=tools,
                        previous_response_id=response.id,
                        input=[{"type": "function_call_output", "call_id": call.call_id,
                                "output": json.dumps(result)}])
```

**In Chat Completions, a tool message without the assistant message that requested the call breaks the conversation, so we always append both.** In the Responses API with *previous_response_id*, the server already has the *function_call* item, and we send only the output.

## 5. How Does Streaming Differ?

Both APIs stream over [server-sent events](https://restfulapi.net/streaming-llm-responses-server-sent-events/) when the request sets *stream* to *true*. The shape of each event is different.

Chat Completions sends *chat.completion.chunk* objects on `data:` lines, each with the next piece of text or tool call in *choices[0].delta*, and ends the stream with `data: [DONE]`.

The Responses API sends [semantic events](https://developers.openai.com/api/reference/resources/responses/streaming-events). Each event has an `event:` line with its type, such as *response.output_text.delta*, and a `data:` line with a JSON object that repeats the *type* and adds a *sequence_number*. The last event is either *response.completed* with the full response object, or *response.failed*, *response.incomplete* or *error*. The following example is the stream for a question that triggers a tool call, shortened to the event types and the key fields.

```text
event: response.created                        sequence_number 0, status in_progress
event: response.output_item.added              item type function_call, call_id call_025
event: response.function_call_arguments.delta  delta {"order_id": "A-1001"}
event: response.function_call_arguments.done   arguments {"order_id": "A-1001"}
event: response.output_item.done               item status completed
event: response.completed                      full response with usage
```

![Two streams of the same answer. Chat Completions sends data lines with chat.completion.chunk objects, one for the role, one per text piece in delta.content, one with finish_reason stop, and ends with data: [DONE]. The Responses API sends named events in order, response.created, response.output_item.added, response.content_part.added, several response.output_text.delta events, response.output_text.done, response.content_part.done, response.output_item.done and response.completed. Each Responses event has an event line with its type and a sequence_number.](../images/fcf281be02-chat-completions-vs-responses-streaming.png)

A Chat Completions client joins delta fields until data: [DONE], while a Responses client switches on named event types.

The Chat Completions client checks which fields of *delta* are set and concatenates them. The Responses client switches on *event.type* and ignores the event types it does not need, which keeps tool calls apart from text.

## 6. Which API Should We Use?

OpenAI recommends the Responses API for new projects, and the Responses API is the only one of the two with built-in tools and server-side state. The Assistants API was shut down on August 26, 2026, and the [deprecations page](https://developers.openai.com/api/docs/deprecations) names the Responses API and the Conversations API as its replacement, so code that used Assistants threads moves to the Responses API.

The choice depends on the features the app needs and on the other providers it calls. OpenAI has announced no shutdown date for Chat Completions, so working code that needs none of the Responses features can stay where it is.

| Situation | Use |
| --- | --- |
| A new project on OpenAI models | Responses API |
| The model calls several tools in one task, or we want built-in tools such as web search, file search or a remote MCP server | Responses API |
| Reasoning models over several turns, with the reasoning items carried over (stored or encrypted) | Responses API |
| Function calling with reasoning (starting with GPT-5.4, Chat Completions does not support tool calling with a *reasoning_effort* other than *none*) | Responses API |
| The server keeps the conversation, so mobile or browser clients send only the new message | Responses API |
| Working code that needs none of the features above | Chat Completions |
| The app also calls providers that offer only the Chat Completions format (Ollama added */v1/responses* in 0.13.3, stateless only) | Chat Completions |
| Several candidate answers from one request with *n* | Chat Completions |
| Audio input and output (listed as “Coming soon” for the Responses API) | Chat Completions |

Data retention is a separate decision. Responses are stored by default, and Chat Completions are also stored by default for new accounts, so set *store* explicitly according to the application’s needs. Disabling application-state storage is not the same as eliminating all provider retention; review the organization’s data controls and abuse-monitoring policy separately.

## 7. How to Migrate from Chat Completions to Responses

The [migration guide](https://developers.openai.com/api/docs/guides/migrate-to-responses) treats the move as three related changes, which are sending requests to */v1/responses*, reading output from the typed *output* array, and choosing how the app carries state between turns. Chat Completions remains supported, so we can migrate one user flow at a time and compare behavior, latency and token usage before moving more traffic.

1. Change the endpoint from *POST /v1/chat/completions* to *POST /v1/responses*, which is `client.responses.create` in the Python SDK.

2. Move the *developer* or *system* message to *instructions* and pass user messages as *input*. A text-only messages array also works as *input*.

3. Pick a state option from [Section 2.2](#2-2-how-does-the-responses-api-keep-conversation-state) and send *instructions* on every turn.

4. Switch function definitions to the flat shape and send results as *function_call_output* items with the matching *call_id*, as in [Section 4](#4-how-do-function-calls-differ).

5. Move Structured Outputs to *text.format* and switch streaming consumers to the event *type*.

6. Read *output_text* instead of *choices[0].message.content*, and keep reasoning and function call items when we carry context by hand.

## 8. Responses API vs Chat Completions Example in Python

The following example runs the same order-support conversation through both APIs with the official OpenAI Python SDK. The SDK sends its requests to a local FastAPI stub server that returns the documented fields of both APIs, so no API key is needed, and the model is a few fixed rules. The full code is in the [responses-vs-chat-completions-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/responses-vs-chat-completions-example).

We used Python 3.13, the openai package 3.28.0, FastAPI 0.143.0 and Uvicorn 0.54.0.

| File | What it does |
| --- | --- |
| *stub_server.py* | Local stub of *POST /v1/chat/completions* and *POST /v1/responses* with stored responses, *previous_response_id*, tool calls and both streaming formats. |
| *chat_demo.py* | Tool call, follow-up turn and streaming with Chat Completions. |
| *responses_demo.py* | The same three steps with the Responses API. |
| *wire.sh* | Raw HTTP requests with curl, which print the JSON and event streams of both APIs. |
| *run_demo.sh* | Starts the stub server and runs everything. |
| *OUTPUTS.txt* | The output of a real run. |

### 8.1. Key Code in Both Demos

Both demos ask “What is the status of order A-1001?”, run *get_order_status* when the model asks for the tool, and send the result back. The Chat Completions demo keeps a *messages* list and sends the list on every call. The Responses demo keeps only the last response id.

```python
# responses_demo.py
response = client.responses.create(model=MODEL, instructions=INSTRUCTIONS, tools=tools,
                                   input="What is the status of order A-1001?")
call = next(item for item in response.output if item.type == "function_call")
arguments = json.loads(call.arguments)

response = client.responses.create(
    model=MODEL, instructions=INSTRUCTIONS, tools=tools,
    previous_response_id=response.id,
    input=[{"type": "function_call_output", "call_id": call.call_id,
            "output": json.dumps(get_order_status(**arguments))}],
)
print("answer:", response.output_text)
```

### 8.2. How to Run Both Demos Against the Stub Server

The script *run_demo.sh* starts the stub server on port 8000, runs both demos and *wire.sh*, and stops the server. On Windows, run the commands in Git Bash or WSL.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/responses-vs-chat-completions-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
./run_demo.sh
```

The Chat Completions demo prints the following output. We can see that the follow-up question works only when the client sends the history, and that the conversation already holds five messages before the follow-up.

```text
== 1. The model asks for a tool call
finish_reason: tool_calls
tool call: call_002 get_order_status {"order_id": "A-1001"}

== 2. We run the tool and send the result back
answer: Order A-1001 is shipped. It should arrive on 2026-10-14.
messages sent so far: 5

== 3. A follow-up question, with and without the history
with history:    The delivery date for order A-1001 is 2026-10-14.
without history: I do not know which order you mean. Please send the order id.
usage with history: 63 prompt tokens

== 4. Streaming
'The ' 'delivery ' 'date ' 'for ' 'order ' 'A-1001 ' 'is ' '2026-10-14.'
finish_reason: stop
```

The Responses demo prints the following output. The follow-up works with one string and *previous_response_id*, and the usage line shows that the stub still counts the whole chain as input, as OpenAI does.

```text
== 1. The model asks for a tool call
output item types: ['function_call']
function_call: call_009 get_order_status {"order_id": "A-1001"}

== 2. We run the tool and send only the result
answer: Order A-1001 is shipped. It should arrive on 2026-10-14.
response id: resp_010

== 3. A follow-up question, with and without previous_response_id
with previous_response_id:    The delivery date for order A-1001 is 2026-10-14.
without previous_response_id: I do not know which order you mean. Please send the order id.
usage with previous_response_id: 70 input tokens

== 4. Streaming
[response.created] [response.output_item.added] [response.content_part.added] 'The ' 'delivery ' 'date ' 'for ' 'order ' 'A-1001 ' 'is ' '2026-10-14.' [response.output_text.done] [response.content_part.done] [response.output_item.done]
response.completed, status: completed
```

The token numbers are word counts from the stub, not real model tokens, and the real numbers depend on the model and its tokenizer.

The stub exercises request shapes and client logic. It does not reproduce model reasoning, real tokenization, retention enforcement or tool-selection quality. Keep this deterministic check, then run a small representative evaluation against the chosen model before migrating a user flow.

In that evaluation, check ordinary answers, several tool calls, a refused request, incomplete output and a failed tool. Compare task success and application behavior rather than expecting identical wording from the two endpoints. Carry forward every item needed to continue a manually managed reasoning or tool-calling exchange.

### 8.3. How to Switch from the Stub to the OpenAI API

Both demos read the server address, key and model from environment variables. We set *OPENAI_BASE_URL* to `https://api.openai.com/v1`, *OPENAI_API_KEY* to a real key and *MODEL* to a model name from the [OpenAI models page](https://developers.openai.com/api/docs/models), and run `python3 chat_demo.py` and `python3 responses_demo.py`. A real model writes its own sentences, while the item types, ids and event names keep the same shape.

## 9. Conclusion

The Chat Completions API takes the full message list on every call, so the client owns the conversation. The Responses API takes new input items, stores responses on the server by default and links turns with *previous_response_id*, while the whole chain is still billed as input on every turn. OpenAI recommends the Responses API for new work, and Chat Completions stays the common format for apps that also call other providers. For a migration, the function call shape and the streaming handler need the most code changes, and the stored-data settings need a decision.

## 10. References

- [OpenAI, Migrate to the Responses API](https://developers.openai.com/api/docs/guides/migrate-to-responses)

- [OpenAI API reference, Responses](https://developers.openai.com/api/reference/resources/responses)

- [OpenAI API reference, Responses streaming events](https://developers.openai.com/api/reference/resources/responses/streaming-events)

- [OpenAI API reference, Chat Completions](https://developers.openai.com/api/reference/resources/chat)

- [OpenAI, Conversation state](https://developers.openai.com/api/docs/guides/conversation-state)

- [OpenAI, Function calling](https://developers.openai.com/api/docs/guides/function-calling)

- [OpenAI, Structured Outputs](https://developers.openai.com/api/docs/guides/structured-outputs)

- [OpenAI, Deprecations](https://developers.openai.com/api/docs/deprecations)

- [Ollama, OpenAI compatibility](https://docs.ollama.com/api/openai-compatibility)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/responses-vs-chat-completions-example)
