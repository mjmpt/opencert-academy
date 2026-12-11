---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: en
title: "Service offerings and service interactions"
summary: "Explain service offerings and the interactions that connect provider, consumer, and partners."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A facilities and IT team supports a shared print and identity service for regional offices. Office managers complain that tickets bounce between teams, while the supplier says its contract covers devices only. Users experience broken sign in, locked accounts, and printers that fail during payroll week. The service owner must describe the offering in language each party can act on, showing who provides what, who consumes what, and where each handoff can lose time or accountability.

## What you need to know

### An offering states value and boundaries

A service offering is the defined set of capabilities and outcomes made available to a consumer, with explicit boundaries. A useful offering statement names the consumer, the outcome, the included capabilities, the exclusions, and the conditions under which value is realised. Boundaries matter because a device only contract and a workplace outcome are different offerings with different costs. Most disputes about responsibility begin as vague offering language.

Write the offering so a new joiner can decide whether a request is inside scope. If two reasonable readers reach opposite answers, the boundary needs another sentence, not another meeting.

### Interactions create and consume value

Value is realised through interactions. The provider offers capabilities, the consumer applies them to its own work, and partners may supply elements in between. Each interaction can add clarity or friction: a clear request form helps, a repeated password reset loses trust, and a silent supplier delay breaks the chain. Service interactions include requests, incidents, changes, advice, and usage itself, so the service record should show the path a user actually travels.

Map the handoffs, not only the final state. Bouncing tickets are an interaction failure even when every team eventually does its own task well. The right answer repairs the handoff or names its owner.

### Offerings are packaged for a consumer need

A service offering is designed around a consumer need, not around the provider's internal catalogue. Packaging decides which capabilities travel together, which are optional extras, and which consumers must supply themselves. Good packaging keeps the outcome achievable with a coherent set of actions, goods, and access rights. Poor packaging forces consumers to assemble the service from fragments and then blame the provider when the joined result is incomplete. Exam scenarios test this by asking who owns the assembled outcome when parts come from several suppliers.

Judge packaging by outcome completeness for the consumer, not by how tidy the provider catalogue looks.

### Consumer and provider are roles, not buildings

The same team can be a provider upward and a consumer downward. An office service consumes network and identity services while providing workplace outcomes to staff. This role view prevents confusion when internal teams charge, fund, or depend on each other. Roles also clarify who can accept risk, who judges experience, and who must be consulted before a change. Buildings and department names change; roles in a specific interaction stay usable.

In a scenario, fix the roles for that interaction before judging an action. The supplier is a provider for device repair and a consumer of access credentials at the same time, and each role carries different duties.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the shared workplace offering statement and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Draft the offering statement and the interaction path for the shared workplace service, then test it against the payroll week failure.

1. Name the consumer group, the outcome, and the monthly conditions under which the outcome matters most.
2. List included capabilities and the two most disputed exclusions in plain words.
3. Draw the request path from office user to service desk, identity team, network team, and supplier.
4. Mark each handoff with a named owner and the evidence that travels with the ticket.
5. Rewrite one bouncing ticket type as a single accountable path with a time limit for escalation.
6. Publish the statement where requesters and suppliers both read it, and link it from the service record.

```text
offering: workplace sign in and printing for regional offices
consumer outcome: staff work without access delay
included: identity support, print repair, guided requests
excluded: personal device repair (separate offering)
handoff owner: service desk for user facing path
```

The statement settles the supplier dispute by separating device repair from the wider workplace outcome. The handoff owner owns the user path even when specialist teams do the repair work. Exam scenarios reward that separation because it shows where accountability sits without denying that partners do real work inside the service.

| Element | Question it answers | Failure when missing |
|---|---|---|
| Offering boundary | What is included and excluded? | Scope disputes and bounced tickets |
| Interaction path | How does value travel? | Handoffs lose evidence and time |
| Role view | Who provides and who consumes here? | Accountability follows buildings |

## Common pitfalls

- **Writing an offering with no exclusions.** Everything sounds included, so every failure becomes somebody else's fault.
- **Mapping boxes but not handoffs.** Teams can look complete while the user path between them collapses.
- **Treating departments as roles.** A team can provide one service and consume another in the same week.
- **Letting the supplier define the user outcome.** A device clause does not cover sign in experience or payroll pressure.
- **Keeping the statement in a slide deck.** Publish it in the service record where requesters act on it.

## Exam focus

- State consumer, outcome, inclusions, and exclusions before judging scope questions.
- Follow the interaction path when a scenario describes bouncing tickets or lost evidence.
- Fix provider and consumer roles per interaction, not per department chart.
- Choose the accountable handoff owner over the nearest specialist team.

## Summary

- the shared workplace offering statement Start from the stated outcome, name the owner, and check the record that proves the result.
- **An offering states value and boundaries**: A service offering is the defined set of capabilities and outcomes made available to a consumer, with explicit boundaries.
- **Interactions create and consume value**: Value is realised through interactions.
- **Offerings are packaged for a consumer need**: A service offering is designed around a consumer need, not around the provider's internal catalogue.
- **Consumer and provider are roles, not buildings**: The same team can be a provider upward and a consumer downward.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
