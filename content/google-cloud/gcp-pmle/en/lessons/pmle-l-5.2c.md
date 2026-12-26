---
id: pmle-l-5.2c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-5.2]
lang: en
title: "Promoting retrained models safely: comparison, canary slices and rollback"
summary: "Promotion requires identical evidence for both versions. Shadow scoring proves serving parity live. Slices bound exposure while evidence accumulates. Rollback retention matches the business cycle. Promotion records link trigger to outcome."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/deploy-model-api
    title: "Deploy a model by using the gcloud CLI (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Deploy a model by using the gcloud CLI"]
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
The monthly retrain produces a candidate that beats the incumbent on the standard evaluation set. The product lead wants full traffic tonight. The ML lead insists on the safe promotion path: identical evaluation for both versions, a shadow scoring period, a small live slice with segment checks, and a rehearsed rollback. The negotiation ends with a promotion plan finance and product both sign.
:::

## What you need to know

### Candidate versus incumbent on identical evidence

Retrained candidates earn promotion by beating the incumbent on the same evaluation data, same label definitions and same operating thresholds. The evaluation service framing, review metrics before deployment and reevaluate after deployment with fresh data, applies directly. Re-score the incumbent on the current evaluation period before comparing, because a champion measured last quarter competes unfairly against a challenger measured now. Segment floors guard the comparison: a candidate that wins overall while breaching a segment floor pauses for investigation.

Statistical honesty protects the decision. Small evaluation samples produce noisy winners, so minimum volumes belong in the gate policy. Where traffic allows, shadow scoring runs the candidate on live requests without affecting decisions, producing paired comparisons on identical live inputs. Shadow evidence catches serving path faults that offline tables miss, such as feature lookup divergence. Promotion policy can accept shadow evidence as a fill for small offline samples, recorded explicitly.

### Canary slices and ramp policy

Live promotion proceeds through traffic slices as in the rollout lesson: small share first, representative splitting, predeclared signals and abort conditions. For retrains, slices also watch freshness signals, because the candidate was trained on newer data and may behave differently on segments the new data reshaped. Ramp steps increase share only after each gate window passes. Product communication follows the same schedule, so support teams know which version answers which customers during the ramp.

Cost enters the ramp decision. A candidate on a larger serving shape or with heavier features changes unit economics at full traffic. The promotion record states the projected full traffic cost beside quality gains. A marginal quality win at multiples of serving cost may rationally stay at shadow or slice scale until traffic or pricing changes. Safe promotion is a business decision with evidence attached, not an automatic consequence of an offline metric.

### Rollback and post promotion watchfulness

Rollback stays rehearsed and instant throughout the ramp: traffic returns to the incumbent registered version, verified by golden request and version labelled dashboards. Keep the incumbent deployed until the candidate completes a full business cycle at meaningful share, including a peak if the cycle has one. Removing the fallback early converts the ramp into a commitment the evidence has not yet justified.

Post promotion watchfulness closes the loop into monitoring. The new version enters drift and performance monitoring with baselines from its training window. Trigger policy from the retraining lesson now guards the promoted model. The promotion record links trigger, candidate run, gate evidence, slice results and rollback readiness into one auditable chain. That chain is what turns a retraining programme from a sequence of hopeful deployments into an operated system.

## How it works in practice

The promotion plan is stored as a checklist artefact the pipeline attaches to the run. The snippet encodes the ramp stages and their required evidence.

```python
promotion_plan = [
    {"stage": "offline_gate", "evidence": "identical eval set"},
    {"stage": "shadow", "evidence": "paired live scoring"},
    {"stage": "slice_5pct", "evidence": "errors and segment floors"},
    {"stage": "slice_50pct", "evidence": "full cycle quality signals"},
    {"stage": "full", "evidence": "rollback kept until cycle completes"},
]
for stage in promotion_plan:
    print(stage["stage"], stage["evidence"])
```

Each stage names the evidence that must exist before the next stage starts, which prevents ramp momentum from replacing judgement. The offline gate stage re-scores the incumbent on the current evaluation set. Shadow scoring produces paired live evidence and catches serving parity faults. Slice stages compare errors and segment floors between versions on representative traffic. Full promotion retains the incumbent for rollback until a complete business cycle passes. Attach the completed plan with its evidence links to the change record, because that artefact is the promotion audit trail.

Shadow scoring design needs sampling and agreement analysis rules before launch. The candidate scores live requests without affecting decisions, and paired outputs compare candidate and incumbent decisions on identical features. Agreement analysis reports overall match rates plus disagreements by segment, confidence band and feature freshness. Large disagreement concentrated in one segment pauses promotion for investigation even when offline metrics favour the candidate, because live serving paths often diverge from offline tables in exactly one segment integration. Shadow duration follows volume needed for stable segment estimates rather than a fixed calendar habit, with minimum paired counts per major segment stated in the plan. Cost during shadow includes candidate serving capacity, which finance approves as evaluation spend with an end date. Promotion records retain paired samples or summaries under policy for later dispute review. Slice stages then reuse the shadow segment findings as their watch list, focusing ramp gates where live evidence already showed sensitivity. This sequencing spends evaluation budget where risk concentrates. Teams that shadow without segment analysis collect reassuring averages, while teams that shadow with paired segment evidence enter live slices knowing precisely which populations deserve scrutiny at every ramp step.

Sign off mechanics close the promotion loop. The change ticket names the candidate and incumbent versions, the evaluation set identifier, shadow sample counts, slice percentages with start and stop times, segment floors and the rollback command with its verification step. Product, model and platform owners sign the same ticket, so no group discovers the ramp schedule from customer behaviour. After full promotion, the ticket stays linked from dashboards and the registry record, giving the next retrain a template and the auditors a complete chain. A promotion that cannot produce its ticket is treated as undeployed, however healthy the metrics look, because governed change is part of the product being approved.

### Comparison

| Promotion stage | Evidence required | Abort action |
| --- | --- | --- |
| Offline gate | Candidate beats incumbent identically | Block and file report |
| Shadow scoring | Paired live agreement reviewed | Fix serving parity faults |
| Small slice | Errors and segment floors hold | Return traffic to incumbent |
| Larger slice | Business cycle signals healthy | Pause ramp at current share |
| Full promotion | Cycle completes, cost accepted | Rollback stays ready post launch |

Safe promotion sequences evidence before exposure. Identical offline comparison, shadow scoring, sliced live traffic and retained rollback each retire a different risk. Skipping stages does not remove the risks. It transfers them to customers, which is why the plan is signed before traffic moves.

:::predict Candidate model v18 improves overall recall from 0.84 to 0.87 on the same frozen evaluation set, but the small rural segment drops from 0.79 to 0.68 and its sample count is unchanged. Should the release advance because the aggregate metric improved?
No. The unchanged sample makes the segment regression comparable, and the 0.11 drop breaches the segment floor even though aggregate recall rose. Block promotion, inspect errors for that segment, and keep incumbent v17 serving until the candidate passes the agreed per-segment gate.

Promotion evidence needs both a common test and a controlled exposure plan. A candidate and incumbent should receive the same frozen examples, preprocessing contract and metric definitions. Otherwise, a changed sample or feature transform can look like model improvement. In the rural slice above, inspect the errors by input completeness, geography and label source before deciding whether the model or the evaluation data explains the decline. A noisy or incorrectly joined label set is a plausible competing explanation, but it does not justify ignoring a repeated decline on an unchanged reviewed sample. First verify labels and join keys. If the result holds, block promotion and revise the candidate. A canary then checks serving behaviour and live segment outcomes at limited exposure. The rollback threshold, owner and traffic step should be written before the canary starts, so pressure during a release does not redefine success after results arrive.
:::

```oca-lab
{
  "id": "pmle-gcp-52c-promotion-gate",
  "type": "branch",
  "title": "Gate a candidate model",
  "prompt": "Use the frozen evaluation results and rollout evidence to decide whether promotion is allowed.",
  "start": "metrics",
  "nodes": {
    "metrics": {
      "prompt": "Candidate v18 raises overall recall from 0.84 to 0.87, but rural recall falls from 0.79 to 0.68 on the same 500 reviewed cases. What should the release owner do?",
      "choices": [
        {
          "label": "Approve a full rollout because the aggregate metric improved.",
          "verdict": "avoid",
          "outcome": "Aggregate gain hides a material segment regression",
          "explain": "The same sample size makes the segment comparison meaningful, and the stated floor is breached despite overall improvement."
        },
        {
          "label": "Block promotion, inspect rural errors, and retain v17 until the candidate meets its segment floor.",
          "verdict": "best",
          "outcome": "The segment gate controls the release",
          "explain": "The frozen set supports a like-for-like comparison. The specific decline requires remediation or a documented policy decision before traffic expands.",
          "next": "decision"
        }
      ]
    },
    "decision": {
      "prompt": "After a correction, rural recall reaches 0.80 and overall recall stays 0.86. The 5% canary has stable latency and no new error increase. What follows?",
      "choices": [
        {
          "label": "Send all traffic to v18 immediately because the first canary was healthy.",
          "verdict": "avoid",
          "outcome": "A small canary does not establish full-load behaviour",
          "explain": "The 5% result is limited evidence. Follow the ramp policy and keep segment checks active as exposure increases."
        },
        {
          "label": "Advance only to the next approved traffic step and continue monitoring the rural slice and rollback signals.",
          "verdict": "best",
          "outcome": "Evidence supports a controlled next step",
          "explain": "Both quality and current canary health support progression, while gradual ramping preserves a path to stop if slice performance changes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Comparing a fresh candidate against a stale incumbent measurement.
- Promoting on small samples with no minimum volume rule.
- Skipping shadow scoring where serving parity is unproven.
- Removing the incumbent before a full business cycle completes.
- Ignoring serving cost change in the promotion decision.
:::

:::exam-lens Exam focus
- Compare candidate and incumbent on identical evaluation data.
- Use shadow scoring for paired live evidence.
- Ramp through slices with segment floors.
- Keep rollback ready through a full cycle.
- Record cost impact beside quality gains.
:::

## Summary

- Promotion requires identical evidence for both versions.
- Shadow scoring proves serving parity live.
- Slices bound exposure while evidence accumulates.
- Rollback retention matches the business cycle.
- Promotion records link trigger to outcome.
