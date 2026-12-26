<!-- 来源: https://restfulapi.net/curl-cheat-sheet/ | 分类: Resources | 原站标题: curl Cheat Sheet for REST APIs | 发布: 2026-10-22 | 更新: 2026-10-23 -->

# curl Cheat Sheet for REST APIs

The ***curl*** is a command-line tool for transferring data to and from a server. When working with REST APIs, you can use it to send requests, add headers and authentication, upload files, inspect responses and control how a transfer behaves.

This ***curl* cheat sheet** provides a quick review of curl’s HTTP capabilities. The options are grouped by area, with short descriptions and examples you can adapt. It also highlights differences that are easy to miss, such as `-i` versus `-I`, JSON versus form data, and an HTTP error versus a curl exit code.

## 1. curl at a Glance

The basic command is `curl [options] URL`. A URL by itself makes an HTTP GET request and prints the response body. Add options to change the method, send data, authenticate, save output or inspect the transfer.

![curl REST API reference covering fifty options across requests, authentication, files, connections and diagnostics](../images/1c65deb6e0-curl-rest-api-reference.svg)

> **These commands work on Linux and macOS. In Windows PowerShell, use `curl.exe` instead of `curl`. **

Each command’s output appears below it as comments. The version output shown was captured on Windows; your version, TLS backend and supported features may differ.

```bash
curl --version
# curl 8.21.0 (Windows) libcurl/8.21.0 Schannel zlib/1.3.2 WinIDN WinLDAP
# Release-Date: 2026-06-24
# Protocols: dict file ftp ftps gopher gophers http https imap imaps ipfs ipns ldap ldaps mqtt mqtts pop3 pop3s smtp smtps telnet tftp ws wss
# Features: alt-svc AsynchDNS HSTS HTTPS-proxy IDN IPv6 Kerberos Largefile libz SPNEGO SSL SSPI threadsafe Unicode UnixSockets

curl -sS --max-time 15 https://httpbin.org/base64/SGVsbG8sIGN1cmwhCg==
# Hello, curl!

curl -sS --max-time 15 -w 'HTTP status: %{http_code}\n' https://httpbin.org/status/204
# HTTP status: 204
```

In the tables below, replace `URL` with your endpoint and sample filenames with your own files. Commands use Bash-style quoting. In Windows PowerShell, use `curl.exe` and `$env:API_TOKEN` for an environment variable instead of Bash’s `$API_TOKEN`.

## 2. HTTP Methods and Query Parameters

| Capability | Command or option | What it does |
| --- | --- | --- |
| **GET** | `curl URL` | Requests a resource and prints its body. |
| **HEAD** | `curl -I URL` | Sends HEAD to retrieve headers without a response body. |
| **POST JSON** | `curl --json @data.json URL` | Sends a JSON file using POST. |
| **PUT JSON** | `curl -X PUT --json @data.json URL` | Sends a PUT request with the JSON file as its body. |
| **PATCH JSON** | `curl -X PATCH --json @changes.json URL` | Sends a PATCH request; the endpoint must accept ordinary JSON. |
| **DELETE** | `curl -X DELETE URL` | Sends a DELETE request. |
| **OPTIONS** | `curl -X OPTIONS -i URL` | Sends OPTIONS and includes response headers in the output. |
| **Custom method** | `-X METHOD` / `--request METHOD` | Sets the method name; it does not create a body. |
| **Encoded query** | `curl -G --data-urlencode 'q=red shoes' URL` | Encodes a value and sends it in the query string. |
| **Multiple query fields** | `curl -G --data-urlencode 'page=2' --data-urlencode 'limit=10' URL` | Adds several encoded query parameters. |

`-G` is the short form of `--get`. Quote a literal URL containing `&`, for example `curl 'https://api.example.com/products?page=2&limit=10'`, so the shell passes the complete URL to curl. Our [HTTP methods reference](https://restfulapi.net/http-methods/) explains when to use each method.

```bash
curl -sS 'https://httpbin.org/get?q=rest'
# Response excerpt: "args": {"q": "rest"}

curl -sS -X DELETE https://httpbin.org/anything
# Response excerpt: "method": "DELETE"

curl -sS -G --data-urlencode 'q=red shoes' https://httpbin.org/get
# Response excerpt: "args": {"q": "red shoes"}
```

## 3. JSON, Forms and Other Request Bodies

| Option | Example | Body format or behavior |
| --- | --- | --- |
| **`--json`** | `--json '{"name":"Ada"}'` | Sends JSON bytes and sets `Content-Type: application/json` and `Accept: application/json`. |
| **JSON from a file** | `--json @data.json` | Reads the request body from a local file. It does not validate the JSON. |
| **`-d` / `--data`** | `-d 'name=Ada&role=reader'` | Sends form data; selects POST unless another method is chosen. |
| **`--data-urlencode`** | `--data-urlencode 'name=Ada Lovelace'` | URL-encodes a form value. Repeat for more fields. |
| **`--data-raw`** | `--data-raw '@literal-value'` | Treats a leading `@` as text instead of a filename. |
| **`--data-binary`** | `--data-binary @payload.bin` | Sends a file’s bytes without the newline processing used by `--data @file`. Set the appropriate content type. |
| **`-F` / `--form`** | `-F 'file=@report.pdf'` | Creates a multipart form and attaches the file. |
| **Part content type** | `-F 'file=@report.pdf;type=application/pdf'` | Declares the media type of one multipart file part. |
| **Literal form field** | `--form-string 'description=@draft'` | Sends the value literally, without interpreting the leading `@` as a file upload. |
| **Read stdin** | `--data-binary @-` | Reads the body from standard input. |

Let curl generate the multipart boundary. For raw JSON on an older curl version, use `-H 'Content-Type: application/json' --data-binary @data.json`. The [Content-Type cheat sheet](https://restfulapi.net/mime-types-cheat-sheet/) covers the corresponding media types.

```bash
curl -sS --json '{"name":"Ada"}' https://httpbin.org/anything
# Response excerpt: "json": {"name": "Ada"}

curl -sS --data-urlencode 'name=Ada Lovelace' https://httpbin.org/post
# Response excerpt: "form": {"name": "Ada Lovelace"}

curl -sS -F 'title=Quarterly report' https://httpbin.org/post
# Response excerpt: "form": {"title": "Quarterly report"}
```

## 4. Headers and Authentication

| Option or pattern | Example | Purpose |
| --- | --- | --- |
| **`-H` / `--header`** | `-H 'Accept: application/json'` | Adds or replaces a request header. Repeat for multiple headers. |
| **Headers from a file** | `-H @headers.txt` | Reads request headers from a file. Protect it if it contains credentials. |
| **Bearer token** | `-H "Authorization: Bearer $API_TOKEN"` | Sends a token supplied through a Bash environment variable. |
| **API key** | `-H "x-api-key: $API_KEY"` | Sends a key in the header expected by the API. The header name is service-specific. |
| **Basic authentication** | `-u alice` / `--user alice` | Prompts for the password rather than putting it in the command. |
| **Digest authentication** | `--digest -u alice` | Uses HTTP Digest authentication. |
| **Negotiate authentication** | `--negotiate -u :` | Uses Negotiate when supported by the curl build and environment. |
| **User-Agent** | `-A 'MyClient/1.0'` | Sets the User-Agent header. |

Authentication support depends on the server and your curl build. Our [REST API authentication guide](https://restfulapi.net/rest-api-authentication/) explains keys, bearer tokens and other methods. Avoid exposing real credentials in saved commands or verbose logs.

```bash
curl -sS -H 'Accept: application/json' https://httpbin.org/headers
# Response excerpt: "Accept": "application/json"

curl -sS -u demo:password https://httpbin.org/basic-auth/demo/password
# {"authenticated": true, "user": "demo"}

curl -sS -A 'MyClient/1.0' https://httpbin.org/user-agent
# {"user-agent": "MyClient/1.0"}
```

## 5. Cookies and Sessions

| Option | Example | Purpose |
| --- | --- | --- |
| **Save cookies** | `-c cookies.txt` / `--cookie-jar cookies.txt` | Writes received cookies to a cookie jar. |
| **Load cookies** | `-b cookies.txt` / `--cookie cookies.txt` | Loads cookies for requests where their domain and path rules apply. |
| **Send a cookie value** | `-b 'session=test-value'` | Supplies an explicit cookie value. |
| **Load and update a jar** | `-b cookies.txt -c cookies.txt` | Reuses cookies and saves changes for the next call. |

The API determines the login fields and whether additional CSRF handling is needed. Treat the cookie jar as a credential file.

```bash
curl -sS -b 'session=demo' https://httpbin.org/cookies
# {"cookies": {"session": "demo"}}

curl -sS -L -c cookies.txt https://httpbin.org/cookies/set/session/demo
# {"cookies": {"session": "demo"}}

curl -sS -b cookies.txt https://httpbin.org/cookies
# {"cookies": {"session": "demo"}}
```

## 6. Response Output and File Transfers

| Option | Example | Purpose |
| --- | --- | --- |
| **Include response headers** | `-i` / `--show-headers` | Prints headers alongside the body. |
| **Save response headers** | `-D headers.txt` / `--dump-header headers.txt` | Writes headers separately from the body. |
| **Choose an output filename** | `-o response.json` / `--output response.json` | Saves the body to the specified file. |
| **Use the URL filename** | `-O` / `--remote-name` | Saves using the filename from the URL. |
| **Use a suggested filename** | `-OJ` | Uses the server’s Content-Disposition filename when supplied. Use only with a trusted destination. |
| **Resume a download** | `-C - -o archive.zip` | Attempts to resume at the existing file size; server support is required. |
| **Upload a whole file** | `-T report.pdf` / `--upload-file report.pdf` | For HTTP, uploads the file using PUT by default. This is not a multipart form upload. |
| **Limit transfer speed** | `--limit-rate 200K` | Caps the transfer rate. |
| **Compressed responses** | `--compressed` | Requests supported compression and decodes the received body. |
| **Streaming output** | `-N` / `--no-buffer` | Disables curl’s output buffering; it does not control server or proxy buffering. |

Check the status and media type before treating a downloaded file as the expected document. An HTML error page can otherwise be saved under a `.pdf` filename. See [handling API file downloads](https://restfulapi.net/handling-file-downloads-in-rest-apis/) for response-header details.

```bash
curl -sS -o message.txt https://httpbin.org/base64/SGVsbG8sIGN1cmwhCg==
# No stdout. message.txt contains: Hello, curl!

curl -sS -D headers.txt -o body.json https://httpbin.org/get
# No stdout. Response headers go to headers.txt; JSON goes to body.json.

curl -sS --compressed https://httpbin.org/gzip
# Decoded response excerpt: "gzipped": true
```

## 7. Redirects, Timeouts and Retries

| Option | Example | Purpose |
| --- | --- | --- |
| **Follow redirects** | `-L` / `--location` | Follows the server’s redirect response. |
| **Limit redirects** | `--max-redirs 3` | Stops after too many redirects. |
| **Connection timeout** | `--connect-timeout 5` | Limits the connection phase to five seconds. |
| **Transfer timeout** | `-m 20` / `--max-time 20` | Limits one transfer attempt to twenty seconds. |
| **Retry transient failures** | `--retry 3` | Retries the failures curl treats as transient. |
| **Set retry delay** | `--retry-delay 2` | Sets the delay between retries; server retry instructions may also apply. |
| **Limit the retry period** | `--retry-max-time 30` | Bounds the period in which retries can start. An already-started attempt can run beyond it. |
| **Retry connection refusal** | `--retry-connrefused` | Adds connection-refused failures to the retryable cases. |

A redirect can change the method: a 303 normally leads to GET, while 307 and 308 preserve the method. Retrying a write can repeat its effects; use the API’s supported [idempotency mechanism](https://restfulapi.net/idempotency-keys-in-rest-apis/) where needed.

```bash
curl -sS -L -w '\nFinal status: %{http_code}\n' https://httpbin.org/redirect/1
# JSON response from /get, followed by:
# Final status: 200

curl -sS --max-time 1 https://httpbin.org/delay/5
# curl: (28) Operation timed out ...
# Exit code: 28. Elapsed time and byte counts vary.

curl -sS --retry 2 --retry-delay 1 --fail-with-body https://httpbin.org/status/503
# curl: (22) The requested URL returned error: 503
# Repeated for each attempt; final exit code: 22.
```

## 8. TLS, Proxies and Connection Options

| Option | Example | Purpose |
| --- | --- | --- |
| **Private CA certificate** | `--cacert company-ca.pem` | Verifies the server against the supplied CA certificates. |
| **Client certificate** | `--cert client.pem --key client.key` | Supplies credentials for mutual TLS. |
| **Skip certificate verification** | `-k` / `--insecure` | Disables certificate verification. It can hide certificate problems and is not a permanent fix. |
| **Proxy** | `-x http://proxy.example.com:8080` | Sends the transfer through a proxy. |
| **Proxy credentials** | `-U user` / `--proxy-user user` | Supplies proxy authentication, prompting for an omitted password. |
| **Bypass proxy for hosts** | `--noproxy localhost,127.0.0.1` | Excludes the listed hosts from proxy use. |
| **IPv4 or IPv6** | `-4` or `-6` | Restricts address resolution to one IP family. |
| **Override a hostname’s address** | `--resolve api.example.com:443:192.0.2.10` | Connects to a chosen address while retaining the URL hostname for HTTPS. |
| **Select HTTP behavior** | `--http1.1`, `--http2`, `--http3` | Requests the corresponding protocol behavior. HTTP/2 and HTTP/3 support depends on the build and server. |

Use `--cacert` when a private CA should be trusted. `--resolve` is useful for testing a specific server before a DNS change, without replacing the hostname with an IP address in the URL.

```bash
curl -sS -4 -o /dev/null -w 'HTTP status: %{http_code}\n' https://httpbin.org/status/204
# HTTP status: 204

curl -sS --http1.1 -o /dev/null -w 'HTTP version: %{http_version}\n' https://httpbin.org/status/204
# HTTP version: 1.1

curl -sS --noproxy '*' -o /dev/null -w 'HTTP status: %{http_code}\n' https://httpbin.org/status/204
# HTTP status: 204, if a direct connection is available.
```

## 9. Diagnostics, Status Codes and Timing

| Option | Example | Output |
| --- | --- | --- |
| **Verbose diagnostics** | `-v` / `--verbose` | Connection details and request/response headers. |
| **Detailed trace** | `--trace-ascii trace.txt` | A text trace that can include request and response data. |
| **Trace timestamps** | `--trace-time` | Adds timestamps to trace or verbose output. |
| **Silent mode** | `-s` / `--silent` | Suppresses the progress meter and error messages. |
| **Keep error messages** | `-sS` | Hides progress while retaining transfer error messages. |
| **HTTP status** | `-w '%{http_code}\n'` | Prints the HTTP response code after the transfer. |
| **Transfer duration** | `-w '%{time_total}\n'` | Prints total transfer time in seconds. |
| **Time to first byte** | `-w '%{time_starttransfer}\n'` | Prints time until response data starts arriving, including connection and request time. |
| **Fail on HTTP errors** | `-f` / `--fail` | Makes HTTP errors fail the command, suppressing the response body in ordinary cases. |
| **Keep the error body** | `--fail-with-body` | Makes HTTP errors fail while retaining the response body for inspection. |

The [HTTP status code](https://restfulapi.net/http-status-codes/) and the curl process’s exit code answer different questions. Without a fail option, receiving an HTTP 404 or 500 can still leave curl with exit code zero.

| curl exit code | Meaning |
| --- | --- |
| `0` | The transfer completed successfully from curl’s perspective. |
| `6` | Could not resolve the host. |
| `7` | Could not connect to the server. |
| `22` | An HTTP failure detected through a fail option. |
| `28` | An operation timed out. |
| `60` | Server certificate verification failed. |

Read the [curl exit-code reference](https://everything.curl.dev/cmdline/exitcode.html) for less common errors. Trace files can expose credentials and payloads; redact them before sharing.

```bash
curl -sS -w 'HTTP status: %{http_code}\n' https://httpbin.org/status/204
# HTTP status: 204

curl -sS --fail-with-body https://httpbin.org/status/404
# curl: (22) The requested URL returned error: 404
# Exit code: 22.

curl -sS -o /dev/null -w 'total=%{time_total}s\n' https://httpbin.org/get
# Example: total=0.245103s
# Actual duration depends on the connection and server.
```

## 10. Multiple Requests, Configuration and Help

| Capability | Command or option | Purpose |
| --- | --- | --- |
| **Multiple URLs** | `curl URL1 URL2` | Transfers the URLs in sequence by default. |
| **Parallel transfers** | `curl --parallel URL1 URL2` | Transfers multiple URLs concurrently. |
| **Parallel limit** | `--parallel-max 4` | Limits concurrent transfers when using parallel mode. |
| **Different options per transfer** | `curl -o first.json URL1 --next -o second.json URL2` | Starts another transfer with a fresh set of local options; global options remain in effect. |
| **Configuration file** | `curl -K request.conf` | Reads options from a file. |
| **Version and capabilities** | `curl --version` | Lists version, TLS backend, protocols and compiled features. |
| **Complete option help** | `curl --help all` | Lists command-line options, including their long names. |
| **Full manual** | `curl --manual` | Displays the manual when it is included in the build. |

The [official curl manual](https://curl.se/docs/manpage.html) provides the complete option definitions. Check it when an option depends on your curl version or interacts with another option.

```bash
curl -sS https://httpbin.org/base64/QQo= https://httpbin.org/base64/Qgo=
# A
# B

curl -sS --parallel --parallel-max 2 https://httpbin.org/base64/QQo= https://httpbin.org/base64/Qgo=
# A
# B
# Example order only; parallel transfers may complete in either order.

curl -sS https://httpbin.org/base64/QQo= --next -sS https://httpbin.org/base64/Qgo=
# A
# B
```

## 11. Options That Are Easy to Confuse

| Options | Difference to remember |
| --- | --- |
| **`-i` and `-I`** | Lowercase `-i` includes headers in the output. Uppercase `-I` sends HEAD. |
| **`-o` and `-O`** | Lowercase `-o` takes your filename. Uppercase `-O` uses the URL’s filename. |
| **`-d` and `-F`** | `-d` sends ordinary form data. `-F` constructs a multipart form. |
| **`-X POST` and `--json`** | `-X` changes the method name. `--json` supplies a body and JSON headers. |
| **`-s` and `-sS`** | `-s` also hides error messages. `-sS` shows them. |
| **`-f` and `--fail-with-body`** | Both detect HTTP failures; the latter keeps the error response body. |
| **`-c` and `-b`** | `-c` saves cookies. `-b` loads or supplies cookies. |
| **`-i` and a JSON parser** | Headers mixed into the output make it unsuitable for parsing as a JSON document. |

```bash
curl -sS -i https://httpbin.org/status/204
# Header excerpt: HTTP/1.1 204 NO CONTENT
# Protocol version and header casing may differ.

curl -sS -I https://httpbin.org/get
# Header excerpts: HTTP/1.1 200 OK
# Content-Type: application/json
# No response body: this command sends HEAD.

curl -sS --fail-with-body https://httpbin.org/status/500
# curl: (22) The requested URL returned error: 500
# -sS retains this error message; -s alone hides it.
```

## 12. Conclusion

curl covers much more than sending a GET request. Its options control request formats, credentials, response output, file transfers, connection behavior and diagnostics. Keep this reference handy for a quick review, and check your installed version when an option is unavailable.

Happy Learning!
