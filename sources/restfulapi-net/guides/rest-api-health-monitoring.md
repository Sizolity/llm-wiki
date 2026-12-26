<!-- 来源: https://restfulapi.net/rest-api-health-monitoring/ | 分类: Guides | 原站标题: REST API Health Monitoring: Health Checks, Metrics, Alerts | 发布: 2026-09-29 | 更新: 2026-09-30 -->

# REST API Health Monitoring: Health Checks, Metrics, Alerts

REST API health monitoring is the set of automatic checks that tell machines and people whether each copy of an API can serve requests right now. Load balancers and Kubernetes use the answer to send traffic only to healthy servers and to restart stuck processes. People use it to learn about trouble before customers do. A good setup separates “is the process running” from “can it do its job”, because a server can answer *GET /health* and still fail every real request.

In this guide, we split the single *health* endpoint into separate checks with different jobs, design their responses, and check dependencies without causing a new outage. Then we wire the checks into Spring Boot and Kubernetes, add a probe from outside, and look at the problems teams hit most often. For the wider topic of dashboards, metrics and usage data, see the companion guide on [API monitoring and analytics](https://restfulapi.net/api-monitoring-and-analytics/).

## 1. Four Questions Behind Every Health Setup

A health setup answers four different questions, and each one is asked by a different caller. Mixing them into one endpoint is the root of most health check bugs. A *probe* is a small automatic request that asks one of these questions on a schedule. An *orchestrator* is the platform that starts, stops and restarts copies of our API, such as [Kubernetes](https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/). A *load balancer* spreads incoming requests over those copies, which we call instances.

| Question | Who asks it | What happens on a bad answer |
| --- | --- | --- |
| Is the process alive, or stuck? | The orchestrator, through a liveness probe | The instance is restarted. |
| Can this instance serve traffic right now? | The load balancer or orchestrator, through a readiness probe | The instance stops receiving requests until it recovers. |
| Does the API work for someone outside our network? | An external probe, also called a synthetic check | A person is alerted. |
| Is the API fast and correct enough for users? | Metrics and alerts | A person is alerted, or a ticket is opened. |

The first two questions are answered by endpoints inside the API. The third needs a caller outside our network. The fourth goes beyond health checks into monitoring, which we touch on in section 7. Let’s start with the endpoints, because everything else builds on them.

## 2. Liveness, Readiness and Startup Checks

Kubernetes popularized three kinds of probes, and the same split works behind any load balancer. Each kind triggers a different reaction, so each must test something different. If a check tests the wrong thing, the platform reacts in the wrong way.

### 2.1. Liveness: Is the Process Stuck?

A liveness check asks one narrow question: is the process still able to do any work at all? A process can be running and still be stuck. A deadlock, where two threads wait on each other forever, is a typical cause. So is a thread pool where every thread waits on something that never returns. A restart is the usual cure for such a state, and that is the only thing a failed liveness check should cause.

Because a restart is a heavy reaction, the liveness check must stay cheap and local. It should not call the database or any other service. If the database is down, a restart does not bring it back. It only adds a slow, cold start on top of the outage, with empty caches and new connections.

### 2.2. Readiness: Should This Instance Get Traffic?

A readiness check asks whether this instance can handle a request at this moment. It returns a failure while the application is still starting, while it is shutting down, and while a dependency it cannot work without is unreachable. On a failure, the load balancer takes the instance out of rotation, which means it stops sending new requests there. Nothing is restarted. When the check passes again, traffic comes back.

![An orchestrator or load balancer probes an API instance: a failed liveness probe restarts it, a failed readiness probe only stops traffic](../images/81330de2bf-rest-api-liveness-vs-readiness-probes.png)

A failed liveness probe leads to a restart. A failed readiness probe only pauses traffic, because the process itself is fine.

In our opening story, a readiness check that ran a small database query would have failed on all three new servers. The rollout would have stalled, and the old release would have kept serving users.

### 2.3. Startup: Giving Slow Boots Time

Some services need a minute or two to start. They may load a large cache or run database migrations first. A liveness probe that begins too early sees no answer and restarts the service. The restarted service starts slowly again, and the cycle repeats. Engineers call this a restart loop.

A startup check prevents that loop. While it runs, the liveness and readiness probes wait. Once the startup check passes for the first time, it stops and hands over to the other two. The timeline below uses the example Kubernetes settings from section 5.3.

![Timeline of one pod: the startup probe passes at 45 seconds, readiness probes then keep it in rotation, and after the app gets stuck two failed readiness checks remove it from traffic and three failed liveness checks restart it](../images/0316bd22cc-rest-api-health-probe-timeline-v2.png)

With these example settings, a stuck instance leaves the rotation about 10 seconds after it hangs, and Kubernetes restarts it about 20 seconds later.

### 2.4. Shallow and Deep Checks

A *shallow* check confirms that the process answers. A *deep* check also tries the dependencies, such as the database or a message queue. Neither kind is better. They serve different callers, and the table compares them.

| Aspect | Shallow check | Deep check |
| --- | --- | --- |
| Typical caller | The liveness probe | The readiness probe and the external monitor |
| Reaction to a failure | Restart | Take out of rotation, or alert a person |
| Risk if it is too strict | Restarts that fix nothing | All instances marked unready at the same time |
| Cost per call | Close to zero | A few milliseconds and a little load on each dependency |

## 3. Designing the Health Endpoints

Probes are machines, and machines read very little of a response. Good health endpoints put the main message where a machine looks first, and keep the details for humans.

### 3.1. Paths, Methods and Versioning

Give each check its own path, for example */health/live* and */health/ready*. Both should accept *GET* and *HEAD* without a request body. Keep them outside the versioned part of the API, such as */v2/*, so a new API version does not break the probes. Some platforms use */healthz* by convention, which works equally well. Pick one style and use it for every service.

### 3.2. The Status Code Carries the Verdict

Load balancers and orchestrators decide from the status code alone. Most of them never parse the body. So the code must carry the verdict: HTTP 200 when the check passes and HTTP 503 (Service Unavailable) when it fails. [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) defines HTTP 503 as a temporary state in which the server cannot handle the request, which is exactly what an unready instance means.

A common mistake is to return HTTP 200 with a failure written inside the JSON. A probe that does not read the body counts that answer as a pass. HTTP 500 is also a poor choice, because it suggests a bug in the health check code itself. Our [HTTP status codes guide](https://restfulapi.net/http-status-codes/) describes the other codes.

| Response | What the probe concludes | Verdict |
| --- | --- | --- |
| HTTP 200 with a body that says the database is down | The instance is healthy | Wrong |
| HTTP 500 with an error page | Something crashed, maybe the check itself | Misleading |
| HTTP 503 with a short body that names the failed check | The instance cannot serve traffic for now | Right |

### 3.3. A Response Body People Can Read

For people and dashboards, a small JSON body helps a lot. A widely copied format comes from an Internet-Draft called [Health Check Response Format for HTTP APIs](https://datatracker.ietf.org/doc/html/draft-inadarei-api-health-check). It uses the media type *application/health+json* and the status values *pass*, *warn* and *fail*. Be aware that this draft expired in 2022 and never became a standard. It is still a sensible shape to copy, and some libraries follow it.

```text
GET /health/ready HTTP/1.1
Host: api.example.com

HTTP/1.1 503 Service Unavailable
Content-Type: application/health+json
Cache-Control: no-cache

{
  "status": "fail",
  "version": "2.4.1",
  "checks": {
    "database": { "status": "fail", "responseTimeMs": 500 },
    "cache":    { "status": "pass", "responseTimeMs": 3 },
    "queue":    { "status": "warn", "responseTimeMs": 180 }
  }
}
```

The *Cache-Control: no-cache* header tells proxies and browsers not to reuse an old answer without asking again. A health answer that comes from a cache describes the past, not the present.

### 3.4. Keeping the Detailed Report Private

The full report can reveal software versions, host names and the names of internal services. That is useful reading for an attacker. A safer pattern gives the public probe only the status code and a one-word status. The detailed report is shown only to authenticated callers or on an internal network. Hiding the endpoint behind an unusual path is not protection, because paths get guessed and leaked.

Trusted probes should also skip the normal per-client limits, or a busy day can rate limit the load balancer out of its own health checks. At the same time, the endpoint still needs protection from public abuse. Our [REST API security essentials](https://restfulapi.net/security-essentials/) and [rate limit guidelines](https://restfulapi.net/rest-api-rate-limit-guidelines/) cover both sides.

## 4. Testing Dependencies Without Causing an Outage

A deep readiness check is useful, and it is also where most health check outages begin. The check runs on every instance every few seconds. A careless design multiplies a small problem across the whole fleet. Four rules keep deep checks safe.

![A readiness endpoint checks the database, cache and message queue with timeouts, then returns 200 if all critical checks pass or 503 if one fails](../images/cad30088e0-rest-api-readiness-check-dependencies.png)

Each dependency gets its own short timeout, and only a failed critical dependency turns the answer into HTTP 503.

### 4.1. Give Every Check a Short Timeout

Without a timeout, a slow database makes the health endpoint slow as well. The probe then gives up waiting and marks a perfectly good instance as failed. Set a timeout per dependency that is well below the probe’s own timeout. For example, a database limit of 500 milliseconds works with a 2 second probe timeout. Use a cheap test, such as *SELECT 1*, rather than a query over a large table.

### 4.2. Separate Critical From Optional Dependencies

Not every dependency is a reason to stop traffic. The device API cannot list devices without its database, so a database failure makes it unready. A recommendation service that suggests firmware updates is optional. If it fails, the API can still answer most requests. Report that failure as *warn*, keep returning HTTP 200, and let an alert tell a person.

### 4.3. Avoid the Shared-Dependency Trap

Picture ten instances that all use one database. The database slows down for a moment, and all ten readiness checks fail together. The load balancer now has no instance to send traffic to, and a partial slowdown turns into a full outage. Restarting or removing instances cannot fix a shared dependency anyway.

There are two common ways out. The first is to leave shared dependencies out of readiness and alert on them instead. The second is to use a higher failure threshold for them, so a short blip does not empty the pool. Some load balancers also fail open: when every target is unhealthy, they send traffic to all of them anyway. Check whether yours does before you rely on it.

### 4.4. Cache the Result for a Few Seconds

Ten instances, three probes and an external monitor can add up to several deep checks per second against the same database. Caching the result for a few seconds removes most of that load. The cost is a short delay before a failure shows up. A cache time shorter than the probe period, such as 2 to 5 seconds, keeps that delay small.

## 5. Wiring the Checks Into Spring Boot and Kubernetes

Spring Boot Actuator, the Spring module for production features, provides most of what we have designed so far. If the framework is new to you, our [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/) are a good starting point. The snippets in this section are sketches for a recent Spring Boot and Kubernetes setup. We have not executed them here, so try them on a test cluster before production.

### 5.1. Turning On the Actuator Probe Groups

After adding the *spring-boot-starter-actuator* dependency, Actuator offers the groups */actuator/health/liveness* and */actuator/health/readiness*. In current versions these probe groups are on by default, and the property *management.endpoint.health.probes.enabled* can turn them off. Older versions enabled them automatically only inside Kubernetes, so setting the property explicitly does no harm. The *show-details* setting below shows the detailed report only to authorized callers.

```text
management:
  endpoints:
    web:
      exposure:
        include: health,info,metrics
  endpoint:
    health:
      probes:
        enabled: true
      show-details: when-authorized
```

The [Actuator documentation](https://docs.spring.io/spring-boot/reference/actuator/endpoints.html) warns about one trap. If the health endpoints run on a separate management port, a probe can pass while the main port is broken. The documented fix is to set *management.endpoint.health.probes.add-additional-paths=true*. The probe groups then also answer on the main port at */livez* and */readyz*.

### 5.2. A Custom Health Indicator

Actuator already checks common dependencies, such as a configured *DataSource*. For our own rules, we implement the *HealthIndicator* interface. The example below times a call to the device registry and reports a short reason without internal details. In Spring Boot 4, *Health* and *HealthIndicator* live in the package *org.springframework.boot.health.contributor*. In Spring Boot 3, they are in *org.springframework.boot.actuate.health*.

```text
@Component
public class DeviceRegistryHealthIndicator implements HealthIndicator {

    private final DeviceRepository repository;

    public DeviceRegistryHealthIndicator(DeviceRepository repository) {
        this.repository = repository;
    }

    @Override
    public Health health() {
        long start = System.nanoTime();
        try {
            repository.count();
            long ms = (System.nanoTime() - start) / 1_000_000;
            return Health.up().withDetail("responseTimeMs", ms).build();
        } catch (Exception e) {
            return Health.down().withDetail("reason", "registry unreachable").build();
        }
    }
}
```

On a table with millions of rows, *count()* can be slow. In that case, replace it with a cheaper call, such as reading one known row. Also set a query timeout on the connection, as section 4.1 explained.

### 5.3. Probe Settings in Kubernetes

In Kubernetes, the probes sit next to the container definition. Each probe runs every *periodSeconds*, gives up after *timeoutSeconds*, and acts only after *failureThreshold* failures in a row. Requiring a few failures avoids reacting to a single slow answer. The [Kubernetes probe guide](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/) describes every field.

```text
startupProbe:
  httpGet: { path: /actuator/health/liveness, port: 8080 }
  periodSeconds: 5
  failureThreshold: 24
livenessProbe:
  httpGet: { path: /actuator/health/liveness, port: 8080 }
  periodSeconds: 10
  timeoutSeconds: 2
  failureThreshold: 3
readinessProbe:
  httpGet: { path: /actuator/health/readiness, port: 8080 }
  periodSeconds: 5
  timeoutSeconds: 2
  failureThreshold: 2
```

The arithmetic is worth doing once. The startup probe allows 24 failures, 5 seconds apart, so the service has up to 120 seconds to boot. The readiness probe removes a broken instance after 2 failures, about 10 seconds. The liveness probe restarts a stuck one after 3 failures, about 30 seconds. Readiness reacts first on purpose, because pausing traffic is cheaper than a restart.

## 6. Probing the API From Outside

Probes inside the cluster cannot see everything users see. An expired TLS certificate (the file that lets clients trust our HTTPS address), a wrong DNS record (the entry that maps our domain name to a server) or a broken gateway rule stops every real request while all internal checks pass. A *synthetic check* closes that gap. It is a scripted request sent from outside our network at a fixed interval, for example every minute from two or three regions.

The smallest useful synthetic check calls the readiness endpoint through the public address and fails on any error or on a slow answer.

```text
curl --fail --silent --show-error --max-time 5 https://api.example.com/health/ready
```

A stronger check walks a short user journey. It gets a token, creates a test device, reads it back with *GET /devices/{id}* and deletes it. That proves the API does real work, not only that it answers. Alert a person after two failures in a row, so one lost packet does not wake anybody. Real traffic metrics complement this check. They cover every endpoint and client, but they stay silent on a quiet endpoint that nobody called in the last hour.

## 7. Turning Health Signals Into Alerts

A health check protects users only if someone sees its result. Probe results, metrics, logs and traces should all end up on a dashboard and, when users are affected, in an alert. Our [API monitoring and analytics](https://restfulapi.net/api-monitoring-and-analytics/) guide covers the metrics side in depth. Here we keep to what follows directly from health checks.

![Metrics, logs, traces and external probe results flow from API instances to dashboards, alerts and the on-call engineer](../images/63a1346e78-rest-api-monitoring-signal-flow.png)

A failed probe only helps if its result reaches a dashboard and, when users feel it, the person on call.

### 7.1. Health Alerts Worth Waking Up For

Page a person for problems users feel, and send everything else to a dashboard or a ticket. The thresholds below are examples for the device API, not recommendations for every system. The [Prometheus alerting practices](https://prometheus.io/docs/practices/alerting/) page gives the same advice: alert on symptoms, keep alerts few, and link each one to a runbook. A runbook is a short page that tells the person on call what the alert means and what to try first.

| Alert | Example condition | Reaction |
| --- | --- | --- |
| No ready instances | Zero instances pass readiness for 2 minutes | Page at once. |
| External check failing | Two synthetic checks in a row fail | Page at once. |
| Restart loop | An instance restarts more than 3 times in 15 minutes | Page during working hours. |
| Optional dependency degraded | A dependency reports *warn* for 30 minutes | Open a ticket. |

Broader alerts on error rate, slow responses and error budgets belong to service level objectives. An error budget is the amount of failure a target allows. For example, a 99.9 percent monthly target allows about 43 minutes of full outage in 30 days. The [Google SRE workbook](https://sre.google/workbook/alerting-on-slos/) explains how to alert on how fast that budget is used.

### 7.2. Following a Failed Check to Its Cause

When readiness fails, the next question is why. Structured logs, written as JSON with fixed fields, let us filter by instance, route and time. Add a *correlation id*, a unique value created for each request and passed to every service it calls. One id then finds every log line of one request. The [W3C Trace Context](https://www.w3.org/TR/trace-context/) standard defines the *traceparent* header for this, and [OpenTelemetry](https://opentelemetry.io/docs/what-is-opentelemetry/) creates and passes it for us.

```text
{"time":"2026-09-29T10:15:42Z","level":"ERROR","correlationId":"9f3c1a7e","method":"GET","route":"/devices/{id}","status":503,"durationMs":5012,"message":"database timeout"}
```

Notice that the log line records the route pattern */devices/{id}* rather than the real address with a device number. Pattern-based values keep logs and metrics simple to group.

## 8. Troubleshooting Health Checks

Most health check problems show up as a pattern of restarts or lost traffic. The table maps the symptoms we see most often to their usual cause and a first fix.

| Symptom | Likely cause | First fix |
| --- | --- | --- |
| Pods restart again and again during deployment | Liveness starts before the app has booted | Add a startup probe, or raise its failure threshold. |
| All instances go unready during a short database blip | Readiness checks a shared dependency with a low threshold | Raise the threshold, or alert on the dependency instead of failing readiness. |
| Probes pass, but users get errors | The check tests the process, not the work, or runs on a separate port | Add a cheap dependency test to readiness; probe the main port. |
| Probes fail with HTTP 401 or HTTP 429 | Authentication or rate limiting applies to the probe | Exempt the probe path for trusted callers, or use a separate internal listener. |
| Health endpoint is slow under load | Deep checks run on every call without timeouts or caching | Add per-dependency timeouts and cache the result for a few seconds. |
| An instance flips between ready and unready | Timeouts are too close to normal response times | Give the probe timeout more headroom and require more failures in a row. |

## 9. The Order We Would Build It In

A full setup has many parts, and building all of them at once usually means none of them work well. This order gives the most protection for the least effort. Each step is useful on its own.

1. Add */health/live* and */health/ready* and connect them to the load balancer or orchestrator.

2. Add an external synthetic check that calls the API every minute.

3. Record request rate, error rate and response time percentiles per route. A percentile such as p95 is the time that 95 out of 100 requests stay under.

4. Add two or three alerts based on user impact, each with a runbook.

5. Write structured logs with a correlation id.

6. Add distributed tracing and service level objectives with error budgets.

A short exercise makes the ideas stick. On a test service, add both endpoints, stop the database on purpose, and watch what the readiness check and the load balancer do. Then write one alert as a sentence: when X is above Y for Z minutes, do W. Breaking it once teaches more than reading about it. Once the checks work, [REST API performance testing](https://restfulapi.net/rest-api-performance-testing/) shows where the limits are, and [designing REST APIs for scalability](https://restfulapi.net/designing-rest-apis-for-scalability/) shows how to raise them.

## 10. Questions People Ask About API Health Checks

These are the questions that come up most often when teams add their first health endpoints.

### 10.1. Should the Health Check Call the Database?

The readiness check usually should, with a trivial query and a short timeout. The liveness check should not, because restarting the API does not repair a database. For a database that every instance shares, read section 4.3 before you decide.

### 10.2. Should a Health Endpoint Require Authentication?

The bare status that probes read can usually stay open, because it reveals almost nothing. The detailed report with versions and dependency names should require authentication or be reachable only from an internal network.

### 10.3. How Often Should Health Checks Run?

For orchestrator probes, every 5 to 10 seconds is a common choice. For external synthetic checks, once a minute is a reasonable start. Deep checks that run more often than that should cache their result, so they do not load the dependencies they test.

## 11. Conclusion

Health checks are only useful when each one answers a single question. Keep liveness cheap and free of dependencies, let readiness decide whether a copy gets traffic, and give slow starters a startup check. Add an outside probe and alerts on top, and the team hears about trouble before customers do.

## 12. References

These official documents and specifications back the facts in this guide.

- [Kubernetes: Configure Liveness, Readiness and Startup Probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/)

- [Kubernetes: Liveness, Readiness, and Startup Probes (concepts)](https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/)

- [Spring Boot Reference: Actuator Endpoints](https://docs.spring.io/spring-boot/reference/actuator/endpoints.html)

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

- [Internet-Draft: Health Check Response Format for HTTP APIs (expired)](https://datatracker.ietf.org/doc/html/draft-inadarei-api-health-check)

- [Microsoft Azure Architecture Center: Health Endpoint Monitoring pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/health-endpoint-monitoring)

- [Google SRE Book: Monitoring Distributed Systems](https://sre.google/sre-book/monitoring-distributed-systems/)

- [Google SRE Workbook: Alerting on SLOs](https://sre.google/workbook/alerting-on-slos/)

- [Prometheus: Alerting practices](https://prometheus.io/docs/practices/alerting/)

- [W3C: Trace Context](https://www.w3.org/TR/trace-context/)

- [OpenTelemetry: What is OpenTelemetry?](https://opentelemetry.io/docs/what-is-opentelemetry/)

Happy Learning !!
