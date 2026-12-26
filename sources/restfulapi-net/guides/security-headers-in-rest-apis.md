<!-- 来源: https://restfulapi.net/security-headers-in-rest-apis/ | 分类: Guides | 原站标题: Security Headers in REST APIs: What to Send and How to Test | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# Security Headers in REST APIs: What to Send and How to Test

Security headers are HTTP response headers that tell the client, usually a browser, how to handle a response safely: use HTTPS only, trust the declared content type, keep private data out of caches, and never show the response inside a frame. A JSON API needs a short set of them, because browser code calls APIs too, and the browser is where most of these risks live. The core set is *Strict-Transport-Security*, *X-Content-Type-Options: nosniff*, a correct *Content-Type*, *Cache-Control: no-store* on private data and a two-directive *Content-Security-Policy*, sent on every response, including errors.

This article goes through each header with the value a JSON API should send and the mistake it prevents. It also points out which popular headers only matter for HTML pages, so we can leave them out.

After the headers themselves, we configure them in Spring Security, Nginx and Express, check them with curl and an automated test, and fix the usual reasons a header goes missing. Authentication is a separate topic, covered in [REST API authentication](https://restfulapi.net/rest-api-authentication/), and the wider picture is in [REST API security essentials](https://restfulapi.net/security-essentials/).

## 1. Why a JSON API Still Needs Them

The server only sends these headers. The client decides whether to obey them, and mobile apps and backend services ignore most of them. Browsers do obey them, and browsers call APIs all the time, either from a front end or when someone opens an API URL directly. Without the headers, a browser may make four kinds of mistakes.

- It may guess that a response is HTML and run a script that an attacker placed inside it.

- It may keep a response with a token in its cache, where the next person on a shared computer can find it.

- It may display the response inside a hidden frame on another site.

- It may send its first request over plain HTTP because the user typed the address without *https://*.

![A list of six security headers a REST API sends on every response and the risk each one reduces](../images/67c3218a61-security-headers-for-rest-api-responses.png)

Six headers cover the main browser risks, and error responses need them as much as successful ones.

### 1.1. API Headers vs Web Page Headers

Many header guides are written for websites, and about half of their list does nothing for JSON. The split below shows which headers a JSON API needs and which only matter when a browser renders a page.

| Header | JSON API | HTML page | Why |
| --- | --- | --- | --- |
| *Strict-Transport-Security* | Yes | Yes | Every browser that calls the API benefits. |
| *X-Content-Type-Options* | Yes | Yes | It stops the browser from guessing the type. |
| *Content-Type* | Yes | Yes | Each response, errors included, needs the correct type. |
| *Cache-Control* | Yes, for private data | Depends | It keeps tokens and personal data out of caches. |
| *Content-Security-Policy* with *frame-ancestors* | Yes | Yes | One short policy is enough for JSON. |
| A full *Content-Security-Policy* with *script-src* | No | Yes | A JSON response loads nothing. |
| *X-Frame-Options* | Optional | Yes | It is a fallback for old browsers. |
| *Referrer-Policy*, *Cross-Origin-Resource-Policy* | Optional | Optional | They are cheap extras. |
| *Permissions-Policy*, *Cross-Origin-Opener-Policy*, *Cross-Origin-Embedder-Policy* | No | Sometimes | They protect documents and browser features, not data. |
| *X-XSS-Protection* | No, send 0 or omit it | No | It is deprecated and can create new holes. |

### 1.2. Five Terms to Know

A few attack names come up again in later sections, so we define them once in plain words.

| Term | Meaning |
| --- | --- |
| MIME sniffing | The browser looks at the bytes of a response and picks a type itself, ignoring the *Content-Type* header. |
| [Clickjacking](https://developer.mozilla.org/en-US/docs/Web/Security/Attacks/Clickjacking) | Another site shows our page in a hidden frame and tricks a user into clicking it. |
| Downgrade attack | An attacker pushes a client from HTTPS back to HTTP so traffic can be read or changed. |
| Shared cache | A cache used by many people, such as a company proxy or a CDN. |
| Fingerprinting | Learning which server software and version we run from the headers we send. |

## 2. The Baseline Set for Every Response

The table lists the set we recommend for a JSON API, with a priority. A small team can do the five “Must” rows first and add the rest later. The values follow the [OWASP REST Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html) and the [OWASP HTTP Headers Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/HTTP_Headers_Cheat_Sheet.html), which change as browsers change.

| Header | Value | Effect | Priority |
| --- | --- | --- | --- |
| *Strict-Transport-Security* | *max-age=31536000; includeSubDomains* | Browsers use HTTPS only for this host. | Must |
| *X-Content-Type-Options* | *nosniff* | The browser does not guess the type. | Must |
| *Content-Type* | *application/json* | The client knows what it received. | Must |
| *Cache-Control* | *no-store* on private responses | No cache keeps private data. | Must |
| *Content-Security-Policy* | *default-src ‘none’; frame-ancestors ‘none’* | No framing and no loading from the response. | Must |
| *X-Frame-Options* | *DENY* | Framing is blocked in old browsers. | Optional |
| *Referrer-Policy* | *no-referrer* | No URL leaks to other sites. | Optional |
| *Cross-Origin-Resource-Policy* | *same-origin* | Other sites cannot embed the response. | Optional |
| *Server*, *X-Powered-By* | Removed | Attackers learn less about our stack. | Optional |
| *X-XSS-Protection* | Omitted, or *0* | The retired filter stays off. | Never send 1 |

In the raw response from our example device API, every header of the set is present. HTTP/2 writes header names in lowercase, so they appear that way.

```text
HTTP/2 200
content-type: application/json
strict-transport-security: max-age=31536000; includeSubDomains
x-content-type-options: nosniff
cache-control: no-store
content-security-policy: default-src 'none'; frame-ancestors 'none'
x-frame-options: DENY
referrer-policy: no-referrer
cross-origin-resource-policy: same-origin

{"id":"d-1001","name":"Boiler sensor"}
```

## 3. Strict-Transport-Security: HTTPS Only

[Strict-Transport-Security](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Strict-Transport-Security), or HSTS, is defined in [RFC 6797](https://www.rfc-editor.org/rfc/rfc6797). It tells a browser to contact this host over HTTPS only, for the next *max-age* seconds, even when someone types *http://*. That stops downgrade attacks. A redirect from HTTP to HTTPS is not a replacement, because the first request still leaves the computer unprotected. Browsers ignore the header when it arrives over plain HTTP, so it only counts on HTTPS responses.

```text
Strict-Transport-Security: max-age=31536000; includeSubDomains
```

Once a browser has seen this header, it rewrites *http://api.example.com/devices/1* to HTTPS before any request leaves the machine. Developer tools show this as an internal HTTP 307 redirect.

### 3.1. Rolling Out HSTS Without Locking Users Out

A browser remembers the HSTS rule for as long as *max-age* says, so a mistake also lasts that long. Suppose an old internal tool on a subdomain still runs on HTTP. If we send *includeSubDomains* with a one-year *max-age*, browsers refuse to open that tool for a year. A stepwise rollout limits the damage.

![HSTS rollout in five steps: max-age=300 on one host, then one day, one week, one year, and finally includeSubDomains once every subdomain serves HTTPS; max-age=0 undoes a mistake](../images/f29408b657-hsts-max-age-rollout-steps.png)

Each step raises max-age only after the previous one ran without trouble, and max-age=0 is the way back.

Start with *max-age=300*, which is five minutes, on one host. Raise it to a day, a week and then a year (*31536000*). Add *includeSubDomains* only after every subdomain serves HTTPS. To undo a rule, send *max-age=0* over HTTPS.

The *preload* flag asks browser makers to ship our domain in their built-in HTTPS list. The [HSTS preload site](https://hstspreload.org/) requires a *max-age* of at least one year plus *includeSubDomains*, and the list covers internal subdomains too. Getting removed from it is slow, so read the rules before adding the flag.

## 4. Content-Type and nosniff

An API often echoes text it received, such as a search term inside an error message. If that response has a wrong or missing type, a browser may decide it is HTML and run a script inside it. [X-Content-Type-Options](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Content-Type-Options) with its only valid value, *nosniff*, tells the browser to trust the declared *Content-Type* and never guess.

The protection only works when *Content-Type* itself is right, and the weak spot is the error path. Consider a search endpoint that receives a script tag as the search text:

```text
# Risky: wrong type, no nosniff
HTTP/1.1 400 Bad Request
Content-Type: text/html

No results for <script>alert(1)</script>

# Safe: JSON type and nosniff
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json
X-Content-Type-Options: nosniff

{"title":"No results","detail":"No results for <script>alert(1)</script>"}
```

In the first response a browser opens the URL as a page and runs the script. In the second, the browser treats the text as data, and the script never runs.

Wrong types usually come from layers we did not write. A load balancer may answer HTTP 502 with its own *text/html* page, or a framework may render a default HTML error page. Return *application/json* on success and *application/problem+json* from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) on errors. A *charset* parameter is optional, because JSON is UTF-8 by definition. Our [error handling guide](https://restfulapi.net/rest-api-error-handling/) covers the error body.

## 5. Cache-Control for Private Responses

A response that holds a token or personal data must not stay in any cache that another person can read. [Cache-Control](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control) with *no-store* forbids storing it in browser caches and in shared caches, as [RFC 9111](https://www.rfc-editor.org/rfc/rfc9111) defines. The similar-sounding *no-cache* is weaker: a cache may still store the response, it only has to check with the server before reusing it.

Apply *no-store* to sign-in and token responses and to everything behind authentication, such as *GET /devices/{id}* for a private device. Access tokens in particular should never be cached, as our article on [JWT expiration and refresh tokens](https://restfulapi.net/jwt-auth-expiration-refresh-tokens/) explains. Public reference data, such as a list of device models, can stay cacheable, and our [caching guide](https://restfulapi.net/caching/) shows how.

```text
POST /login
HTTP/1.1 200 OK
Cache-Control: no-store

{"accessToken":"eyJhbGciOi..."}

GET /device-models
HTTP/1.1 200 OK
Cache-Control: public, max-age=3600

[{"model":"BX-100"},{"model":"BX-200"}]
```

A shared proxy that sees the first response must not keep the token. The second response may be served from a cache for an hour, which takes load off the API.

| Value | Meaning | Example use |
| --- | --- | --- |
| *no-store* | Do not store the response anywhere. | Sign-in, tokens, private device data |
| *no-cache* | Store it, but revalidate before every reuse. | Changing data served with an *ETag* |
| *private, max-age=60* | Only the user’s own browser may keep it, for 60 seconds. | Per-user data where brief caching is acceptable |
| *public, max-age=3600* | Any cache may keep it for an hour. | Reference data such as device models |

Spring users meet one trap here. Spring Security adds *Cache-Control: no-cache, no-store, max-age=0, must-revalidate* to every response it handles by default. A public endpoint behind the same filter chain therefore loses its caching until we override the header for that path.

## 6. Stopping Framing With frame-ancestors

A JSON response should never appear inside a frame. The *frame-ancestors ‘none’* directive of [Content-Security-Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy) says exactly that. Adding *default-src ‘none’* means that if a browser ever renders the response as a document, it may load no scripts, images or anything else. The policy is short because a JSON response has nothing to allow. A long policy with *script-src* and *img-src* belongs on web pages, and copying one onto an API only adds noise.

[X-Frame-Options](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Frame-Options) with *DENY* does the same job for very old browsers. Modern browsers follow *frame-ancestors* when both are present, so sending both costs nothing. Its old *ALLOW-FROM* value is obsolete; use *frame-ancestors* with a named origin instead.

```text
Content-Security-Policy: default-src 'none'; frame-ancestors 'none'
X-Frame-Options: DENY
```

If an attacker’s page puts *https://api.example.com/devices/1* in an iframe, the browser refuses to display it and logs an error in the console. When one of our own pages must embed the response, use *frame-ancestors ‘self’* or name that page’s origin.

## 7. Cheap Extras Worth Adding

Three more headers are optional for an API. Each one costs a line of configuration, and the first two block real leaks in some setups.

- [Referrer-Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Referrer-Policy) with *no-referrer* stops the browser from sending the current URL to other sites. That matters when URLs contain identifiers. If they contain tokens, fix that first, because a token in a URL also ends up in logs and history.

- [Cross-Origin-Resource-Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cross-Origin-Resource-Policy) with *same-origin* stops other sites from loading the response through tags such as *img* or *script*. Use *same-site* if our own subdomains load it, and test the front end after adding it. It does not replace CORS.

- [Permissions-Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Permissions-Policy) switches off browser features such as the camera. It has little to do with JSON, so add it only if a scanner insists.

```text
Referrer-Policy: no-referrer
Cross-Origin-Resource-Policy: same-origin
Permissions-Policy: geolocation=(), camera=(), microphone=()
```

With these headers, an image tag on another site that points to a device photo on our API fails to load, because the resource allows only its own origin.

## 8. Headers to Strip or Retire

Some headers weaken an API instead of protecting it. *Server* and *X-Powered-By* tell everyone which software and version we run. Removing them will not stop a determined attacker, but it gives automated scans for known vulnerable versions less to match.

*X-XSS-Protection* controlled a browser filter that has since been retired, and [MDN warns](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-XSS-Protection) that the old value *1; mode=block* can introduce vulnerabilities. Omit the header or send *0*. Spring Security and helmet already send *0*.

```text
# Before
Server: nginx/1.24.0
X-Powered-By: Express
X-XSS-Protection: 1; mode=block

# After
Server: nginx
X-XSS-Protection: 0
```

With *server_tokens off*, Nginx still sends *Server: nginx* but drops the version number.

## 9. Where CORS Fits In

CORS headers such as *Access-Control-Allow-Origin* grant permission, so they loosen security instead of tightening it. Allow named origins only, never reflect whatever origin arrives, and never combine the wildcard value with credentials (browsers reject that pair anyway). When the allowed origin changes per caller, add the [Vary](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Vary) header with the value *Origin*, so a cache does not hand one site’s answer to another.

```text
GET /devices/1 HTTP/1.1
Host: api.example.com
Origin: https://app.example.com

HTTP/1.1 200 OK
Access-Control-Allow-Origin: https://app.example.com
Vary: Origin
```

A call from *https://evil.example* gets no *Access-Control-Allow-Origin* header, so the browser hides the response from that page. [CORS explained](https://restfulapi.net/cors-explained/) covers preflight requests and the other CORS headers.

## 10. Configuring the Headers

Headers can be set at the reverse proxy or API gateway, in the application framework, or in both. Each layer covers different responses, so the choice decides which responses end up without headers. The snippets in this section are examples that we have not executed, so try them in a test environment before production.

### 10.1. Choosing an Owner: Gateway or Application

A gateway sees every response, including error pages it creates itself. The application knows which responses are private. Sending the same header from both often produces two copies with different values.

| Layer | Strength | Weakness |
| --- | --- | --- |
| Reverse proxy or API gateway | One place for all services, and it covers its own error pages. | Traffic that reaches an app directly skips it. |
| Application framework | Always present, close to the code and testable in unit tests. | Every service needs the same setup. |
| Both | Defense in depth. | Duplicate headers with different values confuse browsers. |

Our rule is one owner per header. A common split gives the gateway *Strict-Transport-Security* and the removal of *Server*, and gives the application *Cache-Control* and *Content-Security-Policy*, because only the application knows which data is private.

### 10.2. Spring Security

According to the [Spring Security reference](https://docs.spring.io/spring-security/reference/features/exploits/headers.html), the defaults already include *X-Content-Type-Options: nosniff*, the strict *Cache-Control* value, *X-Frame-Options: DENY*, *X-XSS-Protection: 0* and, on HTTPS requests only, *Strict-Transport-Security* with one year and *includeSubDomains*. We add the policy, the referrer rule and *Cross-Origin-Resource-Policy*, and state HSTS explicitly so the intent is visible in code.

```text
@Bean
SecurityFilterChain api(HttpSecurity http) throws Exception {
    http.headers(h -> h
        .httpStrictTransportSecurity(s -> s
            .includeSubDomains(true)
            .maxAgeInSeconds(31536000))
        .contentSecurityPolicy(c -> c
            .policyDirectives("default-src 'none'; frame-ancestors 'none'"))
        .frameOptions(f -> f.deny())
        .referrerPolicy(r -> r
            .policy(ReferrerPolicyHeaderWriter.ReferrerPolicy.NO_REFERRER))
        .addHeaderWriter(new StaticHeadersWriter(
            "Cross-Origin-Resource-Policy", "same-origin")));
    return http.build();
}
```

Spring writes HSTS only on requests it sees as secure. When TLS ends at a load balancer, the application receives plain HTTP and silently skips the header. Telling Spring Boot to trust the forwarded scheme fixes that:

```text
server.forward-headers-strategy=framework
```

Enable this only when a trusted proxy sits in front of the application, because the forwarded headers come from the client otherwise. The [Spring Boot tutorials on HowToDoInJava](https://howtodoinjava.com/spring-boot/spring-boot/) cover the basic project setup.

### 10.3. Nginx

In [Nginx](https://nginx.org/en/docs/http/ngx_http_headers_module.html), *add_header* applies only to success and redirect codes unless we add the *always* flag. Without it, every error response leaves without the headers. A second trap is inheritance: an *add_header* inside a *location* block replaces all *add_header* lines from the level above. Nginx 1.29.3 added *add_header_inherit merge* to change that; on older versions, repeat the full list in each block that sets its own header.

```text
server_tokens off;

add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
add_header X-Content-Type-Options "nosniff" always;
add_header Content-Security-Policy "default-src 'none'; frame-ancestors 'none'" always;
add_header X-Frame-Options "DENY" always;
add_header Referrer-Policy "no-referrer" always;
add_header Cross-Origin-Resource-Policy "same-origin" always;

# hide the header set by the application behind the proxy
proxy_hide_header X-Powered-By;
```

*Cache-Control* is missing from the proxy on purpose, since only the application knows which responses are private.

### 10.4. Express With helmet

The [helmet](https://helmetjs.github.io/) package sets a sensible group of headers for Express. Its defaults already include *X-XSS-Protection: 0* and remove *X-Powered-By*, and we override the values that need to be API-specific. The extra middleware adds *no-store* to every response; on a real API, apply it only to private routes.

```text
const helmet = require('helmet');

app.disable('x-powered-by');
app.use(helmet({
  contentSecurityPolicy: {
    directives: { defaultSrc: ["'none'"], frameAncestors: ["'none'"] }
  },
  strictTransportSecurity: { maxAge: 31536000, includeSubDomains: true },
  referrerPolicy: { policy: 'no-referrer' },
  crossOriginResourcePolicy: { policy: 'same-origin' }
}));

app.use((req, res, next) => {
  res.set('Cache-Control', 'no-store');
  next();
});
```

## 11. Verifying What the API Actually Sends

Headers disappear without warning. A new gateway rule, a framework upgrade or a custom error handler can drop them, and no functional test will fail. So we check once by hand and then automate the check.

### 11.1. Three curl Requests

[curl](https://curl.se/docs/manpage.html) can print only the response headers. Try a success, a missing resource, and a request without a token. The last two return HTTP 404 and [HTTP 401](https://restfulapi.net/http-status-401-unauthorized/), and those error paths are where headers usually go missing. A request with a valid token for someone else’s device, which returns [HTTP 403](https://restfulapi.net/http-status-403-forbidden/), is worth a fourth check.

```text
curl -s -o /dev/null -D - https://api.example.com/devices/1 -H "Authorization: Bearer $TOKEN"
curl -s -o /dev/null -D - https://api.example.com/devices/does-not-exist -H "Authorization: Bearer $TOKEN"
curl -s -o /dev/null -D - https://api.example.com/devices/1
```

### 11.2. A Shell Loop for Many Headers

A short loop reports each expected header as present or missing. Run it against several URLs, including error paths, in a deployment pipeline.

```text
URL=https://api.example.com/devices/1
HEADERS=$(curl -s -o /dev/null -D - "$URL")

for h in strict-transport-security x-content-type-options cache-control content-security-policy; do
  echo "$HEADERS" | grep -qi "^$h:" && echo "ok       $h" || echo "MISSING  $h"
done
```

### 11.3. A MockMvc Test in the Build

A test in the build catches a lost header before a release does. This Spring MockMvc example needs the *spring-security-test* dependency. The *secure(true)* call marks the request as HTTPS, so Spring writes the HSTS header. Our [REST API testing guide](https://restfulapi.net/rest-api-testing/) covers the setup around it.

```text
@Test
void successResponseHasSecurityHeaders() throws Exception {
    mockMvc.perform(get("/devices/1").with(user("tester")).secure(true))
        .andExpect(status().isOk())
        .andExpect(header().string("X-Content-Type-Options", "nosniff"))
        .andExpect(header().string("X-Frame-Options", "DENY"))
        .andExpect(header().exists("Strict-Transport-Security"))
        .andExpect(header().string("Content-Security-Policy",
            "default-src 'none'; frame-ancestors 'none'"));
}

@Test
void notFoundResponseHasSecurityHeaders() throws Exception {
    mockMvc.perform(get("/devices/does-not-exist").with(user("tester")).secure(true))
        .andExpect(status().isNotFound())
        .andExpect(header().string("X-Content-Type-Options", "nosniff"));
}
```

### 11.4. Scanners and Their Grades

The [MDN HTTP Observatory](https://developer.mozilla.org/en-US/observatory) scans a public URL and grades its headers. Scanners are written with web pages in mind, so read the grade as a hint and check each finding against the table in section 1.1. A missing *script-src* on a JSON API is not something to fix.

## 12. Troubleshooting Missing or Wrong Headers

Most header problems come from a layer that answers before our code runs, or from two layers that disagree. The table maps common symptoms to the usual cause.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Headers present on HTTP 200, missing on errors | Nginx *add_header* without *always*, or an early filter or default error page | Add *always*, and test error paths in CI. |
| No *Strict-Transport-Security* from a Spring app | TLS ends at the load balancer, so Spring sees plain HTTP | Set *server.forward-headers-strategy* and trust the proxy. |
| Headers vanish under one *location* block | That block has its own *add_header*, which replaces the parent list | Repeat the list, or use *add_header_inherit merge* on Nginx 1.29.3 or later. |
| Two *Cache-Control* headers with different values | Gateway and application both set it | Pick one owner and remove the other. |
| A public endpoint is never cached | Spring Security’s default *no-store* applies to it | Override *Cache-Control* for that path. |
| The front end cannot load images from the API | *Cross-Origin-Resource-Policy: same-origin* while the front end is on another subdomain | Use *same-site*, or *cross-origin* for public files. |
| A browser shows the API’s HTTP 502 page as HTML | The proxy’s own error page has *text/html* | Configure JSON error pages at the proxy. |

## 13. Header Questions From API Teams

These questions come up often once a team starts adding headers to an API.

### 13.1. Does a JSON API Need a Full Content Security Policy?

No. A JSON response loads nothing, so *default-src ‘none’; frame-ancestors ‘none’* is the whole policy. Long policies with *script-src* belong on HTML pages.

### 13.2. Do Mobile Apps Care About These Headers?

Mostly not, since native apps and servers are not browsers. The headers protect people whose browsers reach the API, directly or through a front end. Sending them costs almost nothing, so we send them to every client.

### 13.3. Is X-Frame-Options Still Needed?

Modern browsers follow *frame-ancestors* from *Content-Security-Policy*. *X-Frame-Options* only helps very old browsers, so keep it if a scanner or an audit asks for it. Sending both causes no conflict.

## 14. Conclusion

A JSON API needs only a short list of security headers, but it needs them on every response, including errors. Start with HSTS, *nosniff*, a correct *Content-Type*, *no-store* for private data and a two-directive Content-Security-Policy. Then check what the API really sends with curl, because proxies often add, drop or change headers.

## 15. References

These specifications and guides back the values recommended above.

- [OWASP REST Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html)

- [OWASP HTTP Headers Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/HTTP_Headers_Cheat_Sheet.html)

- [OWASP Secure Headers Project](https://owasp.org/www-project-secure-headers/)

- [RFC 6797: HTTP Strict Transport Security](https://www.rfc-editor.org/rfc/rfc6797)

- [RFC 9111: HTTP Caching](https://www.rfc-editor.org/rfc/rfc9111)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN: Strict-Transport-Security](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Strict-Transport-Security)

- [MDN: Content-Security-Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy)

- [Spring Security: Security HTTP Response Headers](https://docs.spring.io/spring-security/reference/features/exploits/headers.html)

- [Nginx: ngx_http_headers_module](https://nginx.org/en/docs/http/ngx_http_headers_module.html)

- [helmet](https://helmetjs.github.io/)

- [HSTS preload list](https://hstspreload.org/)

- [MDN HTTP Observatory](https://developer.mozilla.org/en-US/observatory)

Happy Learning !!
