<!-- 来源: https://restfulapi.net/rest-put-vs-post/ | 分类: FAQs | 原站标题: HTTP PUT vs. POST | 发布: 2018-03-29 | 更新: 2026-10-19 -->

# HTTP PUT vs. POST

**PUT and POST both send data to the server, but they differ in who decides what happens to that data.**

PUT -> the client picks the URI and sends the whole resource, and the server stores it there

POST -> the client sends data to a resource such as the */orders* collection, and the server decides what to do with it, for example create a new order

PUT is idempotent, POST is not -> the same PUT sent twice leaves one order, the same POST sent twice can create two orders

The following example creates one order with POST and one order with PUT, using the same orders API.

```textile
POST /orders                 {"customer":"c-7","items":["book"]}
HTTP/1.1 201 Created         Location: /orders/ord_1001      # the server picked the ID

PUT /orders/ord_42           {"customer":"c-9","items":["lamp"],"status":"new"}
HTTP/1.1 201 Created         Location: /orders/ord_42        # the client picked the ID
```

## 1. What Does PUT Do?

[The PUT method requests that the state of the target resource be created or replaced with the state defined by the representation enclosed in the request](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4). The target resource is the URI in the request line, and the representation is the full data of the resource, such as a JSON document. After a successful PUT, a GET on the same URI returns what the client sent.

Suppose a settings page in a mobile app saves the notification preferences of user 42. The app sends *PUT /users/42/settings* with all preferences in the body, and the server replaces the stored settings with the new ones. A partial update, with only the changed fields in the body, belongs to [PATCH](https://restfulapi.net/put-vs-patch/), not to PUT.

## 2. What Does POST Do?

[The POST method requests that the target resource process the representation enclosed in the request according to the resource’s own specific semantics](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3). In plain words, the client hands data to the resource at the URI, and the code behind that URI decides what to do with it. RFC 9110 lists submitting a form, posting a message, creating a new resource that the server has not named yet, and appending data to an existing resource.

Suppose an online store sends *POST /orders* when the customer clicks “Place order”. The server creates the order, picks the ID *ord_1001*, and returns the new URI in the *Location* header. An action such as cancelling the order is also a POST, because the server runs logic and the client does not store a resource.

## 3. PUT vs POST Differences

In a PUT request, the body is the new state of the resource at the URI. In a POST request, the body is input for the server. Everything else in the table follows from that.

| Property | PUT | POST |
| --- | --- | --- |
| Target URI | The resource itself, such as */orders/ord_42* | A collection or an action, such as */orders* or */orders/ord_42/cancel* |
| Who picks the ID of a new resource | The client | The server |
| Same request sent twice | Same final state (idempotent) | Can create a second resource or run the action twice |
| Typical use | Store or replace a resource the client can name | Create with a server-picked ID, or run an action |

![Two panels. Left, POST /orders: the orders collection processes the body, creates an order, picks the ID ord_1001 and returns 201 Created with Location /orders/ord_1001, and a repeated request creates ord_1002, not idempotent. Right, PUT /orders/ord_42: the server stores the body as the complete state of /orders/ord_42 and returns 201 Created when new or 200 OK when replaced, and a repeated request leaves the same order, idempotent.](../images/a9bf0168ff-put-vs-post-who-picks-the-uri-v2.png)

With POST, the server picks the URI of the new order, and with PUT, the client names the URI.

## 4. Can PUT Create and POST Update?

Yes to both. “POST creates, PUT updates” is a common shortcut, but RFC 9110 does not define the two methods by create and update. PUT creates the resource when nothing exists at the URI yet, and replaces it when something does. POST changes an existing resource whenever the code behind that resource is written to do so.

The rule that decides is who picks the URI. [A service that selects a proper URI on behalf of the client SHOULD be implemented using the POST method rather than PUT](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4). When the client already knows the final URI, for example because it generated the ID on the device, PUT is the right choice even for creating.

## 5. What Happens When the Request Is Sent Twice?

[A request method is idempotent if the intended effect on the server of multiple identical requests with that method is the same as the effect for a single such request](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2). PUT is idempotent and POST is not. The difference matters after a network timeout. The client does not know whether the first request reached the server, so it sends the request again.

![Two panels. Left, PUT /orders/ord_42 sent twice: the first request returns 201 Created and stores ord_42, the second request with the same body returns 200 OK and leaves ord_42 unchanged, one order on the server. Right, POST /orders sent twice: the first request returns 201 Created with Location /orders/ord_1001, the second returns 201 Created with Location /orders/ord_1002, two orders on the server.](../images/4c97b477f1-put-vs-post-same-request-sent-twice.png)

A repeated PUT leaves one order, and a repeated POST creates a second one.

A repeated *PUT /orders/ord_42* stores the same order again and the server ends with one order. A repeated *POST /orders* creates a second order, so a client should not repeat a POST on its own after a timeout. The [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/) page covers how to make a POST safe to retry.

## 6. Which Status Codes Do PUT and POST Return?

RFC 9110 fixes the success codes for PUT and leaves POST open, because the server decides what a POST does.

| Result | PUT | POST |
| --- | --- | --- |
| A new resource was created | *HTTP 201 Created* (required) | *HTTP 201 Created* with *Location* (recommended) |
| An existing resource was changed | *HTTP 200 OK* or *HTTP 204 No Content* (required) | *HTTP 200 OK* or *HTTP 204 No Content* |
| The server accepted the work and will finish it later | Not typical | *HTTP 202 Accepted* |

The [HTTP status codes](https://restfulapi.net/http-status-codes/) page explains each code.

## 7. When to Use PUT and When to Use POST

The flowchart asks three questions about the new endpoint, and the answers give four rules.

![Flowchart with three questions. If the request only reads data, use GET. If the client does not know the final URI, use POST to the collection or an action URI. If the client knows the URI and the body is the complete new state, use PUT, which creates with 201 or replaces with 200 or 204. If the body has only some fields, use PATCH. An action that runs server logic stays a POST.](../images/1f53792bfe-put-vs-post-decision-flowchart-v2.png)

Who picks the URI and whether the body is complete decide between POST, PUT and PATCH.

- Use PUT when the client knows the full URI and sends the complete resource, for example *PUT /users/42/settings*.

- Use POST when the server picks the URI of the new resource, for example *POST /orders*.

- Use POST for an action, for example *POST /orders/ord_42/cancel*, even though the client knows the URI of the order.

- Use PATCH when the body holds only the fields that change.

**When in doubt, ask who picks the URI. If the server does, use POST.**

## 8. Summary

PUT stores the resource the client sends at the URI the client names. POST hands data to a resource and lets the server decide, which covers creating with a server-picked ID and running an action. If the client can name the URI and has the whole resource, use PUT. Otherwise use POST.

Happy Learning !!

## 9. References

- [RFC 9110, HTTP Semantics, section 9.3.3 POST](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3)

- [RFC 9110, HTTP Semantics, section 9.3.4 PUT](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.4)

- [RFC 9110, HTTP Semantics, section 9.2.2 Idempotent Methods](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)
