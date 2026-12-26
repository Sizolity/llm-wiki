<!-- 来源: https://restfulapi.net/mime-types-cheat-sheet/ | 分类: Resources | 原站标题: Common MIME Types for APIs (Content-Type Cheat Sheet) | 发布: 2026-10-22 | 更新: 2026-10-22 -->

# Common MIME Types for APIs (Content-Type Cheat Sheet)

A MIME type tells an application what kind of content it has received, such as JSON, a PDF or an image. In HTTP, you usually send this information in the `Content-Type` header. For example, `Content-Type: application/json` tells the recipient to interpret the body as JSON.

This cheat sheet covers the formats you are likely to send or receive when working with APIs.

## 1. Which Content-Type Should You Use?

Choose the type that matches the body you are actually sending. Use `application/json` for JSON data, `application/x-www-form-urlencoded` for encoded form fields and `multipart/form-data` for a form containing files. For a known file format, use its specific type, such as `application/pdf`.

[![MIME type reference for API payloads, forms, downloads, images and streaming formats.](../images/ccd226e5ff-common-mime-types-api-cheat-sheet-vector.svg)](https://restfulapi.net/wp-content/uploads/common-mime-types-api-cheat-sheet-vector.svg)

The image groups the common types by their use; the [IANA media-type registry](https://www.iana.org/assignments/media-types/) contains the registered names and their specifications.

A filename is only a hint. Renaming a file from `report.csv` to `report.json` does not turn its contents into JSON, and setting the header does not convert the body. The endpoint’s documentation determines which formats it accepts.

## 2. Content-Type, Accept and Content-Encoding Have Different Jobs

These headers often appear together, but each answers a different question:

| Header | What it tells the recipient | Example |
| --- | --- | --- |
| `Content-Type` | What format is the body in this message? | `application/json` |
| `Accept` | Which response formats does the client prefer? | `application/json` |
| `Content-Encoding` | Which content coding was applied to the body? | `gzip` |
| `Content-Disposition` | Should the content be displayed or offered as an attachment, and with what suggested filename? | `attachment; filename="report.pdf"` |

For example, this request sends JSON and asks for a JSON response:

```http
POST /orders HTTP/1.1
Host: api.example.com
Content-Type: application/json
Accept: application/json

{"sku":"BOOK-7","quantity":2}
```

The request and response do not have to use the same format. You could upload a PDF with `Content-Type: application/pdf` and receive JSON describing the uploaded document. Setting `Accept: application/json` does not tell the server that the uploaded file contains JSON.

If you support several response formats, our guide to [content negotiation](https://restfulapi.net/content-negotiation/) explains how the server chooses among them.

## 3. JSON Bodies, Character Encoding and +json Types

For an ordinary JSON request or response, use:

```http
Content-Type: application/json
```

The body must contain valid JSON. Objects and arrays are common, but JSON also permits values such as strings, numbers and `null`. A JavaScript object literal with unquoted property names is not valid JSON.

For interoperable exchange, encode JSON as UTF-8. The [JSON specification](https://www.rfc-editor.org/rfc/rfc8259.html) defines no `charset` parameter for `application/json`, so you do not need to add `charset=utf-8` to that media type. For text formats that support it, a header such as `text/plain; charset=utf-8` explicitly identifies the character encoding.

### 3.1. What Does +json Mean?

Types such as `application/problem+json` and `application/geo+json` use JSON syntax for a particular purpose. The [structured syntax suffix](https://www.rfc-editor.org/rfc/rfc6839.html) tells a client that a JSON parser can read the syntax. The full media type tells it which rules apply to the parsed data.

For example, a [Problem Details response](https://www.rfc-editor.org/rfc/rfc9457.html) describes an HTTP error:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json

{
  "type": "https://api.example.com/problems/invalid-quantity",
  "title": "Invalid quantity",
  "status": 400,
  "detail": "Quantity must be at least 1."
}
```

Parsing this body successfully does not establish that it is a valid order, GeoJSON document or another JSON-based format. Validate the structure expected for that media type. Frameworks can also differ in which `+json` inputs their configured JSON handlers accept.

### 3.2. Choose the Correct Type for PATCH

Two common JSON-based patch formats look different and perform different operations:

```http
Content-Type: application/json-patch+json

[{"op":"replace","path":"/quantity","value":3}]
```

```http
Content-Type: application/merge-patch+json

{"quantity":3}
```

The first is a list of JSON Patch operations. The second is a JSON Merge Patch document. Use the format accepted by the endpoint; changing the header does not convert one into the other. Our [HTTP PATCH guide](https://restfulapi.net/patch-json-patch-vs-json-merge-patch/) explains the operations and their differences.

## 4. Form Fields and File Uploads

For simple form fields, `application/x-www-form-urlencoded` encodes names and values into a body such as:

```text
name=Ada+Lovelace&team=API
```

Use `multipart/form-data` when the endpoint expects separate parts, often a combination of fields and files. Each part can carry its own headers. A PDF part can have `Content-Type: application/pdf` even though the overall request uses `multipart/form-data`.

### 4.1. Let the Client Generate the Boundary

A multipart request needs a boundary that separates its parts. The boundary value in the header must match the separators in the body, as defined by the [multipart form specification](https://www.rfc-editor.org/rfc/rfc7578.html).

With curl, use `--form` and let it generate the boundary:

```bash
curl --form "description=Quarterly report" \
     --form "file=@report.pdf;type=application/pdf" \
     https://api.example.com/documents
```

The file must exist locally, and the URL is a placeholder for your endpoint. Do not add a bare `Content-Type: multipart/form-data` header to this command. Let curl supply the matching header and body.

The same applies to a browser’s `FormData` object:

```javascript
const form = new FormData();
form.append("description", "Quarterly report");
form.append("file", fileInput.files[0]);

await fetch("/documents", {
  method: "POST",
  body: form
});
```

Here, `fileInput` is a file input element with a selected file. The browser sets the request’s multipart header, including its boundary. For more upload patterns, see [handling file uploads in REST APIs](https://restfulapi.net/handling-file-uploads-in-rest-apis/).

## 5. File Downloads and Compression

When the file format is known, describe that format. A PDF download can use both a specific media type and an attachment filename:

```http
Content-Type: application/pdf
Content-Disposition: attachment; filename="invoice.pdf"
```

Use `application/octet-stream` for generic binary content when a more specific type is unavailable or the endpoint deliberately uses that contract. It is not required just because the response is a download.

For uploads, treat the filename and declared type as untrusted input. Check the file’s contents, permitted formats and size limits before accepting it. A client can label an executable file as an image.

### 5.1. Gzipped JSON Is Still JSON

These headers describe a JSON response compressed for transfer:

```http
Content-Type: application/json
Content-Encoding: gzip
```

The client decompresses the body before parsing the JSON. A downloadable gzip file is a different case and can use `Content-Type: application/gzip`. Keep the file format separate from the content coding applied to it. Our guide to [REST response compression](https://restfulapi.net/rest-resource-compression/) covers compression choices in more detail.

## 6. JSON Arrays, NDJSON and Event Streams

A stream needs a way to mark where one record ends and the next begins. Match the media type to those boundaries:

| Format | Content-Type | How to recognize one complete item | Client handling |
| --- | --- | --- | --- |
| JSON array | `application/json` | One complete JSON document, such as `[{"id":1},{"id":2}]`. | Parse the document, or use a parser that supports incremental array processing. |
| NDJSON | `application/x-ndjson` (widely used convention; confirm the endpoint’s declared type) | Each nonempty line contains a complete JSON value. | Buffer until a complete line arrives, then parse that record. |
| JSON text sequence | `application/json-seq` | Each record starts with the record-separator byte `0x1E` and ends with a line feed, as defined in [RFC 7464](https://www.rfc-editor.org/rfc/rfc7464.html). | Use the sequence’s framing rules, not a plain newline splitter. |
| [Server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html) | `text/event-stream` | Fields such as `event:` and `data:` form an event, separated from the next event by a blank line. | Parse the event framing, then interpret the event data. A JSON value inside `data:` does not make the entire response a JSON document. |

For example, an SSE event carrying JSON looks like this:

```text
event: order.updated
data: {"id":7,"status":"shipped"}
```

An HTTP chunk or a network read is not necessarily one complete record. Your client may receive half a record or several records together. See [streaming LLM responses](https://restfulapi.net/streaming-llm-responses-server-sent-events/) for an API use case where handling those boundaries matters.

## 7. Troubleshoot Content-Type Errors

Start with the status, returned headers and actual response body. A successful connection does not guarantee that the response contains the format your application expected.

| Symptom | What to check |
| --- | --- |
| **415 Unsupported Media Type** | Does the endpoint accept the request’s declared type and content coding? Do the bytes match that declaration? For multipart requests, check the boundary. |
| **406 Not Acceptable** | Does the server support a response format allowed by your `Accept` header? Review the server’s negotiation policy. |
| **JSON parser fails on `<html>`** | Inspect the returned type and body. A login page, proxy or error page may have replaced the expected API response. Do not assume every HTTP 200 body is JSON. |
| **JSON parser fails on an empty body** | Check whether the status is 204 or the request used HEAD. Skip body parsing when the response has no content. |
| **Text is garbled** | Check how the bytes were encoded and decoded. A filename extension cannot correct a character-encoding mismatch. |
| **Each streamed record parses inconsistently** | Check record framing. A network chunk may end in the middle of a JSON value or SSE event. |

An unsupported request format and an unacceptable response format are separate problems. Our guides to [API error handling](https://restfulapi.net/rest-api-error-handling/) and [HTTP 406](https://restfulapi.net/http-status-406-not-acceptable/) explain those decisions. The HTTP rules for responses without content are defined in [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html).

## 8. Conclusion

Use `Content-Type` to describe the body you send, and inspect it before parsing the body you receive. Keep response preferences, compression and download filenames in their own headers. For forms and streams, the boundary between parts or records matters as much as the media-type name.

Keep the reference image handy for choosing a type. When a client fails, compare the declared type with the actual bytes, then check the status, encoding and framing before changing the parser.

Happy Learning!
