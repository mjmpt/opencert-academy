---
id: itil-l-3.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.2]
lang: en
title: "Discover and design activities"
summary: "Explain discovering demand and designing products and services that fit outcomes."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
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

A city council wants a single permits portal after residents use six websites, email inboxes, and a phone queue for routine licences. Developers quote a build price within days, while business teams warn that legal rules differ by permit type and frontline staff expect demand spikes after elections. The sponsor asks what discovery and design must settle before procurement, so the council does not buy an elegant form system that breaks the first statutory deadline it meets.

## What you need to know

### Discovery proves the problem and demand

Discovery identifies the consumer problem, the groups affected, current cost and pain, and the outcome worth funding. Evidence includes volumes, failure demand, legal constraints, staff workarounds, and user research. Discovery also tests whether demand is real, recurring, and sized correctly. Skipping discovery produces confident builds for invented problems, which is why exam scenarios place unclear demand early in the lifecycle.

In a scenario, look for evidence gathered before solution talk. Volumes, error causes, and statutory duties belong to discovery. Screens and suppliers belong later.

### Design fits outcome, context, and constraints

Design turns the discovered problem into an offering shape: outcomes, scope, interactions, roles, information needs, partner inputs, and measures. Good design respects law, accessibility, staffing reality, and supplier limits at the same time. It also decides what will not be offered, which protects scope during build. Design is not decoration or interface polish alone; it is the decision record that builders and operators inherit.

Test design claims by asking which constraints were honoured and which exclusions were written. A design with no exclusions and no operating model will grow during build.

### Evidence quality gates the move from discover to design

Discovery produces findings of uneven quality. Interviews, ticket data, and observed workarounds carry different weight, and design built on thin evidence inherits the thinness. A disciplined discover stage grades its evidence, states confidence levels, and records what remains unknown. Design then commits hard where evidence is strong and keeps options open where it is weak. This grading prevents the common failure where a vivid anecdote launches an expensive build.

Check whether discovery outputs state evidence strength and unknowns. Design should inherit confidence levels, not just conclusions.

### Discovery continues after design

Understanding demand is not a phase that ends when design starts. Prototype reactions, build constraints, and early operation all reveal demand details discovery missed. Treating discovery as an ongoing sensor network, fed by support themes and outcome measures, keeps design honest as reality arrives. Teams that close discovery early defend their first assumptions. Teams that keep listening revise cheaply, while revision is still possible.

Keep discovery channels open after design sign-off. Late demand evidence is normal, and the lifecycle has loops built for it.

### Stakeholder involvement improves both stages

Consumers, frontline staff, risk owners, and suppliers reveal facts that documents hide. Workshops, shadowing, prototypes, and pilot data surface edge cases while change is cheap. Involvement must be structured, with decisions recorded and dissent preserved, or the loudest voice becomes the design. Discovery and design therefore need facilitation and evidence discipline, not only enthusiasm and sticky notes.

Choose options that involve affected roles early and record their evidence. Late consultation after procurement usually functions as announcement, not design.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the permits discovery and design sprint and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Run discovery and design for the permits portal as a pre procurement evidence sprint.

1. Collect twelve months of volumes, errors, phone demand, and statutory deadline performance by permit type.
2. Shadow frontline staff through peak weeks and record informal workarounds with their causes.
3. Interview residents, businesses, legal staff, and accessibility specialists about outcome requirements.
4. Draft the offering scope with inclusions, exclusions, and legal checks for each permit family.
5. Prototype the two hardest journeys and test them with real users and staff before procurement.
6. Publish the design decision record with measures, owners, and unresolved risks for the sponsor.

```text
discovery evidence: volumes, failures, legal duties, workarounds
design scope: outcomes, inclusions, exclusions
constraints: statute, accessibility, staffing, suppliers
prototype: two hardest permit journeys
decision record: measures, owners, risks
```

The sprint reverses the quote first habit. Procurement now prices a defined offering instead of a guess. Frontline workarounds become design inputs, which protects the build from rediscovering them during transition. The sponsor can fund discovery findings with confidence because each claim traces to observed demand or duty.

| Activity | Key output | Late failure prevented |
|---|---|---|
| Discover | Problem, demand, constraints | Building for invented need |
| Design | Offering shape and boundaries | Scope growth during build |
| Prototype | Tested hard journeys | Statutory deadline surprises |

## Common pitfalls

- **Quoting a build before discovery.** A precise price for the wrong problem is still waste.
- **Designing screens only.** Roles, law, data, and partners decide success as much as interfaces do.
- **Consulting after procurement.** Late involvement announces decisions instead of improving them.
- **Ignoring workarounds.** Staff shortcuts often encode real constraints the design must honour.
- **Skipping exclusions.** Unbounded scope guarantees disputed build effort and timelines.

## Exam focus

- Place demand evidence before solution selection in discovery questions.
- Judge design by outcomes, constraints, boundaries, and operating model together.
- Involve affected roles early and preserve dissent in the record.
- Use prototypes for hard journeys before committing procurement funds.

## Summary

- the permits discovery and design sprint Start from the stated outcome, name the owner, and check the record that proves the result.
- **Discovery proves the problem and demand**: Discovery identifies the consumer problem, the groups affected, current cost and pain, and the outcome worth funding.
- **Design fits outcome, context, and constraints**: Design turns the discovered problem into an offering shape: outcomes, scope, interactions, roles, information needs, partner inputs, and measures.
- **Evidence quality gates the move from discover to design**: Discovery produces findings of uneven quality.
- **Discovery continues after design**: Understanding demand is not a phase that ends when design starts.
- **Stakeholder involvement improves both stages**: Consumers, frontline staff, risk owners, and suppliers reveal facts that documents hide.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
