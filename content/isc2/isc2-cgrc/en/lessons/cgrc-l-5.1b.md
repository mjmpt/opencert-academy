---
id: cgrc-l-5.1b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-5.1]
lang: en
title: "Assessment planning in detail: sampling, methods and evidence requests"
summary: "Sampling logic determines what conclusions are worth. Risk strata and randomness defeat favorable selection. Methods must match the assertion under test. Specific requests respect owner time and assessor needs. Sample handling protects sensitive personal data."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["assessing security and privacy controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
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
An assessor must evaluate quarterly access reviews across twelve months and four systems. The team offers the largest department as the sample. The assessor wants coverage across periods, privileged accounts and exceptions. Both sides need a sampling plan tied to risk and period claims. Without it, testing will either miss failures or burden staff with unrepresentative demands. The preparation meeting must agree methods before samples are drawn.
:::

## What you need to know

### Sampling follows the claim and the risk

Assessment conclusions cover a population: accounts, tickets, configurations or periods. Sampling plans state population, selection method, size rationale and handling of exceptions. Risk based selection oversamples privileged access, major changes and prior failures. Random elements protect against cherry picked favorable samples. Document the logic so findings and non findings carry defined assurance limits.

Sample size is not a ritual number. It grows with population variance, prior failures and impact. Small homogeneous populations may justify census testing. Heterogeneous populations across systems and periods need stratified selection. Exam answers should justify method from claim and risk rather than citing a fixed percentage.

### Examine, interview and test methods

NIST SP 800-53A assessment methods include examination of artifacts, interviews with role holders and tests of mechanisms or behaviors. Each method has strengths. Examination proves records exist. Interviews explain process and reveal workarounds. Tests demonstrate live behavior such as denied access or session termination. Strong assessments triangulate methods instead of relying on statements alone.

Method selection should target the assertion. Configuration claims need examination and testing. Review duties need examination plus interview about follow up actions. Incident capability needs exercise style testing where feasible. Document methods per requirement in the assessment plan so disputes about evidence type settle early.

### Evidence requests need discipline both ways

Evidence request lists should be specific: artifact, period, system and format. Owners need lead time matched to collection effort. Assessors should accept indexed operational exports instead of demanding bespoke binders. Change requests mid assessment need impact notes on schedule and scope. Professional request discipline speeds fieldwork and preserves relationships.

Logistics include secure transfer, retention of assessor copies and handling of sensitive samples. Personal data in samples needs minimization and protection. Agreements on handling protect both parties. Preparation covers those mechanics before sensitive evidence moves.

### Sampling plans tied to claims and risk

Access reviews across twelve months and four systems cannot be assessed by testing the largest department and generalizing cheerfully. The claim covers periods, systems, privileged accounts and exceptions, so the sample must stratify by those dimensions. Sampling design starts from populations: every review event, account type and exception path in the claimed scope. Risk and variance then justify sizes, with random elements preventing owners from steering selection toward favorable cases.

Methods triangulate because each proves different things. Examination shows records and configurations exist, although artifacts can be staged. Interviews reveal process understanding and workarounds, although self report carries bias. Testing shows live mechanism behavior, although only at a point in time. Mature plans assign methods per requirement based on assertion type, then cross check results. Interview only assessment of a testable technical claim is a planning weakness assessors name quickly.

Evidence requests need discipline in both directions. Specific requests with lead times and formats let owners produce genuine operational records. Vague requests invite binder building and resentment. Assessors, for their part, must protect samples in transit and storage, agree handling for sensitive material, and freeze populations so late changes do not quietly reshape the sample. Secure transfer and change handling belong in the plan, not in improvised email.

Size justification is where sampling plans earn credibility. History of failures, variance between quarters, impact of the control and population heterogeneity explain why a sample is large enough for its claim. Fixed numbers copied between systems regardless of risk signal ritual rather than reasoning. The plan should let a reader reperform the logic. That reperformance is what authorizers rely on when they accept sampling risk.

Objective 5.1 decision pattern: lock scope, criteria, methods, sampling logic and independence in a signed plan before fieldwork, with evidence access provisioned and readiness gaps recorded. Assessors conflicted by prior design or operation work get reassigned. Sampling follows populations, periods, privileged strata and risk, with sizes justified and random elements included so owners cannot steer selection. Match examine, interview and test methods to assertion types, and issue specific evidence requests with protection and change handling agreed.

Two traps recur in preparation stems. The first starts fieldwork with conflicting scope expectations between contract and system owner. The second assigns assessors to systems they designed or operated and calls the result independent. Answers that lock boundary, criteria, methods and sampling in a signed plan, resolve conflicts by reassignment and provision access before arrival prevent the expensive midfield discoveries.

## How it works in practice

Agree the sampling and methods plan for access reviews.

1. Define populations per system and quarter with privileged strata.
2. Justify sizes from variance, history and impact with random elements.
3. Assign examine, interview and test methods per requirement.
4. Issue specific evidence requests with lead times and formats.
5. Agree secure transfer, sample protection and change handling.

```text
SAMPLING AND METHODS PLAN (excerpt)
Population: Quarterly privileged access reviews, 4 quarters, 3 systems
Strata: Privileged accounts census, standard accounts sampled
Selection: Random 25 per quarter plus all exception cases
Methods: Examine review tickets, interview approvers, test removed access
Evidence format: Ticket system export with metadata fields
Handling: Secure portal transfer, samples redacted for unnecessary PII
Changes: Written amendment noting schedule impact
```

Agree the sampling and methods plan in preparation. Define populations per system and quarter with privileged strata, justify sizes from variance, history and impact with random selection, assign examine, interview and test methods per requirement, issue specific evidence requests, and agree protection and change handling. Record the reasoning in the plan so fieldwork disputes resolve by reference.

### Comparison

| Method | Best proves | Limit |
| --- | --- | --- |
| Examine | Records and configuration exist | Artifacts may be staged |
| Interview | Process understanding and workarounds | Self report bias |
| Test | Live mechanism behavior | Point in time result |

The methods table is a selection guide for exam stems. Records existence questions want examination. Workaround and understanding questions want interviews. Mechanism behavior questions want tests. Options that match method to assertion type while covering the claimed periods and strata are the defensible plans. Favorable sample offers from owners should be declined politely and documented.

:::warning Common pitfalls
- Letting owners choose only favorable samples.
- Using one fixed sample size regardless of risk and variance.
- Relying on interviews where live testing is feasible.
- Issuing vague evidence requests that invite binder building.
- Moving sensitive samples without agreed protection handling.
:::

:::exam-lens Exam focus
- Design samples from population, risk and period claims.
- Justify size and selection method in the plan.
- Triangulate examine, interview and test methods.
- Run disciplined, specific evidence requests with protection rules.
:::


### Document the sample logic before the first request

An assessor is testing twelve monthly reviews across four systems. The operations manager offers the largest department because its records are tidy. That is a useful source for understanding workflow, but it does not answer whether higher risk systems or other months operated consistently. Define the population first: review instances, in-scope systems, eligible accounts, exceptions and relevant months. Then stratify by system and risk, include privileged populations and known exception periods, and use a random element where selection is intended to support a broader conclusion. If a prior failure suggests a targeted sample, label it as targeted and avoid presenting it as statistically representative.

The method must fit the assertion. To establish that a reviewer completed an approval, examine workflow history and reviewer identity. To determine whether an account was actually disabled, inspect identity events and test current access through an authorized administrative procedure. An interview can explain why a ticket stalled, but it cannot prove the technical state. A test can establish current behavior, but it cannot by itself establish what happened in earlier months. Combining methods closes those gaps while keeping the conclusion within what the evidence supports.

Requests should be precise enough that owners can respond once. Name the control, population, date range, system, fields and acceptable secure transfer channel. For example, ask for a dated export of quarterly privileged-account review decisions for the listed systems, plus disposition evidence for rejected or stale accounts. Avoid asking for “all access evidence,” which produces irrelevant material and increases exposure of personal data. Explain the assessment purpose and restrict copies to authorized staff. If the owner cannot provide a requested source, record the reason, alternative source considered and effect on assurance.

Selection and handling notes are part of the workpaper. Record who generated each sample, the query or filters, selection method, substitutions and exclusions. A replacement should not quietly remove an exception because the first record is difficult to retrieve. If a sampled item is unavailable, investigate whether the gap itself indicates a retention or process issue, then follow the approved procedure for replacement and limitation reporting. This gives the reviewer enough detail to reproduce the path from population to conclusion.

:::predict An owner offers a clean sample from the largest department, while the claim covers four systems and includes privileged reviews throughout the year. How should the assessor proceed?
Define the population across all four systems and the full period, then select using documented risk strata and a random element where appropriate. Include privileged and exception cases because they affect risk. The largest department can inform workflow but cannot stand in for the whole population without a justified sampling rationale.
:::

## Summary

- Sampling logic determines what conclusions are worth.
- Risk strata and randomness defeat favorable selection.
- Methods must match the assertion under test.
- Specific requests respect owner time and assessor needs.
- Sample handling protects sensitive personal data.
