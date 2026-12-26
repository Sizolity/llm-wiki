<!-- 来源: https://restfulapi.net/rest-api-performance-testing/ | 分类: Guides | 原站标题: REST API Performance Testing | 发布: 2026-09-29 | 更新: 2026-09-29 -->

# REST API Performance Testing

REST API performance testing means sending realistic traffic to an API from a tool, measuring how fast it answers and how often it fails, and comparing those numbers with goals agreed in advance. It shows how the API behaves under real load before users find the weak spots, such as slow endpoints, a full database connection pool or timeouts. If the API misses a goal, the test fails, the same way a unit test fails.

In this guide, we look at the four numbers that matter in a test report, the five common types of tests, and the setup that makes results worth trusting. Then we write k6 scripts for the device API from our [REST API design tutorial](https://restfulapi.net/rest-api-design-tutorial-with-example/), read the summary they print, and run them in a build pipeline.

## 1. What a Performance Test Answers That a Functional Test Cannot

A functional test sends one request and checks that the answer is correct. A performance test sends thousands of requests, often at the same time, and checks that the answers stay correct and fast. It also tells us how many requests per second the API can take before it slows down, and how it behaves once it is past that point.

We test the API directly, with no browser or user interface in between. That removes noise from page rendering and makes runs easier to repeat. REST also helps here. Because each request is [stateless](https://restfulapi.net/statelessness/), meaning it carries everything the server needs, a tool can run many *virtual users* in parallel. A virtual user is a small loop in the test tool that acts like one client and sends requests one after another.

## 2. The Four Numbers to Read in Every Report

A test tool can print dozens of numbers, but four of them tell most of the story. They are the same four “golden signals” that the [Google SRE book](https://sre.google/sre-book/monitoring-distributed-systems/) recommends for monitoring live systems: latency, traffic, errors and saturation. In load testing, we usually call traffic *throughput*.

![The four metrics to watch in a performance test: latency, throughput, errors and saturation](../images/ec0d6499fc-rest-api-performance-metrics.png)

A useful report covers all four signals. Fast responses mean little if errors are high or the server is nearly full.

### 2.1. Latency Percentiles Instead of the Average

*Latency* is the time from sending a request until the full response arrives. The average latency is a tempting summary, but it hides the slow requests. Take 100 requests as an example. If 95 requests take 100 ms and 5 requests take 5 seconds, the average is 345 ms. No single user had a 345 ms experience. Most were fast, and a few waited far too long.

Percentiles describe those groups separately. The *p50*, or median, is what a typical request sees. The *p95* is the time that 95 percent of requests beat, and the *p99* shows how bad the slowest 1 percent gets. We set goals on p95 and p99, because those values describe the users who had a bad moment.

![A response time distribution with a long tail, showing p50, average, p95 and p99](../images/c619fc764a-rest-api-latency-percentiles-chart.png)

The slow tail pulls the average away from the typical request, so goals belong on p95 and p99.

### 2.2. Throughput and the Requests-in-Flight Formula

*Throughput* is the number of requests the API completes per second. As we add load, throughput rises until some resource is full. After that it stays flat or even drops, while latency keeps going up. That turning point is the practical capacity of the API.

A simple rule, known as Little’s Law, links throughput and concurrency. The number of requests in flight equals requests per second multiplied by the average response time in seconds. As an example, 200 requests per second at 0.25 seconds each means about 50 requests are open at any moment. That number is a good first guess for the size of a thread pool or a database connection pool, and for how many virtual users a test needs.

### 2.3. Error Rate, Including Failures Hidden in HTTP 200

The error rate is the share of requests that failed. Count server errors in the HTTP 5xx range, timeouts and dropped connections. When we test limits on purpose, also count every HTTP 429 that a [rate limiter](https://restfulapi.net/rest-api-rate-limit-guidelines/) sends when a client asks too often. A run with great latency and 3 percent failures has not passed.

Status codes are not the whole check. Some APIs answer HTTP 200 with an error message in the body, so a good test also reads the body. Our list of [HTTP status codes](https://restfulapi.net/http-status-codes/) explains what each code should mean.

### 2.4. Saturation on the Server Side

*Saturation* tells us how close a resource is to its limit. The resource can be CPU, memory, garbage collection pauses, database connections, a thread pool queue, disk or network. The test tool cannot see any of these, so we watch the server with our monitoring tools during the run. When latency starts to climb, the resource that is nearly full is usually the cause.

## 3. Five Load Shapes and When to Use Each

Different questions need different tests. What separates them is the *load shape*, which is how the number of virtual users or requests changes over time. A load test at expected traffic is the default. The other four answer narrower questions.

![Five load shapes: smoke, load, stress, spike and soak](../images/7a9c4f9b2d-rest-api-performance-test-types.png)

Each test type is a different load curve over time, and each curve answers a different question.

| Test | Question it answers | Typical shape | When to run it |
| --- | --- | --- | --- |
| Smoke | Do the script and the API work at all? | 1 to 5 users for a minute | On every pull request |
| Load | Do we meet our goals at expected traffic? | Ramp up, hold, ramp down | Before each release |
| Stress | Where does it break, and how does it fail? | Raise the load in steps until errors grow | Before launches and for capacity planning |
| Spike | Does it survive a sudden burst? | Jump to a high load, then drop | Before campaigns and events |
| Soak | Does it stay healthy for hours? | Steady, moderate load for hours | Before major releases, to find memory and connection leaks |

A stress test also checks recovery. After the load drops back to normal, latency and errors should settle without anyone restarting the service. If they do not, we have found a problem that matters as much as the breaking point itself.

![A decision tree that picks smoke, load, stress, spike or soak testing from five yes or no questions](../images/c54611e13c-rest-api-performance-test-decision-tree.png)

Start with a smoke test after any change, and fall back to a load test when no special risk applies.

## 4. Preparing a Test You Can Trust

Random load tests give random answers. A fixed routine keeps one run comparable with the next, which is what lets us say a change made the API faster or slower.

![A five step workflow for REST API performance testing that repeats after each fix](../images/ff56f13e7b-rest-api-performance-testing-workflow.png)

Testing is a loop: each fix is measured with the same test and compared with the saved baseline.

### 4.1. Write the Goal as an SLO

A *service level objective* (SLO) is a measurable target the team agrees on. For example, the team might agree that 95 percent of *GET /devices/{id}* requests finish in under 300 ms at 200 requests per second, with fewer than 0.5 percent errors. Without a goal, a result is only a number. The right values depend on your users, so agree on them with the product owner instead of copying them from an article, this one included.

### 4.2. Copy the Traffic Mix From Real Logs

Access logs and monitoring data show how clients really use the API. Most APIs see far more reads than writes, so a test that hits one endpoint gives a skewed picture. Mix the endpoints in the same proportions as the logs. Use many different ids, or every request becomes a cache hit and the test measures the cache instead of the API. Our guide on [REST API caching](https://restfulapi.net/caching/) explains why that difference matters.

For tests that control the number of users, add *think time*, a short pause between calls like the pauses real people make. For tests that control the request rate, the tool handles the pacing, as we will see in section 5.2.

### 4.3. Make the Test Environment Look Like Production

The test environment decides whether results mean anything. These are the setup rules that catch most teams out.

- Match production in hardware, configuration and data volume. A table with 100 rows behaves very differently from one with 50 million.

- Replace third-party services with stubs, small fake servers that answer like the real ones. Otherwise their slowness ends up in our numbers, or they block us.

- Run the load generator on a different machine from the API, and watch its CPU too. A busy generator measures itself instead of the API.

- Let caches, connection pools and the JIT compiler warm up. The JIT compiler turns frequently used code into faster machine code while the app runs, so the first minute is slower than the rest. Start measuring after the ramp-up, or discard the first minute.

- Reset test data after write tests, and design write endpoints so that retries are safe. Our page on [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) shows how.

### 4.4. Change One Thing per Run

Ramp the load up slowly, hold it long enough for numbers to settle, then bring it down. Put the tool’s metrics and the server’s metrics on the same timeline, and note the moment trouble starts. After the run, compare the results with the goal and with the last saved baseline. If we change the pool size, an index and the cache in one go, we will never know which one helped.

## 5. Load Testing the Devices Endpoint With k6

k6 is an open source load testing tool from Grafana Labs. Tests are JavaScript files, and the tool runs from the command line, which suits developers and build pipelines. The first scenario is modest: up to 50 virtual users call *GET /devices/42*, ramping up for one minute, holding for three and ramping down for one. We wrote these scripts for this guide without executing them, so try them on a test copy of your API before you rely on them.

### 5.1. A Read Test With Thresholds

*Thresholds* are pass or fail rules that k6 checks at the end of the run. In this script, fewer than 1 percent of requests may fail, p95 must stay under 500 ms and p99 under 1 second.

```text
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '1m', target: 50 },  // ramp up
    { duration: '3m', target: 50 },  // hold
    { duration: '1m', target: 0 },   // ramp down
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'],                    // under 1% errors
    http_req_duration: ['p(95)<500', 'p(99)<1000'],    // latency goals in ms
  },
};

export default function () {
  const res = http.get('https://api.example.com/devices/42');

  check(res, {
    'status is 200': (r) => r.status === 200,
    'device id is 42': (r) => r.json('id') === 42,
  });

  // ADD THINK TIME HERE: call the sleep function with 1 second (blocked by the site firewall, see note)
}
```

The parts of the script do four different jobs.

- The *stages* array is the load shape. Each stage moves the number of virtual users toward a target over a duration.

- The *thresholds* object holds the goals. If any of them is missed, k6 exits with a non-zero code. That is what fails a job in CI (continuous integration), the pipeline that builds and tests every change.

- The *check* function validates the status and the body. A failed check is counted in the report, but it does not stop the test.

- The comment marks where think time goes. Add a call to the k6 *sleep* function there with a value of 1, which pauses each virtual user for one second.

Run it from a terminal:

```text
k6 run devices-test.js
```

### 5.2. Controlling Requests per Second Instead of Users

The script above fixes the number of users. Each user waits for an answer before sending the next request. So when the API slows down, the tool sends fewer requests, and the load drops at the exact moment we wanted to see it hold. This is called a *closed model*. Real traffic usually follows an *open model*: new requests keep arriving whether or not the server is keeping up.

k6 offers arrival-rate executors for the open model. An *executor* is the part of k6 that decides how iterations are scheduled. The *constant-arrival-rate* executor below starts 200 iterations per second for five minutes and adds virtual users when responses get slow. We pick a random id from 1 to 10,000 so that the cache does not answer everything.

```text
import http from 'k6/http';
import { check } from 'k6';

export const options = {
  scenarios: {
    steady_reads: {
      executor: 'constant-arrival-rate',
      rate: 200,            // iterations started per timeUnit
      timeUnit: '1s',
      duration: '5m',
      preAllocatedVUs: 60,  // about 200 req/s x 0.25 s, plus headroom
      maxVUs: 200,
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.005'],
    http_req_duration: ['p(95)<300'],
  },
};

export default function () {
  const id = Math.floor(Math.random() * 10000) + 1;
  const res = http.get('https://api.example.com/devices/' + id);
  check(res, { 'status is 200': (r) => r.status === 200 });
}
```

There is no think time here, because the executor sets the pace. If k6 runs out of virtual users, it skips iterations and counts them in the *dropped_iterations* metric. A non-zero value means the test did not send the rate we asked for. Raise *maxVUs*, or treat it as a sign that the API is already past its capacity.

### 5.3. Testing Endpoints That Write Data

Write tests need a token and unique data. The *setup* function runs once before the test, so we log in there and pass the token to every virtual user. The built-in *__VU* and *__ITER* values give each virtual user and each loop a different number, which makes every device name unique.

```text
import http from 'k6/http';
import { check } from 'k6';

const BASE = 'https://api.example.com';

export function setup() {
  const res = http.post(
    BASE + '/login',
    JSON.stringify({ user: 'load-test', password: __ENV.TEST_PASSWORD }),
    { headers: { 'Content-Type': 'application/json' } }
  );
  return { token: res.json('token') };
}

export default function (data) {
  const payload = JSON.stringify({
    name: 'router-' + __VU + '-' + __ITER,
    status: 'ACTIVE',
  });

  const res = http.post(BASE + '/devices', payload, {
    headers: {
      'Content-Type': 'application/json',
      Authorization: 'Bearer ' + data.token,
    },
  });

  check(res, { 'status is 201': (r) => r.status === 201 });
}
```

Use a dedicated test account and never write a real password into a script. Pass it as an environment variable instead, for example *k6 run -e TEST_PASSWORD=… devices-write-test.js*, and read it through *__ENV*.

### 5.4. Reading the k6 Summary

When the run ends, k6 prints a summary. Since k6 v1.0, the default format is a compact one that groups thresholds first and totals after them. Start with the threshold lines, because they say whether the run passed. Then read latency, error rate and throughput.

![An example k6 end-of-test summary with notes on thresholds, latency percentiles, error rate and throughput](../images/9620453e23-k6-summary-annotated.png)

Read the thresholds first, then p(95) latency, the error rate and requests per second. The values are examples.

By default, the duration line shows *avg*, *min*, *med*, *max*, *p(90)* and *p(95)*. To see p99 in the totals as well, add *–summary-trend-stats=”avg,med,p(95),p(99),max”* to the command. The figure simplifies the layout a little, so your output will look slightly different.

## 6. Picking a Load Testing Tool

The concepts in this guide work in any of these tools. The bigger difference is how tests are written and who on the team will maintain them.

| Tool | Tests are written in | Good fit for | Keep in mind |
| --- | --- | --- | --- |
| [k6](https://grafana.com/docs/k6/latest/) | JavaScript or TypeScript | Code-based tests and CI pipelines | Thresholds and exit codes are built in |
| [Apache JMeter](https://jmeter.apache.org/) | A GUI, saved as XML test plans | Teams that prefer a GUI, many protocols | Build plans in the GUI, but run real load from the command line |
| [Gatling](https://docs.gatling.io/) | Java, JavaScript, TypeScript, Scala or Kotlin | Code-based scenarios with detailed HTML reports | Fits JVM projects well |
| [Locust](https://locust.io/) | Python | Python teams and custom user behavior | Supports distributed runs across machines |
| ApacheBench (ab), wrk | Command line flags | A quick check of one endpoint | Not suited to realistic traffic mixes |

For Java teams, JMeter and Gatling both run on the JVM and can point at any Spring Boot API. Our sister site has [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/) if you need an API to practice on. In the end, pick the tool your team will keep using. A simpler tool that everyone can run beats a stronger one that only one person understands.

## 7. From Slow Numbers to a Cause

A failed threshold tells us that something is slow, not why. The symptoms below show up again and again in REST APIs, and each one points to a likely cause and a first thing to try.

| Symptom | Likely cause | What to try |
| --- | --- | --- |
| Latency grows with the number of related records | N+1 queries | Fetch related data in one query. See the [N+1 problem](https://restfulapi.net/rest-api-n-1-problem/). |
| Slow list endpoints and high memory use | Returning too many records | Add [pagination, sorting and filtering](https://restfulapi.net/api-pagination-sorting-filtering/). |
| The same data is loaded again and again | No caching | Add HTTP caching headers or an application cache. See [caching](https://restfulapi.net/caching/). |
| Timeouts under load while the database pool is at its maximum | A small pool or slow queries | Tune the pool size, add indexes and fix the slowest queries. |
| Large responses and high network use | Big payloads | Turn on compression and return only the fields clients need. |
| Requests wait on slow work | Long jobs done inside the request | Return HTTP 202 and finish the work in the background. See [long-running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/). |
| The test starts getting HTTP 429 answers | The rate limiter is working | Spread load across several test clients that match real per-client limits. |

Some problems come from the test, not the API. If latency rises while the server CPU is low, check the load generator’s CPU and network first. If errors start the moment the test begins, run the smoke version and read the first failed response body. Wrong URLs, expired tokens and missing *Content-Type* headers cause many false alarms.

When the fix needs a change in the architecture, such as more instances or a different data store, our guide on [designing REST APIs for scalability](https://restfulapi.net/designing-rest-apis-for-scalability/) covers those decisions. The [REST API best practices](https://restfulapi.net/rest-api-best-practices/) page is a good companion for smaller design fixes.

## 8. Mistakes That Make Results Misleading

Most bad test results come from the setup, not the tool. Each pair below shows a common habit and the better alternative.

- Wrong: reporting only the average response time. Right: reporting p95 and p99 next to it, so the slow requests stay visible.

- Wrong: calling one endpoint with one id. Right: mixing endpoints and ids in the proportions the logs show.

- Wrong: running the load generator on the API server. Right: running it on its own machine and watching its CPU.

- Wrong: testing only successful requests. Right: including validation errors, HTTP 404 lookups and failed logins, because they also cost server time.

- Wrong: one big test the night before a release. Right: a small test on every change and a longer one on a schedule.

- Wrong: load testing production with no safeguards. Right: using a production-like environment, or if there is no other way, read-only traffic at low load with a test account and a stop switch.

## 9. Gating Builds on Performance in CI/CD

A test that runs once goes stale quickly. Two levels work well for most teams: a short smoke test on every pull request, and a longer load test every night or before a release. Because k6 exits with a non-zero code when a threshold fails, the pipeline step fails on its own, and nobody has to remember to read a report.

```text
# on every pull request
k6 run --vus 5 --duration 30s tests/smoke.js

# nightly or before a release
k6 run --out json=results.json tests/load.js
```

Save the results of each run and compare them with the previous ones. Slow drift, where each release adds a few milliseconds, is invisible in any single run but obvious in a chart of the last twenty. A cost to keep in mind is that nightly load tests need a stable environment that nothing else uses at the same time, or the numbers will jump around for reasons unrelated to the code.

## 10. Questions People Ask About API Performance Testing

These are the questions that come up most often when teams start load testing a REST API.

### 10.1. What Is a Good Response Time for a REST API?

No number fits every API, because it depends on the endpoint and its users. Many teams aim for a few hundred milliseconds at p95 for endpoints that people wait on, and allow more for reports or exports. Write the goal down for each important endpoint and test against it.

### 10.2. What Is the Difference Between Load Testing and Stress Testing?

A load test checks that the API meets its goals at the traffic we expect. A stress test goes past that traffic on purpose to find the breaking point, to see how the API fails, and to check that it recovers afterward.

### 10.3. How Many Virtual Users Do We Need?

Start with the peak requests per second from monitoring and multiply it by a safety margin, such as 2. Then use the formula from section 2.2: requests per second multiplied by response time in seconds gives the number of requests in flight. With an arrival-rate executor, k6 can add users as needed up to *maxVUs*.

## 11. Conclusion

Performance testing turns “it feels slow” into numbers we can act on. Set a written goal, measure p95 and p99 latency, throughput, errors and saturation, and pick the load shape that matches the question. Keep the environment close to production, change one thing per run, and let thresholds fail the build. Then a slow endpoint shows up in a nightly run instead of in a fleet-wide update.

## 12. References

These sources explain the tools and ideas used in this guide in more depth.

- [Google SRE Book: Monitoring Distributed Systems](https://sre.google/sre-book/monitoring-distributed-systems/)

- [k6 documentation: Thresholds](https://grafana.com/docs/k6/latest/using-k6/thresholds/)

- [k6 documentation: Open and closed models](https://grafana.com/docs/k6/latest/using-k6/scenarios/concepts/open-vs-closed/)

- [k6 documentation: End-of-test summary](https://grafana.com/docs/k6/latest/results-output/end-of-test/)

- [Apache JMeter: Best Practices](https://jmeter.apache.org/usermanual/best-practices.html)

- [Gatling documentation](https://docs.gatling.io/)

- [Locust](https://locust.io/)

Happy Learning !!
