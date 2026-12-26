---
id: pmle-l-5.1
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-5.1]
lang: en
title: "End to end ML pipeline architecture: stages, artefacts and gates"
summary: "Pipelines chain lifecycle stages as contracts. Artefacts carry versions between stages. Evaluation gates hold promotion authority. Triggers need idempotent run identity. Failure behaviour is part of the design."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/pipelines/introduction
    title: "Introduction to Gemini Enterprise Agent Platform Pipelines (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini Enterprise Agent Platform Pipelines"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A churn model lives as a notebook, a manual SQL run and a wiki page with deployment steps. Every monthly refresh depends on one analyst remembering the order of operations. The ML lead commissions an end to end pipeline: scheduled feature builds, training, evaluation gate, registry promotion, deployment and monitoring hooks, with artefacts flowing between stages. The design review must settle stage boundaries and failure behaviour before anyone writes pipeline code.
:::

## What you need to know

### Stages as contracts between teams

An end to end pipeline chains the ML lifecycle stages into one rerunnable definition: data ingestion or feature build, preprocessing, training, evaluation, registration, deployment and monitoring setup. Each stage consumes artefacts from the previous stage and produces named outputs, such as a dataset artefact, a trained model artefact and an evaluation report. Agent Platform Pipelines provides the orchestration surface for defining those stages as components with inputs and outputs. Stage contracts let teams own one stage deeply while the pipeline guarantees the order and carries the artefacts.

Artefact discipline is the difference between a pipeline and a script with pauses. Dataset artefacts carry version identifiers. Model artefacts carry the run and data lineage from the experiment record. Evaluation reports carry the metric values the promotion gate reads, rather than gate logic scraping logs. When a stage fails, its contract states whether downstream stages stop, which is almost always the right default for training and promotion stages. Manual intervention then becomes a deliberate rerun of a named stage, not folklore about which notebook cell to rerun.

### Gates where quality decides promotion

Evaluation gates are pipeline stages with authority. A gate compares candidate metrics against thresholds and the incumbent baseline, then allows or blocks registration and deployment. Thresholds should encode the business decision: recall at the operating budget, error against the incumbent on the same period, segment floors for protected or important groups. A gate that only checks the job completed successfully promotes broken models on schedule. A gate that checks quality promotes models on evidence and files a failing report when it blocks.

Human approval gates fit high impact changes. Promotion to full traffic, a new feature source and a cost shape increase can each require a named approver in the pipeline run. Automated gates handle routine evidence. Human gates handle consequence. Record both decisions in the run record. The exam expects pipeline designs to include evaluation and approval gates between training and serving, and it penalises designs where deployment follows training automatically with no quality authority in between.

### Triggers, schedules and failure behaviour

Pipelines run on triggers: schedules for periodic retraining, events for new data arrival, and manual runs for investigations. Cloud Scheduler style timing fits calendar cadences. Event sources such as Pub/Sub messages fit data ready signals. Each trigger type needs the same idempotency discipline: a repeated trigger for the same data window should produce the same artefacts or be recognised as a duplicate run. Run identifiers tied to data windows prevent double promotions from overlapping schedules.

Failure behaviour per stage completes the architecture. Transient infrastructure failures retry within policy. Data validation failures stop the run and alert the data owner. Evaluation gate failures stop promotion and notify the model owner with the report attached. Deployment failures roll traffic back to the incumbent through the rehearsed path. A pipeline design that lists only the happy path has specified half a system. The other half, failure and recovery per stage, is what operators actually run.

## How it works in practice

The pipeline sketch below names stages and artefacts in order. The lead reviews contracts and gates on this sketch before component code exists.

```text
Pipeline sketch: churn-refresh
1. build_features      -> feature_table_v2026_10 (dataset artefact)
2. train_model         -> model artefact + experiment run id
3. evaluate_candidate  -> evaluation report with gate metrics
4. gate_check          -> pass or block, with incumbent comparison
5. register_model      -> registry version (only on gate pass)
6. deploy_candidate    -> traffic slice on the endpoint
7. enable_monitoring   -> model monitor job for this version
```

Walk the sketch stage by stage in review. Each arrow is an artefact with an owner and a version identifier, so a failed stage can be rerun without rebuilding its inputs. The gate stage reads the evaluation report artefact, which keeps quality authority explicit. Registration happens only after the gate passes, and deployment references the registered version chosen by the gate. Monitoring enablement closes the loop for the new version. Any stage the team cannot describe as an input artefact, an output artefact and a failure behaviour is not ready to implement.

Stage failure ownership deserves explicit naming because pipelines fail at boundaries between teams. The feature build stage belongs to the data owner, whose response to a schema failure is a ticket with the validation report and the affected sources. Training failures belong to the model owner with experiment records attached. Gate blocks belong to the model owner and product approver jointly, because the report may reveal a data problem, a modelling problem or a threshold policy problem. Deployment failures belong to the platform owner with traffic state preserved for rollback. Alert routing follows those owners rather than a single pipeline channel, and each alert carries run, artefact and gate identifiers so the first responder never starts by asking which run failed. Recovery actions likewise stay stage scoped: rerun the feature build after a source fix without retraining, rerun evaluation after a threshold policy correction without rebuilding features, and redeploy the incumbent after a deployment fault without touching training. This discipline keeps blast radius small and post incident work short. Pipelines designed this way become operating systems with named responsibilities, while pipelines designed as monoliths become shared blame generators during the incidents that matter most.

### Comparison

| Stage | Artefact produced | Gate or failure rule |
| --- | --- | --- |
| Feature build | Versioned feature table | Schema failure stops the run |
| Training | Model artefact with run id | Job failure alerts model owner |
| Evaluation | Report with decision metrics | Gate compares incumbent and thresholds |
| Gate check | Pass or block decision recorded | Failing gate blocks registration |
| Deployment | Traffic slice on endpoint | Failure restores incumbent traffic |

Stage contracts, artefact identifiers and gate authority are the architecture. Code choices inside stages matter less than the boundaries between them, because boundaries decide who owns failures and where quality authority sits. Design the boundaries first, then implement stages inside them with standard patterns.

### Incident review: resolve the competing explanations

A scheduled pipeline starts twice for the same business date after an operator retries a delayed trigger. Both runs train successfully, and one registers a candidate before the other finishes. A team member attributes the duplicate to a scheduler defect; another notes that the pipeline has no stable run key. Inspect trigger timestamps, input snapshot identifiers, pipeline run IDs, registry versions and promotion records. If both executions use the same date and source snapshot, the design must make duplicate handling explicit even if the scheduler behaved as designed. Derive a stable identity from the intended data window and relevant source versions, then ensure registration and promotion check that identity. Do not collapse distinct data snapshots just because they share a calendar date. Separate retryable stage failure from a completed promotion so a rerun resumes safely without creating a second release. Gate outputs should include evaluation evidence and the exact candidate artefact. Test a failed gate, an interrupted run and duplicate triggers before relying on the schedule. The pipeline is operationally correct only when its recovery and failure paths preserve the same promotion policy as its successful path.

:::predict Two runs for one date finish with different registry versions after an operator retry. Which pipeline control is missing?
A stable run identity tied to the data window and source versions, enforced at registration and promotion. Scheduler retries are normal; the pipeline must distinguish a safe retry from a second promotion.
:::

:::warning Common pitfalls
- A pipeline that is a notebook with pauses and no artefact contracts.
- Deployment following training with no quality gate in between.
- Gate logic scraping logs instead of reading an evaluation report.
- Overlapping triggers promoting twice from the same data window.
- Happy path only designs with no per stage failure behaviour.
:::

:::exam-lens Exam focus
- Chain lifecycle stages with named artefacts between them.
- Place evaluation gates with authority to block promotion.
- Use human approval for high impact changes.
- Tie run identity to data windows for idempotency.
- Specify failure behaviour per stage.
:::

## Summary

- Pipelines chain lifecycle stages as contracts.
- Artefacts carry versions between stages.
- Evaluation gates hold promotion authority.
- Triggers need idempotent run identity.
- Failure behaviour is part of the design.
