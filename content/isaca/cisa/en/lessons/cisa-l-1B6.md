---
id: cisa-l-1B6
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1B6]
title: "Improve audit quality through review and feedback"
summary: "The audit director sees inconsistent workpapers and late reviews across several engagements. The team needs a quality process that improves reliability without turning every audit into a form-filling exercise."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Quality Assurance and Improvement of Audit Process", "Evaluate audit processes as part of quality assurance and improvement programs"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["methodology and set of procedures for conducting assessments of security and privacy controls", "analyzing assessment results"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
The audit director sees inconsistent workpapers and late reviews across several engagements. The team needs a quality process that improves reliability without turning every audit into a form-filling exercise.
:::


## Quality is a property of the audit process

Audit quality means that work is planned, performed, supervised, documented, and communicated in a way that supports reliable conclusions. A clean template does not guarantee quality. A thoughtful auditor can still produce weak work if the evidence is incomplete or review occurs too late to correct a problem. Quality needs routine controls throughout the engagement and a separate process to evaluate whether the audit function itself is improving.

The audit director sees inconsistent workpapers and late reviews. The symptoms may have different causes. Staff could be unclear about evidence standards. Supervisors may have too many assignments. The methodology may not fit new types of work. A quality program should determine the cause before prescribing a new form or adding an approval step.

:::brief A checklist that nobody reads
The department adds a mandatory completion checklist after a report contained an unsupported conclusion. Auditors fill it in at the end of fieldwork, but reviewers still find evidence references that do not support findings. The checklist records that review occurred. It does not show whether the reviewer challenged the evidence. Quality work should inspect the review itself and whether feedback changes later engagements.
:::

## Use engagement supervision while work is underway

Supervision is the first quality control. The engagement lead reviews scope, test design, evidence, exceptions, and conclusions while the team can still act. Review timing should reflect risk and complexity. A junior auditor may need close review of population completeness and sampling. A specialist may need a clear objective and review of how technical results connect to audit criteria.

Review comments should be specific and resolved. “Add support” is vague. “Show how the export total reconciles to the source report and preserve the query parameters” tells the auditor what is missing. The reviewer should document how the comment was addressed. If the preparer disagrees, the lead should resolve the issue with evidence and criteria, not authority alone.

Review does not mean rewriting all workpapers. The preparer remains responsible for the procedure and documentation. The reviewer checks that another qualified person can follow the reasoning, that the evidence is suitable, and that conclusions are supported. A review sign-off without evidence of challenge provides little assurance that quality was achieved.

## Establish standards that fit the work

The audit function needs a documented methodology that describes planning, evidence, sampling, review, reporting, confidentiality, and follow-up. It should establish minimum expectations while allowing professional judgment when the engagement has unusual constraints. A methodology must be current and available to staff. Changes should be explained, and people should receive training when procedures or tools change.

Templates can make recurring work consistent, but they should not drive the audit objective. A cloud service review may need evidence about shared responsibility and provider reports. A financial application review may need transaction-level reconciliation. The framework can require both teams to define criteria, population, methods, results, and limitations without forcing identical tests.

Competence is part of process quality. Assign people based on the skills required, provide specialist support where needed, and evaluate whether training addresses actual gaps. If a team repeatedly struggles to validate data extracts, a workshop on data completeness may help more than a new template field. Track whether training changes the quality of later work.

## Evaluate quality at the function level

An improvement program should examine whether the audit function follows its methodology and whether its work supports useful, evidence-based conclusions. Internal assessments can include periodic file reviews, supervision checks, stakeholder feedback, and analysis of recurring findings. External reviews can provide an independent view of conformance and improvement needs. The frequency and scope should follow applicable professional requirements and the organization's governance arrangements.

Choose a representative set of engagements. Reviewing only easy, low-risk audits can conceal quality problems in complex work. Include different domains, teams, and engagement types. Review how objectives map to criteria, how evidence was collected and protected, whether exceptions were resolved, whether reports were timely, and whether follow-up verified corrective action.

Metrics can reveal patterns, but they can also reward the wrong behavior. A target for “reports issued on time” may encourage teams to close work before evidence is complete. A goal to reduce the number of findings may discourage reporting. Pair timeliness measures with evidence quality, scope changes, reopened findings, stakeholder understanding, and remediation follow-up. Use metrics to ask questions, not to replace professional review.

| Quality signal | What it may reveal | What to check before acting |
| --- | --- | --- |
| Repeated late reviews | Supervisor capacity or unclear milestones | Which review steps are late and why? |
| Similar evidence gaps | Methodology or training weakness | Do teams use the same source or extraction method? |
| Many reopened findings | Weak remediation verification | Was closure based on a promise rather than a retest? |
| High report timeliness | Effective planning or pressure to rush | Did exceptions and limitations receive adequate review? |
| Low stakeholder feedback | Poor communication or disagreement with results | Are reports clear, timely, and evidence-based? |

## Turn findings into improvement

Quality review should identify a cause, assign an owner, and check whether corrective action works. If workpapers frequently omit source query details, the root cause may be a tool that does not save parameters. The response could be a revised extraction process and reviewer guidance. If review happens too late, the department may need interim checkpoints or a workload adjustment.

Do not treat every issue as individual error. A pattern across competent staff can indicate unclear procedures, insufficient time, inaccessible evidence, or inconsistent tools. Conversely, a repeated gap after training and clear guidance may need performance management. Quality owners should choose a response proportionate to the cause and risk.

After changes, sample later engagements and compare results. Confirm that workpapers are more reproducible, evidence is more reliable, or review comments are resolved earlier. If the change does not help, revise it. Improvement is a loop: identify a weakness, understand why it occurs, change the process, and verify the effect.

## Protect independence in quality assessment

Reviewers should be competent and sufficiently independent from the work being assessed. An auditor should not be the only person judging an engagement they led. Internal assessors can understand local methods but may share assumptions with the team. External assessors can challenge those assumptions but need clear access and context. A balanced program uses appropriate independent challenge and preserves sensitive records.

Quality assessment should not punish auditors for reporting difficult issues. If a team receives negative feedback because a finding inconvenienced a senior manager, the quality program could create pressure to avoid material conclusions. Evaluate the logic and evidence, not whether stakeholders liked the result. Feedback should help the function improve and remain objective.

## Worked review of an unsupported conclusion

The director selects the audit file and traces one finding from objective to report. The file states that access reviews were ineffective but contains only a screenshot of a completed review. The reviewer asks whether the population was complete, which accounts were included, what criteria defined an acceptable review, and how exceptions were closed. The team cannot answer two of those questions.

The quality assessment records a documentation and evidence gap. It does not automatically conclude that the access control failed. The director asks the engagement lead to determine whether additional records can support the conclusion. If evidence cannot be recovered, the report may need a limitation or a revised finding. The improvement action is to require population validation and exception tracing in future access-review audits. A later file review checks whether those steps are present and effective.

This example shows why quality review must connect workpaper issues to audit conclusions. A missing reference can be a clerical problem. Missing evidence for a central assertion is a substantive problem. The reviewer should explain the difference and the effect on assurance.

## Communicate quality results to governance

Senior leadership and the audit committee should receive a clear view of significant quality issues, trends, corrective actions, and unresolved limitations. Report meaningful patterns rather than an unexplained checklist score. State where the function meets expectations and where improvement is required. Protect the identities and sensitive details of individual engagements unless governance needs them.

Management may disagree with an assessment. Document the response and evaluate whether it supplies relevant evidence. The quality owner should remain independent and use the methodology consistently. If a serious issue could affect reliance on past audit conclusions, communicate promptly through the approved governance path.

## What this objective tests

Distinguish engagement supervision from evaluation of the audit function. Strong quality programs use timely review, representative file assessment, cause analysis, independent challenge, and follow-up on improvements. A checklist, metric, or sign-off is useful only when it leads to a supported quality judgment.

:::exam-lens Choose improvement that corrects the cause
When an audit process problem appears, determine whether it comes from people, method, tools, capacity, or governance. Address the cause, then verify the change in later work. Avoid fixes that measure completion without improving evidence or conclusions.
:::
