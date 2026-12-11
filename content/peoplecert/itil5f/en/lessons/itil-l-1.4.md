---
id: itil-l-1.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: en
title: "Value and value co-creation"
summary: "Explain value, its components, and how provider and consumer create value together."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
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

A reporting service owner presents a dashboard that the analytics team built to a precise specification. Managers still export the data into spreadsheets, correct totals by hand, and send their own versions to the finance director. The build met every written requirement, yet the monthly board pack arrives late and nobody trusts the same number twice. The owner must explain why a correct delivery produced little value, and how consumer practice during use protects or destroys the benefit the provider intended.

## What you need to know

### Value joins benefit, cost, and risk

Value is the perceived benefit of an outcome weighed against its cost and risk. Benefit concerns what improves for the consumer, cost concerns what the consumer and provider give up, and risk concerns what could reduce benefit or cause harm. Experience and sustainability also shape the judgement, because a benefit that exhausts staff or creates compliance exposure carries hidden cost. A single price or usage count never settles the value question by itself.

When a scenario lists a saving beside new manual checks, read both sides. The right answer compares net benefit under real use, not the brochure saving alone.

### Value is co-created during use

Value co-creation means provider and consumer contribute together while the service is used. The provider supplies capabilities, quality, and guidance. The consumer applies them correctly, supplies timely data, follows agreed steps, and reports problems honestly. If either side withholds its contribution, value falls even though the platform stays online. Co-creation is therefore a management duty, not a slogan: each side needs clear expectations and feedback loops.

Look for consumer actions inside the scenario, such as data entry quality or training use. Options that assign all responsibility to the supplier usually miss the co-creation point the question is testing.

### Value is judged over time, not at launch

Value assessments expire. A service that created value at launch can destroy it later as user needs shift, workarounds spread, or reliability decays. Co-creation therefore needs periodic re-judgement against current outcomes, costs, and risks, not a one-off business case. Trade-offs also move: extra utility bought with fragile warranty may look good in a feature list and poor in a year of outages. Continual review of value, with fresh outcome evidence, is what keeps the original judgement honest.

Ask when the value judgement was last tested against live outcomes. Old value claims are hypotheses, not facts.

### Usage without outcome is weak evidence

High usage can show dependence, obligation, or lack of choice. Value appears when outcomes improve reliably and the consumer keeps choosing the path under normal pressure. Manager behaviour is revealing here: private spreadsheets after a dashboard launch signal that trust, timing, or fit is missing. Treat workarounds as value evidence and investigate what consumer practice or provider guidance must change to remove them.

Pair usage figures with outcome and experience evidence. A rise in logins beside a late board pack is a warning, and the correct response improves the joint practice rather than celebrating the login count.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the reporting value review and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Run a value review for the reporting service that separates build quality from realised benefit.

1. Restate the consumer outcome in one sentence, including deadline and trust requirements.
2. List provider contributions: data quality, guidance, support responsiveness, and change notices.
3. List consumer contributions: timely inputs, agreed checks, and honest defect reports.
4. Compare cost and risk on both sides, including manual correction time and wrong number exposure.
5. Pick one workaround to retire through joint changes, with an owner from each side and a date.
6. Re-measure after one monthly cycle using outcome timeliness and spreadsheet retirement as proof.

```text
outcome: trusted board pack on schedule
provider contributes: clean data, guided checks, support
consumer contributes: timely inputs, agreed review
value risk: parallel spreadsheets, manual corrections
proof: one number, on time, no private copies
```

The review moves blame into a joint practice list. Build quality still matters, but it is only one contribution. Retiring the spreadsheet becomes the shared proof point, because it shows consumers trust the path during real pressure and the provider has removed the reason for the workaround.

| Value element | Provider side | Consumer side |
|---|---|---|
| Benefit | Reliable capability and guidance | Correct application to decisions |
| Cost | Build and support effort | Staff time and changed habits |
| Risk | Defects and supplier delay | Late or poor quality inputs |

## Common pitfalls

- **Equating delivery with value.** Meeting a specification can still leave the outcome late and distrusted.
- **Celebrating usage alone.** Logins may show obligation while private spreadsheets show lost trust.
- **Blaming only the provider.** Late consumer inputs can destroy value from a sound platform.
- **Ignoring consumer cost.** Manual correction time is a real price even when licences are cheap.
- **Skipping the feedback loop.** Without joint review, each side repeats the behaviour that causes the workaround.

## Exam focus

- Weigh benefit against cost and risk on both sides of the relationship.
- Identify provider and consumer contributions before assigning fault.
- Treat workarounds as evidence about realised value, not as user stubbornness.
- Require outcome evidence under normal pressure, not launch day enthusiasm.

## Summary

- the reporting value review Start from the stated outcome, name the owner, and check the record that proves the result.
- **Value joins benefit, cost, and risk**: Value is the perceived benefit of an outcome weighed against its cost and risk.
- **Value is co-created during use**: Value co-creation means provider and consumer contribute together while the service is used.
- **Value is judged over time, not at launch**: Value assessments expire.
- **Usage without outcome is weak evidence**: High usage can show dependence, obligation, or lack of choice.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
