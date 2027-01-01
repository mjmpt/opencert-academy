---
id: cippe-l-3Bb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3B]
title: "Special category data and the Article 9 conditions"
summary: "Explains the Article 9(1) prohibition, the ten conditions in Article 9(2), how a condition sits on top of an Article 6 basis, and the separate rules for criminal conviction data in Article 10."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processing of personal data revealing racial or ethnic origin"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["special categories of personal data", "explicit consent"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["processing of sensitive personal data"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Bayside Dental Group staff and patient records

Bayside Dental Group runs six clinics. Its practice manager wants three changes. First, the group will record each patient's religious dietary needs for sedation planning. Second, it will ask staff to disclose trade union membership so that subscription fees can be deducted from payroll. Third, a marketing assistant proposes uploading the patient list to a social media platform to find lookalike audiences. The DPO is asked which of these need an extra legal condition, and whether the staff disclosure can rest on the employment contract alone.

:::

## A prohibition with a closed list of exceptions

Article 9(1) starts from a prohibition. Processing personal data that reveals a person's racial or ethnic background, political views, religious or philosophical beliefs, or trade union membership is prohibited, along with genetic data, biometric data used to identify a person uniquely, health data and data about sex life or sexual orientation. Article 9(2) then lists the conditions that lift the prohibition. There is no general balancing test like the one for legitimate interests.

The EDPB guide for small business calls these categories sensitive data and describes the rule in the same way: processing is generally prohibited except in specific cases. The list of categories is fixed. A category is not limited to data collected for a sensitive purpose. A canteen order that records no pork can reveal religious belief. A sick note reveals health. A photograph of a face becomes biometric data only when it is processed with specific technical means to identify a person uniquely.

## The ten conditions in Article 9(2)

1. Explicit consent to the processing for one or more specified purposes, unless EU or Member State law says the prohibition cannot be lifted by the person.
2. Employment, social security and social protection obligations or rights, where authorised by EU or Member State law or a collective agreement with appropriate safeguards.
3. Vital interests of the person or another person where the person is physically or legally unable to consent.
4. Legitimate activities of a foundation, association or comparable not-for-profit body that pursues a political, philosophical, religious or trade union aim, for members, former members and regular contacts, provided the body does not disclose the data outside itself without the consent of the people concerned.
5. Data the person has manifestly made public.
6. The establishment, exercise or defence of legal claims, or court proceedings.
7. Substantial public interest based on EU or Member State law, proportionate and with specific safeguards.
8. Preventive or occupational medicine, assessment of working capacity, medical diagnosis, health or social care and treatment, or management of health systems, under law or a contract with a health professional and with the safeguards in Article 9(3).
9. Public interest in public health, based on law with specific safeguards, including professional secrecy.
10. Archiving in the public interest, scientific or historical research, or statistics under Article 89(1) and based on law.

Several conditions depend on law, and the Commission's guidance notes that national law may add further conditions for genetic data, biometric data and health data. The same processing can be permitted in one country and restricted in another.

## Two steps, not one

A common mistake is to look for an Article 9 condition and forget Article 6. The two questions are separate. The controller needs a lawful basis in Article 6(1) for the processing as a whole, and an Article 9(2) condition for the special category element. The EDPB guide sets this out as a checklist: identify the Article 6 basis, then identify the additional Article 9 condition, then assess the risks and safeguards.

| Processing | Article 6 basis | Article 9 condition |
|---|---|---|
| Dental clinic records patient treatment | Contract, legal obligation or public task as supported by the facts and applicable law | Article 9(2)(h), health care and treatment |
| Employer deducts union subscriptions at the employee's written request | Contract or legal obligation, depending on the scheme | Article 9(2)(b) only if authorised by law or collective agreement with appropriate safeguards; otherwise assess another Article 9(2) condition. Explicit consent is possible only if it can be freely given |
| Clinic emails health screening reminders to patients | Public task or legitimate interests, depending on the clinic | Article 9(2)(h) or (i), with the applicable law |
| Research project uses anonymised clinic totals | Not personal data if truly anonymous | None needed; recheck identifiability |

The table shows why the answer to the practice manager is not one condition for the group. Each processing operation has its own pair.

## Explicit consent is not ordinary consent

Article 9(2)(a) requires explicit consent. The Commission's guidance notes that this route is not available where EU or national law rules it out in a particular case. Explicit means the person must give a clear and specific indication of agreement to the processing of the special category data, rather than merely ticking a general box.

The rest of the consent rules still apply. Consent must be free, specific, informed and unambiguous, and it must be possible to withdraw it. The Commission's guidance warns against tied consent: a movie service that asks for data about sexual orientation or ethnic origin alongside the data needed for the contract is not obtaining free consent, because customers may believe they must agree to get the service.

For Bayside, asking patients to consent to recording religious dietary needs for sedation planning is possible, but the clinic should first ask whether the sedation plan needs the religious detail at all. If the detail is genuinely necessary for care, Article 9(2)(h) may be available subject to the Article 9(3) safeguard; explicit consent under Article 9(2)(a) is the other route. If care is conditional on consent to processing that is not necessary for care, consent may not be freely given. If the religious detail is necessary to provide care, assess Article 9(2)(h) and Article 9(3).

## Employment, health and research conditions

Article 9(2)(b) is the employment condition. It requires processing needed to carry out obligations and exercise rights under employment, social security and social protection law, and it must be authorised by EU or Member State law or by a collective agreement with appropriate safeguards. The condition is narrow: it covers what the law or agreement requires, not everything an employer finds useful.

The Commission's guidance gives social security payments as an example, where an employer passes employee data to the authorities. The EDPB guide gives the example of determining entitlement to social security benefits or employment stipends. A staff survey about religion or trade union activity does not fit the condition just because the respondents are employees.

Health processing fits Article 9(2)(h) when it is provided for medical purposes or the management of health care, on the basis of law or a contract with a health professional. Article 9(3) adds that the condition applies only when a professional bound by a legal duty of professional secrecy carries out the processing or is responsible for it. Article 9(2)(i) covers public health on the basis of law, such as protecting against serious cross-border health threats. Article 9(2)(j) covers archiving, research and statistics under Article 89(1), again with a legal basis.

## Manifestly public data and legal claims

Article 9(2)(e) covers data that the data subject has manifestly made public. It is narrower than it sounds. A person who posts a comment about political views in a public forum may have made that view public. A person who shares health details in a closed support group has not. The condition does not create a free licence to scrape and reuse everything visible on the internet.

Article 9(2)(f) covers processing needed to establish, exercise or defend legal claims, or when courts act in their judicial capacity. An employer responding to a discrimination claim may need to process health or trade union data to answer it. The condition applies to the claim, not to general HR record keeping.

## Article 10: criminal conviction data sits apart

Article 10 sits outside Article 9. It covers personal data about criminal convictions and offences, and related security measures. Processing based on Article 6(1) is allowed only under the control of official authority, or where a Union or Member State law authorises it and sets suitable safeguards protecting data subjects' rights and freedoms. Only an official authority may keep a comprehensive register of criminal convictions.

For a private employer, this means a criminal record check needs a legal route in Member State law, not just the candidate's agreement. Asking every applicant to supply a police certificate and storing the results is not automatically lawful. The role may justify a check, but the law must authorise it and the employer must collect only what the role requires.

## Returning to the Bayside request

The religious dietary note reveals religious belief, an Article 9(1) category in its own right. Collecting it for sedation planning does not make it health data; the category depends on what the information reveals, not on the purpose of collection. The clinic can rely on Article 6(1) through the health care contract or public task, but it needs an Article 9(2) condition for the religious belief element. Explicit consent under Article 9(2)(a) is one route. Article 9(2)(h) can cover the processing only where the religious detail is genuinely necessary for health care and the Article 9(3) safeguard applies; the clinic should first ask whether the sedation plan needs the religious detail at all.

The trade union deduction needs care. If national law or a collective agreement authorises the deduction and sets safeguards, Article 9(2)(b) may apply. If it does not, the group needs explicit consent, and it should ask whether the deduction scheme can be run without storing membership status in a general HR table.

The lookalike audience upload fails. The patient list may reveal health data; the clinic must assess what the list and its context disclose. Uploading it to a social media platform for marketing is a new purpose, a transfer to a third party, and a special category use if the data reveal health status. No non-consent condition in Article 9 supports that marketing use. Article 9(2)(a) may apply only if the person gives explicit, specific and freely given consent. The assistant should use aggregated, non-identifying counts if the goal is only to understand demand.

:::warning Special category data hides in ordinary fields

The label on a field rarely decides the category. A meal preference, a leave reason, a photo, a name with a title, a bank transaction to a religious organisation and a calendar entry for a union meeting can all reveal a special category. Before adding a field to a form, ask what a person could infer from it in combination with the rest of the record. If the answer is a category in Article 9(1), the field needs an Article 9 condition, not just a lawful basis.

:::

:::exam-lens Testing the condition, not the label

This objective asks you to identify the Article 9 category, select a condition that fits the facts, and check whether the condition needs a supporting law. Common confusions include treating Article 9 as a balancing test, using ordinary consent where explicit consent is required, assuming employment automatically gives an Article 9(2)(b) route, treating data posted online as manifestly public, and forgetting Article 10 for criminal conviction data. Work from the facts to the category, then the Article 6 basis, then the Article 9 condition, then the national law that the condition depends on.

:::
