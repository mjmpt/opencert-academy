---
id: dbmlp-l-2.4b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.4]
lang: en
title: Gate candidate promotion on validation evidence
summary: Separate drift-triggered retraining from model selection, compare candidates against agreed criteria, and preserve a safe rollback path.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: [Challenger, validation checks, SQL alerts]
  - url: https://docs.databricks.com/gcp/en/lakehouse-architecture/deployment-guide/observability
    title: "Phase 9: Design observability strategy"
    checked: '2026-12-19'
    expect: [rollback procedures, performance thresholds]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

## Scenario

A retail demand model has rising error after a supplier changes its product catalog. A monitor alert triggers retraining and produces four candidates. The highest training score belongs to a model that performs poorly on a recent validation period. The ML lead must decide how the workflow selects a candidate and when it is safe to replace the current production version.

## What you need to know

### Treat an alert as a trigger, not a promotion decision

A drift or performance alert indicates that a condition needs investigation. It can notify the team or start an automated retraining workflow, but it does not prove that a new model will be better. A drift signal may reflect a data pipeline change, a seasonal shift, an upstream schema issue, or a genuine change in the target relationship. Retraining before understanding the cause can reproduce the problem or adapt a model to corrupted data.

The retraining workflow should record the reason it started, the source data window, feature version, and code revision. If the trigger is a performance alert, verify that labels are complete and aligned with predictions. If labels arrive late, a recent metric may be unreliable. If the trigger is feature drift, determine whether the changed values are valid and available for future scoring.

Once the input problem is understood, the workflow can train candidate models using the controlled training pipeline. The candidate must be evaluated using a held-out or time-appropriate dataset. It should be compared with the current production model using aligned data and metric definitions. The alert and retraining stages are separate from candidate evaluation and promotion.

### Define acceptance criteria before evaluating candidates

The model owner should define minimum metric thresholds before the candidate search. The criteria may include an overall metric, a threshold-specific measure, slice performance, latency, or business costs. A candidate that improves average accuracy but violates a required recall floor should fail. A model with strong validation score but a substantially higher false-positive rate may exceed operations capacity.

Use the same evaluation split and metric definitions for current and candidate models. If production performance is measured on one time window and candidate performance on another, the difference may be caused by data composition rather than model quality. When labels arrive after the prediction, join them to inference records using the correct prediction timestamp and entity key.

Compare slices when group behavior matters. A broad aggregate can conceal a performance drop for a region, product type, or customer channel. Define the slices and minimum sample size so small groups are not overinterpreted. A custom metric should be reproducible and logged with its calculation version.

### Keep validation and deployment as separate stages

The validation pipeline receives a specific model URI or registered version. It checks metadata, signature, artifact format, dependencies, permissions, metrics, and compliance requirements. If validation passes, the workflow can assign a `Challenger` alias in Unity Catalog or mark the model as ready for comparison. If a check fails, the workflow should stop and report the reason.

The deployment stage decides whether to promote the candidate, compare it with the current `Champion`, or configure a rollout. A candidate can be accepted for a canary but still not become the full production model until live evidence meets the rollout criteria. A promotion decision should record the model version, evaluation data period, metrics, approver, and deployment target.

Keep the previous production version available as a rollback target until the new version is stable. Rollback triggers should be based on observed performance or endpoint-health thresholds, not solely on whether deployment succeeded. Define who receives alerts and how they restore the previous version. The old model may need its own compatible feature definition and serving configuration, so record the relationship between model, features, and endpoint.

### Make automation bounded and auditable

An alert-driven retraining loop can become noisy if every small metric change creates a full training run. Set a threshold, minimum observation volume, cooldown, and deduplication behavior. Add a manual approval step for high-risk models when automated evidence is not sufficient. Record failed training and validation attempts rather than silently retrying indefinitely.

The deployment workflow should accept only a validated model version. Avoid resolving a mutable alias at multiple stages without capturing what it pointed to. Pass the exact version forward. If a new run creates another version during evaluation, it should not change the version being deployed. A clear candidate URI makes the workflow deterministic.

| Stage | Input | Decision |
|---|---|---|
| Alert | Drift or performance metric | Whether to investigate or retrain |
| Training | Validated data and code window | Candidate artifact and run record |
| Validation | Exact candidate version | Pass or fail against predefined checks |
| Promotion | Validated candidate and current champion | Promote, canary, compare, or reject |
| Monitoring | Production predictions, labels, endpoint metrics | Continue serving, alert, or roll back |

## How it works in practice

The retail workflow starts when a drift metric crosses the agreed threshold for sufficient volume. It checks source freshness, launches retraining, and registers each candidate in a staging catalog. A validation task evaluates each exact model version against the same recent holdout and key product slices. The best candidate that meets all acceptance criteria becomes the challenger. If none pass, the current production version stays active and the workflow notifies the owner.

The deployment task receives the challenger version URI, not a generic model name. It deploys to staging, runs an endpoint smoke test, and then uses a controlled production rollout. The monitoring job compares actual outcomes and endpoint health against the defined rollback thresholds. The run record captures the trigger reason, candidate metrics, decision, and deployed version.

## Common pitfalls

- **Promoting the highest training score.** Select on held-out evidence and business thresholds.
- **Treating drift as proof of model failure.** Check data quality and availability before retraining.
- **Comparing candidates on different data windows.** Align inputs, labels, and metric definitions.
- **Using a mutable alias as the only deployment input.** Pass the exact candidate version through validation and deployment.
- **Deploying before validation finishes.** Make promotion depend on explicit pass status.
- **Removing the previous model immediately.** Preserve a tested rollback path until the new version is stable.

## Exam focus

- Separate monitoring triggers, retraining, validation, and deployment decisions.
- Select a candidate using predefined metrics and slice requirements.
- Explain why training score alone cannot justify promotion.
- Pass an exact model version through workflow tasks.
- Plan canary or rollback behavior with measurable thresholds and retained versions.

## Summary

- An alert can trigger investigation or retraining but is not a promotion decision.
- Candidate models require aligned holdout evaluation and defined acceptance criteria.
- Validation should operate on an explicit model version and stop failed candidates.
- Promotion and rollback decisions need measurable evidence and an audit record.
- Preserve the previous version and compatible feature configuration until rollout is stable.
