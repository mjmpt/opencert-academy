---
id: cippe-l-5C
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5C]
title: "Direct marketing: GDPR and ePrivacy rules"
summary: "Explains how the GDPR and the ePrivacy Directive apply together to direct marketing, covering legitimate interests, the Article 21 right to object under the GDPR, consent under Article 13 of the ePrivacy Directive and the soft opt-in, and how to plan a compliant email campaign."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the data subject shall have the right to object at any time to processing", "where personal data are processed for the purposes of direct marketing"]
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/oj
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["electronic mail for the purposes of direct marketing", "the use of automated calling systems without human intervention"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["legitimate interests", "consent of the individual concerned"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rights-citizens_en
    title: "Information for individuals: rights under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["right to object", "the right to lodge a complaint"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Cairn Outdoors spring campaign

Cairn Outdoors sells hiking gear online and in twelve stores. Its marketing manager wants to send a spring promotion to 120,000 email addresses: 40,000 past customers and 80,000 names bought from an events company. She proposes relying on legitimate interests and points to the unsubscribe link in every footer. The CRM owner notes that the purchased list came with no consent records, and the German and French teams ask whether the same plan works in their markets. The campaign is paused while the team separates the GDPR questions from the ePrivacy questions.

:::

## Two regimes, one campaign

A direct marketing campaign in Europe answers to two instruments at the same time. The GDPR governs the processing of personal data: the lawful basis, fairness, transparency, data subject rights and security. The ePrivacy Directive (Directive 2002/58/EC) sets specific rules for electronic communications, including unsolicited communications and access to information on a user's device. The directive is transposed into national law, so the text you apply in one Member State can differ in detail from another.

The two layers ask different questions. ePrivacy asks whether you may send this message to this subscriber over this channel. The GDPR asks whether you may process the personal data behind the message, how you describe it to the person and what rights they can exercise. A campaign needs a yes on both layers. A legitimate interests assessment under the GDPR does not authorise an email that ePrivacy says needs prior consent, and a valid consent under ePrivacy still needs a lawful basis under the GDPR.

The ePrivacy rules apply to subscribers, a term that covers both natural and legal persons. Article 13(5) of the ePrivacy Directive then limits the prior consent rule in Article 13(1) of that directive and the opt-out rule in Article 13(3) of that directive to subscribers who are natural persons, while requiring Member States to protect the legitimate interests of legal persons. That is why business-to-business email rules differ across the EU.

## The GDPR layer: choose and record a lawful basis

Article 6(1) lists six lawful bases. For marketing, two do most of the work: consent in Article 6(1)(a) and legitimate interests in Article 6(1)(f). Contract performance in Article 6(1)(b) covers what is needed to deliver a purchase, not the promotion of further products. Legal obligation, vital interests and public task rarely fit a commercial campaign, and public authorities cannot rely on legitimate interests for their public tasks.

Legitimate interests is a three part test, not a label. You need a real interest, such as selling your own products to people who have already bought from you. You need the processing to be necessary for that interest, which means the least intrusive route that works. You then balance the interest against the rights and freedoms of the person, with particular care where the person is a child. The European Commission's guidance on legal grounds adds two practical points: check that the person's rights are not seriously affected, and check national law, because some Member States set stricter rules for employment contexts.

Article 13 of the GDPR requires transparency at the point of collection. The notice must state the purposes, the legal basis, the legitimate interests where Article 6(1)(f) is used, the recipients, any transfer outside the EU and the existence of the right to object. Where consent is the basis, the notice must say that consent can be withdrawn at any time. Where the campaign involves profiling, the notice must describe it in plain terms; if the processing reaches Article 22 of the GDPR, it must also explain the logic and the consequences that matter to the person.

## The ePrivacy layer: prior consent and the soft opt-in

Article 13(1) of the ePrivacy Directive covers automated calling systems without human intervention, fax machines and electronic mail used for direct marketing. It allows these channels only for subscribers who have given prior consent. Consent here takes its meaning from the GDPR: freely given, specific, informed and unambiguous, expressed by a statement or a clear affirmative action, and as easy to withdraw as to give. A pre-ticked box, a silent opt-out or a condition buried in general terms does not meet that standard.

Article 13(2) of the ePrivacy Directive provides the soft opt-in for email. A person who obtains electronic contact details from a customer in the context of a sale may use them to market its own similar products or services. The customer must have received a clear and separate chance to refuse, at no cost and by a simple route, when the details were collected and on every message sent. The soft opt-in is an ePrivacy permission. It does not supply a GDPR lawful basis, so the sender still needs Article 6 and the transparency that goes with it.

Article 13(3) of the ePrivacy Directive deals with other unsolicited communications for direct marketing, such as live telephone calls. It lets Member States choose between a consent rule and an opt-out register for subscribers who do not wish to be contacted. Article 13(4) of the ePrivacy Directive prohibits disguising the sender's identity and sending marketing email without a valid address for opt-out requests. Article 13(5) of the ePrivacy Directive limits paragraphs 1 and 3 to natural persons and leaves Member States to protect the interests of legal persons.

## The right to object is absolute for direct marketing

Article 21 has two objection routes and they work differently. Article 21(1) gives a general right to object to processing based on public task or legitimate interests, including profiling based on those bases. The controller can continue only if it shows compelling legitimate grounds that override the person's interests, rights and freedoms, or if the processing is needed for legal claims.

Article 21(2) is narrower and stronger. Where personal data are processed for direct marketing, the person can object at any time, and the objection covers profiling to the extent that it is related to that marketing. Article 21(3) then says the data shall no longer be processed for those purposes. There is no balancing exercise to run. A request to stop marketing is not a request to be persuaded.

Article 21(4) adds a delivery duty. No later than the first message, the controller must bring the right to object explicitly to the person's attention and present it clearly and separately from other information. A single footer link mixed with privacy and terms links is weak evidence of that. Article 21(5) allows people to object by automated means using technical specifications in the context of information society services, which supports one click objection tools.

## Channels in practice

The same campaign can use different channels, and each channel has its own ePrivacy route. The table summarises the common cases.

| Channel | ePrivacy route | GDPR overlay | Check before sending |
|---|---|---|---|
| Email to new prospects | Prior consent under Article 13(1) of the ePrivacy Directive | Article 6 basis, Article 13 of the GDPR notice, Article 21 objection | Consent records, sender identity, working opt-out address |
| Email to existing customers | Soft opt-in under Article 13(2) of the ePrivacy Directive if national law allows | Article 6 basis, Article 13 of the GDPR notice, Article 21 objection | Sale context, own similar products, objection at collection and every message |
| Automated calls and fax | Prior consent under Article 13(1) of the ePrivacy Directive | Article 6 basis, Article 13 of the GDPR notice | Consent proof, number screening, national rules |
| Live telephone calls | Article 13(3) of the ePrivacy Directive, consent or opt-out register depending on national law | Article 6 basis, Article 13 of the GDPR notice, Article 21 objection | National register, calling time rules, suppression list |
| Postal mail | Outside the ePrivacy electronic communications rules | Article 6 basis, Article 13 of the GDPR notice, Article 21 objection | National marketing rules, suppression list, data minimisation |

Postal mail is a reminder that ePrivacy is not the only source of channel rules. The GDPR still applies to the address, the segmentation and the profile behind the envelope. National law may add its own consent or opt-out requirements.

## Planning the Cairn campaign

Cairn can turn the rules into a short sequence. The order matters because a failure at step one cannot be repaired by a clever banner later.

1. Split the list by relationship and jurisdiction: past customers, purchased prospects, natural persons, legal persons and each Member State where recipients live.
2. Choose the ePrivacy route for each segment. Prospects need prior consent. Past customers can use the soft opt-in only if the national implementation provides it and the sale, similar product and objection conditions are met.
3. Confirm the GDPR basis. Consent where consent is the route, or legitimate interests with a recorded balancing test where the soft opt-in and national law allow it. Do not use contract performance for promotion.
4. Quarantine the purchased list. Without evidence of who consented, to which sender and for which purpose, the 80,000 names cannot be used for email. Ask the vendor for records; if they are missing, drop the segment.
5. Write the notice and the objection line. The privacy notice explains purposes, basis, legitimate interests and rights. The first message carries an explicit objection notice, clear and separate from other text.
6. Build the suppression controls. One click unsubscribe that works without a login, a suppression list shared across email, calls and post, and a rule that stops related profiling when a person objects.
7. Record and review. Keep consent and objection evidence, log the national law checks, set a retention period for marketing data and review the segmentation when the campaign changes.

## Where national law changes the answer

The ePrivacy Directive leaves room for national choices. Article 13(3) of the ePrivacy Directive explicitly lets Member States pick consent or an opt-out list for live calls. Article 13(5) of the ePrivacy Directive requires protection for legal persons, which in practice produces different business-to-business rules. Some national laws add conditions to the soft opt-in, restrict email marketing to customers who bought a similar product, or require prior consent for all electronic marketing regardless of the relationship.

For a cross-border campaign, keep a small matrix of the Member States in scope, the channel rule, the source of the rule and the date checked. If the matrix has a gap, pause the segment rather than applying the home country rule everywhere. The cost of a short pause is lower than the cost of defending a campaign built on the wrong national rule.

:::exam-lens Separating the two permissions

This objective asks you to separate three questions: may you process the data under the GDPR, may you send this message under ePrivacy, and what happens when the person objects. Common confusions include treating legitimate interests as permission to email prospects, treating the soft opt-in as a GDPR lawful basis, applying the Article 21(1) balancing test to a direct marketing objection, assuming a footer link satisfies Article 21(4), and ignoring national implementation for business-to-business email and live calls. In a scenario, classify the channel and the audience first, then choose the ePrivacy route, then name the GDPR basis and the objection mechanism.

:::

:::warning A purchased list is not a consent record

A list vendor may describe its addresses as ready for GDPR use. That phrase does not prove who consented, to which sender, for which purposes or when. Article 7 of the GDPR requires the controller to demonstrate consent, and Article 13 of the ePrivacy Directive requires the consent to cover electronic mail marketing by your organisation. Sample the records before a campaign: the sender named, the purposes, the date and the withdrawal route. If provenance is missing, remove the segment or rebuild it with your own consent flow. A complaint to the supervisory authority costs more than a smaller list.

:::
