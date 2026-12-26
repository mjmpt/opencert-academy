---
id: ccnaauto-l-2.4
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.4]
title: "Recognize common HTTP API response codes"
summary: "A network automation job receives different HTTP statuses while reading inventory and submitting a maintenance request."
scenario: "A network automation job receives different HTTP statuses while reading inventory and submitting a maintenance request. The operator needs to decide whether to correct the request, check access, wait and retry, or investigate the service."
sources:
  - url: https://developer.cisco.com/meraki/api-v1/errors/
    title: "Errors, Meraki Dashboard API v1"
    checked: 2026-12-19
    expect: ["OK", "Too Many Requests"]
  - url: https://developer.cisco.com/docs/security-cloud-control/errors-and-troubleshooting/
    title: "Security Cloud Control API response codes and errors"
    checked: 2026-12-19
    expect: ["Accepted", "No Content"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A network automation job receives different HTTP statuses while reading inventory and submitting a maintenance request. The operator needs to decide whether to correct the request, check access, wait and retry, or investigate the service. A status code narrows the next step, but the API's documentation and response body provide the operation-specific detail.
:::

:::predict A read request returns 200 with a device array, while a later request returns 429 and a documented error body. Which response should be retried, and how?
Treat the 200 as a successful read and the 429 as throttling. Retry the latter only after the documented delay or backoff, while preserving request scope and avoiding an immediate retry loop.
:::

```oca-lab
{
  "id": "ccnaauto-2-4-http-response-path",
  "type": "branch",
  "title": "HTTP response decision path",
  "start": "ccnaauto-2-4-http-response-path-start",
  "nodes": {
    "ccnaauto-2-4-http-response-path-start": {
      "prompt": "A maintenance request returns 202 with a task reference. The operator must decide whether to mark the change complete or continue checking state.",
      "choices": [
        {
          "label": "Mark the change complete because 202 is in the success class.",
          "verdict": "avoid",
          "outcome": "Avoid this response",
          "explain": "Acceptance confirms processing began, not that the requested change finished."
        },
        {
          "label": "Follow the documented task reference and verify a final state.",
          "verdict": "best",
          "outcome": "Best next step",
          "explain": "The task resource supplies completion evidence. Keep the change pending until it reports a final result.",
          "next": "ccnaauto-2-4-http-response-path-followup"
        }
      ]
    },
    "ccnaauto-2-4-http-response-path-followup": {
      "prompt": "A separate read then returns 429 with an API error body. What should the client do?",
      "choices": [
        {
          "label": "Apply the documented delay or backoff, then retry within the operation policy.",
          "verdict": "best",
          "outcome": "Best next step",
          "explain": "The 429 is explicit throttling evidence. Respect retry guidance and retain a bounded attempt record."
        },
        {
          "label": "Repeat the request immediately until a 200 appears.",
          "verdict": "avoid",
          "outcome": "Avoid this response",
          "explain": "Immediate retries add load during throttling and can extend the outage."
        }
      ]
    }
  }
}
```

## What you need to know
### Status code classes give a first indication
HTTP status codes are grouped by their first digit. A 2xx response indicates that the server reports success for the request. A 3xx response indicates redirection behavior. A 4xx response indicates a problem attributed to the request or the client's access. A 5xx response indicates that the server reports an error while handling a valid-looking request. APIs can add their own rules, so read the endpoint's response documentation.

A successful response does not always mean the requested work is complete. A 202 Accepted response can mean the server accepted an operation into a queue. The client may need to poll a task resource or wait for a later event to learn the final result. A 204 No Content response indicates success without a response body. Code that unconditionally parses JSON will fail on an empty body even though the operation succeeded.

### Common 2xx responses
200 OK is a common successful response for a retrieved resource or completed operation. Inspect the response headers and body to understand what was returned. A 201 Created commonly indicates that a resource was created. The response may provide a resource representation or a location reference, depending on the API. A 202 Accepted reports acceptance, not necessarily completion. A 204 No Content reports success with no message body.

Do not assume every API uses each code in the same way. Cisco Security Cloud Control documents 200, 201, 202, and 204 with these distinctions. Another endpoint can define a more specific response. Follow its contract rather than treating all 2xx results as identical.

### Common 4xx responses
400 Bad Request usually points to a malformed request, missing required input, or invalid parameter. Check the method, path, query, headers, body format, and required fields against the API reference. Repeating the same request will not fix a deterministic validation problem.

401 Unauthorized indicates that the request lacks valid authentication credentials for that API. Check how the token is provided, whether it is current, and whether the client is using the correct environment. 403 Forbidden means the request was understood but the credential is not permitted to access the resource or perform the action. These meanings can vary by API, but the distinction often separates authentication from authorization.

404 Not Found indicates that the requested resource or route was not found. Check the identifier, API version, base URL, and endpoint path. 405 Method Not Allowed indicates that the resource does not support the method used. Compare the method with the operation documentation. 409 Conflict indicates that the request conflicts with current resource state, such as a duplicate create operation. 413 Content Too Large means the request payload exceeds a server limit. Reduce or split the body only if the API supports that behavior.

429 Too Many Requests indicates a rate limit or usage limit. Reduce concurrency and follow the API's backoff and retry guidance. Do not retry immediately in a tight loop. A 429 is different from 401 or 403 and normally calls for pacing rather than a credential or permission change.

### Common 5xx responses
500 Internal Server Error and related 5xx codes indicate that the server could not complete the request. 503 Service Unavailable often indicates that the service cannot handle the request temporarily. A retry may be appropriate for a transient failure, but follow vendor guidance, use a bounded policy, and account for whether a repeated request could create duplicate effects.

An HTTP client can also fail before receiving a status code. DNS failure, TLS certificate errors, connection refusal, and timeout are transport or client-side failures, not HTTP responses. A timeout does not prove that the server did not process the request. Check the request's operation semantics before retrying a write.

| Code | Common meaning | First response |
| --- | --- | --- |
| 200 | Request succeeded | Validate the returned content |
| 201 | Resource created | Record the new resource identifier |
| 202 | Work accepted, possibly queued | Follow the documented task or completion mechanism |
| 204 | Success with no body | Do not parse a body that is not present |
| 400 | Request syntax or values invalid | Correct the request from the API contract |
| 401 | Authentication missing or invalid | Check credential and authentication scheme |
| 403 | Access not permitted | Check the required authorization |
| 404 | Resource or path not found | Verify target, identifier, version, and URL |
| 405 | Method unsupported for the resource | Use a documented method |
| 409 | Conflict with current state | Inspect the resource and operation semantics |
| 413 | Request body too large | Use documented limits or supported batching |
| 429 | Rate or usage limit exceeded | Pace requests and apply documented backoff |
| 5xx | Server-side failure | Capture safe details and consider bounded retry |

### Use the response body and headers for detail
The status code is a summary. An error body may identify a missing field, invalid value, or rejected operation. A response header may include a request identifier, rate-limit information, retry guidance, or a location for an asynchronous task. Parse only the fields documented by the API, and do not assume every error body has one schema.

Avoid logging credentials and full sensitive payloads. Record the status, endpoint operation, safe request identifier, and a concise error message. Keep the original error available in controlled diagnostics when policy allows. This helps an operator distinguish a client defect from a service issue without exposing secrets.

## How it works in practice
For a failed device-list call, use a decision sequence:

```text
401 -> verify token and authentication header
403 -> verify the user's permission for the operation
404 -> verify base URL, API version, path, and device identifier
429 -> reduce request rate and follow retry guidance
5xx -> capture request ID and retry only under a bounded policy
2xx -> validate body or follow the asynchronous completion mechanism
```

If the API returns 202 for a maintenance request, do not report the device as changed. Read the documented task identifier and check its final state. If it returns 204, treat the operation as successful according to the API contract but do not attempt to decode an empty response as JSON. For 400, inspect the error body and compare each field with the request schema.

:::warning Common pitfalls
- Treating every 2xx status as completed work. 202 may only mean the request was accepted.
- Parsing JSON after a 204 with no body. Branch on the documented response before decoding.
- Confusing 401 authentication failure with 403 authorization denial. Check the credential first, then its permissions.
- Retrying a 400 response without changing the request. Fix the invalid parameter or format.
- Retrying 429 immediately. Reduce request pressure and apply the documented delay.
- Assuming a timeout is an HTTP 5xx response or proof that a write did not happen. Inspect transport details and operation safety.
:::

:::exam-lens Exam focus
- Classify status codes by success, redirection, client/request problem, or server problem.
- Distinguish 200, 201, 202, and 204 based on body and completion behavior.
- Choose a likely next step for 400, 401, 403, 404, 405, 409, 413, 429, and 5xx.
- Use API-specific response documentation and error details before deciding to retry.
:::

## Summary
- Status codes summarize the result category; the API contract gives operation-specific meaning.
- 202 can signal queued work, while 204 has no response body.
- Correct client errors instead of repeating the same request.
- Pace 429 responses and use bounded retries for appropriate transient failures.
- Separate HTTP responses from DNS, TLS, connection, and timeout failures.
