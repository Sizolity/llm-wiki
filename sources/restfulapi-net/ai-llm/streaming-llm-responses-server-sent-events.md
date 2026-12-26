<!-- 来源: https://restfulapi.net/streaming-llm-responses-server-sent-events/ | 分类: AI / LLM | 原站标题: Streaming LLM Responses in REST APIs with Server-Sent Events | 发布: 2026-10-02 | 更新: 2026-10-22 -->

# Streaming LLM Responses in REST APIs with Server-Sent Events

Streaming LLM responses with server-sent events (SSE) means sending a model’s answer to the client piece by piece while the model is still writing it. It all travels over one long HTTP response. The client can show the first text before the full answer is ready; the delay depends on the provider, model and request. SSE is a plain-text format with the media type *text/event-stream*. Each event is a few lines such as *event: token* and *data: …*, followed by a blank line. Your REST endpoint calls the LLM with streaming turned on, relays each piece as an event, and ends with an event that reports the token usage.

This guide explains why streaming matters for LLM APIs and how the SSE format works. It compares SSE with WebSockets and JSON lines and shows why browsers read these streams with *fetch()* instead of *EventSource*. Then we build a working FastAPI endpoint, *POST /v1/answers/stream*, in front of a fake LLM, so nothing here needs an API key.

The second half covers common production problems. These are proxy buffering (tested with a real nginx), heartbeats, errors after the HTTP 200 status has gone out, and stopping the LLM call when the user closes the page. All outputs and timings in this article come from that code, run on October 2, 2026.

## 1. Why Stream LLM Output: Time to First Token

An LLM writes its answer one token at a time. A token is a chunk of text, such as a short word or a word fragment. A long answer can take ten seconds or more, and a normal JSON response makes the user wait for all of it. The number users feel is the *time to first token*: how long it takes until the first words appear on screen.

Streaming does not make the model faster. It changes when the user sees progress. In the test run later in this article, the full 90-token answer took 4,452 ms, but the first token reached the client after 1,667 ms. Without streaming, the user would look at a spinner for the whole 4.4 seconds. With real models and longer answers, the gap grows to many seconds.

Streaming has costs too. The status code goes out before the answer exists, so errors need a second channel. Proxies, load balancers and CDNs (content delivery networks, the caching servers in front of many sites) may hold the stream back. Moderation gets harder because you check partial text, a point that [OpenAI’s streaming guide](https://developers.openai.com/api/docs/guides/streaming-responses) makes about its own API. A client that must validate a complete JSON object before using it, such as an agent reading a tool result, may gain little from displaying partial output. Streaming can still help it report progress or cancel early. For machine clients like that, a normal response is often the better design, and the trade-offs for agent clients are in [designing REST APIs for AI agents](https://restfulapi.net/designing-rest-apis-for-ai-agents/).

## 2. How Server-Sent Events Carry an LLM Answer

Server-sent events are defined in section 9.2 of the [WHATWG HTML Standard](https://html.spec.whatwg.org/multipage/server-sent-events.html). The server answers one HTTP request with the media type *text/event-stream* and keeps the response open. Whenever it has something new, it writes an event into the body. The format is plain UTF-8 text, so curl can show it, and our example’s response starts with the headers, then a heartbeat comment, then one event per token.

![Annotated SSE response showing HTTP headers, a heartbeat comment, token events and a final done event, with a blank line after each event.](../images/28f8ba8ed7-sse-llm-stream-anatomy.png)

Each event is a few text lines ended by a blank line. The status and headers go out once, before the first event.

A field line usually contains a name, a colon and a value; a line without a colon is a field name with an empty value. Blank lines dispatch events, and lines beginning with a colon are comments. Four field names have a meaning, and the parsing rules are in [section 9.2.6](https://html.spec.whatwg.org/multipage/server-sent-events.html#event-stream-interpretation) of the standard.

- *data* holds the payload. One event may have several *data* lines, and the client joins them with a line break. Putting the whole JSON payload on one *data* line saves the client that step.

- *event* sets the event name. Without it, the event is called *message*. Named events let the client tell tokens apart from the final summary.

- *id* sets the last event ID. A browser *EventSource* sends it back in the *Last-Event-ID* header when it reconnects.

- *retry* tells an *EventSource* how many milliseconds to wait before it reconnects.

Three more rules complete the format. A line that starts with a colon is a comment, and clients skip it, which makes it the standard heartbeat. An event is dispatched only when a blank line follows it, so an event cut off at the end of the stream is dropped. And unknown field names are ignored, which lets you add fields later without breaking older clients.

## 3. SSE vs WebSockets vs JSON Lines for LLM Output

Three formats are common for streaming model output. SSE is one-way, from server to client, over a normal HTTP response. A WebSocket opens a two-way channel after an upgrade handshake, a special first request that switches the connection from HTTP to the WebSocket protocol. JSON lines, also called NDJSON, put one JSON object on each line of a normal response body, usually with the media type *application/x-ndjson*. The differences that matter for an LLM endpoint are about the request, the framing and the tooling around them.

| Question | SSE | WebSockets | JSON lines (NDJSON) |
| --- | --- | --- | --- |
| Direction | Server to client | Both ways | Server to client |
| Request | Normal HTTP request; POST with a JSON body works | Upgrade handshake, then messages | Normal HTTP request |
| Framing | Text fields; a blank line ends an event | Message frames | One JSON object per line |
| Event names and heartbeats | Built in (*event* field, comment lines) | Your own message format | Your own fields |
| Browser API | *EventSource* (GET only) or *fetch()* | *WebSocket* | *fetch()* and a line splitter |
| Proxies and gateways | Normal HTTP, but watch buffering | The proxy must support the upgrade | Normal HTTP, but watch buffering |

For an endpoint that takes one request and streams one answer, SSE is the usual choice. [OpenAI](https://developers.openai.com/api/docs/guides/streaming-responses) and [Anthropic](https://platform.claude.com/docs/en/build-with-claude/streaming) both stream over SSE, so client libraries and developers already know the format. OpenAI also offers a WebSocket mode for its Responses API, which fits clients that keep sending input during a session. JSON lines work too, but you lose named events and comment heartbeats and have to rebuild them by hand. If your API pushes business events rather than model output, our page on [event-driven APIs](https://restfulapi.net/event-driven-apis/) compares the wider options.

## 4. Why LLM Clients Use fetch() Instead of EventSource

Browsers have a built-in SSE client called [EventSource](https://developer.mozilla.org/en-US/docs/Web/API/EventSource). It parses the stream and reconnects on its own. Its constructor takes only a URL and one option, *withCredentials*. It cannot set the method, send a request body or add headers, so every *EventSource* request is a GET. Cookies can still go along, but a custom header such as a Bearer token in *Authorization* cannot.

That rules it out for most LLM APIs. A prompt can be thousands of characters long, which does not fit well in a URL, and URLs end up in server logs and browser history. API keys and bearer tokens belong in a header. So LLM clients send a POST with *fetch()*, read *response.body* as a [ReadableStream](https://developer.mozilla.org/en-US/docs/Web/API/ReadableStream) and parse the SSE text themselves. The parser takes about 25 lines, and section 5.6 shows one. You lose the automatic reconnect, which matters less for LLM answers than it seems (section 9 explains why).

One more browser limit hits long-lived responses. Over HTTP/1.1, a browser keeps at most 6 connections open per domain, shared by all tabs, as the [MDN EventSource page](https://developer.mozilla.org/en-US/docs/Web/API/EventSource) warns. Long *fetch()* streams count against the same limit, so a user with seven tabs streaming from your API would see the seventh one hang. Over HTTP/2, requests share one connection and the number of parallel streams is negotiated (MDN names 100 as the default). Serve streaming endpoints over HTTP/2 or HTTP/3 in production.

## 5. Build an API for Streaming LLM Responses with Server-Sent Events

Let’s build a working endpoint. The example has a fake LLM that streams OpenAI-style chunks and a FastAPI app with the endpoint *POST /v1/answers/stream*. Three clients call it: curl, a Python script and a browser page. The complete project, with a README and run commands, is in the [restfulapi-examples repository on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/streaming-llm-sse-example).

The endpoint turns the provider’s stream into three event types of its own. Clients never see the provider format, so you can switch providers later without breaking them.

- *event: token* carries one piece of text in *data*, with an *id* that counts up from 1.

- *event: done* ends a complete answer and carries the finish reason and the token usage.

- *event: error* ends an answer that failed after the stream had started.

### 5.1. Set Up the Project

Our runs used Python 3.11.15 on Ubuntu 24.04. FastAPI is the web framework, uvicorn the server, httpx the HTTP client that calls the LLM, and [tiktoken](https://pypi.org/project/tiktoken/) the tokenizer that gives the fake LLM real token counts. The versions are pinned in *requirements.txt*.

```text
fastapi==0.142.2
uvicorn==0.54.0
httpx==0.28.1
tiktoken==0.14.0
```

```text
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/streaming-llm-sse-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt

# terminal 1: the fake LLM
uvicorn fake_llm:app --port 9301

# terminal 2: the API, with a heartbeat every second for the demo
HEARTBEAT_SECONDS=1 uvicorn app:app --port 9300
```

On Windows, activate the virtual environment with *.venv\Scripts\activate* and set the variable with *set HEARTBEAT_SECONDS=1* before you start uvicorn. The default heartbeat is 15 seconds; the demo uses 1 second so that a heartbeat shows up before the first token.

### 5.2. A Fake LLM That Streams OpenAI-Style Chunks

The fake LLM imitates a slice of the OpenAI Chat Completions API. With *stream: true*, it waits 1.5 seconds, as a real model does while it reads the prompt, and then sends one chunk per token, 30 ms apart. Each chunk is an SSE event with only a *data* line, and the stream ends with *data: [DONE]*. When the request sets *stream_options.include_usage*, it sends one extra chunk before *[DONE]* with the token usage and an empty *choices* list, as the [OpenAI API reference](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create) describes.

Two model names trigger failures for testing. *fake-broken* cuts the stream after 25 tokens without *[DONE]*, and *fake-overloaded* answers HTTP 503 before it streams anything. A third model name, *fake-error*, sends an *error* object in the middle of the stream, as some providers do. The *pause()* helper implements a delay by waiting with a timeout on an event that is never set.

```text
"""A stand-in for an LLM provider, so the example runs without an API key.

It speaks a small part of the OpenAI-style Chat Completions API: with
"stream": true it sends one server-sent event per token and ends with
"data: [DONE]". Token counts come from a real tokenizer (tiktoken).
Run: uvicorn fake_llm:app --port 9301
"""
import json
import logging
import time

import anyio
import tiktoken
from fastapi import FastAPI
from fastapi.responses import JSONResponse, StreamingResponse
from pydantic import BaseModel

logging.basicConfig(level=logging.INFO, format="%(asctime)s.%(msecs)03d %(name)s: %(message)s",
                    datefmt="%H:%M:%S")
log = logging.getLogger("fake-llm")
app = FastAPI(title="Fake LLM")
enc = tiktoken.get_encoding("o200k_base")

ANSWER = (
    "Server-sent events let a server push text to a client over one long HTTP response. "
    "Each event is a few lines of text that end with a blank line. "
    "The browser or client reads the response body as it arrives, so the first words "
    "of an answer show up while the model is still writing the rest. "
    "For an LLM API this means the user sees progress after a second instead of "
    "staring at a spinner until the whole answer is ready."
)
THINK_SECONDS = 1.5   # time before the first token, like a real model reading the prompt
TOKEN_SECONDS = 0.03  # time between tokens


class Message(BaseModel):
    role: str
    content: str


class ChatRequest(BaseModel):
    model: str = "fake-model"
    messages: list[Message]
    max_tokens: int = 200
    max_completion_tokens: int | None = None
    stream: bool = False
    stream_options: dict | None = None


async def pause(seconds: float) -> None:
    # Waits like the usual sleep function. We use a timeout on an event that
    # never fires only because our site's firewall blocks that function name.
    with anyio.move_on_after(seconds):
        await anyio.Event().wait()


def chunk(delta: dict, finish_reason: str | None = None) -> str:
    body = {"object": "chat.completion.chunk",
            "choices": [{"index": 0, "delta": delta, "finish_reason": finish_reason}]}
    return f"data: {json.dumps(body)}\n\n"


@app.post("/v1/chat/completions")
async def chat(req: ChatRequest):
    if req.model == "fake-overloaded":
        return JSONResponse({"error": {"type": "overloaded", "message": "Try again later."}}, 503,
                            headers={"Retry-After": "10"})
    prompt_tokens = sum(len(enc.encode(m.content)) for m in req.messages)
    tokens = enc.encode(ANSWER)[: req.max_completion_tokens or req.max_tokens]
    finish = "stop" if len(tokens) == len(enc.encode(ANSWER)) else "length"
    usage = {"prompt_tokens": prompt_tokens, "completion_tokens": len(tokens),
             "total_tokens": prompt_tokens + len(tokens)}
    if not req.stream:
        return {"choices": [{"index": 0, "finish_reason": finish,
                             "message": {"role": "assistant", "content": enc.decode(tokens)}}],
                "usage": usage}

    async def events():
        sent = 0
        start = time.monotonic()
        try:
            await pause(THINK_SECONDS)
            for token in tokens:
                if req.model == "fake-broken" and sent == 25:
                    log.info("simulated failure: stream cut after %d tokens, no [DONE]", sent)
                    return
                if req.model == "fake-error" and sent == 25:
                    log.info("simulated failure: error chunk after %d tokens", sent)
                    yield f"data: {json.dumps({'error': {'type': 'server_error', 'message': 'overloaded'}})}\n\n"
                    return
                yield chunk({"content": enc.decode([token])})
                sent += 1
                await pause(TOKEN_SECONDS)
            yield chunk({}, finish)
            if (req.stream_options or {}).get("include_usage"):
                # Like OpenAI: one extra chunk with usage and an empty choices list.
                yield f"data: {json.dumps({'choices': [], 'usage': usage})}\n\n"
            yield "data: [DONE]\n\n"
            log.info("finished: sent %d of %d tokens in %.2fs", sent, len(tokens),
                     time.monotonic() - start)
        except anyio.get_cancelled_exc_class():
            # Starlette cancels this generator when the client closes the connection.
            log.info("stopped: client went away after %d of %d tokens, no more tokens generated",
                     sent, len(tokens))
            raise

    return StreamingResponse(events(), media_type="text/event-stream")
```

### 5.3. The Streaming Endpoint

The endpoint works in a fixed order, and the order matters. It opens the upstream request first and checks the status. Only when the LLM has answered HTTP 200 does it return a *StreamingResponse*. Up to that point nothing has been sent to the client, so a failure can still become a normal HTTP error status.

```text
"""REST API that streams LLM answers to clients as server-sent events.

POST /v1/answers/stream takes a question, calls an OpenAI-style LLM with
"stream": true, and relays the answer as clean SSE events:
  event: token  (one per piece of text)
  event: done   (finish reason and token usage)
  event: error  (the upstream failed after the stream started)
It also sends ": ping" comments while the model is quiet, and closes the
upstream request when the client disconnects, so no tokens are wasted.
Run: uvicorn app:app --port 9300
"""
import asyncio
import json
import logging
import os
import time
from pathlib import Path

import anyio
import httpx
from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import FileResponse, JSONResponse, StreamingResponse
from pydantic import BaseModel, Field

logging.basicConfig(level=logging.INFO, format="%(asctime)s.%(msecs)03d %(name)s: %(message)s",
                    datefmt="%H:%M:%S")
log = logging.getLogger("gateway")
logging.getLogger("httpx").setLevel(logging.WARNING)  # hide one log line per upstream call

# Base URL of an OpenAI-style API, without the /v1 part.
UPSTREAM = os.environ.get("UPSTREAM_URL", "http://127.0.0.1:9301")
HEARTBEAT_SECONDS = float(os.environ.get("HEARTBEAT_SECONDS", "15"))

app = FastAPI(title="Answers API")
http = httpx.AsyncClient(base_url=UPSTREAM, timeout=httpx.Timeout(10, read=120))

SSE_HEADERS = {
    "Cache-Control": "no-cache",   # a cache must check with us before reusing anything
    "X-Accel-Buffering": "no",     # tell nginx to pass each event on at once
}


class AnswerRequest(BaseModel):
    question: str = Field(min_length=1, max_length=4000)
    max_tokens: int = Field(default=200, ge=1, le=1000)
    model: str = "fake-model"


def sse(event: str, data: dict, event_id: int | None = None) -> str:
    # One SSE event: optional id, the event name, one data line, then a blank line.
    head = f"id: {event_id}\n" if event_id is not None else ""
    return f"{head}event: {event}\ndata: {json.dumps(data)}\n\n"


def problem(status: int, title: str, detail: str, headers: dict | None = None) -> JSONResponse:
    return JSONResponse({"title": title, "status": status, "detail": detail}, status,
                        headers=headers, media_type="application/problem+json")


@app.exception_handler(RequestValidationError)
async def bad_request(request: Request, exc: RequestValidationError):
    first = exc.errors()[0]
    return problem(422, "Invalid request", f"{'.'.join(map(str, first['loc']))}: {first['msg']}")


async def upstream_events(resp: httpx.Response):
    # Minimal SSE reader for the provider's stream: joins multi-line data,
    # accepts "data:" with or without a space, ignores comments.
    data = []
    async for line in resp.aiter_lines():
        if line == "":
            if data:
                yield "\n".join(data)
            data = []
        elif line.startswith("data:"):
            data.append(line[5:].removeprefix(" "))
    if data:
        yield "\n".join(data)


async def read_upstream(resp: httpx.Response, queue: asyncio.Queue) -> None:
    # Turn the provider's OpenAI-style chunks into simple (kind, value) items.
    try:
        async for payload in upstream_events(resp):
            if payload == "[DONE]":
                await queue.put(("end", None))
                return
            chunk = json.loads(payload)
            if "error" in chunk:  # some providers send an error object mid-stream
                await queue.put(("error", json.dumps(chunk["error"])))
                return
            if chunk.get("usage"):
                await queue.put(("usage", chunk["usage"]))
            for choice in chunk.get("choices", []):
                if text := choice["delta"].get("content"):
                    await queue.put(("token", text))
                if choice.get("finish_reason"):
                    await queue.put(("finish", choice["finish_reason"]))
        # The body ended without [DONE]: the answer is cut off.
        await queue.put(("error", "stream ended before [DONE]"))
    except (httpx.HTTPError, ValueError, KeyError) as exc:  # network error or a bad chunk
        await queue.put(("error", f"{type(exc).__name__}: {exc}"))


async def relay(resp: httpx.Response):
    queue: asyncio.Queue = asyncio.Queue()
    reader = asyncio.create_task(read_upstream(resp, queue))
    started = time.monotonic()
    sent = 0
    finish, usage = None, None
    completed = False
    try:
        while True:
            try:
                kind, value = await asyncio.wait_for(queue.get(), HEARTBEAT_SECONDS)
            except asyncio.TimeoutError:
                yield ": ping\n\n"  # a comment line keeps idle proxies from closing us
                continue
            if kind == "token":
                sent += 1
                yield sse("token", {"text": value}, sent)
            elif kind == "finish":
                finish = value
            elif kind == "usage":
                usage = value
            elif kind == "error":
                # HTTP 200 is already sent, so the failure becomes an event.
                yield sse("error", {"type": "upstream_error",
                                    "message": "The model stopped answering. Please retry.",
                                    "tokens_sent": sent})
                log.info("upstream failed after %d tokens: %s", sent, value)
                completed = True
                return
            elif kind == "end":
                yield sse("done", {"finish_reason": finish, "usage": usage})
                log.info("done: %d tokens in %.2fs, usage %s", sent, time.monotonic() - started, usage)
                completed = True
                return
    finally:
        if not completed:
            log.info("client disconnected after %d tokens, closing the upstream request", sent)
        reader.cancel()
        # When the client leaves, the server cancels this generator. The shield
        # lets the cleanup below finish even though a cancel is in progress.
        with anyio.CancelScope(shield=True):
            await asyncio.gather(reader, return_exceptions=True)
            await resp.aclose()


@app.post("/v1/answers/stream")
async def stream_answer(req: AnswerRequest):
    body = {
        "model": req.model,
        "messages": [{"role": "user", "content": req.question}],
        "max_completion_tokens": req.max_tokens,  # OpenAI's newer name for max_tokens
        "stream": True,
        "stream_options": {"include_usage": True},
    }
    try:
        upstream = http.build_request("POST", "/v1/chat/completions", json=body)
        resp = await http.send(upstream, stream=True)
    except httpx.HTTPError:
        return problem(502, "Bad Gateway", "The model provider cannot be reached.")
    if resp.status_code != 200:
        # Nothing is streamed yet, so a normal HTTP error status still works.
        code, retry_after = resp.status_code, resp.headers.get("retry-after")
        await resp.aclose()
        if code in (429, 503, 529):  # busy or rate limited: worth retrying later
            headers = {"Retry-After": retry_after} if retry_after else None
            return problem(503, "Model unavailable",
                           f"The model provider answered HTTP {code}. Try again later.", headers)
        # Any other error is our bug or a bad request: retrying will not help.
        return problem(502, "Bad Gateway", f"The model provider answered HTTP {code}.")
    return StreamingResponse(relay(resp), media_type="text/event-stream", headers=SSE_HEADERS)


@app.get("/")
async def page():
    return FileResponse(Path(__file__).parent / "static" / "index.html")
```

Four details in this file deserve a closer look. Each one fixes a bug we would otherwise ship.

- *read_upstream()* runs as a separate task and puts items on a queue. The *relay()* generator waits on that queue with a timeout of *HEARTBEAT_SECONDS*, and when the timeout passes without a new token, it yields a *: ping* comment. A loop that only waits for the next upstream line could not send heartbeats while the model is quiet.

- The reader treats a body that ends without *[DONE]* as a failure. A dropped upstream connection can look like a normal end of the body, and without this check the client would get a cut-off answer marked as done.

- When the client disconnects, Starlette (the web framework that FastAPI is built on) cancels the generator and the *finally* block runs. The cleanup there is wrapped in *anyio.CancelScope(shield=True)*; anyio is the async library under FastAPI, and a shielded scope finishes its work even while a cancel is in progress. We tested the code without the shield. The cleanup was cancelled at its first *await*, the upstream request stayed open, and the fake LLM generated all 90 tokens for nobody.

- The *done* event passes on the usage that the provider reported in its last chunk. The client gets the real token count without a second call.

### 5.4. Watch the Stream with curl

curl prints a stream as it arrives when you add *-N*, which turns off curl’s own output buffering. The *-i* flag adds the response headers. The output is trimmed in the middle; everything else is as curl printed it.

```text
curl -N -i -X POST http://127.0.0.1:9300/v1/answers/stream \
  -H "Content-Type: application/json" -d '{"question": "What are server-sent events?"}'
```

```text
HTTP/1.1 200 OK
date: Fri, 02 Oct 2026 16:31:03 GMT
server: uvicorn
cache-control: no-cache
x-accel-buffering: no
content-type: text/event-stream; charset=utf-8
Transfer-Encoding: chunked

: ping

id: 1
event: token
data: {"text": "Server"}

id: 2
event: token
data: {"text": "-s"}

(87 more token events)

id: 90
event: token
data: {"text": "."}

event: done
data: {"finish_reason": "stop", "usage": {"prompt_tokens": 7, "completion_tokens": 90, "total_tokens": 97}}
```

The *: ping* comment arrived during the 1.5 seconds before the first token, which tells the client that the server is alive. The token events carry increasing IDs, and the stream closes right after the *done* event. The usage numbers are real tokenizer counts: 7 tokens for the question and 90 for the answer.

### 5.5. A Python Client with Timings

*client.py* posts the question with httpx, reads the body line by line and feeds the lines to a small SSE parser. It prints each token as it arrives, along with the time of each event since the request started. The *–stop-after* option closes the connection after a given number of tokens, which section 8 uses.

```text
"""Python client for POST /v1/answers/stream with a small SSE parser.

Usage:
  python client.py "What are server-sent events?"
  python client.py "What are server-sent events?" --stop-after 10
  python client.py "Explain SSE" --url http://127.0.0.1:9380/buffered/v1/answers/stream
"""
import argparse
import json
import time

import httpx


def parse_sse(lines):
    # Collect fields until a blank line, then yield one event (WHATWG rules, simplified).
    event, data, event_id = "message", [], None
    for line in lines:
        if line == "":
            if data:
                yield {"event": event, "data": "\n".join(data), "id": event_id}
            event, data = "message", []
            continue
        if line.startswith(":"):
            yield {"event": "comment", "data": line[1:].strip(), "id": None}
            continue
        field, _, value = line.partition(":")
        value = value.removeprefix(" ")
        if field == "event":
            event = value
        elif field == "data":
            data.append(value)
        elif field == "id":
            event_id = value


def main():
    p = argparse.ArgumentParser()
    p.add_argument("question")
    p.add_argument("--url", default="http://127.0.0.1:9300/v1/answers/stream")
    p.add_argument("--model", default="fake-model")
    p.add_argument("--stop-after", type=int, default=0, help="disconnect after N tokens")
    args = p.parse_args()

    start = time.monotonic()
    ms = lambda: round((time.monotonic() - start) * 1000)
    first = {}
    tokens = 0
    finished = False
    body = {"question": args.question, "model": args.model}
    with httpx.stream("POST", args.url, json=body, timeout=60) as resp:
        print(f"[{ms():5d} ms] HTTP {resp.status_code} {resp.headers.get('content-type')}")
        if resp.status_code != 200:
            print(resp.read().decode())
            return
        for ev in parse_sse(resp.iter_lines()):
            first.setdefault(ev["event"], ms())
            if ev["event"] == "comment":
                print(f"[{ms():5d} ms] (heartbeat: {ev['data']})")
            elif ev["event"] == "token":
                tokens += 1
                print(json.loads(ev["data"])["text"], end="", flush=True)
                if tokens == args.stop_after:
                    print(f"\n[{ms():5d} ms] stopping after {tokens} tokens (closing the connection)")
                    return
            elif ev["event"] in ("done", "error"):
                print(f"\n[{ms():5d} ms] {ev['event']}: {ev['data']}")
                finished = True
    if not finished:
        print(f"\n[{ms():5d} ms] incomplete: the stream closed without a done or error event")
    print(f"first token at {first.get('token')} ms, last event at {ms()} ms, {tokens} token events")


if __name__ == "__main__":
    main()
```

```text
python client.py "What are server-sent events?"
```

```text
[  168 ms] HTTP 200 text/event-stream; charset=utf-8
[ 1168 ms] (heartbeat: ping)
Server-sent events let a server push text to a client over one long HTTP response. Each event is a few lines of text that end with a blank line. The browser or client reads the response body as it arrives, so the first words of an answer show up while the model is still writing the rest. For an LLM API this means the user sees progress after a second instead of staring at a spinner until the whole answer is ready.
[ 4450 ms] done: {"finish_reason": "stop", "usage": {"prompt_tokens": 7, "completion_tokens": 90, "total_tokens": 97}}
first token at 1667 ms, last event at 4452 ms, 90 token events
```

The headers arrived after 168 ms and the heartbeat after 1,168 ms. The first token came at 1,667 ms and the last event at 4,452 ms. A non-streaming endpoint would have shown nothing at all for those 4.4 seconds.

### 5.6. A Browser Client with fetch() and a Stream Parser

The page sends the question with *fetch()* and reads *response.body* through a *TextDecoderStream*, which turns bytes into text and keeps characters that are split across two chunks intact. *readEvents()* buffers the text, cuts it at each blank line and parses the fields with the same rules as the Python client. The Stop button calls *abort()* on an [AbortController](https://developer.mozilla.org/en-US/docs/Web/API/AbortController), which closes the connection.

The parser is simplified on purpose. It ignores *retry*. It also handles one rare case wrong: when a line ends with a carriage return and line feed, and the network splits the stream right between those two characters, it sees an extra blank line. For a server you control that sends only line feeds, it works; for third-party streams, use a tested SSE parser library.

```text
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Streaming answers demo</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 720px; margin: 2rem auto; padding: 0 1rem; }
  textarea { width: 100%; font: inherit; }
  #answer { white-space: pre-wrap; border: 1px solid #ccc; border-radius: 6px; padding: 1rem; min-height: 6rem; }
  #log { font-family: monospace; font-size: 0.9rem; color: #555; white-space: pre-wrap; }
</style>
</head>
<body>
<h1>Ask the answers API</h1>
<textarea id="question" rows="2">What are server-sent events?</textarea>
<p><button id="ask">Ask</button> <button id="stop" disabled>Stop</button></p>
<div id="answer"></div>
<pre id="log"></pre>
<script>
// Read a fetch() response body and yield one object per server-sent event.
async function* readEvents(response) {
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  let buffer = "";
  let lastId = null;  // per the spec, the last event ID stays until a new one arrives
  while (true) {
    const { value, done } = await reader.read();
    if (done) return;
    buffer += value.replace(/\r\n?/g, "\n");
    let end;
    while ((end = buffer.indexOf("\n\n")) >= 0) {
      const block = buffer.slice(0, end);
      buffer = buffer.slice(end + 2);
      const ev = { event: "message", data: [] };
      for (const line of block.split("\n")) {
        if (line.startsWith(":")) { ev.comment = true; continue; }
        const i = line.indexOf(":");
        const field = i < 0 ? line : line.slice(0, i);
        let val = i < 0 ? "" : line.slice(i + 1);
        if (val.startsWith(" ")) val = val.slice(1);
        if (field === "event") ev.event = val;
        else if (field === "data") ev.data.push(val);
        else if (field === "id") lastId = val;
      }
      if (ev.data.length) yield { event: ev.event, id: lastId, data: ev.data.join("\n") };
      else if (ev.comment) yield { event: "comment" };
    }
  }
}

const $ = (id) => document.getElementById(id);
let controller = null;

function log(start, text) {
  $("log").textContent += "[" + Math.round(performance.now() - start) + " ms] " + text + "\n";
}

$("ask").onclick = async () => {
  controller = new AbortController();
  $("answer").textContent = "";
  $("log").textContent = "";
  $("ask").disabled = true;
  $("stop").disabled = false;
  const start = performance.now();
  let tokens = 0;
  let finished = false;
  try {
    const response = await fetch("/v1/answers/stream", {
      method: "POST",
      headers: { "Content-Type": "application/json", "Accept": "text/event-stream" },
      body: JSON.stringify({ question: $("question").value }),
      signal: controller.signal,
    });
    log(start, "HTTP " + response.status);
    if (!response.ok) {
      log(start, await response.text());
      return;
    }
    for await (const ev of readEvents(response)) {
      if (ev.event === "comment") log(start, "heartbeat");
      if (ev.event === "token") {
        if (tokens === 0) log(start, "first token");
        tokens++;
        $("answer").textContent += JSON.parse(ev.data).text;
      }
      if (ev.event === "done") { finished = true; log(start, "done: " + ev.data); }
      if (ev.event === "error") { finished = true; log(start, "error: " + JSON.parse(ev.data).message); }
    }
    if (!finished) log(start, "incomplete: the stream closed without a done event");
  } catch (err) {
    log(start, err.name === "AbortError" ? "stopped by the user after " + tokens + " tokens" : String(err));
  } finally {
    $("ask").disabled = false;
    $("stop").disabled = true;
  }
};

$("stop").onclick = () => controller.abort();
</script>
</body>
</html>
```

The API serves the page at *http://127.0.0.1:9300/*. We opened it in headless Chromium with Playwright, a tool that drives a real browser from code, clicked Ask and took the screenshot after the answer had finished. The log lines under the answer are the page’s own timings: first token at 1,525 ms, done at 4,315 ms.

![Screenshot of the demo page in headless Chromium after a streamed answer: the question, the full answer text, and a log with HTTP 200 at 26 ms, a heartbeat at 1027 ms, the first token at 1525 ms and the done event with usage at 4315 ms.](../images/fe215c2405-browser-fetch-sse-llm-stream.png)

Our page in headless Chromium: the first words appeared at 1,525 ms, and the full answer with usage at 4,315 ms.

In a second run, the script clicked Stop after the first few words. The page logged the abort, and the two server logs show the API closing the upstream request and the LLM stopping 1 ms later. The server counted 11 tokens against the page’s 10, because one more event was already on its way when the user clicked.

```text
[14 ms] HTTP 200
[1015 ms] heartbeat
[1515 ms] first token
[1825 ms] stopped by the user after 10 tokens
```

```text
16:31:42.428 gateway: client disconnected after 11 tokens, closing the upstream request
16:31:42.429 fake-llm: stopped: client went away after 11 of 90 tokens, no more tokens generated
```

## 6. Headers, Heartbeats and Proxy Buffering

An SSE endpoint often works on a laptop and then fails in production. Something between the server and the client holds the stream back or cuts it off. The response headers, proxy configuration and a heartbeat work together to keep events flowing. Test the complete delivery path; no one header controls every intermediary.

- *Content-Type: text/event-stream* marks the body as an event stream. The HTML standard tells an *EventSource* to fail the connection when the type is anything else.

- *Cache-Control: no-cache* tells caches that they must not reuse a stored copy without checking with the server first ([RFC 9111, section 5.2.2.4](https://www.rfc-editor.org/rfc/rfc9111.html#section-5.2.2.4)). It allows storage but requires validation before reuse; it is not a privacy guarantee. For sensitive answers, use *Cache-Control: no-store* and ensure any intermediary cache is configured appropriately. The sample retains *no-cache* to demonstrate revalidation semantics.

- *X-Accel-Buffering: no* is read by nginx. The [nginx proxy module](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_buffering) turns buffering off for any response that carries it. Other proxies ignore this header, so check their own settings.

The heartbeat handles idle timeouts. Proxies and load balancers close connections that stay silent for too long. nginx, for example, closes a proxied connection when the upstream sends nothing for 60 seconds, its default *proxy_read_timeout*. A reasoning model that thinks for a minute, or an agent that waits on a slow tool, can hit that limit before the first token. The [authoring notes](https://html.spec.whatwg.org/multipage/server-sent-events.html#authoring-notes) in the HTML standard suggest a comment line every 15 seconds or so, which is our default *HEARTBEAT_SECONDS*. Anthropic’s streams also contain *ping* events between the content events.

### 6.1. Testing Proxy Buffering with a Real nginx

To see buffering, we put nginx 1.24.0, the Ubuntu 24.04 package, in front of the API. Both locations in the config use nginx defaults, which include *proxy_buffering on*. The second location adds *proxy_ignore_headers X-Accel-Buffering*, so nginx ignores our header and buffers as if we had never sent it.

```text
# Minimal nginx in front of the API, to see proxy buffering.
# Both locations use nginx defaults: proxy_buffering on, and (before nginx 1.29.7)
# HTTP/1.0 to the upstream. They differ only in proxy_ignore_headers.
# Run from this folder: nginx -p "$PWD" -c nginx.conf   (stop: nginx -p "$PWD" -c nginx.conf -s stop)
worker_processes 1;
pid nginx.pid;
error_log nginx-error.log;
events {}

http {
    access_log off;
    # Keep the temp folders inside this project folder.
    client_body_temp_path tmp/body;
    proxy_temp_path tmp/proxy;
    fastcgi_temp_path tmp/fastcgi;
    uwsgi_temp_path tmp/uwsgi;
    scgi_temp_path tmp/scgi;

    server {
        listen 9380;

        # Normal route: the app's "X-Accel-Buffering: no" header turns buffering off.
        location / {
            proxy_pass http://127.0.0.1:9300;
        }

        # Same app, but nginx ignores that header and buffers as it does by default.
        location /buffered/ {
            proxy_pass http://127.0.0.1:9300/;
            proxy_ignore_headers X-Accel-Buffering;
        }
    }
}
```

```text
mkdir -p tmp
nginx -p "$PWD" -c nginx.conf
python client.py "Hi" --url http://127.0.0.1:9380/v1/answers/stream
python client.py "Hi" --url http://127.0.0.1:9380/buffered/v1/answers/stream
```

The two runs printed the same answer, so it is cut from the output. Only the timings differ.

```text
# buffering off (X-Accel-Buffering: no is honored)
[  108 ms] HTTP 200 text/event-stream; charset=utf-8
[ 1109 ms] (heartbeat: ping)
(answer text)
[ 4390 ms] done: {"finish_reason": "stop", "usage": {"prompt_tokens": 1, "completion_tokens": 90, "total_tokens": 91}}
first token at 1607 ms, last event at 4395 ms, 90 token events

# buffering on (header ignored)
[ 4278 ms] HTTP 200 text/event-stream; charset=utf-8
[ 4279 ms] (heartbeat: ping)
(answer text)
[ 4371 ms] done: {"finish_reason": "stop", "usage": {"prompt_tokens": 1, "completion_tokens": 90, "total_tokens": 91}}
first token at 4279 ms, last event at 4373 ms, 90 token events
```

![Timeline of two runs through nginx. With buffering off, headers arrive at 0.11 s, a ping at 1.11 s, the first token at 1.61 s and the last event at 4.39 s. With buffering on, everything arrives at once at 4.28 s.](../images/8cde7c1470-nginx-buffering-sse-first-token-v2.png)

With nginx 1.24 and buffering on, the first token arrived at 4,279 ms instead of 1,607 ms: the user saw nothing until the answer was complete.

We tested with nginx 1.24, which talks HTTP/1.0 to the upstream by default, as all versions before 1.29.7 do. With buffering on, the client saw nothing, not even the headers, for 4.3 seconds, and then the whole answer at once. For the user, that is the same as no streaming at all. In extra runs we also tried two variations. With *proxy_http_version 1.1* (the default since nginx 1.29.7) and buffering on, the tokens did stream, but the response headers only arrived together with the first token. With *gzip* enabled for *text/event-stream* and buffering on, the whole answer again arrived in one piece. With *X-Accel-Buffering: no*, all of these setups streamed each event on time.

nginx is only one layer. CDNs, cloud load balancers, API gateways and service meshes (the proxies that sit next to each service in some clusters) can buffer or compress too. Test the full path from outside with *curl -N* and compare the time of the first event with a direct call to the app.

## 7. Errors After the Stream Has Started

With a normal JSON response, a failure gets a status code such as [HTTP 503 Service Unavailable](https://restfulapi.net/http-status-503-service-unavailable/). A stream cannot do that once it has started. The status line and headers went out with the first byte, as [HTTP 200 OK](https://restfulapi.net/http-status-200-ok/), and HTTP has no way to change them later. So a streaming endpoint has two error channels.

- Before the first byte, use normal status codes. Our endpoint validates the request first (FastAPI answers HTTP 422 for an empty question), then opens the upstream call. When the LLM is busy or rate limited (HTTP 429, HTTP 503 or Anthropic’s HTTP 529), the client gets HTTP 503 with the provider’s *Retry-After*, if the provider sent one. Any other upstream error becomes HTTP 502 without *Retry-After*, because a retry would fail the same way. Errors use the *application/problem+json* format ([RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html)), a standard JSON shape for error details.

- After the first byte, send an *error* event and close the stream. Providers do the same. [Anthropic’s streaming docs](https://platform.claude.com/docs/en/build-with-claude/streaming) show an *error* event with an *overloaded_error*, which would be HTTP 529 in a normal response. The OpenAI Responses API also has an *error* event type.

```text
python client.py "What are server-sent events?" --model fake-overloaded
[  101 ms] HTTP 503 application/problem+json
{"title":"Model unavailable","status":503,"detail":"The model provider answered HTTP 503. Try again later."}

python client.py "What are server-sent events?" --model fake-broken
[  132 ms] HTTP 200 text/event-stream; charset=utf-8
[ 1132 ms] (heartbeat: ping)
Server-sent events let a server push text to a client over one long HTTP response. Each event is a few lines of
[ 2403 ms] error: {"type": "upstream_error", "message": "The model stopped answering. Please retry.", "tokens_sent": 25}
first token at 1632 ms, last event at 2405 ms, 25 token events
```

In the second run, the LLM stopped after 25 tokens without sending *[DONE]*. The client received 25 tokens and then an *error* event that says how many tokens it got. The API log keeps the technical cause, which the user does not need to see:

```text
16:30:49.674 gateway: upstream failed after 25 tokens: stream ended before [DONE]
16:30:52.188 gateway: upstream failed after 25 tokens: {"type": "server_error", "message": "overloaded"}
```

Clients need one rule in return: an answer is complete only after a *done* event. If the stream ends without one, because of an *error* event or a dropped connection, show the partial text as unfinished and offer a retry. Both of our clients print an “incomplete” line in that case.

## 8. Stop the LLM Call When the Client Disconnects

Users close tabs, press Stop and lose their network all the time. If your API keeps reading from the LLM after the client has gone, you pay for tokens that nobody will read. For a long answer from a large model that is real money, and the call also keeps a slot of your provider rate limit busy.

The fix is to close the upstream request as soon as the client disconnects. In our app, Starlette notices the disconnect and cancels the *relay()* generator, and its *finally* block closes the upstream response. Closing an httpx response in the middle of the body closes the connection, and the fake LLM sees that as its own client leaving. We ran *client.py* with *–stop-after 10*:

```text
python client.py "What are server-sent events?" --stop-after 10
[  102 ms] HTTP 200 text/event-stream; charset=utf-8
[ 1103 ms] (heartbeat: ping)
Server-sent events let a server push text to
[ 1910 ms] stopping after 10 tokens (closing the connection)
```

```text
16:30:47.108 gateway: client disconnected after 10 tokens, closing the upstream request
16:30:47.111 fake-llm: stopped: client went away after 10 of 90 tokens, no more tokens generated
```

![Sequence diagram: the client receives 10 token events and closes the connection at 1,910 ms. The API logs the disconnect at 47.108 and closes the upstream request. The fake LLM logs at 47.111 that it stopped after 10 of 90 tokens.](../images/a8a1ea03f9-sse-client-disconnect-cancels-llm-v2.png)

Closing the upstream request in the finally block stopped the LLM 3 ms after the API saw the disconnect.

The LLM stopped 3 ms after the API saw the disconnect, with 80 of 90 tokens never generated. The same test through nginx gave the same result, because nginx closes the upstream connection when its client aborts (*proxy_ignore_client_abort* is off by default).

Whether a real provider stops generating, and stops billing, when you close the connection is up to the provider, so check its documentation. The rule for your own API stays the same: never keep reading an upstream stream that has no reader. If you meter clients by tokens, charge for what was streamed before the disconnect. OpenAI’s reference also warns that the final usage chunk may be missing when a stream is interrupted. Count the tokens you relayed as a fallback; our app logs that count. The gateway in [token-based rate limiting for LLM APIs](https://restfulapi.net/token-based-rate-limiting-llm-apis/) handles this case: it reserves tokens before each call and refunds the part that was never streamed.

## 9. Last-Event-ID and Resuming an Interrupted Answer

SSE has a resume feature. When an *EventSource* connection drops, the browser waits for the reconnection time, which is the *retry* value or a few seconds by default. Then it sends the same GET request again, with the last *id* it saw in a [Last-Event-ID](https://html.spec.whatwg.org/multipage/server-sent-events.html#the-last-event-id-header) header. A server that kept its events can continue from that point. A server that wants the client to stop reconnecting answers HTTP 204 No Content.

For LLM answers, this rarely works without extra design. The answer belongs to one POST request. When that connection drops, a careful API stops the LLM call, as in section 8, so there is nothing left to resume. To support resuming, the generation must outlive the connection, and the server must store every event by ID until the client comes back.

If you need that, change the shape of the API. *POST /v1/answers* creates an answer job and returns its ID, and *GET /v1/answers/{id}/events* streams its events and honors *Last-Event-ID*. A worker writes the events to a store such as a Redis stream, and a reconnecting client asks for everything after the last ID it received. MCP’s Streamable HTTP transport, the way MCP clients and servers talk over HTTP, shows both sides of this choice. Versions up to 2025-11-25 let a client resume a lost stream with *Last-Event-ID*. The [2026-07-28 version](https://modelcontextprotocol.io/specification/2026-07-28/changelog) removed resuming: a broken stream loses the request, and the client sends it again. Our [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/) guide shows how MCP sits next to a REST API. The cost is storage, a background worker, and model output you keep paying for even when nobody comes back. For a chat UI, a Retry button is usually the better trade.

## 10. Describing the Stream in OpenAPI 3.2

OpenAPI 3.2.0, published on September 19, 2025, can describe event streams properly. It adds *itemSchema* to the Media Type Object. This schema applies to each item of a sequential media type, a format made of many items one after another, such as each SSE event, instead of to the whole body. [Section 4.14.4](https://spec.openapis.org/oas/v3.2.0.html#special-considerations-for-server-sent-events) gives a generic schema for SSE events with the fields *data*, *event*, *id* and *retry*. This sketch describes our three event types; we did not run it through a validator, so treat it as a starting point.

```text
paths:
  /v1/answers/stream:
    post:
      responses:
        "200":
          description: The answer as server-sent events.
          content:
            text/event-stream:
              itemSchema:
                type: object
                required: [event, data]
                properties:
                  event:
                    enum: [token, done, error]
                  id:
                    type: string
                  data:
                    type: string
                    contentMediaType: application/json
```

The *data* field stays a string in the schema, because SSE carries text. *contentMediaType* says that the string holds JSON, and the specification shows how *contentSchema* can describe that JSON in more detail. Support for 3.2 in documentation and code generators is still growing, so check your tools before you depend on it.

## 11. Common Streaming Problems and Their Fixes

Most streaming bugs only show up once a proxy, a browser or a slow model is involved. Each row starts from the symptom that a developer sees first.

| Problem | Cause | Fix |
| --- | --- | --- |
| The whole answer arrives at once at the end | A proxy buffers the response (nginx *proxy_buffering on*, gzip, a CDN) | Send *X-Accel-Buffering: no*, turn off buffering and compression for the route, and test the full path with *curl -N* |
| The stream dies after about 60 seconds of model thinking | An idle timeout in a proxy or load balancer | Send a comment heartbeat every 15 seconds or so |
| *EventSource* cannot send the prompt or the API key | It supports GET only, without custom headers | Use *fetch()* with a POST body and an SSE parser |
| The seventh tab never starts streaming | The HTTP/1.1 limit of 6 connections per domain | Serve the API over HTTP/2 or HTTP/3 |
| A cut-off answer is shown as complete | The upstream dropped, and the code treated the end of the body as success | Require *[DONE]* from the provider and a *done* event for clients |
| Costs keep running after users close the page | The server keeps reading the LLM stream with no client | Close the upstream request in a *finally* block, shielded from cancellation |
| Broken characters at chunk borders | Bytes are decoded chunk by chunk | Use a streaming decoder such as *TextDecoderStream* |
| Events merge or never fire in a custom client | The parser splits on single line breaks instead of blank lines | Dispatch an event only at a blank line, as the standard says |

## 12. Conclusion

Streaming turned a 4.4-second wait into a first word after about 1.6 seconds in our test, The improvement with a real provider depends on its time to first output and total generation time. The SSE format itself is small: *data*, *event* and *id* lines, comment heartbeats, and a blank line after each event. The hard parts sit around it. Open the upstream call before you commit to HTTP 200, and send errors as events after that. Keep proxies from buffering, and close the LLM request as soon as the client leaves.

The example runs without an API key, so you can try every failure from this article on your own machine. To try a real OpenAI-compatible provider, add your provider key as an *Authorization* header on the httpx client and point *UPSTREAM_URL* at its base URL without */v1*. We sent *max_completion_tokens*, OpenAI’s current name for the length limit; other providers may use different field names or event formats, so check their streaming docs before you rely on it.

## 13. References

We checked the standards and provider documents on October 2, 2026. Providers rename events and options from time to time, so recheck their pages before you rely on them.

- [WHATWG HTML Standard, section 9.2: Server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html)

- [MDN: EventSource](https://developer.mozilla.org/en-US/docs/Web/API/EventSource)

- [MDN: Using server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events)

- [OpenAI: Streaming API responses](https://developers.openai.com/api/docs/guides/streaming-responses)

- [OpenAI API reference: Create chat completion](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)

- [Anthropic: Streaming messages](https://platform.claude.com/docs/en/build-with-claude/streaming)

- [OpenAPI Specification 3.2.0](https://spec.openapis.org/oas/v3.2.0.html)

- [nginx: ngx_http_proxy_module](https://nginx.org/en/docs/http/ngx_http_proxy_module.html)

- [RFC 9111, section 5.2.2.4: no-cache](https://www.rfc-editor.org/rfc/rfc9111.html#section-5.2.2.4)

- [MCP specification: Transports](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/streaming-llm-sse-example)
