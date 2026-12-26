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

:::brief Scenario
A retail demand model has rising error after a supplier changes its product catalog. A monitor alert triggers retraining and produces four candidates. The highest training score belongs to a model that performs poorly on a recent validation period. The ML lead must decide how the workflow selects a candidate and when it is safe to replace the current production version.
:::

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

### Worked example: Bound an event-driven evaluation workflow

A new registered model version emits an event and starts an evaluation workflow. The candidate is not yet a release. The workflow loads a fixed reference dataset, verifies its schema and label coverage, records the model version, and computes the agreed acceptance metrics. A workflow run can fail because the reference is unavailable, the input schema changed, or the candidate missed a threshold. Each outcome is recorded separately so that retrying an infrastructure error does not turn a quality failure into a pass.

When the candidate passes, the workflow creates evidence for review: source revision, model version, dataset reference, metric values, threshold configuration, and run time. A release stage requires an authorized approval and independently confirms the target workspace and deployment identity. It does not infer approval from the event or from a successful evaluation task. After deployment, a bounded smoke check verifies endpoint readiness and a synthetic request. If that check fails, the workflow stops and alerts the owner; it does not loop through unbounded deploy and rollback attempts. The rollback policy and threshold are documented before the trigger is enabled.

The alert route should contain enough context for an operator to reproduce the decision without exposing sensitive request data. It includes the run ID, candidate version, failed stage, and relevant metric summary. If a duplicate event arrives, idempotency controls avoid creating repeated state changes. Delayed labels can update a later quality evaluation, but they do not retroactively convert missing evidence into an approval. Separating trigger, validation, approval, deployment, and post-deployment checks makes the automation auditable and limits its authority.

:::predict A version-created event starts a workflow, but the evaluation run has no label rows for the current period and the release stage is configured to run automatically; what must the owner verify before allowing promotion?
Confirm the defined label-coverage requirement, candidate and reference versions, evaluation evidence, and approval boundary. Missing labels leave quality unverified; the event and successful workflow start do not authorize deployment.
:::

```oca-lab
{
  "id": "dbmlp-2-4b-event-gate",
  "type": "branch",
  "title": "Review an event-triggered model release",
  "start": "event",
  "nodes": {
    "event": {
      "prompt": "A model-version event starts evaluation, but the run contains no current-period labels. The release step is automatic. What should the owner do first?",
      "choices": [
        {
          "label": "Allow the event to promote the candidate because the workflow started successfully",
          "verdict": "avoid",
          "outcome": "An unverified candidate could reach production.",
          "explain": "Workflow start status is not a quality result or release approval. Missing labels leave the relevant evaluation incomplete."
        },
        {
          "label": "Pause the promotion stage and verify label coverage, the required gate, and candidate identity",
          "verdict": "best",
          "outcome": "The candidate remains unpromoted while the missing quality evidence is resolved.",
          "explain": "A trigger records that a version was created; it does not establish model quality. The configured automatic step must respect the defined acceptance evidence.",
          "next": "stage"
        }
      ]
    },
    "stage": {
      "prompt": "The approved label coverage later becomes available and the candidate passes the defined metric gate. What additional check belongs before deployment?",
      "choices": [
        {
          "label": "Retry the promotion loop until the endpoint reports ready",
          "verdict": "avoid",
          "outcome": "Repeated state changes can occur without a bounded decision record.",
          "explain": "Retries should be bounded and tied to a known failure class. Readiness does not replace target and identity verification."
        },
        {
          "label": "Record the evidence and approval, verify target and deployment identity, then run bounded post-deployment checks",
          "verdict": "best",
          "outcome": "Promotion is auditable and deployment authority remains controlled.",
          "explain": "A passed gate supports review; explicit target, identity, approval, and smoke evidence complete the release path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Promoting the highest training score.** Select on held-out evidence and business thresholds.
- **Treating drift as proof of model failure.** Check data quality and availability before retraining.
- **Comparing candidates on different data windows.** Align inputs, labels, and metric definitions.
- **Using a mutable alias as the only deployment input.** Pass the exact candidate version through validation and deployment.
- **Deploying before validation finishes.** Make promotion depend on explicit pass status.
- **Removing the previous model immediately.** Preserve a tested rollback path until the new version is stable.
:::

:::exam-lens Exam focus
- Separate monitoring triggers, retraining, validation, and deployment decisions.
- Select a candidate using predefined metrics and slice requirements.
- Explain why training score alone cannot justify promotion.
- Pass an exact model version through workflow tasks.
- Plan canary or rollback behavior with measurable thresholds and retained versions.
:::

## Summary

- An alert can trigger investigation or retraining but is not a promotion decision.
- Candidate models require aligned holdout evaluation and defined acceptance criteria.
- Validation should operate on an explicit model version and stop failed candidates.
- Promotion and rollback decisions need measurable evidence and an audit record.
- Preserve the previous version and compatible feature configuration until rollout is stable.
