<!-- 来源: https://restfulapi.net/idempotency-keys-in-rest-apis/ | 分类: Tech – How To | 原站标题: Idempotency Key in REST API: A Practical Guide | 发布: 2026-09-30 | 更新: 2026-10-02 -->

# Idempotency Key in REST API: A Practical Guide

An idempotency key is a unique value that a client attaches to a request, usually in an *Idempotency-Key* header, so the server can spot a repeat of the same operation and carry it out only once. This matters for *POST* and *PATCH*, because HTTP does not promise that sending them twice has the same effect as sending them once. The approach has two halves. The client creates one random key per operation and sends it again on every retry. The server stores the key with the first result and replays that result instead of doing the work a second time.

This guide starts with why a retried *POST* is risky and what exactly a key should name. It then walks through the rules for the client, the record the server keeps, the answers the server can give, and a Spring Boot sketch that copes with two identical requests arriving together.

Later sections cover the details that break real implementations, such as key scope, crash recovery and expiry, and compare how Stripe, Adyen and PayPal set their limits. We also look at the state of the IETF draft, at cases where a key is not worth its cost, and at a troubleshooting table. If the word idempotent is new to you, read [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) first.

## 1. Why a Retried POST Can Run Twice

A request is idempotent when sending it several times leaves the server in the same state as sending it once. Section 9.2.2 of [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2), the HTTP specification, gives this property to *PUT*, *DELETE* and the safe methods such as *GET*. *POST* is missing from that list, and so is *PATCH*, which [RFC 5789](https://www.rfc-editor.org/rfc/rfc5789.html) defines. Our [HTTP methods](https://restfulapi.net/http-methods/) page explains each method in more detail.

The danger shows up when a reply never arrives. Picture a mobile app that sends *POST /payments* over a weak connection. The server charges the card, but the reply is lost, so the app hits its timeout. From the app’s point of view, three things could have happened.

- The request never reached the server, so nothing happened.

- The server finished the payment, and only the reply was lost.

- The server is still working on the payment.

Only the first case makes a plain retry safe, and the client cannot tell the cases apart. A second identical *POST* looks like a new purchase to the server, so the customer may pay twice. An idempotency key gives both sides a shared name for the operation, which turns the guess into a lookup. The table shows which methods need this help.

| Method | Idempotent in RFC 9110? | Retry after a timeout |
| --- | --- | --- |
| *GET* | Yes | Safe without extra work. |
| *PUT* | Yes | Safe, because it sets the same final state again. |
| *DELETE* | Yes | Safe, though the second call may get HTTP 404 Not Found. |
| *POST* | No | Needs an idempotency key. |
| *PATCH* | No | Needs a key, unless each patch gives the same result when applied twice. |

The difference between the two create styles is covered in [PUT vs POST](https://restfulapi.net/rest-put-vs-post/), and it matters again in section 7.

## 2. What a Single Key Stands For

A key names one intention of the user, such as “pay for order o-5521 once”. It does not name a user, a session or a device. If the same customer buys a second item a minute later, that purchase is a new operation and needs a new key. Mixing these up causes many bugs, because a key shared by two operations makes the second one look like a retry of the first.

![Four steps showing an Idempotency-Key retry: first request, lost response, retry with the same key and the stored result returned](../images/e18edf4c94-idempotency-key-retry-flow.png)

The retry carries the first key, so the server finds the stored payment and sends it back instead of charging again.

The flow in the figure has a useful side effect. The client does not need to know which of the three cases from section 1 happened. It sends the same request with the same key, and the server works out the rest.

## 3. Rules for the Client That Sends the Key

The client creates the key, so correctness starts on its side. A good key is random, unique, kept with the pending operation and never reused for anything else.

- Generate a fresh random value for each new operation. A version 4 UUID, which is an identifier with 122 random bits, is the common choice, and both the [IETF draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/) and [Stripe](https://docs.stripe.com/api/idempotent_requests) suggest it.

- Create and save the key before the first attempt, together with the pending operation. Then a crash or restart of the app does not lose it.

- Send the same key and the same body on every retry of that operation. Changing the body under an old key is an error, as section 4.2 shows.

- Retry only failures that may be temporary, such as timeouts, dropped connections, [HTTP 429 Too Many Requests](https://restfulapi.net/http-status-429-too-many-requests/) and HTTP 503 Service Unavailable. Wait longer after each attempt and add a random delay, which is called exponential backoff with jitter. Stripe explains the idea in its post on [idempotency and retries](https://stripe.com/blog/idempotency).

- Keep personal data such as email addresses out of the key, because servers log and store it.

This is what such a request looks like on the wire. The body is an ordinary JSON payment, and the key travels next to the other headers.

```text
POST /payments HTTP/1.1
Host: api.example.com
Authorization: Bearer <token>
Content-Type: application/json
Idempotency-Key: 8e03978e-40d5-43e8-bc93-6894a57f9324

{ "order_id": "o-5521", "amount": 8900, "currency": "USD" }
```

## 4. How the Server Records and Answers a Key

On the server, the work happens in three moments: a check when the request arrives, the business work, and a save at the end. To support those moments, the server keeps one small record per key.

### 4.1. The Fields in an Idempotency Record

Each field answers a question the server will ask when the key shows up again. The scope and the fingerprint are the two fields that teams most often leave out.

| Field | What it is for |
| --- | --- |
| Scope | Ties the key to one client or account, so two customers can never share a key. |
| Key | Holds the value from the *Idempotency-Key* header. |
| Fingerprint | Holds a hash of the method, path and body. A hash is a short code computed from the data, and it reveals a key reused for a different request. |
| State | Says whether the work is in progress or completed. |
| Locked at | Records when the work started, so a crashed request does not block the key forever. |
| Response status and body | Hold what the server sends back on a repeat. |
| Created at | Tells a cleanup job when the record may be deleted. |

### 4.2. Four Situations and the Status Code for Each

When a key arrives, the server is always in one of a few situations. The status codes in this table follow the [IETF draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/), which is the closest thing to a shared rule.

| Situation | What the server does | Status |
| --- | --- | --- |
| The key is new. | Saves the key as in progress, does the work and stores the result. | The normal success code, such as [HTTP 201 Created](https://restfulapi.net/http-status-201-created/). |
| The key is known, the work is finished and the fingerprint matches. | Returns the stored status and body without new work. | The stored status. |
| The key is known and the first request is still running. | Refuses for now and asks the client to try again later. | [HTTP 409 Conflict](https://restfulapi.net/http-status-409-conflict/). |
| The key is known but the fingerprint differs. | Rejects the request, because the key was reused for something else. | [HTTP 422 Unprocessable Content](https://restfulapi.net/http-status-422-unprocessable-content/). |
| The endpoint requires a key and none was sent. | Rejects the request and names the missing header. | [HTTP 400 Bad Request](https://restfulapi.net/http-status-400-bad-request/). |

![Decision list for a server receiving an Idempotency-Key: new key, completed repeat, request still running and reused key with a different body](../images/ea4b14e328-idempotency-key-server-decisions.png)

A new key does the work, a finished repeat gets the stored answer, a running one must wait and a changed body is refused.

Providers do not all agree on these codes. [Adyen](https://docs.adyen.com/development-resources/api-idempotency) may answer a concurrent duplicate with HTTP 422 or HTTP 409 and adds its own error code 704, so write your choice into your API documentation. Put the details in a [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) body, as our [REST API error handling](https://restfulapi.net/rest-api-error-handling/) guide describes.

The HTTP 409 case is unusual. Most conflicts stay until someone changes the data, but this one clears by itself when the first request ends. That is why a short *Retry-After* header, which tells the client how long to wait, makes sense here.

### 4.3. Letting the Database Settle a Race

Two copies of the same request can arrive within milliseconds, for example when a proxy, a server that sits between the client and the API, retries on its own. If the server first asks “does this key exist?” and then inserts it, both copies can pass the question before either insert lands. A unique index, a database rule that refuses two rows with the same values, removes that gap. Only one insert can succeed, and the other request learns at once that it is a duplicate.

![Two identical requests with the same key arriving together, where a unique index lets only one insert succeed](../images/3620f5df92-idempotency-key-concurrent-requests.png)

Request A wins the insert and does the work, while request B sees the duplicate and gets HTTP 409 until A ends.

The record lives in a table like the one below. Its primary key on scope and key is the unique index that does the checking.

```text
CREATE TABLE idempotency_keys (
  scope         VARCHAR(64)  NOT NULL,
  idem_key      VARCHAR(255) NOT NULL,
  fingerprint   CHAR(64)     NOT NULL,
  state         VARCHAR(16)  NOT NULL,   -- IN_PROGRESS or COMPLETED
  locked_at     TIMESTAMP    NOT NULL,
  resp_status   INT,
  resp_body     TEXT,
  created_at    TIMESTAMP    NOT NULL,
  PRIMARY KEY (scope, idem_key)
);
```

The controller follows the same order: insert first, work second, save the result last. The code here is an untested sketch, so try it in a test project before it goes anywhere near production.

```text
@PostMapping("/payments")
ResponseEntity<?> create(@RequestHeader("Idempotency-Key") String key,
                         @RequestBody PaymentRequest req, Principal user) {
  String scope = user.getName();
  String fingerprint = Hashing.sha256(req.canonicalJson());

  try {
    keys.insertInProgress(scope, key, fingerprint);   // fails on duplicate
  } catch (DuplicateKeyException e) {
    IdempotencyRecord rec = keys.find(scope, key);
    if (!rec.fingerprint().equals(fingerprint)) return problem(422, "key-reused");
    if (rec.inProgress())                       return problem(409, "request-in-progress");
    return ResponseEntity.status(rec.status())
        .header("Idempotent-Replayed", "true").body(rec.body());
  }

  Payment payment = payments.charge(req);              // the real work
  keys.complete(scope, key, 201, toJson(payment));
  return ResponseEntity.status(201).body(payment);
}
```

Two details carry most of the weight. The insert before *payments.charge* means a duplicate that arrives halfway through is caught. The *Idempotent-Replayed* header, which Stripe also sends, tells the client that it is looking at a stored answer and not at fresh work.

## 5. Details That Make or Break an Implementation

The basic flow fits on one screen, but production traffic finds the gaps. These four details decide whether the key protects users in practice.

### 5.1. Scope Each Key to Its Owner

Keys must be unique per client or account, not across the whole system. With one global namespace, a customer who guesses or copies another customer’s key could receive that customer’s stored response. Brandur Leach’s article on [Stripe-like idempotency keys](https://brandur.org/idempotency-keys) puts a unique index on the user and the key for this reason. The draft also leaves it to the resource owner to define what unique means.

### 5.2. Store Results Only After the Work Starts

Once a request reaches your business logic, store its result, even when that result is an error. Stripe saves the first result “regardless of whether it succeeds or fails”, and that includes server errors. Failures that happen before the work starts are different. A failed login, a rate limit answer or a validation error should not be stored, so the client can fix the request and send it again with the same key. Stripe describes this split in its [error handling guide](https://docs.stripe.com/error-low-level).

### 5.3. Recover When the Server Crashes Mid-Request

A crash after the insert and before the final save leaves the key stuck in progress. The *locked_at* column gives a way out. After a timeout that is longer than any normal request, let a new attempt take over the key, or run a job that resets stale rows.

Side effects outside your database are harder, such as a call to a card processor. If that downstream service accepts its own idempotency key, pass yours along, so a repeat there is harmless too. Brandur’s article shows a fuller design with recovery points for work that has several steps.

### 5.4. Choose and Publish a Retention Window

A key cannot live forever, because the table would grow without limit. It also cannot vanish after a few seconds, because retries with backoff can take minutes. The draft asks each server to define an expiry policy and publish it. The timeline shows what happens with an example window of 24 hours.

![Timeline of one idempotency key: saved at the first request, completed, replayed on a retry, deleted after 24 hours, then treated as new](../images/b634c94db9-idempotency-key-lifetime.png)

Inside the window a retry is replayed. After the record is deleted, the same key starts a new operation.

The limits from three payment providers show how wide the range is. The figures come from each provider’s own documentation, checked in October 2026.

| Source | Header | Key length | Retention |
| --- | --- | --- | --- |
| [Stripe](https://docs.stripe.com/api/idempotent_requests) | *Idempotency-Key* | Up to 255 characters. | Keys may be removed once they are at least 24 hours old. |
| [Adyen](https://docs.adyen.com/development-resources/api-idempotency) | *Idempotency-Key* | Up to 64 characters. | Valid for 7 to 14 days after the first request. |
| [PayPal](https://developer.paypal.com/api/rest/reference/idempotency/) | *PayPal-Request-Id* | A UUID is recommended to fit the 38-character limit. | Set per API, as stated in each API reference. |
| [IETF draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/) | *Idempotency-Key* | Not fixed. | Defined and published by each server. |

A practical rule follows from this. Make the window longer than the longest retry schedule your clients use, and say in the documentation that a key sent after the window counts as new.

## 6. The Status of the Idempotency-Key Standard

The *Idempotency-Key* header is not an RFC. It is described in an Internet-Draft from the IETF HTTPAPI working group, the group that works on conventions for HTTP APIs. On October 2, 2026, the [datatracker page](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/) listed revision 07 from October 15, 2025 as the latest one. It also marked the draft as expired and archived, with an expiry date of April 18, 2026.

An expired draft is not a rejected idea. Many APIs already use the header, and the working group can still publish a new revision. Treat the draft as a good reference for status codes and wording, but not as a stable standard.

One detail differs between the draft and common practice. The draft defines the value as a Structured Field string, which is written inside double quotes. Structured Fields first came from RFC 8941, which [RFC 9651](https://www.rfc-editor.org/rfc/rfc9651.html) has since replaced. Stripe’s examples send the value without quotes, as the request in section 3 does. Accepting both forms avoids needless errors for your clients.

## 7. When an Idempotency Key Is Not Worth It

A key adds a database write, a lookup and a cleanup job to every protected request. That cost is small next to a double payment, but some requests do not need a key at all.

- Requests that are already idempotent, such as *GET*, *PUT* and *DELETE*, gain nothing. Stripe says a key on *GET* or *DELETE* has no effect.

- A create request can be idempotent by design when the client picks the identifier and sends *PUT /orders/{id}*. A repeat then writes the same resource again.

- Some data has a natural unique value, such as an invoice number from another system. A unique constraint on that value blocks duplicates without a separate key table.

- Some operations do no harm when repeated, such as recording that a user viewed a page. The extra storage may cost more than an occasional duplicate.

Background jobs are a special case. Combine the key with the pattern from [REST API design for long-running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/), so a retry returns the same job and does not start a second one.

## 8. Troubleshooting Duplicates and Key Errors

Most problems with idempotency keys appear in one of two ways: a duplicate slipped through, or a valid retry was refused. The table pairs each symptom with its usual cause.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Customers are still charged twice. | The client creates a new key on each retry. | Create the key once per operation and store it with the operation. |
| Duplicates appear only under load. | The server checks for the key before inserting it, so two requests pass the check. | Insert the key first and let a unique index decide. |
| A retry returns another customer’s data. | Keys are unique across the system, not per client. | Add the client or account to the scope of the key. |
| A retry gets the answer to a different request. | The server does not compare fingerprints. | Store a hash of the request and reject mismatches with HTTP 422. |
| A key stays in progress forever. | The server crashed before saving the result. | Use the lock time to let a later attempt take over. |
| A corrected request is refused. | The server stored a validation error under the key. | Store results only after the business logic starts. |
| Clients see HTTP 500 Internal Server Error on a retry. | The server treats a running duplicate as a failure. | Return HTTP 409 with a short *Retry-After* value. |

## 9. Common Questions About Idempotency Keys

Four questions come up again and again when teams add idempotency keys to an API.

### 9.1. Is Idempotency-Key an Official HTTP Header?

Not yet. It comes from an IETF working group draft that expired in April 2026, as section 6 explains. Stripe, Adyen and many other APIs use it anyway.

### 9.2. Should GET Requests Carry an Idempotency Key?

No. *GET* is already idempotent, so the server can answer repeats without remembering anything.

### 9.3. How Long Should the Server Keep a Key?

Keep it longer than your clients keep retrying. Stripe allows deletion after 24 hours and Adyen keeps keys for 7 to 14 days, so 24 hours is a sensible floor for most APIs.

### 9.4. How Is an Idempotency Key Different from a Request ID?

A request ID for tracing is usually new for every attempt. An idempotency key stays the same across all attempts of one operation. PayPal’s *PayPal-Request-Id* header is an exception, because it works as an idempotency key under another name.

## 10. Conclusion

An idempotency key lets a client retry a *POST* without doing the work twice. The client creates one random key per operation, stores it and sends it on every attempt. The server scopes the key to its owner, inserts it before the work begins, compares fingerprints and replays the stored result for repeats. Publish your retention window and status codes, and check the IETF draft from time to time in case a new revision appears.

Retries are one kind of duplicate. Two users editing the same record at once is a different problem, called a lost update, and our guide to [optimistic concurrency](https://restfulapi.net/optimistic-concurrency-etag-if-match/) shows how to stop it.

## 11. References

The provider limits, status codes and draft dates in this guide come from the pages below.

- [RFC 9110: HTTP Semantics, section 9.2.2 (Idempotent Methods)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

- [RFC 5789: PATCH Method for HTTP](https://www.rfc-editor.org/rfc/rfc5789.html)

- [IETF draft: The Idempotency-Key HTTP Header Field](https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/)

- [RFC 9651: Structured Field Values for HTTP](https://www.rfc-editor.org/rfc/rfc9651.html)

- [RFC 9457, the standard error body format for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [Stripe: Idempotent requests](https://docs.stripe.com/api/idempotent_requests)

- [Stripe: Error handling](https://docs.stripe.com/error-low-level)

- [Stripe: Designing APIs with idempotency](https://stripe.com/blog/idempotency)

- [Brandur Leach: Implementing Stripe-like Idempotency Keys in Postgres](https://brandur.org/idempotency-keys)

- [Adyen: API idempotency](https://docs.adyen.com/development-resources/api-idempotency)

- [PayPal: Idempotency](https://developer.paypal.com/api/rest/reference/idempotency/)

Happy Learning !!
