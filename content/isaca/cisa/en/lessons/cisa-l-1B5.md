---
id: cisa-l-1B5
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1B5]
title: "Report findings so stakeholders can act"
summary: "A technology audit finds an exception in a control used by finance. The process owner disputes the wording, while the audit committee needs a clear statement of exposure and action."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Reporting and Communication Techniques", "Communicate and collect feedback on audit progress, findings, results, and recommendations with stakeholders"]
  - url: https://www.isaca.org/code-of-professional-ethics
    title: "Code of Professional Ethics"
    checked: 2026-12-31
    expect: ["Inform appropriate parties of the results of work performed", "disclosure of all significant facts known to them"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A technology audit finds an exception in a control used by finance. The process owner disputes the wording, while the audit committee needs a clear statement of exposure and action.
:::


## A report is part of the control process

An audit report gives decision makers a clear account of what the team examined, what it found, and what action is needed. It also creates a record of the basis for accountability. A technically correct observation can still be ineffective if the report hides the risk in vague wording or distributes sensitive details to people who do not need them.

The audit committee needs to understand whether the finance control can produce reliable records. The process owner needs enough detail to correct the condition. These readers have different needs, but the report must remain consistent. It should not describe a broad exposure to one audience and a minor paperwork issue to another without a supported reason.

Communication begins before the final report. At planning, clarify objectives, scope, criteria, and reporting lines. During fieldwork, alert appropriate people to urgent risks and evidence barriers. Before finalizing a finding, confirm factual accuracy and request management's response. Then report conclusions through the governance channel established for the engagement.

:::brief The owner rejects the word “failure”
The auditor found that a month-end reconciliation was not completed for two periods. The finance manager says staff were overloaded and wants the report to call this an isolated documentation issue. The auditor should test the cause and related records, distinguish missing evidence from evidence that the control did not occur, and explain the resulting risk. The owner can respond, but cannot rewrite the conclusion without evidence.
:::

## Build a finding from evidence

A useful finding connects criteria, condition, cause, effect, and action. Criteria state what should happen. Condition states what the audit observed. Cause explains why the condition occurred when evidence supports that explanation. Effect describes the actual or plausible consequence. Recommendation or agreed action addresses the cause or exposure.

Keep these elements distinct. A missing reconciliation file is a condition. “Staff did not understand the procedure” is a cause hypothesis until verified. “Financial misstatement occurred” is an effect claim that needs evidence. “Assign a second reviewer” is an action proposal. If the cause is workload and a second reviewer is unavailable, the action may not solve the condition.

Write with enough precision for the reader to verify the point. Identify the period, population, system, control owner, and evidence. Avoid terms such as “always,” “never,” or “all users” unless the audit evidence supports them. If a sample identified exceptions, describe the population and selection method accurately. A sample is not a census.

## Match detail to the reader

The executive summary should state the main risk, overall conclusion, significant findings, and decisions needed. It should not conceal an important exception in an appendix. A technical section can include system details, control behavior, and evidence references. A process owner may need a specific remediation path. The board may need to know the residual risk and who accepted it.

Use plain language. Define technical terms when they matter. “The privileged account was enabled after the employee's termination date and remained active for three business days” is clearer than “the identity lifecycle process exhibited a control deficiency.” The technical explanation can follow, but the report should start with the actual condition.

Protect confidential information. Summarize sensitive evidence when raw identifiers are unnecessary. Restrict appendices or supporting schedules when access should be limited. A report's usefulness does not justify broad disclosure of payroll or security data. The auditor should use approved recipients and distribution channels.

## Confirm facts without negotiating the result

Factual validation is an opportunity to correct errors and obtain context. It is not a negotiation in which management chooses the rating. Send the relevant condition and evidence to the responsible owner, allow a reasonable response period, and record the response. If the owner provides new evidence, test it. If the team changes the finding, record why.

Suppose finance provides a copy of the reconciliation that was missing from the original evidence. Check its date, source, reviewer, and relationship to the period. If the record proves the reconciliation happened, revise the condition. If it was prepared after the period, it may demonstrate remediation but not past operation. Explain the distinction.

Management may disagree with the risk rating or recommendation. Document the disagreement and assess it against the criteria and evidence. If disagreement remains, the report can state management's view alongside audit's conclusion. Follow escalation procedures when the issue is significant and unresolved. Do not omit a material fact merely to avoid tension.

| Finding element | Question for the auditor | Example wording |
| --- | --- | --- |
| Criteria | What requirement applied? | “The approved procedure requires a monthly reconciliation and documented review.” |
| Condition | What happened in the period? | “No review record was available for two months in the sample.” |
| Cause | Why did the condition occur? | “The process owner identified an unassigned reviewer during staff turnover.” |
| Effect | Why does it matter? | “Unmatched transactions could remain undetected until a later close.” |
| Action | What would reduce the risk? | “Assign a backup reviewer and retain evidence of completion and exception follow-up.” |

The example avoids claiming that a misstatement occurred. It states the exposure supported by the evidence and gives management a practical response.

## Set a fair and useful rating

Rating methods should be defined by the organization and applied consistently. Consider likelihood, impact, duration, affected population, existing safeguards, and evidence uncertainty. A high rating should not be used only because the technology is important. A low rating should not be used because the process owner is senior or the issue is embarrassing.

Show the reasoning behind the rating. Explain whether a control failed, whether compensating measures operated, and whether the effect was observed or potential. If the report uses a scale, apply its documented definitions. Avoid false precision when the underlying evidence is qualitative or incomplete.

## Make recommendations actionable

An action should address the cause or exposure and identify a responsible owner and target date. “Improve controls” is not actionable. “Require an independent review of privileged changes and retain the review outcome with the change record” is more specific. It still leaves management responsible for choosing the implementation that fits its environment.

Recommendations should be proportionate. A temporary workaround may reduce immediate exposure while a long-term change is designed. A recommendation that requires expensive technology may not be the only way to address the risk. Present the control objective and feasible options. Audit should not take over ownership by implementing the control or approving management's risk response.

## Escalate urgent conditions promptly

Some issues cannot wait for the regular report cycle. Evidence of active unauthorized access, ongoing data exposure, or imminent disruption may require immediate notification under organizational procedures. Confirm enough facts to describe the issue responsibly, preserve evidence, and inform authorized leaders. Do not delay because a final rating is not ready.

Urgent communication should distinguish confirmed facts from matters still being investigated. Provide an update when evidence changes. Maintain confidentiality and document who was informed and what action was requested. The final report should later incorporate the issue and the response where appropriate.

## Follow up on agreed actions

Issuing a report is not the final step when significant risk remains. Follow-up should determine whether management completed the agreed action and whether it addresses the identified exposure. A project status update or purchase order does not prove a control is effective. Inspect implementation evidence and retest operation when needed.

If the action is delayed, document the reason, current exposure, owner, and revised target. The authorized leader decides whether to accept the residual risk. Audit should report material overdue actions and maintain visibility through the appropriate governance mechanism. Do not close a finding only because management marked it complete.

## What this objective tests

Look for accurate, timely, audience-appropriate communication. Findings should connect evidence to criteria and risk. Management may correct facts and provide context, but the auditor retains responsibility for an objective conclusion. Urgent issues use established escalation paths. Recommendations need ownership and a basis for later verification.

:::exam-lens Prefer precise and supported reporting
Select the response that communicates significant facts to the right people, separates evidence from inference, and preserves management's responsibility for corrective action. Do not suppress a supported issue or overstate what the audit proved.
:::
