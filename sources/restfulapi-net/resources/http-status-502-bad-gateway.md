<!-- 来源: https://restfulapi.net/http-status-502-bad-gateway/ | 分类: Resources | 原站标题: HTTP 502 Bad Gateway | 发布: 2026-10-07 | 更新: 2026-10-07 -->

# HTTP 502 Bad Gateway

***HTTP 502 Bad Gateway* means that a server acting as a gateway or proxy [received an invalid response from the server behind it](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.3). **That server is called the upstream server: the one the proxy forwards our request to. In practice, proxies such as nginx send the same code when they cannot connect to the app at all, or when the app drops the connection before it answers.

The status code comes from the component in front of our API (nginx, HAProxy, a cloud load balancer or an API gateway), not from the API code. Our own app answers with [HTTP 500](https://restfulapi.net/http-status-500-internal-server-error/) for its bugs and with [HTTP 503](https://restfulapi.net/http-status-503-service-unavailable/) when it is temporarily unable to work. A client can retry a GET, PUT or DELETE request after a short wait, but a POST request needs an idempotency key before any retry.

If you saw this error while visiting a website, the problem is on the site’s servers, not on your computer, so reload the page in a minute.

## 1. When to Send HTTP 502 in Response

Only an [intermediary](https://www.rfc-editor.org/rfc/rfc9110.html#section-3.7) sends HTTP 502: a gateway (a reverse proxy such as nginx in front of our app) or a forward proxy that clients use to reach other servers. In our example, nginx sends HTTP 502 in these cases:

- The app does not accept the TCP connection because the process is down or listens on another port.

- The app closes or resets the connection before it sends a complete response header.

- The app sends a response header that is invalid or larger than the proxy’s header buffer.

Our API code sends HTTP 502 only when the API itself works as a gateway. For example, the payment provider behind our */payments* endpoint answers with an HTML page instead of JSON. That use is our recommendation; the RFC defines the code but lists no such cases.

HTTP 502 means the gateway got a broken answer or a broken connection, whereas [HTTP 504 Gateway Timeout](https://restfulapi.net/http-status-504-gateway-timeout/) means the gateway stopped waiting for an answer.

## 2. When Not to Send HTTP 502

An app that returns HTTP 502 for its own errors makes the proxy look guilty. With [*proxy_intercept_errors*](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_intercept_errors) off (the default), nginx forwards the app’s HTTP 502 unchanged, so the search starts in the wrong place. Each of the app’s own failures has a better code:

| Situation in our own app | Send instead | Reason |
| --- | --- | --- |
| An unhandled exception or a bug | [*HTTP 500 Internal Server Error*](https://restfulapi.net/http-status-500-internal-server-error/) | The server that answers is the one that failed. |
| The database is down, or the app is overloaded or in maintenance | [*HTTP 503 Service Unavailable*](https://restfulapi.net/http-status-503-service-unavailable/) with *Retry-After* | The condition is temporary and the client can wait. |
| One client sends too many requests | [*HTTP 429 Too Many Requests*](https://restfulapi.net/http-status-429-too-many-requests/) | Only that client has to slow down. |

## 3. Causes of HTTP 502 Bad Gateway and Their nginx Log Lines

The client gets the same HTTP 502 for every cause, so the cause is in the nginx error log. Each failure writes one line, and the words after “while” name the step at which nginx lost the app’s answer.

The following example runs nginx 1.24.0 in front of a FastAPI 0.142.2 orders app with endpoints that fail on purpose. The project, with its run script and captured output, is in the [http-status-502-bad-gateway-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-502-bad-gateway-example) folder on GitHub.

![Sequence diagram of a client, nginx and an app with four numbered failure points: TCP connect refused, connection closed or reset before headers, header too big, and connection closed mid-body, each with its nginx error.log message](../images/76ec6ba592-http-502-failure-points-nginx.png)

Failures before the response header reach the client as HTTP 502; a failure mid-body leaves the client with a cut-off HTTP 200.

Four of the five failures in the example end in HTTP 502, and one ends in a broken HTTP 200:

| Case | Client gets | nginx error.log message |
| --- | --- | --- |
| App not running | HTTP 502 | connect() failed (111: Connection refused) while connecting to upstream |
| App process exits before it answers | HTTP 502 | upstream prematurely closed connection while reading response header from upstream |
| App exits without reading a 900 KB request body, so the kernel sends a TCP reset | HTTP 502 | recv() failed (104: Connection reset by peer) while reading response header from upstream |
| App sends a 16 KB response header | HTTP 502 | upstream sent too big header while reading response header from upstream |
| App exits halfway through the response body | HTTP 200 with a cut-off body | upstream prematurely closed connection while reading upstream |

A full log line also names the request and the upstream address. On a default Linux install the file is */var/log/nginx/error.log*; the example runs nginx with its own prefix, so the file is *logs/error.log* in the project folder.

```text
2026/10/04 18:43:39 [error] 11435#11435: *3 connect() failed (111: Connection refused) while connecting to upstream, client: 127.0.0.1, server: , request: "GET /orders/1001 HTTP/1.1", upstream: "http://127.0.0.1:9502/orders/1001", host: "127.0.0.1:8502"
```

The words “connecting to upstream” mean nginx never reached the app, so we check that the process listens on the address in *proxy_pass*. The words “reading response header” mean the app took the request and failed, so the app’s own log shows the crash. The access log cannot separate the four HTTP 502 cases, because our *$upstream_status* field shows *502* for each of them:

```text
log_format upstream '$remote_addr "$request" status=$status '
                    'upstream=$upstream_addr upstream_status=$upstream_status '
                    'upstream_time=$upstream_response_time request_id=$request_id';
```

Large response headers come from big cookies or long JWTs. The directive [*proxy_buffer_size*](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_buffer_size) defaults to one memory page (4 KB or 8 KB), and nginx treats a larger header as an invalid response. With these settings, the same 16 KB header passed with HTTP 200:

```text
proxy_buffer_size 32k;
proxy_buffers 8 32k;
proxy_busy_buffers_size 64k;
```

In the mid-body case, the proxy had already forwarded the status line and headers, so the client held HTTP 200 when the app died. The command *curl* stopped with error 18 after 3,012 bytes. The proxy can send an error or try another server [only while nothing has been sent to the client yet](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_next_upstream).

### 3.1. Keep-Alive Timeout Shorter Than the Load Balancer’s Idle Timeout

A load balancer reuses idle connections to the app. With the uvicorn default of 5 seconds and a 60-second idle timeout on the load balancer, a request can arrive on a connection that the app is closing. The load balancer answers that request with HTTP 502. AWS [documents this cause for its Application Load Balancer](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-troubleshooting.html#http-502-issues). Set the app’s keep-alive longer than the idle timeout, for example *uvicorn –timeout-keep-alive 65* behind a 60-second idle timeout.

## 4. What the HTTP 502 Response Should Contain

The default nginx body for HTTP 502 is a small HTML page that an API client cannot parse. A 5xx response [ought to explain the error and say whether it is temporary](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6). For an API, the format is [Problem Details (RFC 9457)](https://www.rfc-editor.org/rfc/rfc9457.html) with the media type *application/problem+json*.

In nginx, *error_page* can send the request to a named location, which is a location block with an @ name that only nginx itself can jump to. That location returns the JSON body. The variable *$request_uri* goes into the body without escaping, so a request path with a double quote breaks the JSON. For public APIs, leave *instance* out or set it to a fixed value.

```text
location / {
    proxy_pass http://orders_api;
    proxy_set_header X-Request-Id $request_id;
    error_page 502 = @bad_gateway;
}

location @bad_gateway {
    default_type application/problem+json;
    add_header Retry-After 5 always;
    add_header X-Request-Id $request_id always;
    return 502 '{"type":"https://example.com/problems/upstream-unavailable","title":"Bad Gateway","status":502,"detail":"The orders service did not return a valid response. Try again in a few seconds.","instance":"$request_uri","request_id":"$request_id"}\n';
}
```

With the app stopped, the proxy answers in JSON:

```text
HTTP/1.1 502 Bad Gateway
Server: nginx/1.24.0 (Ubuntu)
Content-Type: application/problem+json
Content-Length: 261
Retry-After: 5
X-Request-Id: 89eaa4b410480a3c9f61caec40712b3f

{"type":"https://example.com/problems/upstream-unavailable","title":"Bad Gateway","status":502,"detail":"The orders service did not return a valid response. Try again in a few seconds.","instance":"/orders/1001","request_id":"89eaa4b410480a3c9f61caec40712b3f"}
```

We can see that the *detail* field says the problem is temporary. The *request_id* value matches the *X-Request-Id* header that nginx also forwards to the app. The header [*Retry-After*](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3) has a defined meaning only for HTTP 503 and redirects, so on HTTP 502 it is our own hint to the client. Keep upstream addresses and stack traces out of the body.

## 5. Retrying a Request After HTTP 502

A retry is safe when sending the request twice has the same effect as sending it once. Such methods are called [idempotent](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2) (PUT, DELETE, GET, HEAD and OPTIONS), and a client should not repeat any other request unless it knows a repeat is safe. An HTTP 502 does not say whether the app finished the work, so a POST is retried only with an [*Idempotency-Key*](https://restfulapi.net/idempotency-keys-in-rest-apis/) header that lets the server detect the duplicate.

![Decision tree: after HTTP 502, 503 or 504, retry only idempotent methods or a POST with an Idempotency-Key, wait for Retry-After or use exponential backoff with jitter, at most 4 attempts](../images/30b5845f91-http-502-client-retry-decision.png)

Retry only requests that are safe to repeat, and wait before each attempt.

The client in our example (httpx 0.28.1) waits for the *Retry-After* value when the header is present. Otherwise it waits for a random time between zero and a limit that doubles with each attempt, which is called full jitter.

```text
import random
import sys
import time

import httpx

RETRYABLE_STATUS = {502, 503, 504}
IDEMPOTENT_METHODS = {"GET", "HEAD", "OPTIONS", "PUT", "DELETE"}


def wait_seconds(response, attempt):
    retry_after = response.headers.get("Retry-After")
    if retry_after is not None and retry_after.isdigit():
        return int(retry_after)
    # Exponential backoff with full jitter: 0-0.5 s, 0-1 s, 0-2 s, ...
    return random.uniform(0, 0.5 * 2 ** attempt)


def send_with_retry(client, method, url, max_attempts=4, **kwargs):
    headers = kwargs.get("headers") or {}
    retry_allowed = method in IDEMPOTENT_METHODS or "Idempotency-Key" in headers
    for attempt in range(max_attempts):
        response = client.request(method, url, **kwargs)
        print(f"attempt {attempt + 1}: {method} {url} -> {response.status_code}")
        last_attempt = attempt == max_attempts - 1
        if response.status_code not in RETRYABLE_STATUS or not retry_allowed or last_attempt:
            return response
        delay = wait_seconds(response, attempt)
        print(f"  waiting {delay:.2f} s before the next attempt")
        time.sleep (delay)
    return response


if __name__ == "__main__":
    base_url = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:8503"
    with httpx.Client(base_url=base_url, timeout=15.0) as client:
        payment_response = send_with_retry(client, "POST", "/orders/1001/payments", json={"amount": "49.90"})
        print(payment_response.status_code, payment_response.headers.get("Content-Type"))
        order_response = send_with_retry(client, "GET", "/orders/1001")
        print(order_response.text)
```

We started the client while the app was down and started the app 3 seconds later. Notice that the POST failed once and stayed failed, whereas the GET waited 5 seconds and succeeded.

```text
attempt 1: POST /orders/1001/payments -> 502
502 application/problem+json
attempt 1: GET /orders/1001 -> 502
  waiting 5.00 s before the next attempt
attempt 2: GET /orders/1001 -> 200
{"id":"1001","status":"SHIPPED","total":"49.90","currency":"EUR"}
```

The proxy retries as well. With several servers in an upstream block, nginx passes a request to the next server after a connection error or a timeout (the default of *proxy_next_upstream*). By default it does not pass on a POST, LOCK or PATCH request that already reached an app; adding *non_idempotent* to *proxy_next_upstream* changes that.

## 6. How to Reproduce and Test HTTP 502

To reproduce HTTP 502 by hand, we start the app and nginx from the example folder, stop the app, and call the proxy:

```text
.venv/bin/uvicorn app:app --host 127.0.0.1 --port 9502 &
mkdir -p logs tmp && nginx -p "$PWD" -c "$PWD/nginx.conf"
pkill -f "uvicorn app:app --host 127.0.0.1 --port 9502"
curl -i http://127.0.0.1:8502/orders/1001
tail -n 1 logs/error.log
```

The script *run-demo.sh* runs all five failure cases. An integration test stops the app container and asserts that the gateway returns *application/problem+json* and that the client retries the GET but not the POST.

## 7. Conclusion

HTTP 502 is the proxy’s report that it could not get a usable answer from our app. We find the cause in the proxy’s error log and return Problem Details instead of an HTML page. Clients retry only the requests that are safe to repeat. The full list of codes is on the [HTTP status codes](https://restfulapi.net/http-status-codes/) page.

## 8. References

For the meaning of HTTP 502 and the retry rules, the RFC sections are the source; for the log messages and the *proxy_next_upstream* behavior, the nginx module pages give the defaults we used.

- [RFC 9110: HTTP Semantics, section 15.6.3 (502 Bad Gateway)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.3)

- [RFC 9110, section 3.7 (Intermediaries)](https://www.rfc-editor.org/rfc/rfc9110.html#section-3.7)

- [RFC 9110, section 9.2.2 (Idempotent Methods)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [The nginx ngx_http_proxy_module documentation](https://nginx.org/en/docs/http/ngx_http_proxy_module.html)

- [AWS: Troubleshoot your Application Load Balancers (HTTP 502)](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-troubleshooting.html#http-502-issues)

- [MDN: 502 Bad Gateway](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/502)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-502-bad-gateway-example)
