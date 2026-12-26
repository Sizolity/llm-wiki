<!-- 来源: https://restfulapi.net/handling-large-payloads-in-rest-apis/ | 分类: Guides | 原站标题: Large Payloads in REST APIs: Uploads, Downloads, Streaming | 发布: 2026-09-30 | 更新: 2026-10-01 -->

# Large Payloads in REST APIs: Uploads, Downloads, Streaming

A large payload is a request or response body that is too big to handle as one piece, such as a big file upload, a huge batch of records, or a list that has grown to hundreds of megabytes. Large payloads fill server memory, run into proxy timeouts and slow down every other request on the same server. The fix is the same in both directions: keep normal API calls small, and give big data a path of its own, with matching size limits, compression, streaming and direct uploads to storage.

In this article we set size limits that agree with each other, shrink and stream large responses, move big uploads out of the API servers, and defend against bodies that are large on purpose. File transfers have two detailed companions: [handling file uploads in REST APIs](https://restfulapi.net/handling-file-uploads-in-rest-apis/) and [handling file downloads in REST APIs](https://restfulapi.net/handling-file-downloads-in-rest-apis/). Here we look at the size problem across the whole API.

## 1. When Does a Payload Count as Large?

A *payload* is the body of an HTTP request or response, the data that travels after the headers. HTTP itself sets no maximum size. The real limit comes from the servers, proxies and services on the path, and from the patience of the people waiting.

A rule of thumb helps us get started. A JSON body above about 1 MB deserves a second look. A file above about 10 MB usually needs its own upload or download path instead of a normal endpoint. These numbers are a starting point and not a standard, so adjust them to your own traffic.

### 1.1. What Size Does to a Server

Size hurts in several ways at once, and each way shows up as a different symptom in production.

- Memory runs out first. A server that reads every body completely before working on it can fall over when a few large uploads arrive together.

- Timeouts fire next. Every proxy, load balancer and gateway on the path has its own timeout, and a long transfer can hit any of them.

- Slow clients hold connections. A phone on a weak network can keep one server connection busy for many minutes.

- Failures repeat the whole transfer. If a 2 GB upload breaks near the end and cannot resume, the user starts again from zero.

### 1.2. Terms Used in the Rest of the Article

A few words come up again and again in this topic. The table explains them before we rely on them.

| Term | Meaning |
| --- | --- |
| Buffering | Reading the complete body into memory before doing anything with it. |
| Streaming | Handling the body piece by piece as it arrives or is produced, without holding all of it in memory. |
| [Chunked transfer](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Transfer-Encoding) | An HTTP/1.1 way of sending a body in pieces when its total size is not known in advance. |
| Multipart | A request format, *multipart/form-data*, that packs several parts, such as a file and some form fields, into one body. |
| Signed URL | A temporary link to object storage that allows one upload or download of one object without further credentials. |
| Range request | A request for only part of a resource, made with the *Range* header. It lets a broken download continue. |

## 2. Match the Fix to What Is Growing

The right technique depends on which part is large. A long list of records needs a different answer than a firmware file or a slow processing step. The chart sorts the common cases into four groups.

![A decision chart matching a long list to pagination and streaming, a big upload to signed URLs and chunks, a big download to CDN links and range requests, and slow work to a 202 job](../images/e9815d5e37-rest-api-large-payload-decision-chart.png)

Find out which part is large first, because a long list, a big upload, a big download and slow processing each need a different fix.

When it is not clear where to begin, work through the steps below in order. The first two take minutes and help almost every API. The later ones need design work and pay off as the data grows.

| Step | Change | Effort |
| --- | --- | --- |
| 1 | Set size limits at the gateway, the proxy and the application, and refuse oversized bodies with HTTP 413 | Low |
| 2 | Paginate and filter large collections, and turn on response compression | Low |
| 3 | Read and write large bodies as streams in code | Medium |
| 4 | Send big files through signed URLs and a [CDN](https://developer.mozilla.org/en-US/docs/Glossary/CDN) , a network of servers close to the users, instead of the API servers | Medium |
| 5 | Add resumable uploads and range downloads for unreliable networks | Medium to high |
| 6 | Move slow processing of uploaded data into background jobs | Medium |

## 3. Size Limits Along the Request Path

A limit is the cheapest protection we can add. Without one, the first oversized request finds the weakest component in the system for us.

### 3.1. One Limit for Each Hop

A request from the internet passes several components before our code sees it. Each of them can refuse a large body, and each has its own default. When the limits disagree, the client may get an HTML error page from the proxy instead of a clean JSON error from the API.

So we choose the limits on purpose. The outer layers get a little more room than the application. Then the application answers most oversized requests itself, with a message the client can understand.

| Layer | Example setting | Why it is there |
| --- | --- | --- |
| CDN or API gateway | Maximum request body size | It stops huge bodies before they cost any server time. |
| Reverse proxy | *client_max_body_size* in [Nginx](https://nginx.org/en/docs/http/ngx_http_core_module.html#client_max_body_size), 1 MB by default | It protects the web tier and its memory. |
| Application server | *spring.servlet.multipart.max-request-size* in Spring Boot, 10 MB by default | It is the second line of defense inside the application. |
| Application code | Per-endpoint checks and JSON depth limits | Different endpoints need different limits. |
| Object storage | Maximum size written into the signed upload | It stops a runaway upload at its destination. |

### 3.2. Saying No Early with HTTP 413

The status code for a body that is too big is HTTP 413 (Content Too Large). Older documents call it Payload Too Large, and [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#name-413-content-too-large) gave it the current name. Most clients announce the body size in the *Content-Length* header, so the server can refuse before it reads the body at all.

A bare refusal leaves the client guessing, so send a useful error body with it. The [problem details](https://www.rfc-editor.org/rfc/rfc9457.html) format gives the client a machine-readable type, the limit and a hint about what to do instead.

```text
HTTP/1.1 413 Content Too Large
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/payload-too-large",
  "title": "Payload too large",
  "status": 413,
  "detail": "Request bodies are limited to 1 MB. Use the upload URL flow for larger files.",
  "maxBytes": 1048576
}
```

Two neighbors of HTTP 413 are worth knowing. HTTP 415 (Unsupported Media Type) fits a body in a format the endpoint does not accept. HTTP 408 (Request Timeout) fits a client that takes too long to finish sending. Our [HTTP status codes guide](https://restfulapi.net/http-status-codes/) lists the rest.

Keep in mind that *Content-Length* is only a claim. A client can send a wrong value or leave the header out, so the server must also count bytes while reading, as section 5.1 shows.

### 3.3. Publishing the Limits

A limit that nobody knows about looks like a bug to client developers. Write every limit in the API documentation, per endpoint, and repeat it in the error body, as the *maxBytes* field above does.

## 4. Keeping Responses Small

Responses usually grow by accident. A list endpoint returns every record, records keep arriving, and one day the response is huge. We can push back in four steps: send fewer bytes, compress the rest, avoid sending the same bytes twice, and stream what is truly large.

### 4.1. Fewer Records and Fewer Fields

The cheapest byte is the one we never send. Give every collection a default page size and a maximum, as our [pagination guide](https://restfulapi.net/api-pagination-sorting-filtering/) explains. Add filters so clients ask only for the records they need. A *fields* parameter, often called sparse fieldsets, lets clients pick the properties as well.

```text
GET /devices?status=active&fields=id,name,status&limit=50&after=eyJpZCI6MTQyfQ
```

Clients must follow the link to the next page, which is a small price for a response that stays the same size while the data grows.

### 4.2. Compressing Text Responses

JSON, XML and CSV repeat the same keys and words many times, so they shrink well when compressed. The client lists the encodings it understands in the [Accept-Encoding](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Accept-Encoding) header. The server picks one and names it in [Content-Encoding](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Encoding). Our article on [resource compression](https://restfulapi.net/rest-resource-compression/) covers the details.

```text
GET /devices HTTP/1.1
Accept-Encoding: br, gzip

HTTP/1.1 200 OK
Content-Type: application/json
Content-Encoding: br
Vary: Accept-Encoding
```

Compression costs CPU time on both sides, so we use it where it pays off.

- Compress text formats such as JSON, XML and CSV.

- Skip formats that are already compressed, such as JPEG, MP4 and ZIP. Compressing them again burns CPU and saves almost nothing.

- Skip very small responses. Spring Boot, for example, compresses only responses of at least 2 KB, and it leaves compression off until *server.compression.enabled* is set to true.

- Send *Vary: Accept-Encoding* so that a shared cache never hands a compressed body to a client that cannot read it.

### 4.3. Not Sending the Same Bytes Twice

A large resource that rarely changes, such as a firmware catalog, should not travel on every request. Send an *ETag* header, a version tag for the response, together with *Cache-Control*. On the next request the client returns the tag in *If-None-Match*. If nothing changed, the server answers HTTP 304 (Not Modified) with an empty body. The [caching tutorial](https://restfulapi.net/caching/) shows the full flow.

### 4.4. Streaming a Full Export

Sometimes a client really needs everything, for example a nightly sync of all devices. Building a list of a million objects and then turning it into JSON is the classic way to run out of memory. Streaming writes each record to the response as soon as it comes from the database, so memory use stays flat.

The format matters here. A normal JSON array is awkward for the client, because it is only complete once the closing bracket arrives. [NDJSON](https://jsonlines.org/), short for newline-delimited JSON, puts one JSON object on each line, so the client can work line by line. CSV behaves the same way.

```text
GET /devices/export HTTP/1.1
Accept: application/x-ndjson

HTTP/1.1 200 OK
Content-Type: application/x-ndjson
Transfer-Encoding: chunked

{"id":1,"name":"Sensor A","status":"active"}
{"id":2,"name":"Sensor B","status":"inactive"}
{"id":3,"name":"Gateway C","status":"active"}
```

In Spring MVC, a [StreamingResponseBody](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/mvc/method/annotation/StreamingResponseBody.html) writes to the response on a separate thread and frees the request thread. In the example, the service reads devices in batches and writes each one as a line.

```text
@GetMapping("/devices/export")
public ResponseEntity<StreamingResponseBody> export() {
    StreamingResponseBody body = out -> deviceService.writeAllAsJsonLines(out);
    return ResponseEntity.ok()
            .contentType(MediaType.parseMediaType("application/x-ndjson"))
            .body(body);
}
```

Streaming has a price. Once the first bytes are out, the status code is fixed at HTTP 200. If the database fails halfway, the client receives a cut-off body instead of an error code. Clients should check that the last line is complete, and very long exports are safer as background jobs.

### 4.5. Turning Huge Exports into Jobs

For the largest exports, a background job is often the better design. The client posts an export request and gets HTTP 202 (Accepted) with a link to a job resource. The job writes the file to object storage, and the job resource shows a download link when it finishes. Our guide to [long running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/) explains the pattern, and the [file downloads guide](https://restfulapi.net/handling-file-downloads-in-rest-apis/) shows how to serve the finished file.

## 5. Large Request Bodies

Big requests usually carry files, such as firmware images, device logs or photos. They can also be huge JSON batches, which section 7 covers. For files, the main rule is to stop treating them like normal JSON bodies.

### 5.1. Reading the Body as a Stream

Many frameworks read the whole body into memory before our method runs. That is fine for a 2 KB JSON document. For a firmware image of 500 MB it means the same amount of memory for each request in flight. This version of a firmware endpoint has exactly that problem.

```text
// Wrong for large files: the whole body is loaded into a byte array first
@PutMapping(value = "/firmware/{id}", consumes = "application/octet-stream")
public ResponseEntity<Void> upload(@PathVariable String id, @RequestBody byte[] body) {
    storage.save(id, body);
    return ResponseEntity.noContent().build();
}
```

The streaming version reads the body in 64 KB pieces and writes each piece to storage. It also counts the bytes and stops at the limit, because a client may send more than its *Content-Length* promised.

```text
// Better: copy in small pieces and stop at the limit
@PutMapping(value = "/firmware/{id}", consumes = "application/octet-stream")
public ResponseEntity<Void> upload(@PathVariable String id, InputStream in) throws IOException {
    byte[] buffer = new byte[64 * 1024];
    long total = 0;
    try (OutputStream out = storage.openWriter(id)) {
        int n;
        while ((n = in.read(buffer)) != -1) {
            total += n;
            if (total > MAX_BYTES) {
                throw new PayloadTooLargeException(MAX_BYTES); // mapped to HTTP 413
            }
            out.write(buffer, 0, n);
        }
    } catch (IOException | RuntimeException e) {
        storage.discard(id);   // remove the half-written file
        throw e;
    }
    return ResponseEntity.noContent().build();
}
```

![Two columns comparing a buffered body, whose memory grows with its size and which starts work only after the last byte, with a streamed body, which uses a fixed buffer and stops at the size limit](../images/7d69647749-rest-api-buffered-vs-streamed-body.png)

Streaming keeps memory at the size of one buffer and lets the server stop at the limit, while buffering needs as much memory as the body is large.

Streaming has its own cost. The method must clean up a half-written file when something fails, and it cannot inspect the whole file before storing it. Checks that need the full content, such as a checksum or a malware scan, run after the copy.

### 5.2. Handing Big Files to Object Storage

Even a streaming upload keeps an API server busy for the whole transfer. For files of tens or hundreds of megabytes, a better design keeps the bytes away from the API. The client asks the API for permission. The API answers with a signed URL. The client then sends the file straight to object storage, such as [Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/PresignedUrlUploadObject.html), [Google Cloud Storage](https://cloud.google.com/storage/docs/access-control/signed-urls) or [Azure Blob Storage](https://learn.microsoft.com/en-us/azure/storage/common/storage-sas-overview).

![Sequence diagram: the client asks the API for an upload URL, receives a signed URL, uploads the file directly to object storage, and storage reports completion to the API](../images/40a3a252cb-rest-api-signed-url-upload.png)

With a signed URL, the API handles two small JSON calls and the storage service carries the large file.

```text
POST /devices/models/7/firmware-uploads HTTP/1.1
Content-Type: application/json

{ "fileName": "firmware-2.4.1.bin", "sizeBytes": 1610612736, "sha256": "9f86d081..." }

HTTP/1.1 201 Created
Location: /firmware-uploads/u-123
Content-Type: application/json

{
  "uploadId": "u-123",
  "uploadUrl": "https://storage.example.com/firmware/u-123?signature=...",
  "expiresAt": "2026-10-02T11:00:00Z",
  "maxBytes": 2147483648
}
```

The API only checks permissions, issues the URL and records the upload. A signed URL is a key to your storage, so a few rules keep the pattern safe.

- Keep signed URLs short-lived, for example 15 minutes, and valid for one object and one operation.

- Put the content type and the maximum size into the signature where the storage service supports it.

- Verify the size and the checksum after the upload, because the client controls what it sends.

- Add a lifecycle rule, a storage setting that removes objects automatically, so unfinished uploads disappear after a day or two.

The [upload guide](https://restfulapi.net/handling-file-uploads-in-rest-apis/) walks through this flow one call at a time, including the completion call and the malware scan.

### 5.3. Uploads That Survive a Dropped Connection

A long upload over a mobile network will break sooner or later. A resumable upload splits the file into chunks and lets the client ask how much the server already has. After a failure, the client sends only the missing part.

![A file split into five chunks where the connection fails on chunk four, after which the client asks how much the server has and resumes from chunk four](../images/41190c34be-rest-api-resumable-upload.png)

A resumable upload sends only the missing chunks after a failure, so a dropped connection costs one chunk instead of the whole file.

There are three common ways to get this. Object storage services offer multipart upload. Amazon S3, for example, accepts up to 10,000 parts of 5 MiB to 5 GiB each and suggests multipart upload for objects of 100 MB and more ([S3 limits](https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html)). The open [tus protocol](https://tus.io/protocols/resumable-upload) adds resumable uploads to plain HTTP. The IETF is also working on a standard, [Resumable Uploads for HTTP](https://datatracker.ietf.org/doc/draft-ietf-httpbis-resumable-upload/), which was still a draft (version 12, July 2026) when we checked.

The exchange below uses tus. The client first asks for the stored offset with *HEAD*, then continues with *PATCH* from that point.

```text
HEAD /uploads/u-123 HTTP/1.1
Tus-Resumable: 1.0.0

HTTP/1.1 200 OK
Upload-Offset: 3145728
Upload-Length: 10485760

PATCH /uploads/u-123 HTTP/1.1
Tus-Resumable: 1.0.0
Upload-Offset: 3145728
Content-Type: application/offset+octet-stream
Content-Length: 1048576

(next 1 MB of the file)
```

Resumable uploads add moving parts. The server keeps state for each upload, and something has to delete uploads that never finish. Use them when files are large and networks are unreliable, not for a 2 MB photo.

### 5.4. Checking What Arrived and Working on It Later

A file can arrive damaged even when no error was reported. Ask the client for a SHA-256 checksum, a short fingerprint calculated from the file content, when the upload starts. Compute the checksum of the stored file and reject the file if the two differ. The check is cheap, and it stops a corrupted firmware image before it reaches any device.

Work that follows the upload, such as unpacking, scanning or converting, can take minutes. Do not keep the client waiting on an open connection. Confirm the upload with [HTTP 202 (Accepted)](https://restfulapi.net/http-status-202-accepted/) and a job link, run the work in the background, and let the client poll the job.

## 6. Large Downloads in Short

Downloads mirror uploads, and the [file downloads guide](https://restfulapi.net/handling-file-downloads-in-rest-apis/) covers them in depth. Three points matter most for payload size.

- Support [range requests](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests). The server sends *Accept-Ranges: bytes*, the client asks for the missing part with a *Range* header, and the server answers HTTP 206 (Partial Content). A broken download then continues instead of restarting.

- Let a CDN or object storage serve big files. The API checks the permission and redirects the client to a short-lived signed URL.

- When the API must send a file itself, copy it to the response in small buffers instead of loading it into memory.

## 7. Bulk Requests with Thousands of Items

Large payloads also appear when a client creates or updates many resources in one call. An array of 50,000 devices in one JSON body is risky. One bad record can fail the whole request, and processing may outlast every timeout on the path.

- Cap the batch size, for example at a few hundred items, and document the cap.

- Return a result for each item, so the client knows which records failed and why.

- Move very large imports to a job: accept a file, answer HTTP 202 (Accepted), and report the outcome on the job resource.

- Make retries safe with idempotency keys, as described in [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/), so a retried batch does not create duplicates.

Switching to another API style does not remove the problem either, as our comparison of [REST, GraphQL and gRPC](https://restfulapi.net/rest-vs-graphql-vs-grpc/) shows: big files still belong in object storage.

## 8. Oversized Bodies as an Attack

Large payloads are a cheap way to attack an API. The attacker sends a few requests and makes the server spend memory, CPU and disk. These defenses close the most common gaps, and our [REST API security essentials](https://restfulapi.net/security-essentials/) article covers the wider picture.

- Never read input without a byte limit. Count while streaming and stop when the limit is reached.

- Set read timeouts. Without them, a client that sends one byte per second can hold a connection for hours.

- Limit JSON complexity. Deeply nested objects and very long strings can exhaust a parser, so configure maximum depth and string length in your JSON library.

- Watch out for decompression bombs. A small compressed body can expand to gigabytes, so limit the size after decompression as well as before.

- Check the real file type from its content, not from the file name or the declared *Content-Type*.

- Apply quotas and [rate limits](https://restfulapi.net/rest-api-rate-limit-guidelines/) per client, so one account cannot fill the disk.

## 9. Spring Boot Settings for Body Size

For Java developers, a few properties control most of the limits from section 3. The defaults are small on purpose, so a large upload fails until we raise them. The values below come from the [Spring Boot properties reference](https://docs.spring.io/spring-boot/appendix/application-properties/index.html). If Spring is new to you, start with these [Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/).

All code in this article is meant to show the idea. We have not compiled or run it, so try it in a test project before you rely on it.

```text
# application.properties
# Defaults: max-file-size 1MB, max-request-size 10MB
spring.servlet.multipart.max-file-size=100MB
spring.servlet.multipart.max-request-size=110MB

# How much of a rejected body Tomcat still reads before it closes the connection (default 2MB)
server.tomcat.max-swallow-size=2MB

# Response compression is off by default
server.compression.enabled=true
server.compression.mime-types=application/json,application/x-ndjson,text/csv

# Nginx in front of the application
# client_max_body_size 120m;
```

When a multipart upload is bigger than these limits, Spring raises *MaxUploadSizeExceededException*. Current Spring versions turn it into HTTP 413 with a problem details body, so the client sees a clear error without extra code.

## 10. Troubleshooting Size Problems

Size problems often show up far from their cause. The table pairs common symptoms with the usual reason and a fix.

| Symptom | Likely cause | Fix |
| --- | --- | --- |
| The client gets an HTML page with HTTP 413 instead of JSON. | The reverse proxy limit is lower than the application limit. | Raise the proxy limit a little above the application limit, or configure a JSON error page in the proxy. |
| The Spring limit was raised, but uploads still fail at 1 MB. | A property name is wrong, or Nginx still uses its 1 MB default. | Check the effective limit at every layer, starting from the outside. |
| The client sees a connection reset instead of an error. | Tomcat stopped reading a body larger than *max-swallow-size* and closed the connection. | Reject earlier at the proxy, or raise *server.tomcat.max-swallow-size* with care. |
| Exports fail with HTTP 504 after exactly 60 seconds. | A proxy or load balancer timeout. Nginx *proxy_read_timeout* is 60 seconds by default. | Stream the export so that bytes keep flowing, or turn it into a job. |
| Memory still grows although the code streams. | A request logging filter or another wrapper copies the full body into memory. | Exclude large endpoints from body logging and check every filter on the path. |

## 11. Questions About Payload Size

These questions come up often when an API starts to handle bigger data.

### 11.1. What is the maximum size of a REST API request body?

HTTP sets no maximum. The limit comes from your proxies, servers and frameworks, so you choose it and document it. A common pattern is about 1 MB for JSON bodies and a separate upload path for files.

### 11.2. Should I send files as Base64 inside JSON?

Only for tiny files. Base64 makes the data about a third larger, forces the whole file into memory on both sides, and rules out streaming and resuming. Upload the file on its own and refer to it by URL in the JSON.

## 12. Conclusion

Big data needs its own path, and the normal path needs protection. Set matching limits at every layer and refuse oversized bodies early with HTTP 413. Shrink responses with pagination, filters, compression and caching, and stream the exports that stay large. Read request bodies as streams, send big files through signed URLs, and make long transfers resumable. Start with limits and compression, because they take minutes. Then confirm the design under load with [performance testing](https://restfulapi.net/rest-api-performance-testing/) and watch it with [health monitoring](https://restfulapi.net/rest-api-health-monitoring/).

## 13. References

The standards and official documents behind the facts in this article are listed here.

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html), which defines HTTP 413, range requests and HTTP 206.

- [RFC 9112: HTTP/1.1](https://www.rfc-editor.org/rfc/rfc9112.html), which defines chunked transfer coding.

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html).

- [MDN: HTTP 413 (Content Too Large)](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/413).

- [MDN: HTTP range requests](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests).

- [tus resumable upload protocol](https://tus.io/protocols/resumable-upload).

- [Amazon S3: Uploading objects with presigned URLs](https://docs.aws.amazon.com/AmazonS3/latest/userguide/PresignedUrlUploadObject.html).

- [Nginx: core module, including client_max_body_size](https://nginx.org/en/docs/http/ngx_http_core_module.html).

- [Spring Boot: common application properties](https://docs.spring.io/spring-boot/appendix/application-properties/index.html).

Happy Learning !!
