---
id: jsec-l-021
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-5
lang: en
title: Follow an ATP Cloud inspection from request to response
summary: Trace file inspection, cloud analysis, verdict handling, and host remediation across an SRX deployment.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/atp-cloud-admin-guide/topics/concept/atp-cloud-about.html
  title: About Juniper ATP Cloud
  checked: '2026-12-13'
  expect:
  - SRX Series Firewall extracts potentially malicious objects and files and sends them to the cloud for
    analysis
  - SRX Series Firewall blocks known malicious file downloads
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/concept/atp-cloud-policy-overview.html
  title: Juniper ATP Cloud Policy Overview
  checked: '2026-12-13'
  expect:
  - verdict number (1 through 10)
  - either permits or denies the session
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional healthcare provider reports that an employee downloaded a suspicious installer through a branch office. The SRX firewall has ATP Cloud enrollment, but the service desk cannot tell whether the file was blocked, delivered before analysis, or associated with a later infected-host action. You need to trace the inspection path and identify which controls determine each result.
:::

## What you need to know

### The workflow has control points

ATP Cloud is a cloud analysis service integrated with SRX Series Firewalls. The firewall remains in the traffic path and applies the configured security policy. The cloud supplies analysis and a verdict; it does not replace the firewall's policy decision. A useful incident review separates three events: file inspection, verdict processing, and any host-level remediation.

The workflow begins before a file arrives. An administrator activates the service entitlement, registers the ATP Cloud account, and enrolls the SRX devices that will use it. The device must be associated with the right organization or realm. Enrollment establishes the relationship needed for the firewall to communicate with the service. It does not by itself mean that every file is inspected. Security policies and ATP settings determine which traffic and file types enter analysis.

For inbound traffic, the SRX evaluates the session against its security policy and relevant inspection profile. When a matching file type is selected for inspection, the firewall sends the file or analysis data to ATP Cloud. If the cloud has already analyzed the sample, it can return a cached result. If it has not, the firewall can deliver the file while deeper analysis continues. Therefore, a later malicious verdict does not prove that the initial download was held until analysis finished.

The policy translates the returned threat level into an action. Juniper documents a verdict number from 1 through 10, with higher values representing greater malware threat. The SRX compares that number with the configured policy settings and permits or denies the session. A denied session is reset and packets are dropped. The exact action depends on the configured threshold and policy, so an operator should inspect the active configuration rather than infer behavior from the product name.

### File verdicts and host response are different

A file verdict describes an analyzed object. Host response uses broader evidence and policy. When a malicious connection or sample changes a host threat score, the SRX can add the client to the infected-host list when the score passes the configured threshold. Policies can then block traffic from that host. A file may be denied without the host reaching that threshold. Conversely, an infected-host response can affect later traffic beyond the original file session.

This distinction matters during containment. Blocking one download addresses that transaction. Blocking or segmenting a host affects its subsequent communications and can interrupt unrelated business activity. Before changing the response, correlate the user, source address, device, timestamp, file verdict, and host score. Confirm that NAT or shared workstation behavior does not make the reported address represent multiple users.

The portal provides a central place to configure and monitor features enabled through SRX devices. A complete operational path includes service setup, device enrollment, threat-prevention configuration, and monitoring. If a portal dashboard is empty, check device enrollment and feature configuration before concluding that no threats occurred. If the device reports submission failures, distinguish connectivity or entitlement problems from an absence of suspicious files.

### Evidence must be read in sequence

An investigation should follow the event chronology. First identify the traffic that matched the inspection policy. Next determine whether ATP Cloud returned a stored verdict or performed new analysis. Then inspect the threat level and the local policy action. Finally, check whether host scoring produced infected-host status and whether another policy acted on it. Each step answers a different question.

| Evidence | What it establishes | What it does not establish alone |
|---|---|---|
| Inspection profile match | The session met configured inspection criteria | That a cloud verdict was returned |
| Cloud verdict | The analysis result for the sample or connection | That the SRX blocked it |
| Session log and policy action | Whether the transaction was permitted or denied | That all later host traffic was contained |
| Infected-host status | Host-level threat handling was triggered | Which single event caused every later score change |

## How it works in practice

Assume a finance workstation downloads a file during a maintenance window. The security engineer has a ticket number, the workstation address, and an approximate time. The engineer starts with the SRX session and security logs, then maps the session to the applicable security policy and ATP profile. This establishes whether the file type and direction were eligible for submission.

Next, the engineer checks the ATP Cloud event for a verdict and records its timestamp and threat level. If the file was previously analyzed, the event may represent a cached decision. If the verdict arrived after delivery, the investigation must not report that the file was synchronously blocked. The engineer compares the verdict with the configured threshold and then checks the session result to see whether the firewall permitted or denied the transaction.

The engineer then reviews infected-host status and related policy logs. If the workstation was placed on the infected-host list, the team checks whether the follow-on policy blocks outbound traffic or applies another containment action. A containment change is staged with the owner of the business application, because a shared endpoint or NAT address can widen the impact. The operator preserves the sample hash and relevant logs in the incident record, following the organization's handling rules for malware evidence.

For a new deployment, use an ordered change plan:

1. Confirm the ATP Cloud account, entitlement, organization, and device enrollment.
2. Identify the security policies and file types that should invoke inspection.
3. Review verdict thresholds and the action attached to each policy.
4. Decide how infected-host status should affect subsequent traffic.
5. Commit through the normal Junos change process and verify operational status.
6. Generate a controlled test event using approved benign test material, then verify submission, verdict, logs, and policy outcome.

Do not treat a successful enrollment as proof that the whole chain works. Validate the specific traffic direction, policy match, cloud response, and final action. Record expected behavior before testing, so a permitted file with a later threat alert is not misclassified as a failure when that behavior is configured.

:::warning Common pitfalls
- **Assuming the firewall always waits for full analysis.** Some samples can be delivered while exhaustive analysis continues. Confirm the event sequence.
- **Equating a malicious verdict with a block.** The SRX applies local thresholds and policy actions. Check the actual session result.
- **Treating a file denial as host containment.** Inspect infected-host status and follow-on policies separately.
- **Troubleshooting only the portal.** Confirm device enrollment, profile matching, and submission health on the SRX.
- **Changing a threshold during an incident without impact review.** Estimate false-positive and business interruption effects, then use change control.
:::

:::predict A branch office reports that one approved PDF upload was held for cloud inspection at 09:14, while a second upload at 09:19 completed without an alert; the SRX log shows a successful service connection at both times but only the first file has a verdict. What evidence should the administrator compare before changing the policy?
Compare the session and file inspection records for the two timestamps, including whether each flow matched the intended policy, whether the upload met inspection conditions, and whether ATP Cloud returned a verdict for the first file. A successful service connection alone proves neither that the file was submitted nor that a verdict was applied. Preserve the records and confirm the configured response for an unavailable or pending verdict before adjusting enforcement.
:::

:::exam-lens Exam focus
- Trace the chain from service enrollment through SRX inspection and cloud analysis.
- Distinguish cached verdict handling from new sample analysis.
- Explain how verdict level and local policy determine permit or deny behavior.
- Separate transaction-level action from infected-host remediation.
:::

## Summary

- ATP Cloud analysis informs decisions made by the SRX security policy.
- Inspection depends on enrollment, traffic matching, and configured file criteria.
- A cached verdict and a newly analyzed sample can follow different timelines.
- The verdict score, threshold, and local action determine session handling.
- Infected-host status is a separate control that can affect later traffic.
- Incident review should correlate device logs, portal events, policy, and host response.
