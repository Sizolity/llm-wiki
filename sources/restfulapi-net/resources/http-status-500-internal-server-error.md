<!-- 来源: https://restfulapi.net/http-status-500-internal-server-error/ | 分类: Resources | 原站标题: HTTP Status 500 (Internal Server Error) | 发布: 2026-10-01 | 更新: 2026-10-03 -->

# HTTP Status 500 (Internal Server Error)

*HTTP 500 (Internal Server Error)* is the general server failure, and it means that something went wrong on the server, and the server did not expect it. The request may have been perfectly fine. The fault is in the server, for example a bug in the code. The rule is defined in [RFC 9110 section 15.6.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.1), the official HTTP specification.

HTTP 500 is the general “the server broke” answer. Use a more specific code when you know more: HTTP 503 when the service is down for maintenance, and a 4xx code such as HTTP 400 or HTTP 404 when the client made the mistake.

A client cannot know whether an HTTP 500 will happen again. It may retry requests that are safe to repeat, such as *GET*, a few times with growing pauses. It should not repeat a *POST* automatically.

## 1. When to Send HTTP 500 in Response

Send HTTP 500 for server problems that your code did not plan for. These are the usual cases:

- An unhandled exception, for example a *NullPointerException* in a controller.

- A database query fails in a way the code does not handle, for example a broken SQL statement.

- A configuration error, such as a missing setting or a wrong password for the database.

- Any other server failure for which no more specific 5xx code fits.

## 2. When Not to Send HTTP 500

A server that answers HTTP 500 for a wrong request teaches clients to retry something that can never work. The cards compare HTTP 500 with the three other common server errors, and the table lists client mistakes that must not end up as HTTP 500.

![Four cards comparing HTTP 500, 502, 503 and 504 by meaning, typical cause and whether to retry](../images/829bf897fa-http-5xx-compared-cards.png)

HTTP 500 is the general server error; HTTP 502, HTTP 503 and HTTP 504 each name a more specific problem.

| Situation | Better code | Why |
| --- | --- | --- |
| The JSON is broken or a value is invalid | [*HTTP 400*](https://restfulapi.net/http-status-400-bad-request/) or [*HTTP 422*](https://restfulapi.net/http-status-422-unprocessable-content/) | The client made the mistake. |
| The record does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | Nothing broke on the server. |
| The request clashes with stored data, such as a duplicate key | [*HTTP 409 Conflict*](https://restfulapi.net/http-status-409-conflict/) | A database duplicate error is a client conflict, not a crash. |
| The service is in maintenance or overloaded, and you know it | [*HTTP 503 Service Unavailable*](https://restfulapi.net/http-status-503-service-unavailable/) | The problem is known and temporary. |
| A gateway got a bad answer from the server behind it | *HTTP 502 Bad Gateway* ([section 15.6.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.3)) | The gateway knows more than “something broke”. |
| A gateway got no answer in time | *HTTP 504 Gateway Timeout* ([section 15.6.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.5)) | Same reason. |

## 3. Contents of an HTTP 500 Response

RFC 9110 says the server should explain the error and say whether it is temporary or permanent, except for *HEAD* requests ([section 15.6](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6)). The explanation must help the user without showing the inside of your system. The figure shows a good pattern: a short message plus an error id that points to the full details in your logs.

![Diagram of a request passing through browser, gateway, API and database with the same trace id, and three log lines that share the id and reveal the failing API line](../images/5a75255f24-http-500-trace-id.png)

The error id lets support find the exact log lines behind an HTTP 500 that a user saw.

- A JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html), with a general *title* and an *instance* field that holds the error id.

- No stack traces, class names, SQL or file paths. RFC 9457 warns against showing such details, because they help attackers ([section 5](https://www.rfc-editor.org/rfc/rfc9457.html#section-5)).

- No *Retry-After* header. RFC 9110 defines it for HTTP 503 and redirects, not for HTTP 500. If you know the problem is temporary, send HTTP 503 instead.

```text
HTTP/1.1 500 Internal Server Error
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/internal-error",
  "title": "The server could not complete the request.",
  "status": 500,
  "instance": "/errors/3f9c2a7e"
}
```

## 4. Retry Rules for HTTP 500

Whether to retry depends on the HTTP method. A method is *idempotent* when sending it twice has the same effect as sending it once. RFC 9110 says idempotent requests can be repeated automatically after a connection failure, and other requests should not be ([section 9.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)).

| Request | What to do | Try again? |
| --- | --- | --- |
| *GET*, *HEAD*, *PUT*, *DELETE* (idempotent) | Retry 2 or 3 times, with growing pauses and a small random extra delay. Retrying after an HTTP 500 follows the same idea, but it is common practice, not an RFC rule | Yes, a few times |
| *POST* or *PATCH* | Do not repeat automatically. The request may have worked before the error. Check the result with a *GET*, or use an idempotency key if the API offers one | Only with care |
| The same HTTP 500 on every try | Stop. Show the message and the error id to the user, so they can report it | No |

The same rules apply to HTTP 502 and HTTP 504: retry idempotent requests a few times with growing pauses, and do not repeat a *POST* automatically. Do not read the *detail* text to decide what to do. RFC 9457 says clients should not parse it ([section 3.1.4](https://www.rfc-editor.org/rfc/rfc9457.html#section-3.1.4)).

## 5. Finding the Cause of an HTTP 500

An HTTP 500 always needs a look at the server logs. The table lists where to start.

| Where to look | What to search for | Typical finding |
| --- | --- | --- |
| Application logs | The error id from the response | A stack trace with the failing line |
| Recent deployments | What changed right before the errors started | A new bug or a missing setting |
| Database logs | Errors at the same time | A failed query or a lost connection |
| Error rate per endpoint | Which URLs return HTTP 500 | One endpoint or the whole service |

## 6. Handling Unexpected Errors in Spring Boot

One handler turns every unexpected exception into the response from section 3, and writes the full stack trace to the log under the same id. The sample was written for this page and not run, so test it yourself.

```text
@ExceptionHandler(Exception.class)
public ProblemDetail unexpected(Exception ex) {
    String id = UUID.randomUUID().toString();
    log.error("Unhandled error {}", id, ex);
    ProblemDetail pd = ProblemDetail.forStatus(HttpStatus.INTERNAL_SERVER_ERROR);
    pd.setTitle("The server could not complete the request.");
    pd.setInstance(URI.create("/errors/" + id));
    return pd;
}
```

## 7. Test Commands for HTTP 500

Trigger a known failure in a test environment, never in production. Then check that the response has a short message and an error id, and that nothing from the inside of the system leaks.

```text
# Trigger a known failure: expect 500 and a problem body
curl -i https://staging.example.com/projects/trigger-error

# Check that no internals leak (no output means good)
curl -s https://staging.example.com/projects/trigger-error | grep -iE "exception|at com\.|select "
```

## 8. Conclusion

HTTP 500 means the server failed in a way it did not expect. Use it only for real server problems, and use a more specific code for client mistakes and known outages. Show a short message and an error id, and keep stack traces in the logs. A client may retry safe requests a few times, and should not repeat a *POST* automatically. The wider family is covered on the [HTTP status codes](https://restfulapi.net/http-status-codes/) page.

## 9. References

The wording of each rule can be checked in these documents.

- [RFC 9110: HTTP Semantics, section 15.6.1 (HTTP 500 Internal Server Error)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.1)

- [RFC 9110, section 15.6 (Server Error 5xx)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6)

- [RFC 9110, section 9.2.2 (Idempotent Methods)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

- [RFC 9457: Problem Details for HTTP APIs, section 5 (Security Considerations)](https://www.rfc-editor.org/rfc/rfc9457.html#section-5)

- [MDN Web Docs: HTTP 500 Internal Server Error](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/500)

Happy Learning !!
