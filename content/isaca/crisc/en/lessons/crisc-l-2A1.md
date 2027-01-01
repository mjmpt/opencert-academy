---
id: crisc-l-2A1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2A1]
title: "Risk events: from incident tickets to identified risk"
summary: "Explains how to identify, describe, and classify risk events so that occurrences and near misses feed the risk register instead of staying in operational logs."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk events"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments"
    checked: 2027-01-01
    expect:
      - "risk assessments, carried out at all three tiers in the risk management hierarchy"
      - "providing senior leaders/executives with the information needed to determine appropriate courses of action in response to identified risks"
  - url: https://csrc.nist.gov/pubs/ir/8286/a/r1/final
    title: "NIST IR 8286A, Identifying and Estimating Cybersecurity Risk for ERM"
    checked: 2027-01-01
    expect:
      - "additional detail regarding risk guidance, identification, and analysis"
      - "development of an enterprise risk register"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk identification the process for determining and documenting the risk an enterprise faces"
      - "risk factor a condition that can influence the frequency, the magnitude and ultimately the business impact of it-related risk scenarios"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Lakeside Regional Health's ticket backlog

Lakeside Regional Health runs a 600-bed hospital and a network of clinics. Its service desk closes about 1,200 tickets a month, and the risk register has not changed since the annual review. During a quarterly review, the risk manager notices the same pharmacy interface error in 40 tickets over six months. Each ticket was closed after a restart, and no one linked the pattern to medication ordering. In the same quarter, a phishing message reached a scheduling clerk; the clerk entered credentials, and multi-factor authentication blocked the sign-in. The audit committee asks why neither event appears anywhere in the risk profile.

:::

## An event is not the same thing as an incident

An incident is an event that has already disrupted a service or harmed an asset. A risk event is broader: an occurrence, realized or potential, that could affect the organization's objectives. The pharmacy interface failures are realized events with a known operational cost. The blocked phishing message is a potential event, often called a near miss, and it still carries information about how often an attack reaches a user and whether a control holds.

Risk identification is the work of establishing which risks an enterprise faces and documenting them. The goal is not to log every ticket. A ticket describes what happened to one user on one day. A risk event entry describes a type of occurrence, the conditions that allowed it, the objectives it could affect, and the evidence that it happens or could happen. NIST SP 800-30 frames this work across all three tiers of the risk management hierarchy, with output that helps senior leaders choose a course of action in response to identified risks.

## Four questions that turn a ticket into a risk event

When an observation arrives, ask four questions in order.

1. What happened or could have happened? State the occurrence without blaming a person or a team.
2. Which process, asset, or objective was affected? Name the business process, not only the server.
3. What condition allowed it, or what control prevented the worst outcome? Record the cause and the control state.
4. What evidence shows how often it happens and how large the impact could be? Link the tickets, near misses, and loss records.

The table below applies the questions to Lakeside's two observations.

| Observation | Event statement | Condition and control | Evidence |
|---|---|---|---|
| Pharmacy interface restarted 40 times | Interface stops accepting orders after a certificate renewal | Expired certificate; no monitoring on the renewal date | 40 tickets, six months, average 45 minute delay |
| Phishing message reached a scheduling clerk | Credential phishing attempt against clinical scheduling staff | Email filter missed a new domain; multi-factor authentication blocked the login | One report, no compromise, filter rule updated |

The first row is a realized event with a repeating cause; the second is a potential event where a control held. Both belong in the event record.

## Classifying events so they can be aggregated

A list of events becomes useful when entries can be grouped and compared. Pick a small taxonomy and keep it stable. Common categories include external malicious activity, internal accidental action, process or control failure, third party failure, and availability or environmental disruption. Add a cause field and an impact field so a category can be read by frequency and by consequence.

Risk factors are the conditions that influence frequency, magnitude, and business impact. For Lakeside, the certificate renewal process is a risk factor behind the interface events, and the new phishing domain is a risk factor behind the email event. Recording the factor shows whether the same condition appears elsewhere.

Aggregation needs care. Reporting 40 interface tickets as 40 separate risks buries the one condition that caused them. Group by cause and event type, count occurrences, and keep the tickets as evidence links.

## A worked estimate from event history

Over six months the interface stopped accepting orders 40 times, roughly 80 occurrences a year if the condition continues. Each occurrence delayed about 45 minutes of order entry for two pharmacies. The team has no clean dollar loss, so it records the operational impact and the range of affected orders.

Suppose the team later measures an average cost of 300 per occurrence in overtime and delayed dispensing. The annualized figure is 80 multiplied by 300, or 24,000. The number is imprecise, but it lets the team compare renewal monitoring with other spending and challenge the assumptions.

For the phishing near miss, the team records the event and sets a question for the next review: how many similar messages reached staff, and how many users reported them? A single blocked attempt shows that the control worked once, not that the risk is low.

## Near misses deserve a place in the record

Near misses are cheap lessons. An attempt that a control blocked shows the path an attacker or a mistake can take without the cost of a real loss. Record them with the same fields as realized events, and mark the outcome. Over time, near-miss counts can move a likelihood estimate before the first major incident happens.

The trap is to treat near misses as noise because nothing broke. A reported phishing message gives the security team a sample of the attacker's message, domain, and target. A blocked payment fraud attempt shows which approval step held. An organization that records only losses learns from the most expensive cases and ignores the early warnings.

## From event records to the risk register

Event data feeds the register in two directions. It can create a new risk entry when a pattern appears, and it can update the frequency or impact estimate of an existing entry. NIST IR 8286A describes the development of an enterprise risk register and gives additional detail on risk identification and analysis. An event log that never reaches the register is an operational record, not a risk input.

Keep the link explicit. Each risk entry should name the supporting events or near misses, the period covered, and the evidence owner. At review, the owner can see whether the condition changed. If renewal monitoring went live, the next review should show fewer interface events.

:::predict A service desk reports 15 failed login alerts for a supplier account in one week. All 15 were blocked by a lockout policy. The supplier says the alerts came from a scheduled job with an old password. Should the risk team record a risk event?

Yes. The alerts describe a potential event and a control that held. Record the event, the cause, and the control outcome. Then ask whether the old password is still in use elsewhere and whether the job should use a service account. The absence of a compromise does not remove the event from the record; it changes the likelihood and impact estimate.

:::

## Reporting risk events without drowning the board

A useful event summary gives the period, the categories with the largest change, repeat causes, loss and near-miss counts, and items that need a decision. It does not list every ticket or present a count without a comparison, because a count alone cannot show whether the organization is improving.

When a board member asks why an event matters, the answer should name the business process and the objective at risk. Lakeside's interface event matters because medication orders depend on it. The phishing event matters because scheduling staff credentials reach clinical systems. That connection turns an event report into risk information.

:::exam-lens Recognizing risk events in operational observations

Spotting a risk event in operational observations means telling it apart from an incident, a vulnerability, and a risk factor. A scenario may describe a pattern of tickets, a near miss, or a loss event and ask what belongs in the risk record. The record you build should capture the occurrence, its cause, its business impact, and the evidence of frequency. Common confusions include recording only realized losses, treating a blocked attempt as irrelevant, and entering each ticket as a separate risk instead of grouping by cause. Another confusion is treating a risk factor, such as a missed renewal, as the event itself.

:::

:::warning A ticket log is not a risk register

A ticket log records work. A risk register records exposure and ownership. If the same export is used for both without translation, the register fills with resolved incidents and loses the conditions that caused them. Keep the ticket system as evidence, and write the risk entry in business terms with a named owner, a frequency estimate, and a review date.

:::

## Back to Lakeside's quarterly review

The risk manager brings two new entries to the next review. The first describes the recurring interface failures, links 40 tickets, names the renewal condition, and assigns a monitoring action. The second records the phishing near miss and the control that held. The register grows by two entries, not forty.

The audit committee sees a different picture. Both events now have owners, causes, and evidence, and both can be compared with the rest of the risk profile. That is what it means for an event to enter the risk process rather than stay in the service desk queue.
