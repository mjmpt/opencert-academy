---
id: devops-l-5.1c
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-5.1]
lang: en
title: "Choose GET or POST for Junos REST RPCs"
summary: "Match the Junos REST method to the RPC count and request body, then validate the operation result."
scenario: "An integration must retrieve status for one RPC and submit a separate request containing multiple RPCs and XML input."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["supports GET and POST requests", "POST requests to submit information"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/example/rest-api-explorer-example.html
    title: "Example: Using the REST API Explorer"
    checked: 2026-12-19
    expect: ["execute multiple RPCs", "include XML data in the request body"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/task/rest-api-submitting-post-request.html
    title: "Submitting a POST Request to the REST API"
    checked: 2026-12-19
    expect: ["single or multiple RPC requests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A service assurance platform queries Junos device software information every hour. That operation uses one RPC and returns JSON. A later maintenance workflow must submit XML input and run more than one RPC as part of a request. The developer assumes GET is always for reads and POST is always for configuration writes. You need to correct that assumption and map each request to the documented Junos REST behavior.
:::

## What you need to know

### The Junos REST API exposes RPC operations

The Junos REST API is an HTTP interface that lets a client execute RPC commands on a Junos device and retrieve operation results. The REST service is configured under `[edit system services rest]`. The request identifies an RPC operation, and the response returns data or an operation result. The API can return XML, ASCII plain text, or JSON where supported.

The HTTP method is part of how the client submits the request. It does not by itself tell the operator whether the underlying RPC is harmless or changes configuration. A GET request can submit an RPC to retrieve information. A POST request can submit information through an RPC. Therefore, the client should follow the operation's requirements and inspect the response rather than infer impact from method names alone.

### GET submits a single RPC

Juniper documents GET for submitting RPC commands. A single operational RPC can be tested using GET when the request does not need a body or multiple operations. A software-information request is a typical read task. The client can request a supported response format and parse the returned software fields.

GET does not mean that no authorization is required. The request still reaches a Junos management service and runs with the permissions of the authenticated account. A read operation can reveal device version and topology details. Limit reachability and account access to the intended management systems.

### POST is needed for request data or multiple RPCs

Juniper states that POST is required when the client needs to execute multiple RPCs or include XML data in the request body. POST can also submit information through RPC operations. The request body must use an input format supported by the endpoint. Use REST API Explorer to inspect how the method, URL, input type, and body are represented.

Do not select POST simply because a request is considered a write, and do not assume GET is always the only read method. The method is determined by the documented REST operation requirements. For example, a single RPC may be called with GET, while a request that bundles multiple RPCs uses POST even if each operation is used for data collection. The body and operation together define what is being requested.

| Request case | Method guidance | Review question |
|---|---|---|
| One RPC without request body | GET can submit the RPC | Does this RPC and endpoint support the selected format? |
| Multiple RPCs in one request | POST is required | Are all operations necessary and supported? |
| XML input in the body | POST is required | Does the XML match the documented input schema? |
| JSON response to a single RPC | Choose method by RPC and request requirements | Is the response format supported and parsed correctly? |
| Configuration operation | Follow operation documentation and change controls | Has the candidate effect been reviewed and verified? |

### The response has multiple layers of meaning

The HTTP client should inspect the transport result, HTTP status, headers, body, and Junos RPC outcome. A failed connection means the request did not complete through the API. An HTTP authentication response means the client identity needs attention. A successful HTTP exchange may still contain an RPC error. A successful RPC can return data that is missing or different from the application's expectation.

Keep these states distinct in logs and reports. Do not mark the device healthy because an HTTP response arrived. Parse the body and validate required fields. If the operation returned no matching data, inspect the RPC result and the response structure before changing XPath or retrying the request.

## How it works in practice

Review these request headers from a lab trace. The first example requests software information. The second shows the beginning of a request with an XML body. Authentication headers and the payload are omitted from this trace.

```http
GET /rpc/get-software-information HTTP/1.1
Host: router.example.net
Accept: application/json
```

```http
POST /rpc HTTP/1.1
Host: router.example.net
Content-Type: application/xml
Accept: application/xml
```

The first request asks for a JSON response. The second specifies the input representation and the desired response format independently. Check the exact endpoint and payload against the device's REST API Explorer before sending a request.

For an hourly inventory request, use the method shown by the documented RPC endpoint and REST API Explorer. Request the supported output format, authenticate with a limited account, and parse only the required fields. A failure should identify whether it occurred at connection, authentication, HTTP request, RPC, or parsing stage.

For the maintenance operation with XML input and multiple RPCs, use POST. Build the body from reviewed XML data, verify that it is well formed, and compare the operation list with the change request. Use a lab device to confirm the response. For any operation that changes configuration, review the candidate effect through the documented workflow and check active device state after completion.

The production client should not blindly replay a POST after a timeout. It may have processed the operation before the response was lost. Reconnect and inspect state to determine the outcome before retrying. Record each device's status separately and preserve sanitized response information for the change record.

For a batch request, keep the RPC list as explicit data rather than constructing the URL from an unreviewed string. Validate that each operation is needed for the task and supported by the endpoint. If one operation fails, the response may contain details that are useful for the next action. Do not retry every operation as a group when only one result is uncertain. Read current device state and isolate the unresolved operation.

When a client selects XML, JSON, or plain text, preserve enough metadata to interpret the response later. Record the format requested, RPC name, device, and API status. Do not let a downstream parser assume that every device returns the same fields without checking. This is especially important when the job reports to a shared dashboard that treats missing data as a blank value.

:::warning Common pitfalls
- Treating GET as universally read-only and POST as universally configuration-changing. Inspect the RPC and input.
- Sending multiple RPCs or XML body data with a method that does not support the request form.
- Equating HTTP success with Junos RPC success. Inspect the body.
- Retrying a timed-out POST without checking whether the operation already completed.
- Assuming a JSON response determines which HTTP method is required.
:::

:::exam-lens Exam focus
- Explain when Juniper documents GET for RPC requests.
- Identify cases that require POST, including multiple RPCs and XML in the body.
- Distinguish the HTTP method from the operation's configuration impact.
- Interpret HTTP and Junos RPC results as separate status layers.
:::

:::predict A collection request contains one software-information RPC and no body. A maintenance request contains two RPCs and an XML payload. Which HTTP methods fit the documented request requirements?
Use GET for the single RPC without a request body when the endpoint supports it. Use POST for the request containing multiple RPCs and XML body data. Select the method from the request shape and documented endpoint behavior, not from an assumption that GET is always harmless or POST always changes configuration. Inspect the Junos response body and verify state before any retry after a timeout.
:::

## Summary

- Junos REST API uses HTTP to expose RPC operations.
- GET can submit a single RPC; POST is required for multiple RPCs or XML request data.
- Select methods based on the operation, body, and endpoint requirements.
- HTTP success does not prove that the Junos RPC succeeded.
- After a timeout, inspect device state before replaying a potentially state-changing request.
