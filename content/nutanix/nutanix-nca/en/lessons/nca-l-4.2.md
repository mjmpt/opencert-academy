---
id: nca-l-4.2
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.2]
lang: en
title: "Use alerts and events to trace a platform issue"
summary: "Correlate alert details and event timelines to identify scope, cause, and the next safe action."
scenario: "An application team reports intermittent latency, while Prism shows several alerts across a cluster. You must identify which alerts are active, correlate their timing, and route the issue to the right owner."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["automated alerts", "Task and Event Logging"]
  - url: https://www.nutanix.com/blog/what-is-new-in-nutanix-prism-7-5
    title: "What's New in Nutanix Prism Central 7.5"
    checked: 2026-12-18
    expect: ["Run Health Checks from Alerts", "Alerts page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An application team reports intermittent latency, while Prism shows alerts on several cluster objects. Some alerts are active and others have cleared. Your task is to determine whether the events share a cause, identify the affected scope, and give the application owner a useful update without prematurely changing infrastructure.
:::

## What you need to know

### Alerts describe conditions that need attention

Prism provides monitoring and alerting across infrastructure resources. An alert is a signal about a condition, not a complete incident diagnosis. Read its name, severity, state, time, affected object, and available details. Determine whether it is active, acknowledged, or cleared in the current interface. A cleared alert can still matter when it aligns with the reported impact, but it does not prove that the condition remains active.

Do not treat every alert as equally urgent. Severity is a prioritization input, while the actual impact depends on the affected resource and workload. A warning on an unused test VM and a similar warning on a production storage path may require different response. Use service ownership and change context to decide what needs immediate action.

### Events provide a timeline

Events help explain what changed and when. Start with the time reported by the application team, then review nearby alerts and tasks. Confirm that timestamps use a comparable time zone and account for clock differences between systems. Correlation is stronger when multiple independent facts align: the same host, VM, network, storage object, or a common time window.

Build a timeline before changing settings. For example, an application latency report that begins just after a host maintenance task suggests a useful investigation path. It does not by itself prove the task caused the latency. Check whether workloads moved, a health condition appeared, or another planned change occurred at the same time.

### Separate symptom, alert, and cause

An application symptom is what a user experiences. An alert is a platform's report of a condition. A root cause is the confirmed mechanism that explains the symptom. These may be related, but they are not interchangeable. One incident can generate several alerts, and an alert can be unrelated to the reported symptom.

Track the relationship with evidence. Note the user's impact, start time, affected service, cluster, VM, and recent changes. Then compare the platform timeline. If the evidence does not establish a cause, report the finding as a hypothesis and identify the next check. This avoids turning correlation into an unsupported conclusion.

### Use alert actions carefully

Prism may provide actions from alert views, including health checks in current versions. An action can gather more evidence, but it does not remove the need to inspect scope and results. Before running a check or applying a recommendation, confirm the target object and whether the action changes configuration. Read the expected impact and coordinate with the service owner when production workloads are involved.

| Record | Purpose | Example |
|---|---|---|
| User symptom and start time | Defines the incident window | Checkout requests became slow at 14:10 UTC |
| Alert state and object | Shows what Prism detected | Active alert on a host serving the VM |
| Event or task timeline | Identifies nearby changes | VM migration completed before latency began |
| Confirmed evidence | Separates cause from hypothesis | Latency persists on the same storage path |
| Owner and next action | Keeps investigation coordinated | Storage team checks the path and reports back |

When timestamps come from different systems, normalize them to one time zone and retain the original value. A user may report local time while Prism records another zone. Record the offset rather than silently converting an uncertain time. If the reported time is approximate, mark the uncertainty and search a wider interval. False precision can hide the relevant event or implicate an unrelated task.

Use the smallest useful set of objects when correlating alerts. Start with the VM and its current host, then include the virtual network or storage object that the workload uses. If a VM moved during the incident, capture both the source and destination hosts. This avoids comparing only its current placement with an earlier event. If the application has multiple tiers, include the tier that showed the symptom rather than assuming every related VM shares the same cause.

Keep the operational record readable by the next shift. A short sequence with time, object, event, and evidence is easier to use than a pasted dashboard with no explanation. Include links or task identifiers where available, and state which alerts were reviewed. Do not copy alert text as the entire incident note. Add the user impact and the reason each finding is relevant or was excluded.

## How it works in practice

For the reported latency, use a repeatable correlation sequence.

1. Confirm the application, user impact, start time, and whether the issue is ongoing.
2. Select the affected cluster in Prism and review relevant active and recently cleared alerts.
3. Open each relevant alert and record its severity, object, state, first-seen time, and details.
4. Review events and tasks around the incident start time. Note maintenance, VM movement, or configuration changes.
5. Compare the alert objects with the application's VM and dependencies. Look for shared host, storage, or network paths.
6. Run a targeted health check when it can clarify the condition, then inspect the task output.
7. Send the application owner a short status with confirmed facts, current hypotheses, and the next check.

Suppose the timeline shows a VM migration at 14:05 and latency at 14:10. Check whether the destination host has a current alert and whether other VMs on that host report similar symptoms. If only one application is affected, inspect its guest and application metrics as well. If multiple unrelated VMs on the same host are affected, host or shared-resource evidence becomes more relevant. Neither pattern alone establishes cause. It guides the next test.

When alerts are noisy, group them by object and time rather than resolving them one at a time without context. Several child alerts can arise from one parent condition. Identify the first event in the sequence and see whether later alerts are consequences. Acknowledge or clear alerts only through the supported workflow and after the underlying condition has been evaluated. Do not clear an alert merely to make the dashboard look clean.

If the event history is incomplete, record that limitation. Ask the relevant owner for application logs, network observations, or change records. Preserve exact timestamps and object names so teams can compare evidence. Escalate with the cluster identity, release, symptoms, alert details, timeline, checks performed, and any collected diagnostic output. This makes the case actionable without asserting a cause that has not been demonstrated.

### Resolve a timeline with competing alerts

In this case the service desk reports slow payroll screens from 09:14 to 09:26 UTC. Prism shows a host condition beginning at 09:11 and three affected VMs on that host. A storage warning cleared at 08:40. An unrelated test VM has a higher-severity alert at 09:16. Severity alone cannot rank causality. The host timing and shared placement make it the strongest initial lead, while the storage warning and test alert remain alternatives to test.

Build one timeline using a common time zone. Preserve the service desk's report, alert state, affected object, start time, and any associated task. Check whether each payroll VM was actually on the flagged host during the interval. If placement changed at 09:10, that task becomes relevant, but sequence alone still does not prove that the move caused latency. Compare an unaffected VM on the same host and an affected service peer on another host. This separates a host-wide pattern from an application or user-path issue.

One explanation is shared host pressure because the affected VMs overlap on that host. A second is a storage condition because a storage warning occurred earlier. A third is an application-side delay because payroll may have a common database or external dependency. Resolve these by looking for overlap in object, duration, and independent measurements. If the host alert remains active and same-host workloads show matching symptoms while the peer elsewhere does not, escalate the host evidence to the platform owner. If only payroll is affected across hosts, hand the application timing and dependency data to its owner. Do not clear alerts to make the view tidy.

Acknowledgement records review, not repair. If a health check is available from the alert view, verify the cluster and scope before running it, then record the task result. A successful check can narrow the investigation but cannot confirm that users recovered. Keep the incident open until the service owner validates recovery or the next owner accepts the investigation. The update should distinguish the confirmed timeline from the current hypothesis and name the next observation needed.

:::predict At 09:14 UTC, three payroll VMs report latency; a host alert began at 09:11, while a storage warning cleared at 08:40. Which evidence should guide the first escalation?
Correlate the three VM symptoms with the host alert over the same UTC interval and verify whether the VMs share that host. Keep the earlier cleared storage warning as a competing lead, but do not treat it as the current cause without matching object and timing evidence.
:::

```oca-lab
{
  "id": "nca42-payroll-alert-triage",
  "title": "Triage the payroll latency timeline",
  "type": "branch",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Three payroll VMs report latency from 09:14 to 09:26 UTC. A host alert began at 09:11 UTC and the VMs share that host. What is the next safe evidence check?",
      "choices": [
        {
          "label": "Compare same-host and peer workload timelines, then correlate the active host alert",
          "verdict": "best",
          "outcome": "A shared-host hypothesis is testable",
          "explain": "The placement and overlapping times make a same-host comparison directly relevant while preserving the application peer as a control.",
          "next": "route"
        },
        {
          "label": "Close the incident because the storage warning cleared at 08:40 UTC",
          "verdict": "avoid",
          "outcome": "The current user impact remains unexplained",
          "explain": "The earlier cleared storage warning neither matches the host alert time nor confirms payroll recovery."
        }
      ]
    },
    "route": {
      "prompt": "The affected VMs share the flagged host, an unaffected peer on another host stayed normal, and the host alert is still active. What should the handoff say?",
      "choices": [
        {
          "label": "Report the overlap and escalate the host evidence to the platform owner, with recovery still pending",
          "verdict": "best",
          "outcome": "The evidence is routed with its limits",
          "explain": "The comparison supports a shared-host lead, while the service owner still needs to confirm recovery."
        },
        {
          "label": "State that the alert proves root cause and mark the service restored",
          "verdict": "avoid",
          "outcome": "The record overstates what was observed",
          "explain": "A matching pattern supports escalation but does not prove causation or user recovery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a cleared alert as proof the incident is over.** Confirm current service behavior with the owner.
- **Assuming the highest severity alert caused the symptom.** Correlate object, time, and workload evidence.
- **Ignoring time zones and clock differences.** Normalize timestamps before building the event sequence.
- **Changing configuration before documenting the baseline.** Gather evidence first unless immediate mitigation is required.
- **Closing alerts without checking the condition.** Follow the supported alert workflow and verify recovery.
:::

:::exam-lens Exam focus
- Read alert state, severity, object, time, and details.
- Use events and tasks to build a useful sequence around a reported symptom.
- Distinguish an observed symptom from a platform alert and a confirmed cause.
- Choose a targeted health check or escalation based on evidence.
:::

## Summary

- Alerts identify conditions that require investigation, not necessarily root cause.
- Events and tasks provide context when their times and objects are correlated.
- Use service impact and workload relationships to prioritize findings.
- Preserve evidence and state uncertainty clearly when the cause is not confirmed.
- Verify recovery with the service owner before closing the incident.
