---
id: cippe-l-5D
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5D]
title: "Cloud computing and processor chains"
summary: "Explains controller and processor roles in cloud services, the Article 28 contract and sub-processor rules, security and breach duties under Articles 32 to 34, international transfers for cloud data, and how to map a provider's data flows."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the controller shall implement appropriate technical and organisational measures", "any transfer of personal data which are undergoing processing"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-072020-concepts-controller-and-processor-gdpr_en
    title: "Guidelines 07/2020 on the concepts of controller and processor in the GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 07/2020 on the concepts of controller and processor in the gdpr"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["implement appropriate technical and organisational measures to ensure a level of security", "data controllers and processors have to adapt these measures to the context"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/international-data-transfers_en
    title: "International data transfers, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["data transfers on the basis of an adequacy decision", "data transfers on the basis of appropriate safeguards"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/recommendations/recommendations-012020-measures-supplement-transfer_en
    title: "Recommendations 01/2020 on supplementary measures for transfer tools, EDPB"
    checked: 2027-01-01
    expect: ["recommendations 01/2020 on measures that supplement transfer tools"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-052021-interplay-between-application-article-3_en
    title: "Guidelines 05/2021 on the interplay between Article 3 and Chapter V, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 05/2021 on the interplay between the application of article 3"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Elmsworth Health cloud migration

Elmsworth Health runs three hospitals and is moving its appointment system to a software as a service provider. The EU-based provider stores the data in a Member State, but its parent company in the United States supplies engineering support and can access production systems remotely. The provider uses three sub-processors for backups, messaging and analytics. Procurement holds an ISO 27001 certificate and a standard contract that allows sub-processors without notice. The data protection officer asks who is the controller, which Article 28 terms are missing and how the support access is covered.

:::

## Roles in a cloud service

Article 4(7) defines the controller as the party that decides the purposes and means of processing, alone or jointly with others. Article 4(8) defines the processor as the party that processes personal data on behalf of the controller. In a cloud arrangement the labels in the contract are a starting point, not the answer. The EDPB's Guidelines 07/2020, which explain controller and processor concepts under the GDPR, ask you to look at the factual decisions: who chooses why the data is processed, and who chooses how.

A provider often holds more than one role. It is a processor for the customer content it hosts on instructions. It acts as controller where it determines its own billing or telemetry purposes and essential means. It can be a joint controller with the customer for a feature where both determine the purpose and means. Under Article 28(10), a processor that goes beyond instructions and determines purposes and means for a processing activity becomes a controller for that activity.

Cloud service models change the technical split, not the legal test. In infrastructure as a service the customer usually controls the operating system and the application. In software as a service the provider controls more of the stack. In every model, write down the role for each data set and each purpose, because one contract can cover several processing activities with different roles.

## What Article 28 requires in the contract

Article 28(1) requires the controller to use only processors that provide sufficient guarantees to implement appropriate technical and organisational measures. Article 28(9) requires writing, including electronic form. Under Article 28(3) the binding contract or other legal act must specify the subject matter and duration, what the processing covers and why it happens, which kinds of personal data and which groups of people are involved, and what duties and rights the controller has.

Article 28(3) lists the terms that give the contract its substance. The processor must process only on documented instructions from the controller, including for transfers to third countries. If Union or Member State law requires processing, inform the controller beforehand unless that law prohibits notice for important public interests. Bind authorised staff to confidentiality. It must take all measures required by Article 32. It must respect the rules on engaging another processor. It must help the controller answer data subject rights requests. It must help with the obligations in Articles 32 to 36, covering security, breach notification, impact assessments and prior consultation. At the end of the service it must delete or return the data at the controller's choice and delete existing copies unless law requires storage. It must make available the information needed to show compliance and allow audits and inspections. It must also tell the controller immediately if an instruction appears to infringe the GDPR.

Article 28(6) to (8) allows the contract to use standard contractual clauses adopted by the Commission or a supervisory authority. Those clauses are a template for the Article 28 duties, not a substitute for checking how the service actually works.

## Sub-processors and the chain of liability

Article 28(2) prohibits a processor from engaging another processor without prior specific or general written authorisation from the controller. Where the authorisation is general, the processor must inform the controller of any intended changes that add or replace a sub-processor, giving the controller the chance to object. Article 28(4) requires the same data protection obligations to flow down to the sub-processor by contract. It also keeps the initial processor fully liable to the controller for the sub-processor's performance.

That liability rule is the reason a sub-processor list is a live document. A provider that adds analytics or support sub-processors without notice can change the risk profile of the service, the locations where data is accessed and the transfer analysis. Good practice is to require a current list, a change notice period, a right to object and exit, and a flow-down clause that mirrors the Article 28 terms. If a sub-processor is in a third country, the sub-processor also needs a transfer mechanism, and the controller should see it.

## Security and breach handling

Article 32 applies to both controller and processor. The level of security depends on the state of the art, the cost of the measures, the nature and scope of the processing, its context and purposes, and the risk to data subjects. Both parties must implement appropriate technical and organisational measures to reach that level. The article names pseudonymisation and encryption, the ability to ensure ongoing confidentiality, integrity, availability and resilience, the ability to restore access after an incident, and a process for regularly testing and evaluating the measures.

The EDPB guide for small business adds that controllers and processors have to adapt the measures to the context. A backup provider for a hospital needs different controls from a newsletter tool. The contract should state who does what: access control, logging, vulnerability management, encryption key management, backup restoration and incident communication.

Article 33(2) gives the processor a specific duty: once it learns of a personal data breach, it must tell the controller straight away, without undue delay. The controller then decides whether to notify the supervisory authority, within 72 hours where feasible and unless the breach is unlikely to result in a risk, and whether to communicate with data subjects under Article 34. The contract should define the notice channel, the content of the notice and the support the processor will give.

## Transfers in a cloud arrangement

The EU provider is subject to the GDPR for this processing and makes appointment data available to its separate US parent for support. The parent acts as another processor in a third country. That access is a transfer under Chapter V even if the data stay on EU servers. By contrast, access by a travelling employee of the same provider acting under its authority introduces no separate importer. Assess security in either case. See EDPB Guidelines 05/2021, section 2.

The transfer tools are layered. Article 45 allows a transfer where the Commission has decided that a third country, a territory or a sector ensures an adequate level of protection. Article 46 allows a transfer with appropriate safeguards and enforceable data subject rights and remedies, including standard data protection clauses and binding corporate rules. Article 49 derogations apply to specific situations and are not designed for repetitive routine transfers. The EDPB's guide for small business describes the three routes as transfers on the basis of an adequacy decision, appropriate safeguards or derogations.

For cloud services, the analysis has to cover storage locations, support access, sub-processors and onward transfers. Where the safeguards depend on the law of the destination country, the EDPB Recommendations 01/2020 on measures that supplement transfer tools ask for an assessment of third country law and, where needed, supplementary measures. Strong encryption with keys held in the EU can be part of that analysis; it is not a blanket answer for data that must be readable during processing.

## Reading the provider's terms

The table lists the terms to check in a cloud agreement and the red flags that need a follow-up question.

| Term | What to verify | Red flag |
|---|---|---|
| Role | Which party decides purpose and means for each data set | Contract calls the provider a processor for everything |
| Sub-processors | Current list, change notice, right to object, flow-down | General permission with no notice and no list |
| Location | Storage, backups, support access and remote access countries | Region stated only for primary storage |
| Security | Article 32 measures, testing, key management, logging | Certificate only, no description of controls |
| Breach | Notice to controller without undue delay, content, cooperation | Notice within a fixed long period or only after assessment |
| Deletion | Return or deletion at end, backups and copies | Data retained for provider analytics |
| Audit | Information, audits and inspections, reports | No audit right beyond a public certificate |
| Transfers | Mechanism for each third country access, onward transfer terms | Standard clauses signed but no transfer assessment |

## Mapping Elmsworth Health's data flows

1. List every data set in the service: patient records, appointment history, support tickets, logs, backups and billing contacts. Name the purpose for each.
2. Assign the role for each purpose. Elmsworth Health is controller for patient records; the provider is processor for hosting and controller for billing it determines independently. Verify who sets telemetry purposes.
3. List the sub-processors, their functions and their countries. Check that the contract authorises them and gives notice of changes.
4. Compare the contract with Article 28(3). Add any missing term on instructions, confidentiality, security, rights assistance, breach support, deletion, audit or transfer.
5. Check the transfer mechanism for storage, backups, support access and each sub-processor. Document the assessment and any supplementary measure.
6. Verify security and breach terms against Article 32 and Article 33(2). Confirm who monitors, who notifies and how fast.
7. Plan the exit: return format, deletion of primary and backup copies, transition support and evidence of deletion.
8. Set review triggers: new sub-processor, new country, new data category, new feature that changes the role.

## Role, contract and transfer are separate tests

:::predict A cloud provider uses a sub-processor in a third country, and the sub-processor loses a backup tape. The provider tells the hospital that the sub-processor is liable and the hospital should claim against it. Is that correct?

No. Article 28(4) requires the provider to impose the same obligations on the sub-processor, and it keeps the provider fully liable to the controller for the sub-processor's performance. The hospital can look to the provider. The hospital still has its own duties: it needed a lawful transfer mechanism for the third country access, and it should have authorised the sub-processor or received proper notice of the change.

:::

:::warning A certificate does not close the file

An ISO 27001 certificate or a provider's statement that it is GDPR compliant is evidence of a management system or a position, not proof that this processing is lawful. The controller still needs an Article 28 contract with the required terms, a role assessment for each data set, a transfer analysis for every third country access and a record of the security measures. Put the certificate in the file as one input, and answer the Article 28 questions separately.

:::

:::exam-lens Separating role, contract and transfer

For Elmsworth, flag the general permission without advance notice. Require a chance to object to additions or replacements. Include the US parent in the processor inventory alongside the three listed services. Before enabling support, document the instructions, the terms under Article 28 and a valid Chapter V route. Test that the parent cannot open patient records while approval is pending.

:::
