<!-- 来源: https://restfulapi.net/openai-compatible-api/ | 分类: AI / LLM | 原站标题: What Is an OpenAI-Compatible API | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# What Is an OpenAI-Compatible API

**An OpenAI-compatible API is an HTTP API that accepts the same requests and returns the same JSON as the OpenAI API, mainly on the endpoint *POST /v1/chat/completions*, so clients using the implemented endpoints and fields can call it after changing the base URL, API key and model name. Compatibility is a claim about a subset of the API, not every OpenAI feature.** Local model servers such as Ollama and vLLM, model gateways such as OpenRouter, and other model providers such as Google Gemini offer OpenAI-compatible endpoints next to their own APIs.

We use an OpenAI-compatible API when we want one client code base to work with several model providers, when we run open models on our own hardware, or when we build a gateway or proxy that existing OpenAI clients should call without code changes.

## 1. What Does OpenAI-Compatible Mean?

The following example creates three clients with the official OpenAI Python SDK, one for OpenAI, one for a local Ollama server and one for the example server from this article. Only the base URL and the key change, and the model name changes in each request.

```python
openai_client = OpenAI(api_key=os.environ["OPENAI_API_KEY"])                       # https://api.openai.com/v1
ollama_client = OpenAI(base_url="http://localhost:11434/v1/", api_key="ollama")    # key required but ignored
local_client = OpenAI(base_url="http://127.0.0.1:8000/v1", api_key="demo-key")     # the example server

completion = local_client.chat.completions.create(model="echo-1", messages=[{"role": "user", "content": "hello"}])
print(completion.choices[0].message.content)  # You said: HELLO
```

Notice that the request and the code that reads *choices[0].message.content* are the same for all three clients. The differences show up in the details, such as which parameters a server supports, how it reports errors and how it ends a stream.

OpenAI-compatible means wire-compatible, which means the server accepts the same URL paths, the same JSON request fields and the same *Authorization: Bearer* header as the [OpenAI API](https://developers.openai.com/api/reference/resources/chat), and it returns JSON with the same field names. No standards body defines the term, so every provider decides how much of the OpenAI API it copies, and the provider’s documentation is the only list of what works.

Most compatible servers start with the [Chat Completions API](https://developers.openai.com/api/reference/resources/chat), because most existing tools, agent frameworks and SDK examples call it. The client sends a list of messages, and the server returns a *choices* array with the next assistant message and token counts in *usage*.

```json
{
  "id": "chatcmpl-03b7c4dd5b32",
  "object": "chat.completion",
  "model": "echo-1",
  "choices": [
    {"index": 0, "message": {"role": "assistant", "content": "You said: HELLO"}, "finish_reason": "stop"}
  ],
  "usage": {"prompt_tokens": 1, "completion_tokens": 3, "total_tokens": 4}
}
```

A client written for OpenAI reads *choices[0].message.content* and *usage.total_tokens*, so a compatible server must return both fields with the same names and types. A server that returns the text under another key, such as *output*, is not compatible even when the request format matches.

### 1.1. Which Endpoints Does a Compatible Server Offer?

Chat Completions and the model list are almost always present, and the other endpoints depend on what the server’s models can do. Support for the Responses API is partial, so code that has to run on many providers still uses Chat Completions.

| Endpoint | What it does | Example support |
| --- | --- | --- |
| *POST /v1/chat/completions* | Generates the next assistant message from a list of messages | Ollama, vLLM, OpenRouter, Gemini, Anthropic |
| *GET /v1/models* | Lists the model ids the client can send in *model* | Ollama, vLLM, Gemini |
| *POST /v1/completions* | Legacy text completion from a single prompt string | Ollama, vLLM (text generation models only) |
| *POST /v1/embeddings* | Returns embedding vectors for input text | Ollama, vLLM (embedding models only), Gemini |
| *POST /v1/responses* | The newer Responses API with typed items | Partial. Ollama (stateless only), vLLM (text generation models only) |

### 1.2. How Do Clients Switch Between Providers?

The OpenAI SDKs send every request to a base URL, which defaults to *https://api.openai.com/v1*. We point the client at another server by passing *base_url* in the constructor, or by setting the *OPENAI_BASE_URL* environment variable, which the [Python SDK reads](https://pypi.org/project/openai/) when no *base_url* is passed. The API key goes in *api_key* or *OPENAI_API_KEY*, and the SDK sends it as *Authorization: Bearer KEY*.

The [OpenAI JavaScript SDK](https://www.npmjs.com/package/openai) takes the same value as `baseURL` in the constructor and also reads *OPENAI_BASE_URL*. Tools and agent frameworks that create the SDK client without an explicit base URL pick up the same variable, so they can pick up another server through configuration when their required endpoints and fields are supported.

| Provider | Base URL | Notes from the provider’s documentation |
| --- | --- | --- |
| OpenAI | *https://api.openai.com/v1* | The SDK default. |
| Google Gemini | *https://generativelanguage.googleapis.com/v1beta/openai/* | Uses a Gemini API key. |
| Anthropic | *https://api.anthropic.com/v1/* | Meant for testing and comparing models, not as a long-term production integration. |
| Ollama on our machine | *http://localhost:11434/v1/* | The SDK requires a key, and the local server ignores the key. |
| Ollama cloud | *https://ollama.com/v1* | Uses an Ollama API key. |
| OpenRouter | *https://openrouter.ai/api/v1* | Model names include the vendor, such as *vendor/model-name*. |

The model name is the part that always changes. Each server has its own model ids, so we keep the model name in configuration next to the base URL and the key, and we read the valid ids from *GET /v1/models* when the server offers that endpoint.

![An app with the OpenAI SDK sets base_url, api_key and model and sends the same POST /v1/chat/completions request. Lines lead to six servers with their base URLs, OpenAI at https://api.openai.com/v1, Google Gemini at the v1beta/openai path, the Anthropic compatibility layer at https://api.anthropic.com/v1/, Ollama on our machine at http://localhost:11434/v1/, vLLM or our own server, and the OpenRouter gateway at https://openrouter.ai/api/v1. A note says the wire format is the same while models, model names, supported parameters and limits differ on every server.](../images/8e275c59c5-openai-compatible-api-servers.png)

An OpenAI-compatible server accepts the same request, so the client changes only the base URL, the key and the model name.

## 2. What Breaks OpenAI Compatibility?

A request that works on OpenAI can behave differently on a compatible server even when the server returns HTTP 200.

Suppose a billing app sends *response_format* with a JSON Schema to get a strict invoice object. OpenAI enforces the schema, while a server that ignores *response_format* returns free text, and the app fails later when `json.loads()` raises an error. Tests against OpenAI never show the bug.

Each provider documents its differences on its compatibility page. The main ones for clients written against OpenAI are these.

| Difference | Provider | Example | What breaks in our code |
| --- | --- | --- | --- |
| Unsupported parameters are ignored | [Anthropic](https://platform.claude.com/docs/en/api/openai-sdk) | *response_format*, *seed*, *logprobs* and *logit_bias* are ignored without an error | The app gets free text instead of schema JSON, and parsing fails |
| Same parameter, other limits | Anthropic | *temperature* is capped at 1, and on Claude 4.7 and later models any value below 1 returns HTTP 400 | A request that works on OpenAI returns HTTP 400 after a model change |
| *n* not supported | [Ollama](https://docs.ollama.com/api/openai-compatibility), Anthropic | Ollama does not support *n*, and Anthropic requires `n=1` | Code that expects several choices gets one |
| *strict* ignored | Anthropic | *strict* on function definitions is ignored | Tool arguments can fail the schema |
| Tool fields not supported | Ollama | *tool_choice*, *logit_bias*, *user* and logprobs are not supported | A tool call that *tool_choice* should force does not happen |
| Tool calling needs server flags | [vLLM](https://docs.vllm.ai/en/latest/features/tool_calling.html) | `tool_choice="auto"` needs `--enable-auto-tool-choice` and `--tool-call-parser` at server start | Automatic tool calls work only after a restart with both flags |
| Usage chunk shape | [OpenRouter](https://openrouter.ai/docs/api-reference/overview) | The final usage chunk has a non-empty *choices* array, unlike OpenAI | Code that finds the usage chunk by its empty *choices* misses the token counts |
| Context size | Ollama | The API has no request field for it, so we set *num_ctx* in a Modelfile | Long prompts are cut to the model’s default context size |

**A stream loop that reads `chunk.choices[0]` on every chunk raises an *IndexError* on the final usage chunk from OpenAI, because the *choices* array of that chunk is empty.** We check that *choices* is not empty before reading it, and we read *usage* from whichever chunk carries it.

Function calling uses the same *tools* and *tool_calls* fields on Ollama, vLLM, Gemini, OpenRouter and Anthropic, but the model decides how well the tool choice works. The full request and response flow of a tool call is in [LLM function calling with a REST API](https://restfulapi.net/llm-function-calling-rest-api/).

![Table of documented differences. The Anthropic layer ignores most unsupported fields including response_format and strict, caps temperature at 1 and requires n to be 1, so the code gets HTTP 200 without a schema guarantee. Ollama does not support n, tool_choice, logit_bias and user, ignores the API key on a local server and sets the context size in a Modelfile. OpenRouter ignores parameters a model does not support and sends a final usage chunk with a non-empty choices array. vLLM ignores user, allows zero or one tool call when parallel_tool_calls is false and does not support suffix on /v1/completions. OpenAI sends the usage chunk with an empty choices array, so chunk.choices[0] raises IndexError.](../images/9712d2fb0f-openai-compatibility-differences.png)

Some compatibility problems return HTTP 200, so checking the status alone does not establish that a requested feature worked.

## 3. How Should a Compatible Server Report Errors?

An OpenAI-compatible server returns errors as JSON with one *error* object and a matching HTTP status code. The object has *message*, *type*, *param* and *code* fields, and the OpenAI documentation tells clients to [check the HTTP status and *error.code*](https://developers.openai.com/api/docs/guides/rate-limits) to tell a *slow_down* error (HTTP 429) apart from a *server_is_overloaded* error (HTTP 503).

```http
HTTP/1.1 404 Not Found
content-type: application/json

{"error":{"message":"The model 'no-such-model' does not exist","type":"invalid_request_error","param":"model","code":"model_not_found"}}
```

The status code matters more than the body, because the OpenAI Python SDK picks its exception class from the status code. A server that returns HTTP 200 with an error object can bypass the SDK’s HTTP error handling and break code that expects a normal completion. The SDK raises no exception and returns a *ChatCompletion* with *choices* set to *None*, so the app fails one line later.

| Status | SDK exception | Retried by the SDK |
| --- | --- | --- |
| HTTP 400 | *BadRequestError* | No |
| HTTP 401 | *AuthenticationError* | No |
| HTTP 403 | *PermissionDeniedError* | No |
| HTTP 404 | *NotFoundError* | No |
| HTTP 409 | *ConflictError* | Yes |
| HTTP 422 | *UnprocessableEntityError* | No |
| HTTP 429 | *RateLimitError* | Yes |
| HTTP 500 and higher | *InternalServerError* | Yes |

The SDK retries connection errors, HTTP 408, HTTP 409, HTTP 429 and HTTP 500 or higher two times by default with a short exponential backoff, and `max_retries` in the client constructor changes the count. When the response has a *Retry-After* header, the SDK waits for those seconds before the retry (the run in [Section 5](#5-openai-compatible-api-example-in-python) waits 10 seconds), so a server that sends [HTTP 429 Too Many Requests](https://restfulapi.net/http-status-429-too-many-requests/) with *Retry-After* controls how long the client waits. In openai 3.28.0, the SDK honors *Retry-After* values up to 120 seconds and raises *RateLimitError* without a retry when the value is larger. Limits counted in tokens and the *x-ratelimit-** headers are covered in [token-based rate limiting for LLM APIs](https://restfulapi.net/token-based-rate-limiting-llm-apis/).

![Flow from a server response with HTTP 429, Retry-After 10, x-ratelimit-remaining-requests 0 and an error object with message, type, param and code, to the SDK class picked by status, 400 BadRequestError, 401 AuthenticationError, 404 NotFoundError, 429 RateLimitError and 5xx InternalServerError, to the retry rule, where 408, 409, 429, 5xx and connection errors are retried two times by default and other statuses raise at once. Example runs show HTTP 429 on request 11, RateLimitError with max_retries 0, a successful retry after 10 seconds with default retries, and an HTTP 200 error body that gives choices None and a TypeError later.](../images/1490b0714c-openai-sdk-error-handling.png)

The SDK decides between an exception and a retry from the HTTP status code, so a compatible server must send the right status.

**Return HTTP 400 for a parameter the server cannot honor instead of ignoring the parameter.** A clear error costs the client one fix during development, while an ignored parameter costs a bug in production.

## 4. How Does Streaming Work in a Compatible API?

A streamed chat completion is a [server-sent events](https://restfulapi.net/streaming-llm-responses-server-sent-events/) response with the content type *text/event-stream*. Each event is one `data:` line with a *chat.completion.chunk* object, the text arrives in *choices[0].delta.content*, a final chunk with an empty *delta* carries the *finish_reason*, and the stream ends with the line `data: [DONE]`.

The following example is the stream from the example server for the message “hi” with *include_usage* set, shortened to the *object*, *choices* and *usage* fields.

```text
data: {"object": "chat.completion.chunk", "choices": [{"index": 0, "delta": {"role": "assistant", "content": ""}, "finish_reason": null}], "usage": null}
data: {"object": "chat.completion.chunk", "choices": [{"index": 0, "delta": {"content": "You "}, "finish_reason": null}], "usage": null}
data: {"object": "chat.completion.chunk", "choices": [{"index": 0, "delta": {"content": "said: "}, "finish_reason": null}], "usage": null}
data: {"object": "chat.completion.chunk", "choices": [{"index": 0, "delta": {"content": "HI"}, "finish_reason": null}], "usage": null}
data: {"object": "chat.completion.chunk", "choices": [{"index": 0, "delta": {}, "finish_reason": "stop"}], "usage": null}
data: {"object": "chat.completion.chunk", "choices": [], "usage": {"prompt_tokens": 1, "completion_tokens": 3, "total_tokens": 4}}
data: [DONE]
```

We can see the OpenAI shape of the usage chunk, with an empty *choices* array and the token counts for the whole request. If the client disconnects early, the usage chunk never arrives, so a server that bills by tokens counts the tokens on its own side as well.

## 5. OpenAI-Compatible API Example in Python

The following example builds a small OpenAI-compatible server for the Chat Completions API and a checker that tests any server with the official OpenAI Python SDK. The server’s “model” repeats the last user message in upper case, so the output is predictable. The full code is in the [openai-compatible-api-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/openai-compatible-api-example).

We used Python 3.13, FastAPI 0.143.0, Uvicorn 0.54.0 and the openai package 3.28.0.

| File | What it does |
| --- | --- |
| *server.py* | A FastAPI server (the strict server) with *GET /v1/models*, *GET /v1/models/{model}* and *POST /v1/chat/completions*, OpenAI error bodies, a rate limit of 10 requests per 10 seconds per key, and streaming with *include_usage*. With *LENIENT=1* (the lenient server), the server ignores *n* instead of rejecting it. |
| *check_compat.py* | Nine checks with the official SDK, from the model list to the retry after HTTP 429. Reads *OPENAI_BASE_URL*, *OPENAI_API_KEY*, *MODEL* and the optional *BURST_KEY*. |
| *switch_demo.py* | Creates clients for OpenAI, Ollama and the example server, and calls the example server. |
| *wire.sh* | Raw curl calls that print the model list, an error response and a stream. |
| *run_demo.sh* | Starts a strict server on port 8000 and a lenient server on port 8001, then runs the checks and *wire.sh*. |
| *OUTPUTS.txt* | The output of a real run. |

### 5.1. Key Code of the Compatible Server

One helper builds every error, so all errors share the OpenAI shape and a correct status code.

```python
def error(status: int, message: str, error_type: str, code: str | None = None,
          param: str | None = None, headers: dict | None = None) -> JSONResponse:
    body = {"error": {"message": message, "type": error_type, "param": param, "code": code}}
    return JSONResponse(body, status_code=status, headers=headers)
```

The rate limiter counts requests per API key in a 10-second window. When the window is full, the server returns HTTP 429 with *Retry-After* set to the seconds left in the window.

```python
if used >= WINDOW_REQUESTS:
    headers["x-ratelimit-remaining-requests"] = "0"
    headers["Retry-After"] = str(math.ceil(reset))
    return headers, error(429, "Rate limit reached for requests.", "rate_limit_error", "rate_limit_exceeded",
                          headers=headers)
```

The stream generator sends the role chunk, one chunk per word, the *finish_reason* chunk, the usage chunk with an empty *choices* array when the client asked for usage, and `data: [DONE]`.

```python
def events():
    yield chunk([{"index": 0, "delta": {"role": "assistant", "content": ""}, "finish_reason": None}])
    words = answer.split(" ")
    for i, word in enumerate(words):
        piece = word if i == len(words) - 1 else word + " "
        yield chunk([{"index": 0, "delta": {"content": piece}, "finish_reason": None}])
    yield chunk([{"index": 0, "delta": {}, "finish_reason": "stop"}])
    if include_usage:
        yield chunk([], usage)  # OpenAI sends usage in an extra chunk with an empty choices array
    yield "data: [DONE]\n\n"
```

### 5.2. Key Code in the Checker

Each check calls the server through the SDK and reports *PASS*, *WARN* or *FAIL*. The check for unsupported parameters sends *n=2* and accepts either an HTTP 400 or a response, but it warns when the server ignores the parameter.

Run the checker with the same model, SDK version and request options that the application will use. A passing text request does not test strict JSON, parallel tool calls, images, reasoning settings or streaming cancellation. Add focused cases for each feature your application depends on.

Keep a separate assertion for each result contract. For tools, check the name, argument JSON and matching call IDs. For structured output, validate the schema and values. For streams, accept empty *choices* arrays on usage chunks and distinguish a finished answer from a disconnected stream.

```python
@check("unsupported n=2 is reported")
def unsupported_param():
    try:
        completion = client.chat.completions.create(model=MODEL, n=2, messages=[{"role": "user", "content": "hi"}])
    except openai.BadRequestError as exc:
        return "PASS", f"BadRequestError, param={exc.param}, message={exc.body['message']!r}"
    return "WARN", f"accepted and returned {len(completion.choices)} choice(s), the parameter was ignored"
```

### 5.3. How to Run the Checker Against Both Servers

The script *run_demo.sh* starts both servers, runs the checker against each one, and stops the servers. On Windows, run the commands in Git Bash or WSL, because the scripts are Bash scripts.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/openai-compatible-api-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
./run_demo.sh
```

The checker prints the following output for the strict server. Notice the HTTP 429 line, where the SDK waited for the 10 seconds from *Retry-After* and the retried request succeeded without any retry code in the checker.

```text
Checking http://127.0.0.1:8000/v1 with model echo-1

PASS  GET /models lists the model        2 models: echo-1, echo-1-mini
PASS  POST /chat/completions             finish_reason=stop, total_tokens=4
PASS  stream returns text chunks         5 chunks, text='You said: HELLO'
PASS  raw stream ends with data: [DONE]  Content-Type=text/event-stream, last line='data: [DONE]'
PASS  stream_options.include_usage       usage in last chunk, empty choices (OpenAI shape), total_tokens=4
PASS  unknown model returns 404          NotFoundError, code=model_not_found, param=model
PASS  bad API key returns 401            AuthenticationError, code=invalid_api_key
PASS  unsupported n=2 is reported        BadRequestError, param=n, message='This server supports only n=1.'
PASS  429 has Retry-After, SDK retries   Retry-After=10, remaining=0, retried call succeeded after 10s

9 passed, 0 warnings, 0 failed, 0 skipped
```

The lenient server returns HTTP 200 for *n=2* with one choice, so the checker reports a warning. The SDK raises no error, and only the number of choices shows that the server ignored the parameter.

```text
WARN  unsupported n=2 is reported        accepted and returned 1 choice(s), the parameter was ignored

8 passed, 1 warnings, 0 failed, 0 skipped
```

### 5.4. How to Check Another Server

The checker reads the server address, the key and the model from environment variables, so the same script tests any provider with `python3 check_compat.py`.

- *OPENAI_BASE_URL* holds the base URL, for example `http://localhost:11434/v1` for a local Ollama server.

- *OPENAI_API_KEY* holds the key. A local Ollama server accepts any value, so the API key check reports a warning there.

- *MODEL* holds a model id the server offers, for example a model we pulled with Ollama.

- *BURST_KEY* is optional and holds a second valid key. The rate limit check runs only when it is set, because the check sends up to 21 requests, which costs money on a paid API.

## 6. Conclusion

An OpenAI-compatible API copies the OpenAI wire format, so OpenAI SDKs and tools work after a change of base URL, API key and model name. Compatibility covers the request and response shape, not every parameter, so we test the parameters and response details our app depends on before we switch providers. When we build a compatible server, we return OpenAI error bodies with correct status codes, send *Retry-After* on HTTP 429, end streams with `data: [DONE]`, and reject parameters we cannot honor.

## 7. References

- [OpenAI API reference, Chat Completions](https://developers.openai.com/api/reference/resources/chat)

- [OpenAI API reference, Models](https://developers.openai.com/api/reference/resources/models)

- [OpenAI, Rate limits](https://developers.openai.com/api/docs/guides/rate-limits)

- [OpenAI, Error codes](https://developers.openai.com/api/docs/guides/error-codes)

- [OpenAI Python library on PyPI](https://pypi.org/project/openai/)

- [Ollama, OpenAI compatibility](https://docs.ollama.com/api/openai-compatibility)

- [vLLM, Online serving](https://docs.vllm.ai/en/latest/serving/online_serving/)

- [Gemini API, OpenAI compatibility](https://ai.google.dev/gemini-api/docs/openai)

- [Anthropic, OpenAI SDK compatibility](https://docs.anthropic.com/en/api/openai-sdk)

- [OpenRouter, API reference overview](https://openrouter.ai/docs/api-reference/overview)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/openai-compatible-api-example)
