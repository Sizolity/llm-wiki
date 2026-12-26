<!-- 来源: https://restfulapi.net/http-status-301-moved-permanently/ | 分类: Resources | 原站标题: HTTP Status 301 (Moved Permanently) | 发布: 2020-07-18 | 更新: 2026-09-27 -->

# HTTP Status 301 (Moved Permanently)

*HTTP 301 (Moved Permanently)* announces that the resource has a new address for good, and clients should use the new address from now on. The server puts the new address in the *Location* header. The rule is defined in [RFC 9110 section 15.4.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.2), the official HTTP specification.

Use HTTP 301 when a URL moves forever, for example from */v1/projects/42* to */v2/projects/42*, or from *http* to *https*. Many older tutorials say HTTP 301 keeps the request method. That is not true: a client may turn a *POST* into a *GET* after an HTTP 301. If the method must stay the same, use HTTP 308.

Clients that receive HTTP 301 should send the request again to the new address, and update its saved links. Most HTTP clients and browsers do the first part automatically.

## 1. When to Send HTTP 301 in Response

Send HTTP 301 when the same resource now lives at a different address and will stay there. The smallest valid answer is the status line and the *Location* header:

```text
HTTP/1.1 301 Moved Permanently
Location: https://api.example.com/v2/projects/42
```

These are the usual cases:

- An API path changed, but the data did not, for example */v1/projects/42* to */v2/projects/42*.

- A site moved from *http* to *https*. Add the *Strict-Transport-Security* header, which tells browsers to always use *https* for this site, so they skip the redirect next time.

- You chose one form of a URL, for example without a trailing slash, and send the other form to it.

- A website was restructured, and old page addresses point to new ones. Google treats a permanent redirect as a strong sign that the new URL is the main one ([Google redirect guide](https://developers.google.com/search/docs/crawling-indexing/301-redirects)).

The figure shows the client being sent from the old address to the new one:

![Three step diagram of a client calling an old v1 URL, receiving 301 Moved Permanently with a Location header, and repeating the request at the v2 URL](../images/ae821df17b-http-301-api-path-move.png)

An HTTP 301 response tells the client the permanent address of the resource.

```text
GET /v1/projects/42 HTTP/1.1
Host: api.example.com
Accept: application/json

HTTP/1.1 301 Moved Permanently
Location: https://api.example.com/v2/projects/42
Cache-Control: max-age=3600
Content-Length: 0

GET /v2/projects/42 HTTP/1.1
Host: api.example.com

HTTP/1.1 200 OK
Content-Type: application/json

{ "id": 42, "name": "Apollo Migration" }
```

## 2. When Not to Send HTTP 301

Two questions decide which redirect code is right: is the move permanent, and may the client change *POST* to *GET*? The grid shows the four answers.

![Two by two grid: HTTP 301 is permanent and may change POST to GET, HTTP 302 is temporary and may change the method, HTTP 308 is permanent and keeps the method, HTTP 307 is temporary and keeps the method](../images/ad576676d1-http-redirect-codes-grid.png)

Two questions pick the redirect code: is the move permanent, and must the method stay the same?

| Case | Status to send | Reason |
| --- | --- | --- |
| A *POST*, *PUT* or *DELETE* endpoint moved for good | *HTTP 308 Permanent Redirect* ([section 15.4.9](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.9)) | The client keeps the method and the body. |
| The move is only for a short time | *HTTP 302 Found* or *HTTP 307 Temporary Redirect* ([section 15.4.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.3), [section 15.4.8](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.8)) | Clients should keep using the old address. |
| The new version returns different data | No redirect. Keep the old version running for a while | Old clients cannot read the new format. |
| The resource is gone and has no new address | [*HTTP 404*](https://restfulapi.net/http-status-404-not-found/) or HTTP 410 Gone | There is nowhere to send the client. |
| The client’s stored copy is still current | [*HTTP 304 Not Modified*](https://restfulapi.net/http-status-304-not-modified/) | HTTP 304 is not a redirect, even though it is a 3xx code. |

### 2.1. Why a Redirected POST Can Lose Its Data

Many clients turn a *POST* into a *GET* after an HTTP 301, which RFC 9110 allows ([section 15.4.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.2)). The *GET* has no body, so a request that should create a project creates nothing. The client may even report success, because the *GET* returns HTTP 200. HTTP 308 tells the client to repeat the same request, with the same method and body, at the new address. The figure shows the difference.

![Four step diagram showing a POST redirected by 301 being resent as a GET and losing its body, and a 308 redirect repeating the POST with its body](../images/e83ff8300d-http-301-vs-308-post.png)

Use HTTP 308 when a request that changes data must keep its method and body.

```text
POST /v1/projects HTTP/1.1
Host: api.example.com
Content-Type: application/json

{ "name": "Website Redesign" }

HTTP/1.1 308 Permanent Redirect
Location: https://api.example.com/v2/projects
```

### 2.2. When a New API Version Needs No Redirect

HTTP 301 says that the same resource lives at a new address. If version 2 of your API returns a different data format, a redirect hands old clients a response they cannot read. In that case, keep version 1 running and announce its end with the *Deprecation* header ([RFC 9745](https://www.rfc-editor.org/rfc/rfc9745.html)) and the *Sunset* header ([RFC 8594](https://www.rfc-editor.org/rfc/rfc8594.html)). Our [API deprecation guide](https://restfulapi.net/breaking-changes-and-api-deprecation/) explains the steps.

## 3. Shaping the HTTP 301 Response

An HTTP 301 needs very little, but each part matters. We recommend these parts:

- *Location* with the new address. RFC 9110 says the server should send it ([section 15.4.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.2)). It may be a full URL or a path; the client resolves a path against the old URL ([section 10.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.2)).

- *Cache-Control* with a *max-age* you choose on purpose. Browsers and caches may keep an HTTP 301 for a long time even without this header, because RFC 9110 calls it *heuristically cacheable*. Start with a short time, such as one hour, until you are sure the new address is final.

- An empty body, or a short HTML page with a link to the new address for old browsers.

## 4. Following an HTTP 301 Redirect

Following the redirect is normal and correct. These steps keep it safe and fast:

1. Send the request again to the address in *Location*. RFC 9110 allows clients to do this automatically ([section 15.4.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.2)).

2. Update saved links, configuration and bookmarks to the new address, so later calls skip the redirect.

3. Stop after a few redirects in a row. RFC 9110 says clients should detect redirect loops ([section 15.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4)). Most clients stop after a fixed number, such as 20 in many browsers or the limit you set with *curl –max-redirs*.

4. Be careful with login data. When the redirect goes to another domain, many clients drop the *Authorization* header and cookies on purpose, so the request may arrive without login.

## 5. Debugging Unwanted Redirects

Unexpected redirects are usually caused by a small difference in the URL. The table lists the common cases.

| Reason | Symptom | Remedy |
| --- | --- | --- |
| *http* instead of *https* | Every call gets HTTP 301 to the *https* address | Use *https* in the base URL |
| A trailing slash | */projects/* redirects to */projects* | Use the exact form from the documentation |
| A cached HTTP 301 from an old setup | The browser goes to the wrong address, but curl does not | Clear the browser cache; on the server, use a short *max-age* next time |
| A redirect chain | */v1* goes to */v2*, which goes to */v3* | Point every old address straight to the final one |
| A *POST* turned into a *GET* | The data was not saved, but the client got HTTP 200 | Use HTTP 308 on the server, or call the new URL directly |

## 6. Framework Code for HTTP 301

The examples show Spring Boot, Express and nginx. None of this code was executed for the article, so test it in your project.

```text
// Spring Boot
@GetMapping("/v1/projects/{id}")
public ResponseEntity<Void> moved(@PathVariable long id) {
    return ResponseEntity.status(HttpStatus.MOVED_PERMANENTLY)
            .location(URI.create("/v2/projects/" + id))
            .cacheControl(CacheControl.maxAge(Duration.ofHours(1)))
            .build();
}
```

```text
// Node.js with Express
app.get('/v1/projects/:id', (req, res) => {
  res.set('Cache-Control', 'max-age=3600');
  res.redirect(301, '/v2/projects/' + req.params.id);
});
```

```text
# nginx
location ~ ^/v1/projects/(\d+)$ {
    return 301 /v2/projects/$1;
}

# Permanent redirect that keeps the method
location /v1/projects {
    return 308 /v2/projects;
}
```

## 7. Reproducing HTTP 301

You can see a real HTTP 301 from the free test site *httpbin.org*, which has a */redirect-to* address for this purpose. This is real output from October 2, 2026, shortened:

```text
$ curl -sI "http://httpbin.org/redirect-to?url=https%3A%2F%2Fhttpbin.org%2Fget&status_code=301"
HTTP/1.1 301 Moved Permanently
content-length: 0
location: https://httpbin.org/get
```

For your own API, check the status and *Location*, follow the redirect to the end, and limit the number of redirects to catch loops:

```text
# Show the 301 response and the Location header
curl -i https://api.example.com/v1/projects/42

# Follow the redirect and print a summary
curl -s -o /dev/null -L -w "%{http_code} %{url_effective} %{num_redirects}\n" \
  https://api.example.com/v1/projects/42

# Stop after three redirects to catch loops
curl -iL --max-redirs 3 https://api.example.com/v1/projects/42
```

## 8. Conclusion

HTTP 301 means a resource moved to a new address for good. Send the new address in *Location*, and set a *Cache-Control* time on purpose, because browsers may remember the redirect for a long time. Use HTTP 308 for endpoints that accept *POST*, *PUT* or *DELETE*, and use no redirect at all when the new version returns different data. A client follows the redirect, updates its links and stops on loops. Related codes are explained in our [HTTP status code guide](https://restfulapi.net/http-status-codes/).

## 9. References

The rules above come from these documents. Google explains redirects for search, and MDN gives a second short explanation.

- [RFC 9110: HTTP Semantics, section 15.4.2 (HTTP 301 Moved Permanently)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.2)

- [RFC 9110, section 15.4.9 (HTTP 308 Permanent Redirect)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.9)

- [RFC 9110, section 15.4 (Redirection 3xx)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4)

- [RFC 8594: The Sunset HTTP Header Field](https://www.rfc-editor.org/rfc/rfc8594.html)

- [Google Search Central: Redirects and Google Search](https://developers.google.com/search/docs/crawling-indexing/301-redirects)

- [MDN Web Docs: HTTP 301 Moved Permanently](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/301)

Happy Learning !!
