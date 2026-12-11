---
id: cgrc-l-7.1
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-7.1]
lang: en
title: "System change management: security impact analysis and authorization boundaries"
summary: "['Change management protects the facts authorization rests on.', 'Impact analysis precedes implementation and approval routing.', 'Categorization separates minor, significant and emergency paths.', 'Significant changes trigger reassessment or authorizer review.', 'Drift detection catches unauthorized divergence.']"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management of Information Systems (NIST)"
    checked: 2026-12-10
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["baselines"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A benefits agency operates under a three year authorization. Developers ship a partner data feed, operations upgrades the identity platform, and a vendor applies a major release, all in one quarter. No security impact analyses exist. Monitoring shows the partner feed bypassing a logging control, and the identity upgrade altered privileged workflows the assessment never tested. The agency needs change management that analyzes impact before implementation and decides which changes need reassessment or authorizer review.

## What you need to know

### Change management protects the authorization basis

Authorization rests on a described system, tailored controls and assessed evidence. Changes alter one or more of those foundations. Managed change analyzes security impact before implementation, updates documentation, and routes significant changes to reassessment or authorizer review. Unmanaged change leaves the authorization describing a system that no longer exists, which is the precise failure in the benefits scenario.

### Security impact analysis comes before the import

Impact analysis asks which controls, evidence and risk statements the change touches. A partner data feed touches boundary, flows, logging and privacy duties. An identity platform upgrade touches authentication, lifecycle and privileged access evidence. A major vendor release touches configuration baselines and inherited claims. Analysis output decides test scope, documentation updates and approval level. Changes implemented before analysis convert unknown impact into incident discovery.

### Categorize changes by authorization consequence

Minor changes within approved parameters follow standard handling with records. Significant changes that alter boundary, categorization, controls or risk posture need formal review, possible reassessment of affected areas and authorizer notification or approval. Emergency changes use expedited paths with retrospective analysis inside defined windows. Categorization criteria should exist before the busy quarter arrives, because ad hoc judgments under schedule pressure drift toward minor for everything.

### Configuration and evidence stay linked to change

Approved baselines, implementation summaries and assessment evidence must update with changes or they become historical documents claiming present authority. Change records should reference updated parameters, retest evidence and revised risk statements. Configuration drift detection catches unauthorized divergence between changes. The linkage between change tickets and evidence is what lets continuous monitoring and future assessments trust the record.

### Emergency change without losing the thread

Emergency changes test whether change discipline is real. A critical security fix cannot wait for the monthly board, yet expedited handling without retrospective analysis becomes permanent bypass practice. Mature categories define emergency criteria, approval authority for expedited items, implementation safeguards and a retrospective deadline measured in business days. The retrospective performs the impact analysis that urgency deferred, updates baselines and evidence, and routes significant consequences to authorizer review.

Categorization disputes deserve worked examples. A partner feed that extends the boundary and carries personal data is significant by any honest criteria, however small the code change looks. An identity upgrade that alters privileged workflows touches assessed controls and is significant. A patch within approved parameters, tested and recorded, is minor. Publishing categorization examples with the criteria prevents schedule pressure from reclassifying significance downward in the moment.

Drift detection audits the space between approved change and live reality. Unauthorized local edits, failed implementations and emergency fixes never reconciled all surface as configuration divergence. Ticketing drift corrections with severity based on control impact keeps approved baselines meaningful. Change management that trusts tickets without comparing live state eventually authorizes systems nobody reviewed.

Objective 7.1 decision pattern: run security impact analysis before implementation, categorize changes by effect on boundary, controls, evidence and risk, and route significant changes to reassessment or authorizer review. Emergency paths exist with retrospective analysis inside defined windows and never become permanent bypasses. Update baselines, summaries and evidence pointers with every change, and detect drift between approved state and live configuration so authorization keeps describing the real system.

Two traps recur in change stems. The first implements boundary extending changes without impact analysis because the code change looked small. The second uses emergency handling permanently, with retrospective analysis forever postponed. Answers that categorize by authorization consequence, analyze impact before implementation and update baselines and evidence with changes keep authorizations describing real systems. Change categorization examples published with the criteria stop busy teams from reclassifying significant work as minor in the moment when definitions matter most.

## How it works in practice

Introduce change categorization and impact analysis for the benefits agency quarter.

1. Inventory the partner feed, identity upgrade and vendor release as pending changes.
2. Run security impact analysis per change across boundary, controls, evidence and risk.
3. Categorize each change and route significant items to reassessment or authorizer review.
4. Update descriptions, baselines and evidence pointers before implementation closes.
5. Add drift detection and retrospective review duties for emergency changes.

```text
CHANGE RECORD (excerpt)
Change: Partner data feed to case platform
Impact: Boundary extension, new PII flow, logging control AU-6 affected
Category: Significant, reassessment of logging and access controls required
Approval: Authorizer notified, interim manual logging review operating
Evidence update: Flow register v9, AU-6 test scheduled, risk statement revised
Emergency rule: Retrospective analysis within 5 business days if expedited
```

Categorize the benefits agency quarter honestly. Treat the partner feed and identity upgrade as significant with impact analyses and possible reassessment, handle the vendor patch through parameters and baselines, and add drift detection plus retrospective duties. Update descriptions and evidence before closing any change record.

### Comparison

| Change category | Handling | Authorization effect |
| --- | --- | --- |
| Minor within parameters | Standard record, baseline update | No decision change |
| Significant | Impact analysis, possible reassessment | Authorizer review required |
| Emergency | Expedite, retrospective analysis | Time bound, documented |
| Unauthorized drift | Correction ticket, finding if persistent | Evidence credibility at risk |

The category table gives handling per class. Exam options that place boundary changing work in minor handling, or emergency work without retrospective duties, fail authorization hygiene. Name the category from criteria, then apply its handling exactly.

Change records should carry the evidence updates they cause, linked by identifier. A significant change record that never references revised flow registers, retest results or updated risk statements leaves the authorization file describing the old system. Auditors sample change records precisely to test that linkage. Close change tickets only when documentation, baselines and evidence pointers reflect the implemented state, and keep the closure evidence retrievable for the next assessment cycle.

## Common pitfalls

- Implementing partner connections and upgrades without impact analysis.
- Calling boundary changing changes minor under schedule pressure.
- Emergency paths that never receive retrospective analysis.
- Baselines and summaries left describing the pre change system.
- No drift detection between approved change and live configuration.

## Exam focus

- Analyze security impact before implementing changes.
- Categorize changes by effect on boundary, controls and risk.
- Route significant changes to reassessment or authorizer review.
- Keep baselines, summaries and evidence updated with changes.

## Summary

- Change management protects the facts authorization rests on.
- Impact analysis precedes implementation and approval routing.
- Categorization separates minor, significant and emergency paths.
- Significant changes trigger reassessment or authorizer review.
- Drift detection catches unauthorized divergence.
