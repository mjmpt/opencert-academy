---
id: nca-l-4.3
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.3]
lang: en
title: "Prepare useful evidence for Nutanix support"
summary: "Collect the right cluster context, diagnostic output, and timeline before opening or updating a support case."
scenario: "A production cluster has a recurring service issue. The operations team must gather diagnostics and open a support case with enough context for the support engineer to investigate."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["Health Monitoring & Diagnostics", "Log Collection"]
  - url: https://next.nutanix.com/how-it-works-22/running-nutanix-cluster-check-log-collector-using-prism-web-console-37399
    title: "Running Nutanix Cluster Check & Log Collector using Prism Web Console"
    checked: 2026-12-18
    expect: ["Log Collector", "Collect Logs starting now"]
  - url: https://www.nutanix.com/support-services/getting-started-with-support
    title: Getting Started with Nutanix Support
    checked: 2026-12-18
    expect: ["Opening a Support Case", "serial number, hypervisor version and AOS version"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A production cluster has a recurring service issue. The operations team has a short description but no cluster identifier, timeline, or diagnostic output. You need to collect useful evidence, protect sensitive information, and open or update a support case that explains what the team has already checked.
:::

## What you need to know

### A support request needs an actionable description

Describe the user impact, affected service, start time, frequency, and whether the issue is ongoing. Include the cluster identity and software versions relevant to the incident. State the expected behavior and the observed behavior. Avoid vague statements such as “the cluster is slow” when the application, VM, operation, and time window can be specified.

Keep observations separate from conclusions. “VM X had latency from 10:05 to 10:20 UTC” is an observation if supported by measurements. “Storage caused the outage” is a conclusion that needs evidence. Include a short sequence of events, recent changes, alerts, and tasks. This lets support compare the symptoms with platform data without requiring the operator to guess at the cause.

### Diagnostic output should match the issue

Nutanix Cluster Check can help diagnose cluster health. Prism provides health monitoring and diagnostic capabilities. The documented Prism workflow can run selected checks and collect logs. Choose the cluster, nodes, time range, and diagnostic scope that match the issue. A large collection that omits the relevant time period may be less useful than a targeted set with clear context.

Follow the current product and support documentation for the deployed version. Interface paths and available collection methods can change. Run the supported collection task and confirm it completed before attaching or transferring output. Preserve task identifiers and status. If the task fails, report that failure and use the support guidance rather than claiming the bundle was collected.

### Protect access and diagnostic data

Diagnostic bundles may contain configuration details and system information. Use the vendor's approved support channel and follow the organization's data handling policy. Limit access to staff who need the evidence. Do not post support bundles, credentials, private keys, or customer data in public forums or unsecured file shares.

If the support workflow provides an anonymous collection option, understand what that setting changes and whether it is appropriate for the case. Anonymization does not remove the need to review the organization's policy. Record what was collected, when, from which cluster, and where it was transferred. Retain or delete local copies according to the support instructions and data retention rules.

| Case element | Useful detail | Why support needs it |
|---|---|---|
| Impact | Service, users, and severity of disruption | Establishes business effect and urgency |
| Time window | Start, recurrence, time zone, recovery | Narrows logs and event correlation |
| Environment | Cluster identity and relevant versions | Makes the configuration reproducible |
| Evidence | Alerts, tasks, checks, and collected output | Supports diagnosis from observed data |
| Prior actions | Changes, mitigations, and results | Prevents repeating ineffective steps |

Include scope boundaries as well as affected items. State whether the symptom was seen on one VM, multiple VMs on a host, or workloads across the cluster. Note which locations or services were tested and remained healthy. A precise negative observation can help narrow the case, but do not describe an untested component as healthy. State the method and time of the check so support can judge how much weight to give it.

Describe intermittent behavior in terms that can be compared. Record how often it occurs, how long it lasts, whether a user action triggers it, and whether a retry succeeds. If the symptom is latency, include the measured operation and the expected range when available. If it is a failure, include the error text and whether the same request succeeds from another VM. Avoid sending unrelated screenshots or an unfiltered log archive without explaining what each item shows.

## How it works in practice

For a recurring storage access issue, prepare the case before contacting support.

1. Write down the affected service, VM or workload, user impact, first occurrence, and current state.
2. Record the cluster identity, relevant software versions, and recent changes.
3. Review Prism alerts, events, and tasks around the reported time window.
4. Run the supported health checks relevant to the issue and save the task result.
5. Use the approved Prism log collection workflow for the affected nodes and time range.
6. Confirm collection status and keep the task identifier with the case notes.
7. Open or update the support case through the vendor's authenticated support channel. Include observations, steps already taken, and diagnostic output using the approved transfer method.

The case summary might state: “From 10:05 to 10:20 UTC, two application VMs on cluster west-prod reported failed storage reads. The issue cleared without a host restart. Prism shows an alert on node 3 beginning at 10:03 UTC. No configuration change occurred during the interval. The requested health check completed, and the log collection task completed for the affected node.” This gives support a reproducible window and avoids declaring an unconfirmed root cause.

If the issue recurs while collection is running, capture the new start time and tell support whether the affected VM or node changed. Avoid repeated bundle uploads without checking whether the previous task finished. If support asks for more evidence, clarify the exact cluster, node, time range, and desired data. A follow-up should reference the existing case so the investigation remains in one timeline.

Before a handoff, check that the case narrative and collected data describe the same interval. If the log bundle covers the last few hours but the outage occurred the previous day, explain that gap and ask whether another supported collection is required. Do not edit collected evidence to make it smaller or easier to read unless the support procedure explicitly requests that transformation. Keep an internal note of the bundle name and transfer time so another operator can answer follow-up questions.

If diagnostics include information your organization classifies as sensitive, consult the designated data owner before transfer. Use approved encryption and access controls. Never add passwords or secrets to the narrative. If a case requires remote access or a support session, follow the organization's access approval and monitoring process.

### Make the evidence match the outage

The incident record says users lost access to a service backed by Cluster B between 13:12 and 13:18 UTC. The operator finds a successful log collection task from Cluster A covering 13:00 to 13:20. A second possible explanation is that the cluster label in the ticket is wrong. A third is that the service failed in the guest or an upstream dependency while the platform remained healthy. Do not send the existing bundle simply because its time range overlaps. Confirm the production cluster identity with the service owner and compare it with the console, ticket, and support entitlement record.

Once the target is confirmed, describe the symptom in operational terms: affected service and users, expected behavior, observed result, onset, duration, recurrence, and current status. Include relevant software versions and recent changes when available. Preserve observations separately from theories. “Connection attempts failed for six minutes” is a reportable observation when supported by service monitoring. “The cluster caused the outage” is not established by that observation.

Choose diagnostics that match the issue and follow the current vendor collection procedure. State the cluster, affected nodes or objects, requested time interval, task identifier, and collection result. Include enough lead-in to examine the event without expanding scope unnecessarily. If support needs a broader bundle, document who requested it and why. Diagnostic material can contain sensitive operational details, so use the authenticated support workflow, limit access, and follow retention requirements. Do not paste raw bundles into ordinary chat or attach them to a broadly visible ticket.

There are three separate outcomes: the platform generated the collection, the operator obtained the file, and the approved support channel accepted the upload. Track each stage. A task marked successful does not prove that the file downloaded completely or reached the case. If collection fails, report the failure and preserve the task details rather than silently retrying with a different target. When support replies, attach the request and expected next action to the internal incident. The application owner still validates recovery independently of case progress.

:::predict A support bundle task completed successfully for Cluster A from 13:00 to 13:20, but the outage affected Cluster B from 13:12 to 13:18. What should the administrator do before telling support the evidence is ready?
Verify Cluster B identity and the incident interval, collect or request diagnostics for the affected cluster and relevant scope using the supported procedure, and track collection, download, and authenticated transfer separately. A successful task for Cluster A is not evidence for Cluster B.
:::

```oca-lab
{
  "id": "nca43-support-bundle-scope",
  "title": "Prepare a support case evidence handoff",
  "type": "branch",
  "start": "target",
  "nodes": {
    "target": {
      "prompt": "The outage affected Cluster B from 13:12 to 13:18 UTC, but a successful collection task covers Cluster A from 13:00 to 13:20. What is the next action?",
      "choices": [
        {"label": "Confirm Cluster B with the service owner, then collect diagnostics for its affected scope and interval", "verdict": "best", "outcome": "Collection is aligned to the incident", "explain": "The cluster identity mismatch means the successful Cluster A task cannot support this case; confirmation prevents a second scope error.", "next": "transfer"},
        {"label": "Upload the Cluster A bundle because its time range overlaps the outage", "verdict": "avoid", "outcome": "The case receives unrelated diagnostic data", "explain": "Time overlap does not correct the wrong cluster target and can mislead support."}
      ]
    },
    "transfer": {
      "prompt": "The Cluster B collection completed and downloaded. The authenticated support portal has not yet shown an accepted upload. What should the case note say?",
      "choices": [
        {"label": "Support has the evidence and can close the investigation", "verdict": "avoid", "outcome": "Transfer and recovery are falsely claimed", "explain": "A local download does not demonstrate portal receipt, and case progress does not confirm service recovery."},
        {"label": "Record collection and download as complete, transfer as pending, then verify portal receipt and service recovery separately", "verdict": "best", "outcome": "Each evidence stage remains traceable", "explain": "The note preserves the actual task state and assigns the remaining upload and user validation checks."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Opening a case with only a broad symptom.** Include impact, object, time window, and observed behavior.
- **Collecting logs from the wrong cluster or period.** Confirm the target and incident timestamps first.
- **Assuming a started task means collection completed.** Verify its final status and output.
- **Sharing diagnostic data through an unapproved channel.** Use authenticated vendor support workflows.
- **Presenting a hypothesis as confirmed root cause.** Label observations and hypotheses separately.
:::

:::exam-lens Exam focus
- Identify support case details that help reproduce and scope an issue.
- Use health checks and log collection to gather relevant evidence.
- Verify collection task status before reporting that output is ready.
- Protect diagnostic data and use the approved support channel.
:::

## Summary

- A useful case states impact, time window, affected objects, and current status.
- Correlate alerts and tasks before collecting diagnostics.
- Select collection scope that matches the issue and confirm completion.
- Transfer data through approved channels and protect sensitive information.
- Keep observations distinct from unconfirmed causes.
