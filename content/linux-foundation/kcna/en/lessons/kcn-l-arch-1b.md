---
id: kcn-l-arch-1b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-arch-1
lang: en
title: Service-level observability and alert design
summary: Build service-focused dashboards and alerts, then use telemetry to investigate
  user-visible symptoms.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/observability/
  title: Kubernetes Observability
  expect:
  - metrics, logs, and traces
  - instrumentation
  - Kubernetes
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/resource-metrics-pipeline/
  title: Resource metrics pipeline
  expect:
  - Metrics Server
  - resource metrics
  - kubectl top
  checked: '2026-12-12'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A media company has dashboards for its Kubernetes platform, but teams disagree about whether the dashboards describe customer experience or only cluster activity. During a live event, node CPU remains moderate while viewers report buffering. The operations lead needs a service-level view and a reliable path from an alert to evidence.
:::

## What you need to know

### Start with the service and its users

Observability is most useful when telemetry is tied to a question that an operator must answer. Platform health is one question. Whether a customer can complete a stream without interruption is another. A node can be healthy while an application is failing, and a Pod can be ready while a downstream dependency is slow. Define the service boundary and the user-visible outcomes before selecting dashboard panels.

A service-level indicator is a measurement of a service property, such as successful request proportion or latency. A service-level objective is a target for that indicator over a stated period. These are operational planning terms rather than Kubernetes API objects. They help teams convert telemetry into a decision: whether current reliability is acceptable and whether a change needs investigation. The exact target belongs to the service owner and its users. Do not infer one from a generic platform metric.

A good indicator has a clear population and denominator. For an availability ratio, identify which requests count as eligible and which outcomes count as successful. For latency, identify the request class and measure a distribution rather than a single mean. Exclude only cases that the service contract explicitly excludes. Otherwise teams can make a dashboard appear healthy by changing its query instead of improving the service.

### Separate symptoms from causes

A symptom signal describes what the user experiences. A cause signal helps locate a contributing component. Request error rate and latency often make useful symptom indicators. CPU saturation, memory pressure, queue depth, dependency errors, and restart counts can point toward causes. One metric can be either, depending on how the service behaves. For example, queue depth is a direct customer concern for a streaming buffer service but only a supporting signal for a stateless API.

Alerting on every cause metric creates noise. A short CPU spike may be harmless when latency and error rate remain within the service target. Conversely, moderate CPU can coexist with a connection pool exhausted by slow database calls. Use symptom alerts to page when users are affected, and route supporting signals to dashboards or lower urgency notifications. The alert should state the measured condition, scope, duration, and useful next link. It should not claim a root cause before the investigation establishes one.

Missing data deserves its own interpretation. A graph with no samples is not equivalent to a measured zero. Scrape failure, a renamed metric, a bad label filter, or an unavailable backend can all produce gaps. Dashboards should make the reporting interval visible, and alert rules should explicitly handle absent series where a missing series is operationally important. Test the notification route as well as the query.

### Design a useful dashboard for investigation

A dashboard should support a sequence of questions. Start with request volume, errors, and latency for the service. Add saturation and dependency indicators that can explain movement in those symptoms. Provide dimensions that matter during an incident, such as cluster, namespace, workload, and release. Keep panels named in terms operators understand. A dashboard with dozens of unexplained charts can increase investigation time.

Use consistent labels and units across services so operators can compare like with like. Include the query's time window and aggregation. A rate is not a total, and a percentile is not an average. If a dashboard mixes them without labels, a reader can misinterpret a change. Annotation of deployments and known maintenance helps connect a change to an observed shift without assuming causation.

Metrics provide aggregate views. Logs and traces can add detail after a metric identifies the affected interval. A trace identifier in a structured log can connect a specific error record to a distributed trace when context is propagated. Avoid copying all log fields into metric labels. Metrics should remain bounded and economical; logs and traces serve event-level investigation under their own privacy and retention controls.

### Understand the Kubernetes telemetry boundary

Kubernetes supplies object status, events, and APIs that other systems can observe. It does not decide which service indicators matter to an organization. It does not install every monitoring backend or automatically retain all application telemetry. Teams need to configure instrumentation and collection, choose storage and access controls, and establish alert ownership. Cluster-level telemetry and application-level telemetry should be related, but they answer different questions.

Resource metrics are a specific input used by Kubernetes integrations. CPU and memory measurements can support commands and autoscaling behavior. They do not measure video buffering, successful business transactions, or request latency across dependencies. If a workload reports stable CPU, that observation should not close an incident about user-visible delay. It may help exclude one hypothesis while the team examines network, storage, application, or dependency evidence.

### Keep telemetry useful, safe, and sustainable

Telemetry has cost and risk. High-volume logs can overwhelm storage. Excessive trace capture can increase ingestion and expose sensitive attributes. Unbounded metric labels increase series count. Set retention and access based on operational need, and avoid collecting secrets or unnecessary personal data. Apply redaction at instrumentation or collection boundaries, since removing sensitive fields later may be too late.

Sampling is a deliberate tradeoff. Capturing fewer traces reduces volume but may miss rare failures. Preserve a representative baseline and consider policies that keep errors or unusually slow traces when the system supports them. Confirm the policy with the actual tracing pipeline rather than assuming a vendor-neutral feature is enabled by default. A sampled dataset can support diagnosis, but it does not prove that every request was observed.

| Operational question | Useful primary signal | Supporting evidence |
| --- | --- | --- |
| Are users seeing failed requests? | Error proportion over a defined request population | Structured error logs and traces for representative failures |
| Is the service getting slower? | Latency distribution over time | Trace spans, queue depth, and dependency measurements |
| Is the cluster resource constrained? | CPU and memory resource metrics | Pod status, events, and node conditions |
| Has telemetry stopped arriving? | Target health and sample freshness | Collector errors, backend ingestion status, and alert delivery checks |

## How it works in practice

The streaming team defines an indicator for successful segment requests and a latency distribution for the playback API. It writes the population and exclusions in the runbook. The dashboard begins with those user-facing measurements, then shows deployment version, queue depth, node resource use, and dependency latency. The team tests the alert against recorded examples before routing it to the on-call channel.

A sample review begins with the customer symptom and the affected time window. Operators compare the error ratio and latency distribution with the prior deployment annotation. If the latency rises but errors do not, they inspect trace spans for slow downstream work. If the metric is absent, they check collection target status and the most recent sample timestamp before deciding that the service is healthy.

```text
Playback API indicator: successful segment responses / eligible segment requests
Dashboard context: cluster, namespace, workload, release
Supporting panels: queue depth, dependency latency, CPU, memory
Investigation links: service logs, representative trace, deployment record
```

The team sees a latency increase beginning after a new release. Traces show that the API spends most of its added time waiting on a manifest service. The manifest service has no corresponding CPU rise, so CPU is not treated as the explanation. Its logs show retries to an object store. The team hands that evidence to the owning group with a timestamp, release, trace, and relevant error excerpt. The alert identified customer impact; correlated telemetry narrowed the location without assigning blame from a single graph.

The team then checks whether its dashboard itself can mislead. The new release changed one label value, and a query filtered only on the previous value. The resulting graph displayed no recent data. An explicit freshness panel and a query review catch this before the next incident. Alert rules now distinguish an empty result from a measured zero, and alert delivery has a periodic synthetic check.

:::warning Common pitfalls
- Paging on every resource fluctuation. Relate a supporting metric to service impact and use an appropriate urgency.
- Defining a success ratio without a denominator. Document the eligible request population and outcome categories.
- Treating no data as zero. Show freshness and test the scrape, query, and notification paths.
- Building dashboards around infrastructure alone. Include user-facing service indicators and links to diagnostic detail.
- Assuming moderate CPU means the application is healthy. Investigate dependency, queue, storage, and network signals when symptoms persist.
- Collecting unlimited telemetry for completeness. Control labels, redact sensitive fields, and set retention and sampling intentionally.
:::

:::exam-lens Exam focus
- Relate observability signals to service behavior and operational decisions.
- Distinguish application symptoms from infrastructure evidence that may help explain them.
- Recognize that Kubernetes status and resource metrics are only part of an observability design.
- Understand how dashboards, alerts, and telemetry freshness support troubleshooting.
- Identify cost, privacy, cardinality, and sampling tradeoffs in telemetry collection.
:::

```oca-lab
{
  "id": "kcna-arch1b-route-triage",
  "title": "Triage a route-specific alert",
  "type": "branch",
  "start": "signal",
  "nodes": {
    "signal": {
      "prompt": "The order API alert shows 12% HTTP 5xx for `/checkout`, normal node CPU, and a rollout at 10:02. What evidence do you collect first?",
      "choices": [
        {
          "label": "Increase every node CPU alert threshold because the CPU alert stayed clear.",
          "verdict": "avoid",
          "outcome": "The route regression remains unexplained.",
          "explain": "Changing an unrelated threshold removes useful visibility and does not test the observed route-specific failure."
        },
        {
          "label": "Compare route-level error and latency metrics across the rollout, then correlate request IDs with logs and traces.",
          "verdict": "best",
          "outcome": "The symptom is scoped to a route and has a clear change boundary.",
          "explain": "Route-level time series tests whether the regression begins with the rollout; matching logs and traces can reveal the failing operation.",
          "next": "cause"
        }
      ]
    },
    "cause": {
      "prompt": "The traces show a new 1.6 second call to the pricing service on failing requests, while other routes remain healthy. What is the next operational step?",
      "choices": [
        {
          "label": "Check pricing-service latency and availability for the same request window, then confirm the rollout’s dependency settings.",
          "verdict": "best",
          "outcome": "The team can separate a downstream incident from a changed client configuration.",
          "explain": "Time-aligned dependency metrics and the deployment diff directly test the trace evidence."
        },
        {
          "label": "Restart all cluster nodes to clear possible stale telemetry.",
          "verdict": "avoid",
          "outcome": "The suspected dependency path is not checked and broad disruption is introduced.",
          "explain": "Node restart evidence is absent; the trace points to a specific downstream call."
        }
      ]
    }
  }
}
```

:::predict At 10:05, the checkout service error-rate alert fires for 7 minutes, but the node CPU alert stays clear; dashboard evidence shows errors concentrated on one route after a configuration rollout while total request volume is unchanged. What should the service owner compare first?

Compare the affected route’s error and latency metrics before and after the configuration rollout, then inspect correlated request logs and traces for the same route. A node-level CPU signal cannot explain a route-specific regression by itself.
:::

## Summary

- Begin with a service outcome and define a measurable indicator with a clear population.
- Use symptom signals to identify impact, then use resource metrics, logs, and traces to investigate.
- A dashboard and alert are only useful when their queries, time windows, and missing-data behavior are clear.
- Kubernetes provides observable APIs and resource data, while organizations configure broader telemetry systems.
- Control telemetry volume, protect sensitive information, and understand sampling limits.
- Verify collection freshness and notification delivery as part of operating the observability system.
