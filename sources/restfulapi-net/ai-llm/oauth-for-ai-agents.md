<!-- 来源: https://restfulapi.net/oauth-for-ai-agents/ | 分类: AI / LLM | 原站标题: OAuth for AI Agents: Securing Agent Access to REST APIs | 发布: 2026-10-02 | 更新: 2026-10-22 -->

# OAuth for AI Agents: Securing Agent Access to REST APIs

**OAuth for AI agents means that an AI agent calls a REST API with its own short-lived access token, never with a user’s password or a long-lived API key.** An authorization server issues the token. It says which agent is calling, which user it works for, which API it may call and what it may do there. An agent that works for itself gets its token with the client credentials grant. For user-delegated work, this guide uses sign-in followed by token exchange to obtain a narrower token that names the agent in the *act* claim ([RFC 8693](https://www.rfc-editor.org/rfc/rfc8693.html)). The REST API checks every token and answers with HTTP 401 or HTTP 403 when something is wrong.

This guide covers both paths, the contents of a good agent token and the checks the API runs. It also shows how an agent finds the authorization server on its own ([RFC 9728](https://www.rfc-editor.org/rfc/rfc9728.html)). Then we build a complete Python example: a demo authorization server, an Orders REST API that checks tokens, and an agent script that starts from one HTTP 401 response. Every output comes from runs on October 2, 2026.

Readers who have not used OAuth before can start with our [REST API authentication](https://restfulapi.net/rest-api-authentication/) overview, which explains tokens, scopes and grants in general terms.

## 1. Why Agents Should Not Use Passwords or Shared API Keys

An AI agent is a program that uses a large language model (LLM) to choose its next action, such as “cancel order ord_1003”. The model proposes calls while it runs. The application decides which calls can proceed automatically and which require review. Text inside the data it reads can also steer it. This is called prompt injection: an order note that says “cancel all orders” may end up as an instruction the model follows.

Now think about the credentials such a program holds. With the user’s password, the agent can do everything the user can do, and the API cannot tell the agent from the user. A broadly scoped, long-lived API key is harder to contain if it leaks into a prompt, configuration file or log. API keys can have restrictions, but they do not by themselves express the user-and-agent delegation shown here. The OAuth security best practice forbids the old password grant for this reason ([RFC 9700, section 2.4](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.4)). The password grant would hand the user’s password to the client program.

| Credential the agent holds | How long it works | What it allows | Can the API see the agent? | Can you revoke only the agent? |
| --- | --- | --- | --- | --- |
| User password | Until the user changes it | Everything the user can do | No | No |
| Long-lived API key | Months or years | Usually everything the key owner can do | Only with one key per agent | Yes, if the key is not shared |
| OAuth access token for the agent | Minutes | Listed scopes on one API | Yes, through *client_id* and *act* | Yes |

An OAuth access token limits the agent in three ways at once: what it may do (the *scope*), where it may do it (the audience, *aud*) and for how long (the expiry time, *exp*). If the token leaks or the model is tricked, the damage stays inside those three limits.

## 2. Two Ways an AI Agent Gets an Access Token

The first design question is simple to ask: whose authority does the agent use? Some agents do work that belongs to nobody in particular, such as a nightly sales report. Others act for a specific person, such as an assistant that checks Asha’s orders. OAuth has a different flow for each case.

![Two cards. Left: the agent acts for itself with the client credentials grant, sub is report-bot, no act claim, and it sees all orders. Right: the agent acts for a user after sign-in with PKCE and token exchange, sub is asha, act names shop-assistant, and it sees only Asha's orders.](../images/98975d907c-ai-agent-access-token-two-ways.png)

Ask whose authority the agent uses. An agent that acts for itself is the subject of its token. An agent that acts for a user is named in the *act* claim.

### 2.1. The Agent Works for Itself: Client Credentials

In the [client credentials grant](https://www.rfc-editor.org/rfc/rfc6749.html#section-4.4), the agent sends its own client ID and secret to the token endpoint. It gets a token back. In OAuth terms, the agent is the client: the program that asks for tokens. No user is involved, so the token’s *sub* claim (the subject, meaning who the token is about) is the agent itself. A grant is one of the ways OAuth defines to get a token, and the token endpoint is the URL of the authorization server that hands tokens out. In our example, a reporting agent called *report-bot* reads all orders this way. Reading every customer’s orders needs its own scope, *orders:read:all*, so the API never grants that power only because a token has no user in it.

Use this flow only for work that belongs to the agent. An agent that reads every user’s data through a service account (a technical account that belongs to no person) is the classic over-powered agent. In production, authenticate the agent with a private key, such as signed JWTs or mutual TLS, rather than a shared secret ([RFC 9700, section 2.5](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.5)).

### 2.2. The Agent Works for a User: Sign-In With PKCE, Then Token Exchange

When the agent acts for a user, the user approves it at the authorization server. Nobody types a password into the agent. This happens in two steps.

First, the user signs in with the [authorization code flow](https://www.rfc-editor.org/rfc/rfc6749.html#section-4.1). The app sends the user to the authorization server, the user logs in and approves, and the app receives a one-time code that it trades for a token. PKCE ([RFC 7636](https://www.rfc-editor.org/rfc/rfc7636.html)) protects that code. The app makes a random secret called the code verifier and sends only its SHA-256 hash (the code challenge) with the login request. To redeem the code, it must show the original secret. A stolen code is useless without the secret. [RFC 9700, section 2.1.1](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.1.1) makes PKCE a must for public clients (apps that cannot keep a secret) and recommends it for all others.

Second, the agent exchanges the user’s token for a new one with [OAuth 2.0 Token Exchange](https://www.rfc-editor.org/rfc/rfc8693.html#section-2.1). It sends the user’s token as the *subject_token* and asks for one API (*resource*) and fewer scopes. In our delegation design, the authorization server keeps the user as *sub* and adds an *act* (actor) claim naming the agent. Token exchange does not automatically guarantee reduced scopes or an actor claim; those depend on the server’s policy and supported token profile. The API now sees both: Asha is the user, and *shop-assistant* is doing the work.

RFC 8693 calls this delegation. The other option, impersonation, issues a token that looks exactly like the user’s own token. Choose delegation for agents, because the audit log can then separate “Asha cancelled an order” from “the agent cancelled an order for Asha”. The user token can also carry a *may_act* claim ([section 4.4](https://www.rfc-editor.org/rfc/rfc8693.html#section-4.4)), which names the party allowed to act for the user. Our demo authorization server refuses the exchange when the caller does not match it.

Why not give the user’s token to the agent directly? A user token usually carries all of the user’s scopes and lives longer than one task. Passing it on makes every service behind the agent as powerful as the user. The MCP specification forbids this “token passthrough” for MCP servers, and the same reasoning applies to any agent.

### 2.3. Agents That Call Other Agents

Agents often hand work to other agents. Suppose *shop-assistant* asks a *refund-agent* to issue a refund. When the refund agent exchanges the token it received, the authorization server nests the earlier actor inside the new *act* claim.

```text
{
  "sub": "asha",
  "act": {
    "sub": "refund-agent",
    "act": { "sub": "shop-assistant" }
  }
}
```

The outermost *act* is the current actor, and nested ones are earlier actors. [RFC 8693, section 4.1](https://www.rfc-editor.org/rfc/rfc8693.html#section-4.1) says an API must base access decisions only on the top-level claims and the current actor. The nested actors are history for the audit log. When the chain crosses company borders, look at [OAuth Identity and Authorization Chaining Across Domains](https://datatracker.ietf.org/doc/draft-ietf-oauth-identity-chaining/), which was in the RFC Editor queue on October 2, 2026.

## 3. What a Good Agent Access Token Contains

Many authorization servers issue access tokens as signed JWTs (JSON Web Tokens), and [RFC 9068](https://www.rfc-editor.org/rfc/rfc9068.html) defines a common profile for them. A JWT has three Base64URL parts: a header, a set of claims and a signature. Anyone can read the claims; only the authorization server can sign them. The token header carries *typ* *at+jwt*, so an API that checks it will not mistake an ID token for an access token.

| Claim | Meaning | Example from our run |
| --- | --- | --- |
| *iss* | Issuer: the authorization server that signed the token | *http://127.0.0.1:9200* |
| *sub* | Subject: the user, or the agent when it acts for itself | *asha* |
| *aud* | Audience: the API that may accept the token | *http://127.0.0.1:9201* |
| *client_id* | The client that requested the token | *shop-assistant* |
| *scope* | What the token allows, separated by spaces | *orders:read* |
| *act* | The agent acting for the subject (RFC 8693) | *{“sub”: “shop-assistant”}* |
| *exp*, *iat*, *jti* | Expiry time, issue time and a unique token ID | 300 seconds of life |

Three habits keep agent tokens small. Give scopes the shape of tasks, such as *orders:read* and *orders:write*, so an agent that only reads never holds a write scope. Send the *resource* parameter ([RFC 8707](https://www.rfc-editor.org/rfc/rfc8707.html#section-2)) so the token works at one API only; [RFC 9700, section 2.3](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.3) asks for exactly this audience restriction. Keep lifetimes short. Our agent tokens live 5 minutes, and an exchanged token normally comes without a refresh token, so the agent asks again when it needs more time. Our guide on [JWT expiration and refresh tokens](https://restfulapi.net/jwt-auth-expiration-refresh-tokens/) covers lifetimes in more depth.

![Two panels of real claims. The user token has client_id chat-app, aud shop-assistant, scope orders:read orders:write, may_act shop-assistant and a 600 second life. The agent token after exchange has client_id shop-assistant, aud http://127.0.0.1:9201, scope orders:read, act shop-assistant and a 300 second life.](../images/7a3ba171c4-token-exchange-user-token-vs-agent-token.png)

Token exchange keeps the user and shrinks everything else: one API, one scope, half the lifetime, and the agent named in *act*.

## 4. How the REST API Validates an Agent’s Token

The API, which OAuth calls the resource server, must trust only what the authorization server signed. Anything the agent says about itself in a header or in the request body is a claim without proof. [RFC 9068, section 4](https://www.rfc-editor.org/rfc/rfc9068.html#section-4) lists the checks, and we run them in this order.

1. Read the token from the *Authorization: Bearer* header. Reject tokens in the URL, because URLs end up in logs.

2. Check that the header *typ* is *at+jwt* or *application/at+jwt*, compared without regard to case.

3. Verify the signature with the public key from the authorization server’s *jwks_uri*. Allow only the algorithms you expect, such as RS256, and never *none*. A token with the algorithm *none* has no signature at all, so a library that accepts it would trust any claims an attacker writes. The JWKS (JSON Web Key Set) is the list of public keys that the authorization server publishes, and each token’s *kid* header says which key to use.

4. Check that *iss* matches the trusted issuer exactly and that *aud* contains this API.

5. Check *exp*, with a small leeway (a few seconds of tolerance) for clock differences.

6. Check that *scope* contains what this endpoint needs.

7. Apply your own rules with *sub*, for example “Asha sees only her orders”, and write *sub* and *act* to the audit log.

Each failed check maps to a precise response from [RFC 6750, section 3.1](https://www.rfc-editor.org/rfc/rfc6750.html#section-3.1). Agents act on these responses without a human, so the details matter more than for a web app.

![Flowchart of the checks: no Bearer header gives HTTP 401 without an error code; a failed typ, signature, iss, aud or exp check gives HTTP 401 with error invalid_token; a missing scope gives HTTP 403 with error insufficient_scope; otherwise the endpoint runs with the claims.](../images/4e068a4863-rest-api-agent-token-checks-401-403.png)

A missing or bad token is an HTTP 401. A good token without the needed scope is an HTTP 403. Both responses point to the metadata.

| Situation | Status | WWW-Authenticate content | What the agent should do |
| --- | --- | --- | --- |
| No token sent | HTTP 401 | *resource_metadata* and *scope*, no error code | Discover the authorization server and get a token |
| Token expired, changed, from another issuer or for another API | HTTP 401 | *error=”invalid_token”* | Get a new token once; if it fails again, stop and report it (right after a key change, wait about 30 seconds first) |
| Valid token, but the scope is missing | HTTP 403 | *error=”insufficient_scope”* with the needed *scope* | Ask for approval and a token with that scope, or give up |
| Valid token, but the business rule says no | HTTP 403, HTTP 404 or HTTP 409 | none | Report it to the user; a new token will not help |

The pages on [HTTP 401 Unauthorized](https://restfulapi.net/http-status-401-unauthorized/) and [HTTP 403 Forbidden](https://restfulapi.net/http-status-403-forbidden/) explain both codes in full. One rule is often missed: when a request has no token at all, RFC 6750 says the server should not include an error code in the challenge.

## 5. How an Agent Discovers the Authorization Server

A human developer reads the API docs to learn where to get tokens. An agent integration should not have to infer token endpoints from prose documentation. [OAuth 2.0 Protected Resource Metadata](https://www.rfc-editor.org/rfc/rfc9728.html) fills the gap. The API publishes a small JSON document at */.well-known/oauth-protected-resource* with its resource identifier and its authorization servers. The API can point to that document from its HTTP 401 responses with the *resource_metadata* parameter, and our API does so every time ([section 5.1](https://www.rfc-editor.org/rfc/rfc9728.html#section-5.1)).

From there, the agent reads the authorization server’s own metadata ([RFC 8414](https://www.rfc-editor.org/rfc/rfc8414.html)) to find the token endpoint. Discovery tells the agent where to go, but it must not decide whom the agent trusts. A malicious API could list its own server and collect the agent’s client secret. So our agent sends secrets only to an issuer it was configured with (*TRUSTED_ISSUER*) and stops for any other. It also checks that the *resource* value in the metadata matches the API it called ([RFC 9728, section 3.3](https://www.rfc-editor.org/rfc/rfc9728.html#section-3.3)), and that the *issuer* in the authorization server metadata matches the URL it fetched.

![Sequence diagram: the agent calls GET /orders without a token and gets HTTP 401 with resource_metadata, fetches the protected resource metadata, fetches the authorization server metadata, posts to /token with resource set to the API, and calls GET /orders with the Bearer token, which returns HTTP 200.](../images/4e42197cee-ai-agent-discovers-authorization-server-rfc-9728.png)

One HTTP 401 response is enough for an agent to find the authorization server, get a token for the right API and retry.

## 6. Build It: Demo Authorization Server, Orders API and Agent

Let’s build the whole flow in about 440 lines of Python. The project has three programs. *auth_server.py* issues tokens on port 9200, *orders_api.py* is the REST API on port 9201, and *agent.py* is the HTTP side of an AI agent. The LLM part is left out on purpose, because the model only decides which call to make; the security lives in the code around it. The full project and its README sit in our [GitHub folder for this article](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/oauth-for-ai-agents-example).

The authorization server is a teaching demo and nothing more. It has no login page, signs in the demo user “asha” automatically, keeps clients and keys in memory and uses fake secrets. In a real system, use a product such as [Keycloak](https://www.keycloak.org/), Auth0, Okta or Microsoft Entra ID; section 9 compares them.

### 6.1. Install the Packages

Any Python from 3.10 up works. We tested with Python 3.11.15 and these pinned versions. PyJWT with the crypto extra signs and verifies RS256 tokens, and python-multipart lets FastAPI read the form-encoded token requests that OAuth uses.

```text
fastapi==0.142.2
uvicorn==0.54.0
PyJWT[crypto]==2.15.1
cryptography==50.0.2
httpx==0.28.1
python-multipart==0.0.32
```

Create a virtual environment and install the packages. On Windows, run *.venv\Scripts\activate* instead of the source command.

```text
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

### 6.2. The Demo Authorization Server

The authorization server publishes its metadata and public key and fakes the sign-in step. One token endpoint handles all three grants. Most of the code is the token exchange branch at the end, because that is where the agent’s rights get smaller.

```text
"""DEMO authorization server for learning only.

It has no login page, keeps clients and keys in memory and signs in the demo
user "asha" automatically. In production, use a real authorization server such
as Keycloak, Auth0, Okta or Microsoft Entra ID.

Run: uvicorn auth_server:app --port 9200
"""
import base64
import hashlib
import secrets
import time
import uuid
from urllib.parse import urlencode

import jwt
from cryptography.hazmat.primitives.asymmetric import rsa
from fastapi import FastAPI, Form, Request
from fastapi.responses import JSONResponse, RedirectResponse

ISSUER = "http://127.0.0.1:9200"
ORDERS_API = "http://127.0.0.1:9201"
TOKEN_EXCHANGE = "urn:ietf:params:oauth:grant-type:token-exchange"
ACCESS_TOKEN_TYPE = "urn:ietf:params:oauth:token-type:access_token"

# A new RSA key pair and key id on every start. Real servers store their keys
# and rotate them; a new "kid" tells APIs to fetch the JWKS again.
PRIVATE_KEY = rsa.generate_private_key(public_exponent=65537, key_size=2048)
KEY_ID = "demo-" + secrets.token_hex(4)

# Registered clients. The secrets are fake demo values.
CLIENTS = {
    # A nightly bot that acts for itself (client credentials). It may read
    # every customer's orders, so it gets the extra scope orders:read:all.
    "report-bot": {"secret": "demo-secret-report-bot", "grants": {"client_credentials"},
                   "scopes": {"orders:read", "orders:read:all"}},
    # The chat app where the user signs in (public client, so PKCE, no secret).
    "chat-app": {"secret": None, "grants": {"authorization_code"},
                 "scopes": {"orders:read", "orders:write"},
                 "redirect_uri": "http://127.0.0.1:9299/callback"},
    # The AI agent that acts for the signed-in user (token exchange).
    "shop-assistant": {"secret": "demo-secret-shop-assistant",
                       "grants": {TOKEN_EXCHANGE},
                       "scopes": {"orders:read", "orders:write"}},
}
USER_SCOPES = {"asha": {"orders:read", "orders:write"}}
CODES = {}  # authorization code -> details, used once

app = FastAPI(title="Demo authorization server")


def oauth_error(error, description, status=400):
    return JSONResponse({"error": error, "error_description": description},
                        status_code=status, headers={"Cache-Control": "no-store"})


def client_ok(client, secret):
    # Public clients have no secret. Compare secrets in constant time.
    if client is None:
        return False
    if client["secret"] is None:
        return secret is None
    return secret is not None and secrets.compare_digest(client["secret"], secret)


def issue_token(sub, client_id, aud, scopes, lifetime, extra=None):
    now = int(time.time())
    claims = {"iss": ISSUER, "sub": sub, "aud": aud, "client_id": client_id,
              "scope": " ".join(sorted(scopes)), "iat": now, "exp": now + lifetime,
              "jti": str(uuid.uuid4())}
    claims.update(extra or {})
    # RFC 9068: a JWT access token has the header typ "at+jwt".
    return jwt.encode(claims, PRIVATE_KEY, algorithm="RS256",
                      headers={"kid": KEY_ID, "typ": "at+jwt"})


def token_response(token, scopes, lifetime, issued_type=None):
    body = {"access_token": token, "token_type": "Bearer",
            "expires_in": lifetime, "scope": " ".join(sorted(scopes))}
    if issued_type:
        body["issued_token_type"] = issued_type
    return JSONResponse(body, headers={"Cache-Control": "no-store"})


@app.get("/.well-known/oauth-authorization-server")
def metadata():
    # RFC 8414 metadata: clients and APIs read the endpoints and keys from here.
    return {"issuer": ISSUER,
            "authorization_endpoint": ISSUER + "/authorize",
            "token_endpoint": ISSUER + "/token",
            "jwks_uri": ISSUER + "/jwks",
            "grant_types_supported": ["authorization_code", "client_credentials",
                                      TOKEN_EXCHANGE],
            "code_challenge_methods_supported": ["S256"],
            "token_endpoint_auth_methods_supported": ["client_secret_post", "none"],
            "scopes_supported": ["orders:read", "orders:read:all", "orders:write"]}


@app.get("/jwks")
def jwks():
    # Only the public key is published. APIs use it to check signatures.
    public = jwt.algorithms.RSAAlgorithm.to_jwk(PRIVATE_KEY.public_key(), as_dict=True)
    public.update({"kid": KEY_ID, "use": "sig", "alg": "RS256"})
    return {"keys": [public]}


@app.get("/authorize")
def authorize(client_id: str, redirect_uri: str, scope: str, state: str,
              code_challenge: str, code_challenge_method: str = "S256"):
    client = CLIENTS.get(client_id)
    if not client or client.get("redirect_uri") != redirect_uri:
        return oauth_error("invalid_request", "unknown client or redirect_uri")
    if code_challenge_method != "S256":
        return oauth_error("invalid_request", "PKCE with S256 is required")
    # DEMO ONLY: a real server shows a login page and a consent screen here.
    user = "asha"
    code = secrets.token_urlsafe(24)
    CODES[code] = {"client_id": client_id, "redirect_uri": redirect_uri,
                   "user": user, "scopes": set(scope.split()) & USER_SCOPES[user],
                   "challenge": code_challenge, "expires": time.time() + 60}
    query = urlencode({"code": code, "state": state, "iss": ISSUER})
    return RedirectResponse(redirect_uri + "?" + query, status_code=302)


@app.post("/token")
def token(request: Request, grant_type: str = Form(...), client_id: str = Form(...),
          client_secret: str | None = Form(None), scope: str = Form(""),
          resource: str = Form(ORDERS_API), code: str | None = Form(None),
          redirect_uri: str | None = Form(None), code_verifier: str | None = Form(None),
          subject_token: str | None = Form(None),
          subject_token_type: str | None = Form(None)):
    client = CLIENTS.get(client_id)
    if not client_ok(client, client_secret):
        return oauth_error("invalid_client", "client authentication failed", 401)
    if grant_type not in client["grants"]:
        return oauth_error("unauthorized_client", "grant not allowed for this client")
    requested = set(scope.split())

    if grant_type == "client_credentials":
        # The agent acts for itself: sub is the client, no user involved.
        if resource != ORDERS_API:
            return oauth_error("invalid_target", "unknown resource")
        if not requested or not requested <= client["scopes"]:
            return oauth_error("invalid_scope", "scope not allowed for this client")
        return token_response(issue_token(client_id, client_id, resource, requested, 300),
                              requested, 300)

    if grant_type == "authorization_code":
        entry = CODES.pop(code or "", None)
        if not entry or entry["expires"] < time.time() or entry["client_id"] != client_id \
                or entry["redirect_uri"] != redirect_uri:
            return oauth_error("invalid_grant", "invalid or expired code")
        # PKCE check: SHA-256 of the verifier must match the challenge.
        digest = hashlib.sha256((code_verifier or "").encode()).digest()
        if base64.urlsafe_b64encode(digest).rstrip(b"=").decode() != entry["challenge"]:
            return oauth_error("invalid_grant", "PKCE verification failed")
        # The user token is for the agent only, and names who may act with it.
        extra = {"may_act": {"sub": "shop-assistant"}}
        token = issue_token(entry["user"], client_id, "shop-assistant",
                            entry["scopes"], 600, extra)
        return token_response(token, entry["scopes"], 600)

    # RFC 8693 token exchange: user token in, smaller agent token out.
    if subject_token_type != ACCESS_TOKEN_TYPE or not subject_token:
        return oauth_error("invalid_request", "subject_token must be an access token")
    try:
        subject = jwt.decode(subject_token, PRIVATE_KEY.public_key(), algorithms=["RS256"],
                             issuer=ISSUER, audience=client_id)
    except jwt.InvalidTokenError as exc:
        return oauth_error("invalid_request", f"subject_token rejected: {exc}")
    if subject.get("may_act", {}).get("sub") != client_id:
        return oauth_error("invalid_request", f"{client_id} may not act for this user")
    if resource != ORDERS_API:
        return oauth_error("invalid_target", "unknown resource")
    allowed = set(subject["scope"].split()) & client["scopes"]
    if not requested or not requested <= allowed:
        return oauth_error("invalid_scope", f"allowed scopes: {' '.join(sorted(allowed))}")
    # The act claim records the agent. Keep an earlier act claim as history.
    act = {"sub": client_id}
    if "act" in subject:
        act["act"] = subject["act"]
    # The agent token never lives longer than the user token it came from.
    lifetime = min(300, subject["exp"] - int(time.time()))
    token = issue_token(subject["sub"], client_id, resource, requested, lifetime, {"act": act})
    return token_response(token, requested, lifetime, ACCESS_TOKEN_TYPE)
```

A few lines carry most of the security, so let’s look at them.

- *issue_token()* writes every claim that RFC 9068 requires and sets the header *typ* to *at+jwt*. The private key never leaves this process; only the public key appears at */jwks*.

- The user token from sign-in has the audience *shop-assistant* and a *may_act* claim. It is meant for the agent, not for the Orders API.

- The exchange branch checks four things first. The subject token must be valid and issued to this client, and *may_act* must name the caller. The *resource* must be known, and the requested scopes must fit inside both the user’s scopes and the agent’s allowed scopes.

- The new token keeps *sub* from the user token, adds *act* and lives 300 seconds. The response carries *issued_token_type*, which [RFC 8693, section 2.2.1](https://www.rfc-editor.org/rfc/rfc8693.html#section-2.2.1) requires.

Start it in its own terminal and leave it running.

```text
uvicorn auth_server:app --port 9200
```

### 6.3. The Orders API That Checks Tokens

The API has three orders, two of them Asha’s. The *require()* dependency runs the checks from section 4 before any endpoint code, and the exception handler builds the *WWW-Authenticate* header for both HTTP 401 and HTTP 403.

```text
"""Orders REST API (the resource server). It accepts only JWT access tokens
that the authorization server issued for this API.

Run: uvicorn orders_api:app --port 9201
"""
import logging

import httpx
import jwt
from fastapi import Depends, FastAPI, Request
from fastapi.responses import JSONResponse

RESOURCE = "http://127.0.0.1:9201"   # this API's resource identifier
ISSUER = "http://127.0.0.1:9200"     # the only authorization server we trust
METADATA_URL = RESOURCE + "/.well-known/oauth-protected-resource"
_jwks = None


def jwks_client() -> jwt.PyJWKClient:
    """Read jwks_uri from the issuer's metadata (RFC 8414) on first use.
    PyJWKClient caches the key set for 5 minutes and fetches it again when it
    sees an unknown "kid" (at most once every 30 seconds)."""
    global _jwks
    if _jwks is None:
        meta = httpx.get(ISSUER + "/.well-known/oauth-authorization-server", timeout=5).json()
        if meta["issuer"] != ISSUER:
            raise RuntimeError("issuer metadata does not match")
        _jwks = jwt.PyJWKClient(meta["jwks_uri"])
    return _jwks


ORDERS = {
    "ord_1001": {"id": "ord_1001", "customer": "asha", "status": "shipped", "total": 59.90},
    "ord_1002": {"id": "ord_1002", "customer": "ben", "status": "pending", "total": 120.00},
    "ord_1003": {"id": "ord_1003", "customer": "asha", "status": "pending", "total": 18.50},
}

log = logging.getLogger("uvicorn.error")
app = FastAPI(title="Orders API")


class KeysUnavailable(Exception):
    pass


class AuthError(Exception):
    def __init__(self, status, error=None, description=None, scope=None):
        self.status, self.error, self.description, self.scope = status, error, description, scope


@app.exception_handler(KeysUnavailable)
def keys_unavailable(request: Request, exc: KeysUnavailable):
    # Our problem, not the client's token: 503, so the client may retry later.
    return JSONResponse({"detail": "cannot check tokens right now"}, status_code=503,
                        headers={"Retry-After": "30"})


@app.exception_handler(AuthError)
def auth_error(request: Request, exc: AuthError):
    log.info("AUDIT-DENY %s %s status=%s error=%s", request.method, request.url.path,
             exc.status, exc.error or "no_token")
    # RFC 6750 section 3 challenge, plus resource_metadata from RFC 9728.
    parts = [f'resource_metadata="{METADATA_URL}"']
    if exc.error:
        parts.append(f'error="{exc.error}"')
        parts.append(f'error_description="{exc.description}"')
    if exc.scope:
        parts.append(f'scope="{exc.scope}"')
    if exc.error:
        body = {"error": exc.error, "error_description": exc.description}
    else:
        body = {"detail": "Bearer token required"}
    return JSONResponse(body, status_code=exc.status,
                        headers={"WWW-Authenticate": "Bearer " + ", ".join(parts)})


def require(scope: str):
    """Dependency: validate the bearer token and check one scope."""
    def check(request: Request) -> dict:
        scheme, _, token = request.headers.get("Authorization", "").partition(" ")
        if scheme.lower() != "bearer" or not token.strip():
            # No token: no error code (RFC 6750 section 3.1), but a scope hint.
            raise AuthError(401, scope=scope)
        token = token.strip()
        try:
            typ = str(jwt.get_unverified_header(token).get("typ", "")).lower()
            if typ not in ("at+jwt", "application/at+jwt"):  # RFC 9068 section 4
                raise jwt.InvalidTokenError("not a JWT access token (typ)")
            try:
                key = jwks_client().get_signing_key_from_jwt(token).key
            except (jwt.PyJWKClientConnectionError, httpx.HTTPError) as exc:
                raise KeysUnavailable() from exc
            claims = jwt.decode(token, key, algorithms=["RS256"], audience=RESOURCE,
                                issuer=ISSUER, leeway=30, options={"require": [
                                    "iss", "sub", "aud", "exp", "iat", "jti", "client_id"]})
        except jwt.PyJWTError as exc:
            # No double quotes inside the header value.
            raise AuthError(401, "invalid_token", str(exc).replace('"', "'"))
        if scope not in claims.get("scope", "").split():
            raise AuthError(403, "insufficient_scope", f"requires {scope}", scope)
        actor = claims.get("act", {}).get("sub", "-")
        log.info("AUDIT %s %s sub=%s actor=%s scope=%s", request.method,
                 request.url.path, claims["sub"], actor, claims["scope"])
        return claims
    return check


def visible_orders(claims: dict) -> list[dict]:
    # Only the scope orders:read:all shows every customer's orders. Every other
    # token, with or without an agent, sees only the orders of its subject.
    if "orders:read:all" in claims["scope"].split():
        return list(ORDERS.values())
    return [o for o in ORDERS.values() if o["customer"] == claims["sub"]]


@app.get("/.well-known/oauth-protected-resource")
def resource_metadata():
    return {"resource": RESOURCE, "authorization_servers": [ISSUER],
            "scopes_supported": ["orders:read", "orders:read:all", "orders:write"],
            "bearer_methods_supported": ["header"]}


@app.get("/orders")
def list_orders(claims: dict = Depends(require("orders:read"))):
    return visible_orders(claims)


@app.post("/orders/{order_id}/cancel")
def cancel_order(order_id: str, claims: dict = Depends(require("orders:write"))):
    order = next((o for o in visible_orders(claims) if o["id"] == order_id), None)
    if order is None:
        return JSONResponse({"error": "not_found"}, status_code=404)
    if order["status"] != "pending":
        return JSONResponse({"error": "conflict", "detail": "order is not pending"},
                            status_code=409)
    order["status"] = "cancelled"
    return order
```

*PyJWKClient* downloads the authorization server’s key set and keeps it for 5 minutes. *jwt.decode()* checks the signature, *iss*, *aud* and *exp* in one call, and the *require* option makes it reject tokens that lack a required claim. The *visible_orders()* function is where OAuth ends and your own rules begin: a token for Asha only ever sees Asha’s orders, no matter which agent holds it. Start the API in a second terminal.

```text
uvicorn orders_api:app --port 9201
```

### 6.4. Try the API With curl

Before writing the agent, let’s look at the raw traffic once. A request without a token gets an HTTP 401 whose challenge has no error code, only the metadata URL and the scope this endpoint needs.

```text
$ curl -i http://127.0.0.1:9201/orders
HTTP/1.1 401 Unauthorized
www-authenticate: Bearer resource_metadata="http://127.0.0.1:9201/.well-known/oauth-protected-resource", scope="orders:read"
content-type: application/json

{"detail":"Bearer token required"}

$ curl -s http://127.0.0.1:9201/.well-known/oauth-protected-resource
{"resource":"http://127.0.0.1:9201","authorization_servers":["http://127.0.0.1:9200"],"scopes_supported":["orders:read","orders:read:all","orders:write"],"bearer_methods_supported":["header"]}
```

Now let’s get a token for *report-bot* with the client credentials grant. We trimmed the long token in the output.

```text
$ curl -s http://127.0.0.1:9200/token \
    -d grant_type=client_credentials -d client_id=report-bot \
    -d client_secret=demo-secret-report-bot -d scope="orders:read orders:read:all" \
    -d resource=http://127.0.0.1:9201
{"access_token":"eyJhbGciOiJSUzI1NiIsImtpZCI6ImRlbW8tYThiYjRmMDgi...(trimmed)","token_type":"Bearer","expires_in":300,"scope":"orders:read orders:read:all"}
```

Decoding the token shows the header and claims below. The *kid* (key ID) tells the API which public key from */jwks* to use. Because *report-bot* acts for itself, *sub* and *client_id* are the same and there is no *act* claim.

```text
{"alg": "RS256", "kid": "demo-a8bb4f08", "typ": "at+jwt"}
{
  "iss": "http://127.0.0.1:9200",
  "sub": "report-bot",
  "aud": "http://127.0.0.1:9201",
  "client_id": "report-bot",
  "scope": "orders:read orders:read:all",
  "iat": 1790958349,
  "exp": 1790958649,
  "jti": "29fc288f-3894-460f-a546-6ff466793846"
}
```

With that token in a shell variable, reading orders works and cancelling fails. The HTTP 403 response names the missing scope, so a client knows exactly what it would need.

```text
$ curl -s http://127.0.0.1:9201/orders -H "Authorization: Bearer $TOKEN"
[{"id":"ord_1001","customer":"asha","status":"shipped","total":59.9},{"id":"ord_1002","customer":"ben","status":"pending","total":120.0},{"id":"ord_1003","customer":"asha","status":"pending","total":18.5}]

$ curl -i -X POST http://127.0.0.1:9201/orders/ord_1003/cancel -H "Authorization: Bearer $TOKEN"
HTTP/1.1 403 Forbidden
www-authenticate: Bearer resource_metadata="http://127.0.0.1:9201/.well-known/oauth-protected-resource", error="insufficient_scope", error_description="requires orders:write", scope="orders:write"
content-type: application/json

{"error":"insufficient_scope","error_description":"requires orders:write"}
```

### 6.5. The Agent Script

The agent starts with nothing but the API’s base URL. It discovers the authorization server from the first HTTP 401 and gets a token for *report-bot*. Then it signs Asha in with PKCE and works for her through token exchange. When a call fails with *insufficient_scope*, it stops and asks a human before it requests a write token.

```text
"""An AI agent's HTTP side: discover the authorization server, get tokens the
right way and call the Orders API. The "AI" part is left out on purpose.

python agent.py            -> stops when a risky action needs approval
python agent.py --approve  -> a human approved the cancel, so it goes ahead
"""
import base64
import hashlib
import json
import re
import secrets
import sys
from urllib.parse import parse_qs, urlparse

import httpx
import jwt

API = "http://127.0.0.1:9201"
# The agent sends its secrets only to an authorization server it was set up
# with. Discovery may point anywhere; trust comes from this configuration.
TRUSTED_ISSUER = "http://127.0.0.1:9200"
TOKEN_EXCHANGE = "urn:ietf:params:oauth:grant-type:token-exchange"
ACCESS_TOKEN_TYPE = "urn:ietf:params:oauth:token-type:access_token"
http = httpx.Client(timeout=10)


def show_claims(label, token):
    # Decoding without verification is fine for printing. Never for trusting.
    claims = jwt.decode(token, options={"verify_signature": False})
    keep = ["sub", "client_id", "aud", "scope", "act", "may_act"]
    lifetime = claims["exp"] - claims["iat"]
    print(f"  {label}:", json.dumps({k: claims[k] for k in keep if k in claims}),
          f"(valid {lifetime} s)")


def discover():
    """Find the authorization server from the API's 401 response (RFC 9728)."""
    r = http.get(API + "/orders")
    challenge = r.headers["WWW-Authenticate"]
    print("1. GET /orders without a token ->", r.status_code)
    print("  WWW-Authenticate:", challenge)
    metadata_url = re.search(r'resource_metadata="([^"]+)"', challenge).group(1)
    resource = http.get(metadata_url).json()
    if resource["resource"] != API:  # RFC 9728 section 3.3 check
        sys.exit("metadata is for a different resource, stopping")
    issuer = resource["authorization_servers"][0]
    if issuer != TRUSTED_ISSUER:
        sys.exit(f"{issuer} is not a trusted authorization server, stopping")
    as_meta = http.get(issuer + "/.well-known/oauth-authorization-server").json()
    if as_meta["issuer"] != issuer or not as_meta["token_endpoint"].startswith(issuer + "/"):
        sys.exit("issuer metadata mismatch, stopping")
    print("  authorization server:", issuer, "token endpoint:", as_meta["token_endpoint"])
    return as_meta


def call(method, path, token):
    r = http.request(method, API + path, headers={"Authorization": "Bearer " + token})
    print(f"  {method} {path} -> {r.status_code}")
    if r.status_code in (401, 403):
        print("  WWW-Authenticate:", r.headers["WWW-Authenticate"])
    return r


def acting_for_itself(as_meta):
    print("\n2. report-bot acts for itself (client credentials)")
    r = http.post(as_meta["token_endpoint"], data={
        "grant_type": "client_credentials", "client_id": "report-bot",
        "client_secret": "demo-secret-report-bot", "scope": "orders:read orders:read:all",
        "resource": API})
    token = r.json()["access_token"]
    show_claims("token", token)
    print("  orders seen:", [o["id"] for o in call("GET", "/orders", token).json()])
    call("POST", "/orders/ord_1003/cancel", token)


def sign_in_user(as_meta):
    print("\n3. Asha signs in to chat-app (authorization code + PKCE)")
    verifier = secrets.token_urlsafe(48)
    challenge = base64.urlsafe_b64encode(
        hashlib.sha256(verifier.encode()).digest()).rstrip(b"=").decode()
    state = secrets.token_urlsafe(16)
    redirect_uri = "http://127.0.0.1:9299/callback"
    # A real app opens this URL in the browser. The demo server approves at once.
    r = http.get(as_meta["authorization_endpoint"], params={
        "response_type": "code", "client_id": "chat-app", "redirect_uri": redirect_uri,
        "scope": "orders:read orders:write", "state": state,
        "code_challenge": challenge, "code_challenge_method": "S256"})
    query = parse_qs(urlparse(r.headers["Location"]).query)
    if query["state"][0] != state or query["iss"][0] != as_meta["issuer"]:
        sys.exit("state or issuer mismatch, stopping")
    r = http.post(as_meta["token_endpoint"], data={
        "grant_type": "authorization_code", "client_id": "chat-app",
        "code": query["code"][0], "redirect_uri": redirect_uri,
        "code_verifier": verifier})
    user_token = r.json()["access_token"]
    show_claims("user token", user_token)
    print("  The user token is not for the Orders API:")
    call("GET", "/orders", user_token)
    return user_token


def exchange(as_meta, user_token, scope):
    r = http.post(as_meta["token_endpoint"], data={
        "grant_type": TOKEN_EXCHANGE, "client_id": "shop-assistant",
        "client_secret": "demo-secret-shop-assistant",
        "subject_token": user_token, "subject_token_type": ACCESS_TOKEN_TYPE,
        "resource": API, "scope": scope})
    body = r.json()
    if r.status_code != 200:
        sys.exit(f"token exchange failed: {body}")
    show_claims("agent token", body["access_token"])
    return body["access_token"]


def acting_for_user(as_meta, user_token, approved):
    print("\n4. shop-assistant acts for Asha (token exchange, read only)")
    token = exchange(as_meta, user_token, "orders:read")
    print("  orders seen:", [o["id"] for o in call("GET", "/orders", token).json()])
    r = call("POST", "/orders/ord_1003/cancel", token)
    if r.status_code != 403:
        return
    needed = re.search(r'scope="([^"]+)"', r.headers["WWW-Authenticate"]).group(1)
    print(f"\n5. Cancel needs {needed}. Asking the human first.")
    if not approved:
        print("  Not approved. The agent stops here.")
        return
    print("  Approved. Getting a write token for this one action.")
    token = exchange(as_meta, user_token, needed)
    print("  result:", call("POST", "/orders/ord_1003/cancel", token).json())


if __name__ == "__main__":
    metadata = discover()
    acting_for_itself(metadata)
    asha_token = sign_in_user(metadata)
    acting_for_user(metadata, asha_token, approved="--approve" in sys.argv)
```

*show_claims()* decodes tokens without checking the signature, which is fine for printing and wrong for anything else. Only the API decides whether a token is valid. The sign-in step reads the redirect from the demo server directly. A real app opens the login URL in a browser and receives the code on its redirect URI. It checks *state* and *iss* there in the same way.

### 6.6. Run the Agent

With both servers running, start the agent in a third terminal. This is the real output of *python agent.py –approve*. Without the flag, the run is the same until step 5, where it prints “Not approved. The agent stops here.” and ends.

```text
$ python agent.py --approve
1. GET /orders without a token -> 401
  WWW-Authenticate: Bearer resource_metadata="http://127.0.0.1:9201/.well-known/oauth-protected-resource", scope="orders:read"
  authorization server: http://127.0.0.1:9200 token endpoint: http://127.0.0.1:9200/token

2. report-bot acts for itself (client credentials)
  token: {"sub": "report-bot", "client_id": "report-bot", "aud": "http://127.0.0.1:9201", "scope": "orders:read orders:read:all"} (valid 300 s)
  GET /orders -> 200
  orders seen: ['ord_1001', 'ord_1002', 'ord_1003']
  POST /orders/ord_1003/cancel -> 403
  WWW-Authenticate: Bearer resource_metadata="http://127.0.0.1:9201/.well-known/oauth-protected-resource", error="insufficient_scope", error_description="requires orders:write", scope="orders:write"

3. Asha signs in to chat-app (authorization code + PKCE)
  user token: {"sub": "asha", "client_id": "chat-app", "aud": "shop-assistant", "scope": "orders:read orders:write", "may_act": {"sub": "shop-assistant"}} (valid 600 s)
  The user token is not for the Orders API:
  GET /orders -> 401
  WWW-Authenticate: Bearer resource_metadata="http://127.0.0.1:9201/.well-known/oauth-protected-resource", error="invalid_token", error_description="Audience doesn't match"

4. shop-assistant acts for Asha (token exchange, read only)
  agent token: {"sub": "asha", "client_id": "shop-assistant", "aud": "http://127.0.0.1:9201", "scope": "orders:read", "act": {"sub": "shop-assistant"}} (valid 300 s)
  GET /orders -> 200
  orders seen: ['ord_1001', 'ord_1003']
  POST /orders/ord_1003/cancel -> 403
  WWW-Authenticate: Bearer resource_metadata="http://127.0.0.1:9201/.well-known/oauth-protected-resource", error="insufficient_scope", error_description="requires orders:write", scope="orders:write"

5. Cancel needs orders:write. Asking the human first.
  Approved. Getting a write token for this one action.
  agent token: {"sub": "asha", "client_id": "shop-assistant", "aud": "http://127.0.0.1:9201", "scope": "orders:write", "act": {"sub": "shop-assistant"}} (valid 300 s)
  POST /orders/ord_1003/cancel -> 200
  result: {'id': 'ord_1003', 'customer': 'asha', 'status': 'cancelled', 'total': 18.5}
```

*report-bot* sees all three orders because its token carries *orders:read:all*, but it cannot cancel, because the token has no write scope. Asha’s own token fails at the Orders API with “Audience doesn’t match”, because it was issued for the agent. After the exchange, the agent sees only Asha’s two orders. Only the approved, separate *orders:write* token can cancel. Restart the API to reset the orders before the next run.

The API log shows who did what, including the refused calls. The *actor* field comes from the *act* claim, so the agent’s actions are never mixed up with Asha’s own. The *AUDIT-DENY* lines record every HTTP 401 and HTTP 403, which is where you spot an agent that keeps trying things it may not do.

```text
INFO:     AUDIT-DENY GET /orders status=401 error=no_token
INFO:     AUDIT GET /orders sub=report-bot actor=- scope=orders:read orders:read:all
INFO:     AUDIT-DENY POST /orders/ord_1003/cancel status=403 error=insufficient_scope
INFO:     AUDIT-DENY GET /orders status=401 error=invalid_token
INFO:     AUDIT GET /orders sub=asha actor=shop-assistant scope=orders:read
INFO:     AUDIT-DENY POST /orders/ord_1003/cancel status=403 error=insufficient_scope
INFO:     AUDIT POST /orders/ord_1003/cancel sub=asha actor=shop-assistant scope=orders:write
```

## 7. Human Approval Before Risky Actions

Scopes limit what a token can do, but they cannot tell a good cancel from a cancel triggered by prompt injection. If the agent already holds *orders:write*, a tricked model can use it. The safer design keeps the agent read-only by default. It requests a write token only after approval, as in step 5 of our run. That scope still authorizes a class of writes for the token’s lifetime. To enforce approval for one exact action, bind an approval record to the user, agent, target and parameters, and consume it when that action runs.

An HTTP 403 with *insufficient_scope* can identify the permission missing from an action the user requested. It should not automatically trigger broader access merely because the model tried a call. The approval belongs in a user interface the person trusts, such as a confirmation in the chat app. After approval, the agent requests the extra scope for one short-lived token and then drops it. Agents should also limit retries. The MCP specification asks clients to treat repeated scope failures as a permanent error after a few attempts.

A valid token also does not stop an agent from calling too often. Limit agents by *client_id* as well, as our guide to [token-based rate limiting for LLM APIs](https://restfulapi.net/token-based-rate-limiting-llm-apis/) shows.

## 8. How MCP Authorization Uses the Same Standards

The Model Context Protocol (MCP) is the common way for AI applications to call tools. Its authorization rules use the same standards. If MCP is new to you, our comparison of [MCP vs REST API](https://restfulapi.net/mcp-vs-rest-api/) explains the basics. In the [2026-07-28 authorization specification](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization), an MCP server is an OAuth resource server, and the rules map closely to our example.

- MCP servers must publish Protected Resource Metadata (RFC 9728), and MCP clients must use it to find the authorization server, as our agent does.

- Clients must send the *resource* parameter (RFC 8707) in both the authorization and the token request, and servers must check that each token was issued for them.

- Clients must use PKCE, with the S256 method whenever they can, and tokens go only in the *Authorization* header, never in the URL.

- An MCP server must not pass the client’s token through to an upstream API. It needs a separate token for that API; token exchange, as in our example, is one way to get it.

- Insufficient scope during a session is answered with HTTP 403 and *error=”insufficient_scope”*, and the client may then ask for more scopes (step-up authorization: asking the user to approve more rights only when a task needs them).

- Clients register with a Client ID Metadata Document, by pre-registration, or with Dynamic Client Registration, which the specification now marks as deprecated.

The MCP specification builds on OAuth 2.1, which is still an IETF draft. The [OAuth 2.1 draft](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/) was at version 16 on October 2, 2026, with a working group goal of sending it to the IESG, the group that approves IETF standards, in December 2026. In practice, OAuth 2.1 bundles rules you already saw here: PKCE for the code flow, no password grant and no tokens in URLs.

## 9. Choosing a Real Authorization Server and What to Watch

Our demo server cuts every corner that a real one must not cut. It has no login page and no consent screen, and it stores secrets in code. It keeps keys in memory, cannot revoke tokens and runs over plain HTTP. Production systems should use HTTPS everywhere and a maintained authorization server. Check four things before you choose: support for RFC 8693 token exchange, the *act* claim for delegation, the *resource* parameter, and per-client scope limits.

- [Keycloak](https://www.keycloak.org/securing-apps/token-exchange) 26.8.0 (open source) supports standard token exchange as described in RFC 8693, and it is enabled by default. Delegation with *act* and *may_act* is still a preview feature that you turn on with the *token-exchange-delegation* feature flag, and the *resource* parameter is not supported yet.

- [Auth0](https://auth0.com/docs/authenticate/custom-token-exchange) offers Custom Token Exchange based on RFC 8693 on its B2C Professional, B2B Professional and Enterprise plans.

- [Okta](https://developer.okta.com/docs/guides/set-up-token-exchange/main/) documents an on-behalf-of token exchange that keeps the user context when one service calls another.

- [Microsoft Entra ID](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-on-behalf-of-flow) has its own on-behalf-of flow with a Microsoft-specific request format.

Standards for agent identity are moving fast, and many blog posts cite drafts that have already expired. We checked the IETF datatracker on October 2, 2026; these are the documents worth following.

| Document | Status on October 2, 2026 | Why it matters for agents |
| --- | --- | --- |
| [RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html), OAuth 2.0 Security Best Current Practice | Published, January 2025 | The current security rules for every OAuth deployment |
| [OAuth 2.1](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/) (draft-ietf-oauth-v2-1-16) | Working group draft | The base of MCP authorization |
| [Identity and Authorization Chaining Across Domains](https://datatracker.ietf.org/doc/draft-ietf-oauth-identity-chaining/) (version 17) | In the RFC Editor queue | Token exchange across company borders |
| [Transaction Tokens](https://datatracker.ietf.org/doc/draft-ietf-oauth-transaction-tokens/) (version 11) | Working group consensus, waiting for write-up | Carries user and workload identity through internal call chains |
| [AI Identity Management System](https://datatracker.ietf.org/doc/draft-ietf-wimse-aims/) (draft-ietf-wimse-aims-00) | New WIMSE working group draft, September 15, 2026 | Best practices for agent authentication and authorization built on existing standards |

The individual draft on “On-Behalf-Of User Authorization for AI Agents” (draft-oauth-ai-agents-on-behalf-of-user) has expired, so do not build on its *requested_actor* parameter.

## 10. Troubleshooting Agent Token Errors

Most token problems show up as a short message in the *error_description* of the *WWW-Authenticate* header or in the token endpoint’s JSON. We triggered each error in this table against the example, so the messages are the real ones from PyJWT 2.15.1 and our demo server.

| What you see | Cause | Fix |
| --- | --- | --- |
| HTTP 401 with *error_description=”Audience doesn’t match”* | The token was issued for another audience, for example the user token sent straight to the API | Exchange it for a token with *resource* set to this API |
| HTTP 401 with *error_description=”Signature verification failed”* | The token was changed after signing; we edited its *scope* claim to test this | Never edit tokens. Request a new one with the scope you need |
| HTTP 401 with *“Unable to find a signing key that matches: ‘demo-1037fb22′”* right after the authorization server restarted | The new key ID is unknown, and *PyJWKClient* fetches the key set again at most once every 30 seconds by default. Our retry 35 seconds later worked | Publish a new key in the JWKS at least one cache lifetime (5 minutes here) before you sign with it, so APIs already know it |
| HTTP 401 with *error_description=”Signature has expired”* | The token is older than 300 seconds (plus 30 seconds of leeway) | Request a new token. Do not raise the lifetime to hide the problem |
| HTTP 401 without an error code, although the token was sent | The token was in the URL (*?access_token=…*), and the API reads only the header. Our API access log also recorded the token in that URL | Send the token only in the *Authorization* header |
| Token endpoint returns *{“error”:”unauthorized_client”}* | The client is not allowed this grant; here *report-bot* tried a token exchange | Allow token exchange only for the agent clients that need it |

## 11. Conclusion

An AI agent should never borrow a password or a long-lived key. It should hold a token that names it, works at one API, allows one kind of task and expires in minutes. Use client credentials when the agent works for itself, and sign-in with PKCE followed by token exchange with an *act* claim when it works for a user. On the API side, validate every token against RFC 9068 and answer with precise HTTP 401 and HTTP 403 challenges. Publish Protected Resource Metadata so agents can find the authorization server without configuration.

The example in section 6 runs in a few minutes and shows every one of these steps with real traffic. A good next experiment is to give *report-bot* the *orders:write* scope and watch how much damage a single tricked agent could then do. That experiment explains least privilege better than any rule.

## 12. References

We checked every standard below and its status on October 2, 2026.

- [RFC 8693: OAuth 2.0 Token Exchange](https://www.rfc-editor.org/rfc/rfc8693.html)

- [RFC 9068: JSON Web Token (JWT) Profile for OAuth 2.0 Access Tokens](https://www.rfc-editor.org/rfc/rfc9068.html)

- [RFC 9728: OAuth 2.0 Protected Resource Metadata](https://www.rfc-editor.org/rfc/rfc9728.html)

- [RFC 8707: Resource Indicators for OAuth 2.0](https://www.rfc-editor.org/rfc/rfc8707.html)

- [RFC 6750: OAuth 2.0 Bearer Token Usage](https://www.rfc-editor.org/rfc/rfc6750.html)

- [RFC 7636: Proof Key for Code Exchange (PKCE)](https://www.rfc-editor.org/rfc/rfc7636.html)

- [RFC 8414: OAuth 2.0 Authorization Server Metadata](https://www.rfc-editor.org/rfc/rfc8414.html)

- [RFC 9700: Best Current Practice for OAuth 2.0 Security](https://www.rfc-editor.org/rfc/rfc9700.html)

- [The OAuth 2.1 Authorization Framework (IETF draft)](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/)

- [MCP specification 2026-07-28: Authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization)

- [AI Identity Management System (IETF draft)](https://datatracker.ietf.org/doc/draft-ietf-wimse-aims/)

- [Keycloak: Configuring and using token exchange](https://www.keycloak.org/securing-apps/token-exchange)

- [PyJWT documentation](https://pyjwt.readthedocs.io/en/stable/)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/oauth-for-ai-agents-example)
