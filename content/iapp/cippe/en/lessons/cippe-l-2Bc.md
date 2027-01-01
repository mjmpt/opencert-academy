---
id: cippe-l-2Bc
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2B]
title: "Vendor management, data sharing and third-party risk"
summary: "Shows how to run vendor due diligence, allocate controller and processor duties in Article 28 contracts, manage sub-processors, and handle transfers when a supplier processes data outside the EEA."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the controller or processor should maintain records", "standard data protection clauses"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-072020-concepts-controller-and-processor-gdpr_en
    title: "Guidelines 07/2020 on the concepts of controller and processor in the GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 07/2020 on the concepts of controller and processor in the gdpr"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/international-data-transfers_en
    title: "International data transfers, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["transfers of personal data to countries outside of the european economic area", "the edpb has identified the following three cumulative criteria", "data transfers on the basis of appropriate safeguards"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations_en
    title: "Information for business and organisations, European Commission"
    checked: 2027-01-01
    expect: ["obligations of companies and organisations"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Kestrel Outdoor loyalty platform

Kestrel Outdoor, a camping retailer, selects a customer loyalty platform to replace its in-house email list. The platform is run by a US-headquartered vendor, stores profiles in Frankfurt, and uses support staff in India to answer configuration tickets. The vendor's standard contract allows subcontractors, mentions security in one paragraph and says nothing about audits or deletion. With launch set for three weeks, procurement asks the privacy team to approve the contract. The privacy lead needs a vendor record that answers the role, the contract duties and the transfer route.

:::

## The vendor question starts with the role

Before writing a clause, settle what the supplier is doing. Under Article 4(7), the controller determines the purposes and means of processing, alone or jointly with others. Under Article 4(8), a processor handles personal data for a controller. EDPB Guidelines 07/2020 apply those definitions to the facts of a relationship.

A supplier that only follows the customer's instructions on purposes, fields, retention and recipients is a processor. A supplier that sets its own purpose for part of the data is a controller for that part. Article 28(10) states that consequence, as lesson 2Ab explains. Two controllers that jointly determine purpose and means are joint controllers under Article 26.

For Kestrel, the platform runs loyalty profiles for the retailer's stated purpose, which points to a processor role. If the vendor also uses those profiles for its own benchmark reports, it becomes a controller for that use and needs its own legal basis. When Kestrel shares data with a delivery company or partner acting for its own purposes, that recipient is a separate controller with its own basis and transparency duty.

## Due diligence before signature

Article 28(1) requires the controller to rely only on processors whose guarantees are strong enough to support suitable technical and organisational measures, so that processing meets the GDPR and protects data subjects' rights. Due diligence tests that condition before signing and at review.

1. Identify the service, data categories and data subjects.
2. Map storage, access and support locations, including remote access.
3. Request the sub-processor list and change notification process.
4. Review audit reports and certifications for scope and date.
5. Check breach reporting, rights assistance, and deletion or return at exit.
6. Record the decision, gaps accepted and remediation owners.

The European Commission's business portal places data security and breach notification among the obligations of companies and organisations.

## Allocating duties in the Article 28 contract

Article 28(3) requires a binding contract or other legal act between controller and processor. Article 28(9) adds the written-form requirement, including electronic form. Lesson 2Ab covers the content required by Article 28(3); here, check the vendor clauses against the specific duties in the table below.

| Duty | Article 28 | Contract check |
|---|---|---|
| Documented instructions | 28(3)(a) | Processing only on documented instructions, including transfers |
| Confidentiality | 28(3)(b) | Staff bound by confidentiality or statute |
| Security | 28(3)(c) | Article 32 measures and assistance |
| Sub-processors | 28(2), 28(3)(d), 28(4) | Authorisation, flow-down, liability for the chain |
| Data subject rights | 28(3)(e) | Assistance with access, rectification, erasure |
| Breach and impact work | 28(3)(f) | Assistance with Articles 32 to 36 |
| Exit | 28(3)(g) | Deletion or return at the controller's choice |
| Audit and evidence | 28(3)(h) | Information and audits or inspections by the controller or its auditor |

Two clauses are often missing from standard vendor terms. Article 28(3)(g) requires the processor to delete or return all personal data at the controller's choice and delete existing copies unless law requires retention. Article 28(3)(h) requires it to make available the information needed to demonstrate compliance and allow audits or inspections by the controller or an auditor it mandates. The closing sentence of Article 28(3) also requires the processor to tell the controller if an instruction infringes the GDPR.

## Sub-processors and the chain

Article 28(2) prohibits a processor from engaging another processor without the controller's prior specific or general written authorisation. Where authorisation is general, the processor must tell the controller about any intended addition or replacement so the controller can object. Article 28(4) requires the same obligations to flow down by contract and keeps the initial processor fully liable if the sub-processor fails.

A sub-processor register lists each subcontractor, its service, the countries where it processes or accesses data, the contract date and the review date. For Kestrel, an Indian support team employed by the same vendor is not a separate sub-processor, but its access still belongs in the data flow map and the transfer analysis. A separate support company is a sub-processor and needs flow-down terms.

## Transfers when the vendor is outside the EEA

Chapter V restricts transfers of personal data to countries outside the European Economic Area and to international organisations. The EDPB small business guide notes that such transfers are common in trade and that the GDPR aims to keep protection equivalent to the level inside the EEA.

Lesson 3D sets out the three cumulative criteria the EDPB uses to identify a transfer. For Kestrel, first identify the legal entity that receives or can access the data. Making data available to a non-EEA vendor entity can be a Chapter V transfer even when the profiles are stored in Frankfurt. Support access by employees of that same entity from India does not by itself create a second transfer to a separate importer, but the access location belongs in the security and transfer risk assessment. Access by an Indian affiliate would require a separate transfer analysis. Where the recipient acts as a processor, the controller still needs an Article 28 contract.

There are two main routes and one exception. An adequacy decision adopted by the European Commission lets data flow to the covered country or organisation without further transfer safeguards, though the rest of the GDPR still applies. In the absence of adequacy, Article 46 appropriate safeguards include standard data protection clauses, binding corporate rules, codes of conduct, certification and ad hoc clauses, and must give data subjects enforceable rights and effective remedies. Article 49 derogations are exceptional.

| Route | When it fits | Key condition |
|---|---|---|
| Adequacy decision | Destination country or sector is covered | Check scope and that it remains in force |
| Standard contractual clauses | Most controller to processor transfers | Signed clauses plus a destination law assessment |
| Binding corporate rules | Transfers inside a multinational group | Approved rules binding all group entities |
| Derogations | Occasional, specific situations | Exceptional use, not a routine route |

The EDPB guide records that the Court of Justice stressed the possible need for supplementary measures after the Schrems II judgment, because transfer tools do not operate in a vacuum. Exporters must check case by case whether the law or practice of the destination country undermines the safeguards. Standard contractual clauses are a transfer tool, not a substitute for the Article 28 contract.

## A vendor onboarding decision sequence

The Kestrel file can be closed in order:

1. Classify the vendor role for each purpose and write the reason.
2. List the data, data subjects, storage and remote access locations.
3. Choose the transfer route for every location outside the EEA.
4. Complete due diligence on security, sub-processors, breach handling and exit.
5. Sign an Article 28 contract, or an Article 26 arrangement for joint control.
6. Add the vendor to the Article 30 record and the review calendar.
7. Test one data subject request and one deletion scenario before go-live.

:::warning The standard terms trap

A vendor's standard data protection addendum often looks complete because it is long. Check it against Article 28(3) line by line. Silence on sub-processor changes, audit rights or deletion at exit is a gap the controller has to negotiate, not a risk the vendor absorbs. A security certificate proves that an auditor reviewed a scope on a date, not that the vendor will report a breach promptly or return the data at exit.

:::

:::exam-lens Who decides, who hosts, who transfers

For each supplier, identify the role, the Article 28 or 26 arrangement, the legal entity receiving data, and any Chapter V transfer route. Separate the role question from the contract question and the transfer question. A processor follows the controller's purpose and needs an Article 28 contract. Joint controllers share the purpose and need an Article 26 arrangement. A supplier using data for its own purpose is a controller for that use under Article 28(10). For transfers, separate adequacy, appropriate safeguards and derogations, and remember that standard contractual clauses do not replace the processor contract. Common confusions include assuming EU storage removes the transfer question when support access comes from outside the EEA, and treating general sub-processor authorisation as permission to change subcontractors without notice.

:::

## Closing the Kestrel review

Kestrel keeps the vendor as a processor for loyalty profiles, signs an Article 28 contract with the missing audit, deletion and sub-processor notice clauses, and adds the support access in India to the transfer assessment. The parties sign the appropriate Commission-adopted standard contractual clauses for the identified importer, and the assessment records the destination law and access controls on support accounts. The launch proceeds on the revised date.
