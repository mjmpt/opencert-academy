---
id: cgrc-l-3.1
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-3.1]
lang: en
title: "Baseline and inherited controls: leveraging shared services honestly"
summary: "Baselines set the floor that inheritance helps meet. Inherited evidence must match scope, version and date. Hybrid controls need explicit responsibility splits. Consumers still prove local configuration and use. Provider change and evidence expiry need central tracking."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/b/final
    title: "SP 800-53B, Control Baselines for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["baselines"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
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
A product team launches a new service on the company cloud platform. The platform team says security is handled centrally. The product team assumes the slide deck from the platform review satisfies its audit. An assessor asks for configuration evidence for the product tenancy, identity settings and inherited monitoring. The slide deck covers none of those specifics. The team must separate baseline obligations from inherited evidence and collect what inheritance cannot prove.
:::

## What you need to know

### Baselines start the selection, inheritance supplies part of the proof

Control selection normally begins from a baseline matched to impact and obligation, then tailors for system context. Inherited or common controls are implemented once by a provider and used by many systems, such as enterprise identity, network boundaries or centralized logging. Providers supply evidence about design and operation. Consumer systems still prove correct configuration and use inside their own boundary. Confusing provider evidence with system evidence is a recurring audit failure.

Inherited evidence has conditions. It must be current, scoped to the service version used and applicable to the consumer configuration. A provider assessment for one region may not cover another region or a preview feature. Record the inheritance claim per control: provider, evidence date, scope and consumer responsibilities. Assessors sample that chain. Weak chains collapse under questions about dates and scope.

### Common controls need customer responsibility matrices

Every inherited control splits into provider duties and consumer duties. The provider may operate identity infrastructure while the consumer manages accounts, roles and reviews. A responsibility matrix per control prevents gaps where each side assumes the other acted. CGRC work keeps that matrix in the authorization package and tests consumer duties locally.

Common control providers should face the same governance as internal teams: owners, monitoring, corrective actions and change notice. Consumer systems need notification of provider changes that affect their posture. Contract terms should cover evidence delivery, incident notice and exit support. Inheritance without communication rights becomes blindness with a logo attached.

### Baseline discipline prevents cherry picking

Selecting only convenient baseline controls produces a compliance claim that assessors will reject. Tailoring can adjust parameters and add overlays, but removals need documented risk decisions. The baseline is the floor set by impact and obligation. Inherited controls help meet the floor efficiently. They do not lower it.

Evidence reuse also needs freshness discipline across consumer systems. One stale provider report can poison many authorizations at once. Track evidence expiry centrally and trigger consumer review when provider status changes. Portfolio level visibility turns inheritance from a hope into a managed dependency.

### Inheritance with a responsibility matrix

The cloud launch scenario rests on a slide deck. Platform security is handled centrally, the product team assumes, and the assessor asks for tenancy configuration evidence the deck never contained. Inheritance is legitimate and valuable, but only within its scope, currency and consumer duties. A provider assessment can cover the platform tenancy controls it tested, for the period it covered, with the settings it imposes. It cannot prove the product team configured identity correctly inside its own tenancy.

Hybrid controls cause most inheritance failures. Logging looks inherited until the consumer duty appears: forwarding rules, retention choices and review responsibilities often belong to the product team. Identity looks inherited until account lifecycle inside the application tenant is examined. A responsibility matrix that splits provider and consumer duties per control converts inheritance from a slogan into a testable allocation. Assessors sample the consumer side with local evidence.

Currency and scope checks are mechanical and often skipped. Provider evidence expires, services change, and regions differ. One stale report silently supporting many consumer systems multiplies the eventual finding. Expiry alerts, provider change notice handling and scope matching per inherited claim belong in the inheritance register. The register is also where cherry picking becomes visible: baseline controls marked inherited without a provider, or dropped without a risk decision, stand out immediately.

Baseline discipline frames the whole exercise. Start from the impact baseline, list every requirement, then tailor and map inheritance per control. Starting from provider marketing materials instead produces a control set shaped by what the provider sells. Exam stems signal the inversion with phrases such as the platform team said security was handled. Rebuild the list from obligations outward.

Objective 3.1 decision pattern: start from the impact baseline, then map every requirement as system specific, inherited or hybrid with provider, scope, currency and consumer duties named. Slide decks and stale provider reports never satisfy system evidence. Control records must state implementation, tailored parameter, owner, inheritance claim and evidence pointer per requirement, with design artifacts labeled separately from operating proof. Traceability from obligation to evidence is the artifact assessors plan from.

Inherited evidence deserves a currency diary reviewed at every authorization milestone. Provider assessments expire, services change regions and scope statements drift, and consumer systems that inherit silently carry findings they could have prevented. Track expiry dates centrally per provider claim, assign a watcher for provider change notices, and retest hybrid consumer duties whenever the provider control changes. Inheritance managed this way reduces assessment cost honestly; inheritance assumed from old decks reduces it only on paper.

## How it works in practice

Build the inheritance map for the new cloud service.

1. Start from the impact baseline and list every control requirement.
2. Mark each control as system specific, inherited or hybrid with provider named.
3. Attach current evidence with scope and date for every inheritance claim.
4. Write consumer duties per hybrid control and assign local owners.
5. Set expiry alerts for provider evidence and change notice handling.

```text
INHERITANCE MAP (excerpt)
AC-2 Account management: Hybrid
  Provider: Enterprise IdP operates authentication service
  Consumer: Product team manages accounts, roles, quarterly review
  Evidence: Provider report current to 2026-08, scope production IdP
AU-6 Audit review: Inherited platform logging pipeline
  Consumer duty: Alert tuning and weekly review tickets
  Evidence expiry: 2026-12-31, alert owner named
CM-6 Configuration settings: System specific, no inheritance claimed
```

Build the inheritance map from the baseline outward. List every control requirement, mark system specific, inherited or hybrid with the provider named, attach current scoped evidence for each claim, write consumer duties with local owners, and set expiry tracking. The table gives the evidence source per type, which is the assessor checklist for this lesson.

### Comparison

| Control type | Evidence source | Consumer proof |
| --- | --- | --- |
| System specific | Local tests and records | Full local evidence |
| Inherited | Provider assessment | Scope and currency checks |
| Hybrid | Provider plus consumer records | Responsibility matrix tested |

When a slide deck appears in a stem, ask three questions before crediting it. What scope did it assess? Which period and configuration? Which consumer duties remain? Most inheritance distractors fail one of those questions. Strong answers keep provider evidence for provider scope and collect local proof for everything the consumer controls.


### Case review and decision evidence

Inheritance is a claim about responsibility and evidence, not a transfer of accountability by label. The system owner should compare the provider's assessment scope with the actual service, tenant options, regions and contract version. A current report can still be irrelevant if it covers a different service boundary or excludes the feature in use. The competing explanation is that the provider is reputable and its report is recent, so further checks duplicate assurance work. Reputation and recency are useful inputs, but they do not establish which controls the provider performs or whether the customer configuration remains effective. A responsibility matrix resolves that ambiguity by assigning provider, customer or shared duties, then pairing each assignment with evidence. For shared controls, collect both sides: provider facility access evidence may need to be joined with customer account approval records. For customer-only duties, inherited certification cannot substitute for local proof. Reassess the matrix after service changes, contract renewal or material assessment findings. This gives assessors a traceable route from control requirement to the party that operates it and the record that demonstrates operation.

:::predict The cloud report covers provider data centers and platform operations, while the clinic configures tenant roles and approves staff access. The service owner proposes marking the whole access control inherited. Is that supported?
No. Record the provider's scoped contribution and the clinic's tenant role and approval duties separately. Treat access as shared or customer responsibility according to the actual service boundary, then attach provider and local evidence to the corresponding parts. A broad report does not prove customer configuration.
:::

:::warning Common pitfalls
- Using a provider slide deck as system evidence. Scope and dates must match.
- Claiming inheritance for settings the consumer actually controls.
- Cherry picking baseline controls without risk decisions.
- Letting one stale provider report support many systems silently.
- Missing change notice duties when providers alter services.
:::

:::exam-lens Exam focus
- Start from the baseline, then tailor and map inheritance per control.
- Split provider and consumer duties for hybrid controls.
- Verify inherited evidence scope, currency and applicability.
- Keep collective expiry tracking across consumer systems.
:::

## Summary

- Baselines set the floor that inheritance helps meet.
- Inherited evidence must match scope, version and date.
- Hybrid controls need explicit responsibility splits.
- Consumers still prove local configuration and use.
- Provider change and evidence expiry need central tracking.
