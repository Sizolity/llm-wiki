<!-- 来源: https://restfulapi.net/rest-vs-graphql-vs-grpc/ | 分类: Guides | 原站标题: REST vs GraphQL vs gRPC | 发布: 2026-09-29 | 更新: 2026-10-03 -->

# REST vs GraphQL vs gRPC

REST, GraphQL and gRPC are three ways to build an API, and each one decides differently how a client asks for data and what travels over the network. REST offers resources at URLs, such as */devices/42*, and uses HTTP methods such as *GET* and *POST*. GraphQL gives clients one endpoint where they ask for exactly the fields they need. gRPC lets one service call a method on another service and sends compact binary messages over HTTP/2.

In short, REST fits public APIs and APIs used by many different clients. GraphQL fits apps whose screens need different pieces of the same data. gRPC fits fast calls between your own backend services. Many real systems use more than one of them.

This guide explains each style in plain words and shows the same task in all three: get device 42 together with its configurations. Then it compares them side by side, covers caching, errors, browser support, versioning, security and speed, and helps you choose one for your own project.

## 1. The Three Styles in Plain Words

Before we compare them, let’s look at each style on its own. The three differ in how a client names what it wants, and in what travels over the network.

### 1.1. REST: Resources and HTTP Methods

In REST, the server offers *resources*, such as a device or a list of devices. Each resource has its own address, for example */devices/42*. The client uses the normal HTTP methods to work with it: *GET* to read, *POST* to create, *PUT* to replace and *DELETE* to remove. If REST is new to you, our [REST architectural constraints](https://restfulapi.net/rest-architectural-constraints/) page and the [HTTP methods](https://restfulapi.net/http-methods/) guide are good starting points.

REST uses what HTTP already offers. Status codes such as HTTP 404 describe the result, responses can be cached, and every request carries everything the server needs to answer it, such as the login token, which is called being [stateless](https://restfulapi.net/statelessness/). Because of that, you can call a REST API from any language, from the browser, or from a command line tool such as curl.

![Anatomy of a REST call: request, resource lookup, response](../images/84b2c3a90d-rest-anatomy-of-a-rest-call.png)

A REST call has three parts: the request (method, address and headers), the lookup on the server, and the response (status code, headers and data).

![Table of REST URIs and the actions each HTTP method performs on them](../images/60bdcbeff8-rest-resources-and-methods.png)

The address names the thing and the HTTP method names the action, which keeps REST APIs predictable.

### 1.2. GraphQL: The Client Asks for Exact Fields

[GraphQL](https://graphql.org/learn/) is a query language for APIs. It started at Facebook and is now looked after by the GraphQL Foundation, which published the newest edition of the specification, at the time of writing, in September 2025 ([spec.graphql.org](https://spec.graphql.org/)). A GraphQL server usually has one address, such as */graphql*. The client sends a query that lists the fields it wants, and the answer has exactly that shape.

This solves two everyday REST problems. The first is *over-fetching*: the client gets fields it never uses. The second is *under-fetching*: the client needs several calls to fill one screen. GraphQL describes all data in a typed *schema*, which works as the contract between client and server. Small functions called *resolvers* fetch the value of each field from a database or another service.

![How a GraphQL request passes through the endpoint, schema, resolvers and data sources](../images/4970cddc0c-graphql-request-flow.png)

One address receives the query. The schema checks it, and small functions called resolvers fetch each field.

![Comparison of a REST response with six fields and a GraphQL response with the two requested fields](../images/648c9f1504-graphql-over-fetching-vs-exact-fetching.png)

The green fields are the ones the screen needs. GraphQL lets the client ask for only those.

### 1.3. gRPC: Calling a Remote Method

[gRPC](https://grpc.io/docs/) is a framework for calling a function on another server as if it were local. It started at Google. Instead of resources and addresses, you describe *services* and *methods* in a *.proto* file using [Protocol Buffers](https://protobuf.dev/). Tools then generate client and server code in many languages, and the messages travel in a compact binary format over HTTP/2, the newer version of HTTP that can carry many requests over one connection at the same time.

gRPC supports four kinds of calls: one request with one response, a stream of responses, a stream of requests, and streams in both directions at once. Streams make it a good fit for live data between services, such as status updates from thousands of devices.

![How gRPC generates client and server code from a proto file and sends binary messages over HTTP/2](../images/fb51ff78a3-grpc-how-it-works.png)

The .proto file is the contract. Generated code on both sides sends binary messages over HTTP/2.

![The four gRPC call types: unary, server streaming, client streaming and bidirectional streaming](../images/a67ab95d32-grpc-four-call-types.png)

gRPC can send one message each way, a stream in either direction, or streams both ways over one connection.

## 2. One Task in REST, GraphQL and gRPC

Now let’s solve the same task in each style: return device 42 with its configurations.

### 2.1. The REST Version

A typical REST design treats the device and its configurations as two resources, so the client makes two calls:

```text
GET /devices/42
GET /devices/42/configurations
```

```text
{ "id": 42, "name": "router-01", "status": "ACTIVE" }

[
  { "id": 7, "name": "baseline",   "enabled": true },
  { "id": 9, "name": "night-mode", "enabled": false }
]
```

Some APIs offer an *expand* parameter, such as *GET /devices/42?expand=configurations*, to get both in one call. The API designer has to build and document that option. Our guide to [expanding responses](https://restfulapi.net/expanding-responses-in-rest-apis/) shows how.

### 2.2. The GraphQL Version

The client sends one query that names every field it needs:

```text
query {
  device(id: 42) {
    id
    name
    status
    configurations { id name enabled }
  }
}
```

```text
{
  "data": {
    "device": {
      "id": 42, "name": "router-01", "status": "ACTIVE",
      "configurations": [
        { "id": 7, "name": "baseline",   "enabled": true },
        { "id": 9, "name": "night-mode", "enabled": false }
      ]
    }
  }
}
```

That is one request. If another screen needs only the name and the status, it leaves out the *configurations* block, and the server does not send it.

### 2.3. The gRPC Version

First we write the contract in a *.proto* file. The numbers after each field identify it in the binary message:

```text
syntax = "proto3";

service DeviceService {
  rpc GetDevice (GetDeviceRequest) returns (DeviceResponse);
}

message GetDeviceRequest { int64 id = 1; }

message Configuration {
  int64 id = 1;
  string name = 2;
  bool enabled = 3;
}

message DeviceResponse {
  int64 id = 1;
  string name = 2;
  string status = 3;
  repeated Configuration configurations = 4;
}
```

Then the client calls the generated code like a normal Java method. This generated client object is called a *stub*. It turns the request into bytes, sends it and reads the answer:

```text
DeviceResponse device = stub.getDevice(
    GetDeviceRequest.newBuilder().setId(42).build());
```

![Round trips needed to get device 42 with its configurations in REST, GraphQL and gRPC](../images/85452fb39d-rest-graphql-grpc-round-trips.png)

Each arrow is one request: two in a typical REST design, one in GraphQL and one in gRPC.

## 3. A Side-by-Side Comparison

The table puts the main differences in one place. Sections 4.1 and 4.3 explain the two rows that surprise people most: caching and browser support.

| Question | REST | GraphQL | gRPC |
| --- | --- | --- | --- |
| How does it travel? | HTTP, any version | HTTP, usually *POST* to one address | HTTP/2 |
| What is in the message? | Usually JSON | JSON | Protocol Buffers (binary) |
| Is there a contract? | Optional, often [OpenAPI](https://www.openapis.org/) | Yes, the schema | Yes, the *.proto* file |
| Can normal HTTP caches help? | Yes, for *GET* | Not by default | Not by default |
| Can it stream? | Only with extras such as server-sent events | Yes, with subscriptions over WebSocket or similar | Yes, four call types |
| Can a browser call it? | Yes | Yes | Only through gRPC-Web, Connect or a REST gateway |
| How are errors reported? | HTTP status codes | An *errors* list, often with HTTP 200 | gRPC status codes (OK plus 16 errors) |
| How hard is it to learn? | Low | Medium | Medium to high |

## 4. Where Each Style Gets Difficult

Each style also brings work that only shows up once the API runs in production. These are the areas to plan for.

### 4.1. Caching

REST *GET* responses can be stored by browsers, proxies and CDNs, the networks of servers that deliver content close to users. Headers such as *Cache-Control* and *ETag* control this, as our [caching guide](https://restfulapi.net/caching/) explains. GraphQL queries usually travel as *POST* requests, which these caches ignore. Teams fix that with *persisted queries*: the full query is registered on the server ahead of time, and the client sends only its id, often with *GET*, so the response can be cached again ([graphql.org](https://graphql.org/learn/serving-over-http/)). A fixed list of allowed queries also blocks unexpected, expensive queries. gRPC calls use *POST*, so normal HTTP caches skip them by default; Connect can send side-effect-free calls as *GET*, which makes caching possible again.

### 4.2. Expensive GraphQL Queries

Because the client decides the shape of the answer, one query can ask for deeply nested data, for example devices, their configurations, and the history of every configuration. That one request can keep a server busy for seconds. Production GraphQL servers therefore limit how deep a query may go, and give each field a cost score so that a query over a set budget is rejected before it runs.

Resolvers can also cause the [N+1 problem](https://restfulapi.net/rest-api-n-1-problem/): one query for 50 devices triggers 1 database call for the list and 50 more for the configurations. A *DataLoader*, a small helper library that collects these calls within one request and runs them as one batch, is the usual fix.

### 4.3. Calling gRPC from a Browser

Browsers do not let JavaScript read the low-level parts of an HTTP/2 response that native gRPC needs, such as *trailers*, the headers sent after the body. There are two common ways around this, shown in the diagram. With *gRPC-Web*, a proxy such as Envoy translates between the browser and the service ([grpc.io](https://grpc.io/docs/platforms/web/basics/)). With [Connect](https://connectrpc.com/docs/introduction), the server speaks three protocols, gRPC, gRPC-Web and its own Connect protocol, so the browser can call it without a proxy. gRPC-Web supports single calls and streams from the server, but not streams from the client or in both directions.

![Sequence diagram: the browser sends a gRPC-Web request to an Envoy proxy, the proxy calls the gRPC service with native gRPC over HTTP/2, and translates the response back; a note says a Connect server can skip the proxy](../images/28967baa80-grpc-web-browser-proxy-sequence.png)

Browsers cannot speak native gRPC, so a proxy translates gRPC-Web, or a Connect server handles it directly.

### 4.4. Errors

The three styles report a missing device in three different ways:

```text
REST
HTTP/1.1 404 Not Found
{ "title": "Device 42 not found", "status": 404 }

GraphQL (classic server)
HTTP/1.1 200 OK
{
  "data": { "device": null },
  "errors": [ { "message": "Device 42 not found" } ]
}

gRPC
Status: NOT_FOUND
Message: Device 42 not found
```

REST uses [HTTP status codes](https://restfulapi.net/http-status-codes/). Many GraphQL servers answer HTTP 200 and put the problem in the *errors* list. Servers that follow the GraphQL over HTTP draft and answer with the content type *application/graphql-response+json* use HTTP 400 when the query cannot be parsed or fails validation, and still use HTTP 200 for errors that happen while the query runs ([GraphQL over HTTP draft](https://graphql.github.io/graphql-over-http/draft/)). gRPC has its own list of status codes, *OK* plus 16 error codes such as *NOT_FOUND* and *UNAVAILABLE* ([gRPC status codes](https://grpc.io/docs/guides/status-codes/)).

This matters for monitoring. A dashboard that counts HTTP 4xx and 5xx answers will miss failing GraphQL queries unless it also reads the *errors* list.

### 4.5. Changing the API Over Time

REST APIs often put a version in the address, such as */v2/devices*, or in a header ([versioning](https://restfulapi.net/versioning/)). GraphQL usually avoids versions: you add new fields and mark old ones as deprecated. In gRPC you can add new fields to a message safely, but you must never change the number of an existing field or reuse the number of a deleted one, because old clients still read those numbers. Mark deleted numbers as *reserved* in the *.proto* file so nobody reuses them by accident.

### 4.6. Security

All three need the same basics: TLS encryption, a login check on every request, a permission check for every action, and validation of all input. Each style adds one concern of its own. In REST, protect every address and method, and add rate limits. In GraphQL, limit query depth and cost, and consider turning off *introspection*, the feature that lets anyone download the full schema, if the schema should stay private. Hiding the schema is not real protection on its own, so the permission checks still matter. In gRPC, use TLS or mutual TLS between services, and check credentials in *interceptors*, small functions that run around every call.

### 4.7. Speed

gRPC is usually the fastest of the three between services, because binary messages are smaller than JSON and HTTP/2 lets many calls share one connection. The gap is small for a single call and grows with heavy traffic and large messages. REST over HTTP/2 narrows it. GraphQL can save time by cutting round trips, but a careless query can cost more than several simple REST calls. Exact speed-up numbers depend on your data, network and code, so measure with your own payloads before you decide.

## 5. How to Choose for Your Project

The best choice depends on who calls the API and what the calls look like. The chart gives a quick first answer, and the lists below explain it.

![Choosing between REST, GraphQL and gRPC based on what the API needs most](../images/b10b0b69b0-rest-graphql-grpc-decision-chart.png)

A quick way to start the decision. Real projects often use more than one style.

REST is the right default when:

- the API is public or used by many different clients, and people should be able to try it with any HTTP tool,

- you want HTTP caching, CDNs and standard status codes,

- your data fits naturally into resources such as devices and configurations.

GraphQL is worth its extra work when:

- web and mobile apps need different shapes of the same data,

- one screen needs data from many resources, and several REST calls make it slow,

- your team is ready to add query limits and a caching plan.

gRPC pays off when:

- your own services call each other a lot and speed matters,

- you need streams in one or both directions,

- you want a strict contract and generated clients in several languages.

Mixing styles is normal. A common setup offers REST or GraphQL to the outside world and uses gRPC between internal services. A small service at the edge, often called a *backend for frontend*, collects data from the internal gRPC services and shapes it for each app. If you already have a REST API, you do not need to replace it to add GraphQL: a GraphQL layer can call your REST endpoints at first, and you can move resolvers to direct database access later.

For an API with a handful of resources and simple clients, REST is usually the cheapest to build and to run, so GraphQL or gRPC should earn their place with a concrete need.

For Java developers: Spring Boot supports all three. REST is part of Spring Web, GraphQL comes with the Spring for GraphQL project, and gRPC can be added with the gRPC Java library or a Spring Boot starter. The [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/) on HowToDoInJava cover the basics.

## 6. Questions Developers Often Ask

Four questions come up in almost every discussion about these styles.

### 6.1. Is gRPC faster than REST?

Between services, usually yes, because of binary messages and HTTP/2. For a public API used from browsers, the gain is often not worth the extra setup with gRPC-Web or Connect.

### 6.2. Is GraphQL better than REST?

Neither is better in every case. GraphQL helps when clients need flexible data and fewer round trips. REST is simpler, works with HTTP caching and suits public APIs with predictable resources.

### 6.3. Can one system use REST, GraphQL and gRPC together?

Yes, and many do. Section 5 describes the common pattern: REST or GraphQL for outside clients, and gRPC inside.

### 6.4. Does GraphQL always return HTTP 200?

Many servers do, even for errors, and put the problem in the *errors* list. Servers that follow the GraphQL over HTTP draft return HTTP 400 when a query cannot be parsed or fails validation. Check what your server does before you set up monitoring.

## 7. Conclusion

REST gives you reach and simplicity. GraphQL lets each client ask for exactly the data it needs, at the price of extra server work. gRPC gives fast, strictly typed calls between services, but browsers need help to reach it. Look at who your clients are, how much caching matters and what your team already knows. In many systems the answer ends up as “REST or GraphQL outside, gRPC inside”.

## 8. References

The official documentation of each style is the best place to go deeper.

- [GraphQL specification (September 2025 edition and drafts)](https://spec.graphql.org/)

- [GraphQL: Serving over HTTP](https://graphql.org/learn/serving-over-http/)

- [gRPC documentation](https://grpc.io/docs/)

- [gRPC status codes](https://grpc.io/docs/guides/status-codes/)

- [gRPC-Web basics](https://grpc.io/docs/platforms/web/basics/)

- [Connect introduction](https://connectrpc.com/docs/introduction)

- [Protocol Buffers documentation](https://protobuf.dev/)

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

Happy Learning !!
