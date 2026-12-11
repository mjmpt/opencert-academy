---
id: itil-l-1.5b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: en
title: "Customers, users, sponsors, and partners"
summary: "Distinguish customer, user, sponsor, and partner in service relationship decisions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A university introduces a research computing service used by doctoral candidates, bought by faculty budgets, sponsored by the deputy vice chancellor, and operated with an external cloud partner. A storage quota change delights the sponsor, angers heavy users, and breaches a partner support clause that nobody read aloud. The service owner must separate who pays, who uses, who decides, and who supplies, because the incident review keeps mixing those voices into one angry meeting with no accountable decision.

## What you need to know

### Customer, user, and sponsor pay different roles

The user consumes the service directly and experiences its quality at task level. The customer is the organisation or group that selects and funds the service and judges value at budget level. The sponsor champions the investment and carries organisational accountability for the decision to proceed. One person can hold all three roles in a small setting, yet large organisations separate them, and exam scenarios exploit that separation deliberately.

Ask whose judgement the scenario describes. A user complaint about speed and a customer concern about total cost can both be valid while pointing to different actions.

### Partners and suppliers support under different terms

A supplier provides goods or services under a contract with defined deliverables. A partner works in a closer collaborative relationship toward a shared outcome, often with joint planning and shared risk. The distinction affects escalation, transparency, and change rights. Treating a partner like a distant supplier loses joint problem solving, while treating a supplier like a partner can create commitments nobody funded.

Read contract language in the scenario for clues. Defined deliverables and penalties signal supplier terms. Joint goals and shared planning signal partner terms. The right action follows the actual relationship type.

### Role emphasis shifts across the lifecycle

The same people hold sponsor, customer, and user roles, but the emphasis changes over time. During investment, the sponsor and customer dominate decisions about funding and requirements. During operation, users dominate through experience, adoption, and feedback. Partners and suppliers sit in their own contractual positions throughout. Relationship management adapts its forums and measures to the current emphasis instead of treating the relationship as fixed at signature date.

Match the dominant role to the lifecycle stage. Funding questions belong to sponsors, daily value questions belong to users.

### Buying influence is not using experience

Sponsors and customers shape demand, funding, and acceptance criteria. Users shape value through daily practice and feedback. A decision that pleases the sponsor while breaking user tasks will surface later as workarounds, shadow purchases, or low adoption. Relationship management therefore collects both levels of evidence and makes trade offs explicit when they conflict, instead of letting the loudest budget holder settle experience questions.

When sponsor satisfaction and user experience conflict, look for the option that surfaces both measures and assigns the trade off to the accountable owner. Quietly overriding users stores up adoption failure.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the research computing stakeholder record and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Prepare the stakeholder decision record for the storage quota change so each role speaks in its own capacity.

1. Record the user impact in task terms, with affected groups and workaround behaviour.
2. Record the customer cost effect and the sponsor rationale in budget terms.
3. State the partner clause touched by the change and the consent or notice it requires.
4. Assign the trade off decision to the named service owner with sponsor visibility.
5. Choose mitigation for users before the change date, not after complaints peak.
6. Publish the record so later reviews can see which role judgement drove the call.

```text
users: doctoral candidates, task impact listed
customer: faculties, cost effect listed
sponsor: deputy vice chancellor, rationale recorded
partner: cloud provider, clause checked
decision owner: research service owner
```

The record prevents role blending during a heated review. Sponsor delight remains real evidence, yet it cannot cancel user task failure by volume. Partner terms are read before commitments harden. The accountable owner can now trade off openly and fund mitigation while users still trust the service.

| Role | Judges by | Decision right typical |
|---|---|---|
| User | Task success and experience | Reports, adopts, works around |
| Customer | Outcome value versus cost | Selects and funds service |
| Sponsor | Strategic fit and accountability | Champions investment |
| Partner | Joint outcome terms | Consents under partnership terms |

## Common pitfalls

- **Letting the payer speak for users.** Budget approval does not prove daily task success.
- **Letting users set budget trade offs alone.** Experience matters, yet funding choices belong to customer roles.
- **Ignoring partner clauses.** Collaborative terms still contain binding notice and consent rules.
- **Merging sponsor and owner.** Sponsorship funds the decision, while the service owner carries operational risk.
- **Hiding conflicts.** Unrecorded trade offs return later as adoption failure and shadow spending.

## Exam focus

- Separate user, customer, sponsor, and supplier or partner before weighing evidence.
- Match each judgement in the scenario to the role entitled to make it.
- Surface sponsor and user conflicts explicitly and assign the trade off owner.
- Check partnership or supplier terms before promising change dates.

## Summary

- the research computing stakeholder record Start from the stated outcome, name the owner, and check the record that proves the result.
- **Customer, user, and sponsor pay different roles**: The user consumes the service directly and experiences its quality at task level.
- **Partners and suppliers support under different terms**: A supplier provides goods or services under a contract with defined deliverables.
- **Role emphasis shifts across the lifecycle**: The same people hold sponsor, customer, and user roles, but the emphasis changes over time.
- **Buying influence is not using experience**: Sponsors and customers shape demand, funding, and acceptance criteria.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
