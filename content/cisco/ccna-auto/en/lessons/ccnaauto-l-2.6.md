---
id: ccnaauto-l-2.6
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.6]
title: "Interpret the status line, headers, and body of an HTTP response"
summary: "An automation script receives a response that has a successful status but does not contain the device data it expected."
scenario: "An automation script receives a response that has a successful status but does not contain the device data it expected. The operator must inspect the full HTTP response to determine whether the API returned an empty result, an asynchronous task reference, an unexpected media type, or a structured error."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/2-3-7-5/api-quick-start/
    title: "API Quick Start, Cisco Catalyst Center"
    checked: 2026-12-19
    expect: ["task-based response architecture", "GET requests are in JSON format"]
  - url: https://www.rfc-editor.org/rfc/rfc9112.html
    title: "RFC 9112, HTTP/1.1 message syntax"
    checked: 2026-12-19
    expect: ["status-line", "response to a HEAD request"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An automation script receives a response that has a successful status but does not contain the device data it expected. The operator must inspect the full HTTP response to determine whether the API returned an empty result, an asynchronous task reference, an unexpected media type, or a structured error. Reading only the status code is not enough to decide what the client should do next.
:::

:::predict A Catalyst Center change call returns HTTP 202 and JSON containing a task identifier, but no final device state. What does the client do next?
Treat 202 as accepted work, extract the documented task identifier, and query the task resource until it reaches a final state before reporting the change as complete.
:::

```oca-lab
{
  "id": "ccnaauto-2-6-response-inspection",
  "type": "branch",
  "title": "Inspect the full HTTP response",
  "start": "ccnaauto-2-6-response-inspection-start",
  "nodes": {
    "ccnaauto-2-6-response-inspection-start": {
      "prompt": "An API client reports success but cannot find device data. The captured response is HTTP 200, Content-Type application/json, with a task identifier in the JSON body.",
      "choices": [
        {
          "label": "Assume the device list is empty because the status is 200.",
          "verdict": "avoid",
          "outcome": "Avoid this response",
          "explain": "The task identifier indicates the body needs interpretation under the documented operation contract."
        },
        {
          "label": "Read the documented task reference and inspect its state resource.",
          "verdict": "best",
          "outcome": "Best next step",
          "explain": "The response body points to asynchronous work. Follow that reference before deciding whether device data is absent.",
          "next": "ccnaauto-2-6-response-inspection-followup"
        }
      ]
    },
    "ccnaauto-2-6-response-inspection-followup": {
      "prompt": "A later response has status 204 and no body. Which parsing behavior fits this evidence?",
      "choices": [
        {
          "label": "Run the JSON decoder and treat its parse error as an API failure.",
          "verdict": "avoid",
          "outcome": "Avoid this response",
          "explain": "A 204 response has no content to decode; a parser error would be a client handling defect."
        },
        {
          "label": "Handle the response as bodyless and skip JSON decoding.",
          "verdict": "best",
          "outcome": "Best next step",
          "explain": "The status and empty body agree. Continue according to the endpoint contract without parsing JSON."
        }
      ]
    }
  }
}
```

## What you need to know
### An HTTP/1.1 response has a status line, headers, and optional body
An HTTP/1.1 response begins with a status line that includes the protocol version and status code. Header fields follow and describe the response. A blank line separates the headers from the message body. The body may contain JSON, XML, text, binary data, or no content, depending on the operation and status.

The status line answers a broad question: did the server report success, redirection, a client error, or a server error? It does not describe the complete result. Headers and body add context. A client should preserve the status and relevant headers even when body decoding fails, because the status may still explain the operation result.

For example, an HTTP client may expose a status code of 200 and a JSON object with a `response` field. The `response` value could be an array of devices. If the array is empty, the request may have succeeded but matched no devices. The client should validate the expected schema and query scope instead of treating an empty array as a transport failure.

### Headers describe the representation and processing context
The `Content-Type` response header identifies the media type of the body, such as JSON. It guides decoding. Do not call a JSON parser before checking whether the body is JSON. A 204 response has no content body. Some errors return plain text, HTML from a proxy, or a JSON error object. Decode according to the response contract and handle parsing errors separately from HTTP status errors.

For a normal GET response with a body, `Content-Length` gives its length in bytes. A HEAD response can carry that same value while sending no body. A `Location` header can identify a created resource or an asynchronous task location. Other headers may carry a request ID, rate-limit information, or retry timing. Header names are case-insensitive in HTTP, but the client library may normalize how it presents them. Use the documented header name and avoid depending on display order.

Headers can reveal an unexpected intermediary. If an API request returns an HTML login page or proxy message with an unexpected content type, the request may have reached a gateway or authentication layer rather than the intended API operation. Preserve safe diagnostic headers and compare the host, TLS certificate, and proxy path with the expected environment.

### A body carries operation data or diagnostic detail
The body can contain the requested resource, a summary object, an error message, or a task reference. Read the API response schema. A top-level JSON object may wrap the useful values under `response`, `data`, or another documented property. Do not assume the field name is the same across products.

For an error, the body may explain which parameter was invalid or why a task failed. For an asynchronous operation, the immediate body may contain an identifier and state rather than the final result. Catalyst Center documents a task-based response architecture for PUT, POST, and DELETE operations. The client should follow the returned task URL or identifier as documented and inspect its final status before reporting a change as complete.

An empty body can be meaningful. It may be the expected result for a successful DELETE, or it may indicate that the operation did not return a representation. Distinguish an expected empty body from a truncated response, proxy error, or parsing bug by checking status, headers, request method, and the operation documentation.

| Response part | What it tells you | Example diagnostic use |
| --- | --- | --- |
| Status line | Protocol and broad result category | Separate success, client error, and server error |
| `Content-Type` | How the body should be interpreted | Avoid parsing HTML or empty content as JSON |
| `Location` or task header | Where a resource or asynchronous task can be checked | Follow a create or task-based operation |
| Request or rate headers | Correlation and retry context | Provide a request ID or respect retry guidance |
| Body | Resource data, operation state, or error detail | Validate schema and inspect the specific result |

### Interpret the parts together
Suppose a POST returns 202, a JSON body containing a task identifier, and a header with a task URL. The correct interpretation is that the request was accepted and the client should query the task endpoint. Reporting a device configuration change as complete at this point would be premature. If the task later reports failure, the client should capture the task error and stop or follow the documented recovery process.

If a GET returns 200 with a JSON array, validate each item and pagination metadata. If it returns 200 with an HTML body, investigate the response path and content type. If it returns 204, do not attempt JSON decoding. If it returns 4xx or 5xx, inspect the documented error body and retain the status and request ID for diagnosis.

## How it works in practice
Use a client library to inspect the separate response parts before deciding how to parse the body:

```python
response = requests.get(url, headers=headers, timeout=20)
status = response.status_code
content_type = response.headers.get("Content-Type", "")
request_id = response.headers.get("X-Request-ID")

if status == 204:
    result = None
elif "application/json" in content_type:
    result = response.json()
else:
    result = response.text

if status >= 400:
    raise RuntimeError(f"API failed with status {status}, request {request_id}")
```

Production code should use the API's actual header names and schema. Check for redirects if the client follows them automatically, and do not log sensitive body content. For a task-based operation, extract the documented task identifier and poll the task resource according to its contract. For a normal device-list GET, confirm that the top-level response contains the expected collection and that pagination is complete.

:::warning Common pitfalls
- Looking only at the status code and ignoring task identifiers or error details in the body.
- Parsing every body as JSON without checking `Content-Type` or whether a body exists.
- Treating HTTP 200 with an empty collection as a failed transport. Check the filter and scope.
- Treating HTTP 202 as completed work. Follow the task state until it reaches a final result.
- Ignoring request IDs and retry headers that can support diagnosis or safe retry timing.
- Logging the full body when it contains credentials, personal data, or sensitive device configuration.
:::

:::exam-lens Exam focus
- Identify the status line, response headers, and body in a response sample.
- Use content type and status to determine how to parse or whether a body exists.
- Distinguish a normal resource body, an empty success, an asynchronous task, and an error payload.
- Combine code, headers, and body details to select the next client action.
:::

## Summary
- The status line gives the broad result, while headers and body provide context and operation data.
- Use `Content-Type` and the API schema before decoding a body.
- A task reference means the client must check final completion separately.
- Empty results and empty bodies can be valid outcomes depending on the operation.
- Preserve safe request identifiers and error context while protecting sensitive data.
