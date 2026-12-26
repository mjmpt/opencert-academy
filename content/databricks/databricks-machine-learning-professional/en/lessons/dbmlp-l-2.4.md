---
id: dbmlp-l-2.4
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.4]
lang: en
title: Trigger and govern automated model retraining
summary: Connect monitoring signals to retraining while validating each candidate against a stable production model and release criteria.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: ["automatic retraining", "model validation pipeline"]
  - url: https://docs.databricks.com/aws/en/machine-learning/manage-model-lifecycle
    title: Manage model lifecycle in Unity Catalog
    checked: '2026-12-19'
    expect: ["Model aliases allow you to assign a mutable, named reference", "load model version by alias"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A lending team sees a rise in missing income features and a drop in approval-model precision. A data quality monitor and an inference dashboard produce alerts, but the team currently responds by opening a notebook and retraining by hand. The lead wants the alerts to start a controlled training workflow while preventing a weak candidate from replacing the production model automatically.
:::

## What you need to know

### A trigger starts a workflow, not an automatic promotion

Retraining can run on a schedule when new training data arrives at a regular cadence. It can also be triggered by an observed change in input distributions or model performance. Databricks recommends beginning with periodic retraining and moving to triggered retraining when the use case requires it. A triggered path can connect a monitoring query or alert to a workflow through a supported notification or webhook mechanism.

An alert is evidence that a condition was met, not proof that retraining is the right response. A drift alert can reflect a genuine population change, a source schema defect, an incomplete partition, or a measurement error. A performance alert can be delayed until labels become available. Before training, validate that the monitored metric is current, the data window is complete, and the trigger is not repeatedly firing for the same unresolved incident.

Separate the workflow into trigger, data validation, training, evaluation, registration, and deployment decisions. Retraining can create a candidate model without exposing it to production. This separation limits the effect of noisy signals and creates a reviewable record of what happened. It also makes failures visible: an invalid input window should stop before a model is registered as a candidate.

### Compare candidates against a stable reference

Automated retraining must select a candidate using metrics tied to the task. Select the measure before the workflow runs. For imbalanced classification, accuracy may hide poor minority-class behavior. If actions depend on calibrated probabilities, a probability-sensitive measure may matter more than a hard-label metric. For regression, assess an error measure and relevant slices. A candidate should meet minimum quality conditions as well as perform well on the chosen ranking metric.

The comparison data must support a fair decision. Use the same held-out data or a documented temporal evaluation design for both the candidate and the current model. If the task predicts future events, a random split can create leakage across time. If the candidate is selected on one dataset, keep a separate final evaluation where appropriate. Log the data window, metric definition, and candidate run so the comparison can be reproduced.

Use a stable reference for the model that represents production at evaluation time. Unity Catalog model aliases can identify a current deployment role such as `Champion` and a validated challenger such as `Challenger`. A mutable alias lets inference or evaluation workflows refer to the current designated version without embedding a version number in code. If a long development effort must compare against the production version that existed at its start, record and pin that version explicitly. A “latest version” lookup can move during the work.

### Apply a validation gate before deployment

The training task produces a registered model version or URI. A separate validation task loads that candidate and checks required metadata, model format, performance, and selected data slices. It can also verify organizational requirements that are relevant to the model. Only candidates that pass the defined checks receive the status or alias required by the deployment workflow.

Model registration does not itself make a version live. A registered model provides identity, version history, lineage, and governance. The deployment workflow decides whether and how to route traffic to a version. This distinction prevents a common operational mistake: assuming a new version is production simply because it appears in the registry.

The deployment stage may compare the challenger with the current champion offline on held-out data or online through a controlled comparison. For a real-time endpoint, gradual rollout or A/B testing can collect evidence under production traffic. The choice depends on risk, volume, and how quickly reliable labels become available. Keep a rollback target and a defined action when the candidate underperforms.

| Signal or workflow stage | Purpose | Gate before moving forward |
|---|---|---|
| Drift or quality alert | Identify a condition for investigation or retraining | Confirm metric freshness, source health, and data window |
| Training job | Create a candidate using approved data and code | Check data completeness and record lineage |
| Candidate evaluation | Compare model quality and selected slices | Apply predefined metric thresholds against a stable baseline |
| Model registration | Record the candidate version and provenance | Confirm metadata and governed model location |
| Deployment comparison | Assess candidate under offline or online conditions | Require approval or policy conditions for promotion |
| Alias or traffic update | Make a version available to workloads | Retain rollback path and verify endpoint behavior |

### Make triggered workflows safe to operate

Retries should be safe. A retraining job may fail after some artifacts have been written. Give each run an identifier, keep data windows and code revisions in its record, and avoid treating partial outputs as validated candidates. If a job can be triggered repeatedly by one alert, use deduplication or an incident state so multiple concurrent retraining runs do not race to promote different versions.

Set limits for compute, retries, and concurrent runs according to the workload. Include notifications for validation failure and retraining failure. Preserve failed run evidence for diagnosis. Model quality, endpoint health, and data quality are separate concerns. An endpoint can be healthy while the model's predictions become less useful. A model can remain statistically good while an endpoint's latency or error rate violates its service requirement.

## How it works in practice

The lending team's monitor writes daily data quality and model metrics. A scheduled SQL alert checks whether the agreed missing-feature rate or a quality measure crosses its threshold. The notification calls a controlled workflow trigger. Before training, the workflow confirms that the relevant source partitions are complete and that the monitor result refers to the current data window.

The training job reads the approved training period, logs an MLflow run, and registers a candidate model version in Unity Catalog. The validation job loads that version by its recorded URI and compares it with the version referenced by the current production alias. It evaluates a fixed test window, overall performance, and selected customer segments. If required checks pass, the version receives a challenger alias. If a check fails, the workflow writes a failure status and notifies the model owner without changing production traffic.

```text
Monitor metric -> threshold alert -> workflow trigger
     -> validate source window -> train candidate -> register version
     -> compare candidate with production reference
     -> pass: controlled rollout | fail: notify and retain current version
```

For a candidate that passes offline checks, the deployment workflow starts with a small traffic share or performs another approved comparison. It monitors endpoint errors, latency, and model-quality evidence as labels become available. The release policy then increases traffic or restores the previous version. The alias or endpoint configuration is updated only by the deployment workflow, which records the version, approval, and reason.

If the alert was caused by a broken upstream source, the source validation stage stops retraining and opens an operational incident. This is preferable to training on incomplete data and producing a new candidate that appears to be a model problem. After the source is repaired, the team can rerun the workflow against a complete window and preserve both run records.

### Worked example: Treat a trigger as the start of evaluation

A model registry update starts a workflow after a candidate version is created. The trigger proves that the event was observed; it does not prove that the candidate passed acceptance or should receive production traffic. The workflow first reads the candidate identity and compares it with a stable reference on the same evaluation data and defined metrics. It checks that the evaluation dataset is complete, the model signature matches the expected input, and the comparison includes the relevant segments. If required labels are delayed, the workflow uses only metrics that can be supported at that point and keeps a later quality check scheduled.

A validation gate records the candidate, reference, data snapshot, metric results, thresholds, and evaluation time. A failure leaves the candidate available for investigation but blocks promotion. Passing the gate produces a release decision for an authorized owner; the trigger does not grant deployment permission. Before any deployment, the workflow verifies its target, identity, endpoint configuration, and artifact version. Post-deployment checks confirm endpoint readiness and a synthetic request. Monitoring then tracks serving errors and later outcome quality, which answer different questions than pre-deployment evaluation.

The operational design also accounts for duplicate or delayed events. A retried trigger should not create repeated promotion actions, and a later event should not silently replace the candidate under review. The workflow stores a run identifier and resolved artifact version, uses bounded retries for transient failures, and sends unresolved cases to an owner. If a data or configuration check fails, the team records the failed condition and does not convert it into an automatic pass. These controls keep event automation repeatable while leaving release authority with the documented approval process.

:::predict A registry event starts evaluation for candidate version 24, but its label coverage is only 62% against a required 90% gate; what should happen before any deployment?
Record the candidate, evaluation window, label coverage, and failed gate; keep the candidate from promotion and route the evidence to its owner. The trigger starts validation but does not override the acceptance threshold or grant deployment approval.
:::

:::warning Common pitfalls
- **Promoting every retrained model immediately.** Separate candidate creation, validation, comparison, and deployment.
- **Triggering on a stale or incomplete monitor result.** Validate metric timestamps and source completeness before training.
- **Selecting on accuracy alone for an imbalanced task.** Choose measures that reflect the decision costs and probability use.
- **Comparing against a moving latest model version.** Record the intended production alias or pin the reference version.
- **Allowing duplicate alerts to race.** Make runs identifiable and control concurrent triggers and promotion.
- **Confusing registry presence with live deployment.** Verify aliases, endpoint configuration, traffic, and a real request after promotion.
:::

:::exam-lens Exam focus
- Distinguish scheduled retraining from alert-triggered retraining.
- Design workflow stages that validate data and the candidate before deployment.
- Select model candidates with agreed metrics and comparable evaluation data.
- Use a stable production reference when evaluating a candidate over time.
- Explain why registration and deployment are separate lifecycle steps.
:::

## Summary

- Monitoring signals can start a retraining workflow, but do not by themselves justify promotion.
- Validate source completeness and alert freshness before training.
- Compare candidates using suitable metrics, selected slices, and a stable reference model.
- Registering a model version records it; a separate workflow controls deployment.
- Retraining automation needs run control, failure notification, and rollback behavior.
- Post-deployment checks should cover model quality and endpoint health separately.
