---
id: cgrc-l-5.5
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.5]
lang: en
title: "Final assessment report: adjudication, ratings and assurance limits"
summary: "Final ratings change only on qualifying evidence. Dissent is recorded, not erased. Period logic prevents retrospective rewriting. Version control protects report reliance. Reports feed authorization, correction and monitoring."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["assessing security and privacy controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Owner responses corrected three factual errors and supplied strong evidence for one disputed finding. Two findings remain contested. Leadership wants the final report to reflect corrections without hiding contested items or overstating assurance. The assessment lead must adjudicate responses, lock ratings and issue a final report that authorizers and customers can rely on.
:::

## What you need to know

### Adjudication changes ratings only on evidence

Final reporting incorporates factual review outcomes. Ratings change when new evidence meets criteria or errors are proven. Ratings do not change because findings are inconvenient or owners disagree loudly. Each changed rating carries a rationale note referencing added evidence or corrected facts. Unchanged contested ratings remain with dissent recorded. That record protects independence and gives authorizers the full picture.

Evidence submitted late still needs evaluation against methods and period rules. A newly created record cannot prove operation during the assessment period. Retrospective artifacts may support corrective plans but not rewrite history. Assessors should state period logic explicitly in adjudication notes.

### Final report audiences and reliance

Final reports serve authorizers, owners, auditors and sometimes customers under agreed disclosure. Executive summaries state posture and residual risk. Detail sections preserve traceability to requirements, methods and samples. Assurance limits remain prominent. Redactions for sensitive detail should be scoped and noted, never used to hide rating basis from entitled readers.

Retention and distribution rules protect report integrity. Versioned final reports with change logs prevent edited copies circulating. Customers receiving extracts should get scoped statements tied to the master report version. Consistency across audiences protects credibility when documents are compared.

### From report to authorization and monitoring

The final report feeds authorization decisions, corrective action tracking and continuous monitoring priorities. Open findings become exceptions or risk response items with owners. Satisfied controls enter monitoring sample plans. Failed patterns inform training and process redesign. CGRC work treats the report as an input to governance, not an end product filed away.

Report quality metrics help the assessment program improve. Rates of factual corrections, evidence retrieval times and retest pass rates reveal preparation weaknesses. Feed those lessons into the next assessment plan. Exams reward using report outcomes to improve the system that produced them.

### Final reports that preserve dissent and limits

Adjudication at final report stage changes ratings only on qualifying evidence. Owner responses corrected three factual errors and produced strong evidence for one disputed finding, so those ratings move with documented rationale. Two findings remain contested without proof sufficient to change them. The final report records corrections, preserves dissent with both positions stated, and keeps assurance limits visible. Leadership receives a reliable document rather than a negotiated one.

Period evidence rules protect the logic. Records created during the assessed period can support period ratings. Retrospective reconstructions may support corrective plans and future monitoring, but they do not prove past operation. Accepting late artifacts as period proof rewards record manufacture and punishes teams that kept honest contemporaneous evidence. Adjudication notes should state which category each response fell into and why.

Version control governs reliance. Locked final versions with distribution lists and redaction rules prevent edited copies circulating as the report of record. Change logs connect every rating movement to evidence references. Authorizers and customers can then tell which version they rely on and what changed since the initial issue. Scope extracts for wider audiences must derive from the locked version, never from working drafts.

The final report feeds forward. Open items hand off to response tracking and continuous monitoring with owners and dates, contested items carry their dissent into governance forums, and limitations shape how much reliance the authorization places on sampled results. Filing the report without those handoffs wastes the assessment. Exam answers that close the loop into monitoring and corrective tracking complete the lifecycle this domain teaches.

Objective 5.5 decision pattern: adjudicate responses strictly against criteria and period evidence rules, changing ratings only with documented qualifying evidence. Retrospective records support corrective plans, never past period operation. Preserve dissent, limitations and both positions on contested items in the locked final version, with distribution and redaction rules that prevent edited copies circulating as the report of record. Hand open items to response tracking and monitoring so assessment feeds the lifecycle.

Two traps recur in final report stems. The first changes ratings under pressure without qualifying period evidence. The second deletes contested findings or edited versions circulate outside version control. Answers that document every rating change, preserve dissent and limitations, lock distribution and hand open items to monitoring produce final reports that customers and authorizers can rely on.

## How it works in practice

Adjudicate responses and issue the final assessment report.

1. Evaluate each response against criteria and period evidence rules.
2. Change ratings only with documented evidence rationale.
3. Record unresolved disagreements with both positions stated.
4. Lock the final report version with distribution and redaction rules.
5. Hand open items to response tracking and monitoring plans.

```text
FINAL REPORT ADJUDICATION LOG (excerpt)
F-02 Rating changed Partial to Satisfied
  Basis: Ticket system audit trail proved approvals, export corrected
F-03 Rating unchanged, dissent recorded
  Basis: Response provided summary only, period evidence still missing
F-05 Factual error corrected: Component version updated in scope note
Assurance limits: Legacy segment Q1 evidence unavailable, stated in summary
Distribution: Master vFinal-1, customer extract scoped to hosting controls
Handover: Open items to POA&M register, monitoring samples scheduled
```

Adjudicate and issue in sequence. Evaluate each response against criteria and period rules, change ratings only with evidence rationale, record unresolved disagreements with both positions, lock the version with distribution and redaction rules, and hand open items to tracking and monitoring. The table maps each adjudication outcome to its report treatment and rationale location.

### Comparison

| Adjudication outcome | Report treatment | Rationale location |
| --- | --- | --- |
| Evidence proves correction | Rating changes | Change note with evidence ref |
| Dissent without proof | Rating stands, dissent noted | Response appendix |
| Late retrospective record | Supports plan, not period rating | Adjudication note |
| Scope error | Scope note corrected | Version change log |

Pressure to delete contested findings is the trap to refuse. Recorded dissent with an unchanged rating tells the truth twice: what evidence proved, and what the owner believes. Final reports that preserve that distinction earn authorizer trust. Reports that launder disagreement into consensus earn findings in the next assessment cycle.

:::warning Common pitfalls
- Changing ratings under pressure without new qualifying evidence.
- Accepting retrospective records as proof of past operation.
- Deleting contested findings instead of recording dissent.
- Circulating edited report copies without version control.
- Filing the report without feeding monitoring and corrective tracking.
:::

:::exam-lens Exam focus
- Adjudicate responses strictly against criteria and period rules.
- Document every rating change with evidence rationale.
- Preserve dissent and assurance limits in the final report.
- Version and distribute reports with scoped extracts.
:::


### Preserve the evidence period and the report of record

During factual review, an owner provides a spreadsheet showing that a quarterly review occurred six months ago. File metadata says it was created last week, and no workflow history or contemporaneous approval record is available. The owner explains that the reviewer kept notes offline and rebuilt the sheet after a laptop replacement. That explanation may be sincere, but it does not establish when the review occurred or whether the listed accounts were the population at the time. Search for independent records such as protected identity events, original meeting notes with reliable dates, ticket history or system audit logs. If they corroborate the action and period, document how they resolve the gap. If they do not, the spreadsheet can inform a corrective plan or future review but cannot, by itself, change the historical rating.

A separate response may reveal a real factual error. For example, a report identifies a database as production, while an approved decommission ticket and asset register show it was removed before the assessment period. Verify that the identifiers match and that no replacement host inherited the same alias. If established, correct the scope statement and affected rating with a change note that cites the evidence. This differs from a request to lower severity because the owner considers the issue low impact. The first changes a proven fact; the second is a risk argument to evaluate under the stated method and authority.

The final report should preserve each material conclusion, including dissent. A response appendix can record the owner’s position, the assessor’s decision, evidence considered and unresolved points. Do not edit the owner’s words into agreement. A locked master copy should have a version identifier, approval date, change log, retention location and authorized distribution list. Any customer extract should state its scope and derive from that master version. If a correction is issued later, retain the prior version and identify which one supersedes it.

Assurance limitations remain relevant after factual review. A corrected typo does not remove a sampling limitation, and an accepted corrective action does not make the prior period effective. Handoffs should retain finding identifiers, owners, milestones, exceptions and monitoring dates. A final report is useful when a later authorizer can determine what was assessed, what evidence supported the result, what changed during review and what remains exposed. Version discipline and period logic provide that continuity even when personnel change.

:::predict An owner submits a spreadsheet created last week to show that a quarterly review occurred six months ago, but no workflow history or contemporaneous approval record exists. Should the historical rating change?
Not on the spreadsheet alone. Check independent records with reliable dates and scope, such as protected identity events or ticket history. If those corroborate the review, record the evidence and rationale for any rating change. If they do not, treat the spreadsheet as a lead or as support for future corrective work, preserve the period limitation, and record the owner’s dissent in the final report.
:::

## Summary

- Final ratings change only on qualifying evidence.
- Dissent is recorded, not erased.
- Period logic prevents retrospective rewriting.
- Version control protects report reliance.
- Reports feed authorization, correction and monitoring.
