<!-- 来源: https://restfulapi.net/handling-file-downloads-in-rest-apis/ | 分类: Tech – How To | 原站标题: REST API File Download: Streaming, Range Requests, Security | 发布: 2026-09-30 | 更新: 2026-10-02 -->

# REST API File Download: Streaming, Range Requests, Security

A file download endpoint is an API operation that returns the bytes of a file, such as a photo, a firmware image or a CSV export, instead of a JSON document. Downloads need their own design because files are often far larger than normal responses. A careless endpoint reads the whole file into memory, starts from zero after every dropped connection, or hands a file to someone who should not have it. The safe approach is to choose a delivery method by file size, describe the file with the right headers, stream the bytes, accept byte ranges so clients can resume, and check permission on every request.

This guide follows one example API that serves three kinds of files. We go through the response headers, resuming with range requests, streaming from Spring, slow exports that run as background jobs, redirects to a CDN, access control and the client code that continues a broken transfer. It ends with curl checks and a table of common download problems.

Two sibling guides cover the neighboring topics. Files that travel the other way, from client to server, belong to [handling file uploads in REST APIs](https://restfulapi.net/handling-file-uploads-in-rest-apis/), and the size problem across a whole API is treated in [handling large payloads in REST APIs](https://restfulapi.net/handling-large-payloads-in-rest-apis/).

## 1. Three Files Our Device API Serves

The sample API in this guide keeps track of smart devices and offers three files for download. Each one stresses the server in a different way, so we use them throughout the article.

- *GET /devices/{id}/photo* returns a small JPEG image of a device. It is a few hundred kilobytes, and people view it in the browser.

- *GET /devices/{id}/firmware* returns a firmware image of about 175 MB. Installers download it on slow site networks, and a damaged copy can break a device.

- *GET /devices/export* returns a CSV file with every device on the account. The server builds it from the database, and for a big customer it can reach gigabytes.

If we serve all three the same way, something breaks. Reading the export into memory crashes the server. Sending the photo through a background job makes a simple page slow. So each file gets the delivery method that fits its size and how it is made.

### 1.1. Words Used for Downloads

Download design has its own vocabulary. Here are the seven terms this guide relies on, each in plain words.

| Term | Plain meaning |
| --- | --- |
| Streaming | Sending a file in small pieces while it is being read, so the server never holds the whole file at once. |
| Range request | A request that names a slice of the file through the *Range* header. |
| Partial content | The answer with HTTP 206 that carries only the bytes the client asked for. |
| *ETag* | A short tag that names one exact version of a file. A new version gets a new tag. |
| Signed URL | A temporary link that carries a signature. It lets the holder fetch one file for a few minutes. |
| CDN | A content delivery network: many servers close to users that cache files and send them quickly. |
| Checksum | A short fingerprint of the file, such as a SHA-256 hash. If one byte changes, the fingerprint changes. |

## 2. Matching the Delivery Method to the File

The cheapest design is the one that keeps big byte streams away from our API servers. API servers are sized for many short requests, and a download that takes ten minutes holds one connection and one worker the whole time. So the bigger or more popular the file, the less of the transfer our own code should handle.

![A chart matching file size to a download tier: direct bytes for small files, streaming for medium, signed CDN URL for large, background export for big jobs](../images/1a7116a2d2-rest-api-download-tiers.png)

The larger or more popular a file is, the less of the transfer our API servers should carry themselves.

The table maps each tier to our device API. The size limits are rough examples, not rules, and your own numbers depend on your servers and users.

| Tier | Typical file | How we serve it | What it costs |
| --- | --- | --- | --- |
| Direct | Under about 10 MB, such as the device photo | Return the bytes from the endpoint | Every view is an API request |
| Streamed | Tens to hundreds of MB, such as firmware | Copy from storage in small buffers, with range support | One connection stays busy for the whole transfer |
| Redirected | Large files, or one file that many people fetch | Check permission, then redirect to a signed CDN URL | An extra hop, and the link must expire |
| Job | Exports built from data on request | Build the file in the background, then hand out a link | The client has to wait and check back |

The firmware file sits between two tiers. While only a few installers fetch it, streaming from the API is fine. Once a release goes out to thousands of sites, the same file is better served by a CDN.

## 3. Describing the File with Response Headers

Headers tell the client what it is receiving before the first byte of the file arrives. Browsers use them to decide between showing and saving, download managers use them to resume, and caches use them to decide whether to keep a copy. This is the response for the firmware image:

```text
HTTP/1.1 200 OK
Content-Type: application/octet-stream
Content-Length: 183500800
Content-Disposition: attachment; filename="thermostat-2.4.1.bin"
Accept-Ranges: bytes
ETag: "9f86d081884c"
Last-Modified: Mon, 28 Sep 2026 08:00:00 GMT
Cache-Control: private, max-age=0
X-Content-Type-Options: nosniff
```

![An annotated download response with seven numbered headers: Content-Type, Content-Length, Content-Disposition, Accept-Ranges, ETag, Cache-Control and X-Content-Type-Options](../images/1b1cdc4355-rest-api-download-response-headers.png)

Each header in a download response answers one question the client has about the file, from its type to who may cache it.

| Header | What it tells the client |
| --- | --- |
| [*Content-Type*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Type) | The real media type, such as *image/jpeg* or *text/csv*. Use *application/octet-stream* only when the type is unknown. |
| [*Content-Length*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Length) | The size in bytes. Clients show a progress bar with it and can tell when a file arrived short. |
| [*Content-Disposition*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Disposition) | Whether to save the file (*attachment*) or show it (*inline*), and which file name to suggest. |
| [*Accept-Ranges*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Accept-Ranges) | The value *bytes* says the client may ask for parts of the file. |
| [*ETag*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/ETag) | The version of the file. Clients send it back when they resume or revalidate. |
| *Last-Modified* | The time of the last change. It is a weaker version check than the *ETag*. |
| [*Cache-Control*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control) | Who may store a copy. Use *private* for files behind a login. |
| [*X-Content-Type-Options*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Content-Type-Options) | The value *nosniff* stops the browser from guessing a different type than the one we sent. |

The file name in *Content-Disposition* is a suggestion. The browser may change it, and it never decides where the file goes on disk. The header is defined in [RFC 6266](https://www.rfc-editor.org/rfc/rfc6266.html).

### 3.1. Showing a File or Saving It

The *attachment* value makes the browser save the file. The *inline* value lets the browser display it, which suits a device photo shown on a page. For anything a user uploaded, prefer *attachment*. A file shown inline runs with our site as its origin, so an uploaded HTML or SVG file could run scripts in the context of our domain. Sending *attachment*, a fixed *Content-Type* and *nosniff* together closes that gap.

### 3.2. File Names with Spaces and Accents

The plain *filename* parameter is only safe for ASCII names. For names with accented letters or other scripts, RFC 6266 adds a second parameter, *filename*, written with a star, that carries the name in UTF-8 with percent encoding. Senders put both, and older clients use the plain one. In Spring, passing a charset makes the builder write the encoded form for us:

```text
Content-Disposition: attachment; filename="Gerate-Liste.csv";
    filename*=UTF-8''Ger%C3%A4te-Liste.csv

// Spring builds both parameters when a charset is given
ContentDisposition.attachment()
    .filename("Ger\u00e4te-Liste.csv", StandardCharsets.UTF_8)
    .build();
```

Never copy a user-supplied name into the header without cleaning it. Quotes, semicolons and line breaks in a name can break the header or add new ones. Store a safe display name when the file is created, and use that.

## 4. Continuing a Broken Download with Byte Ranges

Without range support, a dropped connection at 90 percent means the client downloads the whole file again. A [range request](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests) fixes that: the client asks only for the bytes it is missing. Video players use the same feature to jump to a point in a clip, and download managers use it to fetch several parts in parallel.

![Sequence between client and server: a full GET, a dropped connection, a Range request with If-Range, and a 206 Partial Content reply](../images/eb2d5901a5-rest-api-download-resume.png)

After a dropped connection, the client sends the saved *ETag* and asks only for the bytes it does not have yet.

The request names the first missing byte. The server replies with HTTP 206 and a [*Content-Range*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Range) header that states which bytes follow and how big the whole file is:

```text
GET /files/9 HTTP/1.1
Range: bytes=5000-
If-Range: "9f86d081884c"

HTTP/1.1 206 Partial Content
Content-Range: bytes 5000-9999/10000
Content-Length: 5000
ETag: "9f86d081884c"
```

### 4.1. Range Forms a Client Can Send

Byte positions start at zero, and both ends of a range are included. That is why the first thousand bytes are written as 0 to 999.

| Range value | Bytes requested |
| --- | --- |
| *bytes=0-999* | The first 1,000 bytes. |
| *bytes=5000-* | Everything from byte 5,000 to the end. This is the usual resume request. |
| *bytes=-500* | The last 500 bytes of the file. |
| *bytes=0-99, 200-299* | Two separate parts. The answer uses the *multipart/byteranges* media type. |

Requests for several ranges are rare outside media players. [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html#name-range-requests) lets a server ignore the *Range* header and send the full file with HTTP 200, so we do not need to build multipart answers unless a client needs them.

### 4.2. When the File Changed Between Attempts

Resuming has one quiet way to fail. A client fetches half of firmware 2.4.1, the connection drops, and we publish a fix under the same URL. If the client now asks for the second half, it joins the start of the old file to the end of the new one. Every byte arrived, but the result is broken.

The [*If-Range*](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/If-Range) header prevents this. The client sends the *ETag* it saved earlier. If the tag still matches, the server sends the requested part with HTTP 206. If it does not match, the server ignores the range and sends the whole new file with HTTP 200, and the client starts over.

A range that starts past the end of the file gets [HTTP 416](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/416) (Range Not Satisfiable). The *Content-Range* header in that answer gives the real size, so the client can work out what went wrong:

```text
HTTP/1.1 416 Range Not Satisfiable
Content-Range: bytes */10000
```

## 5. Sending Bytes from Spring Without Filling Memory

Reading a file into a byte array before sending it is the most common download bug. It works in testing with small files. In production, a few parallel downloads of a large file can use up the memory of the server. Streaming copies a small buffer at a time, so memory use stays flat whatever the file size. The Spring snippets below are sketches that we have not executed, so try them against a test copy of your own API before you rely on them.

### 5.1. Stored Files as a Resource

When the file already exists on disk or in storage, return it as a Spring *Resource* inside a *ResponseEntity*. Spring MVC then streams it, reads the *Range* header and sends HTTP 206 with the right *Content-Range* for us:

```text
@GetMapping("/devices/{id}/firmware")
ResponseEntity<Resource> firmware(@PathVariable String id) throws IOException {
    Resource file = storage.load(id);
    return ResponseEntity.ok()
        .contentType(MediaType.APPLICATION_OCTET_STREAM)
        .contentLength(file.contentLength())
        .eTag("\"" + checksum(id) + "\"")
        .header(HttpHeaders.CONTENT_DISPOSITION,
            ContentDisposition.attachment().filename("thermostat-2.4.1.bin").build().toString())
        .body(file);
}
```

Frameworks differ in how they treat *If-Range*, so run the test from section 11 against your own endpoint. If the server sends a part of a file whose *ETag* no longer matches, resumed downloads can be silently corrupted.

### 5.2. A Generated CSV with StreamingResponseBody

The device export has no file to read from. Its rows come from a database query while we write them. [*StreamingResponseBody*](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/mvc/method/annotation/StreamingResponseBody.html) gives us the output stream, and Spring runs our code on a separate thread so the request thread is freed:

```text
@GetMapping("/devices/export")
ResponseEntity<StreamingResponseBody> export() {
    StreamingResponseBody body = out -> {
        Writer w = new BufferedWriter(new OutputStreamWriter(out, StandardCharsets.UTF_8));
        w.write("id,name,type\n");
        try (Stream<Device> devices = repo.streamAll()) {
            devices.forEach(d -> writeRow(w, d));
        }
        w.flush();
    };
    return ResponseEntity.ok()
        .contentType(new MediaType("text", "csv"))
        .header(HttpHeaders.CONTENT_DISPOSITION,
            ContentDisposition.attachment().filename("devices.csv").build().toString())
        .body(body);
}
```

The query has to stream as well. A repository method that returns a *List* loads every row first and undoes the benefit. Use a *Stream* backed by a database cursor, and keep the transaction open while it is read.

### 5.3. Why a Half-Sent Stream Is Hard to Spot

A generated stream has three weak points. It has no *Content-Length*, because nobody knows the final size yet, so clients cannot show a percentage. It cannot be resumed with a range, because the server cannot restart a query in the middle. And when the database breaks off in the middle, the status line with HTTP 200 has already gone out.

In that last case, many clients notice that the transfer ended early and report an error. Some scripts and tools save whatever arrived and carry on. The customer then imports half an export and believes it is complete. That risk is the main reason to move large exports into jobs.

## 6. Turning Slow Exports into Jobs

An export that takes more than a few seconds should not live inside one HTTP request. Instead, the client starts a job, the server builds the file in the background and stores it, and the client downloads the finished file. The download is then an ordinary stored file with a size, a checksum and range support. The pattern is described in [REST API design for long-running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/).

```text
POST /devices/exports
HTTP/1.1 202 Accepted
Location: /devices/exports/ex_5

GET /devices/exports/ex_5
{
  "id": "ex_5",
  "status": "ready",
  "size": 1873204224,
  "sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "downloadUrl": "https://files.example.com/exports/ex_5?signature=...",
  "expiresAt": "2026-10-01T02:14:07Z"
}
```

The POST call returns HTTP 202 (Accepted) together with a *Location* header that points to the job. When the status says the file is ready, the response carries everything the client needs to fetch and check it. A few choices make these exports pleasant to use:

- Pick a format that can be read line by line, such as CSV or newline-delimited JSON with one record per line.

- Compress large text exports with gzip, as described in [REST resource compression](https://restfulapi.net/rest-resource-compression/).

- Include the byte count and a SHA-256 hash, so the client can prove that its copy is complete.

- Delete the file after a fixed period, for example 24 hours, and show the expiry time in the response.

- Offer a callback when the export is ready, so clients do not have to poll the status again and again.

## 7. Handing Big Files to a CDN Through a Redirect

For large or popular files, the best API is one that does not carry the bytes at all. The API checks who is asking, and object storage or a CDN does the heavy lifting. Our servers stay free for short requests, and users get the file from a server near them.

1. The client calls *GET /devices/{id}/firmware* with its access token.

2. The API checks that this user may have this file. It then answers with HTTP 302 (Found) and a *Location* header that holds a signed URL valid for a few minutes.

3. The client follows the redirect and downloads from the CDN, which handles ranges and caching on its own.

The signed URL works like a password for one file, so treat it with the same care. Keep its lifetime short, and leave its query string out of access logs and analytics tools. Do not put such links on public pages.

One detail surprises many developers. When curl follows a redirect to a different host, it does not forward the *Authorization* header, and browsers behave similarly. That is correct, because the storage service should not see our token. The signed URL has to carry all the permission by itself.

## 8. Who May Download What

A download link feels private, but links travel. They end up in chat messages, browser history and support tickets. So the server has to check permission each time a file is requested, not only when the link is first shown. The table lists the usual holes and how we close them.

| Risk | How we close it |
| --- | --- |
| A signed-in user changes the id in the URL and gets a file from another account. | Check ownership on every request. Answer HTTP 404 so the file is not revealed to exist. |
| Ids such as 1, 2, 3 can be guessed. | Use random ids, and still check permission, because a random id is not a lock. |
| A file path is built from user input, as in *../../etc/passwd*. | Look up the file by id in the database, and keep real paths on the server only. |
| An uploaded file opens as a page and runs scripts. | Send *attachment*, a fixed *Content-Type* and *nosniff*. |
| Scrapers pull large files over and over. | Limit downloads per client with [API throttling](https://restfulapi.net/rest-api-throttling/) and cap parallel transfers. |
| Nobody can tell who took a sensitive file. | Write download events to the audit trail, as shown in [logging and auditing](https://restfulapi.net/logging-and-auditing-in-rest-apis/). |

Our [REST API security essentials](https://restfulapi.net/security-essentials/) page covers tokens and transport security, which apply to downloads as much as to any other endpoint.

## 9. Skipping Downloads the Client Already Has

The fastest download is the one that never happens. When a client already holds the current version, it sends the saved *ETag* in the *If-None-Match* header. When the version still matches, the server replies with [HTTP 304](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/304) (Not Modified) with no body, and the client keeps its copy.

Files whose URL contains a version, such as *thermostat-2.4.1.bin*, never change their content. For those we can send a long *max-age* together with the *immutable* directive, so browsers do not even ask again. Files behind a login still need *private*, so shared caches do not keep a copy. Our [caching guide](https://restfulapi.net/caching/) explains these directives in more depth.

## 10. Resume Logic on the Client

Range support on the server helps only if clients use it. The client logic is short, but the order of the checks matters, and the final checksum is what proves the file is whole:

```text
offset = size of the partial file on disk
send GET with Range: bytes=offset- and If-Range: savedEtag

if status is 206: append the bytes to the file
if status is 200: the file changed, delete the partial file and start again
if status is 416: the file is already complete, so verify the checksum

after the last byte: compare SHA-256 with the expected checksum
on network errors: wait with backoff, then repeat
```

Command-line tools already know this routine. The [curl](https://curl.se/docs/manpage.html) option *-C –* reads the size of the partial file and asks the server for the rest, as in *curl -C – -O* followed by the URL.

### 10.1. Browser Downloads That Need a Token

A plain link in a web page cannot add an *Authorization* header. Two designs work around that. In the first, JavaScript fetches the file with the token, turns the answer into a Blob and offers it through [URL.createObjectURL()](https://developer.mozilla.org/en-US/docs/Web/API/URL/createObjectURL_static). This keeps the whole file in browser memory, so it suits small files only.

In the second, the page calls the API with the token and gets back a short-lived signed URL, then opens that URL. The browser does the download itself, with progress, resuming and a normal save dialog. For anything larger than a few megabytes, the second design is the better choice.

## 11. Checking Download Endpoints with curl

A handful of curl calls show whether an endpoint behaves well. The first asks only for the headers, and the second asks for the first 100 bytes:

```text
# headers only
curl -I https://api.example.com/devices/dev_7f3a/firmware -H "Authorization: Bearer $TOKEN"

# first 100 bytes
curl -i -H "Range: bytes=0-99" https://api.example.com/devices/dev_7f3a/firmware \
  -H "Authorization: Bearer $TOKEN"
```

Each of these checks should give the stated result. They make good cases for an automated suite, as shown in our [REST API testing](https://restfulapi.net/rest-api-testing/) guide.

- The headers include *Accept-Ranges: bytes*, an *ETag* and a *Content-Length*.

- The 100-byte request returns HTTP 206 with *Content-Range: bytes 0-99/* followed by the full size.

- A range that starts past the end returns HTTP 416.

- A range sent with an outdated *If-Range* value returns the full file with HTTP 200.

- A file id from another account returns HTTP 404 or HTTP 403, never the file.

- A large download stopped halfway and resumed with *curl -C –* ends with the expected checksum.

- The first byte of a large file arrives at once, not after the server has read the whole file.

## 12. Download Problems and Their Causes

Most download bugs show the same symptoms in every stack. When something goes wrong, start with the likely cause in this table.

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| Downloads stop at the same point every time. | A proxy or load balancer closes connections after a fixed time. | Raise that timeout for download routes, or redirect to a CDN. |
| Memory jumps during each download. | The code reads the file into a byte array, or the query loads every row. | Return a *Resource* or a stream, and stream the query with a cursor. |
| A resumed file is corrupt although its size is right. | The file changed and *If-Range* was not checked. | Send and check the *ETag*, and verify the checksum at the end. |
| The browser shows the file instead of saving it. | *Content-Disposition* is missing or set to *inline*. | Send *attachment* with a file name. |
| The saved file has a garbled name. | A non-ASCII name was sent only in the plain *filename* parameter. | Add the encoded parameter from section 3.2. |
| There is no progress bar. | The response has no *Content-Length*, which is normal for generated data. | Use an export job so the finished file has a known size. |
| Storage rejects the request after the redirect. | The client expected its token to travel along, or the signed URL expired. | Make the signed URL carry all access, and give it enough lifetime to start. |

## 13. Download Questions Developers Ask

Three questions about downloads come up in almost every API review.

### 13.1. Should a file download use GET or POST?

Use GET. A download reads data without changing it, and GET works with caches, links, range requests and download managers. If the request needs a long list of filters, create an export job with POST and fetch the finished file with GET. Our page on [HTTP methods](https://restfulapi.net/http-methods/) explains why safe requests matter.

### 13.2. Which Content-Type should a file download use?

Use the real media type when you know it, such as *application/pdf* or *text/csv*. That lets clients open the file with the right program. Fall back to *application/octet-stream* for unknown binary data, and add *nosniff* in both cases.

### 13.3. Do small files need range support?

Usually not. For a file of a few hundred kilobytes, starting over costs almost nothing. Range support pays off for large files, slow networks and media that users seek through. Many frameworks offer it for stored files anyway, so there is little reason to turn it off.

## 14. Conclusion

Our device API started with one design for every file and ended with a design per file. The table compares the two.

| Area | Before | After |
| --- | --- | --- |
| Device photo | Bytes returned, sometimes with the wrong type | Correct *Content-Type*, *ETag*, *nosniff* and private caching |
| Firmware image | Whole file read into memory | Streamed with ranges, or redirected to a signed CDN URL |
| Broken transfer | Starts again from zero | Resumes with *Range* and *If-Range* |
| Device export | One long request that may end short without notice | A job with HTTP 202, a checksum and an expiring link |
| Access | Any signed-in user could guess an id | Random ids, a check on every request and an audit event |

Choose the tier by size and popularity, describe each file with honest headers, stream instead of buffering, and let clients resume safely with ranges and *ETag* values. Check permission every time a file is requested, and serve user content as an attachment.

## 15. References

These standards and reference pages define the headers and behavior used in this article.

- [RFC 9110: HTTP Semantics, range requests](https://www.rfc-editor.org/rfc/rfc9110.html#name-range-requests)

- [RFC 6266: Content-Disposition in HTTP](https://www.rfc-editor.org/rfc/rfc6266.html)

- [MDN: HTTP range requests](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests)

- [MDN: If-Range header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/If-Range)

- [MDN: HTTP 206 Partial Content](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/206)

- [MDN: Content-Disposition header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Disposition)

- [Spring: StreamingResponseBody](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/mvc/method/annotation/StreamingResponseBody.html)

- [Spring: ContentDisposition](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/http/ContentDisposition.html)

- [curl manual](https://curl.se/docs/manpage.html)

Happy Learning !!
