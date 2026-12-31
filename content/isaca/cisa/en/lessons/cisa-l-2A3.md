---
id: cisa-l-2A3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2A3]
title: "Test whether technology rules guide daily practice"
summary: "A logistics company has current security policies, but teams use different change forms and approval paths. The audit must determine whether policies are translated into consistent procedures and operating evidence."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Policies, Standards, Procedures and Practices", "Evaluate the organization's management of IT policies and practices"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["policies, standards, and guidelines", "catalog of security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A logistics company has current security policies, but teams use different change forms and approval paths. The audit must determine whether policies are translated into consistent procedures and operating evidence.
:::


## A policy is only the first layer

Policies express management's direction and mandatory boundaries. Standards define required settings or practices. Procedures describe the steps people follow. Guidelines provide recommended methods where judgment is allowed. Organizations use these terms differently, so the auditor should understand the approved hierarchy and the authority behind each document.

The logistics company has a security policy but inconsistent change forms. The auditor should determine whether the policy assigns responsibility, establishes approval principles, and is translated into usable standards and procedures. A strong statement without an operating process is not enough. A detailed procedure that conflicts with policy can create ambiguity and inconsistent decisions.

:::brief One policy, three approval paths
The network group requires peer review, the application group uses a manager's email approval, and a vendor submits changes through a support portal. The auditor should trace each path to the common policy, identify whether the variations are authorized, and test whether evidence meets the applicable criteria. The goal is controlled flexibility, not identical paperwork for every technology.
:::

## Examine ownership and approval

Policies should have an owner responsible for accuracy, review, and communication. Approval should come from an authority appropriate to the policy's scope. A technical team can draft a configuration standard, but enterprise risk or legal review may be needed when it affects privacy, business continuity, or contractual commitments.

The auditor should check version, approval date, effective date, scope, and review triggers. A document can be marked current while relying on retired systems or former job roles. Review should occur when relevant changes happen, such as a new platform, new regulation, incident, or organizational restructure. Annual review is useful only if it tests continued applicability.

Policy exceptions need governance. Record the affected system, business reason, risk, compensating measure, approver, duration, and review date. An exception should not become a permanent undocumented second policy. If the risk is unacceptable, the approving authority should decline it or require changes.

## Translate direction into implementable standards

A standard should state the required condition clearly enough for teams to implement and auditors to test. “Protect administrative access” is broad. A standard can define account ownership, authentication requirements, logging, approval, and periodic review. The right level of detail depends on the organization's environment and risks.

Standards should avoid encoding values that become obsolete without an owner. If a security standard specifies a configuration baseline, define how changes are reviewed and how deviations are handled. Version the baseline and link it to configuration management. A number in a document without a supported rationale can be copied into systems long after it is appropriate.

Procedures must explain who does each step and what record demonstrates completion. For a change, the procedure can identify the requester, reviewer, approver, test evidence, deployment owner, and rollback decision. A procedure should also explain emergency changes and retrospective review. If the emergency process is omitted, staff may bypass ordinary controls during an outage without consistent oversight.

## Check communication and accessibility

People must know which rules apply to their work. The organization should provide policies and procedures through accessible channels, communicate material changes, and train affected staff. Training completion does not prove that the procedure is understood or followed. The auditor can interview staff, observe the process, and inspect transaction evidence.

Check whether policy language is understandable to its audience. An administrator may need technical steps. An executive may need risk ownership and approval obligations. A vendor may need a contract clause and operational interface. The same policy can be supported by different role-specific procedures while maintaining a consistent control objective.

## Test practice against the documents

Select a process and trace from policy to actual records. For the vendor change path, inspect the contract, support portal request, internal approval, testing record, production event, and post-change validation. Compare each step with the applicable policy, standard, and procedure. Determine whether the provider's evidence is sufficient and whether the company retains an independent review.

Do not treat a signed policy acknowledgement as proof of compliance. It shows receipt or attestation, not operating effectiveness. Do not treat a complete form as proof that an approval was thoughtful. Inspect who approved, what information was available, when the approval occurred, and whether the action matched the approved request.

| Document layer | Purpose | Test evidence |
| --- | --- | --- |
| Policy | States direction, responsibilities, and boundaries | Approval, scope, ownership, review history |
| Standard | Defines mandatory technical or process conditions | Current baseline, version control, exception handling |
| Procedure | Describes actions and retained evidence | Tickets, logs, approvals, observed execution |
| Guideline | Offers recommended practice where judgment is allowed | Adoption rationale and consistent application |

## Identify conflict and outdated guidance

Conflicting requirements can cause people to choose whichever rule is easiest. Compare policy documents, contracts, technical standards, and procedures for inconsistencies. Determine which authority controls and whether the conflict was reviewed by the responsible owners. Do not assume the newest document automatically supersedes a contract or legal duty.

Outdated guidance may be visible through references to retired applications, former departments, inaccessible links, or obsolete responsibilities. Interview owners and inspect current systems to confirm whether the document is still used. If a procedure is no longer followed, determine whether staff rely on an undocumented practice and whether that practice has been approved.

## Report the effect, not just the missing document

A missing or stale procedure is a condition. The audit should determine its effect. Are staff making inconsistent decisions? Are approvals missing? Are changes deployed without testing? Does a vendor perform work without the company's review? The finding should identify the risk and evidence instead of concluding that the organization is ineffective because a document lacks a signature.

Recommendations can clarify ownership, align document layers, define exception handling, and connect procedures to evidence. Management remains responsible for choosing an implementation that fits its environment. Audit should later verify that the procedure is used and that the related control works.

## Check how exceptions affect repeated practice

A series of approved exceptions can reveal that a standard is unrealistic or that teams have learned to bypass it. Review exception frequency, owners, duration, and outcomes. Compare the documented exception process with actual tickets. If the same deviation is renewed repeatedly, determine whether management needs to revise the standard or fund a compliant design. Do not treat repeated approval as proof that the risk has disappeared. A sound exception process makes the remaining exposure visible and requires reconsideration when conditions change.

## What this objective tests

Look for alignment among policy direction, standards, procedures, and actual practice. The strongest response checks approval and ownership, exception controls, communication, and evidence from operations. A policy repository or acknowledgement list proves that documents exist, not that they guide work.

:::exam-lens Follow the rule into a transaction
Choose the response that traces an approved requirement through implementable steps and operating evidence. If paths differ, determine whether the variation is authorized and still meets the control objective.
:::
