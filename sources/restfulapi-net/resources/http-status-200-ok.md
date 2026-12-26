<!-- 来源: https://restfulapi.net/http-status-200-ok/ | 分类: Resources | 原站标题: HTTP Status Code 200 (OK) | 发布: 2018-04-06 | 更新: 2026-09-21 -->

# HTTP Status Code 200 (OK)

*HTTP 200 (OK)* is the standard success answer, and it means the request worked. It is the most common answer on the web. What comes in the body depends on the request: for a *GET* it is the requested data, and for other methods it describes the result. The rule is defined in [RFC 9110 section 15.3.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.1), the official HTTP specification.

Use HTTP 200 when the request succeeded and the server has something to send back. Use a more exact success code when it fits better: HTTP 201 when something new was created, HTTP 202 when the work is not finished yet, and HTTP 204 when there is nothing to send back.

Once a client sees HTTP 200, it can trust that the request worked and read the body. It should never need to look inside the body to find out whether there was an error.

## 1. When to Send HTTP 200 in Response

Send HTTP 200 when the request succeeded and the response has a body. The smallest valid example is a client reading one project:

```text
GET /projects/42 HTTP/1.1
Host: api.example.com
Accept: application/json

HTTP/1.1 200 OK
Content-Type: application/json
ETag: "v7"
Last-Modified: Thu, 01 Oct 2026 09:30:00 GMT
Cache-Control: max-age=60

{
  "id": 42,
  "name": "Apollo Migration",
  "status": "ACTIVE",
  "owner": "asha"
}
```

The body differs by method. RFC 9110 lists what an HTTP 200 body contains for each method ([section 15.3.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.1)), and the table repeats that list with typical API examples:

| Method | What the HTTP 200 body contains | Typical API use |
| --- | --- | --- |
| *GET* | The requested data | Return project 42 as JSON |
| *HEAD* | Nothing, only the same headers as a *GET* | Check if a resource exists, or its size, without downloading it |
| *POST* | The result of the action | Return the result of a search or a calculation |
| *PUT*, *PATCH*, *DELETE* | The result or status of the change | Return the updated project, or a short summary |
| *OPTIONS* | The options for the resource | List the allowed methods in the *Allow* header |

A search that finds nothing is still a success. For example, *GET /projects?status=archived* with no archived projects returns HTTP 200 with an empty list, not HTTP 404:

```text
HTTP/1.1 200 OK
Content-Type: application/json

{ "items": [], "total": 0 }
```

## 2. When Not to Send HTTP 200

HTTP 200 is the default in most frameworks, so it is often sent where another code would tell the client more. The figure shows how to pick the right success code, and the table adds the error cases.

![Decision diagram choosing between 201 Created, 202 Accepted, and 200 or 204 for successful requests](../images/2a749c676d-choosing-success-status-code.png)

Pick the success code that matches what the server did.

| Situation | Better status | Reason |
| --- | --- | --- |
| A *POST* created something new | [*HTTP 201 Created*](https://restfulapi.net/http-status-201-created/) with a *Location* header | RFC 9110 recommends it for creation ([section 9.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3)). |
| The work was accepted but is not finished | [*HTTP 202 Accepted*](https://restfulapi.net/http-status-202-accepted/) | The client must check back later. |
| The action worked and there is nothing to return | [*HTTP 204 No Content*](https://restfulapi.net/http-status-204-no-content/) | An empty HTTP 200 makes clients guess. |
| The client’s stored copy is still current | [*HTTP 304 Not Modified*](https://restfulapi.net/http-status-304-not-modified/) | No need to send the body again. |
| The record does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | Nothing was found. |
| Something failed | A 4xx or 5xx code, such as [*HTTP 400*](https://restfulapi.net/http-status-400-bad-request/) or [*HTTP 500*](https://restfulapi.net/http-status-500-internal-server-error/) | See section 4. |

For *PUT*, RFC 9110 is strict: when a *PUT* changes an existing resource, the server must answer HTTP 200 or HTTP 204, and when it creates a new one, the server must answer HTTP 201 ([section 9.3.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)).

## 3. What a Good HTTP 200 Response Carries

A good HTTP 200 answer to a *GET* does more than send data. It also helps the client and caches avoid downloading the same data again. We recommend these parts:

- The data, with a matching *Content-Type* header such as *application/json*.

- A version label in the *ETag* header, and if possible a *Last-Modified* date. RFC 9110 says a server should send these with a *GET* answer ([section 15.3.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.1)).

- A *Cache-Control* header chosen on purpose. Caches may keep an HTTP 200 answer even without any cache header, because RFC 9110 calls it *heuristically cacheable*, which means a cache may reuse it for a while on its own guess. For data that changes often, send *Cache-Control: no-cache* or a short *max-age*.

With an *ETag*, the client can later ask “has it changed?” and get a short HTTP 304 instead of the full data, as the figure shows. Our [HTTP 304 article](https://restfulapi.net/http-status-304-not-modified/) explains this in detail.

![Four step diagram of a conditional GET: first 200 OK with an ETag, a repeat request with If-None-Match, a 304 Not Modified when unchanged, and a new 200 when changed](../images/c821076a18-http-200-conditional-get.png)

An HTTP 304 saves the body when the project has not changed.

```text
GET /projects/42 HTTP/1.1
Host: api.example.com
If-None-Match: "v7"

HTTP/1.1 304 Not Modified
ETag: "v7"
Cache-Control: max-age=60
```

## 4. Do Not Send HTTP 200 for Errors

Some APIs answer HTTP 200 to every request and put the real result in the body, such as *{ “status”: “error” }*. This causes three problems. Clients that only check the status code think the request worked. Monitoring tools count the failure as healthy traffic. And caches may store the error and show it to other users later.

The fix is to send the status code that matches the result, and to explain the problem in a standard error body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html):

```text
HTTP/1.1 404 Not Found
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/project-not-found",
  "title": "Project not found",
  "status": 404,
  "detail": "No project with id 9999 exists."
}
```

## 5. Using an HTTP 200 on the Client

HTTP 200 is a success, so there is nothing to retry. These steps help the client use it well:

1. Check the *Content-Type* header before reading the body, and read JSON only when it says *application/json*.

2. Store the *ETag* if the data may be needed again, and send it in *If-None-Match* next time.

3. Treat an empty list as a normal result, not as an error.

## 6. HTTP 200 in Spring, Express and Flask

Frameworks send HTTP 200 by default, so the code mostly decides which headers to add. The examples show Spring Boot, Express and Flask. These snippets were not run for this article, so try them in your own project first.

```text
// Spring Boot
@GetMapping("/projects/{id}")
public ResponseEntity<Project> get(@PathVariable long id) {
    Project project = service.find(id);
    return ResponseEntity.ok()
            .eTag("\"" + project.getVersion() + "\"")
            .cacheControl(CacheControl.maxAge(Duration.ofSeconds(60)))
            .body(project);
}
```

```text
// Node.js with Express
app.get('/projects/:id', async (req, res) => {
  const project = await service.find(req.params.id);
  if (!project) return res.status(404).json({ title: 'Project not found', status: 404 });
  res.set('Cache-Control', 'max-age=60').status(200).json(project);
});
```

```text
# Python with Flask
@app.get("/projects/<int:project_id>")
def get_project(project_id):
    project = service.find(project_id)
    if project is None:
        return {"title": "Project not found", "status": 404}, 404
    return jsonify(project), 200, {"Cache-Control": "max-age=60"}
```

## 7. Checking HTTP 200 Responses

You can see a real HTTP 200 with JSON from the free test site *httpbin.org*. This is real output from October 2, 2026, shortened:

```text
$ curl -i https://httpbin.org/json
HTTP/2 200
content-type: application/json
content-length: 429

{
  "slideshow": {
    "author": "Yours Truly",
```

A test of your own API should check more than the status code. It should also check the *Content-Type*, the *ETag*, the HTTP 304 for a repeated request, and that a missing record gives HTTP 404, not HTTP 200.

```text
# Show the status line and headers
curl -i https://api.example.com/projects/42

# Repeat the request with the ETag and expect 304
curl -i https://api.example.com/projects/42 -H 'If-None-Match: "v7"'
```

```text
// Spring MockMvc
mockMvc.perform(get("/projects/42").accept(MediaType.APPLICATION_JSON))
    .andExpect(status().isOk())
    .andExpect(header().exists("ETag"))
    .andExpect(jsonPath("$.id").value(42));
```

## 8. Conclusion

HTTP 200 means the request worked and the body describes the result. For a *GET*, send the data with a *Content-Type*, an *ETag* and a clear *Cache-Control*. Use HTTP 201, HTTP 202 or HTTP 204 when they describe the result better, and never use HTTP 200 for errors. An empty search result is still HTTP 200 with an empty list. The [HTTP status codes overview](https://restfulapi.net/http-status-codes/) lists the rest of the family.

## 9. References

These specifications define the behavior described above.

- [RFC 9110: HTTP Semantics, section 15.3.1 (HTTP 200 OK)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.1)

- [RFC 9110, section 9.3.4 (PUT)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)

- [RFC 9111: HTTP Caching](https://www.rfc-editor.org/rfc/rfc9111.html)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 200 OK](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/200)

Happy Learning !!
