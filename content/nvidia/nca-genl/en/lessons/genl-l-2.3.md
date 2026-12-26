---
id: genl-l-2.3
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-2.3]
lang: en
title: "Visualising analysis results clearly"
summary: "Chart choice is claim choice: comparison, trend, relationship, distribution, or exact values. Bars start at zero; every chart states units, population, and window. Titles carry the honest claim; annotations mark the segment under discussion. Estimates from samples need counts and uncertainty beside the visual pattern. Reproducible chart code and data lineage make figures auditable artefacts."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["ai risk management framework"]
  - url: https://docs.nvidia.com/deeplearning/frameworks/
    title: "NVIDIA Deep Learning Frameworks (NVIDIA)"
    checked: 2026-12-10
    expect: ["pytorch", "tensorflow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Your analysis finds that retrieval errors concentrate in one document type, but the draft slide uses a truncated axis that makes a two percent gap look like a collapse. The senior analyst stops the review and asks you to rebuild the visualisation honestly. The numbers are fine. The picture is the problem, and pictures are what the room remembers.
:::

:::predict A draft chart shows completion increasing from 42% to 45% with bars that start at 40%. The first week has 2,000 starts and the second has 180; the title says “Completion is surging.” What specific corrections make the figure support a fair review?
Use a zero baseline for the bars, replace the promotional title with a descriptive claim that names the population and dates, and show counts alongside rates. Add uncertainty or a clear small-sample caveat for the 180-start week, and attach the exact values and filter definitions.
:::

## What you need to know

### Chart choice follows the question

Each chart type answers a different question. Bar charts compare categories and need a zero baseline. Line charts show change over time and warn against invented continuity between sparse points. Scatter plots show relationships between two numeric variables and reveal clusters and outliers. Histograms show distributions and expose skew that averages hide. Tables remain best when exact values matter more than patterns. Choosing the chart is choosing the claim: a line chart claims trend, a bar chart claims ranking, a scatter claims association. Specialised visualisation software such as notebook libraries and BI tools implement these forms well, but no tool chooses the claim for you. State the question in the title, because a title that names units, population, and window prevents the most common misreading before it starts.

### Honest axes and scales

Honest visualisation obeys a few non negotiable rules. Bar charts start at zero, because length is the encoding and truncated axes manufacture differences. Line charts may zoom, but the axis range must be visible and stated. Percentage points and percent change are different claims and must never share an unlabeled axis. Dual axes invite false impressions and need explicit justification. Log scales belong to data spanning orders of magnitude, with the transformation stated in the title or caption. Colour encodes categories or values, never decoration, and palette choices must survive colour vision deficiency and greyscale printing. Annotation marks the finding: the segment, date, or threshold the text discusses. A chart without labels for units and window forces readers to guess, and guessed charts get quoted wrongly in the next meeting.

### Design for the decision

A visualisation inside an analysis serves a decision, so design begins from the audience action. Executives need the headline pattern with its magnitude and caveat in one view. Analysts need distributions, segments, and sample sizes. Both need titles that carry the conclusion honestly: completion rate by channel, matched cohorts, March window. Sorting bars by value, highlighting the segment under discussion, and adding reference lines for targets or baselines turn a data display into an argument. Error bars or interval bands belong on estimates from samples, because a point estimate without uncertainty invites false precision. Keep chartjunk out: gridlines light, labels direct, legends only when colour needs decoding. The test is the five second read: a busy reader should extract the correct claim in five seconds and the caveat in thirty.

### Tools and reproducibility

Specialised software matters because it makes charts reproducible artefacts instead of screenshots. Notebook charts save code beside data, so a reviewer can regenerate the figure after a dispute or a data refresh. BI dashboards add shared definitions, though they also add aggregation layers that must be documented. Whichever tool wins, the figure needs a data lineage note: source tables, filters, date window, and definitions. Save the underlying aggregated numbers beside the chart so exact values can be checked without reverse engineering pixels. Version the chart with the analysis. Visualisation is publishing, and publishing carries the same duty as analysis: the artefact must stand up after the author leaves the room. Teams that treat charts as decoration discover their errors quoted back months later, with the axis choices attached.

### The five second and thirty second chart tests

Test every chart twice before it enters a review. The five second test asks what claim a busy reader extracts at a glance. If the title, the highlighted segment, and the axis together do not deliver the intended claim in five seconds, the chart will be quoted wrongly in the next meeting. The thirty second test asks what caveat, count, or uncertainty the reader finds on closer inspection. Sample sizes beside rates, intervals on estimates, and a visible axis range belong to this second layer. Follow both tests with a data table holding the exact numbers behind the picture, so any disputed value can be checked without estimating pixel positions. Print the chart in greyscale once during review, since colour dependent encoding that collapses in print will also collapse for some readers on screen. Charts that pass both tests and ship with their numbers attached become trusted evidence. Charts that fail become decorations with error bars missing.

## How it works in practice

Rebuild the misleading slide properly. First, write the title as the claim with population and window: retrieval error rate by document type, support corpus, last thirty days. Second, choose a bar chart starting at zero, sorted descending, with counts beside each bar and the overall rate as a reference line. Third, annotate the segment the analysis discusses and add the sample size note. Fourth, produce the underlying table with exact counts so any number in the chart can be verified. Fifth, regenerate the figure from saved code in the specialised tool the team uses, and file code, data note, and figure together. The honest chart may look less dramatic, and that is precisely its value: the room now argues about the real two percent gap and the document type driving it, instead of about an axis trick.

```python
# Data behind a bar chart: completion rate by channel (illustrative)
channels = [
    {"channel": "organic", "started": 640, "completed": 410},
    {"channel": "paid", "started": 510, "completed": 265},
    {"channel": "partner", "started": 180, "completed": 126},
]

for row in channels:
    rate = row["completed"] / row["started"]
    print(f"{row['channel']}: {rate:.1%} (n = {row['started']})")
```

### Comparison

| Chart | Question it answers | Honesty rule |
| --- | --- | --- |
| Bar chart | How do categories compare? | Zero baseline, sorted or grouped sensibly |
| Line chart | How does the measure move over time? | Show axis range, do not invent continuity |
| Scatter plot | How do two numeric measures relate? | Label units, mark outliers honestly |
| Histogram | How are values distributed? | State bin width, show the tails |
| Table | What are the exact values? | Include counts and definitions |


```oca-lab
{
  "id": "genl-2-3-chart-review-branch",
  "type": "branch",
  "title": "Repair the completion chart",
  "prompt": "Check the chart encoding and then decide what evidence belongs beside the result.",
  "start": "axis",
  "nodes": {
    "axis": {
      "prompt": "A completion chart shows 42% and 45% as tall bars because the axis begins at 40%. Which revision should be made first?",
      "choices": [
        {
          "label": "Keep the truncated axis and add a note that the bars are magnified for readability.",
          "verdict": "avoid",
          "outcome": "The visual exaggeration remains",
          "explain": "A note does not undo the length encoding. A bar chart should start at zero so apparent bar size does not overstate a three-point difference."
        },
        {
          "label": "Set the bar axis to zero and use a descriptive title that states the population and reporting dates.",
          "next": "sample",
          "verdict": "best",
          "outcome": "The chart communicates scale and scope honestly",
          "explain": "A zero baseline preserves the meaning of bar length. A title naming population and dates prevents the result from being read as a timeless or universal claim."
        }
      ]
    },
    "sample": {
      "prompt": "The second week has 180 starts, compared with 2,000 in the first week. What should accompany the rates before the slide is reviewed?",
      "choices": [
        {
          "label": "Show only percentages so the chart stays uncluttered and the comparison looks consistent.",
          "verdict": "avoid",
          "outcome": "The small denominator is hidden",
          "explain": "A percentage without its count conceals how much evidence supports it. The two weeks do not have comparable precision when their start counts differ so sharply."
        },
        {
          "label": "Show the start and completion counts, state the smaller sample, and include uncertainty or a clear caveat for the weekly estimate.",
          "verdict": "best",
          "outcome": "Readers can judge the estimate's support",
          "explain": "The second rate is based on far fewer observations. Counts and uncertainty make the sample difference visible and discourage treating a noisy estimate as a firm trend."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Truncated bar axes: Starting bars above zero manufactures differences. Bars encode length from zero, always.
- Percent versus percentage points: A rise from two to four percent is two points and a doubling. Label which claim the chart makes.
- Titles that hide the window: Charts without population and date get quoted as timeless truths. Put both in the title.
- Averages without distributions: A mean bar hides skew, tails, and sample size. Add counts, intervals, or a distribution view.
- Screenshots without lineage: A pasted picture cannot be regenerated or audited. Save chart code, filters, and source note together.
:::

:::exam-lens Exam focus
- Match chart types to questions: bars for category comparison, lines for time, scatter for relationships, histograms for distributions.
- State honesty rules: zero baselines for bars, labelled units and windows, declared transformations.
- Design for the decision: titles carrying the claim, counts beside rates, uncertainty shown on estimates.
- Require reproducible artefacts: chart code, source note, and underlying numbers filed together.
:::

## Summary

- Chart choice is claim choice: comparison, trend, relationship, distribution, or exact values.
- Bars start at zero; every chart states units, population, and window.
- Titles carry the honest claim; annotations mark the segment under discussion.
- Estimates from samples need counts and uncertainty beside the visual pattern.
- Reproducible chart code and data lineage make figures auditable artefacts.
