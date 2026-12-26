---
id: sap-l-5.3
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-5.3]
lang: en
title: "Design observability and monitoring solutions: metrics, logs, traces and SLOs"
summary: "Symptoms beat infrastructure vitals for paging. Logs must survive the instances that produced them. Traces locate the dependency that metrics only suspect. Error budgets convert reliability into a release governor. Observability signals are priced architecture like any workload."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch (AWS)"
    checked: 2026-12-10
    expect: ["cloudwatch"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
    title: "What is CloudWatch Logs (AWS)"
    checked: 2026-12-10
    expect: ["cloudwatch logs"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
    title: "What is AWS X-Ray (AWS)"
    checked: 2026-12-10
    expect: ["x-ray"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
    title: "CloudTrail concepts (AWS)"
    checked: 2026-12-10
    expect: ["management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
    title: "AWS Config (AWS)"
    checked: 2026-12-10
    expect: ["aws config"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A checkout service fails slowly for forty minutes while dashboards show green servers. CPU is normal, nobody traces which downstream slowed, application logs sit on instances that were replaced, and the first customer signal is a social media post. You need observability design across metrics, logs and traces with service level objectives that tell operators what users actually experience.
:::

## What you need to know

### Metrics and alarms tied to user experience

Amazon CloudWatch collects metrics from AWS services and applications, stores them with retention tiers, and alarms on threshold breaches, anomaly detection and composite conditions. Service metrics such as load balancer request counts, target response times and 5XX rates describe user facing behaviour better than host CPU. Application custom metrics and CloudWatch Embedded Metric Format let code emit business signals such as checkout completions and payment latency percentiles into the same alarm system. Alarm design follows symptoms users feel: error ratio, latency percentiles and saturation of the constraining resource, with thresholds derived from service level objectives rather than round numbers.

Dashboard design mirrors the questions operators ask during incidents. A service dashboard shows request rate, error ratio, latency percentiles, downstream dependency health and deployment markers on one view. Infrastructure dashboards such as Auto Scaling activity and database connections support diagnosis after symptom alarms fire. Composite alarms suppress child alarm storms when a known parent condition explains them. Alarm routing reaches the owning on call through SNS and incident tooling with runbook links attached, because an alarm without an owner and a runbook is a notification to nobody.

### Logs that survive instances and answer questions

Application logs shipped to CloudWatch Logs survive instance replacement and aggregate across fleets for search. Structured logs in JSON with correlation identifiers, service, version and tenant fields make queries across services practical. Log ingestion design controls cost through retention periods, filter metrics that extract countable signals from log events, and subscription filters that stream selected events to the analytics store or security tooling. Agent based shipping from EC2 and on premises, FireLens for containers, and Lambda log delivery patterns cover the main sources. High volume debug logging is sampled or level controlled, because log cost and ingestion lag are architecture outcomes.

CloudTrail complements application logs by recording API activity for security and audit questions, while VPC Flow Logs record network conversations. The three log classes answer different incident questions and belong in retention tiers matched to investigation needs. Sensitive data in logs is a design defect to prevent with structured field discipline and masking, because logs are copied widely and retained long. Log based metric filters can turn a specific error string into an alarm when no custom metric exists, which is a pragmatic bridge while proper instrumentation is built.

### Distributed tracing and service maps

AWS X-Ray collects traces showing a request path across services, with segments showing downstream latency and errors per hop. The service map visualises dependencies and traffic volume, which identifies the slow downstream in the scenario faster than host metrics. Sampling rules balance trace completeness against cost and overhead, keeping head traces for broad visibility and tail sampling for errors and slow requests where supported. OpenTelemetry instrumentation feeds vendors and X-Ray alike, so tracing investment is not locked to one backend. Trace identifiers propagated in logs correlate a slow request across service logs, metrics and traces during investigation.

Tracing detects failure modes metrics hide, such as one slow dependency consuming thread pools while aggregate CPU stays normal, and retry storms between two services that inflate counts without errors. Anomaly detection on trace latency and error patterns surfaces degrading paths before thresholds trip. The design records sampling rates per service, retention for traces, and correlation identifier conventions as platform standards. Observability is finally governed by service level objectives and error budgets owned by service teams, with dashboards and alarms generated from SLO definitions rather than hand tuned per incident.

### SLOs, error budgets and operational learning

A service level objective states the user experience target, such as 99.9 percent successful checkouts over thirty days or p95 latency under 400 ms. The complement is the error budget, the permitted failure quantity that trades reliability work against feature velocity. Multi window burn rate alarms detect fast budget consumption during incidents and slow consumption trends before the monthly objective fails. Deployment markers and change records on dashboards let operators separate bad change incidents from infrastructure incidents within minutes. Post incident reviews convert alarm gaps into instrumentation backlog owned by the service team.

Observability cost is designed like any other workload cost. Metric resolution and retention, log ingestion volume, trace sampling and custom metric cardinality each carry charges that scale with careless instrumentation. Cardinality discipline avoids per user or per order high cardinality dimensions in metrics, reserving those fields for logs and traces. Retention tiers match investigation windows for each signal class. The exam expects observability answers to combine CloudWatch metrics and alarms, centralised logs, distributed tracing, SLO based alerting and cost conscious signal retention into one operating model, with owners and runbooks attached to every alarm.

## How it works in practice

Instrument checkout with symptom metrics, structured central logs and X-Ray tracing, then alarm on SLO burn. The command block creates a latency alarm shape and lists log groups for the service.

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-p95-latency --namespace AWS/ApplicationELB --metric-name TargetResponseTime --statistic p95 --period 300 --threshold 0.4 --comparison-operator GreaterThanThreshold --evaluation-periods 2 --alarm-actions arn:aws:sns:us-east-1:111122223333:checkout-alerts --region us-east-1
aws logs describe-log-groups --log-group-name-prefix /checkout --region us-east-1
```

Step 1: emit request, error and latency metrics per service with deployment version dimensions, and build dashboards keyed to the checkout SLO rather than host utilisation.

Step 2: ship structured JSON logs to CloudWatch Logs with correlation identifiers on every record, set retention per log class, and create metric filters for the top application error signatures.

Step 3: instrument services with X-Ray or OpenTelemetry tracing, configure sampling that retains errors and slow traces, and propagate trace identifiers into logs for cross signal correlation.

Step 4: define the checkout SLO and error budget, create multi window burn rate alarms routed to the owning on call with runbook links, and rehearse a slow dependency game day to prove detection time.

### Comparison

| Signal | Answers | Watch out for cost in |
| --- | --- | --- |
| CloudWatch metrics and alarms | Are users succeeding and how fast | Custom metric cardinality and retention |
| Centralised logs | What exactly happened on this request | Ingestion volume and retention windows |
| Distributed traces | Which hop consumed the time | Sampling rate on high volume paths |
| CloudTrail and flow logs | Who called what and where traffic flowed | Data event scope and query volume |
| SLO burn rate alarms | Are we spending the error budget dangerously | Dashboard sprawl without owners |

:::predict Checkout latency rises for 40 minutes while server CPU remains normal, and replaced instances no longer hold the relevant application logs. What should the on-call team use to locate the user-visible failure?
Start with symptom signals such as checkout error ratio and latency percentiles, then inspect traces for the slow downstream hop. Search centralized structured logs by trace or correlation identifier and compare the affected requests with deployment markers. Host CPU being normal does not rule out a blocked dependency, connection-pool saturation, or retry amplification. Define an SLO-linked burn alert and retain logs beyond instance life so the incident evidence remains available. Attach the service owner and runbook to the alert.
:::

```oca-lab
{
  "id": "sap-c03-checkout-observability-triage",
  "type": "branch",
  "title": "Trace the checkout symptom across signals",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Checkout latency is elevated while host CPU remains normal. Which evidence should the on-call inspect first to locate the user-visible failure?",
      "choices": [
        {
          "label": "Compare checkout latency and error-rate signals, then inspect traces for the slow downstream hop.",
          "verdict": "best",
          "outcome": "The investigation starts from customer symptoms and follows the request to the dependency consuming time.",
          "explain": "Normal host CPU does not rule out a slow dependency or connection-pool saturation. SLO-linked latency and error signals establish impact, and traces identify the slow hop.",
          "next": "second"
        },
        {
          "label": "Wait for CPU to cross its threshold before opening application telemetry.",
          "verdict": "avoid",
          "outcome": "The on-call may miss a user-impacting failure that does not saturate host CPU.",
          "explain": "Infrastructure utilization is diagnostic context, not a substitute for user-facing latency and error signals. Trace the affected request path while the symptom is present."
        }
      ]
    },
    "second": {
      "prompt": "The affected instances were replaced, and their local logs are gone. How should the team investigate the requests that exceeded the latency objective?",
      "choices": [
        {
          "label": "Restart the remaining instances and rely on a new sample of local logs.",
          "verdict": "avoid",
          "outcome": "The original incident evidence remains unavailable and restarting can erase more diagnostic context.",
          "explain": "Local logs do not survive replacement reliably. Central structured logs with correlation identifiers should be retained so the team can find records for the slow traces."
        },
        {
          "label": "Query centralized structured logs by trace or correlation identifier and compare the affected requests with deployment markers.",
          "verdict": "best",
          "outcome": "The team can connect retained request details to the slow dependency and any recent change.",
          "explain": "Central log retention preserves evidence beyond instance life. Correlation identifiers connect logs to traces, and deployment markers help distinguish a change-related incident from a dependency issue."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Alarming on host CPU while user facing error and latency signals stay unmeasured.
- Leaving application logs on instances that Auto Scaling replaces during incidents.
- High cardinality custom metrics per user or order that explode cost without insight.
- Tracing at full sample on every path regardless of volume and budget.
- Creating alarms with no owner, runbook or routing to the service team.
:::

:::exam-lens Exam focus
- Alarm on user symptom metrics derived from SLOs.
- Ship structured logs centrally with correlation identifiers and retention tiers.
- Trace requests across services to find the slow hop.
- Route every alarm to an owner with a runbook link.
- Design signal retention and cardinality for cost as well as insight.
:::

## Summary

- Symptoms beat infrastructure vitals for paging.
- Logs must survive the instances that produced them.
- Traces locate the dependency that metrics only suspect.
- Error budgets convert reliability into a release governor.
- Observability signals are priced architecture like any workload.
