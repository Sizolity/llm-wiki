<!-- 来源: https://restfulapi.net/bulk-and-batch-operations-in-rest-apis/ | 分类: Tech – How To | 原站标题: Bulk and Batch Operations in REST APIs | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# Bulk and Batch Operations in REST APIs

Bulk and batch operations let a client send many operations to a REST API in one HTTP request instead of one request per item. They matter when a client must create or change hundreds of records. Hundreds of single calls mean hundreds of round trips and authentication checks, and many chances to fail halfway with no record of what happened. The usual answer is one of three shapes. A bulk endpoint takes an array of items for one action, a batch envelope wraps several different requests, and an asynchronous job handles work too large for one request. Whatever the shape, the API returns a result for every item, states whether one failure cancels the rest, and caps how much one request may carry.

This guide uses a product catalog as the example, with a client importing products into */products*. We compare the three shapes, design a bulk request and its response, and choose between all-or-nothing and partial success.

After that come status codes, size limits, safe retries, rate limits, ordering, long-running jobs, a Spring Boot sketch, a troubleshooting table and a few common questions. Related topics live in [handling large payloads](https://restfulapi.net/handling-large-payloads-in-rest-apis/) and [API throttling](https://restfulapi.net/rest-api-throttling/).

## 1. The Cost of Sending Items One by One

Take a store owner who uploads a spreadsheet of 500 products. A client that follows the plain REST rules sends one *POST /products* call per product, 500 in total. Each call pays for its own connection work, authentication, logging and rate limit check. If the network drops after call 312, the client has to work out which products exist before it can continue.

| Problem when sending 500 single calls | What one bulk request changes |
| --- | --- |
| 500 round trips, each adding network delay | One round trip carries every item |
| Each call is authenticated, logged and counted | One check and one log entry for the whole request |
| A failure midway leaves an unknown state | The response lists the outcome of every item |
| The client needs retry logic for every call | The client resends only the items that failed |

Bulk requests have their own costs. Each request does more server work, error reporting gets more detailed, and one call can hide a lot of expensive work. Limits and clear written rules keep those costs under control, and most of this guide is about them.

### 1.1. Bulk, Batch and Job: What the Words Mean Here

The industry does not use these words consistently. Some writers, such as [Tyk](https://tyk.io/blog/api-design-guidance-bulk-and-batch-import/), use “bulk” for independent items and “batch” for items that succeed or fail together. Microsoft and Google use “batch” for a wrapper of mixed requests. In this guide, the words describe the shape of the request, and the failure rule is a separate decision.

- A *bulk* request sends many items of one resource type for one action, such as creating 100 products.

- A *batch* request wraps several independent HTTP requests, each with its own method, URL and body.

- A *job* is a resource the server creates to do the work later, which the client then checks on.

## 2. Bulk Endpoint, Batch Envelope or Asynchronous Job

The three shapes solve different problems. The size of the work and whether the actions are all the same decide which one fits.

![Three patterns for many operations: a bulk endpoint, a batch envelope and an asynchronous job](../images/f88d00c9ca-bulk-batch-async-patterns.png)

One action on many items fits a bulk endpoint, mixed actions fit a batch envelope, and work too large for one request belongs in a job.

### 2.1. One Action on Many Items

The client posts an array of items to an endpoint such as */products/bulk*, and every item gets the same action. No standard defines this pattern, yet it is the most common one, because clients understand it quickly and servers can validate it with one schema.

### 2.2. A Wrapper Around Mixed Requests

The client sends a list of small requests, and the server runs each one and returns a list of responses. [Microsoft Graph JSON batching](https://learn.microsoft.com/en-us/graph/json-batching) works this way. The client posts to */$batch* with a *requests* array, where each entry has an *id*, a *method*, a *url* and an optional body and headers. The response holds a *responses* array matched to the requests by *id*.

Google’s [Cloud Storage](https://docs.cloud.google.com/storage/docs/batch) and [Gmail](https://developers.google.com/workspace/gmail/api/guides/batch) APIs also batch requests. Their format is a *multipart/mixed* message, where each part is a full HTTP request, so it is harder to build by hand than JSON. A batch envelope is flexible, but it is also the hardest shape to secure, because every inner request needs the same permission checks as a normal call.

### 2.3. A Job for Large or Slow Work

When the input holds thousands of items, the server should not do the work while the client waits. It accepts the work, answers HTTP 202 (Accepted), and gives the client a status resource to follow. Shopify’s [bulk operations](https://shopify.dev/docs/apps/build/apis/graphql-admin/bulk-operations/queries) work like this. The client starts an operation, then waits for a webhook or polls the operation until it finishes, and finally downloads a result file.

| Shape | Fits | Watch out for |
| --- | --- | --- |
| Bulk endpoint | Creating or updating many resources of one type | One action per call, and every API invents its own body |
| Batch envelope | Mixed actions, such as creating one record and deleting another | More code to build and secure, and open to abuse |
| Asynchronous job | Thousands of items, or slow work per item | Extra endpoints, and clients must poll or receive callbacks |

## 3. Request and Response of a Bulk Create

Let’s design *POST /products/bulk* for the catalog import. The request wraps the array in an object, so we can add options later, such as a flag for the failure rule, without changing the shape.

```text
POST /products/bulk HTTP/1.1
Content-Type: application/json
Idempotency-Key: 7c1f0e9a-4b7d-4d1e-9b0a-2f6e8a1c3d55

{
  "items": [
    { "sku": "A-100", "name": "Mug",   "price": 900 },
    { "sku": "B-200", "name": "Cup",   "price": -5 },
    { "sku": "C-300", "name": "Plate", "price": 1400 }
  ]
}
```

The response returns one result per item, in the same order as the request. Each result also carries its *index*, so the client never has to guess which input it belongs to. The *status* field holds the code the item would have received as a single request, and a summary saves clients from counting.

```text
HTTP/1.1 200 OK
Content-Type: application/json

{
  "results": [
    { "index": 0, "status": 201, "id": "p-901" },
    { "index": 1, "status": 422,
      "error": {
        "type": "https://api.example.com/problems/validation-error",
        "title": "Validation failed",
        "detail": "price must be zero or more",
        "pointer": "/items/1/price" } },
    { "index": 2, "status": 201, "id": "p-902" }
  ],
  "summary": { "succeeded": 2, "failed": 1 }
}
```

![One bulk request of three products with two created and one rejected](../images/f2f9d89f66-bulk-request-partial-results.png)

A result per item, matched by index, lets the client see that the cup failed while the mug and the plate were created.

Each item error can be a [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) object, the same format the API returns for single requests. Clients then reuse the error handling they already have. The *pointer* value is a JSON Pointer to the field that failed, here the price of the second item. Our guide to [REST API error handling](https://restfulapi.net/rest-api-error-handling/) covers the format in more depth.

## 4. When One Failure Should Cancel the Whole Request

The first decision clients care about is what happens when item 37 is invalid. In an all-or-nothing request, also called an atomic request, one failure rolls back every item. In a partial success request, the valid items are saved and the invalid ones are reported. Well-known APIs choose differently, as the table shows.

| API | Failure rule |
| --- | --- |
| [Microsoft Graph](https://learn.microsoft.com/en-us/graph/json-batching) | Not atomic. Each request succeeds or fails on its own. |
| [Google Cloud Storage batch](https://docs.cloud.google.com/storage/docs/batch) | Not atomic, and the server may run the calls in any order. |
| [Google AIP-233 (batch create)](https://google.aip.dev/233) | Synchronous batch create must be atomic. Asynchronous batch create may allow partial success. |
| [JSON:API Atomic Operations](https://jsonapi.org/ext/atomic/) | All operations run atomically, so one failure undoes the earlier ones. |
| [OData batch](https://docs.oasis-open.org/odata/odata/v4.01/odata-v4.01-part1-protocol.html) | Atomic only inside a change set, which is a group of modifying requests. |

![Four questions that decide between all or nothing and partial success for bulk operations](../images/801c6fbf6a-all-or-nothing-vs-partial-success.png)

When items depend on each other, one failure should cancel the request; independent records can succeed one by one.

Choose all-or-nothing when items depend on each other, such as an order and its order lines. A half-created order is worse than no order. Choose partial success when items are independent records, such as products in an import, because one typo should not block 499 good rows. Some APIs let the client pick per request, for example with an *atomic* flag in the body, but that doubles the behavior to test. Whichever rule applies, the API reference must state it in plain words.

## 5. Status Codes for Mixed Results

A request where some items succeed and others fail has no perfect status code. Three answers are in common use, and each has a weakness.

| Choice | How it works | Advantage | Drawback |
| --- | --- | --- | --- |
| HTTP 200 with per-item results | The request worked as a whole, and each item carries its own status in the body | Simple, and Microsoft Graph does the same even when items fail | Clients that read only the outer status miss the failures |
| HTTP 207 (Multi-Status) | Signals that the body holds several statuses | Says “mixed results” at the HTTP level | Defined for WebDAV in [RFC 4918](https://www.rfc-editor.org/rfc/rfc4918.html) with an XML body, and many tools treat it as a plain success |
| HTTP 202 and a job | The work happens later, and results come from a status resource | No long-running request, works for any size | More endpoints and more states to document |

Errors for the whole request are for problems with the request itself, not with single items. These four cover most cases.

- HTTP 400 (Bad Request) fits a body that is not valid JSON or does not match the envelope.

- HTTP 413 (Content Too Large) fits a payload above the byte limit.

- HTTP 422 (Unprocessable Content) fits a well-formed request that breaks a rule, such as more items than allowed.

- HTTP 429 (Too Many Requests) fits a client that used up its budget, together with a *Retry-After* header.

For an atomic request that fails because of one item, the whole request fails, typically with HTTP 422. The body should still name every invalid item, so the client can fix them all at once instead of one per attempt.

## 6. How Many Items One Request May Carry

Every bulk endpoint needs a maximum. Without one, a single client can send more work than a server can finish before its timeout, and one slow request can tie up a worker for everyone. The limits published by large providers differ widely.

| API | Published limit |
| --- | --- |
| Microsoft Graph JSON batching | 20 requests per batch |
| Google Cloud Storage | No more than 100 calls per batch, and a payload under 10 MB |
| Gmail | 100 calls per batch, with 50 or fewer recommended to avoid rate limiting |
| Google AIP-233 example | At most 1,000 resources in one batch create |

Pick a limit from the cost of the slowest item and the request timeout, then publish it in the API description and repeat it in the error. An error body that says “at most 100 items per request, you sent 250” answers the question before a support ticket is opened. For very large uploads, a stream of records such as [JSON Lines](https://jsonlines.org/) or *application/json-seq* from [RFC 7464](https://www.rfc-editor.org/rfc/rfc7464.html) lets the server read one record at a time instead of loading one huge array into memory.

## 7. Retrying a Bulk Request Without Duplicates

A bulk request is a likely candidate for a retry, because one timeout leaves many items in doubt. If the server saved them and the response got lost, a blind retry creates every product twice.

The first protection is an *Idempotency-Key* header on the whole request. The server stores the outcome under that key and replays it when the same key arrives again. [Idempotency keys in REST APIs](https://restfulapi.net/idempotency-keys-in-rest-apis/) explains how to store and expire them, and [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) covers which methods are safe to repeat.

The second protection works per item. Each item carries a stable identifier from the client, such as the product *sku*, and the server treats it as an upsert. An upsert creates the record if it is new and updates it otherwise. When the response shows that only some items failed, the client sends those items again in a new request with a new key. Items rejected with HTTP 422 need a fix from a person, so retrying them unchanged only fails again.

```text
// Client: resend only the items that failed for temporary reasons
const body = await response.json();
const retryable = body.results
  .filter(r => r.status === 429 || r.status >= 500)
  .map(r => items[r.index]);
const needsFix = body.results.filter(r => r.status === 422);
// send retryable in a new request with a new Idempotency-Key;
// show needsFix to the user
```

## 8. Counting Batched Items Against Rate Limits

Batching must not become a way around rate limits. Google’s Gmail and Cloud Storage guides say that each call inside a batch counts separately toward quota. Microsoft Graph [evaluates each request in a batch](https://learn.microsoft.com/en-us/graph/throttling) against its throttling limits, so one item can come back as HTTP 429 inside a batch that returns HTTP 200, with its own *Retry-After* value.

Decide whether the API counts requests or items, and write it down. Counting items is fairer, because a request with 100 items costs about as much as 100 single calls. Report throttled items one by one, so the client can retry exactly those. The [rate limit guidelines](https://restfulapi.net/rest-api-rate-limit-guidelines/) describe how to publish such rules.

## 9. Ordering and Dependencies Between Items

Clients often assume the items run in the order they were sent. Many servers run them in parallel for speed, and Google’s Cloud Storage guide warns that batched calls may run in any order. A client that needs a sequence must then send separate requests and wait for each answer.

Microsoft Graph offers a middle ground with a *dependsOn* property, which makes one request wait for another. If the earlier request fails, the waiting one gets HTTP 424 (Failed Dependency) and does not run. If your envelope supports dependencies, document how a failure spreads to later items. If it does not, state that items run in no promised order.

## 10. Running a Bulk Import as a Job

Once the input reaches thousands of items or each item takes real work, holding the connection open becomes fragile. Proxies time out, and a client cannot tell a slow server from a dead one. A job turns the work into a resource with a URL.

![Four steps of the asynchronous job pattern: submit, accepted with a status URL, poll and read results](../images/9aab65f530-async-job-pattern.png)

The client submits the work, gets HTTP 202 with a status URL, polls it and reads the results file once the job completes.

The client creates the job, and the server answers HTTP 202 with a *Location* header that points to the status resource.

```text
POST /products/import-jobs HTTP/1.1
Content-Type: application/json

{ "source": "https://files.example.com/catalog.jsonl" }

HTTP/1.1 202 Accepted
Location: /import-jobs/42
```

The client then reads the status resource until the job ends. A progress count helps user interfaces show a progress bar.

```text
GET /import-jobs/42 HTTP/1.1

HTTP/1.1 200 OK
Content-Type: application/json

{
  "status": "running",
  "processed": 120,
  "total": 500
}
```

When the job ends, the status changes to *completed* and links to the results, often a file with one line per item. This is a design pattern, not a standard, so the API reference should list every job state and say how long results stay available. Shopify, for example, returns results as JSON Lines behind a signed URL that expires after one week. From API version 2026-01, it lets an app run up to five bulk query operations per shop at the same time. The page on [HTTP 202 (Accepted)](https://restfulapi.net/http-status-202-accepted/) covers this flow in more detail.

If your API follows JSON:API, the [Atomic Operations extension](https://jsonapi.org/ext/atomic/) offers a formal all-or-nothing envelope instead. It defines an *atomic:operations* array and local ids, called *lid*, so a later operation can refer to a resource created earlier in the same request. It has no partial success mode.

## 11. A Bulk Endpoint in Spring Boot

The partial success version of *POST /products/bulk* can look like the following in Spring Boot. The helper classes are placeholders for your own code. None of these snippets has been compiled or executed, so treat them as a starting point to test in your own project.

```text
@PostMapping("/products/bulk")
public ResponseEntity<BulkResponse> bulkCreate(
        @RequestHeader("Idempotency-Key") String key,
        @RequestBody BulkRequest request) {
    if (request.items().size() > MAX_ITEMS) {
        // mapped to HTTP 422 with a Problem Details body
        throw new TooManyItemsException(MAX_ITEMS, request.items().size());
    }
    return idempotencyStore.replayOrRun(key, request, () -> {
        List<ItemResult> results = new ArrayList<>();
        for (int i = 0; i < request.items().size(); i++) {
            ProductInput item = request.items().get(i);
            List<String> errors = validator.check(item);
            if (!errors.isEmpty()) {
                results.add(ItemResult.failed(i, 422, errors));
                continue;
            }
            try {
                Product saved = productService.upsertBySku(item); // own transaction per item
                results.add(ItemResult.created(i, saved.id()));
            } catch (DataAccessException ex) {
                results.add(ItemResult.failed(i, 500, List.of("could not save item")));
            }
        }
        return ResponseEntity.ok(BulkResponse.of(results));
    });
}
```

The all-or-nothing version validates every item before writing anything, then saves them all in one database transaction. If any item is invalid, nothing is written and the error lists every problem.

```text
@Transactional
public BulkResponse importAll(List<ProductInput> items) {
    List<ItemResult> problems = validateAll(items);   // no writes yet
    if (!problems.isEmpty()) {
        throw new BulkValidationException(problems);   // HTTP 422, nothing saved
    }
    List<Product> saved = productRepository.saveAll(
            items.stream().map(Product::from).toList());
    return BulkResponse.allCreated(saved);
}
```

One long transaction holds database locks until it ends. Keep the item limit for atomic requests lower than for partial ones, or move large atomic imports into a job.

## 12. Diagnosing a Misbehaving Bulk Endpoint

Reports about broken bulk endpoints tend to repeat. Each row below starts from what a client or operator notices and works back to the design choice behind it.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Clients report success, but items are missing | The client reads only the outer HTTP 200 | Document per-item statuses, return a summary, and show failures in client libraries |
| Clients cannot tell which item failed | Results come back in a different order with no index | Return results in request order with an *index* or client id on each |
| A retry created duplicate products | No idempotency key and no stable item id | Accept *Idempotency-Key* and upsert by a client identifier such as the sku |
| One typo blocked a whole import | Atomic rule applied to independent records | Use partial success for independent items |
| Half an order was saved | Partial success applied to dependent items | Make dependent items atomic, in one transaction |
| One client slows the API for everyone | No item limit, or the batch counts as one request | Publish a maximum and count each item toward rate limits |
| Requests time out behind the load balancer | Large imports run while the client waits | Return HTTP 202 and run the import as a job |

## 13. Questions Teams Ask Before Shipping a Bulk Endpoint

These questions come up in most API reviews of bulk features.

### 13.1. Should a bulk endpoint return HTTP 207?

It can, but HTTP 207 comes from WebDAV, and many client libraries treat it like any other success. HTTP 200 with a clear per-item *status* field works with every tool. Whichever you pick, clients still have to read the body.

### 13.2. Should I use PATCH or POST for bulk updates?

POST to a dedicated endpoint such as */products/bulk* is the most common choice, because the body is a list of operations rather than a change to one resource. PATCH on the collection works when the body is a patch document that describes changes to the collection as a whole.

### 13.3. How large should a batch be?

No number fits every API. Published limits run from 20 requests at Microsoft Graph to 1,000 items in Google’s batch create example. Measure how long your slowest item takes, keep a full request well inside your timeout, and move anything bigger into a job.

## 14. Conclusion

Bulk and batch endpoints save round trips, but only if every item gets its own result. Decide early whether one failure cancels the whole request, cap the size of each request, and make retries safe with idempotency keys. Move very large imports into an asynchronous job instead of one long request.

## 15. References

The provider guides and standards below support the limits and behaviors quoted in this article.

- [Microsoft Graph: JSON batching](https://learn.microsoft.com/en-us/graph/json-batching)

- [Microsoft Graph: Throttling guidance](https://learn.microsoft.com/en-us/graph/throttling)

- [Google Cloud Storage: Sending batch requests](https://docs.cloud.google.com/storage/docs/batch)

- [Gmail API: Batching requests](https://developers.google.com/workspace/gmail/api/guides/batch)

- [Google AIP-231: Batch methods, Get](https://google.aip.dev/231)

- [Google AIP-233: Batch methods, Create](https://google.aip.dev/233)

- [JSON:API: Atomic Operations extension](https://jsonapi.org/ext/atomic/)

- [OData Version 4.01 Protocol](https://docs.oasis-open.org/odata/odata/v4.01/odata-v4.01-part1-protocol.html)

- [Shopify: Bulk operations](https://shopify.dev/docs/apps/build/apis/graphql-admin/bulk-operations/queries)

- [RFC 4918: HTTP Extensions for WebDAV (Multi-Status)](https://www.rfc-editor.org/rfc/rfc4918.html)

- [RFC 7464: JavaScript Object Notation (JSON) Text Sequences](https://www.rfc-editor.org/rfc/rfc7464.html)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN: the Content Too Large status](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/413)

Happy Learning !!
