<!-- 来源: https://restfulapi.net/rest-api-testing/ | 分类: Tech – How To | 原站标题: REST API Testing: Strategy, Examples and Best Practices | 发布: 2026-09-30 | 更新: 2026-10-03 -->

# REST API Testing: Strategy, Examples and Best Practices

REST API testing is the practice of sending requests to an API from automated tests and checking that the status code, headers, body and saved data match what the API promised its clients. It matters because clients break on small details, such as a renamed field or a wrong status code, that unit tests never see. The usual approach is a layered suite: many fast unit tests, a strong middle layer of tests that call real endpoints, and a few end-to-end tests, all running automatically on every change.

This guide builds such a suite for a small device API with endpoints like */devices* and */devices/{id}*. We look at what each layer should cover, how to write one clear test, which assertions stay stable over time, and how to test error cases. Then we deal with databases and other services, contract tests that catch breaking changes, and the pipeline that runs everything.

Speed under load is a separate subject with its own tools, so we only touch on it here. Our guide to [REST API performance testing](https://restfulapi.net/rest-api-performance-testing/) covers that side. The examples below are for illustration and we did not execute them, so adjust imports and library versions to your own project.

## 1. What an API Test Checks

An API makes promises to the programs that call it. It promises URLs, methods, status codes, headers and JSON shapes. Together these promises are called the contract. An API test sends a real HTTP request and checks one or more of these promises, plus the effect the request had on stored data.

### 1.1. The Parts of a Response Clients Rely On

Each area below breaks clients in its own way when it changes. A good suite has at least a few checks in every row.

| Area | Example check | Failure it catches |
| --- | --- | --- |
| Status code | *POST /devices* returns HTTP 201, not HTTP 200 | A wrong code after a refactor |
| Headers | *Content-Type* is *application/json*, and *Location* points to the new device | Missing or malformed headers |
| Body | Field names, types and required fields match the schema | Renamed or removed fields |
| Saved state | A follow-up *GET /devices/{id}* returns the new device | A request that was accepted but never saved |
| Errors | Bad input returns HTTP 400 or HTTP 422 with a readable message | Stack traces, or HTTP 500 on invalid input |
| Access | A missing token gives HTTP 401, and another user’s device gives HTTP 403 or HTTP 404 | Missing authorization checks |

### 1.2. Words Used in This Guide

Testing has its own vocabulary, and a few terms appear in every section. The table explains them in plain words.

| Term | Meaning |
| --- | --- |
| Test double | Any stand-in for a real dependency, such as a stub or a mock. |
| Stub | A fake that returns fixed answers, for example a payment service that always approves. |
| Mock | A fake that also records how it was called, so the test can check those calls. |
| Fixture | The data a test needs before it starts, such as a user and a token. |
| Assertion | A check inside a test that fails the test when a result is wrong. |
| Smoke test | A tiny test set that confirms a fresh deployment is up and answering. |
| Regression test | A test added after a bug was fixed, so the same bug cannot come back. |

## 2. How Many Tests at Each Layer

Tests that involve more of the system are slower and fail for more reasons. A test that starts a browser, a server and a database can take many seconds, and a network hiccup can turn it red. The [test pyramid](https://martinfowler.com/articles/practical-test-pyramid.html) turns this into a rule of thumb: many small tests at the bottom, fewer in the middle, and only a handful at the top.

![A pyramid with many fast unit tests at the bottom, some API and contract tests in the middle, and a few slow end-to-end tests at the top](../images/dde24af690-rest-api-testing-pyramid-v2.png)

Keep the slow top layer small, and put most of the API checks in the fast middle layer.

| Layer | Scope | Typical run time | Example for the device API |
| --- | --- | --- | --- |
| Unit | One class or function, no network | Milliseconds | Validating a device name |
| API | The running API with routing, serialization and a test database | Seconds | *POST /devices*, then *GET /devices/{id}* |
| Contract | The request and response shapes two systems agreed on | Seconds | The mobile app needs *serialNumber* in every device |
| End-to-end | The whole system, including the user interface | Minutes | A user adds a device in the app and sees it in the list |

For a REST API, the middle layer deserves the most effort. Unit tests cannot see routing, JSON conversion, status codes or headers, and those are exactly what clients use. In Java, [JUnit](https://junit.org/) (now at major version 6) is the usual test runner, combined with [REST Assured](https://rest-assured.io/) or Spring [MockMvc](https://docs.spring.io/spring-framework/reference/testing/mockmvc.html). Spring Framework 7 also added [RestTestClient](https://docs.spring.io/spring-framework/reference/testing/resttestclient.html) for the same job.

## 3. Writing One Test: Arrange, Act, Assert

A readable API test has three steps. First we arrange what the test needs, such as a user and a token. Then we act by sending exactly one request. Finally we assert, which means we check what came back.

![An API test in three steps: arrange test data and a token, act by sending a POST request to devices, assert the status, header and body](../images/17a8625045-rest-api-test-anatomy.png)

One request per test keeps a failure quick to read: the setup, the call and the checks are all in view.

The REST Assured and JUnit test for *POST /devices* checks the status code, the *Location* header and two body fields.

```text
@Test
void createDeviceReturns201() {
    String token = loginAsTestUser();

    given()
        .auth().oauth2(token)
        .contentType(ContentType.JSON)
        .body(Map.of("name", "sensor-1", "type", "thermostat"))
    .when()
        .post("/devices")
    .then()
        .statusCode(201)
        .header("Location", matchesPattern(".*/devices/[0-9a-f-]+"))
        .body("name", equalTo("sensor-1"))
        .body("id", notNullValue());
}
```

Teams that prefer a graphical tool can attach the same checks to a saved request in [Postman](https://learning.postman.com/docs/tests-and-scripts/write-scripts/test-scripts/). Each check is a small JavaScript function.

```text
pm.test("returns 201", () => pm.response.to.have.status(201));
pm.test("has a Location header", () => pm.response.to.have.header("Location"));
pm.test("echoes the name", () => pm.expect(pm.response.json().name).to.eql("sensor-1"));
```

### 3.1. Keeping Tests Independent

Tests that share data fail in confusing ways. If test B reads the device that test A created, then B fails whenever it runs alone, and a bug in A also turns B red. These habits keep each test self-contained.

- Each test creates the data it needs, either at its start or in a setup method.

- Values get a unique part, such as a random suffix in a device name, so tests running in parallel do not collide.

- Each test cleans up after itself, runs inside a transaction that is rolled back, or starts from a fresh database.

- Code that reads the current time gets a fixed clock in tests, so results do not change at midnight.

## 4. Choosing Assertions That Last

The status code is the first thing to check, but it is rarely enough. An HTTP 200 response with the wrong body is still a bug. These checks catch the most problems for the least effort.

- The exact status code, such as HTTP 201 after a create and HTTP 204 after a delete with no body, as defined in [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) and listed on our [HTTP status codes](https://restfulapi.net/http-status-codes/) page.

- The headers clients read, such as *Content-Type*, *Location* after a create, and *Cache-Control* where caching matters.

- The body shape, meaning field names, types and required fields, ideally checked against a [JSON Schema](https://json-schema.org/).

- Only the values the test controls, such as the name it sent.

- The saved state, confirmed with a follow-up *GET*.

With REST Assured, a schema file on the classpath turns the shape check into one line. A removed or renamed field then fails the test, even when no assertion names that field.

```text
.then()
    .statusCode(200)
    .body(matchesJsonSchemaInClasspath("schemas/device.json"));
```

What we leave out matters as much. Assertions on details the API never promised break on harmless changes, and people soon stop trusting a suite that cries wolf.

| Fragile check | Stable check |
| --- | --- |
| The whole body equals a saved JSON string | Named fields have the expected values, and the body matches the schema |
| The list is in one exact order | The list contains the new device, or is sorted as documented |
| *createdAt* equals a fixed timestamp | *createdAt* is present and is a valid date |
| The new id is 42 | The id is present and matches the *Location* header |
| The response takes under 100 ms on a laptop | Speed is measured in a separate performance test |

## 5. Testing the Unhappy Paths

Most real bugs hide in requests that nobody tried during development: a missing field, the wrong user, the same request sent twice. For each endpoint, we list the ways a client can get it wrong and turn each one into a short test.

| Case | Request | Expected result |
| --- | --- | --- |
| Missing required field | *POST /devices* without a name | HTTP 400, with the field named in the error |
| Wrong type | *POST /devices* with a number as the name | HTTP 400 or HTTP 422 |
| No token | *GET /devices* without an *Authorization* header | HTTP 401 |
| Another user’s data | User A requests a device that belongs to user B | HTTP 403 or HTTP 404 |
| Unknown id | *GET /devices/does-not-exist* | HTTP 404 |
| Duplicate | *POST /devices* with a name that already exists | HTTP 409 |
| Wrong method | *DELETE /devices* on the whole collection | HTTP 405 with an *Allow* header |
| Body too large | *POST /devices* with a huge body | HTTP 413 |
| Repeated update | The same *PUT /devices/{id}* sent twice | The same result both times, as [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) explains |
| Page past the end | *GET /devices?page=999* | An empty page with HTTP 200, or a documented error |

Clients write code that branches on error responses, so these deserve the same care as successful ones. Check the status code, the content type, and at least one field of the error body, such as the name of the invalid field.

## 6. Databases, Services and Test Doubles

Real APIs depend on databases, message brokers, payment providers and login servers. For each dependency, a test can use the real thing or a test double. Realism catches more bugs, while doubles make tests faster and more stable.

![Decision chart for choosing between a real dependency, a fake server, a test token or a stub in REST API tests](../images/4954771268-rest-api-test-dependency-decision.png)

Run what you own for real, and fake what you cannot control.

A real database in a container, started with [Testcontainers](https://testcontainers.com/), adds a few seconds of startup time. In return, it catches problems an in-memory substitute hides, such as a unique constraint or a query that works in one database engine and not in another. For outside services, a fake server such as [WireMock](https://wiremock.org/) is usually the better call. We cannot control a partner’s uptime, and a test that fails because someone else is down tells us nothing about our code.

| Dependency | Usual choice in API tests | Reason |
| --- | --- | --- |
| Your database | Real database in a container | Queries and constraints are part of the behavior |
| Login server | Tokens signed with a test key | Tests do not depend on a login page or a remote server |
| Partner HTTP API | Fake HTTP server | The real one may be slow, paid or unavailable |
| Email or SMS provider | Stub with fixed answers | Tests must never send real messages |

## 7. Catching Breaking Changes with Contract Tests

A common failure goes like this. A developer renames the field *serial* to *serialNumber* in *GET /devices/{id}*. Every test of the API still passes, because the tests were updated together with the code. The mobile app, which still reads *serial*, shows empty values after the release.

A contract test closes this gap by checking the API against what its clients expect, not against its own code. With [consumer-driven contracts](https://docs.pact.io/), each client records the requests it sends and the fields it reads, and the API replays those records in its own build. With the contract-first approach, the API has an [OpenAPI](https://spec.openapis.org/oas/latest.html) description, and tests validate real responses against it. A tool such as [Schemathesis](https://schemathesis.readthedocs.io/) can also generate many requests from that description and report responses that break it.

Contract tests also enforce compatibility rules. Adding an optional field is safe. Removing a field, changing its type or making an optional field required breaks clients. Our guide to [breaking changes and API deprecation](https://restfulapi.net/breaking-changes-and-api-deprecation/) covers how to roll out such changes when they are unavoidable.

## 8. Security Checks and Load Tests

A few security checks are cheap enough to run with every build, and they guard against the mistakes that hurt most. Good ideas for such checks come from the [OWASP API Security Top 10](https://restfulapi.net/owasp-api-security-top-10-for-rest-apis/). The test below covers the top item on that list, where one user reads another user’s data by changing an id.

```text
@Test
void otherUsersDeviceIsHidden() {
    String deviceId = createDeviceAs("alice");

    given()
        .auth().oauth2(loginAs("bob"))
    .when()
        .get("/devices/{id}", deviceId)
    .then()
        .statusCode(404);
}
```

- Every endpoint rejects a request with no token and one with an expired token.

- Fields the client must not set, such as *id* or *owner*, are rejected or ignored.

- Error bodies contain no stack traces, SQL text or internal host names.

- A quick burst of requests ends with HTTP 429, as described in [API throttling](https://restfulapi.net/rest-api-throttling/).

Load and stress tests answer a different question: how the API behaves under many requests at once. They need a production-like environment and take minutes, so they run on a schedule or before a release, not on every commit. Tools such as [k6](https://grafana.com/docs/k6/latest/) fit that job, and the [performance testing guide](https://restfulapi.net/rest-api-performance-testing/) walks through it.

## 9. Where Tests Run in a Pipeline

Tests help only if they run without anyone having to remember them. A CI pipeline, the automated build that runs on every push, should run the fastest checks first. That gives quick feedback and keeps the slow checks out of the developer’s way.

| Stage | What runs | When |
| --- | --- | --- |
| Commit | Unit tests and linting | Every push |
| Pull request | API tests with a containerized database, plus schema and contract checks | Every pull request |
| After deploying to staging | Smoke tests and a few end-to-end tests | Every deployment |
| Nightly or before a release | Load tests and a wider security scan | On a schedule |

### 9.1. Fixing Flaky Tests

A flaky test passes and fails without any code change. It teaches the team to click re-run and ignore red builds, which defeats the point of the suite. The usual causes have usual fixes.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Fails only when run with other tests | Shared data between tests | Let each test create its own data |
| Fails around midnight or month end | Code reads the real clock | Inject a fixed clock |
| Fails on a slow build server | The test waits a fixed time for async work | Poll for the result with a timeout instead |
| Fails when a partner is down | The test calls a real outside service | Replace it with a fake HTTP server |

Automatic retries hide flakiness instead of fixing it. If a fix will take time, move the test out of the main pipeline and track it as a bug.

## 10. Our Test Suite Before and After

Applied to our example API, these habits close one gap per row of the table. The left column shows how each area was tested before.

| Area | Before | After |
| --- | --- | --- |
| *POST /devices* | Tried by hand in a tool | An API test checks HTTP 201, *Location*, the schema and a follow-up *GET* |
| *GET /devices/{id}* | A renamed field reached the mobile app | A contract test fails the build when *serialNumber* is missing |
| *PUT /devices/{id}/configurations* | Only valid input was tried | Missing fields, wrong types, the wrong owner and repeated calls are covered |
| Database | An in-memory substitute hid a constraint bug | A real database in a container |
| Pipeline | Tests ran when someone remembered | Unit tests on every push, API and contract tests on every pull request |

## 11. Habits to Keep and Habits to Drop

The table condenses the guide into pairs. The left column is the habit to build, and the right column is the habit it replaces.

| Keep | Drop |
| --- | --- |
| Each test creates its own data | Tests that depend on running in a fixed order |
| Check status, headers, body shape and saved state | Checking only that the status is HTTP 200 |
| Cover error cases for every endpoint | Testing only the examples in the documentation |
| A real database in a container | An in-memory substitute that behaves differently |
| Schema validation of responses | Comparing whole JSON strings |
| Fixing flaky tests right away | Automatic retries that hide them |
| Load tests on a schedule | A ten-minute load test on every commit |

## 12. Questions Readers Ask About API Testing

These questions come up often when teams start testing their APIs.

### 12.1. Should we use Postman or code-based tests?

Postman is quick for exploring an API and for sharing a set of checks with testers. Code-based tests live next to the source, run with every build and go through code review. Many teams use Postman to explore and code to protect.

### 12.2. How many API tests are enough?

A good target is this: changing a status code, a header or a field name should make at least one test fail. A practical start is one success test plus the most likely failures for every endpoint.

### 12.3. Should tests run against a shared staging server?

A fresh environment that the test run starts by itself is more reliable. A shared server holds other people’s data and changes, so tests on it fail for reasons unrelated to our code.

### 12.4. Does the same approach work for GraphQL or gRPC?

The layers and habits stay the same, while the tools and the shape of requests differ. Our comparison of [REST, GraphQL and gRPC](https://restfulapi.net/rest-vs-graphql-vs-grpc/) explains those differences.

## 13. Practice on Your Own Endpoint

The fastest way to learn this is to apply it to one endpoint of an API you already have. The four steps below work on almost any REST endpoint.

1. Pick one endpoint, such as *GET /devices/{id}*, and write a test with arrange, act and assert steps.

2. Add three failure cases from the table in section 5, and confirm each returns the expected status code.

3. Rename one field in the response and see which tests fail. If none do, add a schema check.

4. Run the suite twice, once in random order. Any test that fails only in one run depends on another test’s data.

## 14. Conclusion

A REST API test checks what clients depend on: status codes, headers, body shape and saved state. Most effort belongs in the middle layer of tests that call real endpoints with a real database. Error paths need as much attention as success paths, contract tests catch renamed fields, and a pipeline runs it all without anyone having to remember.

## 15. References

We used the following specifications and tool documentation for this article.

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)

- [MDN: HTTP response status codes](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status)

- [The Practical Test Pyramid](https://martinfowler.com/articles/practical-test-pyramid.html)

- [JUnit](https://junit.org/)

- [REST Assured](https://rest-assured.io/)

- [Spring MockMvc](https://docs.spring.io/spring-framework/reference/testing/mockmvc.html)

- [Spring RestTestClient](https://docs.spring.io/spring-framework/reference/testing/resttestclient.html)

- [Testcontainers](https://testcontainers.com/)

- [WireMock](https://wiremock.org/)

- [Pact documentation](https://docs.pact.io/)

- [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)

- [Schemathesis](https://schemathesis.readthedocs.io/)

- [JSON Schema](https://json-schema.org/)

- [Postman: test scripts](https://learning.postman.com/docs/tests-and-scripts/write-scripts/test-scripts/)

- [Grafana k6 documentation](https://grafana.com/docs/k6/latest/)

Happy Learning !!
