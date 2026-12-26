---
id: kca-l-028
exam: kca
objective_ids:
- kca-6.3
lang: en
title: Use Kyverno metrics to investigate policy execution
summary: Locate Kyverno metrics, understand their operational role, and investigate signals alongside reports and
  events.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/guides/monitoring/
  title: Monitoring
  checked: '2026-12-13'
  expect:
  - metrics on port 8000
  - By default, the service type is going to be ClusterIP
- url: https://kyverno.io/docs/reference/metrics/
  title: Metrics Reference
  checked: '2026-12-13'
  expect:
  - Policy and Rule Metrics
- url: https://kyverno.io/docs/guides/reports/
  title: Policy Reports
  checked: '2026-12-13'
  expect:
  - use metrics and Kubernetes Events to investigate blocked requests
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A retail platform team receives reports that Kubernetes deployments are taking longer after a new Kyverno policy rollout. The dashboard shows an increase in admission latency, while application teams report a few rejected requests. The on-call administrator needs to determine whether policy evaluation load is rising, whether the issue is isolated to one controller, and which evidence to collect before changing policy enforcement.
:::

## What you need to know

### What metrics tell you

Kyverno metrics expose measurements about policy activity and controller behavior so operators can observe trends and alert on abnormal conditions. The monitoring guide describes scope at rule, policy, or cluster level. This allows a team to move from a broad signal to a specific policy or rule where the metric supports that label. Metrics answer questions about volume, duration, and operational patterns. They do not by themselves prove why a particular object failed or whether an individual request was blocked.

Kyverno installation via Helm can create metrics services in the `kyverno` namespace. The documented metrics service uses port 8000, and the default Service type is `ClusterIP`, which is reachable only from inside the cluster. An external Prometheus installation needs a deliberate connectivity design. The guide describes options such as Ingress, `LoadBalancer`, or `NodePort`; exposing metrics beyond the cluster should be reviewed as a security and network change. Do not make a metrics endpoint public just to make a dashboard scrape succeed.

Controller-specific metrics services can be enabled in Helm values for controllers such as admission, background, cleanup, and reports. The exact values structure changes across chart versions, so check the documentation for the deployed release. A missing metric may reflect a disabled service, scrape discovery failure, a network policy, or a stale dashboard query. Confirm each layer before concluding that Kyverno stopped processing policies.

### Metrics, reports, and events answer different questions

PolicyReports are Kubernetes custom resources managed by Kyverno. They record policy results for resources and represent current state rather than a historical audit log. A namespaced `PolicyReport` describes a namespaced resource; a `ClusterPolicyReport` describes a cluster-scoped resource. Their result values include `pass`, `skip`, `fail`, `warn`, and `error`. They help an operator identify which extant resource has a finding and what result was recorded.

Metrics are aggregate or time-series signals. They are useful for alerting and trend analysis, such as a rise in evaluation duration or request volume. Kubernetes Events and admission responses provide request-level clues about blocked admission. The reports documentation specifically directs operators to metrics and Kubernetes Events when investigating blocked requests, because reports describe resources that exist in the cluster. A denied create may not produce an ordinary resource report for an object that was never admitted.

Use the evidence together. A rising duration metric plus a corresponding controller log or trace narrows a performance investigation. A `fail` report points to an existing noncompliant resource. A `skip` can indicate a matching exception. An admission rejection should be correlated with the API response or event and the policy configuration. Each signal has different retention and detail characteristics; centralize logs and audit records if a historical trail is required.

### Scraping and safe exposure

Prometheus discovers and scrapes an endpoint according to its configuration. Kyverno must expose the service, and network policy, service discovery, TLS, and authentication choices must permit the scraper while restricting other clients. If Prometheus is inside the cluster, `ClusterIP` often keeps the endpoint private to cluster networking. If the monitoring service is external, route it through a deliberate private path or authenticated ingress where supported by the environment. Avoid opening a node port broadly or assigning a public load balancer without a reviewed need.

Metric names and labels are version-sensitive. Dashboards copied from an older release can query removed or renamed series. High-cardinality labels can also create storage and cost pressure in the monitoring platform. Before writing alerts, consult the current metrics reference, inspect actual scraped series, and limit aggregation dimensions to questions the on-call team can act on. Alert on service impact and sustained deviations rather than every transient evaluation.

## How it works in practice

After a chart upgrade, the administrator compares the deployed Helm values with the values documentation for that release. They verify the admission controller metrics service is enabled, that the service exists, and that Prometheus can reach its cluster address. Basic discovery checks might include:

```sh
kubectl get services -n kyverno
kubectl get endpoints -n kyverno
kubectl get pods -n kyverno
```

The administrator inspects the metrics service and confirms the expected port from the live Service object. They check Prometheus target health before interpreting an empty graph. A down target indicates scrape or connectivity trouble; a healthy target with a flat series may indicate no matching activity, a changed metric, or a dashboard query issue. The team consults the current metrics reference rather than inventing metric names from memory.

Next they divide the investigation by signal. They compare admission controller request volume and duration across the rollout window. If a duration increase begins at the same time as a new policy, they inspect that policy’s rule complexity and the relevant controller logs. They do not infer causation from a chart alone. They review API server responses or Kubernetes Events for denied requests and use PolicyReports to find failures on resources already present. They query a report with `kubectl get policyreport -A` and inspect a specific object with `kubectl describe policyreport`.

For example, suppose a deployment attempt is rejected because a required label is absent. The failed admission response or event identifies the policy decision at request time. If the deployment already exists in audit mode, a report may show a `fail` for that resource. Metrics can show whether the policy is producing an unusual volume or taking longer to evaluate. The operator corrects the manifest or policy through review, then watches all three signals to verify the change.

Before exposing metrics outside the cluster, the administrator records which Prometheus instance needs access, how it authenticates, what network route it uses, and which service address is permitted. The deployment keeps the service private when an in-cluster scraper is sufficient. The operator also verifies that metrics do not become an unauthenticated public endpoint during a chart values change.

## Comparison

| Signal | Best question it answers | Example use | Important limit |
|---|---|---|---|
| Metrics | Is policy or controller behavior changing over time? | Detect rising evaluation duration after rollout | Usually does not identify a full request explanation |
| PolicyReport | What result applies to this existing resource? | Find a noncompliant Deployment and its policy result | Current-state record, not a historical audit log |
| Kubernetes Event or admission response | Why was this request accepted or blocked? | Investigate a rejected create request | May be short-lived unless collected centrally |
| Controller logs or traces | What execution path or error occurred? | Diagnose controller errors or latency contributors | Requires appropriate collection and correlation |

```oca-lab
{
  "id": "kca-l-028-evidence-branch",
  "type": "branch",
  "title": "Diagnose the metrics evidence",
  "prompt": "Use the supplied evidence to choose a narrow, verifiable administrative response.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Admission duration rose after rollout; background duration stayed flat, scrape targets are healthy, and Events tie three denials to `public-service-limit`. What should the on-call administrator inspect?",
      "choices": [
        {
          "label": "Correlate admission metrics with the rollout and inspect the named rule, its context lookup, and the denied request evidence.",
          "verdict": "best",
          "outcome": "The investigation narrows to the controller and rule implicated by the evidence.",
          "explain": "Metrics identify a trend and scope, while Events and rule details provide request-level evidence.",
          "next": "step2"
        },
        {
          "label": "Expose the metrics endpoint publicly and assume the dashboard aggregate identifies the faulty request.",
          "verdict": "avoid",
          "outcome": "The endpoint is exposed while the slow rule remains unknown.",
          "explain": "Making the endpoint public adds exposure without adding the request identity missing from an aggregate. Use the existing restricted scrape path."
        }
      ]
    },
    "step2": {
      "prompt": "The rule context performs a Service API lookup. Its metrics rose with request volume and Events show intermittent lookup errors. What response is appropriate before changing enforcement?",
      "choices": [
        {
          "label": "Default failed API lookups to zero and increase the threshold to stop denials.",
          "verdict": "avoid",
          "outcome": "Lookup failures now appear to be valid zero counts.",
          "explain": "Zero means the query succeeded and returned no matching Services. A failed request establishes no count, so changing the threshold would mask the dependency error."
        },
        {
          "label": "Verify the exact API response and Kyverno read permissions, then test timeout and authorization failure behavior with a controlled request.",
          "verdict": "best",
          "outcome": "Lookup correctness and failure behavior are established without making errors permissive.",
          "explain": "A failed lookup is not an empty Service list. Confirm permissions and response shape before selecting safe failure behavior."
        }
      ]
    }
  },
  "trademark": "Illustrative Kyverno administration exercise. Kyverno is a trademark of the Kyverno project. OpenCert Academy is not affiliated with or endorsed by the project."
}
```

:::predict After a policy rollout, dashboard latency rises. Admission controller request duration increases, background controller duration stays flat, scrape targets are healthy, and Events show three denials from one rule. The current PolicyReport has no entry for the denied objects. Which evidence should drive the first investigation?
Start with the admission path and the named rule, because the changed duration and denials are isolated there while background duration is stable. Correlate the rollout time with the rule and policy metrics, inspect the Events and policy evaluation details for the rejected requests, and compare the policy change with representative request fields. Reports describe current persisted resources and need not contain denied objects. Check whether the rule introduced an extra lookup or expensive evaluation before changing enforcement. Confirm the metrics labels and time window rather than treating an aggregate latency signal as proof of a single cause.
:::

:::warning Common pitfalls
- Assuming a missing dashboard series means there was no policy activity. Check target health, service configuration, and query version.
- Exposing the metrics endpoint publicly for convenience. Prefer a private scrape path and deliberate network controls.
- Treating a PolicyReport as an audit log. It describes current cluster state and can disappear with its resource.
- Using reports alone to explain a denied create. Correlate admission responses or Kubernetes Events with metrics.
- Copying metric names or Helm values across versions without checking current references. Verify against the deployed release.
- Alerting on every short-lived spike. Tune alerts around sustained conditions that an operator can investigate.
:::

:::exam-lens Exam focus
- Explain that Kyverno metrics support monitoring and alerting on policy and controller behavior.
- Recognize the metrics service location and documented default Service type.
- Distinguish metric trends from resource-specific PolicyReport results.
- Use events and admission evidence when diagnosing blocked requests.
- Verify scrape health, version-specific metric definitions, and safe endpoint access.
:::

## Summary

- Kyverno metrics provide operational signals for policy execution and controller behavior.
- Helm can expose controller metrics services in the Kyverno namespace on port 8000.
- The default metrics Service type is `ClusterIP`.
- Metrics, reports, and events provide complementary evidence.
- PolicyReports describe current resource state, not a durable history of every request.
- Check the deployed version’s metrics and chart documentation before changing dashboards or exposure.
