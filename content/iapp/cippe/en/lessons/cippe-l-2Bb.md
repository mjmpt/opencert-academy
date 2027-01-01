---
id: cippe-l-2Bb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2B]
title: "Personal data breaches: detection, notification and records"
summary: "Walks through the Article 4 breach definition, the Article 33 notification clock and content rules, the Article 34 communication test, and the records a controller must keep."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["not later than 72 hours after having become aware of it", "the controller shall communicate the personal data breach to the data subject without undue delay"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-92022-personal-data-breach-notification-under_en
    title: "Guidelines 9/2022 on personal data breach notification under GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 9/2022 on personal data breach notification under gdpr"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["implement appropriate technical and organisational measures to ensure a level of security"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Ternfield Housing laptop theft

A caseworker at Ternfield Housing leaves a laptop in a locked car overnight. The laptop holds tenancy support notes for 84 residents, including one safeguarding entry about a domestic abuse report, and the disk was not encrypted. The data protection officer receives the ticket on Tuesday at 14:00 and learns the laptop was last seen on Monday at 18:00. The team must decide what to notify, to whom, and what to write down.

:::

## A breach is more than a hack

Article 4(12) defines a personal data breach as a security failure that leads to personal data being destroyed, lost, altered, disclosed without authority or accessed. The event can be accidental or unlawful, and the data can be in transit, in storage or in use. Read the definition slowly. It covers accidents as well as attacks, and it covers more than disclosure. The EDPB small business guide describes three components of data security: confidentiality, integrity and availability, and a breach can damage any of them.

A misdirected email with a client list is a confidentiality breach. An edit to access logs that hides who opened a record is an integrity breach. A stolen unencrypted laptop is a loss of personal data and may also compromise confidentiality; a ransomware lockout can be an availability breach and may also compromise confidentiality. Article 4(12) does not require an outsider, a copy of the data or proved harm.

## The 72-hour clock and who starts it

Article 33(1) sets the main rule. For a personal data breach, the controller must tell the supervisory authority competent under Article 55 as soon as possible and, where feasible, no later than 72 hours after it learns of the breach. The exception is narrow: notification is not required where the incident is unlikely to put people's rights and freedoms at risk. A notification after 72 hours must include reasons for the delay.

The clock belongs to the controller, not the processor. Article 33(2) puts a separate duty on the processor: it must alert the controller without undue delay once it learns of a breach. The processor does not notify the supervisory authority on the controller's behalf. A processor that discovers an incident on Friday and tells the controller on Monday has already delayed the controller's assessment.

For Ternfield, awareness starts once the organisation has a reasonable degree of certainty that a personal data breach has occurred; it does not need to wait for the final forensic report. Waiting for a full investigation before the first assessment would put the 72-hour window at risk.

## What goes into a notification

Article 33(3) lists the minimum content of a notification to the supervisory authority:

- The nature of the breach, with, where possible, the kinds of people affected and roughly how many, plus the types of records and their rough number.
- The DPO's name and contact information, or the details of another contact point.
- The likely consequences of the breach.
- The measures taken or proposed to address the breach, including mitigation where appropriate.

Approximate numbers are acceptable, and the words where possible matter. Article 33(4) allows information to be provided in phases without undue further delay where it is not possible to supply everything at once. A controller should not invent certainty to fill a form or delay a first notification because one field is open.

## When data subjects must be told

Article 34 uses a higher threshold than Article 33. The controller must tell the data subject about the breach without undue delay where it is likely to pose a high risk to people's rights and freedoms. The communication must describe the nature of the breach in clear and plain language and include at least the information and measures in Article 33(3)(b), (c) and (d).

Article 34(3) gives three grounds that remove the duty to communicate. First, the controller applied appropriate protection measures to the affected data, in particular measures that render it unintelligible to anyone not authorised to access it, such as encryption. Second, subsequent measures ensure that the high risk is no longer likely to materialise. Third, communication would involve disproportionate effort, in which case a public communication or similar measure must inform data subjects equally effectively. Article 34(4) lets the supervisory authority require communication or decide that a condition is met.

The encryption ground in Article 34(3)(a) is not a blanket exemption from Article 33. It can remove the duty to tell data subjects, but the controller still decides whether the breach is notifiable and records it. Ternfield's disk was not encrypted, so the exemption is unavailable.

## The breach register

Article 33(5) requires the controller to keep a record of every personal data breach, covering what happened, its effects and the remedial action taken. The documentation must enable the supervisory authority to verify compliance with Article 33. The word any is important. The register is not only for breaches that were notified. A lost encrypted device with no risk to individuals still belongs in the register, with the facts and the reason it was not notified.

A register entry contains the date and time of awareness, a description of the incident, the categories and approximate number of people affected, the risk assessment and its conclusion, the notification and communication decision with reasons, the remedial actions and the owner of follow-up actions. It also gives the DPO evidence for the accountability principle in Article 5(2).

## A decision table for the first hour

Use the thresholds in Articles 33 and 34 as separate questions. Notification to the authority turns on risk. Communication to data subjects turns on high risk. Recording applies to every breach.

| Situation | Notify supervisory authority? | Tell data subjects? | Record? |
|---|---|---|---|
| Encrypted laptop stolen, key not compromised | Usually no, if the data is unintelligible and no other facts create a risk | Usually no, if high risk is unlikely and encryption is effective | Yes |
| Unencrypted spreadsheet emailed to wrong external recipient | Yes, likely risk | Assess whether high risk | Yes |
| Ransomware locks a booking system holding health data | Yes | Likely yes, high risk to individuals | Yes |
| Single internal email sent to wrong colleague, no further disclosure | Assess; if unlikely risk, no notification | No | Yes |

The first hour also has a sequence that keeps the decision defensible:

1. Contain the incident and preserve evidence.
2. Record when the organisation became aware and who knew what.
3. Assess the risk to individuals, including confidentiality, integrity and availability.
4. Notify the supervisory authority if required, with reasons for any delay.
5. Assess and, where required, communicate to data subjects in plain language.
6. Open the register entry and assign follow-up actions.

## Detection, security and the link back to Article 32

Breach handling depends on controls built earlier. Article 32(1)(b) and (d) require ongoing confidentiality, integrity, availability and resilience, and regular testing of the effectiveness of measures. Recital 87 adds that organisations should have measures to establish immediately whether a breach has taken place and to inform the supervisory authority and the data subject promptly. Logging, alerting, a clear reporting route and staff awareness turn a silent incident into a measured response.

Confidentiality, integrity and availability each need their own controls and failure scenarios. A controller that planned only for outsider attacks will be slow when a laptop is lost or a script overwrites a table.

:::predict A payroll vendor reports on Friday at 16:00 that a misconfiguration exposed payslips for two hours. The controller's payroll manager reads the notice on Monday at 09:00. The exposure is likely to result in a risk to employees. Can the controller wait until Thursday afternoon to assess?

No. The controller became aware on Monday at 09:00, so the 72-hour period runs from that point and expires on Thursday at 09:00. It should assess the risk without delay and, if the risk is confirmed, notify the supervisory authority without undue delay and where feasible within 72 hours of awareness, explaining any delay. It can use phased information under Article 33(4) if facts are still missing.

:::

:::exam-lens Separating risk, high risk and the record

Apply three separate tests: notify the authority unless risk is unlikely, communicate with people where high risk is likely, and document every personal data breach. Separate the three thresholds. Article 33 notification applies unless the breach is unlikely to result in a risk. Article 34 communication applies when the breach is likely to result in a high risk. Article 33(5) documentation applies to any personal data breach. Common confusions include sending the 72-hour deadline to data subjects, expecting a processor to notify the authority, treating the encryption exemption in Article 34(3)(a) as a reason to skip the authority assessment, and assuming a non-notifiable incident needs no record.

:::

## Returning to Ternfield

Ternfield records awareness on Tuesday afternoon, treats the safeguarding note as a high risk to one resident and a risk to the wider group, and notifies the supervisory authority on Wednesday morning with the facts then available. It tells the 84 residents in plain language what was on the laptop, what the risk is and what they can do, and updates the register with the encryption gap and the remediation plan. The sequence took less than 48 hours because the roles and thresholds had been agreed in advance.
