---
id: cippe-l-3A
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3A]
title: "Lawfulness, fairness and purpose limitation in Article 5"
summary: "Explains the first principles in Article 5: what lawfulness adds beyond a lawful basis, how fairness tests the effect of processing on people, and how purpose limitation and the Article 6(4) compatibility test control new uses of data."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processed lawfully, fairly and in a transparent manner", "collected for specified, explicit and legitimate purposes"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/principles-gdpr_en
    title: "Principles of personal data processing under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["lawfulness, fairness and transparency", "purpose limitation"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ['data controllers need to rely on a "legal basis" in order to process personal data lawfully']
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Wrenfield Outfitters analytics request

Wrenfield Outfitters sells outdoor clothing online and through 60 stores. Two years ago it collected names, delivery addresses and order histories to fulfil purchases and handle returns. This month the analytics team proposes a churn model that scores every customer, and the CRM team wants to pass the same records to a partner that sells travel insurance. The request arrives as a change ticket with one line: "Existing data, new purpose, no new collection." The privacy lead must decide whether the original purpose covers either project and what a compatible further use would require.

:::

## Seven principles in one article

Article 5(1) lists the principles that apply to every processing operation, whatever the lawful basis. They are lawfulness, fairness and transparency; purpose limitation; data minimisation; accuracy; storage limitation; and integrity and confidentiality. Article 5(2) adds accountability, which makes the controller responsible for the principles and requires it to demonstrate compliance.

The principles answer different questions. Lawfulness asks whether a basis and the rest of the law permit the processing. Fairness asks how the processing affects the people concerned. Purpose limitation asks whether this use of the data falls within what the data was collected for. A project can pass one test and fail another.

The European Commission's guidance treats the first principle as covering both the legal ground and the way the organisation treats people. That combination matters. A controller with a valid basis can still breach Article 5 if the outcome for individuals is unfair or if the purpose was never properly defined.

## Lawfulness is more than naming a basis

Under Article 6(1), processing is lawful only if at least one of the six bases applies. For most commercial processing the realistic choice is consent, contract, legal obligation or legitimate interests. The EDPB guide for small business makes the same point: a controller needs a legal basis before it processes personal data.

Lawfulness does not stop at Article 6. Processing must also respect other applicable law, such as employment law, sector rules and the ePrivacy Directive for cookies and electronic marketing. A basis under the GDPR does not authorise a cookie that needs consent under national ePrivacy rules, and it does not override a Member State rule that restricts monitoring in the workplace.

A practical test: write the basis next to the processing activity, then ask what other law touches the same operation. If the answer is employment law and a works council agreement, the basis line is only the first entry in the file.

## Fairness adds an obligation beyond technical legality

Fairness is harder to reduce to a checklist than some of the other principles. It asks the controller to consider how a reasonable person in the data subject's position would experience the processing. That includes what the person was told, what they could reasonably expect, whether the processing hides a significant effect, and whether the organisation uses data in a way that disadvantages a group without a defensible reason.

Take a retailer that applies a loyalty score to decide who receives a delivery slot before a holiday. The processing may rest on legitimate interests and may be disclosed in a privacy notice. If the score quietly deprioritises customers in one postcode district, the fairness question is live: what is the justification, has the effect been assessed, and would customers accept it if they understood it?

Fairness also covers the design of a request. A consent screen that makes the accept button large and the reject link small is a fairness problem as well as a validity problem, because it pushes people toward a choice they would not make in a neutral setting.

:::warning Fairness is not a tie-breaker you use at the end

Teams often finish the lawful basis analysis, write the notice, and treat fairness as a final review. By then the design, the vendor contract and the data model are fixed. Put a short fairness question at the start of the project: who is affected, what could they reasonably expect, and what would we have to explain if a customer asked why this works the way it does? Record the answer. If the only answer is that the processing is allowed, the analysis is incomplete.

:::

## Purpose limitation: name the purpose before you collect

Article 5(1)(b) says personal data must be gathered only for purposes that are specified, explicit and legitimate, and any later processing has to stay compatible with them. The Commission's guidance adds a practical consequence: the purpose must be known, and the individuals concerned must be told about it. A notice that says data will be used "to improve our services" does not meet the standard, because it does not tell the person what the organisation is actually doing.

A specified purpose is narrow enough to test. "Fulfil online orders, handle returns and meet tax record duties" is testable. "Run the business" is not. An explicit purpose is recorded and communicated, not left to inference. A legitimate purpose is one that is lawful and that the organisation can defend.

The principle is not a ban on new uses. Article 6(4) sets a compatibility test where the new purpose is not based on consent or on a Union or Member State law that safeguards the objectives listed in Article 23(1). Passing that test does not itself supply an Article 6 basis for the new processing. If a purpose is incompatible, switching to legitimate interests does not make it compatible; further processing needs consent or a qualifying law.

## The Article 6(4) compatibility test

Five factors go into the assessment. The Commission's summary follows the order of the article:

1. The link between the original purpose and the new purpose. A related use is easier to defend than an unrelated one.
2. The context in which the data was collected, including the relationship between the controller and the individual. Data collected in a bank relationship carries different expectations from data collected in an anonymous survey.
3. The nature of the data. Special category data and criminal offence data raise the bar, because Article 6(4)(c) points to Articles 9 and 10.
4. The possible consequences of the further processing for the individual. A decision that changes access to a service needs more justification than an internal report.
5. Whether suitable safeguards are in place, such as encryption or pseudonymisation.

| New use of order history | Link to the original purpose | Likely outcome |
|---|---|---|
| Fraud checks on the same orders | Close, same transaction | Compatible, with safeguards recorded |
| Weekly stock forecasting from aggregate sales | Close, no individual decision | Compatible, preferably aggregated |
| Sharing records with an insurance partner | Distant, new commercial relationship | Not compatible without fresh, specific consent or a qualifying law |
| Training a model that sets individual prices | Distant, significant effect on the person | Not compatible; treat as a new processing operation |

The Commission gives two bank examples that show the line. A bank that uses a client's data to check eligibility for a better loan and a savings product can rely on compatibility, because the new purposes sit close to the original banking relationship, and it tells the client. The same bank cannot share the client's data with insurance firms under the original account contract, because that further purpose is not compatible and needs fresh, specific consent.

Two qualifications matter. First, further processing for scientific or historical research or for statistical purposes is presumed compatible when Article 89(1) safeguards are in place, so the five-factor test is not the route for those uses. Second, the test applies only where the new use is not based on consent or on a qualifying law. If the controller asks for fresh consent, the Article 6(4) exercise is unnecessary, although the other principles still apply.

## Working the Wrenfield ticket

The churn model uses existing order data to score customers. The original purpose was order fulfilment, and scoring is not needed for that purpose. Wrenfield therefore runs the Article 6(4) test. The link is moderate: order behaviour is relevant to churn. The context is a retail relationship with no expectation of behavioural scoring. The data is ordinary customer data, but the consequence is a commercial score that could affect offers and service. Safeguards could include pseudonymised inputs and a limit on how the score is used. Those facts do not settle compatibility. Wrenfield must document the Article 6(4) assessment before proceeding. If the further purpose is compatible, the model still needs an appropriate Article 6 basis, such as legitimate interests with a documented balancing test if that basis fits. If it is incompatible, a new legitimate-interests label cannot cure the incompatibility; Wrenfield needs fresh, specific consent or a qualifying law.

The insurance sharing fails the test more clearly. The purpose is distant, the recipient is a new commercial partner, and the consequence is that a shopping history is used to sell a product the customer did not ask for. Wrenfield cannot rely on the original contract. It needs fresh, specific consent or a qualifying law for the sharing, and it should tell customers exactly what will be shared and with whom.

The ticket's phrase about no new collection misses the point. Purpose limitation is about the use, not about whether a new field is added.

## What the file should contain

For each new use, record the original purpose, the new purpose, whether the new use rests on consent or law, and the five-factor assessment if it does not. Keep the safeguards that made the assessment pass, because they will be needed if the processing is questioned later. If the decision is to ask for consent, record which elements of the original data will be used under the consent and which remain under the original basis.

:::exam-lens Separating lawfulness, fairness and purpose

This objective asks you to distinguish three different failures. A lawfulness failure is a missing or wrong Article 6 basis, or a conflict with another law. A fairness failure is processing that is permitted but treats people in a way the controller cannot justify. A purpose limitation failure is a new use that goes beyond the purpose the data was collected for without a compatibility assessment or a fresh basis. Common confusions include assuming a valid basis settles the purpose question, treating a privacy notice as proof of compatibility, and forgetting that the Article 6(4) test applies only where the new use is not based on consent or a qualifying law. When a scenario describes a new use of old data, ask first whether the new purpose is compatible, then which basis supports it.

:::
