---
id: sx-l-1.2
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-1.2]
lang: en
title: "Turn enterprise risk into managed decisions"
summary: "Assess impact, compare risk with organizational tolerance, evaluate suppliers, and plan recovery around the confidentiality, integrity, and availability of services."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments"
    checked: 2026-12-19
    expect: ["risk assessment"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2026-12-19
    expect: ["Contingency Planning Guide"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "NIST SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management Practices"
    checked: 2026-12-19
    expect: ["supply chain risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional payment processor depends on a hosted identity service and two data providers. One provider reports a prolonged outage, and the processor cannot reconcile settlement records for several clients. The risk manager must advise leaders whether to invoke recovery procedures, how to prioritize affected data, and what assurance to require before relying on the provider again.
:::

## What you need to know

### Risk is a decision about uncertainty and impact

Risk work starts with a defined objective and scope. A team identifies a concern, the assets and services it could affect, the conditions that make the event plausible, and the consequences to the organization. Assessment then helps leadership choose whether to reduce, share, accept, or avoid the risk. An assessment is a decision aid. It is not a forecast that an event will occur on a specific date.

Impact analysis describes what a service interruption, disclosure, or unauthorized change would mean to the organization. Consider financial loss, safety, legal duties, customer commitments, reputation, and downstream dependencies. Extreme but plausible cases help test whether a plan covers more than routine failures. Avoid treating every imaginable event as equally likely. Record assumptions and use them consistently so decision makers can compare scenarios.

Qualitative analysis groups likelihood and impact into named categories such as low, moderate, and high. It is quick to explain, but teams must define the categories and apply them consistently. Quantitative analysis uses estimates such as expected loss, outage hours, or recovery cost. It can support investment choices when inputs are credible. A precise-looking calculation built from uncertain assumptions is not automatically more reliable than a clearly qualified qualitative assessment.

Risk appetite describes the amount and type of risk leadership is willing to pursue or retain. Tolerance turns that direction into boundaries for a service or activity. For example, leadership may accept a small delay in internal reporting but set a narrow recovery window for settlement processing. The team compares residual risk, meaning the risk left after planned controls, with those boundaries. A manager with authority can accept a documented exception. A technical team should not silently accept it by leaving a known gap open.

### Prioritize with context, not a single score

Severity helps sort work, but it does not determine the response alone. A risk can be urgent because the affected service is critical, data is sensitive, a dependency is shared by many teams, or a recovery deadline is near. Consider the strength of existing controls, the confidence in the evidence, and the time needed to remediate. State who owns the decision and when the team will reassess it.

A risk register should be useful at the point of decision. Each record can include the scenario, affected assets and data, impact, likelihood rationale, current safeguards, remaining exposure, treatment, owner, due date, and approval. Link evidence such as an impact analysis, provider assessment, test result, or incident record. A short set of actionable records is more useful than a large list with no owner or treatment.

Risk treatment options are distinct. **Mitigation** adds or improves safeguards. **Transfer or sharing** changes who bears part of a financial or operational consequence, often through contracts or insurance, but does not transfer every legal or reputational duty. **Acceptance** records a decision to retain a specified residual risk. **Avoidance** stops or changes the activity that creates the exposure. The organization should choose based on its objectives and obligations, not on whichever option is easiest to document.

### Assess third parties through the service relationship

Supplier risk includes the provider, its subcontractors, software or hardware dependencies, support model, and access to organizational information. Due diligence should be proportional to the service and data. Ask what the provider does, which regions and subprocessors are involved, how responsibilities are divided, how changes and incidents are communicated, and how the customer can retrieve data or exit the service.

Contract language can set requirements for access restrictions, incident notification, evidence, retention, deletion, continuity, and cooperation. A questionnaire or report is one evidence source, not a guarantee. Review its scope, date, service coverage, exceptions, and the provider's response to findings. Reassess after a material service change, ownership change, new subprocessor, incident, or evidence expiration. Record unresolved conditions and who can accept them.

### Plan for confidentiality, integrity, and availability

Confidentiality risk concerns whether information reaches an unauthorized person or system. Reduce exposure through data classification, least-privilege access, encryption appropriate to the system, monitoring, and clear response responsibilities. If sensitive data may have been disclosed, preserve relevant records, contain the exposure under the incident plan, involve privacy and legal roles, and follow applicable notification decisions. Do not promise that encryption alone prevents disclosure if an authorized endpoint or identity is compromised.

Integrity risk concerns unauthorized or accidental change and the ability to detect it. Change approvals, protected logs, independent reconciliation, and validation rules can help. A cryptographic hash can show that a file differs from a prior recorded digest, but a hash alone does not establish who changed it or whether the approved version was trustworthy. Use access controls and trustworthy records alongside integrity checks.

Availability risk concerns whether authorized users can access the service when needed. Business impact analysis identifies time-sensitive functions, dependencies, and acceptable disruption. Recovery objectives should reflect those needs and what the organization can fund and test. Backups are useful only if they are protected, retained appropriately, and restored in a test. A connected backup can be faster to reach but may share administrative or environmental risk with production. A disconnected or separately controlled copy can add resilience, with added handling and recovery work.

Continuity planning covers how to sustain critical work during a disruption. Disaster recovery focuses on restoring systems and data. Plans should identify roles, communication paths, dependencies, recovery steps, decision points, and criteria to return to normal operation. Exercises reveal whether staff can perform the plan and whether assumptions remain true. A successful backup job is not proof of recovery readiness.

## How it works in practice

The processor uses a decision record rather than a single severity score. The risk manager confirms that the provider outage is affecting settlement data, identifies the data owner and service owner, and checks whether the existing recovery window is still achievable.

1. Establish the affected business process, clients, systems, data classes, provider dependencies, and current evidence.
2. Compare the incident against the impact analysis. Escalate if the forecast interruption threatens a contractual or regulatory obligation.
3. Determine whether records can be restored or reconciled from a protected source. Verify the backup date, integrity evidence, access path, and recovery owner.
4. Invoke the approved continuity or recovery plan if its trigger is met. Keep the provider ticket, internal incident record, and client communication aligned.
5. After service returns, validate that records are complete and consistent before releasing downstream settlement work.
6. Update the risk register with the root cause provided by the vendor, the control gap, the selected treatment, the responsible owner, and a reassessment date.

A concise decision record might look like this:

```text
Service: Client settlement processing
Impact: Delayed settlement and reconciliation backlog
Current safeguards: Protected copy, alternate reconciliation procedure
Decision point: Recovery objective may be exceeded
Action: Invoke continuity plan and notify service owner
Evidence to verify: Restore test, record reconciliation, provider incident report
Residual risk owner: Payment operations director
Reassessment: After provider remediation evidence is reviewed
```

This process does not assume the provider's report is complete. It uses available evidence, applies the approved decision boundary, and assigns follow-up work. If the provider cannot supply adequate assurance, the organization may add compensating controls, limit the data shared, or plan a change in service.

## Comparison table

| Decision input | What it answers | Useful evidence | Common limitation |
|---|---|---|---|
| Qualitative assessment | How does this scenario compare with defined categories? | Consistent criteria and recorded rationale | Categories can hide disagreement if not defined |
| Quantitative estimate | What scale of loss or interruption is plausible? | Cost, time, and dependency estimates | Inputs can be uncertain or incomplete |
| Business impact analysis | Which work must continue and how soon? | Process owners, dependencies, recovery objectives | Becomes stale after major service changes |
| Supplier due diligence | What does the provider control and where are the gaps? | Contract, assessment evidence, incident and change terms | A report may omit a service or subprocessor |
| Backup and recovery test | Can the organization restore usable data and service? | Restore results and reconciliation evidence | A backup job alone does not prove recovery |

:::predict A merger review finds that 18 privileged accounts remain active although the source HR feed shows 11 departures; the directory connector reports a successful run. Is the connector status sufficient evidence that lifecycle control works?
No. The successful run proves only that the connector completed its job. Compare authoritative departure records with target account state, identify where reconciliation failed, assign an owner, and retain evidence of access removal. Check mapping, timing, exceptions, and downstream systems before deciding whether the cause is a stale feed, a provisioning rule, or a target application that does not honor the event.
:::

```oca-lab
{
  "id": "sx-securityx-12-identity-reconcile",
  "type": "branch",
  "title": "Reconcile identity lifecycle evidence",
  "start": "feed",
  "nodes": {
    "feed": {
      "prompt": "A connector reports success, but the HR feed lists 11 departures and 18 privileged accounts remain active. What should be checked first?",
      "choices": [
        {
          "label": "Treat all 18 as confirmed former employees and disable them without checking identity type or ownership.",
          "verdict": "avoid",
          "outcome": "Active staff could lose access.",
          "explain": "The count alone cannot identify account owners."
        },
        {
          "label": "Compare authoritative departure records with directory and application account state, then trace timing and exceptions by identity.",
          "verdict": "best",
          "outcome": "Ownership becomes traceable.",
          "explain": "One departure can affect several accounts.",
          "next": "follow"
        }
      ]
    },
    "follow": {
      "prompt": "The review finds seven accounts not explained by the departure list. What next?",
      "choices": [
        {
          "label": "Close the ticket because the connector returned success and wait for the monthly review.",
          "verdict": "avoid",
          "outcome": "Seven identities remain unchecked.",
          "explain": "Connector success covers a job, not every entitlement."
        },
        {
          "label": "Assign owners to verify those identities against employment and access records, preserve current state evidence, then remove confirmed unneeded grants through the approved workflow.",
          "verdict": "best",
          "outcome": "Seven exceptions enter review.",
          "explain": "Checking employment and access together distinguishes valid grants from stale ones."
        }
      ]
    }
  },
  "trademark": "Illustrative security administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Treating a risk score as approval. A score informs the decision, but an authorized owner accepts or treats the residual exposure.
- Giving false precision to uncertain estimates. Record assumptions, ranges, and confidence.
- Assuming a contract or insurance removes supplier risk. Operational, privacy, and reputation consequences may remain.
- Treating a backup as a recovery plan. Test restoration, access, reconciliation, and role assignments.
- Applying the same tolerance to every service. Tie recovery and exposure limits to business impact.
- Leaving risk records open without a next review. Name an owner, treatment, due date, and trigger for reassessment.
:::

:::exam-lens Exam focus
- Distinguish impact, likelihood, appetite, tolerance, and residual risk.
- Choose qualitative or quantitative analysis based on the decision and evidence available.
- Prioritize third-party exposure by service criticality, data access, dependencies, and assurance.
- Match confidentiality, integrity, and availability concerns to appropriate administrative controls.
- Select continuity, backup, or recovery actions based on tested objectives and documented authority.
:::

## Summary

- Risk assessment organizes uncertainty and impact so an authorized owner can decide what to do.
- Scores need context, documented assumptions, and an owner for residual risk.
- Supplier assurance is ongoing and should reflect the actual service relationship.
- Confidentiality, integrity, and availability need different evidence and safeguards.
- Recovery plans require tested restoration and reconciliation, not just successful backup jobs.
