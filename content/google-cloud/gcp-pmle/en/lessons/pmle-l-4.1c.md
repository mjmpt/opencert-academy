---
id: pmle-l-4.1c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-4.1]
lang: en
title: "Safe rollout: traffic splits, rolling deployment and rollback"
summary: "Traffic splits allocate live traffic by version. Slice rules must keep segments comparable. Predeclared signals gate each ramp step. Registered versions make rollback repeatable. Rehearsal turns rollback into an operation."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/deploy-model-api
    title: "Deploy a model by using the gcloud CLI (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Deploy a model by using the gcloud CLI"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-online-predictions
    title: "Get online inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get online inferences from a custom trained model"]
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
A pricing model candidate beats the incumbent offline, but finance fears a silent revenue leak if the candidate misprices a segment. Product agrees to a staged rollout: a small traffic slice, monitored decision quality, then a ramp or a rollback. The ML engineer must define the slice mechanics, the signals that pause the ramp, and the exact rollback step, rehearsed before the candidate sees a single live quote.
:::

## What you need to know

### Traffic splits as controlled experiments

Traffic split percentages allocate live traffic between deployed model versions on an endpoint. A candidate at five percent receives a representative slice while the incumbent serves the rest, which bounds the blast radius of a bad version. The slice must be representative: splitting by a hash of account or session keeps segments mixed, while splitting by region or customer tier can confound the comparison. Record the split rule beside the percentages so analysts can interpret slice results correctly.

Slice decisions need predeclared signals. Error rate, latency and decision quality metrics are compared between slices over a stated window with a minimum sample size. A candidate that wins on average while losing badly in one segment should pause for investigation, not ramp on the average. Agree the ramp schedule and abort conditions in the change ticket. The exam treats traffic split control as the standard safe rollout answer whenever quality risk and live traffic meet.

### Rolling deployment and version replacement

Rolling deployment replaces a deployed model version in place according to the documented pattern, moving replicas to the new version while the endpoint stays available. It suits changes where a dual version slice is unnecessary, such as a like for like retrain with strong offline evidence and a tested rollback. The operational difference from a traffic split is intent: rolling commits the endpoint to the new version, while a split keeps both versions serving for comparison. Pick the pattern from risk, not from habit.

Either pattern references registered versions. Rollback after a rolling deployment means deploying the previous registered version again, which is why registration precedes both patterns. Keep the incumbent deployed model or its registration details until the candidate has served a full evaluation window. Deleting the fallback version on deployment day converts every rollout into a cliff edge.

### Rollback as a rehearsed operation

A rollback plan names the trigger, the operator, the exact traffic or deployment change and the verification request that proves the incumbent serves again. Rehearse the steps in staging with the real commands or console path. Incident time is the worst moment to discover that the rollback percentage syntax differs from the deployment syntax, or that the previous version was removed from the endpoint. The rehearsal cost is minutes. The unrehearsed cost is measured in customer impact.

Communication completes the operation. Dashboards and alerts should label traffic by model version so slice comparisons stay readable during the rollout. The incident channel needs the version identifiers in its first messages, not after an hour of guessing. Post rollout, record the decision, the slice evidence and any segment caveats in the change record. That record becomes the promotion evidence for the next candidate and the audit trail for the decisions already taken.

## How it works in practice

The rollout ticket states the split, signals and rollback in one block. The code snippet is the traffic change that moves the candidate from a monitoring slice to a larger share after gates pass.

```bash
# Candidate index 1 starts at 5, incumbent index 0 keeps 95.
# After slice gates pass, move to a 50 / 50 comparison week.
gcloud ai endpoints update ENDPOINT_ID \
  --region=us-central1 \
  --traffic-split=0=50,1=50
```

The update command changes allocation between already deployed models on the endpoint, which is why deployment of both versions precedes traffic engineering. Record the deployed model indices from the endpoint description in the ticket, because index confusion during an incident is a common self inflicted wound. At each ramp step, compare error rates and decision quality by slice and by segment over the agreed window before issuing the next update. Rollback is the inverse update restoring the incumbent share, followed by the golden request against the endpoint to prove the incumbent responds as expected.

Slice representativeness deserves a concrete failure story because traffic percentages hide sampling choices. A team splits by region to simplify operations, sending the candidate to one region first. Results look excellent, then degrade nationally because the test region has newer accounts and cleaner features. The ramp decision was confounded by the split rule, not by model quality. Hash based splitting on account identity keeps segments mixed across versions, so slice comparisons measure the model rather than the geography. Minimum sample rules protect small slices from noisy verdicts: a five percent slice needs enough volume before error differences mean anything, and the ticket states the volume threshold beside the percentage. Segment floors guard the aggregate: pauses trigger when a major segment breaches its error bound even while the overall slice wins. Communication during ramps lists version shares per segment, so support staff can answer customer questions accurately. Rollback rehearsal completes the pattern by proving the incumbent share can be restored and verified with a golden request. Each control answers a distinct way rollouts fool their operators. Percentages without sampling rules, volume floors and segment checks are theatre with production consequences.

Slice dashboards need version aware alerting to be useful during ramps. Error budgets split by deployed model index, latency percentiles separate candidate from incumbent, and segment tables filter by version in one view. Alert rules compare slices against each other as well as against absolute thresholds, catching a candidate that is worse than the incumbent while remaining inside global limits. Ramp automation, where used, pauses on those comparative alerts and pages the rollout owner with both slice identifiers attached. Manual ramps follow the same signals through checklist steps. Either way, version labelled evidence turns ramp decisions from schedule driven habits into measurements.

### Comparison

| Rollout pattern | When it fits | Rollback shape |
| --- | --- | --- |
| Traffic split slice | Quality risk needs live evidence | Restore incumbent percentage |
| Full split comparison | Candidate needs segment level proof | Return all traffic to incumbent |
| Rolling replacement | Strong evidence, like for like retrain | Redeploy previous registered version |
| Shadow scoring | Candidate scores without deciding | Stop shadow job, no caller impact |
| Immediate cutover | Rare, low risk fix only | Emergency redeploy of prior version |

The pattern follows risk and evidence needs. Slices buy live evidence with bounded blast radius. Rolling replacement commits after strong offline proof. Both depend on registered versions and a rehearsed rollback written before traffic moves.

### Incident review: resolve the competing explanations

During a 10 percent rollout, aggregate latency remains within its limit while one region shows a sharp increase in timeouts. The candidate also receives more requests from that region because a routing change happened during the rollout. A global average can therefore conceal a localized regression, while a raw comparison can falsely blame the model for a population shift. Freeze the next ramp step. Compare candidate and incumbent on the same region, request class and time window, then inspect version-labelled latency tails, errors and quality. Verify the routing change and endpoint capacity before attributing cause. If the candidate remains worse on matched traffic, return traffic to the known good version and preserve the evidence. If both versions degrade in the region, investigate shared capacity or dependency changes. A rollback is not complete when a control plane accepts the command: verify actual traffic allocation, error recovery and endpoint health. Record who made the decision, the trigger observed and the version restored. Rehearsal should include the time needed for propagation and the exact signal that confirms recovery.

:::predict Aggregate latency is stable, but a region’s timeout rate rises during a rollout and routing changed at the same time. What is the next action?
Pause the ramp and compare both versions on matched regional traffic while checking routing and capacity evidence. Do not expand exposure until the signal is attributed. Roll back if the candidate is worse under comparable conditions; investigate shared dependencies if both versions are affected.
:::

```oca-lab
{
  "id": "gcp-pmle-regional-ramp-check",
  "type": "branch",
  "title": "Regional ramp decision",
  "prompt": "A rollout has mixed regional signals. Pause exposure and use comparable evidence.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "One region has worse candidate p99 latency, but candidate traffic is concentrated there after a routing change. What next?",
      "choices": [
        {
          "label": "Continue the ramp because global average latency is stable.",
          "verdict": "avoid",
          "outcome": "The aggregate hides regional risk",
          "explain": "A stable global average cannot clear a region-specific regression when populations differ."
        },
        {
          "label": "Hold the ramp and compare both versions on matched regional request classes while checking routing and capacity.",
          "verdict": "best",
          "outcome": "The next decision uses comparable evidence",
          "explain": "Matching region and request class reduces population bias. Routing checks can expose a shared cause.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "Matched traffic shows candidate latency is worse while incumbent latency remains within limits. What is safe?",
      "choices": [
        {
          "label": "Raise the regional timeout so the candidate can stay deployed.",
          "verdict": "avoid",
          "outcome": "A symptom threshold is hidden",
          "explain": "A longer timeout can increase waiting and conceal the regression. Restore the known-good version."
        },
        {
          "label": "Restore traffic to the incumbent, verify allocation and recovery, then record the trigger and evidence.",
          "verdict": "best",
          "outcome": "Rollback is confirmed operationally",
          "explain": "Candidate-specific degradation on comparable traffic supports rollback. Checking actual allocation confirms the action took effect."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- Ramping on overall averages while one segment degrades badly.
- Splitting traffic by a segment variable that confounds the comparison.
- Removing the incumbent version before the candidate evaluation window closes.
- Unrehearsed rollback steps discovered during the incident.
- Dashboards that aggregate versions so slice evidence stays invisible.
:::

:::exam-lens Exam focus
- Use traffic splits to bound rollout blast radius.
- Predeclare ramp signals, windows and abort conditions.
- Distinguish rolling replacement from dual version slices.
- Register versions before any rollout pattern.
- Rehearse rollback and verify with a golden request.
:::

## Summary

- Traffic splits allocate live traffic by version.
- Slice rules must keep segments comparable.
- Predeclared signals gate each ramp step.
- Registered versions make rollback repeatable.
- Rehearsal turns rollback into an operation.
