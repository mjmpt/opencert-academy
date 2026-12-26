---
id: nca-l-4.1b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.1]
lang: en
title: "Build a useful pre-change health review"
summary: "Choose checks that match the planned work and turn findings into a clear go, defer, or escalate decision."
scenario: "An operator must approve a node expansion before a business peak. The cluster has a mix of old alerts and recent tasks, so a generic green dashboard is not enough to establish readiness."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["customizable health checks", "Task and Event Logging"]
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
An operator must approve a node expansion before a business peak. The cluster has old alerts, a recent hardware task, and a health summary that appears green. The change ticket does not state which checks are required or how unresolved findings affect the expansion. You need to build a focused readiness review and give the change owner a clear decision.
:::

## What you need to know

### A useful check is tied to a planned operation

Prism provides customizable health checks and task and event logging. Nutanix Cluster Check (NCC) is a framework of scripts that can help diagnose cluster health. Select checks that match the operation. For a node expansion, review conditions relevant to cluster health, capacity, compatibility, and the planned hardware. For software maintenance, include the supported pre-upgrade checks. A broad check selection is useful only when the operator understands the results and the operation it supports.

The health check is a point-in-time assessment. It describes selected conditions when the task runs. It cannot guarantee that no new fault will occur, and it does not automatically validate every application. A result collected before another hardware or software operation may no longer represent the current state. Record the check time and rerun after remediation or any material change.

### Confirm scope before running the check

Verify the cluster identity, site, software release, and change identifier. In a multi-cluster environment, similar names can lead an operator to check the wrong target. Select the intended checks, confirm the task is not overlapping a conflicting operation, and record the selected scope. If a check is run from a central management page, verify which cluster or clusters it targets.

The documented Prism flow for NCC checks starts from the Health page, selects Actions and Run Checks, then presents check choices and a task. Interface labels can vary by version. Use the guide for the installed release if the path differs. Do not select checks blindly just because they are available. Identify why each group is relevant to the change.

### Read findings individually

For each warning or failure, record severity, affected object, current state, and recommended action. Determine whether the finding is active, informational, or historical. Review whether it concerns the target node or a shared dependency. A finding on an idle object can still matter if the planned operation changes placement or resilience. Conversely, an old cleared alert may be context rather than a current blocker.

Do not treat severity as the only decision rule. A high-severity condition normally deserves immediate review, but its effect depends on the object, workload, and change. A lower-severity warning may still block a maintenance task if it affects the resource margin the operation needs. Compare the finding with documented prerequisites and service requirements.

### Make the decision explicit

The change owner needs a go, defer, or escalate decision. Go when the check ran against the correct target, blocking findings are resolved, capacity and compatibility support the plan, and any remaining risk has an approved owner. Defer when a condition is unexplained, the cluster is degraded beyond the accepted limit, or the evidence is stale. Escalate when results indicate a possible product issue or unsupported state that the available guide does not resolve.

If the owner accepts an exception, define the residual risk, monitoring responsibility, and stop condition. “Proceed with warning” is not enough. State what could happen, what alert or metric will be watched, and who can stop the change. If the change is cancelled or postponed, keep the result with the ticket so the next attempt begins with context.

| Review step | Question | Decision record |
|---|---|---|
| Target | Is this the intended cluster and release? | Cluster identity and change number |
| Check scope | Do selected checks match the planned operation? | Check groups and task identifier |
| Findings | Which objects and current conditions were reported? | Severity, state, detail, owner |
| Readiness | Do health, capacity, compatibility, and service requirements align? | Go, defer, or escalate with reason |
| Exception | What residual risk is accepted and monitored? | Approver, monitor, stop condition |

## How it works in practice

For the expansion, build a review that links each check to a decision.

1. Confirm the production cluster, release, site, target node, and business peak window.
2. Review active alerts and tasks, including the recent hardware task, before running a new check.
3. Use the supported NCC or Prism health check workflow for the relevant expansion conditions.
4. Open the task result and record each finding's object, severity, state, and recommended action.
5. Compare the output with cluster capacity, redundancy, hardware compatibility, and the service requirement.
6. Resolve blocking findings and rerun the relevant checks after the state changes.
7. Give the change owner a decision with evidence, residual risk, monitoring plan, and stop condition.

Suppose NCC reports a storage finding on a node that is not currently hosting the new workload. Do not immediately ignore it. Determine whether expansion will change placement or whether the finding consumes resilience needed during the operation. If the condition is unrelated and not blocking, document why and assign an owner. If the impact is unclear, defer the expansion until someone can assess it.

Suppose the first check ran before the recent hardware task. Treat it as historical context, not final readiness. Run a current check on the correct cluster after the node returns to its expected state. Compare task time and object scope. This prevents a green result from an earlier system state being reused as evidence for a new plan.

If the task itself fails, do not report the cluster as clean because no findings were returned. Save the task error and determine whether the check failed to execute, completed partially, or could not access a component. Follow the documented procedure or escalate with the task output. A failed check is a gap in readiness evidence.

For a check that returns many findings, group them by target object and shared dependency before making the decision. Several items may describe one underlying condition, while one finding may affect a shared service. Assign an owner to each unresolved condition and record which planned operation it could block. This helps the change owner prioritize remediation without treating every line as an unrelated outage. After an owner fixes a finding, rerun only the relevant supported checks and retain the original output for comparison.

### Resolve conflicting readiness signals

Consider a change ticket for adding a node to a production cluster. The dashboard shows an earlier capacity warning that is now cleared. A current summary shows remaining headroom, while the application owner reports that a new analytics workload is expected next month. These facts support different explanations. The cleared alert may have been a short-lived demand spike. It may also indicate a recurring condition that has not returned during the latest sample. Current headroom may be sufficient for the node operation, yet fail to cover the forecast workload. Treat each statement according to its scope and timestamp.

First verify the cluster identity and software context in the ticket. A check against a similarly named test cluster cannot support a production change. Confirm which checks were selected and whether the result belongs to this change window. Record the completion time and compare it with subsequent tasks, configuration changes, or new alerts. If the check predates a material change, it is stale evidence even when its status is successful.

Next separate operational readiness from business need. The health result can show whether selected conditions passed at collection time. It cannot establish that the expansion solves a workload problem or that the forecast is accurate. Ask the capacity owner for the demand interval, growth assumptions, and maintenance reserve. Ask the application owner whether the workload is committed and when it arrives. If the capacity model uses an old baseline, update the forecast before treating headroom as decisive.

An operator might argue that any cleared warning should block the change. That is too broad: a resolved, unrelated condition may not affect the operation. Another might argue that a successful check means proceed. That is also too broad because checks are scoped and time-bound. Resolve the conflict by mapping each finding to the planned operation, verifying the current target, and documenting any unresolved item with an owner. Proceed only through the approved change process when the evidence is current and the change rationale is independently supported.

For the handoff, include cluster identity, selected checks, task result and time, alert history, forecast source, remaining question, and change owner. A concise evidence record lets the next operator see why the decision was made. It also makes a later review possible if demand differs from the forecast.

:::predict Which evidence should the change owner require before approving a node expansion when the cluster reports one cleared capacity alert, current headroom appears adequate, and a workload has grown since the last forecast?
Require a fresh, correctly scoped health and capacity review for the intended cluster, plus a comparison of current and forecast demand against the planned node configuration. The cleared alert is historical context, not proof of present readiness; adequate current headroom does not establish that the expansion is supported or needed.
:::

:::warning Common pitfalls
- **Running a generic check without tying it to the change.** Select relevant checks and explain their purpose.
- **Checking the wrong cluster or relying on a stale result.** Confirm scope and timestamp.
- **Treating a failed task as a clean health result.** Record the failure and rerun or escalate.
- **Dismissing a finding because its object is not in the initial workload list.** Check shared capacity and resilience effects.
- **Recording only “green” or “warning.”** Include object, severity, state, decision, and owner.
:::

:::exam-lens Exam focus
- Select and run checks that apply to the planned work.
- Interpret check output by affected object, severity, state, and scope.
- Distinguish current findings from historical alerts and failed check tasks.
- Make an evidence-based go, defer, or escalate decision.
:::

## Summary

- Health checks assess selected conditions at a particular time.
- Confirm the cluster, release, check scope, and task result.
- Read individual findings and compare them with the planned change.
- Rerun after remediation or material system changes.
- Record the decision, exception owner, monitoring, and stop condition.
