<!-- 来源: https://restfulapi.net/http-status-504-gateway-timeout/ | 分类: Resources | 原站标题: HTTP 504 Gateway Timeout | 发布: 2026-10-07 | 更新: 2026-10-07 -->

# HTTP 504 Gateway Timeout

***HTTP 504 Gateway Timeout* tells the client that a gateway or proxy [did not receive a timely response from an upstream server](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.5) it needed to complete the request. **The upstream server is the one the proxy forwards our request to, in most setups our own app. The proxy waits with timers, one for the TCP connection and one for the gap between two reads, and HTTP 504 means one ran out.

Our API code rarely sends HTTP 504 itself; nginx or a cloud load balancer in front of the app sends it. The fix is either a faster endpoint or background processing with an [HTTP 202 Accepted](https://restfulapi.net/http-status-202-accepted/) response. A client can repeat a GET after a pause, but a POST that timed out may already be done, as our example shows.

A website visitor who sees a 504 page cannot fix it from the browser, because the site took too long to answer its own proxy. Trying again in a few minutes is the only option.

## 1. When to Send HTTP 504 in Response

Send HTTP 504 only from a component that forwards the request to another server and stops waiting for it, which is the job of a reverse proxy. Our own API qualifies only when it forwards a call to another HTTP server, such as a shipping provider, and gives up after a fixed deadline. That rule for APIs is our recommendation, since the RFC lists no cases.

In nginx, three directives set the waiting limits, and each one defaults to 60 seconds:

- The directive [*proxy_connect_timeout*](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_connect_timeout) limits the TCP connection setup to the app; on most systems it cannot go above 75 seconds.

- The directive [*proxy_read_timeout*](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_read_timeout) limits the gap between two reads from the app, not the whole response.

- The directive [*proxy_send_timeout*](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_send_timeout) limits the gap between two writes of the request to the app.

When the proxy got a broken answer instead of a late one, the right code is [HTTP 502 Bad Gateway](https://restfulapi.net/http-status-502-bad-gateway/).

## 2. When Not to Send HTTP 504

A timeout inside our own app is not a gateway timeout, because no other server failed to answer. If the app sends HTTP 504 for its own slow database, everyone who reads the logs blames the proxy. Each of those cases has a code of its own:

| What was slow | Status code | Why |
| --- | --- | --- |
| Our own database query or processing, past the app’s own budget | [*HTTP 503 Service Unavailable*](https://restfulapi.net/http-status-503-service-unavailable/) with *Retry-After* | The app is temporarily unable to answer and can say when to try again. |
| An unexpected hang caused by a bug | [*HTTP 500 Internal Server Error*](https://restfulapi.net/http-status-500-internal-server-error/) | The fault is in the code that answers. |
| Work that always takes minutes, such as an export | *HTTP 202 Accepted* plus a status URL | The client polls instead of holding a connection open. |
| The client sends its request body too slowly | [*HTTP 408 Request Timeout*](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.9) | The client was slow; nginx sends HTTP 408 when *client_body_timeout* expires. |

For the export row, the app starts the job in the background, answers at once, and points to a status resource with the *Location* header:

```text
@app.post("/exports", status_code=202)
async def start_export(response: Response):
    export_id = str(uuid.uuid4())[:8]
    EXPORTS[export_id] = {"id": export_id, "status": "RUNNING"}
    task = asyncio.create_task(run_export(export_id))
    BACKGROUND_TASKS.add(task)
    task.add_done_callback(BACKGROUND_TASKS.discard)
    response.headers["Location"] = f"/exports/{export_id}"
    return EXPORTS[export_id]
```

The POST returned in 0.002 seconds with *location: /exports/0d83f2cf* and *{“id”:”0d83f2cf”,”status”:”RUNNING”}*, and a GET on that URL 7 seconds later returned *“status”:”DONE”*.

## 3. Connect Timeout or Read Timeout: Reading the nginx Logs

A connect timeout means the app host did not accept the TCP connection at all. A read timeout means the app accepted the request and was still working when nginx gave up.

Our test setup gives nginx 1.24.0 short demo values, *proxy_connect_timeout 2s* and *proxy_read_timeout 3s*, and puts it in front of a FastAPI 0.142.2 orders app. Code, run script and captured output are in [http-status-504-gateway-timeout-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-504-gateway-timeout-example) on GitHub. A *curl -i* request for a report that needs 5 seconds came back after 3.0 seconds with a JSON body, which section 6 builds with *error_page*:

```text
HTTP/1.1 504 Gateway Time-out
Server: nginx/1.24.0 (Ubuntu)
Content-Type: application/problem+json
Content-Length: 258
X-Request-Id: 65c524a410c6c4d7b73e8675e1706e3e
```

The reason phrase from nginx is “Gateway Time-out”, not the RFC’s “Gateway Timeout”, so client code checks the number and ignores the text. In the error log, the first line comes from the slow report. The second comes from a port with a full accept queue, the kernel list of connections waiting for the app to accept them.

```text
upstream timed out (110: Connection timed out) while reading response header from upstream, request: "GET /reports/sales?seconds=5 HTTP/1.1"
upstream timed out (110: Connection timed out) while connecting to upstream, request: "GET /legacy/status HTTP/1.1"
```

For “while connecting”, we check that the app host is up and that a firewall allows the port. For “while reading response header”, we look for the slow query or the slow external call inside the app. Our example logs two nginx timing variables, and a dash shows the step that never finished:

```text
log_format timing '"$request" status=$status upstream_status=$upstream_status '
                  'upstream_connect_time=$upstream_connect_time '
                  'upstream_header_time=$upstream_header_time request_time=$request_time';
```

```text
"GET /reports/sales?seconds=5 HTTP/1.1" status=504 upstream_status=504 upstream_connect_time=0.000 upstream_header_time=- request_time=3.003
"GET /legacy/status HTTP/1.1" status=504 upstream_status=504 upstream_connect_time=- upstream_header_time=- request_time=2.002
"GET /reports/export HTTP/1.1" status=200 upstream_status=200 upstream_connect_time=0.000 upstream_header_time=0.014 request_time=8.019
```

The last line is a streaming export that sent one line every 2 seconds for 8 seconds and finished with HTTP 200. The read timer restarts after every read, so a long response passes as long as data keeps arriving.

## 4. The App Keeps Working After an HTTP 504 Gateway Timeout

When nginx gives up, it closes its connection to the app, but in our FastAPI app the handler kept running. Our POST */orders* handler saved the order and waited 5 seconds for a slow payment call. The client got HTTP 504 after 3 seconds, while the app log recorded both steps:

```text
19:03:11 app order 8dcc77d1 saved
19:03:16 app order 8dcc77d1 response ready
```

A *GET /orders* a few seconds later returned *{“count”:1,”orders”:[{“id”:”8dcc77d1″,”status”:”CREATED”}]}*. The client saw a failure, while the server created the order.

![Timeline from 0 to 5 seconds: the app saves an order at 0 s, nginx stops waiting at 3 s and the client gets HTTP 504, the app finishes its 201 response at 5 s](../images/58db1cb45b-http-504-timeline-app-keeps-working.png)

The client got HTTP 504 at 3 seconds, but the order was already saved and the app finished at 5 seconds.

### 4.1. Which Requests a Client May Repeat

A blind retry of that POST creates a second order. A client should not repeat a request with a [non-idempotent](https://restfulapi.net/idempotent-rest-apis/) method [unless it knows the repeat is safe](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2). For POST, the client sends an *Idempotency-Key* header, or it checks the state with a GET before it tries again. Our example does not implement keys; the rules for a repeat that arrives while the first request still runs are in [Idempotency Key in REST API](https://restfulapi.net/idempotency-keys-in-rest-apis/).

GET, PUT and DELETE requests can be retried with exponential backoff and a cap on attempts. The retry client on the [HTTP 502](https://restfulapi.net/http-status-502-bad-gateway/) page handles HTTP 504 in the same loop. The HTTP 504 from nginx carries no *Retry-After* header, so the client picks its own delay. A retry right after a read timeout often hits the same slow query, so the first wait should be several seconds.

## 5. Choosing Timeout Values for Each Hop

Every hop on the path has its own timer: the client library, the cloud load balancer, nginx, the app and the database driver. The innermost hop should give up first, because only the app knows what was slow and can say so in the response.

![Bar chart of example timeouts: client 40 s, load balancer idle 35 s, nginx read timeout 30 s, app request budget 25 s, database query 20 s](../images/80bad1c8dc-http-504-timeout-budget-layers.png)

Each inner hop gives up before the hop in front of it, so the app can still send a specific error.

In our example, the inventory endpoint has a 2-second budget, shorter than the 3-second *proxy_read_timeout*. The handler wraps the slow query in *asyncio.wait_for()* and answers with HTTP 503 when the budget runs out:

```text
import asyncio
import logging

from fastapi import FastAPI, Response
from fastapi.responses import JSONResponse, StreamingResponse

log = logging.getLogger("orders")
app = FastAPI(title="Orders API")
INVENTORY_BUDGET_SECONDS = 2.0


async def slow_inventory_query():
    await asyncio.sleep (10)
    return {"sku": "A-100", "available": 7}


@app.get("/inventory")
async def inventory():
    try:
        return await asyncio.wait_for(slow_inventory_query(), timeout=INVENTORY_BUDGET_SECONDS)
    except asyncio.TimeoutError:
        log.info("inventory query cancelled after %.1f s", INVENTORY_BUDGET_SECONDS)
        return JSONResponse(
            status_code=503,
            media_type="application/problem+json",
            headers={"Retry-After": "10"},
            content={
                "type": "https://example.com/problems/inventory-slow",
                "title": "Service Unavailable",
                "status": 503,
                "detail": "The inventory database did not answer within 2 seconds.",
            },
        )
```

```text
HTTP/1.1 503 Service Unavailable
Server: nginx/1.24.0 (Ubuntu)
Content-Type: application/problem+json
Content-Length: 164
retry-after: 10

{"type":"https://example.com/problems/inventory-slow","title":"Service Unavailable","status":503,"detail":"The inventory database did not answer within 2 seconds."}
```

The client got a specific error after 2.0 seconds instead of a generic HTTP 504 after 3.0 seconds. The function *asyncio.wait_for()* cancels the awaiting code in the app. A real database driver may keep the query running on the database server, so we also set a statement timeout in the database.

A known slow endpoint gets a longer limit in its own location block, not a higher limit for every endpoint. Our yearly report needs 5 seconds and returned HTTP 200 after 5.0 seconds with this block:

```text
location /reports/yearly {
    proxy_pass http://127.0.0.1:9504;
    proxy_read_timeout 10s;
}
```

## 6. Problem Details Body for HTTP 504

The stock nginx page for HTTP 504 is HTML. An API should return [Problem Details (RFC 9457)](https://www.rfc-editor.org/rfc/rfc9457.html), and the *status* member has to [match the real status code](https://www.rfc-editor.org/rfc/rfc9457.html#section-3.1.2). Our nginx config catches the timeout with *error_page* and a named location:

```text
error_page 504 = @gateway_timeout;

location @gateway_timeout {
    default_type application/problem+json;
    add_header X-Request-Id $request_id always;
    return 504 '{"type":"https://example.com/problems/upstream-timeout","title":"Gateway Timeout","status":504,"detail":"The orders service did not answer within the gateway time limit.","instance":"$request_uri","request_id":"$request_id"}\n';
}
```

For the slow report, nginx returned this body with the 504 headers from section 3:

```text
{"type":"https://example.com/problems/upstream-timeout","title":"Gateway Timeout","status":504,"detail":"The orders service did not answer within the gateway time limit.","instance":"/reports/sales?seconds=5","request_id":"65c524a410c6c4d7b73e8675e1706e3e"}
```

The *detail* text does not promise that nothing happened, because the POST case shows that the app may still finish the work.

## 7. Testing HTTP 504 Before Production

A test for HTTP 504 needs an endpoint that is slower than a short proxy timeout. After *pip install -r requirements.txt* in a virtual environment, one command runs every case:

```text
./run-demo.sh
```

The eight cases are the fast report, the slow report, the slow POST, the connect timeout, the streaming export, the inventory budget, the yearly report and the export job. A CI test asserts that the timeout response uses *application/problem+json*.

## 8. Conclusion

A proxy that returns HTTP 504 stopped waiting, and the work behind it may still succeed. We keep each inner timeout shorter than the one in front of it, so the app can answer slow internal calls with HTTP 503 before the proxy gives up. Clients retry a POST after HTTP 504 only with an idempotency key. For HTTP 500, HTTP 503 and the rest, see the [HTTP status codes](https://restfulapi.net/http-status-codes/) list.

## 9. References

The RFC sections define HTTP 504 and the retry rules, and the nginx proxy module page lists the default value of every timeout we changed in the example.

- [RFC 9110: HTTP Semantics, section 15.6.5 (504 Gateway Timeout)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.5)

- [RFC 9110, section 9.2.2 (Idempotent Methods)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

- [RFC 9110, section 15.5.9 (408 Request Timeout)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.9)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [The nginx ngx_http_proxy_module documentation](https://nginx.org/en/docs/http/ngx_http_proxy_module.html)

- [AWS: Troubleshoot your Application Load Balancers (HTTP 504)](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-troubleshooting.html#http-504-issues)

- [MDN: 504 Gateway Timeout](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/504)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-504-gateway-timeout-example)
