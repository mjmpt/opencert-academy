---
id: cisa-l-1A1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1A1]
title: "Professional standards, ethics, and defensible audit work"
summary: "An audit team is reviewing a payroll access change after a manager asks the lead auditor to omit a control failure from the draft. The auditor must preserve an objective process, protect confidential records, and communicate the evidence accurately."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IS Audit Standards, Guidelines, and Codes of Ethics", "Conduct audits in accordance with IS audit standards"]
  - url: https://www.isaca.org/code-of-professional-ethics
    title: "Code of Professional Ethics"
    checked: 2026-12-31
    expect: ["Perform their duties with objectivity, due diligence and professional care", "disclosure of all significant facts known to them"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
An audit team is reviewing a payroll access change after a manager asks the lead auditor to omit a control failure from the draft. The auditor must preserve an objective process, protect confidential records, and communicate the evidence accurately.
:::


## The audit needs a reliable basis

An audit conclusion affects decisions. A business owner may use it to approve a system, accept a risk, or fund remediation. A regulator or board may use it to judge whether management has control of a critical process. The auditor therefore needs a disciplined basis for the work. Professional standards establish expectations for how audit work is planned, performed, documented, and communicated. Ethical obligations govern how the auditor exercises judgment while doing that work.

Standards and ethics serve different but connected purposes. Standards describe professional expectations for the audit process. They help teams work consistently and help readers understand what the audit did and did not establish. Ethics guide the auditor's conduct. A well-documented method does not excuse a conflict of interest. Personal integrity does not replace a repeatable method. A defensible engagement needs both.

For the payroll review, the team should first identify the criteria it will use. These may include approved company policies, documented process requirements, contractual obligations, or applicable laws and regulations. It should then define the audit scope and tests that connect to those criteria. The team should not change criteria merely because a manager dislikes the result.

:::brief Pressure to soften a finding
The payroll manager says the access change was harmless and asks the auditor to remove it from the report. The auditor has evidence that the approval step was skipped, but has not yet established whether the access was used or whether other controls caught the problem. The sound response is to preserve the evidence, complete the planned follow-up, and describe the facts and limitations accurately. The auditor should not claim a loss occurred without evidence, and should not erase a supported control exception to avoid conflict.
:::

## Objectivity is an operating discipline

Objectivity means the auditor's judgments follow relevant evidence and criteria. It is not simply a statement of personal honesty. Auditors can lose objectivity through financial interests, close personal relationships, prior responsibility for the process, pressure from management, or incentives tied to a favorable result. A team should identify such conditions before they affect the work.

Suppose the assigned auditor designed the payroll access workflow two years ago. That history may create a self-review threat. The auditor could be inclined to defend the earlier design or interpret ambiguous evidence in its favor. The engagement lead should disclose the relationship and assess whether another auditor can perform the affected testing. If the team cannot manage the threat adequately, it should change the assignment or escalate the constraint through the established audit governance process.

Objectivity also matters when evidence is mixed. Imagine that three of four sampled changes have complete approval records. The fourth has a ticket with a manager's comment but no approval event. The auditor should not generalize from the three clean records and ignore the exception. Nor should the auditor automatically label the whole process ineffective. The next step is to determine whether the missing event is a documentation gap, a process failure, or both. The distinction affects the finding and recommendation.

Due diligence means applying care appropriate to the assignment. It includes understanding the purpose of the test, checking that the evidence supports the conclusion, and following up when results conflict. Professional care does not mean that an audit can prove every transaction is correct. It means the auditor uses a suitable method, records limitations, and avoids stronger claims than the evidence supports.

## Confidentiality does not mean concealment

Auditors often see sensitive records that are not needed by everyone involved in an engagement. Payroll files may contain personal information. Security logs may expose account names or system details. The audit team should limit access to people who need the information for authorized work, use approved storage and transfer methods, and avoid copying sensitive data into informal notes or messages.

Confidentiality has boundaries. ISACA's Code of Professional Ethics says information should remain private unless disclosure is required by legal authority, and it should not be used for personal benefit or released to inappropriate parties. It also calls for disclosure of significant facts when withholding them could distort work results. These requirements work together. An auditor should not share raw payroll data broadly. The auditor also should not hide a material control failure from authorized report recipients simply because the finding is uncomfortable.

When a request for disclosure arrives, the auditor should not improvise. The auditor should preserve the request, identify the governing authority and organization process, and consult the appropriate legal, privacy, or audit leadership contacts. The response should disclose only what is required and authorized. This protects the individuals whose records were reviewed and the integrity of the audit.

## Competence includes knowing when to get help

An audit team should accept work it can perform with appropriate knowledge and skill. A payroll review may include an unfamiliar identity platform, complex database triggers, or a third-party managed service. The auditor does not need to be an expert in every technology involved. The auditor does need to recognize the limits of their knowledge and arrange competent support before making a technical conclusion.

For example, the team may find that a database job updates payroll roles overnight. A general auditor can document the process, examine ownership and change approval, and assess whether the job is in scope. To determine whether the job's code correctly enforces a separation rule, the team may need a qualified technical specialist. The auditor should define the specialist's task, preserve independence where possible, and evaluate whether the specialist's work answers the audit question.

Competence also requires keeping knowledge current enough for assigned work. A control that was reasonable for a previous platform may not address a new access path. A process description may be stale after a migration. The audit team should establish what changed, identify where the current process differs from the documented design, and adjust testing when the scope permits.

## Record the chain from criteria to conclusion

A useful audit file lets another qualified reviewer follow the reasoning. It should show the objective, scope, criteria, procedure, evidence, result, and conclusion. This is a practical chain, not a pile of screenshots. If the test checks approval of payroll access changes, the file should identify which changes were selected, how the population was obtained, what counted as valid approval, what evidence was inspected, and how exceptions were resolved.

Use a traceable reference for each item of evidence. Record the system and date range, the report or query used, the person who supplied it, and any transformations made before analysis. If a spreadsheet filter excluded records, record the filter. If a report was supplied by the process owner, assess how its completeness and accuracy were established. A screenshot may show one screen at one moment, but it does not by itself prove the full population or the history of a transaction.

Document disagreement as well. If the process owner disputes a finding, record the response and evaluate it against the evidence. A rebuttal may reveal a missing control, a mistaken assumption, or a need for more testing. It is not automatically a reason to remove the finding. The final communication should make clear which facts are agreed, which remain disputed, and how the auditor reached the conclusion.

## Worked review of the request

The audit lead can handle the payroll manager's request in a short sequence:

1. Preserve the original approval record and the audit evidence. Avoid editing source records or replacing the initial observation with a later explanation.
2. Compare the evidence with the stated approval criteria. Confirm that the criteria apply to the transaction and period under review.
3. Determine whether the record is incomplete or whether approval did not occur. Ask for corroborating evidence, such as a workflow history, if the system retains it.
4. Assess the risk and effect. Look for whether access was granted, what it permitted, how long it remained, and whether monitoring or compensating controls operated.
5. Invite the manager to provide a factual response. Test that response instead of treating it as proof.
6. Report the supported condition, risk, and agreed action. State any unresolved evidence limitation and send the report to authorized recipients.

This process avoids two common errors. The first is suppressing a real exception to keep the relationship comfortable. The second is overstating the exception before determining its effect. Both weaken trust in the audit result.

## A compact decision model

| Audit question | Evidence to preserve | Judgment to make |
| --- | --- | --- |
| What requirement applied? | Approved policy, requirement, or contract clause | Is the criterion current and in scope? |
| What happened? | Workflow event, ticket, system record, or independent corroboration | Does the evidence establish the condition? |
| What is the exposure? | Access scope, time period, related monitoring, and impact analysis | What risk is supported, and what remains uncertain? |
| Who should know? | Distribution rules and the final supported finding | Which recipients are authorized and need the result? |

The table keeps the team from confusing an observation with a conclusion. A missing approval record is an observation. Whether the transaction was unauthorized, whether the control failed, and how much risk resulted are separate conclusions that need evidence.

## What this objective asks you to recognize

The CISA outline includes IS audit standards, guidelines, and codes of ethics under the planning part of the auditing process. In a scenario, look for the principle behind the decision. If an auditor is asked to omit relevant evidence, objectivity and complete reporting are at issue. If information is shared with people who do not need it, confidentiality is at issue. If an auditor accepts a task outside their competence without support, competence and due care are at issue.

The best audit response usually protects evidence, clarifies criteria, investigates uncertainty, documents reasoning, and communicates through the proper channel. It does not confuse independence with isolation. Auditors can discuss facts with management and invite correction. The important boundary is that the auditor's conclusion remains tied to evidence and criteria.

:::exam-lens Choose the action that preserves a fair process
When two answers both sound ethical, prefer the action that preserves evidence, addresses the conflict or limitation, and supports accurate reporting to authorized stakeholders. Avoid choices that jump to a conclusion, conceal a significant fact, or disclose protected information too broadly.
:::
