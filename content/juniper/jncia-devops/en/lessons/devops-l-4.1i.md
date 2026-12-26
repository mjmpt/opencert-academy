---
id: devops-l-4.1i
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Classify PyEZ connection, RPC, and configuration exceptions"
summary: "Use PyEZ exception details to route failures to connection, operation, load, or commit troubleshooting."
scenario: "A nightly PyEZ job fails on different devices for unrelated reasons and currently reports every exception as a login problem."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-connection-errors-troubleshooting.html
    title: "Troubleshoot Junos PyEZ Connection Errors"
    checked: 2026-12-19
    expect: ["connection was refused", "NETCONF is not enabled on the device"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-warnings-ignoring.html
    title: "Suppress RpcError Exceptions Raised for Warnings"
    checked: 2026-12-19
    expect: ["raises an RpcError exception", "ignore_warning"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["load configuration data", "candidate configuration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A nightly PyEZ job checks 100 Junos devices and updates a small configuration value where needed. Its report labels every failure as `login failed`. During one run, some devices reject the connection, one RPC returns an error, and another device rejects the candidate configuration because of a permission issue. The operations team cannot tell which group should investigate each failure. You need to classify exceptions by the stage and device result.
:::

## What you need to know

### Connection exceptions occur before the operation completes

PyEZ must establish a session before it can request device facts, execute an RPC, or load configuration. A connection error can indicate an unreachable device, authentication issue, or a refused service. Juniper notes that a refused remote PyEZ connection most often occurs because NETCONF over SSH is not enabled, and it can also occur when the number of connections exceeds the limit.

Do not treat every connection error as a bad password. Confirm the management address and network path, whether NETCONF is enabled, and whether session capacity is available. If a password is wrong, correct the credential source. If the service is disabled, follow the device change process. If too many sessions are open, close them and reduce concurrency. Repeating the same connection attempt rapidly can make the session load worse.

### RPC exceptions describe operation responses

After the session opens, PyEZ may call a device operation and receive an RPC response. If Junos returns an `<rpc-error>` element with warning severity or higher, PyEZ can raise an `RpcError` exception. The exception includes information about the operation response. Inspect the error details to understand whether the operation was unsupported, invalid, denied, or returned a warning.

Juniper provides an `ignore_warning` argument for specific PyEZ methods and RPC invocations. Suppressing warnings should be deliberate and limited to known warnings that the application can safely ignore. Do not ignore all warnings merely to make a job appear successful. A warning may describe a condition that the operator needs to review.

### Configuration load and commit failures are different

A configuration load error means the supplied data was not loaded successfully into the candidate. Causes can include malformed data, unsupported statements, or permission denial for a hierarchy. A commit error means the candidate could not be committed. Juniper documents separate exception types for these stages, including `ConfigLoadError` and `CommitError`.

Capture the relevant exception details and identify the stage. A load failure should not be reported as a successful commit. A commit failure should retain the candidate diff and device response for diagnosis. If the commit request times out after submission, the outcome may be uncertain. Reconnect and inspect active state before retrying.

| Exception stage | Example | Investigation |
|---|---|---|
| Connection | `ConnectError` or refused session | Address, network path, NETCONF service, session count, credentials |
| RPC | `RpcError` | Operation name, RPC response, permissions, warning details |
| Configuration load | `ConfigLoadError` | Input format, hierarchy, device permissions, candidate load response |
| Commit | `CommitError` | Candidate validity, locks, device commit response, current active state |
| Timeout | RPC or session timeout | Determine whether the request reached the device; read state before retry |

### Record sanitized diagnostic data

Useful diagnostics include device identity, operation, stage, attempt count, time, and sanitized exception details. Avoid logging credentials, private keys, full configuration payloads, or raw request objects. Exception text can contain information from a request, so review what is written to shared logs.

Use separate result states such as `connection-failed`, `rpc-failed`, `load-failed`, `commit-failed`, `verification-failed`, and `unknown`. A single `failed` label may be enough for a learner exercise but is not sufficient for fleet operations. Keep each target's state independent so the report can distinguish verified devices from unresolved ones.

## How it works in practice

The job validates its input, then handles each target through a staged flow. It opens the device, collects current state, loads a candidate if a change is required, inspects the diff, commits, and verifies active state. Each stage has its own error handler. The final cleanup closes the session regardless of which stage failed.

```python
from jnpr.junos import Device
from jnpr.junos.exception import ConnectError, RpcError
from jnpr.junos.exception import ConfigLoadError, CommitError

try:
    with Device(host=target, user=automation_user) as dev:
        result = dev.rpc.get_interface_information()
        report.record_rpc_result(target, result)
except ConnectError as exc:
    report.record_failure(target, "connection", sanitize(exc))
except RpcError as exc:
    report.record_failure(target, "rpc", sanitize(exc))
except ConfigLoadError as exc:
    report.record_failure(target, "load", sanitize(exc))
except CommitError as exc:
    report.record_failure(target, "commit", sanitize(exc))
```

The example shows the stage categories, not a complete production program. Confirm the exception names in the installed PyEZ version and ensure the session context manager closes correctly. If a configuration operation is involved, separate load and commit handling in the code that performs those operations.

When 4 devices fail, the report might show one connection refusal, one RPC permission issue, one configuration load error, and one unknown commit outcome. The network team can fix service access, the account owner can review the RPC privilege, and the change owner can inspect the candidate rejection. The unknown commit target requires state readback before retry.

An operator should preserve enough context to reproduce an error without keeping sensitive payloads. Store the sanitized exception category, device hostname or approved inventory ID, RPC name, stage, attempt count, and timestamp. If the error includes a hierarchy path, include only the relevant path needed for troubleshooting. Access to these reports should follow the same rules as other operational logs because hostnames and configuration details can reveal network structure.

Do not use `ignore_warning` as a general exception handler. Juniper provides it for specific methods and RPC invocations, but warning suppression should be tied to a known warning whose meaning the team has reviewed. Record that policy in code review. If a new warning appears, treat it as a new condition and inspect it before changing the allowlist. This keeps the job's success criteria honest.

:::warning Common pitfalls
- Reporting every PyEZ exception as authentication failure. Classify the failing stage.
- Suppressing all `RpcError` warnings. Ignore only known warnings that are safe for the operation.
- Retrying a failed load or uncertain commit without inspecting state and exception details.
- Logging raw exception objects that may contain credentials or request data.
- Leaving the session open when an exception occurs. Use guaranteed cleanup.
:::

:::exam-lens Exam focus
- Distinguish connection, RPC, configuration load, and commit exceptions.
- Identify common reasons for a refused NETCONF connection.
- Explain when `RpcError` can be raised and why warning suppression needs care.
- Recognize that a timeout may leave the operation outcome uncertain.
:::

:::predict A scheduled job reports `ConnectError: connection refused` on one device, `RpcError` with a permission message on another, and a configuration load error before commit on a third. What should the operator classify first for each device?
Classify the first as a connection or service-reachability failure, the second as an RPC response or authorization failure, and the third as a configuration load failure. The evidence places each failure at a different stage. Check NETCONF/service reachability for the refused connection, account rights and RPC details for the permission response, and the input format and candidate load diagnostics for the load failure. Do not label all three as login failures.
:::

## Summary

- Connection failures occur before a device operation can be trusted.
- RPC errors describe device operation responses, including warnings and errors.
- Load and commit exceptions refer to different configuration stages.
- Classify failures, sanitize diagnostics, and report each target separately.
- Read active device state before retrying an operation with uncertain completion.
