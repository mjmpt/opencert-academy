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

## Scenario

A production cluster has a recurring service issue. The operations team has a short description but no cluster identifier, timeline, or diagnostic output. You need to collect useful evidence, protect sensitive information, and open or update a support case that explains what the team has already checked.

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

## Common pitfalls

- **Opening a case with only a broad symptom.** Include impact, object, time window, and observed behavior.
- **Collecting logs from the wrong cluster or period.** Confirm the target and incident timestamps first.
- **Assuming a started task means collection completed.** Verify its final status and output.
- **Sharing diagnostic data through an unapproved channel.** Use authenticated vendor support workflows.
- **Presenting a hypothesis as confirmed root cause.** Label observations and hypotheses separately.

## Exam focus

- Identify support case details that help reproduce and scope an issue.
- Use health checks and log collection to gather relevant evidence.
- Verify collection task status before reporting that output is ready.
- Protect diagnostic data and use the approved support channel.

## Summary

- A useful case states impact, time window, affected objects, and current status.
- Correlate alerts and tasks before collecting diagnostics.
- Select collection scope that matches the issue and confirm completion.
- Transfer data through approved channels and protect sensitive information.
- Keep observations distinct from unconfirmed causes.
