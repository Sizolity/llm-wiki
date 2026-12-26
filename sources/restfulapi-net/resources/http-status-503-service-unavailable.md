<!-- 来源: https://restfulapi.net/http-status-503-service-unavailable/ | 分类: Resources | 原站标题: HTTP Status 503 (Service Unavailable) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 503 (Service Unavailable)

*HTTP 503 (Service Unavailable)* tells clients that the server cannot handle requests right now, but it expects to be back soon. The usual reasons are planned maintenance and too much traffic. The rule is defined in [RFC 9110 section 15.6.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.4), the official HTTP specification.

Use HTTP 503 when the server knows the problem is temporary. Use HTTP 500 instead for an unexpected bug, and HTTP 429 when only one client is sending too many requests.

Clients that see HTTP 503 should wait and then try again. The *Retry-After* header, when present, says how long to wait.

## 1. When to Send HTTP 503 in Response

Send HTTP 503 when the whole service, not one client, has a short-term problem. These are the usual cases:

- Planned maintenance, for example a database upgrade during which the API cannot save data.

- Too much traffic. The server turns away some requests so that it does not crash completely.

- A system that every request needs is down, such as the main database, and the server knows it will come back.

- The application is starting up or shutting down and is not ready for traffic yet.

The timeline shows how HTTP 503 with *Retry-After* gives an overloaded service time to recover, instead of being hit by retries every second.

![Timeline bar from normal operation through overload and load shedding with 503 and Retry-After, to recovery, with a note for each time](../images/9ea085389a-http-503-overload-timeline.png)

An HTTP 503 response with *Retry-After* gives a struggling service time to recover.

## 2. When Not to Send HTTP 503

HTTP 503 is one of four common server errors. The table shows when one of the others, or a client error, fits better.

| Scenario | Use instead | Reason |
| --- | --- | --- |
| A bug or an unexpected exception | [*HTTP 500 Internal Server Error*](https://restfulapi.net/http-status-500-internal-server-error/) | The problem is not planned or known. |
| One client sent too many requests | [*HTTP 429 Too Many Requests*](https://restfulapi.net/http-status-429-too-many-requests/) | Only that client should slow down. |
| A gateway got a broken answer from the server behind it | *HTTP 502 Bad Gateway* ([section 15.6.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.3)) | The gateway knows what went wrong. |
| A gateway got no answer in time | *HTTP 504 Gateway Timeout* ([section 15.6.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.5)) | The server behind it was too slow. |
| The feature is switched off for good | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) or HTTP 410 Gone | It will not come back. |

## 3. Headers and Body of an HTTP 503 Response

The most useful part of an HTTP 503 response is the waiting time. We recommend these parts:

- *Retry-After* with a number of seconds, such as *Retry-After: 120*, or with a date. For HTTP 503, it says how long the service is expected to be unavailable ([section 10.2.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)). It is optional, but clients behave much better with it.

- A short JSON body that says what happened and that it is temporary. RFC 9110 says a server error response should explain this ([section 15.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6)). The *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) works well.

- *Cache-Control: no-store*, so no cache keeps the error after the service is back.

```text
HTTP/1.1 503 Service Unavailable
Retry-After: 120
Cache-Control: no-store
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/maintenance",
  "title": "The API is down for maintenance until 02:00 UTC.",
  "status": 503
}
```

## 4. Backing Off After HTTP 503

Trying again is correct, but only after a pause. The figure shows how a client reads the *Retry-After* header in its two forms, and what to do when it is missing.

![Three HTTP 503 responses: Retry-After 120 means wait 120 seconds, Retry-After with a date means wait until that time, and no Retry-After means back off with growing waits](../images/51fd1aaf37-http-503-reading-retry-after.png)

The client reads *Retry-After* to know how long to wait, and backs off when it is missing.

| What arrives | What to do | Try again? |
| --- | --- | --- |
| *Retry-After* is present | Wait at least that long, then repeat the request | Yes, after the wait |
| No *Retry-After* | Wait with growing pauses (1, 2, 4, 8 seconds), called *exponential backoff*, plus a small random delay, called *jitter*. Stop after a few tries. This is common practice, not an RFC rule | Yes, a few times |
| A *GET*, *PUT* or *DELETE* request | These are *idempotent*, so repeating them does not change the result twice ([section 9.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)) | Yes |
| A *POST* request | RFC 9110 says a client should not repeat such requests automatically unless it knows that is safe. Use an idempotency key if the API offers one, or check the result with a *GET* first | Only with care |
| Still HTTP 503 after the last try | Show the message to the user and stop | No |

The random jitter matters. Without it, all clients retry at the same second and hit the recovering server together.

## 5. Caches, Gateways and HTTP 503

A cache in front of your API may show an older stored copy when the server returns an error, if the response allowed that. [RFC 5861](https://www.rfc-editor.org/rfc/rfc5861.html) defines the *stale-if-error* setting for this. RFC 9111 describes how caches handle error answers while checking a stored copy ([RFC 9111 section 4.3.3](https://www.rfc-editor.org/rfc/rfc9111.html#section-4.3.3)). A gateway in front of the API can also send its own HTTP 503 page, so test both paths.

## 6. HTTP 503 Gotchas

Sometimes the service looks healthy, but clients still see HTTP 503. Check these causes in order.

| Cause | Signal | Fix |
| --- | --- | --- |
| A deployment restarts the servers | Short bursts of HTTP 503 during every release | Restart servers one by one, and let them finish open requests first |
| The health check fails, so the load balancer has no healthy server | HTTP 503 from the load balancer, not from your app | Check the health check URL and its timeout |
| A connection pool is full | HTTP 503 only under heavy traffic | Increase the pool or reduce slow queries |
| A gateway or CDN error page | The HTTP 503 page has the gateway name in it | Check the gateway logs, not only the app logs |

## 7. Maintenance Mode in Spring Boot

For a planned maintenance window, a filter that checks a flag is enough. Please test this code in your project, since we did not run it here.

```text
@Component
public class MaintenanceFilter extends OncePerRequestFilter {
    @Override
    protected void doFilterInternal(HttpServletRequest req, HttpServletResponse res,
                                    FilterChain chain) throws IOException, ServletException {
        if (maintenance.isOn()) {
            res.setStatus(503);
            res.setHeader("Retry-After", "120");
            res.setHeader("Cache-Control", "no-store");
            return;
        }
        chain.doFilter(req, res);
    }
}
```

## 8. Exercising HTTP 503 in Staging

Turn maintenance mode on in a test environment and call the API. Then check the *Retry-After* header, and that the API answers normally once maintenance is off.

```text
# Maintenance on: expect 503 and a Retry-After header
curl -i https://staging.example.com/projects

# After the wait, with maintenance off: expect 200
sleep 120 && curl -i https://staging.example.com/projects
```

## 9. Conclusion

HTTP 503 means the service is down for a short time, for example for maintenance or because of too much traffic. Send a *Retry-After* header and a short explanation. Use HTTP 500 for unexpected bugs and HTTP 429 when only one client sends too much. A client waits, retries with growing pauses, and stops after a few tries. For the codes around it, read the [status codes overview](https://restfulapi.net/http-status-codes/).

## 10. References

For deeper reading, these are the best places to go.

- [RFC 9110: HTTP Semantics, section 15.6.4 (HTTP 503 Service Unavailable)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.4)

- [RFC 9110, section 10.2.3 (Retry-After)](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)

- [RFC 9111: HTTP Caching, section 4.3.3 (Handling a Validation Response)](https://www.rfc-editor.org/rfc/rfc9111.html#section-4.3.3)

- [RFC 5861: HTTP Cache-Control Extensions for Stale Content](https://www.rfc-editor.org/rfc/rfc5861.html)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 503 Service Unavailable](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/503)

Happy Learning !!
