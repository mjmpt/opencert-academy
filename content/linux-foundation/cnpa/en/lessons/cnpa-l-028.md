---
id: cnpa-l-028
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-6.2
lang: en
title: Use DORA metrics to evaluate delivery changes
summary: Read the current five DORA metrics as service-level throughput and instability signals for improvement.
origin: ai-draft
sources:
- url: https://dora.dev/guides/dora-metrics/
  title: DORA software delivery performance metrics
  checked: '2026-12-13'
  expect:
  - DORA has identified five software delivery performance metrics
  - "Change lead time"
  - "Deployment rework rate"
- url: https://dora.dev/insights/dora-metrics-history/
  title: A history of DORA software delivery metrics
  checked: '2026-12-13'
  expect:
  - DORA now utilizes five metrics to measure software delivery performance
  - failed deployment recovery time
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A financial services platform team has introduced a reusable deployment workflow for several product teams. A director asks whether the workflow improved delivery, pointing to more weekly deployments. The operations lead notes that emergency fixes increased, and one service had a regional dependency failure unrelated to a release. The group needs a shared way to examine delivery speed and instability without treating unlike services or every outage as the same event.

## What you need to know

### The current model has five measures

DORA's current software delivery performance model groups five metrics into throughput and instability. Throughput includes change lead time, deployment frequency, and failed deployment recovery time. Instability includes change fail rate and deployment rework rate. The model helps a team inspect how software changes move to production and what disruption or unplanned work follows. It is not a single score that proves a platform team's value.

Change lead time measures elapsed time from a code change being committed to version control through deployment to production. Deployment frequency measures how often changes are deployed over a period, or the time between deployments. Failed deployment recovery time measures how long it takes to recover when a deployment fails and needs immediate intervention. Change fail rate is the proportion of deployments requiring immediate intervention, such as a rollback or hotfix. Deployment rework rate is the proportion of deployments that are unplanned work resulting from a production incident.

The metric names matter because older materials may use a four-key model or call recovery MTTR. DORA refined recovery to focus on failures caused by a production change, rather than every cause of service impairment. It also added deployment rework rate as a fifth measure. When reading older reports, check the definition and publication date before comparing their values with current reporting.

### Read throughput and instability together

A team can increase deployment frequency while also increasing the rate of failed deployments. Looking at frequency alone could reward risky behavior. Conversely, a team might lower failure rates by deploying rarely, leaving changes unvalidated for long periods. Throughput and instability together reveal more of this picture. They are complementary factors, not opposite ends of one fixed tradeoff. DORA's guidance describes speed and stability as capable of improving together.

The measures also have different denominators. A change fail rate uses deployments as its denominator and counts deployments that need immediate intervention after release. Deployment rework rate counts unplanned deployments arising from incidents. Keep the event definitions stable. A rollback and a hotfix may both be intervention, while a planned maintenance release should not automatically be labeled rework. If a service changes its deployment model, record the definition change before comparing periods.

### Set context before comparing

DORA recommends using the measures for an application or service and interpreting them in context. A mobile service with daily changes and a batch platform with monthly maintenance may have different deployment patterns. Combining them into one organization-wide number can obscure both. Establish the service boundary, period, and operational context. If comparing teams, confirm they classify production, deployments, and interventions in the same way.

Use the measures to ask questions, not to rank engineers or create a universal target. When a lead time rises, examine review delay, batch size, build queues, and release approvals. When change fail rate rises, inspect test coverage, deployment risk, observability, and rollout practices. A metric is a signal for investigation. It does not by itself identify the cause or prescribe a fix.

### Choose improvements with a learning loop

Start by establishing a baseline and checking whether the data is complete enough for the decision. Discuss the delivery path with the cross-functional team responsible for building, delivering, and operating the service. Pick a bottleneck that the team can influence. A small change, such as reducing batch size or removing a redundant manual handoff, may affect several measures. State what the team expects to change and what would count as an unwanted side effect.

After the intervention, review the metrics and operational evidence over a comparable period. Use retrospectives and team feedback to check whether the workflow became easier and whether customer impact changed. If the result is mixed, adjust the next experiment rather than hiding a metric. The purpose is ongoing improvement in the delivery system, not competition between services.

### Metric comparison

| Metric | Factor | Operational question |
|---|---|---|
| Change lead time | Throughput | How long does a code change take to reach production? |
| Deployment frequency | Throughput | How often does this service deploy changes? |
| Failed deployment recovery time | Throughput | How long to recover from a failed deployment that needs intervention? |
| Change fail rate | Instability | What share of deployments require immediate intervention? |
| Deployment rework rate | Instability | What share of deployments are unplanned incident response work? |

## How it works in practice

The team first defines a deployment event as a production change for one named service. It records the commit timestamp, production deployment timestamp, and whether the deployment required immediate rollback or hotfix. It separately marks unplanned deployments made to address production incidents. The service owner documents how partial rollouts and canceled deployments are treated, then checks sample records with the release team before publishing a baseline.

During the first month, the service has 20 production deployments. Median change lead time is 18 hours. The team deploys on most business days. Three deployments require immediate intervention, so the change fail rate is 3 divided by 20, or 15 percent. Two other deployments are unplanned incident fixes, so deployment rework rate is 2 divided by 20, or 10 percent. A failed deployment that needs immediate intervention takes 90 minutes to restore, so the recovery-time record is 90 minutes for that event. If several such events occur, report the chosen aggregation method, such as median, with the time period.

The group does not infer that deployment frequency caused the failures. It reviews the three failure records. Two involved large changes crossing service boundaries; one came from an incompatible configuration default. The team proposes smaller changes and adds a validation check for that default. It writes down expected effects: lower change fail rate and stable or lower lead time, while maintaining service reliability. It then observes the same service for a comparable period and discusses anomalies such as a seasonal release freeze.

A compact review note keeps interpretation visible:

```text
Service: claims-api
Window: calendar month
Throughput: lead time, deployments, failed deployment recovery time
Instability: change fail rate, deployment rework rate
Intervention: smaller release batches and configuration validation
Review: compare like periods, inspect incidents, confirm customer impact
```

Suppose the next month has 24 deployments and two require intervention. The change fail rate is now about 8.3 percent. Lead time falls to 14 hours, and the team observes one incident-driven rework deployment. The result is encouraging, but the team checks whether fewer failures reflect lower traffic or missing incident classification. It also checks reliability and user reports. A single month does not establish a durable trend. The team continues to review the measures over time and revises the intervention if evidence changes.

This method separates measurement from judgment. The arithmetic makes the rate reproducible. The service context and incident review make it meaningful. A platform initiative can then be evaluated by whether it changed the service's delivery process and outcomes, rather than by portal adoption or the volume of platform tickets alone.

## Common pitfalls

- **Using only deployment frequency.** Read throughput alongside instability and operational outcomes.
- **Applying the older four-metric model without checking definitions.** Use current five-metric terminology and document historical comparisons.
- **Counting unrelated outages as failed deployment recovery.** Attribute recovery events to production changes that caused impairment.
- **Combining unlike applications into one score.** Establish service-level context and consistent event rules.
- **Treating a metric as a performance target for individuals.** Use it to identify system constraints and support shared improvement.
- **Claiming causation from a short period.** Check data quality, comparable windows, incidents, and customer impact.

## Exam focus

- Name the five current DORA metrics and group them into throughput and instability.
- Distinguish change lead time from deployment frequency and recovery time.
- Distinguish change fail rate from deployment rework rate by their event definitions.
- Recognize why current recovery terminology focuses on failed deployments.
- Explain why service context and trends matter more than broad team rankings.

## Summary

- DORA's current model contains three throughput metrics and two instability metrics.
- Each measure needs consistent event definitions, population, service boundary, and time window.
- Throughput and instability should be read together, with operational reliability and customer impact.
- A metric can identify where to investigate, but it does not prove the cause of a change.
- Teams use baselines, focused interventions, and review over time to improve delivery.
