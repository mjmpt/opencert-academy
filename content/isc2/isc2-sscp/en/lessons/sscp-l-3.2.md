---
id: sscp-l-3.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-3.2]
lang: en
title: "Legal and regulatory duties, privacy and jurisdiction"
summary: "Laws and regulations set duties that contracts and policies must then implement. Personal data needs a lawful basis, purpose limits, accuracy and protected handling. Jurisdiction decides which laws apply to data, devices and people in each place. Retention, breach notification and evidence duties continue after an incident ends. Legal advice owns interpretation, while practitioners implement and evidence controls."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/projects/cybersecurity-framework
    title: "NIST Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["Cybersecurity Framework"]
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
A retailer with web servers in one country, support staff in a second and customers across several others receives a regulator request about a marketing list held longer than its stated purpose. The marketing team argues another country law permits the storage, while the privacy notice promises deletion after one year. The practitioner must explain which duties apply, what evidence to produce and why a local habit cannot override a stated lawful basis. This lesson covers the legal landscape practitioners meet daily, in plain operational terms.
:::

## What you need to know

### Sources of duty practitioners must respect

Legal and regulatory duties arrive from several sources that stack together. Statute law sets crimes and penalties, such as unauthorised access offences and computer misuse rules. Data protection law governs personal information, granting people rights and imposing controller duties. Sector regulation adds rules for finance, health, payments and critical services, often with breach notification clocks. Contractual duties bind the organisation to clients and processors through service terms and data agreements. Internal policy translates those external duties into settings, procedures and training. A practitioner does not need to be a lawyer, and must not pose as one. The duty is to recognise legal triggers, implement technical and procedural controls that counsel specifies, preserve evidence, and escalate interpretation questions. Exam stems test that boundary. Answers that invent legal conclusions, ignore a notification clock or let a manager override statute fail. Answers that apply the control, record the facts and seek authorised legal advice pass.

### Personal data principles in practice

Personal data rules share common principles across jurisdictions. Collect only data needed for a stated purpose, keep it accurate, retain it no longer than necessary, and protect it with appropriate security. A lawful basis must exist for processing, such as consent, contract performance, legal obligation or legitimate interests balanced against individual rights. People gain rights to access their data, correct errors, request deletion in defined circumstances and object to some processing. Marketing lists illustrate purpose limits vividly: addresses gathered for delivery cannot silently become advertising audiences or be sold onward. Processor contracts bind suppliers handling data for the controller, covering confidentiality, security measures, sub processor changes and return or deletion at contract end. Breach duties add clocks, often requiring regulator notification within seventy two hours under European rules when risk threshold is met, plus communication to affected people for high risk cases. Practitioners implement minimisation, encryption, access limits, retention jobs and breach playbooks, then evidence them. The exam expects operational translation, not memorised statute numbers beyond well known duties.

### Jurisdiction and cross border data

Jurisdiction asks which laws apply where data, systems and people sit. A company may host in one country, employ administrators in a second, and serve customers in many, triggering overlapping duties and occasional conflicts. Data transfer rules restrict sending personal data to places without adequate protection, requiring safeguards such as approved contract clauses or binding internal rules. Lawful access requests from authorities vary by country, and a request valid in one place may be unlawful to obey from another location, which is why escalation to counsel matters before disclosure. Evidence handling also crosses borders during investigations spanning servers in several places. Preservation requests, warrants and regulator powers differ, so chain of custody notes should record where each item was held and under whose authority it moved. Exam stems signal jurisdiction issues with staff, servers or customers in different countries and with rules quoted from the wrong place. Choose the answer that applies the law of the relevant location, protects data in transit and at rest, and escalates conflicts rather than improvising.

### Retention, notification and accountability evidence

Legal duties continue after prevention succeeds. Retention schedules state how long each record class is kept and then deleted or archived, balancing limitation periods and audit needs against minimisation. Litigation holds suspend deletion when legal action is reasonably anticipated, a decision owned by counsel, not by storage convenience. Breach playbooks assign who decides notification, who informs the regulator, who contacts affected people and who preserves logs before rotation erases them. Accountability means evidence: data maps showing where personal data lives, records of processing, impact assessments for risky processing, processor agreements, training logs and control test results. Auditors and regulators ask for proof that duties operate, not intentions. Practitioners should keep registers current when systems change and treat legal holds as access controlled exceptions to retention jobs. In exam stems, prefer answers that preserve evidence, meet notification clocks through authorised roles, and delete on schedule when no hold applies. Ignoring retention to be safe creates the violation the schedule exists to prevent.

## How it works in practice

The retailer responds to the regulator request with a data map extract and corrective actions. The extract below shows the duties applied to the marketing list.

```text
Data map extract, marketing list
Purpose stated to customers: delivery updates and offers for one year from signup
Lawful basis recorded: consent, withdrawable through account settings
Locations: web server country A, support access country B, customers in several countries
Issues found and actions:
  List held 26 months, beyond stated one year purpose
  Deletion job created, old exports deleted with log entry
  Transfers to support staff limited to masked addresses by default
  Privacy notice and retention schedule aligned, review date set
Breach readiness:
  Notification owner named, regulator clock starts at awareness of qualifying breach
  Logs for the list system preserved 13 months under legal advice
```

The response separates three questions practitioners often merge. Which duty applies, what technical control implements it, and what evidence proves operation. Deleting the overheld list satisfies minimisation, while masked support access reduces exposure across jurisdictions. Aligning the notice with the schedule prevents the next promise gap. Notice also the restraint: log retention was set under legal advice, acknowledging that evidence duties and minimisation must be balanced by counsel. For the exam, translate every legal stem into basis, purpose, retention, transfer safeguards, notification clocks and evidence. When interpretation is disputed across borders, escalate. Practitioners implement and preserve, lawyers interpret.

### Comparison

| Duty | Operational control | Failure symptom |
| --- | --- | --- |
| Lawful basis and purpose | Consent records and purpose stated at collection | Delivery addresses reused for unrelated marketing |
| Minimisation and retention | Retention schedule with deletion jobs and logs | Marketing list kept years beyond the stated period |
| Cross border transfer | Approved safeguards and masked access by default | Support access abroad with full unmasked data |
| Breach notification | Playbook with named owner and regulator clock | Discovery discussed for weeks with no notification |
| Accountability evidence | Data maps, agreements and test results filed | Policy statements with no proof of operation |

Legal stems reward operational translation: basis, purpose, retention, transfer safeguards, notification roles and evidence. Interpretation disputes belong to counsel.

:::predict A support team requests a complete customer export to diagnose one record. The destination is a different jurisdiction and the approved support procedure permits masked samples. What should happen first?
Use the approved minimum sample if it can reproduce the issue. Escalate any proposed broader transfer for privacy and legal review before releasing data. The ticket establishes a support need without determining the authority to transfer every record.
:::

:::warning Common pitfalls
- Acting as legal adviser in the ticket instead of implementing controls and escalating interpretation.
- Reusing personal data for a new purpose without a fresh lawful basis assessment.
- Keeping data indefinitely out of caution while retention duties require deletion.
- Exporting data across borders without transfer safeguards or masked access design.
- Missing notification clocks because nobody owns breach decisions in the playbook.
:::

:::exam-lens Exam focus
- Recognise statute, regulation, contract and policy duties and their stacking effect.
- Apply lawful basis, purpose limitation, minimisation and retention to personal data.
- Assess jurisdiction for hosting, staff access, customers and evidence movement.
- Prepare breach notification roles, clocks and evidence preservation in advance.
- Produce accountability evidence through registers, agreements and control tests.
:::

## Summary

- Laws and regulations set duties that contracts and policies must then implement.
- Personal data needs a lawful basis, purpose limits, accuracy and protected handling.
- Jurisdiction decides which laws apply to data, devices and people in each place.
- Retention, breach notification and evidence duties continue after an incident ends.
- Legal advice owns interpretation, while practitioners implement and evidence controls.
