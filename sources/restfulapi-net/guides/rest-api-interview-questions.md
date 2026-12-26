<!-- 来源: https://restfulapi.net/rest-api-interview-questions/ | 分类: Guides | 原站标题: REST API Interview Questions and Answers | 发布: 2026-10-19 | 更新: 2026-10-21 -->

# REST API Interview Questions and Answers

REST API interview questions test how we explain REST concepts, use HTTP methods, and choose status codes. These answers focus on the rules behind those choices, including when clients can cache responses or retry requests safely.

Read a question, say the answer aloud in two or three sentences, and then compare it with the written answer. The 30 questions are grouped by topic, from REST basics to API design and security.

## 1. REST Basics Interview Questions

Start with a clear definition of each REST concept, then use an example to explain what it means for an API.

### 1.1. What Is REST?

Representational State Transfer (REST) is an architectural style that Roy Fielding defined in [his 2000 dissertation](https://ics.uci.edu/~fielding/pubs/dissertation/rest_arch_style.htm). Its constraints describe how clients and servers interact. In an HTTP API, clients exchange representations such as JSON documents at resource addresses called Uniform Resource Identifiers (URIs). The [REST overview](https://restfulapi.net/) explains these constraints in detail.

### 1.2. What Is the Difference Between REST and RESTful?

REST names the architectural style, and “RESTful” describes an API that follows its required constraints. In everyday use, “REST API” and “RESTful API” often mean the same thing. Strictly, using HTTP and JSON alone does not make an API RESTful. Links that guide the client through available actions are also part of REST, as [question 1.11](#1-11-what-is-hateoas) explains.

### 1.3. What Are the Six REST Constraints?

Fielding defined six [architectural constraints](https://restfulapi.net/rest-architectural-constraints/). The first five are required, and code on demand is optional.

| Constraint | What the interviewer wants to hear |
| --- | --- |
| Uniform interface | Clients use a consistent way to identify resources, exchange representations, and discover available actions. |
| Client-server | The client and the server evolve separately. |
| Stateless | Each request carries the client context needed to process it, without relying on a stored client session. |
| Cacheable | Responses say whether a client or proxy may reuse them. |
| Layered system | A proxy or a cache can sit between client and server without the client noticing. |
| Code on demand (optional) | The server can send code, such as JavaScript, for the client to run. |

For an orders API, the uniform interface means we identify an order at */orders/1001* and exchange its state as JSON. The HTTP method and headers tell the receiver how to process the message. Links in the representation tell the client which actions are available, such as canceling an open order. These are four parts of the same constraint.

### 1.4. What Is a Resource, and What Is a Representation?

A resource is any named thing the API exposes, such as the order at */orders/1001*. A representation is the state of that resource in one format at one point in time, for example a JSON document. Clients never touch the resource itself, because they get and send representations.

### 1.5. What Does Stateless Mean in REST?

Stateless means each request contains the client context needed to process it, without relying on a client session stored on the server. For example, both *GET /orders/1001* and a later request to cancel that order include credentials; the second request cannot rely on the server remembering a previous login. The server can still store resource data, such as orders, and check access against that data. [Statelessness](https://restfulapi.net/statelessness/) makes it easier to route requests to different server instances, but client context may need to be repeated in each request.

### 1.6. What Is the Difference Between REST and HTTP?

REST is an architectural style. The Hypertext Transfer Protocol (HTTP) defines how clients and servers exchange requests and responses. REST does not require HTTP, and using HTTP does not make an API RESTful. A path such as */getOrder?id=1001* is valid HTTP; its name alone does not determine whether the API follows REST constraints.

### 1.7. How Should We Name REST API Endpoints?

We use nouns for resources and let the HTTP method describe the action, such as *GET /orders* rather than *GET /getOrders*. Common [resource naming](https://restfulapi.net/resource-naming/) conventions include plural collection names, lowercase paths with hyphens, and nesting to show relationships, as in */customers/42/orders*. These are naming conventions, rather than requirements imposed by REST.

### 1.8. What Is the Difference Between Path Parameters and Query Parameters?

A path parameter supplies a value in the path, such as the order identifier in */orders/1001*. Query parameters follow the question mark and commonly filter, sort, or page a collection, as in `/orders?status=NEW&limit=20`. Both the path and the query are part of the URI; their meaning depends on the API contract.

### 1.9. What Is the Difference Between REST and SOAP?

SOAP is a messaging protocol that uses XML envelopes and can run over different underlying protocols. REST is an architectural style; HTTP APIs that follow it use HTTP methods to interact with resources and can exchange formats such as JSON or XML. The difference is the interaction model, rather than a requirement that SOAP always uses POST. The [REST vs SOAP comparison](https://restfulapi.net/soap-vs-rest-apis/) covers the design differences.

### 1.10. What Is Content Negotiation?

[Content negotiation](https://restfulapi.net/content-negotiation/) lets one URI return different representations. The client sends an *Accept* header such as *Accept: application/json*, and the server picks a matching format and names it in *Content-Type*. If the server cannot provide an acceptable format and will not send a default representation, it returns HTTP 406 Not Acceptable.

### 1.11. What Is HATEOAS?

[Hypermedia as the Engine of Application State (HATEOAS)](https://restfulapi.net/hateoas/) means representations include links or controls that guide the client to available actions. For example, an open order can include a *cancel* link that a shipped order does not offer. The client follows the supplied link rather than constructing the cancellation URI itself. The client still needs to understand what the control means and how to use it; a link does not remove that shared understanding. HATEOAS is part of the uniform interface constraint.

## 2. HTTP Methods and Status Codes Interview Questions

HTTP methods describe the requested action, and status codes describe its outcome. The distinction between safe and idempotent methods also determines when a client can retry a request.

### 2.1. What Are the Parts of an HTTP Request and Response?

In HTTP/1.1, a request has a request line (method, request target, and HTTP version), headers, and an optional body. A response has a status line (HTTP version, status code, and optional reason phrase), headers, and an optional body. Headers carry metadata such as *Content-Type* and *Location*. HTTP/2 and HTTP/3 encode this information differently.

![HTTP/1.1 request and response with the request line, headers, JSON body, response status, Location, and ETag labeled.](../images/c508a808fb-http-request-response-anatomy.png)

The Location header identifies the URI of the newly created order 1003. The token shown is illustrative. The Idempotency-Key header works only when the API implements duplicate-request handling; adding the header alone does not make POST idempotent.

### 2.2. Which HTTP Methods Does a REST API Use?

Common [HTTP methods](https://restfulapi.net/http-methods/) include GET to retrieve a representation, POST to submit data for processing, PUT to create or replace a resource at a known URI, PATCH to apply changes, and DELETE to remove a resource. HEAD retrieves response metadata without a body. OPTIONS asks about communication options, which can include supported methods.

### 2.3. What Is the Difference Between Safe and Idempotent Methods?

A [safe method](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.1), such as GET, HEAD, or OPTIONS, does not request a state change. An [idempotent method](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2) has the same intended server effect when an identical request is repeated. PUT, DELETE, and all safe methods are idempotent. A client can retry an [idempotent request](https://restfulapi.net/idempotent-rest-apis/) after a connection failure without an additional intended effect on the server.

The method definitions give these guarantees. “Not guaranteed” means an API can provide idempotency for a particular operation, but the method alone does not promise it.

| Method | Safe? | Idempotent? |
| --- | --- | --- |
| GET | Yes | Yes |
| HEAD | Yes | Yes |
| OPTIONS | Yes | Yes |
| PUT | No | Yes |
| DELETE | No | Yes |
| POST | No | Not guaranteed |
| PATCH | No | Not guaranteed |

Cacheability is a separate property. For example, OPTIONS is safe and idempotent, but its responses are not cacheable. The caching question in Section 2.11 explains when a stored response can be reused.

### 2.4. What Is the Difference Between PUT and POST?

PUT creates or replaces the state of a resource at a URI the client already knows. Repeating an identical PUT has the same intended effect, so PUT is idempotent. POST asks the target resource to process the submitted data. When a POST to a collection creates an order, the server usually chooses its URI, and repeating the request can create another order. The [PUT vs POST comparison](https://restfulapi.net/rest-put-vs-post/) explains this distinction.

In this example, the POST endpoint creates a new order on each call and does not deduplicate requests. Compare the final server state after the same request is sent twice.

![An identical PUT to /orders/ord_42 leaves one order; two POST requests to /orders create ord_1001 and ord_1002.](../images/4c97b477f1-put-vs-post-same-request-sent-twice.png)

The PUT targets one known URI. Repeating this POST creates a second order because this endpoint has no duplicate-request protection.

### 2.5. What Is the Difference Between PUT and PATCH?

PUT requests replacement of the resource state, while PATCH sends instructions for changing it. A PUT normally includes the complete client-supplied state, while the API contract defines how omitted fields and fields managed by the server are handled. For example, a PATCH can set an order’s quantity to 2 without replacing its product details. Repeating that assignment has the same effect, while repeating an instruction to add 1 changes the quantity again; PATCH is not guaranteed to be idempotent. The [PUT vs PATCH](https://restfulapi.net/put-vs-patch/) guide compares the two methods.

### 2.6. What Is the Difference Between GET and POST?

GET retrieves a representation and is safe and idempotent. Its URI can include query parameters, and its response can be reused when caching rules allow it. POST submits data for processing, usually in the request body, and is not guaranteed to be safe or idempotent. A POST can also perform a search without changing stored data.

### 2.7. What Should an API Return After POST Creates a Resource?

We return [HTTP 201 Created](https://restfulapi.net/http-status-201-created/) with a *Location* header that holds the URI of the new resource. Returning the created order in the body saves the client a second request.

For example, the client sends this HTTP/1.1 request. The first line identifies the method and target, the headers describe the body, and a blank line separates the headers from the JSON.

```textile
POST /orders HTTP/1.1
Host: api.example.test
Accept: application/json
Content-Type: application/json
Content-Length: 35

{"product":"keyboard","quantity":2}
```

The server responds with a separate message. The status line reports creation, and *Location* identifies the new order. *Content-Type* describes the returned JSON, while *Content-Length* gives its size in bytes.

```textile
HTTP/1.1 201 Created
Location: /orders/1001
Content-Type: application/json
Content-Length: 45

{"id":1001,"product":"keyboard","quantity":2}
```

### 2.8. Is DELETE Still Idempotent If the Second Call Returns HTTP 404?

Yes, because [idempotency concerns the intended effect on the server](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2), rather than identical responses. In this example, the first DELETE returns HTTP 204 and the second returns HTTP 404. After either request, the order is absent.

```textile
DELETE /orders/1002          HTTP/1.1 204 No Content      # the order is deleted
DELETE /orders/1002          HTTP/1.1 404 Not Found       # the order is still deleted
```

### 2.9. Can We Send a Body With GET?

HTTP does not forbid it, but [a GET body has no defined meaning](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.1), and some servers and proxies drop it or reject the request. For a search with a large filter, we use POST to a search endpoint.

### 2.10. Which HTTP Status Codes Should a REST Developer Know?

Status codes fall into five classes, from 1xx informational responses to 5xx server errors. These codes cover common API outcomes; the full [HTTP status codes](https://restfulapi.net/http-status-codes/) reference explains the others.

| Code | The API sends it when |
| --- | --- |
| *HTTP 200 OK* | The request succeeded; the method determines the response content. |
| *HTTP 201 Created* | A POST or PUT created a resource. |
| *HTTP 204 No Content* | A request succeeded with no body. |
| *HTTP 400 Bad Request* | The server rejects the request because of a perceived client error, such as invalid syntax. |
| *HTTP 401 Unauthorized* | Credentials are missing or invalid. |
| *HTTP 403 Forbidden* | The server understood the request but refuses to fulfill it. |
| *HTTP 404 Not Found* | The server found no current representation, or will not disclose that one exists. |
| *HTTP 422 Unprocessable Content* | The content type and syntax are understood, but the instructions cannot be processed. |
| *HTTP 429 Too Many Requests* | The client went over its rate limit. |
| *HTTP 500 Internal Server Error* | An unexpected error stopped the request. |

### 2.11. How Does HTTP Caching Work With Cache-Control and ETag?

HTTP caching stores a response so the client can reuse it instead of downloading it again. *Cache-Control* sets rules for storage and reuse. An *ETag* is a validator, a label the server assigns to a representation so a client can check whether its stored copy is still current.

For *GET /orders/1001*, a response might include *Cache-Control: private, max-age=60* and *ETag: “v7”*. A private cache, such as the browser’s cache, can normally reuse that response while it is fresh for up to 60 seconds; a shared cache must not store it. Once it becomes stale, the client can send *If-None-Match: “v7”* to check for a change.

If the representation is unchanged, the server returns *304 Not Modified* with no body, and the client reuses its stored body. If it has changed, the server returns *200 OK* with the current representation and its validator.

![Annotated HTTP 304 response showing its status line, cache headers including ETag, and absence of a response body.](../images/b463bf7922-http-304-annotated-response.png)

The image shows a general 304 response. Its Cache-Control value differs from the private order example above; a 304 carries applicable cache metadata and no representation body.

Three directives answer different questions about reuse:

| Cache-Control directive | Meaning |
| --- | --- |
| max-age=60 | The response has a freshness lifetime of 60 seconds. Its age determines how much freshness remains. |
| no-cache | The response may be stored, but it must be validated before reuse. |
| no-store | A cache must not store the response. |

The [HTTP Caching specification](https://www.rfc-editor.org/rfc/rfc9111.html) defines these rules. Idempotency alone does not make a response cacheable.

## 3. API Design and Security Interview Questions

API design questions connect HTTP behavior to practical decisions, such as reporting errors, controlling access, and dividing a collection into pages.

### 3.1. What Is the Difference Between HTTP 401 and HTTP 403?

[HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) means the request lacks valid credentials for the resource. The response [must carry a *WWW-Authenticate* header](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2), such as *WWW-Authenticate: Bearer*, that identifies an authentication scheme the client can use.

[HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/) means the server understood the request but refuses to fulfill it. Insufficient permissions are one reason, but a 403 does not prove the client was authenticated. Repeating the same credentials does not resolve a refusal based on permissions. The [HTTP 401 vs 403 vs 404 comparison](https://restfulapi.net/401-vs-403-vs-404/) explains when each response applies.

### 3.2. When Do We Return HTTP 400 and When HTTP 422?

[HTTP 400 Bad Request](https://restfulapi.net/http-status-400-bad-request/) covers perceived client errors, including malformed JSON. [HTTP 422 Unprocessable Content](https://restfulapi.net/http-status-422-unprocessable-content/) is more specific: the server understands the content type and syntax but cannot process the instructions. A quantity of zero where only positive quantities are allowed is one example. Some APIs use 400 for validation errors too, so follow the API’s documented contract.

### 3.3. How Should a REST API Report Errors?

Use an appropriate HTTP error status and [one error format](https://restfulapi.net/rest-api-error-handling/) across endpoints. [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html#section-3) defines a standard format with fields such as *title*, *detail*, and *status*, sent as JSON with *Content-Type: application/problem+json*. For an invalid order quantity, an API can return HTTP 422 with a title such as “Invalid order” and a detail such as “Quantity must be greater than zero.” Keep the HTTP status and any *status* field in the body consistent so clients and monitoring tools recognize the same outcome. Include information the client can act on, and keep stack traces, credentials, and internal database details out of the response.

### 3.4. What Is the Difference Between Authentication and Authorization?

Authentication checks who the client is, for example by validating its credentials. Authorization checks what that client may do, such as read or create orders.

For example, validating Alice’s access token establishes that the request is from Alice. Checking whether Alice may cancel order 1001 is authorization. A valid token does not automatically give Alice access to another customer’s order.

Common [authentication methods](https://restfulapi.net/rest-api-authentication/) include API keys and HTTP Basic over an encrypted HTTPS connection. APIs also accept bearer access tokens, which grant access to whoever presents them; OAuth 2.0 is an authorization framework, and JSON Web Token (JWT) is a token format.

### 3.5. How Do You Version a REST API?

Common approaches put a [version](https://restfulapi.net/versioning/) in the path (*/v2/orders*) or a custom header (*Api-Version: 2*). A path version is visible in the URI and separates cache entries by URL. A header version needs routing and caching rules that account for the header. Breaking changes usually need a new version; additive changes can stay in the current version when existing clients remain compatible.

### 3.6. How Do You Implement Pagination?

Pagination divides a collection into pages. With offset [pagination](https://restfulapi.net/api-pagination-sorting-filtering/), `?limit=20&offset=40` asks for up to 20 items after skipping the first 40. Cursor pagination instead returns a token identifying a position in a stable result order, and the client sends that token to request the next page. If a new order is inserted before an offset, later pages can repeat an item; a cursor based on a stable sort key avoids that particular shift. Offset pagination suits numbered pages, while cursors suit moving through changing collections; either response should tell the client how to get the next page.

### 3.7. What Is CORS, and Why Does the Browser Block My API Call?

Cross-Origin Resource Sharing (CORS) lets a server allow browser code from another origin to read a response; an origin is a combination of scheme, host, and port. For example, a page at *https://shop.example.test* needs CORS permission to read an API response from *https://api.example.test*. The browser checks headers such as *Access-Control-Allow-Origin*, and some requests first need an OPTIONS preflight to check permission. If the preflight fails, the browser does not send the actual request, so check both responses when diagnosing a [CORS failure](https://restfulapi.net/cors-explained/). CORS is a browser access rule, not authentication or authorization, so the API must still enforce permissions for every caller.

### 3.8. What Is the Difference Between OpenAPI and Swagger?

The OpenAPI Specification describes HTTP APIs in YAML or JSON, including their operations, parameters, and responses. It was formerly called the Swagger Specification. Today, Swagger names tools built around OpenAPI, such as Swagger UI, which renders an API description as interactive documentation.

## 4. Summary

Give a direct answer, explain the reason, and use one example. Keep retry behavior and caching rules separate: idempotency concerns repeated requests, while cache rules determine whether a stored response can be reused.

Happy Learning !!

## 5. References

- [Architectural Styles and the Design of Network-based Software Architectures, chapter 5, REST (Fielding, 2000)](https://ics.uci.edu/~fielding/pubs/dissertation/rest_arch_style.htm)

- [RFC 9110, HTTP Semantics, section 9.2, method properties](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2)

- [RFC 9110, HTTP Semantics, section 15, status codes](https://www.rfc-editor.org/rfc/rfc9110.html#section-15)

- [RFC 9111, HTTP Caching](https://www.rfc-editor.org/rfc/rfc9111.html)

- [RFC 9457, Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)
