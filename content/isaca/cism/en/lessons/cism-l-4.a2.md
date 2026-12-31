---
id: cism-l-4.a2
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4a2]
title: Use business impact analysis to set recovery priorities
summary: "Connect process disruption, dependencies, impact over time, and recovery needs to business decisions."
scenario: "A benefits agency must restore its enrollment call center after a site outage. IT has proposed identical recovery targets for every application, but process owners say some services can wait while identity verification cannot."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["business impact analysis (bia)"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "Contingency Planning Guide for Federal Information Systems"
    checked: 2026-12-31
    expect: ["Contingency Planning Guide"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Analyze business processes before setting targets

Business impact analysis identifies how disruption affects important business processes and what capabilities they depend on. It helps leaders prioritize continuity and recovery work. It is not simply a technology inventory or a list of systems labeled critical.

The benefits agency needs to understand enrollment as a service. Identity verification may be required before a call can be completed. A payment system may be needed later in the process. A reporting system may tolerate a longer interruption. Process owners should explain customer impact, legal or contractual deadlines, financial effect, operational backlog, and consequences over time.

Define the scope and participants. Include business process owners, IT service owners, security, facilities, communications, suppliers, and other teams that support the service. State the period and assumptions. A seasonal enrollment peak may have different impact from a quiet period. The analysis should reflect when disruption occurs.

## Identify dependencies and workarounds

Map people, facilities, technology, information, suppliers, and utilities that support each process. Dependencies can be hidden. A call center may depend on identity verification, telecoms, knowledge content, staff scheduling, and access to customer records. A backup site may share the same identity service or network path as the primary site.

Document manual workarounds and their capacity. A paper process may support a small number of cases but fail at peak volume. A workaround can introduce privacy or accuracy risk. Assign an owner to validate whether it works and what safeguards are needed.

| Process question | Example for enrollment | Evidence to collect |
| --- | --- | --- |
| Who performs the work? | Call agents and identity reviewers | Staffing and role plan |
| What information is required? | Applicant record and verification details | Data flow and access rules |
| Which services support it? | Identity, telephony, case system | Dependency map |
| What is the effect over time? | Missed deadline, backlog, delayed benefit | Owner assessment and historical demand |
| What can operate manually? | Limited assisted intake | Exercise result and capacity estimate |

## Assess impact over time

Disruption consequences can increase as time passes. Identify impacts at meaningful intervals. The first hour may create a queue. A longer outage may cause missed deadlines or financial harm. A prolonged disruption may trigger legal, safety, or reputation consequences. Use business evidence and owner judgment rather than assuming impact is linear.

Recovery time objectives and recovery point objectives can help express service needs where appropriate. A time objective describes a recovery expectation. A data point objective describes how much recent information the process can lose. The organization should validate feasibility and dependencies before approving targets. These measures are useful only when linked to business impact and tested capability.

Do not assign identical targets simply to simplify planning. The identity verification service may need faster restoration than a reporting application. Conversely, an application that seems secondary may be required by a critical manual workaround. The analysis should reveal these relationships.

## Set priorities with accountable owners

Prioritization considers impact, dependencies, obligations, and recovery capability. Business owners validate process criticality. IT owners estimate technical dependencies and restoration methods. Executives resolve conflicts when resources are limited or priorities span departments.

A business impact analysis should not become an unreviewed ranking. Present assumptions and alternatives. If two critical processes compete for the same recovery capacity, leadership must decide how to sequence them. Document why the priority is chosen and what tradeoff remains.

The benefits agency can restore identity verification first, then the case system, followed by reporting. That sequence should be tested. If the identity service depends on the same failed site, the priority is not achievable until an alternate path is designed. Include supplier and workforce availability in the review.

## Validate the analysis

Use interviews, process walkthroughs, service records, outage data, and exercises. Ask owners to confirm impact and dependencies. Test an assumed workaround. Compare the inventory with real architecture. Resolve differences between what a policy says and what staff can perform.

Revisit the analysis when the service changes, enrollment rules change, a supplier changes, or an incident reveals a new dependency. A plan based on last year’s volumes may not support a larger user base. Schedule routine review as well as event-driven updates.

Record the source and confidence of estimates. If a team estimates that a process can operate manually for two days, ask whether that has been demonstrated. A tabletop may show that staff know the steps but not that the workaround can handle actual volume. Use a test that matches the claim.

## Apply the exam lens

When asked to prioritize recovery, identify business processes, impacts over time, dependencies, and available workarounds. Let process owners validate business consequences. Use technical input to test feasibility. Avoid assigning targets from convenience or vendor defaults alone.

A strong analysis links a recovery priority to an organizational service and evidence. It identifies assumptions, capacity limits, and conflicts. The output informs continuity and disaster recovery plans, but those plans still require testing.

:::brief Enrollment impact review
The agency validates that identity verification is required before case intake can complete. It tests a limited assisted process and finds that staffing supports only partial demand. Executives prioritize alternate identity access and approve the remaining service sequence.
:::

## Keep assumptions visible in the analysis

Business owners can disagree about impact because they use different assumptions. One team may assume a supplier restores service quickly. Another may assume manual processing can handle all cases. Put these assumptions in the analysis and ask for evidence. A recovery estimate should include staffing, transaction volume, data access, and dependencies.

The agency can compare expected disruption at different points in the enrollment period. A few hours during a low-volume period may be manageable. The same interruption near a deadline may affect many residents. Historical demand and policy dates can support the estimate, but leaders should also consider unusual peaks. Explain confidence and revisit the result when program conditions change.

A business impact analysis should not become a one-time questionnaire. Process owners need to confirm their critical tasks and dependencies when the workflow changes. New software or a policy update may remove one dependency and add another. A practical review asks teams to walk through one service failure and update only what has changed.


## Revisit the analysis after a major change

A business impact analysis should be maintained as the service changes. New enrollment rules, a different call-center provider, changed staffing, or an added identity check can alter dependencies and impact. The owner should review the affected part of the analysis rather than assume that prior recovery targets still fit.

Keep evidence for important estimates. If the agency expects a manual process to support a fixed number of cases per day, test the assumption with representative staff and realistic records. If that capacity is lower than demand, leadership may need a second strategy. Estimates that are visible can be challenged and improved.
