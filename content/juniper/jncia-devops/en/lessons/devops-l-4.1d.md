---
id: devops-l-4.1d
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Handle PyEZ exceptions in device automation"
summary: "Distinguish connection, access, RPC, and configuration failures and report each device outcome safely."
scenario: "A nightly PyEZ job reports failure on part of a Junos fleet and must determine whether the cause is transport, service, permissions, or device state."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-connection-errors-troubleshooting.html
    title: "Troubleshoot Junos PyEZ Connection Errors"
    checked: 2026-12-19
    expect: ["connection was refused", "NETCONF is not enabled on the device"]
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
A nightly automation report says that 12 of 70 Junos devices failed. The current program catches every Python exception and writes `failed`, with no useful detail. The network team cannot tell whether the devices were unreachable, NETCONF was unavailable, credentials were rejected, or a candidate configuration was invalid. You need to make the error handling useful without exposing credentials or turning recoverable failures into silent success.
:::

## What you need to know

### A PyEZ task can fail at several layers

Remote automation depends on a working network path, a listening management service, authentication, authorization, a valid operation, and a usable response. These layers should not be collapsed into one generic failure. A connection refusal can occur because NETCONF over SSH is not enabled or because the permitted session count has been exceeded. A timeout may happen before or after a request reaches the device. An authentication failure differs from an authorization denial. An RPC can be rejected even when the session is healthy.

Classify errors using the exception type and response details the client provides. Keep the classification stable enough for operators to route problems. For example, `connectivity`, `authentication`, `permission`, `rpc`, `configuration-validation`, `commit`, and `verification` are useful categories. The precise names in a program are implementation choices; the important point is to retain what stage failed and what was known at that time.

### Do not guess what a timeout means

A timeout describes the client's lack of a timely response. It does not always prove that the device did nothing. If a timeout occurs while opening a session, the RPC may not have been issued. If it occurs after a commit request, the device may have processed the commit before the connection dropped. Read current state before retrying an operation with uncertain completion.

Retries should be bounded and should target transient conditions. A repeated authentication failure is unlikely to improve through rapid retries. A connection refusal caused by disabled NETCONF needs a configuration change, not a loop. A temporary transport interruption may justify a limited retry after a delay, but the job should record each attempt and avoid exceeding session capacity.

### Configuration and commit errors are different

When PyEZ loads configuration, the client can encounter format or parsing issues. A candidate may fail validation. A commit may fail because the device rejects the operation or because another session holds a conflicting lock. These are not the same as a transport failure. Preserve the device's error response where safe, identify the configuration stage, and avoid committing a candidate whose diff has not been reviewed.

If the commit result is uncertain, reconnect and inspect active state. If the requested configuration is present, record it as applied and verified. If it is absent, determine whether the candidate remains, was rolled back, or needs to be loaded again. Never report success solely because a command returned without a Python exception. Verification should read the relevant active state and compare it with the requested value.

| Failure layer | Example signal | Useful next check |
|---|---|---|
| Transport | Timeout or unreachable address | Confirm management path and target address |
| NETCONF service | Connection refused | Check whether NETCONF over SSH is enabled and session capacity |
| Authentication | Credentials rejected | Confirm account identity and credential retrieval |
| Authorization | Operation denied | Check Junos user class permissions for that operation |
| RPC | Device returns operation error | Confirm RPC, input, and platform support |
| Candidate validation | Configuration rejected before commit | Inspect format, hierarchy, and device validation error |
| Commit outcome | Response missing after commit request | Reconnect and read active configuration before retry |
| Verification | Observed value differs from target | Halt dependent work and investigate device state |

### Log enough to act, not enough to leak

A useful event records the device identifier, operation, failed stage, time, attempt number, and sanitized error category. Avoid logging passwords, private keys, session tokens, or large configuration payloads by default. Some device error text may echo input values; sanitize it before storing or sending it to a shared system. Give each device its own outcome so a batch can be resumed safely.

The report should distinguish `failed`, `not attempted`, `unknown`, `already compliant`, and `verified`. If inventory validation fails before the job connects, a device is not attempted. If a post-commit timeout prevents state confirmation, the result is unknown until read back. These labels support accurate change reporting and prevent a dashboard from treating every non-error exit as success.

## How it works in practice

Wrap each target's operation in a connection lifecycle that guarantees cleanup. Validate inventory before connecting. For each device, open a session, collect the required state, prepare a narrow candidate, inspect the diff, and proceed only after the configured approval point. Handle known exception classes explicitly. Use a final cleanup block to close the device session whether the task succeeds or raises an error.

A simplified Python pattern keeps the error path and cleanup visible:

```python
from jnpr.junos import Device
from jnpr.junos.exception import ConnectError

device = Device(host=target, user=automation_user)
try:
    device.open()
    result = device.rpc.get_software_information()
    report.record_success(target, result)
except ConnectError as exc:
    report.record_failure(target, "connection", safe_message(exc))
except Exception as exc:
    report.record_failure(target, "operation", safe_message(exc))
finally:
    device.close()
```

Production code should use context management where supported and should tolerate cleanup when a session never opened. Keep `safe_message` limited to sanitized diagnostic text. Do not dump the complete exception object if it may include secrets or request data. The example shows the control flow; adapt error classes and return parsing to the installed PyEZ version.

For a connection refusal, check NETCONF availability and session count before changing the code. For a permission error, check the account class rather than switching to a shared administrator account. For a candidate error, retain a sanitized error and review the rendered configuration. For a commit timeout, reconnect and inspect active configuration before deciding to retry.

The batch report should include one row per target. An example status summary might be: 60 verified, 4 already compliant, 3 unreachable, 2 permission denied, and 1 unknown after a commit timeout. The final status is not complete while an unknown result remains unresolved or explicitly accepted by the change owner.

When processing the report, start with the error category and target, then examine the relevant device or management path. Do not retry the whole fleet because a few targets failed. A batch retry can reopen sessions on devices that already succeeded, making the result harder to interpret. Retry only after checking current state and addressing the failure cause.

:::warning Common pitfalls
- Catching every exception and reporting the same vague message. Preserve the failed stage and sanitized cause.
- Treating a timeout after commit as proof that no change occurred. Read active state before retrying.
- Retrying permission failures repeatedly. Correct account rights or request approval.
- Logging raw credentials or configuration payloads to simplify debugging. Sanitize records.
- Marking every device complete when the overall batch exits successfully. Track per-device verification.
:::

:::exam-lens Exam focus
- Identify common reasons for PyEZ connection refusal, including NETCONF availability and session capacity.
- Distinguish transport, authentication, authorization, RPC, validation, and commit failures.
- Explain why uncertain commit outcomes need a readback before retry.
- Recognize the need for exception handling and session cleanup in PyEZ automation.
:::

### Case review: resolve competing explanations

The job submits a commit to edge-12 and then loses its management connection. The client records a timeout after sending the request. An operator console later shows the new description active, while the job database says failed. The timeout alone proves neither success nor failure. Reconnect with the approved read-only account, inspect the target hierarchy, and compare active state with intended state before retrying. On edge-13 the session failed before the load call and device logs show no matching request. That supports a pre-operation connectivity failure. Report the first device as uncertain until readback verifies it; report the second as failed before load. Bound retries to transient conditions and avoid repeated attempts that consume session slots. Keep logs useful but sanitized, because response text and tracebacks can contain sensitive context. Per-target status should distinguish committed, verified, unresolved, and not started rather than collapsing all exceptions into failed.

:::predict A client times out after sending a commit and active state has not been checked. Is the change confirmed failed?
No. Its outcome is unknown. Reconnect, read active configuration, and compare it with the intended value before deciding whether a retry is needed.
:::

## Summary

- PyEZ tasks can fail at transport, service, authentication, permission, RPC, configuration, commit, or verification stages.
- A timeout does not always establish whether a change was applied.
- Classify errors, bound retries, and read device state before repeating an uncertain operation.
- Log enough information to diagnose the failure while protecting secrets.
- Report every target's verified or unresolved status explicitly.
