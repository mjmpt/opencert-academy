---
id: cgrc-l-1.3
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-1.3]
lang: en
title: "Compliance frameworks and regulations: choosing what applies"
summary: "Applicability analysis precedes control selection and spending. Legal, contractual and voluntary duties have different consequences. Crosswalks support reuse but do not prove equivalence. Documented exclusions protect against scope creep and audit questions. Regulatory change needs early impact assessment."
origin: ai-draft
sources:
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["cybersecurity framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A medical software firm sells to hospitals, insurers and a federal agency. The team lists obligations from memory: health privacy rules, payment card rules, a federal control catalog and two customer contracts. Nobody has confirmed which clauses apply to which product, and one contract demands a control the product cannot meet. Sales wants a single compliance badge for all offerings. The compliance lead needs an applicability analysis that separates binding duties from voluntary standards and contract promises.
:::

## What you need to know

### Applicability comes before effort

Compliance starts by identifying which laws, regulations, contract clauses and standards apply to each system and data type. Jurisdiction, sector, data content and customer type all shape the answer. A hospital customer flow can trigger health obligations that a retail flow does not. Payment card data triggers card scheme rules through acquiring relationships. Federal information triggers the catalog and assessment regime in the contract. CGRC work documents the applicability decision before selecting controls, because effort spent on the wrong regime wastes budget and still leaves gaps.

Sources of obligation have different force. Laws and regulations carry legal penalties. Contract clauses carry commercial and termination consequences. Voluntary frameworks such as NIST publications or CIS Controls guide good practice unless adopted by law or contract. Exam scenarios test that hierarchy. Adopting a respected framework does not satisfy a specific legal duty by itself, and meeting a legal minimum may still breach a stricter contract. Map each obligation to its source and keep the source cited in your register.

### Mapping frameworks without false equivalence

Crosswalks between frameworks help reuse work, but mappings are rarely one to one. NIST warns that crosswalk tables give a general indication of coverage and should not be read as proven equivalency. A control in one catalog may split across two controls in another, cover a narrower scope or assume different evidence. CGRC professionals map at the requirement level, note partial coverage and test the delta. The goal is efficient reuse with honest gaps, not a marketing claim of equivalence.

Framework selection should follow the obligation and the audience. A federal system usually starts from SP 800-53 controls and SP 800-53B baselines. A commercial product may use the NIST Cybersecurity Framework for communication and CIS Controls for prioritized implementation, while still meeting sector law. ISO/IEC 27001 supports a management system approach where customers expect it. State why the framework was chosen, tailor it and record deviations. Exam answers that pick a fashionable framework instead of the required one fail the applicability test.

### Regulatory change management

Obligations change through new rules, revised standards, contract amendments and regulator guidance. A register with review triggers beats an annual scramble. Track publication dates, comment periods and effective dates, then assess impact on controls and evidence. Early analysis spreads cost and avoids emergency redesigns. When a scenario offers a new rule with a future effective date, the correct move is impact assessment and planning now, not waiting for enforcement.

Applicability analysis also protects the organization from over collection of duties. Teams sometimes chase every rule they have heard of, starving the duties that actually bind them. Documented exclusions with reasons are valuable evidence. If a rule does not apply because data type or jurisdiction is absent, record that basis and review it when scope changes. Auditors respect reasoned exclusions. They penalize unexamined assumptions.

### Applicability first, effort second

The medical software firm in this scenario does not have a control problem yet. It has an applicability problem. Health privacy duties, payment rules, a federal catalog and customer contracts attach to different flows, products and data types. A single compliance badge promises more than any one product can deliver and hides the contract clause the product cannot meet. The compliance lead must attach each obligation to the flow it governs before anyone estimates effort.

Force ranking prevents a common error: treating all obligations as equal because all are written down. Law and regulation carry penalties and orders. Contract clauses carry termination and damages. Standards adopted by contract carry audit consequences. Voluntary frameworks carry guidance value until someone adopts them. When duties conflict or exceed capacity, the ranking tells you which promise to renegotiate and which duty cannot be traded away.

Crosswalks deserve suspicion. Mapping a health privacy requirement to a catalog control shows overlap, not equivalence, and partial coverage is the normal case. Mature applicability registers mark full, partial or no coverage per mapping and attach delta tests for the gaps. Sales language that collapses those marks into one badge creates breach exposure. The exam tests this with stems that offer a neat crosswalk as proof. Choose the answer that surfaces deltas.

Objective 1.3 decision pattern: derive applicability from data type, sector, jurisdiction and contract before spending effort, then rank duties by legal, contractual and voluntary force. Crosswalks show overlap, never equivalence, so mark partial coverage and test the deltas. Privacy and security requirements get stated together with trade offs named, because encryption alone never answers purpose, minimization or retention questions. Version the applicability record and list its change triggers on the cover.

## How it works in practice

Build the applicability register for the three customer types.

1. List each product flow with data types, jurisdictions and customer types.
2. Record each obligation with its source, force and effective date.
3. Map obligations to control objectives and mark full, partial or no coverage.
4. Resolve the impossible contract clause through negotiation, redesign or documented risk decision.
5. Set review triggers for rule changes, new customers and new data types.

```text
APPLICABILITY REGISTER (excerpt)
Flow A: Hospital patient portal
  Obligations: health privacy and security rules, state breach duties
  Force: Legal and regulatory
  Coverage: Privacy roles, access control, audit logging mapped
Flow B: Federal case system
  Obligations: SP 800-53 controls, SP 800-53B baseline, contract clauses
  Force: Contractual adoption of federal catalog
  Coverage: Baseline selected, tailoring record opened
Flow C: Retail analytics
  Obligations: Payment card rules only if card data present
  Decision: No card data confirmed, exclusion recorded with review trigger
```

Build the register flow by flow. For each product flow record data types, jurisdictions and customer types, then attach obligations with source, force and effective date. Map to control objectives with honest coverage marks, and take the impossible clause to negotiation, redesign or a documented risk decision before signature. The register then supports product decisions instead of marketing claims.

### Comparison

| Obligation source | Consequence | Example |
| --- | --- | --- |
| Law or regulation | Legal penalties and orders | Health privacy duties |
| Contract clause | Termination, damages, lost business | Customer encryption deadline |
| Adopted standard | Audit and certification consequences | Control catalog in a federal contract |
| Voluntary framework | Guidance until adopted | Framework used for communication |

Living triggers close the lesson. A rule change during its transition window, a new federal customer, or a new data type each reopens applicability for affected flows. Version the determination and list those triggers on its cover. An applicability register without triggers ages into the same false badge the scenario started with, however accurate it was on the day it was written.

:::warning Common pitfalls
- Claiming one badge covers every product and customer type. Applicability is per flow and data type.
- Treating a framework crosswalk as proof of equivalence. Map deltas and test them.
- Ignoring contract clauses because the law is satisfied. Stricter breach of contract still matters.
- Skipping documented exclusions. Reasoned non applicability is evidence.
- Waiting until a rule takes effect to assess impact. Plan during the transition window.
:::

:::exam-lens Exam focus
- Determine applicability by jurisdiction, sector, data type and contract before selecting controls.
- Rank obligations by legal, contractual and voluntary force.
- Use crosswalks cautiously and surface partial coverage gaps.
- Track regulatory change with effective dates and impact reviews.
:::

## Summary

- Applicability analysis precedes control selection and spending.
- Legal, contractual and voluntary duties have different consequences.
- Crosswalks support reuse but do not prove equivalence.
- Documented exclusions protect against scope creep and audit questions.
- Regulatory change needs early impact assessment.

:::predict A product serves hospitals, insurers and a federal buyer. Contract clauses differ and the team has not verified which legal or contractual duties apply to each offering. What is the correct first decision?
Build an applicability register from verified legal, regulatory and contractual obligations for each product and customer context, then map applicable duties to controls.
:::
