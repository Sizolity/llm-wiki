<!-- 来源: https://restfulapi.net/free-apis-for-testing/ | 分类: Resources | 原站标题: Free Fake REST APIs for Testing and Practice | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# Free Fake REST APIs for Testing and Practice

A fake REST API gives you sample data and HTTP endpoints to use while learning, building a frontend or testing an API client. You can fetch records, submit requests and handle responses without building a backend first.

This guide compares JSONPlaceholder, DummyJSON, httpbin, ReqRes and RESTful-API.dev, plus Open-Meteo for practice with real weather data. The main difference to understand is what happens after a write: some services return a successful response without saving anything. Others let you create a record and retrieve it later. That difference determines whether you can use them for a simple screen demo or a complete create, edit and delete workflow.

## 1. Which Practice API Should You Choose?

Start with the feature you want to build. JSONPlaceholder suits a basic list and detail screen. DummyJSON adds product search and pagination. httpbin helps you inspect outgoing requests. ReqRes projects and RESTful-API.dev are better candidates when later requests need to see records you created. Open-Meteo is a separate option for working with changing, real-world data.

[![Compare practice APIs by suitable tasks, access requirements, write persistence and limitations.](../images/064195227a-fake-rest-api-testing-practical-reference-vector-v2.svg)](https://restfulapi.net/wp-content/uploads/fake-rest-api-testing-practical-reference-vector-v2.svg)

For example, a product editor that must reload a saved change needs persistent writes. An endpoint that merely echoes the submitted value cannot test that requirement. Check the service’s write behavior before connecting the save button.

Service details and prices were checked on October 22, 2026. The curl examples use Bash-style quoting; on Windows PowerShell, call `curl.exe` and put JSON bodies in files when shell quoting becomes awkward.

## 2. JSONPlaceholder: Build a Simple List and Detail Screen

[JSONPlaceholder](https://jsonplaceholder.typicode.com/) provides posts, comments, users, albums, photos and todos without an account or API key. Its related resources make it convenient for a screen that lists posts, opens one post and displays its comments.

The important restriction is that writes are simulated. A successful POST, PUT, PATCH or DELETE response does not change the shared dataset. It can help you test how your interface reacts to a success response, but it cannot verify that a saved edit survives a later request.

| Feature | What you can build or check | Limitation |
| --- | --- | --- |
| **Related resources** | Fetch a post and its comments using `/posts/1` and `/posts/1/comments`. | Relationships belong to the supplied dataset; you are not defining your own schema. |
| **Collection filters** | Use `/posts?userId=1` to display one user’s posts. | These are documented sample routes, not a general database query interface. |
| **Predictable sample objects** | Practice loading states, field rendering and list/detail navigation with familiar data. | A working example does not cover your application’s validation or permissions. |
| **Simulated mutations** | Exercise request construction and the interface shown after a successful write. | A subsequent GET does not confirm that your submitted changes were stored. |
| **Free access** | Make small practice requests without signup or a key. | Do not make every automated test depend on a public service being reachable. |

For a post detail page, request the post and its comments separately:

```bash
curl https://jsonplaceholder.typicode.com/posts/1
curl https://jsonplaceholder.typicode.com/posts/1/comments
```

The first response is an object with fields such as `id`, `userId`, `title` and `body`. The second is an array of comments. Your client must handle those two shapes separately; treating both responses as a single object is a common mistake.

## 3. DummyJSON: Add Product Search and Pagination

DummyJSON’s [product endpoints](https://dummyjson.com/docs/products) are useful for a storefront prototype. Product records contain fields such as titles, prices and images, and the API supports search, paging and field selection. Other datasets include carts, users and recipes.

Unlike a plain array response, a product collection comes inside a `products` property alongside pagination information. This lets you practice a real frontend concern: keeping the displayed items, search term and current page in sync.

| Feature | What it helps you implement | Limitation |
| --- | --- | --- |
| **Product search** | Call `/products/search?q=phone` when a user enters a search term. | Results use the supplied sample catalog, not your own inventory. |
| **Limit and skip** | Load five records at a time and request the next group with `skip=5`. | Keep the same search and sort settings between pages to avoid mixing results. |
| **Field selection** | Use `select=id,title,price` for a compact product-list response. | A detail screen must not assume omitted fields are present. |
| **Pagination metadata** | Read `total`, `skip` and `limit` to decide whether another page is available. | The response root is an object; the records are inside `products`. |
| **Product mutations** | Send add, update and delete requests to practice the corresponding methods. | Changes are simulated and do not update the server’s stored product catalog. |
| **Sample authentication** | The [authentication endpoints](https://dummyjson.com/docs/auth) let you practice login and token-based requests with test users. | They are a learning service, not an authentication implementation for your own users. |

This request asks for the second group of five products, with only three fields per record:

```bash
curl --get \
  --data-urlencode 'limit=5' \
  --data-urlencode 'skip=5' \
  --data-urlencode 'select=id,title,price' \
  https://dummyjson.com/products
```

When implementing search, reset the page position when the search term changes. Otherwise, a user who was on a later page can appear to receive no matches for a new query. Our [pagination guide](https://restfulapi.net/api-pagination-sorting-filtering/) explains the related paging and filtering choices.

## 4. httpbin: Find Out What Your Client Sent

A request can look correct in your source code while reaching the server with the wrong headers or encoding. [httpbin](https://httpbin.org/) returns details of the request it received, including query parameters, headers and body data. It also has endpoints for redirects, status codes and delayed responses.

![httpbin's endpoint explorer with the HTTP Methods group expanded](../images/61569abe79-httpbin-endpoint-explorer.jpg)

The screenshot shows the endpoint explorer, where you can expand a method and inspect its inputs. The useful result comes from comparing the echoed request with what you intended to send.

| Endpoint or feature | What to inspect | What it does not establish |
| --- | --- | --- |
| **`/get`** | Query parameters in the response’s `args` field. | Whether your real API interprets those parameters the same way. |
| **`/post` with JSON** | The parsed body in `json` and the echoed request headers. | Whether the payload satisfies another API’s schema. |
| **`/post` with form fields** | Form values in `form`, rather than `json`. | Whether another endpoint accepts form encoding. |
| **`/status/429`** | How your client handles a known HTTP 429 response. | A real provider’s quota, reset schedule or complete rate-limit response. |
| **`/delay/3`** | Whether the client stops waiting when its configured timeout is shorter than the delay. | Consistent timing through every public proxy or network. |
| **Open-source server** | Run your own instance using the [httpbin source and setup instructions](https://github.com/postmanlabs/httpbin). | Self-hosting still requires compute and maintenance. |

These commands send the same name as JSON and as an encoded form:

```bash
curl --json '{"name":"Ada Lovelace"}' https://httpbin.org/post
curl --data-urlencode 'name=Ada Lovelace' https://httpbin.org/post
```

In the first response, look for the name inside `json`. In the second, look inside `form`. If your application sends a request body in the wrong format, this comparison helps you find the mistake before investigating the destination API. Our [Content-Type cheat sheet](https://restfulapi.net/mime-types-cheat-sheet/) explains the formats.

Use sample values here. A public echo service receives and returns the headers you send, so do not include real passwords, customer data or production authorization tokens.

## 5. ReqRes: Test Collections, Keys and User Sessions

ReqRes combines a public demonstration API with account-backed projects. Its homepage offers an anonymous demo that does not store your data. For custom collections and persistent records, follow the [project quickstart](https://reqres.in/docs) and use the keys and routes assigned to your project.

The project workflow is especially useful when you need to test who can access a record. The docs distinguish setup credentials, read-only project access and app-user sessions. Those are different jobs, and testing them separately can reveal a client that accidentally uses an administrative key for ordinary user requests.

| Feature | Useful for | Requirement or limitation |
| --- | --- | --- |
| **Anonymous homepage demo** | Trying a sample request before creating an account. | Rate-limited per IP; it does not store your custom data. |
| **Persistent project collections** | Creating a record, reading it back, updating it and deleting it. | Requires project setup and the documented key-based access. |
| **Manage and public keys** | Separating setup operations from read-only testing. | Keep management credentials out of frontend code and screenshots. |
| **App-user sessions** | Checking whether two users can access only their own records. | Use the documented Bearer session token and app routes, not assumptions from project-key routes. |
| **Environment selection** | Running against the intended project environment with `X-Reqres-Env`. | A request against the wrong environment can look like missing data. |
| **Free and paid access** | Start with a free account; the [current plans](https://reqres.in/) list personal Lite at **$5/month** or **$48/year**, with **10,000 requests/day**. | Team and company licensing is separate. Confirm the free allocation, feature limits and billing currency before choosing a plan. |

The documented collection-read pattern is:

```bash
curl https://reqres.in/api/collections/products/records \
  --header 'x-api-key: YOUR_API_KEY' \
  --header 'X-Reqres-Env: prod'
```

Replace the key placeholder with the appropriate test credential. For a user-isolation test, create data for one test user and try to read it through a second user’s session. Successful authentication alone does not prove correct authorization; our [API authentication guide](https://restfulapi.net/rest-api-authentication/) explains the distinction.

## 6. RESTful-API.dev: Save an Object and Read It Back

[RESTful-API.dev](https://restful-api.dev/) provides a database-backed practice API with public and authenticated routes. It is a useful option for a demo where a newly created record must be available to the next request, rather than only appearing in a simulated success response.

Its objects have a `name` and a flexible `data` field. That makes it convenient for practicing CRUD with your own sample attributes, while authenticated collection routes provide a separate way to organize data.

| Feature | Useful for | Limitation |
| --- | --- | --- |
| **Database-backed CRUD** | Testing a create, read, update and delete workflow across multiple requests. | A successful immediate read does not guarantee indefinite retention or backup. |
| **Flexible object data** | Storing sample properties inside the object’s `data` field. | You still need your own validation rules to resemble your application. |
| **Public object endpoints** | Quickly reading examples such as `/objects/7`. | Do not assume you may update or delete an arbitrary shared example. |
| **Authenticated collections** | Grouping custom objects with collection-based routes. | These routes require an API key and differ from the public `/objects` routes. |
| **Status-code overrides** | Authenticated routes can simulate selected response statuses. | Changing a status does not reproduce every business rule or failure condition of your own backend. |
| **Free access** | The service advertises free practice access. | Check the chosen route’s account requirements and current usage rules; do not treat it as a production availability guarantee. |

A simple public read is:

```bash
curl https://api.restful-api.dev/objects/7
```

For writes, work with an object you created and retain the returned ID. Use that ID for later reads and cleanup instead of hardcoding an ID copied from a tutorial.

## 7. Open-Meteo: Practice with Real, Changing Data

Open-Meteo is a weather API, not a fake backend. It belongs here as an option for a different learning task: integrating real external data with coordinates, units and time zones. Its [forecast documentation](https://open-meteo.com/en/docs) includes a query builder for selecting the fields your application needs.

| Feature | What you can practice | Limitation |
| --- | --- | --- |
| **Coordinate-based forecasts** | Building a request from a chosen latitude and longitude. | It does not provide arbitrary application records or CRUD operations. |
| **Explicit weather variables** | Requesting a field such as `current=temperature_2m`. | Your code must read the corresponding response structure and units. |
| **Time-zone selection** | Displaying the result using `timezone=Asia/Kolkata`, for example. | Do not assume every returned timestamp is already in the user’s local time zone. |
| **Changing live values** | Refreshing a weather card and handling stale data after a failed refresh. | A fixed expected temperature will make a test fail as the weather changes. |
| **Free and commercial access** | The [pricing page](https://open-meteo.com/en/pricing) distinguishes free access from subscriptions with a commercial licence and customer endpoint. | Free access has noncommercial-use and request limits. A no-key endpoint is not permission for unrestricted commercial use. |

For example, this requests the current temperature for coordinates near New Delhi:

```bash
curl --get \
  --data-urlencode 'latitude=28.61' \
  --data-urlencode 'longitude=77.21' \
  --data-urlencode 'current=temperature_2m' \
  --data-urlencode 'timezone=Asia/Kolkata' \
  https://api.open-meteo.com/v1/forecast
```

Check that `current.temperature_2m` is numeric and read its unit from `current_units.temperature_2m`. A test should verify those properties rather than expect today’s temperature to match yesterday’s value.

## 8. How to Check Whether Writes Really Persist

The response of a create resource request will contain an ID, but the ID alone does not prove that the record was saved. Before using an API for a workflow that depends on saved state, check the full sequence with your own test record:

1. **Create:** submit a unique sample value and capture the returned ID.

2. **Read:** request that ID and check that the saved fields match what you submitted.

3. **Update:** change one field, then read the record again to confirm the change.

4. **Delete:** remove the record, then confirm it is no longer available through the documented API behavior.

If the read fails, check the route, project, environment and credentials before concluding that the write was simulated. The request may be looking in a different collection or using a user who cannot access the record.

For automated tests, also decide how to restore the initial data. A record deleted by one test should not unexpectedly break the next test. Keep fast tests on saved sample responses or a backend you control, and run public-service checks separately. If you need custom local data, [json-server](https://github.com/typicode/json-server) is another option for creating a fake API from a JSON file.

## 9. Conclusion

Use JSONPlaceholder for simple resource reads, DummyJSON for catalog search and paging, and httpbin for request inspection. ReqRes projects and RESTful-API.dev support workflows that need stored records. Choose Open-Meteo when you want real weather data and can work within its usage terms.

Before connecting your interface, check how the API handles writes, authentication and response shapes. A useful practice API should let you exercise the feature you are building, including what happens after the first successful request.

Happy Learning!
