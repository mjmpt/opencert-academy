---
id: devops-l-1.1
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-1.1]
lang: en
title: "Choose an automation interface for Junos operations"
summary: "Compare CLI workflows, NETCONF, PyEZ, REST, and orchestration tools against a concrete change request."
scenario: "A regional network team needs to update interface descriptions on 80 Junos devices and prove the change did not alter routing policy."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["NETCONF and the Junos XML APIs", "Junos PyEZ"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/rest-api/topics/concept/rest-api-overview.html
    title: "Understanding the REST API"
    checked: 2026-12-19
    expect: ["execute remote procedure calls", "supports GET and POST requests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An operations team has a change ticket to standardize interface descriptions on 80 Junos devices. The window is short, but the change must be repeatable and easy to audit. The change owner also needs evidence that routing policy did not change. You must select an automation method that handles inventory, applies a narrow edit, and captures before and after state.
:::

## What you need to know

### Automate the workflow, not just the command

Automation means making a task repeatable through a defined input, an execution method, and a check of the result. A shell script that pastes the same command to every router can save typing, but it does not necessarily validate device identity, detect partial failure, or prove that the resulting configuration matches the request. A safer workflow separates inventory, desired state, execution, and verification.

The objective groups automation tools, frameworks, APIs, and DevOps practices. A tool performs a task. A framework supplies reusable structure for workflows, inventory, variables, and error handling. An API provides a documented interface to a device or service. These roles can overlap. PyEZ is a Python library that uses Junos management interfaces. An orchestration framework can call PyEZ or NETCONF modules. The CLI remains useful for an operator, but automation should avoid depending on terminal screen layout when structured data is available.

### Match the interface to the job

NETCONF provides a protocol for manipulating device configuration and retrieving structured state. Juniper's management APIs expose Junos operations through XML representations. PyEZ gives Python code higher-level device and configuration objects while using NETCONF and Junos XML APIs under the hood. The REST API offers HTTP methods for submitting RPC operations and retrieving results in formats such as JSON. These are interfaces, not competing configuration models. Select based on the client ecosystem, needed operation, and available device services.

An API does not bypass device permissions. PyEZ uses a Junos account, and the permissions assigned to that account still determine which configuration hierarchies it can change. Use a dedicated automation identity with only the required permissions. Do not solve an authorization error by reusing a full administrator account across a fleet.

### Apply a controlled change

For the ticket, first collect the target inventory and the current interface descriptions. Validate that each hostname maps to the intended management address. Then construct the desired values from a reviewed source file. Reject duplicate device IDs and missing descriptions before connecting. Apply a candidate configuration to a small pilot group, inspect the diff, commit through the approved change process, and check the same operational state afterward.

The change should be idempotent: running it again with the same desired values should not create a second effect or broaden the edit. The automation should report each device separately. A failure on one device must not be hidden by a successful command on another. Keep the output useful to the change record: device identity, requested value, result, and verification status. Avoid recording passwords, private keys, or unnecessary configuration secrets in logs.

Idempotence matters during recovery as well as normal operation. Imagine the job changes 62 devices before the management network drops. The operator should be able to rerun the same approved input after restoring access. Devices already at the desired state should be reported as unchanged, while devices that still differ should receive the edit. A script that appends the same description repeatedly, or pushes a full configuration snapshot, can make recovery riskier than the original partial failure.

The workflow should also distinguish a rejected plan from a failed device operation. If inventory validation detects a duplicate hostname, stop before any connection. If a candidate diff contains an unexpected routing policy change, stop before commit. If the commit succeeds but the readback differs, record that discrepancy and follow the change procedure. These checkpoints make failure states actionable. They also prevent a green summary line from hiding a mixed result.

For example, a small job can emit a plan before it mutates anything:

```text
Change: standardize WAN interface descriptions
Inventory: 80 devices, 80 unique names
Requested edits: 80
Unexpected hierarchy changes: 0
Mode: plan only
```

After the operator approves the plan, the execution report should retain one row per device. A useful report might show `edge-01: committed, verified`, `edge-02: no change required`, and `edge-03: connection failed`. The failed result must not be counted as verified. This is especially important when the team later uses the report to demonstrate completion to a change manager or auditor.

### Compare common approaches

| Approach | Useful when | Main operational concern |
|---|---|---|
| Interactive CLI | One-off diagnosis or a small manual change | Repetition and transcription errors grow with fleet size |
| Shell command script | A stable, narrow command must run on known hosts | Text parsing and partial failures need explicit handling |
| NETCONF client | A client needs structured configuration operations | The client must handle XML payloads and device sessions |
| Python with PyEZ | A team needs Python logic and Junos-aware objects | Python dependencies and exception paths need maintenance |
| REST client | HTTP tooling or REST integration is already standard | The REST service must be enabled and protected on each device |
| Orchestration framework | A team needs shared inventory, variables, and repeatable jobs | Framework complexity can obscure the actual device change |

## How it works in practice

The work plan records an explicit desired state before the session begins:

```yaml
devices:
  - name: edge-01
    interface: ge-0/0/0
    description: "WAN handoff, circuit 8421"
```

The automation reads this data, connects using the approved account, loads only the intended interface stanza, displays the candidate diff, and stops if the diff includes unrelated routing or security configuration. After approval, it commits and re-reads the interface description. The report marks the device complete only when the observed value equals the requested value.

For a batch, cap concurrency so management-plane load remains predictable. Start with one pilot device. Expand only after checking the diff and operational result. Preserve the exact input file and output report with the change ticket. If three devices fail authentication, stop and investigate the shared credential or access path instead of retrying the entire fleet blindly.

The sequence can be written as a simple state machine: validate input, connect, collect baseline, prepare candidate, inspect diff, obtain approval, commit, collect result, compare, report. Each step has a clear success condition. For example, `collect baseline` succeeds only if the device returns the target interface and the relevant configuration. `compare` succeeds only when the observed description equals the requested string. This avoids treating a lack of error text as proof of success.

The team should decide in advance what happens when the device is reachable but its state is ambiguous. If the interface is absent, skip that device and report the mismatch. If the requested description conflicts with an existing approved standard, halt and ask the change owner to resolve the conflict. If the session times out after commit, reconnect and inspect the state before deciding whether to retry. Blindly retrying a timed-out commit may produce duplicate or broader changes in systems that do not make the operation idempotent.

Automation also changes how evidence is collected. Save the approved input, the plan, the candidate diff, the per-device result, and the post-change verification. Restrict report access if it includes internal hostnames or topology details. Keep secrets out of the evidence bundle. A useful audit trail answers who approved the change, which inventory version ran, what changed, and how the team confirmed the result.

:::warning Common pitfalls
- Treating a successful SSH login as proof that the intended configuration committed. Read back the target value.
- Sending an unreviewed full configuration when the request is one interface description. Keep the edit narrow.
- Using a personal account that may be disabled or over-privileged. Use an owned automation identity.
- Suppressing errors so the batch exits with success after some devices failed. Report outcomes per device.
- Logging credentials or complete sensitive configuration. Record the change result, not secrets.
:::

:::exam-lens Exam focus
- Distinguish a tool, an API, and an automation framework by their role in a workflow.
- Select structured interfaces when the automation needs reliable configuration data.
- Recognize that Junos user permissions still govern automated access.
- Identify validation and verification as part of the task, not optional reporting.
:::

## Evidence from the 80-device change

The change owner receives three reports after the pilot. The command runner says the job completed on all 80 devices. A configuration comparison shows the requested descriptions on 78. Two devices report connection timeouts, and a policy comparison is available for only 76. These observations support different conclusions. A successful runner exit is evidence about the job process, not proof that every device accepted the edit. The 78 matching descriptions establish device state on 78 devices, and the two timeouts remain unknown until read back. The policy comparison covers 76 devices, so it cannot support a fleet-wide claim.

One explanation is that the two timed-out devices never received a request. Another is that they applied the change but the reply was lost. A third is that the connection failed before authentication. Repeating the write immediately could duplicate work or hide the original result. Reconnect using the approved read operation, identify the device, and inspect its interface descriptions and routing policy. Record each result as verified, unchanged, or unknown. If the read confirms the requested descriptions and unchanged policy, close those device records as verified. If the state is different, prepare a device-specific correction under the same change control.

The interface choice should support this evidence. NETCONF and Junos XML APIs return structured operation results; PyEZ can provide a Python client for these interfaces. REST is another documented interface for RPC operations over HTTP. The team should select the supported interface that fits its environment, then retain per-device outcomes and before-and-after checks. A framework can coordinate inventory and reporting, but it does not make an incomplete comparison complete. The operational resolution is to report the 78 verified descriptions separately from the two unresolved devices, and to state exactly how many policy comparisons succeeded.

:::predict The runner reports 80 completions, 78 descriptions match, two devices timed out, and policy comparisons exist for only 76. What evidence is sufficient to mark a timed-out device complete?
A fresh read confirms the requested description and the recorded policy check confirms no policy difference for that same device. A runner success line or a retry request alone does not establish device state.
:::

## Summary

- Design repeatable automation around inventory, desired state, execution, and verification.
- NETCONF, REST, and CLI are interfaces. PyEZ and orchestration frameworks help clients use them.
- Narrow edits reduce unintended changes and simplify review.
- Use least privilege, preserve useful change evidence, and report each device's result.
