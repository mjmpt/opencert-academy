---
id: pmle-l-4.2c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-4.2]
lang: en
title: "Latency, reliability and failure handling under load"
summary: "Tail latency exposes queueing and dependency delays. Headroom is a reliability control. Bounded retries prevent load cascades. Timeout budgets sit inside caller deadlines. Version labelled signals speed rollback decisions."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-online-predictions
    title: "Get online inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get online inferences from a custom trained model"]
  - url: https://docs.cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Logging overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/autoscaling
    title: "Scale inference nodes by using autoscaling (Gemini platform)"
    checked: 2026-12-10
    expect: ["Scale inference nodes by using autoscaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
During a promotion, a recommendation endpoint returns errors and slow responses while replica graphs look healthy. The caller retries aggressively, multiplying load, and support tickets blame the model. The on call engineer separates three problems: a downstream feature service that slowed down, retry storms from callers, and one bad model version deployed that morning. The incident review must produce serving reliability rules that prevent the next promotion from becoming a cascade.
:::

## What you need to know

### Latency under load is a system property

Endpoint latency includes network time, queueing for a free replica, model execution and any feature fetching the serving path performs. Replica graphs can look healthy while a downstream dependency adds hundreds of milliseconds to every request. Profile the full path from the caller logs: client measured latency, endpoint behaviour and dependency timing side by side. Tail latency matters most for user facing calls, so track percentiles rather than averages. A healthy average with a terrible p95 is a user visible outage wearing a green dashboard.

Queueing theory applies with uncomfortable simplicity. As utilisation approaches capacity, waiting time grows sharply. Running replicas hot to save cost guarantees tail latency failures at peak. Headroom policy from the capacity lesson is therefore a reliability control, not waste. When latency degrades, the first checks are utilisation against the knee, replica warmup state during surges, and dependency health. Model quality questions come after the serving path proves it delivered requests correctly.

### Retries, timeouts and caller discipline

Retries multiply load precisely when the system is least able to absorb it. Caller retry policy needs bounded attempts, exponential backoff with jitter, deadlines that end the whole operation, and idempotency awareness where the call has side effects. Prediction calls are usually safe to retry because they do not change state, but unbounded retries still storm the endpoint. Circuit breaking patterns in the calling service shed load to the fallback decision instead of queueing doomed requests. These caller rules are part of the model serving design, owned in the same review as replica settings.

Timeouts should be budgeted end to end. If the user facing deadline is two seconds, the model call budget sits inside it with room for the fallback path. A model timeout that fires after the user deadline expires wastes capacity producing an answer nobody will read. Log timeout outcomes separately from model errors, because the fixes differ: timeouts point at capacity and latency, errors point at contracts and code. The exam repeatedly tests this separation between serving faults and model faults.

### Error budgets, alerts and incident signals

Serving reliability needs alert signals tied to user impact: error rate by model version, latency percentiles against the target, saturation against the capacity knee and dependency health for the feature path. Cloud Logging and monitoring records from the endpoint and caller together reconstruct an incident timeline. Alert thresholds should fire on sustained degradation rather than single spikes, with runbooks that name the first checks: version deployed, traffic split state, replica bounds and dependency status.

Version labels on serving signals close the loop with rollout discipline. When a bad version deploys, slice dashboards show which version owns the errors and rollback becomes a traffic decision measured in minutes. Without version labels, the team debates opinions while error budgets burn. Post incident reviews should update the reliability rules: headroom, retry budgets, fallback tests and load test shapes. Reliability grows by converting each plausible failure into a checked rule before the next promotion rehearses it live.

## How it works in practice

The caller code below shows bounded retry discipline around the prediction call. The pattern matters more than the library: fixed attempts, backoff outside the snippet helper, and a fallback decision on exhaustion.

```python
from google.cloud import aiplatform

endpoint = aiplatform.Endpoint(
    "projects/PROJECT/locations/us-central1/endpoints/ENDPOINT_ID"
)

def predict_with_fallback(instance):
    for attempt in range(3):
        try:
            return endpoint.predict(instances=[instance])
        except TimeoutError:
            if attempt == 2:
                return baseline_decision(instance)
    return baseline_decision(instance)
```

The helper bounds attempts at three and returns the baseline decision when the budget exhausts, so a slow endpoint degrades to a known rule instead of storming retries or surfacing errors to users. In production the loop adds backoff with jitter between attempts and a total deadline across the operation, both owned by the calling service standards. Log each attempt outcome with the model version once known, so the incident review can separate timeout behaviour from error behaviour. Test the fallback by fault injection in staging: stop the endpoint, call the path, and confirm the baseline decision arrives inside the user facing deadline.

Incident separation between request path and decision quality deserves rehearsal because promotions compress timelines. The team maintains a dashboard pairing caller measured latency percentiles, endpoint errors by version, feature service timing and fallback rates on one timeline. During the next promotion, a latency breach with stable decision quality routes to capacity and dependency checks, while an error concentration in the candidate slice routes to ramp pause and rollback preparation. Retry budgets receive the same paired treatment: alerting fires on retry amplification ratios, not only on endpoint saturation, so caller storms are caught as caller faults. Fallback rate becomes a first class signal with its own threshold, because a rising fallback share means users receive baseline decisions while dashboards based on model responses alone look healthy. Game day exercises stop the endpoint in staging, inject dependency delay and deploy a deliberately weak candidate to a slice, verifying that each signal routes to the correct owner. Post incident reviews then update headroom rules, retry defaults or slice gates with evidence attached. Reliability improves when rehearsals convert plausible cascades into checked behaviours before a promotion rehearses them with customers attached.

### Comparison

| Signal | Points at | First response |
| --- | --- | --- |
| Latency percentiles breach, replicas healthy | Dependency or queueing path | Profile full call path timings |
| Timeouts spike at peak | Capacity knee or warmup gap | Check utilisation and headroom |
| Errors concentrated in one version | Bad deployed model version | Pause ramp, prepare rollback |
| Retry volume multiplies load | Caller retry policy | Bound attempts, backoff, deadline |
| Fallback rate climbs | Serving path unavailable | Treat as reliability incident |

Serving reliability separates path latency, caller discipline and version quality. Percentile signals, bounded retries and version labelled dashboards turn a promotion incident into three distinct fixes. Teams that log only averages and total errors spend the incident arguing about which failure they are having.

### Incident review: resolve the competing explanations

A service alert fires because p99 latency doubled, but average latency moved only slightly. The first suspicion is a slower model version. Logs show retries rose after a downstream feature lookup began timing out, and each retry adds work to an already busy service. Another hypothesis is that a recent traffic mix change created inherently slower requests. Segment by version, request class and dependency outcome, and compare queue depth with retry counts. If both model versions experience the same tail increase when the lookup fails, the dependency is a stronger cause than the candidate model. Bound retries, use a caller deadline and ensure retry attempts cannot outlive the request budget. Avoid increasing timeouts without checking the end-to-end deadline, because callers may accumulate waiting work. Alert on tail latency, error rate and saturation together. A version-labelled dashboard supports rollback decisions, while dependency labels expose common-mode failures. After recovery, inspect the error budget and document whether the incident consumed reliability capacity. Do not mask a dependency outage by returning stale or default features unless that fallback is explicitly validated for the product decision.

:::predict P99 latency rises while retries and feature lookup timeouts rise; both model versions are affected. What is the strongest next step?
Contain retry amplification and investigate the shared lookup dependency under the caller deadline. The evidence spans versions and aligns with dependency failures, so a model rollback alone is unlikely to resolve the cause.
:::

```oca-lab
{
  "id": "gcp-pmle-tail-latency-dependency",
  "type": "branch",
  "title": "Trace the tail latency incident",
  "prompt": "P99 latency rose during a feature lookup outage. Control load and identify the failing dependency.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Retries increased as lookup timeouts began. Both model versions show the same tail increase. First response?",
      "choices": [
        {
          "label": "Roll back only the candidate and leave retries unchanged.",
          "verdict": "avoid",
          "outcome": "The correlated cause remains active",
          "explain": "Both versions are affected and retries continue to amplify load. Candidate rollback will not address this evidence."
        },
        {
          "label": "Bound retries by the caller deadline and investigate the shared lookup dependency using version and dependency metrics.",
          "verdict": "best",
          "outcome": "Retry amplification is contained",
          "explain": "Cross-version impact and correlated lookup failures point to a shared dependency. Bounded retries reduce additional load.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "The dependency recovers, but retries continue beyond caller deadlines. What should change?",
      "choices": [
        {
          "label": "Increase all caller deadlines until retries finish.",
          "verdict": "avoid",
          "outcome": "Waiting work can accumulate",
          "explain": "Longer deadlines can increase queued work. Retry attempts must fit the end-to-end budget."
        },
        {
          "label": "Stop retries when the remaining caller budget cannot accommodate another attempt, then confirm tail recovery in telemetry.",
          "verdict": "best",
          "outcome": "The retry policy respects the request budget",
          "explain": "A bounded policy prevents work from outliving its caller. Telemetry verifies recovery."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- Judging latency by averages while tail percentiles breach the target.
- Unbounded caller retries that storm a struggling endpoint.
- A model timeout budget larger than the user facing deadline.
- Dashboards without model version labels during rollout.
- Treating fallback decisions as errors instead of a designed degraded mode.
:::

:::exam-lens Exam focus
- Measure latency percentiles across the full call path.
- Bound retries with backoff, deadlines and jitter.
- Budget timeouts inside the caller deadline.
- Label serving signals by model version.
- Keep fallback tested and inside the latency budget.
:::

## Summary

- Tail latency exposes queueing and dependency delays.
- Headroom is a reliability control.
- Bounded retries prevent load cascades.
- Timeout budgets sit inside caller deadlines.
- Version labelled signals speed rollback decisions.
