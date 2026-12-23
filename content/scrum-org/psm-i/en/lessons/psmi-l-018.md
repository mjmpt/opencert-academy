---
id: psmi-l-018
exam: psm-i
objective_ids:
- psmi-products-2
lang: en
title: Managing product value with outcomes and evidence
summary: Connect user outcomes and product goals to evidence that helps the Product Owner make value decisions.
origin: ai-draft
sources:
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Coaching
- url: https://www.scrum.org/assessments/professional-scrum-master-i-certification
  title: Professional Scrum Master I Certification (Scrum.org)
  checked: '2026-12-13'
  expect:
  - Forecasting & Release Planning, Product Value, Product Backlog Management, Stakeholders & Customers
  - Developing People and Teams
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
---

:::brief Feature count climbs while customer outcomes stall
A regional clinic network funds a patient appointment portal, but its backlog is dominated by requests from department heads. Usage has grown while missed appointments have not changed. The Product Owner needs to inspect whether the product is creating the intended value and decide what evidence should guide the next backlog choices.
:::

## Distinguish product outputs from measurable outcomes

### Value is a product decision informed by evidence
A product exists to provide value to users and the organization. Scrum.org’s Professional Scrum Competencies describes a product as having a clear goal, stakeholders, and users, with value that is measurable. Managing value therefore starts with understanding who benefits and what change the product is intended to create. A large feature count or high activity metric does not by itself prove that users or the organization are better off.

The Product Owner is accountable for obtaining the greatest product value from the Scrum Team’s work. That accountability includes developing and explicitly communicating the Product Goal, creating and communicating Product Backlog items, and ordering the backlog. The Product Owner may delegate work but remains accountable. Stakeholders contribute knowledge and feedback. They do not each own a separate product direction or dictate the Developers’ daily work.

### Distinguish outputs from outcomes
An output is something produced, such as a reminder feature. An outcome is a change in behavior or condition, such as fewer missed appointments. A metric can help assess an outcome, but selecting the wrong measure can distort decisions. Discuss how the measure is collected and who may be missing from it. Data quality and access patterns affect the confidence you can place in a trend. Portal logins might increase while appointment attendance stays flat. The team should ask whether the metric is connected to the Product Goal and whether it can be interpreted alongside user and operational evidence.

A useful product hypothesis names a user need, an intervention, and an observable result. For example: “Patients who receive an accessible reminder with a clear rescheduling path will be more likely to attend or cancel early.” This is a hypothesis, not a Scrum artifact. It guides what evidence to collect. The Product Owner can then order work that tests the biggest uncertainty and inspect the resulting feedback.

### Make trade-offs explicit
Value is contextual. A feature may improve convenience but increase support workload or expose a privacy concern. Product decisions consider users, organizational goals, feasibility, risk, and constraints. A stakeholder request deserves consideration, but urgency alone does not establish its relative value. The Product Owner can make the trade-off visible by connecting a backlog item to the Product Goal and explaining the evidence or assumption behind its order.

The Scrum Team works together across disciplines to create a valuable, useful Increment each Sprint. The Developers are responsible for creating a plan for the Sprint and adapting it as they learn. The Product Owner collaborates with them on value and scope. The Scrum Master helps everyone understand Scrum and supports effective interactions. None of these accountabilities make the Scrum Master the product prioritizer or the Developers the sole owners of product strategy.

### Inspect value over time
Value can take time to appear. A release may need adoption, training, or operational changes before the intended outcome is observable. A Product Owner should avoid declaring success from an early signal that does not answer the product question. At the same time, waiting for perfect evidence can delay useful learning. Choose a proportionate measure and review it regularly with relevant stakeholders.

For the clinic portal, the team could segment missed appointments by appointment type and compare the period before and after a reminder change, while checking for changes in clinic capacity or policy. This is not a controlled scientific proof. It is better evidence than counting shipped reminders alone. Patient interviews can explain why a quantitative trend changed or did not. The Product Owner can then adapt backlog ordering, revise the Product Goal if needed, or stop investing in an intervention that does not help.

## Make value trade-offs explicit with evidence

The Product Owner first clarifies the desired patient and clinic outcome. The clinic network wants patients to attend appointments or cancel early enough for another patient to use the slot. The Product Goal is expressed as a future state, not as a list of requested screens. Department heads identify constraints and high-impact patient groups. The team reviews current attendance and cancellation information, checking its definitions and limitations with clinic operations.

The backlog contains a new reminder preference screen, translated message templates, and an accessible rescheduling path. The Product Owner orders a small slice that can test whether patients can act on a reminder, rather than accepting the largest request first. The Developers and Product Owner define what Done means for the Increment, including applicable accessibility and privacy expectations already established by the organization. They do not invent a numeric target unsupported by baseline data.

After release, the Product Owner inspects use and attendance data with stakeholders. If patients open messages but cannot reschedule, the team has learned that the call to action is weak. If one clinic’s results differ, the team investigates local process differences before generalizing. The Product Owner updates the backlog order based on this evidence. A stakeholder who requested a separate dashboard can see why the team is testing the rescheduling path first and what evidence would change that decision.

| Evidence | What it can show | What it cannot establish alone |
|---|---|---|
| Feature delivery | An Increment was created | That users received the intended benefit |
| Usage count | A behavior occurred in the product | Why it occurred or whether value improved |
| Outcome trend | A result changed over time | That the product change caused the result |
| User conversation | Reasons, barriers, and context | How common each reason is across all users |

:::predict A team delivers 20 percent more features this quarter, yet customer retention drops. Is the product delivering more value?
Not necessarily. Output volume does not prove value; value must be inspected through real customer and business outcomes.
:::

:::warning Avoid equating feature delivery speed with product value
- **Equating shipped scope with value.** Connect work to a user or organizational outcome and inspect evidence.
- **Treating the loudest stakeholder as the Product Owner.** Gather stakeholder input while preserving one accountable product direction.
- **Choosing a metric because it is easy to count.** Check whether it reflects the intended outcome and its limitations.
- **Claiming causation from a before-and-after trend.** Inspect other changes and use qualitative evidence to understand context.
- **Waiting for perfect information.** Run proportionate experiments that reduce important uncertainty.
- **Changing quality expectations to increase short-term output.** A usable Increment must meet the Definition of Done.
:::

:::exam-lens Connect Product Owner decisions to empirical value signals
- Explain how Product Owner accountability connects product goals, backlog ordering, and value.
- Distinguish output measures from evidence of outcomes for users and the organization.
- Handle stakeholder requests through transparent trade-offs and product direction.
- Use inspection and feedback to adapt the product while respecting uncertainty and quality.

Key takeaways:

- Product value concerns outcomes for users and the organization.
- The Product Owner is accountable for maximizing product value and ordering the backlog.
- Metrics need context and should connect to the Product Goal.
- Stakeholders provide input, while the Product Owner maintains product direction.
- Evidence supports adaptation but rarely removes all uncertainty.
:::
