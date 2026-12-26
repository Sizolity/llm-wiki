<!-- 来源: https://restfulapi.net/http-status-403-forbidden/ | 分类: Resources | 原站标题: HTTP Status 403 (Forbidden) | 发布: 2026-10-01 | 更新: 2026-10-02 -->

# HTTP Status 403 (Forbidden)

*HTTP 403 (Forbidden)* means that the server understood the request but refuses to do it. The server usually knows who the caller is, and the answer is still “no”. The rule is defined in [RFC 9110 section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4), the official HTTP specification.

Use HTTP 403 when a known user tries something they are not allowed to do. Use HTTP 401 instead when the server does not know who the user is, and HTTP 404 when the user should not even learn that the resource exists.

If a request ends in HTTP 403, the client should not repeat the same request, because the answer will not change. It only makes sense to try again with a different account or with more permissions.

## 1. When to Send HTTP 403 in Response

Send HTTP 403 when the server knows the request is valid and decides not to allow it. These are the usual cases:

- The user is logged in but their role does not allow the action. For example, a user with a “viewer” role sends *DELETE /projects/17*.

- The token is valid, but it does not include the needed permission, called a *scope*. [RFC 6750 section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1) says the server should answer HTTP 403 with *error=”insufficient_scope”* in this case.

- A rule blocks the request for a reason that has nothing to do with the login, for example the caller’s IP address, a suspended account, or a feature that is turned off for this account. RFC 9110 allows this ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)).

The cards compare HTTP 403 with its two closest neighbors. Most mistakes with HTTP 403 come from mixing it up with one of them.

![Three cards comparing HTTP 401, HTTP 403 and HTTP 404 by meaning, example, required header and client action](../images/ec290ae96f-http-401-403-404-compared.png)

HTTP 401 asks who you are, HTTP 403 says no to a known user, and HTTP 404 says nothing is here.

## 2. When Not to Send HTTP 403

An API checks a request in a fixed order: first the login, then whether the resource exists for this user, and then the permission. The decision tree shows that order.

![Decision tree for a denied request: invalid credentials lead to 401, a caller who may not know the resource exists gets 404, insufficient role or scope gets 403, and otherwise the request succeeds](../images/86f6f0f3a2-http-403-decision-tree.png)

Three questions, asked in this order, decide between HTTP 401, HTTP 404 and HTTP 403.

The table gives the cases where another status is the better answer:

| Situation | Send | Why |
| --- | --- | --- |
| No login, or the token is wrong or expired | [*HTTP 401 Unauthorized*](https://restfulapi.net/http-status-401-unauthorized/) | The server does not know the caller ([section 15.5.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.2)). |
| The resource does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | There is nothing to protect. |
| The resource exists, but this user must not learn that, for example another company’s private project | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | RFC 9110 allows HTTP 404 instead of HTTP 403 to hide it ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)). |
| The URL does not support the method for anybody | [*HTTP 405 Method Not Allowed*](https://restfulapi.net/http-status-405-method-not-allowed/) | It is not about this user. |
| The caller sent too many requests | [*HTTP 429 Too Many Requests*](https://restfulapi.net/http-status-429-too-many-requests/) | The caller will be allowed again later. |

Hiding with HTTP 404 matters for security. If the API answers HTTP 403 for project 99 but HTTP 404 for project 100, an attacker learns which project ids exist. The security list [OWASP API Security Top 10](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/) names broken object checks as the top API risk.

## 3. Headers That Belong in an HTTP 403

Unlike HTTP 401, HTTP 403 does not need any special header. RFC 9110 leaves it to the server whether to explain the reason ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)). We recommend these parts:

- A short JSON body in the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) that says what is missing, if you are willing to share it. “Your role cannot delete projects” helps the user ask for the right access.

- For a missing token scope, a *WWW-Authenticate* header with *error=”insufficient_scope”* and the needed *scope*. RFC 9110 allows this header on responses other than HTTP 401 ([section 11.6.1](https://www.rfc-editor.org/rfc/rfc9110.html#section-11.6.1)).

- No details about other users or other companies’ data in the body.

- *Cache-Control: no-store* or *private*, because the answer depends on the user. This is our recommendation, not an RFC rule.

```text
HTTP/1.1 403 Forbidden
WWW-Authenticate: Bearer realm="api.example.com", error="insufficient_scope", scope="projects:write"
Content-Type: application/problem+json
Cache-Control: no-store

{
  "type": "https://api.example.com/problems/insufficient-permission",
  "title": "Your role cannot delete projects.",
  "status": 403
}
```

## 4. Client Rules for HTTP 403

Do not try again automatically. RFC 9110 says the client should not repeat the request with the same login, and may repeat it with new or different login information ([section 15.5.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)). The table shows what that means in practice.

| You receive | Next step | Repeat? |
| --- | --- | --- |
| HTTP 403 with a problem body | Show the message, and tell the user to ask for access or to log in with another account | No, unless the account changes |
| HTTP 403 with *insufficient_scope* and a *scope* value | Ask the user to log in again and approve the missing scope, then repeat the request with the new token | Yes, once, with the new token |
| HTTP 403 because of the IP address or a block rule | Report it. Waiting does not help unless the rule changes | No |
| The user switched to another account | Send the request with the new login information | Yes |

## 5. Fixing Unexpected HTTP 403 Responses

Sometimes your application code allows the request, but the response is still HTTP 403. In that case another part of the system said no. Look at the response headers and body to find out which part.

| Who said no | What you see | How to fix it |
| --- | --- | --- |
| A firewall or CDN (a network of servers that sits in front of the API and delivers its content) in front of the API | The response is an HTML page with the CDN name, and your application logs show nothing | Check the firewall rules, for example rules that block certain words or countries |
| An IP allow list | It works from the office but not from home or from a cloud server | Add the caller’s IP address to the list |
| A token without the needed scope | The body or *WWW-Authenticate* header mentions *insufficient_scope* | Request the scope when the user logs in |
| A web server file permission | A static file returns HTTP 403 | Fix the file permissions on the server |
| A cross-site request protection, called CSRF protection | *POST* requests from the browser fail, *GET* requests work | Send the CSRF token. Turn the protection off only for APIs that use tokens and no cookies or login sessions |

## 6. Checking Permissions in Spring Boot

In Spring Security, when a logged-in user lacks a permission, the framework answers HTTP 403 by default. A rule on the method is enough. The examples show the idea and were not run, so test them first.

```text
@PreAuthorize("hasAuthority('projects:write')")
@DeleteMapping("/projects/{id}")
public ResponseEntity<Void> delete(@PathVariable long id) {
    service.delete(id);
    return ResponseEntity.noContent().build();
}
```

## 7. Watching HTTP 403 on the Wire

Test the three neighbors together, because the most common bug is returning the wrong one of them. Each comment says which status to expect.

```text
# Valid token, role without permission: expect 403
curl -i -X DELETE https://api.example.com/projects/17 \
  -H "Authorization: Bearer $VIEWER_TOKEN"

# No token: expect 401, not 403
curl -i -X DELETE https://api.example.com/projects/17

# Another company's private project: expect 404 if your API hides it
curl -i https://api.example.com/projects/99 -H "Authorization: Bearer $VIEWER_TOKEN"
```

## 8. Conclusion

HTTP 403 means the server knows the request and refuses it, usually because the user lacks permission. Use HTTP 401 when the user is unknown and HTTP 404 when the resource must stay hidden. A client should not repeat the request with the same login, and may try again only with a different account or a larger scope. The rest of the codes are in the [HTTP status codes list](https://restfulapi.net/http-status-codes/).

## 9. References

The original specifications are worth a read for edge cases. OWASP explains the security side, and MDN gives a second short explanation.

- [RFC 9110: HTTP Semantics, section 15.5.4 (HTTP 403 Forbidden)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.4)

- [RFC 9110, section 15.5.5 (HTTP 404 Not Found)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.5)

- [RFC 6750: Bearer Token Usage, section 3.1 (Error Codes)](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [OWASP API Security Top 10: API1 Broken Object Level Authorization](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/)

- [MDN Web Docs: HTTP 403 Forbidden](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/403)

Happy Learning !!
