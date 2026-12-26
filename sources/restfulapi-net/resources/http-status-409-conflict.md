<!-- 来源: https://restfulapi.net/http-status-409-conflict/ | 分类: Resources | 原站标题: HTTP Status 409 (Conflict) | 发布: 2026-10-01 | 更新: 2026-10-01 -->

# HTTP Status 409 (Conflict)

*HTTP 409 (Conflict)* points out that the request is fine, but it clashes with the data that is already on the server. A typical example is creating a project with a key that another project already uses. The rule is defined in [RFC 9110 section 15.5.10](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.10), the official HTTP specification.

Use HTTP 409 when the problem is the current state of the server, not the request itself. Use HTTP 422 when a value is wrong on its own, such as a negative budget, and HTTP 412 when a version check in the request headers failed.

On HTTP 409, a client should not send the same request again, because the clash is still there. The client, or the user, has to resolve the conflict first and then send a corrected request.

## 1. When to Send HTTP 409 in Response

Send HTTP 409 when the request would make the stored data wrong or inconsistent. The figure shows the classic case: two people try to create projects with the same key, and the one who comes second gets HTTP 409.

![Sequence diagram with lanes for Alice, the server and Bob: both read version 3, Alice saves version 4, and Bob receives 409 Conflict when he saves version 3](../images/6b772c26be-http-409-two-clients-race.png)

Bob loses the race, so the server answers HTTP 409 Conflict.

These are the usual cases:

- A *POST /projects* uses a project key that another project already has.

- The JSON body carries a *version* number that is older than the stored version, which means someone else changed the record in the meantime.

- The request asks for a state change that is not possible from the current state, for example archiving a project that is already archived.

- A *DELETE* is refused because other records still depend on this one, for example a project that still has open tasks.

## 2. When Not to Send HTTP 409

HTTP 409, HTTP 412 and HTTP 422 are often mixed up. A simple way to tell them apart is to ask where the problem is: in a header check, in a value, or in the stored data.

| Situation | Correct status | Why |
| --- | --- | --- |
| The request clashes with stored data or state | *HTTP 409 Conflict* | The request is fine, the state blocks it. |
| The client sent *If-Match* and the version check failed | [*HTTP 412 Precondition Failed*](https://restfulapi.net/http-status-412-precondition-failed/) | A header check failed ([section 15.5.13](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.13)). |
| The server requires a version check header, but the client sent none | *HTTP 428 Precondition Required* | [RFC 6585 section 3](https://www.rfc-editor.org/rfc/rfc6585.html#section-3) defines this case. |
| A value is wrong on its own, for example a negative budget | [*HTTP 422 Unprocessable Content*](https://restfulapi.net/http-status-422-unprocessable-content/) | No stored data is involved. |
| The JSON cannot be read | [*HTTP 400 Bad Request*](https://restfulapi.net/http-status-400-bad-request/) | The server cannot even see the values. |
| The record was removed for good | *HTTP 410 Gone* ([section 15.5.11](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.11)) | There is nothing left to clash with. |

## 3. What Goes Into an HTTP 409 Response

RFC 9110 says the server should include enough information for the user to recognize the source of the conflict ([section 15.5.10](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.10)). In practice, that means a short JSON body that says what clashed and points at the other side of the conflict. The annotated example shows each part.

![Annotated HTTP 409 response: the status line, the type, the title and an extension member that points to the conflicting project are each labeled](../images/ff0d9da83b-http-409-annotated-response-v2.png)

Each part of an HTTP 409 response has one job: say what clashed and where the other side is.

The body uses the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html). Extra fields such as *conflictingProject* are allowed, and clients that do not know them must ignore them. Two more tips:

- For a state conflict, add the current state, for example *“currentState”: “ARCHIVED”*, so the client does not need another request to find out.

- Do not send *Retry-After*. Waiting does not remove the conflict, only a change in the data or in the request does.

```text
POST /projects HTTP/1.1
Host: api.example.com
Content-Type: application/json

{ "name": "Apollo", "key": "APL" }

HTTP/1.1 409 Conflict
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/duplicate-key",
  "title": "A project with this key already exists.",
  "status": 409,
  "conflictingProject": "/projects/17"
}
```

## 4. Resolving HTTP 409 on the Client

An HTTP 409 is a complete answer, not a network problem, so automatic retries do not help. RFC 9110 says the user might be able to resolve the conflict and send the request again ([section 15.5.10](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.10)). These steps work for most cases:

1. Do not repeat the request unchanged, and do not put HTTP 409 into a retry-with-backoff loop.

2. Read the body to learn what blocks the request. For an outdated version, load the current record with *GET*.

3. Resolve the conflict: pick another key, merge the changes, or ask the user which version to keep.

4. Send a new request with the corrected data. This is a new request, not a retry.

One special case: a *POST* that timed out may have worked on the server. If the client sends it again, it can get HTTP 409 for its own first request. Check with a *GET* first, or use an idempotency key if the API supports one. Our [idempotency keys guide](https://restfulapi.net/idempotency-keys-in-rest-apis/) explains how.

## 5. Odd HTTP 409 Cases and Their Causes

Sometimes the client is sure the data is new, but the server still answers HTTP 409. Three causes explain most of these cases.

| Origin | Symptom | Fix |
| --- | --- | --- |
| The first request worked, but its answer got lost, and the client sent it again | The “duplicate” is the client’s own record | Check with *GET*, or send an idempotency key |
| Another user or process changed the record at the same time | The *version* in the body is older than the stored one | Load the latest version, merge, and send again |
| A soft-deleted record still blocks the key | The record is not visible, but the key is taken | Ask the API owner how deleted keys can be reused |
| Two requests passed the duplicate check at the same moment | Both pass in tests, one fails under load | On the server, use a unique database constraint (section 6) |

## 6. Preventing Duplicates in Spring Boot

A server check like “does this key exist?” followed by an insert is not safe, because two requests can pass the check at the same time. The safe way is a unique constraint in the database, with the database error turned into HTTP 409. We did not execute these examples, so please test them in your setup.

```text
@ExceptionHandler(DataIntegrityViolationException.class)
public ProblemDetail duplicate(DataIntegrityViolationException ex) {
    // In a real project, check that the cause is the unique key violation,
    // because this exception also covers other database rule errors.
    ProblemDetail pd = ProblemDetail.forStatus(HttpStatus.CONFLICT);
    pd.setType(URI.create("https://api.example.com/problems/duplicate-key"));
    pd.setTitle("A project with this key already exists.");
    return pd;
}
```

## 7. Confirming Your API Sends HTTP 409

Send the same create request twice. The first call must succeed, and the second must return HTTP 409 with a body that names the conflict.

```text
# First call: expect 201 Created
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" -d '{"name":"Apollo","key":"APL"}'

# Same key again: expect 409 and a problem body
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" -d '{"name":"Apollo 2","key":"APL"}'
```

## 8. Conclusion

HTTP 409 means the request is fine but clashes with the current data on the server, for example a duplicate key or an outdated version. Say in the body what clashed and where the other side is. Use HTTP 412 for failed header checks and HTTP 422 for wrong values. A client resolves the conflict first and then sends a new request, and never repeats the old one. See the [status codes overview](https://restfulapi.net/http-status-codes/) for the remaining codes.

## 9. References

These links lead to the official texts.

- [RFC 9110: HTTP Semantics, section 15.5.10 (HTTP 409 Conflict)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.10)

- [RFC 9110, section 15.5.13 (HTTP 412 Precondition Failed)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.13)

- [RFC 6585, section 3 (HTTP 428 Precondition Required)](https://www.rfc-editor.org/rfc/rfc6585.html#section-3)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 409 Conflict](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/409)

Happy Learning !!
