<!-- 来源: https://restfulapi.net/statelessness/ | 分类: Guides | 原站标题: Statelessness in REST API | 发布: 2018-04-03 | 更新: 2023-11-06 -->

# Statelessness in REST API

Statelessness is one of the 6 key [architectural constraints](https://restfulapi.net/rest-architectural-constraints/) of REST. It recommends making all the client-server interactions stateless. What it means is that the server will not store anything about the latest HTTP request the client made. It will treat every request as new.

Each HTTP request to a RESTful service must contain all the information needed to understand and process this request. This kind of statelessness makes it easier to scale, cache, and manage the service.

![插图](../images/0293b1a0dc-Stateless-REST-API-1024x576.png)

## 1. What is a Stateless REST API?

A stateless REST API adheres to the principle of statelessness as defined by the REST architectural style. Stateless REST APIs do not establish or maintain client sessions. Clients are responsible for providing all necessary information in each request, such as authentication tokens, credentials, or context data. The server does not store client-specific session data.

The application’s session state is therefore kept entirely on the client. **The client is responsible for storing and handling the session-related information on its own** **side**.

This also means that the client is responsible for sending any state information to the server whenever it is needed. There should not be any ***session affinity*** or ***sticky session*** between the client and the server.

> Statelessness means that every HTTP request happens in complete isolation. When the client makes an HTTP request, it includes all information necessary for the server to fulfill the request.

> The server never relies on information from previous requests from the client. If any such information is important then the client will send that as part of the current request.

To enable clients to access these stateless APIs, it is necessary that servers also include every piece of information that the client may need to create/maintain the state on its side.

To become stateless, do not store even the [authentication/authorization](https://restfulapi.net/security-essentials/) details of the client. Provide authentication credentials with each request. Thus each request MUST be stand-alone and should not be affected by the previous conversation that happened with the same client in the past.

## 2. Application State vs Resource State

It is important to understand the between the application state and the resource state. Both are completely different things.

**Application state** is server-side data that servers store to identify incoming client requests, their previous interaction details, and current context information.

**Resource state** is the current state of a resource on a server at any point in time – and it has nothing to do with the interaction between client and server. It is what we get as a response from the server as the API response. We refer to it as resource representation.

> REST statelessness means being free from the application state.

## 3. Advantages of Stateless APIs

Stateless APIs are often simpler to develop, test, and maintain because they do not require managing session state or tracking client interactions.

There are some very noticeable advantages of having REST APIs stateless.

- Statelessness helps in **scaling the APIs to millions of concurrent users** by deploying it to multiple servers. Any server can handle any request because there is no session-related dependency.

- Being stateless makes REST APIs **less complex** – by removing all server-side state synchronization logic.

- A stateless API is also **easy to [cache](https://restfulapi.net/caching/)** as well. Specific software can decide whether or not to cache the result of an HTTP request just by looking at that one request. There’s no nagging uncertainty that the state from a previous request might affect the cacheability of this one. It improves the performance of applications.

- The server never loses track of “where” each client is in the application because the client sends all necessary information with each request.

## 4. Summary

A stateless REST API helps in making each HTTP request independent of previous requests. This feature is essential for building distributed systems that can handle a large number of client interactions while maintaining high reliability and efficiency.

Happy Learning !!

Reference: Roy T. Fielding on [Stateless](https://www.ics.uci.edu/~fielding/pubs/dissertation/rest_arch_style.htm#sec_5_1_3)
