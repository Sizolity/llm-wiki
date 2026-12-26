<!-- 来源: https://restfulapi.net/http-status-404-not-found/ | 分类: Resources | 原站标题: HTTP Status 404 (Not Found) | 发布: 2026-10-01 | 更新: 2026-10-01 -->

# HTTP Status 404 (Not Found)

*HTTP 404 (Not Found)* is how a server says that it found nothing at the requested URL. It can also mean that something exists, but the server does not want to tell this caller. The rule is defined in [RFC 9110 section 15.5.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.5), the official HTTP specification.

In an API, send HTTP 404 when a client asks for a record that does not exist, such as *GET /projects/9999*. HTTP 404 does not say whether the record is missing for now or forever. When you know it was deleted for good, HTTP 410 Gone is the more precise answer.

Faced with HTTP 404, a client should not keep retrying. The one exception is a record that was created a moment ago, covered in section 5. The same request will usually return the same answer. The client should check the URL or the id instead.

## 1. When to Send HTTP 404 in Response

Send HTTP 404 when there is nothing for the caller at the URL. An HTTP 404 can come from two different problems, and the figure shows both: a URL that matches no route in the API, and a correct route with an id that does not exist. A *route* is a URL pattern that the API has code for, such as */projects/{id}*.

![Two request lines both ending in 404: one with a misspelled route that does not exist, and one with a valid route but a project id that does not exist](../images/5d7bb2460e-http-404-route-vs-resource.png)

The same HTTP 404 can mean a wrong route or a missing record.

These are the usual cases:

- The id in the URL does not match any record, for example *GET /projects/9999*.

- The URL matches no route at all, for example *GET /projcts/17* with a typo.

- The record existed but was deleted, and the server does not know or does not want to say that it is gone for good.

- The record exists, but the caller must not learn that, for example a private project of another company. RFC 9110 allows HTTP 404 here instead of HTTP 403 ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)).

## 2. When Not to Send HTTP 404

HTTP 404 is often used where another answer fits better. The most common mistake is returning HTTP 404 for an empty search result. A search that finds nothing still worked, so it should return HTTP 200 with an empty list.

| Situation | Use this status instead | Example |
| --- | --- | --- |
| A list or search has no results | [*HTTP 200 OK*](https://restfulapi.net/http-status-200-ok/) with *[]* | *GET /projects?name=xyz* |
| The record was removed on purpose and will not come back | *HTTP 410 Gone* ([section 15.5.11](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.11)) | An archived API version |
| The URL exists but does not accept this method | [*HTTP 405 Method Not Allowed*](https://restfulapi.net/http-status-405-method-not-allowed/) | *PUT /projects* |
| The user is not logged in | [*HTTP 401 Unauthorized*](https://restfulapi.net/http-status-401-unauthorized/) | No token sent |
| The user may see the record but may not change it | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) | A viewer tries to delete |
| The id has the wrong format, for example letters where a number is needed | [*HTTP 400 Bad Request*](https://restfulapi.net/http-status-400-bad-request/) | *GET /projects/abc* |
| The resource moved to a new URL | [*HTTP 301 Moved Permanently*](https://restfulapi.net/http-status-301-moved-permanently/) or HTTP 308 | */v1/projects* moved to */v2/projects* |

Never answer a missing record with HTTP 200 and an error message in the body. This is called a *soft 404*. Clients and search engines then treat the error page as real content.

## 3. HTTP 404 or HTTP 410

RFC 9110 prefers HTTP 410 when the server knows that the removal is permanent, and HTTP 404 when it does not know ([section 15.5.11](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.11)). Many APIs only use HTTP 404, and that is fine. Use HTTP 410 when it helps the client, for example to tell it to stop calling an endpoint that was shut down.

## 4. Body and Headers to Send With HTTP 404

A good HTTP 404 response says what was not found, so the client knows whether the route or the id is wrong. We recommend these parts:

- A short JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html), with a different *type* for “unknown route” and “record not found”. RFC 9110 says an error response should explain the error ([section 15.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5)).

- Cache headers set on purpose. Caches may keep an HTTP 404 even without any cache header, because RFC 9110 calls it *heuristically cacheable* ([section 15.5.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.5)). The timeline in section 6 shows why that can hurt.

- No internal paths, table names or stack traces in the body.

```text
GET /projects/9999 HTTP/1.1
Host: api.example.com

HTTP/1.1 404 Not Found
Content-Type: application/problem+json
Cache-Control: no-store

{
  "type": "https://api.example.com/problems/project-not-found",
  "title": "Project 9999 does not exist.",
  "status": 404
}
```

## 5. Reacting to HTTP 404 in an App

Do not retry in a loop. The table shows the right reaction for each common case.

| What arrives | What to do | Try again? |
| --- | --- | --- |
| HTTP 404 for an id the user typed, or an old link | Show “not found” and remove the id from local lists | No |
| HTTP 404 right after the client created the record | Wait a moment and try once or twice more. Some systems copy new data to other servers with a small delay. This is a client choice, not an RFC rule | A few times |
| HTTP 404 on an endpoint that always worked | Check the base URL and the version in the path, for example */v1/* or */v2/* | No, fix the URL |
| HTTP 404 that may come from a cache | Ask again with *Cache-Control: no-cache* ([RFC 9111 section 5.2.1.4](https://www.rfc-editor.org/rfc/rfc9111.html#section-5.2.1.4)) | Yes, once |

## 6. Typical HTTP 404 Pitfalls

The timeline shows a tricky case. A cache in front of the API stored an HTTP 404, so the client keeps seeing “not found” even after the record was created.

![Timeline: a GET at 10:00:00 gets HTTP 404 and a cache stores it, the project is created at 10:00:10, a GET at 10:00:20 still gets the cached HTTP 404, and after the cache expires at 10:01:00 the GET returns HTTP 200](../images/24bf03bf68-http-404-cached-timeline-v2.png)

A cache may keep an HTTP 404, so a record created a moment later can look missing.

The table lists that cause and other common ones:

| Likely cause | What you observe | How to fix it |
| --- | --- | --- |
| A cache stored an earlier HTTP 404 | The record exists in the database, but the API says it does not | Send *Cache-Control: no-store* on HTTP 404 for records that may appear soon |
| A trailing slash or letter case differs | */projects/17/* fails but */projects/17* works | Use the exact path from the API documentation |
| The base path or version is wrong | Every call fails, for example */api/projects* instead of */v1/projects* | Copy the base URL from the documentation |
| A proxy rewrites the path | The URL works on the server itself but not through the proxy | Compare the path in the proxy logs and the server logs |
| The id belongs to another account | A colleague sees the record, you get HTTP 404 | The API hides other accounts’ data on purpose |

## 7. Wiring HTTP 404 Into Spring Boot

Throw one exception when a record is missing, and let Spring turn it into an HTTP 404. This code was not run for the article; test it in your own application.

```text
@ResponseStatus(HttpStatus.NOT_FOUND)
public class ProjectNotFoundException extends RuntimeException {
    public ProjectNotFoundException(long id) {
        super("Project " + id + " does not exist.");
    }
}

// in the service
Project p = repository.findById(id)
        .orElseThrow(() -> new ProjectNotFoundException(id));
```

## 8. Writing Tests for HTTP 404

You can see a real HTTP 404 by asking a public site for a page that does not exist. This is real output from *rfc-editor.org* on October 2, 2026, shortened:

```text
$ curl -i https://www.rfc-editor.org/rfc/rfc99999.html
HTTP/2 404
content-type: text/plain;charset=utf-8
content-length: 15

404 - Not found
```

For your own API, test the missing record, the empty search and the wrong method together. The comment above each command names the expected status.

```text
# Unknown id: expect 404 with a problem body
curl -i https://api.example.com/projects/9999

# Empty search: expect 200 and []
curl -i "https://api.example.com/projects?name=no-such-name"

# Wrong method on a real URL: expect 405, not 404
curl -i -X PUT https://api.example.com/projects
```

## 9. Conclusion

HTTP 404 means there is nothing at the URL for this caller. Use it for unknown ids and unknown routes, use HTTP 200 with an empty list for empty searches, and HTTP 410 for records you know are gone for good. Send a short problem body and control caching on purpose. A client should not retry an HTTP 404 in a loop. More codes, with the same level of detail, are linked from the [status codes overview](https://restfulapi.net/http-status-codes/).

## 10. References

Here are the documents we checked while writing this page.

- [RFC 9110: HTTP Semantics, section 15.5.5 (HTTP 404 Not Found)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.5)

- [RFC 9110, section 15.5.11 (HTTP 410 Gone)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.11)

- [RFC 9111: HTTP Caching, section 5.2.1.4 (no-cache request directive)](https://www.rfc-editor.org/rfc/rfc9111.html#section-5.2.1.4)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 404 Not Found](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/404)

Happy Learning !!
