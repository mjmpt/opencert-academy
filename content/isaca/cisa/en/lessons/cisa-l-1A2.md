---
id: cisa-l-1A2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1A2]
title: "Choose an assurance engagement that answers the decision"
summary: "A regional health network has open findings, a new patient portal, and a request from its regulator for evidence about a specific control. The audit director must choose the right kind of work for each question and explain what each result can support."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Types of Audits, Assessments, and Reviews", "Plan an audit to determine whether information systems are protected"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["methodology and set of procedures for conducting assessments of security and privacy controls", "building effective security and privacy assessment plans"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional health network has open findings, a new patient portal, and a request from its regulator for evidence about a specific control. The audit director must choose the right kind of work for each question and explain what each result can support.
:::


## Start with the decision the work must support

The label on an engagement matters less than the question it must answer. A board may need an independent view of a broad technology risk. A system owner may need a focused check before launch. A regulator may ask for evidence about a specific control. These requests need different scope, criteria, evidence, and reporting.

Before selecting an audit, assessment, or review, clarify the decision maker, the object being examined, the period, and the criteria. Ask whether the requester wants independent assurance, a point-in-time control assessment, advice about a design, or a follow-up on prior work. Define who will use the result and what they need to conclude. This prevents a narrow technical test from being presented as broad assurance, or a consulting review from being mistaken for an independent audit.

The terms vary across organizations. One team may call a focused test a review. Another may reserve review for follow-up work. Use the organization's approved audit charter, methodology, and reporting rules. Regardless of the label, document the engagement's purpose and limitations clearly.

:::brief Three requests, one audit team
The health network has three requests. The regulator asks whether a particular access control operated during a defined quarter. The portal owner wants feedback on a proposed role design before release. The board wants independent assurance about technology risks across the network. The first request points to a scoped control assessment, the second to advisory design work with safeguards, and the third to a broader risk-based audit. Each requires a different statement of scope and conclusion.
:::

## Distinguish assurance from advice

An assurance engagement evaluates evidence against criteria so intended users can rely on a conclusion. The auditor plans work, obtains evidence, evaluates results, and communicates a conclusion within the stated scope. Independence and objectivity matter because users expect the conclusion to be based on evidence rather than the preferences of the process owner.

An advisory engagement helps a client improve a process, understand options, or design a control. It may include workshops, recommendations, or feedback on a proposed design. Advisory work can be useful, but the auditor must be careful if the same team later audits the solution. If an auditor makes a design decision and later evaluates it, a self-review threat may arise. The engagement lead should define roles, document responsibility for management decisions, and arrange safeguards for any later assurance work.

The boundary is not always obvious. Suppose auditors facilitate a risk workshop and document the participants' decisions. That can support management without transferring ownership of the risk decision to audit. If auditors choose the control, approve the risk acceptance, and direct implementation, they have moved into management's role. A later audit would need to address the resulting independence concern.

## Match the scope to the subject

An engagement can examine a whole organization, a technology domain, a system, a process, a control, or a specific event. Broad scope can reveal relationships among risks, but it requires enough time and evidence to support broad conclusions. Narrow scope can answer a precise question efficiently, but it does not support conclusions outside its boundary.

For the regulator's access request, define the population of access changes, the relevant time period, the approval criterion, and the systems in scope. Determine whether the request concerns design, implementation, or operation. A design assessment asks whether the control, if implemented as described, is suitable for the risk. An implementation assessment asks whether the control is present in the specified environment. An operating effectiveness assessment asks whether it functioned as intended during the period and across the population tested.

Those questions are different. A policy can be well written while the workflow configuration is incomplete. A workflow can be configured correctly while staff bypass it. A few clean transactions do not establish that the control operated across every transaction in the period. State which layer was tested and what evidence supports the result.

NIST SP 800-53A describes procedures for assessing security and privacy controls in systems and organizations. Its assessment plans can be tailored to organizational risk tolerance and the system life-cycle phase. This is a useful model for translating a control question into procedures and evidence. It does not replace the criteria or scope that the organization and auditor must establish for their engagement.

## Separate audit, assessment, and review purposes

An audit generally provides independent examination against defined criteria and communicates findings and conclusions to intended users. It can cover governance, risk, systems, operations, or security. A technical audit may use configuration review, logs, access records, interviews, and observation. A financial or compliance audit may draw on different criteria and evidence. The method should match the question, not the title alone.

A control assessment determines whether selected controls are designed, implemented, or operating as expected. It may be part of a broader audit or a distinct activity. A security assessment can use interviews, examination of records, and technical tests. Its procedures should connect to control objectives and risk. A test result should identify the system boundary, evidence date, methods, assumptions, and limitations.

A review can refer to several activities. It may be an independent examination, a management check, or a follow-up on previous findings. Because the word is broad, the engagement terms should specify who performs the work, what criteria apply, and whether the result offers assurance. A status review of remediation does not automatically demonstrate that the underlying control is effective. The reviewer may need to retest the control in operation.

## Select criteria before deciding the result

Criteria provide the basis for evaluating evidence. They may come from law, regulation, contract, approved policy, technical standards, control objectives, or documented business requirements. Confirm that each criterion applies to the system and period. A requirement adopted after the period cannot automatically be used to judge earlier activity.

The criteria should be sufficiently clear to support consistent evaluation. If a policy says that privileged access needs approval, the auditor should identify what counts as privileged access, which approval roles are valid, and what record demonstrates approval. If the policy is ambiguous, ask the policy owner to clarify its intent, but do not allow a clarification created after the fact to silently change the original test basis. Record the ambiguity and determine how it affects the conclusion.

| Work type | Main question | Typical evidence | Boundary to state |
| --- | --- | --- | --- |
| Broad risk-based audit | Are important systems and controls managed against organizational risks? | Plans, governance records, operating evidence, interviews, and tests | Which domains, locations, and periods were covered? |
| Control assessment | Is a selected control designed, implemented, or operating as expected? | Configuration, logs, samples, observation, and documented procedures | Which control, system boundary, and assessment phase were tested? |
| Advisory review | What options could improve a proposed or existing process? | Design materials, stakeholder input, and risk analysis | Which decisions remain management's responsibility? |
| Follow-up review | Has the agreed corrective action been completed and addressed the risk? | Remediation records and retest evidence | Was the control retested, or was completion only confirmed? |

## Design a result users can interpret

The report should identify the engagement type, objective, criteria, scope, period, procedures, results, and limitations. Readers need to know whether the work was independent assurance, a control assessment, advice, or a follow-up. If the audit sampled access changes, say so. If the assessment evaluated design but not operation, state that explicitly. If a system owner supplied a report and its completeness was not independently established, explain the evidence limitation.

The health network's regulator requested a control result, not a general statement that the organization is secure. The auditor should report only the access-control conclusion supported by the defined test. The board's broader request needs a risk-based scope that covers more than one control. The portal design review should provide useful advice while leaving approval and risk acceptance with management. Clear engagement boundaries protect both the users and the audit team.

## Work through a selection decision

Use a short planning sequence:

1. Identify the decision the request supports and the people who will rely on the result.
2. Classify the requested work as independent assurance, control assessment, advisory support, or follow-up.
3. Define the subject, period, system boundary, locations, and exclusions.
4. Select criteria that applied during the period and fit the stated objective.
5. Choose procedures that can produce evidence for those criteria.
6. Assess independence, competence, confidentiality, and access constraints.
7. State the work type and limitations in the engagement communication and report.

This sequence keeps the team from confusing an audit title with a scope. It also exposes requests that cannot be answered with the available evidence. If a regulator asks whether a control operated for a year, but logs exist for only three months, the auditor should report the limitation and decide whether alternative evidence can reduce the gap. A confident conclusion is not a substitute for missing evidence.

:::exam-lens Read the requested conclusion carefully
Look for whether the scenario calls for an independent audit, a targeted control assessment, advisory design input, or remediation follow-up. Then choose scope and procedures that match that purpose. The strongest answer states what was evaluated and does not claim assurance beyond the evidence.
:::
