---
id: cisa-l-1B3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1B3]
title: "Collect evidence that can support an audit conclusion"
summary: "A retail organization supplies screenshots and a spreadsheet for an access review. The evidence may be incomplete, altered, or generated from a filtered population."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Audit Evidence Collection Techniques", "Audit Evidence Collection Techniques"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["assessment procedures", "analyzing assessment results"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A retail organization supplies screenshots and a spreadsheet for an access review. The evidence may be incomplete, altered, or generated from a filtered population.
:::


## Evidence must answer a defined question

Audit evidence is information used to evaluate a condition against criteria. A large file is not necessarily strong evidence. A short system event record may be more useful if it is authentic, complete, relevant, and tied to the audit objective. Before requesting records, the auditor should state what question the evidence must answer. This prevents teams from collecting large volumes of data that never support a conclusion.

The retail company supplies screenshots showing that a manager reviewed access. The screenshots may show a completed page, but the auditor still needs to know which population was reviewed, when the review occurred, whether the manager had authority, and what happened to identified exceptions. The evidence request should cover the review population, system report settings, reviewer identity, completion date, decisions, and remediation records.

Different procedures produce different evidence. Inquiry helps explain a process. Observation shows what happened during the observed period. Inspection examines records or configurations. Reperformance independently repeats a calculation or step. Confirmation requests evidence from an external party. Analytics can identify unusual patterns across a population. A sound audit often combines procedures because no single technique answers every question.

:::brief A screenshot without its population
The access owner sends a screenshot with a green “complete” status. It does not show the report date, filters, or number of accounts reviewed. The auditor should obtain the underlying review report and its parameters, reconcile the population to a trusted source, and trace selected exceptions through closure. The screenshot can be retained as context, but it does not establish complete review by itself.
:::

## Assess reliability at the source

Evidence reliability depends on where it came from and how it was produced. A system-generated record may be useful, but the auditor should understand who can change the logging configuration, whether the source clock is reliable, and whether records can be deleted. A report supplied by a process owner may be accurate, but completeness and accuracy should be established when they matter to the conclusion.

Corroboration strengthens evidence. Compare an access report with the identity system's event log, a service desk ticket, and the HR termination feed. If the records disagree, investigate the difference. One record may be delayed, filtered, or keyed under a different identifier. Do not select whichever source supports a preferred outcome without explaining why it is more reliable.

Evidence from an external provider can be valuable, but the auditor should consider the provider's role, report scope, period, testing method, and exceptions. A vendor assurance report may cover a control environment but omit a customer-specific configuration. The organization may also rely on complementary customer controls. Determine what the external report actually establishes and what remains the customer's responsibility.

## Preserve integrity and chain of custody

Keep original records intact. Record the source, collection method, collection date, responsible person, system boundary, and any transformations made for analysis. For a database export, preserve the query or report definition. For an image, record where it came from and whether it was cropped or annotated. If a specialist creates a working copy, retain the original and make the relationship clear.

Access to evidence should be limited to authorized people. Access records, payroll data, incident logs, and security configurations may contain personal or sensitive operational details. Store them in an approved repository and avoid moving them into personal email or unmanaged file shares. Keep only the material needed for the engagement and follow the organization's retention rules.

When evidence may be relevant to an investigation, follow established preservation procedures. Do not alter timestamps, execute commands on a source system without authorization, or ask an operator to recreate an event in a way that changes the record. Involve appropriate incident response or legal contacts when the matter requires specialized handling. The audit team should document its actions and avoid interfering with system operations.

## Check completeness, accuracy, and relevance

Completeness asks whether the evidence covers the population or period required by the objective. Accuracy asks whether recorded values reflect the underlying events. Relevance asks whether the evidence bears on the criterion being evaluated. A correct report from the wrong time period is not relevant to a current control question. A complete list of user accounts does not prove that approvals occurred.

For the access review, compare the export's first and last dates with the quarter under review. Reconcile record counts and identifiers to another source. Inspect filters that exclude dormant accounts, service identities, or privileged roles. Confirm that the data fields allow the test, including account, owner, permission, review decision, and exception status. If the source cannot provide a reliable population, the team should state the limitation and consider an alternative source.

Evidence should also be sufficiently precise. A policy says what should happen. A workflow log may show an event. An interview may explain why an exception occurred. Together they can support a conclusion about design and operation. A policy alone cannot demonstrate that employees followed it. A log alone may not establish that the recorded action was authorized. Match evidence to the exact assertion being tested.

| Audit assertion | Useful evidence | Reliability question |
| --- | --- | --- |
| The full account population was reviewed | Source report plus reconciliation to identity records | Can filters or omissions be identified? |
| An authorized manager performed the review | Reviewer identity, role record, and completion event | Could the reviewer act on their own access? |
| Exceptions were investigated | Exception tickets, supporting records, and disposition | Does the evidence show investigation rather than closure alone? |
| Access was removed | Identity event, system state, and timestamp | Does the timestamp reflect actual removal across connected systems? |

## Select a procedure for the evidence gap

If the screenshot lacks report parameters, inspect the report definition or rerun it under controlled conditions. If the population may be incomplete, reconcile it to source records. If a reviewer claims to have investigated exceptions, inspect the case records and trace a sample to supporting evidence. If access removal is disputed, compare identity events with the target system's current state and event history.

The procedure should be proportionate. Reperforming the entire review may be unnecessary if a reliable report and targeted retest answer the question. Accepting a verbal explanation may be insufficient when the issue concerns whether an approval occurred. Document why the chosen procedure produces evidence that is relevant to the risk.

## Handle conflicting evidence directly

Conflicts are a reason to investigate, not to average the records or discard the inconvenient one. If HR shows a termination on Monday but the identity log shows access removal on Thursday, establish the applicable requirement and determine whether any access occurred during the gap. If a ticket says “completed” but the system still shows the account enabled, investigate whether the ticket closed prematurely or the display is stale.

Maintain a record of the conflict and how it was resolved. A process owner may supply additional evidence. Evaluate its source and consistency. If the conflict remains unresolved, report the limitation and its effect on the conclusion. Do not state that the control passed solely because management confirms that it normally works.

## Worked evidence request

The audit lead can send a focused request for the quarterly access review:

1. Request the underlying review report, its saved parameters, and the date it was generated.
2. Obtain the source population and reconcile its identifiers and counts to the identity system.
3. Identify the reviewer and verify the reviewer's role during the period.
4. Select completed and exception records using the planned method.
5. Trace exceptions to investigation notes, approvals, and access changes.
6. Compare removal records with target-system evidence for selected terminated accounts.
7. Record source, date, transformations, and unresolved differences in the workpaper.

The request is specific because each item supports a distinct part of the conclusion. It also avoids requesting unrelated employee data. If a provider holds a portion of the evidence, the team should establish access and scope early.

## Protect evidence while keeping it usable

Evidence has little value if reviewers cannot interpret or reproduce the test. Use clear filenames and references, explain abbreviations, and link findings to underlying records. Keep relevant context with screenshots. Preserve data dictionaries and field definitions when exports are analyzed. Record formulas and filters. Remove unnecessary sensitive fields from working copies when doing so does not undermine the test.

Do not confuse evidence retention with indiscriminate collection. Collect only what supports the defined objective. Protect it through the approved repository and use the minimum access necessary. When the evidence is no longer required, handle it according to retention and deletion requirements.

## What this objective tests

Look for whether evidence is relevant to a specific criterion, reliable at its source, complete for the period and population, and protected during handling. If one artifact is weak, choose a procedure that addresses the gap. When sources conflict, investigate and document the resolution. A conclusion should not be stronger than the evidence that supports it.

:::exam-lens Ask what the evidence proves
Choose the option that obtains or corroborates the record needed for the objective, checks completeness and integrity, and preserves confidentiality. A screenshot or interview may contribute evidence, but rarely answers every part of a control question.
:::
