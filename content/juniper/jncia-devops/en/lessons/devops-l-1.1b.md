---
id: devops-l-1.1b
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-1.1]
lang: en
title: "Build a repeatable Junos change workflow"
summary: "Use an automation framework to plan, validate, apply, and verify a controlled Junos change."
scenario: "A change manager asks for a repeatable process that updates NTP configuration on a fleet and retains evidence for review."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["Automation frameworks", "DevOps culture, practices, and tools"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["user account access privileges are enforced", "Junos XML APIs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A managed service provider receives a ticket to standardize NTP servers on 45 Junos devices. The previous engineer ran a series of manual commands and saved screenshots, but the records do not show which devices were skipped. The new change manager wants a process that can be reviewed before execution, safely resumed after a partial failure, and checked against the requested state afterward. Your job is to design that workflow using tools and framework concepts rather than a long sequence of untracked commands.
:::

## What you need to know

### A framework adds repeatable structure

An automation framework supplies a reusable way to organize inputs, devices, tasks, and outcomes. It may provide inventory handling, variables, connection plugins, task sequencing, logging, or error reporting. A framework does not decide whether a change is correct. The team must define the desired state and the checks that prove it was reached. The exam objective asks you to identify automation tools and frameworks, so focus on how they support a workflow and where an operator still needs to make a decision.

A one-off script can be appropriate for a small, well-bounded task. As the task becomes recurring, multi-device, or shared across operators, common framework features reduce duplication. Inventory gives one source for device identity. Variables separate environment-specific values from code. Task boundaries let a job report which stage failed. A role or module can package a repeated operation for consistent use. These benefits come with a maintenance cost: someone must own dependencies, credentials, framework versions, and job definitions.

### Use desired state and idempotence

Desired state describes the configuration the device should have after the workflow finishes. The job compares current state with that target and changes only what differs. An idempotent task can run more than once without creating extra effects after the desired value is present. This is valuable after timeouts or partial failures because the operator can safely re-run the approved job after checking current state.

Do not confuse idempotence with safety. A repeatedly applied broad or incorrect configuration is still harmful. First validate target devices and requested values. Then present a plan and review the candidate change. Idempotence helps prevent duplicate effects, while authorization, change review, limited scope, and verification manage risk.

### Make stages visible

A fleet task should separate validation, connection, data collection, candidate generation, review, application, and post-change checks. This makes failures easier to classify. A malformed inventory file is an input failure. An unreachable management address is a transport failure. A permission error is an access failure. A rejected candidate is a device validation failure. A mismatch after commit is a verification failure. When the report names the failed stage, the operator can route the issue to the right owner.

| Stage | Example control | Evidence to retain |
|---|---|---|
| Validate | Check required NTP addresses and unique targets | Input version and validation result |
| Plan | Compare current NTP configuration with desired state | Target list and planned diff |
| Approve | Obtain change owner approval before mutation | Ticket reference and approval identity |
| Apply | Commit only reviewed changes | Per-device commit result |
| Verify | Read back configured servers and service state | Per-device observed state |
| Close | Reconcile every target to a final status | Completion report and exceptions |

### Keep permissions and credentials separate

Frameworks often make it easier to run a task against many targets. That convenience increases the importance of identity control. Use a dedicated automation account whose Junos permissions fit the task. The Junos account controls device operations even when a framework or Python library initiates them. Store credentials outside source code and inventory. Limit who can edit job definitions, approve execution, retrieve secrets, and read logs.

The framework's own credentials and the device's credentials are separate concerns. The runner may authenticate to a job platform, retrieve a secret, and then use that secret to open a Junos management session. If any boundary fails, report it explicitly. Avoid a design where a job editor can extract a shared administrator password from logs or configuration files.

## How it works in practice

Before the window, the change owner defines the desired NTP server list in a reviewed data file. The job validates the file, checks for duplicate or out-of-scope targets, and performs a read-only collection. It creates a plan containing the devices that need changes and the candidate diff for each. The operator checks that the proposed list matches the ticket and approves the run.

During execution, each device receives only the reviewed NTP change. The job records success or failure for each target and continues only according to the agreed failure policy. If a timeout occurs after a commit request, the workflow reconnects and reads current state before retrying. It does not assume the operation failed just because the client did not receive a response. After application, the job reads the NTP configuration back and compares it with the requested state.

For example, the final report could state that 42 devices were changed and verified, two were already compliant, and one could not be reached. This is more useful than a single `job succeeded` flag. The change remains incomplete until the exception is resolved or the owner accepts it as an explicit deviation.

Store the input revision, ticket identifier, approver, planned diff, execution result, and verification output together. Do not retain passwords or private keys in the evidence bundle. Ensure the records show which devices were not reached and when the data was collected. A report that omits failed devices can falsely suggest complete coverage.

:::warning Common pitfalls
- Treating a framework as proof that the task is safe. Validate desired state and review the plan.
- Re-running a timed-out change without reading current device state. The first request may have committed.
- Hiding partial failures behind an overall success result. Report status for every target.
- Giving job editors unrestricted device credentials. Separate editing, approval, and secret access.
- Keeping only screenshots. Retain machine-readable inputs, diffs, and verification results.
:::

:::exam-lens Exam focus
- Explain how an automation framework organizes repeatable device workflows.
- Recognize idempotence as useful for safe retries, not a substitute for scope review.
- Identify validation, approval, application, and verification as distinct stages.
- Connect Junos device permissions to automated operations.
:::

## Evidence from the NTP rollout

The pilot record contains a useful discrepancy. The framework says 45 tasks completed, but the post-run report shows 43 devices with the requested NTP servers. One host is unreachable and another has the desired values already. These are not equivalent outcomes. The compliant host may be a successful no-op, while the unreachable host has no confirmed state. A task count can also include a connection attempt or skipped task, depending on how the job reports status. Inspect the per-host results and the device state before treating the aggregate as a completion measure.

The operator considers two explanations for the unreachable host. It might be a temporary management path interruption, or the inventory could point to a retired address. The available evidence is a failed connection before the job records a device identity and a current inventory entry last reviewed months ago. That evidence does not justify changing NTP values or retrying indefinitely. Ask the inventory owner to confirm the management address, then perform a bounded read check. If the device is retired, remove it from this run only through the approved inventory process. If it is active and reachable, inspect current NTP configuration and apply the reviewed desired state.

For the 43 confirmed devices, retain the approved input values, code revision, target inventory, run time, per-host result, and post-run read. This answers which workflow ran and what it observed. A framework helps make these stages consistent and visible. Version-controlled data makes the target list reviewable. Idempotent logic allows a later run to converge devices that still differ, but it does not excuse a stale inventory or incorrect server value. The resolution is to distinguish changed, already compliant, and unresolved devices, and to close the change only when every in-scope device has a documented disposition.

:::predict The NTP job confirms 43 devices, one already compliant, and one unreachable before device identity. What does the failed connection establish?
It establishes that this run did not confirm device state. It does not show whether NTP was changed, already correct, or whether the inventory address is stale.
:::

```oca-lab
{
  "id": "jncia-devops-ntp-rollout-branch",
  "type": "branch",
  "title": "Triage a partial NTP rollout",
  "start": "host-result",
  "nodes": {
    "host-result": {
      "prompt": "The job reports 43 verified devices, one already compliant, and one unreachable. What is the next action for the unreachable target?",
      "choices": [
        {
          "label": "Have the inventory owner confirm the address, then perform a bounded read check",
          "verdict": "best",
          "outcome": "The target identity and reachability are checked before any write.",
          "explain": "A pre-identity connection failure cannot distinguish a stale address from a temporary path issue. Inventory review and a read check narrow the cause.",
          "next": "closeout"
        },
        {
          "label": "Remove it from scope and report all 45 complete",
          "verdict": "avoid",
          "outcome": "The report hides an unresolved in-scope device.",
          "explain": "Changing scope requires an approved disposition. A failed connection is not evidence that the device is retired or compliant."
        }
      ]
    },
    "closeout": {
      "prompt": "The read confirms that the device is active and still uses the old NTP values. What should happen?",
      "choices": [
        {
          "label": "Repeat the entire fleet run without checking its inputs",
          "verdict": "avoid",
          "outcome": "A known inventory and targeting issue may recur.",
          "explain": "The observed gap is isolated to one confirmed device. Repeating all targets adds noise and does not correct stale inventory risk."
        },
        {
          "label": "Apply the reviewed desired values to this device and verify them afterward",
          "verdict": "best",
          "outcome": "The remaining difference is corrected with an auditable per-device result.",
          "explain": "The host is confirmed in scope and its current state differs from the request. A scoped convergence run addresses that evidence."
        }
      ]
    }
  }
}
```

## Summary

- Frameworks help structure inventory, tasks, and outcomes across devices.
- Desired state and idempotent operations make reruns predictable.
- Every batch should report each target and distinguish input, connection, access, and verification failures.
- Separate job-platform access, approval, secrets, and device privileges.
- Retain useful evidence without retaining credentials.
