---
id: cgrc-l-7.1
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-7.1]
lang: en
title: "System change management: security impact analysis and authorization boundaries"
summary: "Change management protects the facts authorization rests on. Impact analysis precedes implementation and approval routing. Categorization separates minor, significant and emergency paths. Significant changes trigger reassessment or authorizer review. Drift detection catches unauthorized divergence."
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
:::brief Scenario
A benefits agency operates under a three year authorization. Developers ship a partner data feed, operations upgrades the identity platform, and a vendor applies a major release, all in one quarter. No security impact analyses exist. Monitoring shows the partner feed bypassing a logging control, and the identity upgrade altered privileged workflows the assessment never tested. The agency needs change management that analyzes impact before implementation and decides which changes need reassessment or authorizer review.
:::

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

## Route change using impact, not labels

A change request should describe what is changing, why it is needed, which system components and data flows are affected, and what evidence supports the proposed impact. The benefits agency’s partner feed appears small because it adds one interface, but the interface changes the boundary and sends personal information to another organization. A routine software patch may be larger in line count yet stay within an approved baseline. Categorize based on effect on controls, risk, mission, and authorization assumptions, not on the number of files or the sponsor’s preferred urgency.

Two interpretations of the identity upgrade are plausible. The vendor may have changed only the administrative console, leaving authentication and privileged workflows untouched. Or the new release may alter account lifecycle behavior that the agency’s assessment relied on. Compare release notes, configuration differences, test results, system diagrams, and affected control evidence. Ask the identity owner to demonstrate the new workflow with representative role changes and termination cases. If the impact remains uncertain, keep the change in review and define what evidence resolves uncertainty. Calling a change minor because no incident has occurred confuses absence of observed harm with evidence of no impact.

Impact analysis should precede implementation except where an approved emergency process applies. Review boundary, data types, interfaces, control responsibilities, inherited services, operational dependencies, and required reassessment. Then route the change to the authorized decision level. A minor change may need a recorded approval and focused verification. A significant change may require updated documentation, targeted assessment, or authorizer review before use. An emergency path should define who can invoke it, what minimum safeguards apply, what records are kept, and when retrospective review occurs. “Urgent” by itself does not create an emergency exception.

After approval, update the configuration baseline and the records that describe the authorized system. Verify that implementation matches the approved design and that affected controls still operate. The partner feed should have an owner, a documented data flow, an approved destination, and evidence that relevant safeguards are functioning. If implementation differs from the approved change, pause the affected activity where feasible and route the variance through change control. Do not quietly update the diagram to match an unauthorized state, because that would erase the distinction between approval and drift.

Drift monitoring helps identify changes that bypass the process, but it does not replace the process. A detected difference needs triage: determine whether it is an authorized change not yet reflected in the baseline, a measurement error, or an unapproved modification. Preserve the observed state and compare it with approved records. Then correct the records or the system through the appropriate review. Repeated drift from the same team may indicate unclear procedures, an impractical approval path, or weak ownership. Address the cause while retaining accountability for each individual change.

:::predict Change evidence: the partner feed adds a new external data flow with personal information and no impact analysis; the identity upgrade has release notes showing changed privileged account lifecycle behavior, while the team labels both changes routine. What should the change authority do before implementation?
Require impact analysis for both, examine the new boundary and data flow for the partner feed, and assess the identity workflow against affected controls and evidence. Route each according to its authorization consequence, with targeted assessment or authorizer review where material impact is found.
:::

```oca-lab
{
  "id": "cgrc-71-change-routing",
  "type": "branch",
  "start": "feed",
  "nodes": {
    "feed": {
      "prompt": "A partner feed introduces a new external flow of personal information. The sponsor calls it routine and asks for implementation tomorrow. What is the appropriate first governance action?",
      "choices": [
        {
          "label": "Approve it as minor because it adds only one interface",
          "outcome": "The feed can alter boundary, privacy duties and control evidence without review.",
          "verdict": "avoid",
          "explain": "Interface count does not determine authorization impact, and the new data flow has not been analyzed."
        },
        {
          "label": "Document the data flow and affected boundary and controls, analyze impact, then route for the required approval",
          "next": "identity",
          "outcome": "The change receives a decision based on its effect on risk and authorization assumptions.",
          "verdict": "best",
          "explain": "Impact analysis establishes what evidence and approval level are needed before the change proceeds."
        }
      ]
    },
    "identity": {
      "prompt": "Release notes show the identity upgrade changes privileged account lifecycle behavior. How should the team classify it?",
      "choices": [
        {
          "label": "Keep the routine label because the vendor supplies the release and no incident is known",
          "outcome": "The team relies on ownership and lack of observed harm instead of impact evidence.",
          "verdict": "avoid",
          "explain": "Vendor origin and no reported incident do not establish that assessed workflows remain unchanged."
        },
        {
          "label": "Treat it as significant until analysis determines affected controls, evidence updates and any reassessment or authorizer review",
          "outcome": "The approval path follows the changed security behavior and its evidence impact.",
          "verdict": "best",
          "explain": "A changed privileged workflow can alter control operation and the basis of authorization."
        }
      ]
    }
  },
  "title": "Route a change for impact review"
}
```

:::warning Common pitfalls
- Implementing partner connections and upgrades without impact analysis.
- Calling boundary changing changes minor under schedule pressure.
- Emergency paths that never receive retrospective analysis.
- Baselines and summaries left describing the pre change system.
- No drift detection between approved change and live configuration.
:::

:::exam-lens Exam focus
- Analyze security impact before implementing changes.
- Categorize changes by effect on boundary, controls and risk.
- Route significant changes to reassessment or authorizer review.
- Keep baselines, summaries and evidence updated with changes.
:::

## Summary

- Change management protects the facts authorization rests on.
- Impact analysis precedes implementation and approval routing.
- Categorization separates minor, significant and emergency paths.
- Significant changes trigger reassessment or authorizer review.
- Drift detection catches unauthorized divergence.
