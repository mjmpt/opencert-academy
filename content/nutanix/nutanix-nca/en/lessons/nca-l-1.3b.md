---
id: nca-l-1.3b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-1.3]
lang: en
title: "Choose a tool from the lifecycle stage and risk"
summary: "Separate initial deployment, expansion, update, migration, and diagnostic work, then sequence the right tools."
scenario: "An operations queue has a new site deployment, an existing cluster expansion, a planned LCM update, and a pre-change health review. The administrator must select tools and keep the tasks in a safe order."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["Foundation and Foundation Central for initial deployment", "Lifecycle Manager (LCM)"]
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automates and orchestrates software and firmware updates", "automates pre-upgrade health checks"]
  - url: https://www.nutanix.com/blog/flexible-vm-migrations-to-the-nutanix-cloud-platform-with-move-directpath
    title: "Flexible VM Migrations to the Nutanix Cloud Platform with Move DirectPath"
    checked: 2026-12-18
    expect: ["Nutanix Move migration tool", "orchestrated workflow that helps prepare, validate, and migrate workloads"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An operations queue contains four tickets: deploy a new site, add a node to an existing cluster, apply an approved software update, and run diagnostics before a maintenance window. A new administrator sees Foundation, Prism, LCM, Move, and NCC in the runbook. Before assigning work, the lead must separate the lifecycle stage for each ticket and decide which evidence is needed between steps.
:::

## What you need to know

### Tool selection starts with the state you are changing

The same physical node can be involved in different tasks, but the task purpose determines the tool. Foundation and Foundation Central support initial deployment. An operating cluster expansion is an administrative change to an existing system and follows the supported Prism expansion workflow. LCM manages supported software and firmware updates. Nutanix Move supports workload migration. NCC provides diagnostic checks. Prism is the management interface used to inspect and administer resources.

First describe the current state and intended result. “Prepare a newly delivered node for its first cluster” differs from “add capacity to a running cluster.” “Move a VM to Nutanix” differs from “update software on the destination cluster.” This wording prevents a tool name from being selected only because it appeared in an earlier runbook.

### Separate preparation from execution

Tools often provide prechecks or inventory, but inspection is not the same as approval. A health check can report conditions. An LCM inventory can identify versions and available updates. A migration assessment can expose mapping and compatibility work. Each result informs a decision. The change owner still approves the target, schedule, and scope.

Plan the sequence so a result is current when the next operation begins. If a hardware or software change occurs after a check, review whether the evidence is still useful. A health result gathered before an expansion may not describe the post-expansion state. An inventory captured before another operator updates a component may no longer match the LCM plan. Rerun or refresh the assessment when the system has materially changed.

### Match the evidence to the tool

For initial deployment, verify the intended cluster design, network details, node identity, and supported software combination before imaging or configuration. For expansion, verify the existing cluster health, node compatibility, available capacity, and current configuration. For LCM, review inventory, selected components, dependencies, health checks, and update plan. For Move, document source and destination, network and storage mapping, VM dependencies, cutover, and validation. For NCC, review selected checks, task outcome, affected object, and findings.

Do not treat a successful task status as a complete acceptance test. Foundation completing a deployment does not confirm that an application is ready. LCM completing an update does not validate every business transaction. Move finishing a transfer does not prove that the service can reach its dependencies. NCC completing checks means only that the selected checks returned results for the observed state.

### Stop when the intended tool or target is unclear

If the ticket does not identify whether the work is a new deployment or an expansion, do not choose a deployment utility by guess. Confirm the system state with the requestor. If a migration project has not documented rollback criteria, resolve that gap before production cutover. If LCM presents components outside the approved scope, obtain the required change approval. If NCC shows a finding that changes the risk, reassess the maintenance plan.

Escalation is appropriate when the available workflow cannot establish compatibility, when the target is unsupported, or when a task fails with uncertain partial state. Preserve the task identifier and output. Do not retry an uncertain operation merely to see whether it works. Identify the owner who can interpret the result or follow the vendor support process.

| Lifecycle stage | Tool or interface | Decision evidence before execution |
|---|---|---|
| New system deployment | Foundation or Foundation Central | Node identity, network plan, design, supported combination |
| Running cluster expansion | Prism supported expansion workflow | Health, capacity, compatibility, license and failure design |
| Software or firmware update | LCM | Inventory, dependencies, checks, plan, approval, window |
| Workload transfer | Nutanix Move | Source and target support, mappings, cutover, application acceptance |
| Diagnostics before change | NCC through supported interface | Selected checks, current scope, task output, finding owner |

## How it works in practice

Use the four-ticket queue to practice tool selection and sequencing.

1. For the new site, confirm node identity, network details, design, and supported configuration. Use the current Foundation workflow for initial deployment.
2. For the running cluster, confirm that the node is intended for expansion rather than initial imaging. Review cluster health, compatibility, capacity, and the supported Prism expansion process.
3. Before the software update, run the relevant health checks and LCM inventory. Compare the proposed plan with the approved component scope and maintenance window.
4. For a VM migration, use Move's supported preparation and validation workflow. Record network mapping, storage needs, dependencies, and rollback criteria before cutover.
5. After each task, inspect its final status and output. Confirm the result at the next layer, such as cluster membership, installed version, or application transaction.
6. Update each ticket with tool, target, task identifier, evidence reviewed, unresolved issue, and next owner.

Suppose the expansion ticket says “reimage the node and add it to the cluster.” That combines two distinct stages. Clarify whether the node is unconfigured and must be prepared or is already ready to join an operating cluster. Reimaging a node can erase or alter its state. Do not run Foundation on a cluster member just because the ticket uses the word “add.” Confirm the current node state and follow the correct documented workflow.

Suppose an LCM update is scheduled after a workload migration. Run a fresh health review and inventory at the destination before applying the update. The migration may change placement or load, which can affect the maintenance decision. Keep the migration acceptance result separate from the software update result. If the application has not passed its post-migration check, resolve or formally accept that risk before starting another change.

Suppose NCC reports an issue that appears unrelated to the requested work. Record the affected object and read the details before dismissing it. Ask whether the condition affects capacity, redundancy, or the planned maintenance path. If it does not block the change, document the reason and the owner for follow-up. If the effect is unknown, stop and investigate rather than treating “unrelated” as an assumption.

This sequencing gives each operation a clear input and output. The operator knows what state was assessed, what action was approved, and what evidence closes the task. It also makes handoff easier because another administrator can tell whether a ticket is waiting on a health decision, a deployment, an update, or service acceptance.

:::predict The change queue shows a blank new site, a node intended for an already operating cluster, a scoped LCM update, and a migration project. Which lifecycle distinction prevents the deployment ticket from being confused with expansion, and what should happen when a precheck result no longer reflects the current cluster?
Treat first deployment and expansion as separate states. Foundation supports initial deployment; the existing cluster’s supported expansion workflow applies to adding capacity to that cluster. LCM owns supported update orchestration and Move supports workload migration. If the cluster changes after a precheck, refresh the relevant health or inventory evidence and reassess approval before execution.
:::

```oca-lab
{
  "id": "nca-l-1-3b-lifecycle-sequence",
  "title": "Sequence deployment and maintenance work",
  "start": "node-state",
  "nodes": {
    "node-state": {
      "prompt": "One ticket is for blank nodes at a new site. Another adds a node to a running cluster. Which plan respects the different lifecycle states?",
      "choices": [
        {
          "label": "Use Foundation for initial deployment at the new site and the supported Prism expansion workflow for the existing cluster.",
          "verdict": "best",
          "next": "stale-check",
          "outcome": "The tools follow the state of each target.",
          "explain": "A blank new deployment and an operating cluster expansion are different tasks. Confirm node identity and compatibility before either workflow."
        },
        {
          "label": "Run Foundation against both targets because both tickets mention nodes.",
          "verdict": "avoid",
          "outcome": "The operating cluster task is being treated as first deployment.",
          "explain": "The second ticket explicitly targets a running cluster. Follow its supported expansion workflow instead of selecting a tool from the shared word “node.”"
        }
      ]
    },
    "stale-check": {
      "prompt": "NCC and LCM inventory were reviewed, then a separate approved change altered the cluster before the update window. What should happen before the update proceeds?",
      "choices": [
        {
          "label": "Proceed from the old green results because the earlier check completed successfully.",
          "verdict": "avoid",
          "outcome": "The update decision relies on evidence for a previous state.",
          "explain": "A completed check cannot describe changes made afterward. Recheck the current state and preserve the decision trail."
        },
        {
          "label": "Refresh the relevant health checks and inventory, compare the LCM plan with approved scope, and reassess the window.",
          "verdict": "best",
          "outcome": "The update decision uses evidence from the current state.",
          "explain": "The earlier evidence predates a material cluster change. Refresh it and review any changed findings or components before proceeding."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Using Foundation for a routine expansion without confirming node state.** Distinguish initial deployment from joining an existing cluster.
- **Treating a check or inventory as change approval.** The owner still approves scope and timing.
- **Using stale evidence after another operation changed the cluster.** Refresh assessments when state changes materially.
- **Retrying a failed task without understanding partial state.** Preserve output and follow the supported recovery path.
- **Closing a task at the tool level only.** Verify the resulting cluster, workload, or application state.
:::

:::exam-lens Exam focus
- Match Foundation, Prism, LCM, Move, and NCC to their lifecycle roles.
- Distinguish initial deployment from expansion of an operating cluster.
- Sequence health review, inventory, approval, execution, and validation.
- Recognize when to refresh evidence, stop, or escalate.
:::

## Summary

- Select a tool from the current system state and intended change.
- Use the right workflow for deployment, expansion, updates, migration, or diagnostics.
- Checks and inventory inform decisions but do not grant approval.
- Refresh evidence if an operation changes the state being assessed.
- Validate results at the cluster and workload levels before closing the ticket.
