---
id: genl-l-2.4
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-2.4]
lang: en
title: "Relationships, trends, and confounding factors"
summary: "Trends and correlations propose; rival explanations must be listed and tested. Confounders such as audience mix can move aggregates without any individual changing. Segment breakdowns and event timelines expose most mimicking factors cheaply. Instrumentation and denominator changes belong in every factor audit. Unresolved ambiguity converts into a recommended test, not a confident verdict."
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
A dashboard shows summarizer satisfaction rising after a prompt change, and the product lead credits the prompt. Your senior analyst notes that a marketing campaign launched the same week and changed the user mix. You are asked to work out which factors could explain the trend and what evidence would separate them.
:::

:::predict After a prompt release, satisfaction moves from 3.8 to 4.1. During the same week a campaign doubles new-user share from 20% to 40%; returning-user satisfaction remains 4.2 and new-user satisfaction rises from 2.2 to 2.3. What conclusion is supported, and what test would separate the prompt effect from audience mix?
The aggregate increase cannot be credited to the prompt from this evidence. The mix shifted substantially while within-group changes were small. Compare the same user cohorts over the same window and use a staged prompt rollout across comparable groups while the campaign continues, with metric and stopping rules set in advance.
:::

## What you need to know

### Correlation is a starting point

Relationships in data come in grades. A trend describes movement over time. An association describes variables moving together across records. Correlation quantifies linear association between numeric variables. None of these, alone, establishes that one variable causes another. Satisfaction rising twice proves timing, not mechanism. The analyst job is to list rival explanations before celebrating a favourite. Common rivals include simultaneous launches, user mix changes, seasonality, pricing changes, instrumentation changes, and selection effects where the measured population itself changed. Each rival implies a different test or data slice. Teams that skip rival listing build roadmaps on coincidences, and the roadmap inherits the coincidence when conditions change.

### Confounders and how to spot them

A confounder is a third factor linked to both the suspected cause and the outcome, creating or masking an apparent relationship. User mix is the classic LLM era confounder: a campaign brings new users whose satisfaction baseline differs, so aggregated satisfaction moves without any user changing their mind. Simpson paradox is the extreme form, where the trend reverses inside every segment. Spotting confounders uses segment breakdowns, timeline overlays of launches and campaigns, and distribution comparisons before and after. Ask what changed in the same week, what population changed, and what measurement changed. The timeline of operational events is an analytical instrument, not administrative trivia. Keep it beside every trend claim.

### Trend analysis done carefully

Careful trend work separates signal from shape. Seasonality repeats on weekly and annual cycles and must be compared like with like. Level shifts after a launch differ from gradual drift, and each suggests different causes. Smoothing helps readers see movement but can hide turning points, so raw series stay available. Regression style adjustments can account for measured confounders, though unmeasured ones remain the analyst honesty obligation. Where randomisation is possible, it settles arguments experiments could have prevented. Where it is not, the report states the strongest rival explanations and the evidence that would discriminate between them. Trend claims graduate from observation to insight only after surviving rival explanations, segment checks, and measurement audits.

### Reporting factors that affect results

The deliverable is a factor list with verdicts. For each candidate factor, state whether it was checked, what the check showed, and what remains uncertain. Factors that affect results include audience mix, seasonality, concurrent launches, pricing, instrumentation, and sample composition. Presenting this list is not hedging; it is the analysis. Decision makers can then price the risk of acting on the prompt hypothesis while the campaign effect is unresolved. Where evidence is genuinely ambiguous, recommend the discriminating test: hold out a segment, delay the next change, or extend the window past the campaign. Associate level judgement includes knowing when the honest answer is a designed test rather than a verdict, and saying so with the factor list attached.

### Designing the test that separates rival explanations

When rival explanations survive segment checks, the deliverable becomes a discriminating test rather than a verdict. Hold the suspected cause constant while the rival runs its course, or stagger the rollout so different groups meet the change at different times. A prompt change can be released to one channel while another channel keeps the old prompt, turning an argument about campaigns into a measured difference. Predefine the window, the metric, and the effect size that would settle the question, and write them down before the test starts. Guard the denominator during the test, since eligibility changes can fake an effect as surely as a real one. Report the test with its factor list attached, including factors ruled out and factors still live. Decision makers can then price the risk of acting early against the cost of waiting for cleaner evidence. That pricing conversation, grounded in a designed test, is senior level judgement at associate scale. Keep the test proportionate to the decision: a short staggered rollout often settles what months of dashboard debate cannot. Document in advance who calls the result, what happens if the test itself is contaminated, and when the window closes regardless of interim readings. Clear stopping rules prevent a discriminating test from quietly becoming another open ended investigation.

## How it works in practice

Investigate the satisfaction trend step by step. First, list every operational event in the trend window: prompt change, campaign launch, pricing note, and any logging change. Second, break satisfaction down by new versus returning users and by acquisition channel, before and after. Third, compare like with like on weekdays and check whether the rise survives inside segments or only in the aggregate mix. Fourth, audit the denominator: who counts as a satisfied respondent may have changed with the campaign. Fifth, write the factor verdict table and recommend the discriminating test, such as holding the prompt constant through the campaign tail. The prompt may deserve some credit. The analysis earns its keep by stating how much credit survives the rival explanations, and what would settle the remainder.

```python
# Segment check: aggregate rise driven by mix shift (illustrative)
# Before: 80 percent existing users at 70 percent satisfaction,
# 20 percent new users at 50 percent. After campaign the mix shifts.
before = 0.8 * 0.70 + 0.2 * 0.50
after = 0.5 * 0.70 + 0.5 * 0.62
print("before aggregate:", round(before, 3))
print("after aggregate:", round(after, 3))
```

### Comparison

| Factor | How it mimics an effect | Check that exposes it |
| --- | --- | --- |
| Audience mix shift | Different users carry different baselines | Segment rates before and after by cohort |
| Seasonality | Calendar cycles repeat outcomes | Compare same weekday or season windows |
| Concurrent launch | Another change shares the timeline | Event timeline overlay |
| Instrumentation change | Measurement itself moved | Logging changelog and definition diff |
| Selection effect | Measured population changed | Denominator and eligibility audit |

:::warning Common pitfalls
- Crediting the favourite change: The change you shipped is the easiest explanation to reach for and often the wrong one. List rivals before crediting.
- Aggregate only reporting: Mix shifts can move aggregates while every segment stands still. Always inspect segment rates.
- Ignoring the event timeline: Launches, campaigns, and logging changes are analytical evidence. Keep the timeline beside the chart.
- Confusing points with percent: Mixing percentage points and percent change inflates claims. State which measure moved and by how much.
- Verdicts without discriminating tests: When rivals remain live, recommend the test that separates them instead of declaring a winner.
:::

:::exam-lens Exam focus
- Define trend, association, and correlation, and state that none alone proves causation.
- Explain confounding and mix shift, including aggregate trends that reverse inside segments.
- List standard rival factors: concurrent launches, seasonality, audience mix, pricing, instrumentation, selection.
- Require segment checks, timeline overlays, and a stated discriminating test for unresolved rivals.
:::

## Summary

- Trends and correlations propose; rival explanations must be listed and tested.
- Confounders such as audience mix can move aggregates without any individual changing.
- Segment breakdowns and event timelines expose most mimicking factors cheaply.
- Instrumentation and denominator changes belong in every factor audit.
- Unresolved ambiguity converts into a recommended test, not a confident verdict.
