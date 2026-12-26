---
id: nca-l-3.3
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-3.3]
lang: en
title: "Plan a software maintenance cycle with Life Cycle Manager"
summary: "Inventory installed versions, review compatible updates and dependencies, apply an approved plan, and validate the cluster afterward."
scenario: "An administrator receives a security maintenance ticket for a Nutanix cluster. LCM shows several software updates, but the team has not reviewed prerequisites or the upgrade order. You need to inspect inventory, choose a supported plan, and confirm the system after the maintenance window."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automatically identifies available updates", "automated dependency management", "automates pre-upgrade health checks"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-life-cycle-manager
    title: "Nutanix Life Cycle Manager Datasheet"
    checked: 2026-12-18
    expect: ["Full-Stack Updates", "Upgrade Pre-Checks", "health, capacity, and version compatibility"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An administrator receives a security maintenance ticket for a Nutanix cluster. LCM reports updates for several software components. The requestor assumes that selecting all of them and choosing update will be sufficient, but the ticket does not mention prerequisites, sequencing, health checks, or a recovery plan. You need to review the system state, select a supported plan, and verify the cluster after the maintenance window.
:::

## What you need to know

### Inventory is an inspection step

Life Cycle Manager (LCM) supports lifecycle work for Nutanix software and qualified hardware firmware. Its inventory operation identifies component versions and available updates. Treat inventory as an inspection step. It describes the environment LCM can see at that time. It does not mean every listed package is appropriate for the cluster or approved for immediate installation.

Before an update, confirm the cluster, release, components, and intended maintenance objective. Check whether the task is a security patch, feature update, compatibility correction, or planned release change. Read the applicable release notes and requirements. If the task is a response to an active vulnerability, confirm the required remediation scope with the security owner rather than updating unrelated components.

### Review compatibility and dependencies

Infrastructure components depend on one another. LCM provides dependency and compatibility validation and can build an update plan. Review the selected components, order, and any preconditions before applying the plan. A component may need a prerequisite version, a supported source release, or an available resource on the cluster.

Do not treat the latest version as the target automatically. The approved target should satisfy the change objective and the supported upgrade path. If a hardware firmware update is included, confirm the platform and component are qualified for that update. If the cluster is a dark site, follow the current offline bundle workflow and verify that the downloaded content matches the cluster and target release.

### Pre-checks and cluster health

LCM performs pre-upgrade health checks to identify risks before changes begin. The administrator should also review cluster health, redundancy state, available capacity, alerts, tasks, and any workload constraints relevant to the planned update. A successful pre-check is useful evidence, but it does not replace reading the change plan or assessing business impact.

If a check fails or reports a warning, investigate it before proceeding. Some warnings may be informational, but the operator should understand their meaning and whether they block the update. Document the exception and approval if a change proceeds with a known issue. Do not suppress alerts simply to make the screen appear ready.

### Apply updates in an approved window

After selecting the target components and reviewing the plan, schedule the update according to the change process. Confirm the window, stakeholder communication, and recovery contact. Monitor each task in Prism and LCM. Stop if a component fails or the cluster state differs from the plan. Do not start overlapping maintenance tasks unless the supported procedure explicitly allows it.

LCM can orchestrate software and firmware updates across components. The workflow may require cluster resources and may perform host-level operations. Set expectations with application owners and review whether any component can cause workload interruption or require a reboot. Product marketing that describes non-disruptive upgrades does not mean every environment, component, or operation has zero impact.

### Validate the result and maintain a record

After the update, confirm the target versions, task status, cluster health, alerts, capacity, and application behavior. Compare the result with the approved plan. If the update failed or stopped partway, preserve task details and follow the supported recovery procedure rather than repeating the operation without diagnosis.

Record the inventory, selected plan, approvals, task outcomes, version changes, and post-update validation. This helps the next operator understand what changed and supports audit or incident follow-up. For future maintenance, run a new inventory because component versions and available updates can change over time.

| Stage | Operator decision | Evidence to review |
|---|---|---|
| Inventory | Is the correct cluster and component set being inspected? | Installed versions and available updates |
| Plan | Do the target versions and dependencies match the change objective? | Compatibility results, prerequisites, sequence, and scope |
| Pre-check | Is the cluster ready for the selected update? | Health, capacity, redundancy, alerts, and LCM checks |
| Apply | Is this the approved window and is the plan progressing normally? | Task status and cluster state during each step |
| Validate | Did the software reach the target state and do workloads remain healthy? | Versions, alerts, service checks, and owner confirmation |

## How it works in practice

For a security maintenance change, use LCM in a controlled cycle.

1. Confirm the target cluster, security ticket, required component versions, maintenance window, and responsible approver.
2. Run an LCM inventory and confirm the installed versions and updates available for that cluster.
3. Review the applicable release notes and compatibility path. Select only components required by the approved change.
4. Review the LCM plan, dependency order, capacity, and health pre-check results. Resolve blocking findings or document the approved exception.
5. Apply the plan in the maintenance window. Monitor LCM tasks and Prism alerts throughout the operation.
6. If a task fails, stop and capture its output. Follow the vendor's recovery guidance before retrying.
7. After completion, confirm target versions, cluster health, critical alerts, and application behavior with the service owner.

This process makes the update repeatable and reviewable. The change record should explain why the selected components were updated and how the team confirmed the service afterward.

If LCM reports a dependency, keep it attached to the plan instead of manually skipping it. The dependency may establish a supported order between components. If the plan proposes a component outside the ticket's stated scope, stop and ask whether the change needs a separate approval. This is especially important when the plan includes firmware or a hypervisor update that has a different application impact from a software patch.

During a partial failure, preserve the task identifier, component name, stage, and error text. Check whether LCM marked the component as failed, pending, or already updated. Compare the installed version in a fresh inventory rather than assuming that a failed task made no change. Before retrying, verify whether the vendor's recovery guidance requires a prerequisite repair, a new inventory, or a support case. Repeating an update without this check can make the state harder to understand.

After the maintenance window, validate services that exercise different parts of the stack. A VM boot check does not verify application login, storage access, or network paths. Ask the service owner to perform an agreed transaction or health check. Compare the results with the pre-change baseline and include any expected restart or alert behavior in the closure notes. If the cluster is healthy but one service fails, keep the infrastructure change and application incident linked while the fault is isolated.

:::predict LCM inventory lists an update, but its compatibility check reports an unresolved dependency. What should the operator do before the window?
Resolve and review the dependency, then rerun the supported pre-checks and confirm cluster health. Do not apply the update from the inventory listing alone.
:::

:::warning Common pitfalls
- **Selecting every available update without checking scope.** Match the selected components to the approved objective.
- **Skipping inventory or compatibility review.** Confirm current versions, prerequisites, and dependencies.
- **Ignoring failed pre-checks.** Investigate findings and document approved exceptions before applying changes.
- **Assuming every component update is non-disruptive.** Review release notes, restart needs, and workload impact.
- **Retrying a failed update without diagnosis.** Preserve output and follow the supported recovery path.
:::

:::exam-lens Exam focus
- Distinguish inventory from the update operation.
- Use LCM compatibility and dependency information to review an update plan.
- Interpret pre-check and cluster health results before maintenance.
- Monitor the update and stop when the task or cluster state differs from the plan.
- Validate versions and workload health after the change.
:::

## Summary

- LCM inventory reports component versions and available updates.
- Review compatibility, dependencies, release notes, and maintenance requirements before applying changes.
- Use health checks and cluster state to assess readiness.
- Monitor update tasks and investigate failures before retrying.
- Verify versions, alerts, and application behavior after maintenance.
