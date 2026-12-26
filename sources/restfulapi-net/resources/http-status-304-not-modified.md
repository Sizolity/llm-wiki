<!-- 来源: https://restfulapi.net/http-status-304-not-modified/ | 分类: Resources | 原站标题: HTTP Status 304 (Not Modified) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 304 (Not Modified)

*HTTP 304 (Not Modified)* is the server’s way of saying “the copy you already have is still up to date”. The server sends no body, and the client uses the copy it stored earlier. This saves time and data. The rule is defined in [RFC 9110 section 15.4.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.5), the official HTTP specification.

An HTTP 304 only happens when the client asks a special question: “send the data only if it changed since my last copy”. This is called a *conditional request*. A normal request never gets an HTTP 304.

On an HTTP 304, the client does not need to retry. It should use its stored copy as if the server had sent it again with HTTP 200.

## 1. How a Client Gets an HTTP 304

When a server sends data, it can add a version label in the *ETag* header, for example *“v7”*. The client stores the data together with that label. Next time, it sends the label back in an *If-None-Match* header and asks: “has it changed?” If the version is still *“v7”*, the server answers HTTP 304 without a body. The conversation in the figure shows both outcomes.

![Chat style conversation between a client and a server: the client asks whether its stored project with tag v7 is current, the server answers 304 Not Modified, and later answers 200 with a new tag v8](../images/90d97e34a7-http-304-conversation.png)

The server answers HTTP 304 while the stored copy is current, and HTTP 200 once the data changed.

```text
GET /projects/17 HTTP/1.1
Host: api.example.com
If-None-Match: "v7"

HTTP/1.1 304 Not Modified
ETag: "v7"
Cache-Control: max-age=60
```

## 2. When to Send HTTP 304 in Response

Send HTTP 304 only for reading requests, *GET* and *HEAD*, and only in these two cases:

- The request has *If-None-Match* with an *ETag*, and it matches the current version ([section 13.1.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.2)).

- The request has *If-Modified-Since* with a date, has no *If-None-Match*, and the data has not changed since that date ([section 13.1.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.3)).

If the request has both headers, the server checks only *If-None-Match* and ignores the date ([section 13.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2.2)). Version labels are more exact than dates, because dates only count whole seconds.

## 3. When Not to Send HTTP 304

Developers sometimes send HTTP 304 by mistake. The table lists them and the right answer for each.

| What happened | Status | Why it fits better |
| --- | --- | --- |
| The data changed, so the version does not match | [*HTTP 200 OK*](https://restfulapi.net/http-status-200-ok/) with the new data | The client needs the new copy. |
| *If-None-Match* matches on a *PUT*, *POST* or *DELETE* | [*HTTP 412 Precondition Failed*](https://restfulapi.net/http-status-412-precondition-failed/) | HTTP 304 is only for reading ([section 13.1.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.2)). |
| The resource does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | Errors come before version checks ([section 13.2.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2.1)). |
| The date in *If-Modified-Since* is not valid | *HTTP 200 OK* | The server ignores a broken date ([section 13.1.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.3)). |
| The resource moved | [*HTTP 301*](https://restfulapi.net/http-status-301-moved-permanently/) or HTTP 308 | The client must use the new URL. |

## 4. Anatomy of an HTTP 304 Response

An HTTP 304 has no body, but it must carry some headers. RFC 9110 says the server must send the headers that a normal HTTP 200 answer would have carried and that a cache needs: *Date*, *ETag*, *Cache-Control*, *Expires*, *Vary* and *Content-Location* ([section 15.4.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.5)). The annotated example shows them.

![Annotated HTTP 304 response: the status line, the headers that a 200 response would carry such as Date, ETag, Cache-Control and Vary, and the missing body are each labeled](../images/b463bf7922-http-304-annotated-response.png)

An HTTP 304 repeats the cache headers of a normal answer and sends no body.

| Header | Rule |
| --- | --- |
| *ETag*, *Date*, *Cache-Control*, *Expires*, *Vary*, *Content-Location* | Must be sent if a normal HTTP 200 answer would have sent them |
| *Last-Modified* | Useful when there is no *ETag* |
| *Content-Type*, *Content-Length* | Leave them out. There is no body |
| *Location* | Not used. HTTP 304 is not a redirect, even though it is a 3xx code |

## 5. Client Behavior on HTTP 304

An HTTP 304 is a success, so no retry is needed. These steps describe what a client or cache does with it:

1. Use the stored body as if the server had sent it again.

2. Update the stored headers, such as *Date*, *Cache-Control* and *Expires*, with the values from the HTTP 304 ([RFC 9111 section 4.3.4](https://www.rfc-editor.org/rfc/rfc9111.html#section-4.3.4)).

3. Keep the stored *ETag*, unless the HTTP 304 sends a new one.

4. Send the stored *ETag* in *If-None-Match* the next time. RFC 9110 says a client should do this when it refreshes a stored copy ([section 13.1.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.2)).

5. If an HTTP 304 arrives but there is no stored copy, for example because the cache was cleared, send the request again without *If-None-Match*.

## 6. Which Cache Settings Allow HTTP 304

HTTP 304 only works if the client is allowed to store the data. Two *Cache-Control* values are often confused:

- *Cache-Control: no-cache* means “you may store it, but ask me before you use it” ([RFC 9111 section 5.2.2.4](https://www.rfc-editor.org/rfc/rfc9111.html#section-5.2.2.4)). Every request becomes a conditional request, and unchanged data comes back as HTTP 304.

- *Cache-Control: no-store* means “do not store it at all” ([RFC 9111 section 5.2.2.5](https://www.rfc-editor.org/rfc/rfc9111.html#section-5.2.2.5)). There is no stored copy, so there is no HTTP 304.

## 7. Why You Do Not Get an HTTP 304 You Expected

Sometimes the client sends the right header but always gets HTTP 200 with the full body. The fixes are usually small once the cause is clear.

| Source | What you see | How to fix it |
| --- | --- | --- |
| The server sends no *ETag* or *Last-Modified* | The client has nothing to send back | Add *ETag* to the server responses |
| The *ETag* changes on every response | Each answer has a new label, even for the same data | Build the *ETag* from the data or its version, not from the time |
| A proxy compresses the response and changes the *ETag* | The label has a *W/* in front at the client | Check the *ETag* at the server and at the client |
| The response says *Cache-Control: no-store* | The browser never sends *If-None-Match* | Use *no-cache* or *max-age* instead |

## 8. Producing HTTP 304 in Java

In Spring, *checkNotModified* compares the *If-None-Match* header with the current *ETag* and prepares the HTTP 304 for you. The snippets are untested, so adapt and test them before use.

```text
@GetMapping("/projects/{id}")
public ResponseEntity<Project> get(@PathVariable long id, WebRequest request) {
    Project p = service.find(id);
    String etag = "\"v" + p.getVersion() + "\"";
    if (request.checkNotModified(etag)) {
        return null;   // Spring has already set HTTP 304
    }
    return ResponseEntity.ok().eTag(etag).body(p);
}
```

## 9. Seeing a Real HTTP 304

You can see a real HTTP 304 from a public site in two steps. First read the *ETag*, then send it back. This is real output from *nginx.org* on October 2, 2026, shortened:

```text
$ curl -sI https://nginx.org/ | grep -i etag
ETag: "6ab4dfb7-189e"

$ curl -sI https://nginx.org/ -H 'If-None-Match: "6ab4dfb7-189e"'
HTTP/1.1 304 Not Modified
Server: nginx
Date: Fri, 02 Oct 2026 06:50:05 GMT
Last-Modified: Thu, 24 Sep 2026 08:30:47 GMT
ETag: "6ab4dfb7-189e"
```

The second answer has no body and repeats the *ETag*, as RFC 9110 requires. Your API should behave the same way: HTTP 200 with an *ETag* first, HTTP 304 for the same *ETag*, and HTTP 200 again once the data changes.

## 10. Conclusion

HTTP 304 means the client’s stored copy is still current, so the server sends no body. It only answers conditional *GET* or *HEAD* requests with *If-None-Match* or *If-Modified-Since*. Repeat the cache headers such as *ETag* and *Cache-Control*. The client uses its stored copy and does not retry. You can read about the other codes in our [HTTP status codes overview](https://restfulapi.net/http-status-codes/) and about caching in our [caching guide](https://restfulapi.net/caching/).

## 11. References

For the full wording, follow these links to the specs.

- [RFC 9110: HTTP Semantics, section 15.4.5 (HTTP 304 Not Modified)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.5)

- [RFC 9110, section 13.1.2 (If-None-Match)](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.2)

- [RFC 9110, section 13.1.3 (If-Modified-Since)](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.3)

- [RFC 9110, section 13.2.2 (Precedence of Preconditions)](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2.2)

- [RFC 9111: HTTP Caching, section 4.3.4 (Freshening Stored Responses)](https://www.rfc-editor.org/rfc/rfc9111.html#section-4.3.4)

- [MDN Web Docs: HTTP 304 Not Modified](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/304)

Happy Learning !!
