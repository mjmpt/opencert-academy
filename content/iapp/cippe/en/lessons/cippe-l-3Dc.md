---
id: cippe-l-3Dc
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3D]
title: "Schrems II, the Data Privacy Framework, derogations and transfer impact assessments"
summary: "Covers the Schrems decisions and the EU-US Data Privacy Framework, the narrow Article 49 derogations, Article 48 requests from third-country authorities, and how a transfer impact assessment documents supplementary measures."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["derogations for specific situations", "any transfer of personal data which are undergoing processing"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/international-dimension-data-protection/eu-us-data-transfers_en
    title: "EU-US data transfers, European Commission"
    checked: 2027-01-01
    expect: ["adequacy decision on the eu-us data privacy framework", "in its schrems ii decision of july 2020", "an independent and impartial redress mechanism"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-22018-derogations-article-49-under-regulation_en
    title: "Guidelines 2/2018 on derogations of Article 49 under Regulation 2016/679, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 2/2018 on derogations of article 49 under regulation 2016/679"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/recommendations/recommendations-012020-measures-supplement-transfer_en
    title: "Recommendations 01/2020 on supplementary measures for transfer tools, EDPB"
    checked: 2027-01-01
    expect: ["recommendations 01/2020 on measures that supplement transfer tools"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-022024-article-48-gdpr_en
    title: "Guidelines 02/2024 on Article 48 GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 02/2024 on article 48 gdpr"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief The analytics vendor that moved to Ohio

A European online fashion retailer, Maison Lumen, uses a US-based analytics provider to score customer browsing sessions. The vendor's contract was signed on the old EU-US Privacy Shield and the vendor has never updated it. The vendor now says it participates in the EU-US Data Privacy Framework and that the transfer question is settled. The retailer's privacy lead also receives a letter from a US regulator asking for customer records in connection with an investigation. She has one week to decide what the Data Privacy Framework covers, whether the contract and assessment need rebuilding, and how to answer the regulator's letter.

:::

## The two Schrems decisions

The Court of Justice of the European Union has twice struck down transatlantic transfer arrangements. In Schrems, case C-362/14, the Court invalidated the Safe Harbor decision. The Commission's page on EU-US data transfers still links to its November 2015 communication on transfers following that judgment. In Schrems II, case C-311/18, a judgment of July 2020, the Court invalidated the EU-US Privacy Shield. The Commission's page records that the Data Privacy Framework adequacy decision followed a US Executive Order and an Attorney General regulation introduced to address the points raised by the Court in that judgment.

The second decision did more than invalidate a decision. The Court stressed that standard contractual clauses and other Article 46 tools do not operate in a vacuum, and that exporters may need supplementary measures. The EDPB guide for small business describes the point: the exporter has to check, transfer by transfer, whether the laws or practices of a non-EEA country weaken the safeguards in the Article 46 tool, for example through legislation that imposes access to data. That check is now a routine part of a transfer file, and the EDPB's Recommendations 01/2020 on measures that supplement transfer tools set out the method.

## What the Data Privacy Framework covers

On 10 July 2023 the Commission adopted an adequacy decision covering the EU-US Data Privacy Framework. Thanks to that decision, personal data can move freely out of the EU and reach companies in the United States that take part in the framework. The decision is an adequacy decision under Article 45, so it removes the need for a specific authorisation or a further transfer safeguard for those recipients.

The safeguards behind the decision are specific. The Commission's page says the US instruments introduced binding safeguards so that US intelligence agencies can access data only as far as necessary and proportionate, and set up an independent and impartial redress mechanism to handle complaints from Europeans about the collection of their data for national security purposes. Those national security safeguards, and the redress mechanism in particular, cover every data transfer under the GDPR to companies in the US, whatever transfer mechanism is used. The page adds that this also makes it easier to rely on other tools, including standard contractual clauses and binding corporate rules.

That last sentence is often missed. The Data Privacy Framework is not only a route for participating companies. Its safeguards also improve the position of an exporter that relies on SCCs or BCRs to send data to a US company that is not in the framework, because the national security access question is addressed by the same US commitments.

Two limits remain. The decision covers commercial organisations that participate in the framework, not every US recipient. And a participating company that sends data onward to a sub-processor outside the United States has to handle the onward transfer under Chapter V like any other exporter.

## Derogations under Article 49

Article 49 is the third route, after adequacy and appropriate safeguards, and it is meant to be narrow. Article 49(1) lists the situations in which a transfer may take place: explicit consent after the person has been informed of the possible risks of the transfer because there is no adequacy decision and no appropriate safeguards; necessity for a contract between the person and the controller or for pre-contractual steps at the person's request; necessity for a contract concluded in the person's interest between the controller and another person; important reasons of public interest recognised in Union or Member State law; legal claims; vital interests of the person or another person where the person is physically or legally incapable of consent; and transfer from a register that Union or Member State law intends to provide information to the public. That register must be open to the public in general or to people who can show a legitimate interest, and the transfer must stay within the conditions set by law.

A second subparagraph adds a route for compelling legitimate interests when none of the first list applies. The conditions are cumulative: the transfer must not be repetitive, must concern only a limited number of data subjects, must be necessary for compelling legitimate interests not overridden by the person's interests or rights, and must be accompanied by suitable safeguards after an assessment of all the circumstances. The controller must inform the supervisory authority and tell the data subject about the transfer and the interests relied on. Article 49(3) says the derogations in the first subparagraph do not apply to activities carried out by public authorities in the exercise of their public powers.

The EDPB guide for small business describes Article 49 as having an exceptional nature. The derogations must be interpreted so that they do not contradict that nature, cannot become the rule in practice, and are restricted to specific situations. A necessity test applies to each. The guide also stresses that derogations do not replace the rest of the GDPR: the exporter still needs a lawful basis for the communication, security measures, data minimisation and a processor contract where relevant. For the compelling legitimate interests route, Article 49(6) requires the controller or processor to document the assessment and suitable safeguards in the records under Article 30.

## Requests from third-country authorities: Article 48

Article 48 addresses a different problem: a judgment of a court or tribunal or a decision of an administrative authority in a third country that orders a controller or processor to hand over or reveal personal data. Article 48 says a third-country judgment or administrative decision can be recognised or enforced only when an international agreement, for example a mutual legal assistance treaty, connects the requesting country with the EU or a Member State. Other Chapter V grounds remain available.

For Maison Lumen, the regulator's letter is not by itself a lawful ground for disclosure. The company should check whether an international agreement covers the request, whether a Chapter V route applies, and whether the request is valid under the applicable law. The EDPB has adopted Guidelines 02/2024 on Article 48 GDPR, and the Commission's page points to the December 2016 EU-US data protection umbrella agreement for transatlantic law enforcement cooperation, which contains data protection rules for exchanges between criminal law enforcement authorities.

## Transfer impact assessments and supplementary measures

A transfer impact assessment is the documented check that the tool works in the destination country. The EDPB Recommendations 01/2020 on measures that supplement transfer tools set out a method: know your transfers; identify the transfer tool; assess whether the tool is effective in the destination country's law and practice; identify and adopt supplementary measures where needed; take any formal procedural steps the supplementary measure requires; and monitor and re-evaluate. The SCCs require a transfer impact assessment that documents the specific circumstances, the laws in the destination country and the additional safeguards put in place.

Supplementary measures can be technical, organisational or contractual. The assessment should record what the law in the destination country allows authorities to access, what the tool already provides, what gap remains and which measure closes it. A common failure is a template assessment that describes the vendor's security certifications but says nothing about government access.

| Measure type | Example | What it addresses |
|---|---|---|
| Technical | Encryption where the keys stay in the EU | Access to stored data by the destination country |
| Organisational | A challenge process for access requests, with published transparency reports | The exporter's response to a request from an authority |
| Contractual | Clauses that require notification and challenge of unlawful requests | The relationship between exporter and importer |
| Transfer design | Splitting data so the destination only sees pseudonymised records | The value of the data to an authority |

The table is a prompt, not a menu. The measure has to answer the specific legal risk recorded in the assessment, and the assessment has to be revisited when the law or the vendor's sub-processor chain changes.

## A worked assessment for Maison Lumen

1. Confirm the transfer. Maison Lumen is subject to the GDPR, discloses customer data to a US organisation, and the recipient is outside the EEA. All three EDPB criteria are met.
2. Check the Data Privacy Framework list. Is the vendor a US commercial organisation participating in the framework? If yes, the adequacy decision covers the transfer to that entity. If no, the decision does not help.
3. Rebuild the contract. The Privacy Shield is invalid and cannot be relied on. If the vendor is in the framework, the contract still needs the Article 28 terms for the processing. If the vendor is not in the framework, use SCCs and complete the transfer impact assessment the clauses require.
4. Assess the destination and add measures. Record the US legal framework, the access rules, the redress mechanism and any remaining risk. Identify technical measures such as encryption where the keys stay in the EU, or organisational measures such as a challenge process for access requests.
5. Answer the regulator's letter. Check whether an international agreement covers the request, whether any Chapter V route applies, and whether the request meets the legal requirements. Do not treat the letter as a transfer ground on its own.
6. Document the decision in the record of processing activities and review it at each contract renewal or legal change.

:::warning A vendor's DPF badge is not a full answer

The Data Privacy Framework adequacy decision covers transfers to companies that participate in the framework, and the Commission page states that participation is limited to commercial organisations. A vendor's badge on its website does not prove that the specific legal entity receiving your data is on the list, nor that a sub-processor outside the United States is covered. Check the entity name, the processing purpose and the onward transfer chain. If the vendor leaves the framework, the decision no longer covers it and the transfer needs another Chapter V route from that point.

:::

:::exam-lens Sorting the route, the tool and the derogation

This objective asks you to distinguish the three transfer routes and the limits of each. An adequacy decision, including the Data Privacy Framework for participating US companies, is a Commission decision and needs no specific authorisation. Appropriate safeguards under Article 46 are a tool the exporter puts in place and must satisfy the enforceable rights and effective remedies condition. Derogations under Article 49 are exceptions for specific situations and cannot become the rule. Article 48 is not a transfer ground; it controls when a third-country judgment or administrative decision can be recognised or enforced. Common confusions include treating Article 49 consent as ordinary consent, treating a Data Privacy Framework badge as covering every US recipient, and assuming that signing SCCs ends the assessment. Since Schrems II the exporter must verify the destination country's law and add supplementary measures where the tool is not effective on its own.

:::
