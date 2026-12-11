---
id: itil-l-1.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: en
title: "Service relationships and stakeholder roles"
summary: "Explain service relationships and the roles that carry accountability inside them."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital group merges three clinic IT teams into one service organisation. Each clinic superuser still phones a favourite technician, the finance partner asks who accepted a risky weekend change, and a supplier account manager insists the contract manager caused a delay that nobody can trace. The new service director needs role clarity that survives pressure: who provides, who consumes, who sponsors, who supplies, and who owns the outcome when a decision crosses every group at once.

## What you need to know

### A service relationship joins roles in one flow

A service relationship connects a service provider, a service consumer, and often suppliers and partners who support the offering. Value flows when each role performs its part and information travels between them. The relationship is managed as an asset and a risk: trust and knowledge grow with good operation, while opacity and workarounds accumulate after neglect. Relationship failures usually appear first as slow decisions and missing evidence.

In a scenario, list the roles present and the contribution each one owes. Missing contributions, not bad intentions, explain most relationship breakdowns.

### Stakeholder roles carry distinct duties

Consumers use the service and judge outcomes. Providers deliver and support the service. Suppliers furnish goods or services under agreement. Sponsors fund and accept accountability at organisational level. Business relationship roles translate between provider and consumer, while service owners carry outcome accountability for a specific service. One person can hold several roles, but confusing them in writing creates untraceable decisions.

Match each action in a scenario to the role allowed to perform it. A supplier can report a defect, yet only the named service owner can accept a workaround that changes consumer risk.

### Relationship management balances divergent interests

Providers optimise margin and effort. Consumers optimise outcomes and cost. Sponsors optimise investment return. These interests overlap but rarely coincide, so relationships need active management: service reviews, honest performance dialogue, and joint improvement plans. Relationship management surfaces conflict early, before it becomes contract disputes or silent disengagement. In collaborative relationships the parties plan together and share outcome accountability, which only works when each side can state its constraints openly.

Look for reviews, joint plans, and open constraint talk as signs of managed relationships. Silence usually means unmanaged divergence.

### Relationship management is active work

Good relationships need explicit agreements, regular reviews, honest escalation, and shared measures. Expectations about outcomes, costs, risks, and review rhythm belong in the record, not in personal memory. When expectations change, the relationship record changes with them. This active management prevents the pattern where each party keeps a private version of the truth and meetings become negotiations about facts.

Prefer a short review cadence with shared outcome evidence over annual contract theatre. Frequent small corrections cost less than a yearly discovery that both sides meant different things.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the merged clinic role map and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Draft the role map for the merged clinic service and test it against the disputed weekend change.

1. List each group once as consumer, provider, supplier, sponsor, or service owner for this service.
2. Write the contribution each role owes each month, including information and decisions.
3. Name the service owner who accepts consumer risk for changes and workarounds.
4. Record who funds, who supplies, and who must be consulted before weekend work.
5. Set the review rhythm and the shared outcome measures both sides will read.
6. Publish the map in the service record and link the disputed change decision to it.

```text
service: clinic workplace and scheduling support
consumer: clinic users and managers
provider: merged IT service organisation
supplier: device and network vendors
owner: named service owner accepts risk
```

The map ends the favourite technician pattern by making the accountable path visible. Side conversations remain useful for advice, yet decisions travel through named roles. The finance question about the weekend change gains a traceable answer because risk acceptance sits with a role rather than with whoever was in the room.

| Role | Core contribution | Typical confusion |
|---|---|---|
| Consumer | Uses service, judges outcome | Mistaken for funder |
| Provider | Delivers and supports service | Mistaken for risk acceptor |
| Supplier | Furnishes contracted elements | Mistaken for service owner |
| Service owner | Owns outcome and risk calls | Lost among helping roles |

## Common pitfalls

- **Letting personal networks replace roles.** Favourite contacts break supervision and leave no evidence.
- **Confusing supplier with provider.** Contracted elements do not own the consumer outcome.
- **Hiding risk acceptance.** Weekend decisions need a named role that accepted the consumer risk.
- **Keeping expectations unwritten.** Private versions of truth surface as disputes during incidents.
- **Reviewing yearly only.** Slow drift becomes expensive before the annual meeting notices it.

## Exam focus

- List provider, consumer, supplier, sponsor, and owner roles before judging any action.
- Assign risk acceptance to the service owner role, not to the loudest participant.
- Treat relationship records as managed assets with review rhythm and shared measures.
- Reject side channel decisions when the scenario stresses traceability.

## Summary

- the merged clinic role map Start from the stated outcome, name the owner, and check the record that proves the result.
- **A service relationship joins roles in one flow**: A service relationship connects a service provider, a service consumer, and often suppliers and partners who support the offering.
- **Stakeholder roles carry distinct duties**: Consumers use the service and judge outcomes.
- **Relationship management balances divergent interests**: Providers optimise margin and effort.
- **Relationship management is active work**: Good relationships need explicit agreements, regular reviews, honest escalation, and shared measures.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
