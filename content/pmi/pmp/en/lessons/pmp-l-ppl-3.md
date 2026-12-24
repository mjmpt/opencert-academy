---
id: pmp-l-ppl-3
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-ppl-3]
lang: en
title: "Lead the project team: expectations and authority"
summary: "Set team level expectations, clarify roles, and give people authority to do their best work."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A payments platform team of eleven grows to nineteen after a merger of two delivery units. Work slows despite more people. New joiners cannot tell who approves database changes, retrospectives produce complaints but no decisions, and two strong tech leads quietly redo each other's work. The project manager inherits a team with high skill and low clarity. Within a month she must establish shared expectations, visible roles, and real decision authority for the people closest to the work, while keeping quality gates that the payments domain genuinely requires.
:::

## Leadership expectations and decision authority

### Expectations work when they are set at team level

**Expectations work when they are set at team level**: Individual objectives matter, but team level expectations govern the daily behaviour that determines delivery: how quickly work is picked up, how handoffs are signalled, what done means, and how blockers are raised. Setting expectations at team level means the group drafts them together, posts them where work happens, and reviews them in retrospectives. In the payments team, expectations such as no silent rework, blockers raised within the hour, and reviews completed within one working day directly attack the observed failure modes. Written by the manager alone, the same list would feel like surveillance. Drafted by the team after a frank discussion of the redo problem, it becomes a mutual commitment the manager can point to without personalising blame.

Judge expectations by whether the team drafted them and can quote them without checking a document.

### Clear roles end duplicated and dropped work

**Clear roles end duplicated and dropped work**: Two strong leads redoing each other work signals a role boundary problem, not a motivation problem. Clear roles name who owns each decision, who contributes, who is consulted, and who is informed, decision by decision rather than as a vague job title. The payments team maps its recurring decisions: schema changes, release approvals, incident calls, and vendor escalations each get a named owner. A simple responsibility chart posted beside the board lets a new joiner route a question in seconds. Roles also protect the team at review time, because accountability for a bad outcome attaches to the decision design that people could see, not to whoever was nearest when it surfaced.

Judge role clarity by whether a new joiner can route the ten most common questions without asking the manager.

### Authority means real decision rights with clear boundaries

**Authority means real decision rights with clear boundaries**: Authority is sometimes misread as absence of management. Properly practised, it grants decision authority for defined classes of work, with budgets, quality gates, and escalation thresholds stated in advance. The payments team can sequence its own sprint work and choose implementation approaches freely, while schema changes and production releases stay gated because regulatory consequences attach to them. That boundary itself gives permission: people stop second guessing whether a decision will be overturned, and escalation becomes a defined route rather than a loss of face. The manager also removes obstacles, secures missing access, and shields the team from status meeting creep, which is active work, not abdication.

Judge authority by the written list of decisions the team may take without asking, and the gates that remain.

### Leadership style follows the situation and the person

**Leadership style follows the situation and the person**: No single style fits a team containing veterans who need autonomy and joiners who need structure. The manager reads experience, task risk, and time pressure, then adjusts: direct instruction for a regulatory release step, coaching questions for a tech lead setting expectations, and delegation for an experienced squad planning its iteration. Style also shifts across the project life cycle, tightening near audits and loosening during discovery. The constant is intent: the manager chooses the style deliberately for the person and moment, and can explain the choice. Habitual style, applied regardless of context, either smothers experts or abandons newcomers, and both errors look like poor performance in a merged team.

Judge style choice by whether you can name the person, the risk, and the reason you led that way today.


## Guiding teams with clear guardrails

Rebuild team expectations, roles, and decision authority for the merged payments team within one month.

1. Run a focused retrospective on the rework problem and collect the behaviours the team itself wants to see.
2. Draft five team level expectations from that discussion, post them by the board, and agree a review date.
3. Map the ten most frequent decisions to owners using a simple responsibility chart, and publish it.
4. Write the authority boundary: decisions the team takes alone, decisions needing consultation, and gated decisions.
5. Remove one structural obstacle this week, such as missing access or a redundant status meeting, and say so publicly.
6. Review the chart and expectations with new joiners in week two and adjust names, not standards.

```text
team expectations (drafted by team, day 5)
no silent rework: flag overlap in standup same day
blockers raised within 1 hour, reviews within 1 working day
decision owners: schema, release, incident, vendor (chart v1 posted)
team decides alone: sprint sequencing, implementation approach
gated: schema change and production release (regulatory)
```

Use the first two weeks after posting chart v1 as a test of the new guardrails. When a routine task swap affects only sprint sequencing, the squad decides and records the change without waiting for the project manager. When a proposal changes the database schema or production release, the named approver receives the evidence and makes the gated decision. Track duplicate work and unowned blockers in the team board, then review the pattern with the eleven original and eight new members at the agreed checkpoint. If the same two leads still redo each other's work, inspect whether the chart assigns one accountable owner or merely lists both as contributors. Change the role mapping when evidence shows a routing gap, while keeping the team's agreed behaviour standards stable for new joiners.

| Decision class | Who decides | Example |
|---|---|---|
| Team decided | Squad | Sprint sequencing, approach |
| Consulted | Tech lead plus squad | Tooling change |
| Gated | Named approver | Schema change, release |

## Watch for these delivery traps

- **Announcing expectations from above.** A list the team never drafted reads as surveillance and invites quiet non compliance.
- **Leaving roles as job titles.** Titles do not route questions, and duplicated work fills the vacuum.
- **Calling absence authority.** Authority without boundaries produces either timidity or reckless decisions.
- **Shielding nothing.** A manager who adds meetings instead of removing obstacles is not leading the team.
- **One style for everyone.** Experts suffocate and newcomers drown under the same treatment.

```oca-lab
{
  "id": "pmp-l-ppl-3-leadership-style",
  "type": "branch",
  "title": "Select the right leadership response",
  "prompt": "Match your leadership action to the team's maturity and decision context.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "l1",
  "nodes": {
    "l1": {
      "prompt": "A self-organizing agile team is blocked by a cross-department approval delay slowing their sprint commitment. How should you lead?",
      "choices": [
        {
          "label": "Remove the external impediment and let the team own technical execution",
          "next": "l2",
          "verdict": "best",
          "outcome": "Servant leadership in action",
          "explain": "Servant leaders clear organizational blockers while preserving team autonomy."
        },
        {
          "label": "Reassign every developer's daily tasks yourself until the delay clears",
          "verdict": "avoid",
          "outcome": "Micromanagement erodes ownership",
          "explain": "Taking over execution signals distrust and fails to fix the actual external blocker."
        }
      ]
    },
    "l2": {
      "prompt": "A newly formed team asks for clarity on which architectural changes they can approve without escalating. What should you establish?",
      "choices": [
        {
          "label": "A clear delegation charter naming team thresholds and escalation triggers",
          "verdict": "best",
          "outcome": "Fast, accountable decisions",
          "explain": "Explicit decision boundaries empower teams while keeping sponsors informed on high-impact changes."
        },
        {
          "label": "Require sponsor sign-off on every minor change",
          "verdict": "avoid",
          "outcome": "Creates severe bottleneck",
          "explain": "Over-escalation stalls delivery and demoralizes capable specialists."
        }
      ]
    }
  }
}
```

:::predict An experienced agile team misses a release dependency because it waited for the project manager to approve a routine internal task swap. What leadership gap does this reveal?
Ambiguous decision authority. Publish explicit team guardrails naming which day-to-day execution choices belong to the team and which scope, cost, or compliance thresholds require escalation to the project manager or sponsor.
:::

:::warning Adapt leadership style without abandoning accountability
Servant leadership removes obstacles and builds autonomy; it does not eliminate clear objectives, quality standards, or timely coaching when commitments slip repeatedly. Match your guidance level to the team's domain familiarity and regulatory risk exposure.
:::

### Coaching team members toward autonomy

Support growing specialists with targeted feedback, clear outcome goals, and protected focus time rather than step-by-step task scripts. As competence rises, widen decision authority accordingly while keeping quality criteria and escalation thresholds visible.

:::exam-lens What the July 2026 ECO tests
- Draft expectations with the team, post them, and review them on a date.
- Map recurring decisions to named owners in a chart new joiners can use.
- Grant defined decision authority with explicit gates and escalation thresholds.
- Adjust leadership style to the person, the task risk, and the moment, and be able to say why.
:::
