---
id: cissp-l-1.12
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.12]
lang: en
title: "Security awareness, education and training: methods, content and measuring effect"
summary: "The difference between awareness, training and education, how to design a program and how to know whether it works."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
    title: "SP 800-50 Rev. 1, Building a Cybersecurity and Privacy Learning Program (NIST)"
    checked: 2026-11-23
    expect: ["learning program"]
  - url: https://csrc.nist.gov/glossary/term/phishing
    title: "Phishing, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["phishing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing company suffered a payment fraud after an accountant followed a convincing email that appeared to come from the CEO. The company already runs an annual 45-minute online course that everyone clicks through. Completion is 98 percent and the click rate on phishing tests is still 22 percent. Finance leaders want to know why training failed and what to change. The security manager has to propose a program that treats awareness, education and training differently, targets roles, uses measurement and changes behavior, not just completion records.
:::

## What you need to know

### Three related activities

NIST SP 800-50 separates them by purpose.

| Activity | Purpose | Audience | Example |
|---|---|---|---|
| Awareness | Focus attention and make people notice security | Everyone | Posters, short videos, phishing reminders |
| Training | Teach specific skills for a job | Role groups | Secure coding course for developers, log analysis for analysts |
| Education | Build deep, broad knowledge and career growth | Security professionals | University course, certification study |

Awareness says "this matters". Training says "here is how to do your part". Education builds the expertise to design and judge.

### Program life cycle

1. **Design**: set goals tied to risks and policies, identify audiences, pick methods and budget.
2. **Develop**: write content that fits roles and the organization's tools and culture.
3. **Implement**: schedule delivery, give leaders a visible role, handle logistics.
4. **Evaluate and improve**: measure results and revise.

Support from senior management and budget is the first requirement. A program without leadership backing is ignored.

### Audience segmentation

| Group | Needs |
|---|---|
| All staff | Phishing, passwords and MFA, safe data handling, reporting channel, physical security, remote work |
| New hires | Orientation before access, acceptable use, who to call |
| Managers | Their duty to enforce policy, approve access, spot insider signs |
| Executives | Targeted attacks (whaling), decision duties, incident roles |
| IT and administrators | Secure configuration, privileged account care |
| Developers | Secure coding, common weakness classes, threat modeling |
| Customer service and finance | Social engineering, payment verification, pretext calls |
| Contractors and vendors | Applicable policies and reporting |
| Security team | Advanced skills, tool training, certifications |

### Methods

- Instructor-led or virtual sessions and workshops.
- Short e-learning modules and microlearning.
- Simulations such as phishing tests, tabletop exercises and capture the flag events.
- Posters, newsletters, intranet pages, lunch talks.
- Gamification and recognition for good behavior, such as reporting a suspicious message.
- Just-in-time prompts, such as a banner warning on external email or a reminder at the moment of uploading a file.
- Culture and leadership example: leaders who follow rules are more convincing than any course.

### Topics worth covering

Social engineering and phishing in all forms (email, SMS, voice, deepfake audio or video), password hygiene and MFA, safe use of cloud and personal devices, handling of sensitive data, physical security habits (tailgating, clean desk), reporting incidents quickly, privacy duties, and the risk of generative AI tools when staff paste company data into them. Content should be updated as the threat picture changes.

### Measuring effectiveness

Completion counts show activity, not behavior. Better measures are:

- Phishing simulation click rate and, more important, the report rate.
- Time from suspicious email to report.
- Number of real incidents caused by human error, over time.
- Policy violation counts and repeat offenders.
- Knowledge tests before and after training.
- Survey results on culture and confidence.
- Help desk calls about security questions.

Set baselines and targets. Compare groups. Use results to refine content, not only to punish individuals.

### Ethical and legal points

Simulations should be fair and avoid tricks that upset staff, such as fake bonus offers during a crisis. Records of training can support due care and compliance with legal and contractual requirements. Staff must be told that the program exists and what it measures.

### Reinforcement and culture

People need a simple, blame-free way to report mistakes. A report button in the mail client and a thank-you response encourage early reports. Repeating short messages works better than one annual lecture.

## How it works in practice

### Redesigning the manufacturer's program

1. **Baseline**: measure the current click rate (22 percent), report rate (4 percent) and time to first report (3 hours).
2. **Segment**: finance and executive assistants get monthly short sessions on payment fraud and business email compromise. Developers get a quarterly secure coding lab. All staff get five-minute modules every month.
3. **Process change**: any payment instruction change needs a call-back to a known number. Training explains the rule, and the rule itself blocks the fraud even if someone is fooled.
4. **Tools**: add a report button, an external email banner and automatic mail filtering.
5. **Measure** each quarter and report to the steering committee.

A quarterly dashboard might look like this.

| Metric | Baseline | Q1 | Q2 | Target |
|---|---|---|---|---|
| Phishing click rate | 22% | 15% | 9% | below 8% |
| Report rate for simulated phishing | 4% | 18% | 33% | above 40% |
| Median time to report | 3 h | 50 min | 20 min | under 15 min |
| Payment change requests verified by call-back | not tracked | 71% | 96% | 100% |
| Staff reporting real suspicious mail | 12 per month | 40 | 75 | rising |

A rising number of reports is good news, because it means people notice and speak up.

### A phishing simulation checklist

```
- Define goal and audience; inform HR and legal
- Use realistic, varied lures; avoid humiliating or exploitative themes
- Provide instant teachable moment on click
- Do not publish individual names; escalate only repeated risky behavior
  through coaching first
- Report group results; adjust content for the weakest topics
```

### Keeping content fresh

When a new fraud type appears (for example an AI voice clone call), add a short alert and update the modules. Link training to real incidents, with names removed.

:::predict Evidence: the annual course has 98 percent completion, but finance staff still follow convincing payment change messages and the simulated click rate remains 22 percent. What should the security manager change and measure?
The manager should keep baseline data, target finance with short role-specific practice, and reinforce a payment verification process such as calling a previously known number. The program should measure reporting behavior, time to report, verified payment changes, and real incident trends alongside completion. A high completion rate shows that people finished the course; it does not show that they can apply a safe process under pressure. Coaching should make reporting easy and should avoid publicly shaming individuals. If the process itself allows one message to change payment details, training alone cannot reliably prevent fraud. Pairing behavior support with an operational check creates a measurable barrier even when a person is deceived. The manager should review results with finance leaders each quarter and adjust examples when payment workflows or reporting routes change.
:::

```oca-lab
{
  "id": "cissp-112-training-branch",
  "type": "branch",
  "title": "Improve payment safety",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Finance completed the annual course, but staff still act on payment change messages. What should the next program change prioritize?",
      "choices": [
        {
          "label": "Teach finance a known-number callback process and measure verified changes and reporting time.",
          "verdict": "best",
          "outcome": "The intervention pairs role training with a measurable workflow control.",
          "explain": "A callback to a number already on file gives staff an independent way to verify a payment change. The team can measure whether staff actually use it.",
          "next": "second"
        },
        {
          "label": "Send the same longer course to every employee and track completion only.",
          "verdict": "avoid",
          "outcome": "The design leaves an important check unverified.",
          "explain": "High attendance already shows that staff took the course. Repeating the same material does not address the payment approval decision."
        }
      ]
    },
    "second": {
      "prompt": "The next exercise has fewer clicks, but three payment changes lack a documented callback. What should the program owner report?",
      "choices": [
        {
          "label": "Report the click rate and callback exceptions separately, then review the missed checks with finance.",
          "verdict": "best",
          "outcome": "The review measures both recognition and payment controls.",
          "explain": "A lower click rate cannot demonstrate that staff verified changes. The exception records identify where further practice is needed."
        },
        {
          "label": "Declare the program successful based only on the lower click rate.",
          "verdict": "avoid",
          "outcome": "Three unverified payment changes would be left unaddressed.",
          "explain": "The click rate measures one response to a message. The finance process also requires independent confirmation before payment details change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Counting completions as success.** Measure behavior change.
- **One course for everyone.** Role-specific content lands better.
- **Punitive culture.** Fear leads to hiding mistakes. Reward reporting.
- **Annual-only training.** Frequent, short reinforcement beats a yearly marathon.
- **Training instead of fixing the process.** Controls such as call-back verification and email filtering support people.
- **Stale material.** Threats change, so content must be updated.
:::

:::exam-lens Exam focus
- Distinguish awareness, training and education by purpose and audience.
- Pick the method that fits a given audience and goal.
- Identify metrics that show behavior change, not only participation.
- Recognize management support, role-based content and ongoing reinforcement as success factors.
- Choose answers that combine training with process and technical controls.
:::

## Summary

- Awareness attracts attention, training builds job skills and education develops deep expertise.
- Design programs around audiences, risks and policy, and refresh them as threats change.
- Use varied methods, simulations and just-in-time prompts.
- Measure click and report rates, incident trends and behavior, not only completion.
- Build a blame-free reporting culture with visible leadership support.
- Pair training with process and technical safeguards.
