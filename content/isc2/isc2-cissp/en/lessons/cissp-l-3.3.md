---
id: cissp-l-3.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.3]
lang: en
title: "Select controls based on systems security requirements"
summary: "From requirements to controls: baselines, evaluation criteria, certification and authorization."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/upd1/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-11-23
    expect: ["control baselines"]
  - url: https://csrc.nist.gov/glossary/term/common_criteria
    title: "Common Criteria (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["common criteria"]
  - url: https://csrc.nist.gov/glossary/term/authorization_to_operate
    title: "Authorization to operate (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["authorization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital group is buying a new patient records platform and a set of medical device gateways. The procurement team has two proposals. One vendor offers a product with a certificate from an independent evaluation. The other says its product is "bank-grade" and cites internal tests. The hospital has to meet health privacy law, and its risk assessment sets high impact for confidentiality and availability. The security architect must select controls based on the system's requirements, decide how much assurance is needed, and know how internal approval to operate (authorization) relates to external product evaluation.
:::

## What you need to know

### From requirements to controls

Control selection runs in a repeatable sequence.

1. **Categorize** the system by impact on confidentiality, integrity and availability.
2. **Select a baseline** set of controls suited to the category from a catalogue.
3. **Tailor** the baseline to the environment, with documented reasons.
4. **Implement** the controls, in the system itself or inherited from a platform.
5. **Assess** whether they work as intended.
6. **Authorize** operation based on the residual risk.
7. **Monitor** continuously.

This is the flow of the NIST Risk Management Framework (SP 800-37), with control catalogue SP 800-53 and assessment procedures SP 800-53A. ISO/IEC 27001 has its own cycle with Annex A controls and a statement of applicability.

### Control families

SP 800-53 groups controls in families such as access control, audit and accountability, configuration management, contingency planning, identification and authentication, incident response, maintenance, media protection, physical protection, risk assessment, system and communications protection, system integrity and supply chain risk management. Baselines (low, moderate, high) bundle controls according to impact.

### Types of controls and their combination

Select a mix. Preventive controls stop events, detective ones find them, corrective ones fix them and recovery ones restore service. Administrative, technical and physical controls complement each other. Compensating controls fill gaps. Common controls provided by the organization (such as a central directory) are inherited by many systems, which reduces cost and inconsistency.

### Cost and benefit

Select controls whose cost is justified by the risk reduction. Consider acquisition and operating costs, staffing, performance effect and user burden. Use the risk assessment to defend the choice.

### Assurance and evaluation

Assurance is the confidence that controls work. It can come from design, testing, independent review and operational evidence. Product evaluation schemes provide third-party assurance.

| Scheme | Notes |
|---|---|
| TCSEC (Orange Book) | Early US evaluation criteria, with divisions D, C, B, A, centered on confidentiality |
| ITSEC | European criteria that separated functionality and assurance |
| Common Criteria (ISO/IEC 15408) | International standard. Products are evaluated against a protection profile (PP) or security target (ST). Results use evaluation assurance levels EAL1 to EAL7 |

An EAL expresses depth of evaluation rigor, not how strong the product is. A higher EAL means more rigorous testing and documentation. A product with a lower EAL may still be adequate for a lower-risk use. The target of evaluation (TOE) is the product or component under review. A protection profile states requirements for a class of products, and a security target is the vendor's specific claim.

### Certification and accreditation, now authorization

Older terms: **certification** is the technical evaluation of a system against requirements, and **accreditation** is management's formal decision to accept the risk and let it operate. NIST now speaks of assessment and **authorization to operate (ATO)**, granted by an authorizing official. Both concepts appear in exam questions. Note that product evaluation (Common Criteria) differs from system authorization: a certified product still has to be configured and approved inside your environment.

### Other sources of assurance

SOC reports, ISO/IEC 27001 certification of the supplier, FIPS 140 validation for cryptographic modules, penetration tests and code reviews. Each has a defined scope, and you must check that it covers the product you use.

### Operational constraints

Controls must work with the system's purpose. Medical devices often cannot take agents or frequent patches, so network segmentation and monitoring replace host controls. Legacy systems may need compensating controls.

## How it works in practice

### Selecting controls for the records platform

1. **Categorize**: confidentiality high, integrity high, availability high, therefore overall high.
2. **Baseline**: select the high baseline from the chosen catalogue.
3. **Tailor**: remove controls that do not apply (for example, those for classified systems), add health privacy specifics such as detailed access audit for each patient record view, and set out inheritance from the hospital's identity service and data center.
4. **Document** in a system security plan.

An excerpt of the control mapping:

| Requirement | Control family | Implementation | Provided by |
|---|---|---|---|
| Only treating staff may read a record | Access control | Role plus relationship check, break-glass with review | Application and hospital identity service |
| Every access is logged | Audit and accountability | Immutable audit log, 7-year retention | Application, central logging service |
| Service survives site loss | Contingency planning | Active-active across two sites, RTO 1 h, RPO 5 min | Vendor and hospital data center |
| Strong crypto | System and communications protection | Validated cryptographic modules, TLS | Vendor |
| Patches applied within defined window | System integrity | Monthly cycle, emergency path | Hospital operations |

### Comparing the two vendors

The evaluated product comes with a security target that says what was tested. The team reads the target to verify the evaluated configuration matches what they will deploy. The other vendor's "bank-grade" claim has no independent evidence, so the team requests a third-party assessment and test access, and scores both proposals on the same requirements.

```
Vendor A: Common Criteria EAL4 for the core platform, security target
          covers authentication and audit modules; encryption module
          has FIPS validation; supply chain attestation provided.
Vendor B: Internal test summary, no scope document, no third-party review.
Decision: A preferred; confirm evaluated configuration is deployable;
          require B to supply independent evidence before reconsideration.
```

### Authorization

After implementation, an independent assessor tests controls, and a report lists findings. The authorizing official (a senior business executive) reviews residual risk and signs an ATO, with a plan of action and milestones (POA&M) to fix open items. Continuous monitoring keeps the picture current.

:::predict Evidence: A vendor certificate covers a platform’s core service, but the hospital plans a different identity integration and storage configuration. What evidence must the team compare before selecting controls?
Compare the certificate’s evaluation scope and assumptions with the hospital’s planned identity integration, storage, and operating conditions. Request evidence for those components, then map applicable baseline controls to the actual deployment and test role mapping, removal, and audit attribution. The platform certificate does not establish that local integrations meet the hospital’s requirements.
:::

### Worked example: Applying the decision

Read the certificate scope and security target, then compare the evaluated configuration with the proposed deployment. Identify which components, interfaces, assumptions, and operational conditions were included. A certificate supports a defined evaluation claim. It does not show that the hospital’s identity integration, storage, or inherited controls are effective. Categorize the hospital system by impact, select a suitable control baseline, and tailor it with documented reasons. Map each requirement to an implementation and name whether the vendor or hospital provides it. For the identity integration, request configuration evidence and test role mapping, account removal, and audit attribution. For storage, verify the approved encryption and recovery arrangements. Assess the implemented controls and document findings before the authorizing official reviews residual risk. If a required control is absent, decide whether to change the design, add a compensating control, or reject the proposal. The decision record should state scope, evidence, owners, unresolved findings, and monitoring duties. Comparing both vendors against the same requirements prevents a marketing claim or evaluation level from replacing a system specific risk decision.



```oca-lab
{
  "id": "cissp-branch-3-3-md",
  "type": "branch",
  "title": "Match assurance scope to deployment",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A product certificate covers the core platform, but not the hospital identity integration. What should procurement request?",
      "choices": [
        {
          "label": "Treat the certificate as proof that the whole deployment meets requirements.",
          "verdict": "avoid",
          "outcome": "The hospital integration and storage controls remain outside the certificate evidence.",
          "explain": "A certificate supports only its stated evaluation scope and assumptions."
        },
        {
          "label": "Compare the evaluated scope with the planned configuration and gather integration evidence.",
          "verdict": "best",
          "outcome": "Procurement obtains evidence for the planned identity and storage configuration.",
          "explain": "Compare local components with requirements instead of extending the platform claim.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A control test finds missing audit attribution. What is the next decision?",
      "choices": [
        {
          "label": "Close the finding because other functional tests passed.",
          "verdict": "avoid",
          "outcome": "The regulated change remains unattributed even though general functions pass.",
          "explain": "Functional success does not satisfy the missing audit requirement."
        },
        {
          "label": "Record the finding and resolve it or obtain a documented risk decision before approval.",
          "verdict": "best",
          "outcome": "Approval waits for corrected attribution or a documented authorized risk decision.",
          "explain": "The finding stays open until a specific control result or approved exception is recorded."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing controls from a product catalog.** Start from requirements and risk.
- **Reading a Common Criteria certificate as a guarantee of security in your setup.** It applies to a specific configuration and target.
- **Confusing EAL with strength.** It measures rigor of evaluation.
- **Copying a baseline without tailoring.** You pay for irrelevant controls and miss specific ones.
- **Skipping authorization.** Operation without a formal risk decision leaves no accountable owner.
- **Ignoring inherited controls.** Inheritance saves effort but must be documented and verified.
:::

:::exam-lens Exam focus
- Follow the sequence categorize, select, tailor, implement, assess, authorize, monitor.
- Explain Common Criteria terms: TOE, protection profile, security target, EAL.
- Differentiate certification (technical evaluation) from accreditation or authorization (management acceptance).
- Select controls using impact levels, cost-benefit and operational constraints.
- Recognize FIPS 140 validation as a cryptographic module assurance, not a system assurance.
:::

## Summary

- Select controls from requirements and impact, then tailor to context.
- Use catalogues such as SP 800-53 and ISO/IEC 27002 to avoid starting from zero.
- Common Criteria offers independent product assurance through EAL levels, protection profiles and security targets.
- Certification is technical evaluation. Accreditation or authorization is management risk acceptance.
- Inherited and compensating controls reduce cost and cover constraints.
- Keep evidence and monitor continuously after authorization.
