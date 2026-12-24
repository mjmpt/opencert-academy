---
id: pmp-l-bus-2
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-bus-2]
lang: en
title: "Plan and manage compliance: requirements and categories"
summary: "Confirm compliance requirements, classify them, and identify threats to compliance early."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A food manufacturer installs a new packaging line subject to food safety law, labelling rules, machinery safety standards, employment obligations for agency staff, and a retailer audit code stricter than the law in places. The project plan treats compliance as a final inspection. Machinery arrives without conformity documentation in the required language. Agency staffing models breach working time rules on night shifts. The retailer audit fails on traceability records the design never planned to produce. The project manager must confirm every compliance requirement, classify categories, and find threats while design choices are still open.
:::

## Compliance requirements, AI and sustainability

### Compliance requirements are confirmed per obligation source

**Compliance requirements are confirmed per obligation source**: Planning compliance starts by confirming each requirement from its authoritative source: legislation, regulation, standards, contracts, and customer codes. The packaging project lists food safety hygiene rules, labelling and allergen disclosure law, machinery conformity requirements, working time limits for agency staff, and the retailer audit code as separate obligations with owners. Confirmation means reading the current text or engaging the accountable specialist, not relying on the last project memory. Each requirement records where it bites in the project life cycle: design choices, procurement specifications, installation evidence, or operating procedures. Requirements confirmed this way enter plans as work, while assumed compliance enters as audit findings.

Judge confirmation by whether each obligation traces to a current source text with a named owner and life cycle point.

### Classification separates legal, regulatory, contractual, and voluntary

**Classification separates legal, regulatory, contractual, and voluntary**: Classifying compliance categories clarifies consequence and flexibility. Legal requirements carry statutory penalties and sometimes personal liability. Regulatory requirements carry licence and operating consequences. Contractual requirements carry commercial remedies with customers. Voluntary standards carry market access effects, such as retailer codes that function as licence to trade. The packaging line treats the retailer code as voluntary decoration until the audit failure shows it governing revenue. Classification also groups requirements by evidence type and review cadence, letting the compliance plan assign specialists efficiently. Misclassification is expensive in both directions: treating law as guidance invites prosecution, while treating guidance as law burns budget defending nothing.

Judge classification by whether consequence and evidence type are stated per category, with the retailer code correctly weighted.

### Threats to compliance are identified per requirement

**Threats to compliance are identified per requirement**: For each requirement the plan asks what could cause breach: design omission, supplier documentation gaps, staffing models, schedule pressure shortcuts, or evidence filed in unusable form. The machinery language failure traces to procurement specification omitting documentation language. The working time breach traces to shift design approved without labour review. The traceability failure traces to design never producing the records the audit code demands. Threat identification per requirement converts compliance from a checklist checked at the end into risks managed during design. Each threat gets a preventive action and an owner, mirroring risk practice because compliance failures follow the same anatomy as other project risks.

Judge threat analysis by whether each requirement lists breach causes with preventive actions and owners.

### Compliance approach is decided explicitly per category

**Compliance approach is decided explicitly per category**: Determine the necessary approach and actions to address compliance needs, category by category. Legal obligations get design in controls and evidence production built into work packages. Regulatory obligations get authority engagement and inspection readiness. Contractual obligations get contract clause alignment and customer audit preparation. Voluntary codes get adoption decisions with revenue consequences stated. The packaging line assigns a food safety specialist to design reviews, a labour advisor to shift pattern approval, and a documentation clause to the machinery purchase. Explicit approaches replace the fatal assumption that compliance attends itself when earnest people try hard.

Judge approach decisions by whether each category carries actions, owners, and timing in the plan.


## Mapping regulatory and ethical obligations

Build the compliance register for the packaging line: requirements, categories, threats, and approaches.

1. Confirm each obligation from its source text with an accountable specialist owner.
2. Classify every requirement by legal, regulatory, contractual, or voluntary consequence and evidence type.
3. Map each requirement to its life cycle point where design or procurement must act.
4. List breach threats per requirement with preventive actions and owners.
5. Assign category approaches: design controls, authority engagement, contract alignment, adoption decisions.
6. Review the register at design gates and update threats as suppliers and staffing models firm up.

```text
compliance register (extract)
food safety hygiene: legal, design review by specialist, threat late equipment cleanability
labelling and allergens: legal, artwork approval gate, threat retailer artwork later than approval
machinery conformity: regulatory, documentation language in purchase clause
agency working time: legal, shift pattern approval by labour advisor
retailer audit code: contractual in effect, traceability records designed into line
```

The register treats the retailer code at its true weight. Functioning as a licence to trade, it receives design action rather than audit week improvisation. Each threat names the mechanism, such as purchase clauses omitting documentation language, which makes prevention a procurement edit instead of a training slogan. Classification by consequence lets the team spend specialist effort where penalties and revenue actually concentrate.

| Category | Example | Consequence |
|---|---|---|
| Legal | Working time rules | Statutory penalties |
| Regulatory | Machinery conformity | Cannot operate compliantly |
| Contractual in effect | Retailer audit code | Revenue and listing loss |

## Where project plans break down

- **Compliance as final inspection.** Design omissions discovered at audit cost redesign instead of review time.
- **Memory based requirements.** Last project assumptions miss current texts and new obligations.
- **Misclassifying the retailer code.** Voluntary on paper, existential in revenue, planned as decoration.
- **Threats unnamed.** Generic awareness succeeds no specialist action at the exact failure mechanism.
- **One approach for all.** Legal, regulatory, and commercial obligations need different controls and evidence.

```oca-lab
{
  "id": "pmp-l-bus-2-compliance-audit",
  "type": "branch",
  "title": "Triage AI and sustainability compliance obligations",
  "prompt": "Respond to emerging regulatory and ethical requirements inside project delivery.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "cp1",
  "nodes": {
    "cp1": {
      "prompt": "A team plans to train an internal AI assistant on customer support transcripts that include personal data. What must happen before training begins?",
      "choices": [
        {
          "label": "Engage privacy/legal leads to assess consent, data minimization, and bias guardrails",
          "verdict": "best",
          "outcome": "Responsible AI compliance",
          "explain": "Address privacy, regulatory obligations, and ethical AI safeguards proactively before processing data."
        },
        {
          "label": "Proceed immediately and ask legal to review after pilot launch",
          "verdict": "avoid",
          "outcome": "Severe regulatory exposure",
          "explain": "Retroactive compliance cannot undo unlawful data processing or reputational harm."
        }
      ]
    }
  }
}
```

:::predict An engineering lead proposes using a generative AI summarization tool on confidential client contracts to speed up review sprints. What compliance step must precede pilot use?
Consult legal, privacy, and security leads to verify contract terms, data residency, model retention policies, human-in-the-loop review requirements, and bias monitoring obligations before processing any client data.
:::

:::warning Embed sustainability and compliance into acceptance criteria
Treating regulatory, ethical AI, and environmental sustainability obligations as final-week audits guarantees expensive rework. Translate every mandatory standard into testable requirements inside the WBS or product backlog Definition of Done from day one.
:::

### Tracking AI, privacy, and sustainability obligations together

Under the July 2026 exam outline, compliance reaches beyond classic safety permits into **responsible AI use, data residency, accessibility, and environmental sustainability targets**. Map each obligation to a concrete owner, verification method, and due date inside the compliance register. Treat ethical AI reviews (bias testing, human oversight, transparency notices) as scheduled project work with budgeted effort rather than unpaid side reviews.


:::exam-lens What the July 2026 ECO tests
- Confirm requirements from current source texts with specialist owners.
- Classify by consequence and evidence type, weighting codes by real effect.
- Identify breach threats per requirement with preventive actions.
- Decide an explicit approach per category, timed into the life cycle.
:::


### Turn the register into design and procurement checks

For the packaging line, the project manager should not declare a specific hygiene, labeling, machinery, or labor rule applicable from memory. The compliance owner first confirms the jurisdiction, product, equipment, contract, and customer context with qualified counsel or the designated specialist. The register records the source title and version, access date, relevant section, applicability decision, evidence needed, and person who confirmed it. If applicability is unresolved, the status is “confirmation required,” with an owner and due date. A retailer code may be contractually binding for this customer even if it is not legislation. The contract owner checks the signed agreement instead of assigning a universal legal category.

Once confirmed, translate the obligation into a requirement that can be inspected. A cleanability requirement may become a design review checklist and supplier evidence request. A label approval requirement may become a controlled artwork hold point. Traceability may become a test that follows a lot through receipt, production, rework, and dispatch. Each item has a requirement ID, prevention action, verification method, acceptance authority, due date, and evidence location. The project controls lead checks that procurement specifications and work packages refer to the same requirement ID, so a supplier response can be traced to the design decision it supports.

At each design gate, review new supplier documents, process changes, and unresolved applicability questions. A change to a component or production route can invalidate earlier evidence. The owner marks the affected requirement for reassessment and records the reason. Keep an audit trail of who made the applicability decision and which source they used. That makes the register reviewable without pretending that project management has settled a legal interpretation.

All packaging examples and obligation categories in this lesson are illustrative. No jurisdiction, statute, standard clause, required warning, or regulatory approval is confirmed. Legal consequences and classifications must be checked against current authoritative sources by qualified people for the actual project.

## Source note

PMI’s [PMP exam update page](https://www.pmi.org/certifications/project-management-pmp/new-exam) provides exam-version context for the register exercise. Verify applicable legal, regulatory, contractual, and customer requirements against current authoritative sources before accepting a design.
