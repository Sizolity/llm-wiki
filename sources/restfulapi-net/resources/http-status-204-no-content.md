<!-- 来源: https://restfulapi.net/http-status-204-no-content/ | 分类: Resources | 原站标题: HTTP Status 204 (No Content) | 发布: 2018-04-07 | 更新: 2026-09-24 -->

# HTTP Status 204 (No Content)

*HTTP 204 (No Content)* reports that the request worked, and the server has nothing to send back. The response has headers but no body at all. The rule is defined in [RFC 9110 section 15.3.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.5), the official HTTP specification.

HTTP 204 is the usual answer to a *DELETE*, and to a *PUT* or *PATCH* when the client does not need the changed data back. Use HTTP 200 instead when you want to send data with the success.

When HTTP 204 arrives, the client should treat it as success and must not try to read a body, because there is none. Trying to parse an empty body as JSON is the most common HTTP 204 bug.

## 1. When to Send HTTP 204 in Response

Send HTTP 204 when the action worked and the client needs nothing back. A complete HTTP 204 response is only a status line and headers:

```text
HTTP/1.1 204 No Content
Date: Thu, 01 Oct 2026 10:15:00 GMT
```

These are the usual cases:

- A *DELETE* removed the resource, and there is nothing more to say.

- A *PUT* or *PATCH* saved the change, and the client already has the data it sent.

- An action endpoint, such as *POST /projects/42/archive*, did its job and has no result to report.

- A browser *preflight* request got its CORS headers. A preflight is an *OPTIONS* request that the browser sends first, to ask whether a web page from another domain may call the API.

```text
DELETE /projects/42 HTTP/1.1
Host: api.example.com
Authorization: Bearer <token>

HTTP/1.1 204 No Content
Date: Thu, 01 Oct 2026 10:15:00 GMT
```

## 2. When Not to Send HTTP 204

HTTP 204 is only right when the action is finished and there truly is nothing to return. The table lists the neighbors:

| Situation | Correct status | Why |
| --- | --- | --- |
| The client needs the changed or deleted data | [*HTTP 200 OK*](https://restfulapi.net/http-status-200-ok/) with a body | There is something to send. |
| Something new was created | [*HTTP 201 Created*](https://restfulapi.net/http-status-201-created/) | The client needs the *Location* of the new resource. |
| The deletion or change will happen later | [*HTTP 202 Accepted*](https://restfulapi.net/http-status-202-accepted/) | It is not done yet ([section 9.3.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.5)). |
| The client should clear its form or view | *HTTP 205 Reset Content* ([section 15.3.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.6)) | HTTP 204 means “keep the current view”. |
| The resource to delete does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/), or HTTP 204 if your API documents that | Pick one rule and write it down. |

## 3. What the Server Sends With HTTP 204

An HTTP 204 has strict rules, because some clients and proxies break when they are not followed:

- No body at all. An HTTP 204 response ends right after the headers ([section 15.3.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.5) and [RFC 9112 section 6.3](https://www.rfc-editor.org/rfc/rfc9112.html#section-6.3)).

- No *Content-Length* header ([section 8.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.6)), no *Transfer-Encoding* header ([RFC 9112 section 6.1](https://www.rfc-editor.org/rfc/rfc9112.html#section-6.1)) The server must not send the first two. A *Content-Type* is not forbidden, but it is pointless without a body, so leave it out.

- Headers about the resource are fine. They describe the resource after the change, for example its new *ETag*.

After a *PUT*, the server may send the new *ETag* in an HTTP 204, so the client can use it for the next change. The figure shows that flow.

![Four step diagram of a PUT request with If-Match that returns 204 No Content and a new ETag, which the client stores for the next update](../images/ee83732c1b-http-204-put-etag.png)

An HTTP 204 response can carry the new *ETag* without any body.

```text
PUT /projects/42 HTTP/1.1
Host: api.example.com
Content-Type: application/json
If-Match: "v7"

{ "name": "Apollo", "status": "active" }

HTTP/1.1 204 No Content
ETag: "v8"
```

There is one catch. RFC 9110 says a server must not send the new *ETag* after a *PUT* unless it stored the data exactly as the client sent it ([section 9.3.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)). If the server changed it, for example by adding an *updatedAt* value, a good choice is to answer HTTP 200 with the stored data instead.

## 4. Handling HTTP 204 in a Client

HTTP 204 is a success, so there is nothing to retry. The important part is to not read a body. The figure shows the bug and the fix in JavaScript.

![Two code panels: calling res.json() on an HTTP 204 fails with Unexpected end of JSON input, while checking for status 204 first and returning null works](../images/3d0d26fad0-http-204-client-parsing.png)

Check for HTTP 204 before reading the body, because there is no body to read.

1. Check the status before parsing. On HTTP 204, return an empty result instead of calling *response.json()*.

2. Keep the current screen. RFC 9110 says HTTP 204 means the client does not need to change its view ([section 15.3.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.5)). Show a short success message.

3. Store new header values, such as a new *ETag*, for the next request.

```text
async function request(url, options) {
  const response = await fetch(url, options);
  if (!response.ok) throw new Error('Request failed: ' + response.status);
  if (response.status === 204) return null;
  return response.json();
}
```

In Java with Spring’s *WebClient*, use *toBodilessEntity()* when you expect HTTP 204, so the client does not try to read a body:

```text
webClient.delete()
    .uri("/projects/{id}", 42)
    .retrieve()
    .toBodilessEntity()
    .block();
```

## 5. Why HTTP 204 Can Break a Connection

Some servers add *Content-Length: 0* or even a small body to an HTTP 204. The rules forbid this. An HTTP 204 always ends at the first empty line after the headers, so a correct client stops reading there. Any extra bytes are then read as the start of the next response, and the connection gets out of step and the next request fails in strange ways. The fix is to send nothing after the headers.

## 6. Sending HTTP 204 From a Controller

Most frameworks have a short way to send HTTP 204 without a body. Treat the code as a starting point: it was not run as part of this page.

```text
// Spring Boot
@DeleteMapping("/projects/{id}")
public ResponseEntity<Void> delete(@PathVariable long id) {
    service.delete(id);
    return ResponseEntity.noContent().build();
}
```

```text
// Node.js with Express
app.delete('/projects/:id', async (req, res) => {
  await service.remove(req.params.id);
  res.status(204).end();
});
```

```text
# Python with Flask
@app.delete("/projects/<int:project_id>")
def delete_project(project_id):
    service.remove(project_id)
    return "", 204
```

## 7. Test Cases for HTTP 204

A test should check three things: the status is HTTP 204, the body is empty, and there is no *Content-Length* header. *curl -i* shows all three.

```text
curl -i -X DELETE https://api.example.com/projects/42 \
  -H "Authorization: Bearer <token>"
```

```text
// Spring MockMvc
mockMvc.perform(delete("/projects/42"))
    .andExpect(status().isNoContent())
    .andExpect(content().string(""));
```

```text
// Jest with Supertest
it('deletes the project', async () => {
  const res = await request(app).delete('/projects/42').expect(204);
  expect(res.text).toBe('');
});
```

## 8. Conclusion

HTTP 204 means the request worked and there is nothing to send back. Use it for deletes and updates when the client needs no data. Send no body and no *Content-Length*, but feel free to send headers such as a new *ETag*. A client checks for HTTP 204 before reading the body, and keeps its current view. The [full list of HTTP status codes](https://restfulapi.net/http-status-codes/) links to the other articles.

## 9. References

Start with the RFC links if you want the original wording.

- [RFC 9110: HTTP Semantics, section 15.3.5 (HTTP 204 No Content)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.5)

- [RFC 9110, section 9.3.4 (PUT)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)

- [RFC 9112: HTTP/1.1, section 6.3 (Message Body Length)](https://www.rfc-editor.org/rfc/rfc9112.html#section-6.3)

- [MDN Web Docs: HTTP 204 No Content](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/204)

Happy Learning !!
