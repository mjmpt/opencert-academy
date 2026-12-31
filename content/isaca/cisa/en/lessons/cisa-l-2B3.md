---
id: cisa-l-2B3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-2B3]
title: "Make IT performance and risk reports decision-ready"
summary: "A regional bank receives monthly technology dashboards with availability, project status, and incident counts. Several measures remain green while customer complaints and recovery delays increase."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Performance Monitoring and Reporting", "Evaluate the monitoring and reporting of IT key performance indicators (KPIs) and IT key risk indicators (KRIs)"]
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT Enterprise Governance of Information and Technology"
    checked: 2026-12-31
    expect: ["align governance objectives with business priorities", "governance system works"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional bank receives monthly technology dashboards with availability, project status, and incident counts. Several measures remain green while customer complaints and recovery delays increase.
:::


## Measures should help someone decide

Performance monitoring gives leaders information about whether technology services and investments support business objectives. A key performance indicator (KPI) measures an outcome or level of performance. A key risk indicator (KRI) signals changing exposure or the likelihood that an objective may be threatened. Organizations may define the terms differently, so the auditor should understand the approved measure catalog.

The bank's dashboard shows availability and incident counts, but customer complaints and recovery delays are rising. The measures may not include the services customers use, the time to restore a specific function, or the effect of repeated incidents. A report can be mathematically correct and still mislead if the measure does not represent the business outcome.

:::brief A green service with a failing recovery
The payment platform met its monthly uptime target. During a major incident, transaction processing took six hours to recover, but the dashboard counted only the time the portal was fully unavailable. Customer complaints increased while the KPI stayed green. The auditor should inspect the measure definition, incident timeline, business impact, and leadership response.
:::

## Connect measures to objectives

Start with the business outcome. If the objective is to process payments reliably, identify the service, user impact, recovery expectations, and dependencies. A measure of server uptime may be relevant but incomplete. A measure of successful transactions or time to restore the payment function may provide more useful context.

Each measure should have a definition, owner, source, calculation, frequency, threshold, and intended audience. Document exclusions and assumptions. If the metric is “availability,” define the service boundary, measurement point, maintenance exclusions, and how partial failures are counted. A number without a definition can be interpreted differently by operations and executives.

Use a balanced set. Outcome measures show what happened. Leading indicators can signal capacity pressure, overdue maintenance, unresolved vulnerabilities, or declining test coverage. Risk indicators should have an owner and response path. Too many measures create noise, while too few hide relevant exposure. Select measures that help decisions rather than fill a dashboard.

| Measure component | Audit question | Example |
| --- | --- | --- |
| Objective | What business result should the measure support? | Complete customer payments |
| Definition | What exactly is counted? | Successful transactions per service interval |
| Source | Where does data originate? | Application events reconciled to settlement records |
| Threshold | When should someone act? | Breach triggers service-owner review |
| Owner | Who investigates and decides? | Payments service owner |
| Action | What follows a threshold breach? | Incident analysis, remediation, and leadership update |

## Test source data and calculation

Reports depend on reliable data. Trace the metric to its source systems and verify completeness, accuracy, timing, and transformations. Compare a sample of dashboard values with source records. Inspect filters, aggregation, time zones, manual adjustments, and exclusions. Determine whether the report includes failed requests, partial service degradation, and provider incidents.

For availability, compare the dashboard with incident records and synthetic transaction monitoring. If the dashboard measures only network reachability, it may miss application errors. If maintenance windows are excluded, examine who approves exclusions and whether unplanned work is categorized correctly. A metric should not be changed after an outage to make performance appear better.

Reperform calculations for selected periods. Confirm that numerator and denominator match the definition. Check for duplicate or missing events. If a provider supplies the data, establish what the provider measured and whether it covers the organization's service boundary. A service-level report is not necessarily the same as a customer outcome measure.

## Distinguish trend from one-time result

A single period can conceal deterioration or improvement. Examine trends, seasonality, baseline changes, and reporting consistency. A spike in incidents may follow a new detection process rather than an increase in failures. A decline in reported vulnerabilities may reflect a scanner outage. Explain these possibilities and corroborate them with other records.

Segment results when context matters. Enterprise averages can hide a branch, product, or customer group experiencing poor performance. A service with 99 percent availability may still have severe impact if the unavailable portion affects a critical function. Aggregated results should be supplemented by material exceptions and service-specific context.

## Use thresholds and escalation paths

Thresholds should reflect risk tolerance, service requirements, and decision authority. Set them before results are known. A threshold without a response path is just a color on a screen. Identify who investigates, who accepts risk, when leadership is notified, and how remediation is tracked.

Check whether breaches are recorded and followed. The team should inspect cases above threshold, evidence of root-cause analysis, action owners, deadlines, and closure verification. A recurring breach may indicate that the threshold is unrealistic, the control is ineffective, or management has not funded a needed change. The response should be documented.

Risk indicators may require judgment. An increasing number of unsupported systems, delayed patches, or supplier incidents can signal rising exposure. Determine whether the measure has a reliable denominator and consistent definition. A count may increase because discovery improved. Leaders need context before deciding whether risk worsened.

## Tailor reporting to decision makers

Operational staff need enough detail to troubleshoot and improve services. Executives need trends, significant exceptions, business impact, and decisions required. The board may need an enterprise view of performance and risk. Reports should not bury important exceptions beneath averages or use technical terms without explanation.

Present uncertainty and limitations. If service data is incomplete or a provider excludes part of the service, state that fact. Avoid false precision when the data does not support it. If an indicator is a proxy, explain what it can and cannot tell the reader.

Governance bodies should ask questions and act on reports. Meeting records can show whether leaders reviewed a breach, assigned action, accepted exposure, or requested better information. A dashboard sent by email does not prove that oversight occurred.

## Work through the bank's dashboard

The auditor obtains the availability definition and traces a reported month to monitoring data, incident records, and settlement outcomes. The team finds that application errors were excluded and recovery time was measured only until the portal responded, not until transactions were processed. It compares complaint trends and service restoration logs with the KPI.

The finding should explain the gap between the metric and the business objective. The auditor can recommend a measure that captures successful payment processing and a separate recovery indicator. Management should set thresholds and assign an owner. Audit follow-up should verify that the measure uses reliable data and that leadership responds to breaches.

## What this objective tests

Look for defined measures tied to objectives, reliable source data, useful thresholds, accountable owners, and action on exceptions. A green indicator is not persuasive when the definition omits a material service outcome or leaders do not respond to deteriorating risk.

:::exam-lens Follow the number to a decision
Choose the response that validates the measure's definition and data, checks context and thresholds, and determines whether the right owner acted. Reporting a metric is not the same as monitoring performance.
:::
