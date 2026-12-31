---
id: cisa-l-5B1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5B1]
title: "Evaluate security awareness and training"
summary: "Employees complete annual security training, yet staff continue to approve unexpected sign-in requests and report suspicious messages through an inbox no one monitors."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Security Awareness Training and Programs", "Evaluate the organization's security awareness training program"]
  - url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
    title: "Building a Cybersecurity and Privacy Learning Program"
    checked: 2026-12-31
    expect: ["Cybersecurity and Privacy Learning Program"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
Employees complete annual security training, yet staff continue to approve unexpected sign-in requests and report suspicious messages through an inbox no one monitors. The training dashboard records completion but does not show whether employees know what to do or whether reported issues receive a response.
:::

## Build a learning program around risk

Security awareness and training help people recognize and respond to security responsibilities in their work. A program should connect organizational risks, roles, expected behavior, learning methods, and measures. Course completion alone is not evidence that employees can recognize a threat or use the correct reporting path.

Start with audience and risk analysis. Employees, administrators, developers, executives, contractors, and suppliers may face different decisions and threats. A general foundation can establish shared expectations, while role-based training addresses privileged access, secure coding, incident handling, data processing, or vendor responsibilities. Identify who owns each audience and how new personnel are included.

The scenario shows a mismatch between the training metric and actual behavior. Determine whether staff were taught how to handle unexpected authentication prompts and suspicious messages, whether that guidance is easy to find, and whether reporting channels are staffed. Learning depends on both instruction and a workable process.

## Review governance and learning design

Examine program objectives, ownership, approval, budget, schedule, content review, and reporting. Objectives should describe the behavior or knowledge needed for the audience. Content should reflect current organizational risks, policies, systems, and reporting routes. Establish how the program is refreshed after incidents, policy changes, threat changes, and exercise findings.

Review how content is delivered. Short guidance, onboarding, live exercises, simulations, role-specific courses, and manager discussions can serve different needs. Select methods based on audience access and learning goals. A single annual module may support baseline awareness but may not prepare staff for complex decisions.

Consider accessibility, language, remote work, shift patterns, and contractors. Employees should be able to complete relevant learning and find instructions at the time of need. Confirm that exceptions for leave, inaccessible systems, or technical barriers are documented and resolved rather than silently counted as complete.

## Test behavior and reporting pathways

Select a sample of learning materials and compare them with current policies and incident procedures. Verify that examples are accurate and that learners are told how to act. A simulated phishing exercise should be designed and communicated according to organizational policy, with appropriate privacy and fairness safeguards. Results should help improve defenses and learning, not simply shame individuals.

Trace reported events from employee action through acknowledgement, triage, escalation, and closure. If the reporting mailbox is unmonitored, the program has taught a behavior without providing an effective response. Test channels such as security buttons, service desks, phone numbers, and after-hours paths. Determine whether reports are integrated into incident management.

Evaluate authentication prompt guidance. Staff should know how to respond to unexpected requests, protect credentials, and contact support. Review whether technical controls such as multifactor authentication and access monitoring reinforce the expected behavior. Training is one layer; it should not transfer the entire burden of prevention to users.

## Measure outcomes with care

Useful measures can include completion by audience, knowledge checks, report quality, reporting timeliness, repeat risky behavior, incident patterns, and response performance. Define data sources and denominators. A rise in reports may reflect improved trust and awareness rather than increased attack success. A decline could mean fewer threats or that reporting is inconvenient.

| Measure | What it may indicate | What to validate |
| --- | --- | --- |
| Completion rate | Participation in assigned learning | Are overdue and excluded staff visible? |
| Knowledge check | Recall of selected material | Does it test realistic decisions? |
| Reporting volume | Use of a reporting route | Are channels monitored and accessible? |
| Simulation response | Behavior under a controlled scenario | Are results interpreted fairly and privately? |
| Incident trend | Exposure or response outcome | Are records classified consistently? |

Interview employees and managers across relevant roles. Ask them to demonstrate how they would report a suspicious message or unexpected sign-in request. Compare answers with training records and incident evidence. A survey can supplement testing, but self-reported confidence is not the same as demonstrated understanding.

## Work through the case

Review the training content, completion data, reporting instructions, mailbox ownership, and recent incident records. Determine whether the correct behavior is taught and whether the reporting channel acknowledges and routes messages. Sample reports to see whether employees received feedback and whether incident responders could use the information.

If annual completion is high but reports are not handled, distinguish the learning design gap from the response process gap. Management may need to assign mailbox monitoring, provide a simple report mechanism, train staff on unexpected authentication requests, and measure acknowledgement and follow-through. Follow-up should verify that users can find the route and that real reports are acted upon.

A sound conclusion considers governance, audience coverage, relevance, learning effectiveness, reporting, and improvement. Recommendations should be tied to the observed risk. Avoid treating a low simulation click rate as proof that the organization is secure or a high rate as proof that individuals are careless.

## Check whether learning changes the work system

Training outcomes should feed operational improvements. Compare lessons from real reports and exercises with content updates. If employees repeatedly report suspicious prompts, determine whether the process provides feedback and whether access controls or authentication design can reduce unnecessary prompts. Learning teams need a route to share patterns with security operations and business owners without exposing more personal information than necessary.

Test new-hire and role-change coverage. Choose a recent employee, contractor, administrator, and manager as applicable. Verify that learning was assigned at the right time, that completion was recorded, and that role-specific material matched actual responsibilities. Review overdue exceptions with supervisors and check whether an employee could access sensitive work before completing required instruction.

## Observe the reporting feedback loop

Select a sample of employee reports, including a valid alert and a false alarm. Trace how the reporting channel acknowledges the sender, routes the information, and records the outcome. Confirm that staff receive useful feedback without receiving sensitive investigation details. Compare the time to acknowledgement with the program's stated expectations and ask managers how repeated reports change guidance.

A strong program makes desired behavior practical. If reporting requires several forms, a special network connection, or manager approval, employees may delay. Observe the actual path from a managed and remote device. Review whether multilingual or accessibility needs create barriers. These tests help distinguish a knowledge gap from a process that is difficult to use.

:::exam-lens Assess behavior and organizational response
Evaluate risk-based objectives, role coverage, current content, accessible reporting, outcome measures, and feedback. Awareness is effective when people can act and the organization responds to their reports.
:::
