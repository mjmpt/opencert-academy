---
id: genl-l-2.2
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-2.2]
lang: en
title: "Conducting data analysis under supervision"
summary: "Clarify the question, cohorts, and decision rule with senior sign off before analysing. Profile data quality and log every exclusion; instrumentation changes are findings. Match cohorts, show counts with rates, and state uncertainty and sensitivity checks. Package brief, quality log, analysis, and limitations so a peer can reproduce the headline. Supervision is a review gate that catches definition errors while they are cheap."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/deeplearning/frameworks/
    title: "NVIDIA Deep Learning Frameworks (NVIDIA)"
    checked: 2026-12-10
    expect: ["pytorch", "tensorflow"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["ai risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A product manager asks whether the new onboarding flow reduced drop-off. The senior analyst hands you the analysis with supervision: agree the question definition, explore the funnel data, and bring back findings the manager can act on. Your first draft compares this month with last month and declares victory, and the senior analyst sends it back with questions you should learn to ask yourself.
:::

:::predict A weekly activation report shows a 14% increase after a data pipeline update. The denominator fell from 2,400 eligible accounts to 1,760, 420 duplicate events were removed, and the event definition changed on Wednesday. What should the analyst do before describing this as product improvement?
Reconcile the old and new event definitions, reconstruct comparable numerator and denominator counts if possible, and mark the series break. Report the duplicate removal and the changed population as data-quality findings. Until a consistent cohort and measure are rebuilt, the increase is not evidence of improved activation.
:::

## What you need to know

### Clarifying the question

Analysis begins before data, with the question. Drop-off needs a definition: which step, which cohort, which window, and counted how. New flow comparisons need matched cohorts, because this month users may differ from last month users in channel, geography, or intent. The decision the analysis must support shapes everything: keep, revert, or extend the rollout each imply different evidence thresholds. Write the question, the population, the comparison, and the decision rule in a short brief and get senior sign off. Unclarified questions produce precise answers to the wrong problem, which is worse than no answer because it consumes the meeting confidently. Supervision exists to catch definition errors while they are still cheap.

### Inspecting data quality

Exploration profiles the data before conclusions: row counts, missing values, duplicates, date ranges, and category consistency. Funnel data hides traps: events fired twice, test accounts in production tables, timezone shifts that move events across days, and instrumented steps that changed with the new flow. A step renamed during the rollout breaks naive before and after comparisons, because the new flow may log an event the old flow never fired. Profiling finds these issues while they are still findings rather than published errors. Keep a data quality log beside the analysis. Every excluded record needs a reason a reviewer can accept. Quality inspection is not delay; it is the step that decides whether the numbers mean anything at all.

### Analysis method

Method follows the question. Funnel comparisons need cohort matched rates with sample sizes, not raw counts. Segment breakdowns by channel and device reveal whether the headline effect is broad or concentrated. Statistical checks state uncertainty: confidence intervals on rate differences stop tiny samples from producing dramatic percentages. Sensitivity checks ask whether the conclusion survives alternative definitions, such as a twenty four hour window instead of same session. Where randomisation exists, use it; where it does not, name the confounders plainly. The senior analyst habit to copy is stating the method in the summary before the result, so readers judge the approach before absorbing the answer. An analysis whose method cannot be stated in two sentences is not finished.

### Presenting for senior review

Findings go to the senior analyst before the product manager. The package contains the brief, the quality log, the analysis with limitations, and the recommendation stated with its uncertainty. Recommendations name the decision and the evidence threshold: ship the flow because the matched cohort difference exceeds the pre-agreed margin, or extend the test because the interval still includes zero. Limitations are written as plain risks: instrumentation changed mid rollout, one channel dominates the sample, seasonal effects overlap the window. A senior reviewer should be able to reproduce the headline numbers from the package alone. Supervised analysis is apprenticeship in defensibility: the work product is judged by whether another competent analyst would reach the same conclusion from it.

### Packaging analysis so a peer can replay it

A supervised analysis is finished when another competent analyst can replay it from the package alone. Include the question brief with definitions and decision rule, the exact data source and snapshot or query, the cleaning steps with exclusion counts, and the code or tool steps that produced every headline number. Keep the quality log beside the results rather than in a separate message thread, so reviewers meet limitations at the same moment they meet findings. State the method before the result in the summary, and name the checks performed, such as cohort matching, sensitivity windows, and segment breakdowns. Version the package when definitions change, and never silently edit numbers after a meeting. If a finding cannot survive this packaging test, it is not ready for the product manager. Supervision then works as intended: the senior analyst reviews a complete artifact, asks the sharp questions while changes are cheap, and signs off on evidence rather than enthusiasm. Store the package where the team keeps durable project records, not in a personal folder or a temporary chat attachment. When the senior reviewer asks for a number to be recomputed live in the meeting, a complete package turns that moment into a short demonstration instead of a research project. Reproducibility is therefore a social feature as much as a technical one.

## How it works in practice

Redo the onboarding analysis the supervised way. First, write the brief: step definition, matched cohorts by channel, window, and the ship or revert threshold, then get senior sign off. Second, profile the funnel data and log quality issues, including any event renames between flows. Third, compute completion rates with counts and intervals, broken down by channel and device, and run one sensitivity check with a different window. Fourth, assemble the review package: brief, quality log, analysis, limitations, and a recommendation tied to the threshold. Fifth, present to the senior analyst first and revise before the product manager sees it. The headline number may end up smaller than the first draft claimed. It will also survive the meeting, which is the actual deliverable of supervised analysis.

```python
# Cohort rate comparison with counts shown (illustrative)
old = {"started": 1200, "completed": 612}
new = {"started": 1150, "completed": 690}

for name, cohort in [("old", old), ("new", new)]:
    rate = cohort["completed"] / cohort["started"]
    print(name, "completion rate:", round(rate, 3), "n =", cohort["started"])
```

### Comparison

| Stage | Artefact | Senior review checks |
| --- | --- | --- |
| Question brief | Definitions, cohorts, decision rule | Is the comparison matched and decidable? |
| Quality profile | Missingness, duplicates, instrumentation log | Are exclusions reasoned and complete? |
| Analysis | Rates with counts, segments, uncertainty | Method stated before results? |
| Recommendation | Decision plus threshold plus limits | Can a peer reproduce the headline? |

:::warning Common pitfalls
- Comparing unmatched months: Channel and intent mix differ between months and masquerade as flow effects. Match cohorts before comparing rates.
- Raw counts without denominators: Counts rise with traffic and prove nothing about rates. Always show started and completed counts beside percentages.
- Ignoring instrumentation changes: Renamed or newly fired events break before and after logic. Profile logging changes as part of the analysis.
- Confident percentages on tiny samples: A jump from one of two to two of two is not a trend. Report counts and uncertainty.
- Skipping senior review: Supervision catches definition errors cheaply. Findings that skip review fail expensively in public.
:::

:::exam-lens Exam focus
- State the supervised analysis sequence: brief, quality profile, analysis, review package, recommendation.
- Define cohort matching and decision thresholds before touching data.
- Name funnel traps: duplicate events, test accounts, timezone shifts, instrumentation changes.
- Require counts, intervals, segment breakdowns, and a sensitivity check behind every headline rate.
:::

## Summary

- Clarify the question, cohorts, and decision rule with senior sign off before analysing.
- Profile data quality and log every exclusion; instrumentation changes are findings.
- Match cohorts, show counts with rates, and state uncertainty and sensitivity checks.
- Package brief, quality log, analysis, and limitations so a peer can reproduce the headline.
- Supervision is a review gate that catches definition errors while they are cheap.
