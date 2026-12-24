---
id: pmp-l-ppl-2b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-ppl-2]
lang: en
title: "Manage conflicts: resolution and ground rules"
summary: "Agree a resolution strategy, apply ground rules fairly, and rectify violations without damaging trust."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
The steering group rules that the data protection lead will interpret retention, and the sponsor accepts a five day migration delay to protect the grant by resequenceing other work. Two weeks later the same pattern threatens a reporting dashboard: the analytics lead wants raw records released to a contractor, the security lead objects, and a team member breaches the new ground rules by criticising a colleague in a group chat instead of raising the concern in the log. The project manager must run the agreed resolution strategy on the dashboard dispute, rectify the ground rule violation proportionately, and keep both leads working together on the next release, which starts in six days.
:::

## Resolution strategies and team ground rules

### An agreed resolution strategy beats improvisation

**An agreed resolution strategy beats improvisation**: A resolution strategy agreed in advance names the sequence of steps before positions harden: direct discussion between the parties, facilitated session with the project manager, escalation to the decision right named in the plan, then a recorded ruling. Agreeing the sequence while the team is calm removes the suspicion that escalation is a punishment. In the dashboard case the strategy sends the data release question to the security lead for interpretation first, because that decision right was already established in the migration ruling. The manager facilitates, the accountable specialist interprets, and the sponsor owns any schedule consequence. Each step has a time limit, so a stuck discussion moves on rails instead of looping.

Judge the strategy by whether the next step and its owner are written down before the meeting starts.

### Rectifying a violation protects the rules and the person

**Rectifying a violation protects the rules and the person**: When a team member breaches ground rules, the manager addresses the specific behaviour, its impact, and the agreed alternative, in private, promptly, and without relabelling the person. The group chat criticism is handled by naming the rule, asking what concern sits underneath, and redirecting that concern into the log where it receives a fair hearing. Public shaming teaches concealment, while ignoring the breach teaches that rules apply only when convenient. Proportionate rectification also includes checking whether the rule itself failed: if the log is slow or ignored, members will use faster informal channels, and the manager must repair the channel as well as the behaviour.

Judge rectification by whether the behaviour stops, the underlying concern enters the proper channel, and trust survives.

### Common ground rules are agreed, visible, and symmetrical

**Common ground rules are agreed, visible, and symmetrical**: Rules foster adherence when the team drafts them, sees them posted where work happens, and watches leadership follow them. Effective rules are short, behavioural, and testable: raise concerns in the log within one working day, critique proposals rather than people, allow any member to call a pause, record decisions where the whole team can read them. Symmetry matters most. If the project manager interrupts freely while enforcing turn taking on others, adherence collapses. Periodic review keeps rules realistic as the team changes, and new joiners receive the rules with their first assignment rather than learning them after a first breach.

Judge rules by whether a new joiner can state them after week one and sees leaders obeying them.

### Resolution ends with a recorded, implemented outcome

**Resolution ends with a recorded, implemented outcome**: A discussion that ends without a record is a pause, not a resolution. The manager closes each conflict with the decision, the decision right used, the actions that follow, and the date by which the affected plan pieces will be updated. In the dashboard case the ruling, a masked data extract instead of raw records, triggers updates to the procurement task and the release plan within two days. Both leads then confirm the resequenced work in the next standup, publicly, which rebuilds the working relationship the dispute strained. Follow up at the next review checks whether the ruling held or whether the losing concern was actually a warning the project should heed.

Judge closure by the dated record and the updated plan pieces, not by relaxed faces at the end of the meeting.


## Running the agreed dispute sequence

Run the dashboard data dispute through the agreed strategy and handle the ground rule breach in the same week.

1. Write the resolution sequence with owner and time limit for each step, and share it with both leads before any joint meeting.
2. Hold the facilitated session, confirm the agreed facts, and send the interpretation question to the security lead.
3. Meet the team member who posted in the group chat: name the rule, redirect the concern into the log, agree the alternative channel.
4. Check whether the log process itself contributed to the breach, and fix any delay or gap you find.
5. Record the ruling, the masked extract decision, and the two plan updates with owners and dates.
6. Confirm the ruling at the next standup and review it at the following weekly meeting.

```text
resolution record 31
decision: masked extract to contractor, no raw records
decision right: security lead interpretation, sponsor accepts 2 day task shift
breach handled: group chat criticism redirected to conflict log entry 32
plan updates due: procurement task and release plan within 2 days
follow up: weekly review, day 7
```

Treat the next release as the acceptance check for record 31. Before contractor access, the security lead verifies that the extract is masked and that raw records are excluded; the project manager confirms the procurement task and release plan reflect the approved two-day shift. The engineer's concern remains in conflict log entry 32, while the private coaching record stays confidential. At the day-seven review, check whether the contractor used only the approved extract, whether both plan updates landed within two days, and whether concerns returned to the agreed log instead of the group chat. If any check fails, reopen the relevant control with its accountable owner rather than treating the original ruling as proof that implementation succeeded.

| Step | Owner | Time limit |
|---|---|---|
| Direct discussion | Both leads | 2 working days |
| Facilitated session | Project manager | Day 3 |
| Interpretation ruling | Accountable specialist | Day 4, recorded |

## Where project plans break down

- **Improvising escalation as punishment.** Teams hide concerns when raising one triggers an ambush meeting.
- **Rectifying the person instead of the behaviour.** Shame produces concealment, and the concern goes underground with the lesson.
- **Enforcing rules asymmetrically.** One exempt leader retires the whole rule set.
- **Ending with handshakes and no record.** Undocumented rulings get relitigated at the next deadline.
- **Ignoring a broken channel.** If the log is slow, informal channels will win regardless of reminders.

```oca-lab
{
  "id": "pmp-l-ppl-2b-conflict-triage",
  "type": "branch",
  "title": "Resolve a team conflict and ground-rule breach",
  "prompt": "Choose the action that protects both psychological safety and agreed project ground rules.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "A senior engineer publicly criticizes a colleague in a group chat instead of using the agreed conflict log. What should the project manager do first?",
      "choices": [
        {
          "label": "Meet the engineer privately to address the behavior, impact, and log channel",
          "next": "c2",
          "verdict": "best",
          "outcome": "Trust and rules both preserved",
          "explain": "Private, prompt coaching addresses the behavior without public shaming and redirects the underlying concern into the agreed channel."
        },
        {
          "label": "Reprimand the engineer in the same public group chat",
          "verdict": "avoid",
          "outcome": "Damages psychological safety",
          "explain": "Public shaming discourages future candor and pushes disagreements underground."
        }
      ]
    },
    "c2": {
      "prompt": "Two technical leads remain deadlocked on releasing raw customer data to an analytics contractor. Who should rule on the data-release interpretation?",
      "choices": [
        {
          "label": "Route the interpretation question to the accountable security/data-protection lead",
          "verdict": "best",
          "outcome": "Uses agreed decision rights",
          "explain": "Follow the established governance decision right rather than improvising or voting on security policy."
        },
        {
          "label": "Override both leads yourself to keep the sprint moving",
          "verdict": "avoid",
          "outcome": "Creates compliance exposure",
          "explain": "Bypassing accountable specialists undermines governance and exposes the project to regulatory risk."
        }
      ]
    }
  }
}
```

:::predict After a ground-rule breach is handled privately, a colleague asks in the next retrospective why no public reprimand occurred. How should the project manager respond?
Confirm calmly that the behavior was addressed through the agreed coaching path without sharing confidential personnel details, and reinforce the team's shared norm to raise future concerns promptly inside the conflict log.
:::

:::warning Revisit rules when work channels change
Teams operating across time zones, chat tools, and AI-assisted documentation quickly invent informal side channels. Inspect whether slow log workflows drove the workaround, fix the bottleneck, and reconfirm ground rules with new joiners during onboarding.
:::

:::exam-lens What the July 2026 ECO tests
- Agree the resolution sequence, owners, and time limits before the dispute peaks.
- Send interpretation questions to the named decision right, and schedule trade offs to the sponsor.
- Rectify violations privately and proportionately: behaviour, impact, agreed alternative.
- Close every conflict with a dated record and the resulting plan updates.
:::
