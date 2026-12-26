---
id: ccnaauto-l-1.4
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.4]
title: "Choose a development method for network automation work"
summary: "An operations group must automate branch onboarding before a scheduled hardware refresh."
scenario: "An operations group must automate branch onboarding before a scheduled hardware refresh. Requirements are partly known, security review is mandatory, and pilot sites will reveal missing details. The delivery lead must choose a way to plan the work without delaying feedback until every branch is complete."
sources:
  - url: https://developer.cisco.com/docs/network-automation-delivery-model/development-process/
    title: "Development process, Network Automation Delivery Model"
    checked: 2026-12-19
    expect: ["Focusing on an agile software development methodology", "Waterfall"]
  - url: https://www.cisco.com/site/us/en/learn/topics/computing/what-is-devops.html
    title: "What is DevOps?"
    checked: 2026-12-19
    expect: ["CI/CD supports the objective", "frequent incremental updating"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An operations group must automate branch onboarding before a scheduled hardware refresh. Requirements are partly known, security review is mandatory, and pilot sites will reveal missing details. The delivery lead must choose a way to plan the work without delaying feedback until every branch is complete. A method is useful when it fits the work, compliance needs, team skills, and rate of change.
:::

## What you need to know
### Waterfall organizes work into planned stages
Waterfall is a sequential approach. A team normally defines scope and requirements, completes design, implements the solution, tests it, and then deploys it. Each phase produces information or approval needed by the next. This can make dependencies, formal gates, and expected deliverables easy to see. It can also make late discoveries expensive because they arrive after earlier plans and work have been completed.

Waterfall can fit work with stable requirements, fixed handoffs, or external approval points. For example, a device replacement may require a signed design, maintenance window, and rollback plan before implementation begins. That does not mean testing must wait until the end. A disciplined project can validate components during implementation while retaining a formal sequence for final authorization. The key distinction is that the plan organizes major work in a staged sequence.

### Agile uses short feedback cycles
Agile is a family of approaches that divides work into small increments, gets feedback frequently, and adapts the plan as the team learns. A network automation team might first deliver inventory validation, then a change preview, and later a controlled deployment workflow. Operators can review each usable increment before the next capability is added. Short cycles make changing requirements visible sooner.

Agile does not mean “no plan” or “no documentation.” Teams still define outcomes, maintain a prioritized backlog, make risks visible, test changes, and record decisions. They plan at different levels. A longer horizon can set goals and dependencies, while the next increment has concrete acceptance criteria. Security, change approvals, and operational evidence remain part of the work. An iterative method can include fixed gates where the environment requires them.

Agile methods vary. Scrum commonly organizes work into time-boxed iterations with planning, review, and retrospective activities. Kanban makes work in progress visible and limits how much work is active at once. These frameworks are not identical, but both can support frequent inspection and adjustment. Select based on how work arrives and how the team coordinates, not because a label guarantees faster delivery.

### Lean focuses on flow and waste reduction
Lean is a management approach that aims to deliver value while reducing work that does not contribute to the desired outcome. In software and operations, teams may look for queues, handoff delays, repeated manual entry, oversized changes, and unused features. They use evidence from the workflow to find constraints, reduce unnecessary steps, and improve the process over time.

Lean and agile can be used together. Agile often provides a way to deliver and inspect work in increments. Lean can help the team examine whether that flow contains avoidable waiting or rework. A team that adds more sprints but leaves a six-week security-review queue has not removed the main constraint. A flow view would make the queue visible and encourage a change such as earlier review of a small design slice.

Lean does not mean cutting necessary controls or asking people to work faster without changing the system. Removing a peer review may reduce visible cycle time while increasing production risk and later rework. A useful improvement targets a source of delay or defect without removing a control that protects the network. Measure the effect, then retain or reverse the process change based on evidence.

| Method | Planning and feedback | Strength in automation work | Watch for |
| --- | --- | --- | --- |
| Waterfall | Major phases planned in sequence, with defined reviews | Stable scope, explicit approvals, clear handoffs | Late feedback can make changed requirements costly |
| Agile | Small increments with frequent review and plan adjustment | Pilots, evolving requirements, early operator feedback | Poor slicing can create unfinished work or weak documentation |
| Lean | Continuous attention to value, flow, queues, and rework | Finding bottlenecks in approval and deployment workflows | Treating “less work” as permission to remove needed safeguards |

### Choose the method around constraints
Real teams often combine practices. A project can use an agile backlog and short delivery increments, Lean flow limits, and a formal change approval before production. The question is not whether one label is universally best. Identify what must remain fixed, what can change, who must review the result, and how quickly feedback is needed.

For network changes, include operational risk in the planning choice. A feature that reads inventory can be piloted on a lab data set. A feature that modifies routing policy needs stronger test evidence and a controlled rollout. The team can still deliver it incrementally by first generating a proposed diff, then adding approval, then enabling limited deployment. Small increments should reduce uncertainty without creating an unsafe partial capability.

## How it works in practice
For the branch onboarding workflow, the lead can create a prioritized sequence of outcomes:

```text
1. Validate site, device, and addressing data
2. Generate a proposed configuration and unified diff
3. Add automated checks in a lab or simulator
4. Collect operator and security review
5. Enable deployment for one approved pilot site
6. Compare device state with the intended state
```

The team should agree on acceptance criteria for each slice. For data validation, reject unknown sites and duplicate serial numbers. For the preview, show the target device and every proposed change. For deployment, require an approved target and a recorded maintenance window. These criteria make progress observable and prevent a demo from being mistaken for a safe production workflow.

Then inspect the actual flow. Record when work enters review, how long it waits, how often a review finds a missing requirement, and how much rework follows. If security review repeatedly returns the same issue, move that check earlier in the design slice. If tasks sit in progress while one engineer waits for a test device, limit concurrent work or schedule lab access. Use the evidence to adjust the process rather than adding status meetings without a specific problem to solve.

At the end of the pilot, review the outcome with operators. Ask whether the generated preview is understandable, whether the validation caught incorrect inventory, and whether the rollback steps are usable during a maintenance window. Record decisions and update the next increment. If the requirements become stable after pilot feedback, later deployment steps may follow a more fixed sequence with sign-off gates. The planning method can change as uncertainty changes.

:::warning Common pitfalls
- Treating waterfall as a synonym for careless or untested work. It describes staged planning; testing and review can occur before the final phase.
- Calling a project agile because it has short meetings. Frequent review needs usable increments and a real path for feedback to change priorities.
- Treating lean as a target to eliminate every review. Remove avoidable delay while retaining controls that prevent unsafe changes.
- Starting many tasks at once to appear busy. Excess work in progress can increase queues and slow delivery.
- Waiting for a complete automation platform before asking operators to review it. Small previews can expose incorrect assumptions earlier.
- Assuming every part of a network project must use the same method. Stable approvals and uncertain implementation details may need different planning practices.
:::

:::exam-lens Exam focus
- Compare waterfall sequencing with iterative agile delivery and feedback.
- Recognize lean concerns such as value, waste, queues, and continuous improvement.
- Match method characteristics to requirements, approvals, uncertainty, and operational risk.
- Identify when teams combine methods and retain mandatory change controls.
:::

:::predict The branch onboarding plan has approved security requirements, but pilot site `north-03` reveals that its management subnet conflicts with a documented local service; which delivery approach best handles the evidence while retaining the required approval gate?
Use short, reviewed increments for discovery and implementation, record the subnet conflict as a requirement change, and keep the security and production approval gates. The pilot evidence justifies adapting the next increment; it does not authorize bypassing review or applying an unvalidated workaround.
:::

## Summary
- Waterfall plans major work in sequential phases and suits stable scope or formal handoffs.
- Agile delivers in increments and uses feedback to adapt the plan.
- Lean examines value, flow, waiting, rework, and process improvement.
- Teams can combine these practices and retain security and change approvals.
- Use evidence about the work and its constraints to select a planning approach.
