---
id: cisa-l-4A10
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A10]
title: "Manage service levels around business needs"
summary: "A university's support agreement promises quick incident response, but students wait days for enrollment problems and reports mix urgent and routine work."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Service Level Management", "Evaluate whether IT service management practices align with organizational requirements"]
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT Enterprise Governance of Information and Technology"
    checked: 2026-12-31
    expect: ["align governance objectives with business priorities", "business priorities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A university support agreement promises quick incident response, but students wait days for enrollment problems and reports mix urgent and routine work.
:::

## Service targets should describe an outcome

Service level management defines expectations between a service provider and its customers, measures performance, and manages gaps. The provider may be internal or external. A target should represent a business need, not only a technical activity that is easy to count.

The university's agreement promises a quick response, but students wait days for enrollment problems to be resolved. The service report mixes urgent and routine requests. The audit should determine whether service categories, targets, measurement, reporting, and escalation reflect the university's actual needs.

:::brief The response target is met, the service is not restored
The provider answers every high-priority ticket within 30 minutes. Some enrollment problems remain unresolved for several days because the ticket is reclassified as routine after initial contact. The agreement measures acknowledgement but not resolution, customer impact, or correct priority. The audit should inspect definitions and ticket history.
:::

## Define service scope and responsibility

The service agreement should identify the service, users, locations, hours, dependencies, support channels, responsibilities, and exclusions. If several teams contribute, clarify who owns end-to-end service performance. A provider can meet its component target while the overall service fails.

For enrollment, identify the systems involved: student identity, course registration, payments, and support. Determine which group handles each issue, how tickets transfer, and who resolves dependency failures. If the agreement covers only the help desk, a separate service owner should coordinate the complete process.

Review whether the service catalog and agreement are current. New features, student groups, operating hours, or provider changes may make old targets unsuitable. Changes should be assessed and approved with customer input.

## Design meaningful measures

Measures need definitions, data sources, calculation rules, frequency, owner, threshold, and reporting audience. Terms such as response, resolution, availability, and priority should be precise. Define when timing starts and stops, how reopened tickets count, and which planned maintenance periods are excluded.

Measure more than provider activity. A response acknowledgment can be quick while the user remains blocked. Consider resolution time, first-contact resolution, transaction success, backlog age, repeat incidents, and customer impact. Avoid a large metric list with no decision purpose.

Validate source data. Compare service reports with ticket records, monitoring, user complaints, and business outcomes. Review whether tickets are reclassified or closed in ways that change the metric. If the provider supplies summary data, inspect definitions and samples to confirm accuracy.

| Measure | What it shows | Possible limitation |
| --- | --- | --- |
| Response time | Time until provider acknowledges a request | Does not show restoration or solution |
| Resolution time | Time until the issue is resolved | May hide reopenings or workarounds |
| Availability | Service usable during a defined period | Can exclude partial failure or degraded performance |
| Backlog age | Unresolved work and delay | Needs priority and impact context |
| Repeat incidents | Recurring service problems | Depends on consistent categorization |
| User outcome | Whether users complete a business task | Requires reliable outcome data and scope |

## Match targets to criticality

Not every request needs the same target. A registration outage during enrollment may have a different impact from a routine password question. Define categories using business impact and urgency. Ensure staff can apply them consistently and that users know how to report critical issues.

Targets should reflect realistic capacity and dependencies. A provider may need escalation contacts, access, or a customer decision before resolving an issue. Document each party's responsibility and what happens when the dependency is delayed. An unrealistic target can encourage ticket reclassification rather than better service.

Business leaders should approve material targets and accept tradeoffs. If the university requires support after hours, it should determine funding, staffing, and service scope. Audit evaluates whether the decision process and measures are sound, not whether a particular target is universally correct.

## Monitor performance and manage exceptions

Review performance at a cadence appropriate to service criticality. Significant breaches should be investigated and assigned. The provider should explain cause, impact, corrective action, and prevention. A service review meeting is useful only when decision makers examine evidence and follow up.

Check whether performance reports include trends and exceptions, not just averages. A monthly average can hide a severe outage. Segment by priority, location, user group, or service component when it helps locate problems. Report limitations if the data is incomplete or provider-defined.

Escalation should identify who can resolve disagreements, approve a service change, or accept residual risk. Credits or penalties may provide a contract remedy, but do not by themselves restore a student transaction or protect the organization's reputation. Evaluate whether the response addresses the business effect.

## Coordinate internal and external providers

Internal teams may supply infrastructure, identity, network, or application support. External vendors may provide hosting and specialized services. The service owner should understand the full chain and how performance information moves between providers. A support agreement at each layer does not ensure the complete service meets its goal.

Review dependencies and subcontractors. If a cloud provider's incident affects the help desk, determine how the service report attributes the event and whether the customer receives timely information. Agreements should support coordination, evidence access, and escalation.

## Work through enrollment support

The auditor samples high-priority enrollment tickets from intake to resolution. It checks initial classification, response, transfers, reopenings, and final confirmation that the student could complete the task. The team compares ticket histories with service reports and student complaints.

It finds that a category change pauses the resolution clock and that no measure tracks successful enrollment. The finding should identify the gap between the contract metric and business outcome. The university should revise definitions or add a measure, assign service ownership, and review exceptions with the provider. Follow-up should verify that ticket data reflects actual progress.

## What this objective tests

Look for defined scope, meaningful targets, reliable measures, customer alignment, provider coordination, and action on breaches. A service level is effective when it helps the organization understand and improve the business outcome.

## Reconcile contract measures with user journeys

An audit can compare agreement language with a sample of user journeys. Select requests from different priorities and trace intake, classification, transfers, pauses, resolution, reopenings, and user confirmation. Recalculate reported measures using the defined start and stop events. Compare provider figures with source tickets and service monitoring. Document differences caused by exclusions, clock rules, or incomplete data.

For the university, ask an enrollment owner to define the point at which the student can successfully finish the task. This may involve several systems and teams. Use that result to assess whether the existing service target is a useful indicator or merely a narrow provider commitment. The owner can then decide whether to revise the agreement, add a complementary measure, or accept a known limitation with clear reporting.

:::exam-lens Measure service the user receives
Choose the response that clarifies the service boundary and measures customer outcomes, not only provider activity. Validate how data is calculated and whether leaders act on gaps.
:::
