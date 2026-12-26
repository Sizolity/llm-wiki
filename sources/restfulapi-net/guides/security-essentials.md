<!-- 来源: https://restfulapi.net/security-essentials/ | 分类: Guides | 原站标题: REST API Security Essentials | 发布: 2018-06-02 | 更新: 2023-11-04 -->

# REST API Security Essentials

REST API Security isn’t an afterthought. It has to be an integral part of any development project and also for [REST](https://restfulapi.net/) APIs.

There are multiple ways to secure a RESTful API e.g. [basic auth](https://howtodoinjava.com/resteasy/jax-rs-resteasy-basic-authentication-and-authorization-tutorial/), [OAuth](https://oauth.net/), etc. but one thing is sure that RESTful APIs should be stateless – so request authentication/authorization should not depend on sessions.

Instead, each API request should come with some sort of authentication credentials that must be validated on the server for every request.

## 1. REST Security Design Principles

The paper [“The Protection of Information in Computer Systems” by Jerome Saltzer and Michael Schroeder](http://web.mit.edu/Saltzer/www/publications/protection/), put forth eight design principles for securing information in computer systems, as described in the following sections:

- **Least Privilege: **An entity should only have the required set of permissions to perform the actions for which they are authorized, and no more. Permissions can be added as needed and should be revoked when no longer in use.

- **Fail-Safe Defaults: **A user’s default access level to any resource in the system should be “denied” unless they’ve been granted a “permit” explicitly.

- **The economy of Mechanism: **The design should be as simple as possible. All the component interfaces and the interactions between them should be simple enough to understand.

- **Complete Mediation: **A system should validate access rights to all its resources to ensure that they’re allowed and should not rely on the cached permission matrix. If the access level to a given resource is being revoked, but that isn’t reflected in the permission matrix, it would violate the security.

- **Open Design: **This principle highlights the importance of building a system in an open manner—with no secret, confidential algorithms.

- **Separation of Privilege: **Granting permissions to an entity should not be purely based on a single condition, a combination of conditions based on the type of resource is a better idea.

- **Least Common Mechanism: **It concerns the risk of sharing state among different components. If one can corrupt the shared state, it can then corrupt all the other components that depend on it.

- **Psychological Acceptability: **It states that security mechanisms should not make the resource more difficult to access than if the security mechanisms were not present. In short, security should not make worse the user experience.

## 2. Best Practices to Secure REST APIs

Below given points may serve as a checklist for designing the security mechanism for REST APIs.

### 2.1. Keep it Simple

Secure an API/System – just how secure it needs to be. Every time you make the solution more complex “unnecessarily,” you are also likely to leave a hole.

### 2.2. Always Use HTTPS

By always using [SSL](https://www.digicert.com/ssl/), the authentication credentials can be simplified to a randomly generated access token. The token is delivered in the username field of HTTP Basic Auth. It’s relatively simple to use, and you get a lot of security features for free.

If you use [HTTP 2](https://http2.github.io/), to improve performance – you can even [send multiple requests over a single connection](https://en.wikipedia.org/wiki/HTTP_persistent_connection), that way you avoid the complete TCP and SSL handshake overhead on later requests.

### 2.3. Use Password Hash

Passwords must always be hashed to protect the system (or minimize the damage) even if it is compromised in some hacking attempts. There are many such [hashing algorithms](https://howtodoinjava.com/security/how-to-generate-secure-password-hash-md5-sha-pbkdf2-bcrypt-examples/) that can prove really effective for password security e.g. PBKDF2, bcrypt, and scrypt algorithms.

### 2.4. Never expose information on URLs

Usernames, passwords, session tokens, and API keys should not appear in the URL, as this can be captured in web server logs, which makes them easily exploitable.

```text
https://api.domain.com/user-management/users/{id}/someAction?apiKey=abcd123456789  //Very BAD !!
```

The above URL exposes the API key. So, never use this form of security.

### 2.5. Consider OAuth

Though [basic auth](https://en.wikipedia.org/wiki/Basic_access_authentication) is good enough for most of the APIs and if implemented correctly, it’s secure as well – yet you may want to consider [OAuth](https://tools.ietf.org/html/rfc6749) as well.

The OAuth 2.0 authorization framework enables a third-party application to obtain limited access to an HTTP service, either on behalf of a resource owner by orchestrating an approval interaction between the resource owner and the HTTP service, or by allowing the third-party application to obtain access on its behalf.

### 2.6. Consider Adding Timestamp in Request

Along with other request parameters, you may add a request timestamp as an HTTP custom header in API requests.

The server will compare the current timestamp to the request timestamp and only accepts the request if it is after a reasonable timeframe (30 seconds, perhaps).

This will prevent very basic [replay attacks](https://en.wikipedia.org/wiki/Replay_attack) from people who are trying to [brute force](https://en.wikipedia.org/wiki/Brute-force_attack) your system without changing this timestamp.

### 2.7. Input Parameter Validation

Validate request parameters on the very first step, before it reaches application logic. Put strong validation checks and reject the request immediately if validation fails.

In API response, send relevant error messages and examples of correct input format to improve user experience.
