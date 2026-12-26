---
id: pmle-l-5.2
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-5.2]
lang: en
title: "Automating retraining: schedules, drift triggers and quality triggers"
summary: "Schedules set the retraining freshness floor. Drift alerts open investigations, not promotions. Fresh label decay is decisive evidence. Guardrails separate signal from transient noise. Gates retain authority after any trigger fires."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/pipelines/introduction
    title: "Introduction to Gemini Enterprise Agent Platform Pipelines (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini Enterprise Agent Platform Pipelines"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-monitoring/overview
    title: "Introduction to Model Monitoring (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Monitoring"]
  - url: https://docs.cloud.google.com/scheduler/docs/overview
    title: "About Cloud Scheduler (Google Cloud)"
    checked: 2026-12-10
    expect: ["About Cloud Scheduler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A demand forecasting model degrades after a promotion campaign changes ordering patterns, but the monthly retrain is two weeks away. The ML lead designs retraining triggers beyond the calendar: scheduled refreshes as the floor, drift alerts from model monitoring as an early warning, and performance decay on fresh labels as the decisive signal. Each trigger needs a threshold, an owner and a guard against retraining on broken data.
:::

## What you need to know

### Calendar retraining as the floor, not the ceiling

Scheduled retraining guarantees a minimum refresh cadence matched to label delay and business rhythm. Monthly and weekly schedules suit most tabular models where labels mature over weeks. The schedule alone misses regime changes between runs, which is the promotion campaign scenario. Treat the calendar as the floor that ensures eventual freshness, then add evidence driven triggers for the gaps. Pipeline schedules via scheduler style jobs start the same governed pipeline used for manual runs, so trigger source never changes quality gates.

Retraining cadence also bounds cost. Frequent retraining burns training and evaluation budget and churns registry versions. Cadence choice should follow measured decay rates: models whose quality slides slowly earn longer intervals, models in volatile environments earn shorter ones. Record the decay evidence behind the cadence. A cadence copied from another team imports their volatility assumptions into your budget.

### Drift and performance triggers with guardrails

Model monitoring detects distribution movement between training baselines and production features or predictions. A drift alert is evidence to investigate, not proof that retraining will help. Guardrails separate signal from noise: sustained drift over a stated window, drift in features the model actually weights heavily, and corroborating movement in prediction distributions. Retraining on a one day drift blip spends budget and can chase transient noise into the model. Sustained, material drift with a plausible business cause earns a retrain run through the normal pipeline.

Performance triggers use fresh labels when they arrive. Continuous evaluation against delayed ground truth shows decay the calendar cannot see. A performance trigger fires when the promoted metric breaches its floor on a stated minimum volume, protecting against tiny sample panic. Both trigger types still enter the same pipeline: feature builds validate inputs, training produces a candidate, gates compare candidate and incumbent on identical evaluation data. Triggers decide when to run. Gates decide what ships.

### Trigger governance and run records

Every automatic trigger needs an owner, a threshold rationale and a way to pause it. A misconfigured drift threshold can retrain nightly and promote churn, while a disabled trigger silently removes the safety net. Review trigger firing rates monthly: counts, outcomes and whether fired runs promoted or blocked. A trigger that always blocks on gates is measuring data or feature problems, and the fix belongs there rather than in threshold loosening.

Run records tie trigger to outcome. The pipeline run carries the trigger source, threshold values and evidence snapshot, the experiment run carries parameters and metrics, and the promotion record carries the gate decision. Incident reviews then answer whether the trigger fired appropriately and whether the gate judged fairly. Automation without that record trail recreates notebook folklore at pipeline speed, which is worse than slow manual work because it scales the confusion.

## How it works in practice

The trigger policy is stored as configuration the pipeline reads. The snippet shows the three trigger families with their guardrail fields.

```python
retrain_policy = {
    "schedule": "monthly_on_first_day",
    "drift_trigger": {
        "window_days": 7,
        "min_top_feature_count": 3,
    },
    "performance_trigger": {
        "metric": "recall_at_budget",
        "floor": 0.55,
        "min_labelled_rows": 5000,
    },
}
print(retrain_policy["performance_trigger"]["metric"]) 
```

Each trigger carries its guardrail beside the threshold: sustained window and feature importance breadth for drift, minimum labelled volume for performance. The schedule remains as the floor regardless of trigger silence. When a trigger fires, the pipeline run records the policy snapshot identifiers so reviewers can see which rule fired and on what evidence. Pause controls live beside the policy with an owner named, satisfying the governance requirement that automation can be stopped deliberately. Review firing outcomes monthly and adjust thresholds from evidence, recording each change as a policy decision.

Trigger threshold governance needs a review rhythm because thresholds decay as evidence changes. Monthly, the model owner reviews firings by trigger type, gate outcomes for fired runs and the incidents each trigger caught or missed. A drift trigger firing weekly with blocked gates signals a data or feature problem masquerading as model decay, and the fix belongs in validation or source contracts. A performance trigger that never fires while complaints rise signals label delay or threshold miscalibration, prompting a review of metric floors against fresh label volumes. Schedule cadence gets rejustified from decay evidence: models stable across two quarters may earn longer intervals, releasing budget to volatile models. Pause controls test quarterly by disabling a trigger in staging configuration and verifying run records show the paused state, because an untested pause during an incident becomes improvisation. Threshold changes follow change control with rationale and evidence snapshots attached. Automation then stays accountable to the same standard as manual operations. Triggers decide when pipelines run. Governance decides whether those decisions remain worthy of trust as the system and its population evolve around them.

Trigger evidence snapshots deserve storage discipline. Each fired run retains the policy version, threshold values, drift or performance measurements that crossed them and the minimum volume checks that passed. Reviewers can then distinguish a trigger that fired correctly on real decay from one that fired on a transient spike, and threshold tuning uses that labelled history instead of anecdotes. Retention follows the promoted model lifetime for fired runs and a shorter debugging window for blocked runs. When leaders ask why retraining spend spiked in a quarter, the snapshot archive answers by trigger, by outcome and by cost per promoted improvement.

### Comparison

| Trigger | Evidence that fires it | Guardrail |
| --- | --- | --- |
| Schedule | Calendar cadence reached | Label maturity window respected |
| Drift alert | Sustained movement in weighted features | Window, breadth and business cause |
| Performance decay | Fresh labels breach metric floor | Minimum labelled volume |
| Manual investigation | Owner suspects a regime change | Same pipeline gates apply |
| Data incident | Feature pipeline fault suspected | Block retraining until data validates |

Triggers decide when to run the pipeline. Schedules set the freshness floor, sustained drift opens investigations, and fresh label decay provides decisive evidence. Guardrails and pause controls keep automation honest, and gates retain sole authority over promotion.

:::predict A weekly risk model retraining job ran Monday as scheduled. The feature distribution alert also crossed its threshold, but the latest labels cover only 18% of the affected week and the alert is concentrated in one source. Should the team immediately promote a retrained model?
No. First verify source freshness and validate whether the feature shift is real. Label coverage is too incomplete to establish quality decay, and the source concentration supports a data issue as a competing explanation. Record the trigger, wait for reliable labels or repair the source, then evaluate a candidate through the normal gate.

For a risk model, separate a trigger signal from a retraining decision. Suppose a seven-day feature alert starts after a single source changes its category encoding, but the model version and other source distributions remain stable. Genuine population change is one explanation. A source transformation defect is another. Compare raw source values, transformed feature values, freshness and the affected slice before authorizing a candidate. If the new encoding maps a valid category to null, repair and backfill the source, then replay the trigger window. If the shift remains across independent sources and mature labels confirm worse outcomes, the evidence supports a training candidate. Preserve the alert threshold, window, source versions and label coverage with the run record. This makes later review able to distinguish a useful early warning from a noisy alert that happened to coincide with the weekly schedule.
:::

```oca-lab
{
  "id": "pmle-gcp-52-trigger-evidence",
  "type": "branch",
  "title": "Choose a retraining trigger",
  "prompt": "The fraud feature alert followed a late source partition. Decide whether the trigger has enough evidence to launch a candidate.",
  "start": "trigger",
  "nodes": {
    "trigger": {
      "prompt": "The weekly schedule is due, but only 91% of partitions arrived and the drift alert is limited to the late source. What should happen first?",
      "choices": [
        {
          "label": "Start training from the available rows because a drift alert proves the model is stale.",
          "verdict": "avoid",
          "outcome": "A source condition is mistaken for model decay",
          "explain": "The alert follows a missing partition and cannot establish quality loss. Training on partial data may encode the outage into the candidate."
        },
        {
          "label": "Wait for completeness or record an approved exception, then deduplicate the scheduled and event trigger by window key.",
          "verdict": "best",
          "outcome": "Trigger evidence is incomplete",
          "explain": "The schedule establishes cadence, not readiness. The concentrated alert and missing partition make a source fault plausible; use the existing window key to avoid duplicate runs.",
          "next": "decision"
        }
      ]
    },
    "decision": {
      "prompt": "Labels mature four days later and confirm quality loss across three sources. What is the next decision?",
      "choices": [
        {
          "label": "Repair or backfill the complete window, then evaluate a candidate against the incumbent through the defined gate.",
          "verdict": "avoid",
          "outcome": "Evidence supports action, but not bypassing controls",
          "explain": "Cross-source quality loss supports retraining, while complete inputs and candidate evaluation remain necessary to establish that the fix improves outcomes."
        },
        {
          "label": "Keep the alert record, verify the complete backfill, and launch one candidate using the governed trigger record.",
          "verdict": "best",
          "outcome": "The trigger now has complete evidence",
          "explain": "Mature labels and multi-source impact resolve the source-only explanation. A complete backfill and one keyed run preserve reproducibility."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Calendar only retraining that misses regime changes between runs.
- Retraining on one day drift blips with no sustained window rule.
- Performance triggers firing on tiny labelled samples.
- Automatic triggers with no owner, rationale or pause control.
- Trigger thresholds loosened because gates keep blocking honestly.
:::

:::exam-lens Exam focus
- Set schedule cadence from measured decay and label delay.
- Require sustained, material drift before retraining.
- Fire performance triggers on volume protected floors.
- Route every trigger through the same pipeline gates.
- Record trigger evidence and review firing rates.
:::

## Summary

- Schedules set the retraining freshness floor.
- Drift alerts open investigations, not promotions.
- Fresh label decay is decisive evidence.
- Guardrails separate signal from transient noise.
- Gates retain authority after any trigger fires.
