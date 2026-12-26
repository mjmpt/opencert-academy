---
id: sscp-l-1.7
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.7]
lang: en
title: "Security awareness and training programmes"
summary: "Awareness reaches all staff with short essential messages, while training builds job skills. Phishing resistance improves with reporting paths and practice, not blame after a click. Programmes target the risks each role actually faces and repeat in small doses. Metrics track reporting rate, completion and repeat errors, not attendance alone. New starters, leavers and role changers trigger timely updates to training and access."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "NIST SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST)"
    checked: 2026-12-10
    expect: ["Computer Security Incident Handling Guide"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["CIS Critical Security Controls Version 8"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A council office finds that invoice fraud succeeds twice in one month because staff receive realistic payment change emails and forward them inside the building instead of reporting them. Training records show every employee completed an annual online course, yet nobody remembers reporting steps and the finance team was never given role specific practice. The manager asks why completed training did not prevent the loss. This lesson separates awareness from skill training and shows how to build a programme measured by reporting behaviour rather than course completions.
:::

## What you need to know

### Awareness compared with training

Security awareness makes the whole workforce conscious of threats and their duties: what phishing looks like, whyupdates matter, how to report a suspicious message, and what to do with unfamiliar USB devices. Awareness is broad, brief and repeated. Training builds the ability to perform a specific secure task: finance staff validating a bank detail change, administrators handling privileged accounts, or developers reviewing code safely. Education sits deeper still, building professional judgement over time. Exam stems blur these levels. A poster campaign is awareness, a hands on lab for administrators is training, and a degree module is education. The invoice fraud case failed at the training level for finance staff and at the awareness level for everyone else. Staff had seen a generic course once a year, so they lacked both a memorable reporting habit and a rehearsed validation procedure for payment changes. Correct responses usually assign each audience the right level: short repeated awareness for all staff, role based exercises for those who handle money, data or privileged systems, and refresher practice after incidents show gaps.

### Designing for real roles and real messages

Effective programmes start from the risks each role faces, not from a topic list. Finance staff face payment redirection and need a call back procedure to a known number before bank details change. Help desk staff face password reset social engineering and need identity checks that survive a persuasive caller. Executives face targeted messages and need friction free reporting plus a deputy who can verify urgent requests. General staff need simple rules: stop, check the sender through a second channel, report with one click or one short address, and never hurry because a message claims urgency. Message design matters as much as content. Short reminders at the moment of risk, worked examples from local incidents and practice with realistic but safe simulations build memory better than annual lectures. Simulations must be handled without public shaming, because shamed staff hide future clicks instead of reporting them. The exam rewards programmes that are specific, repeated and forgiving of honest mistakes while strict about deliberate bypasses.

### Measuring behaviour, not attendance

Completion records prove people were exposed to material. They do not prove behaviour changed. Useful metrics include the phishing reporting rate, the time between a user receiving a suspicious message and reporting it, the repeat click rate after coaching, password reset verification failures, and the share of staff who can state the reporting steps unaided. Trend matters more than a single score. A rising reporting rate after a campaign is success even if clicks also rise, because early reports shrink incident scope. Punitive metrics backfire: ranking departments by clicks encourages concealment and teaches staff to delete evidence. Pair every metric with a support action, such as extra practice for a struggling team or a simpler reporting button when reports are slow. Incident lessons feed the programme directly. Each successful fraud attempt becomes an anonymised teaching example with the exact decision point where staff could have stopped the chain. In exam stems, choose measurement plans that track reporting and repeat behaviour over plans that count logins to a training portal.

### Lifecycle triggers and reinforcement

Awareness decays, staff change roles, and threats evolve, so programmes need triggers beyond the calendar. Joiners receive baseline awareness before or at first access, with role specific training before handling money, data or privileged systems. Role changes trigger fresh training for the new duties and removal of training tied to the old role. Leavers lose access through the identity lifecycle, and their departure is a reminder to check shared accounts they may have known. Incidents trigger focused refreshers for the affected group within days, while the story is fresh. Reinforcement keeps messages alive between formal events: brief tips in team meetings, seasonal reminders about holiday fraud, and visible praise for fast reports. Managers own attendance and completion in their teams, while the security function owns content quality and measurement. That split prevents the common failure where security publishes material nobody is scheduled to use. Exam answers that assign ownership, timing and follow up measurement are stronger than answers that merely add more content.

## How it works in practice

The council rebuilds the programme around the finance risk. The extract below shows the new reporting path and the metrics reviewed monthly.

```text
Programme extract after invoice fraud incidents
All staff, monthly 5 minute reminder:
  Stop on unexpected payment or credential requests.
  Verify through a known second channel, never reply with data.
  Report with the mailbox button or forward to report@office.example
Finance team, role training each quarter:
  Call back vendor on previously recorded number before bank changes.
  Two person approval for new suppliers and payment detail changes.
  Practice set includes anonymised copies of the two fraud emails.
Metrics reviewed monthly:
  Reports received and median time to report
  Repeat clicks after coaching, handled privately by team leads
  Completion for finance role training, target 100 percent before duties
Trigger: any successful fraud attempt creates a refresher within 5 days
```

The rebuilt programme fixes both gaps from the incident. Generic awareness now teaches one memorable reporting habit to everyone, while finance staff rehearse the exact validation steps their fraud emails attacked. Metrics shift from course completion to reporting speed and repeat behaviour, with coaching kept private so reporting stays attractive. The five day refresher trigger ties learning to fresh local examples rather than a yearly lecture. For the exam, separate the levels before choosing controls. Awareness answers suit broad staff messages, training answers suit role tasks, and measurement answers should track what people do under realistic pressure. Programmes that shame clickers or count only attendance fail that test.

### Comparison

| Level | Audience and depth | Invoice fraud fix |
| --- | --- | --- |
| Awareness | All staff, short and repeated | One reporting habit taught monthly to everyone |
| Training | Role holders, practised skills | Finance call back and dual approval rehearsal |
| Education | Specialists, deep judgement | Security lead studies fraud cases and control design |
| Measurement | Programme owner reviews behaviour | Report rate and time to report, not logins alone |
| Trigger | Joiner, role change or incident | Refresher within five days of a fraud attempt |

Match the level to the audience. Broad messages need awareness, money and data handlers need practised training, and both need behaviour metrics.

:::predict Course completion reaches 99%, but staff still send suspected messages to a shared mailbox that nobody monitors. What should the next training evaluation measure?
Measure correct reporting through the monitored channel and the time until a report reaches the response team. Confirm that the advertised channel actually works. Attendance alone cannot demonstrate that staff can route a report.
:::

:::warning Common pitfalls
- Counting annual course completion as proof that staff will report fraud correctly.
- Shaming staff who click a simulation, which teaches concealment instead of reporting.
- Teaching generic topics instead of the payment, reset and data risks each role faces.
- Launching training with no owner, schedule trigger or follow up measurement.
- Treating a successful incident as a personnel failure and missing the procedure gap.
:::

:::exam-lens Exam focus
- Distinguish awareness for all staff from role based skill training and deeper education.
- Design reporting paths that are simple, fast and safe to use after a mistake.
- Measure reporting rate, time to report and repeat behaviour instead of attendance.
- Trigger training at joining, role change, incidents and threat changes.
- Assign content ownership to security and completion ownership to line managers.
:::

## Summary

- Awareness reaches all staff with short essential messages, while training builds job skills.
- Phishing resistance improves with reporting paths and practice, not blame after a click.
- Programmes target the risks each role actually faces and repeat in small doses.
- Metrics track reporting rate, completion and repeat errors, not attendance alone.
- New starters, leavers and role changers trigger timely updates to training and access.
