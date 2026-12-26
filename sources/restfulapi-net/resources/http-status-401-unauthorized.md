<!-- 来源: https://restfulapi.net/http-status-401-unauthorized/ | 分类: Resources | 原站标题: HTTP Status 401 (Unauthorized) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 401 (Unauthorized)

*HTTP 401 (Unauthorized)* warns that the server does not know who is sending the request. The request has no login information, or the login information is wrong or expired. Login information is often a *token*: a long random string that the client gets after logging in and sends with each request. The rule is defined in [RFC 9110 section 15.5.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2), the official HTTP specification.

The name is confusing. “Unauthorized” sounds like “not allowed”, but HTTP 401 is about identity: “who are you?”. When the server knows who you are but you are not allowed to do something, the right answer is HTTP 403 Forbidden.

When HTTP 401 comes back, the client may try again, but only after it gets new login information, for example a fresh token. Sending the same token again will fail again.

## 1. The Smallest Valid HTTP 401 Response

Every HTTP 401 response must include a *WWW-Authenticate* header ([section 15.5.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2) and [section 11.6.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-11.6.1)). This header tells the client how to log in. Its value is called a *challenge*. The word *Bearer* below means “send a token in the *Authorization* header”, and *realm* names the protected area.

```text
HTTP/1.1 401 Unauthorized
WWW-Authenticate: Bearer realm="api.example.com"
```

A response without that header is not a valid HTTP 401, and some clients will not know how to react to it.

## 2. When to Send HTTP 401 in Response

Send HTTP 401 whenever the server cannot confirm who the caller is. The figure shows four requests to the same URL: only the requests without a working token get HTTP 401.

![Four cards showing requests to the same project: missing token and expired token get 401, a valid token for another team gets 403, and a valid allowed token gets 200](../images/2f961b8669-http-401-four-requests.png)

The same URL can return HTTP 401, HTTP 403 or HTTP 200, depending on who is asking.

These are the cases that need HTTP 401:

- The request has no *Authorization* header, but the resource needs a login.

- The token or password is wrong, for example a typo or a made-up token.

- The token has expired or was revoked (cancelled by the server).

- The client uses a login method the server does not accept, for example *Basic* when the API only accepts *Bearer* tokens.

## 3. When Not to Send HTTP 401

The table lists cases that look like HTTP 401 but need another status. The simple rule: HTTP 401 means “I do not know you”, HTTP 403 means “I know you, but no”.

| Case | Better choice | Reason |
| --- | --- | --- |
| The user is logged in but has no permission | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) | The server knows the user ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)). |
| The token is valid but does not include the needed permission, called a *scope* | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) with *error=”insufficient_scope”* | A new login with the same scope will not help ([RFC 6750 section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1)). |
| The request is malformed in another way, for example it sends the token twice or misses a required parameter | [*HTTP 400 Bad Request*](https://restfulapi.net/http-status-400-bad-request/) | [RFC 6750](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1) calls this *invalid_request*. |
| The user may not even know that the resource exists | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | The server hides the resource ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)). |
| The login service behind the API is down | [*HTTP 503 Service Unavailable*](https://restfulapi.net/http-status-503-service-unavailable/) | The problem is on the server, not the token. |

## 4. The HTTP 401 Response in Detail

Besides the required *WWW-Authenticate* header, a good HTTP 401 response helps the client fix the login without giving hints to attackers. We recommend these parts:

- One challenge per *WWW-Authenticate* header line. RFC 9110 warns that several challenges in one line may not work in all clients ([section 11.6.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-11.6.1)).

- For *Bearer* tokens, follow [RFC 6750 section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1): when the client sent no token, add no error code. When the token was wrong or expired, add *error=”invalid_token”*.

- A short JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html). RFC 9110 says that when the same challenge comes back after a new try, the client should show this body to the user ([section 15.5.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2)).

- No hint about which part was wrong. “Wrong user name or password” is safer than “wrong password”, because it does not confirm that the user name exists.

- *Cache-Control: no-store*, so no cache keeps the response. This is common practice, not an RFC rule.

```text
HTTP/1.1 401 Unauthorized
WWW-Authenticate: Bearer realm="api.example.com", error="invalid_token", error_description="The access token expired"
Content-Type: application/problem+json
Cache-Control: no-store

{
  "type": "https://api.example.com/problems/token-expired",
  "title": "The access token expired.",
  "status": 401
}
```

## 5. Recovering From HTTP 401

Trying again is correct for HTTP 401, but only with new login information. RFC 9110 says the client may repeat the request with a new or replaced *Authorization* header ([section 15.5.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2)). The most common case is an expired token, shown in the diagram.

![Sequence diagram: the client sends an expired token and gets HTTP 401, asks the login server for a new token, repeats the request with the new token and gets HTTP 200; a note says to stop if the second try also fails](../images/3ba45db0a1-http-401-token-refresh-sequence.png)

An expired token is fixed with one refresh and one new try, never with a loop.

| Response | Client action | Retry? |
| --- | --- | --- |
| HTTP 401 and the client sent no token | Log in or get a token, then send the request with *Authorization* | Yes, once |
| HTTP 401 with *error=”invalid_token”* and the token has expired | Get a new access token with the *refresh token* (a second, longer-lived token that is only used to get new access tokens), then repeat the request ([RFC 6750 section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1)) | Yes, once |
| HTTP 401 again with the new token | Stop and show the response body to the user | No |
| The refresh token is rejected too | Send the user to the login page | No |

Limit this to one automatic new try per request. Without that limit, a broken login can create an endless loop of requests.

## 6. Why HTTP 401 Appears Unexpectedly

Sometimes the client sends a valid token and still gets HTTP 401. Each row starts from what you can observe.

| Trigger | Effect | Fix |
| --- | --- | --- |
| The token expired a moment ago | It worked a minute ago, now every call fails | Refresh the token before it expires, or on the first HTTP 401 |
| A proxy, load balancer or CDN removes the *Authorization* header | The server logs show no *Authorization* header at all | Configure the proxy or CDN to forward the header |
| The word *Bearer* is missing, or there are extra spaces or quotes | The header looks like *Authorization: abc123* | Send *Authorization: Bearer abc123* |
| The token is for another environment, for example a test token on production | Login works on test but not on production | Get a token from the same environment |
| Server and login server clocks are not in sync | Brand-new tokens are rejected as “not yet valid” or expired | Sync the server clocks, for example with NTP |

## 7. Returning HTTP 401 from Spring Security

In Spring Security, an *AuthenticationEntryPoint* decides what happens when a request has no valid login. The example sets the status and the required header. We have not executed this code, so run your own tests on it.

```text
@Component
public class ApiEntryPoint implements AuthenticationEntryPoint {
    @Override
    public void commence(HttpServletRequest req, HttpServletResponse res,
                         AuthenticationException ex) {
        res.setStatus(HttpServletResponse.SC_UNAUTHORIZED);
        res.setHeader("WWW-Authenticate", "Bearer realm=\"api.example.com\"");
        res.setHeader("Cache-Control", "no-store");
    }
}
```

## 8. How to Test HTTP 401

The free test site *httpbin.org* has a */bearer* address that requires a token. Calling it without one shows a real HTTP 401. This is real output from October 2, 2026, shortened:

```text
$ curl -i https://httpbin.org/bearer
HTTP/2 401
www-authenticate: Bearer
content-length: 0
```

The response has the required *WWW-Authenticate* header, but no body. Your API should also send a short problem body. To test your own API, check three things: no token gives HTTP 401 with *WWW-Authenticate*, an expired token gives HTTP 401 with *error=”invalid_token”*, and a valid token without permission gives HTTP 403, not HTTP 401.

```text
# No token: expect 401 and a WWW-Authenticate header
curl -i https://api.example.com/projects

# Expired token: expect 401 with error="invalid_token"
curl -i -H "Authorization: Bearer expired-token" https://api.example.com/projects

# Valid token, no permission: expect 403, not 401
curl -i -X DELETE -H "Authorization: Bearer $TOKEN" https://api.example.com/projects/17
```

## 9. Conclusion

HTTP 401 means the server does not know who you are, because the login information is missing, wrong or expired. Always send a *WWW-Authenticate* header with it. Use HTTP 403 when the user is known but not allowed. A client may try once more with new login information, and should not repeat the request with the same token. Our [overview of HTTP status codes](https://restfulapi.net/http-status-codes/) shows where this one fits.

## 10. References

These sources back the claims in the article.

- [RFC 9110: HTTP Semantics, section 15.5.2 (HTTP 401 Unauthorized)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2)

- [RFC 9110, section 11.6.1 (WWW-Authenticate)](https://www.rfc-editor.org/rfc/rfc9110.html#section-11.6.1)

- [RFC 6750: Bearer Token Usage, section 3.1 (Error Codes)](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 401 Unauthorized](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/401)

Happy Learning !!
