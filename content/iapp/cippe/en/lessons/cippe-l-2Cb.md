---
id: cippe-l-2Cb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2C]
title: "Portability, objection and automated decision-making"
summary: "Explains when the right to data portability applies under Article 20, how the right to object works under Article 21 including direct marketing, and how profiling differs from a solely automated decision under Article 22."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the data subject shall have the right to receive the personal data concerning him or her", "the data subject shall have the right not to be subject to a decision based solely on automated processing"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rights-citizens_en
    title: "Information for individuals: rights under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["right to data portability", "rights in relation to automated decision-making and profiling"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/automated-decision-making-and-profiling_en
    title: "Automated decision-making and profiling, EDPB"
    checked: 2027-01-01
    expect: ["automated decision-making and profiling", "guidelines on automated individual decision-making and profiling"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/respect-individuals-rights_en
    title: "Respect individuals' rights, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["right to data portability", "right not be subject to a decision based solely on automated processing"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Sable Fitness membership transfer

A member of Sable Fitness, a gym chain with a mobile app, asks for three things in one email. She wants her workout history and payment records sent to a rival gym's app. She wants all marketing messages to stop. She also wants to know why the app refused her a discounted renewal after a model scored her attendance and spending. The support agent forwards the email to the privacy lead, who has to decide which request falls under which right, which one must be actioned immediately, and which one needs a human review of an automated decision.

:::

## Portability is narrower than access

Article 20 gives the data subject the right to receive the personal data they supplied to a controller in a structured format that is commonly used and machine-readable, and to transmit it to another controller without hindrance. Three conditions must all hold. The processing must be based on consent under Article 6(1)(a) or Article 9(2)(a), or on a contract under Article 6(1)(b). It must be carried out by automated means. And the data must be data the person provided.

"Provided" covers data the person supplied directly and data observed from their behaviour, such as workout logs recorded by the app or meter readings sent by a smart device. It does not cover data the controller creates from that data, such as a risk score, a segment label or an inferred preference. The EDPB guide for small business makes this point with connected accessories: observed data counts, derived data does not. A PDF is not a suitable format; the guide names XML, JSON and CSV as examples, with metadata where needed for reuse.

Article 20(2) adds direct transmission from one controller to another where technically feasible. Article 20(3) says portability does not remove the right to erasure, and it does not apply where processing is necessary for a public task or official authority. Article 20(4) protects the rights and freedoms of others.

For Sable Fitness, the workout history and payment records were provided or observed, the service runs on consent or contract, and the processing is automated. Portability applies to those records. The member's attendance score and discount eligibility score were created by Sable, so they stay outside the portability answer, though they may still be accessible under Article 15.

## Portability compared with access

| Question | Access under Article 15 | Portability under Article 20 |
|---|---|---|
| Which data | All personal data about the person | Data the person provided, including observed data |
| Which basis | Any lawful basis | Consent or contract only |
| Which processing | Automated or manual files | Automated means only |
| What the person gets | Copy plus explanations | Structured, commonly used, machine-readable copy |
| Direct transfer | Not required | Where technically feasible |

The comparison explains most failed requests. A customer on a legitimate interest basis can ask for access but cannot demand portability. A paper archive can be accessed but is not automated, so portability does not fit.

## Objection on grounds relating to the person

Article 21(1) lets a person object at any time, on grounds relating to their particular situation, to processing based on Article 6(1)(e) or (f), including profiling built on those bases. The controller must stop unless it shows compelling legitimate grounds that override the person's interests, rights and freedoms, or grounds for legal claims. This is a balancing test with the burden on the controller.

Article 21(4) requires the controller to bring the right to the person's attention explicitly at the latest at the first communication, clearly and separately from other information. Article 21(5) allows automated objections through technical specifications in information society services. Article 21(6) covers research and statistics, where the controller may continue if the processing is necessary for a public interest task.

## Direct marketing objections are absolute

Article 21(2) is stronger for direct marketing. Where personal data is processed for direct marketing, the person can object at any time, and the objection covers profiling related to that marketing. Under Article 21(3), once the person objects, the data must no longer be processed for marketing. There is no balancing step and no fee. The EDPB guide for small business notes that the person does not need to give reasons for a marketing objection.

Sable's member does not need to explain why she wants the marketing stopped. The marketing team must suppress her record for direct marketing, including related profiling, and keep the suppression so the next campaign does not re-add her.

## Profiling and solely automated decisions

Article 4(4) defines profiling as automated processing that uses personal data to evaluate personal aspects of a person, in particular to analyse or predict performance at work, economic situation, health, preferences, interests, reliability, behaviour, location or movements. Profiling can exist without a decision. A supermarket that sorts customers into value bands has profiled them even if a human decides every offer.

Article 22 is narrower. It protects against a decision that rests solely on automated processing, including profiling, and that yields legal effects or similarly significant effects on the person. A decision needs no profiling at all: a simple rule that cancels a contract after a missed payment can be solely automated. The two concepts overlap but are not the same. The key question is human involvement: if a person has meaningful control and can change the outcome, the decision is not solely automated.

Article 22(2) provides three exceptions: the decision is necessary for entering into or performing a contract; Union or Member State law authorises it and lays down suitable safeguards; or the person gave explicit consent. Article 22(3) requires suitable safeguards in the contract and consent cases, at least the right to obtain human intervention, to express a point of view and to contest the decision. Article 22(4) forbids decisions based on special category data unless Article 9(2)(a) or (g) applies and safeguards are in place.

## A review sequence for the declined discount

1. Is the outcome a decision, or only a score used by a person? If a human with real authority chose the result, Article 22 may not apply, but transparency and fairness still do.
2. Does the decision rest solely on automated processing? Check whether anyone reviewed the inputs or could reverse the result.
3. Does it produce legal effects or similarly significant effects? A refused renewal at a meaningful discount can affect the member's financial position.
4. Which exception applies? Contract necessity, law, or explicit consent. Necessity is judged case by case; if a less intrusive method reaches the same result, the exception fails.
5. Are the safeguards real? Human intervention, a way to state a view, and a route to contest.
6. Does the model use special category data? If so, only explicit consent or a substantial public interest law can support it.

:::predict The gym uses a model to rank members by likely churn, and a human manager decides which renewals to discount. Does Article 22 apply?

Profiling is happening, because the model evaluates members' behaviour and predicts an aspect of their situation. Article 22 does not apply to the discount decision if the manager has genuine authority and can depart from the ranking. The transparency duty under Article 15 and the fairness principle still apply, and the member should be told about the logic and consequences in appropriate terms. Document who decided and how the ranking was used.

:::

:::exam-lens Separating portability, objection and automation

This objective asks you to distinguish three rights that often arrive in one email. Portability needs consent or contract, automated processing, and data the person provided. Objection needs a processing basis in Article 6(1)(e) or (f), except for direct marketing, where the objection is absolute and immediate. Article 22 needs a decision based solely on automated processing with legal or similarly significant effects. Common confusions are treating portability as a general right to all data, demanding a balancing test for marketing objections, treating any profiling as an Article 22 decision, and forgetting that observed data counts as provided while inferred scores do not. A scenario may ask which request the controller must action first: the marketing objection, because it needs no balancing and no waiting period.

:::
