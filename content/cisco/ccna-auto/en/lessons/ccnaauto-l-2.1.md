---
id: ccnaauto-l-2.1
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.1]
title: "Construct a REST request from API documentation"
summary: "An operations analyst needs a current device list for a change review."
scenario: "An operations analyst needs a current device list for a change review. The team has API documentation for Cisco Meraki Dashboard but no approved script yet. The analyst must identify the exact operation, required path value, authentication header, and response format before writing a client."
sources:
  - url: https://raw.githubusercontent.com/meraki/openapi/fb8015cc0f90d2c687af9ff0a7b2d13a672a4db6/openapi/spec3.json
    title: "Meraki Dashboard API v1.77.0 OpenAPI specification"
    checked: 2026-12-23
    expect: ["/organizations/{organizationId}/devices", "getOrganizationDevices"]
  - url: https://documentation.meraki.com/Platform_Management/Dashboard_Administration/Operate_and_Maintain/How-Tos/How_to_Use_the_Cisco_Meraki_Dashboard_API
    title: "How to use the Cisco Meraki Dashboard API"
    checked: 2026-12-23
    expect: ["Authorization: Bearer"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An operations analyst needs a current device list for a change review. The team has API documentation for Cisco Meraki Dashboard but no approved script yet. The analyst must identify the exact operation, required path value, authentication header, and response format before writing a client. The request should be read-only and limited to the intended organization.
:::

:::predict A change reviewer needs devices in organization 88421. The documented GET path is /organizations/{organizationId}/devices, authorization is Bearer, and the response schema is a device array. Which request should the analyst validate first?
Use GET /organizations/88421/devices with the documented Authorization: Bearer credential over HTTPS, then validate the returned device array and pagination against the specification.
:::

## What you need to know
### Treat the API reference as the request contract
REST API documentation describes resources, operations, parameters, authentication, and response behavior. Begin with the operation that meets the task. Do not select an endpoint only because its name looks close. Confirm the HTTP method, path, required path parameters, supported query parameters, required headers, and request body rules.

An operation such as `GET /organizations/{organizationId}/devices` uses a path parameter to select an organization. The braces mark a placeholder in the documentation, not literal URL text. Replace it with the identifier from an approved source. Do not substitute an organization display name unless the API explicitly documents that behavior. If a request supports filters or pagination, use only documented parameter names and values.

The method communicates the operation's intent. GET retrieves a representation. POST usually submits data or invokes an operation, depending on the API. PUT and PATCH update resources with different replacement or partial-update semantics, and DELETE removes a resource. Read the API's own description because endpoint behavior and idempotency details matter. A read-only inventory task should not use an update endpoint.

### Build the request from its separate parts
A request has a method, URL, headers, and sometimes a body. The URL combines a base address, a path, and optional query parameters. Headers carry metadata such as content negotiation and authentication. The body carries submitted data when the operation defines one. A GET request for a list normally has no JSON body unless its documentation explicitly requires one.

Keep path parameters and query parameters distinct. A path parameter identifies a resource or scope, such as an organization. A query parameter narrows, sorts, or pages a result when the API documents that feature. Query encoding should be delegated to a client library where possible. Manually concatenating untrusted values can break encoding and can change the meaning of the request.

Before calling an endpoint, verify the host and API version. A correct path on the wrong host can reach a different environment. The base URL, version, resource path, and identifier should come from approved documentation and configuration. Do not copy a URL from a browser address bar if it contains a user session or portal-only routing information.

### Read the response contract too
The API reference also describes successful responses, error responses, and returned fields. A request can receive a success status while the application still needs to validate the response shape. Check that the body has the expected top-level type and required fields before using it. Treat an empty list as different from a failed request.

Use the status code and headers as well as the body. A client should handle authentication failure, authorization denial, not-found results, throttling, server errors, and timeouts as distinct conditions. Do not retry every failure identically. Some failures need a corrected request or permission. A retry may be appropriate for a transient condition, subject to the API's guidance and operation safety.

For paginated results, inspect the documented mechanism. The API may use a cursor, page number, offset, limit, or a link header. Do not assume one product's paging scheme applies to another. A script that reads only the first page can silently produce an incomplete inventory, so the task must define whether it needs one page or the full result set.

| Request part | What to verify in the API reference | Example for a device list |
| --- | --- | --- |
| Method | Read, create, update, or delete semantics | `GET` |
| Path | Resource and required identifiers | `/organizations/{organizationId}/devices` |
| Query | Documented filters or page controls | Add only supported parameters |
| Headers | Authentication and content negotiation requirements | `Authorization` credential header |
| Body | Required fields and media type | Usually absent for this list request |
| Response | Status, schema, pagination, and error details | Validate the returned list before reporting it |

### Protect the request while diagnosing it
Avoid printing full authorization headers, tokens, or sensitive device records. Log the operation name, target environment, status code, request identifier if available, and a concise error reason. Keep a safe way to reproduce the request with a test organization or a sanitized fixture. Never put a real credential in source code or a lesson example.

## How it works in practice
The Meraki API documentation shows a GET operation for devices scoped to an organization. A Python client can keep the secret outside the source file, pass the organization identifier as a path value, and validate the response before using it:

```python
import os
import requests

api_key = os.environ["MERAKI_API_KEY"]
organization_id = os.environ["MERAKI_ORG_ID"]
url = f"https://api.meraki.com/api/v1/organizations/{organization_id}/devices"
headers = {"Authorization": f"Bearer {api_key}", "Accept": "application/json"}

response = requests.get(url, headers=headers, timeout=20)
response.raise_for_status()
devices = response.json()
if not isinstance(devices, list):
    raise ValueError("expected a device list")
```

The request uses GET and the documented resource path. The path value comes from configuration, while the credential comes from an environment variable. `raise_for_status` prevents the script from treating an HTTP error page as a valid device list. The code then checks the response's top-level shape. Production code should also confirm the required fields for each device and follow the API's pagination instructions if the task needs the complete organization inventory.

Before using the result in a change, compare the organization identifier with the change ticket. Confirm that the script targets the correct base URL and that its credentials have the needed read permission. Save only the information required for review. If the returned list is empty, record that as a valid empty result only after confirming the organization and permissions are correct.

:::warning Common pitfalls
- Sending the documentation placeholder literally, such as `:organizationId`. Substitute a validated identifier.
- Putting an identifier in the query string when the documented path requires it, or the reverse. Follow the operation signature.
- Guessing a query parameter or API version. Use names and values shown in the current API reference.
- Sending a body with an operation that does not define one. Match the method and request schema.
- Treating any HTTP response as a successful device list. Check the status and validate the body shape.
- Logging the authorization header to debug a failed call. Log safe request context and redact credentials.
:::

:::exam-lens Exam focus
- Read an API operation and select its method, path, path values, query parameters, headers, and body.
- Distinguish documentation placeholders from literal request text.
- Use response schemas and pagination details to decide whether the result is complete and usable.
- Match errors to the next action instead of retrying every request in the same way.
:::

## Summary
- API documentation is the contract for the operation and its request fields.
- Construct the method, host, path, query, headers, and body from documented values.
- Replace path placeholders with validated identifiers and keep credentials outside source code.
- Check the status, response shape, and pagination before using returned data.
- Confirm the target environment and scope before an automation workflow acts on the result.
