---
id: pde-l-4.2b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-4.2]
lang: en
title: "ML operations for data engineers: pipelines, monitoring and feedback loops"
summary: "Pipelines turn notebook rituals into tracked, scheduled runs. Drift monitoring warns before delayed accuracy collapses. Feedback labels need provenance, deduplication, and audits. Retraining triggers balance freshness against stability. Candidates challenge incumbents on recent held out data."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/pipelines/introduction
    title: "Introduction to Vertex AI Pipelines (Google Cloud)"
    checked: 2026-12-10
    expect: ["pipelines"]
  - url: https://cloud.google.com/aiplatform/docs/training/overview
    title: "Training overview in Vertex AI (Google Cloud)"
    checked: 2026-12-10
    expect: ["training"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The churn model launches successfully, then quietly decays. A partner changes a code meaning, feature distributions shift after a pricing change, and support tickets revealing false alarms never reach the training set. Retraining happens when someone remembers, with notebook steps nobody can rerun. The ML platform lead asks data engineering to industrialise the loop: pipeline based preprocessing and training, drift monitoring tied to retraining triggers, and a governed path for feedback labels into the next dataset version.
:::

:::predict After a pricing change, feature distributions move sharply, but delayed outcome labels are not yet available and the last labeled evaluation remains within its agreed range. What is the responsible next action?
Investigate the distribution shift and data pipeline, alert owners, and wait for validated labels before claiming accuracy decay or triggering an unreviewed retrain. Drift is a useful signal, but it does not by itself prove degraded outcomes.
:::

## What you need to know

### Pipelines industrialise preparation and training

Vertex AI Pipelines orchestrate ML workflows as directed acyclic graphs of containerised tasks with input and output dependencies, runnable on a schedule or trigger and tracked per run. For data engineers the pipeline boundary includes dataset creation, feature computation, preprocessing, training invocation, and evaluation registration. Each run records code version, dataset version, parameters, and metrics, so a production model traces to exact inputs. Scheduling replaces memory: weekly retraining runs whether or not anyone remembers the notebook. Trigger conditions such as drift alerts or new label maturity can start runs eventfully. Exam stems describing manual notebook processes decaying in production expect pipeline automation with tracked runs. The model algorithm is rarely the weak point in these stems. The process around it is.

### Monitoring watches data before accuracy collapses

ML monitoring tracks input feature distributions, prediction distributions, and where labels arrive, live feedback quality. Drift detection compares current features against training baselines and alerts when distributions move beyond thresholds, which catches code meaning changes and population shifts early. Data quality monitoring flags missing or out of range values that preprocessing would choke on in production. Delayed labels mean accuracy itself is measured late, so proxy signals such as prediction volume and feature drift carry the early warning duty. Monitoring design belongs with the preparation contract: thresholds derive from training distributions and business tolerance. Exam options that monitor only infrastructure health miss model decay entirely. Watch the data the model eats, not only the machine it runs on.

### Feedback loops need governance

Production outcomes become future labels, and feedback quality decides whether retraining improves or poisons the model. Support tickets confirming false alarms, payments confirming churn, and clinician overrides are labels with provenance, capture time, and reviewer identity. The loop ingests them through the same dataset versioning discipline as source labels, with deduplication against existing labels and sampling audits for reviewer consistency. Unreviewed feedback streams can encode operator bias into the next model, so sampling and adjudication steps matter. Exam patterns describe models improving offline while drifting in reality because feedback never returns, or degrading because raw feedback entered unfiltered. The governed middle path captures outcomes with provenance and audits them before dataset publication.

### Retraining triggers balance freshness and stability

Retrain too rarely and the model decays. Retrain constantly and behaviour churns, evaluation costs mount, and every model change needs downstream communication. Trigger design weighs scheduled retraining on label maturity cadence, drift threshold breaches, and major source changes such as code remapping. Champion challenge patterns compare a newly trained candidate against the incumbent on recent labelled data before promotion. Rollback holds the previous model ready when candidate behaviour surprises. The data engineer supplies the dataset versions and monitoring signals that make those decisions factual. Exam options that retrain on every new row, or never retrain after launch, fail opposite ends of the same trade. State triggers, candidate comparison, and rollback as one operating loop.

### Shadow deployment for model candidates

Model promotion mirrors pipeline rollout discipline. A candidate trained on the newest dataset version scores live traffic in shadow mode while the incumbent continues serving decisions. Shadow outputs compare prediction distributions, feature drift, and disagreement rates by segment before any customer sees candidate behaviour. Champion challenge evaluation on recent labelled data follows, with promotion criteria stated in advance covering accuracy proxies, stability, and operational latency. Rollback holds the incumbent artifact ready throughout. Exam scenarios that fear silent model degradation after retraining expect shadow evidence, mirroring parser rollout lessons deliberately. Data engineers supply the feature parity checks that make shadowing meaningful: identical point in time features in both paths, or disagreements measure plumbing rather than modelling. Promotion then becomes an evidence event with recorded inputs, and rollback remains a routing change rather than a retraining emergency.

Model monitoring thresholds need calibration against business tolerance rather than statistical reflexes. A drift alert at any detectable shift pages teams for harmless seasonal movement, while a threshold set beyond pain learns of decay from customers. Calibration starts with training distribution bands and observed seasonal ranges, then tightens around features known to carry semantic meaning, such as code lists and economic drivers. Alert reviews measure how often drift warnings preceded measurable performance changes, adjusting thresholds per feature. Delayed labels complicate calibration because accuracy confirmation lags drift signals by weeks, which argues for proxy metrics with known relationships to outcomes. Exam scenarios that describe monitoring ignored as noise test threshold governance, not merely monitoring existence. Pair every drift alert with a prescribed response, update cadence, and owner, then tune from firing history. Monitoring that cries wolf trains the same ignoring behaviour as noisy infrastructure alerts.

## How it works in practice

The weekly pipeline builds a new dataset version, trains a candidate, evaluates on the held out month, and registers the run with its inputs. The Python sketch below defines the pipeline skeleton with dataset and training steps wired by dependency.

```python
from kfp import dsl

@dsl.pipeline(name='churn-weekly')
def churn_pipeline(dataset_uri: str):
    build_data = build_dataset_op(input_uri=dataset_uri)
    train_step = train_op(dataset=build_data.output)
    train_step.after(build_data)
```

Each weekly run now produces a tracked candidate with dataset version and evaluation metrics attached, while drift alerts between runs can trigger an unscheduled build when a partner code change shifts features. Support feedback lands in the label table with reviewer provenance and joins the next dataset version after audit sampling. When a candidate underperforms the incumbent on the held out month, promotion pauses automatically and the incumbent keeps serving. The loop runs on signals and schedules, not on memory.

Shadowing the weekly churn candidate for three days, the team finds prediction drift concentrated in a new tenure segment caused by a feature plumbing change. The candidate fails promotion criteria despite better global metrics, and the plumbing fix precedes the next training run. Incumbent customers see no behaviour change. The pipeline now treats shadowing output as a required promotion artefact, recorded with dataset and model versions for every candidate.

### Comparison

| ML operation | Signal owner | Decision it enables |
| --- | --- | --- |
| Pipeline training runs | Data engineering | Candidate model with recorded inputs |
| Drift monitoring | ML platform | Early warning before accuracy falls |
| Feedback capture | Domain operations | Governed new labels with provenance |
| Retraining triggers | ML lead with data signals | Fresh candidate or stable incumbent |

Treat the model lifecycle as a data pipeline with extra steps. Every manual notebook step is an operational risk.

:::warning Common pitfalls
- Retraining from local notebooks with no tracked dataset version.
- Monitoring server health while feature distributions drift silently.
- Feeding raw production feedback into labels without provenance checks.
- Retraining on every row so behaviour churns without evaluation.
- Promoting candidates with no comparison against the incumbent.
:::

:::exam-lens Exam focus
- Automate preparation and training as tracked pipelines.
- Monitor feature and prediction drift with threshold alerts.
- Govern feedback labels with provenance and audit sampling.
- Trigger retraining from schedules and drift, compare candidates, keep rollback ready.
:::

## Summary

- Pipelines turn notebook rituals into tracked, scheduled runs.
- Drift monitoring warns before delayed accuracy collapses.
- Feedback labels need provenance, deduplication, and audits.
- Retraining triggers balance freshness against stability.
- Candidates challenge incumbents on recent held out data.
