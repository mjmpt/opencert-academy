---
id: nca-l-4.3b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.3]
lang: en
title: "Prepare and track a support case through resolution"
summary: "Build a reproducible case, collect scoped diagnostics, and keep support actions linked to the operational timeline."
scenario: "An overnight storage incident recurs after a temporary workaround. The team must update the existing vendor case with fresh evidence and coordinate diagnostics without exposing sensitive data."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["Log Collection", "Aggregate and download log bundles for diagnostics"]
  - url: https://www.nutanix.com/go/customer-checklist
    title: "Nutanix Customer Checklist"
    checked: 2026-12-18
    expect: ["Support Portal Account", "support ticket as necessary"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An overnight storage incident recurs after a temporary workaround. The team already has a vendor support case, but the latest symptoms occurred on a different node and the old log bundle covers an earlier time range. The operator must update the existing case with current evidence, collect diagnostics for the correct scope, and coordinate follow-up without exposing sensitive data.
:::

## What you need to know

### Keep one case history for one investigation

When a known issue recurs, update the existing case unless the vendor support workflow directs otherwise. Include the new occurrence time, affected service and objects, whether the previous mitigation remains active, and what changed since the last update. A new case without a reference can split the timeline and cause the support team to repeat earlier questions.

Separate the original symptom from the new event. The same application error may have a different platform cause if a different node or path is involved. Record whether the new event matches the old pattern or differs. Do not copy the earlier conclusion into the update without testing whether it still applies.

### Scope diagnostic collection to the incident

Prism provides log collection for diagnostics. Choose the cluster, affected nodes, and time range that match the incident. Include enough context to cover the event and relevant lead-up, while following the current vendor collection procedure. If the symptom is ongoing, preserve its start time and request an updated collection as needed. A bundle collected from the wrong node or time range can create noise instead of useful evidence.

Run the supported task and wait for its final state. Save the task identifier, target scope, start and completion times, and result. If collection fails or produces incomplete data, report the limitation. Do not say that support received a bundle merely because a local collection task succeeded. Collection, download, and transfer are separate stages.

### Protect diagnostic information

Diagnostic output can contain system details and configuration information. Transfer it only through the organization's approved vendor support path. Use access controls and encryption where required. Do not include passwords, private keys, or credentials in the case description or attachment notes. If the case asks for remote access or a support session, follow the organization's approval and monitoring process.

The operator should record who collected and transferred each bundle, when it happened, and which case it belongs to. Retain or remove local copies according to the support instruction and internal retention policy. Do not upload a bundle to a public forum or personal storage location to make it easier to share.

### Give support a usable narrative

The case update should be concise and reproducible. State the service impact, event interval and time zone, cluster and node, relevant version, alert or task identifiers, recent changes, mitigation, and current status. Include what has already been tested and the result. Attach only the diagnostic material requested or relevant to the problem.

Use neutral language. “The issue returned at 02:15 UTC on node 4 after the previous workaround” is an observation. “The controller is defective” is a conclusion that needs evidence. If the operator has a hypothesis, label it and say what observation supports it. A clear distinction helps the support engineer choose the next diagnostic step.

| Case update field | Example information | Why it matters |
|---|---|---|
| Recurrence | New start time, duration, and whether it is ongoing | Defines the current diagnostic interval |
| Scope | Cluster, node, VM, service, and user impact | Identifies affected objects |
| Change history | Workaround, maintenance, or configuration changes | Helps compare old and new behavior |
| Evidence | Alerts, task IDs, check output, scoped log bundle | Supports investigation from observed data |
| Next coordination | Owner, requested action, and follow-up time | Keeps work from stalling between teams |

## How it works in practice

For the recurring incident, update the case in a controlled sequence.

1. Confirm the new user impact, start time, affected service, cluster, node, and whether the workaround is still active.
2. Compare the recurrence with the earlier case timeline. Record what matches and what differs.
3. Review current alerts, events, and tasks for the new interval and preserve their identifiers.
4. Run the supported diagnostic collection for the affected cluster and nodes using the relevant time range.
5. Confirm the task completed, save its scope and identifier, and transfer the bundle through the approved case workflow.
6. Update the existing case with facts, evidence, mitigation status, and a clearly labeled hypothesis if needed.
7. Assign an internal owner to respond to support follow-up and keep the case linked to the change or incident record.

If the earlier bundle covers only the prior night, explain that it does not contain the new recurrence. Do not replace it without a note, since it may show the state before the workaround. Send the new bundle as an additional time-bounded artifact and explain how the two intervals relate.

If a support engineer asks for data from all cluster nodes, confirm the request and data handling requirements before collection. If that scope is not appropriate for the organization's policy, ask for a narrower supported collection or involve the data owner. Never remove or alter diagnostic contents to bypass policy. Coordinate an approved path with the support contact.

At resolution, preserve the support recommendation and the implementation record. Confirm which corrective action was applied, who approved it, and how the application was validated. If the recommendation is deferred, record the residual risk and a follow-up date. A closed vendor case does not automatically close an internal incident until the service owner confirms recovery.

If support asks the team to reproduce the issue, agree on a controlled test window and identify the workload owner. Capture the start and end times, exact request or operation, affected object, and the result. Avoid generating extra load on a production service without approval. If the issue does not recur during the test, record that fact and the conditions tested. A negative reproduction is useful context, but it does not erase the earlier evidence.

When a case changes hands, summarize what support has requested and which internal team owns the response. A case number alone is not a handoff. Include the expected response time if one was agreed, the next operator, and any access or data collection approval still pending. If the vendor asks for a configuration change, verify its scope and impact with the change owner before implementing it. Keep the support recommendation attached to the change record so the reason for the action remains traceable.

### Keep the recurrence attached to its evidence

The existing support case concerns an overnight storage symptom. Its last bundle covers node 1 through 01:00. At 02:17 the same application reports delays, but the alert now names node 3 and the temporary workaround remains enabled. One explanation is recurrence of the original platform condition. Another is that the workaround changed the path and created a distinct symptom. A third is an application-side delay with a coincidental alert. The shared case history is useful, but it does not make these events identical.

Update the current case with the new onset, end time if known, affected service and objects, workaround state, alerts, tasks, and material differences from the earlier occurrence. Refer to the old bundle and its interval so support can see why it does not cover the new event. Ask the case owner whether the new evidence belongs in the existing case or whether support directs a separate case. Do not create a duplicate silently, since that splits investigation history.

Collect current diagnostics for the correct cluster, node scope, and incident interval. Record the collection task, completion state, and any gaps. Then track download and transfer as separate actions, using the authenticated support channel and the organization's handling rules. If the workaround is changed, obtain change-owner approval, record the before state, and connect the action to the case request. Do not disable it merely to reproduce the issue; preserve service safety and the authorized plan.

The update should say what is known, what differs, and what remains uncertain. If the same alert and object pattern recur, that strengthens continuity but still does not establish cause. If node 3 shows a different pattern, explicitly request support to assess whether the earlier hypothesis applies. On handoff, name the internal owner, vendor case owner, requested response time if agreed, and pending approvals. Close only after service recovery is checked by the application owner and support follow-up is captured. Case closure and operational recovery are separate milestones.

:::predict The previous case bundle covers node 1 until 01:00, but the recurrence began on node 3 at 02:17 and the temporary workaround is still enabled. What must the case update state?
Describe the new 02:17 occurrence on node 3, whether the workaround remains active, the changed symptoms and timeline, and that the old bundle does not cover this event. Collect fresh scoped diagnostics through the approved procedure and track transfer separately before claiming support has the evidence.
:::

:::warning Common pitfalls
- **Opening a second case for the same recurrence without a link.** Update the case history unless support directs otherwise.
- **Sending an old or mismatched log bundle as current evidence.** State its interval and collect the new one.
- **Confusing local collection success with support receipt.** Track collection, download, and transfer status separately.
- **Sharing diagnostic output through an unapproved channel.** Use the authenticated support workflow.
- **Closing the internal incident when the vendor case closes.** Confirm service recovery with the application owner.
:::

:::exam-lens Exam focus
- Assemble a scoped, reproducible support case update.
- Collect and track diagnostics for the affected cluster and incident interval.
- Protect diagnostic data during transfer and retention.
- Keep vendor support status separate from application recovery acceptance.
:::

## Summary

- Add new evidence to the investigation's existing case timeline.
- Scope logs by cluster, nodes, and incident time.
- Verify collection and transfer as distinct outcomes.
- Keep observations separate from a suspected cause.
- Close the incident only after service recovery is confirmed.
