---
id: devops-l-4.1
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Build a safe remote session with Junos PyEZ"
summary: "Set up a PyEZ connection, use device permissions, retrieve facts, and close sessions reliably."
scenario: "An automation engineer is replacing manual checks for software versions and interface inventory across a Junos fleet."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["Junos PyEZ is a Python library", "user account access privileges are enforced"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-connection-errors-troubleshooting.html
    title: "Troubleshoot Junos PyEZ Connection Errors"
    checked: 2026-12-19
    expect: ["NETCONF is not enabled on the device", "connection was refused"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional team has 60 Junos devices and needs a weekly report of model, software version, and interface inventory. The current process logs in manually and copies output into a spreadsheet. An engineer proposes a PyEZ script, but the service account has broad administrative rights and the script leaves sessions open after errors. You need to make the connection model, permissions, and cleanup behavior clear before the report becomes a scheduled job.
:::

## What you need to know

### PyEZ runs on the management host

Junos PyEZ is a Python library for managing and automating Junos devices. A management host runs the Python program and connects to the device. The device does not need client software installed for remote PyEZ management, and Python is not required on the managed device. PyEZ uses NETCONF and Junos XML APIs to perform operations. This distinction matters when planning dependencies: maintain the Python environment on the automation host and configure the Junos management service on each target.

The host needs network reachability to the device's management address, compatible library dependencies, and a valid Junos account. A successful network path does not guarantee that the required service is enabled. A valid login also does not grant every operation. Junos user class permissions apply to operations invoked by PyEZ. Assign a dedicated account only the permissions required to retrieve the report. If the task is read-only, do not grant configuration write access.

### Open, use, and close a Device session

PyEZ's `Device` object represents a target device. Code supplies a hostname or address and, when needed, credentials or connection parameters. A session is opened before RPC or facts access and should be closed when work finishes. Use a context manager or `try/finally` pattern so cleanup happens after both success and failure. This is especially important in a long-running job that connects to many devices.

The user can be specified explicitly when creating the device object. If a username is not supplied in the parameter list, PyEZ uses the `$USER` environment value described in Juniper documentation. Explicit configuration is usually easier to audit in a service because it avoids accidental dependence on whichever account launched the process. Resolve secrets from the approved credential store rather than embedding them in source code or inventory.

### Facts and RPCs are different ways to query state

PyEZ provides device facts for common properties and can invoke Junos RPCs for specific operational data. Facts are convenient for fields such as model and version. RPCs are useful when the report requires a particular operational command's structured result. Use the narrowest query that supplies the needed information. A report that needs version and interface names should not retrieve and store the complete configuration.

The result should include provenance: target device, timestamp, query outcome, and collected fields. If the device is unreachable, mark the report row as unknown or failed. Do not copy the last successful value forward without labeling it stale. A report with explicit gaps is more trustworthy than a clean-looking report that silently omits devices.

| Connection pattern | Benefit | Tradeoff |
|---|---|---|
| Explicit credentials in code | Easy to see what the connection uses | Secrets can leak through source control or logs |
| Environment username | Avoids repeating a username in the script | Runtime identity can vary unexpectedly |
| Credential-store lookup | Keeps secrets outside the script | Requires secure service integration and rotation handling |
| One shared admin account | Simple initial setup | Excessive privilege and weak attribution increase impact |
| Dedicated read-only account | Limits report job permissions | Requires deliberate role and credential lifecycle management |

## How it works in practice

Use a device loop that isolates failures and always closes the session. A simplified structure is:

```python
from jnpr.junos import Device

for target in inventory:
    device = Device(host=target.address, user=automation_user)
    try:
        device.open()
        facts = device.facts
        report.add_success(target.name, facts)
    except Exception as exc:
        report.add_failure(target.name, classify(exc))
    finally:
        device.close()
```

Production code should use the credential mechanism approved by the organization and should classify known connection and RPC errors without printing secret-bearing objects. It should also validate inventory before opening the first session. A malformed record should fail fast rather than wasting time on a partial batch.

Test the script with one reachable device, one device with denied access, and one device that cannot be reached. Confirm that the report separates these cases, sessions close, and no credentials appear in logs. Then compare a sample of the collected facts with an operator's direct read-only inspection. Schedule the job only after the output is stable and its retention location is approved.

If the connection is refused, check whether NETCONF over SSH is enabled before changing the Python code. A refused connection can also occur when the number of sessions exceeds the device limit. Juniper documents the default and maximum session counts, so a job that opens many connections at once can exhaust available capacity. Limit concurrency and close sessions promptly. Do not retry every target in a tight loop, because that can maintain pressure on the same management service.

Separate the automation host's identity from the Junos account used for the connection. The host may run as a service user with access to a credential broker. That service identity retrieves the secret, while a dedicated Junos user authenticates to each device. Rotate the device credential without changing the script. Restrict access to the report output, since inventory can reveal platform versions and internal naming even when it contains no passwords.

:::warning Common pitfalls
- Installing Python on every router because the automation is written in Python. Remote PyEZ runs from the management host.
- Assuming a reachable NETCONF port means the account can run every RPC. Junos permissions still apply.
- Relying on an implicit runtime username in a service. Set the intended identity deliberately.
- Opening sessions without closing them in failure paths. Use guaranteed cleanup.
- Reporting a device with no response as healthy because it had a prior result. Label stale and unknown data.
:::

:::exam-lens Exam focus
- Identify PyEZ as a Python library using NETCONF and Junos XML APIs.
- Recognize that a managed device does not need Python installed for remote PyEZ.
- Explain how Junos account class permissions constrain PyEZ operations.
- Select reliable session cleanup and error handling for a fleet report.
:::

### Case review: resolve competing explanations

The inventory session to dist-02 authenticates and retrieves facts, then receives an explicit permission denial for interface counters. A teammate proposes enabling NETCONF again because another device had connection-refused errors earlier that week. This event has different evidence: transport, service, and authentication succeeded. Confirm the account role and request only the approved operational read permission, or remove the counter query if it is outside scope. On dist-05 the connection is refused before authentication. Check management reachability, NETCONF service state, and session capacity through the approved administration path. Changing permissions there would not address the observed stage. Record stage, target, time, and sanitized response. Use a context manager or finally block to release every established session even when an RPC fails. A failed operation must not leave the next inventory task competing for an occupied session.

:::predict A session authenticates and gets an explicit permission denial for an operational query. Which evidence should guide the next action?
Treat it as authorization failure. Confirm the account role and request the narrow approved read permission. Do not change transport settings because session setup succeeded.
:::

```oca-lab
{
  "id": "devops-l-4.1-branch",
  "type": "branch",
  "title": "Session-stage triage",
  "prompt": "Two devices report different PyEZ failures. Use the observed stage to choose a narrow next action.",
  "start": "session",
  "nodes": {
    "session": {
      "prompt": "dist-02 authenticated, then received a permission denial for interface counters. What is the next step?",
      "choices": [
        {
          "label": "Grant broad configuration permissions and rerun all queries.",
          "verdict": "avoid",
          "outcome": "Permission scope remains unresolved",
          "explain": "The session authenticated and the device returned an authorization response. Broad write access exceeds the need."
        },
        {
          "label": "Confirm the account role and request only the approved operational read permission.",
          "verdict": "best",
          "outcome": "Authorization path identified",
          "explain": "Authentication succeeded. A narrow role correction addresses the explicit denial.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "dist-05 refuses the connection before authentication. What should the operator check?",
      "choices": [
        {
          "label": "Check management reachability, NETCONF service state, and session capacity through the approved path.",
          "verdict": "best",
          "outcome": "Transport checks selected",
          "explain": "The failure precedes authentication, so inspect reachability and service availability."
        },
        {
          "label": "Rotate the password because remote failures are credential problems.",
          "verdict": "avoid",
          "outcome": "Unrelated account change avoided",
          "explain": "No authentication exchange occurred. Password rotation does not fit the evidence."
        }
      ]
    }
  }
}
```

## Summary

- The Python client runs on the management host and connects to Junos devices remotely.
- PyEZ uses NETCONF and Junos XML APIs, while Junos permissions remain authoritative.
- Use explicit identities and least privilege for scheduled jobs.
- Close each session on success or failure and report missing data honestly.
