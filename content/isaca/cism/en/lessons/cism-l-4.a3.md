---
id: cism-l-4.a3
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4a3]
title: Plan how priority business processes continue during disruption
summary: "Build a continuity approach around people, process, information, facilities, and service dependencies."
scenario: "A regional payroll outage forces a manufacturer to move employee support to another office. The continuity plan assumes staff, identity services, and payroll records will all be available at the alternate site."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["business continuity plan (bcp)"]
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

## Plan for continued business outcomes

Business continuity planning prepares the organization to sustain priority operations during disruption. It includes people, processes, information, facilities, suppliers, and technology. A continuity plan should describe what the business will do when normal operations are unavailable and which services it must restore first.

The manufacturer’s payroll outage shows why an alternate office is not enough. Staff need current records, approved access, telecommunications, and a process for handling payroll changes. If identity services depend on the failed region, staff may not be able to sign in. The plan should identify dependencies and define an alternate method that has been tested.

A business continuity plan starts with impact analysis. Process owners define acceptable interruption and manual capability. Technology and facilities owners identify dependencies. Security helps protect information and access under alternate conditions. Executives resolve priorities and resource conflicts.

## Define strategies before writing steps

Continuity strategies describe how the organization will sustain or resume a process. Options may include alternate locations, remote work, manual procedures, alternate suppliers, cross-trained staff, or reduced service. Each strategy has capacity, cost, risk, and dependency limits.

For payroll support, remote work may be the fastest option if identity and communications remain available. A paper process may handle urgent corrections but could create privacy and reconciliation problems. A second office may help only if it has secure connectivity, trained people, and current information. Compare realistic options instead of assuming that a site is an operational substitute.

Define minimum service levels. During disruption, the organization may process urgent payroll issues first and defer routine requests. State who may authorize this change, how customers are informed, and how the backlog is reconciled later. If the plan does not describe the reduced service, staff may improvise inconsistent decisions.

| Continuity element | Payroll support example | Owner question |
| --- | --- | --- |
| People | Cross-trained payroll staff | Who is available and authorized? |
| Information | Current employee and payment records | How is access secured and reconciled? |
| Process | Prioritized correction handling | What can be deferred safely? |
| Facility | Alternate office or remote work | Which dependencies remain shared? |
| Supplier | Payroll platform support | How are service changes escalated? |

## Coordinate with incident response and recovery

Continuity, incident response, and disaster recovery support different decisions. Incident response manages a security event and coordinates investigation and containment. Business continuity sustains priority processes. Disaster recovery restores technology and data. A cyber incident may activate all three plans, but their roles should not conflict.

The continuity plan should explain how a security incident changes alternate operations. If the primary environment may be compromised, the organization must not move staff to an alternate system that shares the same threat. Incident leaders and business owners should agree on how to authorize alternate processes and what evidence confirms that systems are safe to use.

Share activation criteria, contacts, dependencies, and decision logs across plans. A continuity leader may need to know whether a service is unavailable because of a facility problem or suspected compromise. The response team may need to understand which business process cannot be interrupted. Clear coordination avoids inconsistent restoration and communication.

## Protect information in alternate operations

Alternate processes can create new security risks. Staff may use personal devices, shared accounts, local spreadsheets, or unapproved channels if the plan does not provide suitable tools. Define allowed access, data handling, records, approvals, and safeguards for each alternate method.

If payroll records are exported for continuity, limit who can access them, record the transfer, protect copies, and reconcile updates when normal operation resumes. The process should state when temporary copies are removed and how deletion is verified. Protecting the primary system while creating uncontrolled local copies does not preserve the intended security outcome.

Staff need training and job aids. A plan that depends on a rarely used manual process should be practised. Supervisors need to know which requests can be approved and when to escalate. Keep instructions available outside the systems likely to fail.

## Exercise capacity and dependencies

A continuity exercise should test whether the strategy can sustain the business process. A discussion can reveal unclear roles. A functional exercise can test access, staffing, records, and service capacity. Choose a method that matches the claim. A room with backup power does not prove that payroll processing can continue there.

Test scenarios should include likely dependencies and realistic constraints. What if the identity service is unavailable? What if half the trained staff are absent? What if supplier support is delayed? What if records are stale? Observe decisions and throughput. Record where work stops and what risk appears.

After an exercise, assign corrective actions. Update procedures, staffing, technology, contracts, or training. Retest important gaps. Keep exercise evidence and approvals under the organization’s record process.

## Maintain the continuity plan

Assign a plan owner and content owners. Review the plan when business processes, suppliers, locations, staffing, technology, obligations, or impact assumptions change. Verify contact details and alternate resource availability. A plan should not be treated as current merely because it was signed recently.

Define activation and deactivation. Name who can declare continuity mode, who may approve reduced service, how resources are requested, and what conditions allow return to normal operations. After disruption, reconcile transactions and records produced through alternate processes.

## Apply the exam lens

When asked about continuity, identify the priority business process, impact analysis, dependencies, people, information, and workable alternatives. A facility or backup alone is not a continuity capability. Test that the business can perform the required work under the assumed conditions.

The strongest plan coordinates with response and recovery, protects information in alternate operations, and names owners. It includes reduced-service decisions, training, and reconciliation after normal operations return.

:::brief Payroll exercise
The manufacturer tests remote payroll support with the identity service unavailable. The exercise finds that staff cannot retrieve current records. Leadership funds a protected alternate access path and updates the manual process with a strict limit and later reconciliation.
:::

## Coordinate staffing and communications

Continuity plans should identify who can perform each critical task and who can substitute when key staff are unavailable. Cross-training needs evidence. A staff list is not proof that people can use the process. Include access approvals, equipment, work instructions, and supervisor coverage. If a partner performs part of the task, define its availability and escalation route.

Communication helps employees and customers use alternate processes safely. Decide who announces reduced service, what information can be shared, and how updates are approved. Give staff a way to ask questions when the usual systems are down. Misleading status messages can send people to unavailable services or expose information through unofficial channels.

After normal operation resumes, reconcile work performed through the alternate method. Identify duplicate, incomplete, or delayed records. Assign an owner to review them and close the backlog. A continuity strategy should include the return transition, not only the period of disruption.
