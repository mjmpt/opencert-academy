---
id: sp8-l-5.6
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.6]
lang: en
title: "\"Security awareness: training types, delivery, measuring effectiveness and common topics\""
summary: "How to build an awareness program that changes behavior, from onboarding and targeted training to metrics and business email compromise."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
    title: "SP 800-50 Rev. 1, Building a Cybersecurity and Privacy Learning Program (NIST)"
    checked: 2026-11-24
    expect: ["awareness"]
  - url: https://www.cisa.gov/resources-tools/resources/phishing-guidance-stopping-attack-cycle-phase-one
    title: "Phishing Guidance: Stopping the Attack Cycle at Phase One (CISA)"
    checked: 2026-11-24
    expect: ["phishing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A construction company with 1,200 employees, many of them on building sites with tablets, has had three incidents this year: a site manager approved a fake invoice from a "supplier", an office worker plugged in a USB stick found in the parking lot, and a project engineer posted a photo of a site plan with visible door codes. The yearly 45-minute training video has a 98% completion rate, but behavior has not changed. The HR director and the CISO ask the security awareness lead to redesign the program and show that it works.

## What you need to know

### Why awareness programs fail

Completion rates measure attendance, not behavior. A single long session once a year is forgotten quickly. NIST SP 800-50 Rev. 1 describes building a cybersecurity and privacy learning program as a life cycle: assess needs, design and develop content, implement, then measure and improve. The program should target the behaviors that matter for each role.

### Phishing

- **Campaigns**: simulated phishing messages sent to staff to practice recognition. They should resemble real threats, such as invoice fraud or delivery notices, without being cruel or tricking people about sensitive subjects such as pay or health.
- **Recognizing attempts**: urgency, unusual requests, mismatched sender addresses, unexpected attachments, requests to change bank details.
- **Responding to reported messages**: a one-click report button, fast feedback to the reporter, and analysis by the security team. CISA's phishing guidance highlights reporting as a key defense, because early reports let the team block a campaign for everyone.

### Anomalous behavior recognition

Staff should recognize and report behavior that is:

- **Risky**: a colleague disabling antivirus or sharing passwords.
- **Unexpected**: a request from an executive through an unusual channel.
- **Unintentional**: mistakes such as sending a file to the wrong person. Reporting quickly reduces harm, so people must not fear punishment for honest errors.

### User guidance topics

- **Policy and handbooks**: short, readable rules, especially the acceptable use policy.
- **Situational awareness**: noticing tailgaters, shoulder surfers and odd calls.
- **Insider threat**: what to report and how, confidentially.
- **Password management**: password managers, MFA, passkeys.
- **Removable media and cables**: do not plug in unknown USB devices or cables, which can carry malware or act as keyboards.
- **Social engineering**: pretexting, impersonation, business email compromise (BEC).
- **Operational security**: not posting sensitive details such as site plans, badges or door codes on social media.
- **Hybrid and remote work**: home Wi-Fi, screen privacy, family members using work devices.

### Delivery and measurement

| Method | Good for | Measure |
|---|---|---|
| Onboarding session | Baseline rules on day one | Acknowledgement of AUP |
| Short monthly modules (5 min) | Keeping topics fresh | Quiz results by topic |
| Phishing simulations | Practicing recognition | Click rate and report rate over time |
| Role-based training | High-risk roles (finance, admins, site managers) | Process errors, audit findings |
| Just-in-time tips | Teaching at the moment of risk | Repeat behavior after a tip |

**Reporting and monitoring** happen at two levels: **initial** results (baseline before the program) and **recurring** results (trend over time). The **report rate** (how many people report a simulated phish) is often more useful than the click rate, because it shows active defense.

### Development and execution

Development means picking topics from real incidents and risk assessments, writing role-based content and setting goals. Execution means scheduling, delivering in formats that fit the audience (tablets on site, short videos, posters in site cabins) and collecting results.

### Building a reporting culture

The most valuable outcome of awareness work is that people report quickly. Make reporting easy: one button in email, one phone number, one chat channel. Thank every reporter, even when the message was harmless, because the next report may be the real attack. Share short stories of reports that stopped an incident, without naming people who made mistakes. Managers set the tone: when a leader reports their own click openly, staff learn that speed matters more than embarrassment. Track the time from the first simulated phish delivery to the first report. When that number falls, the whole organization has become a faster sensor network for the security team.

### Keeping content current

Review the topics every quarter. New attack styles, such as QR code phishing or AI voice cloning, should reach training within weeks, not at the next yearly update.

## How it works in practice

The awareness lead's redesign:

```text
Baseline (month 0)
  Phishing simulation: 21% clicked, 6% reported
  Finance/site manager survey: 40% unaware of bank-change callback rule
Program
  Onboarding: 20 min, AUP acknowledgement, report button demo
  Monthly 5-min modules on tablets; topics from incidents:
    M1 BEC and invoice fraud   M2 USB and cables   M3 Photos and OPSEC on site
    M4 Passwords and MFA       M5 Reporting mistakes quickly
  Role-based: finance + site managers -> payment verification workshop
    Rule: any bank detail change -> call supplier on number from contract file
  Phishing simulations monthly, themes match current real campaigns
  Instant feedback page on click; thank-you message on report
Metrics (reported quarterly to HR director and CISO)
  Click rate, report rate, time to first report, BEC process errors
```

### Results after six months

```text
            Month 0   Month 6
Clicked       21%        7%
Reported       6%       38%
Median time to first report: 45 min -> 6 min
Fake invoice attempts stopped by callback rule: 3 of 3
```

### Handling the people who click

Repeat clickers get a short, private coaching session, not public shaming. The aim is to build a culture where people report quickly, including their own mistakes, because that is when the security team can still contain the damage.

## Common pitfalls

- **Measuring completion only.** Track behavior: click rates, report rates, process errors.
- **One annual session.** Short, frequent content works better.
- **Punishing honest mistakes.** People stop reporting, which hides incidents.
- **Generic content for everyone.** Finance, admins and field staff face different threats.
- **Training without process changes.** A callback rule stops BEC even when someone is fooled.

## Exam focus

- Design phishing campaigns and explain how to respond to reported messages.
- Recognize risky, unexpected and unintentional behavior.
- Choose training topics for a scenario: removable media, OPSEC, BEC, remote work, insider threat.
- Select metrics for initial and recurring reporting, such as click and report rates.
- Explain the steps of developing and executing an awareness program.

## Summary

- Awareness programs must change behavior, not just record attendance.
- Phishing simulations and an easy report button train recognition and reporting.
- Staff should report risky, unexpected and unintentional behavior without fear.
- Training topics come from real incidents and roles.
- Measure baselines and trends, with report rate as a key metric.
