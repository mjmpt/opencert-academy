---
id: gcd-l-035
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.4
lang: en
title: Troubleshoot Cloud Run latency from symptom to cause
summary: Use request metrics, logs, traces, and latency breakdowns to isolate Cloud Run and dependency delays.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/run/docs/troubleshooting/overview
  title: Introduction to Cloud Run troubleshooting
  checked: '2026-12-13'
  expect:
  - Check if the latency is affecting all requests
  - Cloud Run is automatically integrated with Cloud Monitoring
- url: https://docs.cloud.google.com/run/docs/troubleshooting
  title: Troubleshoot Cloud Run issues
  checked: '2026-12-13'
  expect:
  - pending latency
  - user execution latency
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
A media company deploys a new Cloud Run revision for its account API. Most requests remain fast, but some customers report timeouts during the morning traffic peak. Average latency looks normal, and the team is considering adding instances without knowing whether requests wait for capacity, execute slowly, or stall on a dependency.
:::

## What you need to know

### Establish scope before changing capacity
Start by determining whether the symptom affects all requests, one service, one region, one revision, or only the tail of the latency distribution. Compare the incident window with a baseline and align that window to the deployment event. An average can remain low while a small fraction of requests becomes extremely slow. Percentiles such as p95 and p99 reveal this tail behavior. Check whether the client reports the same error and whether the platform request logs contain corresponding entries.

Cloud Run integrates with Cloud Monitoring, so request latency metrics are available without adding a separate collector for basic service metrics. Cloud Logging provides request and application records, while Cloud Trace can help follow sampled requests across dependencies. These signals have different coverage. A trace may not exist for every request, and application logs may omit an outbound call. Absence of a trace is not proof that the request bypassed a dependency.

### Separate queueing from execution
Cloud Run latency breakdown metrics can help distinguish pending delay from time spent in user code. High pending latency indicates time waiting for a container instance, which can occur during cold starts or when active instances have no available concurrency. High user execution latency points toward application work, slow database queries, or a blocked external call. These metrics localize the investigation, but they do not name the exact faulty function or dependency.

Use request count, instance count, concurrency, CPU, memory, and latency together. Low average CPU does not necessarily mean adequate capacity. A single-threaded workload can saturate one core while average CPU across multiple vCPUs appears modest. Concurrency settings also interact with the application’s worker pool. Requests may be accepted by an instance and wait inside the application even when platform queue metrics do not show the same delay.

### Use logs and traces to test hypotheses
Filter request logs by service, revision, status, and time. For a timeout, compare the observed request duration with the configured Cloud Run timeout and inspect whether the platform or application generated the response. Correlate a sampled request with trace data when available. Look for an external call that dominates total duration, retries that multiply wait time, or a database query whose duration changes after a release. Add explicit latency logging around important outbound calls when current telemetry cannot distinguish them.

A symptom can originate outside Cloud Run. A load balancer, API gateway, VPC route, firewall, NAT path, or remote dependency can reject or delay traffic. Compare the request record at each boundary. If the client sees an error but Cloud Run has no matching request, investigate the upstream path first. If Cloud Run records the request and application logs show the failure, work inward from the service. This boundary check prevents tuning the wrong component.

## How it works in practice

The account API team opens the Cloud Run service, selects the Metrics tab, and inspects request latency over the incident window. It compares all-request latency with p95 and p99, then filters by revision and region. The new revision has a p99 increase in one region, while request volume and instance count are similar elsewhere. The team checks pending and user execution latency to see whether time is spent before container handling or inside the application.

Next, the operator filters Cloud Logging for request entries with the affected revision and status. A representative slow request includes a trace identifier. In Cloud Trace, the database span is short, but a call to a profile service consumes most of the duration. Application logs show that retries occur after a connection timeout. The team checks network and dependency health, confirms whether the profile service experienced a regional issue, then follows its rollback or traffic-shaping procedure. Increasing minimum instances would not address the observed dependency wait.

If pending latency had risen instead, the next checks would include startup duration, traffic bursts, instance limits, and whether concurrency was too high for the server’s worker pool. A controlled test can compare the same request at a lower concurrency setting. If user execution latency rises while pending remains low, inspect code paths, resource saturation, database calls, and downstream timeouts. Change one variable during a controlled rollout and compare the same metric dimensions before and after.

Record the hypothesis, evidence, and result in the incident timeline. For example: “p99 increased only on revision r42; pending latency stayed flat; profile-service span grew from 40 ms to 1.8 s.” This statement is testable and directs another responder to the evidence. Avoid writing “Cloud Run is slow” when the measured delay is in a downstream span. After recovery, decide whether to add an alert, tracing span, dependency timeout, or runbook step that would shorten the next investigation.

## Comparison

| Evidence | Likely area to investigate | Next check |
| --- | --- | --- |
| Pending latency rises before container handling | Cold starts or available concurrency | Startup behavior, instance capacity, request bursts |
| User execution latency rises | Application or dependency work | Trace spans, query durations, outbound-call logs |
| Client error has no matching Cloud Run request | Upstream gateway or network path | Load balancer, gateway, DNS, routing, firewall |
| p99 rises while average remains stable | Limited slow-request population | Filter by revision, region, request type, and trace |

:::predict Cloud Run p95 latency rose from 400 ms to 2.1 s after a release; request volume is stable, instance startup latency is unchanged, and traces show 1.4 s inside a database call. Which hypothesis fits best?
Investigate the database dependency and the released query path first, using correlated traces and logs; the stable startup evidence does not support scaling cold starts as the primary cause.
:::

:::warning Common pitfalls
- Scaling instances before identifying where latency accumulates can add cost without fixing a dependency bottleneck. Use latency breakdowns first.
- Looking only at the mean hides tail regressions. Compare percentiles and segment by revision or region.
- Assuming low CPU means there is no saturation overlooks single-threaded code and worker-pool limits. Inspect concurrency and application queues.
- Treating a missing trace as proof of no dependency call ignores sampling and instrumentation gaps. Check logs and add explicit spans where needed.
- Blaming Cloud Run for an error that never reached the service wastes time. Compare client, gateway, and platform records.
- Changing timeout and concurrency settings together makes the result hard to interpret. Adjust one control and observe the same traffic pattern.
:::

:::exam-lens Exam focus
- Scope a latency symptom by time, revision, region, and percentile.
- Use pending and execution latency to distinguish routing or capacity delay from application work.
- Correlate Cloud Monitoring metrics with request logs and traces.
- Check upstream gateways and dependencies when the platform has no matching request.
- Choose a mitigation based on evidence rather than a single average metric.
:::

## Summary

- Separate the affected population from the unaffected baseline.
- Percentiles expose slow requests hidden by average latency.
- Pending latency and user execution latency point to different investigation paths.
- Logs and traces identify platform boundaries and dependency spans when instrumented.
- Validate one mitigation against the same dimensions and time window.
