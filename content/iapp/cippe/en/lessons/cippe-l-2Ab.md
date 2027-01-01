---
id: cippe-l-2Ab
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2A]
title: "Controllers, processors, joint controllers and pseudonymisation"
summary: "Explains how to allocate controller, processor and joint controller roles from the facts of a processing operation, what Article 26 and Article 28 require, and where pseudonymisation fits as a safeguard."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the controller shall implement appropriate technical and organisational measures", "the controller or processor should maintain records"]
  - url: https://www.edpb.europa.eu/topics/key-gdpr-concepts/controllerprocessor_en
    title: "Controller/processor, EDPB topic page"
    checked: 2027-01-01
    expect: ["controllers and processors are the actors responsible for compliance", "the controller, alone or jointly with other controllers, decides the purpose and means", "the processor processes personal data on behalf of the controller"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-072020-concepts-controller-and-processor-gdpr_en
    title: "Guidelines 07/2020 on the concepts of controller and processor in the GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 07/2020 on the concepts of controller and processor in the gdpr"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ['data controllers need to rely on a "legal basis" in order to process personal data lawfully']
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northwind Bank rewards app

Northwind Bank plans a rewards app with two partners. A marketing agency designs the offers and chooses which customer segments to target. A cloud analytics vendor hosts the scoring model and stores the transaction feed. Northwind sets the purpose, approves the retention period and signs the customer notice. Procurement sends one contract template to both partners and calls each of them a processor, but the agency selected the segments on its own initiative and the vendor wants to reuse the feed to improve its own product. The roles have to be settled from what each party actually decides, not from the template.

:::

## Roles follow decisions, not labels

The GDPR splits responsibility between two main actors. Under Article 4(7), the controller is the body that sets the purposes and means of processing personal data, either alone or with other parties. Under Article 4(8), the processor is the body that processes personal data on behalf of the controller. The EDPB topic page says controllers and processors are the actors responsible for compliance. It explains that the controller decides the purpose and means, alone or together with other controllers, and that a processor handles personal data on the controller's behalf.

A law can also fix the purposes and means. For a private contract, the role comes from the facts. Calling a supplier a processor does not make it one if the supplier decides why the data is processed. Article 28(10) makes the consequence explicit: a processor that determines the purposes and means is treated as a controller for that processing. EDPB Guidelines 07/2020 set out the analytical framework.

## Controller or processor: a working test

Write down the decisions for each processing operation, then see which party made them. A party that decides the purpose and the essential means is a controller for that operation. A party that carries out the operation on another's instructions is a processor.

| Decision | Controller | Processor |
|---|---|---|
| Why the data is processed | Chooses the purpose | Follows the customer's purpose |
| Which data and people | Defines the data and data subjects | Uses the dataset it is given |
| Retention | Sets retention and deletion | Deletes or returns as instructed |
| Legal basis and notice | Selects the basis and notice | Relies on the controller's notice |
| Data subject requests | Answers the request | Assists and routes requests |
| Security | Sets the standard | Implements contract measures |
| Own use | May use data for itself | Must not use data for itself |

A processor can choose operational details, such as a backup region, without becoming a controller. The line is crossed when the party decides a purpose of its own or the essential means that shape the outcome for data subjects. Article 28(10) then applies to the processing in question.

## Joint controllers under Article 26

Two or more controllers can share control. Article 26(1) applies where they jointly determine the purposes and means of processing. They become joint controllers and must allocate their responsibilities for compliance in a transparent manner, in particular for data subject rights and the information duties in Articles 13 and 14, by an arrangement unless the law fixes those responsibilities. The arrangement may name a contact point.

Article 26(2) requires the arrangement to reflect their roles towards data subjects, and its essence must be made available to them. Article 26(3) adds that a data subject may exercise rights against each of the controllers, whatever the arrangement says.

For Northwind, the agency that picks customer segments and shapes the offer may be a joint controller with the bank if both shape the purpose and essential means. If it only builds creative assets from a brief, it looks like a processor. If it uses the data for its own client campaigns, it is a separate controller for that use. Work through the facts in this order:

1. List every party that receives or touches the data.
2. For each, record who chose the purpose and essential means: audience, fields, retention, recipients.
3. Where controllers jointly determine those elements, apply Article 26 and make the essence available to data subjects.
4. Where a party processes only on instructions, apply Article 28 in a written contract.
5. Where a party processes for its own purpose, treat it as a controller with its own Article 6 basis.

## Processor contracts under Article 28

Article 28 governs the controller to processor relationship. The controller may use only processors that provide sufficient guarantees to implement appropriate technical and organisational measures. A processor may not engage another processor without the controller's prior specific or general written authorisation. With general authorisation, the processor must inform the controller of intended changes so it can object.

Article 28(3) requires a contract or other legal act binding the processor to the controller. It must set out the subject matter and duration, the nature and purpose of processing, the type of personal data, the data subject categories involved, and the controller's obligations and rights, and impose specific duties on the processor.

| Article 28(3) duty | Contract question |
|---|---|
| Process only on documented instructions | How does the vendor record instructions and escalate a doubtful one? |
| Confidentiality of authorised staff | Who can access the data, and under what commitment? |
| Security under Article 32 | Which measures are listed, and how are they reviewed? |
| Sub-processors | Is authorisation specific or general, and how are changes notified? |
| Assistance with data subject rights | How quickly does the vendor route a request? |
| Assistance with Articles 32 to 36 | Does the vendor support breach notification and impact assessments? |
| Deletion or return | What happens to live data, backups and copies? |
| Audit and information | Can the controller audit or receive audit reports? |

Where a processor engages a sub-processor, Article 28(4) requires the same obligations to be imposed by contract. The initial processor remains fully liable to the controller for the sub-processor's performance. Article 28(9) requires the contract to be in writing, including electronic form.

## Pseudonymisation in the role map

Lesson 2A sets out the Article 4(5) definition and explains why a pseudonymised file remains personal data. Here the question is role allocation: the safeguard lowers risk without changing who the controller is. Article 25(1) treats it as a measure that can help meet data protection by design and by default, Article 32(1)(a) lists it among security measures, and Article 6(4)(e) lists it among safeguards for a compatibility assessment.

Northwind's token plan shows how the roles interact with the safeguard. The bank replaces account numbers with tokens before sending the feed to the analytics vendor and keeps the token vault in a separate restricted system. The feed is still personal data for the bank because the bank holds the key, and the vendor remains a processor while it scores the feed on the bank's instructions.

## Recipients, third parties and disclosure

Article 4 adds two more definitions. A recipient under Article 4(9) is the body to which personal data are disclosed, whether or not it is a third party. Public authorities receiving data in a particular inquiry under law are not recipients. A third party under Article 4(10) is anyone other than the data subject, the controller, the processor and the people authorised under the controller's or processor's direct authority.

The difference matters for records and notices. Articles 13 and 14 require information about recipients or categories of recipients, and Article 30 records require the categories of recipients. A processor can be a recipient because the definition covers disclosure whether or not the party is a third party. When a new supplier appears, ask whether it receives data and, if so, whether it acts on instructions, shares control, or uses the data for itself.

:::predict Northwind's analytics vendor asks to use the transaction feed to train a fraud model it will sell to other banks. It argues the contract calls it a processor. What is its role for that activity?

It is a controller for that activity. It chose a purpose of its own and the means to achieve it, outside the bank's instructions. Article 28(10) treats a processor that determines purposes and means as a controller for that processing. The vendor needs its own Article 6 basis, notice and accountability record.

:::

:::exam-lens Who answers for the processing

This objective asks you to separate four roles. A controller decides the purpose and means. A processor acts on documented instructions and must not set its own purpose. Joint controllers share the determination of purpose and means and arrange their responsibilities under Article 26, while rights can be exercised against each of them. A recipient is any body that receives a disclosure, which can include a processor. Pseudonymisation reduces risk but leaves the data personal. Common confusions include trusting the contract label over the facts, treating a hosting provider as a controller by default, and treating a tokenised file as anonymous.

:::
