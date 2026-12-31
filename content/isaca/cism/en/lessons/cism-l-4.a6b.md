---
id: cism-l-4.a6b
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4a6]
title: Build an exercise program that measures readiness over time
summary: "Choose exercise types, objectives, participants, and follow-up measures to improve incident readiness."
scenario: "A financial cooperative runs one annual tabletop, but past exercises have not included suppliers, technical responders, or recovery decisions. Leadership wants evidence that response readiness is improving."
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

## Use a program, not a calendar event

An incident exercise program provides planned opportunities to practise decisions, coordination, technical actions, and recovery. One annual tabletop can be useful, but it does not test every role or capability. The cooperative needs a program that covers high-impact services, response stages, suppliers, and prior findings over time.

Start with readiness objectives and risk. The cooperative may need to test whether a suspected account compromise is classified correctly, whether the supplier sends usable evidence, whether the executive can approve containment, and whether a critical service can recover. Select exercise types that can produce evidence about each objective.

Use a rolling schedule. A discussion exercise can prepare leaders. A tabletop can test cross-functional decisions. A technical drill can test evidence collection or containment. A recovery exercise can validate restoration. Exercises can be scoped to limit disruption while still testing a meaningful part of the service.

## Design a coverage map

List critical services, response roles, plans, suppliers, key dependencies, and known gaps. Map each to planned training or testing. Track when each capability was last exercised, what evidence resulted, and which findings remain open. This shows where readiness is untested rather than relying on a single exercise date.

| Capability | Exercise method | Readiness evidence |
| --- | --- | --- |
| Executive decisions | Tabletop with alternate approvers | Timely decisions using defined authority |
| Supplier coordination | Joint scenario or notice test | Contacts, evidence, and escalation work |
| Technical investigation | Controlled drill | Relevant evidence is collected and protected |
| Containment | Functional exercise | Action limits, approvals, and verification work |
| Recovery | Restore test with business owner | Service and data acceptance criteria are met |

Coverage is not the same as maturity. An exercise can cover a capability and still reveal a major weakness. Report objectives met, gaps found, and limitations. Do not mark an area ready simply because participants attended.

## Involve the right people

Exercises should include roles that make or perform decisions. The financial cooperative’s supplier may hold logs needed to investigate. Technical responders need to request and evaluate evidence. Service owners explain business impact. Legal, privacy, communications, and executives may be needed for notification and risk decisions.

Invite alternates. A plan may look sound when the primary leaders are present but fail when they are unavailable. Test after-hours contacts and regional handoffs. Participants should know the scenario scope and safety rules, but do not coach them through the decisions being evaluated.

Use controllers to release scenario information and observers to record behavior. Provide observers with a consistent capture method. Record when a team requested evidence, who responded, what authority was used, and whether the action matched the plan. Avoid subjective labels such as “good communication” without a concrete example.

## Measure readiness and improvement

Define measures that connect to objectives. A decision exercise might measure time to identify the authorized approver and whether the rationale was recorded. A technical drill might measure evidence completeness and time to isolate a test endpoint. A recovery exercise might measure validated service restoration and unresolved dependency failures.

Use measures with caution. Faster is not always better if participants bypass validation. A lower count of findings may mean controls improved or observers missed issues. Combine quantitative results with case notes and participant feedback.

Track corrective actions by cause and risk. Assign owner, due date, evidence, and retest. If suppliers are not ready, include contract or service changes. If staff are unsure how to preserve evidence, update training and playbooks. Close findings only after retesting demonstrates improvement.

## Learn across incidents and exercises

A real incident can reveal needs that were not in the exercise plan. Add relevant capabilities to the coverage map. Review whether prior findings contributed. If the same issue recurs, leadership should examine whether actions were too narrow or not resourced.

Share lessons with participants and relevant teams. Describe what changed and where to find updated plans. Maintain sensitive exercise records under approved access rules. A short after-action summary can be shared broadly while detailed architecture or gaps remain restricted.

The program owner should periodically review coverage, repeat findings, overdue actions, and changes in service risk. Adjust the schedule. A new platform, supplier, regulation, or acquisition may require exercises outside the annual calendar.

## Apply the exam lens

When asked how to improve readiness, define objectives, involve relevant roles, choose an appropriate exercise type, capture evidence, and track corrections to retest. One tabletop cannot prove technical recovery.

The best exercise program uses risk and prior evidence to plan coverage over time. It demonstrates which capabilities work, where uncertainty remains, and who will close the gap.

:::brief Exercise roadmap
The cooperative schedules an executive decision tabletop, a supplier evidence drill, and a technical recovery test. Each has an objective owner and success criteria. The next annual review compares results with current service risks and confirms that prior findings were retested.
:::

## Use findings to change the next exercise

Exercise results should influence the next program cycle. If a supplier did not respond, decide whether the problem was a missing contract term, stale contact, or unclear exercise scope. If participants could not identify an approver, update the role map and include the alternate in the next scenario. Repeating the same exercise without changing conditions will not show whether the correction worked.

Use a coverage matrix to avoid over-testing familiar teams while leaving important services untouched. Include incident types, business units, suppliers, recovery paths, and decision roles. Record the last exercise date and open corrective actions. A simple matrix can reveal where assumptions have not been tested.

Leadership should review readiness evidence at planned points. The report can show objectives completed, material findings, unresolved exposure, and resources needed. If the program lacks a safe way to test a critical production path, state that limitation and propose a controlled alternative. Do not claim full readiness from a discussion exercise alone.

## Keep exercise evidence usable

Exercise records should show who participated, what was tested, which scenario information was released, decisions made, and limitations. Protect these records because they may reveal contact paths, dependencies, and response weaknesses. Give access to people who need to manage corrective work or approve risk. Store a short summary separately from detailed observer notes when broader sharing is useful.

When a finding closes, retain the evidence that supports closure. This may be a revised procedure, a successful follow-up decision, a tested contact route, or a technical result. If the evidence only shows that someone updated a document, the program has not yet demonstrated that responders can use it. A later exercise should check the changed behavior.

A sponsor should periodically ask whether exercise results changed investment, staffing, contracts, or authority. If no decisions follow repeated findings, the organization may be accepting the gap without acknowledging it. Report that condition directly and route it to the person who can fund or accept the remaining risk.
