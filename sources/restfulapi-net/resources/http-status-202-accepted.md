<!-- 来源: https://restfulapi.net/http-status-202-accepted/ | 分类: Resources | 原站标题: HTTP Status 202 (Accepted) | 发布: 2018-04-06 | 更新: 2026-09-10 -->

# HTTP Status 202 (Accepted)

*HTTP 202 (Accepted)* says that the server received the request and will work on it, but the work is not finished yet. It fits jobs that take too long for one request, such as building a big report, importing a file or sending many emails. The rule is defined in [RFC 9110 section 15.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.3), the official HTTP specification.

HTTP 202 promises nothing about the result. The job may still fail later, and HTTP has no way to send a second status code when it ends. So the server should give the client an address where it can check the progress.

After an HTTP 202, the client should not send the request again. It should check the progress address from time to time, a pattern called *polling*, until the job is done.

## 1. When to Send HTTP 202 in Response

Send HTTP 202 when the server has accepted the work but will do it later, in the background. The smallest useful answer points the client to a status address:

```text
HTTP/1.1 202 Accepted
Location: /report-jobs/9f3a
Retry-After: 5
```

These are the usual cases:

- Building a report, an export or a large file that takes seconds or minutes.

- Importing data, for example a CSV file with thousands of rows.

- A *DELETE* that is likely to work, but has not happened yet. RFC 9110 says the server should answer HTTP 202 in that case ([section 9.3.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.5)).

- Any task that runs in a queue or on another system.

The figure shows the full flow: the client starts the job, gets HTTP 202 with a status address, and checks that address until the job is done.

![Four step diagram of an asynchronous request: POST returns 202 Accepted with a Location header, the client polls the status resource, then reads the finished result](../images/190a5dc7e8-http-202-async-request.png)

The HTTP 202 response points to a status resource that the client polls.

```text
POST /projects/42/reports HTTP/1.1
Host: api.example.com
Content-Type: application/json
Idempotency-Key: 7c1d-93aa-41f0

{ "format": "pdf", "from": "2026-01-01", "to": "2026-03-31" }

HTTP/1.1 202 Accepted
Content-Type: application/json
Location: /projects/42/report-jobs/9f3a
Retry-After: 5

{
  "id": "9f3a",
  "status": "pending",
  "createdAt": "2026-10-01T10:00:00Z"
}
```

## 2. When Not to Send HTTP 202

HTTP 202 is only for work that is still running. When the work is already done, the client deserves a clearer answer:

| When this happens | Use | Because |
| --- | --- | --- |
| The new resource was created before the answer | [*HTTP 201 Created*](https://restfulapi.net/http-status-201-created/) | It exists now ([section 9.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.3)). |
| The work is done and the body has the result | [*HTTP 200 OK*](https://restfulapi.net/http-status-200-ok/) | Nothing is left to do. |
| The work is done and there is nothing to return | [*HTTP 204 No Content*](https://restfulapi.net/http-status-204-no-content/) | Same reason. |
| The request is invalid, so the job cannot start | [*HTTP 400*](https://restfulapi.net/http-status-400-bad-request/) or [*HTTP 422*](https://restfulapi.net/http-status-422-unprocessable-content/) | Check what you can before you accept the job. |
| The server is too busy to accept more jobs | [*HTTP 503 Service Unavailable*](https://restfulapi.net/http-status-503-service-unavailable/) | Nothing was accepted. |

## 3. Response Headers and Body for HTTP 202

RFC 9110 says the response ought to describe the current status and point to a place where the client can follow the progress ([section 15.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.3)). We recommend these parts:

- *Location* with the address of the status resource, such as */projects/42/report-jobs/9f3a*. This is common practice. RFC 9110 defines *Location* only for HTTP 201 and redirects, but clients understand it well here ([section 10.2.2](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.2)).

- *Retry-After* with the number of seconds the client should wait before checking. This is also common practice, not an RFC rule for HTTP 202 ([section 10.2.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3)).

- A small body with the job id, the state (for example *pending*) and, if possible, an estimate of when it will be done.

## 4. Designing the Status Resource

The status resource is the address the client keeps checking. Each check is a normal *GET* that returns HTTP 200, because the status resource itself exists. The state of the job is in the body. The diagram shows a simple set of states.

![State diagram of a background job: pending moves to running, and running ends in succeeded, failed or canceled; a DELETE can cancel a pending or running job](../images/9f244e82da-http-202-job-states-v2.png)

After HTTP 202, the job moves through a few named states that the client reads by polling.

```text
GET /projects/42/report-jobs/9f3a HTTP/1.1

HTTP/1.1 200 OK
Content-Type: application/json
Retry-After: 5

{ "id": "9f3a", "status": "running", "progress": 40 }
```

| State | Meaning | What the client does next |
| --- | --- | --- |
| *pending* | The job is waiting in the queue | Wait for the *Retry-After* time and check again |
| *running* | The job is in progress | Check again later, and show the *progress* value |
| *succeeded* | The job is finished | Read the result |
| *failed* | The job stopped with an error | Read the error in the body |
| *canceled* | The client canceled the job | Stop checking |

Do not keep status resources forever. After a set time, for example 24 hours, the server can answer [HTTP 404](https://restfulapi.net/http-status-404-not-found/) or HTTP 410 Gone. Write that time in your API documentation.

### 4.1. Delivering the Result

When the job succeeds, the status resource can send the client to the result in one of two ways. Pick one and document it:

- Answer *HTTP 303 See Other* with a *Location* header that points to the result. The client follows it with a *GET* ([section 15.4.4](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.4)).

- Answer HTTP 200 with a link to the result in the body. This is safer for clients that follow redirects automatically and would never see the job details.

```text
HTTP/1.1 200 OK
Content-Type: application/json

{
  "id": "9f3a",
  "status": "succeeded",
  "links": { "result": "/projects/42/reports/r-881" }
}
```

### 4.2. Reporting a Failed Job

When a job fails, the original request already got HTTP 202, and HTTP cannot send a second status code. So the failure goes into the status resource. A clean way is to put an error object shaped like the *application/problem+json* format from [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) into the body:

```text
HTTP/1.1 200 OK
Content-Type: application/json

{
  "id": "9f3a",
  "status": "failed",
  "error": {
    "type": "https://api.example.com/problems/report-too-large",
    "title": "Report too large",
    "status": 422,
    "detail": "The date range matches more than one million rows."
  }
}
```

### 4.3. Canceling a Job

A client that no longer needs the result can send *DELETE* to the status resource. If the job stops right away, the server answers HTTP 204. If stopping also takes time, it answers HTTP 202 again ([section 9.3.5](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.5)).

```text
DELETE /projects/42/report-jobs/9f3a HTTP/1.1

HTTP/1.1 204 No Content
```

## 5. How Client Code Uses HTTP 202

The client must not send the original request again, because that can start a second job. Instead, it follows these steps:

1. Read the status address from *Location* and the wait time from *Retry-After*.

2. Wait, then send a *GET* to the status address.

3. Repeat until the state is *succeeded*, *failed* or *canceled*. Wait longer between checks as time goes on, and add a small random delay so that many clients do not check at the same second.

4. Stop after a time limit you choose, and tell the user that the job is taking too long.

If the client sends the start request again after a timeout, the server may start two jobs. An *Idempotency-Key* header lets the server notice the repeat and return the existing job. This header is an IETF draft, not a finished standard. Our [idempotency keys guide](https://restfulapi.net/idempotency-keys-in-rest-apis/) shows how it works. Instead of polling, an API can also call the client back when the job ends, using a *webhook*, which means the server sends a request to a URL that the client registered earlier. Our [event-driven APIs guide](https://restfulapi.net/event-driven-apis/) compares both options.

## 6. Code Examples for HTTP 202

The examples start a job and return HTTP 202 with *Location* and *Retry-After*. We wrote these examples for clarity and did not run them, so check them in your setup.

```text
// Spring Boot
@PostMapping("/projects/{id}/reports")
public ResponseEntity<Job> start(@PathVariable long id, @RequestBody ReportRequest request) {
    Job job = jobService.submit(id, request);
    URI location = URI.create("/projects/" + id + "/report-jobs/" + job.getId());
    return ResponseEntity.accepted()
            .location(location)
            .header("Retry-After", "5")
            .body(job);
}
```

```text
// Node.js with Express
app.post('/projects/:id/reports', async (req, res) => {
  const job = await jobs.submit(req.params.id, req.body);
  res.status(202)
     .location('/projects/' + req.params.id + '/report-jobs/' + job.id)
     .set('Retry-After', '5')
     .json(job);
});
```

```text
# Python with Flask
@app.post("/projects/<int:project_id>/reports")
def start_report(project_id):
    job = jobs.submit(project_id, request.get_json())
    headers = {"Location": f"/projects/{project_id}/report-jobs/{job['id']}", "Retry-After": "5"}
    return jsonify(job), 202, headers
```

## 7. Verifying HTTP 202 Behavior

A test should check that the start request returns HTTP 202 with *Location*, and that the status address moves to *succeeded* or *failed* in the end. The script below starts a job and checks its state every five seconds.

```text
curl -i -X POST https://api.example.com/projects/42/reports \
  -H "Content-Type: application/json" \
  -d '{"format":"pdf"}'

while true; do
  STATE=$(curl -s https://api.example.com/projects/42/report-jobs/9f3a | jq -r .status)
  echo "$STATE"
  [ "$STATE" = "succeeded" ] || [ "$STATE" = "failed" ] && break
  sleep 5
done
```

```text
// Spring MockMvc
mockMvc.perform(post("/projects/42/reports")
        .contentType(MediaType.APPLICATION_JSON)
        .content("{\"format\":\"pdf\"}"))
    .andExpect(status().isAccepted())
    .andExpect(header().exists("Location"));
```

## 8. Conclusion

HTTP 202 means the server accepted the work but has not finished it. Send a *Location* header that points to a status resource, and a *Retry-After* hint. Each check of the status resource returns HTTP 200 with the current state, and the result or the error comes from there. A client polls with growing pauses and never repeats the start request. For neighboring codes, see the [status code overview](https://restfulapi.net/http-status-codes/).

## 9. References

The RFC sections behind every rule in this article are listed here.

- [RFC 9110: HTTP Semantics, section 15.3.3 (HTTP 202 Accepted)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.3)

- [RFC 9110, section 9.3.5 (DELETE)](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.3.5)

- [RFC 9110, section 15.4.4 (HTTP 303 See Other)](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.4)

- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)

- [MDN Web Docs: HTTP 202 Accepted](https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/202)

Happy Learning !!
