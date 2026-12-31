---
id: cism-l-1.a1
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-1a1]
title: Tie security governance to organizational purpose and culture
summary: "A regional health network is consolidating clinics after an acquisition. Its security team proposes a single restrictive access policy, while clinical leaders warn that urgent care workflows differ across sites. The security manager needs a governance decision that protects information and supports the network's mission."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["organizational purpose and culture", "enterprise governance"]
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

## Start with the service the organization exists to deliver

Security governance gives decision makers a way to direct and oversee security work. It starts with organizational purpose. A health network exists to provide safe, timely care. A bank may exist to safeguard deposits and process payments. A public agency may deliver benefits or maintain critical records. The same control can help one outcome and obstruct another. A manager therefore needs to understand the service, obligations, and accepted level of risk before recommending a control.

In the clinic consolidation, a policy that blocks all access from unmanaged devices may reduce exposure. It could also prevent clinicians from viewing records during a site outage. The governance question is not whether security matters. The question is how leaders preserve the care mission while setting suitable limits. That requires an explicit decision owner, a documented rationale, and a way to check the result.

Purpose is broader than a mission statement. It includes the organization’s customers, operating model, key processes, technology dependencies, and obligations. Culture describes how people make and escalate decisions when procedures do not cover a case. A written policy can require rapid incident reporting. A culture that punishes staff for raising problems can still delay reporting. Governance must address both the formal rule and the incentives that shape behavior.

## Identify who has authority and who bears the consequence

The board or governing body sets direction and oversees material risk. Executives translate that direction into priorities and resources. Business leaders own the outcomes and processes in their areas. The security function advises, coordinates, and monitors. It should not quietly assume authority to accept business risk on behalf of a clinical or finance leader.

For the proposed access policy, the security manager can describe threats, control choices, and residual risk. The clinical operations leader can explain care requirements and own the workflow. Legal and privacy teams can interpret applicable duties. The executive committee can resolve tradeoffs that cross functions. If the risk exceeds delegated authority, escalation is part of the decision, not an administrative delay.

A responsibility map helps prevent gaps. It should identify who proposes a change, who reviews it, who approves it, who implements it, and who checks its operation. One person may fill more than one role in a small organization, but the decision record should still make accountability clear. A role title alone is not enough. The organization should define the scope of authority and the situations that require escalation.

| Decision | Responsible contribution | Accountable decision |
| --- | --- | --- |
| Define a clinical access need | Clinical operations and application owner | Clinical executive within delegated authority |
| Assess security exposure | Security risk staff and system owner | Named business risk owner accepts residual risk |
| Interpret a legal duty | Counsel or privacy officer | Authorized executive ensures the duty is met |
| Approve a cross-enterprise exception | Security and affected business units advise | Executive committee or board delegate |

## Turn strategy into a governance choice

A sound governance decision links a business outcome to a security objective. For example, the network may require clinicians to access current records during service disruption while preventing unauthorized disclosure. This statement gives architecture, identity, operations, and incident teams a shared target. It is more useful than a broad instruction to “be secure.”

Leaders should consider internal and external influences. Internal factors include the organization’s structure, workforce capability, legacy systems, budget, risk appetite, and major transformation plans. External factors include law, regulation, contracts, sector expectations, threat conditions, and dependency on suppliers. A merger changes internal boundaries. A new reporting duty changes external obligations. Both can require a review of strategy.

The manager should distinguish a governance outcome from a technical implementation. A business leader may approve a controlled exception for emergency access. That does not dictate one vendor product or design. Architects and system owners evaluate feasible controls, such as stronger authentication, break-glass access, monitoring, and post-use review. Governance sets the objective and accountability. Program teams select and operate mechanisms that meet it.

## Make culture observable

Culture is difficult to manage when it is described only with values such as “trust” or “accountability.” Translate those values into observable behavior. Staff should know how to report a suspected exposure, when to stop a risky change, and how to ask for an exception. Managers should respond consistently when staff raise concerns. If incident reporting is praised in policy but penalized in performance reviews, the actual incentive contradicts the rule.

A security manager can gather evidence through interviews, process walkthroughs, incident trends, exception records, training feedback, and control failures. A low incident count does not prove a healthy reporting culture. It may show that staff do not recognize or report events. Compare different evidence sources. Ask whether reports arrive promptly, whether escalation paths are known, and whether corrective actions close the underlying cause.

In the clinic example, leaders can test whether staff understand emergency access. A tabletop can present a failed identity service during an urgent case. Observers record whether staff know the approved process, whether the process captures justification, and whether managers review access afterward. Results should lead to a specific change, such as clarifying roles or adjusting the workflow. A generic message to “raise awareness” would not address a demonstrated process gap.

## Keep governance connected to change

Governance should respond when assumptions change. A new service, acquisition, supplier, regulation, or threat can make an earlier decision invalid. The organization needs defined review triggers and routes to decision makers. Security teams can monitor these conditions, but business owners must understand when to revisit accepted risk.

The clinic consolidation introduces new identity boundaries and shared records. Before migration, leaders should decide which policies apply, who owns exceptions, how staff identities move, and which incidents require cross-site coordination. The answer can be phased. An interim exception should include an owner, expiration or review date, compensating safeguards, and evidence that the exposure is monitored. An exception without an end condition can become an undocumented permanent policy.

Record the decision in language a future manager can use. Include the business objective, options considered, relevant constraints, approving authority, residual risk owner, and review trigger. Keep the record concise enough to maintain. Link it to the policy or project record that implements the decision. A minute that says “security approved” is weak evidence if it omits what was approved and by whom.

## Compare governance signals with operating evidence

A governance framework is effective only if decisions influence work. Check whether business plans include security requirements, whether responsibilities are understood, whether exceptions are visible, and whether leaders receive useful reports. Measure outcomes that matter. Examples include time to resolve high-risk exceptions, completion of agreed remediation, and successful completion of emergency access exercises. Avoid a dashboard filled with activity counts that cannot explain whether risk is changing.

A metric should name its population and period. “Ninety percent reviewed” is unclear without saying which decisions, by whom, and when. A better measure might report the share of high-risk access exceptions reviewed by their assigned business owners before the scheduled review date. Pair that measure with the number of overdue exceptions and the age of the oldest item. The pair shows both coverage and remaining exposure.

Use qualitative evidence too. A short interview can reveal that employees do not know who may approve an emergency exception. A tabletop can show that a policy is not usable during a disruption. Metrics help direct attention, but they do not replace context. Senior leaders need an interpretation, a consequence, and a proposed decision when a threshold is missed.

## Apply the exam lens

When a scenario asks for the first or most important governance action, look for alignment to organizational purpose and accountable ownership. A technically strong control can still be premature if the business outcome, authority, or legal duty is unclear. The security manager normally informs and advises. A designated business authority accepts business risk within approved limits.

Separate policy approval from control implementation. Separate a risk assessment from risk acceptance. Separate a culture statement from evidence of actual behavior. If a situation spans departments or exceeds delegated authority, governance requires escalation to the appropriate level. The most defensible response makes the objective clear, gives the right owner a decision, and provides a way to monitor the outcome.

:::brief Consolidation decision
The network approves a staged access design. Clinical leadership owns the emergency workflow. Security defines safeguards and monitors use. Privacy reviews record-handling duties. The steering group reviews exceptions each month until migration ends. Each action has an owner, an evidence source, and a point for escalation.
:::
