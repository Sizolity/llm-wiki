<!-- 来源: https://restfulapi.net/http-status-400-bad-request/ | 分类: Resources | 原站标题: HTTP Status 400 (Bad Request) | 发布: 2026-10-01 | 更新: 2026-10-01 -->

# HTTP Status 400 (Bad Request)

*HTTP 400 (Bad Request)* signals that the server could not understand the request, so it did not process it. The problem is on the client side: the request is broken in some way, for example the JSON body has a typo. The rule is defined in [RFC 9110 section 15.5.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.1), the official HTTP specification.

HTTP 400 is the general “your request is wrong” answer. Use it only when no more specific status code fits, unless your API has chosen HTTP 400 for all input errors. For example, use HTTP 401 when the user is not logged in, and HTTP 404 when the resource does not exist.

After an HTTP 400, the client should not send the same request again, because it will fail again. The client has to fix the request first. A good HTTP 400 response tells the client exactly what to fix.

## 1. When to Send HTTP 400 in Response

Send HTTP 400 when the server cannot read or make sense of the request. This check happens early, before the server looks at business rules such as “is this email already taken”. These are the usual cases:

- The body is not valid JSON or XML. A missing quote, an extra comma at the end, or a missing closing bracket all make the body unreadable.

- A value in the URL or the query string cannot be used, for example *pageSize=-5* or *sort=colour* when the API only knows *name*, *createdAt* and *dueDate*. Many APIs answer HTTP 400 for wrong query parameters, even when the value is readable. If your API uses HTTP 422 for wrong values, use it here too.

- The message itself is broken. For example, the *Content-Length* header says the body has 120 bytes, but it has 90.

- A required header is missing or malformed. HTTP/1.1 even says the server must answer with HTTP 400 when the *Host* header is missing or appears twice ([RFC 9112 section 3.2](https://www.rfc-editor.org/rfc/rfc9112.html#section-3.2)), or when there is a space between a header name and its colon ([RFC 9112 section 5.1](https://www.rfc-editor.org/rfc/rfc9112.html#section-5.1)).

- Your API uses HTTP 400 for all input errors, including invalid values. This is a valid choice if your documentation says so, but HTTP 422 gives the client more information (see section 2).

The request below has an extra comma after the last value. A JSON parser cannot read it, so the server answers with HTTP 400.

```text
POST /projects HTTP/1.1
Host: api.example.com
Content-Type: application/json

{ "name": "Apollo", "key": "APL", }
```

![Dark terminal style panel showing an HTTP request with an invalid JSON body, a wrong Content-Length and a Host header, each marked as a separate cause of a 400 response](../images/7052ae2277-http-400-three-causes.png)

Three different mistakes in one request can each cause an HTTP 400.

## 2. When Not to Send HTTP 400

Beginners often send HTTP 400 for every error. This makes the life of the client harder, because a more specific code tells the client what went wrong without reading the body. The decision tree shows one common order in which an API checks a request, and which status each failed check gives.

![Decision tree that asks eight questions about a failed request and points to HTTP 400, 401, 403, 404, 405, 415, 422 or 409, with HTTP 400 highlighted](../images/ddec403801-http-400-which-status-decision-tree-v2.png)

One common order of checks. HTTP 400 is the answer only when the server cannot read the request.

The table gives the same choices with an example for each. The most common question is HTTP 400 or HTTP 422: use HTTP 400 when the server cannot read the request, and HTTP 422 when it can read it but a value breaks a rule.

| Situation | Use this status instead | Example |
| --- | --- | --- |
| The user is not logged in, or the token is invalid | [*HTTP 401 Unauthorized*](https://restfulapi.net/http-status-401-unauthorized/) | No *Authorization* header |
| The user is logged in but not allowed | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) | A viewer tries to delete a project |
| The resource does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | *GET /projects/9999* |
| The URL does not accept this method | [*HTTP 405 Method Not Allowed*](https://restfulapi.net/http-status-405-method-not-allowed/) | *DELETE /projects* |
| The request clashes with stored data | [*HTTP 409 Conflict*](https://restfulapi.net/http-status-409-conflict/) | The project key already exists |
| A version check in the headers failed | [*HTTP 412 Precondition Failed*](https://restfulapi.net/http-status-412-precondition-failed/) | *If-Match* has an old *ETag* |
| The body format is not supported | *HTTP 415 Unsupported Media Type* ([section 15.5.16](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.16)) | XML sent to a JSON-only API |
| The JSON is readable, but a value breaks a rule | [*HTTP 422 Unprocessable Content*](https://restfulapi.net/http-status-422-unprocessable-content/) | A negative budget |
| The server itself failed | [*HTTP 500 Internal Server Error*](https://restfulapi.net/http-status-500-internal-server-error/) | A bug throws an exception |

## 3. Writing a Helpful HTTP 400 Response

RFC 9110 says the server should send a body that explains the error ([section 15.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5)). A good explanation saves the client developer from guessing. We recommend these parts:

- A JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html). It has a *type* (a link that names the kind of error), a *title* (a short sentence for humans) and a *status* (the same number as in the status line).

- For wrong parameters or fields, an *errors* list that names each problem, so the client can fix all of them at once.

- No *Retry-After* header, because the same request will never work, no matter how long the client waits.

- No stack traces, class names or SQL. The error message is for the client, and internal details help attackers more than users.

Example 1 is the answer for the broken JSON from section 1:

```text
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/malformed-json",
  "title": "The request body is not valid JSON.",
  "status": 400,
  "detail": "Unexpected character at line 1, column 34."
}
```

Example 2 is the answer for wrong query parameters. Each entry in *errors* names one parameter and says what is allowed:

```text
GET /projects?pageSize=-5&sort=colour HTTP/1.1
Host: api.example.com

HTTP/1.1 400 Bad Request
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/invalid-parameters",
  "title": "One or more query parameters are invalid.",
  "status": 400,
  "errors": [
    { "parameter": "pageSize", "detail": "must be between 1 and 100" },
    { "parameter": "sort", "detail": "must be one of: name, createdAt, dueDate" }
  ]
}
```

## 4. Fixing the Request After HTTP 400

An HTTP 400 is not a temporary problem, so retrying does not help. The client has to change the request. These steps work for most clients:

1. Do not send the same request again, and do not put HTTP 400 into the automatic retry logic. Automatic retries are meant for temporary errors such as HTTP 429, HTTP 503 and network timeouts.

2. Read the *title* and the *errors* list in the body. RFC 9110 says the client should show the explanation to the user ([section 15.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5)).

3. Fix the request, for example the JSON or the parameter value, and send it as a new request.

4. Use the *type* value, not the *detail* text, if the code needs to decide what to do. The *detail* text can change, and [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html#section-3.1.4) says clients should not parse it.

## 5. Tracking Down Unwanted HTTP 400 Responses

Sometimes the client code looks right, but the server still answers with HTTP 400. The table lists common causes on the client side and how to find them.

| Cause | Clue | Fix |
| --- | --- | --- |
| The body is built by joining strings, and a quote or comma breaks the JSON | The body looks fine in the code, but the server cannot read it | Build the body with a JSON library, for example *JSON.stringify* in JavaScript |
| The *Content-Type* header is missing or wrong | The server ignores the body or cannot read it | Send *Content-Type: application/json* with a JSON body |
| A value in the URL is not encoded | A space or *&* in a search term breaks the query string | Encode values, for example with *encodeURIComponent* in JavaScript |
| A proxy or tool removes or changes a header | The request works with curl but not through the proxy | Compare the raw request at the client and in the server logs |
| The server limits header or cookie size | Large cookies or tokens trigger HTTP 400 before your code runs | Remove old cookies or ask the API owner about the limits |

## 6. Implementing HTTP 400 in Spring Boot

In Spring Boot, a body that cannot be read raises an *HttpMessageNotReadableException*. One handler turns it into the problem response from section 3. These examples were not run here, so verify them against your framework version.

```text
@RestControllerAdvice
public class ApiErrors {

    @ExceptionHandler(HttpMessageNotReadableException.class)
    public ProblemDetail malformedBody(HttpMessageNotReadableException ex) {
        ProblemDetail pd = ProblemDetail.forStatus(HttpStatus.BAD_REQUEST);
        pd.setType(URI.create("https://api.example.com/problems/malformed-json"));
        pd.setTitle("The request body is not valid JSON.");
        return pd;   // no ex.getMessage(): it can contain parser internals
    }
}
```

## 7. curl Checks for HTTP 400

You can see a real HTTP 400 from a public server in one line. The command below removes the required *Host* header from an HTTP/1.1 request to *nginx.org*. This is real output from October 2, 2026, shortened:

```text
$ curl -i --http1.1 -H "Host:" https://nginx.org/
HTTP/1.1 400 Bad Request
Server: nginx
Content-Type: text/html

<html>
<head><title>400 Bad Request</title></head>
```

The server answers with an HTML page because nginx.org is a website. Your API should answer with a JSON problem body instead. To test your own API, send a broken body and a wrong parameter, and check that both return HTTP 400 with a clear message:

```text
# Broken JSON (extra comma): expect 400 and application/problem+json
curl -i -X POST https://api.example.com/projects \
  -H "Content-Type: application/json" -d '{"name":"Apollo",}'

# Wrong query parameter: expect 400 with an errors list
curl -i "https://api.example.com/projects?pageSize=-5"
```

## 8. Conclusion

HTTP 400 means the server could not understand the request. Send it for broken JSON, unusable parameters and broken messages, and use a more specific code such as HTTP 401, HTTP 404 or HTTP 422 when one fits. Return a JSON problem body that says what to fix. A client that gets an HTTP 400 fixes the request and sends a new one, and never repeats the same request. To compare it with other codes, open the [HTTP status codes](https://restfulapi.net/http-status-codes/) page.

## 9. References

The standards and docs used for this page are linked here.

- [RFC 9110: HTTP Semantics, section 15.5.1 (HTTP 400 Bad Request)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.1)

- [RFC 9112: HTTP/1.1, section 3.2 (Request Target and Host)](https://www.rfc-editor.org/rfc/rfc9112.html#section-3.2)

- [RFC 9112: HTTP/1.1, section 5.1 (Field Line Parsing)](https://www.rfc-editor.org/rfc/rfc9112.html#section-5.1)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 400 Bad Request](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/400)

Happy Learning !!
