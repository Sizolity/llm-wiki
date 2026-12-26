<!-- 来源: https://restfulapi.net/implementing-search-in-rest-apis/ | 分类: Guides | 原站标题: Implementing Search in REST APIs: Design, Relevance, Examples | 发布: 2026-09-30 | 更新: 2026-09-30 -->

# Implementing Search in REST APIs: Design, Relevance, Examples

Search in a REST API lets a client find resources in a collection by sending words and conditions, and get back the closest matches first, one page at a time. It matters because a list endpoint with thousands of records is useless if a person has to scroll through it to find one device. The usual design adds query parameters to the collection the API already has, such as *GET /devices?q=sensor&status=active*. Free text, filters, sort order and paging each get their own parameter. Behind the endpoint, database indexes come first and full-text search second. A search engine joins only when we need ranking, typo tolerance or facet counts.

Our example is a small device API whose main collection is */devices*, with single devices at */devices/{id}* and their settings under */devices/{id}/configurations*. We design the request and the response, pick an engine, keep a search index in step with the database, and make the best match come first.

Later sections cover autocomplete, deep paging, query cost, data leaks through search, a Spring Boot example, testing and a troubleshooting table. Search sits on top of [pagination, sorting and filtering](https://restfulapi.net/api-pagination-sorting-filtering/), so that article is a good companion.

## 1. Search, Filters and Sorting Are Different Jobs

Many messy search APIs come from mixing three ideas. A filter asks a yes or no question about each record. Search scores each record by how well it matches some words. Sorting puts the results in a fixed order. One request often uses all three, and the results follow the relevance score unless the client asks for another order.

| Job | What it decides | Example parameter |
| --- | --- | --- |
| Filter | Does this device meet the condition? | *status=active* |
| Search | How well does this device match the words? | *q=temperature sensor* |
| Sort | Which result comes first? | *sort=-created* (newest first) |

A few more terms come up again and again. They are short, and the rest of the article depends on them.

- An *index* is a structure built ahead of time so a lookup does not have to read every record.

- *Full-text search* matches words inside longer text and ignores case and small differences such as plural forms.

- An [inverted index](https://en.wikipedia.org/wiki/Inverted_index) maps each word to the records that contain it. Most search engines are built on one.

- *Relevance* is a score for how well a record matches the query, so the strongest matches come first.

- *Fuzzy matching* finds records despite typing mistakes, such as “sensr” for “sensor”.

- *Facets* are counts grouped by a field, such as 38 active and 12 inactive devices. Interfaces use them to build filter menus.

## 2. The Shape of a Search Request

The request is the part clients see and depend on for years. If we get it right, we can swap the engine behind it later without breaking anyone.

### 2.1. Query Parameters on the Existing Collection

For most APIs the best search endpoint is the collection itself. The result is still a list of devices, and the parameters only narrow it down. This keeps the set of URLs small, keeps HTTP caching working, and matches how clients already think about the API.

```text
GET /devices?q=temperature&status=active&sort=-created&limit=20
```

A separate resource such as */search* makes sense only when one request must cover several types, for example devices and configurations together. There is no single collection to attach that query to. The device API ends up with four entry points.

| Endpoint | Purpose | Notes |
| --- | --- | --- |
| *GET /devices?q=&status=&sort=&limit=&after=* | Search and filter devices | Cursor paging, at most 100 per page |
| *GET /devices/suggest?prefix=* | Autocomplete for device names | At least 2 characters, cached briefly |
| *POST /devices/search* | Long or private searches with a JSON body | Same rules as the GET version |
| *GET /search?q=&types=* | Search across devices and configurations | Each hit carries its type and a link |

### 2.2. One Parameter Name per Job

Clients learn our parameter names once, so the same names should mean the same thing on every collection. A common convention uses *q* for free text, plain field names for exact filters, *sort* with a minus sign for descending order, and *limit* and *after* for page size and cursor. These values travel in the query part of the URL, defined in [RFC 3986](https://www.rfc-editor.org/rfc/rfc3986.html). That means spaces and special characters must be percent-encoded, so “temperature sensor” becomes *temperature%20sensor*.

![A search request to GET /devices with four parts: q for the search text, status for an exact filter, sort for the order, and limit for the page size](../images/009034e962-rest-api-search-request-parts.png)

Keeping search text, filters, order and page size in separate parameters lets each one be validated and documented on its own.

### 2.3. Long or Private Queries: POST Today, QUERY Tomorrow

GET fits almost every search, because it is safe, cacheable and can be tried in any browser. It struggles in two cases. Very long queries hit URL length limits in browsers, proxies and servers. Query strings also end up in access logs, browser history and analytics tools, which is a problem when the search text holds personal data.

The common workaround is a POST to a search resource with the query in a JSON body. It works with every client and gateway, but POST tells caches and tools nothing about safety, so responses are not cached and retries need care.

```text
POST /devices/search HTTP/1.1
Content-Type: application/json

{
  "q": "temperature sensor",
  "filters": { "status": ["active"], "model": ["T-100", "T-200"] },
  "sort": "-created",
  "limit": 20
}
```

The proper fix now has a standard. [RFC 10008](https://www.rfc-editor.org/rfc/rfc10008.html), published in June 2026, defines the HTTP QUERY method. QUERY carries the query in the body like POST, but it is safe and idempotent like GET, and its responses can be cached. A server can list the body formats it accepts in the *Accept-Query* response header, and it answers HTTP 415 (Unsupported Media Type) for a format it does not understand. Support in clients, proxies and API gateways is still catching up, so check your stack before relying on it and keep the POST route as a fallback.

### 2.4. Why Not Expose the Engine’s Query Syntax

Passing the search engine’s own query language straight through looks flexible, but it ties the public contract to one product. It also lets clients write very expensive queries and makes permission checks hard to enforce. A small set of parameters that we can support for years is safer, and operators such as quotes for exact phrases can come later.

## 3. What the Search Response Contains

Clients write code against the response once and keep it for a long time. A predictable shape saves them from guessing what an empty, partial or invalid search looks like.

### 3.1. An Envelope With data and next

We wrap the results in an object instead of returning a bare array. An object leaves room to add fields later without breaking clients. It holds the matching resources, a link to the next page, and optional extras such as facets.

```text
GET /devices?q=temperature&limit=20 HTTP/1.1

HTTP/1.1 200 OK
Content-Type: application/json

{
  "data": [
    {
      "id": 142,
      "name": "Temperature Sensor A",
      "status": "active",
      "score": 7.4,
      "highlights": { "name": ["Temperature Sensor A"] }
    }
  ],
  "next": "/devices?q=temperature&limit=20&after=eyJzIjo3LjQsImlkIjoxNDJ9",
  "facets": { "status": { "active": 38, "inactive": 12 } }
}
```

### 3.2. Scores, Highlights and Facets

A relevance score helps during development, because it shows why one result beat another. Many public APIs leave it out. Scores cannot be compared between two different queries, and clients tend to build logic on them anyway.

Highlights mark the matched words inside a field, which helps a user interface. They usually contain markup, so clients must escape or sanitize them before putting them on a page. Facets are cheap in a search engine and expensive in a plain database, so we return them only when the client asks, for example with *facets=status,model*.

### 3.3. No Matches Means HTTP 200

A search that finds nothing has still succeeded. The collection exists, and the answer is an empty list, so the API returns HTTP 200 with an empty *data* array. HTTP 404 (Not Found) would tell the client that the URL itself is wrong, and many clients treat that as a bug. A helpful API can add a hint to the empty result, such as a spelling suggestion.

### 3.4. Rejecting Bad Parameters With HTTP 400

Unknown filters, sort fields that are not allowed, a *limit* above the maximum and search text that is too short should all fail loudly. Silently ignoring a misspelled filter returns the wrong data and looks like success. We answer HTTP 400 (Bad Request) with a body in the [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) format from RFC 9457, and the message names the allowed values.

```text
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/invalid-search",
  "title": "Invalid search parameter",
  "status": 400,
  "detail": "Cannot sort by 'color'. Allowed fields are: name, created, status."
}
```

## 4. Picking the Engine Behind the Endpoint

Because the request shape stays the same, we can start with the cheapest engine that works and replace it later. The right choice depends on what users search for and how much data there is.

![A decision chart: exact matches and ranges use database indexes, words in text with modest data use database full-text search, and relevance, typos and facets on big data use a search engine](../images/ab322d556e-rest-api-search-approach-choice.png)

Exact values need only indexes, words in text need full-text search, and a search engine earns its running cost only when ranking, typos or facets matter.

### 4.1. Plain Indexes for Exact Values

If users mostly filter by exact values such as status, model or a date range, a normal database with an index on each filtered field is enough. It is also the cheapest option to run.

The trap is substring matching. A condition such as *name LIKE ‘%sensor%’* starts with a wildcard, so a normal index, which works from the start of the value, cannot help, and the database reads every row. That is fine for 5,000 devices and painful for 5 million. In PostgreSQL, the [pg_trgm](https://www.postgresql.org/docs/current/pgtrgm.html) extension adds trigram indexes that can speed up these patterns and also find similar spellings.

### 4.2. Full-Text Search Inside the Database

Most major databases include full-text search. [PostgreSQL full-text search](https://www.postgresql.org/docs/current/textsearch.html), for example, splits text into words and reduces each word to a base form, so “configurations” matches “configuration”. A special index then finds matches quickly, and a ranking function orders them.

The big advantage is that there is no second system. The data lives in one place, so search results are never out of date. The limits are weak typo tolerance, slow facet counts on large tables and basic ranking controls.

### 4.3. When a Search Engine Pays Off

When search is a central feature, a dedicated engine is worth its cost. [Elasticsearch](https://www.elastic.co/elasticsearch), [OpenSearch](https://opensearch.org/), [Apache Solr](https://solr.apache.org/), [Meilisearch](https://www.meilisearch.com/) and [Typesense](https://typesense.org/) are common choices. They give ranked results, typo tolerance, synonyms, facets and fast autocomplete. In exchange we run and monitor another system and keep it fed with changes.

| Approach | Fits | Gives us | Costs us |
| --- | --- | --- | --- |
| Indexed filters in the database | Exact values, small text search | Simplicity, always current data | Slow substring search on big tables |
| Database full-text search | Words in text, moderate data | Word matching and ranking with no extra system | Weak typo handling, basic tuning |
| Search engine | Ranking, typos, facets, large data | Relevance tuning, speed, facets | Another system, results that lag behind writes |

### 4.4. Feeding the Index Without Dual Writes

With a search engine there are two copies of the data. The database is the source of truth, and the search index is a copy shaped for search. Writing to both from application code is called a dual write, and it breaks quietly. If the second write fails, the copies drift apart and nobody notices until a user reports a missing device.

![Clients call a search API that reads from a search index, while writes go to the primary database and a background indexer copies the changes to the index](../images/fa6cd5800d-rest-api-search-index-sync.png)

The application writes only to the database, and a background indexer copies changes to the search index, so search may trail the latest write by a moment.

Safer designs write only to the database and copy changes in the background. The [transactional outbox](https://microservices.io/patterns/data/transactional-outbox.html) pattern saves each change to an outbox table in the same transaction, and a worker sends it to the index. Change data capture, with a tool such as [Debezium](https://debezium.io/), reads the database’s change log instead.

Either way the index catches up a moment later, which is called eventual consistency. Clients should know about it. When a screen must show a device right after creating it, it should load *GET /devices/{id}* instead of searching for the new device.

## 5. Ranking the Best Match First

Finding the matching records is half the work. Putting them in the order the user expects is what makes search feel good. Most engines score results with a formula called [BM25](https://en.wikipedia.org/wiki/Okapi_BM25). It rewards words that are rare across all records and words that appear often in one record. We can tune the outcome in several ways.

- Text analysis splits text into words and applies [stemming](https://en.wikipedia.org/wiki/Stemming), which reduces “configuring” and “configurations” to one base form. Stemming rules differ by language, so pick the analyzer for the language of the data.

- Typo tolerance allows a small number of edits, measured by the [Levenshtein distance](https://en.wikipedia.org/wiki/Levenshtein_distance). Elasticsearch’s *AUTO* setting allows no edits for words of one or two characters, one edit for three to five characters, and two edits for longer words.

- Field boosts make a match in the name count more than a match in a long description. As an example, a weight of 3 on the name and 1 on the description is a reasonable starting point.

- Synonyms tell the engine that “thermometer” and “temperature sensor” mean the same thing in our domain.

- Freshness or popularity boosts can lift newer or busier devices, but they should stay small so text matching still decides most of the order.

Relevance is partly a matter of taste, so we measure it instead of arguing. We collect a few dozen real queries, each with the results we expect near the top, and rerun them after every change to analyzers or boosts. When a change fixes one query and breaks three others, this list shows it at once.

## 6. A Separate Endpoint for Autocomplete

Autocomplete shows suggestions while the user is still typing. It deserves its own endpoint, because its calls are frequent, small and must return fast, while the main search is heavier and returns more detail.

```text
GET /devices/suggest?prefix=sen&limit=5 HTTP/1.1

HTTP/1.1 200 OK
Content-Type: application/json

{ "suggestions": [ "Sensor A", "Sensor B", "Sensor gateway" ] }
```

- Return only what the dropdown shows, such as names and ids, not full resources.

- Wait for at least two characters, and have the client pause 200 to 300 milliseconds after the last keystroke before calling. This pause is called debouncing.

- Cache popular prefixes for a short time and apply [throttling](https://restfulapi.net/rest-api-throttling/) per client, because this endpoint gets many more calls than search.

- Apply the same permission filters as the main search, or suggestions will reveal names the user may not see.

## 7. Keeping Search Fast at Scale

A query that takes 20 milliseconds on test data can take seconds on production data. Two areas cause most of the slowdowns: deep paging and unbounded queries.

### 7.1. Deep Pages and Cursors

Every search needs a default page size and a maximum. Search engines add a twist. By default, Elasticsearch refuses offset paging with *from* and *size* past 10,000 hits, a limit set by the *index.max_result_window* setting, because deep pages cost memory on every shard, which is one slice of the index. For deeper access its documentation recommends [search_after](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/paginate-search-results), which works like a cursor. A cursor only stays stable when the sort ends with a unique field, such as the id, as a tie-breaker. It is also worth asking whether anyone needs page 500 of a search. Usually a better query serves the user better.

### 7.2. Putting a Ceiling on Each Query

One unusual search can use more resources than a thousand normal ones. A few limits keep that cost bounded.

- Set a timeout per search, for example 2 seconds, and return a clear error when it runs out.

- Limit the length of the search text, the number of filters and the number of values in each filter.

- Allow sorting only on indexed fields, or the engine sorts the whole result set in memory.

- Cache popular queries for a few seconds when the data can tolerate it.

- Log the slowest queries and review them, because a handful of patterns often cause most of the load.

## 8. Closing the Data Leaks Search Can Open

Search reads a lot of data in flexible ways, which makes it a common place for security mistakes. The wider topic is covered in [REST API security essentials](https://restfulapi.net/security-essentials/), and these rules apply to search in particular.

- Apply permissions on the server, inside the query. If a user may see only their own tenant, the server adds that filter itself and never trusts a tenant filter sent by the client.

- Never build queries by joining strings. Use bound parameters or a query builder, and escape the special characters of the engine’s syntax before passing user text to it.

- Check counts, facets and suggestions as well as the list. A facet that says “3 devices named Prototype X” reveals that those devices exist, even when the list hides them.

- Cap page size, query length and query complexity, and throttle each client so one user cannot run an expensive search in a loop.

- Be careful with logs. Search text often holds names, email addresses and other personal data.

## 9. A Spring Boot Search Endpoint

For Java developers, here is the outline of a search endpoint in Spring Boot. If the framework is new to you, start with these [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/). The snippets show the shape of the solution and have not been compiled or executed here, so try them in a project of your own before copying them.

### 9.1. The Controller

The controller reads the parameters, caps the page size and hands everything to a service. The service checks the sort field against a fixed list and rejects unknown parameters with HTTP 400 instead of ignoring them.

```text
@GetMapping("/devices")
public SearchResponse search(
        @RequestParam(required = false) String q,
        @RequestParam(required = false) String status,
        @RequestParam(defaultValue = "-created") String sort,
        @RequestParam(defaultValue = "20") int limit,
        @RequestParam(required = false) String after) {
    DeviceQuery query = DeviceQuery.of(q, status, sort, Math.min(limit, 100), after);
    return deviceSearchService.search(query);
}
```

### 9.2. Database Filters With JPA Specifications

For database-backed search, Spring Data [JPA Specifications](https://docs.spring.io/spring-data/jpa/reference/jpa/specifications.html) add each condition only when its parameter is present. They combine conditions safely, without string concatenation.

```text
Specification<Device> spec = Specification.allOf();
if (status != null) {
    spec = spec.and((root, cq, cb) -> cb.equal(root.get("status"), status));
}
if (q != null) {
    spec = spec.and(DeviceSpecs.nameContains(q));   // helper that builds the text condition
}
Page<Device> page = deviceRepository.findAll(spec, pageable);
```

### 9.3. The Same Search in Elasticsearch or OpenSearch

When the search runs in an engine, the service translates our parameters into the engine’s query language. This [multi_match](https://www.elastic.co/docs/reference/query-languages/query-dsl/query-dsl-multi-match-query) query searches two fields with extra weight on the name, keeps only active devices and sorts by creation date. The id acts as a tie-breaker so paging stays stable.

```text
{
  "query": {
    "bool": {
      "must": [
        { "multi_match": { "query": "temperature sensor", "fields": ["name^3", "description"], "fuzziness": "AUTO" } }
      ],
      "filter": [
        { "term": { "status": "active" } }
      ]
    }
  },
  "sort": [ { "created": "desc" }, { "id": "desc" } ],
  "size": 20
}
```

Filters go in the *filter* clause rather than *must*. The engine skips scoring for them and can cache them, which makes them cheaper.

## 10. Testing and Watching Search in Production

Search needs tests at three levels. Unit tests check that each parameter produces the right condition. The relevance list from section 5 checks that the best results stay near the top. A load test with realistic queries and production-sized data checks speed, and the steps for building one are in [REST API performance testing](https://restfulapi.net/rest-api-performance-testing/). Search that feels instant on 1,000 records often slows down badly on 10 million.

A quick manual check finds many gaps. Send five searches on purpose: an empty string, a very long string, a word with a typo, a word that appears in most records, and a filter name that does not exist. Note what each one returns and how long it takes.

In production we watch four numbers: the 95th percentile response time of search, the share of searches with zero results, the slowest query patterns, and the indexer’s lag behind the database. A rising zero-result share often means users search with words the data does not contain, such as a missing synonym. These numbers belong on the dashboards described in [REST API health monitoring](https://restfulapi.net/rest-api-health-monitoring/).

## 11. When Search Results Look Wrong

Bad search results rarely have exotic causes. Start from what users describe in the left column, then check the cause and apply the fix beside it.

| What users see | Likely cause | Fix |
| --- | --- | --- |
| Searches get slower as data grows | Substring match with a leading wildcard scans every row | Add full-text or trigram indexes, or move to a search engine |
| A new device does not show up in search | Index lag, or a failed dual write | Feed the index from the database through an outbox or change data capture, and read new records by id |
| A misspelled filter returns everything | Unknown parameters are ignored | Reject unknown parameters with HTTP 400 and a Problem Details body |
| Exact name matches rank below loose matches | No field boosts, or fuzziness too high | Boost the name field and keep fuzziness at *AUTO* |
| Clients crash on a search with no matches | The API answers HTTP 404 or returns a different shape | Return HTTP 200 with an empty *data* array |
| Page 600 times out or fails | Offset paging past the engine limit | Use cursor paging with a unique tie-breaker |
| Users see names from another tenant in suggestions | Permission filter applied only to the main search | Apply the same server-side filter to suggestions, facets and counts |

## 12. Short Answers on Search Design

These three questions come up in almost every design review of a search endpoint.

### 12.1. Should search use GET, POST or QUERY?

Use GET for normal searches, because it is safe, cacheable and can be shared as a link. For very long or sensitive queries, the QUERY method from RFC 10008 is the standard answer once your clients and gateways support it. Until then, a POST to a search resource works everywhere.

### 12.2. Should a search with no results return HTTP 404?

No. Return HTTP 200 with an empty list. The collection exists and the search ran correctly. HTTP 404 means the URL points to nothing, and clients react to it as an error.

### 12.3. Do I need Elasticsearch?

Not always. If users mostly filter by exact values and search short text in a modest amount of data, database indexes or the database’s full-text search work well and are simpler to run. A search engine pays off when ranking quality, typo tolerance, facets or very large data matter.

## 13. Conclusion

A good search endpoint starts small: query parameters on the existing collection, clear paging and database indexes. Bring in full-text search or a search engine only when ranking, typo tolerance or facets require it. Check permissions on every result and test search with the words your users really type.

## 14. References

These standards and vendor documents back the behavior described in this article.

- [RFC 3986: Uniform Resource Identifier (URI), query component](https://www.rfc-editor.org/rfc/rfc3986.html)

- [RFC 9110: HTTP Semantics (safe methods and status codes)](https://www.rfc-editor.org/rfc/rfc9110.html)

- [RFC 10008: The HTTP QUERY Method](https://www.rfc-editor.org/rfc/rfc10008.html)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [PostgreSQL documentation: Full Text Search](https://www.postgresql.org/docs/current/textsearch.html)

- [PostgreSQL documentation: pg_trgm](https://www.postgresql.org/docs/current/pgtrgm.html)

- [Elasticsearch: Paginate search results](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/paginate-search-results)

- [Spring Data JPA: Specifications](https://docs.spring.io/spring-data/jpa/reference/jpa/specifications.html)

- [Transactional outbox pattern](https://microservices.io/patterns/data/transactional-outbox.html)

- [Debezium: change data capture](https://debezium.io/)

Happy Learning !!
