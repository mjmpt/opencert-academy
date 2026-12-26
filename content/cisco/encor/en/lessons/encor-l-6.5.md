---
id: encor-l-6.5
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.5]
lang: en
title: "Interpreting REST API response codes and payloads"
summary: "Status families separate success, client faults and server faults at a glance. Verb plus code determines whether creation evidence is complete. Error payloads name the model path and cause for client failures. Token expiry recovers by renewal while invalid payloads need correction. Read back state governs safe retries after ambiguous mutating outcomes."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8040.txt
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-12-10
    expect: ["RESTCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8259.txt
    title: "RFC 8259, The JavaScript Object Notation Data Interchange Format (IETF)"
    checked: 2026-12-10
    expect: ["JavaScript Object Notation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An overnight automation run reports partial success across forty routers. The operator opens the log and finds a mixture of 200, 201, 204, 400, 401, 404 and 500 responses carrying JSON error bodies. Several devices changed correctly while others failed for unrelated reasons. The engineer must classify each outcome from status code and payload, decide which failures need code fixes, which need credentials and which need device investigation. The lesson turns raw HTTP evidence into an actionable triage table.
:::

## What you need to know

### Status code families state the outcome class

HTTP status codes group into families with stable meanings. 2xx responses indicate success for the requested operation, with distinctions among 200 OK, 201 Created and 204 No Content. 4xx responses indicate client side problems such as malformed requests, authentication failure, authorization denial, missing resources or conflicts. 5xx responses indicate server side faults where the device or controller failed to complete a valid request. RESTCONF and controller APIs use those families consistently, so a triage habit starts by family before reading the body. A 401 response means authentication did not succeed, however elegant the payload was. A 404 response means the addressed resource path did not resolve under the API model. A 500 response means the server side failed and retries or vendor investigation may be needed. Exam stems embed codes beside payloads and expect the family meaning first. Reading the body second refines the cause inside the family. Reversing that order wastes time on device logic for an authentication failure

### Success codes differ by verb and outcome

GET requests commonly return 200 with a representation when data is retrieved. POST operations that create a resource often return 201 with a location or created representation. PUT operations that replace a resource may return 200 or 204 depending on API design. DELETE operations commonly return 204 with no body when removal succeeds. PATCH operations follow the resource convention of the platform. Exam questions test verb plus code pairing rather than code memorization in isolation. A 201 response to a creation POST is healthy. A 204 response to a creation attempt that expected a returned identifier is incomplete evidence. A 200 response with an empty or error shaped body requires payload reading because some APIs embed application errors in success transports, although well designed RESTCONF behavior uses status codes faithfully. The operational habit is to log method, URI, token identity scope, status and response body hash or excerpt for every call. That record lets the next operator classify partial success without rerunning a mutating request blindly

### Error payloads name the model and field at fault

Error bodies in JSON APIs commonly carry an errors array with a code, message, path or details object. RESTCONF error encoding follows YANG modeled error structures with error type, tag and message concepts. Controller APIs return vendor shaped error fields with message and severity data. The diagnostic value sits in those fields. A 400 response naming an invalid enum value points at payload construction. A 400 response naming a missing required leaf points at model completeness. A 403 response with a scope message points at authorization rather than syntax. A 404 response naming the resource path points at URI construction or model version mismatch. A 409 style conflict or validation failure points at state preconditions. Exam payload reading asks students to select the cause named by the error object rather than the most dramatic cause available. Copying the exact error excerpt into the ticket preserves that evidence for the API owner. Retrying a malformed request unchanged only reproduces the same classification faster

### Retry policy follows failure family

Safe retry behavior depends on why the call failed. Authentication expiry failures recover by obtaining a fresh token and retrying once. Transient 5xx failures may recover with backoff where the operation is idempotent or safely repeatable. Malformed payload failures never recover by repetition and need construction fixes. Authorization failures need identity or scope changes approved through the owning team. Resource missing failures need path correction against current API documentation for the platform release. Mutating operations complicate retries because a timeout can hide whether the device applied the change before the connection broke. Verification reads current device or controller state before repeating a PUT, POST or deployment action. That read back discipline prevents duplicate resources and conflicting writes during incident recovery. Exam options that prescribe blind retry for every failure ignore idempotency and state. Naming family, idempotency and read back verification in the answer is the complete triage pattern the objective expects

## How it works in practice

The overnight run log is classified call by call. The HTTP excerpts below show a successful create, an authentication failure, a model validation failure and a server fault with their JSON bodies preserved.

```text
POST /restconf/data/ietf-interfaces:interfaces HTTP/1.1
HTTP/1.1 201 Created
{"ietf-interfaces:interface": {"name": "GigabitEthernet0/0/2"}}

PUT /restconf/data/intf HTTP/1.1
HTTP/1.1 401 Unauthorized
{"errors": {"error": [{"error-message": "token expired"}]}}

PUT /restconf/data/intf HTTP/1.1
HTTP/1.1 400 Bad Request
{"errors": {"error": [{"error-tag": "invalid-value", "error-path": "/mtu"}]}}

GET /dna/intent/api/v1/network-device HTTP/1.1
HTTP/1.1 500 Internal Server Error
{"message": "inventory service unavailable, retry later"}
```

Each excerpt receives a different action from the same triage pass. The 201 creation is accepted as success and confirmed with a read back check. The 401 token expiry is recovered by the token renewal path and retried once. The 400 invalid value response names the mtu path, so the payload builder is corrected rather than the device investigated. The 500 inventory fault is queued for backoff retry after a state check confirms no partial write occurred. Four codes produce four distinct owners and actions, which is the operational value of reading status families first.

The overnight report is then rewritten from raw codes into device outcomes. Devices with 2xx outcomes show verified read back state. Devices with 4xx outcomes list the named cause in the error body. Devices with 5xx outcomes list retry state and final verification. That report lets management see genuine partial success accurately instead of a single percent number hiding authentication expiry across half the estate. Exam answers follow the same structure: family, payload cause and safe next action per outcome

### Comparison

| Status family | Meaning in one line | First action |
| --- | --- | --- |
| 2xx success | Operation completed for this verb | Read back state and record outcome |
| 400 validation | Request malformed or model invalid | Correct payload path named in error body |
| 401 or 403 | Authentication failed or authorization denied | Renew token or fix scope through owner |
| 404 missing resource | Addressed path did not resolve | Correct URI against current model documentation |
| 5xx server fault | Server failed to complete the request | Check state, backoff retry where safe, escalate |

:::warning Common pitfalls
- Debugging device configuration logic for a 401 token expiry response.
- Retrying a 400 invalid value payload unchanged until the estate log fills with copies.
- Repeating a mutating POST after a timeout without reading back current state first.
- Treating every 2xx code as identical when verb and created resource details matter.
- Discarding error bodies that name the exact model path at fault.
:::

:::exam-lens Exam focus
- Classify outcomes by status family before reading payload details.
- Pair success codes with HTTP verbs and created or empty response bodies.
- Extract cause from error type, tag, path and message fields in JSON bodies.
- Apply retry only where failure family and idempotency make repetition safe.
:::

:::predict A POST returns 201 for one router. Another returns 401, and a third times out after a PUT that may have applied. What is the safe next action for each outcome?
Record the 201 as successful creation. Renew or verify authorization for the 401. Read back the third router state before repeating the PUT because the timeout leaves the mutation outcome uncertain.
:::

## Summary

- Status families separate success, client faults and server faults at a glance.
- Verb plus code determines whether creation evidence is complete.
- Error payloads name the model path and cause for client failures.
- Token expiry recovers by renewal while invalid payloads need correction.
- Read back state governs safe retries after ambiguous mutating outcomes.
