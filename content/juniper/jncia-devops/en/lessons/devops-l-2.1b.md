---
id: devops-l-2.1b
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-2.1]
lang: en
title: "Use NETCONF safely for Junos configuration changes"
summary: "Understand the management protocol, permissions, candidate configuration, and checks around an automated edit."
scenario: "An operator must update a syslog destination on several Junos devices using a Python management client."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["NETCONF and the Junos XML APIs", "Junos PyEZ utilizes NETCONF"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["candidate configuration", "configuration data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A change ticket requires adding one syslog destination to 25 Junos devices. The first implementation sends configuration text over an interactive shell and parses the terminal response to decide whether it succeeded. The team wants a more structured method that can load a narrow change, show what the candidate configuration will do, and keep the result tied to each device. You must understand NETCONF's role and how PyEZ can use it without bypassing Junos configuration controls.
:::

## What you need to know

### NETCONF provides a structured management protocol

NETCONF is a protocol for installing, manipulating, and deleting network device configuration. Juniper documents it as a management interface used by automation tools. A client establishes a session, sends structured requests, and receives structured replies. This differs from typing commands into a terminal and scraping screen output. The client can inspect protocol results and data elements directly.

NETCONF does not define the team's change policy. It provides the mechanism to request an operation. Operators still need to validate the target inventory, limit account privileges, review the candidate change, and verify state afterward. A well-formed NETCONF request can still change the wrong device or load an incorrect configuration. Protocol correctness and operational correctness are separate concerns.

### PyEZ builds on NETCONF and Junos XML APIs

Junos PyEZ is a Python library for remote management. It uses NETCONF and Junos XML APIs, so a client can work with Junos-specific device operations without implementing every protocol message by hand. The managed device does not need Python installed for this remote workflow. NETCONF over SSH must be available, and the Junos user account must have the needed access class permissions.

An authentication success proves that the client established identity. It does not prove that the account can load or commit the requested hierarchy. If an operation is denied, check the Junos permissions and the service configuration rather than raising the automation account to full administrator privileges by default. Keep read-only and configuration job accounts distinct when practical.

### Candidate configuration is a review boundary

PyEZ's Config utility can load configuration data from supported forms such as text, XML, JSON, `set` commands, or Jinja2 templates. Configuration data is loaded into the device's candidate configuration for review and validation before it is committed. A candidate diff reveals the intended change relative to the active configuration. The automation should inspect that diff and stop if it includes unrelated statements.

Use the smallest suitable configuration snippet. For the syslog change, a narrow `system syslog` edit is easier to review than a full configuration replacement. A broad load can overwrite settings that were not part of the ticket. Keep the scope tied to the reviewed plan, then check the candidate using the platform's validation behavior before commit.

| Step | Purpose | Stop condition |
|---|---|---|
| Connect | Establish NETCONF session to intended device | Unreachable service or unexpected identity |
| Read baseline | Confirm current syslog target | Missing required hierarchy or unexpected state |
| Load candidate | Prepare the scoped edit | Parser or permission error |
| Review diff | Compare candidate to approved request | Unrelated or broader changes appear |
| Commit | Apply approved candidate | Validation or commit fails |
| Verify | Read active syslog configuration | Observed state differs from requested value |

### Handle uncertain outcomes

If the session drops after a commit request, do not assume the commit failed. Reconnect and read the current configuration before retrying. If the device rejects the candidate, preserve the error and fix the input or permissions. If a timeout occurs before the request was sent, the device state may be unchanged, but confirm that through a fresh read. Automation needs explicit status for these cases instead of a generic retry loop.

NETCONF clients also need to manage sessions. Close a session after the operation is complete, including on an exception path. Opening unbounded concurrent sessions may exhaust device connection capacity. Rate limits and the number of sessions should be set to fit the fleet and management plane.

When a client has multiple possible configuration formats, confirm which one the load method will use. A file extension can identify a supported format, while other inputs may need an explicit format argument. XML input must follow the expected Junos XML structure; text, `set` commands, and JSON have their own supported representations. A parser error can arise from a format mismatch even when the data looks reasonable to a person. Keep a small example for each format the job actually uses and test it before production.

The operator should also know whether the change uses a structured resource or a broader configuration load. A constrained resource model can limit the statements the application is able to set. A general configuration utility offers flexibility but can affect a wider area. The choice influences review and testing: for broad loads, inspect every candidate line; for a constrained model, verify that the model itself limits the operation as intended. Never infer scope from the Python function name alone.

## How it works in practice

Before the window, validate the target list and desired syslog address. Connect to one pilot device with a purpose-built account. Read current configuration and prepare only the syslog stanza. Display the diff and compare it with the ticket. If the diff includes unrelated logging or security settings, stop and inspect the load method and configuration format.

The operator can inspect the configuration hierarchy through the Junos CLI before the automated load:

```text
show configuration system syslog
configure
set system syslog host 192.0.2.45 any info
show | compare
```

The `show | compare` step makes the candidate change visible before it is committed. In an automated PyEZ workflow, the configuration utility can load a narrow data snippet into the candidate, retrieve a diff, and then commit after the required approval. The command example uses a documentation address for illustration; choose the approved syslog destination from the change record.

After the pilot commit, reconnect or use the existing session to read the active syslog destination. Compare exact values, then retain the input, diff, and verification result. Proceed to the wider set only if the pilot behaved as expected. Keep batch outcomes per target. If a device fails, do not mark it complete because the other 24 succeeded.

For a device with an uncertain commit result, query state before resubmitting. If the syslog destination is already present, report verified or already compliant. If the old value remains, prepare the candidate again and review it. This avoids duplicate changes and records what happened with enough detail for the change manager.

:::warning Common pitfalls
- Treating NETCONF as a policy or safety mechanism. It only provides a structured management interface.
- Assuming PyEZ bypasses Junos user permissions. Device account privileges remain enforced.
- Loading a full configuration when the request is one hierarchy. Keep the candidate narrow.
- Retrying a timed-out commit without checking active state. The first request might have succeeded.
- Leaving sessions open or starting too many at once. Close them and bound concurrency.
:::

:::exam-lens Exam focus
- Describe NETCONF as a protocol for structured network device configuration operations.
- Explain how PyEZ uses NETCONF and Junos XML APIs for remote management.
- Recognize the candidate diff as a review point before committing.
- Distinguish an operation error, access failure, timeout, and post-change mismatch.
:::

## Evidence from the syslog change

The batch report for the syslog ticket lists 25 successful connection attempts, 23 successful commits, and two commit timeouts. One timed-out router now shows the new destination in a readback. The other still shows the previous destination, but its latest read was taken before the timeout. The operator must avoid treating all three numbers as the same measure. Connections establish sessions, commit responses establish acknowledged operations, and readback establishes observed active state at a particular time.

For the router with the new destination, the lost response likely followed a successful commit, but the readback is the decisive evidence. Record it as verified and do not resubmit. For the other router, there are competing possibilities: the commit failed, or it succeeded after the earlier read and a later read is needed. Take a fresh read before preparing any retry. If the old destination remains, load the narrow candidate, inspect its diff, validate, and commit under the approved change. If the new value appears, record verified. If the device is unreachable, keep it unknown and escalate through the change process.

A candidate diff is a safety checkpoint because it reveals the intended change against active configuration. It does not prove that the commit completed or that the correct device was targeted. A successful commit response likewise does not replace post-change verification. PyEZ uses NETCONF and Junos XML APIs while Junos permissions remain enforced. The account should have enough access for the approved hierarchy and no broader privilege simply to suppress an authorization error. Keep session handling bounded, close sessions on failures, and attach each result to a device identity.

The resolution is per-device reconciliation: verify the readback that already matches, freshly inspect the uncertain device, and apply only the remaining difference after reviewing the candidate. A fleet summary should show verified, unchanged, failed, and unknown outcomes separately. This makes the change record useful even when the network or client interrupts a reply.

:::predict A syslog commit timed out, but a fresh read shows the requested destination active. Should automation submit the same change again?
No. Record the device as verified from the readback. The timeout made the response uncertain, while the fresh active state establishes the requested result.
:::

## Summary

- NETCONF provides structured management requests and replies for device configuration.
- PyEZ uses NETCONF and Junos XML APIs from a Python management host.
- Junos account permissions still control what an automation client may do.
- Review a narrow candidate diff before commit and verify active state afterward.
- Resolve uncertain outcomes by reading device state before retrying.
