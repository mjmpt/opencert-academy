---
id: nca-l-4.2b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.2]
lang: en
title: "Prioritize alerts and preserve the incident timeline"
summary: "Group related alerts, distinguish symptoms from causes, and keep enough event context for a useful handoff."
scenario: "During a busy shift, Prism reports alerts on several VMs and one host while users report intermittent failures. The operator must triage without clearing evidence or treating every alert as an independent outage."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["Task and Event Logging", "automated alerts"]
  - url: https://www.nutanix.com/blog/what-is-new-in-nutanix-prism-7-5
    title: "What's New in Nutanix Prism Central 7.5"
    checked: 2026-12-18
    expect: ["Run Health Checks from Alerts", "Multi-cluster health checks from the Alerts page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
During a busy shift, Prism reports alerts on several VMs and one host. Users report intermittent failures in a business application. The operator must identify what is active, determine whether alerts share a cause, and hand the case to the next shift with a clear timeline. Clearing messages to reduce dashboard noise would remove useful evidence.
:::

## What you need to know

### Prioritize from impact and scope

Begin with the user impact: which service, which users, when it began, and whether it is still occurring. Then review alert severity, status, affected object, and detail. Severity supports prioritization, but it does not prove which alert caused the user symptom. An alert on a host serving several affected VMs may matter more than a higher-severity message on an unrelated test object.

Group alerts by time and object. Several VM alerts may result from one host or network condition. Look for the earliest event, then see whether later alerts are consequences. A single event can have different downstream symptoms, so keep the affected workload list. If the timeline does not show a common object or sequence, keep the alerts separate while the evidence is gathered.

### Separate acknowledgement from remediation

Acknowledging an alert records that an operator has seen it. It does not repair the condition. Clearing or resolving an alert should follow the supported workflow and the actual state. Do not clear an alert to make the dashboard look clean or to hide it from another shift. Note who reviewed it and whether the condition remains active.

If the interface offers a health check from an alert view, treat it as an evidence gathering action. Confirm the cluster and target objects before starting. Review the returned task and findings. An alert action does not automatically repair the underlying condition, and a successful check does not prove that the reported application has recovered.

### Build a timeline with trustworthy times

Record the user's report time, the first relevant alert, task start and end, and any change that occurred nearby. Convert times to a common time zone while retaining the original time and offset. If a timestamp is approximate, say so. A one-hour offset can make related events look unrelated when systems record different zones.

Include VM movement and placement changes. A VM may run on a different host now than when the symptom began. Record the source and destination and compare the host paths. A failure that follows one VM points toward a different area than a problem affecting every VM on a host, but the pattern still needs direct verification.

### Keep the incident narrative factual

Write observations separately from hypotheses. “Four VMs on host 2 logged timeouts between 09:10 and 09:18 UTC” is a factual summary when supported by evidence. “Host 2 caused the outage” is a causal conclusion that requires additional checks. State what is confirmed, what is suspected, and which check comes next.

Use the incident record to preserve decisions. Include alert identifiers or task links, what was acknowledged, any remediation, and the result. A reader should be able to tell why an alert was considered related or excluded. Avoid copying a long alert list without explaining how it connects to the user's impact.

| Triage question | Evidence | Handoff detail |
|---|---|---|
| Who is affected? | Service owner, users, workload list | Business impact and current status |
| Which alerts are active? | Alert state, severity, object, first seen | Relevant IDs and current condition |
| Do events share a cause? | Timeline, host or network scope, tasks | Confirmed relation or open hypothesis |
| What action was taken? | Acknowledgement, check, remediation | Operator, time, result |
| What should happen next? | Remaining findings and service check | Named owner and next step |

## How it works in practice

For the intermittent application failure, build a handoff in a fixed order.

1. Confirm application impact, start time, recurrence pattern, and whether users still see errors.
2. Review active and recently cleared alerts on the affected VMs, their hosts, and shared network or storage objects.
3. Sort relevant alerts and tasks by time. Normalize time zones and note any uncertainty in user reports.
4. Identify the earliest related event and compare the objects affected by later alerts.
5. If useful, run a targeted health check from the supported alert or health workflow and save the task result.
6. Record confirmed observations, open hypotheses, and the next check with an owner.
7. Leave alert state intact unless the supported process and verified condition justify changing it.

Suppose three VMs report timeouts after a host interface alert, while a fourth VM on another host is normal. Compare whether the affected VMs share an uplink or network segment. Ask the network owner to verify the physical and virtual path. Do not clear the host alert simply because it is acknowledged. If the network path is corrected, rerun the same application test and note whether all affected VMs recover.

Suppose alerts appear across unrelated objects but have different times and no shared path. Do not force them into one incident. Keep separate findings and ask the owners to verify their workloads. This avoids delaying the response to one issue while investigating another. The incident lead can later combine cases if a common condition is proven.

At shift change, include the last verified state and next action. “Alerts reviewed” is not enough. State whether users still fail, which check completed, and who will contact the application owner. If a health check is still running, record its task identifier and do not call it successful until its final status is available.

For example, the night shift may see a host alert clear after a link returns, while users still report intermittent API errors. The handoff should state that the physical link is currently up, the alert cleared at a specific time, and the application error persisted on two VMs. It should assign the network owner to review port events and the application owner to repeat the API transaction. The new shift should not infer that the link repair resolved the application issue simply because the alert state changed.

If the next operator must choose between a health check and an immediate mitigation, use the impact and evidence already collected. During active service impact, the incident lead may authorize a low-risk mitigation before the full diagnostic review. Record the pre-change alert state and task details, make one change, then repeat the same service test. Keep the investigation open until the service owner confirms recovery and any remaining alert has been assessed.

### A shift handoff must preserve uncertainty

At 02:32 the overnight operator sees an earlier storage warning cleared at 02:10 and two VM warnings still active. The service desk says errors stopped around 02:25, but the payroll owner has not tested a normal transaction. One interpretation is that the storage condition triggered the VM warnings and has now recovered. Another is that the warnings are residual signals while the application remains impaired. A third is that the VM warnings are unrelated to the reported errors. The evidence does not yet choose among them.

Record the exact object, state, and timestamp for each alert. Align those with the user report, relevant tasks, and any maintenance activity. If timestamps come from different systems, state the time zones and do not infer order until they are normalized. Identify whether the VMs serve the affected application and whether the warnings share a host or storage path. An alert on an unrelated development VM should not be grouped merely because it appeared during the same shift.

Acknowledgement is useful when it records that an operator reviewed an alert, but it does not resolve the underlying condition. Clearing a message for dashboard cleanliness destroys context for the next shift. If the interface exposes a supported health check, confirm the cluster and target first, then record the task outcome separately from the service result. A successful task is evidence about the checks performed, not proof that payroll is healthy.

The next operator should receive a short timeline, affected service and objects, active versus cleared state, observed user impact, checks completed, and unresolved questions. Assign the application owner to run or confirm a representative transaction. Assign the platform owner to assess the active VM warnings and shared dependencies. If the transaction succeeds and the owner confirms expected behavior, document recovery while preserving any remaining alert for its own follow-up. If it fails, update the timeline with fresh evidence rather than reusing the old conclusion. This approach supports continuity without converting a plausible story into a confirmed cause.

:::predict Which items belong in the shift handoff when the storage alert cleared at 02:10, VM warnings remain active at 02:32, and users say errors stopped at 02:25 but have not yet confirmed normal service?
Record the alert objects and states with timestamps, the user report and its uncertainty, related tasks or changes, and the next validation owner. Keep the cleared storage alert in the timeline without calling it the cause, and do not close the incident until the application owner confirms recovery.
:::

:::warning Common pitfalls
- **Sorting only by severity.** Use service impact, object scope, and event time as well.
- **Treating each child alert as an independent outage.** Group related objects and times first.
- **Clearing an alert before preserving its details.** Retain IDs, timestamps, state, and output.
- **Confusing acknowledgement with repair.** Verify the underlying condition and user impact.
- **Writing a root cause from timing alone.** Label hypotheses and identify the next test.
:::

:::exam-lens Exam focus
- Prioritize alerts using impact, scope, severity, and time.
- Correlate task and event records without assuming causation.
- Distinguish acknowledgement, clearing, and remediation.
- Produce a factual handoff with owners and next checks.
:::

## Summary

- Begin with service impact, then review alert details and affected objects.
- Group related alerts by time and shared dependencies.
- Preserve event details before changing alert state.
- Record observations separately from hypotheses.
- Give the next operator a verified state, task status, and named next action.
