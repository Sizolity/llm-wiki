<!-- 来源: https://restfulapi.net/token-based-rate-limiting-llm-apis/ | 分类: AI / LLM | 原站标题: Token-Based Rate Limiting for LLM and AI Agent APIs | 发布: 2026-10-02 | 更新: 2026-10-22 -->

# Token-Based Rate Limiting for LLM and AI Agent APIs

**Token-based rate limiting means limiting how many LLM tokens a client may use per minute, instead of how many requests it may send. **A *token* is a small piece of text, often part of a word, and LLM providers charge and limit by tokens. One request can use 30 tokens or 30,000, so a plain request limit cannot protect your budget or your provider quota. The usual fix is a token bucket per API key that reserves tokens before each LLM call and refunds the unused part afterward.

This guide shows why request limits fail for LLM and AI agent traffic, what to count, and how the big providers count. The second half is a gateway you can run yourself: a REST API in Python that keeps a token bucket per key in Redis, returns HTTP 429 with *Retry-After*, handles streaming replies, and shares one budget across several gateway instances. All responses and logs shown were captured from that code on October 2, 2026.

If you are new to rate limiting in general, our guide to [API throttling](https://restfulapi.net/rest-api-throttling/) covers the basic algorithms. This article focuses on what changes when the thing you limit is LLM tokens.

## 1. Why Request Limits Fail for LLM Traffic

A classic limit such as “60 requests per minute” assumes that every request costs about the same. For LLM calls, that is far from true. The cost of a call depends on how much text the model reads (the prompt) and how much it writes (the reply), and both can vary by a factor of a thousand.

![Comparison: a short question uses about 30 tokens, a question with a pasted document about 6,000, and an agent step about 24,000, yet a request limit counts each as one request.](../images/0ec82dceca-requests-vs-tokens-cost.png)

A request limit counts these three calls the same, but their token cost differs by about 800 times. Token sizes are examples.

AI agents make this worse in two ways. First, an agent sends its whole conversation history, plus tool results, with every step, so each call grows as the task goes on. Second, agents often run several calls in parallel and retry on their own. A single agent with a request limit of 60 per minute could still burn through millions of tokens in an hour.

Your LLM provider limits you by tokens too. When your users share one provider account, per-user token budgets help stop one heavy user from consuming the shared quota. Combine them with a global provider budget and request or concurrency limits.

## 2. What to Count: Input, Output and Cached Tokens

Before writing any code, decide which tokens count toward the limit. Two terms matter here. *max_tokens* is a request field that sets the largest number of tokens the model may write in its reply. ***Cached* tokens are parts of a prompt that the provider stored from an earlier call and can reuse at a lower price.** Providers do not all count the same way, and the difference changes how you should design your own limits.

OpenAI and Anthropic illustrate why the accounting rule needs to be explicit: their documented input, output and cached-token limits differ.

| Question | OpenAI | Anthropic (Claude) |
| --- | --- | --- |
| Token limits | Tokens per minute (TPM) and per day (TPD) | Input tokens per minute (ITPM) and output tokens per minute (OTPM) |
| How output is counted | Up front: the larger of *max_tokens* and an estimate from the request size | As output tokens are produced; *max_tokens* does not count |
| Cached prompt tokens | Not covered on the rate limit page | Cache reads do not count toward ITPM for most models (Claude Haiku 3.5 is an exception) |
| Algorithm | Not documented on the rate limit page | Token bucket with continuous refill |
| Response headers | *x-ratelimit-remaining-tokens* and related headers | *anthropic-ratelimit-input-tokens-remaining* and related headers |
| Status when over the limit | HTTP 429, with *Retry-After* when the server sends one | HTTP 429 with *retry-after* (spend-limit errors come without it) |

For your own API, the simplest rule is to count total tokens: input plus output. Separate input and output budgets are more precise, because output tokens usually cost several times more than input tokens, but they double the bookkeeping. Our example counts total tokens, and the code has one place to change if you want separate budgets.

If your provider bills cached tokens at a lower price, you can also count them at a lower weight. Whatever you choose, write the rule in your API documentation, because clients need it to plan their calls.

## 3. The Reserve-and-Refund Pattern

Token limits have one problem that request limits do not: you do not know the cost of a call until the model has finished. We can estimate the input before sending it, but provider-side formatting and tool definitions can change the final count. The reply could use 10 tokens or reach the configured output limit. There are three ways to deal with this.

- Charge after the call. This is simple, but parallel calls all pass the check before any of them is charged, so a client can overshoot its limit by a lot.

- Charge the full *max_tokens* up front. With an accurate upper bound, this prevents reservation overshoot, but it penalizes clients for setting a generous *max_tokens*, and much of the budget is never used.

- Reserve the full amount up front, then refund what the model did not use. With atomic reservations and an accurate cost bound, this prevents parallel calls from spending the same budget and returns unused capacity. It needs one extra write after each call.

The third way, reserve and refund, is the one we build. The chart shows a single call from our test run. The gateway reserved 515 tokens (15 input plus a *max_tokens* of 500), the model used 131, and the gateway returned the other 384 to the bucket.

![Bar chart of the token bucket during one call: 2,000 before, 1,485 after reserving 515 tokens, 1,485 while the model answers, and 1,869 after refunding 384 unused tokens.](../images/1cc25378ee-token-bucket-reserve-refund.png)

The gateway reserves 515 tokens, the model uses 131, and 384 go back to the bucket. These numbers come from our test run (the few tokens that refill during the call are left out).

The bucket itself is a [token bucket](https://en.wikipedia.org/wiki/Token_bucket): it holds up to the per-minute limit and refills at that rate, a little every second. Do not confuse the two kinds of “token”. The bucket’s tokens are units of budget, and here one unit of budget is one LLM token.

## 4. Build a Token-Limited Gateway for LLM Calls: Worked Example

Let’s build the whole thing and run it. The example has three Python files. *fake_llm.py* stands in for an LLM provider, so you can run everything without an API key. *gateway.py* is the REST API that clients call; it enforces the token limits. *agent_client.py* plays an AI agent that sends several calls at once. The files, a README and the exact commands are in the [restfulapi-examples repository on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/token-based-rate-limiting-example).

### 4.1. Set Up Redis and the Python Project

The gateway keeps each bucket in [Redis](https://redis.io/docs/latest/develop/programmability/eval-intro/), because a counter in one process’s memory breaks as soon as you run two gateway instances. We tested with Redis 7.0.15 and Python 3.11. If you do not have Redis yet, follow the [Redis install guide](https://redis.io/docs/latest/operate/oss_and_stack/install/). Then clone the repository and install the pinned packages into a virtual environment.

```text
fastapi==0.142.2
uvicorn==0.54.0
httpx==0.28.1
redis==8.1.0
tiktoken==0.14.0
```

```text
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/token-based-rate-limiting-example
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
redis-server --port 6379 --save ""
```

[tiktoken](https://pypi.org/project/tiktoken/) is OpenAI’s tokenizer library. We use it for reproducible counts in the fake LLM and an estimate in the gateway. A real provider may use a different tokenizer or add message and tool overhead, so match the estimator to the selected model and reconcile against reported usage. On Windows, run Redis in WSL or Docker and activate the virtual environment from the *.venv/Scripts* folder.

### 4.2. A Stand-In LLM With Real Token Counts

The fake LLM speaks a small part of the OpenAI-style Chat Completions API. It always answers with the same text, cut to at most 120 tokens or *max_tokens*, whichever is smaller. Its *usage* numbers are real tokenizer counts, and in streaming mode it sends the usage in the last chunk, the way OpenAI does when a client sets *stream_options.include_usage*.

```text
"""A stand-in for an LLM provider, so the example runs without an API key.

It speaks a small part of the OpenAI-style Chat Completions API and counts
tokens with a real tokenizer (tiktoken). Run: uvicorn fake_llm:app --port 9000
"""
import json

import tiktoken
from fastapi import FastAPI
from fastapi.responses import StreamingResponse
from pydantic import BaseModel

app = FastAPI(title="Fake LLM")
enc = tiktoken.get_encoding("o200k_base")

ANSWER = (
    "Rate limits protect an API from overload and keep costs predictable. "
    "A token budget is fairer than a request count for LLM traffic, because "
    "one long prompt can cost as much as a hundred short ones. "
) * 20


class Message(BaseModel):
    role: str
    content: str


class ChatRequest(BaseModel):
    model: str = "fake-model"
    messages: list[Message]
    max_tokens: int = 256
    stream: bool = False


def reply_tokens(req: ChatRequest) -> list[int]:
    # The reply is up to 120 tokens long, and never longer than max_tokens.
    return enc.encode(ANSWER)[: min(req.max_tokens, 120)]


@app.post("/v1/chat/completions")
def chat(req: ChatRequest):
    prompt_tokens = sum(len(enc.encode(m.content)) for m in req.messages)
    tokens = reply_tokens(req)
    usage = {
        "prompt_tokens": prompt_tokens,
        "completion_tokens": len(tokens),
        "total_tokens": prompt_tokens + len(tokens),
    }
    if not req.stream:
        return {
            "model": req.model,
            "choices": [{"index": 0, "message": {"role": "assistant", "content": enc.decode(tokens)}}],
            "usage": usage,
        }

    def events():
        for i in range(0, len(tokens), 20):
            chunk = {"choices": [{"index": 0, "delta": {"content": enc.decode(tokens[i:i + 20])}}]}
            yield f"data: {json.dumps(chunk)}\n\n"
        # Like OpenAI with stream_options.include_usage, the last chunk carries usage.
        yield f"data: {json.dumps({'choices': [], 'usage': usage})}\n\n"
        yield "data: [DONE]\n\n"

    return StreamingResponse(events(), media_type="text/event-stream")
```

To use a real provider later, set the *UPSTREAM_URL* environment variable to the provider’s base URL without the */v1* part, such as *https://api.openai.com*, and add your provider API key as an *Authorization* header on the upstream client. The rate limiting logic stays the same.

### 4.3. The Token Bucket as One Redis Script

The bucket logic must run as one atomic step. If two gateway instances read the bucket, both see enough tokens and both subtract, the client gets twice its budget. Redis can run small scripts written in Lua, a simple scripting language, and a [Lua script in Redis](https://redis.io/docs/latest/develop/programmability/eval-intro/) runs without any other command in between. That removes the race.

The script also takes the time from Redis with the [TIME command](https://redis.io/docs/latest/commands/time/) instead of from each gateway. Gateway clocks can drift by a second or two, and the refill math would then give different answers on different instances. Each bucket is a Redis hash with two fields: the tokens left and the time of the last update. The refill is calculated whenever the script runs, so no background job is needed. The same script handles both directions: a positive amount takes tokens if enough are left, and a negative amount refunds them, after adding the refill in both cases. An *EXPIRE* of one hour lets Redis delete buckets of idle keys on its own.

### 4.4. The Gateway Endpoint

The gateway exposes the same */v1/chat/completions* path as the LLM, so clients can switch to it by changing one base URL. Each request goes through the same steps: check the API key, estimate the cost, take the reservation from Redis, call the model, and refund the unused tokens.

![Flowchart: estimate the reservation, take it from the Redis bucket, return HTTP 429 with Retry-After if there are not enough tokens, call the LLM, refund everything on failure, otherwise refund the unused tokens.](../images/bc6f65a2ab-llm-gateway-token-limit-flow.png)

Every call reserves first and settles after. A failed upstream call gives back the whole reservation.

```text
"""REST API gateway with token-based rate limiting for LLM traffic.

Each API key gets a token bucket in Redis. Before a request goes to the LLM,
the gateway reserves (estimated input tokens + max_tokens). After the reply,
it refunds what the model did not use.

Run: uvicorn gateway:app --port 8080
"""
import json
import math
import os

import anyio
import httpx
import redis.asyncio as redis
import tiktoken
from fastapi import FastAPI, Header, Request
from fastapi.responses import JSONResponse, StreamingResponse

# Base URL of an OpenAI-style API, without the /v1 part.
UPSTREAM = os.environ.get("UPSTREAM_URL", "http://127.0.0.1:9000")
r = redis.Redis.from_url(os.environ.get("REDIS_URL", "redis://127.0.0.1:6379/0"))
enc = tiktoken.get_encoding("o200k_base")
app = FastAPI(title="LLM gateway")

# Tokens per minute for each API key. A real system loads this from a database.
PLANS = {"key-free": 2_000, "key-pro": 20_000}
MAX_TOKENS_DEFAULT = 256

# Token bucket in one atomic Lua script, so several gateway instances
# can share one budget. Redis TIME gives every instance the same clock.
# A positive delta takes tokens (only if enough are left); a negative delta
# refunds them. Both first add the tokens that refilled since the last update.
BUCKET = r.register_script("""
local cap   = tonumber(ARGV[1])
local rate  = tonumber(ARGV[2])         -- tokens added per second
local delta = tonumber(ARGV[3])
local t = redis.call('TIME')
local now = tonumber(t[1]) + tonumber(t[2]) / 1000000
local b = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(b[1]) or cap
local ts = tonumber(b[2]) or now
tokens = math.min(cap, tokens + (now - ts) * rate)
local ok = 0
if delta <= 0 or tokens >= delta then
  tokens = math.min(cap, tokens - delta)
  ok = 1
end
redis.call('HSET', KEYS[1], 'tokens', tokens, 'ts', now)
redis.call('EXPIRE', KEYS[1], 3600)
return {ok, tostring(tokens)}
""")


async def take(bucket: str, cap: int, tokens: int) -> tuple[bool, float]:
    ok, left = await BUCKET(keys=[bucket], args=[cap, cap / 60, tokens])
    return bool(ok), float(left)


async def refund(bucket: str, cap: int, tokens: int) -> float:
    # Shielded, so a cancelled request (client gone) still gets its refund.
    with anyio.CancelScope(shield=True):
        _, left = await BUCKET(keys=[bucket], args=[cap, cap / 60, -max(0, tokens)])
    return float(left)


def estimate_input(messages: list[dict]) -> int:
    # Count the text with the tokenizer, plus a few tokens per message for roles.
    return sum(len(enc.encode(str(m.get("content", "")))) + 4 for m in messages)


def limit_headers(cap: int, remaining: float) -> dict:
    return {
        "x-ratelimit-limit-tokens": str(cap),
        "x-ratelimit-remaining-tokens": str(int(remaining)),
        "x-ratelimit-reset-tokens": f"{math.ceil((cap - remaining) / (cap / 60))}s",
    }


def problem(status: int, title: str, detail: str, headers: dict | None = None) -> JSONResponse:
    body = {"type": "about:blank", "title": title, "status": status, "detail": detail}
    return JSONResponse(body, status, headers=headers, media_type="application/problem+json")


def upstream_error(resp: httpx.Response | None) -> JSONResponse:
    if resp is not None and resp.status_code == 429:
        # Our own provider quota is used up: not this client's fault, so 503.
        retry = resp.headers.get("retry-after", "10")
        return problem(503, "Model busy", "The model provider is rate limiting us. Try again later.",
                       {"Retry-After": retry})
    return problem(502, "Bad Gateway", "The model provider did not answer correctly.")


@app.post("/v1/chat/completions")
async def chat(request: Request, authorization: str = Header("")):
    key = authorization.removeprefix("Bearer ").strip()
    if key not in PLANS:
        return problem(401, "Unauthorized", "Send a valid API key as a Bearer token.",
                       {"WWW-Authenticate": "Bearer"})
    cap = PLANS[key]

    try:
        body = await request.json()
        messages = body["messages"]
        max_tokens = body.pop("max_completion_tokens", None) or body.get("max_tokens", MAX_TOKENS_DEFAULT)
        if not isinstance(messages, list) or not isinstance(max_tokens, int) or max_tokens < 1:
            raise ValueError
    except (ValueError, KeyError, TypeError):
        return problem(400, "Bad Request", "Send JSON with a messages list and a positive max_tokens.")
    body["max_tokens"] = max_tokens

    reserved = estimate_input(messages) + max_tokens
    if reserved > cap:
        return problem(400, "Request too large",
                       f"This request needs up to {reserved} tokens, but your limit is {cap} per minute. "
                       "Lower max_tokens or shorten the prompt.")

    bucket = f"tpm:{key}"
    ok, left = await take(bucket, cap, reserved)
    if not ok:
        wait = math.ceil((reserved - left) / (cap / 60))
        return problem(429, "Token rate limit exceeded",
                       f"This request needs {reserved} tokens and {int(left)} are left. "
                       f"Retry in {wait} seconds.", limit_headers(cap, left) | {"Retry-After": str(wait)})

    http = httpx.AsyncClient(base_url=UPSTREAM, timeout=60)
    resp = None
    try:
        if body.get("stream"):
            body["stream_options"] = {"include_usage": True}
            req = http.build_request("POST", "/v1/chat/completions", json=body)
            resp = await http.send(req, stream=True)
        else:
            resp = await http.post("/v1/chat/completions", json=body)
        resp.raise_for_status()
    except httpx.HTTPError:
        if resp is not None:
            await resp.aclose()
        await http.aclose()
        await refund(bucket, cap, reserved)  # the model did no work
        return upstream_error(resp)

    if body.get("stream"):
        return StreamingResponse(relay(resp, http, body, bucket, cap, reserved),
                                 media_type="text/event-stream", headers=limit_headers(cap, left))

    await http.aclose()
    data = resp.json()
    used = data["usage"]["total_tokens"]
    left = await refund(bucket, cap, reserved - used)
    headers = limit_headers(cap, left) | {"x-tokens-reserved": str(reserved), "x-tokens-used": str(used)}
    return JSONResponse(data, headers=headers)


async def relay(resp: httpx.Response, http: httpx.AsyncClient, body: dict,
                bucket: str, cap: int, reserved: int):
    used = None
    text = ""
    try:
        async for line in resp.aiter_lines():
            if line.startswith("data: {"):
                chunk = json.loads(line[6:])
                if chunk.get("usage"):
                    used = chunk["usage"]["total_tokens"]
                for choice in chunk.get("choices", []):
                    text += choice["delta"].get("content", "")
            if line:
                yield line + "\n\n"
    finally:
        # Runs when the stream ends or the client disconnects. Without a usage
        # chunk, charge the input estimate plus the tokens already streamed.
        await resp.aclose()
        await http.aclose()
        if used is None:
            used = estimate_input(body["messages"]) + len(enc.encode(text))
        await refund(bucket, cap, reserved - used)
```

A few choices in this file matter more than they look.

- The reservation is the input estimate plus *max_tokens*. The estimate adds 4 tokens per message as a rough allowance for the role and formatting. The refund returns unused capacity, but this implementation does not debit an overage when actual usage exceeds the reservation. An underestimate can therefore undercount usage and admit too much work. A production limiter needs conservative estimates and an explicit overage policy; this example is not a strict spending cap. The gateway also accepts the newer *max_completion_tokens* field, so a client cannot skip the reservation by using that name.

- A malformed JSON body, a missing *messages* field, or a non-positive effective output limit gets HTTP 400. If neither output-limit field is supplied, the example defaults to 256. Validate individual messages and reject boolean or invalid numeric values explicitly in a production gateway. Without that check, a negative value would add tokens to the bucket instead of taking them.

- A request that could never fit, because its reservation is larger than the whole per-minute limit, also gets [HTTP 400 Bad Request](https://restfulapi.net/http-status-400-bad-request/) instead of HTTP 429. Waiting would not help that client, so telling it to retry would be wrong.

- The *Retry-After* value is the time the bucket needs to refill the missing tokens, rounded up. A client that waits that long will get through, unless other calls take the tokens first.

- In the demo, a failure before generation refunds the whole reservation. With a real provider, a timeout or broken connection does not prove that no work was done. Reconcile known usage and define a policy for uncertain or partially generated calls before refunding everything. If the provider itself answers HTTP 429, the gateway returns HTTP 503 instead, because this client did nothing wrong; the shared provider quota is used up.

- For streaming, the gateway opens the upstream stream and checks its status before it sends anything to the client, so an upstream error never turns into an HTTP 200.

- The refund runs inside a shielded block. When a client hangs up during a stream, the web server cancels the request, and without the shield the refund could be cancelled too.

The [HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) check uses hard-coded demo keys. A real gateway looks up the key and its plan in a database, and it should also keep a request limit, because thousands of tiny calls can still overload a server.

### 4.5. Run One Call and Read the Headers

Start the fake LLM on port 9000 and two gateway instances on ports 8080 and 8081, each in its own terminal. Both instances use the same Redis, so they share one budget per key. Then send one call with the free key, which has a limit of 2,000 tokens per minute.

```text
uvicorn fake_llm:app --port 9000
uvicorn gateway:app --port 8080
uvicorn gateway:app --port 8081

curl -i localhost:8080/v1/chat/completions -H 'Authorization: Bearer key-free' \
  -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"Summarize the open orders for customer Asha."}],"max_tokens":500}'
```

The response headers show the whole reserve-and-refund cycle. The gateway reserved 515 tokens and the model used 131, so 2,000 – 515 + 384 = 1,869 tokens were left, plus 4 tokens that refilled during the call. We removed the *date*, *server* and *content-length* headers and cut the long answer.

```text
HTTP/1.1 200 OK
x-ratelimit-limit-tokens: 2000
x-ratelimit-remaining-tokens: 1873
x-ratelimit-reset-tokens: 4s
x-tokens-reserved: 515
x-tokens-used: 131
content-type: application/json

{"model":"fake-model","choices":[...],"usage":{"prompt_tokens":11,"completion_tokens":120,"total_tokens":131}}
```

The *x-ratelimit-reset-tokens* value of 4s is the time until the bucket is full again, since it refills at 2,000 tokens per minute, or about 33 per second. The *x-tokens-reserved* and *x-tokens-used* headers are only for learning; most APIs leave them out.

### 4.6. Two Instances, One Budget

Now let’s prove that the instances share the budget. We emptied Redis with *redis-cli FLUSHALL*, sent a call with a *max_tokens* of 1,900 to instance A on port 8080, and then sent the same call to instance B on port 8081. The first call reserved 1,915 tokens and refunded the unused part. The second call needed 1,915 tokens, but only 1,872 were left, so instance B refused it.

```text
HTTP/1.1 429 Too Many Requests
x-ratelimit-limit-tokens: 2000
x-ratelimit-remaining-tokens: 1872
x-ratelimit-reset-tokens: 4s
retry-after: 2
content-type: application/problem+json

{"type":"about:blank","title":"Token rate limit exceeded","status":429,"detail":"This request needs 1915 tokens and 1872 are left. Retry in 2 seconds."}
```

The body is a [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) object, so clients get a readable reason in a standard format. With an independent in-memory counter, instance B would see a full bucket and admit the second reservation. That permits nearly twice the simultaneous reserved capacity; final usage still depends on the tokens each call actually consumes.

### 4.7. Streaming Replies

Streaming adds a twist: the gateway must send the response headers before it knows the final usage. Our gateway sends the remaining budget after the reservation, forwards each event as it arrives, and makes the refund when the stream ends. This is a real streamed call, with the same prompt and a *max_tokens* of 500.

```text
HTTP/1.1 200 OK
x-ratelimit-limit-tokens: 2000
x-ratelimit-remaining-tokens: 1485
x-ratelimit-reset-tokens: 16s
content-type: text/event-stream; charset=utf-8

data: {"choices": [{"index": 0, "delta": {"content": "Rate limits protect an API from overload and keep costs predictable. A token budget is fairer than a"}}]}

(five more content events)

data: {"choices": [], "usage": {"prompt_tokens": 11, "completion_tokens": 120, "total_tokens": 131}}

data: [DONE]
```

The header says 1,485 tokens are left, because it was sent before the refund. Right after the stream ended, the bucket in Redis held 1,871 tokens, about the same as for the non-streamed call. If the client disconnects halfway, the *finally* block still runs. The demo charges the input estimate plus tokens already streamed; this is a local accounting policy, not proof of the provider’s final bill. We tested this with a slow test server and a client that hung up after one second. The gateway had reserved 1,006 tokens, refunded 988, and so charged 18 tokens: 6 for the input and 12 for the text already sent.

### 4.8. Failures and Bad Requests

A rate limiter must not charge clients for work that never happened. We stopped the fake LLM and sent a call. The gateway answered with HTTP 502 Bad Gateway, and the bucket in Redis was back at the full 2,000 tokens.

```text
HTTP/1.1 502 Bad Gateway
content-type: application/problem+json

{"type":"about:blank","title":"Bad Gateway","status":502,"detail":"The model provider did not answer correctly."}
```

We also pointed a gateway at a test server that answered HTTP 429. The client got HTTP 503 with the provider’s *Retry-After* value of 7 seconds, and again the whole reservation went back to the bucket.

A call with a *max_tokens* of 2,500 on the free plan got HTTP 400 with the detail “This request needs up to 2505 tokens, but your limit is 2000 per minute. Lower max_tokens or shorten the prompt.” A negative *max_tokens* or a body without *messages* got HTTP 400 with “Send JSON with a messages list and a positive max_tokens.” A call without an API key got HTTP 401 with a *WWW-Authenticate: Bearer* header.

## 5. How an AI Agent Should React to *HTTP 429*

A token limit only works well when clients cooperate. An agent that retries at once after [HTTP 429 Too Many Requests](https://restfulapi.net/http-status-429-too-many-requests/) wastes its own time and adds load. A good client reads *Retry-After*, waits that long, and gives up after a few attempts. Our test client does this for six parallel calls, the way an agent sends several tool calls at the same time.

```text
"""Simulate an AI agent that sends several LLM calls at once and obeys Retry-After.

python agent_client.py [parallel_calls]
"""
import random
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor

import httpx

GATEWAY = "http://127.0.0.1:8080/v1/chat/completions"
HEADERS = {"Authorization": "Bearer key-free"}
START = time.monotonic()


def log(msg: str) -> None:
    print(f"[{time.monotonic() - START:5.1f}s] {msg}", flush=True)


def ask(task: int) -> bool:
    body = {"messages": [{"role": "user", "content": f"Task {task}: summarize the open orders."}],
            "max_tokens": 500}
    with httpx.Client(timeout=60) as http:
        for attempt in range(1, 4):
            resp = http.post(GATEWAY, json=body, headers=HEADERS)
            h = resp.headers
            if resp.status_code == 200:
                log(f"task {task}: 200, reserved {h['x-tokens-reserved']}, used {h['x-tokens-used']}, "
                    f"remaining {h['x-ratelimit-remaining-tokens']}")
                return True
            if resp.status_code not in (429, 503) or attempt == 3:
                break
            # Wait as long as the server asks, plus a little jitter so that
            # parallel retries do not all arrive at the same moment.
            wait = int(h.get("Retry-After", "5")) + random.random()
            log(f"task {task}: {resp.status_code}, remaining {h.get('x-ratelimit-remaining-tokens')}, "
                f"retry in {wait:.1f}s")
            threading.Event().wait(wait)  # wait without busy looping
    log(f"task {task}: gave up with HTTP {resp.status_code}")
    return False


n = int(sys.argv[1]) if len(sys.argv) > 1 else 6
with ThreadPoolExecutor(max_workers=n) as pool:
    results = list(pool.map(ask, range(1, n + 1)))
print(f"{sum(results)} of {n} tasks succeeded")
```

Each call reserves 513 tokens, so only three reservations fit into a full bucket of 2,000 at the same moment. In our run, three calls passed, three got HTTP 429 with a *Retry-After* of 2 seconds, and all three passed on their retry. The client waits the *Retry-After* value plus up to one second of random jitter, so the retries do not all arrive at the same moment. The lines appear in the order the calls finished.

```text
$ python agent_client.py 6
[  0.7s] task 3: 429, remaining 466, retry in 2.6s
[  0.7s] task 5: 429, remaining 466, retry in 2.3s
[  0.7s] task 4: 429, remaining 466, retry in 2.8s
[  0.7s] task 1: 200, reserved 513, used 129, remaining 853
[  0.7s] task 2: 200, reserved 513, used 129, remaining 1237
[  0.7s] task 6: 200, reserved 513, used 129, remaining 1621
[  3.1s] task 5: 200, reserved 513, used 129, remaining 1574
[  3.4s] task 3: 200, reserved 513, used 129, remaining 1454
[  3.6s] task 4: 200, reserved 513, used 129, remaining 1330
6 of 6 tasks succeeded
```

![Timeline of six parallel agent calls: three succeed at once, three get HTTP 429 and succeed after waiting 2.3 to 2.8 seconds.](../images/187cc051e1-agent-parallel-calls-429-retry-v2.png)

In our real run, three calls hit HTTP 429 and succeeded after waiting the 2 seconds in *Retry-After* plus a little random jitter.

Without the refund, the same six calls would need 3,078 tokens of reservations and the bucket would stay low for much longer. With it, the six calls together used only 774 tokens. The client also stops after three attempts, treats a missing *Retry-After* as 5 seconds, and retries HTTP 503 the same way. A real agent should also lower *max_tokens* when the answer is known to be short, because a smaller reservation fits into the bucket sooner.

## 6. Headers That Tell Clients Their Token Budget

There is no finished standard for token budget headers yet. The IETF’s [RateLimit header fields draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/) (version 11, May 2026) defines *RateLimit-Policy* and *RateLimit* fields, but its quota units are requests, content bytes and concurrent requests. Tokens are not one of them, and a policy without a unit means requests.

Until the draft covers tokens, the practical choice is to follow the providers and send your own clearly named headers. Our gateway sends *x-ratelimit-limit-tokens*, *x-ratelimit-remaining-tokens* and *x-ratelimit-reset-tokens*, which are the same names that OpenAI uses, so many clients already understand them. Two standard pieces still apply.

- Status [HTTP 429](https://www.rfc-editor.org/rfc/rfc6585.html#section-4) tells the client that it sent too much in a given time. Do not use HTTP 503 for a client that is over its own budget; our page on [HTTP 503 Service Unavailable](https://restfulapi.net/http-status-503-service-unavailable/) explains the difference.

- The [Retry-After](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3) header gives the number of seconds to wait. Send it with every HTTP 429 that a wait can fix.

Document the headers in your API reference, including what counts as a token and whether the remaining value is sent before or after the refund.

## 7. Choosing Limits for Plans and Agents

The numbers depend on your provider quota and your prices, but a few rules hold for most APIs that sell or share LLM access.

- Keep the sum of all per-minute limits within your provider’s quota, or accept that some clients will see HTTP 429 at busy times. Many APIs sell more total capacity than their provider quota, because not all clients are busy at once. If you do this, watch how often the provider answers HTTP 429.

- Add a daily or monthly token budget next to the per-minute bucket. The per-minute limit stops bursts; the daily budget stops a steady drain that would still cost a lot of money.

- Use separate buckets per model when models differ a lot in price, or weight the tokens by price, for example 1 token of a large model counts as 10 of a small one.

- Cap *max_tokens* per request. Without a cap, one client can reserve its whole budget in one call and block its own parallel calls.

- Give agents their own keys, separate from human users. An agent that loops by mistake then uses up its own budget, not the budget of the people working with it.

## 8. Common Problems and Their Fixes

Most problems with token limits come from counting at the wrong moment or in the wrong place. The table lists the ones we hit while building the example, plus common ones from production gateways.

| Problem | Cause | Fix |
| --- | --- | --- |
| A client goes far over its limit with parallel calls | Tokens are charged after each call, so all parallel calls pass the check first | Reserve before the call and refund after |
| Two gateway instances allow twice the budget | Each instance keeps its own counter in memory | Keep the bucket in Redis and update it in one Lua script |
| A client with a large *max_tokens* gets HTTP 429 all the time | The reservation is bigger than what the bucket refills between calls | Lower *max_tokens*, or answer HTTP 400 when one call can never fit |
| Streamed calls are never refunded | The client disconnected before the usage chunk, and the code skipped the refund | Settle in a *finally* block and charge the tokens already streamed |
| Buckets differ between instances by a few tokens | Each gateway used its own clock for the refill math | Take the time from Redis inside the script |
| Clients retry at once and make things worse | The HTTP 429 had no *Retry-After*, or clients ignored it | Always send *Retry-After* and document that clients must wait |

## 9. Conclusion

Token-based rate limiting matches the limit to what LLM calls really cost. Reserve the input estimate plus *max_tokens* before each call, refund the unused tokens afterward, and keep the bucket in one shared store such as Redis. Send HTTP 429 with *Retry-After* when a wait will help, and HTTP 400 when it will not.

The complete gateway is about 175 lines of Python and runs without an LLM API key. Change the plans, run the agent client with more parallel calls, and watch how the reservations, refunds and retries play out.

## 10. References

We checked the provider rules and the IETF draft status on October 2, 2026. Provider limits change often, so check their pages before you copy any numbers.

- [Anthropic: Rate limits](https://platform.claude.com/docs/en/api/rate-limits)

- [OpenAI: Rate limits](https://developers.openai.com/api/docs/guides/rate-limits)

- [IETF draft: RateLimit header fields for HTTP](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/)

- [RFC 6585, section 4: HTTP 429 Too Many Requests](https://www.rfc-editor.org/rfc/rfc6585.html#section-4)

- [RFC 9110, section 10.2.3: Retry-After](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [Redis: Scripting with Lua](https://redis.io/docs/latest/develop/programmability/eval-intro/)

- [Redis: TIME command](https://redis.io/docs/latest/commands/time/)

- [tiktoken on PyPI](https://pypi.org/project/tiktoken/)

- [Source code for this article on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/token-based-rate-limiting-example)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/token-based-rate-limiting-example)
