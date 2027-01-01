---
id: cippe-l-3B
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3B]
title: "Choosing and defending one of the six lawful bases"
summary: "Compares the six lawful bases in Article 6(1), sets out the conditions for consent, contract, legal obligation, vital interests, public task and legitimate interests, and shows what changes when a controller switches basis."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processing shall be lawful only if and to the extent that at least one of the following applies", "processing is necessary for the performance of a contract", "processing is necessary for the purposes of the legitimate interests"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["consent of the individual concerned", "where processing is necessary to meet a contractual obligation", "legitimate interests"]
  - url: https://www.edpb.europa.eu/topics/key-gdpr-concepts/legal-basis_en
    title: "Legal basis, EDPB topic page"
    checked: 2027-01-01
    expect: ["the gdpr lists six legal bases", "before processing individuals' data, organisations must identify a legal basis under the gdpr"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["consent must be free, specific, informed and unambiguous", "the right to portability only applies when the legal basis is consent or a contract"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-052020-consent-under-regulation-2016679_en
    title: "Guidelines 05/2020 on consent under Regulation 2016/679, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 05/2020 on consent under regulation 2016/679"]
  - url: https://www.edpb.europa.eu/documents/guidelines/guidelines-22019-on-the-processing-of-personal-data-under-article-61b-gdpr-in_en
    title: "Guidelines 2/2019 on contractual necessity for online services, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 2/2019"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Harbour Fitness app relaunch

Harbour Fitness runs 22 gyms and a membership app. The app stores member names, payment details, class bookings and entry logs. For the relaunch, the product team wants to send class recommendations by email, add a sleep tracking feature that members may switch on, and share anonymised visit totals with a city planning team. The team asks the privacy lead to sign off a single basis for the whole app. The lead explains that each use needs its own answer, and that the basis chosen changes what members can demand later. Genuinely anonymous totals fall outside the GDPR; the team must verify that individuals cannot be identified, including by combining the totals with other information.

:::

## One basis before the first record

Article 6(1) states the rule: processing is lawful only where at least one of the six bases applies, and only as far as that basis reaches. The EDPB topic page makes the same point in plain terms: an organisation has to name a legal basis under the GDPR before it starts processing people's data, and the GDPR sets out six legal bases. The six are consent, performance of a contract, legal obligation, vital interests, public task and legitimate interests.

A controller does not pick a favourite basis for the organisation. It picks a basis for each processing purpose. The membership contract may cover billing and class bookings. It does not automatically cover marketing emails, sleep data or a research export. Treating one basis as the answer for every use in a product is a common design error in a privacy review.

The choice must be made before processing starts, and it must be documented. A basis invented after a complaint is weak evidence, and a basis that changes without a change in the facts is difficult to defend.

## The six bases side by side

| Basis | Typical fit | Limits to check |
|---|---|---|
| Consent | Optional features, marketing, cookies | Must be freely given, specific, informed and unambiguous; easy to withdraw |
| Contract | Delivering a paid service the person asked for | Only what is necessary to perform the contract or take pre-contract steps |
| Legal obligation | Tax, payroll, social security, statutory records | The obligation must be set by EU or national law and bind the controller |
| Vital interests | Emergency care, safety of a person who cannot consent | Rare and narrow; not a general safety or security basis |
| Public task | Public authorities carrying out their functions | Needs a basis in law; not available to ordinary businesses for commercial aims |
| Legitimate interests | Fraud prevention, network security, some direct marketing | A documented balancing test; not available to public authorities doing their tasks |

The table is a starting point, not a decision. The next four sections explain the conditions that decide the close cases.

## Consent: the quality of the choice

Consent under the GDPR must be freely given, specific, informed and unambiguous, expressed by a statement or a clear affirmative action. The EDPB small business guide uses those four words as the test. Pre-ticked boxes fail. Silence fails. A general acceptance buried in the terms of service fails for anything that is not necessary to the service.

Free means the person can refuse or withdraw without a penalty. An employer asking staff to consent to monitoring sits in a clear imbalance, and the guide treats that as a reason consent is usually not available. A gym asking members to consent to sleep tracking is in a better position, because the feature is optional and the member can decline and still train. If the feature processes health data, the controller also needs an Article 9 condition.

Specific means the request names the purpose. If the purpose changes, the controller asks again. The EDPB guide gives a streaming service example: collecting viewing data to recommend programmes does not cover sharing that data with third parties for targeted advertising, so the service needs fresh consent for the new purpose.

Withdrawal must be as easy as giving consent, and it must be possible at any time. Withdrawal does not undo processing that was lawful before it, but it stops the processing from that point unless another basis applies.

:::warning Consent is not a spare basis

When a team cannot explain why a purpose is necessary, the easy answer is to add a tick box. That answer often creates a worse problem. Consent has to be free, specific, informed and unambiguous, it can be withdrawn at any time, and the controller must be able to show when and how it was given. In an employment relationship or in a service that cannot be used without the data, consent may not be valid at all. Fix the purpose first. If the purpose survives minimisation and a balancing test, legitimate interests may be the stronger basis, and if the purpose is genuinely optional, consent is the natural fit.

:::

## Contract: necessity, not convenience

Article 6(1)(b) covers processing necessary to perform a contract with the data subject, or to take steps at their request before a contract. The Commission's guidance uses an online seller that needs a name, delivery address and card number to complete a sale. Those fields are necessary. A request for a marketing opt-in attached to the same checkout is not.

The EDPB Guidelines 2/2019 on Article 6(1)(b) address online services directly. The test is necessity, not usefulness: the controller must be able to show that it cannot deliver the service without the data. The guidelines warn against using the contract to expand the categories of data or the types of processing, and they give examples of purposes that fall outside the contract basis, including marketing, fraud prevention and targeted advertising. Those purposes need consent or legitimate interests.

For Harbour Fitness, the contract basis covers the membership, billing and class bookings. It does not cover the recommendation emails, the sleep feature or the city planning export. For electronic marketing, the applicable national rules implementing the ePrivacy Directive may impose separate conditions; a GDPR basis does not displace them. The product team's request for one basis for the app fails at this point.

## Legal obligation and public task: the law carries the weight

Article 6(1)(c) covers processing needed to meet a legal obligation that binds the controller. Article 6(1)(e) covers work done for the public interest or as part of official authority. Article 6(3) requires the basis for both to be laid down in Union law or Member State law, and that law must determine the purpose or require the processing for the public task. Article 6(2) lets Member States add more specific provisions.

The EDPB guide lists four conditions for the legal obligation basis. The obligation must be defined by EU or national law. The law must set a clear and specific obligation to process the data. The law must at least define the purposes. The obligation must fall on the controller rather than on the data subject. If any condition is missing, another basis is needed.

This is why a regulator expectation or an auditor request is not enough. The obligation has to be traceable to a legal provision. A payroll record kept for tax law is a good example. A gym keeping entry logs because a consultant recommended it is not.

## Vital interests and legitimate interests

Vital interests cover processing needed to protect the life or safety of the data subject or another person. The EDPB guide treats it as a narrow basis for emergencies, such as sharing details with a hospital after an accident. It is not a general basis for health and safety administration or for security monitoring.

Legitimate interests is the most flexible basis and the one that needs the most documentation. The EDPB guide sets three requirements. The interest has to be lawful, clear, real and present, and the processing has to be needed to pursue it. The interest must not be overridden by the individual's rights and freedoms, and the controller must consider what the individual would reasonably expect in the specific context.

The Commission's guidance gives network security monitoring as an example, with a condition: choose the least intrusive method, and check national rules that may restrict monitoring in employment. The EDPB guide uses a renovation company that passes a disputed debt to a collection agency, with only the data needed for the recovery and limited checks by the agency. The balancing exercise is specific to the facts.

One structural limit: Article 6(1) states that the legitimate interests basis is not available to public authorities acting in the performance of their tasks.

## When the basis changes

The basis is not a label that can be swapped quietly. Each basis carries different consequences.

| Change | What the controller must do |
|---|---|
| Consent to another basis | Do not switch silently or use a new basis to sidestep withdrawal. If an independently justified basis supports continued processing, explain the change under Articles 13 or 14 and stop the operation that relied on consent when consent is withdrawn |
| Contract to consent | Ask for consent for the new purpose; existing contract data can continue under the contract only for contract purposes |
| Legitimate interests to contract | Recheck necessity; the data must be needed to deliver the contract |
| Any basis to legal obligation | Identify the legal provision and confirm that it binds the controller |

The consequences also affect rights. Article 20 portability applies only to data the person has provided, where processing is automated and based on consent or contract. The right to object applies to processing based on legitimate interests or public task, on grounds relating to the person's particular situation; the controller must stop unless it shows compelling legitimate grounds or needs the data for legal claims. A person can object at any time to processing for direct marketing.

A change of basis is sometimes necessary, for example when a product moves from a contract basis to a legitimate interests basis for fraud checks. The controller should record the reason, update the notice, and check that the new basis is not being used to keep data that the old basis would have required it to delete.

:::exam-lens Choosing a basis and living with it

This objective asks you to select the basis that fits the facts and to state its conditions. Common confusions: using contract for marketing or analytics that are not needed to deliver the service; treating consent as available in an employment relationship; using vital interests for routine health and safety; and relying on legitimate interests without a balancing test or for a public authority performing its tasks. The decision turns on which basis fits an optional feature, which basis supports a statutory record, and what changes when a member withdraws consent. Decide the purpose first, then the basis, then the consequence for the person's rights.

:::
