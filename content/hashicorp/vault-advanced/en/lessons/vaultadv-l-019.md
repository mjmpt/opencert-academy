---
id: vaultadv-l-019
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-2b
lang: en
title: Read and correlate Vault audit events
summary: Interpret request and response entries, identify principals and paths, and reconstruct an API transaction
  using the request ID.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/audit/schema
  title: Audit log entry schema (HashiCorp)
  checked: '2026-12-13'
  expect:
  - individual JSON objects separated by line breaks
  - included in both entries
- url: https://developer.hashicorp.com/vault/docs/audit
  title: Audit Devices (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Audit logs record the details of every request
  - Vault refuses to service the corresponding API request
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional healthcare provider receives an alert that a service identity read a production database credential outside its normal deployment window. The security analyst has audit records from two devices, and needs to determine which API operation occurred, whether it succeeded, and which identity made it. The team must preserve evidence without treating a repeated copy as a second Vault request.
:::

## What you need to know

### Audit records describe API activity

Vault audit devices record API requests and responses in detail, with a small set of documented exceptions. The records are distinct from operational logs. Operational logs describe the Vault server process, including process errors and configuration warnings. Audit logs describe API activity. A process warning about disk pressure may explain an incident, but it does not identify a client request. A request record can show the API path, operation, authenticated principal, namespace, and related response.

Audit logging is disabled on a newly initialized cluster. An operator enables one or more audit devices through the Vault API, CLI, or an automation tool. A configured device can be a file, syslog destination, or socket. Device choice affects transport and collection, not the basic meaning of an audit entry. The central analysis system should retain raw records and parsing metadata so responders can reproduce their conclusions.

### Request and response pairing

Vault writes each audit entry as an individual JSON object separated by line breaks. The `type` field distinguishes `request` from `response`. The `request` object is present in both records. Its `id` value is the correlation key for pairing the response with the request. Timestamps can differ because the response is recorded after processing. Do not join records solely by adjacent line position or by a narrow time window. Concurrent requests interleave, devices can deliver at different speeds, and clocks can differ between collection systems.

The request entry captures what Vault received. Its `operation` and `path` identify the requested action and endpoint. `remote_address` and `remote_port` describe the network peer observed by Vault. `mount_point` and `mount_type` identify the mount involved. The `auth` object carries information about the authenticated principal when relevant. The response entry can include response data and an `error` field. The `error` field is omitted for successful transactions, so absence of `error` is meaningful only when inspecting the matching response, not an isolated request record.

Authentication fields require careful interpretation. `display_name` is a human-readable token label and may fall back to `token`. The accessor and client token values are HMACed by default. This protects the raw token value while allowing repeated appearances of the same value to be compared within audit data. HMAC is not encryption for later recovery. Do not configure token accessor hashing off merely to make dashboards easier to read. Prefer entity identifiers, display names, path, operation, and approved identity metadata, while remembering that metadata quality depends on the authentication workflow.

An audit event is not automatically proof of malicious intent. A read of a sensitive path could be a valid deployment action, an operator check, or misuse of a credential. Establish expected owner, caller workload, time, source address, and change record before deciding. Conversely, an allowed response does not establish that the action was approved. Authorization and business approval are different questions.

### Raw data and transformed data

Vault applies keyed hashing to selected sensitive values in audit records. Some request and response fields can contain sensitive data. The audit schema describes fields and types, but a monitoring pipeline should avoid copying every raw payload into broad-access dashboards. Restrict access to the original records, protect transport and storage, and define retention based on incident response and policy needs. Treat a redacted or transformed view as an analysis convenience, not as the authoritative evidence.

When multiple devices are enabled, each receives audit entries. The monitoring system may therefore see duplicate records. HashiCorp documents `.request.id` as the deduplication basis. Deduplicate carefully across copies, but preserve which devices supplied each copy. A record missing from one device does not prove Vault did not handle the request because the system guarantees a successful write to at least one enabled device, not necessarily every device. Comparing destinations can reveal a collection-path problem.

| Field or property | Useful interpretation | Caution |
|---|---|---|
| `type` | Separates request from response record | Analyze both sides of a transaction |
| `request.id` | Pairs request and response; deduplicates copies | Retain device provenance |
| `request.path` and `operation` | Shows endpoint and intended action | Does not alone prove business authorization |
| `auth.display_name` | Human-readable token label | Can be generic or stale |
| `auth.entity_id` | Identity entity associated with caller | May be absent for some requests |
| `error` on response | Indicates a returned failure when present | Request-only records cannot establish outcome |
| `remote_address` | Peer address observed by Vault | Proxies and NAT can affect attribution |

## How it works in practice

The on-call analyst receives copies of a request from local file and remote syslog collection. These abbreviated records are synthetic examples for analysis:

```json
{"auth":{"display_name":"kubernetes-prod-api","entity_id":"ent-7"},"request":{"id":"req-81","operation":"read","path":"kv/data/payments/db","remote_address":"10.20.4.18"},"time":"2026-12-13T02:11:04.100Z","type":"request"}
{"auth":{"display_name":"kubernetes-prod-api","entity_id":"ent-7"},"request":{"id":"req-81","operation":"read","path":"kv/data/payments/db","remote_address":"10.20.4.18"},"response":{"data":{"data":{"username":"svc-payments"}}},"time":"2026-12-13T02:11:04.142Z","type":"response"}
```

First, preserve the source objects and note their collector and device. Next, group by `request.id`, not by record order. There is one request and one response for `req-81`. Read the request fields: the operation is `read`, the path is the database credential path, and the display name and entity ID identify the token and associated entity. Check the response for an `error`; this example has response data and no error field, so the API call appears successful. The response data is sensitive. Do not paste it into a general incident ticket. Record only the minimum evidence required, such as path, event time, and approved identity reference.

Then validate context. Compare the timestamp with the deployment calendar and workload schedule. Resolve `10.20.4.18` through approved inventory, accounting for any proxy in front of Vault. Ask the workload owner whether the read was expected. Compare identity metadata and normal request profile. If the record is a duplicate from two devices, preserve both device references but count the API transaction once in a request-volume dashboard. If one destination lacks the record, open a pipeline or device-health investigation separately from the authorization investigation.

The analyst should avoid inferring that the person named by a service account performed the request. A token display name is an attribution clue, not a human identity assertion. The workload may be shared or compromised. Correlate with orchestrator events and access logs under their own evidence controls. Avoid changing the Vault policy during evidence collection unless containment requires it and the incident commander approves the action.

A useful investigation worksheet separates observed facts from hypotheses. Observed facts include the request ID, API path, operation, timestamps, entity identifier, error status, and device provenance. Hypotheses include which person initiated the call, why it occurred, and whether the activity was approved. Assign each hypothesis an independent evidence source. For example, an orchestrator audit trail can link a workload identity to a deployment, while a change record can show authorization. Neither source should overwrite the original Vault event.

```oca-lab
{
  "id": "vaultadv-l-19-case-branch",
  "type": "branch",
  "title": "Reconstruct an audit transaction",
  "prompt": "Review all evidence in each node before choosing. Each decision has one best response and one response to avoid.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The export contains a request and response with the same request.id. The response was delivered before the request line, and a second device has a copy of the request only. What should the analyst do?",
      "choices": [
        {
          "label": "Treat the response as unrelated because it arrived first, then count the request as failed.",
          "verdict": "avoid",
          "outcome": "Arrival order creates a false failure record.",
          "explain": "Delivery order is not a transaction key and request-only evidence cannot establish the outcome."
        },
        {
          "label": "Pair by request.id, inspect the matching response, and preserve which device supplied each copy.",
          "verdict": "best",
          "outcome": "The request and response are paired by their shared identifier.",
          "explain": "The ID correlates the transaction while provenance preserves collection evidence.",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "The matching response has no error field and contains response data. The request names a service identity and sensitive path, but no change record is attached. What conclusion is supported?",
      "choices": [
        {
          "label": "The API response appears successful; validate workload ownership and approval independently before attributing the action or intent.",
          "verdict": "best",
          "outcome": "The API result is separated from approval evidence.",
          "explain": "This conclusion separates response outcome from authorization and human attribution."
        },
        {
          "label": "The named service identity proves its owner personally approved and performed the read.",
          "verdict": "avoid",
          "outcome": "The attribution to a person is unsupported.",
          "explain": "A display name is not proof of a person or business approval."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault operations exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::predict Two audit records share request.id req-81, but the response line appears first in the collector export and has no error field. What can the analyst conclude, and what is the next check?
The line order does not determine transaction order. Pair the response and request by request.id, retain each record's source-device provenance, and inspect the matching response as the evidence of outcome. Absence of an error in that matching response supports a successful API response, while the request alone would not. The analyst should then validate the path, caller context, timestamp, and approval through independent records before attributing intent.
:::

:::warning Common pitfalls
- **Treating a request record as proof of success.** Pair it with the response using `request.id` and inspect the response error.
- **Assuming adjacent lines belong together.** Concurrent API calls can interleave and collectors can reorder records.
- **Counting every device copy as a separate API call.** Deduplicate by request ID while retaining device provenance.
- **Turning off HMAC for readable dashboards.** Use safe identity fields and controlled lookup procedures instead of exposing token values.
- **Equating a display name with a person.** Validate workload ownership, authentication context, and source network.
- **Using operational logs as an audit trail.** Process diagnostics and API transaction records answer different questions.
:::

:::exam-lens Exam focus
- Distinguish Vault audit entries from server operational logs.
- Pair request and response records by the request object's ID.
- Interpret path, operation, auth context, timestamps, and response errors together.
- Explain duplicate records across devices and deduplicate without losing provenance.
- Treat HMACed token identifiers and sensitive response data carefully.
:::

## Summary

- Audit records describe Vault API requests and responses, while operational logs describe the server process.
- Each JSON line is an individual entry, and request and response entries share `request.id`.
- The response entry is needed to assess outcome and returned errors.
- Multiple devices improve collection resilience but can create duplicate copies.
- Use request ID to correlate and deduplicate, while preserving device source information.
- Identity labels and source addresses are evidence to validate, not final proof of human intent.
