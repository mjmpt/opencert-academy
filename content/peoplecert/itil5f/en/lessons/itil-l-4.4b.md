---
id: itil-l-4.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: en
title: "Value chain activities and metrics"
summary: "Explain value chain metrics that prove flow, outcome, and improvement."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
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

A mortgage lender measures every team by local output: applications processed, calls answered, documents chased. Total time from application to offer still stretches to forty days, rework circulates between teams, and applicants abandon journeys they describe as silent. The quality lead proposes chain metrics that follow one application end to end: flow time, first time correctness, handoff delay, outcome success, and cost per successful offer, reviewed together each month.

## What you need to know

### Flow metrics reveal system behaviour

Flow time measures elapsed time from demand entry to outcome delivery. First time correctness counts items that pass each handoff without return. Handoff delay isolates waiting between activities from working time inside them. Together these metrics locate queues and rework that local output counts conceal. In the mortgage case, fast teams can still belong to a slow chain when documents wait days between them.

Prefer end to end flow time over summed local processing times. Waiting usually dominates elapsed time in office value chains.

### Outcome metrics guard against busy failure

Completion rate, outcome quality, and consumer experience show whether activity produced value. Cost per successful outcome prevents celebrating cheap processing of items that later fail. Abandonment rate reports consumer judgement in behavioural form. A metric set that lacks outcome measures rewards departments for moving work sideways while applicants wait in silence.

Pair every throughput metric with an outcome metric. Speed without success is movement, not progress.

### Metric trees connect team measures to outcomes

Individual activity metrics mislead when they float free of outcomes. A metric tree links team measures such as deployment frequency or first response time up to service outcomes such as task completion, experience scores, and cost per outcome. Each level explains the next, so local wins that harm outcomes become visible early. Owners at each level review their branch and the outcome branch together.

Trace any metric upward. If it cannot reach a consumer outcome, it measures motion rather than progress.

### Review metrics in pairs, never alone

Paired review prevents the classic distortions. Speed metrics are read beside quality metrics, cost beside outcomes, and activity beside experience, so a gain bought by harming its pair cannot hide. Review forums that present single hero numbers train teams to optimise the number. Forums that present balanced pairs, with targets and trends, train teams to optimise the service. The pairing habit is cheap and changes behaviour within weeks.

Never accept a metric presented without its balancing partner. Ask what the hero number may be damaging out of sight.

### Metric sets need balance and owners

A useful chain metric set balances flow, quality, outcome, cost, and experience, with one owner per metric and a review rhythm that acts on evidence. Too many metrics dilute attention, while a single headline metric invites gaming. Review meetings should read metrics together, trace variation to handoffs, and assign improvement to chain links rather than team effort alone.

In exam options, choose the balanced metric set with named owners over the single impressive number. Gaming resistance is a design feature, not an afterthought.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the mortgage chain metric set and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Build the mortgage chain metric set and run the first monthly review from one application trace.

1. Trace fifty recent applications end to end and record flow time by activity and handoff.
2. Count returns and rework at each handoff with the defect cause in plain words.
3. Compute cost per successful offer, including chase work absorbed by call teams.
4. Add applicant experience evidence: abandonment points, silence complaints, and survey comments.
5. Assign each metric an owner and agree the threshold that triggers chain level action.
6. Review monthly and fund the largest handoff delay fix before local capacity increases.

```text
flow time: application to offer elapsed days
handoff delay: waiting between activities
first time correctness: pass without return
outcome cost: total cost per successful offer
experience: abandonment and silence complaints
```

The metric set changes the conversation from team effort to chain behaviour. Applicants experience one flow, so the lender now manages one flow. The largest delay fix earns funding ahead of local hiring because evidence shows waiting, not working, dominates the forty days. Cost per successful offer stops cheap rework from posing as efficiency.

| Metric family | Question answered | Mortgage signal |
|---|---|---|
| Flow | How long end to end? | Forty days with waiting dominant |
| Quality | How much returns? | Rework between teams |
| Outcome and cost | What succeeds at what cost? | Cost per successful offer |
| Experience | How does it feel? | Abandonment and silence complaints |

## Common pitfalls

- **Summing local processing times.** Queues between activities vanish from that arithmetic.
- **Celebrating throughput alone.** Moving items sideways can still starve the outcome.
- **Using one headline metric.** Single measures invite gaming and hide quality loss.
- **Reviewing metrics without owners.** Unowned variation becomes monthly commentary.
- **Ignoring abandonment.** Applicants vote on experience before managers read surveys.

## Exam focus

- Measure flow time, handoff delay, and first time correctness together.
- Pair throughput with outcome and cost per successful outcome.
- Balance flow, quality, cost, and experience with named metric owners.
- Fund the largest chain delay before adding local capacity.

## Summary

- the mortgage chain metric set Start from the stated outcome, name the owner, and check the record that proves the result.
- **Flow metrics reveal system behaviour**: Flow time measures elapsed time from demand entry to outcome delivery.
- **Outcome metrics guard against busy failure**: Completion rate, outcome quality, and consumer experience show whether activity produced value.
- **Metric trees connect team measures to outcomes**: Individual activity metrics mislead when they float free of outcomes.
- **Review metrics in pairs, never alone**: Paired review prevents the classic distortions.
- **Metric sets need balance and owners**: A useful chain metric set balances flow, quality, outcome, cost, and experience, with one owner per metric and a review rhythm that acts on evidence.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
