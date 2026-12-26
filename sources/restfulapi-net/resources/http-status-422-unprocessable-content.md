<!-- 来源: https://restfulapi.net/http-status-422-unprocessable-content/ | 分类: Resources | 原站标题: HTTP Status 422 (Unprocessable Content) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 422 (Unprocessable Content)

*HTTP 422 (Unprocessable Content)* shows that the server could read the request, but the values in it break a rule. For example, the JSON is valid, but the project name is empty or the budget is negative. The rule is defined in [RFC 9110 section 15.5.21](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.21), the official HTTP specification.

Use HTTP 422 for values that are wrong. Use HTTP 400 instead when the server cannot read the request at all, for example because of broken JSON. Older documents call this code *Unprocessable Entity*. RFC 9110 renamed it to *Unprocessable Content* and kept the number.

When HTTP 422 comes back, the client should not send the same request again, because the same values will fail again. The client should fix the values listed in the response and send a new request.

## 1. When to Send HTTP 422 in Response

A server checks a request in steps. First it checks that the body can be read (the syntax), then that the format is supported (the media type), and then it checks the values. HTTP 422 belongs to the last step, as the figure shows.

![Funnel diagram of four checks a request passes: parsing leads to 400, media type leads to 415, value rules lead to 422, and current state leads to 409 before the request is accepted](../images/55059ee869-http-422-four-checks.png)

A request that passes the reading and format checks can still fail the value rules.

These are the usual cases for HTTP 422:

- A required field is empty or missing, for example *“name”: “”*.

- A value is outside the allowed range or pattern, for example a negative *budget* or a *key* with lowercase letters when only uppercase is allowed.

- Two fields contradict each other, for example an *endDate* before the *startDate*.

- A *PATCH* request is well formed, but the change cannot be applied to the resource. [RFC 5789 section 2.2](https://www.rfc-editor.org/rfc/rfc5789.html#section-2.2) names HTTP 422 for this case.

## 2. When Not to Send HTTP 422

Changing one detail in a request can change the correct status code. The figure shows the same create request in four versions, each with a different answer.

![Four versions of the same create request: broken JSON gets HTTP 400, a plain text body gets HTTP 415, a blank name and negative budget get HTTP 422, and a duplicate key gets HTTP 409](../images/dd1712af8a-http-422-one-request-four-answers.png)

Change one thing in the request, and the correct status changes too.

The table adds the other cases where a different code fits:

| Problem | Use | Why |
| --- | --- | --- |
| The JSON cannot be read | [*HTTP 400 Bad Request*](https://restfulapi.net/http-status-400-bad-request/) | The server cannot see the values. |
| The *Content-Type* is not supported | *HTTP 415 Unsupported Media Type* ([section 15.5.16](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.16)) | The format is the problem, not the values. |
| The values are fine but clash with stored data, such as a duplicate key | [*HTTP 409 Conflict*](https://restfulapi.net/http-status-409-conflict/) | The stored data is the problem. |
| A version check in the headers failed | [*HTTP 412 Precondition Failed*](https://restfulapi.net/http-status-412-precondition-failed/) | The header check is the problem. |
| The user is not logged in, or not allowed | [*HTTP 401*](https://restfulapi.net/http-status-401-unauthorized/) or [*HTTP 403*](https://restfulapi.net/http-status-403-forbidden/) | The values were never checked. |

Some APIs use HTTP 400 for all input errors, including wrong values. That is also a valid choice. Spring Boot does it by default, while frameworks such as FastAPI, Rails and Laravel use HTTP 422. Pick one, write it in your API documentation, and use it everywhere.

## 3. Making the HTTP 422 Response Useful

The most helpful HTTP 422 response lists every wrong field at once, so the user can fix all of them in one go. We recommend these parts:

- A JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html), with *type*, *title* and *status*.

- An *errors* list with one entry per wrong field. Each entry names the field with a *pointer* such as *#/name* (this path format is called a *JSON Pointer*) and says what is wrong in *detail*.

- No *Retry-After* header, because the same values will fail again at any time.

```text
POST /projects HTTP/1.1
Host: api.example.com
Content-Type: application/json

{ "name": "", "key": "apollo-1", "startDate": "2026-12-01", "endDate": "2026-11-01", "budget": -5 }

HTTP/1.1 422 Unprocessable Content
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/validation-error",
  "title": "Your request is not valid.",
  "status": 422,
  "errors": [
    { "pointer": "#/name",    "detail": "must not be blank" },
    { "pointer": "#/key",     "detail": "must be 2 to 10 uppercase letters" },
    { "pointer": "#/endDate", "detail": "must be on or after startDate" },
    { "pointer": "#/budget",  "detail": "must be zero or greater" }
  ]
}
```

## 4. Correcting Values After HTTP 422

Do not repeat the request. The server understood it and told the client exactly which values to change. These steps work for most clients:

1. Read the *errors* list and show each message next to the field named in its *pointer*. In a form, this means the user sees the error right under the wrong field.

2. Let the user fix the values, then send a new request.

3. Ignore fields in the response that your code does not know. RFC 9457 requires clients to do this ([section 3.2](https://www.rfc-editor.org/rfc/rfc9457.html#section-3.2)).

4. Use the *type* value, not the *detail* text, if your code needs to decide what to do. The text can change, and RFC 9457 says clients should not parse it ([section 3.1.4](https://www.rfc-editor.org/rfc/rfc9457.html#section-3.1.4)).

5. Handle HTTP 400 and HTTP 422 the same way if the API may use either one for input errors.

## 5. Investigating a Puzzling HTTP 422

Sometimes the client sends values that look right, but the server still answers HTTP 422. Most of these mistakes happen in client code.

| Cause | What you see | How to fix it |
| --- | --- | --- |
| A number is sent as text | *“budget”: “5000”* instead of *“budget”: 5000* | Send numbers without quotes |
| The date format is different from what the API expects | *10/30/2026* instead of *2026-10-30* | Use the date format from the API documentation |
| A field name has a different spelling or case | *projectName* instead of *name* | Copy field names from the documentation or the OpenAPI file |
| A rule depends on another field | *endDate* is rejected only together with a certain *startDate* | Read all messages in the *errors* list, not only the first one |
| The API rejects unknown fields | An extra field from an old client version causes the error | Remove fields the API does not know |

## 6. Spring Configuration for HTTP 422

Spring Boot answers a failed *@Valid* check with HTTP 400 by default. If your API uses HTTP 422, one handler changes the status and builds the *errors* list. These are untested examples, so verify them before you copy them.

```text
@RestControllerAdvice
public class ValidationErrors {

    @ExceptionHandler(MethodArgumentNotValidException.class)
    public ProblemDetail invalid(MethodArgumentNotValidException ex) {
        ProblemDetail pd = ProblemDetail.forStatus(HttpStatus.UNPROCESSABLE_ENTITY);
        pd.setType(URI.create("https://api.example.com/problems/validation-error"));
        pd.setTitle("Your request is not valid.");
        pd.setProperty("errors", ex.getFieldErrors().stream()
            .map(e -> Map.of("pointer", "#/" + e.getField(),
                             "detail", e.getDefaultMessage()))
            .toList());
        return pd;
    }
}
```

## 7. Testing the HTTP 422 Path

Send a body that is valid JSON with wrong values, then change one thing at a time to see the neighboring codes from the figure in section 2.

```text
# Valid JSON, blank name: expect 422 with an errors list
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" -d '{"name":"","key":"APL"}'

# Broken JSON: expect 400
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" -d '{"name":'

# Wrong format: expect 415
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: text/plain" -d 'name=Apollo'
```

## 8. Conclusion

HTTP 422 means the server could read the request, but some values break the rules. List every wrong field in an *errors* list so the user can fix them all at once. Use HTTP 400 for unreadable requests, HTTP 415 for unsupported formats and HTTP 409 for clashes with stored data. A client fixes the values and sends a new request, and never repeats the old one. Each other code is described in the [status codes list](https://restfulapi.net/http-status-codes/).

## 9. References

The specs and guides below cover the topic in more depth.

- [RFC 9110: HTTP Semantics, section 15.5.21 (HTTP 422 Unprocessable Content)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.21)

- [RFC 9110, section 15.5.16 (HTTP 415 Unsupported Media Type)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.16)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [RFC 5789: PATCH Method for HTTP, section 2.2](https://www.rfc-editor.org/rfc/rfc5789.html#section-2.2)

- [MDN Web Docs: HTTP 422 Unprocessable Content](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/422)

Happy Learning !!
