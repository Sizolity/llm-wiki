<!-- 来源: https://restfulapi.net/http-status-429-too-many-requests/ | 分类: Resources | 原站标题: HTTP Status 429 (Too Many Requests) | 发布: 2026-10-01 | 更新: 2026-10-03 -->

# HTTP Status 429 (Too Many Requests)

*HTTP 429 (Too Many Requests)* is a rate-limit answer, and it means that the client sent too many requests in a short time, so the server stopped answering it for a while. This limit is called *rate limiting*. The code is defined in [RFC 6585 section 4](https://www.rfc-editor.org/rfc/rfc6585.html#section-4), not in the main HTTP specification.

Use HTTP 429 when one client goes over its own limit, for example more than 100 requests per minute with the same API key. Use HTTP 503 instead when the whole server is overloaded, no matter who is calling.

Unlike most 4xx errors, HTTP 429 is temporary. A client that gets it should wait, usually for the time given in the *Retry-After* header, and then try again.

## 1. When to Send HTTP 429 in Response

An API sets a limit per client, and HTTP 429 is the answer once a client goes over it. RFC 6585 does not say how to count requests or how to recognize a client, so each API chooses its own rules. These are the usual cases:

- A client used up its quota for a time window, for example 100 requests per minute per API key.

- A client sends a burst of requests faster than the API allows, even if its total quota is not used up.

- A sensitive or expensive endpoint, such as login or a big report, has its own lower limit.

## 2. When Not to Send HTTP 429

HTTP 429 is about one client sending too much. When the reason is something else, another code fits better:

| Case | Send | Because |
| --- | --- | --- |
| The whole service is overloaded or in maintenance | [*HTTP 503 Service Unavailable*](https://restfulapi.net/http-status-503-service-unavailable/) | It is not one client’s fault. |
| The client is blocked by a rule, not by volume | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) | Waiting will not help. |
| The client is not logged in | [*HTTP 401 Unauthorized*](https://restfulapi.net/http-status-401-unauthorized/) | The server does not know who is counting. |
| A gateway did not get an answer in time | *HTTP 504 Gateway Timeout* ([section 15.6.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.5)) | The server was slow, the client was not too fast. |

## 3. How APIs Count Requests

RFC 6585 leaves the counting method open. The four common methods are listed below. The choice changes how long a client has to wait, but not the status code. The chart shows the token bucket method: a client can send a short burst, and then extra requests get HTTP 429 until new tokens arrive.

![Bar chart of requests per second against a token bucket with capacity 5 and refill of 1 per second, showing accepted requests in green and rejected requests in red](../images/577a7938f4-http-429-token-bucket-chart.png)

Bursts are allowed until the bucket is empty, then extra requests get HTTP 429.

| Method | How it counts | What the client notices |
| --- | --- | --- |
| Fixed window | Counts requests per clock minute, for example 10:00 to 10:01 | A burst at the end of one minute and the start of the next can pass twice the limit |
| Sliding window | Counts requests in the last 60 seconds from now | A smoother limit |
| Token bucket | Adds tokens at a steady rate, and each request uses one | Short bursts are fine, then a steady rate |
| Leaky bucket | Handles requests at a fixed speed and rejects the extra ones | A steady flow, no bursts |

## 4. Fields and Headers for HTTP 429

The client needs to know how long to wait. Without that, it can only guess. We recommend these parts:

- *Retry-After* with a number of seconds, such as *Retry-After: 30*, or with a date ([section 10.2.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)). RFC 6585 makes this header optional, but it is the most useful part of the response.

- A short JSON body that explains the limit. RFC 6585 says the response should include details about the condition. The *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) works well, with extra fields such as *limit* and *resetAt*.

- *Cache-Control: no-store*. RFC 6585 says a cache must not store an HTTP 429 response, and this header makes that clear to every cache on the way.

- Optional *RateLimit* headers that show the remaining quota. These headers are still an IETF draft ([draft-ietf-httpapi-ratelimit-headers](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/)), not a finished standard, so their format may change.

```text
HTTP/1.1 429 Too Many Requests
Retry-After: 30
Cache-Control: no-store
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/rate-limit",
  "title": "You sent more than 100 requests in one minute.",
  "status": 429,
  "limit": 100,
  "resetAt": "2026-10-02T10:15:30Z"
}
```

## 5. Waiting and Retrying After HTTP 429

Trying again is correct for HTTP 429, but only after waiting. The timeline shows the right behavior: an early retry fails again, and a retry after the waiting time works.

![Timeline: request 101 gets HTTP 429 with Retry-After 30, a retry after 5 seconds would fail again, the retry after 30 seconds gets HTTP 200, and then the client slows down](../images/59ca861040-http-429-retry-after-timeline-v2.png)

The client waits for the time in *Retry-After*, then tries once more and lowers its request rate.

| Response | Client action | Retry? |
| --- | --- | --- |
| *Retry-After: 30* | Wait at least 30 seconds, then repeat the request | Yes, after the wait |
| *Retry-After* with a date | Wait until that time, then repeat | Yes, after the date |
| No *Retry-After* | Wait 1, 2, 4, 8 seconds and so on (called *exponential backoff*), plus a small random extra delay called *jitter*. This is common practice, not an RFC rule | Yes, a few times |
| A *POST* or another request that changes data | RFC 9110 says a client should not repeat such requests automatically unless it knows they are safe ([section 9.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)). Repeat it only with an idempotency key, or when the API documentation says that rejected requests were not run | Yes, with care |
| HTTP 429 again and again | Stop, log it, and lower the request rate in the client | No |

The jitter matters when many clients hit the limit at the same time. Without it, they all retry at the same second and hit the limit again.

## 6. Hidden Sources of HTTP 429

Sometimes the client is sure it sends few requests, and still gets HTTP 429. Start with the symptom column and work back.

| Reason | What happens | Fix |
| --- | --- | --- |
| Several servers or workers share one API key | Each worker sends few requests, but together they pass the limit | Count requests across all workers, or use one key per worker |
| A retry loop without waiting | One error turns into hundreds of requests | Respect *Retry-After* and use backoff |
| Many users share one IP address, for example in an office | The API limits by IP address | Use API keys or log in, so each user has their own limit |
| A page loads data in many small calls | A single page view sends 50 requests | Combine calls or use a batch endpoint |

## 7. Adding a Rate Limit in Spring Boot

A filter that checks a counter before each request is enough. The counter itself, for example a token bucket per API key, is your choice. Run your own tests on this code, because we did not execute it.

```text
if (!limiter.tryAcquire(apiKey)) {
    response.setStatus(429);
    response.setHeader("Retry-After", "30");
    response.setHeader("Cache-Control", "no-store");
    response.setContentType("application/problem+json");
    response.getWriter().write("{\"type\":\"https://api.example.com/problems/rate-limit\","
        + "\"title\":\"Too many requests.\",\"status\":429}");
    return;
}
chain.doFilter(request, response);
```

## 8. Proving the HTTP 429 Logic Works

Send more requests than the limit and count the answers. With a limit of 100 per minute, the first 100 should get HTTP 200 and the rest HTTP 429.

```text
# Send 120 requests fast, then count the status codes
for i in $(seq 1 120); do
  curl -s -o /dev/null -w "%{http_code}\n" https://api.example.com/projects
done | sort | uniq -c

# Look at the headers of a rejected call
curl -i https://api.example.com/projects
```

## 9. Conclusion

HTTP 429 means one client sent too many requests in a short time. Send a *Retry-After* header and a short explanation, and keep the response out of caches. Use HTTP 503 when the whole service is overloaded. A client waits for the time in *Retry-After*, or backs off with growing waits, and then tries again. Find the other codes in our [HTTP status codes overview](https://restfulapi.net/http-status-codes/). For more about limits, see our [API throttling guide](https://restfulapi.net/rest-api-throttling/).

## 10. References

These are the primary sources for this page. The IETF draft covers the new rate limit headers, and MDN gives a second short explanation.

- [RFC 6585: Additional HTTP Status Codes, section 4 (HTTP 429 Too Many Requests)](https://www.rfc-editor.org/rfc/rfc6585.html#section-4)

- [RFC 9110: HTTP Semantics, section 10.2.3 (Retry-After)](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)

- [RFC 9110, section 9.2.2 (Idempotent Methods)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [IETF draft: RateLimit header fields for HTTP](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/)

- [MDN Web Docs: HTTP 429 Too Many Requests](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/429)

Happy Learning !!
