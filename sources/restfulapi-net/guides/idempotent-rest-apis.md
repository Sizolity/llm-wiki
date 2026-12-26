<!-- 来源: https://restfulapi.net/idempotent-rest-apis/ | 分类: Guides | 原站标题: Idempotent REST API | 发布: 2018-03-21 | 更新: 2026-10-09 -->

# Idempotent REST API

**An idempotent REST API operation is one that leaves the server in the same state whether the client sends the request once or many times.** HTTP defines idempotency for request methods in [section 9.2.2 of RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2). GET, PUT and DELETE are idempotent, whereas POST and PATCH are not.

We need idempotent operations whenever the same request can reach the server twice. For example, a mobile app retries a payment after a timeout, or a webhook sender delivers the same event again because our server answered too slowly.

The following example sends the same DELETE request twice to an orders API.

```textile
DELETE /orders/ord_42 HTTP/1.1     # first call
HTTP/1.1 204 No Content            # the server deletes the order

DELETE /orders/ord_42 HTTP/1.1     # second call, same request
HTTP/1.1 404 Not Found             # the order is still deleted
```

Notice that the two responses are different, but the order is gone after one call and after two calls. The same final state after any number of calls is what makes DELETE idempotent.

In this article, we cover the following topics.

- What idempotent means in RFC 9110, and how idempotent methods differ from safe methods.

- Which HTTP methods are idempotent, and why POST and PATCH are not.

- How to retry POST and PATCH requests without duplicates, using an *Idempotency-Key* header, client-chosen IDs, database constraints and *If-Match*.

- How clients retry requests and how we test idempotency.

- A working Python example that we can run and verify.

## 1. What Does Idempotent Mean in a REST API?

The word idempotent comes from math, where an operation is idempotent when applying it twice gives the same result as applying it once. For example, the absolute value is idempotent, because *abs(abs(-5))* and *abs(-5)* both return 5. HTTP uses the same idea for requests. A request method is idempotent when [the intended effect on the server of many identical requests is the same as the effect of one request](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2).

The intended effect is the change that the client asked for, such as a stored order or a deleted file, and not the response that the client gets back.

### 1.1. Does an Idempotent Request Return the Same Response?

A repeated idempotent request can get a different status code or a different body, as we saw with DELETE in the intro. The RFC definition also does not stop the server from doing extra work that the client did not ask for. RFC 9110 [allows the server to log each request](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2) or keep a revision history for every idempotent request.

Suppose an online store logs every GET request on */orders/ord_42* and counts how many times support agents opened the order. The log file and the counter change with every call, but GET stays idempotent, because the client asked only to read the order and the order does not change.

Idempotent also does not mean “returns the same data every time”. When another client changes the price of a product between two GET requests, the second GET returns the new price, and GET is still idempotent because our own requests changed nothing.

**Idempotency compares the state of the server after one request with the state after many identical requests, and the responses are allowed to differ.**

### 1.2. Why Does Idempotency Matter for Retries?

A client that sends a request and gets no answer cannot tell what happened on the server. Either the request was lost on the way to the server, or the server processed the request and the response was lost on the way back, for example when a load balancer closed the connection after its timeout.

Suppose a customer taps “Place order” in a mobile app while the phone switches from Wi-Fi to mobile data. The app gets a timeout. If the app sends the same POST request again, the customer may get two orders and two charges. If the request is idempotent, the app can send the request again and the server ends up in the same state either way.

In the diagram, the same lost response leads to two orders with POST and to one order with PUT.

![Two sequence diagrams side by side. Left, POST /orders creates ord_1001, the 201 response is lost, the client retries and the server creates ord_1002, so one click gives two orders. Right, PUT /orders/ord_42 stores version v1, the 201 response is lost, the client retries and the server keeps the same data with ETag v1, so there is one order.](../images/3691731e40-idempotent-retry-post-vs-put.png)

A retried POST request creates a second order, whereas a retried PUT request leaves the same single order.

RFC 9110 sets retry rules for clients and proxies, and every rule depends on idempotency.

- Clients [can repeat an idempotent request](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2) after a connection failure, even if the first request succeeded.

- A client SHOULD NOT retry a non-idempotent request on its own. The exception is a client that knows the request can be repeated for that resource, or knows that the first request was never applied.

- A proxy MUST NOT retry a non-idempotent request on its own.

Popular HTTP libraries and proxies follow the RFC 9110 retry rules. For example, the Python library [urllib3 2.x](https://urllib3.readthedocs.io/en/stable/reference/urllib3.util.html) retries after a read error only for DELETE, GET, HEAD, OPTIONS, PUT and TRACE by default. A read error is a failure after the request was sent, so the server may already have processed the request. The proxy server nginx [does not resend POST and PATCH requests](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_next_upstream) to a second backend server after the first backend got them, unless we turn on the *non_idempotent* option.

### 1.3. What Is the Difference Between Safe and Idempotent Methods?

A method is [safe when the client does not request any state change](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.1) on the server, so a safe method only reads. GET, HEAD, OPTIONS and TRACE are safe, and RFC 10008 adds the QUERY method. Every safe method is also idempotent, because a request that changes nothing has the same effect when we send it ten times. Not every idempotent method is safe. PUT and DELETE change data, so they are not safe, but repeating them does not change the data any further, so they are idempotent.

The difference between safe and idempotent matters for software that sends requests without asking a person. Search engine crawlers and link checkers follow every link with GET. If a web app deletes an order with *GET /orders/ord_42?action=delete*, a crawler deletes the order. RFC 9110 says the [resource owner MUST disable an unsafe action](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.1) when the action arrives with a safe method, so delete actions belong in DELETE or POST requests.

![Nested boxes. The safe box with GET, HEAD, OPTIONS, TRACE and QUERY sits inside the idempotent box, which also holds PUT and DELETE. POST and PATCH are outside both boxes, marked as neither safe nor idempotent, with the extra work a retry needs.](../images/435237ae10-safe-vs-idempotent-http-methods.png)

Safe methods only read, so they are idempotent too, while PUT and DELETE change data and stay idempotent.

Caching is a separate property from both, and idempotency does not make a response cacheable. A PUT request is idempotent, but [responses to PUT are not cacheable](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4), and [most caches store only GET and HEAD responses](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.3). The [caching guide](https://restfulapi.net/caching/) explains how *Cache-Control* decides what a cache stores.

## 2. Which HTTP Methods Are Idempotent?

Every HTTP method is defined as either idempotent or not, and [the IANA method registry](https://www.iana.org/assignments/http-methods/http-methods.xhtml) records the value for every registered method. A REST API is idempotent only when our server code also behaves the way the method definition says. The last column shows what happens on the server when a client repeats the same request.

| Method | Safe | Idempotent | Effect when the client repeats the same request |
| --- | --- | --- | --- |
| GET | Yes | Yes | Nothing changes, and every call reads the current data. |
| HEAD | Yes | Yes | Nothing changes, and the server returns only the headers. |
| OPTIONS | Yes | Yes | Nothing changes, and the server describes the allowed methods. |
| TRACE | Yes | Yes | Nothing changes, and the server echoes the request. |
| [QUERY](https://restfulapi.net/http-query-method/) | Yes | Yes | Nothing changes, and the server runs the query in the request body again. |
| PUT | No | Yes | The second call stores the same data again. |
| DELETE | No | Yes | The resource stays deleted, and later calls may get *HTTP 404*. |
| POST | No | No | Each call can create one more resource or run one more action. |
| PATCH | No | No | Some patch documents change the data again, for example a patch that appends an item. |

The safe and idempotent values for GET, HEAD, OPTIONS, TRACE, PUT, DELETE and POST come from [the method table in RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#section-18.2). The PATCH values come from [RFC 5789](https://www.rfc-editor.org/rfc/rfc5789.html#section-2), and the QUERY values come from [RFC 10008](https://www.rfc-editor.org/rfc/rfc10008.html), which the IETF published in June 2026.

### 2.1. Why Are GET, HEAD, OPTIONS and TRACE Idempotent?

GET, HEAD, OPTIONS and TRACE are idempotent because they are safe. A client sends GET, HEAD, OPTIONS and TRACE requests to read data, read headers, list the allowed methods or get the request echoed back, and none of the four asks the server to change anything.

Our server code still has to behave as a safe method. A GET handler that marks a notification as read, sends an email, reserves stock or adds loyalty points changes data that the client did not ask to change. Move data changes to a POST, PUT or PATCH request, and keep GET handlers free of writes except logs and metrics.

### 2.2. Why Is PUT Idempotent?

PUT [creates the target resource or replaces its state](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4) with the representation in the request body, which is the full data of the resource. The client names the resource in the URI and sends the complete new state. A second identical PUT request stores the same state again, so the result after two calls is the same as after one.

The following example is a PUT request that an orders API gets twice. The client sends the full order *ord_42* with one book. The first call creates the order, and the second call finds the same data already stored.

```textile
PUT /orders/ord_42 HTTP/1.1
Content-Type: application/json

{"items":["book"],"status":"new"}

HTTP/1.1 201 Created        # first call
ETag: "v1"

HTTP/1.1 200 OK             # second call
ETag: "v1"
```

We can see that the status code changes from *HTTP 201 Created* to *HTTP 200 OK*. The *ETag*, a version label that the server sends with the data, stays *“v1”*, because the stored order did not change. The [PUT vs POST](https://restfulapi.net/rest-put-vs-post/) guide compares the two methods.

An idempotent PUT does not protect against a second client. Suppose the support team changes the order status to *“cancelled”* between our first PUT request and its retry. The retry writes the old status back and overwrites the change. To stop lost updates, the client sends *If-Match* with the *ETag* it read, and the server rejects a stale request with [HTTP 412 Precondition Failed](https://restfulapi.net/http-status-412-precondition-failed/). The guide on [optimistic concurrency with ETag and If-Match](https://restfulapi.net/optimistic-concurrency-etag-if-match/) shows the whole flow.

### 2.3. Why Is DELETE Idempotent if the Second Call Returns 404?

DELETE asks the server to [remove the target resource](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.5), which in most REST APIs means deleting the stored data. The first DELETE request removes the order, and the server returns *HTTP 204 No Content*, *HTTP 200 OK* with a body, or *HTTP 202 Accepted* when the delete runs later. Any later DELETE request for the same URI finds nothing to remove. The resource is deleted after one call and after ten calls, which is why DELETE is idempotent.

What the server returns for the second DELETE request is a design choice. The server can return [HTTP 404 Not Found](https://restfulapi.net/http-status-404-not-found/), because the URI no longer points to a resource, or [HTTP 204 No Content](https://restfulapi.net/http-status-204-no-content/) again, so that a client that retries a DELETE request never sees an error. Both answers keep DELETE idempotent, and we pick one and write it in the API documentation.

A DELETE endpoint loses idempotency when its URI does not point to one fixed resource. With *DELETE /carts/7/items/last*, every call removes a different item, so we use *DELETE /carts/7/items/{itemId}* instead. A real “remove the newest item” action fits a POST request, because POST is not expected to be idempotent.

### 2.4. Why Is POST Not Idempotent?

POST asks the target resource to [process the request body according to its own rules](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3). In a REST API, the common rule is “create a new item in this collection”, and the server picks the ID of the new item. RFC 9110 [recommends POST over PUT](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4) whenever the server chooses the URI of the new resource.

The following example sends the same POST request twice to the orders collection. Each call creates one order with a new ID.

```textile
POST /orders HTTP/1.1
Content-Type: application/json

{"items":["pen"]}

HTTP/1.1 201 Created              # first call
Location: /orders/ord_1001

HTTP/1.1 201 Created              # second call
Location: /orders/ord_1002
```

Notice that two identical requests created two orders, *ord_1001* and *ord_1002*. POST is not idempotent, so a client cannot retry a POST request without risking a duplicate, unless the server offers one of the techniques in [section 3](#3-how-to-make-post-and-patch-requests-idempotent).

### 2.5. Is PATCH Idempotent?

PATCH applies a set of changes, called a patch document, to an existing resource. [RFC 5789](https://www.rfc-editor.org/rfc/rfc5789.html#section-2) does not define PATCH as safe or idempotent. A PATCH request can still be designed so that sending it twice gives the same result as sending it once. Whether a repeated PATCH request changes the data depends on the patch document.

In the next example, we send two [JSON Patch](https://www.rfc-editor.org/rfc/rfc6902.html) documents twice each to the order *ord_7*. The *replace* operation sets the status to a fixed value. The *add* operation with the path */items/-* appends a value to the end of the *items* array.

```textile
PATCH /orders/ord_7  [{"op":"replace","path":"/status","value":"paid"}]
200 OK  ETag: "v2"  {"items":["book"],"status":"paid"}
200 OK  ETag: "v2"  {"items":["book"],"status":"paid"}           # same result

PATCH /orders/ord_7  [{"op":"add","path":"/items/-","value":"pen"}]
200 OK  ETag: "v3"  {"items":["book","pen"],"status":"paid"}
200 OK  ETag: "v4"  {"items":["book","pen","pen"],"status":"paid"}   # a second pen
```

We can see that the *replace* patch is idempotent in practice, whereas the *add* patch puts a second pen into the order. A [JSON Merge Patch](https://restfulapi.net/patch-json-patch-vs-json-merge-patch/) that sets fields to fixed values behaves like the *replace* patch. The [PUT vs PATCH](https://restfulapi.net/put-vs-patch/) guide compares both methods.

RFC 5789 asks clients to send a conditional request, for example with *If-Match*, when a patch format needs a known starting version of the resource. For an append such as our *add* patch, RFC 5789 does not require *If-Match*, but we add it anyway, because *If-Match* turns a repeated append into an error instead of a second item. [Section 3.4](#3-4-send-conditional-requests-with-if-match) shows the result.

## 3. How to Make POST and PATCH Requests Idempotent

A retried POST or PATCH request does not have to create a duplicate. The server can recognize a repeated request and skip the second change, or the client can choose requests that give the same result twice.

### 3.1. Use an Idempotency-Key Header

An idempotency key is a unique value that the client sends in the *Idempotency-Key* request header to mark one operation. The client creates a new key, typically a random UUID, for each new operation and sends the same key with every retry of that operation.

Suppose a checkout page sends *POST /payments* and the customer’s connection drops before the response arrives. The page resends the payment with the same key, and the server charges the card once and returns the stored result of the first request.

![Flowchart for a POST request with an Idempotency-Key. The server inserts the key as processing with ON CONFLICT DO NOTHING. A new key creates the order and returns 201 Created. An existing key with a different method, path or body returns 422 Unprocessable Content. An existing key whose first request is still running returns 409 Conflict. An existing key whose request finished returns the stored 201 response without a new order.](../images/f4865e5750-idempotency-key-server-flow.png)

The server stores the first response under the key and replays it for every retry with the same key and body.

The server handles the following cases, and the status codes follow the IETF draft.

- The key is new, so the server saves the key as “processing”, runs the operation and stores the status code and body.

- The key is known and the first request has finished, so the server returns the stored response without new work.

- The key is known and the first request is still running, so the server returns [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/) and the client retries later.

- The key is known but the method, path or body is different, so the server returns [HTTP 422 Unprocessable Content](https://restfulapi.net/http-status-422-unprocessable-content/), because the client reused the key for another operation.

- The endpoint requires a key and the header is missing, so the server returns [HTTP 400 Bad Request](https://restfulapi.net/http-status-400-bad-request/).

The header is not an official standard yet. The IETF HTTPAPI working group wrote [draft-ietf-httpapi-idempotency-key-header](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/), and its latest version, draft 07 from October 2025, expired in April 2026 without becoming an RFC. Payment APIs use the header anyway. For example, [Stripe accepts an Idempotency-Key on all POST requests](https://docs.stripe.com/api/idempotent_requests) and may remove keys once they are at least 24 hours old, whereas [Adyen keeps keys for 7 to 14 days](https://docs.adyen.com/development-resources/api-idempotency/). A retry that arrives after the server deleted the key runs as a new request.

Two failure cases need a decision. If the operation throws an error, our example deletes the key so that the client can retry, whereas Stripe stores and replays even an *HTTP 500* response. If the server crashes while a key is “processing”, the key never reaches “done”, and without a time limit every retry would get *HTTP 409*. Our example therefore lets a retry take over a key that has been “processing” for more than 30 seconds.

The draft defines the header value as a quoted string, such as *“9b2f6a1e-4c1d-4f7a-9a51-2f3c8e0d7b11”*, while Stripe’s examples send the value without quotes. The guide on [idempotency keys in REST APIs](https://restfulapi.net/idempotency-keys-in-rest-apis/) covers key formats and retention.

### 3.2. Let the Client Choose the ID and Use PUT

When the client generates the ID of a new resource, the create request can use PUT instead of POST. The client creates a UUID, for example *9b2f6a1e-4c1d-4f7a-9a51-2f3c8e0d7b11*, and sends *PUT /orders/9b2f6a1e-4c1d-4f7a-9a51-2f3c8e0d7b11* with the full order. A retry sends the same PUT request to the same URI, and the server stores the same order again instead of creating a second one.

Client-chosen IDs cost the server some control, because the server has to check the ID format and the clients have to create IDs that never collide, such as random UUIDs. Client-chosen IDs fit well when clients create data offline and sync later, such as a field-service app that records jobs without a network connection.

### 3.3. Use a Unique Constraint in the Database

A unique constraint lets the database refuse a second row with the same value, which turns a duplicate request into a rejected insert. Good candidates are values that identify one business operation, such as the payment ID of a bank transfer, the event ID of a webhook, an order number that the client created, or the idempotency key itself. The database checks the constraint inside its own transaction, so two duplicate requests that arrive at the same moment cannot both succeed.

Our example stores idempotency keys in SQLite with the key as the primary key. Next to each key, the server stores a fingerprint, which is a SHA-256 hash of the method, path and body, to spot a key that a client reused for a different request. The *INSERT* statement uses *ON CONFLICT DO NOTHING*, so the database inserts the key only if no row with the same key exists. PostgreSQL supports the same *ON CONFLICT* clause.

```python
claimed = db.execute(
    "INSERT INTO idempotency_keys (idem_key, fingerprint, status, created_at) "
    "VALUES (?, ?, 'processing', ?) ON CONFLICT(idem_key) DO NOTHING",
    (idem_key, fingerprint, time.time()),
).rowcount
# claimed == 1: this request owns the key and runs the operation
# claimed == 0: another request already used the key
```

When *claimed* is 0, the code reads the stored row and either replays the stored response or returns an error, as we see in [section 7.1](#7-1-how-the-server-replays-a-repeated-post-request).

### 3.4. Send Conditional Requests With If-Match

A conditional request tells the server to apply a change only if the resource is still at the version that the client saw. The client reads the resource, keeps its *ETag*, and sends the *ETag* in the [If-Match](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1) header of the PATCH request. After the first PATCH request succeeds, the resource has a new *ETag*, so a retry of the same request no longer matches.

Let us retry the *add* patch from [section 2.5](#2-5-is-patch-idempotent) with *If-Match*. The order is at version *“v4”* when the client reads it.

```textile
PATCH /orders/ord_7   If-Match: "v4"   [{"op":"add","path":"/items/-","value":"lamp"}]
200 OK  ETag: "v5"  {"items":["book","pen","pen","lamp"],"status":"paid"}

PATCH /orders/ord_7   If-Match: "v4"   (same request, sent again)
412 Precondition Failed  {"detail":"The order changed. Current ETag is \"v5\"."}
```

We can see that the retry gets *HTTP 412 Precondition Failed* and the lamp is added only once. The client then reads the order again and decides whether its change is already in place. **A conditional request does not make PATCH idempotent, but it stops a retried PATCH from being applied twice.**

## 4. How Should Clients Retry Requests?

Idempotent APIs help only when clients retry with care. A client that retries every failure at once and without limits can turn a short outage into an overload, because thousands of clients send their requests again at the same moment. Our retry rules are recommendations built on the RFC 9110 rules from [section 1.2](#1-2-why-does-idempotency-matter-for-retries).

### 4.1. Which Requests and Errors Can a Client Retry?

A client can retry a request without asking the user when two conditions hold. First, the request is idempotent, or the request carries an *Idempotency-Key* header that the server supports. Second, the failure is temporary. Connection errors and a few status codes count as temporary failures.

| Failure | Retry? | Why |
| --- | --- | --- |
| Connection error or timeout before any response | Yes | The server may or may not have processed the request. |
| [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/) for a key that is still “processing” | Yes, after a short wait | The first request with the same key has not finished yet. |
| [HTTP 429 Too Many Requests](https://restfulapi.net/http-status-429-too-many-requests/) | Yes, after the wait time | The client sent too many requests, and the server may say how long to wait. |
| [HTTP 503 Service Unavailable](https://restfulapi.net/http-status-503-service-unavailable/) | Yes, after the wait time | The server is overloaded or down for maintenance. |
| [HTTP 502 Bad Gateway](https://restfulapi.net/http-status-502-bad-gateway/) and [HTTP 504 Gateway Timeout](https://restfulapi.net/http-status-504-gateway-timeout/) | Yes | A proxy or gateway could not get a good answer from the server behind it. |
| HTTP 400, 401, 403, 404, 422 and other HTTP 409 responses | No | The request itself is wrong, so the same request fails again. |

When a response contains the [Retry-After](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3) header, the client waits at least that long. Otherwise, the client waits with exponential backoff and jitter, which means the wait doubles after each attempt and a random part spreads clients out. The client also stops after a fixed number of attempts and reports the error.

The following example is the retry function from our Python client. The client sends the same *Idempotency-Key* with every attempt and retries after a timeout, a connection error or an *HTTP 409* response. The helper *post_order()* and the constants *MAX_ATTEMPTS* and *TIMEOUT_SECONDS* are in the same file, *retry_client.py*. Between attempts, the client waits a random time of up to 0.5, 1, 2 and 4 seconds, and the client gives up after five attempts.

```python
def create_with_retries(body, use_key):
    idem_key = str(uuid.uuid4()) if use_key else None  # one key for all attempts
    for attempt in range(1, MAX_ATTEMPTS + 1):
        try:
            status, order, replayed = post_order(body, idem_key)
            print(f"attempt {attempt}: HTTP {status} {order['id']} replayed={replayed}")
            return order
        except urllib.error.HTTPError as error:
            print(f"attempt {attempt}: HTTP {error.code} {json.loads(error.read())['title']}")
            if error.code != 409:
                raise
        except urllib.error.URLError as error:
            print(f"attempt {attempt}: connection error {error.reason}")
        except TimeoutError:
            print(f"attempt {attempt}: no response after {TIMEOUT_SECONDS} s")
        if attempt < MAX_ATTEMPTS:
            # Exponential backoff with full jitter: wait a random time up to 0.5, 1, 2, 4 seconds.
            delay = random.uniform(0, 0.5 * 2 ** (attempt - 1))
            time.sleep (delay)
    print(f"gave up after {MAX_ATTEMPTS} attempts")
    return None
```

Notice that the key is created once, before the loop. A client that creates a new key inside the loop sends a different key with every attempt, so the server treats each retry as a new order.

Our client retries every *HTTP 409*, because our API returns *HTTP 409* only for a key that is still “processing”. Our client is also kept small on purpose. A production client also retries *HTTP 429*, *HTTP 502*, *HTTP 503* and *HTTP 504*, and the client reads *Retry-After* when the server sends it.

### 4.2. Duplicate Messages From Webhooks and Queues

Webhook senders and many message queues use at-least-once delivery, so a receiver can get the same event two or more times, for example when our endpoint answers too slowly. A receiver that is not idempotent ships an order twice or sends two emails.

The fix is the idempotency key idea with the event ID as the key. The receiver stores the ID of every processed event under a unique constraint, skips an event whose ID is already stored, and still answers with a success status so that the sender stops retrying. The guide on [event-driven APIs](https://restfulapi.net/event-driven-apis/) covers webhook delivery.

## 5. How to Test That a REST API Is Idempotent

A test for idempotency compares the state of the server, not the responses, because the responses are allowed to differ. Each test reads the data with a GET request, sends the same request twice, and reads the data again. The test passes when the data changed as much as one request should change it, and no more.

Our script *test_idempotency.sh* checks the orders collection with curl on an empty database. The two POST requests use the same *Idempotency-Key*, so the count of orders must grow by one, not by two.

```bash
BASE=http://localhost:8000
KEY='"9b2f6a1e-4c1d-4f7a-9a51-2f3c8e0d7b11"'
before=$(curl -s "$BASE/orders"); echo "before: $before"     # before: {"count":0,"ids":[]}

curl -s -o /dev/null -X POST "$BASE/orders" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $KEY" -d '{"items":["lamp"]}'
curl -s -o /dev/null -X POST "$BASE/orders" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $KEY" -d '{"items":["lamp"]}'

after=$(curl -s "$BASE/orders"); echo "after:  $after"      # after:  {"count":1,"ids":["ord_1001"]}
```

The script then compares the two counts and prints *PASS: one new order*. A full test suite also covers the cases where idempotency breaks most often.

- Send two duplicate requests at the same time, and check that the database contains one change.

- Make the server slower than the client timeout, and check that the client retry does not create a second resource.

- Reuse a key with a different body, and check for the error response, such as *HTTP 422*.

- Repeat DELETE and PUT requests, and check the documented status code of the second call.

## 6. Idempotent vs Stateless, Atomic and Deterministic

Several words sound close to idempotent but describe different properties of a request. Mixing up idempotent and stateless, for example, makes developers think that a stateless POST endpoint can be retried without duplicates.

| Property | What it means | Example |
| --- | --- | --- |
| Idempotent | Many identical requests have the same effect on the server as one request. | DELETE */orders/ord_42* deletes the order once, however often we send it. |
| [Stateless](https://restfulapi.net/statelessness/) | Each request carries all the information the server needs, and the server keeps no client session between requests. | A stateless POST endpoint still creates a new order on every call, so POST stays non-idempotent. |
| Atomic | An operation either completes fully or changes nothing. | An atomic POST that creates an order and its payment still creates a second order on retry. |
| Deterministic | The same input always gives the same output. | GET */products/7* returns a new price after an update, so GET is idempotent but its output is not deterministic. |

The safe property from [section 1.3](#1-3-what-is-the-difference-between-safe-and-idempotent-methods) belongs to the same group of words. A safe request changes nothing, and an idempotent request may change something once.

## 7. Idempotent REST API Example in Python

The following example is a small orders API built with [FastAPI](https://fastapi.tiangolo.com/) and SQLite, where we can repeat each method and see which ones are idempotent. POST requests accept an optional *Idempotency-Key* header, and PATCH requests accept JSON Patch documents with an optional *If-Match* header. The full code is in the [idempotent-rest-apis-example folder on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/idempotent-rest-apis-example).

We used Python 3.13, FastAPI 0.143.0, uvicorn 0.54.0, pydantic 2.14.0 and jsonpatch 1.34. The client script uses only the Python standard library.

| File | What it does |
| --- | --- |
| *app.py* | The orders API, with the *orders* and *idempotency_keys* tables in SQLite. |
| *methods.sh* | Sends PUT, DELETE and POST requests twice each, and reuses an idempotency key with a different body. |
| *patch.sh* | Sends *replace* and *add* JSON Patch documents twice each, with and without *If-Match*. |
| *test_idempotency.sh* | Sends one POST request twice with the same key and compares the order count before and after. |
| *retry_client.py* | A client with a 1-second timeout that retries a POST request with or without an idempotency key. |
| *OUTPUTS.txt* | The output of all scripts from a real run. |
| *README.md* | Versions, run commands and the list of scripts. |

### 7.1. How the Server Replays a Repeated POST Request

The POST handler first tries to claim the key with the *INSERT … ON CONFLICT DO NOTHING* statement from [section 3.3](#3-3-use-a-unique-constraint-in-the-database). When the key already exists, the handler compares the fingerprint of the new request with the stored fingerprint. The handler then picks one of the cases from [section 3.1](#3-1-use-an-idempotency-key-header).

```python
if claimed == 0:
    row = db.execute("SELECT * FROM idempotency_keys WHERE idem_key = ?", (idem_key,)).fetchone()
    if row["fingerprint"] != fingerprint:
        return problem(422, "Unprocessable Content", "This Idempotency-Key was already used with a different request body.")
    if row["status"] == "done":
        stored = json.loads(row["response_body"])
        return JSONResponse(stored, status_code=row["response_status"],
                            headers={"ETag": '"v1"', "Location": f"/orders/{stored['id']}",
                                     "Idempotent-Replayed": "true"})
    # The first request is still "processing". Take the key over only if it is older than the timeout.
    taken_over = db.execute(
        "UPDATE idempotency_keys SET created_at = ? "
        "WHERE idem_key = ? AND status = 'processing' AND created_at < ?",
        (time.time(), idem_key, time.time() - PROCESSING_TIMEOUT_SECONDS),
    ).rowcount
    if not taken_over:
        return problem(409, "Conflict", "A request with this Idempotency-Key is still being processed. Retry later.")
```

The replayed response carries the extra header *Idempotent-Replayed: true*, which our API adds so that clients and logs can see a replay. The header is our own choice and is not part of the IETF draft. If a slow first request is still running when a retry takes over its key, both requests create an order, so *PROCESSING_TIMEOUT_SECONDS* must be well above the slowest normal request.

### 7.2. How to Run the Example

The scripts expect an empty database, so we delete the file *orders.db* and restart the server before each script. On Windows, the *.sh* scripts run in Git Bash or WSL.

```bash
git clone https://github.com/lokeshgupta1981/restfulapi-examples.git
cd restfulapi-examples/idempotent-rest-apis-example
python3 -m venv .venv
source .venv/bin/activate          # Windows: .venv\Scripts\activate
pip install -r requirements.txt
uvicorn app:app --port 8000        # terminal 1
./methods.sh                       # terminal 2
```

The script *methods.sh* prints the status line, the *ETag*, the *Location* and the body of every response. The PUT, DELETE and plain POST results match [section 2.2](#2-2-why-is-put-idempotent), [section 2.3](#2-3-why-is-delete-idempotent-if-the-second-call-returns-404) and [section 2.4](#2-4-why-is-post-not-idempotent). The end of the output shows the keyed POST requests and the final list of orders.

```textile
== POST twice with the same Idempotency-Key: one order ==
HTTP/1.1 201 Created
etag: "v1"
location: /orders/ord_1003
{"id":"ord_1003","items":["lamp"],"status":"new"}

HTTP/1.1 201 Created
etag: "v1"
location: /orders/ord_1003
idempotent-replayed: true
{"id":"ord_1003","items":["lamp"],"status":"new"}

== Same key, different body ==
HTTP/1.1 422 Unprocessable Content
{"type":"about:blank","title":"Unprocessable Content","status":422,"detail":"This Idempotency-Key was already used with a different request body."}

== All orders ==
{"count":3,"ids":["ord_1001","ord_1002","ord_1003"]}
```

We can see that the second POST request got the stored response with the same order ID, *ord_1003*, and that the server holds three orders after five POST requests. The script *patch.sh* gives the JSON Patch output shown in [section 2.5](#2-5-is-patch-idempotent) and [section 3.4](#3-4-send-conditional-requests-with-if-match).

### 7.3. How to Reproduce a Timeout and a Retry

To see the retry problem from [section 1.2](#1-2-why-does-idempotency-matter-for-retries), we start the server with *SLOW_CREATE_SECONDS=2*, so that creating an order takes 2 seconds. The client gives up waiting after 1 second and retries. Without a key, every attempt creates an order.

```bash
SLOW_CREATE_SECONDS=2 uvicorn app:app --port 8000     # terminal 1
python retry_client.py                                # terminal 2
attempt 1: no response after 1 s
attempt 2: no response after 1 s
attempt 3: no response after 1 s
attempt 4: no response after 1 s
attempt 5: no response after 1 s
gave up after 5 attempts

curl -s http://localhost:8000/orders                  # a few seconds later
{"count":5,"ids":["ord_1001","ord_1002","ord_1003","ord_1004","ord_1005"]}
```

We can see that one call to *create_with_retries()* produced five orders, and the client still reports a failure. With the *–key* option, the client sends one key with all attempts. After a restart with an empty database, the output is the following.

```bash
python retry_client.py --key
attempt 1: no response after 1 s
attempt 2: HTTP 409 Conflict
attempt 3: HTTP 409 Conflict
attempt 4: HTTP 201 ord_1001 replayed=true

curl -s http://localhost:8000/orders
{"count":1,"ids":["ord_1001"]}
```

The server answered *HTTP 409* while the first request was still running and replayed the stored response once the order existed, so the server has one order. The number of attempts can differ between runs because the waits are random.

The example keeps every key of a finished request in the local file *orders.db*. To move the example toward production, replace SQLite with PostgreSQL, which supports the same *ON CONFLICT* clause, and add a scheduled job that deletes keys older than the retention period in our API documentation, for example 24 hours.

## 8. Conclusion

An idempotent REST API keeps the server in the same state no matter how many times a client sends the same request, which lets clients retry after timeouts without creating duplicates. GET, HEAD, OPTIONS, TRACE, QUERY, PUT and DELETE are defined as idempotent, and our server code has to behave that way. For POST and PATCH, we add an *Idempotency-Key* header, client-chosen IDs, unique constraints or *If-Match* where clients need to retry, and we test idempotency by comparing the data on the server, never the responses. The [HTTP methods](https://restfulapi.net/http-methods/) guide covers every method that REST APIs use.

## 9. References

- [RFC 9110 section 9.2.1, Safe Methods](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.1)

- [RFC 9110 section 9.2.2, Idempotent Methods](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

- [RFC 9110 section 9.2.3, Methods and Caching](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.3)

- [RFC 9110 section 9.3, Method Definitions](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3)

- [RFC 9110 section 13.1.1, If-Match](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1)

- [RFC 5789, PATCH Method for HTTP](https://www.rfc-editor.org/rfc/rfc5789.html)

- [RFC 6902, JavaScript Object Notation (JSON) Patch](https://www.rfc-editor.org/rfc/rfc6902.html)

- [RFC 10008, The HTTP QUERY Method](https://www.rfc-editor.org/rfc/rfc10008.html)

- [IETF draft, The Idempotency-Key HTTP Header Field](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/)

- [IANA HTTP Method Registry](https://www.iana.org/assignments/http-methods/http-methods.xhtml)

- [MDN glossary, Idempotent](https://developer.mozilla.org/en-US/docs/Glossary/Idempotent)

- [Stripe API reference, Idempotent requests](https://docs.stripe.com/api/idempotent_requests)

- [Adyen API idempotency](https://docs.adyen.com/development-resources/api-idempotency/)

- [urllib3 Retry class](https://urllib3.readthedocs.io/en/stable/reference/urllib3.util.html)

- [nginx proxy_next_upstream directive](https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_next_upstream)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/idempotent-rest-apis-example)
