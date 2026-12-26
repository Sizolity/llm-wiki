<!-- 来源: https://restfulapi.net/http-status-201-created/ | 分类: Resources | 原站标题: HTTP Status 201 (Created): Location Header, Examples | 发布: 2018-04-06 | 更新: 2026-09-05 -->

# HTTP Status 201 (Created): Location Header, Examples

*HTTP 201 (Created)* confirms that the request worked and something new now exists on the server, for example a new project or a new user. The rule is defined in [RFC 9110 section 15.3.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.2), the official HTTP specification.

Use HTTP 201 after a *POST* that adds a new item, or after a *PUT* that creates a resource at a URL where nothing existed before. Send a *Location* header with the address of the new resource. Use HTTP 200 or HTTP 204 instead when the request only changed something that already existed.

On receiving HTTP 201, the client knows the new resource exists. It can read its address from *Location* and does not need to send the request again. Sending it again could create a second copy.

## 1. When to Send HTTP 201 in Response

Send HTTP 201 when the server has created the new resource before it answers. The smallest valid answer is the status line and the *Location* header:

```text
HTTP/1.1 201 Created
Location: https://api.example.com/projects/42
```

These are the two usual cases:

- A *POST* to a collection, such as *POST /projects*, creates a new item and the server picks its id. RFC 9110 says the server should answer HTTP 201 with a *Location* header here ([section 9.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3)).

- A *PUT* to a URL where nothing exists yet, such as *PUT /users/asha/avatar*, creates the resource at that exact URL. RFC 9110 says the server must answer HTTP 201 in this case ([section 9.3.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)).

The figure shows the full exchange for a new project:

![Four step flow showing a POST request, the server saving the resource, the 201 Created response with a Location header, and a follow up GET](../images/ef12ee24a5-http-201-created-flow.png)

An HTTP 201 response carries the address of the new resource in the *Location* header.

```text
POST /projects HTTP/1.1
Host: api.example.com
Content-Type: application/json
Accept: application/json

{
  "name": "Website Redesign",
  "owner": "asha"
}

HTTP/1.1 201 Created
Content-Type: application/json
Location: https://api.example.com/projects/42
Content-Location: https://api.example.com/projects/42
ETag: "v1"

{
  "id": 42,
  "name": "Website Redesign",
  "owner": "asha",
  "createdAt": "2026-10-01T09:30:00Z"
}
```

The server created the *id* and *createdAt* values itself, so sending the new project back in the body saves the client an extra *GET*. The *Content-Location* header has the same value as *Location*, which tells the client that the body is the full new resource. An empty body is also allowed, but then the client has to load the resource from *Location*.

## 2. When Not to Send HTTP 201

HTTP 201 means “it exists now”. If that is not true, or if nothing new was created, use another code:

| Case | Send instead | Why |
| --- | --- | --- |
| The request was accepted, but the resource will be created later | [*HTTP 202 Accepted*](https://restfulapi.net/http-status-202-accepted/) | It does not exist yet ([section 15.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.3)). |
| An existing resource was changed and the body has data | [*HTTP 200 OK*](https://restfulapi.net/http-status-200-ok/) | Nothing new was created ([section 9.3.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)). |
| An existing resource was changed and there is nothing to return | [*HTTP 204 No Content*](https://restfulapi.net/http-status-204-no-content/) | Same reason. |
| The new item would duplicate a unique value, such as an existing email | [*HTTP 409 Conflict*](https://restfulapi.net/http-status-409-conflict/) | The clash blocks the creation. |
| The data is broken or invalid | [*HTTP 400*](https://restfulapi.net/http-status-400-bad-request/) or [*HTTP 422*](https://restfulapi.net/http-status-422-unprocessable-content/) | Nothing was created. |

## 3. Building the HTTP 201 Response

A good HTTP 201 answer tells the client where the new resource lives and what it looks like now. We recommend these parts:

- *Location* with the address of the new resource. It may be a full URL or a path such as */projects/42* ([section 10.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.2)). Without it, a client that sent a *POST* cannot find the new item.

- The new resource in the body, including values the server created, such as the *id*.

- An *ETag* for the new version, if your API uses version labels. The client can send it back later to avoid overwriting someone else’s change ([section 15.3.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.2)).

- Caches will not keep an HTTP 201 unless you tell them to, because it is not *heuristically cacheable* ([section 15.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.1)). Usually that is what you want.

## 4. Client Steps After HTTP 201

HTTP 201 is a success, so there is nothing to retry. These steps help the client use it well:

1. Read the address of the new resource from *Location* and keep it.

2. Use the body if there is one. If the body is empty, load the resource with a *GET* on the *Location* address.

3. Keep the *ETag*, and send it in *If-Match* when you change the resource later. The server then answers [HTTP 412](https://restfulapi.net/http-status-412-precondition-failed/) if someone else changed it first.

```text
PUT /projects/42 HTTP/1.1
Host: api.example.com
Content-Type: application/json
If-Match: "v1"

{ "name": "Website Redesign 2026", "owner": "asha" }
```

## 5. Avoiding Duplicates When a POST Is Repeated

A *POST* is not *idempotent*, which means sending it twice can have a different effect than sending it once: each one can create a new resource ([section 9.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)). Suppose the server creates project 42 and sends HTTP 201, but the answer gets lost on the network. The client sends the *POST* again, and the server creates project 43. Now the user has two identical projects, as the figure shows.

![Three step diagram showing a lost 201 reply, a retried POST creating a duplicate, and an Idempotency-Key header preventing it](../images/19d6182491-retried-post-duplicate.png)

A lost answer can lead to a duplicate, unless the request carries an *Idempotency-Key*.

There are two common ways to prevent this:

- If the new item has a natural unique value, such as an email address, the server rejects the second request with [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/).

- Otherwise, the client sends a unique *Idempotency-Key* header. The server remembers the key and the answer it gave, and sends the same HTTP 201 again when the same key comes back. This header is described in an IETF draft, not a finished standard, so your API documentation must explain how it works. Our [idempotency keys guide](https://restfulapi.net/idempotency-keys-in-rest-apis/) shows the details.

```text
POST /projects HTTP/1.1
Host: api.example.com
Content-Type: application/json
Idempotency-Key: 7f3c-9a1e-44b2

{ "name": "Website Redesign", "owner": "asha" }
```

## 6. Server Code That Returns HTTP 201

Most frameworks set the status and the *Location* header together. The examples show Spring Boot, Express, Flask and Go. The code is a sketch that we have not executed, so test it before you rely on it.

```text
// Spring Boot
@PostMapping("/projects")
public ResponseEntity<Project> create(@RequestBody Project request) {
    Project saved = service.save(request);
    URI location = ServletUriComponentsBuilder.fromCurrentRequest()
            .path("/{id}").buildAndExpand(saved.getId()).toUri();
    return ResponseEntity.created(location).body(saved);
}
```

```text
// Node.js with Express
app.post('/projects', async (req, res) => {
  const saved = await service.save(req.body);
  res.status(201).location('/projects/' + saved.id).json(saved);
});
```

```text
# Python with Flask
@app.post("/projects")
def create_project():
    saved = service.save(request.get_json())
    response = jsonify(saved)
    response.status_code = 201
    response.headers["Location"] = url_for("get_project", project_id=saved["id"], _external=True)
    return response
```

```text
// Go with net/http
func createProject(w http.ResponseWriter, r *http.Request) {
	var p Project
	json.NewDecoder(r.Body).Decode(&p)
	saved := service.Save(p)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", fmt.Sprintf("/projects/%d", saved.ID))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(saved)
}
```

In Go, set the headers before calling *WriteHeader*, because the status line and the headers are sent at that moment.

## 7. Trying HTTP 201 From the Command Line

A test should check four things: the status is HTTP 201 and not HTTP 200, the *Location* header is there, a *GET* on that address returns the new resource, and invalid data does not create anything.

```text
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" \
  -d '{"name":"Website Redesign","owner":"asha"}'

# Read the Location header and fetch the new resource
LOCATION=$(curl -s -D - -o /dev/null -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" \
  -d '{"name":"Website Redesign","owner":"asha"}' | grep -i '^location:' | cut -d' ' -f2 | tr -d '\r')
curl -i "$LOCATION"
```

```text
// Spring MockMvc
mockMvc.perform(post("/projects")
        .contentType(MediaType.APPLICATION_JSON)
        .content("{\"name\":\"Website Redesign\",\"owner\":\"asha\"}"))
    .andExpect(status().isCreated())
    .andExpect(header().exists("Location"))
    .andExpect(jsonPath("$.id").exists());
```

```text
// Jest with Supertest
it('creates a project', async () => {
  await request(app)
    .post('/projects')
    .send({ name: 'Website Redesign', owner: 'asha' })
    .expect(201)
    .expect('Location', /\/projects\/\d+/);
});
```

## 8. Conclusion

HTTP 201 means something new was created and exists now. Send it after a *POST* or *PUT* that creates a resource, with a *Location* header that points to it. Use HTTP 202 when the creation happens later, and HTTP 200 or HTTP 204 when you only changed something. Protect *POST* requests against duplicates with a unique value or an *Idempotency-Key*. Other codes are covered in our [HTTP status codes](https://restfulapi.net/http-status-codes/) list.

## 9. References

Each link below goes to the exact section quoted in the text.

- [RFC 9110: HTTP Semantics, section 15.3.2 (HTTP 201 Created)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.2)

- [RFC 9110, section 9.3.3 (POST)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3)

- [RFC 9110, section 9.3.4 (PUT)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)

- [RFC 9110, section 10.2.2 (Location)](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.2)

- [MDN Web Docs: HTTP 201 Created](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/201)

Happy Learning !!
