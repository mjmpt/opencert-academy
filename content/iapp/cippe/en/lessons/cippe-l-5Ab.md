---
id: cippe-l-5Ab
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5A]
title: "Workplace monitoring and data loss prevention"
summary: "Shows how to separate security monitoring from workplace surveillance, apply the GDPR proportionality test and the ePrivacy confidentiality rules, and document a monitoring assessment before a tool goes live."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processed lawfully, fairly and in a transparent manner", "adequate, relevant and limited to what is necessary", "a data protection impact assessment"]
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/2009-12-19/eng
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["confidentiality of the communications", "the gaining of access to information already stored", "traffic data"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["implement appropriate technical and organisational measures to ensure a level of security", "technical measures", "organisational measures"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Halden Manufacturing DLP pilot

Halden Manufacturing runs three plants and a shared service centre. After a near miss where a design file was copied to a personal USB drive, the security team proposes a data loss prevention tool that scans every email attachment, logs every file copy and captures screenshots when a keyword appears. The tool would run on office laptops and shop floor terminals. The works council has asked for the purpose, the legal basis, who reads the alerts and how long screenshots are kept. The pilot is due to start in four weeks.

:::

## What monitoring is for, and what it must not become

Security monitoring exists to detect a defined risk: data leaving the network, malware, unauthorised access, misuse of privileged accounts or theft of designs and customer lists. A data loss prevention tool can serve that purpose well when its rules match the risk and its output goes to a named investigator. The same tool becomes surveillance when it records everything, keeps content indefinitely and feeds performance reviews.

Article 5 requires lawful, fair and transparent processing. Specify a legitimate purpose, keep records accurate, limit collection and retention, and protect the data. A hidden change in what the tool records can undermine both fairness and transparency.

Function creep is the practical risk. A rule built to catch a leaked price list starts flagging union newsletters. A screenshot captured on a fraud alert ends up in a disciplinary file about attendance. The organisation should write down the permitted uses of monitoring data and make a second use require a fresh assessment, not a quiet change to the tool configuration.

## Legal bases for monitoring

Can staff refuse without losing access to the equipment they need for work? If the answer is no, the signature on the laptop receipt cannot demonstrate free consent to monitoring under Articles 4(11) and 7.

For a private employer, legitimate interests under Article 6(1)(f) is the usual basis. It needs a documented assessment. The interest must be real and lawful, such as protecting intellectual property or preventing fraud. The processing must be necessary, which means a less intrusive control will not do the job. The balancing step must weigh the employee's reasonable expectations, the sensitivity of the data, the scope and duration of monitoring, and the consequences for the employee.

Legal obligation under Article 6(1)(c) can cover logging required by sector rules, such as records that a regulated firm must keep or safety checks required in a plant. Identify the specific law and the record it demands. Contract under Article 6(1)(b) rarely fits monitoring, because watching an employee is not necessary to perform the employment contract. Public sector employers may rely on public task under Article 6(1)(e) where the law provides for it.

A screenshot can reveal a medical appointment or trade union membership. Collection itself is processing. Exclude such content unless the employer has both an Article 6 basis and an applicable Article 9 condition before collection.

## Proportionality in practice: designing the control

Proportionality is a design decision, not a paragraph written after the tool is configured. The table compares common controls and the questions to ask before switching them on.

| Control | Security purpose | Data captured | Proportionality question |
|---|---|---|---|
| Email attachment scanning | Stop data leaving by mail | Sender, recipient, file name, rule match | Can the tool act on metadata first and open content only on a confirmed alert? |
| USB port blocking | Prevent copying to removable media | Device identifier, file name, time | Are approved exceptions available for legitimate work? |
| Web filtering | Block malware and illegal content | URL, user, time | Is the organisation blocking categories or logging every page visited? |
| Screen capture on alert | Investigate a high-risk action | Screenshot of the active window | Is capture triggered by a narrow rule rather than continuous recording? |
| Badge and door logs | Physical security | Badge number, door, time | Is the log reviewed in aggregate except during an investigation? |
| Productivity dashboard | Measure output | App usage, idle time, keystrokes | Is the tool necessary for the job, or is it performance surveillance? |

The least intrusive option that meets the risk is the one to choose. Blocking a file transfer is less intrusive than recording every screen. Recording metadata is less intrusive than reading message content. Aggregating alerts by team is less intrusive than ranking individuals. Targeted investigation after a specific suspicion is less intrusive than continuous monitoring of everyone.

Access design matters as much as data collection. Name the investigators, limit the queue to them, require a second reviewer before content is opened, log every access to a screenshot or message, and keep monitoring data out of the general HR file. Retention should be short and tied to the purpose: enough time to investigate an alert and close a case, then deletion. A default of thirty days is a policy choice, not a legal rule; the reason for the period belongs in the assessment.

## The ePrivacy layer for communications

The ePrivacy Directive adds a separate rule for communications. Article 5 requires Member States to ensure that communications and related traffic data on public communications networks and publicly available electronic communications services stay confidential. It prohibits listening, tapping, storage or other interception or surveillance of communications and related traffic data by anyone other than the users, without the users' consent, except where legally authorised in accordance with Article 15(1).

Check whether the employer provides a publicly available service, how national law protects workplace communications and which sector rules apply. Owning the mail server does not by itself authorise reading mailboxes.

Article 5(3) of the directive covers storing information or gaining access to information stored in terminal equipment, such as a laptop, phone or shop floor terminal. A device management agent, a browser extension or a local cache can fall within that rule. Storage or access is allowed only after the user has given consent and received clear and comprehensive information about the purposes, except where it is solely for transmitting a communication or strictly necessary for a service explicitly requested by the user. Deploying an agent on employee devices therefore needs both a GDPR basis and a check of the terminal equipment rule.

Article 15(1) allows Member States to adopt legislative measures that restrict the scope of the confidentiality rule when the restriction is necessary, appropriate and proportionate in a democratic society to safeguard national security, defence, public security, or the prevention, investigation, detection and prosecution of criminal offences. National law varies. For an employer, the practical question is whether national employment or communications law permits the specific monitoring, and what consultation or approval it requires.

## Telling employees what happens

Under Articles 12 and 13, explain in clear language what is monitored, by whom, why, on what basis and for how long. Include recipients, rights and any applicable information about automated decisions under Article 22. For data from other sources, check Article 14, including data categories and origin.

A workable notice answers concrete questions. Is email content read, or only attachments that trigger a rule? Does the tool record every website, or only blocked categories? Can a manager see an individual's alert history? What happens if an alert is a false positive? Who decides whether an alert goes to HR? Employees should also know how to ask for access to their data and how to complain.

Timing matters. Publish the notice before the pilot starts, brief team leads, and provide a short summary alongside the full policy. Update the notice when a rule changes or a new tool is added. If a works council or employee representative body has a right to information or consultation under national law or a collective agreement, involve it early, share the assessment and record the questions and answers.

Third parties appear in monitoring data too. A scanned email may contain a customer's bank details or a candidate's health information. A call recording captures both sides of the conversation. The notice for customers and partners may need updating when call recording or email scanning begins, and the retention period for those records should cover both GDPR and sector rules.

## Assessing monitoring before go-live

A data protection impact assessment is the right vehicle for a new monitoring system. Article 35(1) applies when a processing operation, especially one that relies on new technology, is likely to create a high risk for the rights and freedoms of individuals. Systematic monitoring of employees can meet that threshold, and Article 35(3) lists specific cases such as large-scale processing of special categories and systematic monitoring, on a large scale, of an area accessible to the public. Even where a listed case does not fit, the general high-risk test should be documented.

The assessment should cover the following sequence:

1. Describe the monitoring operation: the tool, the rules, the data captured, the devices and the people affected.
2. State the security risk and the purpose, including what would happen without the control.
3. Map the data flow: where data is collected, stored, reviewed, shared with a vendor and deleted.
4. Identify the legal basis and any ePrivacy or national employment law condition.
5. Test necessity and proportionality: list the less intrusive alternatives considered and why they were rejected.
6. Assess risks to employees and third parties, including special category exposure, false positives and function creep.
7. Define safeguards: access roles, review, retention, transparency, training and a complaint route.
8. Record the decision, the approver, the consultation outcome and a review date.

Seek the advice of the DPO if one has been designated. If a high risk remains despite the planned measures, consult the supervisory authority under Article 36 before starting the processing.

## Handling alerts and investigations

The investigation process is where a proportionate tool can still become disproportionate. Triage alerts by rule severity. A confirmed high-risk transfer gets a named investigator; a low-confidence keyword match gets checked and closed. Do not let investigators browse the queue out of curiosity. Log who opened which alert, when and why.

Keep the security investigation separate from any HR or disciplinary process. The security team establishes what happened; HR decides on employment consequences under its own policy and national law. If evidence is preserved, record the reason, the period and the approver, and delete it when the case closes. Do not reuse DLP data for performance management or attendance monitoring without a new assessment.

Technical and organisational measures apply to the monitoring system itself. The EDPB small business guide asks controllers and processors to put in place suitable technical and organisational measures that achieve an appropriate level of security, adapted to the context. For a DLP platform that means encrypted storage, role-based access, audit trails, secure vendor support and a contract with the provider as processor under Article 28. If the vendor hosts or supports the tool outside the EEA, check the transfer route before the pilot.

Finally, review the monitoring every year. Look at the rules that fired, the false positive rate, the data retained, the access log and any complaints. Remove rules that no longer serve the purpose. A monitoring system that is never reviewed tends to grow.

:::exam-lens Separating security monitoring from surveillance

Halden should first test whether blocking unapproved USB devices stops the identified leak. Use a dummy design file. Verify that copying fails, an authorised investigator receives only the necessary metadata and no screenshot is stored. If that works, the USB incident alone does not justify scanning everyone’s mail or taking screenshots.

:::

:::predict A security team wants to record every employee's screen continuously so that it can review any incident after the fact. The stated purpose is data loss prevention. Is the control proportionate?

No. Continuous screen recording captures far more than the risk requires, including personal messages, health information and unrelated work. A proportionate design blocks or flags specific high-risk actions, keeps metadata where possible, reviews content only on a confirmed alert and limits access to named investigators. The team should record why less intrusive options were rejected and set a short retention period for any captured content.

:::
