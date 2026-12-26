<!-- 来源: https://restfulapi.net/rest-api-throttling/ | 分类: Guides | 原站标题: REST API Throttling: Algorithms, Headers and Examples | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# REST API Throttling: Algorithms, Headers and Examples

API throttling is the set of rules an API uses to slow down, queue or refuse requests once a client sends more than its allowance. It keeps one busy or buggy client from using up the servers, the database connections or the budget that every other client shares. In practice, the API counts requests per client with an algorithm such as the token bucket. When a client runs out, the API answers [HTTP 429](https://restfulapi.net/http-status-429-too-many-requests/) (Too Many Requests) with a *Retry-After* header. When the whole service is overloaded, it answers HTTP 503 instead. Well-behaved clients then wait and retry with growing, randomized pauses.

This guide walks through each of those parts with a device API as the example, using endpoints such as */devices*, */devices/{id}* and */devices/{id}/configurations*. We compare the ways an API can react to excess traffic, explain the main counting algorithms, and decide whom to limit and by how much.

Then we look at what a throttled response should contain, how to count correctly on several servers, how clients should react, and how to build throttling with Bucket4j, Resilience4j and Nginx. The last sections cover a sample policy, testing, troubleshooting and common questions. For the policy side, such as how to document limits for customers, see our [rate limit guidelines](https://restfulapi.net/rest-api-rate-limit-guidelines/).

## 1. Throttling Versus Rate Limiting

The two terms are often used as synonyms, and vendors do not agree on the difference. In this guide, a rate limit is the rule: how many requests a client may send in a period. Throttling is what the API does once the rule is broken: it refuses, delays or degrades the extra requests. Refusing is one kind of throttling, and delaying is another.

| Aspect | Rate limit | Throttling |
| --- | --- | --- |
| Question it answers | How much may this client send? | What happens to the requests above that amount? |
| Form | A number and a time window | A behavior: refuse, delay or degrade |
| Where clients see it | Pricing plans and documentation | Status codes, headers and response times |
| Device API example | 100 requests per minute per API key | HTTP 429 for the 101st request, or a short wait |

### 1.1. What Throttling Protects

Every API has finite capacity, and throttling decides how it is shared when demand exceeds it. Without it, one retry loop in a single mobile app can slow every customer down.

- It protects shared resources, such as CPU, memory, thread pools and database connections, from a runaway client or an attack.

- It keeps tenants fair, so one heavy customer on a shared platform does not slow down the others.

- It caps costs, because cloud bills and fees for third-party APIs stay bounded when traffic is bounded.

- It smooths sudden spikes, so servers keep some spare capacity for the next burst.

- It enforces business plans, such as a free tier with a small allowance and a paid tier with a larger one.

### 1.2. Rate, Burst, Quota and Concurrency

Throttling rules combine four basic measures. Each limits something different, and a good policy often uses two or three together.

| Term | Plain meaning |
| --- | --- |
| Rate | How many requests a client may send per unit of time, such as 10 per second. |
| Burst | A short spike above the average rate that the API still accepts. |
| Quota | A total allowance over a long period, such as 100,000 requests per day or per month. |
| Concurrency limit | How many requests from one client may be running at the same moment. |

## 2. Four Responses to a Client Over Its Limit

Once a client is over its allowance, the API can react in four ways, and many APIs combine two. The choice depends on whether the client can wait, how costly the work is, and whether the client or the server is the real problem.

![Decision tree: answer HTTP 503 when the whole service is overloaded, process the request when the client is within its allowance, hold it in a short queue when the client can wait, serve cached or smaller data when that is good enough, and otherwise answer HTTP 429 with Retry-After](../images/543e0887e1-api-throttling-response-decision-v2.png)

Check for overload first and the client allowance second; queue or degrade only when the client can live with it.

### 2.1. Refusing at Once With HTTP 429

The cheapest reaction is to refuse the request right away with HTTP 429, which [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html) defines. The server does almost no work, and the client learns at once that it must slow down. Most public APIs use this as their main reaction. Its cost falls on the client, which must handle the error and retry later.

### 2.2. Queueing for a Moment

Instead of refusing, the server can hold the request briefly until capacity frees up. This is throttling in the strict sense, because the client is slowed rather than stopped. It suits small overshoots and simple clients that handle errors badly. The price is that a waiting request still holds a connection and some memory. So the wait must be short, often under a second, and the queue needs a maximum length.

### 2.3. Answering With Less Data

The API can return a cached copy, a smaller page, fewer fields, or data that is a few minutes old. Search endpoints often do this under heavy load: they skip costly ranking and return plain matches. Clients must be able to tell that the answer is reduced, for example from a documented field.

### 2.4. Shedding Load When No One Client Is to Blame

At times the whole service is overloaded, for example during a database slowdown or a traffic spike from many clients at once. No single client broke a rule, so HTTP 429 would blame the wrong party. The server should then refuse a share of incoming requests, starting with the least important ones, such as exports and reports. This is load shedding, and the matching status is [HTTP 503](https://restfulapi.net/http-status-503-service-unavailable/) with *Retry-After*.

The SRE book chapter on [handling overload](https://sre.google/sre-book/handling-overload/) explains how to rank requests by importance before dropping them, and the chapter on [cascading failures](https://sre.google/sre-book/addressing-cascading-failures/) shows what happens when nothing sheds load.

## 3. Counting Methods Behind a Limit

Every limit needs a way to decide whether the next request fits. Five methods cover almost everything found in gateways and libraries. Each uses a different amount of memory, and each fails in its own way at the edges.

### 3.1. Fixed Windows and the Boundary Burst

A fixed window counter counts each client’s requests in a fixed slice of time, such as each calendar minute. Once the count reaches the limit, further requests are refused until the next minute starts and the counter resets to zero. It needs one number per client and is cheap to store.

The weak spot is the border between two windows. With a limit of 100 per minute, a client can send 100 requests at 12:00:59 and another 100 at 12:01:00. That makes 200 requests within two seconds, double the intended rate, and the counter allowed all of them.

### 3.2. Sliding Windows

A sliding window counts the last 60 seconds measured back from the current moment, not a calendar minute. The exact variant, called a sliding log, stores a timestamp for every request. It is precise, but memory grows with traffic. The cheaper variant keeps two counts, for the current and the previous window, and weights the previous one by how much of it still overlaps. Both variants remove the boundary burst.

### 3.3. The Token Bucket, Step by Step

The [token bucket](https://en.wikipedia.org/wiki/Token_bucket) is the most common algorithm and a good default. Each client has a bucket that holds up to a fixed number of tokens. Tokens are added at a steady rate, and every request removes one. When the bucket is empty, the request is throttled. A client that stayed quiet for a while has a full bucket and may send a short burst, but over a longer period it can never go faster than the refill rate.

Two numbers define the policy. The refill rate sets the long-term average, and the bucket size sets the largest burst. A bucket of 9 tokens refilled at 3 per second, for example, allows 9 requests at once and then 3 per second.

![A request takes one token from a bucket that holds at most nine tokens and is refilled three tokens per second; if a token is found the request runs, and if the bucket is empty the API answers 429](../images/5fbcb2e369-rest-api-token-bucket-refill.png)

Saved tokens pay for bursts, while the refill rate caps the long-term average.

The function below shows the whole algorithm. It stores only two values per client, the token count and the time of the last refill. It also accepts a cost per request, which section 4.2 uses to charge more for expensive calls.

```text
function allow(clientId, cost):
    bucket = load(clientId)                  # holds tokens and lastRefill
    now = currentTime()
    elapsed = now - bucket.lastRefill
    bucket.tokens = min(capacity, bucket.tokens + elapsed * refillPerSecond)
    bucket.lastRefill = now
    if bucket.tokens >= cost:
        bucket.tokens = bucket.tokens - cost
        save(bucket)
        return ALLOW
    save(bucket)
    return REJECT, waitSeconds = (cost - bucket.tokens) / refillPerSecond
```

### 3.4. The Leaky Bucket Queue

The [leaky bucket](https://en.wikipedia.org/wiki/Leaky_bucket) turns bursts into an even flow. Requests enter a queue, and the server takes them out at a constant rate, like water dripping through a hole. When the queue is full, new requests are refused. The back end sees the smoothest possible load, which suits systems that cannot absorb bursts. The cost is extra waiting time for clients. The [Nginx limit_req module](https://nginx.org/en/docs/http/ngx_http_limit_req_module.html) works this way.

### 3.5. Capping Requests in Flight

Rate limits count requests over time, but a concurrency limit counts the requests running right now. That matters for slow endpoints. Five requests per second are harmless if each takes 50 ms. The same five per second become a problem if each one runs for 20 seconds, because the client then keeps about 100 requests open at once. A rule such as “at most 2 firmware uploads at a time per client” protects the server in a way no rate can.

### 3.6. Picking an Algorithm

For most REST APIs the token bucket is the right start, with a concurrency limit added on slow endpoints. The table compares the options for the cases where another method fits better.

| Method | Bursts | Memory per client | Main drawback |
| --- | --- | --- | --- |
| Fixed window | Allowed, up to double at the border | One counter | Boundary bursts |
| Sliding log | Controlled | One timestamp per request | Memory grows with traffic |
| Sliding window counter | Controlled | Two counters | Slightly approximate |
| Token bucket | Allowed, up to the bucket size | Two values | Needs atomic updates and a reliable clock |
| Leaky bucket | Smoothed into a steady flow | A queue | Adds waiting time |
| Concurrency limit | Not about rate | One counter | Says nothing about requests per second |

## 4. Who Gets Limited, and by How Much

The algorithm only counts. The policy decides whose requests share a counter, what each request weighs and which traffic is exempt, and customers feel these choices more than the algorithm.

### 4.1. Keying Limits to an API Key or Tenant

Each limit needs a key, which is the answer to “who sent this request?”. The best keys are an API key or an authenticated user or tenant id, because they stay the same whatever network the customer uses. An IP address makes a poor key. A whole office or mobile carrier may share one address, while an attacker can switch addresses cheaply. Keep IP-based limits for anonymous traffic, such as a login form, and set them generously.

### 4.2. Weighting Expensive Endpoints

Requests differ in cost. Reading one device is cheap, but a search across all devices with several filters may cost the database many times more. So the API can charge a cost in tokens instead of counting every request as one. In our device API, *GET /devices/{id}* costs 1 token, a filtered search costs 5, and an export costs 20. Clients get a clear rule, and the servers get load that matches what they can handle.

### 4.3. Per-Second Rates Plus Daily Quotas

Rates protect servers from short spikes, while quotas protect the business over days or months. A free plan might allow 10 requests per second and 1,000 per day. A paid plan might allow 100 per second and 100,000 per day. Both limits apply at once. The [GitHub REST API rate limits](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api) page is a good public example of mixing rates, quotas and costs.

### 4.4. Exempting Logins, Health Checks and Callbacks

Some traffic must not compete with bulk reads. Health checks, authentication and payment callbacks need their own allowances, or trusted internal callers may skip the limit. Otherwise a busy hour can lock users out of login, or make the load balancer believe the service is down because its probes were refused.

## 5. What a Throttled Response Should Say

A client that receives a vague error usually retries at once and makes things worse. A client that receives a clear answer can slow down by the right amount. Three parts of the response carry that message: the status code, the headers and the body.

### 5.1. HTTP 429 or HTTP 503?

Use HTTP 429 when this particular client has used up its own allowance. Use HTTP 503 when the service as a whole is overloaded or in maintenance, no matter who calls. The difference changes client behavior. A client that gets HTTP 429 should reduce its own rate, while a client that gets HTTP 503 should back off without assuming it did anything wrong. [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#name-retry-after) defines HTTP 503 and the *Retry-After* header that goes with both.

### 5.2. Headers That Tell Clients When to Return

The *Retry-After* header tells the client how long to wait, as a number of seconds or as an HTTP date. Many APIs also report the remaining allowance on every response, including successful ones, so clients can slow down before they hit the limit. The IETF is standardizing two fields for this in the [RateLimit header fields draft](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/), which was at version 11 in May 2026 and is not yet an RFC.

The draft defines *RateLimit-Policy*, which describes a quota, and *RateLimit*, which reports what is left of it. In the example below, the policy named per-key allows 100 requests (*q*) in a window of 60 seconds (*w*). The client has 0 requests remaining (*r*), and the quota resets in 30 seconds (*t*).

```text
HTTP/1.1 429 Too Many Requests
Content-Type: application/problem+json
Retry-After: 30
RateLimit-Policy: "per-key";q=100;w=60
RateLimit: "per-key";r=0;t=30
```

Older drafts used *RateLimit-Limit*, *RateLimit-Remaining* and *RateLimit-Reset*, and many providers still send *X-RateLimit-Limit* and *X-RateLimit-Remaining*. So clients should read the names their provider documents.

### 5.3. A Problem Details Body

A short body in the [problem details](https://www.rfc-editor.org/rfc/rfc9457.html) format helps developers who meet the error in their logs. It should say in plain words what happened, what the limit is and when to try again.

```text
{
  "type": "https://api.example.com/problems/rate-limit-exceeded",
  "title": "Too many requests",
  "status": 429,
  "detail": "You sent more than 100 requests in the last minute. Try again in 30 seconds."
}
```

## 6. Counting Correctly on Several Servers

So far we have assumed a single server. Real APIs run several instances behind a load balancer, and that changes the counting. If each instance keeps its own counter, a client limited to 100 requests per minute can spread its calls over five instances and have 500 accepted.

![Clients send requests to an API gateway that checks a limit using shared counters in a store such as Redis, then forwards allowed requests to several API instances and answers 429 when the limit is exceeded](../images/dc6b7987ff-rest-api-throttling-shared-counters.png)

One shared counter per client keeps the limit exact however many instances run behind the gateway.

### 6.1. Per-Instance Counters

Counting inside each instance is fast and adds no dependency, which is enough to protect that instance from overload. It cannot enforce an exact limit per customer. Dividing the limit by the instance count helps only while traffic spreads evenly and the count stays fixed.

### 6.2. One Counter in Redis

For exact limits, all instances must update the same counter, usually in a fast in-memory store such as [Redis](https://redis.io/). Reading the bucket, refilling it and taking a token must happen as one atomic step, which means no other request can run in the middle of it. Otherwise two instances can both see the last token and both let a request through. A short [Lua script run inside Redis](https://redis.io/docs/latest/develop/programmability/eval-intro/) is the usual way to get that atomic step.

This approach costs one extra network round trip per request and adds a dependency that can fail. Decide in advance what happens when Redis is unreachable. Most APIs fail open, which means they let requests through, because a broken limiter should not take the whole API down. Pair that with a generous per-instance limit as a safety net.

### 6.3. Rejecting at the Gateway

Many teams enforce limits in an API gateway or reverse proxy in front of the application, so refused requests never reach the application servers. Managed gateways such as [Amazon API Gateway](https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html) offer per-client and per-route throttling settings. Keep a second limit inside the application for expensive operations that only the application can price, such as exports.

## 7. Being a Good Client of a Throttled API

Throttling works best when clients cooperate. API owners should teach these habits in their docs, and API consumers should follow them.

### 7.1. Watching the Remaining Allowance

When responses report how many requests remain, slow down before the count reaches zero. When a response carries *Retry-After*, wait at least that long. Some providers block keys that keep sending at full speed.

### 7.2. Exponential Backoff With Jitter

When a request fails with HTTP 429 or HTTP 503 and has no *Retry-After*, wait before the next try and double the wait after each failure. That is exponential backoff. Then pick a random wait between zero and that ceiling, which is called jitter. Without jitter, a thousand clients refused at the same second all come back at the same second. The [AWS Builders’ Library article on retries and backoff](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/) shows why the random part matters.

![A client tries three times and receives 429 each time, waiting one, two and four seconds between attempts, and succeeds on the fourth try](../images/d08f6ef2d2-rest-api-retry-backoff-waits.png)

Each refused attempt doubles the wait ceiling, and a *Retry-After* value from the server replaces the calculation.

```text
attempt = 0
loop:
    response = send(request)
    if response.status is not 429 and not 503:
        return response
    attempt = attempt + 1
    if attempt > maxAttempts:
        report the failure and stop
    if response has Retry-After:
        wait = value of Retry-After
    else:
        ceiling = min(maxWait, baseWait x 2 to the power of attempt)
        wait = random number between 0 and ceiling
    pause for wait, then go back to loop
```

### 7.3. Retrying Writes Safely

Retrying a GET is harmless. Retrying a POST that creates something can create it twice when the first attempt worked but its response was lost. Send an idempotency key, a unique id the server uses to spot repeats, with such requests, as described in our guide to [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/), and cap the number of attempts.

### 7.4. Throttling Ourselves Before the Server Does

The best request is the one never sent. A client can cache responses, merge several calls into one batch, and run its own token bucket set slightly below the documented limit. A client that throttles itself almost never sees HTTP 429.

## 8. Three Ways to Add Throttling: Bucket4j, Resilience4j and Nginx

The next three examples go from application code to infrastructure. The first two are Java libraries that fit well into Spring Boot, and our [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/) cover the framework itself. We have not executed these snippets for this article, so treat them as sketches to adapt and test in your own project.

### 8.1. A Token Bucket Filter With Bucket4j

[Bucket4j](https://bucket4j.com/) implements the token bucket for Java and can keep its state in Redis or another shared store when limits must hold across instances. The servlet filter below keeps one bucket per API key with 100 tokens refilled every minute. It reports the remaining tokens in the *RateLimit* header and answers HTTP 429 with *Retry-After* and a small problem body when the bucket is empty.

```text
@Component
public class ThrottleFilter extends OncePerRequestFilter {

    // One bucket per API key, kept in memory on this instance only.
    // For a cluster, store buckets in a shared store (see section 6),
    // and use a cache with expiry so the map cannot grow forever.
    private final ConcurrentMap<String, Bucket> buckets = new ConcurrentHashMap<>();

    private Bucket newBucket() {
        return Bucket.builder()
                .addLimit(limit -> limit.capacity(100).refillGreedy(100, Duration.ofMinutes(1)))
                .build();
    }

    @Override
    protected void doFilterInternal(HttpServletRequest req, HttpServletResponse res,
                                    FilterChain chain) throws ServletException, IOException {
        // Run this filter after authentication, so only valid keys get a bucket.
        String apiKey = req.getHeader("X-Api-Key");
        if (apiKey == null || apiKey.isBlank()) {
            res.sendError(HttpServletResponse.SC_UNAUTHORIZED);
            return;
        }
        Bucket bucket = buckets.computeIfAbsent(apiKey, k -> newBucket());
        ConsumptionProbe probe = bucket.tryConsumeAndReturnRemaining(1);
        if (probe.isConsumed()) {
            res.setHeader("RateLimit", "\"per-key\";r=" + probe.getRemainingTokens());
            chain.doFilter(req, res);
        } else {
            long nanos = probe.getNanosToWaitForRefill();
            long waitSeconds = Math.max(1, (nanos + 999_999_999L) / 1_000_000_000L); // round up
            res.setStatus(429);
            res.setHeader("Retry-After", String.valueOf(waitSeconds));
            res.setContentType("application/problem+json");
            res.getWriter().write("{\"title\":\"Too many requests\",\"status\":429}");
        }
    }
}
```

Two details matter here. The wait time is rounded up, so the client never comes back a fraction of a second too early. And the filter should run after authentication, because a filter that creates a bucket for any header value lets an attacker fill memory with fake keys.

### 8.2. The Resilience4j RateLimiter

[Resilience4j](https://resilience4j.readme.io/docs/ratelimiter) offers a *RateLimiter* that we attach to a method with an annotation. It counts inside each instance, so it suits protecting one node or a call to a fragile downstream service, not an exact per-customer limit across a cluster. With *timeout-duration=0*, a call over the limit fails at once with a *RequestNotPermitted* exception, which an exception handler can map to HTTP 429.

```text
# application.properties
resilience4j.ratelimiter.instances.devices.limit-for-period=50
resilience4j.ratelimiter.instances.devices.limit-refresh-period=1s
resilience4j.ratelimiter.instances.devices.timeout-duration=0

@RateLimiter(name = "devices")
public List<Device> findDevices(String status) { ... }
```

### 8.3. Nginx limit_req in Front of the API

Nginx can throttle before requests reach the application at all. The configuration below allows 10 requests per second per client address, plus a burst of 20 extra requests, and answers HTTP 429 to the rest. Without *limit_req_status*, Nginx would answer HTTP 503, which tells clients the wrong story.

```text
limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;

server {
    location /devices/ {
        limit_req zone=api burst=20 nodelay;
        limit_req_status 429;
    }
}
```

With *nodelay*, the burst is served at once. Without it, Nginx spaces the burst out over time, which is the queueing reaction from section 2.2. For authenticated traffic, key the zone by *$http_x_api_key* instead of the IP address.

## 9. A Throttling Policy for the Device API

Putting the pieces together, the policy below is an example for our device API. It mixes rates, costs, concurrency limits and quotas, so each endpoint gets the protection its cost calls for. The numbers are illustrations, not recommendations.

| Endpoint or plan | Limit | Reason |
| --- | --- | --- |
| *GET /devices* and *GET /devices/{id}* | 100 requests per minute per API key, bucket size 100 | Cheap reads, so bursts are fine. |
| *GET /devices* with search filters | 5 tokens per request | Each search touches several indexes. |
| *PUT /devices/{id}/configurations* | 20 requests per minute per API key | Writes trigger work in other services. |
| Firmware uploads | 5 per hour, at most 2 at the same time | Large and slow requests. |
| *GET /devices/export* | 1 at a time, 10 per day | Very expensive for the database. |
| Free and paid plans | 1,000 and 100,000 requests per day | Business tiers. |

## 10. Testing Limits and Watching HTTP 429 Rates

A limit that was never tested is a guess. Run a load test that goes past the limit and check three things: requests over the limit get HTTP 429, requests under it are unaffected, and the servers stay healthy while refusing. Our guide to [REST API performance testing](https://restfulapi.net/rest-api-performance-testing/) shows how to generate that load.

In production, chart the count of HTTP 429 per client and per endpoint. A few clients with many refusals usually need help or a bigger plan. Many clients refused at the same time usually means the limit is too low, or a release made clients send more calls. Zero refusals for months may mean the limit is too loose to protect anything. Our guide to [API monitoring and analytics](https://restfulapi.net/api-monitoring-and-analytics/) shows how to build those panels and alerts.

## 11. Throttling Problems and Their Fixes

Most throttling trouble comes from a handful of design slips. The table pairs each symptom with its usual cause and fix.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Customers in one office are refused while the rest are fine. | Limits are keyed by IP address only. | Key limits by API key or tenant, and keep IP limits for anonymous routes. |
| Clients retry in tight loops after errors. | The API returns HTTP 500 or a timeout instead of HTTP 429, or omits *Retry-After*. | Return HTTP 429 with *Retry-After* and a problem body. |
| Clients get several times their allowance. | Each instance counts on its own. | Move counters to a shared store or to the gateway. |
| A few heavy endpoints still overload the database. | Every request counts as one. | Charge higher costs, and add concurrency limits on slow routes. |
| The API goes down when Redis does. | The limiter fails closed. | Fail open with a per-instance safety limit. |

## 12. Throttling Questions Developers Search For

These questions come up often once an API starts refusing requests.

### 12.1. What Is a Good Default Rate Limit?

No number fits every API. Start from what the servers handle in a load test, divide it by the number of clients expected at peak, and keep a safety margin. Then adjust after watching real traffic. Raising a limit later is painless, while lowering one that customers rely on causes complaints.

### 12.2. Should Failed Requests Count Toward the Limit?

Usually yes, because a failed request still costs server time. For login and password endpoints, count failures separately and apply a stricter limit, since that limit is what slows down password guessing.

## 13. Conclusion

Throttling protects the shared parts of an API from one client that sends too much. Pick a counting method that fits your traffic, keep the counters in a shared store when you run several servers, and answer with HTTP 429 and a *Retry-After* header. Tell clients the limits up front, and watch the HTTP 429 rate to tune them.

## 14. References

The standards, books and tool docs below are the sources this guide draws on.

- [RFC 6585: Additional HTTP Status Codes (HTTP 429)](https://www.rfc-editor.org/rfc/rfc6585.html)

- [RFC 9110: HTTP Semantics (HTTP 503 and the Retry-After header field)](https://www.rfc-editor.org/rfc/rfc9110.html)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [IETF draft: RateLimit header fields for HTTP](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/)

- [Google SRE book: Handling Overload](https://sre.google/sre-book/handling-overload/)

- [Google SRE book: Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/)

- [AWS Builders’ Library: Timeouts, retries and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)

- [Bucket4j documentation](https://bucket4j.com/)

- [Resilience4j: RateLimiter](https://resilience4j.readme.io/docs/ratelimiter)

- [Nginx: ngx_http_limit_req_module](https://nginx.org/en/docs/http/ngx_http_limit_req_module.html)

- [Amazon API Gateway: Throttle requests to your REST APIs](https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html)

- [GitHub Docs: Rate limits for the REST API](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api)

Happy Learning !!
