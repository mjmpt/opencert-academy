---
id: cisa-l-4A6
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A6]
title: "Measure availability and plan capacity for the service"
summary: "An online tax service meets its monthly availability target, but slows during filing deadlines and lacks a tested alternative for a regional dependency."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Systems Availability and Capacity Management", "Evaluate the organization's ability to continue business operations"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["assessment procedures", "assessment procedures"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
An online tax service meets its monthly availability target, but slows during filing deadlines and lacks a tested alternative for a regional dependency.
:::

## Availability is a business outcome

Availability means that a service can perform its required function when users need it. A server responding to a health check does not prove that customers can complete a transaction. The auditor should identify the service boundary, business hours, critical functions, and acceptable disruption before evaluating availability.

The online tax service meets its monthly target but slows during filing deadlines. The regional dependency has no tested alternative. The audit should determine whether metrics represent user experience, whether capacity planning anticipates peaks, and whether continuity arrangements match business expectations.

:::brief The portal is up, but users cannot submit
Monitoring reports that the web servers respond. Customers receive errors when the database queue grows, and support tickets increase. The availability metric excludes the submission function. The organization needs an end-to-end measure and an owner who can investigate service degradation before a full outage occurs.
:::

## Define service targets and measurement

Service targets should reflect business requirements and dependencies. Define what counts as an outage, degraded service, maintenance, and recovery. Identify the measurement point, data source, time interval, exclusions, and owner. If targets come from a service-level agreement, check whether the contract measures the outcome the business needs.

Use more than one indicator where necessary. Availability can be paired with transaction success, response time, queue depth, error rate, or time to restore a critical function. A monthly average can hide a short but severe outage during a peak period. Segment by service, region, function, or customer group when it improves understanding.

Validate the measure. Trace reported values to monitoring data, incident records, and transaction evidence. Check whether maintenance exclusions are approved and whether partial failures are counted. A dashboard should not go green because a service is technically reachable while its primary function is failing.

## Forecast capacity against demand

Capacity management ensures that systems and services can handle current and expected demand. Forecasts should consider transaction growth, seasonal peaks, new features, data expansion, dependencies, and resource constraints. Average utilization alone is not enough. A service may have low average CPU use but insufficient database connections during a burst.

Review trends in throughput, latency, storage, network use, queue length, concurrency, and resource saturation. Determine which measures relate to the service objective. Establish thresholds and escalation paths before capacity is exhausted. A threshold without an owner or response does not protect the service.

Capacity planning should include provider limits and dependencies. A cloud service may scale one component while a downstream database remains fixed. A carrier may have a contract limit. A third-party identity service can constrain logins. Map bottlenecks and test the path under expected and peak load.

| Question | Why it matters | Evidence |
| --- | --- | --- |
| What function must be available? | Defines the service result | Business service definition, user process |
| When is demand highest? | Exposes peak and seasonal load | Transaction history, business calendar |
| What is the bottleneck? | Identifies limiting dependency | Performance metrics, queue and error data |
| What triggers action? | Enables early response | Thresholds, alerts, owner and runbook |
| What if a region or provider fails? | Tests resilience assumptions | Dependency map, failover exercise |
| Did response meet the target? | Compares actual recovery with business needs | Incident timeline, recovery records |

## Distinguish redundancy from resilience

Redundancy provides alternate components or paths. It does not guarantee that the service will recover. Alternatives may share a power source, region, identity platform, configuration error, or network provider. A failover can also introduce data inconsistency or exceed capacity.

The auditor should inspect design and test evidence. Determine what fails over, how the trigger works, what data is replicated, and who decides to switch back. Test results should identify scope, duration, errors, and remediation. A diagram with two regions does not prove that one can serve the full workload.

Consider manual workarounds. They may sustain a critical process while technology is unavailable, but can create recordkeeping or privacy risk. Define who may use the workaround, what transactions must be recorded, and how they are reconciled after recovery.

## Review incident and capacity response

When a service degrades, monitoring should alert the right team and provide useful diagnostics. Incident procedures should identify severity, communication, escalation, recovery, and review. Operations should preserve event timelines and analyze cause. Repeated incidents may indicate a capacity problem, configuration issue, or weak dependency management.

Check whether incidents close after service is restored or after the underlying issue is addressed. A restart can restore service temporarily. The owner should track corrective action and confirm that capacity, architecture, or monitoring changed when needed.

Review planned changes that affect capacity, such as new features, migrations, and vendor transitions. The project should estimate demand and test performance before release. If a change causes a surge, the service owner needs a way to adjust capacity or limit rollout.

## Work through the filing deadline

The auditor compares customer transaction outcomes with portal health metrics during peak filing days. It reviews response time, queue growth, database capacity, incident tickets, and regional dependencies. The team finds that the portal's availability report excludes failed submissions and that the alternate region has not been tested with production-level demand.

The report should identify the metric gap and the untested recovery assumption. The auditor should not claim a regional outage will certainly occur. Recommend a service measure tied to successful submissions, capacity thresholds with an owner, and a realistic failover test. Follow-up should verify that the measure includes the full transaction path.

## Evaluate provider and regional assumptions

A recovery option should be assessed against the business service and its dependencies. Check whether alternate capacity is contractually available, whether credentials and data can be used in the alternate location, and whether support staff can execute the process. A plan may assume a region is independent even when identity, DNS, or network paths remain shared. Validate those assumptions during a test and record conditions that prevented a full exercise.

## What this objective tests

Look for business-aligned service measures, validated performance data, demand forecasting, monitored thresholds, and tested continuity dependencies. A component uptime metric or redundant design alone does not establish that the business service is available.

:::exam-lens Measure the user function through its dependencies
Choose the action that defines the business service, validates end-to-end measures, and tests capacity and failover under relevant conditions. Availability is about the service result, not a single component status.
:::
