<!-- 来源: https://restfulapi.net/http-status-412-precondition-failed/ | 分类: Resources | 原站标题: HTTP Status 412 (Precondition Failed) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 412 (Precondition Failed)

*HTTP 412 (Precondition Failed)* tells the client that the server refused to do what the client asked. The reason is that a check the client added to its own request failed. The server changed nothing. The rule is defined in [RFC 9110 section 15.5.13](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.13), the official HTTP specification.

The check is usually a version check. When a server sends a resource, it can add an *ETag* header, which is a short version label such as *“v7”*. Later, the client sends that label back in an *If-Match* header. This header means “change the resource only if it is still version *“v7”*“. If someone else changed the resource in the meantime, the version is now *“v8”*. The check fails, and the server answers with HTTP 412.

So, when a client gets an HTTP 412, it should not send the same request again, because it will fail again. The client should first load the latest version, apply its change to that version, and then send a new request.

## 1. When to Send HTTP 412 in Response

Think of two people editing the same project at the same time. Both open it and see version *“v7”*. Bob saves first, so the project becomes version *“v8”*. Then Alice saves. Without any check, her save would quietly overwrite Bob’s change, and Bob’s work would be lost. This problem is called a *lost update*.

With *If-Match*, Alice’s request says “only if it is still *“v7”*“. The server sees that the project is now *“v8”* and refuses her save with HTTP 412. Bob’s change stays safe, as the diagram shows.

![Sequence diagram: Client A and Client B both read version v7, Client B saves first and the version becomes v8, then Client A sends If-Match v7 and receives 412](../images/0179a7c49c-http-412-lost-update-sequence.png)

Client A sent the old *ETag*, so the server refused the change instead of overwriting the work of Client B.

A request header that asks the server to check something first is called a *precondition*. There are four situations where a failed precondition gives HTTP 412:

- The request has *If-Match* with a version label, and the current version is different. This is the lost update case from the example.

- The request has *If-Match* with the star value, which means “only if this resource exists”, but the resource does not exist yet. This applies when a *PUT* request would create the resource.

- The request has *If-Unmodified-Since* with a date, and the resource was changed after that date ([section 13.1.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.4)). Clients use this date check when they have no version label.

- The request has *If-None-Match* with the star value on a *PUT*, which means “create this only if nothing exists here yet”, but something already exists ([section 13.1.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.2)).

Alice’s request looks like this. She copied *“v7”* from the *ETag* header of the response she got when she loaded the project.

```text
PUT /projects/17 HTTP/1.1
Host: api.example.com
Content-Type: application/json
If-Match: "v7"

{ "name": "Apollo", "budget": 5000 }
```

## 2. When Not to Send HTTP 412

HTTP 412 is only for failed checks that the client asked for in the headers. If the request has no such header, use another status code. Beginners most often mix up HTTP 412 and HTTP 409. HTTP 412 means “your header check failed”. HTTP 409 means “your request clashes with the data on the server”, found by the server without any header check.

| Situation | Right code | Reason |
| --- | --- | --- |
| The JSON body has an old *version* field, and the request has no check header | [*HTTP 409 Conflict*](https://restfulapi.net/http-status-409-conflict/) | The server found the conflict in its own code, not in a header ([section 15.5.10](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.10)). |
| The server requires *If-Match*, but the client did not send it | *HTTP 428 Precondition Required* | The check is missing, not failed ([RFC 6585 section 3](https://www.rfc-editor.org/rfc/rfc6585.html#section-3)). |
| *If-None-Match* matches on a *GET* or *HEAD* request | [*HTTP 304 Not Modified*](https://restfulapi.net/http-status-304-not-modified/) | For reading, a matching version means “your copy is still fresh” ([section 13.1.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.2)). |
| The check fails, but the change the client wants is already saved, for example because the first response got lost | *HTTP 200 OK* or *HTTP 204 No Content* | The RFC allows a success answer here ([section 13.1.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1)). |
| The resource does not exist and the request would not create it, or the user has no permission | *HTTP 404*, *HTTP 401* or *HTTP 403* | These errors are more important, so the server reports them first ([section 13.2.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2.1)). |
| A value in the body is invalid, for example a negative budget | [*HTTP 422 Unprocessable Content*](https://restfulapi.net/http-status-422-unprocessable-content/) | The value is wrong no matter which version the client has. |

## 3. How the Server Checks Preconditions

If you build the server side, you need to know three rules from RFC 9110: in which order to check the headers, how to compare version labels, and when to run the checks. A mistake in any of them can block good requests or let bad ones through.

### 3.1. The Order of the Checks

A request can carry more than one check header. The server must check them in a fixed order and stop at the first one that decides the answer ([section 13.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2.2)). *If-Match* comes first, because protecting data from being overwritten is more important than cache checks. The diagram shows the full order.

![Staircase diagram showing the order in which a server checks If-Match, If-Unmodified-Since, If-None-Match, If-Modified-Since and If-Range before it runs the method](../images/babd2c39fa-http-412-precondition-order-1.png)

Steps 1 and 2 can end in HTTP 412, steps 3 and 4 end in HTTP 304 for reading requests, and step 6 runs the request.

### 3.2. Strong and Weak ETags

An *ETag* can be strong, such as *“v7”*, or weak, such as *W/”v7″*. The *W/* at the start marks a weak label, which means “roughly this version”. For *If-Match*, the server must use the strict comparison ([section 13.1.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1)). Under that comparison, a weak label never matches anything, not even itself ([section 8.8.3.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.8.3.2)). So if a client sends a weak label in *If-Match*, it gets HTTP 412 every time. Section 6 explains how this can happen by accident.

### 3.3. Other Errors Come First

The server checks the preconditions last, right before it does the work. If the request would fail anyway without the check header, the server returns that error instead ([section 13.2.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2.1)). For example, a *DELETE* on a project that does not exist gets HTTP 404, and a request from a user without permission gets HTTP 403, even if the version label is old. A *PUT* that would create a new project is different: without the header it would succeed, so the server runs the check and can answer HTTP 412.

## 4. HTTP 412 Response Content

RFC 9110 does not say which headers an HTTP 412 response must have, so you decide. The client needs two things to fix the problem: what failed and what the current version is. We recommend these parts:

- A short JSON error body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) that says which check failed. An error response ought to explain what went wrong, as RFC 9110 recommends ([section 15.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5)).

- The current *ETag* header, so the client knows the latest version. This is our recommendation, not a rule from the RFC.

- No *Retry-After* header, because waiting does not help. The old version label will never match again.

```text
HTTP/1.1 412 Precondition Failed
ETag: "v8"
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/stale-version",
  "title": "The project changed since you loaded it.",
  "status": 412,
  "detail": "You sent If-Match \"v7\", the current version is \"v8\"."
}
```

Some APIs also let the client send *Prefer: return=representation* to get the latest data inside the HTTP 412 response, which saves one extra request. This idea comes from [RFC 8144 section 3.2](https://www.rfc-editor.org/rfc/rfc8144.html#section-3.2), which was written for WebDAV. Only support it if your API documentation says so.

## 5. Client Handling of HTTP 412

HTTP 412 is not a temporary error like a busy server, so waiting and trying again does not help. The client has to update its version first. The steps form a small loop:

1. Load the latest version with a *GET* request and read its *ETag*.

2. Apply the user’s change to that latest version. If the other person changed a different field, this is safe. If both changed the same field, show both values and let the user choose.

3. Send the change again with the new *ETag* in *If-Match*.

4. If HTTP 412 comes back again, repeat the loop, but stop after two or three tries and tell the user that the data keeps changing.

![Loop diagram: send the change with If-Match, receive 412, read the current state with GET, merge, and send again with the new ETag; the loop ends with success or by telling the user](../images/2b866aeb65-http-412-client-recovery-loop-v2.png)

The client fixes an HTTP 412 by loading the latest version and sending a new request, never by sending the old one again.

The JavaScript code below follows these steps with the browser *fetch* function. The *merge* function stands for your own code that applies the user’s change. A web page on another domain can read the *ETag* header only if the server sends *Access-Control-Expose-Headers: ETag*, so the code stops with an error when the header is missing. The code here has not been run, so try it in a test project first.

```text
async function saveProject(id, edit, maxRounds = 3) {
  for (let round = 1; round <= maxRounds; round++) {
    const current = await fetch("/projects/" + id, { cache: "no-cache" });
    const etag = current.headers.get("ETag");
    if (!etag) throw new Error("No ETag: check Access-Control-Expose-Headers");
    const body = merge(await current.json(), edit);

    const res = await fetch("/projects/" + id, {
      method: "PUT",
      headers: { "Content-Type": "application/json", "If-Match": etag },
      body: JSON.stringify(body)
    });
    if (res.ok) return res;
    if (res.status !== 412) throw new Error("Save failed with " + res.status);
  }
  throw new Error("The project keeps changing. Ask the user to review it.");
}
```

If the server answers *HTTP 428 Precondition Required* instead, the client forgot the check header. It should load the resource, take its *ETag*, and send the request again with *If-Match*.

## 6. HTTP 412 Errors You Did Not Plan For

Sometimes every request fails with HTTP 412 even though the client sends the right version. Usually something between the client and the server changes the *ETag* or answers the request on its own. Look for the symptom in the middle column:

| Cause | How to spot it | Remedy |
| --- | --- | --- |
| A proxy server such as Nginx compresses the response and turns the strong *ETag* into a weak one. Nginx does this since version 1.7.3 ([nginx changelog](https://nginx.org/en/CHANGES-1.8)). | The client receives *W/”v7″* but the application sent *“v7”*. | Compress the JSON in the application, or turn off compression in the proxy for API paths. |
| The client sends the *ETag* without its quotes or with extra spaces. | The server logs show *If-Match: v7* instead of *If-Match: “v7”*. | Copy the *ETag* value exactly as the server sent it, quotes included. |
| A CDN or cache in front of the API answers the check itself. | The HTTP 412 response has CDN headers and never shows up in your application logs. [Amazon CloudFront](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/http-412-precondition-failed.html) documents such cases. | Send write requests directly to your server, or let the CDN forward the check headers. |
| *If-Unmodified-Since* only counts whole seconds. | Two saves in the same second both pass the check, so the second one can overwrite the first. | Use *ETag* and *If-Match* instead of dates. |
| The browser or app kept an old copy and reused its *ETag*. | The *ETag* the client sends is older than the one a fresh *GET* returns. | Load the resource with *Cache-Control: no-cache* before an important change. |

## 7. Returning HTTP 412

This Spring Boot method compares *If-Match* with the stored version. It returns *HTTP 428* when the header is missing, *HTTP 412* with the current *ETag* when the versions differ, and *HTTP 200* with the new *ETag* when the save works. It accepts the star value and one version label.

```text
@PutMapping("/projects/{id}")
public ResponseEntity<Project> update(@PathVariable long id,
        @RequestHeader(value = "If-Match", required = false) String ifMatch,
        @RequestBody Project body) {

    Project current = service.find(id);              // 404 first if missing
    String etag = "\"v" + current.getVersion() + "\"";

    if (ifMatch == null) {
        return ResponseEntity.status(HttpStatus.PRECONDITION_REQUIRED).build();
    }
    String value = ifMatch.trim();
    boolean matches = value.equals("*") || value.equals(etag);  // weak W/ tags never match
    if (!matches) {
        return ResponseEntity.status(HttpStatus.PRECONDITION_FAILED).eTag(etag).build();
    }
    Project saved = service.save(id, body);
    return ResponseEntity.ok().eTag("\"v" + saved.getVersion() + "\"").body(saved);
}
```

One small gap remains: two requests can pass the check at the same moment, before either one saves. To close it, let the database check the version too, for example with a JPA *@Version* field. Our [optimistic concurrency guide](https://restfulapi.net/optimistic-concurrency-etag-if-match/) shows how.

## 8. A Short HTTP 412 Test Plan

You can see a real HTTP 412 without writing any server code. The free test site *httpbin.org* has an */etag/{etag}* address that pretends to have the version from the URL. It only accepts *GET*, but it does check *If-Match*. This is real output from October 1, 2026, with some headers removed:

```text
$ curl -i https://httpbin.org/etag/v9 -H 'If-Match: "v7"'
HTTP/2 412
content-length: 0
server: gunicorn/19.9.0

$ curl -i https://httpbin.org/etag/v9 -H 'If-Match: "v9"'
HTTP/2 200
content-type: application/json
etag: v9
```

The first call sends the wrong version and gets HTTP 412. The second call sends the right version and gets HTTP 200. To test your own API, check three things. First, a save with the current *ETag* works. Second, the same save with the old *ETag* returns HTTP 412 and changes nothing. Third, a save without *If-Match* returns HTTP 428 if your API requires the header.

```text
# 1. Load the project and note the ETag
curl -i https://api.example.com/projects/17

# 2. Save with that ETag: expect 200 and a new ETag
curl -i -X PUT https://api.example.com/projects/17 \
  -H 'If-Match: "v7"' -H "Content-Type: application/json" -d '{"name":"Apollo"}'

# 3. Save again with the old ETag: expect 412, then load again and check nothing changed
curl -i -X PUT https://api.example.com/projects/17 \
  -H 'If-Match: "v7"' -H "Content-Type: application/json" -d '{"name":"Apollo 2"}'
```

## 9. Conclusion

HTTP 412 means a check that the client put in the request headers failed, so the server changed nothing. Send it when *If-Match*, *If-Unmodified-Since* or (for writes) *If-None-Match* fails. Use HTTP 428 when the check header is missing and HTTP 409 for conflicts found without a header. A client fixes an HTTP 412 by loading the latest version, applying its change again, and sending a new request. The [HTTP status codes](https://restfulapi.net/http-status-codes/) page connects all of these articles.

## 10. References

Use these sources to check any rule in detail. MDN gives a second short explanation, and the nginx changelog confirms the weak *ETag* problem from section 6.

- [RFC 9110: HTTP Semantics, section 15.5.13 (HTTP 412 Precondition Failed)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.13)

- [RFC 9110, section 13.1.1 (If-Match)](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1)

- [RFC 9110, section 13.2 (Evaluation of Preconditions)](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2)

- [RFC 9110, section 8.8.3.2 (Entity Tag Comparison)](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.8.3.2)

- [RFC 6585, section 3 (HTTP 428 Precondition Required)](https://www.rfc-editor.org/rfc/rfc6585.html#section-3)

- [RFC 8144, section 3.2 (Prefer with HTTP 412)](https://www.rfc-editor.org/rfc/rfc8144.html#section-3.2)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 412 Precondition Failed](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/412)

- [nginx changes, version 1.7.3](https://nginx.org/en/CHANGES-1.8)

Happy Learning !!
