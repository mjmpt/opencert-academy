---
id: cippe-l-4D
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4D]
title: "Fines, remedies and enforcement procedures"
summary: "Explains the corrective powers in Article 58, the two administrative fine tiers and the turnover test in Article 83, other penalties under Article 84, and the complaint and court routes in Articles 77 to 79."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["administrative fines", "the right to lodge a complaint with a supervisory authority"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations_en
    title: "Information for business and organisations, European Commission"
    checked: 2027-01-01
    expect: ["enforcement and sanctions", "data breaches"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A missing breach notice at a payroll provider

A payroll provider in Frankfurt discovers that a misconfigured storage bucket exposed 12,000 employee records for 19 days. The IT team closes the bucket and tells the incident response lead, but the report never reaches the management board or the supervisory authority. Four months later a journalist asks the provider for comment. The authority opens an investigation. The board asks three questions: what can the authority order, what is the maximum fine, and can the affected employees also claim compensation?

:::

## From complaint to decision: the enforcement chain

Enforcement does not start and end with a fine. A case can arrive through a complaint under Article 77, through an authority's own investigation, or through a breach notification. The Commission's business page treats enforcement and sanctions as one topic among the obligations of companies and organisations, next to data breaches. An authority can investigate, order changes, ban processing and require notifications before it ever sets a fine.

Article 77 allows a data subject to file a complaint with a supervisory authority, especially in the Member State where the person lives, works or believes the infringement happened. Article 78 provides a judicial remedy against a supervisory authority. Article 79 provides a judicial remedy against a controller or processor. Article 82 deals with compensation. Article 83 sets the conditions for administrative fines, and Article 84 leaves other penalties to Member State law.

## What the authority can actually do under Article 58

Lesson 4C sets out the three families of powers in Article 58: investigative powers under Article 58(1), corrective powers under Article 58(2), and authorisation and advisory powers under Article 58(3). For an enforcement review, the corrective family matters most because its orders and fines change what an organisation may do.

Two points shape the exposure analysis. A fine may be imposed in addition to, or instead of, other corrective measures under Article 58(2)(i). And a failure to comply with an order under Article 58(2), or a failure to grant access as required by Article 58(1), can itself attract the upper fine tier under Article 83(5)(e) and Article 83(6). An organisation that accepts a remediation order but misses the deadline can move from the lower tier to the upper tier without any new processing breach.

Article 58(4) requires appropriate safeguards, including an effective judicial remedy and due process.

## Article 83: two tiers and the higher-of test

Article 83(1) requires fines to be effective, proportionate and dissuasive in each case. Article 83(2) sets the factors for deciding whether to fine and how much. The maxima are in two tiers.

| Tier | Maximum | Main infringements |
|---|---|---|
| Lower tier, Article 83(4) | 10 million EUR or 2 percent of the undertaking's annual worldwide turnover for the previous financial year, whichever is greater | Controller and processor obligations under Articles 8, 11, 25 to 39, 42 and 43; obligations of certification and monitoring bodies |
| Upper tier, Article 83(5) | 20 million EUR or 4 percent of the undertaking's annual worldwide turnover for the previous financial year, whichever is greater | Principles and consent under Articles 5, 6, 7 and 9; data subject rights under Articles 12 to 22; transfers under Articles 44 to 49; obligations under Member State law adopted under Chapter IX; non-compliance with an order under Article 58(2), or failure to provide access under Article 58(1) |
| Order non-compliance, Article 83(6) | Upper tier | Non-compliance with an order of the supervisory authority under Article 58(2) |

The turnover figure is the total worldwide annual turnover of the undertaking for the preceding financial year, not the revenue of the local subsidiary. The authority takes whichever is higher, the fixed amount or the percentage.

| Organisation | Worldwide turnover | 2 percent | Lower-tier maximum | 4 percent | Upper-tier maximum |
|---|---|---|---|---|---|
| Small software vendor | 4 million EUR | 80,000 EUR | 10 million EUR | 160,000 EUR | 20 million EUR |
| Mid-size retailer | 50 million EUR | 1 million EUR | 10 million EUR | 2 million EUR | 20 million EUR |
| Large insurer | 600 million EUR | 12 million EUR | 12 million EUR | 24 million EUR | 24 million EUR |

For the large insurer, 2 percent of 600 million EUR is 12 million EUR, which exceeds the fixed 10 million EUR, so the lower-tier ceiling is 12 million EUR. Four percent is 24 million EUR, which exceeds the fixed 20 million EUR, so the upper-tier ceiling is 24 million EUR. For the small software vendor and the mid-size retailer, both percentages fall below the fixed amounts, so the fixed amounts cap the fine.

Article 83(3) adds a cap for linked operations. Where a controller or processor intentionally or negligently infringes several provisions for the same or linked processing operations, the total fine cannot exceed the amount specified for the gravest infringement. The authority does not add the lower and upper tier maxima together.

## The Article 83(2) factors

The authority must give due regard to these factors:

1. Nature, gravity and duration of the infringement, including the nature, scope or purpose of the processing, how many data subjects were affected and how serious the damage is.
2. Whether the infringement was intentional or negligent.
3. Action taken to mitigate the damage suffered by data subjects.
4. Degree of responsibility, taking account of technical and organisational measures under Articles 25 and 32.
5. Any relevant previous infringements.
6. Degree of cooperation with the supervisory authority.
7. Categories of personal data affected.
8. How the infringement became known to the authority, in particular whether and to what extent the controller or processor notified it.
9. Compliance with earlier measures ordered on the same subject matter.
10. Adherence to approved codes of conduct under Article 40 or approved certification mechanisms under Article 42.
11. Any other aggravating or mitigating factor, such as financial benefit gained or losses avoided.

The payroll provider sits badly on two factors. The infringement came to light through a journalist rather than a notification, which weighs under factor 8, and cooperation after the fact is limited.

## Other penalties under Article 84

Article 84 requires Member States to lay down rules on other penalties for infringements, particularly those not subject to administrative fines under Article 83, and to ensure that those penalties are effective, proportionate and dissuasive. Member States must notify the Commission of their rules.

The maximum penalty for a breach therefore cannot be read from Article 83 alone. National law may add criminal offences, sector-specific sanctions or professional consequences. In some Member States national law also determines how administrative fines apply to public bodies under Article 83(7). Where a legal system does not provide for administrative fines, Article 83(9) allows the fine to be initiated by the authority and imposed by competent national courts, with equivalent effect.

## Remedies: complaints, courts and review

Article 77 gives every data subject the right to file a complaint with a supervisory authority if they consider that processing infringes the regulation. The authority must inform the complainant of the progress and outcome, including the possibility of a judicial remedy under Article 78.

Article 78 gives a person an effective judicial remedy against a legally binding decision that a supervisory authority makes about them. It also gives a remedy where the competent authority fails to deal with a complaint, or fails to tell the data subject within three months how the complaint is progressing or what happened to it. A case against an authority is heard by the courts of the Member State where that authority has its seat.

Article 79 provides an effective judicial remedy against a controller or processor for a person who considers that their rights under the regulation were infringed by processing that does not comply with it. A claim can be filed in the Member State where the controller or processor maintains an establishment, or in the Member State of the data subject's habitual residence, unless the defendant is a public authority exercising public powers.

Article 83(8) makes the exercise of the fining power subject to appropriate procedural safeguards, an effective judicial remedy and due process. An administrative decision is not the end of the story: it can be challenged before a court.

## Consistency and enforcement

The EDPB's role in enforcement is indirect. Article 70(1)(k) asks the Board to draw up guidelines for supervisory authorities on the application of measures under Article 58 and on the setting of administrative fines under Article 83. Article 65 allows the Board to adopt binding decisions in cross-border disputes. Not every fine goes through the EDPB: consistency applies to cross-border cases and the listed measures in Article 64, not to every domestic decision.

:::warning A fine is not the only cost

An authority can ban processing, order a breach notification to data subjects, order deletion or suspend data flows to a third country. Those orders can stop a product or a transfer route faster than a fine, and failing to comply with an order can itself attract the upper tier under Article 83(5)(e) and Article 83(6). When you assess exposure, list the corrective orders the authority could issue before you calculate a fine. Then check whether national law adds penalties under Article 84.

:::

## Applying the framework to the payroll case

1. Confirm which authority is competent. A Frankfurt provider is supervised by the German authority for its domestic processing. If its processing is cross-border, check the lead authority rules in Article 56 first.
2. Identify the duty breached. A failure to notify a breach within 72 hours engages Article 33, which sits in the lower-tier list under Article 83(4). The security failure under Article 32 is also in that list.
3. Check for an upper-tier trigger. If the provider ignored an order from the authority, Article 83(5)(e) and Article 83(6) move the exposure to the upper tier.
4. Apply the Article 83(3) cap. If several provisions were breached in linked operations, the total cannot exceed the gravest infringement.
5. Weigh the Article 83(2) factors, including how the authority learned of the incident and the level of cooperation.
6. List the non-financial consequences: corrective orders, national penalties under Article 84, complaints under Article 77 and court claims under Articles 79 and 82.

| Issue in the payroll case | Provision | Exposure |
|---|---|---|
| Missing breach notice | Articles 33 and 83(4) | Lower tier |
| Failure to comply with an order | Articles 58(2) and 83(6) | Upper tier |

:::exam-lens Tier, factor and forum

This objective asks you to classify an infringement into the correct fine tier, apply the higher-of test, and separate administrative enforcement from private remedies. Common confusions include adding the two tier maxima, treating the 2 percent and 4 percent figures as alternatives to the fixed amounts rather than as a higher-of test, placing a breach notification failure in the upper tier when Article 33 is listed in Article 83(4), and treating a complaint under Article 77 as a claim for compensation. A scenario may ask which tier applies to a specific failure, what the ceiling is for a given turnover, or which body hears which remedy.

:::
