<!-- 来源: https://restfulapi.net/optimistic-concurrency-etag-if-match/ | 分类: Tech – How To | 原站标题: Optimistic Concurrency with ETag and If-Match | 发布: 2026-09-30 | 更新: 2026-10-03 -->

# Optimistic Concurrency with ETag and If-Match

Optimistic concurrency is a way to stop two clients from overwriting each other’s changes without locking the resource. In HTTP, the server labels each version of a resource with an *ETag* response header, and the client returns it in an *If-Match* header when it writes. If another client has saved a change since then, the labels differ, the server refuses the write with HTTP 412 Precondition Failed, and the client reloads the data before it tries again.

This guide explains the lost update problem that the pattern prevents and compares it with locking. We then follow the headers through a read, a successful write and a rejected write, look at ways to build a good tag, and implement the pattern in Spring Boot so that the database repeats the check.

Later sections cover which methods should carry *If-Match*, how a client recovers from a rejection, what the pattern costs, and the problems teams meet in production, from proxies to CORS. The status code itself has its own page, [HTTP 412 Precondition Failed](https://restfulapi.net/http-status-412-precondition-failed/), and conflicts that the server finds in the request body are covered under [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/).

## 1. The Lost Update Problem

A lost update happens when two clients start from the same version of a resource and the later write wipes out the earlier one. Let’s make it concrete with an admin tool for a shop. Two staff members open product 42 at the same time. One raises the price and saves. The other fixes a typo in the name, but the form still holds the old price, and the save sends that old price back.

![Four steps in which two users overwrite each other because the server has no version check](../images/87ba0adac0-lost-update-without-protection.png)

Both saves succeed, so the price change that was saved first disappears without any error.

The server is not at fault in the usual sense. Each *PUT* request is valid on its own. What the server lacks is one piece of information: which version the client looked at before it made its change. Optimistic concurrency gives the server exactly that piece.

## 2. Locking Versus Checking at Write Time

There are two families of solutions. Pessimistic locking means a client takes a lock before editing, and nobody else may write until the lock is released. Optimistic concurrency lets everyone edit and checks at save time whether the resource changed. The name comes from the hope that conflicts are rare, so checking at the end is cheaper than blocking at the start.

| Approach | How it works | Fit for HTTP APIs |
| --- | --- | --- |
| Pessimistic locking | A client takes a lock before editing and releases it after saving. | Poor. HTTP requests are stateless, users close tabs, and an abandoned lock blocks everyone. |
| Optimistic concurrency | Anyone can edit, and a save succeeds only if the resource is unchanged. | Good. The server keeps no state between requests. |
| Last write wins | The server accepts every save in arrival order. | Acceptable only when losing an edit does no harm. |

Optimistic concurrency has a weak spot. When many clients write to the same record all the time, such as a shared counter, most saves get rejected and retried. For that kind of resource, offer an operation that the server applies in one uninterrupted step, for example *POST /counters/7/increments*, so clients never read, change and write back the value themselves.

## 3. ETag and If-Match in Plain Words

An entity tag, or *ETag*, is a short label that the server attaches to one version of a representation. A representation is the data the server sends for a resource in one format, such as JSON. The label changes whenever that data changes. Clients treat it as opaque, which means they copy it as it is and never try to read meaning into it.

The *If-Match* request header turns a write into a conditional one. It says “apply this change only if the current tag is one of these”. Section 13.1.1 of [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1) names preventing the lost update problem as the typical use of this header.

![Five steps in which If-Match makes the second writer receive 412 and then reload and merge](../images/36691b0d1d-etag-if-match-flow.png)

With *If-Match*, the late save is refused, the editor reloads, and both changes end up stored.

*If-Match* also accepts the star value. It means “go ahead if any current version exists”, so it does not protect against overwrites at all. Its real use is to stop a *PUT* from creating a resource by accident when the client expected to update an existing one.

## 4. Following One Product Through Three Requests

Let’s trace product 42 through a read, a write that succeeds and a write that arrives too late. The tags here are small version numbers in quotes, because the quotes are part of the *ETag* syntax.

### 4.1. The Read Returns Version “3”

A normal *GET* returns the data together with the current tag. The client keeps the tag next to the data it shows in its form.

```text
GET /products/42 HTTP/1.1
Host: api.example.com

HTTP/1.1 200 OK
Content-Type: application/json
ETag: "3"

{ "id": 42, "name": "Mug", "price": 1000 }
```

### 4.2. A Write With the Current Tag Succeeds

The client sends its change with the tag it received. The tag still matches, so the server saves the change and answers with the new tag.

```text
PUT /products/42 HTTP/1.1
Host: api.example.com
Content-Type: application/json
If-Match: "3"

{ "name": "Mug", "price": 1200 }

HTTP/1.1 200 OK
ETag: "4"

{ "id": 42, "name": "Mug", "price": 1200 }
```

Sending the new *ETag* in every successful write response saves a round trip. The client can make its next change straight away, without another *GET*.

### 4.3. A Write With an Old Tag Is Refused

Now a second client sends a change based on version 3, which is no longer current. The server refuses and changes nothing.

```text
PUT /products/42 HTTP/1.1
Content-Type: application/json
If-Match: "3"

{ "name": "Big mug", "price": 1000 }

HTTP/1.1 412 Precondition Failed
Content-Type: application/problem+json
ETag: "4"

{
  "type": "https://api.example.com/problems/stale-version",
  "title": "The product was changed by someone else",
  "status": 412,
  "detail": "You sent version 3. The current version is 4. Reload the product and apply your change again."
}
```

Two parts of this response help the client most. The body uses the [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) format, described in our [REST API error handling](https://restfulapi.net/rest-api-error-handling/) guide, and tells a human what to do next. The *ETag* header gives the current tag, so the client knows which version it is up against.

### 4.4. Refusing Writes That Skip the Check

Clients are free to leave *If-Match* out, and a client that does so bypasses the protection. [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html#section-3) defines HTTP 428 Precondition Required for this case. Its text names the lost update problem as the typical reason to use it, and it asks the response to explain how to send the request correctly. Some APIs answer HTTP 400 Bad Request instead, but HTTP 428 tells the client exactly what is missing.

| Result | Status | When |
| --- | --- | --- |
| The write is saved. | HTTP 200 OK or HTTP 204 No Content | The tag in *If-Match* matches the current one. |
| The write is refused as stale. | HTTP 412 Precondition Failed | Someone changed the resource after the client read it. |
| The write is refused as unprotected. | HTTP 428 Precondition Required | The resource requires *If-Match* and the request has none. |
| The resource is not there. | HTTP 404 Not Found | RFC 9110 section 13.2.1 lets errors like this win over the tag check. |

## 5. Choosing What Goes Into the Tag

Section 8.8.3.1 of RFC 9110 leaves the tag format to the server. It mentions a revision number, a collision-resistant hash of the content, and a timestamp with sub-second resolution as possible sources.

| Source | Example value | Strength | Weakness |
| --- | --- | --- | --- |
| Version column | “17” | Exact and cheap. Many ORMs, the libraries that map database rows to objects, already keep one. | Changes for any change to the row, even in fields the client never sees. |
| Hash of the body | “9b2c1f4e” | Needs no change to the database schema. | Costs CPU on every read and changes with field order or formatting. |
| Timestamp | “1759396530123” | Comes for free if the row already has an update time. | Needs sub-second precision and clocks that agree across servers. |

For write protection, the version column is usually the best choice. It changes exactly when the stored data changes, and section 6 shows how the database can enforce it.

### 5.1. Strong Tags, Weak Tags and Why If-Match Needs Strong

A strong tag such as *“17”* promises that the bytes are identical. A weak tag carries the prefix *W/*, as in *W/”17″*, and promises only that two versions mean the same thing. RFC 9110 requires the strong comparison for *If-Match*, so a weak tag never matches there, even when the characters are the same. Caching headers such as *If-None-Match* use the weak comparison, which is why weak tags work fine for [HTTP 304 Not Modified](https://restfulapi.net/http-status-304-not-modified/) answers. The table repeats the comparison results from section 8.8.3.2 of the RFC.

| Tag 1 | Tag 2 | Strong comparison (*If-Match*) | Weak comparison (*If-None-Match*) |
| --- | --- | --- | --- |
| *W/”1″* | *W/”1″* | No match | Match |
| *W/”1″* | *W/”2″* | No match | No match |
| *W/”1″* | *“1”* | No match | Match |
| *“1”* | *“1”* | Match | Match |

## 6. Building It in Spring Boot

A correct server checks the tag twice. The first check holds the *If-Match* value against the version in the database as soon as the request arrives, which gives a fast and clear answer. The second check happens inside the database write, and it is the one that holds when two requests arrive at nearly the same moment.

![Four server steps: read If-Match, compare with the current version, guarded update and result](../images/e76da9408c-if-match-server-check.png)

The tag is compared when the request arrives and again inside the UPDATE, and zero changed rows means another write won.

With JPA, a field annotated with *@Version* gives you the second check. Hibernate adds the version to the *WHERE* clause of each *UPDATE* and throws an optimistic locking exception when no row matches, as the [Hibernate user guide](https://docs.hibernate.org/orm/current/userguide/html_single/) describes. These snippets have not been compiled or run on our side, so read them as a pattern to adapt and not as finished code.

```text
@Entity
class Product {
  @Id Long id;
  String name;
  long price;
  @Version long version;
  // getters and setters
}

@GetMapping("/products/{id}")
ResponseEntity<Product> get(@PathVariable long id) {
  Product p = service.find(id);
  return ResponseEntity.ok().eTag("\"" + p.getVersion() + "\"").body(p);
}

@PutMapping("/products/{id}")
ResponseEntity<Product> replace(@PathVariable long id,
    @RequestHeader(value = "If-Match", required = false) String ifMatch,
    @RequestBody ProductRequest body) {

  if (ifMatch == null) throw new PreconditionRequiredException();   // 428
  long expected = parseVersion(ifMatch);
  Product saved = service.replace(id, expected, body);              // 412 on mismatch
  return ResponseEntity.ok().eTag("\"" + saved.getVersion() + "\"").body(saved);
}
```

In the service, load the entity, compare *getVersion()* with the expected value and throw a stale version exception on a mismatch. Then apply the changes and save. If another transaction slips in between the comparison and the save, the persistence layer throws its own exception, which Spring usually wraps as *ObjectOptimisticLockingFailureException*. Map both exceptions to HTTP 412 in one *@ControllerAdvice* class with *ProblemDetail*, as the [Spring documentation on error responses](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-ann-rest-exceptions.html) shows.

### 6.1. The Same Guard Without an ORM

Not every project uses entity versioning. With plain SQL or a Spring Data query, put the expected version into the *WHERE* clause yourself and look at the number of changed rows. One row means the write won, and zero rows means someone else got there first.

```text
// Spring Data JPA repository method: the version check lives in the WHERE clause
@Modifying
@Query("UPDATE Product p SET p.name = :name, p.price = :price, " +
       "p.version = p.version + 1 WHERE p.id = :id AND p.version = :expected")
int updateIfVersion(@Param("id") long id, @Param("expected") long expected,
                    @Param("name") String name, @Param("price") long price);

// In the service
int changed = repo.updateIfVersion(id, expected, body.name(), body.price());
if (changed == 0) {
  throw new StaleVersionException(id);   // mapped to HTTP 412 in one place
}
```

![Sequence where two requests pass the early If-Match check and only the guarded UPDATE stops the second one](../images/fd063d40fb-if-match-race-guarded-update.png)

Both requests pass the early check, so only the version in the UPDATE stops the second write.

The sequence shows why the early comparison alone is not enough. Two requests that read version 12 a moment apart both pass it, and only the condition inside the *UPDATE* tells them apart.

### 6.2. What Spring Gives You and Where It Stops

Spring has two helpers that look related. The *ShallowEtagHeaderFilter* computes an MD5 hash of each response body and answers matching *If-None-Match* requests with HTTP 304. Its [documentation](https://docs.spring.io/spring-framework/reference/web/webmvc/filters.html) says that *If-Match* and state-changing methods are outside its scope, and it can even be set to write weak tags. Use it for caching, not for write protection.

The second helper is *WebRequest.checkNotModified(eTag)*. According to the [Spring HTTP caching guide](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-caching.html), it sets HTTP 412 for conditional *POST*, *PUT* and *DELETE* requests whose tag does not match. That covers the early check, but the guarded *UPDATE* from section 6.1 is still needed for the race.

## 7. Which Requests Should Carry If-Match

Any request that changes or removes a resource based on what the client saw earlier should carry the tag. Each method has its own reason.

- A *PUT* replaces the whole resource, so a stale copy can undo every field another client changed.

- A *PATCH* changes only the fields it names, which limits the damage. It can still overwrite a field that someone else changed, and a JSON Patch that points at array positions can hit the wrong item after a reorder. Our comparison of [JSON Patch and JSON Merge Patch](https://restfulapi.net/patch-json-patch-vs-json-merge-patch/) explains both formats.

- A *DELETE* with a tag stops a client from removing a resource that changed after the user decided to delete it.

- A *PUT* that should only create a new resource uses a different header, *If-None-Match*, set to the star value. That condition fails when the resource already exists.

## 8. Recovering After a Rejected Write

A rejected write is not a network glitch. Sending the same request again fails in the same way, because the tag is still old. The client has to bring its change up to date first.

1. Fetch the resource again with *GET*, which returns the current data and the current tag.

2. Decide how to combine the changes. If the two edits touch different fields, the client can re-apply its own change to the fresh data. If they touch the same field, show both values to the user and let them choose.

3. Send the write again with the new tag.

4. Stop after a few attempts. A resource that keeps changing needs a human decision, not an endless loop.

The browser code below follows these steps for a change to one field. It is safe only because the name is the single field this function changes.

```text
// Re-apply one field change to fresh data, at most three times
async function renameProduct(id, newName) {
  for (let attempt = 1; attempt <= 3; attempt++) {
    const res = await fetch('/products/' + id);
    const etag = res.headers.get('ETag');
    const product = await res.json();
    product.name = newName;

    const put = await fetch('/products/' + id, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', 'If-Match': etag },
      body: JSON.stringify(product)
    });
    if (put.status !== 412) return put;   // saved, or a different error
  }
  throw new Error('The product keeps changing. Ask the user to review it.');
}
```

The [MDN guide to conditional requests](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Conditional_requests) describes the same idea from the browser side.

## 9. What the Pattern Costs and When to Skip It

Optimistic concurrency is cheap on the server, but it is not free. It asks something of clients and of users too.

- Every client must keep the tag with its data and send it back, which adds work to each client library.

- Users will sometimes see a message that the data changed, and the user interface needs a way to show and merge the differences.

- Records that many clients write all the time cause many rejections, as section 2 explains.

- Data that only grows, such as new comments on a ticket, needs no tag, because new items never overwrite old ones.

- A resource with a single writer, such as settings that one user edits from one device, can often live with last write wins.

## 10. Production Problems and Their Fixes

The pattern works well in tests and then meets proxies, browsers and several views of the same data. These are the problems that show up most often.

| Symptom | Cause | Fix |
| --- | --- | --- |
| Every write fails with HTTP 412, even when nobody else edited. | A proxy compressed the response and turned the strong tag into a weak one, which never passes the strong comparison. | Build tags from the version, not from the bytes, and test what your gateway does to the header. The [nginx change log](https://nginx.org/en/CHANGES-1.8) records that response changes such as compression turn strong tags into weak ones. |
| Browser code on another origin reads *null* for the tag. | *ETag* is not one of the response headers that CORS exposes by default. | List it in [Access-Control-Expose-Headers](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Access-Control-Expose-Headers). |
| The browser blocks the write before it reaches the server. | *If-Match* makes the request non-simple, so the browser first sends a preflight, an *OPTIONS* request that asks the server for permission. | Allow the header in *Access-Control-Allow-Headers*. Our [CORS guide](https://restfulapi.net/cors-explained/) covers the preflight. |
| A tag from a short list view fails on the full view. | Each representation got its own tag. | Use one version per stored resource and send it with every view. |
| Two saves within one second both succeed. | The API uses *Last-Modified* and *If-Unmodified-Since*, which count whole seconds. | Switch to a version counter in the *ETag*. |
| All clients get HTTP 412 right after a release. | The new code builds tags in a different way, so every tag that clients hold is now unknown. | Keep the tag format stable, or accept the old format for a short time. |

## 11. Questions About ETag and If-Match

Three questions come up in almost every design review of this pattern.

### 11.1. Should a Version Conflict Return HTTP 409 or HTTP 412?

Use HTTP 412 when the client asked for the check with *If-Match*. Use HTTP 409 when the version travels in the JSON body and your own code finds the mismatch. Our pages on [HTTP 412](https://restfulapi.net/http-status-412-precondition-failed/) and [HTTP 409](https://restfulapi.net/http-status-409-conflict/) compare the two in detail.

### 11.2. Can the Version Live in the JSON Body Instead?

Yes, and some APIs work that way. Clients can see it directly, but proxies, HTTP libraries and the RFC rules no longer help, and the status code becomes HTTP 409 instead of HTTP 412.

### 11.3. Is the Caching ETag the Same as the Concurrency ETag?

It is the same header, and one value can serve both jobs. The difference is in the comparison. Caching accepts weak tags, while write protection needs strong ones, so a strong, version-based tag works for both. Our [caching](https://restfulapi.net/caching/) page covers the caching side.

## 12. Conclusion

Optimistic concurrency stops lost updates without locks. The server sends an *ETag* with every read, the client returns it in *If-Match* on every write, and a mismatch gets HTTP 412 with a body that explains the next step. Use strong tags built from a version column, require the header with HTTP 428 where lost updates matter, and repeat the check inside the database update.

Concurrent edits are one source of bad writes, and retries are another. If a timed-out *POST* might run twice, read our guide to [idempotency keys](https://restfulapi.net/idempotency-keys-in-rest-apis/).

## 13. References

The rules quoted in this guide come from these specifications and official documents.

- [RFC 9110 section 13.1.1: the If-Match header field](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1)

- [RFC 9110 section 8.8.3: the ETag header field](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.8.3)

- [RFC 9110 section 13.2: how servers evaluate preconditions](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.2)

- [RFC 6585 section 3: the status code for required preconditions](https://www.rfc-editor.org/rfc/rfc6585.html#section-3)

- [RFC 9457, the Problem Details format for HTTP API errors](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN: If-Match](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/If-Match)

- [MDN: ETag](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/ETag)

- [MDN: Conditional requests](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Conditional_requests)

- [MDN: Access-Control-Expose-Headers](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Access-Control-Expose-Headers)

- [Spring Framework: Filters](https://docs.spring.io/spring-framework/reference/web/webmvc/filters.html)

- [Spring Framework: HTTP caching](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-caching.html)

- [Spring Framework: Error responses](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-ann-rest-exceptions.html)

- [Hibernate ORM user guide](https://docs.hibernate.org/orm/current/userguide/html_single/)

- [nginx 1.8 change log (entity tag changes in 1.7.3)](https://nginx.org/en/CHANGES-1.8)

Happy Learning !!
