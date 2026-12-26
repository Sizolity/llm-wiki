<!-- 来源: https://restfulapi.net/mcp-server-authorization/ | 分类: AI / LLM | 原站标题: MCP Server Authorization with OAuth: Spec and Python Example | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# MCP Server Authorization with OAuth: Spec and Python Example

**MCP server authorization is the OAuth flow that decides who may call the tools of a remote MCP server.** The [MCP authorization specification](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization) (revision 2026-07-28 of the [Model Context Protocol](https://modelcontextprotocol.io/specification/2026-07-28)) builds it from existing OAuth standards. The client gets an access token that works only for this one MCP server, sends the token with every request, and the server checks it before any tool runs.

We need access control when a remote MCP server exposes protected data or actions, so that each tool call runs on behalf of a signed-in user and a risky tool such as *cancel_order* needs a permission of its own.

## 1. When an MCP Server Needs Authorization

The following example shows the main HTTP steps of the flow for an Orders MCP server, with the result of each step as a comment.

```textile
POST http://127.0.0.1:9410/mcp  (no token)
# HTTP 401, WWW-Authenticate: Bearer resource_metadata="http://127.0.0.1:9410/.well-known/oauth-protected-resource/mcp"
GET  http://127.0.0.1:9410/.well-known/oauth-protected-resource/mcp
# {"resource": "http://127.0.0.1:9410/mcp", "authorization_servers": ["http://127.0.0.1:9420"], ...}
GET /authorize + POST /token on 127.0.0.1:9420  (PKCE, resource=http://127.0.0.1:9410/mcp)
# JWT access token with "aud": "http://127.0.0.1:9410/mcp"
POST http://127.0.0.1:9410/mcp  (Authorization: Bearer <token>)
# HTTP 200, the tool runs
```

Notice that the client starts with nothing but the MCP server URL. The HTTP 401 response tells it where to find everything else.

When an agent calls a REST API instead of an MCP server, the token flows differ, and [OAuth for AI Agents](https://restfulapi.net/oauth-for-ai-agents/) covers them. For MCP basics, read [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/) and [How to Build an MCP Server](https://restfulapi.net/how-to-build-an-mcp-server/) first.

Authorization is [optional in MCP](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization). When an implementation supports it, an HTTP-based server should follow the authorization spec, and a stdio server should read its credentials from the environment instead. A stdio server is a child process of the MCP host, so no HTTP request carries an *Authorization* header, and only the host can talk to it. Who can reach a server decides how it gets protected.

| Where the server runs | Who can send it requests | How it is protected |
| --- | --- | --- |
| stdio, started by the host | Only the host process | No OAuth. The server reads its upstream API key from an environment variable in the host’s config. |
| Streamable HTTP on 127.0.0.1 | Any process on the machine | Bind to 127.0.0.1 and validate *Origin*, because a web page in the user’s browser can otherwise reach the server through DNS rebinding. The [security best practices](https://modelcontextprotocol.io/docs/2026-07-28/tutorials/security/security_best_practices) also suggest a token. |
| Streamable HTTP on a public or company URL | Anyone who can reach the URL | OAuth, as described in this guide |

The Python SDK’s [authorization settings](https://py.sdk.modelcontextprotocol.io/run/authorization/) follow the same split and apply only to HTTP transports.

## 2. The Standards Behind MCP Server Authorization

The MCP spec does not define a new security protocol. It picks parts of existing OAuth standards, and error messages and authorization server docs name those RFCs, not MCP.

| Standard | What it does in MCP | Requirement |
| --- | --- | --- |
| [OAuth 2.1](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/) (IETF draft) | The base: authorization code flow with PKCE, bearer tokens | Authorization servers must implement it |
| [RFC 9728](https://www.rfc-editor.org/rfc/rfc9728.html) Protected Resource Metadata | Names the authorization server of the MCP server | MCP servers must publish it |
| [RFC 8414](https://www.rfc-editor.org/rfc/rfc8414.html) Authorization Server Metadata (or OpenID Connect Discovery) | Lists the endpoints and the PKCE methods | Authorization servers must offer one, and clients must support both |
| [RFC 8707](https://www.rfc-editor.org/rfc/rfc8707.html) Resource Indicators | The *resource* parameter binds the token to one MCP server | Clients must send it |
| [RFC 7636](https://www.rfc-editor.org/rfc/rfc7636.html) PKCE | Proves that the client redeeming the code is the one that asked for it | Clients must use *S256* |
| [Client ID Metadata Documents](https://datatracker.ietf.org/doc/draft-ietf-oauth-client-id-metadata-document/) (IETF draft) | The *client_id* is an HTTPS URL with the client’s metadata | Should be supported |
| [RFC 6750](https://www.rfc-editor.org/rfc/rfc6750.html) Bearer Token Usage | The *Authorization: Bearer* header and the *WWW-Authenticate* error codes | Tokens only in the header, never in the query string |

Most of the work happens in the client and the authorization server. The MCP server publishes its metadata and validates every token, including the audience check in [Section 7.2](#7-2-validating-the-jwt-access-token), because a bearer token works for anyone who holds it.

## 3. The Flow from the First Call to a Tool Result

Discovery can start from the MCP server URL and two metadata documents. The client still needs a registration mechanism, a supported authorization flow and a policy for deciding which authorization servers it trusts.

![Sequence diagram with three lanes, MCP client, MCP server and authorization server, showing twelve numbered HTTP messages from the first POST /mcp without a token and the HTTP 401 challenge to metadata discovery, the PKCE authorization and token requests, and the retried call that returns HTTP 200](../images/e47c69b9cb-mcp-authorization-flow-sequence.png)

The client needs only the MCP server URL. The HTTP 401 challenge points to the metadata, and the metadata points to the authorization server.

### 3.1. The HTTP 401 Challenge and Discovery

The client sends its first MCP request without a token. The server answers [HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) with a *WWW-Authenticate* header whose *resource_metadata* parameter holds the URL of its protected resource metadata ([RFC 9728](https://www.rfc-editor.org/rfc/rfc9728.html)). That JSON document names the authorization server in *authorization_servers*, and the client checks that its *resource* field is the URL it called.

Next, the client fetches the authorization server metadata from */.well-known/oauth-authorization-server* ([RFC 8414 Section 3](https://www.rfc-editor.org/rfc/rfc8414.html#section-3)). The *issuer* in it must be identical to the issuer URL. When *code_challenge_methods_supported* is missing, the client must stop, because it cannot use PKCE.

### 3.2. Registering the Client

An OAuth client needs a *client_id* before it can ask for a token. In MCP, a user can point any client at any server, so the authorization server often does not know the client. The [client registration](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/client-registration) rules give the client three mechanisms plus a fallback, and the client tries them in this order.

| Mechanism | When the client uses it | Status in 2026-07-28 |
| --- | --- | --- |
| Pre-registration | The client already has a *client_id* for this authorization server, built in or typed in by the user. | Supported |
| Client ID Metadata Documents | The authorization server metadata has `"client_id_metadata_document_supported": true`. The *client_id* is an HTTPS URL, and the authorization server fetches that JSON document and checks its *client_id* and *redirect_uris*. | Recommended |
| Dynamic Client Registration ([RFC 7591](https://www.rfc-editor.org/rfc/rfc7591.html)) | The metadata has a *registration_endpoint*. The client POSTs its metadata there and gets a new *client_id*. | Deprecated in favor of Client ID Metadata Documents |
| Ask the user | None of the other mechanisms works, so the user enters the client details. | Last resort |

With metadata documents, the authorization server stores no client per install, but it fetches a URL that an unknown client chose, so it must guard against SSRF (requests to internal addresses). Our example uses a pre-registered public client, *orders-desktop*, because a metadata document needs a public HTTPS URL.

### 3.3. Getting the Token with PKCE and the resource Parameter

The client creates a random *code_verifier*, and hashes it with SHA-256 into a *code_challenge*. It opens the authorization endpoint in the browser with the *scope*, the *state*, the *code_challenge* and the *resource* parameter set to the MCP server URL.

For the scope, the client uses the *scope* from the challenge when there is one, and otherwise all scopes in *scopes_supported*, so *scopes_supported* should list only the minimum set, and more powerful scopes come later through [step-up authorization](#4-tool-scopes-http-403-and-step-up-authorization).

After the user approves, the authorization server redirects back with *code*, *state* and *iss* (the issuer, [RFC 9207](https://www.rfc-editor.org/rfc/rfc9207.html)). The client checks *state* and *iss* (the *iss* check is a new MUST in revision 2026-07-28), and sends the token request with the *code*, the *code_verifier* and the same *resource*. The authorization server compares the hashed verifier with the stored challenge and issues a token whose audience is the MCP server ([RFC 8707 Section 2](https://www.rfc-editor.org/rfc/rfc8707.html#section-2)).

### 3.4. Calling Tools with the Token

The client repeats the original request with *Authorization: Bearer <token>* and sends the header on every later request. Revision 2026-07-28 has no protocol-level sessions, so the server validates the token on each POST. When the token expires, the server answers *HTTP 401* again. A client with a refresh token gets a new access token. Our example client registers only the *authorization_code* grant, so it starts the flow again.

## 4. Tool Scopes, HTTP 403 and Step-Up Authorization

Reading orders and cancelling orders carry different risk, so each tool gets its own scope. When a valid token lacks the scope a tool needs, the server answers [HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/) with `error="insufficient_scope"`, the needed *scope* and the *resource_metadata* URL in *WWW-Authenticate* ([RFC 6750 Section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1)). A missing, expired or wrong-audience token gets HTTP 401 instead.

![Flowchart of the checks an MCP server runs on each request: a missing bearer header, an invalid signature, typ, iss or exp, or a wrong aud each lead to HTTP 401 with error="invalid_token" and resource_metadata; a missing tool scope leads to HTTP 403 with error="insufficient_scope" and scope="orders:write"; otherwise the tool runs](../images/3e39ad3a2e-mcp-server-token-checks-flowchart.png)

A missing or invalid token gets HTTP 401, and a valid token without the tool’s scope gets HTTP 403 with insufficient_scope.

The client reacts differently to the two status codes. After HTTP 401, the client signs in again. After HTTP 403 with *insufficient_scope*, the client runs step-up authorization, which is a new authorization request for more scopes.

**In the step-up request, the client asks for the union of the scopes it already has and the scope from the challenge.** A client that asks only for *orders:write* gets a token that no longer works for *list_orders*. The spec also tells clients to limit step-up retries, so a server that keeps answering HTTP 403 cannot cause an endless sign-in loop.

Suppose a user asks the agent to list the open orders and, a minute later, to cancel one. The first sign-in asks only for *orders:read*. The cancel opens a second consent screen that names *orders:write*, and the user approves or denies the extra permission there. That consent grants a scope; it is not necessarily approval for one exact order cancellation.

## 5. No Token Passthrough to Upstream APIs

Many MCP servers wrap an existing REST API, so *cancel_order* often calls an Orders REST API. The MCP server [must not pass the client’s token through](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/security-considerations) to that API, because the token’s audience is the MCP server. Instead, the MCP server gets its own token for the upstream API, with the client credentials grant or with RFC 8693 token exchange when the API must know the user. [OAuth for AI Agents](https://restfulapi.net/oauth-for-ai-agents/) shows both grants with working code.

![Two panels comparing token passthrough, where the MCP server forwards the client's token to the Orders REST API, with the correct design, where the MCP server gets a separate token whose audience is the Orders API](../images/61e8f29c82-mcp-token-passthrough-vs-separate-token.png)

The client’s token stays at the MCP server, and the upstream API gets its own token with its own audience.

## 6. Common MCP Authorization Mistakes and Fixes

Most failures show up as a client that keeps asking the user to sign in, or a token the server rejects. Read the server log and the *WWW-Authenticate* header first.

| Symptom | Cause | Fix |
| --- | --- | --- |
| The client rejects the authorization server metadata | The two issuer strings differ, often by a trailing slash | Use one exact issuer string. In the mcp SDK, pass *issuer_url* as a string. |
| The client rejects the protected resource metadata | The *resource* value is not the URL the client called | Set *resource_server_url* to the public URL, not the internal one |
| Every request gets HTTP 401 with a fresh token | The authorization server ignores *resource* and sets a default *aud* | Configure the MCP server URL as an audience in the authorization server |
| The client signs in again on every call | A missing tool scope gets HTTP 401 instead of HTTP 403 | Send HTTP 403 with `error="insufficient_scope"` and the *scope* |
| Tools that worked before fail after a step-up | The client asked only for the new scope | Request the union of the old scopes and the challenged scope |
| The upstream API accepts the MCP client’s token | The MCP server forwards the token, and the upstream API skips the audience check | Get a separate token for the upstream API and check *aud* there |
| HTTP 400 with JSON-RPC code `-32020` | The *Mcp-Method* or *Mcp-Name* header does not match the body | Mirror the JSON-RPC *method* and *params.name* in the headers |

## 7. Building an OAuth-Protected Orders MCP Server in Python

We build the Orders MCP server from the flow above, together with a demo authorization server and a client. The [full project is on GitHub](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-server-authorization-example). It uses Python 3.13, mcp 2.3.0 (protocol 2026-07-28), PyJWT 2.15.1, Starlette 1.7.0 and httpx2 2.13.1, the HTTP client package that the mcp SDK depends on. All programs run on 127.0.0.1.

| File | Port | Role |
| --- | --- | --- |
| *auth_server.py* | 9420 | Demo authorization server that signs RS256 JWT access tokens ([RFC 9068](https://www.rfc-editor.org/rfc/rfc9068.html)). It has no login page, and the demo user *asha* always approves. It also knows a second audience, *http://127.0.0.1:9430/reports*, for the wrong-audience test. |
| *mcp_server.py* | 9410 | Orders MCP server with the tools *list_orders* and *cancel_order* at *http://127.0.0.1:9410/mcp* |
| *get_token.py* | – | Runs the PKCE flow for one resource and scope, and prints the access token |
| *client.py* | – | MCP client that signs in through the SDK’s *OAuthClientProvider* |
| *curl_demo.sh* | – | The flow from [Section 3](#3-the-flow-from-the-first-call-to-a-tool-result) as curl commands |

The demo runs on plain HTTP. The spec requires HTTPS for authorization server endpoints, so a real deployment uses HTTPS and a real authorization server such as Keycloak, Auth0, Okta or Microsoft Entra ID.

### 7.1. Turning On Authorization in the MCP SDK

The mcp SDK 2.3.0 has resource server support built in. We pass a *TokenVerifier* and an *AuthSettings* object to *MCPServer*, and the SDK serves the metadata and answers *HTTP 401* when the token is missing or invalid.

```text
ISSUER = "http://127.0.0.1:9420"
RESOURCE = "http://127.0.0.1:9410/mcp"  # canonical URI of this MCP server

mcp = MCPServer(
    "Orders",
    token_verifier=JwtTokenVerifier(),
    auth=AuthSettings(
        issuer_url=ISSUER,  # strings keep the URL without a trailing slash
        resource_server_url=RESOURCE,
        required_scopes=["orders:read"],  # every MCP request needs at least this scope
        validate_token_resource=True,
    ),
)
```

Each setting changes the metadata document or the token checks, and two of them have a trap.

| Setting | Becomes | Gotcha |
| --- | --- | --- |
| *issuer_url* | The *authorization_servers* entry | Pass a string. `AnyHttpUrl("http://127.0.0.1:9420")` adds a trailing slash, so the issuer no longer matches the authorization server metadata. |
| *resource_server_url* | The *resource* field and the base of the metadata URL | Use the public URL that clients call. |
| *required_scopes* | The *scopes_supported* list and the scope every request needs | A token without it gets HTTP 403 without a *scope* parameter. |
| `validate_token_resource=True` | A check that *AccessToken.resource* equals *resource_server_url* | Off by default in 2.3.0, so set it. |

Inside a tool, *get_access_token()* returns the *AccessToken* that our verifier built, so the user identity comes from the token and never from a tool argument.

### 7.2. Validating the JWT Access Token

The MCP server must validate every access token and check that it was issued for this server. The SDK leaves the token format to us, so our *JwtTokenVerifier* does the checks of [RFC 9068 Section 4](https://www.rfc-editor.org/rfc/rfc9068.html#section-4) and returns *None* for a bad token, which the SDK turns into *HTTP 401*.

```text
async def verify_token(self, token: str) -> AccessToken | None:
    try:
        if jwt.get_unverified_header(token).get("typ") not in ("at+jwt", "application/at+jwt"):
            return None
        signing_key = self.jwks_client.get_signing_key_from_jwt(token)
        claims = jwt.decode(
            token,
            signing_key.key,
            algorithms=["RS256"],
            issuer=ISSUER,
            audience=RESOURCE,
            leeway=30,
            options={"require": ["iss", "sub", "aud", "exp", "iat", "client_id"]},
        )
    except jwt.PyJWTError as error:
        print(f"token rejected: {type(error).__name__}: {error}", flush=True)
        return None

    return AccessToken(
        token=token,
        client_id=claims["client_id"],
        scopes=claims.get("scope", "").split(),
        expires_at=claims["exp"],
        resource=RESOURCE,
        subject=claims["sub"],
        claims=claims,
    )
```

The method *jwt.decode()* checks the signature with the issuer’s public key, the *iss*, the *aud* and the *exp* with 30 seconds of leeway. The fixed list `algorithms=["RS256"]` stops tokens signed with another algorithm. The *PyJWKClient* caches the keys and fetches them again for an unknown *kid*, which handles key rotation.

For opaque tokens, the verifier calls the token introspection endpoint instead, which costs one HTTP call per request.

### 7.3. Checking One Scope per Tool

The SDK checks only the server-wide *required_scopes*, so we add a small ASGI middleware that compares the token’s scopes with a map of tool names to scopes. The ASGI parameter is named *asgi_scope* so it does not get mixed up with OAuth scopes.

```text
TOOL_SCOPES = {
    "list_orders": "orders:read",
    "cancel_order": "orders:write",
}

# inside ToolScopeMiddleware.__call__(self, asgi_scope, receive, send)
user = asgi_scope.get("user")  # set by the SDK's bearer-token middleware
# ... read the JSON-RPC body ...
needed = self.needed_scope(body)
if needed and needed not in user.access_token.scopes:
    print(f"denied sub={user.access_token.subject} missing scope={needed}", flush=True)
    await self.send_insufficient_scope(send, needed)
    return

# send_insufficient_scope() builds this header value for HTTP 403
challenge = (
    f'Bearer error="insufficient_scope", scope="{needed}", '
    f'resource_metadata="{RESOURCE_METADATA_URL}", '
    f'error_description="This tool needs the {needed} scope"'
)
```

The method *streamable_http_app()* returns the Starlette app that serves the MCP endpoint and the metadata. We register the middleware with `app.user_middleware.append(Middleware(ToolScopeMiddleware))`, so it runs after the SDK’s bearer token check has set *user*.

The middleware reads the tool name from the body, not from the *Mcp-Name* header (a transport header), because the SDK has not yet checked that the two match. A tool that raised an error instead would return `"isError": true` inside *HTTP 200*, which the client’s OAuth code never sees.

### 7.4. Running the Servers and Testing with curl

We install the pinned versions and start the two servers in separate terminals.

```text
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt

python auth_server.py     # terminal 1
python mcp_server.py      # terminal 2
```

The script *curl_demo.sh* runs the flow by hand. Every POST carries the 2026-07-28 transport headers *MCP-Protocol-Version*, *Mcp-Method* and *Mcp-Name*, which copy the JSON-RPC method and the tool name. The first call has no token.

```text
curl -s -i http://127.0.0.1:9410/mcp \
  -H "Content-Type: application/json" -H "Accept: application/json, text/event-stream" \
  -H "MCP-Protocol-Version: 2026-07-28" \
  -H "Mcp-Method: tools/call" -H "Mcp-Name: list_orders" \
  -d @requests/list_orders.json
```

```text
HTTP/1.1 401 Unauthorized
content-type: application/json
content-length: 74
www-authenticate: Bearer error="invalid_token", error_description="Authentication required", resource_metadata="http://127.0.0.1:9410/.well-known/oauth-protected-resource/mcp"

{"error": "invalid_token", "error_description": "Authentication required"}
```

The *resource_metadata* URL is the part the client needs. The SDK also adds `error="invalid_token"` to a request that had no token, which [RFC 6750 Section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1) says a server should not do, and it sends no *scope*. Clients follow *resource_metadata* in both cases, so discovery can still work. Treat this as a documented SDK behavior rather than a reason to copy the challenge unchanged into a hand-written implementation.

The script *get_token.py* runs the PKCE part and prints the token. The decoded claims show that *aud* is the resource the client asked for, and the token lives for 300 seconds (our example value).

```text
TOKEN=$(python get_token.py http://127.0.0.1:9410/mcp "orders:read")
```

```text
{
  "iss": "http://127.0.0.1:9420",
  "sub": "asha",
  "aud": "http://127.0.0.1:9410/mcp",
  "client_id": "orders-desktop",
  "scope": "orders:read",
  "iat": 1791141866,
  "exp": 1791142166,
  "jti": "a04a4694-88d0-4017-bc92-69ed323d2949"
}
```

With this token, *list_orders* returns only the orders of *asha*. The *cancel_order* call fails with HTTP 403, and a valid token issued for the reports API fails with HTTP 401.

| Call | Token | Status | WWW-Authenticate error | Server log line |
| --- | --- | --- | --- | --- |
| *list_orders* | None | HTTP 401 | *invalid_token* plus *resource_metadata* | – |
| *list_orders* | *orders:read*, audience MCP server | HTTP 200 | – | `tool=list_orders sub=asha client_id=orders-desktop` |
| *cancel_order* | *orders:read*, audience MCP server | HTTP 403 | *insufficient_scope*, `scope="orders:write"` | `denied sub=asha missing scope=orders:write` |
| *list_orders* | *reports:read*, audience reports API | HTTP 401 | *invalid_token* | `token rejected: InvalidAudienceError` |

The HTTP 403 response names the missing scope, which the client needs for step-up.

```text
HTTP/1.1 403 Forbidden
content-type: application/json
www-authenticate: Bearer error="insufficient_scope", scope="orders:write", resource_metadata="http://127.0.0.1:9410/.well-known/oauth-protected-resource/mcp", error_description="This tool needs the orders:write scope"

{"error": "insufficient_scope", "scope": "orders:write"}
```

**Without the *aud* check, any token from the company’s authorization server would open the MCP server.**

### 7.5. Step-Up Authorization from the MCP Client

Real MCP hosts run the flow inside their HTTP client. The SDK’s *OAuthClientProvider* is an *httpx2* auth class that reacts to *HTTP 401* with discovery and sign-in, and to *HTTP 403* with *insufficient_scope* by asking for more scopes. Our demo has no browser, so its redirect handler sends the authorization request itself and reads the code from the redirect.

```text
oauth = OAuthClientProvider(
    server_url=MCP_SERVER_URL,
    client_metadata=OAuthClientMetadata(
        client_name="Orders Desktop",
        redirect_uris=[REDIRECT_URI],
        grant_types=["authorization_code"],
        token_endpoint_auth_method="none",
    ),
    storage=MemoryStorage(),
    redirect_handler=browser.open,
    callback_handler=browser.callback,
)
http_client = httpx2.AsyncClient(
    auth=oauth, event_hooks={"request": [log_request], "response": [log_response]}
)

async with http_client, Client(streamable_http_client(MCP_SERVER_URL, http_client=http_client)) as client:
    result = await client.call_tool("list_orders", {})
    result = await client.call_tool("cancel_order", {"order_id": "ord_1002"})
```

The event hooks print every request. The run starts with the flow from [Section 3](#3-the-flow-from-the-first-call-to-a-tool-result). The *server/discover* request gets *HTTP 401*, and the client signs in with *orders:read*, the only scope in *scopes_supported*. The two tool calls follow.

```text
== call list_orders
--> POST http://127.0.0.1:9410/mcp  tools/call list_orders  (Bearer token)
<-- HTTP 200
--> POST http://127.0.0.1:9410/mcp  tools/list  (Bearer token)
<-- HTTP 200
    result: {"result": [{"id": "ord_1001", "customer": "asha", "total": "49.90", "status": "shipped"}, {"id": "ord_1002", "customer": "asha", "total": "15.00", "status": "pending"}]}

== call cancel_order
--> POST http://127.0.0.1:9410/mcp  tools/call cancel_order  (Bearer token)
<-- HTTP 403
    WWW-Authenticate: Bearer error="insufficient_scope", scope="orders:write", resource_metadata="http://127.0.0.1:9410/.well-known/oauth-protected-resource/mcp", error_description="This tool needs the orders:write scope"
    browser opens /authorize with {"client_id": "orders-desktop", "scope": "orders:read orders:write", "resource": "http://127.0.0.1:9410/mcp", "code_challenge_method": "S256"}
    redirect back to http://127.0.0.1:9499/callback with code, state and iss=http://127.0.0.1:9420
--> POST http://127.0.0.1:9420/token
<-- HTTP 200
    token received: scope='orders:read orders:write' expires_in=300
--> POST http://127.0.0.1:9410/mcp  tools/call cancel_order  (Bearer token)
<-- HTTP 200
    result: {"id": "ord_1002", "customer": "asha", "total": "15.00", "status": "cancelled"}
```

The client handled both challenges without any code of ours. After the HTTP 403 response, it asked for *orders:read orders:write* and retried *cancel_order* once. The extra *tools/list* call after the first tool call fetches the tool’s output schema, which the client uses to validate the structured result.

This demonstration authorization server signs in the same test user and automatically grants consent. The successful retry proves that discovery, PKCE, token validation and scope escalation can connect. It does not test a real login screen, user denial, account switching or an approval gate for a specific order.

Before deployment, test those user flows and key rotation with the actual authorization server. Redact authorization codes and bearer tokens from request logs, and distinguish a failed login from a valid token that lacks permission. Bind any action-specific approval to the user and order in trusted application code.

## 8. Conclusion

MCP server authorization asks little of the server itself. The server publishes its protected resource metadata and rejects a call without a valid token with HTTP 401. It also checks the audience of every token and the scope of each tool. The client does the discovery and the PKCE flow, and the *resource* parameter keeps each token usable at one server only. For our own servers, we start with a small *scopes_supported*, give risky tools their own scope with an HTTP 403 step-up, and get a separate token whenever a tool calls another API.

## 9. References

The MCP links point to revision 2026-07-28, and the RFC links point to the documents MCP builds on.

- [MCP specification 2026-07-28: Authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)

- [MCP specification 2026-07-28: Authorization Server Discovery](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/authorization-server-discovery)

- [MCP specification 2026-07-28: Client Registration](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/client-registration)

- [MCP specification 2026-07-28: Authorization Security Considerations](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization/security-considerations)

- [MCP Security Best Practices (token passthrough, confused deputy, scope minimization)](https://modelcontextprotocol.io/docs/2026-07-28/tutorials/security/security_best_practices)

- [RFC 9728: OAuth 2.0 Protected Resource Metadata (sections 3, 3.3 and 5.1)](https://www.rfc-editor.org/rfc/rfc9728.html)

- [RFC 8414: OAuth 2.0 Authorization Server Metadata, Section 3](https://www.rfc-editor.org/rfc/rfc8414.html#section-3)

- [RFC 8707: Resource Indicators for OAuth 2.0, Section 2](https://www.rfc-editor.org/rfc/rfc8707.html#section-2)

- [RFC 7636: Proof Key for Code Exchange (PKCE)](https://www.rfc-editor.org/rfc/rfc7636.html)

- [RFC 6750: OAuth 2.0 Bearer Token Usage, Section 3.1 (error codes)](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1)

- [RFC 9068: JWT Profile for OAuth 2.0 Access Tokens, Section 4 (validation)](https://www.rfc-editor.org/rfc/rfc9068.html#section-4)

- [RFC 9207: OAuth 2.0 Authorization Server Issuer Identification](https://www.rfc-editor.org/rfc/rfc9207.html)

- [RFC 7591: OAuth 2.0 Dynamic Client Registration Protocol](https://www.rfc-editor.org/rfc/rfc7591.html)

- [The OAuth 2.1 Authorization Framework (IETF draft, revision 16)](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/)

- [OAuth Client ID Metadata Document (IETF draft, revision 02)](https://datatracker.ietf.org/doc/draft-ietf-oauth-client-id-metadata-document/)

- [MCP Python SDK: Authorization](https://py.sdk.modelcontextprotocol.io/run/authorization/)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/mcp-server-authorization-example)
