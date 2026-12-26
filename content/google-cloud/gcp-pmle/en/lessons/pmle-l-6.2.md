---
id: pmle-l-6.2
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-6.2]
lang: en
title: "Model monitoring: skew, drift and alert thresholds"
summary: "Skew compares against training, drift against past production. Distance scores compare feature distributions numerically. Windows balance reaction speed against noise. Thresholds need replay evidence from real incidents. Alerts must route to owned decisions."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-monitoring/overview
    title: "Introduction to Model Monitoring (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Monitoring"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-monitoring/monitor-explainable-ai
    title: "Monitor feature attribution skew and drift (Google Cloud)"
    checked: 2026-12-10
    expect: ["Monitor feature attribution skew and drift"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/evaluation/introduction
    title: "Model evaluation in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model evaluation in Gemini platform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A fraud model trained before a payments migration slowly loses precision, while dashboards show green because traffic volume is normal. The ML lead enables model monitoring with a training baseline, production windows and alert thresholds on the features the model weights most. The first alerts fire on a harmless campaign spike. She tunes objectives and thresholds from evidence, separating real drift that needs retraining from noise operations can absorb.
:::

## What you need to know

### Baselines, windows and distance measures

Model monitoring compares production feature and prediction distributions against a baseline. For skew detection the baseline is the statistical distribution in the training data. For drift detection the baseline is the distribution seen in production over a past window. The platform documentation describes calculating distributions for categorical and numerical features and scoring distance with L infinity for categorical features and Jensen Shannon divergence for numerical features, then alerting when the score exceeds a threshold you set. Those mechanics matter because threshold debates need a defined measurement behind them.

Window choice shapes sensitivity. Short windows react fast and alarm on campaigns. Long windows smooth noise and delay detection. Sliding windows over recent production data balance freshness against stability. Record window, baseline identity and distance method per monitored feature, so an alert can be reproduced and challenged. Monitoring the wrong window produces either alert fatigue or silent decay, and both outcomes teach teams to ignore the system that was supposed to protect them.

### Choosing objectives and thresholds from evidence

Monitor the features and outputs that carry decision risk: high importance features, prediction distributions and, where enabled, feature attribution distributions. Explainable AI monitoring extends skew and drift detection to attributions, catching behaviour changes that raw feature distributions miss. Thresholds should start from observed variation. Replay historical production windows with known incidents and quiet periods, then set thresholds that fire on the incidents without firing on normal campaign noise. Record the replay evidence beside the threshold.

Alert response matters as much as detection. Each alert runbook states the first checks: feature pipeline health, recent deployments, known business events and segment breakdown. A drift alert caused by a broken feature job needs a data fix. A drift alert caused by a real population shift needs retraining evaluation. A drift alert caused by a campaign needs acknowledgement with an expiry. Tuning thresholds without runbooks produces faster confusion rather than faster recovery.

### From alert to decision

Monitoring alerts feed decisions through the same gates as scheduled retrains. Sustained drift in weighted features with a plausible cause starts a pipeline run. Performance decay on matured labels provides the decisive evidence. Benign drift documented with a business explanation updates baselines deliberately, with the change recorded so future comparisons know the reference moved. Baseline updates are model governance decisions, because a moved baseline makes yesterday drift invisible by definition.

Monitoring coverage needs periodic review. New features, new segments and new model versions require monitoring updates in the promotion checklist from the rollout lessons. Attribution monitoring, where enabled, catches cases where inputs stay stable while the model uses them differently after retraining. The exam expects candidates to connect monitoring objectives to retraining triggers and incident diagnosis, rather than listing drift detection as an isolated dashboard feature.

## How it works in practice

The monitoring job sketch names baseline, window and alert policy per objective. The lead reviews the sketch against the incident history before enabling alerts.

```text
Model monitor objectives: fraud-model-v7
Baseline: training distributions, fraud_features_v3
Window: sliding 7 day production window
Numerical features: Jensen Shannon divergence alert
Categorical features: L infinity distance alert
Attribution drift: enabled where explanations are on
Runbook: data health, deployments, business events, segments
```

Replay the objectives over the payments migration period and confirm the alert fires during the harmful drift and stays quiet through the benign campaign from last quarter. Adjust thresholds only with that replay evidence attached, and record the threshold change in the model change log. Wire the alert route to the runbook owners: data issues to the pipeline owner, behaviour drift to the model owner, deployment correlation to the platform owner. After the first month, review alert counts by objective and prune noisy objectives with documented rationale. Monitoring earns trust by firing rarely and correctly.

Threshold replay deserves a protocol because alert tuning by opinion oscillates between fatigue and blindness. The team assembles historical windows covering known incidents, benign campaigns and quiet periods, computes distance scores for each candidate feature and prediction distribution, then chooses thresholds separating harmful movement from absorbable noise with margin. Results attach to the monitoring configuration change, including the windows used and the false alert rate accepted. Attribution objectives get replayed the same way where explanations are enabled, catching behaviour shifts that feature replay misses. Window length choices join the replay: short windows that fire on every campaign get lengthened or suppressed by business event awareness, while long windows that miss the migration incident get shortened for weighted features. Post deployment, alert outcomes feed a monthly review counting firings by objective, true issues found and benign expiries. Objectives firing benignly every cycle lose their alerting status or gain documented suppression rules tied to known events. Monitoring thus improves like a classifier under governance, with precision and recall reviewed explicitly. The alternative, thresholds copied from examples, guarantees either noise or silence, and both teach operators to distrust the one system designed to notice decay first.

Alert ownership needs a rota reality check. Thresholds tuned in a project room fail when the engineer receiving a 03:00 drift alert has no runbook section for that objective. Each monitoring objective therefore names a primary owner, a deputy and the first three checks with links to dashboards and recent changes. Ownership rotates with the on call schedule, and objective reviews happen when rotation exposes an alert nobody can action. Coverage gaps found this way enter the backlog as monitoring debt with the same priority as model debt. A monitor nobody owns is a dashboard decoration, however sophisticated its distance metrics.

### Comparison

| Signal | Baseline | Typical decision |
| --- | --- | --- |
| Feature skew | Training distribution | Data or serving parity fault suspected |
| Feature drift | Past production window | Population change, investigate cause |
| Prediction drift | Past production predictions | Behaviour change, check deployments |
| Attribution drift | Training or past attributions | Model behaviour shifted, evaluate |
| Alert fatigue pattern | Repeated benign firings | Retune thresholds from replay evidence |

Monitoring is a measurement system with thresholds, baselines and runbooks. Distance methods and windows define the measurement, replay evidence sets thresholds, and runbooks convert alerts into routed decisions. Drift detection then feeds retraining and incident processes instead of decorating dashboards.

:::predict A feature drift alert fired for 11% of requests after a partner schema update. Endpoint latency and error rates remain steady, and label-based quality will not be available for four days. Should the team page the serving on-call as a model outage?
No. The evidence points first to a feature or source change, while serving health is stable and quality is not yet measured. Route the alert to the data owner, inspect the changed feature and compare the affected slice with its baseline. Escalate to model or serving owners only if replay or health evidence supports those fault families.

Thresholds should reflect the cost of a miss, the expected baseline variation and the action an alert can cause. For a feature with daily seasonality, comparing a Monday distribution with Sunday may produce a false alarm even when the system is healthy. A rolling window aligned to the business cycle is a better comparison, provided it still detects meaningful change quickly enough. A source schema update is a competing explanation for a shift: inspect transformed values and freshness before calling it population drift. If the source is correct and later labels show rising error, escalate the model response with that evidence. If endpoint latency and errors remain normal, the serving team may not own the first action. Document the baseline period, segment, sample size and threshold rationale. A numeric threshold without a named responder and a defined next check creates dashboard noise rather than operational monitoring.
:::

:::warning Common pitfalls
- Monitoring every feature equally while weighted drivers go unwatched.
- Thresholds copied from examples with no replay evidence.
- Short windows alarming on every campaign until alerts are ignored.
- Baseline updates made casually, hiding real drift by definition.
- Alerts with no runbook owner or first checks listed.
:::

:::exam-lens Exam focus
- Define skew baselines from training distributions.
- Define drift baselines from past production windows.
- Match distance measures to feature types.
- Set thresholds from replayed incident evidence.
- Route alerts through runbooks to retraining decisions.
:::

## Summary

- Skew compares against training, drift against past production.
- Distance scores compare feature distributions numerically.
- Windows balance reaction speed against noise.
- Thresholds need replay evidence from real incidents.
- Alerts must route to owned decisions.
