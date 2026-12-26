---
id: devops-l-2.1d
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-2.1]
lang: en
title: "Compare NETCONF and the Junos REST API"
summary: "Choose a management interface based on client requirements while preserving Junos permissions and verification."
scenario: "A team is standardizing automation for a new REST integration while existing PyEZ jobs use NETCONF."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["NETCONF and the Junos XML APIs", "user account access privileges are enforced"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["REST-based interface", "supports GET and POST requests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A network operations group has existing PyEZ jobs that connect to Junos devices through NETCONF. A new inventory service uses an HTTP client and proposes switching every task to REST. The change would affect device setup, error handling, and reporting. You must compare the interfaces by their role and client fit rather than treating one as universally better.
:::

## What you need to know

### NETCONF is a management protocol

NETCONF provides structured management operations for network devices. PyEZ uses NETCONF and Junos XML APIs to manage devices remotely. This is a natural fit for Python automation that already uses PyEZ methods for facts, RPCs, and configuration. The client must establish the NETCONF service and authenticate with a Junos account that has appropriate permissions.

NETCONF carries operations and structured data. It does not define the team's inventory, approval policy, or job schedule. PyEZ supplies client abstractions that help a Python program use Junos operations. The Python process runs on the management host; remote PyEZ management does not require Python on the device.

### REST provides an HTTP interface to RPCs

The Junos REST API exposes RPC operations through HTTP. The REST service is configured under `[edit system services rest]`. An HTTP client can use GET or POST to submit operations, and Junos can return data in XML, ASCII plain text, or JSON where supported. REST API Explorer helps test calls and inspect request or response data.

REST may fit an application whose existing components use HTTP clients and JSON parsing. The HTTP transport is familiar to many integration platforms. However, the REST API still invokes Junos operations and uses device access controls. A REST request is not automatically safer or more limited than a NETCONF request.

### Compare client needs and device behavior

The choice depends on the surrounding system. A Python job that already uses PyEZ can keep NETCONF rather than adding a second device client. An HTTP service that needs to call a Junos RPC can use REST if the service is enabled and reachable. A team may use both interfaces for different clients, but must manage their access paths and accounts consistently.

| Factor | NETCONF with PyEZ | Junos REST API |
|---|---|---|
| Client fit | Python automation using PyEZ | HTTP clients and service integrations |
| Management model | Structured management protocol with Junos XML APIs | HTTP requests that execute RPC operations |
| Data handling | XML and Junos-specific client objects | XML, text, or JSON formats where supported |
| Device requirement | NETCONF service and authorized account | REST service and authorized account |
| Common diagnostic | Session refusal, protocol or RPC error | HTTP transport/status plus RPC response body |
| Shared requirement | Validate targets, least privilege, review, and verify | Validate targets, least privilege, review, and verify |

### Permissions and errors remain important

Junos account access privileges are enforced for PyEZ. REST operations also require appropriate device permissions. Changing the client interface does not remove role-based restrictions. Use accounts that fit each job. Avoid a shared administrator account simply because it works with both clients.

The error layers differ in presentation. A NETCONF connection refusal can indicate that the service is unavailable or connection capacity is exceeded. A REST client may receive a connection error, HTTP authentication error, or a Junos RPC error in the response body. Both approaches need error classification and state readback after an uncertain configuration outcome.

Use the interface that the client can support and the device can expose securely. Do not migrate a stable automation job just to use a newer client. If a team adopts REST, validate authentication, TLS trust, reachability, request formats, response parsing, and logging. If it keeps NETCONF, validate session availability, PyEZ compatibility, permissions, and structured result handling.

Migration has costs beyond replacing a connection library. The team must compare how the new client represents RPCs, reports errors, manages timeouts, and verifies a configuration operation. A REST request may expose status through HTTP and a Junos operation result in the body. A PyEZ workflow may raise a connection or RPC exception. The migration plan should preserve those distinctions in a common report so operators do not lose diagnostic detail.

The team should also avoid enabling every management service on every device by default. Identify which job needs which service and limit the management path. If REST is enabled for one integration, document the owner and target group. If NETCONF is used by multiple PyEZ jobs, manage connection concurrency and credentials. Review service access when jobs are retired or moved to another host.

## How it works in practice

For the Python report job, keep PyEZ and NETCONF because the task already uses device facts and Junos RPC methods. Configure NETCONF access for the management host, use a read-only account, and record a per-device result. The inventory platform can consume the report output through its existing API without changing device access.

For the service integration, enable the Junos REST API on the devices or management segment approved for that client. Use an HTTP library to request a specific RPC, parse the expected response, and separate transport status from operation status. Test with the production service identity and network path before rollout. Do not rely only on an Explorer session from an administrator workstation.

If both interfaces are active, maintain one access inventory showing which jobs use which interface and account. Limit reachability to intended management hosts. Review logs to ensure neither client stores secrets. During a failure, identify which interface and request path the job used before troubleshooting the device itself.

:::warning Common pitfalls
- Treating REST as a replacement for NETCONF in every workflow. Fit the interface to the client and operation.
- Assuming PyEZ installs or runs on the Junos device. It is a remote Python client.
- Assuming an HTTP interface bypasses Junos user permissions. Device access controls remain relevant.
- Checking only HTTP success for REST. Inspect the Junos RPC response.
- Maintaining different access policies for two interfaces without documenting which job uses each.
:::

## Case evidence and diagnosis

Selection should be based on the client contract and evidence from a controlled pilot. In this case the existing PyEZ job already authenticates through the approved NETCONF service, returns structured data, and has an established review path. The proposed integration requires HTTP libraries because its scheduler already communicates with a REST gateway. Those are different constraints, not evidence that one interface is universally safer or more capable. A competing explanation for the new team's preference is familiarity with HTTP tooling. That matters for support, but does not remove the need to confirm that the Junos REST service is enabled, reachable from the management segment, and supported on the target release. Another explanation for a failed pilot is permission mismatch. Check the service account's authorized operations before attributing a denial to REST itself. Keep both clients under the same least-privilege review, inventory scope, and change ticket. Compare one read-only operation and record response shape, error reporting, authentication handling, and operational ownership. Only after those facts are known should the team settle on a standard. Preserve the existing route until the new integration demonstrates equivalent evidence and support coverage.

```oca-lab
{
  "id": "devops-l-2.1d-branch",
  "type": "branch",
  "title": "NETCONF pilot path",
  "prompt": "Use the case evidence to select a safe administrative decision at each step.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The nightly inventory read works over PyEZ and NETCONF. A proposed REST replacement has no successful read on the target release yet. Which job should supply tonight’s report?",
      "choices": [
        {
          "label": "Keep the approved PyEZ NETCONF job for the current read, while the REST team validates service access and support on one pilot.",
          "next": "second",
          "verdict": "best",
          "outcome": "Existing operations retain a known support path",
          "explain": "The evidence supports continuity while the new integration proves its service prerequisites and response handling."
        },
        {
          "label": "Replace every job with REST immediately because HTTP is familiar to the integration team.",
          "verdict": "avoid",
          "outcome": "The migration outruns the pilot evidence",
          "explain": "Familiarity does not verify endpoint availability, authorization, error handling, or operational ownership."
        }
      ]
    },
    "second": {
      "prompt": "The pilot now reaches the REST service but receives an authorization error for the inventory read. What should the integration owner compare?",
      "choices": [
        {
          "label": "Grant the service account broad administrator access to remove the authorization error.",
          "verdict": "avoid",
          "outcome": "The proposed permission exceeds the task",
          "explain": "An authorization failure calls for privilege review against the requested read, not blanket access."
        },
        {
          "label": "Compare the REST operation mapping and approved account privileges, then repeat the same read-only request.",
          "verdict": "best",
          "outcome": "The pilot isolates the access contract",
          "explain": "A controlled retry distinguishes an operation mapping issue from unsupported service behavior while retaining least privilege."
        }
      ]
    }
  }
}
```

:::predict During a pilot, a REST request reaches the router and returns an authorization error. The same account can read the requested value through the established PyEZ NETCONF job, and service logs show the REST endpoint is enabled. Should the team abandon REST as incompatible?
No. The evidence isolates the difference to authorization for that operation or service path, not basic REST compatibility. Have the service owner compare the account's approved privileges and request mapping, then repeat a read-only pilot. Keep the error visible in the report and do not broaden access beyond the approved task.
:::

:::exam-lens Exam focus
- Describe NETCONF and REST as different Junos management access methods.
- Identify PyEZ as a Python client using NETCONF and Junos XML APIs.
- Recognize REST as an HTTP interface for RPC operations.
- Compare the error layers and service prerequisites for each client.
:::

## Summary

- NETCONF is a structured management protocol used by PyEZ.
- REST provides HTTP access to Junos RPC operations.
- Select based on client requirements, service availability, and support needs.
- Junos permissions still apply across the management interfaces.
- Validate responses, protect credentials, and verify device state after operations.
