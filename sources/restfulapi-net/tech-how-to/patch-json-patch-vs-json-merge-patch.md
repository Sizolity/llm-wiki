<!-- 来源: https://restfulapi.net/patch-json-patch-vs-json-merge-patch/ | 分类: Tech – How To | 原站标题: HTTP PATCH: JSON Patch vs JSON Merge Patch | 发布: 2026-09-30 | 更新: 2026-10-03 -->

# HTTP PATCH: JSON Patch vs JSON Merge Patch

HTTP *PATCH* is the request method a client uses to change part of a resource by sending a description of the change instead of the whole resource. HTTP itself does not say what that description looks like, so the API has to pick a patch format. For JSON there are two standard choices. *JSON Merge Patch* sends a partial copy of the document, where a *null* value means “delete this field”. *JSON Patch* sends a list of operations such as *add*, *remove* and *replace*, each aimed at an exact location. Merge Patch suits simple field updates, and JSON Patch suits edits inside arrays, explicit *null* values and changes that must only happen under a condition.

We apply both formats to the same user record so the differences are visible side by side. Along the way we look at the rules that every PATCH request must follow, the status code for each kind of failure, and the security checks a PATCH endpoint needs.

The last part shows a Spring Boot endpoint that accepts both formats, a list of problems people run into, and short answers to common questions. If HTTP methods are new to you, read our page on [HTTP methods](https://restfulapi.net/http-methods/) first.

## 1. PATCH Compared With PUT

Both *PUT* and *PATCH* change an existing resource, but the request body means something different. A *PUT* body is the complete new version of the resource, and the server stores it as it is. A *PATCH* body is a set of instructions, and the server works out the new version by applying them to the current one.

That difference matters in practice. With *PUT*, a client that wants to change one city still has to send the name, the email, the phone number and every other field. If the client forgets a field, or sends an old copy, the server may erase data. With *PATCH*, the client sends only the city.

![A PUT request carrying the whole user next to a PATCH request carrying only the changed city](../images/75bfb44ab1-put-vs-patch-request-body.png)

A *PUT* body repeats every field, while a *PATCH* body carries only the field that changes.

### 1.1. Rules RFC 5789 Sets for Every Patch

PATCH is defined in [RFC 5789](https://www.rfc-editor.org/rfc/rfc5789). The RFC does not define a patch format, but it gives every format the same ground rules. These rules apply whether you choose Merge Patch, JSON Patch or a format of your own.

- The *Content-Type* header of the request names the patch format. The server must never guess the format from the body.

- The server must apply all the changes or none of them. Other clients must never see a half-patched resource, even during the update.

- PATCH is neither safe nor idempotent by definition. Idempotent means that sending the same request twice has the same effect as sending it once. A particular patch can still be written so that repeating it does no harm.

- A server can advertise the formats it accepts in an *Accept-Patch* response header, for example on an *OPTIONS* response. If this header appears on any response, it also tells the client that PATCH is allowed on that URL.

- A successful PATCH can return HTTP 200 with the updated resource or HTTP 204 with no body. RFC 5789 itself uses HTTP 204 in its example.

- If the URL points to a resource that does not exist yet, the server may create it, as long as the patch format makes sense for an empty document.

Our guide to [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) explains why the idempotency rule changes how clients can retry a failed request.

## 2. A Sample User Record to Patch

Every example in this article starts from the same record. It has a nested object, an array and an optional field, because those three are the places where the two formats behave differently.

```text
GET /users/7 HTTP/1.1

HTTP/1.1 200 OK
ETag: "v1"
Content-Type: application/json

{
  "id": 7,
  "name": "Ada",
  "address": { "city": "London", "zip": "N1" },
  "tags": ["a", "b", "c"],
  "phone": "123"
}
```

We want three changes: the city becomes Paris, the phone number goes away, and the tag *b* is removed from the array. The *ETag* header is a version label for the record, and we will use it in section 7 to catch edits that collide.

## 3. JSON Merge Patch: Send the Fields That Change

[RFC 7396](https://www.rfc-editor.org/rfc/rfc7396) defines JSON Merge Patch with the media type *application/merge-patch+json*. A merge patch looks like a fragment of the record itself. You write the fields you want to change, and you leave out the fields that stay the same. Some older articles still cite RFC 7386, which RFC 7396 replaced in 2014.

```text
PATCH /users/7 HTTP/1.1
Content-Type: application/merge-patch+json
If-Match: "v1"

{
  "address": { "city": "Paris" },
  "phone": null,
  "tags": ["a", "c"]
}
```

The server stores this result:

```text
{
  "id": 7,
  "name": "Ada",
  "address": { "city": "Paris", "zip": "N1" },
  "tags": ["a", "c"]
}
```

Two details are worth a second look. The *zip* field survived, because the server merged the *address* object instead of replacing it. The *tags* array, on the other hand, had to be sent again in full, because merging only works on objects.

### 3.1. How the Server Merges the Fragment

The merge rule fits in a few lines. The server walks through the patch one member at a time. A member with a value sets that value. A member set to *null* removes the field. When both sides hold an object, the server repeats the same rule one level deeper. Anything else, including an array, a string or a number, replaces the old value as a whole.

The JavaScript function below follows the algorithm in RFC 7396, written in our own code. Like the other snippets on this page, it is an untested sketch, so try it on your own data before you depend on it.

```text
function mergePatch(target, patch) {
  // Not an object (array, string, number...): replace the whole target
  if (patch === null || typeof patch !== "object" || Array.isArray(patch)) {
    return patch;
  }
  const isObject = target !== null && typeof target === "object" && !Array.isArray(target);
  const result = isObject ? { ...target } : {};

  for (const [key, value] of Object.entries(patch)) {
    if (value === null) {
      delete result[key];                          // null means "remove this member"
    } else {
      result[key] = mergePatch(result[key], value); // go one level deeper
    }
  }
  return result;
}
```

One useful property follows from this rule. Applying the same merge patch a second time gives the same result as applying it once, so a client can safely retry it after a timeout.

### 3.2. Where Merge Patch Falls Short

The simplicity of Merge Patch comes from giving *null* a special meaning and from treating arrays as plain values. Both choices have a cost.

- A field cannot be set to *null*, because *null* means delete. RFC 7396 says the format is not a good fit for documents that use explicit *null* values.

- One array item cannot be changed on its own. To add one tag, the client sends the full new array, and a tag that another client added a moment earlier is lost.

- There is no way to say “only if”. The server applies the patch without checking what the record looked like when the client read it.

- Sending *“address”: null* deletes the whole address object, including *zip*. That is the correct behavior, and it still surprises people.

- Almost any JSON object is a valid merge patch, so the format itself rarely rejects anything. Typos such as *“adress”* add a new field unless the server validates the result.

Most business records, such as profiles, settings and orders, never hit these limits. When they do, JSON Patch is the format to reach for.

## 4. JSON Patch: A List of Operations

[RFC 6902](https://www.rfc-editor.org/rfc/rfc6902) defines JSON Patch with the media type *application/json-patch+json*. A JSON Patch document is an array of operations. Each operation names an action in *op*, a location in *path*, and a *value* where the action needs one. The server runs the operations in order, and if one of them fails, the whole patch fails.

```text
PATCH /users/7 HTTP/1.1
Content-Type: application/json-patch+json
If-Match: "v1"

[
  { "op": "replace", "path": "/address/city", "value": "Paris" },
  { "op": "remove",  "path": "/phone" },
  { "op": "remove",  "path": "/tags/1" }
]
```

The stored result is the same record that Merge Patch produced. The difference is that we removed the tag at position 1 without sending the rest of the array.

### 4.1. The Six Operations

RFC 6902 allows exactly six values for *op*, and any other value is an error. The table lists each one with an example against our user record.

| Operation | What it does | Example |
| --- | --- | --- |
| add | Adds a field, or inserts an item into an array. If the field already exists, its value is replaced. The parent object or array must exist. | { “op”: “add”, “path”: “/tags/-“, “value”: “d” } |
| remove | Removes a field or an array item. The location must exist. | { “op”: “remove”, “path”: “/phone” } |
| replace | Replaces a value. The location must already exist, which is the main difference from add. | { “op”: “replace”, “path”: “/address/city”, “value”: “Paris” } |
| move | Removes a value from one place and adds it at another. A value cannot be moved into one of its own children. | { “op”: “move”, “from”: “/phone”, “path”: “/mobile” } |
| copy | Copies a value to another place, like an add with the value taken from the record. | { “op”: “copy”, “from”: “/name”, “path”: “/displayName” } |
| test | Checks that a value equals the given one. If it does not, the whole patch fails. | { “op”: “test”, “path”: “/name”, “value”: “Ada” } |

### 4.2. Paths Written as JSON Pointers

Every *path* and *from* value is a [JSON Pointer](https://www.rfc-editor.org/rfc/rfc6901), which is a slash-separated route through the document. The pointer */address/city* means “the *city* field inside the *address* object”. Array items are addressed by their zero-based position, so */tags/0* is the first tag.

- The special position *–* means “after the last item”, so *add* with */tags/-* appends a tag.

- An index larger than the array length is an error, even for *add*.

- A field name that contains a slash is written with *~1*, and a tilde is written with *~0*. The key *a/b* therefore becomes */a~1b*.

- An empty string as the path points to the whole document.

### 4.3. Array Positions Shift After Each Operation

Because operations run one after another, each operation sees the result of the previous one. With arrays, this detail causes real bugs. When the third operation removes position 1, the tag *c* moves from position 2 to position 1.

![Three JSON Patch operations applied in order, with the whole patch failing if any operation fails](../images/c73ccc1aa5-json-patch-operations-in-order.png)

Each operation works on the output of the one before it, and one failure cancels all of them.

Now picture a client that wants to remove both *b* and *c*. It reads the array, sees *b* at position 1 and *c* at position 2, and sends two *remove* operations in that order. After the first one, position 2 no longer exists, so the patch fails. Sending the higher position first, or removing by value on the server side, avoids the trap.

```text
// Wrong: positions are taken from the old array
[
  { "op": "remove", "path": "/tags/1" },
  { "op": "remove", "path": "/tags/2" }
]

// Right: remove from the end so earlier positions stay valid
[
  { "op": "remove", "path": "/tags/2" },
  { "op": "remove", "path": "/tags/1" }
]
```

A related problem appears when the array changed on the server after the client read it. The positions are then wrong before the patch even starts. The fix is the *If-Match* header from section 7.4, or a *test* operation.

### 4.4. Guarding a Change With test

The *test* operation turns a patch into a small transaction: “apply these changes only if the record still looks the way I expect”. Because one failed operation cancels the whole patch, a *test* at the start protects everything after it.

```text
[
  { "op": "test",    "path": "/tags/1",       "value": "b" },
  { "op": "remove",  "path": "/tags/1" },
  { "op": "test",    "path": "/address/city", "value": "London" },
  { "op": "replace", "path": "/address/city", "value": "Paris" }
]
```

RFC 6902 compares values by JSON type. The number *1* equals *1.0*, but the string *“1”* does not equal the number *1*. Objects are equal when they have the same members with equal values, in any order.

## 5. The Same Edit in Both Formats

With both formats in front of us, we can compare them row by row. The table sums up how each one handles the jobs that come up in real APIs.

| Need | JSON Merge Patch | JSON Patch |
| --- | --- | --- |
| Read and write the patch by hand | Looks like the record itself | A list of operations with paths |
| Set a field to *null* | Not possible, since *null* deletes | Possible with *replace* or *add* |
| Change one array item | Resend the whole array | Use *add*, *remove* or *replace* at a position |
| Apply a change only if a value matches | Not supported | Use *test* |
| Move or copy a value | Not supported | Use *move* or *copy* |
| Send the same patch twice | Same result as sending it once | Depends on the operations: an append at */tags/-* adds a second item |
| Rejects a malformed patch | Rarely, almost any object is valid | Yes, unknown operations and missing paths are errors |

For most resources, Merge Patch is enough, and client developers find it more natural. Offer JSON Patch when clients edit long arrays, need real *null* values, or need conditional changes. An API can also accept both on the same URL and pick the format from the *Content-Type* header, because each format has its own media type.

![Four questions that help choose between JSON Patch and JSON Merge Patch](../images/278213fca8-choose-json-patch-or-merge-patch.png)

If none of these four questions gets a yes, Merge Patch is the simpler choice.

Other comparisons, such as the one from [APIs You Won’t Hate](https://apisyouwonthate.com/blog/put-vs-patch-vs-json-patch/) and the [dev.to article on partial updates](https://dev.to/apikumo/patch-done-right-json-merge-patch-vs-json-patch-for-partial-updates-41e), reach a similar conclusion.

## 6. Status Codes for Failed Patches

Section 2.2 of RFC 5789 lists the ways a PATCH can fail and suggests a status code for each. Using the matching code tells the client whether it should fix the request, reload the record, or give up.

![Seven PATCH requests and the status code each one should receive, from HTTP 415 for an unknown format to HTTP 412 for a stale If-Match tag](../images/d98ef7b26f-patch-failure-status-codes.png)

Each reason for failure has its own status code, so the client knows whether to fix the patch or reload the record.

| Situation | Status | What the client should do |
| --- | --- | --- |
| The *Content-Type* names a format the server does not accept | HTTP 415 Unsupported Media Type, with an *Accept-Patch* header | Resend in one of the listed formats |
| The body is not valid JSON, or not a valid patch, such as an operation without a *path* | [HTTP 400 Bad Request](https://restfulapi.net/http-status-400-bad-request/) | Fix the patch document |
| The patch is valid but does not fit the current record, such as removing a field that is not there, or a failed *test* | [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/) | Reload the record and build a new patch |
| The patch applies, but the result breaks a validation rule | [HTTP 422 Unprocessable Content](https://restfulapi.net/http-status-422-unprocessable-content/) | Change the values it sends |
| The *If-Match* version is out of date | [HTTP 412 Precondition Failed](https://restfulapi.net/http-status-412-precondition-failed/) | Reload the record and try again |
| Everything applied | HTTP 200 with the updated record, or [HTTP 204 No Content](https://restfulapi.net/http-status-204-no-content/) | Use the returned record or the new *ETag* |

RFC 5789 makes one more point about HTTP 412. That code only makes sense when the client actually sent a precondition such as *If-Match*. If the server detects a clash without one, HTTP 409 is the better answer.

The line between HTTP 409 and HTTP 422 is not always sharp, and the RFC uses “can” rather than “must” for both. Pick one rule, write it in your API documentation, and keep it. Return the error as a [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) body that names the failing operation and its path, as described in our guide to [REST API error handling](https://restfulapi.net/rest-api-error-handling/).

## 7. Security Checks for a PATCH Endpoint

A patch lets the client describe changes in its own words, so the server must decide which changes it allows. RFC 7396 says this directly: checking whether a change is appropriate, and whether the client may make it, is the server’s job. These four checks cover the usual gaps.

### 7.1. Patch a View, Not the Entity

If the server applies a patch straight to a database entity, a client can write any field, including *id*, *role* or *createdAt*. This attack is called mass assignment. Instead, convert the record into a view object that holds only the fields a client may change, apply the patch to that view, and copy the result back.

### 7.2. Allow Only Known Paths

For JSON Patch, check every operation against a list of allowed paths before applying anything. Check the *from* value of *move* and *copy* as well. Otherwise a client could copy a protected value into a field it is allowed to read, or move a value out of a field it should never touch.

### 7.3. Validate the Result, Not the Patch

A patch that looks harmless can still produce a broken record, for example by removing a required field. Apply the patch in memory, run the same validation you use for *PUT*, and save only when the result passes. This step also catches typos in Merge Patch field names.

### 7.4. Reject Patches Built on Old Data

Two clients can read the same record and patch it at nearly the same time. RFC 5789 warns that this is more dangerous for PATCH than for PUT, because some patches only make sense against a known version. Send an *ETag* with every response and require *If-Match* on PATCH. When the tags differ, answer HTTP 412 and let the client reload. Our guide to [optimistic concurrency with ETag and If-Match](https://restfulapi.net/optimistic-concurrency-etag-if-match/) shows the full flow.

## 8. Accepting Both Formats in Spring Boot

Spring MVC does not apply patch documents by itself, so we add a library. The java-json-tools [json-patch](https://central.sonatype.com/artifact/com.github.java-json-tools/json-patch) library has *JsonPatch* and *JsonMergePatch* classes that work on a Jackson *JsonNode*. Its latest release on Maven Central, 1.13, dates from 2020, so check its status before you add it. The [Java Code Geeks example](https://www.javacodegeeks.com/2021/06/spring-endpoint-to-handle-json-patch-and-json-merge-patch.html) uses the same approach.

The sketch maps one method to each media type. It assumes a *service* that loads the view and checks the *If-Match* value, and a *validator* for the result.

```text
@PatchMapping(path = "/users/{id}", consumes = "application/merge-patch+json")
ResponseEntity<UserView> mergePatch(@PathVariable long id,
    @RequestHeader("If-Match") String ifMatch,
    @RequestBody JsonNode patch) throws Exception {

  UserView current = service.findView(id, ifMatch);           // 412 if stale
  JsonNode target = mapper.valueToTree(current);
  JsonNode merged = JsonMergePatch.fromJson(patch).apply(target);
  UserView updated = mapper.treeToValue(merged, UserView.class);

  validator.validateOrThrow(updated);                          // 422 on failure
  return ResponseEntity.ok(service.save(id, updated));
}

@PatchMapping(path = "/users/{id}", consumes = "application/json-patch+json")
ResponseEntity<UserView> jsonPatch(@PathVariable long id,
    @RequestHeader("If-Match") String ifMatch,
    @RequestBody JsonPatch patch) throws Exception {

  UserView current = service.findView(id, ifMatch);
  JsonNode patched = patch.apply(mapper.valueToTree(current));  // JsonPatchException on failure
  UserView updated = mapper.treeToValue(patched, UserView.class);

  validator.validateOrThrow(updated);
  return ResponseEntity.ok(service.save(id, updated));
}
```

Spring answers HTTP 415 on its own when the *Content-Type* matches neither *consumes* value. Map *JsonPatchException* to HTTP 409 or HTTP 422 in a *@ControllerAdvice* class, and check the paths against your allow-list before calling *apply*.

If you prefer a standard API over a third-party library, [Jakarta JSON Processing](https://jakarta.ee/specifications/jsonp/) includes both formats. It works on its own *JsonObject* type instead of Jackson nodes.

```text
JsonObject target = Json.createReader(new StringReader(userJson)).readObject();

// JSON Merge Patch
JsonMergePatch merge = Json.createMergePatch(
    Json.createReader(new StringReader(mergeBody)).readValue());
JsonValue merged = merge.apply(target);

// JSON Patch
JsonPatch patch = Json.createPatch(
    Json.createReader(new StringReader(patchBody)).readArray());
JsonObject patched = patch.apply(target);   // throws JsonException if an operation fails
```

## 9. Troubleshooting Patch Requests

Most PATCH bugs show up as data that changed in the wrong way rather than as errors. The symptoms below point to the usual causes.

- A client cannot clear a field to *null*. The API uses Merge Patch, where *null* deletes the field. Offer JSON Patch, or treat a missing field as the empty state.

- Adding one tag deleted the other tags. The client sent a one-item array as a merge patch, and Merge Patch replaced the whole array.

- The wrong array item disappeared. The client computed positions from an old copy, or removed lower positions first. Require *If-Match* and add *test* operations.

- The server answers HTTP 415 although the body looks right. The client sent *application/json* instead of the patch media type, so the server cannot tell which format arrived.

- Part of the patch was saved and part was not. The server wrote each operation to the database as it went. Apply the whole patch in memory, then save once inside a transaction.

- A client changed its own role. The server applied the patch to the entity directly. Patch a view and check every path, including *from*.

## 10. Quick Answers About PATCH

These are short answers to questions that come up often about PATCH and its two JSON formats.

### 10.1. Is PATCH idempotent?

Not by definition. RFC 5789 says PATCH is neither safe nor idempotent. A merge patch does give the same result when it is applied twice. A JSON Patch that appends to an array with */tags/-* adds a new item every time it is sent.

### 10.2. Can I send a patch as application/json?

You can, but the server then has to guess which format it received. Use *application/merge-patch+json* or *application/json-patch+json*, and list the ones you support in *Accept-Patch*.

### 10.3. Should PATCH return the updated resource?

Either answer is allowed. Returning HTTP 200 with the record lets the client see the merged result without another *GET*. HTTP 204 keeps the response small, and the new *ETag* header still tells the client which version it now has.

## 11. Conclusion

PATCH changes part of a resource, and the patch format decides how. Choose JSON Merge Patch for plain field updates and JSON Patch when you need array edits, explicit null values or *test* conditions. Validate the patched result as strictly as a full update, and return clear status codes when a patch cannot be applied.

## 12. References

These are the standards and articles this guide is based on.

- [RFC 5789: PATCH Method for HTTP](https://www.rfc-editor.org/rfc/rfc5789)

- [RFC 6902: JavaScript Object Notation (JSON) Patch](https://www.rfc-editor.org/rfc/rfc6902)

- [RFC 7396: JSON Merge Patch](https://www.rfc-editor.org/rfc/rfc7396)

- [RFC 6901: JSON Pointer](https://www.rfc-editor.org/rfc/rfc6901)

- [RFC 9110: HTTP Semantics, HTTP 422 Unprocessable Content](https://www.rfc-editor.org/rfc/rfc9110.html#name-422-unprocessable-content)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN: Accept-Patch](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Accept-Patch)

- [MDN: PATCH request method](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Methods/PATCH)

- [Jakarta JSON Processing specification](https://jakarta.ee/specifications/jsonp/)

- [Java Code Geeks: Spring endpoint to handle JSON Patch and JSON Merge Patch](https://www.javacodegeeks.com/2021/06/spring-endpoint-to-handle-json-patch-and-json-merge-patch.html)

Happy Learning !!
