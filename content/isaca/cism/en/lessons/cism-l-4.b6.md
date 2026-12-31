---
id: cism-l-4.b6
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4b6]
title: Turn incident reviews into verified program improvements
summary: "Review causes, decisions, impact, and control gaps, then track corrective work and reassessed risk."
scenario: "A restored service met its uptime target, but incident escalation was delayed and a supplier dependency was never tested. The closeout report focuses only on malware removal."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["post-incident review practices"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "Incident Response Recommendations and Considerations for Cybersecurity Risk Management"
    checked: 2026-12-31
    expect: ["Incident Response Recommendations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Review the full incident, not only the technical fix

A post-incident review examines what happened, how the organization responded, the business impact, and what should change. It supports learning and risk reassessment. A review should not be limited to whether malware was removed or whether service returned within a target.

The service met its uptime target, but escalation was late and a supplier dependency was not tested. Those facts can indicate weaknesses in authority, monitoring, contract coordination, or continuity. The review should include the incident timeline, decisions, communications, containment, recovery, business effects, and unresolved risk.

Invite people who can explain different parts of the event. Responders describe technical evidence. Business owners explain service effects. Legal and privacy advisers assess obligations. Procurement and supplier managers explain external dependencies. Executives review decisions and resource constraints. Participation should focus on evidence and improvement, not blame.

## Reconstruct the timeline and decisions

Build a timeline from incident records, system logs, provider notices, and participant accounts. Normalize timestamps and identify gaps. Record when the event was detected, classified, escalated, contained, communicated, and recovered. Separate confirmed facts from assumptions.

For each major decision, record who had authority, what information was available, which options were considered, and what happened. Ask whether the plan supported the decision. If the incident lead waited for an unavailable executive, determine whether delegation was unclear or contact details were stale.

| Review area | Questions | Evidence |
| --- | --- | --- |
| Detection | What signal started response? Was it timely? | Alert record and event timeline |
| Escalation | Did the right owner receive the issue? | Call logs, tickets, decision record |
| Supplier | Did the provider deliver evidence and notice? | Contract, provider timeline, case notes |
| Recovery | Were dependencies and data validated? | Restore records, service acceptance |
| Impact | Which customers and processes were affected? | Business records and owner assessment |

## Analyze causes at several levels

A root cause is not always one technical defect. Consider contributing conditions such as access design, monitoring coverage, process ownership, training, resource limits, supplier terms, and governance. Ask why the control did not prevent, detect, or limit the incident. Avoid stopping at “an employee clicked a link” if the organization’s process or technical controls also mattered.

The supplier dependency may not have been tested because the architecture map was incomplete, the contract did not require evidence, or the exercise plan excluded the provider. Each cause suggests a different correction. Adding malware signatures would not solve a dependency oversight gap.

Use a fact-based method. Compare alternative explanations and identify uncertainty. Avoid hindsight bias. A decision should be judged based on facts and authority available at the time, not only on what became known later. The review can still identify better information paths for future decisions.

## Assign corrective actions with evidence

Each action needs an owner, due date, priority, expected evidence, and a way to verify completion. Actions should address root causes and reduce recurrence or impact. If a change requires funding or executive authority, record the decision request. Avoid vague items such as “improve communication.”

For delayed escalation, the action might define an alternate authority, update contact routing, and test the route. For the supplier, the action may map dependencies, amend notice terms, and include the provider in an exercise. The evidence should show that the path works, not only that a document changed.

Track actions through the normal program process. Escalate overdue high-impact items. If an action cannot be completed, the risk owner must evaluate interim safeguards and residual exposure. A recommendation can be deferred, but the risk should remain visible.

## Reassess risk and share lessons

An incident can invalidate prior assumptions. Revisit affected risk assessments, controls, supplier assessments, and continuity priorities. Update the inventory and architecture where needed. Determine whether similar services share the same weakness. A local incident may reveal an enterprise-wide issue.

Share lessons with relevant teams. The purpose is to improve decisions and capability. Communicate confirmed facts, changed procedures, and specific actions. Protect sensitive investigation details and personal information. Avoid public claims that exceed the evidence.

Use review findings to update training, playbooks, policies, and metrics. If teams did not know who could approve containment, revise authority and exercise it. If supplier evidence arrived late, update contract terms and monitoring. If a metric did not reveal the problem, change its scope or threshold.

## Verify improvement and close responsibly

Do not close review actions merely because a ticket is marked complete. Check the expected evidence. Repeat a tabletop, inspect a control, or test a dependency. If the action is effective, record the result. If not, revise the plan and keep the risk open.

A final review summary should state the incident scope, impact, main findings, corrective actions, owners, residual risks, and lessons. The executive sponsor should receive material issues and unresolved decisions. Retain the report under approved records policy.

## Apply the exam lens

When asked what to do after an incident, conduct a broad review, identify causes and lessons, assign corrective actions, and reassess risk. The review should examine response decisions, business impact, supplier roles, and recovery, not only the technical event.

A strong answer converts findings into owned work and verifies the change. It avoids blame-only conclusions, generic recommendations, and closure based on documentation alone.

:::brief Review closeout
The sponsor adds escalation timing and supplier dependency to the review. Owners update the response plan and contract oversight. A repeat exercise tests both changes. The report remains open until the evidence shows that the new notification and dependency paths work.
:::

## Protect learning from blame and silence

People are more likely to share useful facts when the review is fair and focused on improvement. This does not excuse misconduct or remove accountability. It separates evidence-based analysis from premature blame. A review should ask which conditions made an action likely, whether procedures were usable, and whether management decisions created constraints.

Interview participants individually when group discussion could hide disagreement. Compare accounts with system records. Record where recollections differ and avoid forcing consensus. If an issue involves sensitive conduct, use the organization’s appropriate investigation and employment processes alongside the incident review.

Share findings with the people who can change the system. Publish a concise summary for broader learning when appropriate, removing details that could expose vulnerabilities or individuals. Track whether the changes reach teams that use the affected process. Lessons that stay in a private report do not improve readiness.


## Worked example: verify corrective action

A post-incident review finds that a supplier escalation reached a shared mailbox after the response deadline. The initial recommendation says “improve communication,” which has no clear owner or test. The review sponsor asks the team to identify the cause and define evidence that would show a lasting correction.

The timeline shows that the supplier used an outdated address and the mailbox had no after-hours delegate. The contract owner updates the contact record, the incident lead assigns an alternate mailbox owner, and legal confirms that the notification terms still match the required response path. The team adds a receipt check to the playbook and records the expected response time.

A month later, a controlled exercise sends a test notice through the supplier route outside business hours. The delegate acknowledges it, opens a case, and escalates it to the incident lead within the agreed window. Observers compare the timestamp with the plan and verify that the case contains the original notice and approval trail.

The action closes with the test record and contact validation attached. The review still tracks a separate issue about one regional backup contact. This keeps the successful correction distinct from unresolved residual risk and avoids treating a document update as proof that the process works.
