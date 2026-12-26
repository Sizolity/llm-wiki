<!-- 来源: https://restfulapi.net/http-status-405-method-not-allowed/ | 分类: Resources | 原站标题: HTTP Status 405 (Method Not Allowed) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 405 (Method Not Allowed)

*HTTP 405 (Method Not Allowed)* indicates that the URL exists, but it does not accept the HTTP method the client used. For example, a client sends *DELETE /projects*, but that URL only accepts *GET* and *POST*. The rule is defined in [RFC 9110 section 15.5.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.6), the official HTTP specification.

Every HTTP 405 response must include an *Allow* header that lists the methods the URL does accept, for example *Allow: GET, POST*. Use HTTP 404 instead when the URL itself does not exist.

After HTTP 405, the client should not repeat the same request, because the method will not start working by itself. The client should look at the *Allow* header and use one of the listed methods, or stop.

## 1. When to Send HTTP 405 in Response

Each URL in an API supports its own set of methods. A collection such as */projects* often accepts *GET* (list) and *POST* (create), while a single item such as */projects/17* accepts *GET*, *PUT* and *DELETE*. The grid shows which combinations work and which ones get HTTP 405.

![Grid of three URLs and four HTTP methods, with green cells for supported methods and red cells that return 405 Method Not Allowed](../images/2b1b6f5068-http-405-method-grid.png)

Each URL supports its own set of methods, and every other method gets an HTTP 405 with an *Allow* header.

These are the usual cases for HTTP 405:

- A *POST* to a single item, such as */projects/17*, when only *GET*, *PUT* and *DELETE* are supported there.

- A *PUT* or *DELETE* on a whole collection, such as */projects*.

- Any write method on a read-only URL, such as a */health* status page.

- A method that is turned off for a whole type of resource, for example *DELETE* on audit log entries that must never be deleted. RFC 9110 allows the list of methods to change over time ([section 10.2.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.1)).

## 2. When Not to Send HTTP 405

HTTP 405 says “this URL exists, but not with this method”. If the URL does not exist, or the server does not know the method at all, another code fits better.

| Case | Instead use | Reason |
| --- | --- | --- |
| The URL does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | There is no resource to talk about. |
| The server does not know the method at all, for example a made-up method *FOO* | *HTTP 501 Not Implemented* ([section 15.6.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.2)) | RFC 9110 says the server should use HTTP 501 for unknown methods and HTTP 405 for known ones ([section 9.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.1)). |
| The method is allowed, but not for this user | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) | The problem is the permission, not the method. |
| The method is allowed, but the body format is not | *HTTP 415 Unsupported Media Type* ([section 15.5.16](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.16)) | Only the *Content-Type* is wrong. |
| The method is allowed, but the current state blocks it, for example deleting a project with open tasks | [*HTTP 409 Conflict*](https://restfulapi.net/http-status-409-conflict/) | The same request works once the state changes. |

## 3. Designing the HTTP 405 Answer

The *Allow* header is the one required part. RFC 9110 says the server must send it with every HTTP 405 ([section 15.5.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.6)), and that a proxy must not change it ([section 10.2.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.1)). We recommend these parts:

- *Allow* with a comma-separated list of methods, for example *Allow: GET, POST*. An empty *Allow* value means the URL accepts no methods right now.

- A short JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) that names the method and the URL.

- An explicit *Cache-Control* header. Caches may keep an HTTP 405 even without cache headers, because RFC 9110 lists it as *heuristically cacheable* ([section 15.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.1)). If you plan to add the method soon, send *Cache-Control: no-store*.

```text
DELETE /projects HTTP/1.1
Host: api.example.com

HTTP/1.1 405 Method Not Allowed
Allow: GET, POST
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/method-not-allowed",
  "title": "DELETE is not supported on /projects.",
  "status": 405
}
```

## 4. Next Steps for a Client After HTTP 405

Retrying the same request does not help. The table shows what to do instead.

| Situation | Client action | Retry? |
| --- | --- | --- |
| HTTP 405 with *Allow: GET, POST* | Check the documentation. If one of the listed methods does the job, use it. Do not switch methods automatically, because another method can do something very different | Only with a method from *Allow* |
| HTTP 405 with an empty *Allow* | The URL accepts nothing right now. Stop and report it | No |
| HTTP 405 on a URL that worked before | Check the API version and the URL. The route may have changed | No, fix the call |
| HTTP 405 without an *Allow* header | The server breaks the RFC rule. Check the API documentation | No |

## 5. HTTP 405 and Browser CORS Errors

Before a web page calls an API on another domain with methods such as *PUT* or *DELETE*, the browser first sends an *OPTIONS* request, called a *preflight*. If the API answers that preflight with HTTP 405, the browser does not show the HTTP 405 to your code. It shows a CORS error instead, and the real request is never sent, as the diagram shows.

![Sequence diagram: the browser sends an OPTIONS preflight, the API answers HTTP 405 and the browser reports a CORS error without sending the PUT; after the fix the preflight gets HTTP 204 with Access-Control-Allow-Methods and the PUT succeeds](../images/7d101b4505-http-405-cors-preflight-trap.png)

An HTTP 405 on the preflight request looks like a CORS error in the browser.

The fix is to answer *OPTIONS* on every URL that browsers call from other domains. Note that the *Allow* header is not enough for the browser, which reads *Access-Control-Allow-Methods* instead. These CORS rules come from the [Fetch Standard](https://fetch.spec.whatwg.org/#http-cors-protocol), not from an RFC. A client can also send *OPTIONS* itself to learn the supported methods ([section 9.3.7](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.7)).

## 6. Diagnosing HTTP 405 in Production

Sometimes the method looks right, but the server still answers HTTP 405. The table lists common causes.

| Cause | Symptom | What to change |
| --- | --- | --- |
| A typo or missing id in the URL sends the request to the collection | *PUT /projects* instead of *PUT /projects/17* | Check the full URL |
| A redirect changed the method | A *POST* becomes a *GET* after an HTTP 301 or HTTP 302 redirect, and the new URL does not accept *GET* | Call the final URL directly, or use HTTP 308 on the server |
| The browser preflight is not handled | The browser shows a CORS error | Answer *OPTIONS* requests (section 5) |
| A web server or gateway blocks the method | *PUT* and *DELETE* fail only in production | Allow the methods in the gateway or web server configuration |
| A cache kept an old HTTP 405 | The method was added, but clients still get HTTP 405 | Clear the cache, and send *Cache-Control: no-store* next time |

## 7. HTTP 405 in a Spring Controller

Spring MVC answers an unsupported method on a known URL with HTTP 405 and sets the *Allow* header itself. You only map the methods you support. Consider the snippets untested drafts and check them in your project.

```text
@RestController
@RequestMapping("/projects")
public class ProjectController {

    @GetMapping
    public List<Project> list() { return service.findAll(); }

    @PostMapping
    public ResponseEntity<Project> create(@RequestBody Project p) { ... }

    // No @DeleteMapping here: DELETE /projects returns 405 and Spring sets Allow
}
```

## 8. A Quick HTTP 405 Test

The free test site *httpbin.org* has a */get* address that only accepts reading methods. Sending *DELETE* to it shows a real HTTP 405 with an *Allow* header. This is real output from October 2, 2026, shortened:

```text
$ curl -i -X DELETE https://httpbin.org/get
HTTP/2 405
content-type: text/html
allow: GET, OPTIONS, HEAD
```

For your own API, check that the wrong method gets HTTP 405 with *Allow*, that *OPTIONS* lists the methods, and that an unknown URL gets HTTP 404, not HTTP 405.

```text
# Wrong method on a collection: expect 405 and an Allow header
curl -i -X DELETE https://api.example.com/projects

# Ask which methods are supported: expect an Allow header
curl -i -X OPTIONS https://api.example.com/projects

# Unknown URL: expect 404, not 405
curl -i -X DELETE https://api.example.com/no-such-path
```

## 9. Conclusion

HTTP 405 means the URL exists but does not accept the method. Always send an *Allow* header that lists the methods it does accept. Use HTTP 404 for unknown URLs and HTTP 501 for unknown methods. Watch out for *OPTIONS* preflight requests, because an HTTP 405 there shows up as a CORS error. A client should not repeat the same request. Browse the [HTTP status codes](https://restfulapi.net/http-status-codes/) page for the other answers an API can give.

## 10. References

Every rule on this page traces back to one of these sources. The Fetch Standard covers CORS, and MDN gives a second short explanation.

- [RFC 9110: HTTP Semantics, section 15.5.6 (HTTP 405 Method Not Allowed)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.6)

- [RFC 9110, section 10.2.1 (Allow)](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.1)

- [RFC 9110, section 9.1 (Methods Overview)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.1)

- [RFC 9110, section 9.3.7 (OPTIONS)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.7)

- [Fetch Standard: CORS protocol](https://fetch.spec.whatwg.org/#http-cors-protocol)

- [MDN Web Docs: HTTP 405 Method Not Allowed](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/405)

Happy Learning !!
