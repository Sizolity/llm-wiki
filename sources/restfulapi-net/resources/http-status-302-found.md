<!-- 来源: https://restfulapi.net/http-status-302-found/ | 分类: Resources | 原站标题: HTTP 302 Found | 发布: 2026-10-07 | 更新: 2026-10-07 -->

# HTTP 302 Found

***HTTP 302 Found* means that [the target resource is temporarily at a different URL](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.3), which the server puts in the *Location* header. **The client can follow that URL for the current request, but it keeps using the original URL for future requests because the move can change or end at any time.

In an API, HTTP 302 fits a temporary redirect of a GET request, for example from */invoices/1001/pdf* to a signed file-store URL. A POST, PUT or DELETE request needs another code. We send *HTTP 307 Temporary Redirect* when the client must repeat the same method and body, or *HTTP 303 See Other* when it should load a result with GET.

## 1. When to Send HTTP 302 in Response

We send HTTP 302 when a GET or HEAD request should go to another URL for a limited time, and the original URL stays the one clients store. In each of these cases the target changes over time:

- A download endpoint sends the client to a signed URL, which is a file-store URL with an expiry time and a signature that the file store checks. The signed URL changes on every call.

- A web app sends a signed-out user from a protected page to the login page. After the user posts the login form, the app answers that POST with HTTP 303, as section 2 explains.

- An OAuth 2.0 authorization server sends the browser back to the client app with the authorization code, which the [OAuth 2.0 examples](https://www.rfc-editor.org/rfc/rfc6749.html#section-1.7) show with HTTP 302.

- A resource is served from another host during maintenance.

The server [SHOULD send a *Location* header](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.3) with HTTP 302. Without *Location*, the client has no target URL and stops at the HTTP 302 response.

## 2. When Not to Send HTTP 302

We pick another code when the move is permanent or when the request has a body, because HTTP 302 allows clients to change a POST into a GET. The method-preserving codes are compared in [HTTP 307 vs 308](https://restfulapi.net/http-307-vs-308/).

| Situation | Send instead | Reason |
| --- | --- | --- |
| The resource moved for good | [*HTTP 301 Moved Permanently*](https://restfulapi.net/http-status-301-moved-permanently/) or *HTTP 308 Permanent Redirect* | Clients and search engines can update stored links, and caches can keep the redirect. |
| A POST, PUT or DELETE must reach the new URL unchanged | *HTTP 307 Temporary Redirect* | HTTP 307 forbids the client to change the method. |
| After a POST, the client should load a result or status page | *HTTP 303 See Other* | HTTP 303 tells every client to use GET for the next request. |
| A POST created a new resource | [*HTTP 201 Created*](https://restfulapi.net/http-status-201-created/) with *Location* | The client gets the result and the new URL in one response. |
| The login form POST with the user’s password succeeded | *HTTP 303 See Other* | OAuth security rules say a redirect after a credentials POST [SHOULD use HTTP 303 and MUST NOT use HTTP 307](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.12), so the password is never posted again. |

![Decision tree: if the new URL is permanent use HTTP 301 or 308; if the request is GET or HEAD use HTTP 302 Found; if a POST, PUT, DELETE or PATCH must keep its method and body use HTTP 307; otherwise use HTTP 303 See Other](../images/461e7a7d23-http-302-or-other-redirect-decision.png)

HTTP 302 is the right redirect for a temporary move of a GET or HEAD request.

## 3. Why HTTP 302 Can Turn a POST into a GET

Early browsers sent a POST to the new URL as a GET, so [RFC 9110 allows](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4) a client to change POST to GET after HTTP 301 or HTTP 302. The RFC allows the switch but does not require it, so clients behave differently. Browsers follow the [Fetch Standard](https://fetch.spec.whatwg.org/#http-redirect-fetch), which changes a POST to a GET with no body after HTTP 301 or HTTP 302 and keeps every other method.

### 3.1. What Five HTTP Clients Send After HTTP 302

The following example is a FastAPI 0.142.2 invoices API. Its endpoint */redirect/{code}* answers any method with HTTP 302, HTTP 303 or HTTP 307 and *Location: /echo*. The endpoint */echo* returns the method it got, the body size in bytes, and whether an *Authorization* header arrived. The full project is in the [http-status-302-found-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-302-found-example) folder on GitHub.

Let us send a POST, a PUT and a DELETE with an 18-byte JSON body and a bearer token through HTTP 302, using *curl -L* to follow the redirect:

```text
$ curl -sL -H 'Authorization: Bearer demo-token' -H 'Content-Type: application/json' -d '{"amount":"49.90"}' http://127.0.0.1:9182/redirect/302
{"method":"GET","body_bytes":0,"authorization":true}
$ curl -sL -X PUT -H 'Authorization: Bearer demo-token' -H 'Content-Type: application/json' -d '{"amount":"49.90"}' http://127.0.0.1:9182/redirect/302
{"method":"PUT","body_bytes":0,"authorization":true}
$ curl -sL -X DELETE -H 'Authorization: Bearer demo-token' -H 'Content-Type: application/json' -d '{"amount":"49.90"}' http://127.0.0.1:9182/redirect/302
{"method":"DELETE","body_bytes":0,"authorization":true}
```

We can see that curl 8.5.0 changed the POST to GET. With *-X PUT* and *-X DELETE*, curl kept the method name but dropped the body in both cases. The *authorization* field is *true* because curl kept the token on a redirect to the same host. The option *–post302* makes curl repeat a POST as a POST.

![Grid of what curl -L, Python requests and httpx, Node.js fetch and Java HttpClient send after HTTP 302 for POST, PUT and DELETE requests, compared with HTTP 307 where all clients keep the method and body](../images/a0f0705299-http-302-client-method-grid.png)

After HTTP 302, a POST becomes a GET in every client, and PUT and DELETE depend on the library.

Python requests 2.34.2 and httpx 0.28.1 send every method except HEAD as a GET after HTTP 302. The Node.js *fetch()* and Java 21 HttpClient change only POST. A PUT that arrives as a GET or with an empty body does not do what the client asked. An API should never answer a PUT or DELETE with HTTP 302.

## 4. The HTTP 302 Response: Location, Body and Caching

An HTTP 302 response needs only the status line and *Location*. The RFC says the response content [“usually contains a short hypertext note”](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.3) with a link to the new URL, for clients that do not follow redirects. API clients read *Location*, so we can send an empty body, as our FastAPI app does:

```text
$ curl -si http://127.0.0.1:9182/invoices/1001/pdf
HTTP/1.1 302 Found
date: Mon, 05 Oct 2026 04:24:45 GMT
server: uvicorn
content-length: 0
location: /storage/invoices/1001.pdf?expires=1791200000&sig=3f9a1c
cache-control: no-store
```

![Sequence diagram: the client sends GET /invoices/1001/pdf, the invoices API answers HTTP 302 Found with a Location header to a signed storage URL and Cache-Control no-store, and the client gets the PDF from the file store with HTTP 200](../images/3187d3c752-http-302-invoice-pdf-redirect-sequence.png)

The client follows the HTTP 302 once and starts at the original invoice URL again next time.

Notice that *Location* holds a relative reference, which the client [resolves against the request URL](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.2). We send an absolute URL when the target is on another host.

HTTP 302 is not [heuristically cacheable](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.1), so a cache does not store it on its own guess. A cache [can store it](https://www.rfc-editor.org/rfc/rfc9111.html#section-3) when the response allows that explicitly, for example with *Cache-Control: max-age=60*, *public*, *private* or an *Expires* header. Our response sends *Cache-Control: no-store*, which forbids every [cache](https://restfulapi.net/caching/) to keep it. The signed URL expires, and a stored redirect would send clients to a dead link.

## 5. Handling HTTP 302 in an API Client

Browsers and Python requests follow redirects by default, whereas [httpx](https://www.python-httpx.org/compatibility/) (*follow_redirects=False*) and [Java HttpClient](https://docs.oracle.com/en/java/javase/21/docs/api/java.net.http/java/net/http/HttpClient.html) (*Redirect.NEVER*) do not. A client that follows HTTP 302 also needs limits, because a redirect can loop or point to another host:

- Store and reuse the original URL, not the *Location* value.

- Stop after a fixed number of hops. A client SHOULD [detect redirect loops](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4), and requests gives up after 30 redirects by default.

- Do not send credentials to another host. In our run, requests and httpx kept *Authorization* on a same-host redirect and dropped it when HTTP 302 pointed from *127.0.0.1* to *localhost*.

- Turn off redirect following for requests with a body (POST, PUT, PATCH, DELETE), read *Location*, and decide in code whether to send the request again.

In requests, we pass *allow_redirects=False*, and the client returns the HTTP 302 response itself:

```text
import requests

payment_response = requests.post(
    "http://127.0.0.1:9182/redirect/302",
    json={"amount": "49.90"},
    allow_redirects=False,
    timeout=5,
)
print("requests:", payment_response.status_code, payment_response.headers["Location"])
```

In Node.js, *fetch()* takes *redirect: “manual”*; a browser returns an opaque response with status 0 instead, so browser code cannot read *Location*. In Java, we leave *followRedirects()* unset to keep *HttpClient.Redirect.NEVER*.

```text
const paymentResponse = await fetch("http://127.0.0.1:9182/redirect/302", {
  method: "POST",
  body: JSON.stringify({ amount: "49.90" }),
  headers: { "Content-Type": "application/json" },
  redirect: "manual",
});
console.log("fetch():", paymentResponse.status, paymentResponse.headers.get("Location"));
```

Both scripts print the redirect instead of following it:

```text
requests: 302 /echo
fetch(): 302 /echo
```

## 6. Sending HTTP 302 from FastAPI and Express

The FastAPI class [*RedirectResponse*](https://fastapi.tiangolo.com/advanced/custom-response/#redirectresponse) sends HTTP 307 unless we pass *status_code=302*. The second route serves the file that *Location* points to:

```text
from fastapi import FastAPI
from fastapi.responses import PlainTextResponse, RedirectResponse

app = FastAPI()


@app.get("/invoices/{invoice_id}/pdf")
def invoice_pdf(invoice_id: str):
    storage_url = f"/storage/invoices/{invoice_id}.pdf?expires=1791200000&sig=3f9a1c"
    response = RedirectResponse(storage_url, status_code=302)
    response.headers["Cache-Control"] = "no-store"
    return response


@app.get("/storage/invoices/{file_name}")
def stored_file(file_name: str):
    return PlainTextResponse(f"%PDF-1.7 (content of {file_name})", media_type="application/pdf")
```

In Express, [*res.redirect()*](https://expressjs.com/en/5x/api/response/#resredirect) sends HTTP 302 when we pass no status. Spring MVC sends HTTP 302 for a *“redirect:”* view name, through [*RedirectView*](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/view/RedirectView.html).

```text
const express = require("express");

const app = express();

app.get("/invoices/:id/pdf", (req, res) => {
  res.set("Cache-Control", "no-store");
  const storageUrl = "/storage/invoices/" + req.params.id + ".pdf?expires=1791200000&sig=3f9a1c";
  res.redirect(storageUrl);
});

app.listen(9183, "127.0.0.1", () => console.log("Express app on http://127.0.0.1:9183"));
```

## 7. Testing an HTTP 302 Redirect

A redirect test turns off redirect following, because otherwise it sees only the final HTTP 200 and misses a wrong status code. The FastAPI *TestClient* takes *follow_redirects=False*:

```text
from fastapi.testclient import TestClient

from app import app

client = TestClient(app, follow_redirects=False)


def test_invoice_pdf_is_a_temporary_redirect():
    response = client.get("/invoices/1001/pdf")
    assert response.status_code == 302
    assert response.headers["Location"].startswith("/storage/invoices/1001.pdf")
    assert response.headers["Cache-Control"] == "no-store"
```

From the command line, *curl -L* follows the chain, and *-w* prints where it ended:

```text
$ curl -sL -o invoice-1001.pdf -w 'status: %{http_code}, type: %{content_type}, redirects: %{num_redirects}\nfinal URL: %{url_effective}\n' http://127.0.0.1:9182/invoices/1001/pdf
status: 200, type: application/pdf, redirects: 1
final URL: http://127.0.0.1:9182/storage/invoices/1001.pdf?expires=1791200000&sig=3f9a1c
```

## 8. Conclusion

HTTP 302 fits temporary redirects of GET requests, such as a download link to a signed storage URL. Clients handle HTTP 302 differently for requests with a body, so for those we send HTTP 307 or HTTP 303. The other redirect and success codes are listed on the [HTTP status codes](https://restfulapi.net/http-status-codes/) page.

## 9. References

The RFC sections define what HTTP 302 allows; the Fetch Standard defines what browsers do with it.

- [RFC 9110: HTTP Semantics, section 15.4.3 (302 Found)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.3)

- [RFC 9110, section 15.4 (Redirection 3xx)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4)

- [RFC 9110, section 10.2.2 (Location)](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.2)

- [RFC 9111: HTTP Caching, section 3 (Storing Responses in Caches)](https://www.rfc-editor.org/rfc/rfc9111.html#section-3)

- [RFC 9700: Best Current Practice for OAuth 2.0 Security, section 4.12](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.12)

- [Fetch Standard: HTTP-redirect fetch](https://fetch.spec.whatwg.org/#http-redirect-fetch)

- [The curl man page (-L, –post302)](https://curl.se/docs/manpage.html)

- [MDN: 302 Found](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/302)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-302-found-example)
