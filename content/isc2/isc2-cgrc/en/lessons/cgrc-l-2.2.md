---
id: cgrc-l-2.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-2.2]
lang: en
title: "Determining required security compliance: obligations by data and mission"
summary: "Required compliance follows applicability analysis, not marketing packages. Contracts can impose duties beyond legal minimums. Data type and location shape obligations per flow. Governance requirements belong in the register beside technical ones. Tailoring rationale makes the baseline auditable."
origin: ai-draft
sources:
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["baselines"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A payments startup serves merchants in three countries and stores card numbers through a processor. The founders ask for the cheapest compliance package that will satisfy investors. One merchant contract requires annual assessment evidence. A regulator inquiry asks about data residency. The processor contract limits card data handling. The startup must determine required compliance per flow, because a single cheap badge cannot satisfy different legal, contractual and scheme duties at once.
:::

## What you need to know

### Required compliance is derived, not chosen from a menu

Determination combines system description, categorization, applicable laws and regulations, contracts and organizational policy. Each source contributes requirements. The result is a tailored required baseline with rationale. Starting from the cheapest package reverses the logic and guarantees gaps. CGRC professionals document the derivation so leadership can see why each control is mandatory, contractual or discretionary.

Data location matters in cross border operations. Residency rules, transfer mechanisms and regulator access rights can dictate hosting regions and logging locations. Card data rules flow through processor and acquirer relationships even when the startup never stores full numbers. Map obligations to flows, not to company slogans. A flow without card data can sit outside card rules while a reporting flow with card data sits inside them.

### Contracts often exceed legal minimums

Customers and processors impose deadlines, assessment rights, notice periods and control specifics that law may not require. Breach of those promises carries commercial consequences even when no regulator acts. Required compliance therefore includes contract registers with owners and evidence duties. Sales commitments made without compliance review become emergency engineering work. Route new promises through the applicability process before signature.

Regulators also expect evidence of governance, not only technical settings. Policies, risk assessments, training records and incident processes frequently appear in findings. A determination that lists only technical controls misses half the obligation set. Build the register across governance, technical and operational requirement families, with source citations.

### Document the determination for audit and change

The determination artifact should state scope, categorization, obligation sources, selected baseline, tailoring decisions and review triggers. Assessors test against that artifact. Auditors sample its logic. When scope or law changes, update the determination before updating tickets. Version control prevents teams from working to different baselines during transitions.

Partial applicability needs care. A requirement may apply to one tenant, region or data class only. Record scoping at that granularity and enforce it in configuration and contracts. Broad statements such as all systems must meet all rules create impossible workloads and meaningless evidence. Precision is a compliance control in its own right.

### Derived duties, flow by flow

The payments startup wants the cheapest compliance badge that satisfies investors. That request reverses the required order. Required compliance is derived from flows, data types, regions, contracts and categorization, then baselines and evidence follow. A card flow under processor limits, a merchant contract requiring annual assessment and a residency inquiry from a regulator can impose three different duty sets on one young company. One badge cannot honestly cover all three.

Contracts deserve the same analytical respect as law. A merchant clause requiring annual assessment evidence binds the startup commercially even when no statute mentions it, and breaching it risks the revenue the compliance budget was meant to protect. Sales promises signed before derivation become engineering obligations discovered too late. The derivation register, with force and effective dates per flow, is the document that prevents those surprises.

Processors and platforms complicate derivation without removing it. Card data handled by a processor still drives duties for the flows that send, store tokens or receive settlement files. Inheritance can supply evidence for processor operated parts, while the startup retains duties for its own configuration, access and monitoring. Flow by flow derivation keeps those splits visible instead of letting a vendor logo answer every question.

Change triggers protect the derivation from aging. New merchant countries, new data residency rules, a processor change or a contract renewal each reopen affected flows. Version the determination, list its triggers on the cover, and review the register when a trigger fires. Auditors trust a derivation they can reperform. They distrust a badge slide with no derivation behind it.

Objective 2.2 decision pattern: required compliance is derived per flow from scope, categorization, law and contract, never selected from a preferred badge or vendor tier. Contracts that exceed legal minimums bind commercially and belong in the obligation register with force and effective dates. Tailoring adjusts parameters and adds overlays with rationale and owners, while removing required controls becomes documented risk acceptance at the proper authority. Version the determination and review it on change triggers.

## How it works in practice

Derive required compliance for each startup flow.

1. Inventory flows with data types, regions, processors and customer contracts.
2. Attach obligation sources with force and effective dates per flow.
3. Select the baseline per flow and record tailoring rationale.
4. Flag sales promises that exceed feasible delivery and renegotiate before signature.
5. Publish the determination under version control with review triggers.

```text
REQUIRED COMPLIANCE DETERMINATION (excerpt)
Flow: Merchant checkout via processor tokenization
  Data: Token plus truncated card reference, no full PAN stored
  Sources: Processor contract, card scheme duties via acquirer, privacy law
  Baseline: Contract controls plus organizational baseline for web platform
Flow: Support analytics export
  Data: Aggregated transaction statistics, region EU
  Sources: Privacy obligations, merchant contract reporting clause
  Exclusion: Card scheme technical controls, no card data in flow
Review triggers: New region, new data class, contract amendment
```

Derive required compliance per flow using the steps. Inventory data types, regions, processors and contracts, attach obligation sources with force and dates, select baselines with tailoring rationale, and flag sales promises that exceed feasible delivery before signature. Publish the determination under version control. The table in this lesson maps each input to the artifact it produces, which is the audit trail an assessor will request.

### Comparison

| Input | Determines | Artifact |
| --- | --- | --- |
| System description | Scope and flows | Boundary and flow register |
| Categorization | Baseline depth | Impact worksheet |
| Law and contract | Mandatory duties | Obligation register |
| Policy | Organizational minimums | Baseline tailoring record |

Watch for the menu trap in exam stems. Options that start from a preferred badge, a vendor tier or the cheapest package invert the professional sequence. Strong answers derive duties from scope, category, law and contract, then rank mandatory, contractual and discretionary requirements. If an option protects investment optics instead of deriving flow duties, it is describing the startup founders request, not the CGRC answer.


### Case review and decision evidence

The evidence should be separated by authority and scope. The processor contract governs permitted handling and evidence exchange, while the merchant clause creates a separate assessment commitment. The regulator inquiry is a trigger to establish which residency rule applies to which records; it is not itself proof that every workload must move. A reasonable competing explanation is that the processor already covers the startup, so a separate analysis adds cost without value. That conclusion fails because processor evidence cannot demonstrate the startup's own access, configuration, merchant commitments or regional transfer decisions. Another tempting explanation is that the investor's preferred badge resolves all three concerns. It cannot establish legal applicability or override signed terms. The analyst should map each data flow, identify its owner and region, then record the governing source and required evidence. Where the source is uncertain, the entry should remain an open applicability question with an owner and due date, not be converted into a confident claim. This lets leadership fund real obligations while avoiding unsupported scope expansion.

:::predict The inquiry names the EU support analytics export, which contains aggregated transaction statistics and no card data; a merchant contract separately requires annual assessment evidence for checkout. Should the team apply the processor's card controls to every flow?
No. Keep the card-related scope on the checkout flow, confirm privacy and residency duties for the EU export, and record the merchant assessment clause against its covered service. The evidence supports different scopes. Document the reasoning and unresolved legal applicability for review.
:::

:::warning Common pitfalls
- Starting from the cheapest badge and hoping obligations fit. Derive duties first.
- Missing contractual duties that exceed legal minimums.
- Applying one baseline to every flow regardless of data and region.
- Forgetting governance and operational requirements beside technical controls.
- Letting sales sign control promises that engineering has never assessed.
:::

:::exam-lens Exam focus
- Derive required compliance from scope, category, law and contract.
- Separate mandatory, contractual and discretionary requirements.
- Scope obligations per flow, data type and region with rationale.
- Version the determination and review it on change triggers.
:::

## Summary

- Required compliance follows applicability analysis, not marketing packages.
- Contracts can impose duties beyond legal minimums.
- Data type and location shape obligations per flow.
- Governance requirements belong in the register beside technical ones.
- Tailoring rationale makes the baseline auditable.
