---
id: cippe-l-1Cc
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-1C]
title: "The GDPR's design: principles, structure and goals"
summary: "Reads the GDPR as a system: the Article 5 principles, the chapter structure, the connection between principles, lawful bases, rights and accountability, and the goals of harmonisation and stronger rights."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["this regulation lays down rules relating to the protection of natural persons", "processed lawfully, fairly and in a transparent manner"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/data-protection-eu_en
    title: "Legal framework of EU data protection, European Commission"
    checked: 2027-01-01
    expect: ["the regulation entered into force on 24 may 2016 and applies since 25 may 2018", "a single law significantly reduces the fragmentation in different national systems"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/principles-gdpr_en
    title: "Principles of personal data processing under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["lawfulness, fairness and transparency", "accountability"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Orchard Energy board briefing

Orchard Energy installs smart meters in 400,000 homes. After a supervisory authority visit, the new data protection officer is asked to explain the GDPR to the executive team in one hour. The chief operating officer wants to know why the regulation has principles, lawful bases, rights and accountability rules instead of one simple checklist. The head of customer service asks whether consent is required for everything. The finance director wants to know where fines sit in the structure. The DPO opens the regulation and draws the spine first.

:::

## A regulation with a spine

The GDPR is a regulation, not a directive. Lesson 1B gives its adoption and application dates and explains the treaty route. It binds in full and applies directly in every Member State. That means the same text governs a controller in Lisbon, a processor in Warsaw and a public body in Helsinki, subject to the areas where the regulation gives Member States room to specify rules.

The regulation is also a system. Its articles are arranged in a deliberate order: general provisions, principles, rights, controller and processor obligations, transfers, supervisory authorities, cooperation, remedies and penalties, specific situations, implementing acts and final provisions. The principles set the standard. The lawful bases authorise processing. The rights give people a way to enforce the standard. The accountability rules require the controller to show its reasoning. The enforcement chapter gives supervisory authorities the tools to respond.

Article 1 states the two objectives: protection of natural persons in relation to processing, and free movement of personal data within the Union. The two goals are meant to work together, not to cancel each other.

## The seven principles and the accountability clause

Article 5 is the spine. The European Commission's guidance lists seven key principles, and the article adds a second paragraph that makes the controller responsible for demonstrating compliance.

| Principle | Article 5 wording | Practical test |
|---|---|---|
| Lawfulness, fairness and transparency | Processed lawfully, fairly and in a transparent manner | Can you explain the basis and the purpose to the person in plain language? |
| Purpose limitation | Collected for specified, explicit and legitimate purposes | Would the person recognise the new use as compatible with the original purpose? |
| Data minimisation | Adequate, relevant and limited to what is necessary | Can you delete each field without breaking the service? |
| Accuracy | Accurate and, where necessary, kept up to date | Is there a route to correct a wrong record? |
| Storage limitation | Kept in a form that permits identification for no longer than necessary | Does the retention schedule match the purpose, not the backup size? |
| Integrity and confidentiality | Processed with appropriate security | Are access, encryption, logging and testing proportionate to the risk? |
| Accountability | The controller must demonstrate compliance | Can you produce the record, the assessment and the decision? |

The Commission's summary uses the same list. The practical effect is that each row in the table becomes a question a supervisor can ask, and each question needs an answer in the record.

Two features of Article 5 are easy to miss. Fairness is a separate obligation: a processing operation can have a valid lawful basis and still be unfair, for example if it uses data in a way that surprises the person or disadvantages a vulnerable group without justification. The accountability clause in Article 5(2) is also not a documentation exercise added at the end. It shapes the whole design: the controller must be able to show how it met the principles.

## The chapters in order

A map of the regulation helps you find the rule you need. The chapter headings and article ranges are stable across the text.

| Chapter | Articles | Subject |
|---|---|---|
| I | 1 to 4 | General provisions and definitions |
| II | 5 to 11 | Principles |
| III | 12 to 23 | Rights of the data subject |
| IV | 24 to 43 | Controller and processor |
| V | 44 to 50 | Transfers to third countries and international organisations |
| VI | 51 to 59 | Independent supervisory authorities |
| VII | 60 to 76 | Cooperation and consistency |
| VIII | 77 to 84 | Remedies, liability and penalties |
| IX | 85 to 91 | Provisions relating to specific processing situations |
| X | 92 to 93 | Delegated acts and implementing acts |
| XI | 94 to 99 | Final provisions |

The order is a reading order. Start with the definitions in Article 4, check scope under Articles 2 and 3, apply Article 5, find a lawful basis in Article 6 and an Article 9 condition if needed, then check rights, controller obligations, transfers and enforcement. The order prevents the common mistake of jumping to a lawful basis before checking scope.

## Principles, bases and rights: one worked chain

Orchard Energy wants to launch a home energy insights feature. The feature uses half-hourly meter readings, postcode, household size and payment history to send a weekly efficiency score and to offer a tariff upgrade. Walk through the chain.

1. Scope and definitions. The meter readings and postcode relate to an identified or identifiable household, so the data is personal data under Article 4(1). The feature is processing under Article 4(2). The GDPR applies.
2. Purpose. The purpose is to provide the insights feature and to offer a tariff. Write it down in specific terms. A vague purpose such as improve the customer experience will not support a later analytics project.
3. Minimisation. Does the score need payment history? Does it need the full postcode? If the feature works with a postcode sector and no payment data, drop the extra fields. The test is necessity, not usefulness.
4. Lawful basis. The feature is part of the service the customer signed up for, which may point to contract under Article 6(1)(b). The tariff upgrade is direct marketing, which may point to consent or legitimate interests depending on the channel and national ePrivacy rules. The basis must be chosen per purpose.
5. Special category check. Energy usage can reveal health, religion or household composition in some cases. If the feature infers a health condition from usage patterns, Article 9 is engaged and an Article 9(2) condition is needed. Otherwise the inference risk still needs a fairness review.
6. Rights and transparency. The customer has a right of access to the readings and the score, a right to rectification if the data is wrong, a right to data portability for personal data they provided where processing is automated and based on consent or contract, and a right to object to processing based on legitimate interests and to direct marketing. The privacy notice must explain the purposes, basis, recipients, retention period and rights.
7. Accountability. Record the purpose, the basis, the minimisation decision, the retention period and the balancing test. If the feature uses new technology and is likely to result in high risk, carry out a data protection impact assessment under Article 35 before launch.

The chain shows why the GDPR is not one checklist. Each step asks a different question and produces a different record. The lawful basis does not answer the minimisation question. The privacy notice does not cure an unfair design. The impact assessment does not replace the basis.

## The risk-based and accountability layers

The GDPR is often described as risk-based. That does not mean the principles are optional where the risk is low. It means the obligations are calibrated to the risk. Article 24 requires suitable technical and organisational measures that weigh the nature, scope, context and purposes of processing, along with the varying likelihood and severity of risks to the rights and freedoms of natural persons. Article 25 requires data protection by design and by default. Article 32 requires security measures appropriate to the risk. Article 35 requires an impact assessment before processing likely to result in a high risk, especially where new technologies are used.

The accountability layer is the evidence. Article 5(2) makes the controller responsible for demonstrating compliance. Article 24 requires measures that ensure, and allow the controller to prove, that processing follows the regulation. Article 30 requires records of processing. Article 37 requires a data protection officer in defined cases, including where core activities involve monitoring of data subjects that is regular, systematic and large scale, or large scale processing of special categories. The records, assessments, policies and contracts are how the controller shows its reasoning to a supervisor, a court or a customer.

## The goals: harmonisation and stronger rights

The Commission's summary makes the case for one rulebook: simpler compliance for firms and public bodies across the single market, and less fragmentation between national systems. Lesson 1C set out the divergence that followed national transposition of the 1995 directive.

The harmonisation goal explains the choice of a regulation over a directive. As lesson 1C showed, transposition produced divergent rules. A regulation applies directly, so the baseline is the same. Harmonisation is not total: the GDPR allows Member States to specify rules in areas such as employment, health, research and freedom of expression, but the core framework is common.

The rights goal explains the strengthening of the data subject's position. The regulation makes rights that Directive 95/46/EC had already addressed, such as the right to object and the rules on solely automated decisions, more explicit and stronger. It also adds a new right to data portability. It adds accountability and the impact assessment, and it strengthens the supervisory authorities through the consistency mechanism and the European Data Protection Board.

Enforcement closes the loop. A supervisory authority can investigate and issue warnings, reprimands, orders and fines under Article 58. A data subject can lodge a complaint under Article 77, seek a judicial remedy under Article 79 and claim compensation under Article 82. Fines have two main tiers: up to 10 million euros or 2 percent of worldwide turnover, and up to 20 million euros or 4 percent for the basic principles, lawful bases, rights and transfers, whichever is higher.

:::predict A product manager asks whether a feature can rely on legitimate interests because the privacy notice discloses the processing and the customer can opt out. Is that enough?

No. Disclosure and an opt-out help with transparency and the right to object, but they do not make an unfair or unnecessary design lawful. The controller still needs a valid lawful basis, a purpose that is specified and compatible, data minimisation, an accurate record and appropriate security. If the feature involves new technology and high risk, an impact assessment may also be required before launch. The notice is one control in the system, not a substitute for the rest of it.

:::

## Reading the GDPR as one system

:::exam-lens Separating principles, bases, rights and accountability

This objective asks you to read the GDPR as an integrated structure rather than a list of rules. Apply the structure to the decision: principles govern how processing is done, a lawful basis explains why it is permitted, rights describe what a person can request, and accountability concerns what the controller must show. Common confusions include treating consent as the default basis for all processing, treating accountability as only a documentation task, assuming the risk-based approach makes the principles optional, and thinking the Charter or the ePrivacy Directive is part of the GDPR. A useful check: a principle describes how processing must be done; a lawful basis describes why it is allowed; a right describes what the person can demand; accountability describes what the controller must be able to show.

:::
