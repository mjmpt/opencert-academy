---
id: itil-l-3.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
lang: en
title: "Acquire and build activities"
summary: "Explain acquiring and building offerings, including make, buy, and partner choices."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["management practices", "official practice guides support consistent"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics group must replace route planning tools across depots. One vendor offers a standard product with weak local rules, an internal team proposes a custom build, and a regional partner suggests adapting its platform for three depots. Finance sees three prices, operations sees three risk profiles, and the sponsor wants a decision rule that weighs outcome fit, total cost, speed, skills, and exit cost before anyone signs. The lifecycle stage is acquire and build, and the record must prove the choice.

## What you need to know

### Acquire or build is a value decision

Acquire and build activities create or obtain the offering elements needed for the outcome: software, devices, supplier services, configuration, data, and documentation. The decision compares fit to outcome, total cost over the useful life, time to value, risk, skills required, and ability to exit or change later. Licence price alone misleads because support, integration, training, and replacement cost often dominate. Exam scenarios hide those costs in plain sight for the careful reader.

Read every cost mention as part of the decision. Training, integration, and exit terms belong beside the headline price in the comparison table.

### Configuration protects standard fit

When buying a standard product, configuration adapts settings, workflows, and data to local needs without rewriting the core. Excessive customisation can destroy upgrade paths and supplier support value. The design record should state which local rules truly matter, which habits can change, and where the product must remain standard. That discipline keeps acquire decisions economical across the fleet.

Prefer configuration for local variation unless a legal or outcome critical rule demands deeper change. Options that customise everything usually signal cost and support risk.

### Build outputs must prove readiness for transition

Build work produces more than a configured service. It produces test evidence, monitoring hooks, deployment and rollback procedures, and operational documentation that transition will rely on. When build teams treat those artefacts as paperwork, transition inherits an unproven offering and discovers gaps live. The acquire and build activities therefore carry explicit exit criteria shared with transition, so readiness is demonstrated by artefacts rather than asserted in a meeting.

Judge build completeness by transition artefacts: tested rollback, dashboards, runbooks, and support readiness, not only feature checklists.

### Build work needs operability from the start

Building includes coding, configuration, testing, documentation, training material, and operational readiness. Operability means monitoring, support procedures, access control, backup, and known failure handling exist before transition. A build that cannot be supported becomes an incident generator with a launch date. Lifecycle thinking therefore judges build outputs by the operating burden they create, not only by feature completeness.

Ask what the support team receives at handover. Run books, measures, and trained staff are build deliverables, not transition afterthoughts.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the route planning acquire decision and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Compare the three route planning options using one decision record that finance and operations both trust.

1. Score each option against the outcome rules, including depot differences and legal driving limits.
2. Total the cost over the expected life: licence or build, integration, training, support, and exit.
3. Test customisation depth against upgrade and support consequences for the standard product.
4. Assess skills needed internally and from partners, with hiring or training actions priced.
5. Pilot the leading option in one depot and measure outcome, experience, and support load.
6. Sign only after transition readiness, operability, and exit terms sit in the same record.

```text
options: standard product, custom build, partner platform
cost span: licence/build, integration, training, support, exit
fit test: local rules, legal limits, depot variation
operability: monitoring, run books, trained support
decision proof: pilot outcome and support load
```

The record replaces price shopping with lifecycle judgement. The cheapest licence can lose once integration and exit cost enter. The partner option gains a fair hearing because adaptation depth and support terms are explicit. Operations trusts the pilot evidence more than vendor demonstrations.

| Choice | Strength | Hidden cost to price |
|---|---|---|
| Acquire standard | Speed and supplier support | Fit gaps and exit terms |
| Build custom | Exact rules fit | Skills, support, long term care |
| Partner adapt | Local expertise | Dependency and change rights |

## Common pitfalls

- **Comparing licence price only.** Total cost over life decides value, not the first invoice.
- **Customising a standard product to death.** Upgrades and support collapse under deep changes.
- **Treating build as code only.** Operability deliverables prevent transition surprises.
- **Skipping the pilot.** Depot reality exposes fit problems that sales material hides.
- **Ignoring exit cost.** Lock in terms shape every future negotiation and replacement.

## Exam focus

- Compare make, buy, and partner options on fit, total cost, risk, speed, and exit.
- Price integration, training, support, and exit beside the headline cost.
- Protect standard product value through configuration discipline.
- Require operability evidence before transition approval.

## Summary

- the route planning acquire decision Start from the stated outcome, name the owner, and check the record that proves the result.
- **Acquire or build is a value decision**: Acquire and build activities create or obtain the offering elements needed for the outcome: software, devices, supplier services, configuration, data, and documentation.
- **Configuration protects standard fit**: When buying a standard product, configuration adapts settings, workflows, and data to local needs without rewriting the core.
- **Build outputs must prove readiness for transition**: Build work produces more than a configured service.
- **Build work needs operability from the start**: Building includes coding, configuration, testing, documentation, training material, and operational readiness.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
