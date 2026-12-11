---
id: pmle-l-6.2c
exam: gcp-pmle
exam_version: "English exam guide PDF at professional_machine_learning_engineer_exam_guide_english.pdf (PDF metadata created 2026-06-25; no version number printed). The certification page also links an older guide, professional_machine_learning_engineer_exam_guide_english_3.1_final.pdf (PDF metadata 2024-09-20, Vertex AI wording, different weights): which one applies to the live exam is to confirm."
objective_ids: [pmle-6.2]
lang: en
title: "Troubleshooting AI solutions: separating data, model and serving faults"
summary: "['AI incidents localise across four fault families.', 'Recent changes and replays identify the layer.', 'Feature drill downs separate data from model faults.', 'Recovery matches the diagnosed layer.', 'Prevention updates gates and monitoring.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Logging overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-monitoring/overview
    title: "Introduction to Model Monitoring (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Monitoring"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-online-predictions
    title: "Get online inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get online inferences from a custom trained model"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Support tickets report wrong risk decisions after a quiet weekend. The model version did not change, traffic volume looks normal and the endpoint health checks pass. The on call engineer works the fault tree: feature freshness, input distributions, serving errors by version, recent pipeline changes and label feedback. Within an hour she finds a partition change that silently starved one feature source. The review produces a troubleshooting sequence the team uses for every AI incident.

## What you need to know

### Start with impact, scope and recent changes

AI incidents begin by bounding impact: which decisions, segments and time window are affected, and whether the fallback path is active. Recent changes list comes next, across model versions, feature definitions, pipeline jobs, traffic splits and data sources. Most AI incidents correlate with a change in one of those layers, and the change list turns guessing into targeted checks. Dashboards labelled by version, feature source and segment make scoping a query instead of a debate. Cloud Logging records from callers, endpoints and pipelines assemble the timeline.

Reproduce with logged instances. A concrete bad request with its feature values, model version and response often identifies the layer in minutes. Replay that instance against the incumbent version and against a staging endpoint with corrected features. If the incumbent answers correctly on the same features, the deployed version or its serving path is implicated. If both answer equally badly on those features, the feature values or the problem definition are implicated. Reproduction discipline beats dashboard staring because dashboards aggregate exactly the distinctions diagnosis needs.

### Fault tree: data, model, serving, caller

Data faults show as freshness breaches, schema drift, null spikes, recoded categories and distribution shifts concentrated in one source. Model faults show as quality decay on correct inputs, segment specific errors and behaviour changes after a version change with stable features. Serving faults show as latency, errors and timeouts with healthy inputs, often version or replica bound. Caller faults show as malformed requests, wrong thresholds and retry storms. Each family has signature signals in logs and monitoring, and the tree assigns the first checks by signature rather than by team preference.

Feature level drill down resolves most data versus model arguments. Compare live feature distributions against training baselines per feature, then replay suspect instances with corrected or incumbent features. Attribution outputs, where available, show whether the model leaned on a corrupted feature. Skew alerts from model monitoring often name the exact feature, converting a vague quality incident into a pipeline ticket with evidence attached. The exam rewards this localisation step over generic retrain reflexes.

### Recovery, rollback and incident learning

Recovery follows diagnosis. Data faults fix the pipeline and backfill honestly under availability rules. Model faults roll back traffic to the incumbent version or block promotion. Serving faults adjust capacity, shape or caller policy. Caller faults fix contracts and thresholds in the calling service. Retraining is a recovery only when data and model evidence support it, and even then it travels through pipeline gates rather than emergency manual deployment, unless the incident policy explicitly authorises a faster path with retrospective review.

Incident learning closes the loop into prevention. Each incident updates monitoring objectives, validation gates, load tests or runbooks with a specific addition tied to the root cause. The partition change incident adds a landing completeness check per source and an alert on feature null movement. Reviews that end with vigilance promises change nothing. Reviews that end with a new gate, metric or runbook step change the next incident from discovery to execution.

## How it works in practice

The incident sequence below is printed in the runbook. The on call engineer works it top to bottom and records evidence per step in the incident channel.

```text
AI incident sequence
1. Bound impact: decisions, segments, window, fallback state
2. List recent changes: model, features, pipeline, traffic, sources
3. Reproduce one bad instance against incumbent and staging
4. Drill features: freshness, nulls, distributions, recoding
5. Check serving: errors and latency by version and replica
6. Decide recovery: data fix, rollback, capacity or caller fix
```

The sequence forces evidence before remedies. Step two prevents the common error of retraining for a deployment fault. Step three creates a concrete artefact the whole incident channel can examine. Step four localises data faults to a named feature and source, which routes the fix correctly. Step five separates serving health from decision quality. Recovery choices at step six reference registry versions for rollback and pipeline gates for retrains, keeping emergency actions governed. File the completed sequence with the incident record and convert root cause findings into gate or monitoring additions before closing the incident.

Runbook evidence quality decides incident speed more than tooling breadth. The sequence in this lesson works because each step produces a named artefact: impact bounds from dashboards, a change list with timestamps, a replayed instance with paired outputs, feature drill down tables and serving signals by version. Incident channels that demand those artefacts in order stop the common failure pattern where opinions about model quality circulate while a data partition fault starves a feature. Recovery verification closes each path with a check: backfilled features validated against serving parity, rollback proven by golden request and version labelled traffic, capacity changes proven by load replay, caller fixes proven by contract tests. Prevention updates attach to the same incident record as owned tickets, such as landing completeness gates, null rate alerts or slice dashboard additions. MTTR improves across incidents because the artefact sequence repeats and the tooling queries get saved. Teams should therefore rehearse the sequence in game days with injected faults across all four families, timing each step and pruning checks that never discriminate. A runbook measured in rehearsal beats a runbook admired in reviews, and AI incidents reward the teams whose diagnosis artefacts already exist before the first ticket arrives.

### Comparison

| Fault family | Signature signals | First remedy |
| --- | --- | --- |
| Data pipeline | Freshness, nulls, recoding in one source | Fix source, honest backfill, validate |
| Model version | Quality shift after deployment on stable inputs | Rollback traffic to incumbent |
| Serving capacity | Latency and timeouts at peak | Capacity, shape or headroom change |
| Caller contract | Malformed requests, threshold errors | Fix caller and contract tests |
| Population change | Broad drift with labels confirming decay | Retrain through pipeline gates |

Troubleshooting AI solutions means localising across data, model, serving and caller layers with evidence per step. Recent change lists, instance replay and feature drill downs identify the layer before remedies start. Recovery and prevention then update gates and monitoring so the same fault class gets cheaper next time.

## Common pitfalls

- Retraining reflexes applied to deployment and data faults.
- Debating dashboards without replaying a concrete bad instance.
- No recent change list across model, features and traffic layers.
- Emergency manual deployments that bypass registry and gates.
- Incident reviews ending with vigilance instead of new checks.

## Exam focus

- Bound impact and list recent changes first.
- Replay logged instances against incumbent versions.
- Localise by feature freshness, distributions and recoding.
- Separate serving health from decision quality signals.
- Convert root causes into gates, metrics or runbook steps.

## Summary

- AI incidents localise across four fault families.
- Recent changes and replays identify the layer.
- Feature drill downs separate data from model faults.
- Recovery matches the diagnosed layer.
- Prevention updates gates and monitoring.
