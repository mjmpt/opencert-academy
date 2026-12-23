---
id: ccnaauto-l-3.5
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-3.9]
title: "Build code for documented Cisco API tasks"
summary: "A change workflow must check a Catalyst Center device, read a Meraki network value, and post a Webex update."
scenario: "A change workflow must check a Catalyst Center device, read a Meraki network value, and post a Webex update. The engineer needs one maintainable program while respecting the separate APIs, identities, schemas, and failure modes."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/quickstart/
    title: "Quickstart, Cisco Catalyst Center SDK"
    checked: 2026-12-19
    expect: ["API operations using simple terms aligned with the API docs", "CatalystCenterAPI"]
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
## Scenario
A maintenance workflow needs information from several Cisco services. It checks a device in Catalyst Center, reads organization inventory from Meraki Dashboard, and posts a concise status update to Webex. The code should present one clear workflow to the operator, while each API call follows its own documentation and authentication model.

## What you need to know
### Start from an explicit operation plan
Write down the sequence before coding: identify the change record, validate the target device, read required state, perform any approved change, check completion, and report the result. For each step, record the platform, operation, resource identifier, required permission, expected response, and failure action. This plan prevents a script from accidentally substituting a similar endpoint from another product.

Find every operation in the current API reference. Confirm the API version, method, path, parameters, request schema, response fields, status codes, and pagination. If an SDK exists, map the documented operation to its method and verify package support. Do not mix a generated method from one release with a payload example from another. For an operation without SDK coverage, a small direct HTTP call can be used, but its contract should be explicit and reviewed.

### Keep clients separate and consistent
Each Cisco platform may use its own base URL, API version, credential, header, and response wrapper. Create a small client or function per service. Put platform-specific details inside that boundary, and return a normalized result to the orchestrator. A Meraki device record and a Catalyst Center device object can both contain a hostname but have different identifiers and fields. Preserve their source IDs and do not treat them as interchangeable.

Configuration should be explicit. Load each credential from a protected runtime secret source. Avoid one generic token variable if it can be confused across services. Give each client a bounded timeout, certificate validation, and safe request logging. Use separate sessions or SDK objects when authentication and headers differ. Do not attach a Webex token to a Meraki request simply because both use HTTP.

### Validate inputs and outputs at service boundaries
Before a request, validate that the organization, network, device, and change ticket match the intended environment. A value from a user should not be used directly as an API path or policy name without validation. Use the platform's stable identifiers, not a display label when the API expects an ID.

After a response, check the HTTP result and then the API schema. A 200 response may contain an empty list or a wrapper. Confirm required fields and pagination. A write response can report a task rather than final state. Poll or fetch the documented resource until completion, with an overall deadline. If a call fails, stop dependent operations unless the workflow explicitly supports a safe fallback.

Normalize result states such as `completed`, `rejected`, `pending`, and `unknown`, but retain the raw platform status for diagnosis. Do not convert an exception into an empty success object. Report which service and step failed, along with a safe request identifier. Protect device configuration and personal data in the result.

### Model dependencies and partial failure
Cross-platform work is not one transaction. Catalyst Center can complete a network task while a Webex notification fails. A Meraki read may succeed before a Catalyst Center write is rejected. Track each step independently. On restart, inspect prior state and avoid repeating actions that may have completed. Store an idempotency key or task identifier when the API supports it.

Define the order from dependencies. Read-only checks usually precede writes. An external notification often follows verified completion, not mere request acceptance. If the workflow makes a change on one platform and a later step fails, decide whether to retry only the failed step, compensate the completed change, or stop for an operator. Never automatically roll back an unrelated platform action without an approved plan.

For concurrent work, bound parallel calls and respect rate limits. A high fan-out request can overload a controller or account quota. Group operations by platform where this reduces overhead, while preserving per-target error reporting. Use a queue when the number of tasks is large or when platform response time varies widely.

### Test contracts without relying on production
Unit tests can replace the HTTP transport or SDK client with controlled responses. Verify method selection, resource paths, headers, query values, payload, and handling of 401, 403, 404, 429, 5xx, timeout, malformed JSON, and task failure. Assert that logs do not include secret strings. Test empty results and multiple pages so the code does not confuse them with a successful full inventory.

Integration tests should run in Cisco sandboxes or approved test organizations with dedicated credentials and disposable resources. Include cleanup steps. Verify version-specific response shapes. A sandbox is not identical to production, so keep a production preflight that confirms the base URL, organization, change approval, and target list before write operations.

Use a dry-run mode to show resolved resources and intended operations without sending writes. The dry run should be accurate about what it checked and what it skipped. It must not claim that a change would succeed merely because local input validation passed. For a real run, emit a concise audit record with operator or job identity, approved change ID, target IDs, step outcomes, and timestamps.

| Design element | Implementation choice | Reason |
| --- | --- | --- |
| API mapping | One reference-backed function per platform operation | Keeps product contracts explicit |
| Credentials | Distinct runtime secrets per service | Prevents cross-service credential confusion |
| Results | Validate schema, then normalize status | Gives the workflow stable decisions without hiding errors |
| Long-running work | Track task IDs to terminal state | Separates accepted work from completed work |
| Recovery | Persist each step and inspect before restart | Avoids duplicate writes after partial failure |
| Verification | Unit tests plus sandbox integration tests | Exercises contracts without production impact |

## How it works in practice
The workflow first resolves the approved target in Catalyst Center and checks reachability. It then reads the relevant Meraki organization resource using the documented organization and device identifiers. If both preconditions pass, it submits the approved change through the platform that owns that setting. The script waits for final task status, reads back the changed value, and only then posts a Webex message with the change ID and outcome.

If the write succeeds but Webex returns 429, the network change remains completed. The notification step should use bounded backoff and eventually create an operator-visible delivery failure, not repeat the network write. If the script times out while the controller is processing, it should look up the task or current resource before resubmitting. This is the difference between retrying a report and retrying an uncertain state change.

## Common pitfalls
- Reusing one platform's base URL, token, or resource ID with another API.
- Coding from an endpoint name without checking its current schema and permissions.
- Treating a method return or 202 response as completed configuration.
- Converting timeouts and API errors into empty lists or success values.
- Repeating all steps after a partial failure instead of inspecting completed work.
- Sending an unverified notification before the change is complete.
- Testing write behavior with production credentials or uncontrolled targets.

## Exam focus
- Translate Cisco API documentation into code for network and Webex tasks.
- Keep product-specific authentication, resources, and response validation separate.
- Use SDKs where supported and direct HTTP only for documented operations.
- Handle long-running task state, pagination, rate limits, and partial failures.
- Verify outputs and protect credentials in logs and messages.

## Summary
- A cross-platform workflow is a sequence of separate API contracts.
- Keep clients, credentials, IDs, and schemas scoped to each service.
- Validate request inputs and response structures at each boundary.
- Persist step outcomes and inspect state before retrying uncertain writes.
- Test in isolated environments and notify only after verified completion.
