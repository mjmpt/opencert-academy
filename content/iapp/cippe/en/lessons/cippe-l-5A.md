---
id: cippe-l-5A
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5A]
title: "Employee data: lawful bases and personnel records"
summary: "Explains why employee consent is rarely free, maps HR purposes to Article 6 bases and Article 9(2)(b), and shows how to build a personnel records retention schedule that survives an audit."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processing is necessary for the performance of a contract", "processing is necessary for compliance with a legal obligation", "kept in a form which permits identification of data subjects for no longer than is necessary"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["for consent to be freely given", "special categories of personal data"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["consent must be free, specific, informed and unambiguous", "processing of sensitive personal data"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["implement appropriate technical and organisational measures to ensure a level of security", "data controllers and processors have to adapt these measures to the context"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Thornbury Care Group consent reset

Thornbury Care Group runs 14 residential care homes and employs 1,900 people. A new HR director proposes moving every employee processing activity onto consent: payroll, sickness records, rota planning, tax reporting and the annual engagement survey. At the same time, the HR team asks to keep every personnel file for 25 years because an old claim might surface one day. The DPO wants a lawful basis map and a retention schedule before the next works council meeting.

:::

## The imbalance that makes employee consent fragile

Employee consent looks attractive on a form and weakens under scrutiny. The Commission's guidance says that consent is not freely given where a clear imbalance exists between the individual and the organisation, and it names the employer and employee relationship as an example. The EDPB guide for small business goes further: in principle, employees cannot freely give consent to processing that their employer carries out, because they may feel unable to refuse a request from the person who sets their pay and rota.

Article 4(11) defines consent as a freely given, specific, informed and unambiguous choice, made by a statement or a clear affirmative action. Article 7 adds the practical conditions. The controller must be able to demonstrate that consent was given, withdrawal must be as easy as giving consent, and consent must be freely given. Article 7(4) asks whether a contract, including the provision of a service, makes its performance conditional on consent to processing that is not necessary for that contract. If an employee who refuses a consent form loses access to the rota app, the consent is not a real choice. If the employee withdraws later, the organisation must stop the processing unless another lawful basis covers it.

Consent can still work in a narrow band: a truly optional activity with no detriment, such as a team photo for an internal newsletter where refusal changes nothing. Even then, record why the choice is free and offer a route that does not depend on the form. Treat consent as the exception in HR, not the default.

## Mapping HR purposes to Article 6 bases

Most HR processing rests on contract, legal obligation or legitimate interests. The table below is the starting map for a lawful basis review. It is a template, not a substitute for checking the actual purpose and national law.

| HR activity | Usual basis | What to check |
|---|---|---|
| Payroll, pension enrolment, expense payment | Contract, Article 6(1)(b) | Processing is necessary to perform the employment contract and pay the employee correctly |
| Tax, social security and working time records | Legal obligation, Article 6(1)(c) | Identify the specific EU or national law and the record it requires |
| Rota planning and shift management | Contract or legitimate interests | Decide whether the processing is necessary for the contract or supports a balanced workforce |
| Security logs, access control and fraud checks | Legitimate interests, Article 6(1)(f) | Document the balancing test and the less intrusive options considered |
| Public sector employer duties | Public task, Article 6(1)(e) | Confirm the legal basis in Union or Member State law |
| Emergency first aid | Vital interests, Article 6(1)(d) | Reserve for a real risk to life or health where the person cannot consent |
| Optional newsletter photo or social event | Consent, Article 6(1)(a) | Confirm genuine free choice, no detriment and easy withdrawal |

The contract basis is narrower than many HR teams assume. The EDPB has published Guidelines 2/2019 on Article 6(1)(b) of the GDPR, and the test is objective necessity for performance of the contract with the employee. Paying salary is necessary. Running a discretionary engagement survey is not. Storing every identity document the employer finds useful is not.

Legitimate interests need a documented three-part assessment: the interest is real and lawful, the processing is necessary because a less intrusive route will not work, and the employee's rights do not override the employer's interest. The imbalance in the employment relationship makes the balancing step important. For example, blocking access to a payroll system after five failed login attempts is easier to justify than monitoring the content of every email.

## Special category data in the employment file

Sickness absence, disability adjustments, occupational health reports, trade union membership, religious holiday requests and equality monitoring can all reveal special categories under Article 9(1). The prohibition applies to processing that reveals the category, not only to a field labelled as sensitive. A free text note saying an employee missed a shift for chemotherapy is health data.

Article 9(2)(b) is the employment condition. It applies where processing is needed to carry out obligations and exercise specific rights of the controller or the employee in employment, social security or social protection law, and only when Union or Member State law, or a collective agreement under that law with appropriate safeguards, authorises it. The Commission's guidance describes the same route: a law of the EU or a Member State, or a collective agreement, obliges the organisation to process the data to meet employment, social security or social protection obligations and rights.

That condition is not automatic. It needs a law or collective agreement, and the organisation must be able to point to the provision that authorises the processing and the safeguards attached to it. Article 9(4) lets Member States add further conditions for genetic, biometric and health data, so a sickness record may face stricter national rules than the GDPR text alone suggests.

Article 88 gives Member States room to adopt more specific employment rules by law or collective agreement. Its list covers recruitment, performance of the employment contract, management and organisation of work, equality and diversity, health and safety, protection of the employer's or customer's property, employment rights and benefits, and termination. Article 88(2) requires those rules to include suitable and specific measures that protect human dignity, legitimate interests and fundamental rights, particularly as regards transparency, transfers within a group of undertakings and monitoring systems at the workplace. Check the national rules before designing a process that relies on employment law.

## Retention: the personnel file is a schedule, not an archive

Storage limitation in Article 5(1)(e) requires personal data to be kept in a form that allows data subjects to be identified only for as long as is necessary for the purposes for which the data is processed. The Commission's principles page puts the same point plainly: personal data should be kept only for the shortest period needed.

For HR records, the necessary period usually comes from two sources. First, national law sets minimum retention for tax, social security, working time, accident and pension records. Second, limitation periods for contract, discrimination and negligence claims set a business reason to keep evidence longer. The organisation should take the longer legal minimum where one applies, then delete or anonymise the rest at the earliest defensible point.

| Record | Retention trigger | Action |
|---|---|---|
| Payroll and tax records | End of the statutory period in applicable national law | Delete or anonymise after the period |
| Unsuccessful applicant CVs | End of the recruitment process plus a short internal period | Ask before keeping for future roles, delete on request |
| Sickness absence records | End of employment or the statutory period, whichever is later | Keep attendance summary, avoid full medical detail |
| Disciplinary and grievance files | Expiry of the internal policy period and claim limitation | Restrict access, review before deletion |
| Time and attendance detail | End of the statutory working time period | Aggregate for payroll, delete the detail |
| Exit interview and leaver file | A short period after employment ends | Retain only what law or a live claim requires |

The periods in the table are policy choices for the scenario, not a statement of law. National statutes set the floor. What matters is that each row has a named trigger, a documented reason and a deletion action. A file kept for 25 years because a claim might appear fails both the necessity test and the accountability principle.

## Handling employee data without creating new risk

Employee data is high volume, high sensitivity and concentrated in a few systems. Payroll holds bank details and tax identifiers. HR holds contracts, identity documents and health notes. Line managers hold performance comments and absence spreadsheets. The security duty in Article 32 calls for technical and organisational measures appropriate to the risk, and the EDPB guide for small business stresses that controllers and processors have to adapt those measures to the context, taking account of the state of the art and the risk to individuals.

In practice, that means role-based access with least privilege, separation of medical and occupational health records from the main HR file, encryption for payroll and identity data, logging of access to sensitive files, secure disposal of paper and devices, and a ban on copying HR exports into personal drives. A line manager should see the absence code needed for rota planning, not the diagnosis behind it.

Accuracy matters as much as security. Performance notes mix fact and opinion, and an outdated disciplinary note can follow an employee for years. Build a review step, allow employees to see and correct their record, and distinguish a record of a meeting from a finding of misconduct. Subject access requests from employees are common, so keep the record retrievable and respond within the statutory period.

Breach handling deserves a place in the HR plan. A payroll spreadsheet sent to the wrong distribution list can affect hundreds of staff. Article 33 requires the controller to notify the supervisory authority without undue delay and, where feasible, within 72 hours of becoming aware of the breach, unless the breach is unlikely to result in a risk. Article 34 requires communication to the affected employees without undue delay where the breach is likely to result in a high risk. Keep the contact tree and the decision log ready before an incident.

## A worked retention review for Thornbury

Thornbury's review can run as a short sequence. Work through it in order, because each step depends on the one before.

1. Inventory every HR system, spreadsheet and paper file, and link each one to a purpose in the record of processing activities.
2. Classify each field as ordinary personal data, special category data or criminal offence data, and note any field that reveals a category indirectly.
3. Assign an Article 6 basis to each purpose. Where a special category is involved, add the Article 9(2) condition and the law or collective agreement that authorises it.
4. Check Article 88 and national employment law for extra rules on monitoring, works council involvement or record keeping.
5. Set a retention trigger and period for each record type, starting from the statutory minimum and the limitation period for claims.
6. Configure role-based access so managers and payroll see only what their task requires.
7. Run deletion or anonymisation at the trigger, log the action, and review the schedule once a year or when the law changes.
8. Share the outcome with the works council and update the employee privacy notice.

For Thornbury, the consent reset is dropped. Payroll moves to contract, tax and social security reporting to legal obligation, rota planning to contract with a documented necessity test, and the engagement survey to legitimate interests with an anonymous response option. Sickness records rely on Article 9(2)(b) with the national law provision and collective agreement identified in the schedule. The 25-year archive is replaced by record-specific triggers, with a legal hold process for the rare claim that actually arrives.

:::exam-lens Choosing a basis for an HR purpose

This objective asks you to distinguish the employment relationship from an ordinary customer relationship and to choose a basis that fits the purpose. Common confusions are treating consent as the respectful default, treating contract as covering every HR activity, assuming Article 9(2)(b) applies without a law or collective agreement, and applying one retention period across every country. A scenario on this objective may ask for the first step, which is usually to name the purpose and classify the data before selecting a basis, then check national employment law and the collective agreement.

:::

:::warning Consent that looks voluntary on paper

A consent form signed during onboarding is weak evidence of free choice. If refusal would affect pay, rota, promotion or continued employment, the consent is not freely given. If the organisation later needs the data for another reason, it cannot simply point to the old form; it needs a valid basis for that processing. Review consent-based HR activities every year and move anything that depends on the employment relationship to the correct basis.

:::
