---
id: ccnaauto-l-2.5
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.5]
title: "Troubleshoot a REST API problem from evidence"
summary: "An inventory script that worked last week now fails when it requests one device by hostname."
scenario: "An inventory script that worked last week now fails when it requests one device by hostname. The operator has the HTTP status, request parameters, response body, and API reference. The goal is to isolate the failed layer before changing credentials or retry behavior."
sources:
  - url: https://developer.cisco.com/meraki/api-v1/errors/
    title: "Errors, Meraki Dashboard API v1"
    checked: 2026-12-19
    expect: ["missing a required parameter", "check the JSON-format error messages"]
  - url: https://developer.cisco.com/docs/catalyst-center/devices/
    title: "Devices, Cisco Catalyst Center API"
    checked: 2026-12-19
    expect: ["hostname", "device list"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An inventory script that worked last week now fails when it requests one device by hostname. The operator has the HTTP status, request parameters, response body, and API reference. The goal is to isolate the failed layer before changing credentials or retry behavior. A disciplined comparison often finds that a filter name or value changed while authentication and connectivity remain healthy.
:::

:::predict A hostname lookup now returns 400 with a JSON message naming an unsupported query parameter. A separate inventory call using the same host and credential returns 200. What should be checked first?
Compare the failing query parameter and endpoint version with the API reference, correct the unsupported parameter, and retain the successful call as evidence that connectivity and authentication are functioning.
:::

## What you need to know
### Start with evidence, not a guess
Record the failing operation, target host, HTTP method, path, safe query parameters, status code, response headers, and relevant error body. Capture a request identifier when the API provides one. Redact tokens and sensitive device data. Compare a failing request with a known successful request from the same environment, then change one variable at a time.

A status code narrows possible causes but does not identify every root cause. A 400 may point to a missing parameter or malformed payload. A 401 suggests authentication. A 403 suggests authorization. A 404 may indicate a wrong path, version, or resource identifier. A 429 points to request pacing. A 5xx suggests a server-side problem. The API's error body can be more specific than the status alone.

Do not begin by rotating credentials when the response is 400 or 404. Do not retry a 403 as if it were a transient outage. Do not increase concurrency when the service reports 429. Match the response to the next diagnostic step and use the exact API reference for the operation being called.

### Check the request against the operation definition
Verify the base URL and API version first. Then confirm the HTTP method, endpoint path, path parameters, query parameter names and types, required headers, and body schema. Pay attention to letter case and exact parameter spelling. An API can distinguish `platformId` from a similar name, and a filter can require a particular identifier rather than a display label.

Check how the client encodes query values. A manually concatenated URL can mishandle spaces, brackets, ampersands, or reserved characters. Prefer a library's parameter option. Confirm the request is sent to the intended organization or controller. Test the smallest read-only request that exercises the same endpoint, then add filters one at a time.

### Interpret response body and headers
Read the response body even when the status is an error. It may identify the invalid field, missing permission, or operation that failed. Check `Content-Type` before decoding the body. Some errors return plain text or no body. A JSON parser failure can be a secondary error that hides the original HTTP failure.

Inspect headers for request IDs, content type, pagination links, rate limit details, and retry guidance. A `Retry-After` header can tell a client when to try again. A request ID can help the vendor or internal platform team find server-side logs. Do not include an Authorization header or full secret-bearing body in a support ticket.

### Separate authentication, authorization, and resource scope
Authentication verifies who the caller is. Authorization determines what that identity may do. A valid API key can still receive a 403 for an operation outside its permission scope. A token can expire or be sent under the wrong header and cause a 401. Check the API's documented authentication scheme, the credential source, its rotation date, and its assigned permissions.

Scope can also be wrong even when the credential is valid. The identifier may refer to a different organization, site, device, or environment. Confirm it against the change ticket or approved inventory. A 404 does not always mean the server is broken. It may mean that the resource does not exist in the selected scope or that the URL is not the documented endpoint.

### Treat retry as a diagnosis choice
Retry only when the failure may be temporary and repeating the operation is safe. For a 429, reduce request rate and follow the vendor's backoff guidance. For a 503, a bounded retry can be appropriate. For a 400, correct the request. For 401, correct authentication. For 403, request the required permission. For a timeout on a write operation, check whether the server may have applied the change before sending it again.

Use a controlled reproduction. Begin with a read-only request in a test environment or a low-impact endpoint. Keep a request log that omits credentials. If the problem is specific to one input, compare its encoding and value with a known valid example. If the same documented request fails across multiple callers and environments, collect timestamps and request identifiers for service-side investigation.

| Evidence | Likely area to inspect | Useful next check |
| --- | --- | --- |
| 400 with a field error | Request schema or parameter | Compare names, types, and required fields with the API reference |
| 401 | Authentication | Verify credential source, header scheme, validity, and target environment |
| 403 | Authorization | Check the caller's role and operation scope |
| 404 | URL, version, identifier, or scope | Compare the path and resource ID with the documented operation |
| 429 | Rate limit | Coordinate callers, reduce concurrency, use documented backoff |
| 5xx with request ID | Service or upstream dependency | Capture safe details and use bounded retry if appropriate |
| Timeout without status | Network path or uncertain processing | Check DNS, TLS, connectivity, and whether a write may have completed |

## How it works in practice
For the failing hostname filter, inspect the request and compare it with Cisco Catalyst Center's devices guide. It documents the device-list endpoint and hostname filtering. Use a sanitized command to show the request parts and response without exposing a token:

```bash
curl --silent --show-error --include \
  --header "X-Auth-Token: ${TOKEN}" \
  --get "${BASE_URL}/dna/intent/api/v1/network-device" \
  --data-urlencode "hostname=${HOSTNAME}"
```

Confirm that the API reference uses `hostname` for this endpoint and that the value is the device hostname expected by that controller. Read the status and error body before changing the credential. If an unfiltered GET succeeds but the filtered request returns 400, focus on the query name, value, and encoding. If it returns an empty list with 200, the request may be valid but the hostname or scope may not match any device. Validate whether an empty result is expected before reporting success.

:::warning Common pitfalls
- Changing several request fields at once. Adjust one documented field and compare the result.
- Treating an empty 200 response as the same as a failed request. Validate whether the filter should match data.
- Logging tokens to make a request reproducible. Store a sanitized request and keep secrets in a secure environment.
- Retrying every status. Correct deterministic client errors and only retry transient failures under a bounded policy.
- Assuming 404 always means the API is unavailable. Check path, version, identifier, and scope.
- Repeating a timed-out write without checking whether the operation completed. Query state or operation status first.
:::

:::exam-lens Exam focus
- Use the response code, request, and API documentation together to isolate a likely cause.
- Separate request syntax, authentication, authorization, scope, rate, server, and transport failures.
- Choose a safe next diagnostic action rather than changing unrelated settings.
- Decide whether retry is appropriate and whether a write may already have succeeded.
:::

## Summary
- Capture safe details about the request, response, and environment before troubleshooting.
- Compare the request method, path, parameters, headers, and body with the exact operation reference.
- Use response bodies and headers for specific validation and support evidence.
- Distinguish authentication, authorization, resource scope, rate limiting, and service errors.
- Retry only when recovery is plausible and repeating the operation is safe.
