---
id: devops-l-4.1b
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Verify network state with JSNAPy snapshots"
summary: "Use JSNAPy snapshots and test conditions to compare Junos operational state before and after maintenance."
scenario: "A maintenance team needs to confirm that routing adjacencies returned after a Junos upgrade."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-snapshot/snapshot-python/topics/concept/automation-junos-snapshot-python-overview.html
    title: "Junos Snapshot Administrator in Python Overview"
    checked: 2026-12-19
    expect: ["capture and audit runtime environment snapshots", "NETCONF connections"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-snapshot/snapshot-python/topics/concept/automation-junos-snapshot-python-operators-summary.html
    title: "Junos Snapshot Administrator in Python Test Operators Summary"
    checked: 2026-12-19
    expect: ["test operators", "compare data elements in two separate snapshots"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-snapshot/snapshot-python/topics/example/automation-junos-snapshot-python-test-file-creating.html
    title: "Example: Creating Junos Snapshot Administrator Test Files"
    checked: 2026-12-19
    expect: ["tests_include heading", "detail sections"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-snapshot/snapshot-python/topics/concept/automation-junos-snapshot-python-test-file-overview.html
    title: "Understanding Junos Snapshot Administrator in Python Test Files"
    checked: 2026-12-19
    expect: ["match only the first node"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional team plans Junos software maintenance on a group of routers. The change plan requires proof that selected routing adjacencies are present before the window and return after the upgrade. Engineers currently compare terminal output by eye, so a missed neighbor can go unnoticed. You need to describe how Junos Snapshot Administrator in Python, known as JSNAPy, can capture data and evaluate test conditions in a repeatable way.
:::

## What you need to know

### JSNAPy captures and evaluates state

JSNAPy is a Python tool for capturing and auditing runtime environment snapshots from Junos devices. It connects through NETCONF and uses Junos PyEZ under the hood. A snapshot stores output from configured commands or RPCs. A test file defines the data to collect and the conditions to evaluate. This provides a repeatable way to compare state across a maintenance event.

The main workflow can take snapshots, compare two snapshots, evaluate a new snapshot immediately against tests, or show differences without defined test conditions. The workflow names are often described as `snap`, `check`, `snapcheck`, and `diff`. A `snap` records data. A `check` compares previously collected data against specified conditions. `snapcheck` captures and evaluates in one run. `diff` presents differences without applying pass/fail criteria.

These actions answer different questions. A diff shows what changed, but does not state whether the change is acceptable. A test condition can determine whether a specific value meets a desired threshold or is present. A before-and-after check is useful only when the snapshots represent comparable devices, commands, and timing. Record the device identity, snapshot name, and maintenance context so the comparison is meaningful.

### Test files define scope and criteria

JSNAPy configuration and test files use YAML. The configuration defines connection and snapshot details. Test files define which data to evaluate and the test conditions. Operators evaluate data elements in a single snapshot or compare data from two snapshots. XPath expressions select values from structured command output. The tests should focus on operational state relevant to the maintenance plan rather than collecting large amounts of unrelated data.

For routing adjacency checks, define which command or RPC output supplies the neighbor records, then select the fields that identify the expected peer and state. A test that checks only whether any neighbor exists may pass even if the required peer is absent. A useful test identifies the expected peer and distinguishes it from other neighbors. The criteria should reflect the service requirement and the expected behavior documented for the platform.

JSNAPy reports test results, but a passing result does not prove that the entire network service works. It proves only that the configured data and conditions evaluated as expected at the time of collection. Choose checks that correspond to the change plan and combine them with other required validation, such as route reachability or application health when those are in scope.

| Operation | Input | Best question answered |
|---|---|---|
| Snap | Device and configured data collection | What state did the device report at this point? |
| Check | Existing snapshots and test criteria | Did values satisfy the configured comparison? |
| Snapcheck | New collection and test criteria | Does current state meet the test conditions? |
| Diff | Two data snapshots | What changed between the collected states? |

### Treat missing data deliberately

A missing XML node can mean the feature is not configured, the command did not return the expected information, or the XPath is wrong. JSNAPy provides an `ignore-null` flag that skips tests when selected XPath nodes are absent. That behavior may be appropriate for optional data, but it can hide an important gap if the node should always exist. Use skip behavior only when absence is expected and documented. Otherwise, make missing data a failure that requires investigation.

Use controlled test cases for normal state, a missing peer, an empty result, and a collection failure. Confirm that the tool distinguishes these outcomes. A report that says `pass` because every missing node was skipped is not proof that the required adjacency returned.

## How it works in practice

Before a change, define a named snapshot and collect the relevant routing data from each target router. Store the snapshot with the maintenance record. After the upgrade and service restoration, collect a second named snapshot using the same test definitions. Run the comparison and inspect both individual test results and any differences.

A simplified JSNAPy test file expresses the command data to collect and the criterion to check. The exact test operators and XPath depend on the response schema of the selected command:

```yaml
tests_include:
  - ospf_neighbor_present
ospf_neighbor_present:
  - command: show ospf neighbor
  - item:
      xpath: //ospf-neighbor
      tests:
        - exists: neighbor-state
          err: "Expected an OSPF neighbor state"
```

JSNAPy test files use a named list under `tests_include` and a detail section for each test. The XPath and element names must match the actual command response. Here, `command` and `item` are separate list entries. The `item` test inspects the first matching neighbor. A successful result says nothing about the remaining peers. A production test should identify the expected peer and evaluate the documented state field. If the XPath does not match the device response, the test may evaluate no data instead of checking the neighbor.

The run plan should state what makes the test pass. For example, the expected peer must appear in the neighbor list and show the required state. Do not copy a raw example from another platform without checking the actual Junos response shape. Verify the XPath against a representative snapshot. If the test selects no nodes, stop and check the response before adjusting conditions.

When a test fails, preserve the snapshot and test output. Determine whether the device returned a failure state, the expected peer was missing, the data format changed, or NETCONF collection failed. These are different problems. A collection failure means the state is unknown, not necessarily that the adjacency is down. Re-run only after resolving the cause and preserve the time of each attempt.

Use a small test file during development. Start with one target and one condition, inspect the XML and test output, then add additional checks. Once the criteria are clear, use inventory to scale across the maintenance group. Report results per device and avoid summarizing the whole group as healthy if one device failed collection.

Test operator selection should match the question. An `exists` check can confirm that a required element appears. A value equality test can compare a field with an expected string or integer. A range operator can check a numeric value against a defined range. A two-snapshot comparison can detect whether a selected value changed. Do not select a comparison merely because it sounds strict. For example, asserting that a routing table is identical before and after maintenance may fail for expected reasons, while checking for a required peer may express the real acceptance condition.

Snapshot naming and retention also affect operations. Use names that identify the phase, such as a pre-maintenance and post-maintenance marker, and store files with the change evidence. Avoid relying on file modification time alone when jobs may be rerun. If multiple devices are tested, keep the target identity part of the output naming so results cannot be confused. Protect snapshots if they include internal addresses or configuration details, and define how long the team needs them for audit and troubleshooting.

:::warning Common pitfalls
- Treating a snapshot diff as a pass/fail decision. Diff shows differences; test conditions define acceptance.
- Checking that any neighbor exists instead of checking the required peer.
- Ignoring absent XPath nodes when they indicate missing service state.
- Comparing snapshots collected with different commands or from different devices.
- Treating NETCONF collection failure as proof that the network protocol is down.
:::

:::exam-lens Exam focus
- Identify JSNAPy as a Python tool for capturing and verifying Junos state.
- Explain the difference between snap, check, snapcheck, and diff operations.
- Recognize that YAML configuration and test files define collection and test criteria.
- Interpret missing XPath data carefully and distinguish it from a failed operational check.
:::

### Case review: resolve competing explanations

Before a line-card replacement, JSNAPy captures interface state on core-7. The post-change test reports one interface node missing. Device output shows the card disabled, and the approved change record says that port was retired. One explanation is failed restoration; another is a stale test expectation. Compare selected test nodes with approved scope and current device output. If retirement is confirmed, update the baseline and test expectation through review. Do not suppress every missing-node result. A separate peer appears in the snapshot but its adjacency differs from the earlier state. The peer is in an approved maintenance window. A difference alone does not establish a fault, and it does not prove recovery. Correlate timestamps with both change records, run the defined check after the window, and report pending status until the expected state is observed. Snapshot output is evidence for a defined condition, not a substitute for operational context.

:::predict The snapshot lacks a port that the approved change retired. Is restoration confirmed failed?
No. Verify device output and change scope, then revise the reviewed expectation for that port. Keep the finding visible until the baseline update is approved.
:::

## Summary

- JSNAPy captures Junos operational or configuration data and evaluates it through test conditions.
- It uses NETCONF and Junos PyEZ for device connections.
- Snapshots are useful before and after maintenance when the data and criteria are comparable.
- A diff reports changes; tests determine whether values meet defined expectations.
- Missing values and collection errors need explicit handling.
