---
id: crisc-l-4B2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4B2]
title: "Building an awareness program that changes behavior, not just completion rates"
summary: "Shows how to design a security and risk learning program around roles, risks, exercises, and behavior measures instead of a single annual completion number."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["security/risk awareness and training"]
  - url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
    title: "NIST SP 800-50 Rev. 1, Cybersecurity and Privacy Learning Program"
    checked: 2027-01-01
    expect:
      - "life cycle approach to building a cybersecurity and privacy learning program (cplp)"
      - "manages awareness, training"
  - url: https://csrc.nist.gov/pubs/sp/800/84/final
    title: "NIST SP 800-84, Guide to Test, Training, and Exercise Programs"
    checked: 2027-01-01
    expect:
      - "designing, developing, conducting, and evaluating test, training, and exercise (tt&e) events"
      - "exercise it plans"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Harbor Bank's 98 percent completion rate

Harbor Bank reports 98 percent completion of its annual phishing awareness module. Three weeks later, an accounts payable clerk changes a supplier bank detail after an email from a look-alike domain and releases a payment. The clerk had completed the module twice. The board asks the head of risk whether the awareness program works. She notices that the program reports completion and click rates, and nothing about what staff do when a payment request changes. The risk team is asked to rebuild the program around the risks the bank actually carries.

:::

## Completion is an input, not an outcome

A completion rate measures whether people opened and finished a module. It does not measure whether they report a suspicious email, verify a bank detail change, or challenge a request that feels wrong. Those are behaviors, and they are what the risk register cares about.

NIST SP 800-50 Rev. 1 describes a cyclical method for constructing a learning program that covers cybersecurity and privacy, and it covers how an organization manages awareness, training, and education. The publication states that the program should promote shifts in behavior as one element of managing risk, and should help build a culture of security and privacy. That purpose sets the measure. If the program cannot show a behavior change tied to a risk, it has delivered content, not learning.

Harbor Bank's 98 percent number is still useful. It shows that the delivery channel works and that almost everyone has a record. It is a starting point for questions about behavior, not the answer to the board's question.

## A learning program has a life cycle

NIST SP 800-50 Rev. 1 treats the program as a cycle rather than an annual event. The cycle starts with understanding the organization's risks, roles, and obligations, then designs content, develops it, delivers it, and evaluates the result. The evaluation feeds the next cycle.

The life cycle has practical consequences. A program that only reviews content once a year will miss a new fraud pattern, a new regulation, or a role change. A program that never evaluates will keep a module that staff click through without learning anything.

Give the program a named owner, a budget, and a review calendar. Keep a record of who is required to take which module and why. Record the risk each module addresses. When a risk assessment changes, the training plan should change with it.

## Design by role and by risk

A single module for every employee is cheap to run and weak at changing behavior. The finance clerk who releases payments needs different practice from the developer who writes authentication code, the executive who approves an exception, and the contractor who connects to the network for three months.

Build an audience map from roles and from the risks each role can affect. Then choose the format. Short modules work for awareness. Scenario practice works for decisions under pressure. Job aids work for a procedure that must be followed exactly, such as callback verification. Manager briefings work when a team needs to discuss a recent incident.

Design should also account for the operating environment. Staff who work on a shop floor may not sit at a desk. Contractors may arrive with their own devices. People who use a second language may need translated or simplified material. A program that only works for desk-based employees will miss the population that handles the most sensitive transactions.

## Worked example: turning an incident into a learning intervention

Harbor Bank's risk team takes the payment fraud incident and builds a small intervention. The table connects evidence from the incident to an audience, an action, and a measure.

| Evidence from the incident | Audience | Learning intervention | Success measure |
|---|---|---|---|
| Look-alike domain was not reported | All staff | Short simulation with a one-click report button | Report rate and time to first report |
| Bank detail change was not verified by phone | Accounts payable | Callback practice with a script and a job aid | Callback compliance in sampled changes |
| Manager approved the change without challenge | Finance managers | Case briefing on approval accountability | Approval review shows challenge recorded |
| Helpdesk had no script for suspected fraud | Service desk | Updated procedure and practice session | Correct escalation in test calls |

The intervention is not one course. It is a set of actions aimed at the decisions that failed. Each action has a measure that can be observed in normal work. The team reviews the measures after one quarter and adjusts the content.

The same pattern works after any incident. Ask which decision allowed the event, who makes that decision, what would help them make a different one, and how the organization will know the behavior changed.

## Exercises test the response and teach the team

NIST SP 800-84 covers the full cycle of planning, building, running, and assessing test, training, and exercise events. Its purpose is to help personnel get ready for adverse situations, exercise IT plans, and test systems so the organization can prepare for, respond to, handle, and recover from disruptions.

A tabletop exercise is a low-cost way to do three things at once. It trains the people in the room, it tests whether the plan matches the current environment, and it reveals gaps in capabilities and responses. The outline for this domain also asks the practitioner to run tabletop exercises that check and surface shortfalls in risk scenarios, capabilities, and responses.

Run the exercise with a scenario, a facilitator, and a clock. Record the decisions people make, the information they cannot find, and the points where the plan is silent. Close with an after-action review. Every gap gets an owner and a date. Track the gaps to closure and use the next exercise to test the fix.

## Measure behavior and program health

Measures should pair delivery with behavior. Delivery measures include completion, assignment accuracy, and timeliness. Behavior measures include phishing report rate, simulation failure rate, callback compliance, use of the report button, and repeat incident causes. Program health measures include content review dates, gap closure, and the number of open exceptions.

Avoid turning a measure into a punishment. If staff are disciplined for clicking a simulation link, reporting will fall and the organization will lose its best early warning. Treat simulation results as a signal about the content and the process, not as a disciplinary record.

Report the measures together. A rising completion rate with a flat report rate is a warning. A falling click rate with a rising report rate is progress. A single number cannot tell the board whether the program is reducing risk.

:::predict The awareness team reports 98 percent completion and a 4 percent click rate on the latest phishing simulation. The chief information security officer calls the program a success. What is missing from this conclusion?

Behavior and outcome evidence. A low click rate in a simulation and high completion show that people opened and finished training. They do not show that staff report suspicious messages, verify payment changes, or that incidents involving human action are falling. The team should add reporting rate, verification compliance, and incident root-cause trends, and compare them with a baseline over time.

:::

:::exam-lens Separating awareness, training, and education outcomes

Awareness, training, and education differ from one another, and a program has to separate completion from behavior and training from exercise. A scenario may describe a program with high completion and a successful phishing loss, a tabletop exercise that finds gaps, or a request to cut the training budget. The decision is usually to tie the program to specific risks, design by role, evaluate behavior, and feed the findings back into the next cycle. Common confusions include treating an annual completion rate as proof of a risk-aware culture, treating a phishing click rate as the only measure, treating an exercise as only a test of the plan rather than also a training event, and treating awareness as an HR task rather than a risk control.

:::

## Back to Harbor Bank's program

The risk team presents a revised program to the board. Accounts payable gets callback practice and a job aid. Finance managers get a case briefing on approval accountability. All staff get a report button and a short simulation. The service desk gets a script and a test call. The bank keeps completion reporting, and adds report rate, callback compliance, and time to first report.

The board still sees 98 percent completion. It also sees that the bank now measures the behavior that failed in the incident. The next review will show whether the change held. If it did not, the program has evidence to adjust, which is more than the completion number ever provided.
