<!-- 来源: https://restfulapi.net/http-status-207-multi-status/ | 分类: Resources | 原站标题: HTTP 207 Multi-Status | 发布: 2026-10-07 | 更新: 2026-10-07 -->

# HTTP 207 Multi-Status

*HTTP 207 Multi-Status* means the response body holds a separate status for each of several operations that one request started. The code comes from WebDAV, an HTTP extension for editing files on a server, and is defined in [RFC 4918 section 11.1](https://www.rfc-editor.org/rfc/rfc4918.html#section-11.1). Because one item can succeed while the next one fails, the client must read the body.

In a REST API, HTTP 207 fits a bulk endpoint that processes each item on its own. For example, a client cancels 20 orders, and 2 of them have already shipped. When all items must succeed or fail together, we send one normal code such as *HTTP 200 OK* or *HTTP 409 Conflict*. For the client, HTTP 207 is not a full success, because some items in the body can be failures.

## 1. When to Send HTTP 207 in Response

We send HTTP 207 when one request runs several operations that can end differently, and all of them finished before the response:

- A bulk endpoint changes many resources of one type, and each item can fail for its own reason.

- A WebDAV server deletes, copies or moves a folder, and some files inside it could not be changed.

Our recommendation is to send HTTP 207 every time a bulk request ran item by item, even when all items succeeded or all failed. The client then needs only one code path. The [Zalando RESTful API Guidelines](https://opensource.zalando.com/restful-api-guidelines/#152) make the same rule.

## 2. When Not to Send HTTP 207

When a problem stops the whole request before any item runs, we send one normal status code. The client then sees the failure in the status line.

| Situation | Send instead | Reason |
| --- | --- | --- |
| The body is not valid JSON | [*HTTP 400 Bad Request*](https://restfulapi.net/http-status-400-bad-request/) | The server cannot find any items to process. |
| The *items* array is missing, empty or above the size limit | [*HTTP 422 Unprocessable Content*](https://restfulapi.net/http-status-422-unprocessable-content/) | The request breaks a rule before any item runs. |
| The client is not signed in, may not call the endpoint or used up its rate limit | [*HTTP 401*](https://restfulapi.net/http-status-401-unauthorized/), [*HTTP 403*](https://restfulapi.net/http-status-403-forbidden/) or [*HTTP 429*](https://restfulapi.net/http-status-429-too-many-requests/) | The check fails for every item in the same way. |
| All items must succeed or fail together (an atomic request) | *HTTP 200* or *HTTP 201* on success, [*HTTP 409*](https://restfulapi.net/http-status-409-conflict/) or *HTTP 422* on failure | An atomic request has one outcome. |
| The work runs after the response | [*HTTP 202 Accepted*](https://restfulapi.net/http-status-202-accepted/) | The per-item results do not exist yet. |

![Decision tree for a bulk request: if the whole request cannot run (invalid JSON, bad items array, not signed in, not allowed or over the rate limit) send HTTP 400, 401, 403, 422 or 429; if the work does not finish in the request send HTTP 202 with a job status URL; if all items must succeed or fail together send HTTP 200 or 201, or HTTP 409 or 422; otherwise send HTTP 207 Multi-Status with one status per item](../images/c65c06a9cd-http-207-or-other-status-bulk-decision.png)

HTTP 207 is the answer only when the items are independent and all of them ran in this request.

Some large APIs never send HTTP 207. [Microsoft Graph JSON batching](https://learn.microsoft.com/en-us/graph/json-batching) returns HTTP 200 for any batch it can parse and puts a status on each inner response. Our guide to [bulk and batch operations](https://restfulapi.net/bulk-and-batch-operations-in-rest-apis/) compares both choices.

## 3. The WebDAV Multi-Status XML Body

In WebDAV, the body of HTTP 207 is [an XML document with a *multistatus* root element](https://www.rfc-editor.org/rfc/rfc4918.html#section-13). Inside it, every *response* element names one resource in an *href* element and gives its result in a *status* element.

For example, a folder */reports/* on a WsgiDAV 4.3.5 server (a Python WebDAV server) holds two files, *q3.txt* and *q4.txt*. We lock *q3.txt* and send a *DELETE* for the folder without the lock token:

```text
$ curl -si -X DELETE http://127.0.0.1:9208/reports/
HTTP/1.1 207 Multi-Status
Content-Type: application/xml; charset=utf-8

<?xml version="1.0" encoding="utf-8" ?>
<ns0:multistatus xmlns:ns0="DAV:">
  <ns0:response>
    <ns0:href>/reports/q3.txt</ns0:href>
    <ns0:status>HTTP/1.1 423 Locked</ns0:status>
  </ns0:response>
</ns0:multistatus>
```

The server deleted *q4.txt* and kept the locked *q3.txt*, so the folder stays too. Notice that the body lists only the failure. For a *DELETE*, WebDAV servers [leave successful items out of the body](https://www.rfc-editor.org/rfc/rfc4918.html#section-9.6.1), so a file that is not listed was deleted. The prefix *ns0:* is only a name for the namespace *DAV:*, and other servers write *d:* for the same elements.

## 4. A JSON Body for HTTP 207 in a REST API

No standard defines a JSON format for HTTP 207, so each API documents its own. Our design copies the WebDAV structure: a *results* array with one object per request item, in request order. Each object holds the item’s *index* and the *status* the item would get if the client had sent it alone.

A failed item also carries an *error* object in the [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) format, with *type*, *title*, *status* and *detail* fields. When an item creates a resource, its URL goes in the item result, because HTTP 207 has [no defined *Location* header](https://www.rfc-editor.org/rfc/rfc4918.html#section-13.1).

![Table comparing the WebDAV XML multistatus body with a JSON bulk response: multistatus vs results array, response element vs one object per item, href vs index and orderId, status element with HTTP/1.1 423 Locked vs status 409, error element vs a Problem Details object, defined by RFC 4918 vs the API documentation](../images/2e54dfa03a-http-207-webdav-xml-vs-json-body.png)

A JSON bulk response keeps the WebDAV structure, one entry with its own status per item, but only the API documentation defines its format.

### 4.1. A Bulk Cancel Endpoint in Express

The following example is an Express 5.2.1 orders API on Node.js 22, with the endpoint *POST /orders/bulk-cancel*. The server, both clients, the test, a Spring Boot version and the WebDAV script are in the GitHub folder [http-status-207-multi-status-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-207-multi-status-example).

The route sends HTTP 422 and cancels nothing when the *items* array is missing, empty or longer than 50 entries. Otherwise it cancels each order on its own:

```text
app.post("/orders/bulk-cancel", (req, res) => {
  const items = req.body?.items;
  if (!Array.isArray(items) || items.length === 0 || items.length > MAX_ITEMS) {
    return res
      .status(422)
      .type("application/problem+json")
      .json(problem(422, "Unprocessable Content", "Send \"items\" as an array of 1 to " + MAX_ITEMS + " orders."));
  }

  const results = items.map((item, index) => ({
    index,
    orderId: item.orderId,
    ...cancelOne(orders, item.orderId),
  }));
  const succeeded = results.filter((result) => result.status < 300).length;

  res.status(207).json({
    results,
    summary: { succeeded, failed: results.length - succeeded },
  });
});
```

The helper *cancelOne()* in *server.js* returns status 200 for a pending order, 409 for a shipped one and 404 for an unknown ID. Let us cancel one order of each kind:

```text
$ curl -si -H 'Content-Type: application/json' -d '{"items":[{"orderId":"ord-1001"},{"orderId":"ord-1002"},{"orderId":"ord-9999"}]}' http://127.0.0.1:9207/orders/bulk-cancel
HTTP/1.1 207 Multi-Status
Content-Type: application/json; charset=utf-8

{
  "results": [
    { "index": 0, "orderId": "ord-1001", "status": 200,
      "order": { "id": "ord-1001", "state": "cancelled" } },
    { "index": 1, "orderId": "ord-1002", "status": 409,
      "error": { "type": "about:blank", "title": "Conflict", "status": 409,
                 "detail": "Order ord-1002 has already shipped." } },
    { "index": 2, "orderId": "ord-9999", "status": 404,
      "error": { "type": "about:blank", "title": "Not Found", "status": 404,
                 "detail": "Order ord-9999 does not exist." } }
  ],
  "summary": { "succeeded": 1, "failed": 2 }
}
```

A body that is not valid JSON never reaches the route, and the error handler of the app answers HTTP 400.

### 4.2. The Same Endpoint in Spring Boot

In Spring, the constant for the code is *HttpStatus.MULTI_STATUS*, which we pass to *ResponseEntity.status()*. The Spring Boot 4.1.1 controller keeps each result shorter, with a *detail* text instead of the order and the Problem Details object:

```text
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class BulkCancelController {

  record Item(String orderId) {}
  record BulkCancelRequest(List<Item> items) {}
  record Result(int index, String orderId, int status, String detail) {}
  record Summary(int succeeded, int failed) {}
  record BulkCancelResponse(List<Result> results, Summary summary) {}

  private final Map<String, String> orderStates = new ConcurrentHashMap<>(
      Map.of("ord-1001", "pending", "ord-1002", "shipped", "ord-1003", "pending"));

  @PostMapping("/orders/bulk-cancel")
  public ResponseEntity<BulkCancelResponse> bulkCancel(@RequestBody BulkCancelRequest request) {
    List<Result> results = new ArrayList<>();
    for (int index = 0; index < request.items().size(); index++) {
      String orderId = request.items().get(index).orderId();
      String state = orderStates.get(orderId);
      if (state == null) {
        results.add(new Result(index, orderId, 404, "Order " + orderId + " does not exist."));
      } else if (state.equals("shipped")) {
        results.add(new Result(index, orderId, 409, "Order " + orderId + " has already shipped."));
      } else {
        orderStates.put(orderId, "cancelled");
        results.add(new Result(index, orderId, 200, "Order " + orderId + " is cancelled."));
      }
    }
    int succeeded = (int) results.stream().filter(result -> result.status() < 300).count();
    BulkCancelResponse body = new BulkCancelResponse(results, new Summary(succeeded, results.size() - succeeded));
    return ResponseEntity.status(HttpStatus.MULTI_STATUS).body(body);
  }
}
```

The same curl call gets the three results with the status line *HTTP/1.1 207* and no reason text, which Tomcat leaves out. In FastAPI, the constant is *status.HTTP_207_MULTI_STATUS*.

## 5. Handling HTTP 207 on the Client

[A client that does not know a status code](https://www.rfc-editor.org/rfc/rfc9110.html#section-15) treats it like the first code of its range. An unknown 2xx code therefore counts as HTTP 200. HTTP libraries do the same: *response.ok* from *fetch()* is *true*, and *raise_for_status()* in the Python requests library does not raise.

The client therefore checks for status 207 before it trusts *response.ok*. The file *client.mjs* is an ES module, which allows *await* at the top level:

```text
const response = await fetch("http://127.0.0.1:9207/orders/bulk-cancel", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    items: [{ orderId: "ord-1003" }, { orderId: "ord-1002" }, { orderId: "ord-9999" }],
  }),
});
console.log("status:", response.status, "ok:", response.ok);

if (response.status === 207) {
  const body = await response.json();
  const failedItems = body.results.filter((result) => result.status >= 300);
  for (const result of failedItems) {
    console.log("failed: " + result.orderId + " -> " + result.status + " " + result.error?.detail);
  }
  console.log("cancelled " + body.summary.succeeded + " of " + body.results.length + " orders");
} else if (!response.ok) {
  const problem = await response.json();
  console.log("whole request failed:", problem.detail);
}
```

The *?.* operator stops the loop from throwing a *TypeError* when a failed item has no *error* object. The command *node client.mjs* prints *ok: true* although two of the three orders were not cancelled:

```text
status: 207 ok: true
failed: ord-1002 -> 409 Order ord-1002 has already shipped.
failed: ord-9999 -> 404 Order ord-9999 does not exist.
cancelled 1 of 3 orders
```

An item with HTTP 404 or HTTP 409 fails again if we resend it unchanged, so someone has to fix it first. Items with HTTP 429 or a 5xx code go into a new request with only those items. That request needs a new [*Idempotency-Key*](https://restfulapi.net/idempotency-keys-in-rest-apis/) value, because its body differs from the first request. A server that stores keys either rejects a reused key with a new body or replays the old response.

## 6. Testing a Multi-Status Endpoint

A test checks the status of each item as well as the outer code, because a bug that fails every item still returns HTTP 207. The command *node –test* runs it with the test runner built into Node.js:

```text
import { test } from "node:test";
import assert from "node:assert/strict";
import { createApp } from "./server.js";

test("bulk cancel returns HTTP 207 with one result per item", async () => {
  const server = createApp().listen(0);
  const { port } = server.address();
  const response = await fetch("http://127.0.0.1:" + port + "/orders/bulk-cancel", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ items: [{ orderId: "ord-1001" }, { orderId: "ord-1002" }] }),
  });
  const body = await response.json();
  server.close();

  assert.equal(response.status, 207);
  assert.deepEqual(body.results.map((result) => result.status), [200, 409]);
  assert.deepEqual(body.summary, { succeeded: 1, failed: 1 });
});
```

## 7. HTTP 207 vs HTTP 206 and HTTP 424

HTTP 207 is not an error code, even though its body can contain errors. Two codes with similar numbers mean something else:

- [*HTTP 206 Partial Content*](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.7) answers a *Range* request with part of one file, for example bytes 0-1023.

- [*HTTP 424 Failed Dependency*](https://www.rfc-editor.org/rfc/rfc4918.html#section-11.4) marks an item that did not run because an earlier item it needed had failed. It appears inside a Multi-Status body.

## 8. Conclusion

HTTP 207 tells the client that the result is in the body, item by item. We send it for bulk requests whose items succeed or fail independently, and the client checks every item, because *response.ok* is *true* for HTTP 207. The [HTTP status codes](https://restfulapi.net/http-status-codes/) page lists HTTP 207 next to the other 2xx codes.

## 9. References

The specifications and API guidelines behind the rules in this article:

- [RFC 4918: WebDAV, section 11.1 (207 Multi-Status)](https://www.rfc-editor.org/rfc/rfc4918.html#section-11.1)

- [RFC 4918, section 13 (Multi-Status Response)](https://www.rfc-editor.org/rfc/rfc4918.html#section-13)

- [RFC 4918, section 9.6.1 (DELETE for Collections)](https://www.rfc-editor.org/rfc/rfc4918.html#section-9.6.1)

- [RFC 9110: HTTP Semantics, section 15 (Status Codes)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [Zalando RESTful API Guidelines: rule 152, use code 207 for batch or bulk requests](https://opensource.zalando.com/restful-api-guidelines/#152)

- [Microsoft Graph: Combine multiple requests in one HTTP call using JSON batching](https://learn.microsoft.com/en-us/graph/json-batching)

- [MDN: 207 Multi-Status](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/207)

- [Example project: http-status-207-multi-status-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-207-multi-status-example)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-207-multi-status-example)
