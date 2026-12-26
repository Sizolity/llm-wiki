<!-- 来源: https://restfulapi.net/rest-api-error-handling/ | 分类: Tech – How To | 原站标题: REST API Error Handling: Status Codes and Problem Details | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# REST API Error Handling: Status Codes and Problem Details

REST API error handling is the set of rules an API follows when it cannot complete a request: which HTTP status code it returns, what the response body says, and what it writes to its own logs. Good error handling lets a program choose its next step, lets a person fix the cause, and keeps internal details on the server. The usual design today is a 4xx status code for problems the client can fix, a 5xx status code for problems on the server side, and one body format for every error, most often Problem Details from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html).

We start with the choice of status code and the few pairs of codes that cause most debates. Then we build the error body member by member, write messages that people can act on, and keep stack traces out of responses.

Later sections cover retries, a Spring Boot setup, error documentation in OpenAPI and the client side of the contract. The full list of codes lives on our [HTTP status codes](https://restfulapi.net/http-status-codes/) page, and the wider design rules are in [REST API best practices](https://restfulapi.net/rest-api-best-practices/) and [REST API security essentials](https://restfulapi.net/security-essentials/).

## 1. Who Reads an Error Response

An error response has three different readers, and each one needs something else. Client code needs a signal it can branch on without parsing English. The person in front of the screen needs a sentence that explains what to change. The team that runs the API needs enough detail in its own logs to find the cause later.

Take a request to *POST /devices* with a name that already exists. A helpful API answers [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/) with a body that names the field that clashed, so the app can say that the name is taken and let the user pick another. An unhelpful API answers HTTP 500 with the text of a database exception. The app can only show a generic failure, and the team learns about the bug from support tickets.

A few terms come up again and again in this guide, so here they are in one place.

| Term | Meaning |
| --- | --- |
| Problem Details | A standard JSON format for errors from RFC 9457, with members such as *type*, *title*, *status* and *detail*. |
| Problem type | A URI that names one kind of failure, such as a validation failure. Code branches on it. |
| Validation error | A failure caused by input that breaks a rule, such as a missing field or a value of the wrong type. |
| Trace id | A unique id placed in the response and in the server log, so that one failure can be found again. |
| Retryable error | A failure that may succeed if the same request is sent again after a wait. |
| Information leak | Internal details, such as a stack trace or SQL text, that help an attacker learn how the system is built. |

## 2. Picking a Status Code for a Failure

The status code is the first thing a client reads, and proxies, caches and monitoring tools often read nothing else. One question decides the class. Could a different request succeed? If yes, the client made the mistake and a 4xx code fits. If no, the server has to change something and a 5xx code fits.

![Decision chart: if a different request can succeed use a 4xx client error, otherwise use a 5xx server error](../images/4a56569934-rest-api-error-4xx-vs-5xx.png)

Ask whether a different request could succeed: if it could, the client owns the fix and the answer is a 4xx code; if not, the server owns it and the answer is a 5xx code.

The table maps the most common failures of a device API to a code. Each linked code has its own page with the details for that one status.

| Code | Fits when | Device API example |
| --- | --- | --- |
| [HTTP 400 Bad Request](https://restfulapi.net/http-status-400-bad-request/) | The request cannot be read, such as broken JSON. | *POST /devices* with a body that is not valid JSON |
| [HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) | The caller is not authenticated. | No token, or an expired one |
| [HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/) | The caller is known but not allowed. | A read-only user calls *DELETE /devices/{id}* |
| [HTTP 404 Not Found](https://restfulapi.net/http-status-404-not-found/) | The resource does not exist, or its existence must stay hidden. | *GET /devices/does-not-exist* |
| [HTTP 405 Method Not Allowed](https://restfulapi.net/http-status-405-method-not-allowed/) | The URL does not support that method. | *DELETE /devices* on the whole collection |
| [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/) | The request clashes with the current state. | A device with that name already exists |
| HTTP 415 Unsupported Media Type | The body format is not accepted. | A body sent as *text/plain* |
| [HTTP 422 Unprocessable Content](https://restfulapi.net/http-status-422-unprocessable-content/) | The syntax is fine, but a value breaks a rule. | A device type that is not on the allowed list |
| [HTTP 429 Too Many Requests](https://restfulapi.net/http-status-429-too-many-requests/) | The client sent too many requests in a time window. | A script that polls *GET /devices* in a tight loop |
| [HTTP 500 Internal Server Error](https://restfulapi.net/http-status-500-internal-server-error/) | An unexpected fault happened in the server. | A null pointer in the mapping code |
| HTTP 502 Bad Gateway or HTTP 504 Gateway Timeout | An upstream service failed or was too slow. | The firmware service did not answer |
| [HTTP 503 Service Unavailable](https://restfulapi.net/http-status-503-service-unavailable/) | The server is overloaded or in maintenance. | A deployment is draining traffic |

### 2.1. Malformed Input Versus Broken Rules

Teams argue most about HTTP 400 and HTTP 422. [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) defines HTTP 422 for content the server understands but cannot process. A common rule follows from that: HTTP 400 when the request cannot be parsed at all, such as broken JSON or a string where a number belongs, and HTTP 422 when it parses fine but breaks a business or validation rule. Both choices are defensible. What hurts clients is mixing them, so pick one rule, write it in the API guidelines and apply it to every endpoint.

### 2.2. Unknown Caller Versus Refused Caller

Despite its name, HTTP 401 means the server does not know who is calling, or the credentials are invalid. The response must carry a [WWW-Authenticate](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/WWW-Authenticate) header that says how to authenticate. HTTP 403 means the server knows the caller and still says no. A fresh token can fix HTTP 401, while nothing the client sends can fix HTTP 403 until someone changes its permissions.

### 2.3. Hiding Whether a Resource Exists

If user A asks for a device that belongs to user B, HTTP 403 confirms that the device exists. For sensitive data, an API can answer HTTP 404 instead, so that the response reveals nothing. The cost is harder debugging for real permission problems, so the server log should record the true reason.

### 2.4. No Errors Inside HTTP 200

Some APIs return HTTP 200 with a body such as an *error* flag set to true. Every tool that trusts status codes then sees a success: caches may store the failure, monitoring counts it as healthy traffic, and retry logic never runs. An error deserves an error status, even when the body also explains it.

## 3. Problem Details: One Body Format for Every Error

Once the status code is right, the body explains the case. The most useful habit is one format for every error in the API, including errors that the framework produces on its own, such as an unknown route or a body that is not valid JSON. Clients then need one error parser instead of one per endpoint.

[RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html), published in July 2023, defines that format under the name Problem Details for HTTP APIs. It replaced RFC 7807, so new APIs should cite RFC 9457. A Problem Details response uses the media type *application/problem+json*, and RFC 9457 allows that type even when the client asked only for *application/json*.

### 3.1. The Five Standard Members

RFC 9457 defines five members, and all of them are optional. Each one comes with a rule that many APIs get wrong, listed in the third column.

| Member | What it holds | Rule worth knowing |
| --- | --- | --- |
| *type* | A URI that names the kind of problem, such as *https://api.example.com/errors/validation*. | If it is missing, it means *about:blank*: no meaning beyond the status code. Clients use *type* as the main identifier. |
| *title* | A short summary of the problem type, such as *Validation failed*. | It stays the same for every occurrence of the type, apart from translation. |
| *status* | The HTTP status code as a number. | It is only advisory and must match the real status code of the response. |
| *detail* | An explanation of this particular occurrence. | It should help the client fix the problem, and clients should not parse it. |
| *instance* | A URI for this occurrence, such as the request path or an error id. | It may point to a page about the occurrence, or serve only as an identifier. |

![An error response has three layers: the status code, a stable type and title, and a human-readable detail with field errors](../images/2b5989cf4a-rest-api-error-layers.png)

Code branches on the status code and the problem type, while people read the detail and the field errors, so each layer must stay stable for its own reader.

If the *type* URI starts with *https*, opening it in a browser should show documentation for that problem type. RFC 9457 also says that clients should not fetch the URI automatically at runtime. It is a name first and a link second.

### 3.2. Reporting Several Invalid Fields

A form usually fails on more than one field at once. RFC 9457 shows how to add an *errors* extension member, a list in which each entry has a *detail* and a *pointer*. The pointer is a [JSON Pointer](https://www.rfc-editor.org/rfc/rfc6901.html), a short path such as *#/type* that locates the bad value in the request body. Our device API uses the same shape for a failed create request and adds a *traceId* extension.

```text
HTTP/1.1 422 Unprocessable Content
Content-Type: application/problem+json

{
  "type": "https://api.example.com/errors/validation",
  "title": "Validation failed",
  "status": 422,
  "detail": "The request has 2 invalid fields.",
  "instance": "/devices",
  "traceId": "c1f0a7d2-51b4-4f3a-9d80-3f2a6b0e77aa",
  "errors": [
    { "pointer": "#/name", "detail": "must not be empty" },
    { "pointer": "#/type", "detail": "must be one of: thermostat, sensor, camera" }
  ]
}
```

All invalid fields go into one response. Returning only the first one forces the user through several rounds of fixing and resending the form.

### 3.3. Extension Members and Mixed Failures

Members beyond the five standard ones are called extension members, like *errors* and *traceId* above. RFC 9457 says that clients must ignore extension members they do not recognize. That rule lets an API add a new member later without breaking anyone.

A different case is a request that fails for unrelated reasons, for example a permission problem and a validation problem at the same time. RFC 9457 recommends reporting the most relevant or urgent problem rather than inventing a combined type. Several failures of the same type, such as many invalid fields, still fit into one list as in section 3.2.

### 3.4. Registered Problem Types

RFC 9457 created the IANA [HTTP Problem Types](https://www.iana.org/assignments/http-problem-types) registry for problem types that many APIs can share. At the time of writing it lists *about:blank* and a handful of types from other IETF specifications, so most APIs still define their own types. Before inventing a type for a common situation, it is worth a quick look at the registry.

## 4. Messages a Person Can Act On

A message is useful when the reader knows what to do next. It says what went wrong, which value caused it and what is allowed instead. Compare the pairs in the table.

| Unhelpful message | Helpful message |
| --- | --- |
| Error | The device name must not be empty. |
| Invalid request | The field type must be one of thermostat, sensor or camera. |
| NullPointerException at DeviceService.java:88 | Something went wrong on our side. Quote trace id c1f0a7d2 when you contact support. |
| Bad credentials for user admin | The email or password is not correct. |
| Constraint violation: uk_device_name | A device named sensor-1 already exists. |

Two more rules help. Keep the *type* stable when the wording of a message changes, because client code matches on the type and not on the text. And if the API serves several languages, translate *title*, *detail* and the field messages, never the *type*.

## 5. Keeping Internals Out of Error Responses

Error responses are a common source of information leaks. Attackers read them closely, because a stack trace or an SQL fragment shows how the system is built. RFC 9457 warns about the same risk in its security section, and the [OWASP Error Handling Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Error_Handling_Cheat_Sheet.html) covers it in more depth.

- Stack traces, class names, SQL text, file paths and server versions stay in the server log and never go into a response.

- Login failures get one generic message, because separate messages for an unknown user and a wrong password let an attacker test which accounts exist.

- Unexpected errors use the same shape as expected ones, because a different format reveals which code path failed.

- Default framework error pages are turned off, because they often include debug details.

- Every 5xx failure is logged with the trace id, the request path and the full exception, and the client receives only the trace id.

The trace id connects the two worlds. The user sees a short id and can quote it to support. The log holds the full exception under the same id. Nothing sensitive crosses from one side to the other.

![Sequence diagram: the API logs the full stack trace with id c1f0, returns HTTP 500 with only the id, and support later finds the exception by searching the logs for c1f0](../images/cc1a683bfc-rest-api-error-trace-id-flow.png)

The client receives only the trace id, the log keeps the full exception under the same id, and support joins the two without exposing anything.

## 6. Telling Clients Whether to Retry

After a failure, a client must decide whether to send the same request again. Some failures go away after a short wait. Others fail the same way every time, and each retry only adds load to a server that may already be struggling.

| Status | Retry? | Notes |
| --- | --- | --- |
| HTTP 400, HTTP 403, HTTP 404, HTTP 409, HTTP 422 | No, not until something changes | The request or the data must change first. |
| HTTP 401 | Once, with a fresh token | A second failure means the credentials are wrong. |
| HTTP 408 Request Timeout | Yes | The server gave up waiting for the client to finish the request. |
| HTTP 429 | Yes, after the wait the server asks for | Follow the *Retry-After* header, which [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html) allows with this code. |
| HTTP 500 | Maybe | Only for requests that are safe to repeat. |
| HTTP 502, HTTP 503, HTTP 504 | Yes, with backoff | These are usually temporary. |

Servers can help here. The [Retry-After](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Retry-After) header, sent with HTTP 429 or HTTP 503, tells the client how long to wait. Clients should combine it with backoff, which means waiting longer after each failed attempt, as our guide to [API throttling](https://restfulapi.net/rest-api-throttling/) explains.

A retry is safe only when repeating the request gives the same result. A *PUT* that replaces a device can be repeated. A *POST* that creates a device may create it twice, unless the API supports idempotency keys as described in [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/).

## 7. Problem Details in Spring Boot

Spring supports Problem Details through the *ProblemDetail* class and the [error responses support](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-ann-rest-exceptions.html) in Spring MVC. One property switches it on for the exceptions Spring raises itself, such as an unsupported media type. Our own exceptions are then handled in one place. More Spring material is in our [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/).

```text
spring.mvc.problemdetails.enabled=true
```

```text
@RestControllerAdvice
public class ApiExceptionHandler {

    private static final Logger log = LoggerFactory.getLogger(ApiExceptionHandler.class);

    @ExceptionHandler(DeviceNotFoundException.class)
    ProblemDetail notFound(DeviceNotFoundException ex) {
        ProblemDetail pd = ProblemDetail.forStatusAndDetail(HttpStatus.NOT_FOUND, ex.getMessage());
        pd.setTitle("Device not found");
        pd.setType(URI.create("https://api.example.com/errors/device-not-found"));
        return pd;
    }

    @ExceptionHandler(Exception.class)
    ProblemDetail unexpected(Exception ex) {
        String traceId = UUID.randomUUID().toString();
        log.error("Unexpected error, traceId={}", traceId, ex);
        ProblemDetail pd = ProblemDetail.forStatusAndDetail(
            HttpStatus.INTERNAL_SERVER_ERROR,
            "Something went wrong on our side. Quote the trace id when you contact support.");
        pd.setProperty("traceId", traceId);
        return pd;
    }
}
```

The first handler turns a known exception into HTTP 404 with a clear message. The second is the safety net. It logs the real exception with a trace id and returns only a generic message.

### 7.1. Adding Field Errors to Validation Failures

The built-in response for a failed *@Valid* check has status HTTP 400 and the detail *Invalid request content.*, without any list of fields. To report each field, we can extend *ResponseEntityExceptionHandler* and override one method. The code below follows the *pointer* and *detail* shape from section 3.2. We have not run these snippets, so treat them as a starting point and test them in your own project.

```text
@RestControllerAdvice
public class ValidationHandler extends ResponseEntityExceptionHandler {

    @Override
    protected ResponseEntity<Object> handleMethodArgumentNotValid(
            MethodArgumentNotValidException ex, HttpHeaders headers,
            HttpStatusCode status, WebRequest request) {

        ProblemDetail pd = ex.getBody();          // status 400, generic detail
        pd.setType(URI.create("https://api.example.com/errors/validation"));
        pd.setTitle("Validation failed");
        pd.setProperty("errors", ex.getFieldErrors().stream()
            .map(this::toEntry)
            .toList());
        return handleExceptionInternal(ex, pd, headers, status, request);
    }

    private Map<String, String> toEntry(FieldError error) {
        String pointer = "#/" + error.getField().replace('.', '/');
        String detail = Objects.toString(error.getDefaultMessage(), "is not valid");
        return Map.of("pointer", pointer, "detail", detail);
    }
}
```

Spring keeps HTTP 400 for these failures by default. If the API guidelines choose HTTP 422 for rule violations, the handler can pass *HttpStatus.UNPROCESSABLE_CONTENT* instead and update the *status* member to match. That constant arrived in Spring Framework 7, and older versions call it *UNPROCESSABLE_ENTITY*. The helper turns the dots in nested field names into the slashes of a JSON Pointer. List positions such as *items[0]* still need extra handling.

## 8. Errors in the API Contract

Errors are part of the contract, so they belong in the API description. In an [OpenAPI](https://spec.openapis.org/oas/latest.html) file, each operation should list the error responses it can return, and all of them should point to one shared Problem Details schema. Clients that generate code from the description then get typed errors for free.

```text
components:
  schemas:
    Problem:
      type: object
      properties:
        type:     { type: string, format: uri-reference }
        title:    { type: string }
        status:   { type: integer }
        detail:   { type: string }
        instance: { type: string, format: uri-reference }
  responses:
    DeviceNotFound:
      description: The device does not exist.
      content:
        application/problem+json:
          schema:
            $ref: '#/components/schemas/Problem'
```

- Each operation lists the status codes it can return, not only the success code.

- Each problem type has a short entry that says what causes it and how to fix it.

- Each type URI leads to a real page, so a developer who opens it finds that explanation.

## 9. Reading Errors on the Client Side

A well-designed error helps only if the client reads it in the right order. The status code comes first, because it works even when the body is missing or comes from a proxy. The *type* comes next, for the cases the client knows how to handle. Anything else falls back to generic handling for the status class.

```text
async function handleError(response) {
  const isProblem = (response.headers.get('Content-Type') || '')
    .startsWith('application/problem+json');
  const problem = isProblem ? await response.json() : {};

  if (problem.type === 'https://api.example.com/errors/validation') {
    return showFieldErrors(problem.errors || []);
  }
  if (response.status === 401) {
    return refreshTokenAndRetryOnce();
  }
  // unknown type: fall back on the status code, keep the trace id for support
  return showGenericError(response.status, problem.detail, problem.traceId);
}
```

This order survives change. A new problem type that the client has never seen lands in the fallback branch, and new extension members are ignored, as RFC 9457 requires. The client keeps working while the API grows.

## 10. Error Responses Before and After

Applying these rules changes how each failure of the device API looks to a client. The table compares the old behavior with the new one.

| Situation | Before | After |
| --- | --- | --- |
| *POST /devices* with a duplicate name | HTTP 500 with a database message | HTTP 409 with a Problem Details body naming the field |
| *GET /devices/{id}* for an unknown id | HTTP 200 with an empty body, or an HTML page | HTTP 404 with *application/problem+json* |
| *PUT /devices/{id}/configurations* with bad values | HTTP 400 with the text error | HTTP 422 with a list of pointers and messages |
| Unexpected failure | Stack trace in the response | Generic message and a trace id, full detail in the logs |
| Overload | Timeouts with no hint | HTTP 503 or HTTP 429 with a *Retry-After* header |

## 11. Checking the Error Paths Before Release

Error paths break quietly, because most tests cover only the happy path. These checks catch the common gaps and take a few minutes with any HTTP client.

1. Send a body that is not valid JSON, then check the status code, the *Content-Type* and whether the body leaks anything internal.

2. Request a URL that has no route at all, and confirm that the framework answers in the same Problem Details format as your own handlers.

3. Force an exception in a handler, and check that the response holds only a generic message and a trace id while the log holds the full exception under that id.

4. Send too many requests in a short time, and confirm that the HTTP 429 response carries a *Retry-After* header.

5. Compare the *status* member with the real status code in every error response, because they must match.

## 12. Questions About Error Formats

These questions come up often when teams design their error format.

### 12.1. Do We Need Problem Details, or Can We Keep Our Own Format?

A custom format works if every endpoint uses it, including framework errors. Problem Details has the advantage that frameworks such as Spring and many client libraries already understand it, so both sides write less code. Moving from a custom format is itself a breaking change, so plan it as described in our guide to [breaking changes and API deprecation](https://restfulapi.net/breaking-changes-and-api-deprecation/).

### 12.2. How Much Detail Is Too Much?

Too much is anything the caller cannot act on and anything that describes how the server is built. Field names, allowed values and limits help. Class names, query text and host names do not.

### 12.3. Is RFC 7807 Still Valid?

RFC 7807 is obsolete, and RFC 9457 replaced it in July 2023. The JSON format stayed compatible, so existing responses keep working. The new RFC adds the problem type registry, guidance for several problems in one request and advice on type URIs that cannot be opened.

## 13. Conclusion

Good error handling gives every audience what it needs: a status code for programs, a clear message for people, and the full details in the server logs. Use HTTP 4xx for problems the client can fix and HTTP 5xx for server problems, return one Problem Details format for every error, and tell clients whether a retry makes sense.

## 14. References

These sources back the rules and examples in this guide.

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

- [RFC 6585: Additional HTTP Status Codes](https://www.rfc-editor.org/rfc/rfc6585.html)

- [RFC 6901: JSON Pointer](https://www.rfc-editor.org/rfc/rfc6901.html)

- [IANA HTTP Problem Types registry](https://www.iana.org/assignments/http-problem-types)

- [MDN: HTTP response status codes](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status)

- [OWASP Error Handling Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Error_Handling_Cheat_Sheet.html)

- [Spring Framework: Error Responses](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-ann-rest-exceptions.html)

- [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)

Happy Learning !!
