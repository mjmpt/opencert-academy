---
id: cism-l-1.a3
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-1a3]
title: Assign decision rights across security and business teams
summary: "Make security accountability clear across executives, owners, operators, advisers, and escalation paths."
scenario: "After an acquisition, two product teams both manage customer identity. Each team believes the other approves access exceptions. A delayed decision leaves a departing contractor active in one environment."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["organizational structures, roles, and responsibilities"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "Risk Management Framework for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Risk Management Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Distinguish accountability from participation

Security work spans many teams. That does not mean every team has equal authority for every decision. Accountability identifies who must ensure an outcome is achieved and who answers for a decision. Responsibility identifies who performs a task. Consultation brings expertise into the decision. Communication informs people who need the result. These roles can overlap, but ambiguity creates gaps.

In the acquisition scenario, the identity service team may operate provisioning, while product owners define who needs access. Security engineering may establish common controls. Human resources may send departure events. A business executive may own the consequences of access exposure. If the role map says only “IT owns access,” each team can assume someone else must act. A useful model names a role for each decision and identifies who performs each supporting task.

The security manager should not use a responsibility matrix as a substitute for authority. A chart cannot grant a manager powers that leadership has not delegated. Confirm who can approve a high-risk exception, who can stop a release, and who can accept residual risk. If those rights are unclear, the governance body should resolve them before teams rely on the process.

## Build roles around decisions

Start with decisions that matter to the organization. Examples include approving policy, accepting a risk, granting an exception, allocating resources, declaring an incident, and approving recovery. For each one, document the decision owner, required advice, implementation responsibilities, evidence, and escalation route. Avoid beginning with a list of job titles. The same role may participate in several decisions in different ways.

A decision map should describe boundaries. A product owner might approve access for a feature within an approved standard. That owner may not approve an exception affecting regulated data or another business unit. The map should identify the threshold that triggers escalation. Thresholds can depend on potential impact, duration, affected population, legal duties, or risk appetite. A vague phrase such as “high risk” is not enough unless the organization defines how it is determined.

| Decision | Accountable role | Supporting roles | Evidence to retain |
| --- | --- | --- | --- |
| Approve standard access | Application business owner | Identity operations, security adviser | Request, approval, role, and expiry where applicable |
| Approve a policy exception | Delegated risk owner | Security, legal, affected service owner | Rationale, safeguards, residual risk, review trigger |
| Disable a departing identity | Identity process owner | HR, manager, application operators | Departure event, completion time, failed handoffs |
| Accept cross-enterprise exposure | Executive authority under governance rules | Risk, legal, service owners | Options, decision, affected services, escalation record |

## Align structure with actual work

A governance structure has to fit the organization’s size, services, and operating model. A small company may combine several roles. A large enterprise may distribute them across regions and subsidiaries. Either arrangement can work if the responsibilities are explicit and conflicting duties receive suitable review.

Consider separation of duties where one person could request, approve, and execute a sensitive change without independent review. Separation does not always mean separate employees. It can involve a second approver, automated controls, logging, or post-action review when staffing is limited. The compensating design should be based on the risk and should be tested. A policy saying “dual approval required” is ineffective if the workflow allows one person to complete the action alone.

The acquired identity environments illustrate a structure problem. Before teams consolidate tools, leadership should determine who owns identity policy, who maintains authoritative worker status, who operates connectors, and who approves business access. The service may have a technical owner and a distinct business owner. Both are needed. Technical ownership does not confer authority to decide which business role should see customer records.

## Make escalation usable

Escalation paths are operational controls. They should state what causes escalation, who receives it, how quickly an interim decision is needed, and what happens if the primary approver is unavailable. An escalation path that ends at a generic mailbox is not a decision path. The recipient needs authority, context, and a response expectation.

For the contractor termination, the identity process should define the authoritative departure signal and expected handling. If one application does not receive the event, the operator should have a defined exception path. The application owner can restrict access while the identity team investigates. If the delay creates material exposure, the risk owner must be notified. A clear path allows action without pretending that one operator can settle all business and legal questions.

Use alternate approvers carefully. They need enough context and delegated authority to make the decision. Record how long the alternate delegation lasts and which decision classes it covers. Temporary delegates should not become an undocumented permanent structure. Review the delegation after a reorganization, departure, or change in service ownership.

## Test whether responsibilities work

Review a recent access exception, outage, or supplier change from start to finish. Identify who raised it, who assessed it, who made the decision, who implemented the response, and who verified the result. Compare actual behavior with the approved role map. A mismatch may signal a poorly designed process, missing training, or an authority gap.

In the contractor case, sample records from HR, identity services, and both product environments. Compare event timestamps. Find where the process stopped. If HR sent an event on time but one connector failed, the technical owner has a remediation task. If no one was assigned to investigate connector failures, the governance owner must clarify responsibility. If the role map assigned the same team both approval and evidence review without a compensating check, adjust the control design.

Metrics should show a management issue rather than reward activity alone. Useful measures can include overdue access exceptions by accountable owner, failed identity handoffs by system, and the time between authoritative departure notice and verified disablement. Report the population and exceptions. A fast average can conceal a small number of severe delays, so include overdue cases and age ranges.

Interviews can test understanding. Ask a product manager who can approve a temporary role, what information must accompany the request, and where to escalate when the risk exceeds local authority. Ask an operator which system provides the authoritative departure event. If answers differ, that is evidence of a role or communication problem.

## Handle shared and external responsibilities

A service provider may perform a task, but the organization retains responsibilities that law or contract places on it. Contract owners should identify provider tasks, customer tasks, escalation contacts, evidence rights, and change notices. A shared-responsibility diagram should be specific to the service. Generic provider statements do not tell a team who responds when a control fails.

When a provider disables an identity, the customer still needs to know whether the right account was selected, whether downstream access was removed, and whether evidence is retained. The contract and operating procedure should explain the handoff. A provider’s successful completion status may be one piece of evidence. The customer should verify the result when impact warrants it.

For multi-party decisions, assign one accountable internal role even if many suppliers contribute. The internal owner coordinates the decision and verifies that contractual responsibilities are being met. If two organizations disagree about a material exposure, use the defined escalation and dispute process. Do not let ownership disappear across a service boundary.

## Apply the exam lens

When a scenario describes confusion, delayed approval, or a control that no one operates, look for a governance answer that clarifies decision rights and accountability. Adding another committee or tool can make the structure more complex without fixing the gap. A good answer identifies an authorized owner, the supporting roles, and an escalation threshold.

Distinguish the person who performs a control from the person who owns the risk. The operator can implement and report. The business owner accepts consequences within delegated authority. Security advises and monitors. If an issue exceeds that authority, escalate with evidence and options. The goal is not to send every decision to the board. It is to route each decision to the lowest role with appropriate authority, then escalate when the boundary is crossed.

:::brief Exception handoff
The executive sponsor assigns the product owner to approve standard access, identity operations to disable accounts, and security to monitor exceptions. A named risk owner approves cross-service exceptions. Teams test a departure event across both environments and record the completion evidence before closing the process finding.
:::
