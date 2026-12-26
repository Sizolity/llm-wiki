<!-- 来源: https://restfulapi.net/contract-testing-rest-apis-with-pact/ | 分类: Tech – How To | 原站标题: Contract Testing REST APIs with Pact | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# Contract Testing REST APIs with Pact

Contract testing is a way to check that a client and an API still agree on the requests and responses they exchange, without running the two programs together. [Pact](https://docs.pact.io/) is an open-source tool for this job. With Pact, the client’s own tests record what it sends and which fields it needs back. The API then replays that record against its real code in its own build. A change that would break a known client fails a fast test before the release, not in a shared test environment or in production.

This article walks through one Pact check from both sides. We write the client test in Java and in JavaScript, read the contract file it produces, and verify that file against a Spring Boot API. Then we cover matchers that keep contracts stable, the Pact Broker and its release check, the cases where Pact is the wrong tool, and the errors teams hit most often.

Contract tests are one layer of a larger test suite. Our guide to [REST API testing](https://restfulapi.net/rest-api-testing/) shows how they sit next to unit, API and end-to-end tests. At the time of writing (October 2026), the newest releases are Pact JVM 4.7.5 on Maven Central and Pact JS 17.1.4 on npm. The code in this article is a sketch built from the official guides. It has not been executed, so compare it with the current docs before you copy it.

## 1. The Gap Between Two Green Builds

Let’s start with the problem Pact solves. A web front end called *order-web* shows product prices. It reads them from a backend service called *product-api* through *GET /products/42*. The front end team tests its code against a hand-written stub that returns a field named *cost*. Meanwhile, the API team renames that field to *price* and updates its own tests.

Both builds pass, yet the two systems no longer fit together. Each team tested against its own belief about the other side, and nothing compared the two beliefs. The stub never learned about the rename, because a stub is a copy of what one developer expected on one day.

![A consumer stub and a provider change disagree, so both test suites pass while the system breaks](../images/8e726c1907-two-green-suites-one-broken-system.png)

A stub only repeats what the client team believed, so it cannot notice when the real API changes.

An end-to-end test, which runs every service together, could catch the mismatch. It is slow, it needs a full environment, and it reports the problem late, often after both changes are merged. A contract test finds the same mismatch in seconds, inside the build that caused it.

## 2. Consumers, Providers and Pacts

The Pact docs describe contract testing as checking each application on its own against a shared, written agreement about the messages it sends or receives. Pact follows a consumer-driven style. The consumer is the program that calls the API. The provider is the API that answers. The consumer writes down what it needs, and the provider proves that it delivers it.

Because the contract comes from the consumer’s real tests, it lists only what that consumer uses. The provider stays free to change every field that no consumer reads. Pact calls this idea contract by example: the contract holds concrete example requests and responses, plus rules about how strictly to compare them.

| Term | Plain meaning |
| --- | --- |
| Consumer | The client application that calls the API, here *order-web*. |
| Provider | The service that answers the calls, here *product-api*. |
| Interaction | One request plus the response the consumer expects for it. |
| Pact | A JSON file that lists every interaction between one consumer and one provider. |
| Matcher | A rule that says how to compare a value, such as “any integer” instead of “exactly 42”. |
| Provider state | A named precondition on the provider side, such as “product 42 exists”. |
| Pact Broker | A server that stores pacts and verification results and answers release questions. |

## 3. The Four Steps of a Pact Check

A Pact check runs in two separate builds that never call each other. The consumer build produces the contract, and the provider build checks it. A shared store in the middle carries the file from one build to the other.

![Four steps of Pact: consumer test, pact file, sharing through a broker and provider verification](../images/bc5ad6b4ed-how-pact-works.png)

The consumer writes the contract from its own tests, and the provider proves it can meet it.

1. The consumer test describes a request and the response it needs. Pact starts a mock server, which is a fake API on the local machine, and the real client code calls it. The mock server fails the test if the request differs from the description.

2. When the test passes, Pact writes the interaction into a pact file.

3. The build publishes the pact file to a Pact Broker, where the provider team can find it.

4. The provider build replays each request against the running API and compares the real response with the pact. Extra fields in the real response are allowed, because the consumer did not ask about them.

## 4. Writing the Consumer Side

The consumer test is where the contract is born, so it deserves the most care. It must use the real client class that runs in production. A test that builds requests by hand would produce a contract that the real code might not follow.

### 4.1. A JUnit 5 Consumer Test

In Java, the [JUnit 5 consumer guide](https://docs.pact.io/implementation_guides/jvm/consumer/junit5) uses a method marked with *@Pact* to describe the interaction. Pact JVM 4.7 needs Java 17 or newer. We ask for version 4 of the Pact specification, which is the JSON format of the pact file, so the method returns a *V4Pact*.

```text
@ExtendWith(PactConsumerTestExt.class)
@PactTestFor(providerName = "product-api", pactVersion = PactSpecVersion.V4)
class ProductClientPactTest {

  @Pact(consumer = "order-web", provider = "product-api")
  public V4Pact getProduct(PactDslWithProvider builder) {
    PactDslJsonBody body = new PactDslJsonBody()
        .integerType("id", 42)
        .stringType("name", "Widget")
        .decimalType("price", 9.99);
    return builder
        .given("product 42 exists")
        .uponReceiving("a request for product 42")
          .path("/products/42")
          .method("GET")
          .headers("Accept", "application/json")
        .willRespondWith()
          .status(200)
          .headers(Map.of("Content-Type", "application/json"))
          .body(body)
        .toPact(V4Pact.class);
  }

  @Test
  void fetchesProduct(MockServer mockServer) {
    Product p = new ProductClient(mockServer.getUrl()).get(42);
    assertEquals(42, p.getId());
    assertEquals(new BigDecimal("9.99"), p.getPrice());
  }
}
```

The test method receives the mock server and points the real *ProductClient* at its URL. The assertions check that the client can read the mocked response, so a parsing bug in the client also fails here. The *given* line names a provider state, which we meet again on the provider side.

### 4.2. The Same Expectation in Pact JS

A web front end is often written in JavaScript, so here is the same interaction with [Pact JS](https://docs.pact.io/implementation_guides/javascript/readme). The [consumer docs](https://docs.pact.io/implementation_guides/javascript/docs/consumer) recommend the *PactV4* class, which the package also exports as *Pact*. The matchers come from *MatchersV3*, and they mean the same thing as the Java type matchers.

```text
const { PactV4, MatchersV3 } = require('@pact-foundation/pact');
const { integer, string, decimal } = MatchersV3;
const { ProductClient } = require('../src/productClient');

const provider = new PactV4({ consumer: 'order-web', provider: 'product-api' });

describe('ProductClient', () => {
  it('reads product 42', () => {
    return provider
      .addInteraction()
      .given('product 42 exists')
      .uponReceiving('a request for product 42')
      .withRequest('GET', '/products/42', (builder) => {
        builder.headers({ Accept: 'application/json' });
      })
      .willRespondWith(200, (builder) => {
        builder.headers({ 'Content-Type': 'application/json' });
        builder.jsonBody({ id: integer(42), name: string('Widget'), price: decimal(9.99) });
      })
      .executeTest(async (mockserver) => {
        const product = await new ProductClient(mockserver.url).get(42);
        expect(product.price).toBe(9.99);
      });
  });
});
```

Both versions produce the same kind of pact file. The consumer and provider do not need to share a language, which is one reason Pact works across teams.

### 4.3. Reading the Generated Pact File

After a passing run, Pact writes the file to a folder such as *build/pacts* or *pacts*. The shortened file below shows a version 4 pact. The *content* block holds the example values, and the *matchingRules* block tells the provider check to compare types rather than exact values.

```text
{
  "consumer": { "name": "order-web" },
  "provider": { "name": "product-api" },
  "interactions": [
    {
      "type": "Synchronous/HTTP",
      "description": "a request for product 42",
      "providerStates": [ { "name": "product 42 exists" } ],
      "request": {
        "method": "GET",
        "path": "/products/42",
        "headers": { "Accept": ["application/json"] }
      },
      "response": {
        "status": 200,
        "headers": { "Content-Type": ["application/json"] },
        "body": {
          "contentType": "application/json",
          "encoded": false,
          "content": { "id": 42, "name": "Widget", "price": 9.99 }
        },
        "matchingRules": {
          "body": {
            "$.id":    { "combine": "AND", "matchers": [ { "match": "integer" } ] },
            "$.name":  { "combine": "AND", "matchers": [ { "match": "type" } ] },
            "$.price": { "combine": "AND", "matchers": [ { "match": "decimal" } ] }
          }
        }
      }
    }
  ],
  "metadata": { "pactSpecification": { "version": "4.0" } }
}
```

Reading this file is the fastest way to review a contract change. If a pull request adds a field to *content* that the client never reads, the contract has grown for no reason and should be trimmed.

## 5. Verifying the Provider

Provider verification is the step that catches the renamed field. It starts the real API, sends each recorded request, and compares the answer with the pact. The check runs in the provider’s own build, so the team that made the breaking change sees the failure first.

### 5.1. Provider States Set Up the Data

A replayed request needs data to work with. The consumer test said *given(“product 42 exists”)*, and that phrase is the provider state. Before Pact sends the request, it runs the provider method marked with the same state name. That method puts product 42 into the test database.

![How a provider state name in the pact triggers setup code before the request is replayed](../images/9ef217df96-pact-provider-states.png)

The state name in the pact must match a setup method on the provider, letter for letter.

```text
@Provider("product-api")
@PactFolder("pacts")          // or @PactBroker(...) in a real pipeline
@SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT)
class ProductApiPactVerificationTest {

  @LocalServerPort int port;
  @Autowired ProductRepository repository;

  @BeforeEach
  void setUp(PactVerificationContext context) {
    context.setTarget(new HttpTestTarget("localhost", port));
  }

  @TestTemplate
  @ExtendWith(PactVerificationInvocationContextProvider.class)
  void verify(PactVerificationContext context) {
    context.verifyInteraction();
  }

  @State("product 42 exists")
  void product42Exists() {
    repository.save(new Product(42, "Widget", new BigDecimal("9.99")));
  }
}
```

If a developer renames *price* to *cost*, this test fails before the change is merged. The [provider states page](https://docs.pact.io/getting_started/provider_states) stresses that a state describes data on the provider, such as “product 42 exists”. It should never describe the consumer, such as “the user is on the checkout page”.

### 5.2. Choosing Which Pacts to Verify

A busy provider may have pacts from many consumer branches. Verifying all of them is slow, and failures from abandoned branches add noise. [Consumer version selectors](https://docs.pact.io/pact_broker/advanced_topics/consumer_version_selectors) tell the Broker which pacts matter. A common choice is the pact from each consumer’s main branch plus the pacts of every consumer version that is deployed or released.

```text
@Provider("product-api")
@PactBroker(url = "https://broker.example.com")
@SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT)
class ProductApiBrokerVerificationTest {

  @PactBrokerConsumerVersionSelectors
  public static SelectorBuilder consumerVersionSelectors() {
    return new SelectorBuilder()
        .mainBranch()
        .deployedOrReleased();
  }

  // setUp, verify and @State methods as in the previous example
}
```

The Broker can only answer release questions if the provider reports its results. The [JUnit 5 provider guide](https://docs.pact.io/implementation_guides/jvm/provider/junit5) does this with system properties on the test JVM, not on the Gradle or Maven command line. The version should be the git commit, as the [versioning guide](https://docs.pact.io/getting_started/versioning_in_the_pact_broker) recommends.

```text
// build.gradle (Groovy DSL)
tasks.named('test') {
  systemProperty 'pact.verifier.publishResults', System.getenv('CI') ? 'true' : 'false'
  systemProperty 'pact.provider.version', System.getenv('GIT_COMMIT')
  systemProperty 'pact.provider.branch', System.getenv('GIT_BRANCH')
}
```

Publishing only from CI, the build server that runs on every push, keeps local runs on a laptop out of the Broker. A result from an uncommitted change would claim a compatibility that no deployable build has.

## 6. Matchers: Strict on Requests, Loose on Responses

A contract that fails on harmless changes soon gets ignored. The [matching guide](https://docs.pact.io/getting_started/matching) gives a simple rule: be exact about what the consumer sends, and flexible about what it receives. The provider needs to know the precise request. The consumer, on the other hand, usually cares only about the type and format of each response value.

| What the consumer needs | Too strict | Better |
| --- | --- | --- |
| A numeric price | The exact value 9.99 | *decimalType(“price”, 9.99)*, any decimal number |
| A list of products | Exactly three items | *minArrayLike(“items”, 1)* or *eachLike*, where one example stands for every item |
| A creation date | A fixed timestamp | *datetime(“createdAt”, format)*, any date in that format |
| A UUID as id | One fixed UUID | *uuid(“id”)*, any valid UUID |
| The *Content-Type* header | Exactly *application/json* | *matchHeader* with a regular expression that also accepts a charset suffix |
| The request path | A regular expression for any product | The exact path *GET /products/42* |

Two more habits keep contracts calm. Avoid random values in the consumer test, because the pact then changes on every run and the Broker treats it as a new contract. Leave out every field the consumer ignores, so the provider can rename or remove those fields without asking anyone.

## 7. Releasing Safely with the Pact Broker

Copying pact files between repositories works for one pair of services and breaks down soon after. The open-source [Pact Broker](https://docs.pact.io/pact_broker) stores every pact and every verification result. Its matrix view shows which consumer versions work with which provider versions. [PactFlow](https://pactflow.io/) is a hosted, commercial product built on the same idea, for teams that do not want to run the Broker themselves.

### 7.1. Asking can-i-deploy Before Each Release

The Broker earns its keep through one command. *can-i-deploy* asks whether a given version of an application is compatible with everything already running in the target environment. After a successful deployment, *record-deployment* tells the Broker what now runs there, so the next question gets a correct answer.

![Four steps of a Pact release check: build, ask can-i-deploy, read the answer and record the deployment](../images/e098ef2113-pact-can-i-deploy.png)

Ask the Broker before each deployment, then record what was deployed so the next answer stays correct.

```text
pact-broker can-i-deploy --pacticipant order-web --version 3f9a2c1 --to-environment production
pact-broker record-deployment --pacticipant order-web --version 3f9a2c1 --environment production
```

The [can-i-deploy docs](https://docs.pact.io/pact_broker/can_i_deploy) report the answer through the exit code. Exit code 0 means every relevant contract has a passing verification. Exit code 1 means the release is not known to be safe, and the pipeline should stop. Skipping *record-deployment* is a quiet mistake, because the Broker then compares new versions against an outdated picture of production.

### 7.2. Pending and Work-in-Progress Pacts

A consumer that adds a new expectation should not turn the provider’s build red the moment it publishes. A [pending pact](https://docs.pact.io/pact_broker/advanced_topics/pending_pacts) is one that the provider’s branch has never verified successfully. Its failures are reported but do not fail the provider build. Once the provider passes it, the pact stops being pending, and later failures break the build as usual.

[Work-in-progress pacts](https://docs.pact.io/pact_broker/advanced_topics/wip_pacts) go a step further. The provider build automatically picks up recent pacts that it has not verified yet, even from feature branches, so the provider team learns about new needs early. In Pact JVM, both features are switched on through *@PactBroker* settings such as *enablePendingPacts*. Check the provider guide for the exact names in your version.

## 8. Pact Next to Other Kinds of Tests

Pact checks the shape of messages between two programs, and nothing else. It does not prove that prices are calculated correctly or that a page loads fast. The table compares it with the tests teams usually rely on for integration problems.

| Test | What it proves | Where it falls short |
| --- | --- | --- |
| Unit test with a hand-written stub | One service works against its developer’s assumptions | The stub can be wrong and never updates itself |
| Integration test against a deployed provider | Real messages work, when the environment is up and current | Slow, needs the provider running, fails for unrelated reasons |
| End-to-end test | A full user journey works | Slowest and most fragile, and it reports problems late |
| Response validation against an OpenAPI file | The API matches its own description | Says nothing about which fields consumers really read |
| Pact contract test | The messages each consumer uses match what the provider does | Covers message shape only, and needs both teams to take part |

According to the [Pact FAQ](https://docs.pact.io/faq), contract tests can replace the integration tests whose only purpose is to check how an API is called. They do not replace tests of business rules, and they do not remove the need for a few end-to-end checks of the most important journeys. When an API is described with OpenAPI, as our guide to [REST API documentation](https://restfulapi.net/rest-api-documentation/) explains, the two approaches add up rather than compete.

## 9. Deciding Whether Pact Fits

Pact pays off when both teams can take part and the number of consumers is known. The [Pact docs](https://docs.pact.io/getting_started/what_is_pact_good_for) list the cases where it does not. The decision path below condenses that list into four questions.

![Decision path with four yes or no questions that ends in Pact is a good fit](../images/0935429a88-pact-fit-decision.png)

Pact fits when the clients are known, their teams can run tests, the risk is message shape, and the service shapes its own responses.

- A public API with unknown clients cannot collect their pacts. Here, OpenAPI validation and a clear policy on [breaking changes and API deprecation](https://restfulapi.net/breaking-changes-and-api-deprecation/) protect clients better.

- A client team that cannot or will not run Pact tests leaves the provider with nothing to verify.

- Speed and capacity questions belong to load tests, because a contract checks shape, not timing.

- A pass-through gateway that only forwards requests has little logic of its own, so the contracts belong to the services behind it.

- A provider whose test data can only be created by calling other live APIs makes provider states fragile and slow.

## 10. Troubleshooting Failed Verifications

Most failed provider checks fall into a handful of patterns. The verification output names the interaction and the field that differs, so start there before changing any code.

| What you see | Likely cause | Fix |
| --- | --- | --- |
| The output says no state handler was found for “product 42 exists” | The state name in the pact and the *@State* method differ, often by case or a trailing space | Copy the exact string from the pact file into the *@State* annotation |
| A body field is reported as missing | The provider renamed or removed a field that the consumer reads | Restore the field, or agree on the change with the consumer team first |
| The *Content-Type* header does not match | The provider adds a charset, such as *application/json;charset=UTF-8* | Use a regular-expression header matcher in the consumer test |
| The provider answers HTTP 401 during verification | The replayed request has no valid token | Add a header to each request before it is sent, as the JUnit 5 provider guide shows, or relax auth in the test profile |
| The provider answers HTTP 404 for an existing product | The state method did not save the data, or saved it in another database | Check that the state method and the API use the same test database |
| *can-i-deploy* reports that no verification results exist | The provider never published results, or used a different version number | Turn on *pact.verifier.publishResults* in CI and use the git commit as the version |

## 11. Habits That Make Pact Hard to Live With

Teams that give up on Pact usually fell into a few of these habits. Each one is cheap to avoid at the start and expensive to remove later.

- The team writes pact files by hand instead of generating them from real client code, so the file drifts away from what the client does.

- Consumer tests assert exact response values, so harmless provider changes break the build.

- Business rules are tested through Pact, although those tests belong in the provider’s own suite.

- Pacts are published with build numbers that cannot be traced back to a commit.

- Provider verification runs in a separate nightly job instead of the provider’s own pipeline.

- Nobody runs *can-i-deploy*, so the Broker collects results that no release decision uses.

## 12. Common Questions About Pact

These questions come up when teams first evaluate Pact for their services.

### 12.1. Do we need a Pact Broker from day one?

No. For a single consumer and provider in one repository, a shared *pacts* folder and *@PactFolder* are enough to learn the workflow. Once pacts cross repositories or you want *can-i-deploy*, a Broker becomes necessary. You can self-host the open-source Broker or use PactFlow.

### 12.2. How is Pact different from Spring Cloud Contract?

In Pact, the consumer’s code generates the contract. In [Spring Cloud Contract](https://docs.spring.io/spring-cloud-contract/reference/), people write contracts by hand, usually in the provider’s repository, and the tool generates provider tests and stubs from them. The [comparison page](https://docs.pact.io/getting_started/comparisons) in the Pact docs covers further differences.

### 12.3. Can Pact test message queues or GraphQL?

Yes. Pact supports message pacts for asynchronous messages, such as events on a queue, where the provider proves it can produce the message the consumer expects. A GraphQL call over HTTP is a POST request with a JSON body, so it fits the normal HTTP interaction, and Pact JS has a helper for it. For the differences between these API styles, see our comparison of [REST, GraphQL and gRPC](https://restfulapi.net/rest-vs-graphql-vs-grpc/).

## 13. Conclusion

Pact turns the unwritten agreement between a client and an API into a file that both builds check. The consumer’s real tests produce the pact. The provider replays it against real code, with provider states for the data. The Broker then uses the results to block a release that would break a known client. Keep requests exact and responses loose, use git commits as versions, and leave business rules and speed to other kinds of tests.

## 14. References

The facts and code patterns in this article come from these official pages.

- [Pact documentation home](https://docs.pact.io/)

- [How Pact works](https://docs.pact.io/getting_started/how_pact_works)

- [What Pact is good for](https://docs.pact.io/getting_started/what_is_pact_good_for)

- [Pact JVM readme and version table](https://docs.pact.io/implementation_guides/jvm/readme)

- [Pact JVM consumer tests with JUnit 5](https://docs.pact.io/implementation_guides/jvm/consumer/junit5)

- [Pact JVM provider verification with JUnit 5](https://docs.pact.io/implementation_guides/jvm/provider/junit5)

- [Pact JVM on Maven Central](https://central.sonatype.com/artifact/au.com.dius.pact.consumer/junit5)

- [Pact JS guide](https://docs.pact.io/implementation_guides/javascript/readme) and [Pact JS consumer tests](https://docs.pact.io/implementation_guides/javascript/docs/consumer)

- [Pact specification versions](https://docs.pact.io/getting_started/specification)

- [Provider states](https://docs.pact.io/getting_started/provider_states) and [Matching](https://docs.pact.io/getting_started/matching)

- [Pact Broker](https://docs.pact.io/pact_broker), [can-i-deploy](https://docs.pact.io/pact_broker/can_i_deploy) and [Versioning in the Pact Broker](https://docs.pact.io/getting_started/versioning_in_the_pact_broker)

- [Consumer version selectors](https://docs.pact.io/pact_broker/advanced_topics/consumer_version_selectors), [Pending pacts](https://docs.pact.io/pact_broker/advanced_topics/pending_pacts) and [WIP pacts](https://docs.pact.io/pact_broker/advanced_topics/wip_pacts)

- [Pact FAQ](https://docs.pact.io/faq) and [Comparisons](https://docs.pact.io/getting_started/comparisons)

Happy Learning !!
