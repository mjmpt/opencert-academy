---
id: kcsa-l-035
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.3
lang: en
title: Build useful security observability across a cluster
summary: Correlate metrics, logs, traces, and audit records while protecting their
  availability and sensitivity.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/observability/
  title: Observability (Kubernetes)
  checked: '2026-12-13'
  expect:
  - metrics, logs, and traces
  - not a replacement for a full monitoring pipeline
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
  title: Auditing (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Metadata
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
A regional retailer receives an alert that a payment service began returning intermittent errors after a routine deployment. The on-call team needs to determine whether the cause is resource pressure, a failing dependency, or an unexpected change to cluster access. Logs exist only on worker nodes, and the dashboard shows CPU usage but no request path or record of who changed the deployment.
:::

## What you need to know

### Signals answer different questions

Observability combines metrics, logs, and traces to help operators understand cluster and application health. These signals overlap, but one is not a substitute for the others. Metrics are numeric measurements over time. They help expose rates, saturation, error ratios, and trends. A log is an event record with context such as timestamp, severity, and message. A trace connects spans from a request as it moves through services. Together, they can explain what changed, when it changed, and how the effect propagated.

Kubernetes components expose metrics, including the API server, scheduler, controller manager, kube-proxy, and kubelet. A metrics pipeline commonly scrapes endpoints and stores samples in time-series storage. Dashboards and alert rules query that data. The cluster Metrics API serves CPU and memory usage for nodes and Pods through the API aggregation layer. Tools such as `kubectl top` use it, as can autoscaling components. It is intentionally narrow. It does not replace a monitoring system with historical retention, broad component metrics, alerting, and analysis.

Application containers commonly write to standard output and standard error. The runtime and kubelet make container logs available through the Kubernetes logging interface, but node-local files disappear with a failed or replaced node unless a separate collection and retention design exists. A cluster-level logging system forwards entries to storage whose lifecycle is independent from Pods and nodes. System component logs may be collected differently depending on whether the component runs in a container or directly on the host. Confirm the distribution's layout rather than assuming every log is returned by `kubectl logs`.

Traces focus on request flow and timing across boundaries. A trace can show that a request spent most of its time waiting on an inventory service, even when the payment Pod's CPU appears normal. Traces require instrumentation or components that emit spans, a collection path, and a backend that stores and presents them. They may include attributes that reveal user or request data, so collection and retention need the same care as logs.

### Audit records are a security signal

Kubernetes auditing records API requests and their stages. An audit policy determines which events and fields are recorded, and a backend persists the resulting records. The API server supports a log backend and a webhook backend. Audit records help answer who initiated an API action, what object it targeted, when it happened, and the outcome or stage. They complement application logs and metrics; an application log may report a failed payment while an audit record may show that a ServiceAccount or workload configuration changed shortly before the failure.

Audit coverage is a design choice. A policy that records too little can omit evidence needed during investigation. Recording request and response bodies broadly can create large volumes and expose sensitive values. Select rules based on the investigation need, then protect the destination, restrict access, set retention, and test that events arrive. A backend outage can cause buffering, dropped events, or in some configured modes API request impact. Monitor the audit export counters and API server logs. Security visibility that quietly stops collecting is not effective visibility.

### Correlation and integrity

Use shared time synchronization and stable identifiers where practical. Include cluster, namespace, workload, container, and deployment revision as fields or labels that allow a responder to join evidence. Avoid unbounded labels such as raw user IDs on high-volume metrics. They can cause excessive cardinality, cost, and storage pressure. Put detailed identity or request context in access-controlled logs or traces when justified.

Treat telemetry as sensitive and operationally important. Restrict who can query it, encrypt transport to collection endpoints, and separate write permissions from read permissions. A compromised workload should not be able to erase the central copy of its own evidence. Apply retention and deletion rules to the backend, not just to the Pod. Validate clocks and collection health, since missing or skewed timestamps make cross-source analysis unreliable.

## How it works in practice

The retailer first scopes the incident to one namespace and one deployment revision. The responder checks Pod health and recent container output, then compares resource and application signals. The following commands are read-only and help identify local evidence; they do not prove that central collection is complete.

```sh
kubectl -n payments get deploy,pods -o wide
kubectl -n payments rollout history deployment/checkout
kubectl -n payments logs deployment/checkout --since=30m --all-containers=true
kubectl -n payments top pods
kubectl get --raw /apis/metrics.k8s.io/v1beta1/namespaces/payments/pods
```

If `kubectl top` reports that the Metrics API is unavailable, the responder checks whether Metrics Server or another implementation is installed and healthy. They do not infer that application metrics, audit logging, or historical monitoring are also unavailable. Those are separate pipelines. The team then queries the central metrics backend for request error rate, latency, and resource saturation around the rollout time. It checks the log store for application and system component messages, and follows a representative trace across checkout and inventory.

For the access question, the cluster administrator searches the protected audit backend for changes to the deployment, service account, and relevant configuration objects during the incident window. They verify the actor and request context, and compare the event timestamp with the rollout revision and application errors. An audit event may show that a request occurred; it does not by itself prove a malicious motive. The team preserves relevant records under its incident process and records the query time range and source systems.

A practical collection review checks the pipeline from source to destination. Confirm that scrape targets are reachable and authorized. Confirm that log agents can read expected node paths and forward data. Check trace exporter and collector health. Generate a harmless test event in a non-production namespace and follow it to the intended backend. Alert on collection failures and dropped audit events, not only on workload symptoms. These checks turn an architecture diagram into evidence that each link currently works.

### Comparison of evidence types

| Evidence | Best question it answers | Typical limitation |
|---|---|---|
| Metrics | How often, how many, or how saturated over time? | Aggregation can hide an individual request or actor |
| Application and system logs | What event or error was recorded? | Node-local retention may be short or lost with a node |
| Distributed traces | Where did a request spend time across services? | Requires spans and careful control of sensitive attributes |
| API audit events | Who called the Kubernetes API and what was targeted? | Scope depends on policy and backend delivery |
| Metrics API | What CPU and memory usage is available for nodes and Pods? | Narrow resource view, not a full monitoring system |

### Node pressure during an outage

During a payment delay, the dashboard shows longer request times than usual. The application log contains repeated timeout messages, the API audit record shows no corresponding write failures, and the metrics show node resource pressure beginning at the same time. One team proposes an RBAC change because the incident is in a sensitive namespace. Another proposes restarting every Pod. The current evidence supports resource pressure as a competing explanation and does not show an authorization denial. Correlate timestamps, workload metrics, and node condition history before changing access. If the pressure aligns with the latency, address capacity or workload behavior through the normal change process, then retain the audit evidence to show why the RBAC hypothesis was not supported.

:::predict Which explanation is best supported by these signals, and what evidence weakens the RBAC theory?
Node resource pressure starts with the latency, while the audit records show no corresponding write denial. That timing supports a capacity or workload issue more directly than RBAC. Correlate the specific affected workload and node metrics before restarting or changing permissions.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-l-035-signal-triage-branch",
  "type": "branch",
  "title": "Triage the payment latency evidence",
  "prompt": "Compare timing and signal type before selecting a response.",
  "start": "signals",
  "nodes": {
    "signals": {
      "prompt": "Latency rises with node pressure. Logs show timeouts; audit records show no write denials. What first?",
      "choices": [
        {
          "label": "Correlate the workload with node metrics and condition history before changing permissions.",
          "next": "response",
          "verdict": "best",
          "outcome": "The leading hypothesis is tested",
          "explain": "Pressure aligns with latency and no authorization denial is recorded. Correlation tests the cause."
        },
        {
          "label": "Expand RBAC because the service handles payments.",
          "verdict": "avoid",
          "outcome": "Sensitivity is mistaken for evidence",
          "explain": "The timing is unexplained by RBAC, and no denied writes appear. Broader access adds risk."
        }
      ]
    },
    "response": {
      "prompt": "Metrics confirm the affected Pod shares the pressured node and its usage rises with latency. What response fits?",
      "choices": [
        {
          "label": "Restart every Pod and close the incident if the dashboard clears.",
          "verdict": "avoid",
          "outcome": "The cause may recur",
          "explain": "A restart does not establish a durable correction and can lose useful state."
        },
        {
          "label": "Address the measured capacity or workload condition through change control, then compare signals after the change.",
          "verdict": "best",
          "outcome": "Response follows measured cause",
          "explain": "Follow-up tests whether intervention changed the correlated signals and retains the audit evidence."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes observability exercise. Kubernetes is a registered trademark of The Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating `kubectl top` as complete monitoring.** It provides resource usage through the Metrics API. Use a separate metrics pipeline for history, broad signals, and alerting.
- **Keeping logs only on nodes.** A node failure or Pod replacement can remove local evidence. Forward records to independently managed storage.
- **Assuming audit records include every useful field.** The audit policy controls what is captured. Review it against incident questions and sensitive-data constraints.
- **Collecting every label as a metric dimension.** High-cardinality values can overwhelm storage. Keep dimensions bounded and place detailed context in controlled logs.
- **Trusting a green dashboard without collection checks.** A stale dashboard can look quiet. Alert on scrape gaps, forwarding failures, and audit export errors.
- **Giving workloads write access to central evidence.** Separate collection credentials and backend administration from ordinary workload identities.
:::

:::exam-lens Exam focus
- Distinguish metrics, logs, traces, and audit events by the questions each answers.
- Explain why the Metrics API and `kubectl top` do not replace a monitoring pipeline.
- Describe how API audit policy and backend choices affect security investigations.
- Identify risks from node-local retention, sensitive telemetry, and collection failures.
:::

## Summary

- Combine numeric trends, event records, request traces, and API audit evidence for a useful incident view.
- The Metrics API is a narrow resource-usage interface, not a general monitoring store.
- Central log storage survives the lifecycle of individual Pods and nodes.
- Audit policy controls which API activity is retained, and backend health must be monitored.
- Protect telemetry access, retention, transport, and integrity as part of the platform security design.
