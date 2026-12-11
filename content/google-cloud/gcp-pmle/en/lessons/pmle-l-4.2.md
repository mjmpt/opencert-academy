---
id: pmle-l-4.2
exam: gcp-pmle
exam_version: "English exam guide PDF at professional_machine_learning_engineer_exam_guide_english.pdf (PDF metadata created 2026-06-25; no version number printed). The certification page also links an older guide, professional_machine_learning_engineer_exam_guide_english_3.1_final.pdf (PDF metadata 2024-09-20, Vertex AI wording, different weights): which one applies to the live exam is to confirm."
objective_ids: [pmle-4.2]
lang: en
title: "Scaling online serving with autoscaling and replica bounds"
summary: "['Autoscaling operates between min and max replicas.', 'Dedicated resources keep a minimum of one by default.', 'Maximums must fit quota for the shape and region.', 'Targets come from the measured latency knee.', 'Warmup time needs a surge plan.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/autoscaling
    title: "Scale inference nodes by using autoscaling (Gemini platform)"
    checked: 2026-12-10
    expect: ["Scale inference nodes by using autoscaling"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/configure-compute
    title: "Configure compute resources for inference (Gemini platform)"
    checked: 2026-12-10
    expect: ["Configure compute resources for inference"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/deploy-model-api
    title: "Deploy a model by using the gcloud CLI (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Deploy a model by using the gcloud CLI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A support triage endpoint handles weekday peaks calmly and collapses every Monday morning when tickets surge. The team runs fixed replicas sized for the peak and pays for idle capacity all week, yet still sees latency spikes at the surge. The platform engineer redesigns the deployment: a sensible minimum, a maximum tied to quota, autoscaling metrics matched to queueing behaviour, and a load test that proves the shape before the next Monday.

## What you need to know

### Replica bounds and what autoscaling changes

Dedicated resources for a deployed model set a minimum and maximum replica count, and autoscaling adds or removes replicas between those bounds based on configured metrics. The autoscaling documentation states the baseline rule clearly: with dedicated resources the minimum replica count is at least 1, so the deployment does not scale to zero under the standard configuration. A separate scale to zero capability exists as its own feature with its own specification where supported. Design around the floor honestly: the minimum is an always on cost and an always warm capacity reserve.

Maximum replicas are a quota and cost ceiling as much as a performance setting. Setting the maximum beyond available quota produces deployments that cannot reach their intended capacity, while setting it too low caps peak handling. Agree the maximum with the quota picture for the chosen machine type and region, and record both numbers in the deployment ticket. Autoscaling then operates inside an approved envelope instead of discovering limits during the surge.

### Metrics, targets and cold capacity

Autoscaling metric specifications name the metric and target threshold the platform watches, commonly load related signals that track demand against replica capacity. Targets set too low scale early and often, paying for headroom. Targets set too high scale late, after queueing hurts latency. The right target comes from load testing: drive the endpoint with production shaped traffic, observe where latency degrades, and set the target so scaling reacts before that knee. Record the test traffic shape beside the setting, because a target tuned on gentle synthetic traffic means little.

Cold capacity is the remaining gap. New replicas need time to start, load the model and join rotation. A Monday surge that lands faster than replicas warm will queue regardless of the maximum setting. Defences include a higher minimum ahead of known peaks, scheduled capacity changes around predictable surges, and caller side timeouts with graceful degradation. Autoscaling handles variation. It does not repeal warmup time, and designs that ignore warmup fail at exactly the moments they were built for.

### Load testing the serving shape

A load test for an ML endpoint uses realistic payloads, concurrency ramps and soak periods, not a handful of curl calls. Measure latency percentiles, error rates and replica behaviour through a full surge cycle. Many teams find the real limit is a downstream feature lookup or a client connection pool, not the model replicas. Fix the actual governor. Then set minimum, maximum and targets from the measured knee, and repeat the test after changes.

Budget the test like production. Load tests consume endpoint capacity and can trigger the quota ceilings they are measuring. Run them in a staging project or at agreed windows with the owning team aware. The exam expects load evidence behind scaling claims, and it punishes designs that set autoscaling numbers by copying a tutorial example into a production ticket.

## How it works in practice

The deployment snippet sets replica bounds explicitly. The team then load tests inside that envelope and tunes metric targets from measured latency behaviour.

```bash
gcloud ai endpoints deploy-model ENDPOINT_ID \
  --region=us-central1 \
  --model=MODEL_ID \
  --display-name=triage-model-v3 \
  --machine-type=n1-standard-4 \
  --min-replica-count=2 \
  --max-replica-count=12 \
  --traffic-split=0=100
```

Read the bounds as policy. The minimum of two keeps warm capacity and a floor cost the team approved. The maximum of twelve is the quota checked ceiling for peak weeks. Autoscaling metrics and targets are then configured on the deployed model resources per the autoscaling documentation, with values chosen from the load test knee rather than from habit. After the Monday surge, review replica graphs against latency percentiles and adjust targets in a change ticket. Scaling settings are production parameters with evidence attached, not one time defaults forgotten after deployment.

Load test design determines whether autoscaling settings mean anything. A useful harness replays production shaped payloads with realistic feature sizes, concurrency ramps that mimic Monday surges and a soak period long enough for autoscaling reactions and replica warmup to interact. The team records latency percentiles, error rates and replica counts on one timeline, then reads the knee where queueing begins. Autoscaling targets are set to react before that knee, and the maximum is checked against quota for the machine shape in the region. A second test validates the tuned settings under the same surge profile, because target changes interact with warmup delays. Overnight quiet periods test the minimum replica floor cost against the approved budget. Results attach to the deployment ticket with harness version and traffic assumptions, so future reviewers can distinguish evidence from copied defaults. When the real surge arrives, operators compare live timelines against test timelines and adjust targets through change control. Scaling then becomes a measured operating parameter rather than a launch day guess that nobody revisits until the next outage forces the lesson again.

### Comparison

| Setting | Design question | Failure if copied blindly |
| --- | --- | --- |
| Minimum replicas | Warm floor and idle cost approved | Pays for peak capacity all week |
| Maximum replicas | Quota checked ceiling | Deployment cannot reach intended capacity |
| Autoscaling target | Reacts before the latency knee | Scales after queueing already hurts |
| Known surge plan | Capacity ahead of Monday peak | Cold replicas miss the surge |
| Load test shape | Real payloads and concurrency | Targets tuned on toy traffic |

Autoscaling works inside explicit bounds chosen from load evidence and quota. Minimum, maximum and targets each answer a different question, and confusing them produces endpoints that are simultaneously expensive and fragile. The load test is what turns those settings from guesses into engineering.

## Common pitfalls

- Sizing fixed replicas for peak and paying for them through quiet weeks.
- Maximum replicas beyond regional quota for the machine type.
- Targets copied from examples instead of a measured latency knee.
- Ignoring replica warmup time during predictable surges.
- Load testing with toy traffic that hides the real bottleneck.

## Exam focus

- Set min and max replica bounds from cost and quota.
- Respect the minimum of one for dedicated resources by default.
- Tune autoscaling targets from load test evidence.
- Plan capacity ahead of predictable surges.
- Revisit settings after real surge observations.

## Summary

- Autoscaling operates between min and max replicas.
- Dedicated resources keep a minimum of one by default.
- Maximums must fit quota for the shape and region.
- Targets come from the measured latency knee.
- Warmup time needs a surge plan.
