---
id: cism-l-2.b1
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-2b1]
title: Choose a risk response that fits appetite and business needs
summary: "Compare treatment options, document residual exposure, and keep the decision with an authorized owner."
scenario: "A regional utility depends on a legacy billing service with a known access weakness. Replacing it will take nine months, but delaying the replacement also leaves the utility exposed during a high-volume billing cycle."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["risk treatment/risk response options"]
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

## Frame the response decision

Risk response is a choice about what the organization will do with assessed exposure. The choice should reflect business objectives, legal and contractual duties, risk appetite, treatment cost, and operational capability. Common options include reducing risk, avoiding the activity, sharing or transferring parts of risk, and accepting residual risk. These are decision categories, not a menu where one answer fits every case.

The utility’s billing system has an access weakness and a long replacement timeline. Replacing the system may address the underlying design, but it does not remove exposure during the next billing cycle. A temporary safeguard may reduce access paths while the replacement proceeds. The system owner and business risk owner need to understand the limits, cost, and residual exposure. Security provides analysis and recommendations.

First validate the assessment. Confirm the affected service, weakness, threat conditions, existing safeguards, business impact, and uncertainty. If an issue is based on incomplete evidence, do not treat an unverified score as a settled fact. If it is a confirmed deficiency, state the evidence and scope. The response discussion is only as good as the assessment it uses.

## Compare response options

Risk reduction changes the likelihood or impact through controls, process changes, training, architecture, monitoring, or other safeguards. Avoidance stops or changes the activity that creates exposure. Sharing or transfer uses contractual, insurance, or service arrangements to allocate some consequences, while the organization may retain other responsibilities. Acceptance keeps the exposure with an authorized owner, usually with monitoring or a defined review condition.

| Option | Utility example | Question for the owner |
| --- | --- | --- |
| Reduce | Restrict privileged paths and monitor high-risk actions during replacement | Does the safeguard reduce the relevant scenario now? |
| Avoid | Suspend a nonessential billing feature until replacement | Can the business tolerate removing the activity? |
| Share or transfer | Use a provider with defined responsibilities and evidence rights | Which obligations and risks remain with the utility? |
| Accept | Continue a narrow residual exposure for a short period | Is acceptance within authority and appetite? |

Do not confuse an option with its implementation. “Buy insurance” does not guarantee that a loss is covered or that a control duty is met. “Move to a supplier” does not eliminate customer obligations. “Accept” does not mean ignore. Each choice needs a responsible owner, rationale, and way to monitor the remaining risk.

Compare more than one feasible response. Include cost, time, operational effect, dependencies, expected risk reduction, and failure modes. If the utility can restrict remote administrative access while keeping billing available, that may be an interim reduction option. If the safeguard disrupts service, assess the tradeoff with operations. Avoid presenting a technical option without its business consequence.

## Make interim treatment explicit

When the target solution takes time, define interim safeguards and their limits. An interim plan should name the affected systems, users, actions, monitoring, owner, start date, end date or review trigger, and escalation route. It should include a clear statement of what remains exposed. Without those details, “temporary” can become a permanent undocumented exception.

For the utility, the team may restrict privileged access to a managed support path, require approval for sensitive changes, review privileged activity, and maintain a tested rollback process. Those are illustrative measures. The actual choice depends on the system, architecture, and evidence. The organization should verify that the measures operate and do not break necessary support functions.

Tie interim controls to milestones. The owner might review after the billing cycle, after a control test, or when the replacement reaches a specified stage. If the replacement slips or the weakness changes, the response must be reconsidered. A calendar date alone may not be enough when an important event occurs earlier.

## Decide who can accept residual risk

A risk owner is accountable for decisions about exposure within the organization’s governance rules. The person who operates a control may not have authority to accept business consequences. The security manager may recommend treatment but should not accept risk for a business unit without delegated authority.

Define acceptance limits. They may depend on risk level, service, legal obligations, duration, affected population, or financial and safety impact. If a risk exceeds the owner’s authority, escalate to the next appropriate level. Provide options and consequences so leadership can make a timely decision. Do not send routine decisions to the highest body if an authorized owner can decide within established limits.

The acceptance record should identify the scenario, evidence, current controls, residual rating, rationale, owner, approval, review trigger, and conditions. It should not state only “risk accepted.” If the organization cannot meet a mandatory obligation, legal advice and executive action may be required. Acceptance cannot erase an obligation.

## Monitor the treatment

Treatment should have success criteria. For a control reduction, test whether the safeguard covers the expected path and whether it works during operation. For avoidance, verify that the activity actually stopped and no shadow process remains. For transfer, review contract scope and evidence. For acceptance, monitor the assumptions and exposure that justified the decision.

Use indicators that connect to the scenario. The utility might monitor privileged access exceptions, failed approval checks, suspicious changes, support path use, and replacement milestones. A control metric should identify population, time period, and source. Report exceptions and aging items rather than hiding them in an average.

Escalate when the residual risk exceeds a threshold, a safeguard fails, the service changes, the owner leaves, or a deadline passes. Monitoring does not mean that risk staff should approve every technical event. It gives the accountable owner timely information and creates a path to a new decision.

## Record tradeoffs without overstating certainty

A response decision relies on assumptions. State which data is estimated, which controls were tested, and what remains uncertain. If costs are rough, label them as estimates. If a safeguard has not been exercised, do not claim that it is proven. Clear uncertainty helps executives decide whether they need more evidence or can proceed with conditions.

Describe the risk in business terms. “Access weakness remains” is incomplete. Explain which service or information could be affected, what impact is plausible, and which safeguard changes that exposure. Keep a technical appendix for details. The decision record should be readable by the owner who will revisit it later.

When a decision is temporary, schedule a follow-up. If the risk is accepted permanently, specify the basis for ongoing acceptance and what events cause reconsideration. Revisit treatment when business appetite, threat conditions, service architecture, or obligations change.

## Apply the exam lens

When choosing a response, first confirm the risk and context. Compare feasible options against appetite, obligations, cost, service effect, and residual exposure. Place the decision with an authorized owner. If the final solution is delayed, define an interim safeguard and review trigger.

Avoid equating transfer with elimination, a started project with completed treatment, or a recorded acceptance with sound governance. The strongest answer explains what changes, who owns what remains, and how the organization will know when the decision must be revisited.

:::brief Interim response
The utility restricts a privileged path during the replacement period and adds an owner-reviewed exception process. The executive risk owner accepts the documented residual exposure through the billing cycle. A failed access review or replacement delay triggers immediate reassessment.
:::
