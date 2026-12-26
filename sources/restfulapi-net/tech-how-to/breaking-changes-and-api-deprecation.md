<!-- 来源: https://restfulapi.net/breaking-changes-and-api-deprecation/ | 分类: Tech – How To | 原站标题: REST API Deprecation: Handling Breaking Changes | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# REST API Deprecation: Handling Breaking Changes

A breaking change is a change to an API that makes a client fail even though nobody touched the client. Removing a field, renaming a parameter or making an optional input required are typical examples. API deprecation is the planned way to retire such old behavior: we announce that something will go away, keep it working for a fixed period, warn clients in every response, and remove it only after they have moved on. Many breaking changes can be avoided altogether by adding the new thing next to the old one instead of changing what already exists.

This guide first sorts common changes into safe and breaking ones and shows how a client can be written so that additions never hurt it. Then we use the expand and contract technique to turn a risky rename into two safe steps.

The second half walks through a real retirement, from the announcement to the final response after removal. It covers the exact formats of the *Deprecation* and *Sunset* headers, how clients can notice them, how long other providers wait, and how a build check can stop a breaking change before release. This topic sits next to [API versioning](https://restfulapi.net/versioning/) and [REST API documentation](https://restfulapi.net/rest-api-documentation/).

## 1. Which Changes Break Clients

The test for a breaking change lives on the client side, not the server side. A change breaks a client when a request that worked yesterday is rejected today, or when a response confuses code that was written correctly. A change can look tiny in a pull request and still break many clients.

### 1.1. Safe and Breaking Changes at a Glance

Large API providers publish lists of what they consider breaking. The [GitHub REST API versioning page](https://docs.github.com/en/rest/about-the-rest-api/api-versions) counts removed operations, removed or renamed fields and parameters, new required parameters, changed types, removed enum values, new validation rules and changed authentication rules as breaking. It counts new operations, optional parameters, new response fields and headers, and new enum values as additive. [Google AIP-180](https://google.aip.dev/180) is stricter and treats a rename as a removal plus an addition. The rows in the next table come from those two sources.

| Change | Breaking? | Why |
| --- | --- | --- |
| Add a new endpoint | No | Existing clients never call it. |
| Add an optional request parameter | No | Clients that leave it out get the old behavior. |
| Add a field to a response | No, for clients that ignore unknown fields | Section 2 shows how clients do that. |
| Add a value to a response enum | Not by the GitHub rules, but strict clients fail | Clients should treat enums as open lists. |
| Remove a field or an endpoint | Yes | Code that reads the field or calls the endpoint stops working. |
| Rename a field, parameter or path | Yes | A rename is a removal plus an addition. |
| Change a field type, for example number to string | Yes | Typed clients and parsers fail, even though the JSON is still valid. |
| Make an optional parameter required | Yes | Requests that were valid yesterday are now rejected. |
| Add a validation rule, such as a shorter maximum length | Yes | Some requests that used to succeed now fail. |
| Change a status code or the error body format | Usually yes | Clients often branch on the status code and parse the error body. |
| Change a default value or the meaning of a field | Yes | The JSON looks the same, but the behavior differs. |

### 1.2. Two Questions for Unclear Cases

Some changes are not in any list. Let us take a common one: a developer renames the response field *total* to *total_amount* because the new name is clearer. The tests pass, because the tests were updated together with the code. A mobile app that still reads *total* now shows an empty price.

When we are unsure about a change, we can ask two questions. Could a request that worked yesterday be rejected today? Could a response surprise a client that follows the documentation? If either answer is yes, we treat the change as breaking and use one of the safe paths from section 3.

## 2. Clients That Survive New Fields

Compatibility is a deal with two sides. The server promises to make only additive changes, which means it adds things but does not remove or change them. The client promises to accept those additions. The client half of the deal is called the [tolerant reader](https://martinfowler.com/bliki/TolerantReader.html) pattern: the client reads only the fields it needs, ignores fields it does not know, and handles enum values it has not seen. The [Zalando RESTful API Guidelines](https://opensource.zalando.com/restful-api-guidelines/) ask both API owners and clients to work this way.

![A server adds a field: a tolerant client ignores it while a strict client fails](../images/c96ad9b86c-tolerant-reader-example.png)

The same additive change is harmless for a tolerant client and fatal for a strict one, so the client code decides whether a new field is safe.

In Java, the Jackson 2.x library decides this behavior for most clients. A plain *ObjectMapper* fails on unknown properties by default. Spring Boot turns that check off in the mapper it configures, so a Spring client is often tolerant without anyone noticing. A client that builds its own mapper should switch it off on purpose, as below.

```text
ObjectMapper mapper = new ObjectMapper()
    .configure(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES, false)
    .configure(DeserializationFeature.READ_UNKNOWN_ENUM_VALUES_USING_DEFAULT_VALUE, true);

enum OrderStatus {
    PLACED, SHIPPED, DELIVERED,
    @JsonEnumDefaultValue UNKNOWN   // any new status lands here
}
```

The second setting maps an enum value the client does not know to *UNKNOWN* instead of throwing an exception. The code can then show a neutral label for that order instead of crashing. We did not execute the snippets in this guide, so please try them in a test project before you copy them.

Client tests matter here too. A test that compares a whole response with a stored copy fails as soon as the server adds a field. A test that checks only the fields the client reads keeps passing. The wrong and the right version look like this.

- Fragile: the test asserts that the response body equals a saved JSON file, so any new field fails the build.

- Tolerant: the test asserts that *id*, *status* and *total* have the expected values and ignores everything else.

- Tolerant: a *switch* on an enum has a default branch that logs the unknown value.

## 3. Expand and Contract: Changing in Two Safe Steps

Many breaking changes can be split into two compatible steps. First we expand the API: we add the new element next to the old one, and both work. Much later we contract it: we remove the old element once nobody uses it any more. Between the two steps, clients move at their own pace.

### 3.1. Renaming a Field Without Breaking Anyone

For the renamed price field, the expand step returns both names in the same response. Old clients keep reading *total*. New clients read *total_amount*, which also carries the currency.

```text
{
  "id": "o-5521",
  "total": 8900,
  "total_amount": { "value": 8900, "currency": "USD" }
}
```

![Four steps for renaming a response field without breaking clients: add, deprecate, measure and remove](../images/9a08f9adbe-rename-field-safely.png)

A rename becomes safe when it turns into four steps: add the new field, deprecate the old one, measure who still reads it, and remove it only after the sunset date.

The cost of this approach is a period in which the server carries both shapes. Responses grow a little, and the server code must fill both fields. That cost is small compared to a broken integration, but it is the reason why the contract step should really happen.

### 3.2. The Same Pattern for Other Changes

Renames are only one case. The table shows the expand step and the later contract step for other common changes.

| We want to | Expand step | Contract step |
| --- | --- | --- |
| Rename a field | Return both names. | Remove the old name. |
| Change the type of a field | Add a new field with the new type. | Remove the old field. |
| Add a required input | Add it as optional, with a safe default value. | Make it required only in a new version, or never. |
| Move an endpoint | Serve both paths, or redirect the old one. | Remove the old path. |
| Replace the error format | Support both formats, chosen by the client through the *Accept* header. | Remove the old format. |

### 3.3. When Only a New Version Helps

Some changes cannot be made compatible at all, for example a new resource model or a new authentication scheme. Those need a new version of the API, as described in [API versioning](https://restfulapi.net/versioning/). Stripe uses a calendar-based scheme. According to its [versioning page](https://docs.stripe.com/api/versioning), it ships monthly versions without breaking changes and two major releases a year that may contain breaking changes. Each account stays pinned to a version until its owner upgrades. Whatever the scheme, the old version still needs the retirement process from the next section.

## 4. Retiring an Operation From Announcement to Removal

Deprecating an operation means declaring that it will be removed later while it keeps working normally for now. It is a promise with a date. The process has five visible steps, and each step gives clients another chance to notice.

![A deprecation timeline: announce, deprecation headers, reminders and removal after the sunset date](../images/1bf7f33590-api-deprecation-timeline.png)

Deprecation is a sequence of signals: an announcement, headers in every response, direct reminders, and only then removal with HTTP 410 Gone.

### 4.1. Choose the Replacement and the Date

Before we tell anyone, we need two facts: what clients should use instead, and the sunset date, the moment after which the old operation may stop working. Then we announce both in every place clients look: the changelog, the documentation, an email to registered developers and the responses themselves. A good announcement has a firm date, the name of the replacement and a migration guide with before and after examples.

### 4.2. Mark It in the OpenAPI Description

OpenAPI has a *deprecated* flag for operations, parameters and schemas. The [OpenAPI Specification 3.2.0](https://spec.openapis.org/oas/v3.2.0.html) says that consumers should refrain from using a deprecated operation. Documentation tools show the flag as a warning, and many code generators add a deprecation annotation to the generated client method.

```text
/orders/{id}:
  get:
    operationId: getOrder
    deprecated: true
    description: >
      Deprecated. Use /v2/orders/{id}. Removal date: 2027-06-30.
```

### 4.3. Send Deprecation and Sunset Headers

Two response headers carry the warning inside the HTTP traffic itself. The *Deprecation* header, defined in [RFC 9745](https://www.rfc-editor.org/rfc/rfc9745.html) in March 2025, says that a resource is deprecated or will be deprecated at a given time. The *Sunset* header, defined in [RFC 8594](https://www.rfc-editor.org/rfc/rfc8594.html) in 2019, says when the resource will probably stop responding. A *Link* header can point to a page about the change and to the replacement.

```text
HTTP/1.1 200 OK
Content-Type: application/json
Deprecation: @1798761599
Sunset: Wed, 30 Jun 2027 23:59:59 GMT
Link: <https://api.example.com/docs/deprecations/orders-v1>; rel="deprecation"; type="text/html",
      <https://api.example.com/v2/orders>; rel="successor-version"
```

The two headers use different date formats, which trips up many teams. *Deprecation* is a Structured Field date, defined in [RFC 9651](https://www.rfc-editor.org/rfc/rfc9651.html): an at sign followed by the number of seconds since January 1, 1970 UTC. *Sunset* is a classic HTTP date, the same format as the *Date* header.

![An annotated response with Deprecation, Sunset and two Link headers, with the date format of each explained](../images/2be91612f2-deprecation-headers-annotated.png)

Deprecation uses an at sign and a Unix timestamp, Sunset uses an HTTP date, and the two Link headers point to the migration guide and the replacement.

| Header | Value format | What it tells the client |
| --- | --- | --- |
| *Deprecation* | *@1798761599*, seconds since 1970 UTC (here December 31, 2026, 23:59:59 UTC) | From this moment the resource is deprecated. |
| *Sunset* | *Wed, 30 Jun 2027 23:59:59 GMT*, an HTTP date | Around this moment the resource will likely stop responding. |
| *Link* with *rel=”deprecation”* | A URL | A page for people about the deprecation. |
| *Link* with *rel=”sunset”* | A URL | A page about the general sunset policy. |
| *Link* with *rel=”successor-version”* | A URL | The resource that replaces this one. |

RFC 9745 adds two rules. The sunset time must not be earlier than the deprecation time. And once the deprecation date is in the past, clients must no longer assume the resource behaves as it did before. RFC 8594 calls the sunset time a hint: the resource may disappear earlier or keep working longer.

Some providers still send *Deprecation* as an HTTP date or as *true*, which were forms from earlier drafts of the standard. The GitHub documentation, for example, describes an HTTP date for this header. A client that parses these headers should accept those older forms and log them instead of failing.

### 4.4. Measure Who Still Calls It

Before anything is removed, we need to know who still uses the old operation. The API should record the client id, the operation and the version for each call, as described in [logging and auditing](https://restfulapi.net/logging-and-auditing-in-rest-apis/) and [API monitoring and analytics](https://restfulapi.net/api-monitoring-and-analytics/). A weekly report of remaining callers turns the deprecation from a hope into a checklist.

The Zalando guidelines ask API owners to get the agreement of clients before shutting an operation down and to watch its usage until the sunset date. If an important client still depends on the old path a few weeks before the date, the honest choices are to move the date or to help that client migrate.

### 4.5. Answer HTTP 410 After the Sunset Date

After removal, the old path should not answer [HTTP 404 Not Found](https://restfulapi.net/http-status-404-not-found/). That code looks like a typo in the URL, and developers waste time searching for it. HTTP 410 Gone says that the resource existed and was removed on purpose. GitHub answers HTTP 410 for API versions it no longer supports. The body can be a [Problem Details](https://restfulapi.net/rest-api-error-handling/) document that names the replacement.

```text
HTTP/1.1 410 Gone
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/operation-removed",
  "title": "This operation was removed",
  "status": 410,
  "detail": "GET /v1/orders/{id} was removed on 2027-06-30. Use GET /v2/orders/{id}."
}
```

RFC 8594 also mentions redirects. If the new operation accepts the same request and returns a compatible answer, a redirect to it can be kinder than HTTP 410 Gone. If the shapes differ, a redirect only moves the failure somewhere harder to debug.

## 5. Noticing Deprecation Signals in Client Code

Headers help only if someone reads them. Most clients ignore unknown headers, so a team can receive warnings for months and still be surprised on the sunset date. A small wrapper around the HTTP client can log every deprecated call, and a dashboard or alert can collect those logs.

```text
async function callApi(url, options) {
  const response = await fetch(url, options);
  const deprecation = response.headers.get('Deprecation');
  if (deprecation) {
    const sunset = response.headers.get('Sunset') || 'no sunset date given';
    console.warn('Deprecated API call:', url, 'deprecation:', deprecation, 'sunset:', sunset);
  }
  return response;
}
```

Browser code has one extra hurdle. When a page calls an API on another origin, JavaScript can read only a small set of safe response headers. The server must list *Deprecation*, *Sunset* and *Link* in the [Access-Control-Expose-Headers](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Access-Control-Expose-Headers) header, or the wrapper above sees nothing.

## 6. How Long a Deprecation Period Should Last

No standard fixes the length of a deprecation period, and published practices differ a lot. The table lists what some well-known providers state in their own documentation.

| Provider | Published practice |
| --- | --- |
| [GitHub REST API](https://docs.github.com/en/rest/about-the-rest-api/api-versions) | The previous version stays supported for at least 24 months after a new version is released. |
| [Stripe](https://docs.stripe.com/upgrades) | Accounts stay pinned to their version, so the account owner decides when to upgrade. |
| Microsoft Azure REST API Guidelines | A preview version may be retired after customers get at least 90 days to upgrade. |
| [Google AIP-180](https://google.aip.dev/180) | Defines what is compatible, but sets no fixed timeline. |

The right period depends on who the clients are. A public API used by mobile apps needs many months, because app users update slowly and old app versions keep calling the API. An internal API used by three teams may need only a few weeks. Either way, the policy belongs in the documentation before the first deprecation happens, so that clients know the rules in advance.

## 7. Catching Breaking Changes in the Build

Code reviews miss small breaking changes, especially in large OpenAPI files. A diff tool compares the new API description with the last released one and lists every breaking change. [oasdiff](https://www.oasdiff.com/) is one such open-source tool, and its *–fail-on ERR* flag makes the command exit with an error when it finds a breaking change.

```text
# compare the released description with the one in this pull request
oasdiff breaking --fail-on ERR released/openapi.yaml openapi.yaml
```

Run as a step in continuous integration, the automatic build that runs on every change, this check fails the pull request unless someone approves the change on purpose. Its limit is that it sees only the description, not how clients really use the API. Consumer-driven contract tests fill that gap: each client records what it expects, and the provider build checks that those expectations still hold. Our guide to [contract testing with Pact](https://restfulapi.net/contract-testing-rest-apis-with-pact/) shows the setup, and [REST API testing](https://restfulapi.net/rest-api-testing/) covers the other kinds of tests.

## 8. Troubleshooting Deprecation Problems

Most deprecation failures come from a handful of repeated mistakes. Each item names the symptom and the fix.

- Clients are surprised on the sunset date. The change was announced only in the changelog, so send emails, add headers and contact the remaining callers directly.

- A client crashes on a new enum value. The client treats the enum as a closed list, so add a default branch and document that new values may appear.

- Developers report a bug after removal. The old path returns HTTP 404, so return HTTP 410 Gone with a link to the replacement.

- Header parsers reject the dates. *Sunset* was sent in ISO format or *Deprecation* as an HTTP date, so follow the formats in section 4.3.

- Browser code never sees the headers. The server does not expose them for cross-origin calls, so add them to *Access-Control-Expose-Headers*.

- The sunset date keeps moving. Nobody measured usage before choosing it, so pick the date only after looking at per-client call counts.

- Deprecated operations pile up for years. Nothing is ever removed, yet each old path still needs security fixes, so treat the contract step as real work with an owner.

## 9. Common Questions About Retiring APIs

These questions come up often when teams plan their first deprecation.

### 9.1. What Is the Difference Between Deprecation and Sunset?

Deprecation means the resource should no longer be used, but it still works. Sunset is the moment it is expected to stop working. A resource is deprecated first and sunset later, which is why RFC 9745 forbids a sunset time earlier than the deprecation time.

### 9.2. Is Adding a New Field a Breaking Change?

Not for clients that follow the tolerant reader pattern, and most API guidelines treat it as additive. It does break clients that reject unknown properties, so the API documentation should say clearly that new fields can appear at any time.

### 9.3. Do We Need a New API Version for Every Breaking Change?

No. Many changes can go through expand and contract inside the same version, as long as clients get a deprecation period. A new version is the right tool when many breaking changes come together or when the change cannot be split into compatible steps.

## 10. Conclusion

Breaking changes are cheaper to avoid than to manage. Add new fields next to old ones, build clients that ignore unknown fields, and catch breaking changes in the build. When something must go, announce it, send *Deprecation* and *Sunset* headers for a fixed period, and remove it only after clients have moved.

## 11. References

These are the standards and provider documents this guide relies on.

- [RFC 9745: The Deprecation HTTP Response Header Field](https://www.rfc-editor.org/rfc/rfc9745.html)

- [RFC 8594: The Sunset HTTP Header Field](https://www.rfc-editor.org/rfc/rfc8594.html)

- [RFC 9651: Structured Field Values for HTTP](https://www.rfc-editor.org/rfc/rfc9651.html)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [IANA Link Relations registry](https://www.iana.org/assignments/link-relations/link-relations.xhtml)

- [OpenAPI Specification 3.2.0](https://spec.openapis.org/oas/v3.2.0.html)

- [Google AIP-180: Backwards compatibility](https://google.aip.dev/180)

- [GitHub REST API: API versions](https://docs.github.com/en/rest/about-the-rest-api/api-versions)

- [Stripe: API versioning](https://docs.stripe.com/api/versioning) and [Stripe: Upgrades](https://docs.stripe.com/upgrades)

- [Zalando RESTful API Guidelines](https://opensource.zalando.com/restful-api-guidelines/)

- [Martin Fowler: Tolerant Reader](https://martinfowler.com/bliki/TolerantReader.html)

- [oasdiff](https://www.oasdiff.com/)

Happy Learning !!
