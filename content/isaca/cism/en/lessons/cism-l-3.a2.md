---
id: cism-l-3.a2
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-3a2]
title: Plan the people, process, and technology a program can operate
summary: "Match security program resources to capability gaps, service demands, and measurable outcomes."
scenario: "A retailer is opening distribution sites while its security team is already carrying a large alert backlog. Leadership can fund one additional analyst team or a monitoring service, but both require operational support."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["information security program resources"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "Managing Information Security Risk"
    checked: 2026-12-31
    expect: ["Managing Information Security Risk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Plan capability, not headcount or licenses alone

A security program needs people, process, and technology that work together. A tool without an operator or workflow can add alerts without improving response. More staff without clear priorities can increase activity while leaving high-impact gaps. Resource planning starts by identifying the capability needed and the business outcome it should support.

The retailer’s backlog may reflect insufficient staffing, noisy detections, poor routing, or unclear ownership. Funding an analyst team could improve investigation capacity. A monitoring service could provide coverage but needs internal escalation, supplier oversight, and integration with existing workflows. Before choosing, establish what causes the backlog and which service risks it creates.

Describe current capability with evidence. Review service coverage, skills, workload, operating procedures, supplier dependencies, technology constraints, and control performance. Separate a confirmed capacity gap from a process defect. If analysts spend time triaging duplicate alerts, adding people may not solve the root cause. If no one reviews overnight detections, a service with defined response duties may address the gap, subject to contract and oversight.

## Translate gaps into resource options

A resource plan should connect each capability gap to feasible options. Options can include hiring, training, process redesign, automation, shared services, or external providers. Compare direct cost, ongoing cost, implementation time, integration effort, risk reduction, and operational impact. Consider what work moves to another team and what new dependencies appear.

| Capability gap | Resource option | Condition to check |
| --- | --- | --- |
| Alert queue exceeds response capacity | Add analysts or change triage workflow | Does the queue contain actionable cases? |
| No after-hours coverage | Contract for monitoring or create a rotation | Who can authorize containment after hours? |
| New distribution sites lack local support | Train site leads and provide escalation | Can local staff perform the assigned tasks safely? |
| Control reports lack reliable data | Improve logging and data ownership | Who maintains data quality and access? |

Resource choices should fit the risk appetite and service model. A small business may rely on a provider for specialized monitoring. A regulated service may require internal authority over sensitive decisions. External support can increase coverage but may not have authority to accept business risk. Define what the provider does, what the organization retains, and what evidence is expected.

## Assess skills and process needs

A headcount plan should identify skill requirements, not only role titles. The retailer may need analysts who can investigate identity events, understand warehouse systems, and coordinate with service owners. Training an existing team can be faster than recruiting, but it requires time and a way to confirm competence. A role without decision rights or access to necessary evidence may be unable to perform the work.

Process maturity matters. Define intake, prioritization, escalation, handoff, evidence retention, and closure. An analyst should know when to raise a supplier concern, which team owns an application, and what information a response ticket must contain. If the workflow is unclear, the manager should resolve it before expanding tool capability.

Technology resources need lifecycle ownership. Consider implementation, access management, configuration, updates, monitoring, data retention, integration, recovery, and decommissioning. A new platform creates recurring obligations. Estimate the full operating cost and identify the teams that will maintain it. Avoid comparing a one-time tool price with a complete staffing cost.

## Use workload and service evidence

Workload measures should explain capacity. Count alerts by severity and source, but also sample how many are actionable, how long they wait, how many are duplicates, and how many receive timely closure. Separate business hours from after-hours demand if the service model differs. An average may hide serious delays during peak periods.

Map resource demand to critical services. New distribution sites may create more endpoints, local network dependencies, and support calls. Identify when the rollout occurs and what security work must be ready before each site opens. A resource plan that assumes all sites have identical needs may miss local staffing or connectivity constraints.

Use scenario exercises to check capacity. Simulate an event at a new site during a period when the main team is busy. Observe who receives the alert, who can isolate equipment, who contacts operations, and what evidence is preserved. The exercise can show whether a proposed staffing or provider option fills a real gap.

## Govern external resources

A provider can supply expertise, tooling, or service coverage. The organization needs a clear contract scope, service expectations, incident notification path, data handling terms, performance measures, and access to evidence. Identify any subcontractors and dependencies. A service-level target does not by itself prove the provider can meet the organization’s risk needs.

Define decision boundaries. A monitoring provider may identify an event and recommend containment. The organization may retain authority to isolate a production service. If the provider has preapproved actions, specify conditions, limits, and logging. Confirm that internal owners are available to act when escalation occurs.

Measure the provider and internal process together. A provider may meet its response time while the customer’s escalation fails. Review end-to-end outcomes, not only provider statistics. Include a way to address missed performance and a review trigger if the service changes.

## Prioritize and review the plan

Prioritize resources according to risk, business goals, dependencies, and delivery capacity. Leaders may choose a staged approach: first tune alert criteria, then add coverage for critical sites, then evaluate residual workload. A stage gate should specify evidence that allows the next investment decision.

Record assumptions. If the monitoring service is expected to cut the alert queue, state how that will be measured and what internal work remains. If the analyst team is expected to improve investigations, define case quality and service response measures. Revisit estimates when actual workload differs.

Resource plans should be reviewed when the threat landscape, business footprint, service architecture, or staff capability changes. A new acquisition may increase alert volume. A new regulation may require additional evidence. A supplier exit may move work back in-house. The program owner should reassess rather than treating the approved budget as a permanent plan.

## Apply the exam lens

When choosing program resources, identify the capability gap and the cause. Compare people, process, and technology options with full operating needs. Assign owners and define how outcomes will be measured. Avoid assuming that a product purchase or headcount increase automatically improves security.

The best response links resources to a business outcome and checks that the organization can operate the change. If external resources are involved, define retained responsibilities and evidence. If assumptions fail, adjust the plan through governance rather than hiding the shortfall.

:::brief Coverage decision
The retailer first removes duplicate alert routing and adds after-hours monitoring for critical sites. A named internal lead retains containment authority. After a month, the team reviews queue age, actionable cases, and site response before funding a broader service.
:::
