---
id: cism-l-4.a6
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4a6]
title: Exercise incident plans to expose decision and coordination gaps
summary: "Choose exercises that test real roles, dependencies, decisions, and corrective actions."
scenario: "A tabletop exercise shows that executives are unsure who can approve customer notification after a suspected data exposure. The exercise minutes are filed, but no one owns the finding."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["incident management training, testing, and evaluation"]
  - url: https://csrc.nist.gov/pubs/sp/800/84/final
    title: "Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities"
    checked: 2026-12-31
    expect: ["Guide to Test, Training, and Exercise Programs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Choose an exercise that tests a claim

Exercises help determine whether people, plans, and capabilities work under realistic conditions. A discussion exercise can test roles and decisions. A functional exercise can test coordination across teams. A technical test can validate tools or recovery steps. The method should match the question the organization needs to answer.

The tabletop found that executives did not know who could approve customer notification. Filing minutes does not resolve that authority gap. The exercise owner should assign a corrective action to the incident sponsor, legal, and communications leaders. The organization can then update the plan and repeat the decision in a later exercise.

Before planning, define objectives. For example, test whether the team can classify a data exposure, preserve evidence, decide whether to notify, and reach an alternate approver. A broad objective such as “test incident response” is difficult to evaluate. Specific objectives create observable evidence.

## Build a realistic scenario

A scenario should reflect services, threats, dependencies, and decisions the organization may face. It does not need to predict a specific attack. Use staged injects to introduce new facts and pressure. Avoid revealing all information at the beginning, because real responders work with uncertainty.

For customer notification, the exercise might begin with a support alert that a staff account accessed unusual records. Later injects reveal that the account may be compromised, a supplier holds relevant logs, and a customer asks for information. The team must decide what is confirmed, who has authority, which obligations need review, and how to communicate.

Set boundaries and safety rules. State whether participants may contact external parties, make changes, or use live systems. Technical exercises should protect production service and data. A simulation must be clearly labeled so participants do not mistake it for a real incident.

## Observe decisions and handoffs

Observers should record what happened, not only what participants intended. Capture decision time, role, evidence used, information gaps, handoffs, and whether the plan supported the action. Distinguish a plan defect from a participant mistake or missing resource.

A notification decision may require legal facts, affected population, contract terms, and executive authority. Observe whether these inputs arrive in time. If the named executive is unavailable, see whether the alternate path works. If no one knows how to contact a supplier, record the dependency.

| Exercise observation | Possible issue | Follow-up evidence |
| --- | --- | --- |
| Participants wait for unavailable executive | Delegation gap | Decision map and alternate approval test |
| Team cannot identify affected records | Asset or logging gap | Data map and log coverage review |
| Supplier contact is missing | Third-party coordination gap | Contract contacts and notification exercise |
| Teams issue conflicting messages | Communications ownership gap | Approved message and fact-validation workflow |

Avoid grading participants only on speed. A fast decision based on wrong facts can increase harm. Evaluate whether the team used authority, evidence, coordination, and safeguards appropriately.

## Turn findings into corrective work

A useful exercise report describes objectives, participants, scenario, observations, strengths, gaps, and limitations. Each corrective action needs an owner, due date, priority, evidence of closure, and retest plan. If leadership must resolve authority or resources, state the decision needed.

Separate findings by cause. The plan may be unclear. Contact information may be stale. Staff may lack training. A technical dependency may not be available. The process may not have an owner. Correct the actual cause rather than assigning every item to awareness training.

Track actions in the program’s normal governance process. Review overdue findings and escalate material gaps. Close an item only when evidence shows that the correction works. For a notification gap, update the role map, revise the plan, and conduct another decision exercise. Filing an updated document is not enough if participants still do not know the path.

## Integrate training and testing

Training prepares people for their role; testing checks whether they can perform it. A useful program combines instruction, job aids, scenario practice, and exercises. Executives may need to practise decisions. Analysts may need technical evidence exercises. Business owners may need continuity and notification scenarios.

Use lessons from incidents and exercises to update learning materials. Ensure the current plan and training agree. A contact path in an old slide deck can undermine the updated plan. New staff and alternates should receive role-specific preparation.

Repeat exercises at planned intervals and after significant changes. The schedule should consider service criticality, change rate, findings, and obligations. A supplier change or new customer-facing platform can justify an earlier exercise. Do not assume one annual tabletop covers every capability.

## Evaluate the exercise program

Measure whether objectives were achieved, important gaps were corrected, and response capability improved. Metrics might include overdue corrective actions, repeat findings, decision time for specific scenarios, and coverage of critical services. Interpret them with exercise scope and limitations.

A tabletop cannot prove that a technical recovery works. A technical drill may not test executive communications. State what was and was not tested. If an exercise used a simplified environment, note the production assumptions that remain unvalidated.

## Apply the exam lens

When an exercise finds a gap, assign an owner and corrective action tied to an objective. Select a follow-up test that can show the change works. Training, tabletop, simulation, and technical tests answer different questions.

The strongest response treats exercises as a learning cycle. It uses realistic scenarios, records evidence, resolves authority and dependency gaps, and verifies corrections. Minutes alone do not demonstrate improved readiness.

:::brief Notification retest
Leadership assigns notification authority and an alternate. Legal updates the decision checklist, communications adds a fact-validation step, and the next tabletop repeats the scenario with the primary approver unavailable. Observers confirm the route and record remaining delays.
:::

## Plan scope, observers, and safety

An exercise plan should identify its scope, participants, controllers, observers, success criteria, and safety conditions. Tell participants whether actions are simulated and which systems are out of bounds. For technical drills, coordinate with operations and suppliers to prevent accidental impact. Keep exercise records protected when they describe sensitive architecture or response gaps.

Observers need a way to capture consistent facts. Give them a simple form for time, role, decision, evidence, delay, and outcome. They should avoid coaching participants unless the exercise design calls for instruction. Afterward, compare observations and resolve conflicting interpretations with participants.

An exercise can be realistic without using live customer information. Use fictional names and safe test records. If production telemetry is needed, define access and handling before the event. The exercise sponsor should confirm that the scenario does not create confusion with real incident reporting.


## Worked example: a notification exercise

A regional health network plans a tabletop after acquiring three clinics. The objective is to test who approves a notice when a supplier reports possible exposure, the primary executive is unavailable, and the affected patient population is not yet confirmed. The controller gives participants a short sequence of injects: a provider call, an incomplete log summary, and a deadline from counsel.

Before the session, the sponsor defines which actions are simulated, names the legal and privacy advisers, and confirms that no real customer data or external messages will be used. Observers record the time each fact reaches the decision group, who validates it, which authority is used, and whether the alternate approver can act.

In the exercise, the alternate approves a holding notice only after counsel confirms the applicable deadline and the service owner identifies the affected clinics. The team records what remains unknown and schedules the next update. The observers find that the supplier contact list is current, but the delegate cannot access the protected plan during an identity outage.

The corrective action is to establish an alternate access method, test it, and repeat the decision with the primary approver unavailable. The report states that notification authority worked, while plan access remains an open gap.
