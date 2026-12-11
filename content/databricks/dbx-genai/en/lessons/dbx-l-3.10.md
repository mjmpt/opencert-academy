---
id: dbx-l-3.10
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.10]
lang: en
title: "Selecting the best model from experiment metrics"
summary: "['Model selection from experiments is threshold filtering over a metric panel.', 'Safety, format, and latency contracts are hard lines for many applications.', 'Quality leadership decides only among candidates that pass hard lines.', 'Fair comparison requires identical inputs and configurations.', 'The selection record names deciding metrics for future revisiting.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
  - url: https://docs.databricks.com/aws/en/mlflow/
    title: "MLflow on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow", "Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

An experiment compares three models on the same labelled set. Model X leads on a generation quality scorer, Model Y trails slightly on that scorer but wins on format compliance and p95 latency, and Model Z is cheapest with frequent safety scorer failures. The application is a strict format workflow with an interactive latency budget. The engineer must pick the winner from the common experiment metrics and the application constraints.

## What you need to know

### Common metrics must be read as a panel

Experiment comparison usually reports quality scorers for correctness or relevance, format or guideline checks, safety scorers, latency, and cost. Reading one metric in isolation produces confident wrong selections. The panel view asks which candidate passes every hard threshold in the application, then leads among survivors. In the scenario, safety failures eliminate Model Z despite its cost advantage, and latency plus format compliance put Model Y ahead of over the quality leader for this workflow. Exam stems give you the panel in prose and expect threshold reasoning. A stem that mentions only the top scorer while hiding a safety or latency failure is testing panel discipline.

### Hard thresholds come from the application contract

Format compliance is a hard threshold when a parser consumes output. Safety thresholds are hard when users are public. Latency budgets are hard when interaction design promises responsiveness. Quality scores are comparative preferences among candidates that pass the hard lines. Stating thresholds before looking at results prevents motivated reasoning after seeing a favourite model lose. Record thresholds from domain one contracts and domain three attributes, then apply them mechanically to the experiment panel. Options that trade away a hard threshold for a quality lead are the standard trap, and they become obvious once thresholds are written down.

### Compare on identical inputs and configurations

Experiment metrics only compare fairly when models face the same labelled inputs, prompts, retrieved evidence, and decoding settings that the application will use. A model evaluated with richer evidence or a tuned prompt it will not receive in production has produced marketing, not evidence. Configuration differences belong in the experiment record beside each score. When a stem describes one model tested on clean data and another on production shaped data, the fair response is to rerun under matched conditions before selecting. This comparability habit also governs prompt and chunking experiments throughout the course.

### The selection record names the deciding metrics

Close the experiment with a record that states the winner, the thresholds applied, the deciding metrics, and the accepted trade-off. In the scenario the record reads: Model Y selected because it passed safety and latency thresholds, led on format compliance, and accepted a small quality scorer deficit against Model X. That sentence lets a future team revisit the choice when thresholds change, such as a latency budget relaxation. It also exposes the reasoning to review. Exam options that crown the highest single scorer without naming thresholds are incomplete decisions, however impressive the number looks in isolation.

## How it works in practice

The example applies threshold filtering before ranking survivors. Thresholds are application facts a team writes down before reading experiment results.

```python
RESULTS = {
    'model-x': {'quality': 0.94, 'format': 0.81, 'safety_fail': 0.01, 'p95_latency_s': 4.2},
    'model-y': {'quality': 0.91, 'format': 0.99, 'safety_fail': 0.0, 'p95_latency_s': 1.8},
    'model-z': {'quality': 0.88, 'format': 0.95, 'safety_fail': 0.08, 'p95_latency_s': 1.2},
}

def survivors(results):
    return [
        name for name, r in results.items()
        if r['safety_fail'] == 0 and r['p95_latency_s'] <= 2.0 and r['format'] >= 0.95
    ]
```

Only Model Y survives all three hard thresholds in the example, so its slightly lower quality score never enters the decision. If two models survived, quality and cost would decide among them. That ordering is the whole lesson. Note also that the example thresholds are application specific values a team derives from its contract, not universal constants. Safety failure tolerance, latency budget, and format requirements differ per application, and the exam supplies them in scenario facts. Write the thresholds first, filter the panel mechanically, and record the deciding metrics. The model with the loudest single number loses to the model that passes the contract. Read failures qualitatively before you reach for a larger model. Sort a sample of bad answers into groups such as missing evidence, wrong evidence, ignored format, unsafe content, and correct content in the wrong tone. Each group points at a different component, and only some groups respond to model choice at all. This sorting step is slow for an hour and fast for the rest of the project, because it stops the team from paying for a bigger model to fix a data problem. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. Experiment panels should publish their configuration beside every score. Prompt version, retrieved evidence snapshot, decoding settings, and dataset version belong in the results table, because a model compared under a richer prompt than its rivals has not won a fair comparison. When configurations differ, the honest next step is a matched rerun rather than rhetorical adjustment of numbers. Reviewers can then audit fairness from the record without interviewing the experimenter. The exam encodes unfair comparisons in clauses about one model receiving cleaner inputs or tuned prompts denied to others. Spotting the mismatch and demanding matched conditions is the assessed reflex in this objective.

### Comparison

| Panel metric | Hard or preference | Scenario consequence |
| --- | --- | --- |
| Safety scorer failures | Hard threshold | Cheapest model eliminated despite low cost |
| Format compliance | Hard for strict parser workflows | Quality leader loses on contract reliability |
| Latency at p95 | Hard under an interactive budget | Slow strong model eliminated for live chat |
| Quality scorer lead | Preference among survivors | Decides only after thresholds pass |

Thresholds are written from the application contract before results are admired.

## Common pitfalls

- Selecting the highest quality scorer while ignoring safety, format, or latency failures.
- Comparing models evaluated under different prompts, evidence, or settings.
- Treating cost as a hard filter when it is a preference among safe survivors.
- Letting a favourite model redefine thresholds after results are seen.
- Skipping the selection record that names deciding metrics and trade-offs.

## Exam focus

- Read experiment metrics as a panel with application hard thresholds applied first.
- Ensure compared models share inputs, prompts, evidence, and settings.
- Eliminate on safety, format, and latency contracts before ranking quality.
- Record the winner with deciding metrics and the accepted trade-off.

## Summary

- Model selection from experiments is threshold filtering over a metric panel.
- Safety, format, and latency contracts are hard lines for many applications.
- Quality leadership decides only among candidates that pass hard lines.
- Fair comparison requires identical inputs and configurations.
- The selection record names deciding metrics for future revisiting.
