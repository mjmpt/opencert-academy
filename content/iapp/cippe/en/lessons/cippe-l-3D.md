---
id: cippe-l-3D
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3D]
title: "Why transfers are restricted: Chapter V and adequacy"
summary: "Explains the Chapter V restriction in Article 44, what counts as a transfer, how Article 45 adequacy decisions are adopted and reviewed, and how adequacy differs from appropriate safeguards."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["any transfer of personal data which are undergoing processing", "a transfer of personal data to a third country or an international organisation may take place where the commission has decided"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/international-dimension-data-protection/adequacy-decisions_en
    title: "Data protection adequacy for non-EU countries, European Commission"
    checked: 2027-01-01
    expect: ["the european commission has the power to determine, on the basis of article 45", "the commission is required to periodically review the adequacy decisions"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/international-dimension-data-protection_en
    title: "International dimension of data protection, European Commission"
    checked: 2027-01-01
    expect: ["rules on international data transfers", "adequacy decisions"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/international-data-transfers_en
    title: "International data transfers, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["transfers of personal data to countries outside of the european economic area", "the edpb has identified the following three cumulative criteria"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A payroll migration in Lisbon

Mercado Sul is a Portuguese supermarket group with 4,200 employees. Its payroll team plans to move the monthly payroll run to a shared service centre in Manila. The vendor's contract says the platform is hosted in the Philippines, with support staff in the United States and backups in Ireland. The HR director asks whether the Ireland copy settles the question. The privacy lead explains that the transfer analysis must identify the legal entity that receives the data and where it is established. If the platform operator or another recipient is in the Philippines, a Chapter V route is needed before access. The US support access needs separate analysis only if a distinct US organisation receives the data; employees of the same legal entity accessing it from the US do not create a second transfer under the EDPB's three criteria, although the access location still belongs in the risk and security assessment.

:::

## Why Chapter V exists

The GDPR does not stop at the border. Article 44 covers personal data that are being processed, or that will be processed after a move to a third country or an international organisation. Such a transfer is allowed only when the conditions in Chapter V are met, and that includes onward transfers. The chapter's purpose is stated in the same article: to ensure that the level of protection guaranteed by the regulation is not undermined.

Chapter V sits on top of the rest of the GDPR. The EDPB guide for small business makes this explicit: the transfer conditions are an additional requirement to the basic processing principles, the lawful basis, security, data minimisation and, where the recipient is a processor, a contract. A valid set of standard contractual clauses does not excuse a missing lawful basis, and an adequacy decision does not replace a processor contract.

## What counts as a transfer

The GDPR does not define a transfer. The EDPB has identified three cumulative criteria, set out in the guide for small business. A transfer outside the EEA occurs where:

1. The controller or processor falls within the GDPR for that processing.
2. That controller or processor passes personal data to another organisation, or otherwise gives that organisation access to it.
3. That other organisation is in a country outside the EEA or is an international organisation.

All three must be present. A processor in Frankfurt is not a transfer. A support engineer in the Philippines who can open a ticket containing employee data is a transfer even if no file is sent, because the data are made available to another organisation. Access by employees of the same legal entity from a third country does not by itself meet the separate-organisation criterion, so it is not a second transfer under this test. The access location still matters for security and the risk assessment. The EEA for this purpose is the EU plus Iceland, Liechtenstein and Norway.

## Adequacy under Article 45

Article 45 lets the Commission decide that an adequate level of protection exists in a third country, in a territory, in one or more named sectors of a third country, or in an international organisation. Where such a decision exists, a transfer may take place and requires no specific authorisation. The Commission's page on adequacy puts the effect plainly: personal data can flow from the EU, and from Norway, Liechtenstein and Iceland, to that country without any further safeguard being necessary, and transfers are treated like transmissions inside the EU.

The assessment is broad. Article 45(2) requires the Commission to weigh the rule of law; respect for human rights and basic freedoms; the relevant laws, including those on public security, defence, national security and criminal law; and how far public authorities can reach personal data. It also considers whether data subject rights can be enforced and whether administrative and judicial redress works in practice, whether one or more independent supervisory authorities exist and operate effectively with enough enforcement power, and what international commitments the country or organisation has made.

The procedure has four steps, as the Commission describes it: a proposal from the Commission, an opinion of the European Data Protection Board, approval from representatives of EU countries, and adoption of the decision by the Commission. The European Parliament and the Council may at any time ask the Commission to maintain, amend or withdraw the decision on the ground that it exceeds its implementing powers.

## Review, suspension and the current list

An adequacy decision is not permanent. Article 45(3) requires a mechanism for periodic review at least every four years, taking account of relevant developments. Article 45(4) requires the Commission to monitor developments on an ongoing basis. If the Commission finds that a country no longer ensures adequate protection, Article 45(5) lets it repeal, amend or suspend the decision without retroactive effect. Article 45(7) preserves transfers under Articles 46 to 49 after such a decision.

The Commission's adequacy page lists the countries and territories recognised as providing adequate protection. As at the date of that page, the list includes Andorra, Argentina, Brazil, Canada (for commercial organisations), the Faroe Islands, Guernsey, Israel, the Isle of Man, Japan, Jersey, New Zealand, the Republic of Korea, Switzerland, the United Kingdom, Uruguay, the European Patent Organisation, and the United States for commercial organisations that take part in the EU-US Data Privacy Framework. The page notes that the United Kingdom decision was amended in December 2025, when the Commission renewed it once under the GDPR and once under the Law Enforcement Directive.

Two limits are easy to miss. First, apart from the United Kingdom decision, law enforcement exchanges fall outside these adequacy decisions and follow the Law Enforcement Directive instead. Second, an adequacy decision can be limited to a sector or a territory, which is how the United States appears on the list: it covers commercial organisations that participate in the Data Privacy Framework, not every recipient in the country.

| Route | What it needs | Effect |
|---|---|---|
| Adequacy decision under Article 45 | A Commission decision covering the country, territory, sector or organisation | Transfer may take place without specific authorisation or further transfer safeguards |
| Appropriate safeguards under Article 46 | A tool such as SCCs, BCRs, a code or a certification, plus enforceable rights and effective remedies | Transfer may take place without specific authorisation for the tools in Article 46(2) |
| Authorised safeguards under Article 46(3) | Ad hoc clauses or administrative arrangements approved by a supervisory authority | Transfer allowed after authorisation |
| Derogation under Article 49 | A specific situation listed in the article, interpreted narrowly | Transfer allowed in that situation only |

## Adequacy compared with appropriate safeguards

The difference is where the protection comes from. With adequacy, the Commission has assessed the destination country's legal system and the transfer relies on that assessment. With appropriate safeguards, the exporter builds protection into the relationship through a contract, internal rules, a code or a certification, and must show that enforceable data subject rights and effective legal remedies are available.

Adequacy also removes the need to negotiate a transfer clause for each relationship. That is why a group will prefer a country with an adequacy decision for a high-volume payroll or analytics flow, and why the list is reviewed whenever a vendor moves hosting. Appropriate safeguards remain available when there is no adequacy decision, and the two routes can be combined: a transfer to a US company participating in the Data Privacy Framework may rely on the decision, while a transfer to a non-participating company needs another route.

## Worked assessment for Mercado Sul

1. Map the recipients and locations. Payroll data goes to the platform in the Philippines, may be accessed by support staff in the United States, and is backed up in Ireland. Ireland is inside the EEA and raises no Chapter V question.
2. Check the Philippines. Is there an adequacy decision? The Commission list does not include it, so Article 45 is not available.
3. Identify the legal entity that receives or accesses the data from the United States. If a separate US affiliate is the importer and participates in the EU-US Data Privacy Framework, the adequacy decision covers that recipient. If US support is provided by employees of the same Philippine recipient, their location alone does not create another transfer, but assess the access location and the applicable legal and security risks.
4. Choose a tool for the Philippines. Standard contractual clauses between Mercado Sul and the vendor are the usual route, with a transfer impact assessment and any supplementary measures the assessment shows are needed.
5. Confirm that the Article 28 processor contract covers the same flow, and that the security measures and retention match the payroll purpose.
6. Record the decision in the record of processing activities and in the transfer inventory, and review it when the vendor changes hosting or the adequacy list changes.

:::warning An adequacy decision does not travel with the data

An adequacy decision covers transfers to a recipient in the country or sector it names. If the payroll vendor in an adequate country sends the data on to a sub-processor in a country without a decision, the onward transfer needs its own Chapter V route. Article 44 applies the chapter to onward transfers in express terms. Read the vendor's sub-processor list, not just its headquarters address, and put the onward transfer obligations in the contract.

:::

:::exam-lens Choosing between adequacy and safeguards

This objective asks you to distinguish a transfer that relies on a Commission decision from one that relies on a tool the exporter puts in place. An adequacy decision removes the need for specific authorisation and further transfer safeguards, but it does not remove the lawful basis, the processor contract or the security rules. A data centre in Ireland does not settle the question when support staff in a third country can reach the data: the Ireland copy does not answer the question about the support access. Common confusions include treating an adequacy decision as permanent, treating a sectoral adequacy decision as covering every recipient in the country, and forgetting that the law enforcement sector is excluded from most adequacy decisions. Another trap is the idea that a transfer to a processor is not a transfer at all because the exporter remains the controller. It is still a disclosure to another organisation and needs a Chapter V route.

:::
