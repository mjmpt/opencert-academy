---
id: cippe-l-2A
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2A]
title: "Personal data, sensitive data and special categories"
summary: "Defines personal data and identifiability under Article 4, separates anonymous from pseudonymised data, and explains the special categories in Article 9 and criminal offence data in Article 10."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["this regulation applies to the processing of personal data wholly or partly by automated means", "processing of personal data revealing racial or ethnic origin"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["special categories of personal data", "explicit consent"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/principles-gdpr_en
    title: "Principles of personal data processing under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["data minimisation", "lawfulness, fairness and transparency"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["processing of sensitive personal data", "consent must be free, specific, informed and unambiguous"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Helio Retail loyalty data review

Helio Retail runs a loyalty programme across 40 stores and an online shop. During a vendor review, the privacy team receives a marketing export that replaces each customer's email address with a keyed hash, keeps the loyalty card number, and adds a column noting whether the customer requested a gluten-free birthday cake. The CRM owner argues the export is anonymous because the email addresses are gone. The store operations manager asks whether a separate list of employees who joined the company flu vaccination clinic is ordinary HR data. Both answers depend on what counts as personal data, what counts as special category data, and where criminal offence data sits.

:::

## The Article 4 starting point: data that relates to a person

The GDPR applies to personal data. Article 4(1) defines it as information that relates to an identified or identifiable natural person, the data subject. A name is obvious, but a loyalty card number, device identifier, IP address or location history can also point to one person. The definition also covers factors specific to a person's physical, genetic, mental, economic, cultural or social identity, so a postcode, job title and purchase history can identify someone when no name appears.

The question is whether a person can be identified, directly or indirectly. A named CRM record is direct. Meter readings that can be linked to a household and the people living there are indirect.

Recital 26 adds the practical test: account must consider every means reasonably likely to be used, by the controller or another person, to identify the person directly or indirectly. That looks at objective factors such as cost, time and available technology. Identifiability is contextual. A dataset that is hard to re-identify today may not stay that way after a new data source appears.

## Anonymous data, pseudonymised data and the space between

The GDPR does not apply to anonymous information: information that does not relate to an identified or identifiable person, or personal data rendered anonymous so that the person is no longer identifiable. True anonymisation is a high bar.

Pseudonymisation is different. Article 4(5) describes it as processing that makes personal data no longer attributable to a specific data subject without additional information, where that additional information is kept separately and protected by technical and organisational measures. Pseudonymised data is still personal data. Recital 26 treats data that can be attributed to a person using additional information as information about an identifiable person.

| Dataset | Still personal data? | Why | Treatment |
|---|---|---|---|
| Customer name, address and order history | Yes | Direct identification | Full GDPR obligations |
| Loyalty ID plus keyed email hash, key held separately | Yes | The key allows re-identification | Pseudonymised, GDPR applies |
| Aggregated store totals, small cells suppressed | No, if genuinely anonymous | No person can be singled out | Outside GDPR scope, review the method |

Helio's export sits in the second row. Removing the email address changes the risk profile, not the legal status of the file while the key exists and the loyalty number points to an account.

## Special categories under Article 9

Article 9(1) prohibits processing special categories of personal data unless a condition in Article 9(2) applies. The list is fixed. It covers information that reveals racial or ethnic origin, religious or philosophical beliefs, political opinions, and trade union membership. It also covers genetic data, biometric data used for unique identification, data concerning health, and data about a person's sex life or sexual orientation. The EDPB guide for small business calls these special categories sensitive data and treats the rule as a prohibition, not a free choice.

The category depends on what the data reveals, not on why it was collected. A meal preference recorded as "no pork" in a canteen system can reveal religious belief. A sickness absence note reveals health. A photograph is not biometric data by itself; it becomes biometric data under Article 4(14) when specific technical processing allows or confirms unique identification, such as a facial recognition template. Data concerning health under Article 4(15) covers physical or mental health, including care, when it reveals health status.

Article 9(2) lists the conditions that lift the prohibition:

1. Explicit consent for specified purposes, unless law blocks that route.
2. Employment or social protection obligations under law or a collective agreement with safeguards.
3. Vital interests where the person cannot consent.
4. Legitimate activities of a body that is not for profit and pursues a political, philosophical, religious or trade union aim, for members and regular contacts.
5. Data manifestly made public by the data subject.
6. Legal claims or court proceedings.
7. Substantial public interest based on law with safeguards.
8. Occupational medicine, diagnosis, care or health system management, under law or a health professional contract with professional secrecy.
9. Public health interest based on law with safeguards.
10. Archiving, research or statistics under Article 89(1) with safeguards.

Several conditions depend on law, and Article 9(4) lets Member States add conditions for genetic, biometric and health data. The same processing can be permitted in one country and restricted in another, so check national law.

## Criminal convictions and offences: Article 10

Article 10 covers personal data about criminal convictions and offences, or related security measures. It does not create a general prohibition with a list of exceptions in the way Article 9 does. Instead, it controls the channel. Processing based on Article 6(1) may take place only under the control of official authority, or when Union or Member State law authorises it and provides suitable safeguards for the rights and freedoms of data subjects. A comprehensive register of criminal convictions may be kept only under the control of official authority.

For an employer or a retailer, this is a narrow door. Asking a job applicant to obtain a police certificate and hand over the result is not automatically lawful. A vetting process needs a legal basis in Member State law and appropriate safeguards, and the employer should collect only what the role requires.

## A worked decision sequence for Helio

Use the questions in order.

1. Can a person be identified using means reasonably likely to be used? If no, the GDPR does not apply. Document the test and review it when data or technology changes.
2. Is the data pseudonymised rather than anonymous? If yes, it stays in scope and the key becomes a security control.
3. Does the data reveal a special category in Article 9(1)? If yes, identify an Article 6 lawful basis and an Article 9(2) condition, and check national law.
4. Is the data about criminal convictions or offences under Article 10? If yes, confirm the official authority route or the law that authorises it with safeguards.
5. Apply the principles: purpose limitation, data minimisation, accuracy, storage limitation and security. For the Helio export, the cake note may reveal a health concern and is special-category health data if it reveals the person’s health status; the loyalty number keeps the file personal, and the vaccination list needs an Article 9(2) condition such as occupational medicine or, where national law allows, employment-law safeguards.

The cake column shows data minimisation in practice. A flag that says "birthday cake requested" is enough; a note that says "gluten-free" reveals a health concern and pulls the export into Article 9.

:::warning Hashing is not anonymisation

A hash or token replaces a direct identifier with a value. If the organisation keeps a key, a lookup table or another dataset that can match the token to a person, the data is pseudonymised and remains personal data. Treat the key as a separate access-controlled asset with its own retention period. If the key is destroyed, reassess whether the remaining data can still be linked through combinations of attributes. Do not call a file anonymous in a contract, a privacy notice or a vendor questionnaire unless that reassessment is recorded.

:::

## Reading the boundaries correctly

| Question | Article 9 special category | Article 10 criminal offence data |
|---|---|---|
| Structure | Prohibition, then conditions in 9(2) | Channel control by official authority or authorising law |
| Examples | Health, biometric templates, religion, trade union membership | Convictions, offences, security measures |
| Extra step | Article 6 basis plus Article 9(2) condition, and check Article 9(4) law | Confirm authority or law with safeguards |
| Typical owner | HR, clinical teams, DPO | Security, HR, regulated functions |

The categories can overlap in one file. A security incident log may hold health details about an injured person and notes about a police report. Handle each element under its own rule.

:::exam-lens Separating scope, category and condition

This objective asks you to distinguish scope, category and condition. Scope: is the information personal data at all, or has it been anonymised? Category: is it ordinary personal data, special category data under Article 9, or criminal offence data under Article 10? Condition: which Article 6 basis and, where needed, which Article 9(2) condition applies? Common confusions include treating a hash as anonymous, treating any sensitive-sounding fact as a special category, forgetting that Article 9 is a prohibition rather than a menu, and assuming consent alone solves an Article 10 question. Use this order: decide whether the information is personal data, identify whether Article 9 or Article 10 applies, then select the relevant lawful basis and condition.

:::
