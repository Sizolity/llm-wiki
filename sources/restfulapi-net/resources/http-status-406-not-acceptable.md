<!-- 来源: https://restfulapi.net/http-status-406-not-acceptable/ | 分类: Resources | 原站标题: HTTP 406 Not Acceptable | 发布: 2026-10-07 | 更新: 2026-10-07 -->

# HTTP 406 Not Acceptable

***HTTP 406 Not Acceptable* means that the server cannot send the resource in any format the client accepts.** The client lists the formats it can read in the *Accept* header. The server returns HTTP 406 [when none of its formats is on that list](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.7) and it decides not to send a default format.

Sending HTTP 406 is optional, because an API may also answer with its default format and HTTP 200. A client that gets HTTP 406 changes *Accept* to a format listed in the error body. A request body in the wrong format gets HTTP 415 instead.

## 1. When to Send HTTP 406 in Response

The server picks the response format from the request headers, which the RFC calls [proactive negotiation](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.1). We send HTTP 406 when no format matches and another format would break the client:

- A client sends *Accept: application/xml* to a reports endpoint that produces only JSON and CSV. Its XML parser would fail on a JSON body.

- A client sends *Accept: application/xml, */*;q=0*, which means “XML or nothing”. The part **/*;q=0* [asks the server for HTTP 406](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.4.3) when it has no XML.

## 2. When Not to Send HTTP 406

When no format matches, the server [can either follow *Accept* and send HTTP 406, or ignore it](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.4.1) and send its default format. The client still sees the real format in *Content-Type*. Some failures need another code, because a new *Accept* value cannot fix them:

| Situation | Send instead | Reason |
| --- | --- | --- |
| The request body has a format we cannot read, for example *Content-Type: text/plain* on a JSON endpoint | *HTTP 415 Unsupported Media Type* | [HTTP 415](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.16) is about the body the client sends. HTTP 406 is about the body it wants back. |
| The report for the requested month does not exist | [*HTTP 404 Not Found*](https://restfulapi.net/http-status-404-not-found/) | The resource is missing in every format. |
| A firewall rule blocked the request | [*HTTP 403 Forbidden*](https://restfulapi.net/http-status-403-forbidden/) | The format is not the problem, as section 7 explains. |

When both headers in one request are wrong, Spring Boot 4.1.1 checks *Content-Type* first and answers with HTTP 415. The *Content-Type* side is covered in [application/json: The JSON Content-Type](https://restfulapi.net/application-json-content-type/).

![Annotated POST request with Content-Type: text/plain and Accept: application/xml; Content-Type describes the body the client sends and leads to HTTP 415 Unsupported Media Type, Accept lists the formats the client wants back and leads to HTTP 406 Not Acceptable](../images/3a1af6d617-http-406-vs-415-request-headers.png)

A wrong Content-Type gets HTTP 415, and an Accept header the server cannot satisfy gets HTTP 406.

## 3. How the Server Matches Accept and q-Values

An *Accept* header is a list of media ranges. A media range is one media type, such as *text/csv*, or a pattern such as *text/** or **/**. Each range can carry a [q-value](https://restfulapi.net/q-parameter-in-http-accept-header/) from 0 to 1. A range without q [gets 1, and q=0 means “do not send this”](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.4.2). When several ranges match one type, [the most specific one wins](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.5.1).

The following example is a FastAPI 0.142.2 reports API. Its endpoint */reports/{month}* returns a sales report as *application/json* or *text/csv*. The full project, with Express and Spring Boot versions, is in the [http-status-406-not-acceptable-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-406-not-acceptable-example) folder on GitHub. Its parser ignores parameters other than q, such as *charset*:

```text
AVAILABLE_TYPES = ["application/json", "text/csv"]


def parse_accept(accept_header: str) -> list[tuple[str, float]]:
    """Turn 'text/csv;q=0.5, application/json' into [(media_range, q), ...]."""
    ranges = []
    for part in accept_header.split(","):
        pieces = [piece.strip() for piece in part.split(";")]
        media_range = pieces[0].lower()
        if not media_range:
            continue
        quality = 1.0
        for param in pieces[1:]:
            name, _, value = param.partition("=")
            if name.strip().lower() == "q":
                try:
                    quality = float(value)
                except ValueError:
                    quality = 0.0
        ranges.append((media_range, quality))
    return ranges


def quality_for(media_type: str, ranges: list[tuple[str, float]]) -> float:
    """Use the most specific matching range: type/subtype, then type/*, then */*."""
    main_type = media_type.split("/")[0]
    for candidate in (media_type, main_type + "/*", "*/*"):
        for media_range, quality in ranges:
            if media_range == candidate:
                return quality
    return 0.0


def choose_media_type(accept_header: str | None) -> str | None:
    if not accept_header:
        return AVAILABLE_TYPES[0]
    ranges = parse_accept(accept_header)
    best_type, best_quality = None, 0.0
    for media_type in AVAILABLE_TYPES:
        quality = quality_for(media_type, ranges)
        if quality > best_quality:
            best_type, best_quality = media_type, quality
    return best_type
```

Let us send one header that prefers CSV, and one that asks for XML but takes anything else at a low weight:

```text
$ curl -si -H 'Accept: text/csv;q=0.5, application/json;q=0.4' http://127.0.0.1:9406/reports/2026-09
HTTP/1.1 200 OK
vary: Accept
content-type: text/csv; charset=utf-8

region,orders,revenue
north,412,18350.00
south,287,12990.50

$ curl -si -H 'Accept: application/xml, */*;q=0.1' http://127.0.0.1:9406/reports/2026-09
HTTP/1.1 200 OK
vary: Accept
content-type: application/json

{"month":"2026-09","rows":[{"region":"north","orders":412,"revenue":"18350.00"},{"region":"south","orders":287,"revenue":"12990.50"}]}
```

We can see that the second request gets JSON, because **/*;q=0.1* makes every format acceptable. A request without *Accept* also gets JSON, since a missing header [means no preference](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.4.1).

![Flow chart for GET /reports/2026-09: read the Accept header; if application/json or text/csv gets a q-value above 0, answer HTTP 200 with the highest-q format and Vary: Accept; otherwise either follow Accept with HTTP 406 and a Problem Details body, or ignore Accept and send JSON with HTTP 200](../images/d519427ef8-http-406-accept-negotiation-flow.png)

When no format matches Accept, the server picks between HTTP 406 and a default format with HTTP 200.

## 4. The HTTP 406 Body: Available Formats and Vary

The server should [list the formats it has, each with a URL](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.7). The RFC recommends this strongly but defines no format. Our API sends a [Problem Details](https://www.rfc-editor.org/rfc/rfc9457.html) object, as in [REST API error handling](https://restfulapi.net/rest-api-error-handling/), with an [extra field](https://www.rfc-editor.org/rfc/rfc9457.html#section-3.2) named *available*:

```text
$ curl -si -H 'Accept: application/xml' http://127.0.0.1:9406/reports/2026-09
HTTP/1.1 406 Not Acceptable
date: Mon, 05 Oct 2026 12:44:13 GMT
server: uvicorn
vary: Accept
content-length: 269
content-type: application/problem+json

{"type":"https://example.com/problems/not-acceptable","title":"Not Acceptable","status":406,"detail":"No available format matches Accept: application/xml","available":[{"type":"application/json","href":"/reports/2026-09"},{"type":"text/csv","href":"/reports/2026-09"}]}
```

Both *href* values are the same, because our formats differ only by *Accept*. The client keeps the URL and changes the header.

Every response of the endpoint carries *Vary: Accept*, the HTTP 200 ones too. The header *Vary* [tells caches that the response depends on *Accept*](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.5.5), so a cache does not give the CSV report to a JSON client.

Notice that the client asked for XML, but the error body is JSON. Strictly, [*Accept* covers error bodies too](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.1). We send JSON as our own choice, because the client must be able to read the list:

```text
from fastapi.responses import JSONResponse


def not_acceptable_response(month: str, accept_header: str | None) -> JSONResponse:
    problem = {
        "type": "https://example.com/problems/not-acceptable",
        "title": "Not Acceptable",
        "status": 406,
        "detail": f"No available format matches Accept: {accept_header}",
        "available": [
            {"type": "application/json", "href": f"/reports/{month}"},
            {"type": "text/csv", "href": f"/reports/{month}"},
        ],
    }
    return JSONResponse(
        problem,
        status_code=406,
        media_type="application/problem+json",
        headers={"Vary": "Accept"},
    )
```

## 5. HTTP 406 in Spring Boot, Express and FastAPI

The same *Accept: application/xml* request gives different results in each framework. A FastAPI route that returns a dict ignores *Accept* and sends JSON with HTTP 200. Express *res.json()* does the same. Express *res.format()* and Spring Boot follow *Accept* and return HTTP 406.

![Table of results for GET /reports/2026-09 with Accept: application/xml: FastAPI and Express res.json() return HTTP 200 with JSON; Express res.format() returns HTTP 406 with an HTML page or, with a default handler, Problem Details; Spring Boot returns HTTP 406 with application/problem+json or an empty body when Problem Details are off](../images/d92a6aaee1-http-406-framework-defaults-grid.png)

With Accept: application/xml, FastAPI and Express res.json() send JSON anyway, while Express res.format() and Spring Boot return HTTP 406.

### 5.1. Why Spring Boot Returns HTTP 406

Spring MVC writes a return value with a message converter, a class that turns Java objects into one format, such as Jackson for JSON. When no converter can write the object in an accepted format, Spring throws *HttpMediaTypeNotAcceptableException* and answers HTTP 406. We tested the usual causes in Spring Boot 4.1.1:

- The client asks for a format no converter writes, such as *Accept: application/xml* with only Jackson present.

- The *produces* attribute does not match *Accept*. A method with *produces = MediaType.APPLICATION_XML_VALUE* answers *Accept: application/json* with HTTP 406.

- Jackson is missing. Without *spring-boot-starter-jackson*, every request got HTTP 406 with an empty body, even with *Accept: */**.

- The returned class has no getters. Older Spring versions answered HTTP 406 here, but Spring Boot 4.1.1 returns HTTP 200 with *{}*.

The HTTP 406 body is empty unless *spring.mvc.problemdetails.enabled=true* is set. With it, *detail* lists the formats Spring can write:

```text
$ curl -si -H 'Accept: application/xml' http://127.0.0.1:9408/reports/2026-09
HTTP/1.1 406
Accept: application/json, application/*+json
Content-Type: application/problem+json
Transfer-Encoding: chunked
Date: Mon, 05 Oct 2026 12:44:14 GMT

{"detail":"Acceptable representations: [application/json, application/*+json].","instance":"/reports/2026-09","status":406,"title":"Not Acceptable"}
```

Tomcat leaves out the “Not Acceptable” text after 406, which is fine because [clients should ignore that text](https://www.rfc-editor.org/rfc/rfc9112.html#section-4). The *Accept* header in this response [names the formats Spring accepts in request bodies](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.5.1), not the response formats.

For the same *available* list as FastAPI, we handle *HttpMediaTypeNotAcceptableException* in an *@ExceptionHandler*:

```text
package net.restfulapi.reports;

import jakarta.servlet.http.HttpServletRequest;
import java.net.URI;
import java.util.List;
import java.util.Map;
import org.springframework.boot.autoconfigure.condition.ConditionalOnProperty;
import org.springframework.core.Ordered;
import org.springframework.core.annotation.Order;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.ProblemDetail;
import org.springframework.http.ResponseEntity;
import org.springframework.web.HttpMediaTypeNotAcceptableException;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

// Turned on with reports.custom-406=true, so the demo can show both the built-in and the custom body.
@RestControllerAdvice
@Order(Ordered.HIGHEST_PRECEDENCE)
@ConditionalOnProperty(name = "reports.custom-406", havingValue = "true")
public class NotAcceptableHandler {

  @ExceptionHandler(HttpMediaTypeNotAcceptableException.class)
  public ResponseEntity<ProblemDetail> notAcceptable(
      HttpMediaTypeNotAcceptableException exception, HttpServletRequest request) {
    ProblemDetail problem = ProblemDetail.forStatusAndDetail(
        HttpStatus.NOT_ACCEPTABLE,
        "No available format matches Accept: " + request.getHeader("Accept"));
    problem.setType(URI.create("https://example.com/problems/not-acceptable"));
    problem.setTitle("Not Acceptable");
    List<Map<String, String>> available = exception.getSupportedMediaTypes().stream()
        .map(mediaType -> Map.of("type", mediaType.toString(), "href", request.getRequestURI()))
        .toList();
    problem.setProperty("available", available);
    return ResponseEntity.status(HttpStatus.NOT_ACCEPTABLE)
        .contentType(MediaType.APPLICATION_PROBLEM_JSON)
        .header("Vary", "Accept")
        .body(problem);
  }
}
```

The body has the same shape as the FastAPI one:

```text
$ curl -si -H 'Accept: application/xml' http://127.0.0.1:9412/reports/2026-09
HTTP/1.1 406
Vary: Accept
Content-Type: application/problem+json
Transfer-Encoding: chunked
Date: Mon, 05 Oct 2026 12:44:14 GMT

{"detail":"No available format matches Accept: application/xml","instance":"/reports/2026-09","status":406,"title":"Not Acceptable","type":"https://example.com/problems/not-acceptable","available":[{"href":"/reports/2026-09","type":"application/json"},{"href":"/reports/2026-09","type":"application/*+json"}]}
```

### 5.2. HTTP 406 with Express res.format()

In Express 5.2.1, [*res.format()*](https://expressjs.com/en/5x/api/response/) picks a handler from *Accept* and sets *Vary: Accept*. When nothing matches and no *default* handler exists, Express sends an HTML error page with HTTP 406. A *default* handler sends our JSON body instead:

```text
const express = require("express");

const app = express();

const salesReport = {
  month: "2026-09",
  rows: [
    { region: "north", orders: 412, revenue: "18350.00" },
    { region: "south", orders: 287, revenue: "12990.50" },
  ],
};

function reportAsCsv(report) {
  const lines = ["region,orders,revenue"];
  for (const row of report.rows) {
    lines.push(row.region + "," + row.orders + "," + row.revenue);
  }
  return lines.join("\n") + "\n";
}

app.get("/reports/:month", (req, res) => {
  res.format({
    "application/json": () => res.json(salesReport),
    "text/csv": () => res.send(reportAsCsv(salesReport)),
    default: () => {
      res.status(406).type("application/problem+json").send({
        type: "https://example.com/problems/not-acceptable",
        title: "Not Acceptable",
        status: 406,
        detail: "No available format matches Accept: " + req.get("Accept"),
        available: [
          { type: "application/json", href: req.originalUrl },
          { type: "text/csv", href: req.originalUrl },
        ],
      });
    },
  });
});

const port = Number(process.env.PORT || 9407);
app.listen(port, "127.0.0.1", () => console.log("Express app on http://127.0.0.1:" + port));
```

## 6. How to Fix an HTTP 406 Error as a Client

Sending the same request again gives the same HTTP 406. The client picks a format it can parse from the *available* list and sends the request once more with that format in *Accept*. The RFC [allows this choice in code](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.7).

A firewall page or an empty Spring body has no list, so our requests 2.34.2 client checks *Content-Type* before it calls *response.json()*:

```text
import sys

import requests

CLIENT_FORMATS = ["text/csv", "application/json"]  # formats this client can parse


def fetch_report(report_url: str, accept_header: str) -> requests.Response:
    response = requests.get(report_url, headers={"Accept": accept_header}, timeout=5)
    content_type = response.headers.get("Content-Type", "(none)")
    print(accept_header, "->", response.status_code, content_type)
    if response.status_code != 406:
        return response

    # A firewall page (HTML) or an empty body has no list of formats to pick from.
    if "json" not in content_type:
        raise RuntimeError("HTTP 406 without a list of formats; check the Accept default and any firewall")

    # Retrying with the same Accept gives HTTP 406 again, so we change it once.
    problem = response.json()
    offered = [entry["type"] for entry in problem.get("available", [])]
    usable = [media_type for media_type in CLIENT_FORMATS if media_type in offered]
    if not usable:
        raise RuntimeError("Server offers no format we can read: " + ", ".join(offered))

    retry_response = requests.get(report_url, headers={"Accept": usable[0]}, timeout=5)
    print(usable[0], "->", retry_response.status_code, retry_response.headers["Content-Type"])
    return retry_response


report_url = sys.argv[1]
try:
    report_response = fetch_report(report_url, "application/xml")
    print(report_response.text.strip())
except RuntimeError as error:
    print("Error:", error)
```

The FastAPI app gives the client a list, and the Express route without a *default* handler does not:

```text
$ python clients/fetch_report.py http://127.0.0.1:9406/reports/2026-09
application/xml -> 406 application/problem+json
text/csv -> 200 text/csv; charset=utf-8
region,orders,revenue
north,412,18350.00
south,287,12990.50

$ .venv/bin/python clients/fetch_report.py http://127.0.0.1:9407/bare-reports/2026-09
application/xml -> 406 text/html; charset=utf-8
Error: HTTP 406 without a list of formats; check the Accept default and any firewall
```

By default, curl, Python requests and the Node.js *fetch()* send *Accept: */**, which matches every format. If such a request gets HTTP 406, check the *Accept* value set by an SDK, and then look for a firewall.

## 7. HTTP 406 from ModSecurity and Other Firewalls

An HTTP 406 can come from a web application firewall instead of the API. Some shared hosts, such as [InMotion Hosting](https://www.inmotionhosting.com/support/website/error-numbers/406-not-acceptable/), set up the ModSecurity firewall module to block suspicious requests with status 406.

A firewall 406 depends on the request content, such as a form field with SQL keywords, and not on *Accept*. The response is an HTML page from the web server, and the ModSecurity audit log shows the ID of the matching rule.

Fix the request, or turn off that one rule for the affected path. For a firewall in front of our own API, we recommend HTTP 403, because HTTP 406 makes client developers debug their *Accept* header.

## 8. A pytest Check for HTTP 406

The test sends an *Accept* header that the API cannot satisfy. It checks the status, the media type, *Vary* and the *available* list that clients depend on:

```text
from fastapi.testclient import TestClient

from main import app

client = TestClient(app)


def test_unsupported_accept_gets_406_with_alternatives():
    response = client.get("/reports/2026-09", headers={"Accept": "application/xml"})
    assert response.status_code == 406
    assert response.headers["Content-Type"] == "application/problem+json"
    assert response.headers["Vary"] == "Accept"
    offered = [entry["type"] for entry in response.json()["available"]]
    assert offered == ["application/json", "text/csv"]
```

## 9. Conclusion

HTTP 406 tells the client that the resource exists, but not in a format it accepts. We send it with the available formats and *Vary: Accept*, or we send a default format with HTTP 200. The other 4xx codes are on the [HTTP status codes](https://restfulapi.net/http-status-codes/) page.

## 10. References

RFC 9110 defines the status code and the negotiation rules; the framework pages describe their own defaults.

- [RFC 9110: HTTP Semantics, section 15.5.7 (406 Not Acceptable)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.7)

- [RFC 9110, section 12.1 (Proactive Negotiation)](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.1)

- [RFC 9110, section 12.4.1 (Absence of a negotiation header)](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.4.1)

- [RFC 9110, section 12.5.1 (Accept)](https://www.rfc-editor.org/rfc/rfc9110.html#section-12.5.1)

- [RFC 9110, section 15.5.16 (415 Unsupported Media Type)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.16)

- [RFC 9112: HTTP/1.1, section 4 (Status Line)](https://www.rfc-editor.org/rfc/rfc9112.html#section-4)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [Spring Framework: Error Responses (Problem Details)](https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-ann-rest-exceptions.html)

- [HowToDoInJava: Spring Boot tutorials](https://howtodoinjava.com/spring-boot/spring-boot/)

- [Express 5 API: res.format()](https://expressjs.com/en/5x/api/response/)

- [MDN: 406 Not Acceptable](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/406)

- [Example project: http-status-406-not-acceptable-example](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-406-not-acceptable-example)

Happy Learning !!

> [Source Code on Github](https://github.com/lokeshgupta1981/restfulapi-examples/tree/main/http-status-406-not-acceptable-example)
