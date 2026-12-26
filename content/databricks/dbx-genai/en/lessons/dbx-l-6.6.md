---
id: dbx-l-6.6
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-6.6]
lang: en
title: "Tracking a live LLM endpoint with inference tables and Agent Monitoring"
summary: "Inference tables provide governed payload evidence for live endpoints. Agent Monitoring interprets sampled traffic into quality and operational signals. Sampling economics make continuous judging affordable and honest. Version aligned trends attribute breaks to releases and refreshes. Alert ownership turns signals into operational response."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
    title: "Set up production monitoring (Databricks docs)"
    checked: 2026-12-10
    expect: ["production monitoring"]
  - url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
    title: "Governance for model serving endpoints (Databricks docs)"
    checked: 2026-12-10
    expect: ["Enable inference tables", "Rate limits"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A customer facing endpoint needs continuous oversight after launch. Product wants quality trends, operations wants latency and error visibility, and compliance wants request and response records retained under governance. The engineer must combine inference tables for payload records with Agent Monitoring for quality and operational signals over the live endpoint.
:::

## What you need to know

### Inference tables are the governed payload record

Enabling inference tables on an endpoint logs requests and responses into Unity Catalog managed Delta tables, giving operators a queryable record of what the live service actually received and returned. That record supports incident diagnosis, sampled quality scoring, and compliance retention under table permissions. Payload logging limits and schema details follow current gateway documentation rather than assumptions, and the design states retention alongside enablement. Exam stems describing missing live evidence point at unenabled payload logging. The first setup decision is turning the record on with governed placement, because every later monitoring feature reads from evidence like this.

### Agent Monitoring turns records into managed signals

Agent Monitoring builds continuous quality and operational oversight over agent and endpoint traffic, sampling production traces, applying scorers, and tracking latency, errors, and cost signals with alerting hooks. Where inference tables supply durable records, monitoring supplies the managed interpretation layer teams watch in operations. The distinction matters in design reviews: enabling logs without monitoring leaves interpretation to ad hoc queries during incidents, while monitoring without governed records has no durable evidence base. Stems asking how a live endpoint is tracked expect both layers named with their roles, not a dashboard screenshot labelled as strategy.

### Quality sampling, not exhaustive judging, fits live economics

Scoring every production response with judge models is usually uneconomic, so monitoring samples traffic by volume, risk, or segment and trends the sampled quality signals. Sampling rules, scorer sets, and alert thresholds are design decisions recorded beside enablement. Sensitive payloads in sampled traces follow masking and retention discipline from domain five. Alert thresholds connect to owners and response playbooks, such as rollback evaluation or prompt alias review. Exam options proposing to judge all traffic forever, or to monitor nothing until complaints arrive, fail the economics and evidence tests respectively. Sample deliberately and trend honestly.

### Operations reads trends against change events

Monitoring value appears when trend breaks align with releases, prompt alias movements, index refreshes, and traffic shifts. Dashboards should let operators slice by version bindings, endpoint, workspace segment, and time, joining quality with latency and cost. Incident response then starts from the aligned break instead of user reports. This change aligned reading is the live counterpart of evaluation version comparisons from domain three. Stems describing a quality drop with no attribution path are testing whether monitoring records the bindings needed to attribute. Design the slices before the incident, or the trend is a mystery with good graphics.

## How it works in practice

The example lists the monitoring stack layers and their roles. Enablement and table placement follow current gateway and monitoring documentation for the workspace in use.

```python
MONITORING_STACK = [
    {'layer': 'inference tables', 'role': 'governed request and response records'},
    {'layer': 'agent monitoring', 'role': 'sampled quality, latency, error, and cost signals'},
    {'layer': 'alert ownership', 'role': 'thresholds routed to named responders'},
]
```

Walk the scenario requests across the stack. Compliance receives governed Delta records with retention and permissions from the inference layer. Operations receives latency, error, and cost trends sliced by version from the monitoring layer. Product receives sampled quality trends with scorer definitions shared with evaluation. Nobody receives a raw firehose and a wish. In the exam, when a stem asks how a live endpoint is tracked, answer with layers and roles first, sampling and slicing second, and ownership third. Options that name only a dashboard, only a log table, or only user feedback each cover one layer of a three layer answer and should lose to the complete stack.

Live tracking reviews should close with a change log rehearsal. Pick a past release window and reconstruct, from inference tables and monitoring trends alone, which model, prompt, and index bindings served at each hour and where quality or latency moved. Gaps in that reconstruction are instrumentation defects to fix before the next incident demands the same trick under pressure. Teams that can replay their own history confidently answer regulator and customer questions in hours. Those that cannot, argue from memory. Exam stems about untraceable live behaviour are really about missing bindings in the monitoring design. Rehearse reconstruction until the record tells the story unaided.

### Comparison

| Layer | Role in live tracking | Failure when absent |
| --- | --- | --- |
| Inference tables | Governed payload records in Unity Catalog Delta tables | Incidents argued from memory, no durable evidence |
| Agent Monitoring | Sampled quality and operational signals with trends | Logs exist but nobody trends or alerts on them |
| Sampling and thresholds | Affordable judging with owned alert rules | Uneconomic full judging or silent quality decay |
| Change aligned slicing | Breaks attributed to releases and refreshes | Trend breaks investigated without attribution anchors |

Records, interpretation, sampling rules, and change alignment form one live tracking stack.

A dashboard shows no requests from a newly deployed application during its first hour. The application owner has three successful response IDs. Compare the endpoint name and deployment time with the monitoring configuration. Look for the identifiers in the approved inference records and check the most recent ingestion time. A delay in recording can make a working endpoint look idle. If records are present but the chart is empty, check the chart’s version filter and time zone. Leave the interval marked incomplete until the discrepancy is explained. Record a known request and the time it became visible so the next operator has a measured reference.

:::predict After launch, product needs quality trends, operations needs latency and error visibility, and compliance requires governed request and response records. What monitoring design should serve these needs?
Combine inference tables and Agent Monitoring with scoped retention and access rules. Track quality and operational signals over live traffic, verify that records are governed, and define owners and response thresholds. Production monitoring complements pre-release evaluation rather than replacing it.
:::

:::warning Common pitfalls
- Enabling payload logs with no monitoring interpretation or alert ownership.
- Promising to judge every live response regardless of scorer economics.
- Retaining inference records without governance, retention, or masking discipline.
- Slicing trends without version bindings, blocking change attribution.
- Treating user complaints as the monitoring system of record.
:::

:::exam-lens Exam focus
- Enable inference tables for governed live request and response records.
- Layer Agent Monitoring quality and operational signals over those records.
- Sample traffic deliberately with shared scorers and owned alert thresholds.
- Slice trends by version and change events for incident attribution.
:::

## Summary

- Inference tables provide governed payload evidence for live endpoints.
- Agent Monitoring interprets sampled traffic into quality and operational signals.
- Sampling economics make continuous judging affordable and honest.
- Version aligned trends attribute breaks to releases and refreshes.
- Alert ownership turns signals into operational response.
