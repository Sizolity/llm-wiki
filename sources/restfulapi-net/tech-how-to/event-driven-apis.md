<!-- 来源: https://restfulapi.net/event-driven-apis/ | 分类: Tech – How To | 原站标题: Event-Driven APIs: Webhooks, SSE and Reliable Delivery | 发布: 2026-09-30 | 更新: 2026-10-03 -->

# Event-Driven APIs: Webhooks, SSE and Reliable Delivery

An event-driven API is an API that sends a short message to interested clients when something changes, instead of waiting for them to ask. The message is called an event, for example *device.offline*. This matters because constant polling wastes traffic and still delivers news late. The usual design keeps REST for reading and changing data and adds a push channel for changes. Webhooks serve other companies’ servers, and server-sent events serve browsers that only listen. WebSockets fit when the browser must also talk back, and a message broker connects our own services.

Push channels bring their own problems. Messages get lost, arrive twice or arrive out of order, and anyone can send a fake one to a public URL. So most of this article is about delivery that holds up. That means a stable event format, signed webhooks, retries with backoff, duplicate handling, a catch-up endpoint and the outbox pattern.

We also cover streaming to browsers with server-sent events and when a WebSocket is worth its cost. The last sections describe events with AsyncAPI 3.1 and show how to test and troubleshoot the whole setup. A device management API serves as the example throughout.

## 1. Push Instead of Asking Again

In a request-response API the client always starts the conversation. In an event-driven API the server can start it. When a device goes offline, the server sends one event to every client that asked to hear about it, and nobody needs to keep checking.

The cost of checking adds up quickly. As an example, take a partner that tracks 20,000 devices by calling *GET /devices/{id}/status* for each one every five seconds. That is 4,000 requests per second, nearly all answering “no change”, and an outage can still take five seconds to show.

![Two sequence diagrams: polling makes many calls that return nothing new, while push sends one event when something changes](../images/da2970dbd8-rest-api-polling-vs-push.png)

Polling spends most of its calls on “nothing new”; push sends one message at the moment of change.

Events do not replace the REST API. Devices are still read with *GET /devices/{id}* and changed with *PUT*. The REST resource stays the source of truth, and the event works like a doorbell that tells the client it is time to look.

### 1.1. Event Terms in Plain Words

Event systems come with their own vocabulary. These are the words the rest of the article relies on.

| Term | Meaning |
| --- | --- |
| Event | A record that something happened, such as *device.offline*. |
| Producer and consumer | The system that creates events, and the systems that receive them. |
| Webhook | An HTTP POST that our server sends to a URL the customer registered. |
| Server-sent events (SSE) | A one-way stream of text messages from server to browser over a long-lived HTTP response. |
| WebSocket | A two-way connection between browser and server, defined in [RFC 6455](https://www.rfc-editor.org/rfc/rfc6455.html). |
| Message broker | Software that stores and routes events between services, such as [Apache Kafka](https://kafka.apache.org/) or [RabbitMQ](https://www.rabbitmq.com/). |
| At-least-once delivery | Each event arrives one or more times, so duplicates are possible. |
| Idempotent consumer | A receiver that ends in the same state whether it handles an event once or twice. |
| Dead-letter queue | A holding area for events that still failed after every retry. |

## 2. Picking Webhooks, SSE, WebSockets or a Broker

The right mechanism depends mostly on who receives the event and whether that receiver needs to send anything back. The table compares the options, including plain polling, which is still the right answer more often than people expect.

| Mechanism | Direction | Good for | Watch out for |
| --- | --- | --- | --- |
| Polling | Client asks | Rare checks, very simple clients | Wasted calls and delay; conditional requests keep it cheap |
| Webhook | Server to server | Notifying customer systems | Needs retries, signatures and a subscription API |
| [Server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events) | Server to browser | Dashboards, live status, notifications | One-way only; many open connections to manage |
| [WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API) | Both ways | Chat, live device control, collaborative editing | Stateful connections that are harder to scale and secure |
| Message broker | Between our own services | High-volume internal events | Not for outside customers; needs operations skills |

The decision tree turns the table into four questions. Answer them in order and stop at the first yes.

![Decision tree: rare changes lead to polling, partner servers to webhooks, internal services to a broker, listen-only browsers to server-sent events, and everything else to WebSocket](../images/3be3929d77-event-api-mechanism-decision.png)

Ask who receives the event and whether it must reply; a WebSocket is the last choice, not the first.

Polling with *ETag* and *If-None-Match* earns its first place in the tree. When nothing changed, the server answers HTTP 304 with no body, so a check every few minutes costs very little. Not every feature needs events. Our comparison of [REST, GraphQL and gRPC](https://restfulapi.net/rest-vs-graphql-vs-grpc/) covers the streaming options those other styles offer.

## 3. Shaping an Event Message

An event should describe itself, so a receiver can handle it without guessing. Using one envelope for every event type means consumers write a single parser. The [CloudEvents](https://cloudevents.io/) specification, version 1.0.2 and a graduated project of the Cloud Native Computing Foundation (CNCF) since January 2024, defines such an envelope, and it is a good one to follow or borrow from.

```text
{
  "id": "evt_8c1f2a",
  "type": "device.offline",
  "version": "1",
  "time": "2026-09-30T02:14:07Z",
  "source": "/devices/dev_7f3a",
  "data": {
    "deviceId": "dev_7f3a",
    "lastSeen": "2026-09-30T02:09:41Z",
    "resource": "https://api.example.com/devices/dev_7f3a"
  }
}
```

Each field has one job. The *time* field in particular is often filled wrongly.

| Field | Purpose |
| --- | --- |
| *id* | Unique for every event. Receivers use it to spot duplicates. |
| *type* | What happened, as a stable name such as *device.offline*: noun first, then a past-tense verb. |
| *version* | The version of the payload format, so it can change later. |
| *time* | When the change happened, not when this delivery was sent. |
| *source* | Which resource the event is about. |
| *data* | The details, kept small. |

In CloudEvents itself, *id*, *source*, *type* and *specversion* (always “1.0”) are required, and *time* is optional. If you adopt the standard fully, move the payload version into the type name or the *dataschema* attribute.

### 3.1. How Much Data an Event Should Carry

A thin event carries only ids and a link. A fat event carries the whole new state of the resource. Both have a real cost, shown below.

| Style | Carries | Strength | Weakness |
| --- | --- | --- | --- |
| Thin | Ids and a link to the resource | Small, never stale, no sensitive data | Every receiver calls the API back, which adds load |
| Fat | The full new state | No extra call needed | Larger, may leak data, may be outdated on arrival |

A middle path works for most APIs: the ids, the fields that changed and a link. The receiver can act on the change at once and call the API only when it needs more.

### 3.2. Changing an Event Without Breaking Receivers

Once partners parse our events, the event format is a contract like any endpoint. These rules keep it safe to change:

- Adding a field is safe, provided consumers are told from the start to ignore fields they do not know.

- Removing, renaming or redefining a field is a breaking change. Publish a new version and send both versions for a transition period.

- Never reuse an event type name for a different meaning.

- Announce every change in the changelog, as described in [REST API documentation](https://restfulapi.net/rest-api-documentation/).

## 4. Webhooks From Subscription to Delivery

A webhook is the simplest push mechanism to describe and the hardest to run well. Our server makes an outgoing HTTP call to a machine we do not control, which may be slow, down or not who it claims to be. Each step below handles one of those risks.

### 4.1. Letting Customers Register Endpoints

Customers should manage their webhooks through the API, not through support tickets. Four endpoints cover the job, and creating a subscription returns its signing secret:

```text
POST   /webhooks              create a subscription
GET    /webhooks              list subscriptions
DELETE /webhooks/{id}         remove one
POST   /webhooks/{id}/test    send a sample event now

POST /webhooks
{
  "url": "https://partner.example.com/hooks/devices",
  "events": ["device.offline", "device.online"]
}

HTTP/1.1 201 Created
{
  "id": "wh_12",
  "secret": "whsec_2b9d0e...",
  "status": "active"
}
```

Show the secret only once, at creation. Check the URL when it is registered and again before each delivery. It must use https, and it must not resolve to a private, loopback or cloud metadata address. Otherwise our delivery service becomes a tool for reaching our own network, an attack called server-side request forgery (SSRF); the [OWASP SSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html) lists the checks.

### 4.2. Signing Each Delivery

A webhook URL is public, so the receiver needs proof that a message came from us and was not changed on the way. The common answer is an HMAC signature: a short code computed from the message and a shared secret, which nobody can produce without that secret.

The [Standard Webhooks](https://www.standardwebhooks.com/) specification gives this a common shape. The sender puts three headers on each delivery: *webhook-id*, *webhook-timestamp* in Unix seconds, and *webhook-signature*. The signature covers the id, the timestamp and the body joined with dots. It is sent as “v1,” followed by a base64 HMAC-SHA256 value (the one below is a sample):

```text
POST /hooks/devices HTTP/1.1
Host: partner.example.com
Content-Type: application/json
webhook-id: evt_8c1f2a
webhook-timestamp: 1790000000
webhook-signature: v1,K5oZfzN95Z9UVu1EsfQmfVNQhnkZ2pj9o9NDN/H/pI4=

{ "id": "evt_8c1f2a", "type": "device.offline", ... }
```

The signature header may hold several values separated by spaces. That lets us rotate a secret without downtime: we sign with the old and the new key for a while, and the receiver accepts either one. Our [authentication guide](https://restfulapi.net/rest-api-authentication/) explains signed requests in more depth. A verifier for the receiving side looks like this:

```text
// secret = the bytes after "whsec_", base64-decoded
boolean isValid(String id, long timestamp, byte[] body, String header) throws Exception {
    Mac mac = Mac.getInstance("HmacSHA256");
    mac.init(new SecretKeySpec(secret, "HmacSHA256"));
    mac.update((id + "." + timestamp + ".").getBytes(StandardCharsets.UTF_8));
    byte[] expected = mac.doFinal(body);

    for (String part : header.split(" ")) {          // several during key rotation
        if (part.startsWith("v1,")) {
            byte[] given = Base64.getDecoder().decode(part.substring(3));
            if (MessageDigest.isEqual(expected, given)) {   // constant-time compare
                return true;
            }
        }
    }
    return false;
}
```

The snippets in this article are sketches. None of them has been compiled or run on our side, so treat them as a starting point and test them in your own project.

### 4.3. A Receiver That Verifies, Deduplicates and Answers Fast

We usually build both ends, or at least publish sample code for customers. A good receiver does four things in order. It rejects forged or stale messages, skips events it has already seen, answers within a few seconds, and leaves slow work to a queue.

```text
@PostMapping("/webhooks/devices")
ResponseEntity<Void> receive(@RequestBody byte[] raw,
                             @RequestHeader("webhook-id") String id,
                             @RequestHeader("webhook-timestamp") long timestamp,
                             @RequestHeader("webhook-signature") String signature) throws Exception {
    long age = Math.abs(Instant.now().getEpochSecond() - timestamp);
    if (age > 300 || !verifier.isValid(id, timestamp, raw, signature)) {
        return ResponseEntity.status(401).build();    // forged, altered or replayed
    }
    if (!seen.addIfNew(id)) {
        return ResponseEntity.ok().build();           // duplicate, already handled
    }
    queue.send(parse(raw));                           // do the real work later
    return ResponseEntity.accepted().build();
}
```

The 300-second window blocks replays, where an attacker captures a valid message and sends it again later. Answering with HTTP 202 before the real work runs keeps the sender’s timeout from firing on slow processing.

### 4.4. Retry Schedule and Response Handling

Customer servers go down, deploy new versions and time out, so delivery must expect failure. Any HTTP 2xx answer counts as success. Timeouts and server errors count as temporary failures. We retry them with growing waits plus some random jitter, so retries for many customers do not land at the same moment.

![Flow chart of webhook delivery: save the event, send a signed POST, mark delivered on 2xx, otherwise retry with backoff, then move to a dead letter queue and alert](../images/cc33d9c24c-rest-api-webhook-retries.png)

Save first, then send; a failed delivery waits longer each time and ends in the dead-letter queue, never in silence.

The schedule below is one example that covers about two and a half hours. The Standard Webhooks example schedule spreads ten attempts over roughly three days, which survives a weekend outage on the receiver’s side.

| Attempt | Wait before it |
| --- | --- |
| 1 | None, send at once |
| 2 | 1 minute |
| 3 | 5 minutes |
| 4 | 30 minutes |
| 5 | 2 hours |
| After the last | Move to the dead-letter queue, alert, and show it in the customer’s delivery log |

The receiver’s answer decides the next step. Do not follow redirects: an HTTP 3xx answer means the customer should update the registered URL.

| Receiver answers | What the sender does |
| --- | --- |
| HTTP 2xx | Mark the delivery as done |
| HTTP 429, HTTP 502, HTTP 503, HTTP 504 or a timeout | Retry later and slow down; honor *Retry-After* when present |
| HTTP 410 | Disable the subscription, because the receiver says it no longer exists |
| Any other answer, including HTTP 3xx | Count a failure and keep following the schedule |

Give each delivery a timeout; Standard Webhooks suggests 15 to 30 seconds. When a subscription keeps failing for days, disable it and email the owner instead of retrying forever. Offer a resend button in the dashboard, or an endpoint such as *POST /webhooks/{id}/deliveries/{deliveryId}/resend*.

### 4.5. Duplicates and Out-of-Order Arrival

Reliable delivery means at least once, and at least once means duplicates. The receiver handles an event, its answer is lost on the network, and we send the event again. Two rules follow from that.

- Receivers must be idempotent: store each event id and skip ids already handled. The same idea for requests appears in [idempotency keys in REST APIs](https://restfulapi.net/idempotency-keys-in-rest-apis/).

- We should not promise strict order. A retried old event can arrive after a newer one, so include the event time or a sequence number, and let receivers read the current state with GET when order matters.

### 4.6. A Catch-Up Endpoint for Missed Events

A receiver that was offline for hours needs a way to recover without asking support. A list endpoint such as *GET /events?since=evt_8c1f2a* returns everything after a given event. It also serves customers who prefer to pull, and it is the fallback when someone stops trusting their webhook pipeline.

## 5. Streaming to Browsers With Server-Sent Events

Server-sent events send text from server to browser over an ordinary HTTP response that stays open. The response has the media type *text/event-stream*, and each event is a few lines of text. If the connection drops, the browser reconnects by itself and sends the last id it saw in the *Last-Event-ID* header, so the server can resume. The format is part of the [HTML standard](https://html.spec.whatwg.org/multipage/server-sent-events.html).

```text
HTTP/1.1 200 OK
Content-Type: text/event-stream
Cache-Control: no-store

id: evt_8c1f2a
event: device.offline
data: {"deviceId":"dev_7f3a"}

: heartbeat
```

The line starting with a colon is a comment that the browser ignores; we send it as a heartbeat. In Spring, [SseEmitter](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/mvc/method/annotation/SseEmitter.html) manages the open response:

```text
private final List<SseEmitter> subscribers = new CopyOnWriteArrayList<>();

@GetMapping(path = "/devices/events", produces = MediaType.TEXT_EVENT_STREAM_VALUE)
SseEmitter events() {
    SseEmitter emitter = new SseEmitter(0L);   // 0 = no server-side timeout
    subscribers.add(emitter);
    emitter.onCompletion(() -> subscribers.remove(emitter));
    emitter.onTimeout(() -> subscribers.remove(emitter));
    emitter.onError(ex -> subscribers.remove(emitter));
    return emitter;
}

void publish(Event e) {
    for (SseEmitter s : subscribers) {
        try {
            s.send(SseEmitter.event().id(e.id()).name(e.type()).data(e));
        } catch (IOException ex) {
            subscribers.remove(s);
        }
    }
}
```

On the browser side, the built-in *EventSource* object opens the stream and calls a function for each named event:

```text
const source = new EventSource("https://api.example.com/devices/events");
source.addEventListener("device.offline", e => {
  console.log(JSON.parse(e.data));
});
```

Most SSE problems in production come from the network path, not the code. Check these points before going live:

- *EventSource* cannot set an *Authorization* header. Use a cookie, a short-lived token in the URL, or a fetch-based client library.

- Send a heartbeat comment every 15 to 30 seconds, so proxies do not close an idle connection.

- Turn off response buffering in proxies, for example *proxy_buffering off* in Nginx; otherwise events arrive in clumps.

- Serve the stream over HTTP/2. Over HTTP/1.1, browsers allow only six open connections per domain across all tabs, as [MDN](https://developer.mozilla.org/en-US/docs/Web/API/EventSource) warns.

- Limit open streams per user and per server, since each one holds memory and a socket.

## 6. WebSockets for Two-Way Traffic

A WebSocket starts as an HTTP request that asks to switch protocols. If the server agrees with HTTP 101, the same TCP connection then carries messages in both directions until one side closes it:

```text
GET /devices/control HTTP/1.1
Host: api.example.com
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==
Sec-WebSocket-Version: 13

HTTP/1.1 101 Switching Protocols
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
```

That power has a price. The connection is stateful, so a load balancer must keep it on one server, and a message for a user connected to server A has to reach server A. Teams usually add a shared publish-subscribe channel, such as Redis or a broker, to pass messages between servers. Authentication happens once, during the handshake, so we also need to close connections whose token has expired. We build reconnects, heartbeats with ping and pong frames, and backpressure, which means slowing the sender when a client cannot keep up.

Pick a WebSocket when the browser must send frequent messages back on the same channel, as in chat or live control of a device. When the browser only listens, server-sent events give the same result with far less code.

## 7. Brokers Inside, and the Outbox Pattern

Inside our own system, services often exchange events through a broker such as Kafka or RabbitMQ. Outside customers never connect to it. A delivery service reads from the broker and turns events into webhooks or streams.

A classic bug appears when saving data and publishing the event happen as two separate steps. If the database commit succeeds and the publish fails, the device changes but nobody hears about it. The [transactional outbox pattern](https://microservices.io/patterns/data/transactional-outbox.html) closes that gap:

1. In one database transaction, save the change and insert the event into an *outbox* table.

2. A separate process reads unsent rows from the outbox and publishes them.

3. The process marks a row as sent only after the broker or the webhook service confirms it.

If the publisher crashes between publishing and marking, the event goes out twice. That is one more reason every consumer must be idempotent.

## 8. Describing Events With AsyncAPI 3.1

Partners need to know which events exist and what each one contains, in the same way they need endpoint docs. [AsyncAPI](https://www.asyncapi.com/) plays the role for messages that OpenAPI plays for HTTP endpoints. The current version is 3.1.0, released in January 2026. It is a non-breaking update, so a 3.0 file upgrades by changing its version line ([release notes](https://www.asyncapi.com/blog/release-notes-3.1.0)).

```text
asyncapi: 3.1.0
info:
  title: Device events
  version: 1.0.0
channels:
  deviceOffline:
    address: device.offline
    messages:
      deviceOffline:
        payload:
          type: object
          properties:
            deviceId:
              type: string
            lastSeen:
              type: string
              format: date-time
operations:
  sendDeviceOffline:
    action: send
    channel:
      $ref: '#/channels/deviceOffline'
```

The *channels* block describes where messages flow and what they look like. The *operations* block says what our application does there, in this case sending. Next to the file, the docs should explain when each event fires and show an example payload. They should also state the payload version, the signature headers, the retry schedule and how to trigger a test delivery.

## 9. Threats to Event Delivery and Their Defenses

Push channels open attack paths that a plain REST API does not have, because our server now calls out and keeps connections open. Each row names a risk and the defense that stops it.

| Risk | Defense |
| --- | --- |
| Forged webhooks | Sign every delivery and verify with a constant-time comparison |
| Replay of a captured message | Reject old timestamps and remember event ids |
| SSRF through the delivery service | Allow only https URLs and block private, loopback and metadata addresses |
| Leaked signing secrets | Show the secret once and support rotation with two active keys |
| One user listening to another user’s events | Filter every stream and subscription by the caller’s permissions |
| Sensitive data in payloads | Send ids and links; let the receiver fetch details with authentication |
| Slow receivers tying up our workers | Short timeouts, a queue per subscription and a cap on parallel deliveries |

## 10. Signals That Show Delivery Is Healthy

The delivery pipeline is a system of its own, and a broken one fails silently: no errors reach our API, and customers quietly stop hearing from us. Track these numbers and wire them into alerts, as described in [API monitoring and analytics](https://restfulapi.net/api-monitoring-and-analytics/).

- Delivery success rate, overall and per subscription.

- Time from event creation to successful delivery, at the 95th percentile (the time that 95 out of 100 deliveries beat).

- The number of pending retries and the age of the oldest one.

- The size of the dead-letter queue, with an alert when it grows.

- Subscriptions disabled after repeated failures.

- Open SSE and WebSocket connections per server.

## 11. When Events Go Missing or Arrive Twice

Most event bugs show up as a customer saying “we never got it” or “we got it three times”. These are the usual causes and fixes.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| Receiver rejects valid signatures | It parsed and re-serialized the JSON before verifying, which changes the bytes | Verify the raw body bytes exactly as received |
| Every delivery fails as expired | Clock drift between servers, or the timestamp sent in milliseconds | Sync clocks and send Unix seconds |
| Same event handled several times | Receiver works before answering and times out, so we retry | Answer HTTP 202 first and process from a queue |
| Event saved in the database but never sent | Publishing outside the transaction | Use the outbox pattern from section 7 |
| SSE events arrive in bursts | A proxy buffers the response | Turn off buffering for the stream path |
| Browser stream stops after a few tabs | Six-connection limit on HTTP/1.1 | Serve over HTTP/2 or share one stream across tabs |

## 12. Testing Webhooks and Streams

Event code needs tests for failure, not only for the happy path, because failure is where the design choices matter. Build these checks into the test suite:

- A test endpoint that sends a sample event to the customer’s URL on demand.

- A fake receiver that returns HTTP 500, one that times out and one that returns HTTP 410, to check retries and disabling.

- The same event delivered twice, to confirm idempotency.

- A wrong signature and an old timestamp, both of which must be rejected.

- A contract check that every payload matches its AsyncAPI schema.

- An SSE stream where the server is restarted, to confirm the browser reconnects and resumes from the last id.

## 13. Offline Alerts for the Device API, Rebuilt

Applied to the device API from section 1, these steps change every part of the offline alert flow. The before column is the polling design; the after column uses the techniques in this guide.

| Area | Polling design | Event design |
| --- | --- | --- |
| Offline detection | 4,000 status calls per second, up to 5 seconds late | One *device.offline* webhook, sent at the moment of change |
| Subscriptions | Set up by support | *POST /webhooks* with event types and a signing secret |
| Delivery | No retries | Five attempts over about 2.5 hours, then the dead-letter queue |
| Live dashboard | Full page refresh every 10 seconds | Server-sent events with heartbeat and resume |
| Consistency | Data saved but event sometimes missing | Outbox table in the same transaction |
| Docs | None | AsyncAPI 3.1 file, sample payloads and a versioning policy |

## 14. Common Questions About Event-Driven APIs

These questions come up in nearly every design review of an event API.

### 14.1. What Is the Difference Between a Webhook and a WebSocket?

A webhook is a separate HTTP POST from our server to another server, one per event. A WebSocket is one long-lived connection, usually from a browser, that carries messages both ways. Use webhooks for servers and WebSockets for interactive browser features.

### 14.2. Can We Guarantee Exactly-Once Delivery?

Not across a network. We deliver at least once and make receivers idempotent, which gives the same end result as exactly once.

### 14.3. How Long Should Webhook Retries Continue?

Long enough to outlast a normal outage, which for most receivers means several hours to about three days. After that, disable the subscription, notify the owner and keep the events available through the catch-up endpoint.

### 14.4. Do Events Remove the Need for Polling?

No. Keep the GET endpoints and a catch-up list for recovery and for simple clients. Events cut most polling, but they do not replace a readable API.

## 15. Conclusion

Event-driven APIs push changes to clients instead of waiting to be asked. Pick webhooks for other servers, server-sent events for listening browsers, WebSockets for two-way traffic and a broker inside your own system. Sign every webhook, retry failed deliveries, and design events so that a client can handle a duplicate safely.

## 16. References

The standards and reference pages behind this guide are listed here.

- [AsyncAPI specification 3.1.0](https://www.asyncapi.com/docs/reference/specification/v3.1.0)

- [AsyncAPI 3.1.0 release notes](https://www.asyncapi.com/blog/release-notes-3.1.0)

- [CloudEvents](https://cloudevents.io/)

- [Standard Webhooks](https://www.standardwebhooks.com/)

- [HTML Standard: Server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html)

- [MDN: Using server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events)

- [MDN: EventSource](https://developer.mozilla.org/en-US/docs/Web/API/EventSource)

- [MDN: WebSockets API](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API)

- [RFC 6455: The WebSocket Protocol](https://www.rfc-editor.org/rfc/rfc6455.html)

- [OWASP SSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html)

- [Transactional outbox pattern](https://microservices.io/patterns/data/transactional-outbox.html)

- [Spring: SseEmitter](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/mvc/method/annotation/SseEmitter.html)

- [Apache Kafka](https://kafka.apache.org/)

- [RabbitMQ](https://www.rabbitmq.com/)

Happy Learning !!
