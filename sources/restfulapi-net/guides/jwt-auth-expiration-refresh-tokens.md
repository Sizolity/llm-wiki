<!-- 来源: https://restfulapi.net/jwt-auth-expiration-refresh-tokens/ | 分类: Guides | 原站标题: JWT Auth: Storage, Refresh and Expiration | 发布: 2026-09-30 | 更新: 2026-10-02 -->

# JWT Auth: Storage, Refresh and Expiration

JWT expiration is the end time written into every JSON Web Token, in the *exp* claim, after which an API must reject the token. An API has no simple way to cancel a JWT it has already issued. So this end time is the main limit on how long a stolen token stays useful. The usual design pairs a short-lived access token for API calls with a longer-lived refresh token. The client trades the refresh token for a new access token, so people stay signed in while a leaked access token dies within minutes.

In this article we decode a token, see how an API verifies it, and pick lifetimes for access and refresh tokens. We then build a refresh flow with rotation and reuse detection, and fix the client race where many calls renew the token at the same time.

Later sections cover logout and revocation, where each kind of client should keep its tokens, and a Spring Boot setup. The rules come from two current standards: [RFC 8725](https://www.rfc-editor.org/rfc/rfc8725.html), the JWT best current practices, and [RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html), the OAuth 2.0 security practice from January 2025. Related background is in [REST API security essentials](https://restfulapi.net/security-essentials/) and [statelessness](https://restfulapi.net/statelessness/).

## 1. What Lives Inside a JWT

A JWT, defined in [RFC 7519](https://www.rfc-editor.org/rfc/rfc7519.html), is a compact string that carries a set of claims and a signature. A claim is one statement about the caller, such as “this is user-42” or “valid until 10:15”. The signature lets an API confirm that the auth server issued the token and nobody changed it.

In our example device API, the client sends the token with *GET /devices*. The API checks the signature and expiry and answers without asking a database who the caller is. That local check is why JWTs are popular for stateless APIs, and it is also the source of the expiry problem.

### 1.1. Header, Payload and Signature

The three parts are separated by dots. The header and payload are JSON documents encoded with [Base64url](https://www.rfc-editor.org/rfc/rfc4648.html), a Base64 variant whose characters are safe in URLs. The signature is computed over the first two parts with a secret or a private key.

![A JWT has three parts joined by dots: a header with the algorithm and key id, a payload with claims such as subject, expiry and scope, and a signature made with the signing key](../images/d4f8cae3bb-rest-api-jwt-structure.png)

The header names the algorithm and key, the payload holds the claims, and the signature only proves nobody changed them; it hides nothing.

```text
// header
{
  "alg": "RS256",
  "typ": "at+jwt",
  "kid": "key-2026-09"
}
// payload
{
  "iss": "https://auth.example.com",
  "sub": "user-42",
  "aud": "devices-api",
  "exp": 1790000900,
  "iat": 1790000000,
  "jti": "a1b2c3",
  "scope": "devices:read devices:write"
}
```

The *kid* (key id) tells the API which public key to use. The *typ* value *at+jwt* marks this as an access token, as [RFC 9068](https://www.rfc-editor.org/rfc/rfc9068.html) recommends. Then an ID token from a login cannot be passed off as one.

### 1.2. Anyone Holding the Token Can Read It

A normal JWT is a JSON Web Signature ([JWS](https://www.rfc-editor.org/rfc/rfc7515.html)). It is signed, not encrypted. Anyone with a copy can decode the payload and read every claim. An encrypted form called [JWE](https://www.rfc-editor.org/rfc/rfc7516.html) exists, but most APIs do not need it if the payload stays small and free of secrets.

Forgetting this causes quiet leaks. Tokens end up in browser history, proxy logs and bug tickets. If the payload holds an email address, a phone number or internal role names, every one of those copies exposes them.

### 1.3. Registered Claims at a Glance

Most of these claims are registered in RFC 7519. The *scope* claim is the one RFC 9068 uses for OAuth permissions. Times are in seconds since January 1, 1970, a format called Unix time.

| Claim | Meaning | Example |
| --- | --- | --- |
| *iss* | Issuer: the server that created the token | *https://auth.example.com* |
| *sub* | Subject: the user or client the token is about | *user-42* |
| *aud* | Audience: the API the token is meant for | *devices-api* |
| *exp* | Expiration time; reject the token after it | *1790000900* |
| *nbf* | Not before; reject the token earlier than this | *1790000000* |
| *iat* | Issued at; when the token was created | *1790000000* |
| *jti* | A unique id, useful for logs and revocation | *a1b2c3* |
| *scope* | Permissions, separated by spaces | *devices:read devices:write* |

## 2. How an API Checks a Token on Every Call

After login, the client sends the access token in the *Authorization* header with the *Bearer* scheme from [RFC 6750](https://www.rfc-editor.org/rfc/rfc6750.html). A bearer token works like cash: whoever holds it can spend it, so every check below matters.

```text
GET /devices HTTP/1.1
Host: api.example.com
Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6ImF0K2p3dCJ9...
```

1. Confirm that the algorithm in the header is on our own fixed list.

2. Verify the signature with the key named by *kid*, taken only from our auth server’s key set.

3. Check *exp*, and *nbf* if present, with a small allowance for clock differences.

4. Check that *iss* is our auth server and *aud* is this API.

5. Check that *scope* allows the operation, such as *devices:write* for *PUT /devices/{id}*.

All of this happens without a database call, so any server instance can handle any request. The cost is that the API has no list of valid tokens to remove one from. A token stays valid until *exp*, and almost every design choice in this article follows from that limit.

| Option | How the API validates it | Main benefit | Main cost |
| --- | --- | --- | --- |
| JWT | Checks signature and claims locally | No lookup per request | Cannot be cancelled before *exp* without extra state |
| Opaque token (random string) | Looks it up, or asks the auth server | Instant revocation, nothing readable inside | One lookup per request |
| Session cookie | Looks up a server-side session | Simple for one web app, instant logout | Shared session storage and CSRF protection |

For a single web app on one server, a session cookie is often simpler. JWTs pay off when several services must verify callers without a shared store.

## 3. Signing Algorithms and Key Handling

A signature is only as strong as the key and the rules around it. Two families are common, and they differ in who can create tokens.

| Algorithm | Keys | Who can verify | Fits |
| --- | --- | --- | --- |
| *HS256* | One shared secret | Everyone who verifies can also create tokens | One service that issues and checks its own tokens |
| *RS256* or *ES256* | Private key signs, public key verifies | Any service with the public key | One auth server and many APIs |

With RS256 or ES256, APIs fetch public keys from a [JSON Web Key Set](https://www.rfc-editor.org/rfc/rfc7517.html) (JWKS) endpoint. The auth server can publish a new key, sign with it, and retire the old one later, which is called key rotation. The *kid* header makes this possible without downtime.

RFC 8725 turns years of real attacks into rules. These are the ones that matter most for an API:

- The verifier, not the token, decides the algorithm. Libraries must let us set an allowed list and must use nothing else. This blocks tokens with *alg* set to *none* and the attack where a public key is misused as an HS256 secret.

- Each key is used with exactly one algorithm.

- An HS256 secret must be random, never a human password. A 32-byte value from a secure random generator is a common choice.

- Validate *iss* and make sure the signing key belongs to that issuer. When one issuer serves several APIs, validate *aud* and reject tokens without it.

- Treat header fields such as *kid* and *jku* as attacker input. Never build a SQL query from *kid* or fetch keys from a URL in the token.

- Use explicit typing through *typ* when different kinds of JWTs could be confused.

A revised version of RFC 8725 has been approved by the IESG and, as of October 2026, waits in the RFC Editor queue. It will replace RFC 8725 and adds defenses such as checking *alg* values for case tricks. Until it is published, RFC 8725 remains the current text.

## 4. Picking Token Lifetimes

A short life is the main defense for a token we cannot cancel. If an access token lasts 15 minutes, a leaked copy is useful for 15 minutes at most. Shorter lives limit damage but make clients renew more often, which adds load on the auth server.

![A row of short fifteen-minute access tokens above one long seven-day refresh token that is replaced at every use](../images/af14930ab6-rest-api-token-lifetimes.png)

Many short access tokens come and go while one rotated refresh token keeps the session alive, so a leaked access token expires within minutes.

Neither RFC 8725 nor RFC 9700 prescribes exact numbers. The values below are common industry practice and serve as a starting point, not a rule.

| Token | Common lifetime | Why |
| --- | --- | --- |
| Access token | 5 to 15 minutes | Limits damage from a leak |
| Refresh token, web or mobile app | 7 to 30 days, plus an idle limit | Keeps users signed in between visits |
| Refresh token, high-risk app such as banking or admin | Hours up to one day | Forces a fresh login more often |
| Service-to-service access token | 5 to 60 minutes | No user waits, so renewal is cheap |

### 4.1. Clock Leeway and the Seconds Bug

Servers never have perfectly matching clocks, so verifiers accept a small leeway when they check *exp* and *nbf*. Spring Security, for example, allows 60 seconds by default. Keep the leeway small, because every extra second extends the life of a leaked token.

A frequent client bug mixes units. The *exp* claim is in seconds, while JavaScript *Date.now()* returns milliseconds. The wrong comparison below treats every token as expired and triggers a refresh on every call.

```text
// Wrong: compares seconds with milliseconds, so the token always looks expired
const expired = payload.exp < Date.now();

// Right: convert milliseconds to seconds first
const nowSeconds = Math.floor(Date.now() / 1000);
const expiresSoon = payload.exp - nowSeconds < 30;  // renew 30 seconds early
```

A client may decode the payload like this to plan renewal, but it must never trust the claims for security decisions. Only the API, after checking the signature, may do that.

### 4.2. Answering an Expired Token

When a token has expired or fails any check, the API answers [HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) with a *WWW-Authenticate* header, as RFC 6750 describes. The *error* parameter *invalid_token* tells the client that a new token may fix the problem.

```text
HTTP/1.1 401 Unauthorized
WWW-Authenticate: Bearer error="invalid_token", error_description="The access token expired"
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/token-expired",
  "title": "Access token expired",
  "status": 401
}
```

Do not use [HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/) for an expired token. HTTP 403 means the caller is known but not allowed, and renewing the token will not change that. A client that confuses the two either loops on refresh or gives up too early.

## 5. Refresh Tokens and the Renewal Flow

A refresh token is a separate credential that the client exchanges for a new access token. It lets us keep access tokens short without asking for a password every 15 minutes. The mechanism comes from [OAuth 2.0](https://www.rfc-editor.org/rfc/rfc6749.html).

![Sequence diagram: the client logs in and receives an access token and a refresh token, calls the API, gets 401 when the token expires, sends the refresh token to the auth server, and receives new tokens](../images/cf24c724fb-rest-api-jwt-refresh-flow.png)

Only the login and the refresh call reach the auth server; every other call goes to the API, and an HTTP 401 starts the renewal.

```text
POST /auth/refresh HTTP/1.1
Host: auth.example.com
Content-Type: application/json

{ "refresh_token": "8f3c1d7a..." }

HTTP/1.1 200 OK
Cache-Control: no-store
Content-Type: application/json

{
  "access_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 900,
  "refresh_token": "b41e92c0..."
}
```

The *Cache-Control: no-store* header keeps browsers and proxies from storing a response that holds tokens; our [caching](https://restfulapi.net/caching/) guide explains the directive. The refresh token here is a random string, not a JWT. The auth server must look it up anyway to support revocation, so packing claims into it brings no benefit.

### 5.1. Rotation and Reuse Detection

A refresh token that lasts 30 days and works many times gives a thief 30 days of access. RFC 9700 therefore requires that refresh tokens for public clients, such as browser and mobile apps, be either sender-constrained or rotated. Rotation means every refresh returns a new refresh token and invalidates the old one.

Rotation also gives a theft signal. If an old refresh token comes back, two parties hold copies. The server cannot tell which one is the real user, so RFC 9700 says it revokes the active refresh token, and the user signs in again. In practice we revoke the whole token family, meaning every token that descends from the same login.

![Decision tree for a refresh token request: unknown or expired tokens get HTTP 401, a reused token revokes the whole token family, and a valid one gets a new token pair](../images/c6b74a8307-jwt-refresh-endpoint-decision.png)

A reused refresh token is the theft signal: the server revokes the whole family instead of issuing new tokens.

```text
function refresh(presentedToken):
    record = find by hash(presentedToken)
    if record is missing or past its idle or absolute expiry:
        reject with 401
    if record.used:
        // an old token came back: assume theft
        revoke every token with record.familyId
        reject with 401
    mark record.used = true
    newRefresh = random 32 bytes
    store hash(newRefresh) with the same familyId
    newAccess = sign(claims for record.userId)
    return newAccess, newRefresh
```

Real networks complicate this. A client may send a refresh, lose the response to a timeout, and retry with the same token, which looks like reuse. Many servers allow a grace window of a few seconds in which the previous token still works. The window is a trade-off, since it also gives a thief those seconds.

### 5.2. Storing Refresh Tokens on the Server

The server-side record decides how well we can detect theft and end sessions. These rules keep it safe:

- Store only a hash of each refresh token, as we would with a password, so a database leak does not hand out working tokens.

- Record the user, the family id, the creation time, the device name and whether the token was used.

- Expire tokens after a period without use. RFC 9700 recommends this idle limit, and leaves the length to the auth server.

- Set an absolute limit as well, such as 30 days after login, so endless renewals cannot keep a session alive forever.

### 5.3. Binding Tokens to the Client With DPoP or mTLS

Rotation detects theft after the fact. Sender-constraining prevents a stolen token from working at all. The client proves that it holds a private key with each request, through [DPoP](https://www.rfc-editor.org/rfc/rfc9449.html) (Demonstrating Proof of Possession) or [mutual TLS](https://www.rfc-editor.org/rfc/rfc8705.html).

RFC 9700 recommends this for access tokens too. It costs more work on clients and servers, so most teams start with rotation and short lifetimes and add DPoP for high-risk APIs.

## 6. Client-Side Refresh Without a Stampede

A page often fires several API calls at once. When the access token expires, all of them receive HTTP 401 together, and a naive client starts one refresh per call. With rotation, the second refresh presents a token that the first one already used, and the server revokes the family. The user is logged out for no good reason.

The fix is single-flight refresh: the first failed call starts the refresh, and the others wait for that same result. We have not run the code in this guide, so treat it as a sketch to adapt and test in your own stack.

```text
let accessToken = null;
let refreshing = null; // the refresh in progress, shared by all callers

function refreshTokens() {
  if (!refreshing) {
    refreshing = fetch('/auth/refresh', { method: 'POST', credentials: 'include' })
      .then(res => {
        if (!res.ok) throw new Error('refresh failed, sign in again');
        return res.json();
      })
      .then(data => { accessToken = data.access_token; })
      .finally(() => { refreshing = null; });
  }
  return refreshing;
}

async function apiFetch(url, options = {}) {
  const send = () => fetch(url, {
    ...options,
    headers: { ...options.headers, Authorization: 'Bearer ' + accessToken }
  });
  let res = await send();
  if (res.status === 401) {
    await refreshTokens(); // parallel calls wait for the same refresh
    res = await send();    // retry once, never in a loop
  }
  return res;
}
```

Two details matter. The retry happens once, so a token that is rejected for another reason does not cause an endless loop. And the refresh request uses *credentials: ‘include’* because the refresh token lives in a cookie, as section 8 explains.

## 7. Logout and Revocation Options

A stateless JWT stays valid until *exp*, so logout needs a decision about how fast a token must stop working. Each technique below buys speed with some server-side state.

| Technique | How it works | Cost |
| --- | --- | --- |
| Short expiry plus refresh revocation | Delete the refresh token family on logout; the access token dies within minutes | None, but the last access token works until *exp* |
| Denylist of *jti* values | Store revoked token ids in a fast store such as [Redis](https://redis.io/) until they expire | One lookup per request |
| Token version per user | Keep a version in the user record and in a claim; raise it to invalidate all tokens | A lookup or cached copy of the version |
| Revoke all on password change | Delete all refresh tokens and raise the version | Users sign in again on every device |

Most APIs need only the first and last rows. Add a denylist only when a few minutes of access after logout is unacceptable, such as for an admin console. The standard endpoint for asking an auth server to cancel a token is [OAuth 2.0 Token Revocation](https://www.rfc-editor.org/rfc/rfc7009.html).

## 8. Where Each Client Should Keep Its Tokens

Storage decides how a token can be stolen. Two browser attacks matter here. In [cross-site scripting](https://owasp.org/www-community/attacks/xss/) (XSS), injected script runs in our page and reads whatever JavaScript can read. In [cross-site request forgery](https://owasp.org/www-community/attacks/csrf) (CSRF), another site makes the browser send a request with our cookies.

| Place | XSS exposure | CSRF exposure | Notes |
| --- | --- | --- | --- |
| *localStorage* | Any script can read the token | None | One XSS bug exposes every stored token |
| JavaScript memory | Harder to steal, but script can still call the API while the page is open | None | Lost on reload, so refresh on page load |
| *HttpOnly* cookie | Script cannot read it | Needs protection | Use *Secure* and *SameSite*; see the [OWASP CSRF cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html) |
| Keychain (iOS) or Keystore (Android) | Protected by the operating system | None | The right place for native apps |

For a browser app, keep the access token in memory. Put the refresh token in a cookie that only the refresh path receives:

```text
Set-Cookie: refresh_token=8f3c1d7a...; HttpOnly; Secure; SameSite=Strict; Path=/auth/refresh; Max-Age=2592000
```

Each attribute of the [Set-Cookie](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie) header has a job. *HttpOnly* hides the cookie from scripts, and *Secure* keeps it off plain HTTP. *SameSite=Strict* stops other sites from triggering the call, and *Path* limits it to the one endpoint that needs it. Servers that call other servers should keep client secrets in a secrets manager, never in source code.

## 9. Keeping the Payload Small

Every claim travels with every request, is readable by anyone holding the token, and stays frozen until the token expires. Those three facts argue for a small payload.

- Include *sub*, *iss*, *aud*, *exp*, *iat*, *jti* and a short *scope* or role list.

- Leave out passwords, API keys, personal data such as email or phone numbers, and anything that changes often.

- Expect permission changes to apply only after renewal. A removed permission stays in the old token until *exp*, which is one more reason for short lifetimes.

- Watch the size. The token travels in a header on every call, and browsers commonly limit a cookie to about 4 KB. A long permission list can break requests.

## 10. Verifying Tokens in Spring Boot

On Spring, the [Spring Security resource server](https://docs.spring.io/spring-security/reference/servlet/oauth2/resource-server/jwt.html) module does the checks from section 2 for us. Given the issuer URL, it downloads the public keys and verifies the signature, *exp*, *nbf* and *iss*. By default it trusts only RS256 and allows 60 seconds of clock skew. The *audiences* property adds the *aud* check.

```text
spring:
  security:
    oauth2:
      resourceserver:
        jwt:
          issuer-uri: https://auth.example.com
          audiences: devices-api
```

```text
@Bean
SecurityFilterChain api(HttpSecurity http) throws Exception {
    http
        .authorizeHttpRequests(a -> a
            .requestMatchers(HttpMethod.PUT, "/devices/**").hasAuthority("SCOPE_devices:write")
            .anyRequest().authenticated())
        .oauth2ResourceServer(o -> o.jwt(Customizer.withDefaults()));
    return http.build();
}
```

Spring maps each entry of the *scope* claim to an authority with the *SCOPE_* prefix, which the *hasAuthority* rule checks. The same reference page shows how to require RFC 9068 tokens, including the *at+jwt* type. For broader Spring material, see these [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/).

Verifying tokens is the safe part to write ourselves. Issuing them, rotating keys, detecting reuse and revoking families are hard to get right. Choose a proven authorization server or identity provider, with [OpenID Connect](https://openid.net/specs/openid-connect-core-1_0.html) for login.

## 11. What Changed for the Device Endpoints

The changes above alter the behavior of our example API in five places. Its endpoints are *POST /auth/login*, *POST /auth/refresh* and *POST /auth/logout* on the auth server, plus the device endpoints on the API.

| Aspect | Before | After |
| --- | --- | --- |
| *GET /devices* | Accepts a token that never expires | Accepts a 15-minute token and answers HTTP 401 with *WWW-Authenticate* when it is old |
| *PUT /devices/{id}/configurations* | Any valid token can change any device | Requires the *devices:write* scope and the right *aud* |
| Session length | Forever, or a new login every 15 minutes | Up to 30 days through rotated refresh tokens, with an idle limit |
| Stolen refresh token | Works until someone notices | Detected on second use; the whole family is revoked |
| Logout | Client deletes its copy, but the token still works | Refresh family deleted; the access token dies within minutes |

## 12. Token Problems and How to Find the Cause

Most token bugs show up as unexpected logouts or as tokens that work for too long. The table maps common symptoms to causes, and the checks after it confirm the fixes on a test system.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Users are logged out after a few minutes | Parallel calls each refresh, and rotation sees reuse | Single-flight refresh as in section 6 |
| Client refreshes before every call | *exp* compared with milliseconds | Divide *Date.now()* by 1000 |
| Valid tokens rejected on one server only | That server’s clock is off by more than the leeway | Sync clocks with NTP; keep the leeway small |
| Tokens from another of our APIs are accepted | *aud* is not checked | Validate the audience on every API |
| All tokens fail after a key change | The API cached the old key set | Look up keys by *kid* and refetch the key set on an unknown *kid* |
| Tokens appear in access logs | Token sent in the URL, such as *?token=…* | Send it only in the *Authorization* header |

1. Change one character of a payload, keep the signature, and call the API. Expect HTTP 401.

2. Wait until a token expires and confirm the response includes *WWW-Authenticate* with *invalid_token*.

3. Call the refresh endpoint twice with the same refresh token. The second call should fail, and the token issued by the first call should stop working too.

4. Decode test tokens with a local tool only. Pasting real tokens into third-party websites hands them a working credential.

## 13. Questions About JWT Lifetimes

These are the questions developers search for most when they set up token expiry.

### 13.1. How Long Should a JWT Access Token Last?

Five to 15 minutes is common practice for tokens used by people, and up to an hour for service-to-service calls. No standard fixes the number, so base it on how much damage a leaked token could do in that time.

### 13.2. Can a JWT Be Revoked Before It Expires?

Not by itself. We can keep it short, revoke the refresh token behind it, raise a per-user token version, or keep a denylist of *jti* values. Each option except the first adds a lookup.

### 13.3. Should the Refresh Token Be a JWT Too?

Usually not. The auth server has to look it up to support rotation and revocation, so a random opaque string is simpler. RFC 9700 notes that a server may encode the grant into the refresh token, but then it must protect the value with a signature.

### 13.4. Is localStorage Safe for Tokens?

It is safe only if the page never runs untrusted script, which is hard to promise. Memory for the access token and an *HttpOnly* cookie for the refresh token reduce what one XSS bug can steal.

## 14. Conclusion

Short access tokens limit the damage of a leak, and refresh tokens keep people signed in. Check the signature, expiry, issuer and audience on every call, rotate refresh tokens, and store each token where its client type can protect it best. Plan for revocation, because an issued JWT cannot be taken back on its own.

## 15. References

Each rule in this guide traces back to one of these documents.

- [RFC 7519: JSON Web Token (JWT)](https://www.rfc-editor.org/rfc/rfc7519.html)

- [RFC 8725: JSON Web Token Best Current Practices](https://www.rfc-editor.org/rfc/rfc8725.html) and its [approved revision draft](https://datatracker.ietf.org/doc/draft-ietf-oauth-rfc8725bis/)

- [RFC 9700: Best Current Practice for OAuth 2.0 Security](https://www.rfc-editor.org/rfc/rfc9700.html)

- [RFC 9068: JWT Profile for OAuth 2.0 Access Tokens](https://www.rfc-editor.org/rfc/rfc9068.html)

- [RFC 6749: The OAuth 2.0 Authorization Framework](https://www.rfc-editor.org/rfc/rfc6749.html)

- [RFC 6750: Bearer Token Usage](https://www.rfc-editor.org/rfc/rfc6750.html)

- [RFC 7009: OAuth 2.0 Token Revocation](https://www.rfc-editor.org/rfc/rfc7009.html)

- [RFC 9449: OAuth 2.0 Demonstrating Proof of Possession (DPoP)](https://www.rfc-editor.org/rfc/rfc9449.html)

- [RFC 7515: JSON Web Signature](https://www.rfc-editor.org/rfc/rfc7515.html), [RFC 7516: JSON Web Encryption](https://www.rfc-editor.org/rfc/rfc7516.html) and [RFC 7517: JSON Web Key](https://www.rfc-editor.org/rfc/rfc7517.html)

- [OWASP JSON Web Token Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html) and [Session Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)

- [Spring Security: OAuth 2.0 Resource Server JWT](https://docs.spring.io/spring-security/reference/servlet/oauth2/resource-server/jwt.html)

Happy Learning !!
