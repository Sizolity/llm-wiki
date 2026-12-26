<!-- 来源: https://restfulapi.net/handling-file-uploads-in-rest-apis/ | 分类: Tech – How To | 原站标题: REST API File Upload: Methods, Limits and Validation | 发布: 2026-09-30 | 更新: 2026-09-30 -->

# REST API File Upload: Methods, Limits and Validation

A file upload endpoint lets clients send files, such as photos or PDF documents, to an API. It is one of the riskiest features an API can offer, even though the code is short, because people outside our company put bytes on our servers. Most upload bugs come from trusting what the client says about a file: its name, its type and its size. A safe endpoint picks the upload method by file size, sets size limits that agree with each other, and checks and stores every file before anyone uses it.

This guide picks an upload method by file size, shapes the endpoint and its responses, lines up the size limits, and checks and stores every file safely. When files grow into hundreds of megabytes, our guide to [handling large payloads](https://restfulapi.net/handling-large-payloads-in-rest-apis/) adds streaming and resumable transfers. The way back to the client is covered in [handling file downloads in REST APIs](https://restfulapi.net/handling-file-downloads-in-rest-apis/).

## 1. Two Uploads in Our Device API

Our example API manages smart devices, and it accepts two kinds of files. Users attach a photo to a device, up to 5 MB, together with a short caption. Installers upload a firmware image, the software that runs on the device, of up to 200 MB. The photo is small and arrives from browsers and phones. The firmware is large and must never be damaged on the way.

These two files need different methods, limits and checks. One generic *POST /upload* endpoint for everything would force the strictest rules on the photo and the loosest rules on the firmware. So we design each upload for its own size and risk.

### 1.1. Upload Vocabulary

Upload code uses a handful of words that are rarely explained. Here they are in plain terms.

| Term | Meaning |
| --- | --- |
| Multipart form data | A body format, defined in [RFC 7578](https://www.rfc-editor.org/rfc/rfc7578.html), that carries several parts in one request. A part can hold a file or a plain text field. |
| Boundary | A marker string, chosen by the client, that separates the parts of a multipart body. |
| Magic bytes | The first bytes of a file, which reveal its real type. A JPEG image, for example, starts with FF D8 FF. |
| Web root | The folder that a web server serves to the public. Anything stored there can be opened by URL. |
| Quarantine | A private holding area where files wait until every check has passed. |
| Path traversal | An attack that puts ../ into a file name so the file is written outside the intended folder. |

## 2. Picking an Upload Method

File size and network quality decide most of the choice. A small file can travel with its metadata in one request. A large file is better sent straight to storage, and an unreliable network calls for a transfer that can continue after a break.

![A chart matching file size and network conditions to upload methods: JSON or multipart for small files, multipart or PUT for medium, signed URL for large, resumable for unreliable networks](../images/6a4db416b5-rest-api-upload-methods.png)

The file size picks the method: small files go in the request, large files go straight to storage, and weak networks need resumable transfers.

Each method has a cost as well as a benefit. The table lists both, so we can rule out the ones that do not fit.

| Method | How the file travels | Fits | Costs |
| --- | --- | --- | --- |
| Base64 in JSON | Encoded as text inside a JSON field | Tiny files such as an icon | The body grows by about a third, and the whole file sits in memory. |
| Multipart form | *multipart/form-data* with the file and other fields as parts | Files up to about 100 MB that come with metadata, and browser forms | Framework limits apply, and some frameworks hold parts in memory or temporary files. |
| Direct PUT | The request body is the file, sent with its own *Content-Type* | One file per resource and simple clients | There is no room for extra fields, so metadata goes in the URL or a separate call. |
| Signed URL | The API returns a temporary storage link, and the client uploads there | Large files and high volume | Two steps, and the API must verify the result afterwards. |
| Resumable, such as [tus](https://tus.io/) | The file goes in pieces and can continue after a failure | Very large files on mobile or slow networks | More moving parts on the client and the server. |

For our device API, the decision is quick. The photo uses multipart, because it is small and comes with a caption. The firmware uses a signed URL, because 200 MB should not pass through the API servers. Base64 is not needed at all.

## 3. Shaping the Upload Endpoint

A good upload endpoint looks like any other part of the API. It has a clear URL, a fitting method and predictable responses.

### 3.1. URL and Method

Place the file under the resource that owns it. A photo belongs to a device, so *POST /devices/{id}/photo* tells the reader more than a global *POST /upload*. Use POST when the server creates the stored file and chooses its identifier. Use PUT when the client replaces a file at a known address, such as the one photo of a device. The [HTTP methods guide](https://restfulapi.net/http-methods/) explains this difference in general.

### 3.2. A Multipart Request, Part by Part

A multipart body looks odd the first time we see it. The annotated request shows the pieces: the boundary declared in the header, a text field, the file part and the closing marker.

![An annotated multipart/form-data request showing the boundary, a caption text field, the file part with its client-chosen name and type, and the closing boundary](../images/50adf7a5f7-rest-api-multipart-request-annotated.png)

In a multipart body, each part sits between boundary lines, and the file name and type inside it are only claims from the client.

Nobody writes this format by hand. With curl, the *-F* option builds the whole body, boundary included.

```text
curl -X POST https://api.example.com/devices/dev_7f3a/photo \
  -H "Authorization: Bearer $TOKEN" \
  -F "caption=Front panel after install" \
  -F "file=@front.jpg;type=image/jpeg"
```

In a browser, a [FormData](https://developer.mozilla.org/en-US/docs/Web/API/FormData) object does the same job. A common mistake is to set the *Content-Type* header by hand. The browser then sends the header without the boundary, and the server cannot split the parts. Leave the header out and let the browser fill it in.

```text
const form = new FormData();
form.append("caption", "Front panel after install");
form.append("file", fileInput.files[0]);

// Wrong: the boundary is missing, so the server cannot read the parts
fetch(url, { method: "POST", headers: { "Content-Type": "multipart/form-data" }, body: form });

// Right: the browser sets Content-Type together with the boundary
fetch(url, { method: "POST", headers: { "Authorization": "Bearer " + token }, body: form });
```

### 3.3. What the API Answers

A successful upload returns HTTP 201 (Created) with a *Location* header that points at the stored file. The body repeats what the server found, not what the client claimed.

```text
HTTP/1.1 201 Created
Location: https://api.example.com/devices/dev_7f3a/photo
Content-Type: application/json

{
  "url": "https://api.example.com/devices/dev_7f3a/photo",
  "contentType": "image/jpeg",
  "size": 184233,
  "caption": "Front panel after install"
}
```

Failures need status codes that tell the client what to change. These are the ones an upload endpoint uses most.

| Status | When it fits |
| --- | --- |
| HTTP 201 (Created) | The file was accepted and stored. |
| [HTTP 202 (Accepted)](https://restfulapi.net/http-status-202-accepted/) | The file arrived, but scanning or processing is still running. Section 7 shows this flow. |
| HTTP 400 (Bad Request) | The multipart body is broken, or the file part is missing. |
| HTTP 401 or HTTP 403 | The caller is not logged in, or may not upload to this device. |
| HTTP 404 (Not Found) | The device does not exist. |
| HTTP 409 (Conflict) | The same file already exists and duplicates are not allowed. |
| [HTTP 413 (Content Too Large)](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/413) | The file is bigger than the limit. |
| [HTTP 415 (Unsupported Media Type)](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/415) | The file type is not on the allow-list. |
| HTTP 422 (Unprocessable Content) | The type is allowed, but the content is broken, such as a corrupt image. |
| HTTP 429 (Too Many Requests) | The client uploads too often. |
| [HTTP 507 (Insufficient Storage)](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/507) | Our own storage is full. This one should page someone. |

Use the error format from our [error handling guide](https://restfulapi.net/rest-api-error-handling/) and put the numbers in the message. For example: “The file is 7.2 MB, and the limit for photos is 5 MB.” A client developer can act on that sentence without opening the documentation.

### 3.4. Describing the Upload in OpenAPI

Client generators and API portals read the upload rules from the API description. In [OpenAPI](https://spec.openapis.org/oas/latest.html), a multipart request lists each part as a property, and the *encoding* section names the allowed file types. Writing the limits into the description puts them where client developers look first.

```text
paths:
  /devices/{id}/photo:
    post:
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              required: [file]
              properties:
                file:
                  type: string
                  contentMediaType: application/octet-stream
                  description: JPEG or PNG image, at most 5 MB.
                caption:
                  type: string
                  maxLength: 200
            encoding:
              file:
                contentType: image/jpeg, image/png
      responses:
        "201":
          description: Photo stored.
        "413":
          description: The file is larger than 5 MB.
```

This style follows OpenAPI 3.1 and later. Older OpenAPI 3.0 files describe the file as *type: string* with *format: binary* instead.

## 4. Making the Size Limits Agree

Between the internet and our controller sit a CDN or load balancer, a reverse proxy, the servlet container (the server that runs Java web code, such as Tomcat) and the framework. Each one may refuse a large body, and the smallest limit wins. When that smallest limit lives in the proxy, the client gets a proxy error page in HTML instead of our JSON error.

| Layer | Setting | Default to watch for |
| --- | --- | --- |
| Nginx | *client_max_body_size* | 1 MB |
| Spring Boot | *spring.servlet.multipart.max-file-size* and *max-request-size* | 1 MB per file and 10 MB per request |
| Tomcat inside Spring Boot | *server.tomcat.max-swallow-size* | 2 MB of a rejected body is still read before the connection closes |
| Load balancer or CDN | Maximum body size and idle timeout | Depends on the provider, so check its documentation. |
| Our own code | An explicit size check per endpoint | None until we add one |

For the 5 MB photo, the settings below keep the layers in step. The proxy allows a little more than the application, so our code answers most oversized uploads with its own clear message. Both defaults are listed in the [Spring Boot properties reference](https://docs.spring.io/spring-boot/appendix/application-properties/index.html) and the [Nginx core module](https://nginx.org/en/docs/http/ngx_http_core_module.html#client_max_body_size).

```text
# Nginx
client_max_body_size 6m;

# Spring Boot application.properties
spring.servlet.multipart.max-file-size=5MB
spring.servlet.multipart.max-request-size=6MB
```

Spring Boot writes uploaded parts to temporary files on disk by default, because *spring.servlet.multipart.file-size-threshold* is 0 bytes. Memory stays low, but the temporary folder needs free space, and a full disk shows up as failed uploads. Write each limit into the API documentation, per endpoint, so clients can check a file before sending it.

### 4.1. Slow Uploads and Timeouts

A size limit is only half the story. A 5 MB photo over a weak mobile link can take a minute, and a proxy that waits 30 seconds will cut it off. Base the timeout on the slowest connection you want to support. As an example, a base of 30 seconds plus 2 seconds per megabyte gives a 5 MB photo 40 seconds. Set the timeout in the proxy and in the client app, and keep it consistent with the size limit.

## 5. Checking the File Before Trusting It

Everything about an uploaded file comes from the client: the name, the declared type, the size header and the content itself. Our job is to replace each claim with something we checked. The pipeline in the image does that in a fixed order, cheapest checks first.

![A five step upload pipeline: check login and size, check type by content, store with a random name outside the web root, scan for malware, then publish](../images/74e231b39b-rest-api-upload-pipeline.png)

Run the cheap checks first and publish a file only after it has passed every step, including the malware scan.

Each step blocks a different attack. Following the order matters, because a file must never become visible before the last check.

1. Check the login and the right to upload to this device before reading the body.

2. Enforce the size while reading, not only from the *Content-Length* header, which a client can fake.

3. Compare the declared *Content-Type* and the extension with an allow-list, then confirm the real type from the magic bytes.

4. Throw away the client file name. Generate a random name, and keep the original only as cleaned text metadata.

5. Store the file outside the web root or in object storage, so the web server can never run it as a script.

6. Re-encode images with an image library. This removes embedded metadata and anything hidden inside the picture.

7. Do not unpack uploaded archives automatically. A tiny ZIP file can expand to many gigabytes.

8. Scan the file for malware in quarantine, and publish it only when the scan is clean.

The [OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html) explains each defense in more depth.

### 5.1. Wrong and Right Ways to Store the File

The most common upload bug fits in one line. The code below saves the file under the name the client sent, inside a folder the web server publishes.

```text
// Wrong: a name like "../../app/config.yml" escapes the folder,
// and "shell.jsp" lands where the web server may run it
Files.copy(file.getInputStream(), webFolder.resolve(file.getOriginalFilename()));
```

The safe version checks the size and the real type, invents its own name and writes to a private folder. The exception classes are our own, and an error handler maps them to HTTP 413 and HTTP 415.

```text
@PostMapping(path = "/devices/{id}/photo", consumes = MediaType.MULTIPART_FORM_DATA_VALUE)
ResponseEntity<Void> upload(@PathVariable String id,
                            @RequestParam("file") MultipartFile file) throws IOException {
    if (file.isEmpty() || file.getSize() > 5 * 1024 * 1024) {
        throw new PayloadTooLargeException();
    }
    byte[] head;
    try (InputStream in = file.getInputStream()) {
        head = in.readNBytes(8);
    }
    String type = detectType(head);   // "image/jpeg", "image/png" or null
    if (type == null) {
        throw new UnsupportedTypeException();
    }
    String storedName = UUID.randomUUID() + (type.equals("image/png") ? ".png" : ".jpg");
    Path target = quarantineRoot.resolve(storedName).normalize();
    if (!target.startsWith(quarantineRoot)) {
        throw new IllegalStateException("bad path");
    }
    try (InputStream in = file.getInputStream()) {
        Files.copy(in, target);
    }
    return ResponseEntity.created(URI.create("/devices/" + id + "/photo")).build();
}

static String detectType(byte[] h) {
    if (h.length >= 3 && (h[0] & 0xFF) == 0xFF && (h[1] & 0xFF) == 0xD8 && (h[2] & 0xFF) == 0xFF) {
        return "image/jpeg";
    }
    if (h.length >= 4 && (h[0] & 0xFF) == 0x89 && h[1] == 'P' && h[2] == 'N' && h[3] == 'G') {
        return "image/png";
    }
    return null;
}
```

The method answers HTTP 201 for brevity. When the malware scan runs later, it should answer HTTP 202 with a status link instead, as section 7 shows. None of the code here was executed while we wrote this guide, so treat it as a sketch and test it in your own setup.

## 6. Firmware Uploads Through Signed URLs

The 200 MB firmware image takes a different road. Instead of sending the bytes through our API, the client uploads them straight to object storage, a file service such as Amazon S3. The API hands out a signed URL, a link that carries a time-limited permission for one upload. Our servers handle only a couple of short JSON requests, while storage moves the heavy bytes.

1. The client requests an upload slot with *POST /devices/dev_7f3a/firmware-uploads*, sending the file name, the size and a SHA-256 checksum, which is a fingerprint of the file content.

2. The API checks the permission and the declared size, then returns a signed URL that expires within minutes. [Presigned URLs in Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html) are one implementation.

3. The client uploads the file to that URL and then calls *POST /firmware-uploads/{id}/complete*. The API compares the stored size and checksum with the declared ones, starts the scan and marks the upload as ready when it passes.

```text
POST /devices/dev_7f3a/firmware-uploads
Content-Type: application/json

{
  "fileName": "thermostat-2.4.1.bin",
  "size": 183500800,
  "sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
}

HTTP/1.1 201 Created
Content-Type: application/json

{
  "id": "up_91",
  "uploadUrl": "https://storage.example.com/firmware/up_91?signature=...",
  "expiresAt": "2026-10-02T02:30:00Z"
}
```

Two extra steps make this design work on real networks. A resumable protocol such as tus lets an interrupted transfer continue from the last stored byte. A lifecycle rule in the storage bucket removes slots that were never completed. The [large payloads guide](https://restfulapi.net/handling-large-payloads-in-rest-apis/) draws both flows and covers streaming for uploads that must pass through the API.

## 7. Scanning and Processing After the Upload

A malware scan, a thumbnail or a firmware signature check can take longer than a client should wait on one open request. So the API stores the file in quarantine, replies with HTTP 202 (Accepted) plus a status link, and finishes the work in the background. The client polls that resource, or our server calls a webhook, a URL the client registered, when the work ends. Our article on [long-running tasks](https://restfulapi.net/rest-api-design-for-long-running-tasks/) describes the pattern in detail.

```text
HTTP/1.1 202 Accepted
Location: /uploads/up_91

GET /uploads/up_91

{
  "id": "up_91",
  "status": "scanning"
}
```

The status resource moves through a few states. Each state tells the client what to do next.

| Status value | Meaning | What the client does |
| --- | --- | --- |
| *uploaded* | The bytes arrived and sit in quarantine. | Waits. |
| *scanning* | The checks are running. | Polls again after a few seconds. |
| *ready* | The file passed every check and is available. | Uses the file. |
| *rejected* | A check failed, and the reason is included. | Shows the reason and stops. |

## 8. Abuse and Security Controls

Validation protects us from bad files. The endpoint itself also needs protection from bad callers, because uploads cost disk space and processing time. The table pairs each risk with its defense.

| Risk | Defense |
| --- | --- |
| Uploads by strangers or by the wrong user | Authenticate every call and check that this user may change this device. See [REST API authentication](https://restfulapi.net/rest-api-authentication/). |
| A flood of uploads | Limit uploads per client, for example 20 per hour, as described in [API throttling](https://restfulapi.net/rest-api-throttling/). |
| A disk that fills up | Set quotas per account, alert on storage use, and delete unfinished uploads after 24 hours. |
| Import from a URL the client supplies, which can be abused to reach internal systems (SSRF) | Allow only listed hosts, block private addresses, and limit size and redirects. |
| Duplicate files after a retry | Accept an *Idempotency-Key* header or compare checksums. See [idempotent REST APIs](https://restfulapi.net/idempotent-rest-apis/). |
| Uploaded files that a browser runs as scripts | Serve them with a fixed *Content-Type*, the *X-Content-Type-Options: nosniff* header and, for downloads, *Content-Disposition: attachment*. |

## 9. When an Upload Fails

Upload errors often come from a layer we did not write. The symptoms below are the ones developers search for most, with the usual cause and a fix.

| Symptom | Usual cause | Fix |
| --- | --- | --- |
| An HTML page with HTTP 413 arrives instead of JSON. | Nginx or the load balancer has a lower limit than the application. | Raise the outer limit slightly above the application limit. |
| Spring rejects files over 1 MB although the code allows more. | *spring.servlet.multipart.max-file-size* still has its 1 MB default. | Set both multipart properties for the largest file you accept. |
| The server says the request has no multipart boundary. | The client set the *Content-Type* header by hand. | Let curl or the browser build the header. |
| The upload ends in a connection reset, with no response. | Tomcat stopped reading an oversized body after *max-swallow-size* and closed the connection. | Reject the body earlier in the proxy, where the client still gets an answer. |
| Large uploads stop after a fixed number of seconds. | A proxy or client timeout is shorter than the transfer. | Raise the timeout for the upload route, or switch to signed URLs. |

## 10. Upload Tests Worth Writing

Upload endpoints need more negative tests than most others, because every check in section 5 can fail on its own. Add these cases to your suite, using the approach from [REST API testing](https://restfulapi.net/rest-api-testing/), and run at least some of them through the real proxy configuration.

- Send an empty file, and a request without a file part.

- Send a file exactly at the limit and one byte over it, and check that the second gets a JSON error with HTTP 413.

- Rename a text file to *photo.jpg* and check that the content check rejects it.

- Use a file name with ../ in it and a file name of 500 characters, then confirm where the file was stored.

- Cancel an upload halfway and check that the partial file is cleaned up.

- Send the same upload twice with one idempotency key and check that only one file exists.

- Upload as a user without permission on the device and expect HTTP 403.

## 11. Upload Questions Developers Ask

Three questions show up in nearly every discussion about API uploads.

### 11.1. Should I use Base64 or multipart for file uploads?

Use multipart for anything bigger than a tiny icon. Base64 turns every 3 bytes into 4 characters, so the body grows by about a third. The whole file also has to sit in memory to build or read the JSON.

### 11.2. Can I trust the Content-Type of an uploaded file?

No, the client sets it. Use it as a quick first filter, then read the first bytes of the file to learn its real type.

### 11.3. Should uploaded files be stored in the database?

Usually not. Keep the bytes in object storage or on disk, and keep the metadata in the database: owner, size, type, checksum and the stored name.

## 12. Conclusion

Choose the method by size: multipart for photos and documents, signed URLs for large files, and a resumable protocol for weak networks. Give every layer the same limit, with the proxy slightly above the application. Check the type by content, store under a name you generated, outside the web root, and publish only after the scan. Report slow processing with HTTP 202 and a status resource, and protect the endpoint with authentication, rate limits and quotas.

## 13. References

The specifications and official pages below support the details in this guide.

- [RFC 7578: Returning Values from Forms, multipart/form-data](https://www.rfc-editor.org/rfc/rfc7578.html).

- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html), which defines the status codes used here.

- [OWASP File Upload Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html).

- [OpenAPI Specification](https://spec.openapis.org/oas/latest.html).

- [Spring Framework: Multipart resolver](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-servlet/multipart.html).

- [Spring Boot: common application properties](https://docs.spring.io/spring-boot/appendix/application-properties/index.html).

- [Nginx: core module](https://nginx.org/en/docs/http/ngx_http_core_module.html).

- [Amazon S3: Presigned URLs](https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html).

- [tus resumable upload protocol](https://tus.io/).

Happy Learning !!
