---
id: cippe-l-4Db
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4D]
title: "Compensation, collective actions and liability"
summary: "Explains the right to compensation under Article 82 for material and non-material damage, the liability of controllers and processors, joint liability and contribution, and representation actions under Article 80."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["any person who has suffered material or non-material damage", "the right to lodge a complaint with a supervisory authority"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rights-citizens_en
    title: "Information for individuals: rights under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["the right to lodge a complaint", "right of access"]
  - url: https://curia.europa.eu/site/upload/docs/application/pdf/2023-05/cp230072en.pdf
    title: "Judgment on compensation for non-material damage under Article 82, Court of Justice of the European Union"
    checked: 2027-01-01
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A utility's misdirected spreadsheet

A regional water utility in northern Italy emails a spreadsheet of 4,200 customers to a local contractor instead of its internal billing team. The file contains names, home addresses, meter numbers and a column marking customers enrolled in a payment support plan. The contractor deletes the file and confirms deletion in writing. Customers learn about the incident from a local newspaper. Several say they feel exposed, one reports a scam call, and a consumer association offers to represent the group. The data protection officer has to explain who can claim, what they must prove, and whether the authority's fine will pay the customers.

:::

## Compensation is a separate right

Under Article 82(1), a person who suffers material or non-material damage because the regulation was infringed may claim compensation from the controller or processor for that harm. This is a civil liability route, separate from the administrative fine under Article 83.

The two routes answer different questions. A fine is a sanction imposed by a supervisory authority for a breach of the regulation. Compensation is a payment to the injured person for the harm caused. A supervisory decision does not order the controller to pay the complainant, and a civil judgment does not replace the authority's enforcement power. The Commission's rights page tells individuals they may file a complaint with a data protection authority. That complaint may lead the authority to use its investigative or corrective powers under Article 58, including an administrative fine under Article 83, but it is not a claim for compensation.

Recital 146 explains the purpose: a controller or processor should compensate any damage a person suffers from processing that infringes the regulation, and the notion of damage should be read broadly, as the Court of Justice's case law requires. It also says data subjects should receive full and effective compensation.

## Material and non-material damage

Material damage is economic loss that can be shown: money taken from an account, the cost of replacing a card, a lost business opportunity, or the cost of identity protection. Non-material damage is harm that is not financial: distress, anxiety, embarrassment, reputational harm, or loss of control over personal data. Recital 146's broad reading is the reason non-material damage cannot be dismissed as trivial.

A claimant must establish three elements:

1. An infringement of the regulation.
2. Damage suffered.
3. A causal connection between the infringement and the damage.

Article 82(1) does not require the claimant to prove fault. Article 82(2) makes the controller liable for damage caused by processing that infringes the regulation, subject to the exemption in Article 82(3). The claimant must establish the infringement, actual damage and a causal link. Article 82(3) gives the controller or processor a separate exemption if it proves that it is not in any way responsible for the event giving rise to the damage.

The Court of Justice has confirmed that a GDPR infringement alone does not establish a right to compensation. A claimant must show actual damage and a causal link, but non-material damage need not reach a minimum degree of seriousness. National courts apply domestic rules on the amount of compensation, subject to the principles of equivalence and effectiveness. The GDPR sets no tariff or per-record amount (Case C-300/21).

## Who is liable, and for what

Article 82(2) states the basic rule for controllers: any controller involved in processing is liable for damage caused by processing that infringes the regulation. It then narrows processor liability. A processor is liable only if it breached duties that the regulation addresses directly to processors, or if it acted beyond, or against, the controller's lawful instructions.

| Party | When liable | Example |
|---|---|---|
| Controller | Damage caused by processing that infringes the regulation | Unlawful sale of the customer list causes financial loss |
| Processor | Breach of obligations specifically directed to processors, or acting outside or contrary to the controller's lawful instructions | A host ignores a lawful access restriction, exposing records and causing harm |
| Joint controllers | Each may be liable for the whole damage where responsible for the processing | Two companies jointly run a loyalty programme |
| Controller and processor together | Each may be liable for the entire damage where responsible, with contribution between them | Both contribute to the same disclosure |

Article 82(3) provides the exemption. A controller or processor escapes liability by showing that it bears no responsibility whatsoever for the event that caused the damage. The burden is on the party claiming the exemption. A controller that can show the damage came entirely from an unforeseeable act outside its control may rely on the exemption, provided it proves that it bears no responsibility for the event. Article 28(1) requires a controller to use processors that provide sufficient guarantees, and Article 28(3)(h) requires the processor to allow and contribute to audits. Handing off the task alone does not establish the exemption.

Article 82(4) deals with multiple parties. If several controllers or processors, or a controller and a processor together, take part in the same processing and are responsible for the damage under Article 82(2) and (3), each may be made to pay the whole amount so that the data subject receives effective compensation. Article 82(5) gives the party that paid full compensation a right to claim back from the others the part corresponding to their responsibility. Recital 146 adds that where the parties are joined in the same proceedings, national law may apportion compensation according to responsibility, as long as the data subject still gets full and effective compensation.

## Forum and procedure

Article 82(6) sends compensation proceedings to the courts competent under Article 79(2). That means the courts in the Member State of the controller's or processor's establishment, or those in the Member State where the data subject usually lives, unless the defendant is a public authority using public powers. A claimant may therefore be able to sue in their own Member State even when the controller is established elsewhere.

National courts apply domestic rules on the amount of compensation, subject to the principles of equivalence and effectiveness. They cannot require non-material damage to exceed a minimum threshold of seriousness. When advising a controller, separate Article 82's conditions from the national assessment of the amount.

## Representation and collective actions under Article 80

Article 80 creates a representation route with conditions. Under Article 80(1), a data subject may authorise a not-for-profit body, organisation or association that is properly constituted under the law of a Member State, pursues statutory objectives serving the public interest, and works to protect data subjects' rights and freedoms. A qualifying body can lodge a complaint on the data subject's behalf, exercise the rights under Articles 77, 78 and 79 on their behalf, and exercise the right to compensation under Article 82 on their behalf where Member State law provides for it.

Article 80(2) gives Member States an option. They may let a qualifying body act without a data subject's mandate to file a complaint with the competent supervisory authority and to exercise the rights under Articles 78 and 79 if it considers that a data subject's rights have been infringed.

| Route | Who acts | What the body can do | Condition |
|---|---|---|---|
| Mandate under Article 80(1) | Qualifying not-for-profit body acting for a data subject | Lodge a complaint, exercise Articles 77 to 79 rights, claim compensation | Body meets the conditions; Member State law provides for compensation representation |
| Independent action under Article 80(2) | Qualifying body acting on its own | Lodge a complaint and exercise Articles 78 and 79 rights | Member State law must provide for this route |

Three limits are worth stating plainly. Article 80 applies to not-for-profit bodies that meet the statutory conditions, not to commercial claims managers. The compensation route in Article 80(1) depends on a mandate and on provision in Member State law. And Article 80 does not create a single EU-wide collective damages action or a pooled compensation fund. Member States may go further in their national law, so the forum matters.

## Fine compared with compensation

| Question | Administrative fine under Article 83 | Compensation under Article 82 |
|---|---|---|
| Who starts the process | Supervisory authority | Injured person or a representative body |
| Who receives the money | Public enforcement, not the data subject | The injured person |
| Purpose | Effective, proportionate and dissuasive sanction | Make good the damage suffered |
| What must be shown | An intentional or negligent controller infringement, then the Article 83(2) factors for the amount | Infringement, actual damage and causal link, subject to the Article 82(3) exemption |
| Who decides | Supervisory authority, subject to judicial review | Court under national law |
| Ceiling | Fixed amount or turnover percentage, whichever is higher | No fixed GDPR ceiling; compensation for the full damage suffered |

## Applying the framework to the utility case

1. Identify the infringement. Sending the spreadsheet to the wrong recipient without appropriate security engages Article 32, and a failure to notify the breach in time would engage Article 33.
2. Identify the damage. Distress and loss of control can be non-material damage. A financial loss caused by the scam may be material damage if the customer can show a causal link to the disclosure.
3. Identify the defendant. The utility controls billing. Accidental receipt does not establish that the contractor processes these records on its behalf. Check the actual tasks and instructions. If it is a processor for this operation, liability requires a breach of processor duties or conduct outside or contrary to lawful instructions, with resulting harm.
4. Test the exemption. The utility cannot rely on Article 82(3) merely because an employee sent the email. It must prove that it was not in any way responsible for the event.
5. Check Article 82(4). Only if both participated in the same processing as controllers or processors and are responsible for the damage can either owe the entire amount. The party that pays in full can seek contribution under Article 82(5).
6. Check representation. The consumer association can act under Article 80 only if it meets the conditions, and for compensation only if the customers mandate it and national law provides for that route.
7. Keep the routes separate. The Article 77 complaint, the authority's fine and the Article 82 claim are independent. A fine does not reduce the compensation owed, and compensation does not replace enforcement.

:::warning No automatic payout and no fixed tariff

An infringement does not produce a set sum per affected person. The claimant must show damage caused by the infringement, and a national court decides the amount. At the same time, a controller should not assume that a non-financial claim is trivial. Distress and loss of control can constitute non-material damage if the person actually suffered that harm. Under Article 82(4), a party that is responsible under paragraphs 2 and 3 may be asked to pay the whole amount. Reserve and notify your insurer on the facts, not on a guessed per-record figure.

:::

:::exam-lens Liability, proof and representation

For the water utility, ask what connects the scam call to the file. Did the caller quote a meter number or details of the payment plan? Check other possible sources. The call alone does not establish causation. Assess distress separately, then check the association’s mandate and the national rules on representation under Article 80.

:::
