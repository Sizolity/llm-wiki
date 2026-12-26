<!-- 来源: https://restfulapi.net/owasp-api-security-top-10-for-rest-apis/ | 分类: Guides | 原站标题: OWASP API Security: Top 10 Risks in 2026 | 发布: 2026-09-30 | 更新: 2026-10-02 -->

# OWASP API Security: Top 10 Risks in 2026

The OWASP API Security Top 10 is a list of the ten most serious security risks in web APIs, published by OWASP (the Open Worldwide Application Security Project), a nonprofit community that writes free security guidance. It matters because most API attacks do not need clever tricks. They use an API exactly as it was built, but with a different id, an extra field or a few thousand more requests. The main defense is to check, on every request, who is calling, which object and which fields they touch, and how much they consume.

In this article, we go through all ten risks of the current 2023 edition. For each one, we look at a REST request that shows the problem, the reason it happens, and the fix. We also cover what changed since 2019, why injection is missing from the list, and how to test an API against each risk.

Many fixes point to topics we cover in more depth elsewhere, such as [REST API authentication](https://restfulapi.net/rest-api-authentication/), [API throttling](https://restfulapi.net/rest-api-throttling/) and [security headers](https://restfulapi.net/security-headers-in-rest-apis/). The code snippets here are short sketches that we have not executed, so check them against your own framework before you copy them.

## 1. Which Edition Is Current

The 2023 edition is still the current one. When we checked the [OWASP API Security Project](https://owasp.org/API-Security/) site on October 2, 2026, it listed only two editions: 2019 and 2023. If a newer edition appears, the numbering below may change, so a quick look at the project page is worth it before you quote an item number in a report.

People often confuse this list with the [OWASP Top 10:2025](https://owasp.org/Top10/2025/). That is a different document about web applications in general, with items such as A01 Broken Access Control and A05 Injection. The API list is narrower. It focuses on problems that show up because APIs expose objects, ids and business functions directly to clients.

The 2023 edition also changed a lot compared with 2019. According to the [release notes](https://owasp.org/API-Security/editions/2023/en/0x04-release-notes/), two older items were merged into one, three risks are new, and two items were removed as separate entries. The release notes also say that nobody contributed data to the public call for data, so the team built the list from expert experience and community review instead.

![The 2019 OWASP API Security Top 10 items mapped to the 2023 items, showing merged, new and dropped risks](../images/c3ceb6c279-owasp-api-top-10-2019-vs-2023.png)

Two 2019 items merged into API3, injection and logging left the list, and three risks are new in 2023.

## 2. The Ten Risks on One Page

Each risk has an id from API1 to API10 and its own page on the OWASP site. The order follows the OWASP team’s own judgment, but we should not read it as a strict ranking. A risk lower down can still be the most dangerous one for a given API.

| ID | Risk | The problem in one sentence |
| --- | --- | --- |
| API1 | [Broken Object Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/) | The API returns or changes an object by its id without checking that the caller may access that object. |
| API2 | [Broken Authentication](https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/) | Weak login, token or password reset flows let an attacker take over accounts. |
| API3 | [Broken Object Property Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa3-broken-object-property-level-authorization/) | The API shows or accepts fields that the caller should not read or write. |
| API4 | [Unrestricted Resource Consumption](https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/) | Missing limits on size, rate or cost let one caller exhaust the system or run up bills. |
| API5 | [Broken Function Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa5-broken-function-level-authorization/) | Ordinary users can call functions meant for administrators. |
| API6 | [Unrestricted Access to Sensitive Business Flows](https://owasp.org/API-Security/editions/2023/en/0xa6-unrestricted-access-to-sensitive-business-flows/) | A normal flow, such as buying or signing up, can be automated in a way that hurts the business. |
| API7 | [Server Side Request Forgery](https://owasp.org/API-Security/editions/2023/en/0xa7-server-side-request-forgery/) | The API fetches a URL from the client without checking where it points. |
| API8 | [Security Misconfiguration](https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/) | Insecure defaults, missing hardening or chatty error messages exist somewhere in the stack. |
| API9 | [Improper Inventory Management](https://owasp.org/API-Security/editions/2023/en/0xa9-improper-inventory-management/) | Old, beta or forgotten API versions and hosts run without the same protection. |
| API10 | [Unsafe Consumption of APIs](https://owasp.org/API-Security/editions/2023/en/0xaa-unsafe-consumption-of-apis/) | The API trusts data from third-party APIs more than data from its own users. |

It helps to group the ten risks by the question they answer. Three are about permissions, one is about identity, two are about limits, two are about calls between servers, and two are about how the API is run.

![The ten OWASP API Security risks grouped into authorization, authentication, resource limits, outbound requests and configuration](../images/05963612c8-owasp-api-top-10-groups.png)

Half of the list is about permissions and limits, so most fixes live in our own endpoint code.

## 3. Permission Checks on Objects, Fields and Functions

Three risks on the list are authorization failures. Authentication answers the question “who is calling?”. Authorization answers a second question: “may this caller do this action on this thing?”. Many APIs answer the first question well, with a valid token, and then forget the second one.

### 3.1. API1: Changing an Id to Read Someone Else’s Data

Broken Object Level Authorization, often shortened to BOLA, is the risk at the top of the list. REST APIs put object ids in URLs and request bodies, so an attacker only has to try other ids. Let’s take an online shop. Anna logs in and requests her order at */orders/1001*. She changes the id to 1002, and the server returns another customer’s order.

The server did check that her token was valid. What it never checked was whether order 1002 belongs to Anna. The request below shows the leak.

```text
GET /orders/1002 HTTP/1.1
Authorization: Bearer <token of user 17>

HTTP/1.1 200 OK
{ "id": 1002, "owner": 18, "items": [ ... ] }      <- order of another user
```

![Four steps showing a user changing an order id to read another users order, and the ownership check that stops it](../images/b518a1c6b7-broken-object-level-authorization.png)

A valid token proves who is calling, not which orders that person owns.

The fix is to look up the object together with its owner, so the query itself enforces the rule. If the order does not belong to the caller, the API returns HTTP 404. That answer also hides whether the order exists at all, which is often better than HTTP 403.

```text
@GetMapping("/orders/{id}")
Order get(@PathVariable UUID id, Principal user) {
  return orders.findByIdAndOwner(id, user.getName())
               .orElseThrow(() -> new NotFoundException());
}
```

Random ids such as UUIDs make guessing harder, but they are not a fix. Ids leak through logs, shared links and other responses. The ownership check is what protects the data.

### 3.2. API3: Fields the Caller Should Not See or Set

Broken Object Property Level Authorization works one level deeper, at the fields of an object. It merges two 2019 items. Excessive data exposure means a response contains fields the caller does not need, such as a password hash or an internal note. Mass assignment means the server copies every field from a request onto an internal object without a filter.

Take a profile endpoint that accepts a *PATCH* request to change a name, which is the classic setting for mass assignment. An attacker adds a *role* field to the same body. If the server copies all fields onto the user entity, the attacker is now an administrator.

```text
PATCH /users/17 HTTP/1.1
Content-Type: application/json

{ "name": "Anna", "role": "admin" }
```

![Mass assignment on writes and excessive data exposure on reads, with the fix for each](../images/f416fe7455-broken-object-property-level-authorization.png)

Separate input and output classes decide which fields may come in and which may go out.

The fix is to use explicit classes on both sides. An input class lists only the fields a caller may set. An output class lists only the fields a caller may see. The server never returns database entities directly.

```text
// Input: the only fields a user may change
public record ProfileUpdate(String name, String email) {}

// Output: the only fields a user may see
public record ProfileView(UUID id, String name, String email) {}
```

In Spring Boot, the setting *spring.jackson.deserialization.fail-on-unknown-properties=true* makes the server reject a body with unknown fields such as *role*, instead of silently ignoring them. For partial updates, our guide to [JSON Patch and JSON Merge Patch](https://restfulapi.net/patch-json-patch-vs-json-merge-patch/) shows how to allow only certain paths. The OWASP [Mass Assignment Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Mass_Assignment_Cheat_Sheet.html) lists the matching options for other frameworks.

### 3.3. API5: Admin Functions Open to Normal Users

Broken Function Level Authorization is about whole operations, not single records. In the OWASP example, a user sees that *GET /api/invites/{guid}* exists. They try *POST /api/invites/new* with a body that sets the role to admin. Nothing checks whether this caller may create invites, so the request succeeds.

A hidden URL is not protection. Attackers read JavaScript bundles, mobile apps and API documentation to find endpoints the front end never calls. Every route needs an explicit rule, and admin routes deserve their own review. In Spring Security, the rules can sit in one place, as in this sketch.

```text
http.authorizeHttpRequests(auth -> auth
    .requestMatchers("/api/admin/**").hasRole("ADMIN")
    .requestMatchers(HttpMethod.POST, "/api/invites/**").hasRole("ADMIN")
    .anyRequest().authenticated());
```

URL patterns alone are fragile, because a new admin endpoint outside */api/admin* slips through. Many teams therefore add a permission check on each method as well. The three permission questions fit in one small table.

| Question for each request | Risk it catches |
| --- | --- |
| May this caller see or change this particular object? | API1 |
| May this caller read or write this particular field? | API3 |
| May this caller use this function at all? | API5 |

## 4. API2: Weak Login and Token Handling

Login, password reset and token endpoints are the front door of an API. An attack that succeeds there gives the attacker a real user identity, and every later check then trusts them. Typical weaknesses are unlimited login attempts, tokens that never expire, tokens accepted without checking their signature, and reset codes with only four or six digits.

These endpoints need stricter rules than the rest of the API. The main measures are listed below, and the [REST API authentication](https://restfulapi.net/rest-api-authentication/) guide explains the mechanisms behind them.

- Limit login and reset attempts per account and per IP address, and slow down or lock after repeated failures.

- Check the signature, the issuer, the audience and the expiry time of every token, and reject tokens signed with the *none* algorithm.

- Ask for the current password or a second factor before sensitive changes, such as a new email address.

- Use a well-tested library or identity provider instead of writing token code yourself.

Batching adds a twist. A single HTTP request can carry many login attempts, for example a GraphQL batch with hundreds of login mutations, which is the OWASP example for this risk. Each item in a batch must count against the limit. Our guide to [bulk and batch operations](https://restfulapi.net/bulk-and-batch-operations-in-rest-apis/) covers this in more detail.

## 5. Limits on Cost and Automated Abuse

Two risks are about volume rather than permission. The caller is allowed to make each request. The harm comes from how many requests they make, or how large they are.

### 5.1. API4: No Cap on Size, Rate or Spend

Every request costs CPU time, memory and bandwidth, and some cost real money. The OWASP page describes a forgot-password endpoint that sends an SMS, which the provider charges per message. A script that calls it in a loop turns a small fee into a large bill. The API is working correctly, and that is the problem.

- Limit the request rate per token, user and IP address, and answer with HTTP 429 and a *Retry-After* header when a client goes over the limit.

- Set a maximum page size, body size, array length and string length, so no single request can be arbitrarily large.

- Put tighter limits on expensive work such as exports, full-text search and file processing.

- Set spending limits and alerts with paid providers, such as SMS and email services.

The articles on [API throttling](https://restfulapi.net/rest-api-throttling/) and [handling large payloads](https://restfulapi.net/handling-large-payloads-in-rest-apis/) show how to choose and enforce these limits.

### 5.2. API6: Business Flows That Bots Can Exploit

In this risk, nothing in the code is broken. A ticket shop sells a limited number of concert seats, and bots buy all of them in seconds. A sign-up bonus attracts scripts that create thousands of fake accounts. Each single request looks normal, so plain rate limits often do not help.

The defense starts with a business question: which flows would hurt us if someone automated them? For those flows, we add friction that bothers bots more than people. Examples are per-account purchase limits, device checks, CAPTCHAs, and detection of request timing that no human could produce. Each measure costs some convenience for real users, so we apply them only where the business risk is real.

## 6. Requests Between Servers

Two risks involve our server talking to other servers. In the first, an attacker controls where our server sends a request. In the second, our server trusts the answers it gets back.

### 6.1. API7: Server Side Request Forgery

Server Side Request Forgery, or SSRF, happens when an API fetches a URL that the client supplied. Webhooks, link previews, image imports and file downloads all work this way. If the server fetches any URL it receives, an attacker can aim it at places the client could never reach, such as internal admin tools or a cloud metadata service.

Let’s take a webhook feature. An attacker registers *http://169.254.169.254/latest/meta-data/* as the webhook URL. That address belongs to the cloud provider’s metadata service, which is only reachable from inside the server. The server sends a test call, the answer can contain cloud credentials, and the API shows the answer to the attacker.

![Four steps of a server side request forgery through a webhook URL and the allow-list fix](../images/61325f7816-server-side-request-forgery.png)

The server can reach addresses the attacker cannot, so every outgoing URL needs a check.

A first check rejects host names that resolve to private or local addresses. The Java sketch below covers the common IPv4 cases.

```text
InetAddress addr = InetAddress.getByName(url.getHost());
if (addr.isLoopbackAddress() || addr.isSiteLocalAddress()
        || addr.isLinkLocalAddress() || addr.isAnyLocalAddress()) {
    throw new BadRequestException("Target address not allowed");
}
```

This check alone is not enough. A host name can resolve to a public address during the check and to a private one a moment later, a trick called DNS rebinding. IPv6 unique local addresses also pass these methods. So the check is one layer among several.

- Allow only the schemes, hosts and ports the feature needs, and reject everything else.

- Connect to the exact address you checked, and repeat the check after every redirect, or do not follow redirects at all.

- Run the component that fetches URLs in a network segment that cannot reach internal services.

- Never return the raw body of the fetched URL to the caller.

The OWASP [SSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html) goes deeper into each layer.

### 6.2. API10: Trusting Third-Party APIs Too Much

This risk is the mirror image of SSRF. Our API calls a partner API, such as a payment or address service, and treats the reply as safe. If that partner is hacked, or a redirect sends our request somewhere else, bad data flows straight into our database. Attackers sometimes target the weaker partner on purpose, because it is the easier way in.

We should treat third-party data like user input. That means validating and cleaning it, calling partners only over TLS, setting timeouts and size limits, and not following redirects blindly. Data stored from a partner still needs escaping before we put it into SQL or HTML.

## 7. Unsafe Defaults and Forgotten Endpoints

The last two risks are about how the API is deployed and run. The code can be fine while the setup around it leaks.

### 7.1. API8: Security Misconfiguration

Misconfiguration can happen at any layer, from the web server to the cloud account. Common cases are missing TLS, error pages with stack traces, a CORS policy that allows every origin, missing security headers, default passwords and unpatched libraries. The OWASP page mentions a flaw in a logging library that attackers triggered through a request header, and missing *Cache-Control* headers that let private data end up in a shared cache.

- Start every new service from a hardened template, and check the settings automatically in the build pipeline.

- Accept only the methods and media types each endpoint needs, and answer others with HTTP 405 or HTTP 415.

- Use a strict [CORS](https://restfulapi.net/cors-explained/) policy that lists the allowed origins.

- Send the right response headers, as described in [security headers in REST APIs](https://restfulapi.net/security-headers-in-rest-apis/).

- Return errors in a fixed format without internal details, as shown in [REST API error handling](https://restfulapi.net/rest-api-error-handling/).

### 7.2. API9: Old Versions and Hosts Nobody Tracks

Teams protect the API they know about. Attackers look for the one the team forgot. An old */v1* that still runs, a beta host without rate limits, or a test server with a copy of real data are typical finds. The OWASP example describes a beta host where password reset tokens had no attempt limit, so attackers could guess them.

The fix is an inventory: a current list of every host, version, environment and partner integration, with an owner for each. All versions get the same protections, and old ones are retired on a schedule. Our guides to [versioning](https://restfulapi.net/versioning/) and [breaking changes and deprecation](https://restfulapi.net/breaking-changes-and-api-deprecation/) cover how to retire a version without breaking clients.

## 8. What Happened to Injection and Logging

Readers who know the 2019 list often ask where injection went. It was API8 in 2019 and has no entry of its own in 2023. That does not mean SQL injection stopped mattering for APIs. The general [OWASP Top 10:2025](https://owasp.org/Top10/2025/) still lists it as A05 Injection, and APIs need the same defenses: parameterized queries, input validation and output encoding.

Insufficient logging and monitoring was API10 in 2019 and was also dropped as a separate item. Logs are still how we notice most of the attacks in this article, such as many failed logins, one user requesting hundreds of different order ids, or a burst of new webhook URLs. The API should record who did what, to which object, with what result, and alert on unusual patterns. See [logging and auditing in REST APIs](https://restfulapi.net/logging-and-auditing-in-rest-apis/) for the details.

## 9. Turning the List into Tests

A list on a wiki page does not stop attacks. Tests that run on every build do. Most of the ten risks translate into simple automated checks with two or more test users, which our guide to [REST API testing](https://restfulapi.net/rest-api-testing/) shows how to set up. The table pairs each risk with one check that proves the protection works.

| Risk | Check that should pass |
| --- | --- |
| API1 | User B requests an object that belongs to user A and gets HTTP 404 or HTTP 403. |
| API2 | The eleventh failed login in a minute is blocked, and an expired or unsigned token is rejected. |
| API3 | A body with an extra *role* field is rejected, and no response contains internal fields. |
| API4 | A request over the page size or body size limit fails, and a burst of calls receives HTTP 429. |
| API5 | A normal user calling each admin endpoint gets HTTP 403. |
| API6 | The purchase or sign-up flow enforces its per-account limit. |
| API7 | A webhook URL pointing at a private or metadata address is refused. |
| API8 | Error responses contain no stack traces, and unused methods return HTTP 405. |
| API9 | Every host and version in the inventory answers the same security tests. |
| API10 | A malformed reply from a mocked partner API is rejected, not stored. |

The numbers in the table, such as the eleventh failed login, are examples. Each team sets its own thresholds. The point is that every row becomes a test that fails loudly when someone removes a check by accident.

## 10. Frequently Asked Questions

These are the questions people search for most often about this list, with short answers.

### 10.1. Is the 2023 OWASP API Security Top 10 still current in 2026?

Yes. On October 2, 2026, the OWASP API Security Project still listed 2023 as its latest edition. Articles that title a list “API Top 10 2025” or “2026” usually mean the general web Top 10:2025, or they repeat the 2023 API list under a new date.

### 10.2. What is the difference between the OWASP Top 10 and the API Security Top 10?

The OWASP Top 10 covers web applications in general and was last updated in 2025. The API Security Top 10 covers risks specific to APIs, such as object level authorization and unsafe use of third-party APIs. An API team should read both, because an API is also a web application.

### 10.3. What is BOLA in API security?

BOLA stands for Broken Object Level Authorization, item API1. It means the API lets a caller read or change an object, such as an order or an invoice, by its id without checking that this caller may access it. The older name for the same problem is IDOR, insecure direct object reference.

## 11. Conclusion

The OWASP API Security Top 10 works best as a set of questions for every endpoint. May this caller touch this object, this field and this function? How sure are we about who is calling? How much can one caller consume, and which flows would hurt if automated? Which URLs does our server fetch, and whose data does it trust? Which hosts and versions are running, and how are they configured? If we answer these questions with tests and repeat them when the API changes, we cover the risks that cause most real API breaches.

## 12. References

These are the official OWASP pages we used for this article.

- [OWASP API Security Project](https://owasp.org/API-Security/)

- [OWASP Top 10 API Security Risks 2023](https://owasp.org/API-Security/editions/2023/en/0x11-t10/)

- [OWASP API Security 2023 release notes](https://owasp.org/API-Security/editions/2023/en/0x04-release-notes/)

- [API1: Broken Object Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/)

- [API2: Broken Authentication](https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/)

- [API3: Broken Object Property Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa3-broken-object-property-level-authorization/)

- [API4: Unrestricted Resource Consumption](https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/)

- [API5: Broken Function Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa5-broken-function-level-authorization/)

- [API6: Unrestricted Access to Sensitive Business Flows](https://owasp.org/API-Security/editions/2023/en/0xa6-unrestricted-access-to-sensitive-business-flows/)

- [API7: Server Side Request Forgery](https://owasp.org/API-Security/editions/2023/en/0xa7-server-side-request-forgery/)

- [API8: Security Misconfiguration](https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/)

- [API9: Improper Inventory Management](https://owasp.org/API-Security/editions/2023/en/0xa9-improper-inventory-management/)

- [API10: Unsafe Consumption of APIs](https://owasp.org/API-Security/editions/2023/en/0xaa-unsafe-consumption-of-apis/)

- [OWASP Top 10:2025](https://owasp.org/Top10/2025/)

- [OWASP REST Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html)

- [OWASP SSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)

- [OWASP Mass Assignment Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Mass_Assignment_Cheat_Sheet.html)

Happy Learning !!
