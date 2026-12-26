<!-- 来源: https://restfulapi.net/expanding-responses-in-rest-apis/ | 分类: Tech – How To | 原站标题: Expanding Responses in REST APIs: The expand Parameter | 发布: 2026-09-30 | 更新: 2026-10-02 -->

# Expanding Responses in REST APIs: The expand Parameter

Expanding a response means letting the client ask the API to put a related resource inside the response, in place of its bare id. For example, *GET /devices/d-1001?expand=owner* returns the device with the full owner object where the owner id would normally sit. This matters because, without it, clients must choose between many extra calls and default responses that carry data most of them never read. The common design keeps ids in the default response, accepts an *expand* query parameter with a fixed list of allowed paths, limits how deep and how many, and loads the expanded data in batches.

We build this feature step by step for a small device API. Along the way we compare how Stripe, JSON:API, Microsoft Graph and others name and shape it, decide which relationships deserve it, and handle bad values, permissions, query counts and caching. Spring Boot and Node.js code, an OpenAPI description and a troubleshooting table complete the picture.

## 1. Ids, Embedded Objects and Expansion Compared

Our device API returns each device with an *owner* field that holds a user id. A mobile app lists 50 devices with the owner name beside each one, so it calls *GET /devices* and then one more request per unknown owner. On a slow phone network those calls add up. If the team embeds the full owner in every device instead, the dashboard, which never shows owners, now downloads data it throws away.

Expansion sits between these two extremes. The default answer stays small, and each client opts in to the related data it needs.

![A device response with the owner as an id, and the same response with the owner expanded into an object](../images/9398817595-rest-api-expand-response-shapes.png)

Adding the expand parameter swaps the owner id for the owner object, while every other field stays the same.

| Approach | What the client receives | Strength | Weakness |
| --- | --- | --- | --- |
| Ids or links only | *“owner”: “u-77”* or a link to the user | Small and cacheable | Extra round trips for clients that need the owner |
| Always embedded | The whole owner in every device | One call for everyone | Bigger payloads for clients that ignore the owner |
| Expanded on request | Ids by default, objects when asked for | Each client pays only for what it reads | More server code: parsing, limits, checks and docs |

Returning links by default fits the hypermedia style described in [HATEOAS](https://restfulapi.net/hateoas/). Expansion adds an opt-in layer on top of those links, and it builds on the basics of [REST resources](https://restfulapi.net/resources/).

### 1.1. Terms Behind Expansion

Different APIs use different words for the same ideas. These are the meanings we use in this article.

| Term | Meaning |
| --- | --- |
| Expansion or embedding | Replacing a reference to a resource with the resource itself. |
| Sideloading | Returning related records in a separate part of the response, next to the main records. |
| Sparse fieldset | Asking for only some fields of a resource, as in *fields=id,name*. |
| Depth | How many relationships a path crosses. *owner.organization* has depth 2. |
| Allow list | The fixed set of paths the server accepts in *expand*. |
| N+1 problem | A list costs one query, then another query for each item in it. A page of 50 devices costs 51 queries. |

## 2. Deciding Which Relationships to Offer

Not every relationship should be expandable. Each one we offer is a promise to keep fast, secure and documented, so we add them one at a time and only for real client needs. Four questions sort the candidates.

![A decision tree with four yes or no questions that decides whether a relationship should be embedded, moved to its own endpoint, kept separate, or made expandable](../images/9bd0386b39-rest-api-expand-decision-tree.png)

A relationship earns a place in expand only when clients differ in needing it, the data is small, access rules match and a page can load it in one batch.

Each answer that leads off to the right points to a better tool. If every client needs the owner, embedding it by default is cheaper than a parameter. If the related data is large, such as a device log with millions of rows, a paged sub-resource like *GET /devices/{id}/logs* fits better. If the related record has stricter access rules than the device, a separate call keeps those rules in one place. And if no single query can load the relationship for a whole page, expansion turns a slow join into a slow endpoint.

## 3. How Stripe, JSON:API and Others Name It

Several public APIs have shipped this feature for years. Their names and limits differ, but the core ideas repeat, which helps us pick a design that clients already understand.

| API | Syntax | Notable rules |
| --- | --- | --- |
| [Stripe](https://docs.stripe.com/expand) | *expand[]=customer*, *expand[]=payment_intent.customer* | Dots for nesting, up to four levels, and a *data.* prefix to expand inside lists. Webhook payloads are never expanded. |
| [JSON:API](https://jsonapi.org/format/) | *include=comments.author* | Related records come back in a top-level *included* array. An unsupported path must get HTTP 400. |
| [Microsoft Graph](https://learn.microsoft.com/en-us/graph/query-parameters) | *$expand=members($select=id,displayName)* | Some resources allow only one expanded relationship per request, and expanded directory objects stop at 20 items. |
| [Confluence](https://developer.atlassian.com/server/confluence/expansions-in-the-rest-api/) | *expand=history,version* | A comma list with dots for nesting, and each resource lists what it can expand. |
| [Clover](https://docs.clover.com/dev/docs/expanding-fields) | *expand=lineItems.taxRates* | At most three expanded fields per call. |
| [Zendesk](https://developer.zendesk.com/documentation/api-basics/working-with-data/sideloading-related-records/) | *include=users* | Sideloads related records as arrays beside the main ones. |

Stripe also shows that some fields exist only in expanded form. Its *line_items* on a Checkout Session, for example, appear only when the client asks for them. That is a reasonable pattern for heavy fields, as long as the documentation says so.

## 4. Designing the expand Parameter

Most designs outside JSON:API use the name *expand*, a comma-separated list and dots for nesting. We follow that convention, because many developers have met it in Stripe or Confluence.

### 4.1. One Syntax for Every Endpoint

These requests show the forms our API accepts, from a single relationship to a nested one on a list:

```text
GET /devices/d-1001?expand=owner
GET /devices/d-1001?expand=owner,configurations
GET /devices/d-1001?expand=owner.organization
GET /devices?expand=owner&limit=20
```

We accept the comma form only. Stripe repeats *expand[]* because it suits form-encoded bodies, but in a URL it is longer and harder to read. Supporting both forms doubles the parsing tests and gives nothing back.

### 4.2. Replacing the Id or Adding a Side Section

There are two common shapes for the answer. In place, the *owner* field changes from a string to an object. Stripe, Confluence and Clover work this way. Sideloading, used by JSON:API and Zendesk, leaves the id in the device and adds the owner in a separate *included* section:

```text
// GET /devices/d-1001?expand=owner  (in place)
{
  "id": "d-1001",
  "name": "Boiler sensor",
  "owner": { "id": "u-77", "name": "Asha Rao" }
}

// The same request in the separate-section style
{
  "data": { "id": "d-1001", "name": "Boiler sensor", "owner": "u-77" },
  "included": [ { "id": "u-77", "name": "Asha Rao" } ]
}
```

For most REST APIs the in-place shape is friendlier, because a client reads *device.owner.name* without matching ids by hand. Sideloading wins when one owner appears on many devices in the same list, since each owner travels once. Pick one shape and use it across the whole API.

### 4.3. Depth Limits for Nested Paths

A dotted path such as *owner.organization* expands the owner and then the organization of that owner. Each level adds lookups for every item, so cost grows fast. Stripe allows four levels. For a new API we suggest a limit of two, raised only when a real client shows that it needs more.

### 4.4. Lists Inside an Expanded Response

A device can have hundreds of configurations. Expanding them must never return an unbounded list. Cap the number of items, and include a flag and a link to the paged sub-resource for the rest, using the same style as the rest of your [pagination](https://restfulapi.net/api-pagination-sorting-filtering/):

```text
GET /devices/d-1001?expand=configurations
{
  "id": "d-1001",
  "configurations": {
    "data": [ { "id": "c-1", "key": "interval", "value": "30" } ],
    "hasMore": true,
    "next": "/devices/d-1001/configurations?cursor=abc123"
  }
}
```

Microsoft Graph caps expanded directory objects at 20 items and gives no link to the rest. That keeps its servers safe but leaves clients stuck. If you cap without a link, state the cap clearly in the documentation.

### 4.5. Missing and Deleted Related Records

A device without an owner should show *“owner”: null* whether or not the client expanded it, so clients handle one case. A deleted owner needs a decision: return *null*, return a stub such as *{“id”: “u-77”, “deleted”: true}*, or keep the bare id. Document the choice. Many teams also keep a separate *ownerId* field next to *owner*, so the id is always available in the same place.

## 5. Rejecting Bad expand Values

A server that silently ignores an unknown path sets a trap. The client asks for *owner*, receives a string, and crashes later when it reads *owner.name*. The safer rule is to reject what we do not support and say what we do support.

| Request | Our answer |
| --- | --- |
| Unknown path, such as *expand=colour* | HTTP 400 with the list of allowed paths |
| More paths than the limit | HTTP 400 that states the limit |
| A path deeper than the limit | HTTP 400 that states the limit |
| A valid path the caller may not read | See section 6 |
| The same path twice, such as *expand=owner,owner* | Accepted, with the duplicate ignored |

JSON:API requires HTTP 400 for unsupported paths, and we apply the same rule to *expand*. The body uses [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html), the standard JSON error format sent as *application/problem+json*. The *invalid* and *allowed* members are our own extensions, which the format permits:

```text
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/invalid-expand",
  "title": "Invalid expand",
  "status": 400,
  "detail": "Unknown value: colour",
  "invalid": ["colour"],
  "allowed": ["owner", "configurations", "owner.organization"]
}
```

Limits keep one request from turning into a heavy report. The values below are our suggestions for a first release, not a standard. Start strict and loosen a limit when real usage asks for it. Our [error handling guide](https://restfulapi.net/rest-api-error-handling/) covers the format in more depth.

| Limit | Starting value | Reason |
| --- | --- | --- |
| Depth | 2 | Each level multiplies the lookups. |
| Paths per request | 3 to 5 | Keeps the payload and the query plan small. |
| Items in an expanded list | 10 to 20, plus a link | Stops one device from returning thousands of rows. |
| Paths on list endpoints | Fewer than on single resources | A list multiplies every cost by the page size. |

## 6. Permission Checks on Expanded Objects

Expansion opens a second road to a resource, and every access rule has to cover that road too. Picture a support agent who may read *GET /devices/d-1001*. That agent may still have no right to read the user record of the owner, with its email and phone number. If the server checks the device and then loads the owner without a check, the agent sees data that a direct call to *GET /users/u-77* would refuse.

- Run the same authorization check on each expanded object as on a direct request for it.

- Decide what happens when the caller may read the device but not the owner. Either reject the whole request with HTTP 403 or leave the owner as an id. Document the choice and apply it everywhere.

- Hide the same fields as the direct endpoint, so an expanded user never shows more than *GET /users/{id}* would.

- Count expanded requests as heavier in your [rate limits](https://restfulapi.net/rest-api-throttling/), because they cost the server more.

- Offer nothing in *expand* that you would not expose as an endpoint of its own.

Identity and tokens are covered in [REST API authentication](https://restfulapi.net/rest-api-authentication/).

## 7. Keeping Expansion Fast

Expansion takes minutes to add and can quietly slow a whole API. The cost hides in the database, in cache behavior and in payload size, so we look at each one.

### 7.1. Batching Away the N+1 Queries

The usual trap is a loop. A list request loads 50 devices with one query, and the mapper then loads each owner with its own query. The page now costs 51 queries, and the number grows with the page size.

![A bar chart comparing 51 database queries when owners load one at a time with 2 queries when they load in a batch](../images/bd375851a6-rest-api-expand-n-plus-one-queries.png)

Collecting the owner ids of a page and loading them together cuts 51 database round trips down to 2.

Three fixes are common. A fetch join or a JPA entity graph loads devices and owners in one query. Batch loading collects all owner ids from the page and runs one query with *IN (…)*. A DataLoader-style helper does the same batching automatically and caches results for the length of one request. That cache must never be shared between requests, or one user could see records loaded for another.

One Hibernate detail catches many teams. Fetching a child collection with a join while paging the parent can make Hibernate page in memory instead of in the database. Cap the child collection separately rather than paging both in one query. Our [scalability guide](https://restfulapi.net/designing-rest-apis-for-scalability/) shows more examples of N+1 queries.

### 7.2. Cache Keys and Freshness

The *expand* value is part of the URL, so *GET /devices/d-1001* and *GET /devices/d-1001?expand=owner* are separate cache entries, each with its own [*ETag*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/ETag). No [*Vary*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Vary) header is needed, because *Vary* lists request headers, not query parameters.

Two habits help. Sort the values before building a cache key, so *expand=owner,configurations* and *expand=configurations,owner* share one entry. And give an expanded response a lifetime that suits its most often changing part. If owner names change daily, a week-long *max-age* on the expanded device shows stale names. See our [caching guide](https://restfulapi.net/caching/) for the directives.

### 7.3. How Big an Expanded Response Can Get

Work out the largest response the limits allow: the page size times the paths times the items per expanded list. Test that worst case, and publish it. If the number reaches megabytes, the techniques in [handling large payloads](https://restfulapi.net/handling-large-payloads-in-rest-apis/) apply, but tighter limits are usually the better first step.

## 8. Building expand in Spring Boot

The server side has three jobs: check the parameter against the allow list, load the data with as few queries as possible, and map the entity to a response that expands only what was asked. The Java and JavaScript below are illustrations we have not executed, so expect to adapt class names and test them in your own codebase.

The repository declares one entity graph per combination. Spring Data reads the *@EntityGraph* annotation and fetches the listed relationships in the same query, as described in the [Spring Data JPA reference](https://docs.spring.io/spring-data/jpa/reference/jpa/query-methods.html):

```text
public interface DeviceRepository extends JpaRepository<Device, String> {

    @EntityGraph(attributePaths = {"owner"})
    Optional<Device> findWithOwnerById(String id);

    @EntityGraph(attributePaths = {"owner", "configurations"})
    Optional<Device> findWithOwnerAndConfigurationsById(String id);
}
```

The controller validates first and loads second. It turns unknown values into a *ProblemDetail*, which Spring renders as *application/problem+json*:

```text
private static final Set<String> ALLOWED = Set.of("owner", "configurations");

@GetMapping("/devices/{id}")
DeviceDto get(@PathVariable String id,
              @RequestParam(defaultValue = "") Set<String> expand) {
    validate(expand);
    Device device = load(id, expand);
    return mapper.toDto(device, expand);
}

private void validate(Set<String> expand) {
    List<String> unknown = expand.stream()
        .filter(e -> !ALLOWED.contains(e)).toList();
    if (!unknown.isEmpty() || expand.size() > 3) {
        ProblemDetail problem = ProblemDetail.forStatusAndDetail(
            HttpStatus.BAD_REQUEST, "Unknown or too many expand values");
        problem.setTitle("Invalid expand");
        problem.setProperty("invalid", unknown);
        problem.setProperty("allowed", ALLOWED);
        throw new ErrorResponseException(HttpStatus.BAD_REQUEST, problem, null);
    }
}

private Device load(String id, Set<String> expand) {
    boolean owner = expand.contains("owner");
    boolean configs = expand.contains("configurations");
    if (owner && configs) {
        return repository.findWithOwnerAndConfigurationsById(id).orElseThrow(DeviceNotFound::new);
    }
    if (owner) {
        return repository.findWithOwnerById(id).orElseThrow(DeviceNotFound::new);
    }
    return repository.findById(id).orElseThrow(DeviceNotFound::new);
}
```

Spring binds a comma-separated query value to a *Set* of strings. The mapper writes the id when *owner* is not in the set and the owner object when it is. The permission check from section 6 belongs in the mapper or the service, not only in the controller. With many combinations, build the entity graph at runtime instead of writing one repository method each. More Spring Boot material is on [HowToDoInJava](https://howtodoinjava.com/spring-boot/spring-boot/).

## 9. Batching Owners in Node.js with DataLoader

On a list endpoint, the [DataLoader](https://www.graphql-js.org/docs/n1-dataloader/) library combines the owner lookups of a whole page into a single batch. Its batch function must return results in the same order as the ids it receives. We create the loader inside the handler, so its cache lives for one request only. Here *db* stands for your data layer:

```text
const ALLOWED = new Set(['owner', 'configurations']);

app.get('/devices', async (req, res) => {
  const expand = String(req.query.expand || '').split(',').filter(Boolean);
  const invalid = expand.filter(e => !ALLOWED.has(e));
  if (invalid.length || expand.length > 3) {
    return res.status(400).type('application/problem+json').json({
      type: 'https://api.example.com/problems/invalid-expand',
      title: 'Invalid expand',
      status: 400,
      invalid,
      allowed: [...ALLOWED]
    });
  }

  // A new loader per request, so cached owners never leak between users
  const owners = new DataLoader(async ids => {
    const rows = await db.usersByIds(ids);
    const byId = new Map(rows.map(r => [r.id, r]));
    return ids.map(id => byId.get(id) ?? null);
  });

  const devices = await db.devices();
  if (expand.includes('owner')) {
    await Promise.all(devices.map(async d => {
      d.owner = await owners.load(d.ownerId);
    }));
  }
  res.json(devices);
});
```

## 10. Describing Expandable Fields in OpenAPI

An expandable field has two possible types, and the description must say so. Otherwise code generators type *owner* as a string, and the generated client fails the first time it receives an object. In [OpenAPI](https://spec.openapis.org/oas/v3.2.1.html) we list the allowed values of the parameter and describe the field with *oneOf*:

```text
parameters:
  - name: expand
    in: query
    required: false
    style: form
    explode: false
    description: Related resources to include. At most 3 values.
    schema:
      type: array
      items:
        type: string
        enum: [owner, configurations, owner.organization]

components:
  schemas:
    Device:
      type: object
      properties:
        id:
          type: string
        owner:
          description: The owner id, or the owner object when expanded.
          oneOf:
            - type: string
            - $ref: '#/components/schemas/User'
```

Add one request and response example per expandable path, and run those examples as tests. The [REST API documentation](https://restfulapi.net/rest-api-documentation/) guide explains how to keep examples in step with the code.

## 11. Other Ways to Shape a Response

Expansion is one of several tools for giving clients the data they need. The right choice depends on what makes the payload wrong for the client: missing relationships, extra fields or the wrong selection of items.

| Technique | What it does | A good fit when |
| --- | --- | --- |
| Sparse fieldsets, such as *fields=id,name* | Returns fewer fields of the same resource | Size comes from fields, not relationships. See [Google AIP-157](https://google.aip.dev/157). |
| Sub-resource endpoints | Fetch *GET /devices/{id}/configurations* on its own | The related data is large or needs paging |
| Search and filters | Return only the matching items | The client wants a selection. See [implementing search](https://restfulapi.net/implementing-search-in-rest-apis/). |
| A screen-specific endpoint | One response built for one heavy screen | A fixed combination is needed by one client |
| GraphQL | The client describes the full shape it wants | Many clients need many different shapes. See [REST vs GraphQL vs gRPC](https://restfulapi.net/rest-vs-graphql-vs-grpc/). |

Expansion and sparse fieldsets combine well. A request such as *expand=owner&fields=id,name,owner.name* returns exactly the three values a list row shows.

## 12. Changing Expansion Without Breaking Clients

Expansion touches the contract between API and client, so changes need the same care as any other contract change.

- Keep the default shape stable. Turning *owner* from an id into an object by default breaks every existing client.

- Adding a new expandable path is safe, because clients have to opt in.

- Removing a path from the allow list is a breaking change. Announce it and follow your [versioning](https://restfulapi.net/versioning/) policy.

- An expanded field changes whenever the related resource changes shape, so document that link.

## 13. Troubleshooting Expansion

Most expansion bugs show up as one of a few symptoms. The table maps each symptom to its usual cause.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| The field is still an id after expanding. | The server ignores unknown or misspelled values. | Return HTTP 400 for values outside the allow list. |
| List pages got slow after adding *expand*. | Each item loads its related record with its own query. | Batch the lookups, or use an entity graph. |
| A user sees fields that the direct endpoint hides. | The expanded object skips the normal permission and field filter. | Run the same check and mapper as the direct endpoint. |
| Cache hit rate dropped. | Clients send the same paths in different orders. | Sort the values before building cache keys. |
| A generated client crashes on the field. | The OpenAPI file types the field as a string only. | Describe it with *oneOf* string or object. |

## 14. Expansion Questions from API Teams

Three questions come up whenever a team adds this feature.

### 14.1. Should the parameter be called expand or include?

Either works if the whole API uses one. *expand* is the usual name when objects replace ids in place. *include* is the JSON:API name, where related records arrive in a separate section. Choose the name that matches your response shape.

### 14.2. Can expand work on POST and PUT responses?

Yes. Stripe accepts it on create and update requests, so a client can create an object and get its related data back in one call. Apply the same allow list, limits and checks as on GET.

### 14.3. How many levels of nesting should an API allow?

Stripe allows four levels. Most APIs do well with two, because each extra level multiplies the database work. Start with two and raise the limit only when a client shows a concrete need.

## 15. The Device API After Adding Expansion

This table sums up how the device API changed between the first version and the finished design.

| Aspect | Before | After |
| --- | --- | --- |
| Owner names on the mobile list | One list call, then up to 50 owner calls | *GET /devices?expand=owner* in one request |
| Dashboard payload | Owner always embedded | Ids by default, owners only on request |
| Misspelled value | Ignored, and the client crashed later | HTTP 400 with the allowed values |
| Permissions | Owner loaded without a check | The same check as a direct call |
| Database work for 50 devices | 51 queries | 2 queries with batch loading |
| OpenAPI | Field typed as a string | *oneOf* string or object, with examples |

Keep ids as the default, offer *expand* only for relationships that pass the four questions, and limit depth, count and list size. Reject unknown values with Problem Details, check permissions on every expanded object, batch the lookups, and describe the field as a string or an object.

## 16. Conclusion

Response expansion lets each client decide how much related data it needs, while the default response stays small. Offer a short allow list of paths, limit depth and count, check permissions on every expanded object, and load related data in batches. Document the paths in OpenAPI so clients can discover them.

## 17. References

The vendor documentation and standards below define the behavior we referred to throughout this guide.

- [Stripe: Expanding responses](https://docs.stripe.com/expand)

- [Stripe API reference: Expanding objects](https://docs.stripe.com/api/expanding_objects)

- [JSON:API specification](https://jsonapi.org/format/)

- [Microsoft Graph: query parameters](https://learn.microsoft.com/en-us/graph/query-parameters)

- [OData query options overview](https://learn.microsoft.com/en-us/odata/concepts/queryoptions-overview)

- [Confluence: Expansions in the REST API](https://developer.atlassian.com/server/confluence/expansions-in-the-rest-api/)

- [Clover: Expanding fields](https://docs.clover.com/dev/docs/expanding-fields)

- [Zendesk: Sideloading related records](https://developer.zendesk.com/documentation/api-basics/working-with-data/sideloading-related-records/)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [OpenAPI Specification 3.2.1](https://spec.openapis.org/oas/v3.2.1.html)

- [Spring Data JPA: query methods](https://docs.spring.io/spring-data/jpa/reference/jpa/query-methods.html)

Happy Learning !!
