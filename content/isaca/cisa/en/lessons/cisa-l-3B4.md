---
id: cisa-l-3B4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-3B4]
title: "Review a system after implementation"
summary: "A city launched a new permit platform six months ago. The project closed on time, but staff report duplicate applications, a vendor support backlog, and fewer online submissions than forecast."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Post-implementation Review", "Conduct post-implementation reviews of systems to determine whether project deliverables, controls, and requirements are met"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["analyzing assessment results", "risk management processes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A city launched a new permit platform six months ago. The project closed on time, but staff report duplicate applications, a vendor support backlog, and fewer online submissions than forecast.
:::


## The review checks whether the project delivered value

A post-implementation review evaluates whether a system met its business objectives, requirements, controls, and operational needs. It also examines project outcomes and lessons that can improve future work. The review should occur after enough operating evidence exists, but early enough to address unresolved risk.

The city permit platform launched on time, but duplicate applications and low online use raise questions. The review should compare actual performance with the business case, test relevant controls, and assess support and user readiness. Meeting a launch date is one project result. It does not prove that the system delivered its intended benefit.

:::brief The project team says the work is finished
The implementation team closed its tracker after deployment. Operations still has open defects, and the business owner has not measured processing time. A review should not accept project closure as evidence of success. It needs baseline measures, system records, user feedback, control evidence, and a responsible owner for remaining actions.
:::

## Set the review objective and timing

Define what the review will assess: project delivery, business outcomes, control performance, user adoption, operational support, or some combination. Select scope based on risk and the decisions leaders need to make. A review can be broad or focused, but it should state its period and limitations.

Timing matters. A review immediately after launch may assess readiness and early defects but have little evidence about sustained performance. Waiting too long can allow poor controls to persist and make historical causes harder to identify. Schedule the review according to system criticality, expected benefit realization, and operational risk.

The reviewer should be sufficiently independent from project decisions. Project staff can explain design and resolve factual questions. The person evaluating whether the project met its objectives should not simply approve their own work. If the team has limited staff, use an independent supervisor or cross-functional reviewer for significant conclusions.

## Compare results with approved objectives

Use the approved business case, requirements, success measures, and acceptance criteria as the comparison basis. Identify changes made during delivery and determine whether they were authorized. If the project changed scope, compare actual outcomes with the revised objective as well as the original case.

For the permit platform, the business case may forecast faster processing and greater online submission. Establish a baseline, measure current outcomes, and examine whether the service is accessible and usable. A lower online submission rate could reflect poor training, usability problems, external constraints, or a change in customer behavior. Investigate before attributing cause.

Review cost and benefit assumptions. Include implementation, support, licensing, vendor, migration, and decommissioning costs. Compare actual spend and operating costs with forecasts. Determine whether benefits are measurable and whether the business owner has a plan to realize them.

## Test requirements and controls in operation

Project acceptance tests may show that requirements were met at release. The post-implementation review should determine whether they continue to be met in the operating environment. Inspect actual configuration, user activity, exception handling, incident records, access reviews, and service performance.

For duplicate applications, trace records through submission, validation, and case creation. Determine whether the control should reject duplicates, route them for review, or merge them. Check that the selected behavior matches approved requirements and that staff can resolve exceptions. Test whether the condition is isolated to certain channels or a broader interface problem.

For access controls, examine current role assignments, approval evidence, access changes, and privileged activity. If the system uses vendor support, review access scope and oversight. For data conversion, compare selected records with source evidence and downstream reports. The review should focus on controls tied to material project risks.

| Review area | Evidence | Possible conclusion |
| --- | --- | --- |
| Business objectives | Baseline, current outcomes, user records | Benefits achieved, delayed, or unsupported |
| Requirements | Approved versions, tests, current behavior | Requirement met or gap remains |
| Controls | Configuration, logs, approvals, exceptions | Control operates, fails, or lacks evidence |
| Operations | Support tickets, capacity, recovery, ownership | Service can be operated or needs remediation |
| Delivery | Schedule, cost, changes, defects | Project performance and causes of variance |
| Lessons | Owner feedback, root causes, action tracking | Improvements for current service and future projects |

## Understand defects and user experience

Defect counts need context. A rising count may reflect better reporting. A small number of severe defects may create more risk than many cosmetic issues. Review severity definitions, affected users, root cause, status, workaround, and retest evidence. Confirm that open issues have owners and target dates.

User feedback can identify problems not visible in technical metrics. Examine complaints, abandonment, help-desk calls, and staff workarounds. Interview representative users and process owners. Corroborate reports with system data when possible. A few negative comments do not prove broad failure, but a pattern may indicate that acceptance testing missed an operational need.

Workarounds can bypass controls or create duplicate records. Observe how staff handle cases that the system cannot process. Determine whether the workaround is authorized, documented, access-controlled, and monitored. An informal spreadsheet may be a temporary response that has become a permanent data store.

## Check operations and support ownership

After launch, ownership shifts from the project to service management. Confirm that support teams have runbooks, training, monitoring, vendor contacts, escalation paths, and recovery procedures. Assess whether capacity, performance, and incident data are reviewed. If a provider supports the system, verify that responsibilities and evidence access are usable.

Check whether assets and architecture records were updated. The organization should know what was deployed, who owns it, where data flows, which components depend on vendors, and when software support ends. Incomplete handover can weaken incident response and change control.

## Identify root causes and assign action

When outcomes differ from expectations, separate symptoms from causes. Duplicate applications could result from repeated submissions, an interface retry, insufficient unique identifiers, or a requirement gap. Evidence should establish the cause before the review recommends a fix.

Assign corrective actions to owners with dates and verification criteria. The action may address system design, staff training, integration monitoring, or process ownership. Track significant actions to completion and retest controls when necessary. A revised manual or vendor promise does not prove that the issue is resolved.

Lessons should inform future projects. If the project underestimated data quality or user training, update estimation and readiness practices. If the review finds that decision makers lacked timely information, improve governance reporting. A lessons-learned meeting without changes to practice has limited value.

## Work through the city platform

The auditor reviews the business case, approved requirements, release record, support tickets, application logs, user complaints, and current measures. The team reconciles duplicate counts to submission channels and tests a sample from intake through case creation. It checks whether the platform's unique identifier and retry handling work as designed.

The review finds that a mobile channel retries submissions when a response is delayed, but the platform does not recognize the original request. The project tested the portal and desktop channel but not the mobile retry path. The finding should identify the interface condition, the affected records, and the control gap. The action owner should test a correction and verify that records are not duplicated after the fix.

## Communicate a balanced review

Report which objectives were met, which remain uncertain, and what evidence supports the assessment. Distinguish project delivery from business benefits and operating effectiveness. Include significant strengths and failures. Avoid declaring the entire project successful because it launched or unsuccessful because one control needs remediation.

## What this objective tests

Look for a review that compares approved objectives with actual outcomes, tests controls in operation, checks support and user experience, identifies causes, and verifies corrective action. Project closure is not evidence that the system meets business needs.

:::exam-lens Review outcomes after real use
Choose the response that examines the system and process in operation, compares results with approved expectations, and assigns evidence-based follow-up. A launch sign-off or project closure record cannot show whether benefits and controls persist.
:::
