---
id: nca-l-1.3
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-1.3]
lang: en
title: "Choose Nutanix tools for deployment, upgrades, migration, and health checks"
summary: "Match Foundation, Life Cycle Manager, Nutanix Move, and Nutanix Cluster Check to the task they support in a cluster lifecycle."
scenario: "An operations queue contains a new-cluster deployment, a planned software upgrade, a migration project, and a pre-change health review. The administrator must route each task to the right Nutanix tool and avoid using a deployment utility on an existing cluster."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure"
    checked: 2026-12-18
    expect: ["Foundation and Foundation Central for initial deployment", "Lifecycle Manager (LCM)"]
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automates and orchestrates software and firmware updates", "automatically identifies available updates and compliance gaps", "automates pre-upgrade health checks"]
  - url: https://www.nutanix.com/blog/flexible-vm-migrations-to-the-nutanix-cloud-platform-with-move-directpath
    title: "Flexible VM Migrations to the Nutanix Cloud Platform with Move DirectPath"
    checked: 2026-12-18
    expect: ["Nutanix Move migration tool", "orchestrated workflow that helps prepare, validate, and migrate workloads"]
  - url: https://next.nutanix.com/how-it-works-22/running-nutanix-cluster-check-log-collector-using-prism-web-console-37399
    title: "Running Nutanix Cluster Check and Log Collector using Prism Web Console"
    checked: 2026-12-18
    expect: ["NCC (Nutanix Cluster Check) is a framework of scripts that can help diagnose cluster health", "Actions > Run Checks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A systems team has four tickets for a Nutanix environment: configure newly delivered nodes, assess a software update, migrate a group of VMs, and check cluster health before a maintenance window. A new administrator sees several tools in the runbook and asks which one applies to each ticket. The senior operator needs a clear task map before any changes are made.
:::

## What you need to know

### Tools map to lifecycle stages

Nutanix tools support different stages of infrastructure work. Foundation and Foundation Central support initial deployment. Life Cycle Manager (LCM) coordinates software and firmware update work. Nutanix Move provides a workload migration workflow. Nutanix Cluster Check (NCC) runs checks that help identify health or configuration issues. Prism provides the management interface where operators inspect state and perform many cluster tasks.

The products can appear in the same project, but one does not replace the others. Deployment creates or prepares a cluster. Lifecycle management applies supported updates. Migration moves workloads between supported environments. A health check provides evidence about current conditions. Treating every operation as a generic "Nutanix task" can lead to incorrect sequencing or a change on the wrong system.

### Foundation for initial deployment

Foundation is associated with initial configuration and deployment of Nutanix nodes and clusters. Nutanix describes Foundation and Foundation Central as tools for initial deployment. A deployment plan must account for supported node and software combinations, management and cluster network details, and the intended hypervisor and AOS configuration. The exact choices depend on the hardware and release.

Foundation is not the routine mechanism for adding capacity to an already operating cluster. Nutanix's deployment guidance distinguishes initial imaging and configuration from using Prism's cluster expansion workflow for a running cluster. For a live expansion, follow the current cluster expansion procedure and confirm compatibility. Reimaging a node is a different task from adding a prepared node to an existing cluster.

### Life Cycle Manager for supported updates

LCM manages parts of the software and firmware lifecycle. Nutanix describes it as automating and orchestrating updates, maintaining an inventory of versions, identifying available updates, and validating dependencies. Its workflows can run health checks and generate an upgrade plan. These checks reduce guesswork, but the operator still needs to review the plan, release notes, compatibility, and maintenance requirements.

Before a change, identify the scope. An inventory operation tells you what components and versions are present. An update plan shows selected components and dependencies. A planned upgrade should have a defined maintenance window, a rollback or recovery plan appropriate to the change, and an owner who can verify workload behavior afterward. Do not equate "update available" with "safe to apply now".

### Nutanix Move for workload migration

Nutanix Move supports migration workflows for workloads moving to Nutanix destinations. Nutanix describes Move as an orchestrated workflow to prepare, validate, and migrate workloads. The tool helps organize the transfer, while the project team remains responsible for application-level readiness and the final cutover decision.

Migration planning includes source and destination compatibility, network mapping, storage requirements, VM dependencies, maintenance timing, and validation criteria. A test migration can reveal configuration problems before a production wave. After cutover, check the guest, application, monitoring, and backup processes. Move is a migration tool, not a replacement for Prism or ongoing platform operations.

### NCC for cluster health checks

Nutanix Cluster Check is a framework for running checks against cluster components and configuration. It can help an administrator find conditions that should be reviewed before a change. The Prism Element web console guide documents running checks from the Health dashboard. Operators can select checks and review the task status and output.

NCC results are evidence, not an automatic approval to proceed. A warning may be expected or may require action. A successful check only covers the checks that ran and the system state at that time. Read the result, investigate failures, and compare the findings with the change's prerequisites. Keep the report with the change record when it supports the maintenance decision.

| Tool | Typical task | What it does not replace |
|---|---|---|
| Foundation or Foundation Central | Initial node or cluster deployment | Prism cluster expansion for an existing cluster |
| Life Cycle Manager | Inventory and supported software or firmware updates | Release notes, compatibility review, and operator approval |
| Nutanix Move | Prepare, validate, and migrate supported workloads | Application validation and steady-state operations |
| Nutanix Cluster Check | Run selected cluster health checks | Reading results and resolving identified conditions |
| Prism | Inspect and administer Nutanix resources | Specialized workflows that have their own tool |

## How it works in practice

For a planned maintenance window, use a sequence that preserves evidence and separates inspection from change execution.

1. In Prism, identify the target cluster and capture its current health, capacity, and relevant alerts.
2. Run the required NCC checks for the cluster. Review failed and warning results. Resolve blocking findings or document why a finding does not block the change.
3. Use LCM inventory to inspect current software and firmware versions. Review available updates and dependencies for the target release.
4. Read the release notes and compatibility requirements. Confirm the selected components, upgrade order, maintenance window, and recovery plan with the change owner.
5. Apply the approved LCM plan. Monitor tasks and system status during the change. Do not close the ticket until the planned checks finish.
6. Validate application access, VM state, cluster health, and alerts after the update. Attach the evidence to the change record.

If the ticket instead concerns migration, use Move's preparation and validation flow, then schedule the cutover. If the task is initial cluster deployment, follow Foundation documentation. This routing prevents a common mistake: choosing a tool by familiarity instead of by the lifecycle operation required.

:::predict A ticket covers newly delivered nodes, an approved software update, VMs moving from another platform, and a health review before maintenance. Which tool should be matched to each lifecycle task, and what evidence must be refreshed if the cluster changes after the review?
Use Foundation or Foundation Central for initial deployment, LCM for supported software and firmware updates, Nutanix Move for workload migration, and NCC for cluster health diagnostics. If expansion, migration, or another change alters the environment after the health review, refresh the evidence relevant to the next operation. A completed check describes the observed state and selected checks, not a guarantee about a later state.
:::

:::warning Common pitfalls
- **Using Foundation to add a node to a running cluster.** Use the documented Prism expansion workflow for an existing cluster.
- **Applying every update shown by LCM immediately.** Check compatibility, dependencies, health, and the approved maintenance plan.
- **Treating an NCC pass as a complete readiness guarantee.** Read the checks that ran and review their warnings and limitations.
- **Assuming Move validates the business application.** The application owner must validate service behavior and approve cutover.
- **Skipping post-change checks.** Compare VM state, alerts, health, and application access with the change plan.
:::

:::exam-lens Exam focus
- Match Foundation to initial deployment, LCM to upgrades, Move to migration, and NCC to health checks.
- Distinguish initial deployment from expansion of an existing cluster.
- Explain why LCM inventory, compatibility checks, and upgrade planning precede applying changes.
- Interpret health-check output as operational evidence that requires review.
:::

## Summary

- Nutanix tools are designed for different lifecycle tasks.
- Foundation supports initial deployment, while Prism workflows handle expansion of an existing cluster.
- LCM inventories and coordinates supported software and firmware updates.
- Nutanix Move organizes workload migration, while application teams validate the service.
- NCC checks cluster health, and administrators must interpret its findings before a change.
