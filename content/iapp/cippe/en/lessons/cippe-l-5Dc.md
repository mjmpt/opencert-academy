---
id: cippe-l-5Dc
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5D]
title: "Search engine marketing and AI: ethics and compliance"
summary: "Explains how data protection rules apply to search engine marketing and AI in marketing, covering paid search ads, keyword targeting, ad tracking consent, profiling, Article 22 automated decisions, transparency, fairness and impact assessment."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the data subject shall have the right not to be subject to a decision based solely on automated processing", "where a type of processing in particular using new technologies", "processed lawfully, fairly and in a transparent manner"]
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/oj
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["to store information or to gain access to information stored in the terminal equipment", "confidentiality of the communications"]
  - url: https://www.edpb.europa.eu/topics/ai-and-technology/technology_en
    title: "Technology, EDPB topic page"
    checked: 2027-01-01
    expect: ["these technologies bring numerous benefits, they also come with new risks and challenges"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/automated-decision-making-and-profiling_en
    title: "Automated decision-making and profiling, EDPB"
    checked: 2027-01-01
    expect: ["automated decision-making and profiling", "guidelines on automated individual decision-making and profiling"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rights-citizens_en
    title: "Information for individuals: rights under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["rights in relation to automated decision-making and profiling", "right to object"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Tickets search and scoring review

Meridian Tickets sells concert and theatre seats across six countries. Its marketing team runs paid search ads on a major search platform, bids on keywords for concerts, festivals and last minute seats, and uses conversion tags to measure ticket sales. It now wants to buy an AI tool that scores every customer on likelihood to buy premium seats. The vendor says the model uses purchase history, browsing behaviour, location and social media activity, hosts the model in the United States and asks to use Meridian's customer data to improve it. The tool would automatically choose which discount each customer receives, place top scorers on a sales call list and feed the score into search ad bids. The marketing director wants the campaign and the score live by Friday; the privacy team opens a review file on the data, the tags and the automated decisions.

:::

## Where AI meets the GDPR

The GDPR does not wait for a law about artificial intelligence. It applies to any processing of personal data, and machine learning systems process it when trained, when scoring a person and when outputs drive a decision. The EDPB technology page notes both benefits and new risks. For a marketing tool, the risks sit in purpose limitation, data minimisation, fairness, transparency and automated decisions.

The controller remains accountable under Article 5(2) even when the model belongs to a vendor. A vendor that processes customer data only on documented instructions is a processor under Article 28. A vendor that uses the data for its own model development, or decides who is scored and why, may be a controller or joint controller for that part. The contract and the data flow have to match.

## Search engine marketing: ads, keywords and tracking

Search engine marketing covers paid ads beside search results, the keywords that trigger them and the measurement tags that record what a visitor does next. A ticket seller bids on terms such as concert tickets or last minute seats, writes an ad, sends clicks to a landing page and pays when the ad is clicked or shown. The search platform runs the auction, supplies keyword planning tools and stores search term reports. The advertiser is a controller for its account, keywords, ad copy, landing pages and audiences. The platform is a controller for its own ad system and may be a joint controller for targeting features.

Keyword targeting is a data decision. Broad, phrase and exact match types control how closely a query must match a bid term, and negative keywords block unwanted searches. Search term reports show the queries that triggered ads, including terms about a health condition, debt or religion. Bidding on those terms or building remarketing lists can reveal special category data and bring Article 9 into the analysis. Keep sensitive terms out of campaigns and avoid audience lists built from sensitive purchases.

Transparency and lawful basis apply at two levels. The advertiser needs an Article 6 basis for its own campaign data, such as legitimate interests for measuring ad performance. The platform needs its own basis for the auction and ad delivery. Customers must learn about tracking from the GDPR Article 13 or 14 notice, including the platform recipient, purpose and right to object under Article 21.

Consent for tracking is the usual sticking point. Conversion tags, remarketing pixels, analytics cookies and server side calls to an ad platform often store or read information on the visitor's device, so Article 5(3) of the ePrivacy Directive requires clear information and a right to refuse before they run. Consent must meet Articles 4(11) and 7 of the GDPR, name the platform and measurement purposes, and be as easy to withdraw as to give. Check that tags wait for a valid signal, that server side forwarding does not bypass a refusal, and that customer match uploads are covered by the notice and basis. Automated bidding and AI generated ad copy also raise fairness questions about misleading claims and vulnerable audiences.

## Profiling, scoring and Article 22

Article 4(4) defines profiling as automated processing of personal data to evaluate personal aspects such as work performance, financial situation, health, preferences, interests, reliability, conduct or movements. A score that predicts likelihood to buy premium seats is profiling even if a human later reads the score.

Article 22 protects a person from a decision taken solely by automated means, profiling included, where it has legal effects or similarly significant consequences. Lesson 5Cb sets out the Article 22(2) to (4) conditions and safeguards. The test here has three parts: a decision, no meaningful human involvement, and a legal or similarly significant effect.

A score that helps a sales team prioritise calls is usually not an Article 22 decision, because the human decides what to do next and the effect is not legal or similarly significant. A tool that automatically sets the discount, price or access to a ticket can cross the line. The design of the workflow decides the analysis, so write down who acts on the output and what the person experiences. The EDPB's guidelines on automated individual decision-making and profiling examine this boundary.

## Transparency and the logic of the score

Articles 13 and 14 require information when personal data is collected. Where the processing involves automated decision-making that includes profiling under Article 22(1) and (4), the notice must say that the decision exists, explain the logic involved and the significance and envisaged consequences for the person. Article 15 gives a parallel right of access. The European Commission's rights page puts it plainly: a person can ask that a decision based on personal data and significantly affecting them be made by a natural person, not only by a computer.

Meaningful information does not mean publishing the source code. It means explaining the main inputs, the purpose of the score, the kind of logic used, how the result is used and what the person can do about it. A notice that says only that the company uses artificial intelligence fails that test. If the vendor refuses to explain the logic even to the controller, treat that refusal as a red flag.

## Data minimisation, accuracy and fairness

Article 5 requires lawfulness, fairness, transparency, purpose limitation, data minimisation, accuracy, storage limitation, integrity, confidentiality and accountability.

Data minimisation asks whether every input is necessary. Location history, social media activity and browsing data predict well, but each input needs a purpose and a justification. If purchase history and a recent visit score well enough, social media activity may be unnecessary. Reusing customer data to improve the model is a new purpose: check compatibility under Article 6(4), the notice and the contract limits.

Fairness and accuracy ask whether the model produces reliable and non-discriminatory results. Training data can carry past bias, and features can act as proxies for traits the company should not use. A postcode or product category can correlate with ethnicity, health or religion, and a model that infers those traits can bring Article 9 into the picture even when no sensitive field appears. Test error rates across customer groups, document the tests and keep a route to challenge a wrong score.

Special category data needs an Article 9 condition, and Article 22(4) limits automated decisions based on it. Health, religion, political opinions, trade union membership and sexual orientation are the obvious cases. Marketing data can reveal them indirectly, through a purchase of medical equipment or attendance at an event. Targeting offers on that basis needs a deliberate legal analysis, not a feature list.

## Impact assessment and governance

Article 35 requires a data protection impact assessment before processing that could pose a high risk to people's rights and freedoms, especially where it uses new technologies. Article 35(3) makes an assessment mandatory for systematic and extensive evaluation of personal aspects through automated processing, including profiling, with decisions that produce legal effects or similarly significantly affect the person, for large scale special category or criminal offence data, and for systematic large scale monitoring of a public area. Article 35(2) requires the controller to seek DPO advice where one is designated.

The assessment should describe the processing and purposes, assess necessity and proportionality, identify risks and set out measures to address them. For the scoring tool that means describing the inputs, the training data, the outputs, the human review step, the vendor's role, the transfer to the United States, the security measures and the rights route. The EDPB's guidance on impact assessments and the supervisory authority lists help decide whether the tool falls within a mandatory category.

Governance continues after launch. Monitor model drift, complaints, error rates and outcomes by group. Keep an audit trail of who saw which score and what action followed. Give staff a script for explaining a score and a route to object, request rectification or ask for human review. Review the model when inputs, vendor, purpose or law changes.

## Worked review of the Meridian scoring tool

The table frames the questions for the vendor and the internal team before signing.

| Review question | Evidence to request | Red flag | Decision |
|---|---|---|---|
| Purpose and basis | Purpose statement, lawful basis, notice text | Model improvement folded into marketing consent | Limit purpose, separate basis for model training |
| Inputs | Feature list with source and necessity | Social media and location with no stated need | Remove unnecessary features |
| Special categories | Assessment of proxies and inferred traits | Targeting by health or religion signals | Article 9 condition or stop |
| Article 22 | Workflow diagram, human review step | Automatic price or offer with no review | Add human intervention, safeguards, or change design |
| Transparency | Customer notice, logic explanation | Notice says only that AI is used | Rewrite with meaningful information |
| Fairness and accuracy | Test results, error rates by group | No testing, vendor refuses data | Independent test before launch |
| DPIA | Impact assessment, DPO advice | None, or one written after launch | Complete before processing |
| Vendor and transfers | Article 28 contract, sub-processors, transfer tool | US hosting with no transfer analysis | Contract and transfer mechanism |
| Rights | Objection, rectification, human review route | No contact route for scored customers | Publish and test the route |

Run the review in this order:

1. Define the purpose of the score and the decision it will influence. Confirm the Article 6 basis and, if special categories are involved, the Article 9 condition.
2. Map inputs against the purpose. Remove data that is not necessary and check whether proxies reveal special categories.
3. Draw the workflow. Decide whether any decision is solely automated with legal or similarly significant effects, and if so design the Article 22(2) route and Article 22(3) safeguards.
4. Check transparency. Draft the notice language, the logic explanation and the consequences for the person.
5. Run the Article 35 assessment where processing is high risk, with DPO advice and the supervisory authority list in mind.
6. Test fairness and accuracy before launch. Define the metrics, groups and review cadence.
7. Put vendor terms in place. Cover instructions, confidentiality, security, breach notice, deletion, audit, sub-processors, model training limits and transfers.
8. Set the rights and oversight route. Staff can explain a score, the person can object or ask for human review, and the company logs the outcome.

## Ethics beyond the checklist

The law sets a floor. Ethics asks what the tool does to the relationship with the customer. A discount system that charges loyal customers more, a model that pushes expensive seats to people struggling to pay, or a score that quietly excludes a neighbourhood can be lawful in form and still damage trust. The EDPB technology page points to benefits and new risks; an ethics review is where the company decides which risks it will not take.

Practical safeguards include a written purpose the marketing team cannot widen without review, a ban on inferred sensitive traits for targeting, human review for adverse or high impact outcomes, plain language in the notice and a complaint route that reaches a person. Keep the ethics discussion in the project record, because regulators and customers will ask why the design was chosen.

:::predict Meridian's tool ranks customers by likelihood to buy premium seats, and a sales agent decides whether to call. Is Article 22 engaged?

Usually not. The score is profiling under Article 4(4), but the call is decided by a person and the effect on the customer is not legal or similarly significant under Article 22(1). The company still needs a lawful basis, transparency about the profiling, an objection route under Article 21 and a documented assessment of whether any automated offer or price crosses the Article 22 threshold. If the tool later sets the discount automatically, rerun the assessment.

:::

:::warning A black box is not a shield

A vendor's claim that the model is proprietary does not remove the controller's duty to explain the processing. Articles 13 and 14 require meaningful information about the logic where Article 22 decisions are involved, and the controller cannot pass that duty to the vendor. Ask for the main inputs, the purpose of the score, the logic, the consequences and the review route. If the vendor will not provide enough to write an honest notice or run an impact assessment, do not sign.

:::

:::exam-lens Separating profiling, automated decisions and risk

This objective asks you to separate profiling under Article 4(4), automated decision-making under Article 22 and the impact assessment trigger under Article 35. Profiling is broad and covers scoring and segmentation. Article 22 is narrow: a solely automated decision with legal or similarly significant effects, with limited exceptions and safeguards. Article 35 asks whether the processing is likely to result in high risk and requires an assessment before it starts in the listed cases. Common confusions include treating every score as an Article 22 decision, treating any human involvement as enough, assuming consent removes the need for an impact assessment, and treating a vendor's black box as an excuse. In a scenario, identify the decision, the human role, the effect and the risk before choosing the control.

:::
