---
id: nca-l-4.1
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.1]
lang: en
title: "Run a health check and act on its findings"
summary: "Choose a health check for the change, review its findings, and confirm whether the cluster is ready for work."
scenario: "A change ticket proposes an AHV upgrade after an alert cleared. The operator must run health checks, interpret current findings, and decide whether to proceed or investigate first."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["Proactive Health Monitoring", "customizable health checks"]
  - url: https://next.nutanix.com/how-it-works-22/running-nutanix-cluster-check-log-collector-using-prism-web-console-37399
    title: "Running Nutanix Cluster Check & Log Collector using Prism Web Console"
    checked: 2026-12-18
    expect: ["NCC (Nutanix Cluster Check) is a framework of scripts that can help diagnose cluster health", "Health page, select Actions > Run Checks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A change ticket proposes an AHV upgrade after an alert cleared. The operator sees a green summary panel and assumes the cluster is ready. You need to run an appropriate health check, distinguish current findings from historical events, and decide what evidence supports the change.
:::

## What you need to know

### A health check is a point-in-time assessment

Prism provides health monitoring, diagnostics, alerts, and health checks. Nutanix Cluster Check (NCC) is a framework of scripts that can help diagnose cluster health. A check evaluates selected conditions at a particular time. It does not certify that every application is healthy or that no new fault can occur after the check completes.

Run checks that match the planned operation. Before an upgrade, review the supported pre-upgrade checks for the installed release. Before a capacity or hardware change, review the cluster state and the checks relevant to that work. Avoid treating a broad green indicator as a substitute for reading the findings. The summary may hide a warning that matters to the specific change.

### Select scope and record context

Confirm which cluster is selected before running a check. In a multi-cluster environment, similar names can lead to checking the wrong site. Record the cluster identifier, software release, check selection, start time, and task result. If you compare results from two runs, make sure the cluster and check scope are the same.

NCC checks can be run from the Prism web console on supported configurations. In the documented flow, an operator opens the Health page, selects Actions, then Run Checks, chooses checks, and starts the task. The Tasks page provides a task summary and output. User interface labels can differ by release, so use the documentation for the deployed version when a menu is not present.

### Interpret a finding before deciding

Read each result in context. Identify the affected object, severity, condition, evidence, and recommended action. Determine whether the finding is active, informational, or historical. A check that reports a condition does not always identify the underlying cause. Use the details and linked documentation to decide whether the issue blocks the planned work.

Separate platform readiness from service readiness. A cluster check may report healthy infrastructure while a business application has an independent failure. Ask the workload owner to confirm the service checks relevant to the maintenance window. Conversely, an application symptom may be caused by an infrastructure condition that a broad summary does not make obvious. Correlate timestamps and affected hosts, VMs, networks, and storage objects.

### Decide whether to proceed, defer, or escalate

Proceed only when the check scope matches the work, blocking findings are resolved, and the change owner accepts any documented residual risk. Defer the work when a critical condition is unexplained, the cluster is degraded, or the evidence is incomplete. Escalate when the output suggests a product defect, an unsupported state, or a condition whose impact cannot be determined from the available guidance.

Do not dismiss a finding just because the same message appeared before. Verify that the underlying condition has been corrected and that the current check reflects the expected state. If an exception is approved, document who approved it, what risk remains, and how the team will detect impact during the change.

| Evidence | What it answers | Next action |
|---|---|---|
| Check selection and cluster identity | Did the operator assess the intended target? | Correct scope and rerun if needed |
| Finding details and affected objects | What condition did the check detect? | Inspect the referenced component and evidence |
| Task status and output | Did the run finish and produce results? | Retrieve output for review or investigate failure |
| Change and service requirements | Does this condition block the planned work? | Proceed, defer, or escalate with an owner |

## How it works in practice

For the upgrade ticket, create a short readiness record before the window.

1. Confirm the cluster name, site, release, and change identifier.
2. Review the current alerts and tasks so an active operation does not overlap the check.
3. Open the Health page and use the supported Run Checks action for the cluster and release.
4. Select the checks that apply to the upgrade and start the task.
5. Open the task result and inspect each warning or failure, including affected objects and recommended action.
6. Compare the findings with the upgrade prerequisites and the application's maintenance requirements.
7. Record the decision, unresolved items, owner, and evidence. Rerun after remediation if the state changes.

For example, the check may identify a storage health issue on a node that is not currently serving the application. That does not automatically make the finding irrelevant. Determine whether the planned upgrade will restart or place workloads on that node, and whether the issue reduces cluster resilience. If the check reports a failed task instead of a health result, do not interpret missing output as a clean run. Resolve the task failure or use the documented support path.

If remediation occurs between the first and second check, preserve both results. The first explains why the change was delayed. The second shows whether the relevant condition cleared. Compare the timestamps and confirm that the second run used the same target and meaningful check set. Do not copy a prior green result into a new change record without confirming that it is recent and scoped to the current cluster.

When a finding remains but the change must proceed, require an explicit risk decision by the change owner. Describe the affected component and potential consequence in plain language. Define a stop condition, such as a new alert or loss of redundancy, and identify who monitors it. This keeps the decision actionable during the window instead of leaving the operator to improvise.

:::predict The green summary is current, but the selected upgrade check reports a finding on a host that may receive workloads during maintenance. Is the cluster ready?
Not on this evidence. Assess the finding’s impact on the planned placement and resilience, then remediate, defer, or obtain an explicit documented risk decision before proceeding.
:::

:::warning Common pitfalls
- **Treating a green summary as proof that all services work.** Confirm the relevant application checks separately.
- **Running checks against the wrong cluster.** Verify identity and site before starting.
- **Ignoring warnings because they are old.** Confirm the condition has cleared in current evidence.
- **Treating a failed check task as a clean result.** Retrieve output or investigate the failure.
- **Proceeding with an unexplained blocker.** Defer or escalate until the impact is understood.
:::

:::exam-lens Exam focus
- Select a health check that matches the planned maintenance or change.
- Interpret task status, findings, severity, and affected objects.
- Distinguish current findings from historical alerts and from application health.
- Decide when to remediate, defer, proceed under an approved exception, or escalate.
:::

## Summary

- A health check reports a point-in-time view of selected conditions.
- Record cluster identity, check scope, task status, and output.
- Read individual findings instead of relying only on a summary indicator.
- Compare results with the planned change and the workload's service requirements.
- Rerun after remediation and document any accepted residual risk.
