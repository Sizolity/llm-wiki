<!-- 来源: https://restfulapi.net/designing-rest-apis-for-scalability/ | 分类: Guides | 原站标题: REST API Scalability: How to Design APIs That Scale | 发布: 2026-09-29 | 更新: 2026-10-03 -->

# REST API Scalability: How to Design APIs That Scale

Designing a REST API for scalability means building it so that it can serve more traffic by adding machines and making small, known changes, without a rewrite. Most of the work is a handful of design habits: keep servers free of client state, cache what can be cached, put a limit on every list, move slow jobs out of the request, refuse excess traffic politely, and take care of the database. Each habit has a cost, so we also need to know when it is too early to add it.

We apply each of these ideas to the same device API, with *GET /devices*, *GET /devices/{id}* and its configurations. For the basics, see the [REST API design tutorial](https://restfulapi.net/rest-api-design-tutorial-with-example/) and the [REST architectural constraints](https://restfulapi.net/rest-architectural-constraints/). The HTTP exchanges and pseudocode in this guide are illustrations that we have not run against a live server, so adapt them to your stack before you rely on them.

## 1. Scaling Up Versus Scaling Out

*Scalability* is the ability to keep response times and error rates steady as load grows, at a cost that grows roughly in step with that load. It is not the same as speed. A fast API that needs one giant server does not scale well, while a slower API that runs as ten small copies may scale fine.

There are two ways to add capacity. *Vertical scaling*, or scaling up, means moving to a bigger machine. *Horizontal scaling*, or scaling out, means running more machines behind a *load balancer*, a component that receives every request and passes it to one of the machines. REST was shaped for the second approach, which is one reason its constraints fit large systems.

![Vertical scaling replaces one server with a bigger one, while horizontal scaling adds more servers behind a load balancer](../images/fc555a055f-rest-api-vertical-vs-horizontal-scaling.png)

Scaling up hits a hardware ceiling, while scaling out keeps adding small servers, provided they hold no client state.

| Aspect | Scaling up | Scaling out |
| --- | --- | --- |
| How it works | A bigger server | More servers behind a load balancer |
| Effort | Low, often only a restart | Needs stateless design and shared services |
| Limit | The largest machine on offer, at a rising price | Much higher in practice |
| When one machine fails | The whole API is down | A small share of capacity is lost |
| Good fit for | Quick relief and databases | API servers, workers and caches |

Most teams use both. They scale the stateless API tier out and scale the database up first. Later they add read copies and split the data once one database node is not enough.

## 2. Choosing the First Fix

Every technique in this guide adds code, servers or both, so applying all of them on day one wastes effort. A better plan is to measure first, then pick the fix that matches the symptom. Measuring means a load test and server metrics, as our guide to [REST API performance testing](https://restfulapi.net/rest-api-performance-testing/) shows. The questions below are ordered from the cheapest fix to the most expensive.

![A decision tree that picks the first scalability fix: pagination, query fixes, caching, background jobs, rate limits or more instances](../images/931e9a24ea-rest-api-scalability-first-fix-decision.png)

Work through the questions in order. More instances come last, because they only help when the API servers are the bottleneck.

The order is a guide, not a rule. If one report endpoint takes forty seconds today, moving it to a background job comes first for that endpoint, whatever the tree says.

## 3. Stateless Instances Behind a Load Balancer

The [statelessness](https://restfulapi.net/statelessness/) constraint says that each request carries everything the server needs, and the server remembers nothing about the client between calls. This is the rule that makes scaling out possible. If no instance holds private client data, the load balancer can send any request to any instance, and we can add or remove instances at will.

![A load balancer sending requests from clients to several stateless API instances that share a cache and a database](../images/b0a1ea69a1-rest-api-scale-out-stateless-instances.png)

Because no instance keeps client state, the balancer can route any request anywhere, and shared data lives in the cache and database.

### 3.1. Moving Session Data Out of Server Memory

The API still needs to know who is calling. The trick is to keep that knowledge in the request or in a shared store, never in one server’s memory. There are three common places for it.

- A signed token, such as a JSON Web Token (JWT), carries the user id and permissions in the *Authorization* header. Each instance only checks the signature.

- A shared session store, such as Redis, holds server-side data that every instance can read. It adds one fast network call per request.

- The client itself keeps safe state, such as the current filter or page cursor, and sends it with each call.

The request below is complete on its own. Any instance can answer it without knowing what the same client asked a moment ago.

```text
GET /devices/42/configurations HTTP/1.1
Host: api.example.com
Authorization: Bearer eyJhbGciOi...
Accept: application/json
```

Tokens have a cost too. A signed token stays valid until it expires, so revoking one early is hard. Teams usually keep access tokens short-lived, for example 5 to 15 minutes, and use refresh tokens to get new ones. The token should stay small, because it travels with every request.

### 3.2. Health Checks, Draining and Why Sticky Sessions Hurt

A load balancer spreads requests with a strategy such as *round robin*, which takes turns, or *least connections*, which picks the instance with the fewest open requests. It also calls a health endpoint, such as *GET /health*, on each instance and stops sending traffic to any that fail. When an instance is removed, the balancer should *drain* it, which means letting its current requests finish first.

Some balancers offer *sticky sessions*, which pin each client to one instance. They let old code keep sessions in memory, but the price is high. Load becomes uneven, a crashed instance takes its users’ sessions with it, and we can no longer remove instances freely. Treat sticky sessions as a short bridge while session data moves to a shared store.

### 3.3. Instances You Can Throw Away

A stateless instance can be stopped and replaced at any moment, which is what makes autoscaling and rolling deployments safe. A rolling deployment replaces instances a few at a time, so the API stays up during a release. To keep that property, avoid writing important files to local disk, avoid in-memory counters other instances cannot see, and avoid scheduled jobs that would run once per instance instead of once overall. Read configuration from the environment and send logs to a central place. In Spring Boot, avoiding *HttpSession* keeps a service stateless, and our [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/) show how to externalize configuration.

## 4. Caching From the Browser to Redis

A response that comes from a cache costs the database nothing. REST makes this practical, because browsers, CDNs and proxies can store GET responses when HTTP headers describe the rules. A *CDN*, or content delivery network, is a set of servers near the users that keep copies of responses. Our [REST caching guide](https://restfulapi.net/caching/) covers the headers in depth.

![Four layers of caching, from the browser to the database, each serving part of the requests so that fewer reach the database](../images/b18736a174-rest-api-caching-layers.png)

Each layer answers some requests, so only a fraction reach the database. The percentages are examples, not measurements.

### 4.1. Cache Lifetimes With Cache-Control

The *Cache-Control* header, defined in [RFC 9111](https://www.rfc-editor.org/rfc/rfc9111.html), says who may store a response and for how long. Shared data that rarely changes, such as a catalog of device models, can be cached for an hour. Personal data should be marked *private*, so only the user’s own browser keeps it.

```text
# Shared catalog data: any cache may keep it for one hour
Cache-Control: public, max-age=3600

# Personal data: only the user's own browser may keep it
Cache-Control: private, max-age=60

# Never store
Cache-Control: no-store
```

Caching always trades freshness for speed. Decide per resource how stale it may be. A device model name can be an hour old, a configuration perhaps a minute, and a payment status not at all.

### 4.2. Revalidation With ETag

When a cached copy expires, the client does not need to download it again. It sends the *ETag* it got earlier, a version tag for the resource, in an *If-None-Match* header. If nothing changed, the server answers HTTP 304 with no body. That saves bandwidth, and it saves database work too if the server can check the version cheaply.

```text
GET /devices/42 HTTP/1.1
If-None-Match: "v17"

HTTP/1.1 304 Not Modified
ETag: "v17"
Cache-Control: max-age=60
```

### 4.3. Cache-Aside on the Server

Our own servers benefit from a cache as well. In the *cache-aside* pattern, the code looks in a fast store such as Redis first and only queries the database on a miss. It then saves the result with a lifetime. When the data changes, the code deletes the cached copy, so the next read loads the fresh value.

```text
function getDevice(id):
    device = cache.get("device:" + id)
    if device exists:
        return device
    device = database.findDevice(id)
    cache.set("device:" + id, device, ttl = 60 seconds)
    return device

function changeDevice(id, changes):
    database.save(id, changes)
    cache.delete("device:" + id)
```

Two details cause most cache bugs. When a response depends on a request header such as *Accept-Language* or *Authorization*, the *Vary* header must name it, or a shared cache may give one user another user’s response. The second detail is the *cache stampede*. When a popular entry expires, hundreds of requests can miss at once and send the same heavy query to the database. Random jitter on lifetimes, a single request that rebuilds the value while others wait, and early background refresh all soften it.

## 5. Bounded Collections With Pagination

*GET /devices* is harmless with fifty rows. With fifty million, one call can use up memory, fill the network and time out. Paginate every collection from the first release, because adding pagination later breaks clients that expect the full list. Our guide on [pagination, sorting and filtering](https://restfulapi.net/api-pagination-sorting-filtering/) covers the wider topic.

*Offset pagination*, with parameters like *offset=100&limit=20*, is simple. But the database still walks past the first 100 rows to reach the next 20, so deep pages get slower. *Cursor pagination* remembers the last item returned and asks for rows after it. An index can answer that in nearly the same time for page 1 and page 10,000.

![Offset pagination reads and discards many rows, while cursor pagination jumps straight to the starting point using an index](../images/da731c8057-rest-api-offset-vs-cursor-pagination.png)

A deep offset makes the database read and throw away rows, while a cursor starts exactly where the last page ended.

```text
GET /devices?limit=20&after=eyJpZCI6MTQyfQ HTTP/1.1

HTTP/1.1 200 OK
{
  "data": [ { "id": 143, "name": "Sensor A" } ],
  "next": "/devices?limit=20&after=eyJpZCI6MTYyfQ"
}
```

Always apply a default page size, such as 20, and a maximum, such as 100, whatever the client asks for. Cursors have costs. Clients cannot jump to page 50, the sort order must be stable and unique, usually a timestamp plus the id, and that pair needs an index. Exact totals are expensive on big tables, so many APIs skip them. Keep the cursor opaque so its contents can change later. For a small admin list of a few hundred rows, offset pagination is fine.

## 6. Accepting Slow Jobs With HTTP 202

Some operations take minutes: a firmware rollout to thousands of devices, a large report or a bulk import. Holding the connection open ties up a thread and invites timeouts. A better design accepts the request, puts the work on a queue and returns HTTP 202 at once, with a *Location* header that points to a job resource. See [HTTP 202](https://restfulapi.net/http-status-202-accepted/) and [long-running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/) for the details.

![Sequence diagram of a client posting a slow job, receiving 202 Accepted with a Location header, and polling the job while a worker runs it](../images/b25de0ca6d-rest-api-async-202-pattern.png)

The API replies at once, a worker does the slow part, and the client checks the job resource until it is done.

```text
POST /devices/42/firmware-updates HTTP/1.1

HTTP/1.1 202 Accepted
Location: /jobs/981
Retry-After: 5

GET /jobs/981
{ "status": "running", "progress": 40 }
```

The queue, such as RabbitMQ, Amazon SQS or Kafka, brings its own duties. Most queues deliver a message at least once, so a worker may get the same job twice, and the job must be safe to repeat. Our page on [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) shows how idempotency keys help. Retry failed jobs with backoff, and move a job that keeps failing to a *dead-letter queue* where a person can inspect it. Give the job clear states, such as queued, running, succeeded and failed. Clients that do not want to poll can register a webhook instead, a URL of theirs that the API calls when the job ends.

## 7. Staying Up When Traffic Exceeds Capacity

Every API has a limit. Without protection, traffic past that limit slows every request and then fails them all together. With protection, a small share of requests is turned away and the rest keep working.

### 7.1. Rate Limits per Client

A *rate limit* caps how many requests one client may send in a period. Past the cap, the API returns HTTP 429, defined in [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html), with a *Retry-After* header that says when to come back. The IETF is standardizing two more headers, *RateLimit-Policy* and *RateLimit*, that describe the quota and what is left. They are still an [Internet-Draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/) at the time of writing, so their format may still change.

```text
HTTP/1.1 429 Too Many Requests
Retry-After: 30
RateLimit-Policy: "default";q=100;w=60
RateLimit: "default";r=0;t=30
```

Here *q=100;w=60* means 100 requests per 60 seconds, and *r=0;t=30* means none are left for the next 30 seconds. The most common algorithm is the *token bucket*. A bucket holds up to 100 tokens and refills at a steady rate, and each request takes one token. Short bursts pass while the bucket is full, but the long-run rate never exceeds the refill speed. Keep the counters in a shared store or an API gateway, a proxy that sits in front of the API, since per-instance counts are wrong once there are several instances. Limit by API key or user rather than by IP address, because many users can share one address. Our [rate limit guidelines](https://restfulapi.net/rest-api-rate-limit-guidelines/) compare the algorithms.

### 7.2. Timeouts, Backoff and Jitter

Every call to the database or another service needs a timeout. Without one, a single slow dependency can hold all our threads. Clients may retry failed calls, but if thousands retry at once, they create a *retry storm* that keeps the service down. The usual remedy is exponential backoff with random jitter, which spreads the retries out in time.

```text
delay = min(maxDelay, baseDelay * 2^attempt)
wait a random time between 0 and delay
retry only idempotent requests, and stop after a few attempts
```

### 7.3. Circuit Breakers and Bulkheads

A *circuit breaker* watches calls to a dependency. When too many fail, it stops calling for a short time and fails fast instead of waiting. A *bulkhead* gives each dependency its own small pool of threads or connections, so a slow payment service cannot use up the capacity the device endpoints need. In Java, [Resilience4j](https://resilience4j.readme.io/docs/getting-started) provides both patterns.

## 8. The Database Is Usually the Real Limit

API instances are cheap to multiply, but they all share the same data store. Sooner or later the database is where the limit shows up. Adding API instances while the database is at full CPU only sends it more work.

### 8.1. Batching Away N+1 Queries

The *N+1 problem* happens when a handler runs one query for a list and one more query for each item. A page of 50 devices then costs 51 database round trips. Loading related rows in one batched query fixes it, as our article on [the N+1 problem](https://restfulapi.net/rest-api-n-1-problem/) explains.

```text
// Before: 1 query for the list, plus 50 more for the configurations
devices = deviceRepository.findPage(limit = 50)
for each device in devices:
    device.configurations = configRepository.findByDevice(device.id)

// After: 2 queries in total
devices = deviceRepository.findPage(limit = 50)
configs = configRepository.findByDevices(ids of devices)
attach each config to its device in memory
```

As an example, if each query takes 5 ms, the first version spends about 255 ms in the database and the second about 10 ms. The gap grows with every row on the page.

### 8.2. Indexes That Match the Query

Every field used to filter or sort a common request needs a matching index. Without one, a lookup that should take milliseconds scans the whole table. For *GET /devices?status=active&sort=created*, a composite index on status and then created lets the database find matching rows already in order. Put equality filters first and the sort column last. Ask the database to explain the query plan to confirm the index is used. Drop indexes nobody uses, because each one slows down writes.

### 8.3. Connection Pool Arithmetic

A database accepts a limited number of connections. If 40 instances each open a pool of 20, they ask for 800 connections, which may be far more than the server allows. Size each pool with the total in mind, and when instances autoscale, count the maximum number of instances, not the usual one. A pooling proxy in front of the database can also cap the total.

### 8.4. Read Replicas and Partitioning

Most APIs read far more than they write. A *read replica* is a copy of the database that serves reads while the primary takes writes. The catch is *replication lag*: a client that saved a value a moment ago may not see it on a replica yet, so reads that must be current should go to the primary. When one node is still too small, *partitioning* splits the data by a key, such as customer or device group, across several nodes. Partitioning makes queries across keys harder, so save it for when replicas and indexes are not enough.

## 9. Smaller Payloads, Fewer Connections

Every byte costs time on the network and money on the bill. The changes below help all clients and need little code.

- Compress responses with gzip or Brotli. JSON compresses well, so responses usually shrink by a large factor.

- Let clients pick fields, for example *GET /devices?fields=id,name*, so mobile apps do not download what they never show.

- Return ids or links to related objects instead of embedding them, and let clients expand them on request.

- Reuse connections with HTTP keep-alive and HTTP/2, so clients do not pay for a new connection on every call.

- Serve large files, such as firmware images, from object storage or a CDN instead of through the API servers.

## 10. Sizing Capacity From Measurements

We cannot plan capacity by guessing. Track latency percentiles, request rate, errors and *saturation*, meaning how full each resource is, for every tier. Add a correlation id to each request so a slow call can be traced through logs across services.

A rough estimate is often enough to start. Suppose we expect 400 requests per second at peak, and a load test shows one instance handles 100 per second within the latency goal. Four instances is the minimum. Adding about 30 percent for spikes and failures gives six. These are example numbers, and the per-instance figure must come from a real test.

Latency and concurrency are linked as well. Open requests equal the arrival rate times how long each one takes, a relationship called Little’s law. At 400 requests per second and 250 ms each, about 100 requests are open at once. If a slow dependency pushes latency to one second, the same traffic holds 400 requests open. Threads and connections run out even though traffic did not grow, which is why latency problems so often turn into outages.

Because our instances are stateless, the platform can add and remove them based on CPU, request rate or queue length. This is *autoscaling*. Set a minimum count for availability and a maximum count that protects the database and the budget. Then test that new instances start fast enough for how quickly your traffic rises.

## 11. The Device API Before and After

The table shows the running example twice: once with the shortcuts most first versions take, and once with the ideas from this guide applied.

| Area | First version | Scalable version |
| --- | --- | --- |
| *GET /devices* | Returns every device | Returns 20 by default, at most 100, with a cursor |
| Login state | Session in one instance’s memory | Short-lived bearer token, shared store when needed |
| *GET /device-models* | No cache headers, computed every time | *Cache-Control: public*, an *ETag*, served through a CDN |
| Firmware rollout | The POST holds the connection for minutes | HTTP 202 with *Location: /jobs/{id}* |
| Configurations | One query per device | One batched query per page |
| Heavy clients | One client can use all capacity | Token bucket per API key, HTTP 429 with *Retry-After* |
| Visibility | A CPU graph | p95 and p99 latency, errors, saturation and a load test in the pipeline |

A few habits undo this work again. Scaling before measuring adds servers in front of a struggling database. Long cache lifetimes on personal data leak or serve stale answers. Unlimited retries turn a short outage into a long one. Splitting into microservices early adds network calls that often cost more than they save. Testing with an empty database hides slow queries that appear with real data volumes.

## 12. Questions About REST API Scalability

These are the questions readers ask most often once the basics are in place.

### 12.1. What Is the Difference Between Scalability and Performance?

Performance is how fast the API answers at a given load. Scalability is how well it keeps that speed as the load grows. An API can be quick for ten users and still fail to grow past one machine.

### 12.2. Do We Need Microservices or Kubernetes to Scale?

No. A stateless monolith behind a load balancer scales further than most teams ever need. Kubernetes and managed platforms make running many instances easier, but they do not make a stateful design scalable. Microservices help when parts of the system have very different load or need separate deployments, and they add network calls and operational work.

### 12.3. Does REST Scale Better Than GraphQL or gRPC?

REST starts with an advantage for caching, because plain GET requests work with browser and CDN caches out of the box. The other styles can scale too, but they need extra work to cache responses. Our comparison of [REST, GraphQL and gRPC](https://restfulapi.net/rest-vs-graphql-vs-grpc/) covers the trade-offs.

## 13. Conclusion

Scalable REST design is a set of habits, most of which cost little on day one and a lot when added later. Keep instances stateless, cache by design, bound every list, push slow work to queues, protect the API with limits and timeouts, and look after the database. Measure before each change, so the next fix targets the real bottleneck. For more design advice, continue with our [REST API best practices](https://restfulapi.net/rest-api-best-practices/).

## 14. References

The standards and sources behind this guide are listed here for further reading.

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

- [RFC 9111: HTTP Caching](https://www.rfc-editor.org/rfc/rfc9111.html)

- [RFC 6585: Additional HTTP Status Codes](https://www.rfc-editor.org/rfc/rfc6585.html)

- [IETF draft: RateLimit header fields for HTTP](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/)

- [Roy Fielding, Architectural Styles and the Design of Network-based Software Architectures](https://roy.gbiv.com/pubs/dissertation/rest_arch_style.htm)

- [Google SRE Book: Monitoring Distributed Systems](https://sre.google/sre-book/monitoring-distributed-systems/)

- [Resilience4j documentation](https://resilience4j.readme.io/docs/getting-started)

Happy Learning !!
