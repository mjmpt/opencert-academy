---
id: cippe-l-4B
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4B]
title: "Accountability and the controller's obligations"
summary: "Explains the accountability duty in Articles 5(2) and 24, how controller, joint controller and processor roles divide responsibility, and what an evidence-based accountability programme contains."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["in order to be able to demonstrate compliance with this regulation", "the controller shall implement appropriate technical and organisational measures", "the controller or processor should maintain records"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-072020-concepts-controller-and-processor-gdpr_en
    title: "Guidelines 07/2020 on the concepts of controller and processor in the GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 07/2020 on the concepts of controller and processor in the gdpr"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/principles-gdpr_en
    title: "Principles of personal data processing under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["accountability", "it is a company/organisation's responsibility as controller"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations_en
    title: "Information for business and organisations, European Commission"
    checked: 2027-01-01
    expect: ["obligations of companies and organisations", "principles of the gdpr"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Brightwell Foods supplier audit

Brightwell Foods sells chilled meals to supermarkets in four countries. After a delivery error exposes a customer list, its largest retailer sends a 40-question assurance questionnaire: show your policies, your record of processing, your processor contracts, your training records and evidence that someone is accountable. The new chief operating officer wants a one-page statement saying the company complies with the GDPR. The privacy lead has to explain why a statement is not evidence and what the controller actually has to put in place under Articles 5(2) and 24.

:::

## Accountability is a duty to show, not a claim

Article 5(2) makes the controller responsible for compliance and requires it to be able to demonstrate that compliance. Article 24 gives that duty shape. The controller must implement appropriate technical and organisational measures so that processing meets the regulation and so that the controller can show it does, after weighing the processing's nature, scope, context and purposes, and the risks to individuals. Those measures must be reviewed and updated when needed.

The European Commission's principles page lists accountability as one of the core principles and states that this is the responsibility of the company or organisation as controller. The practical consequence is that a privacy notice, a signed policy or a statement in an annual report does not demonstrate anything by itself. Evidence comes from records, decisions, tests and reviews that show what the organisation did and when.

Accountability is also proportionate. Article 24(2) requires appropriate data protection policies where that is proportionate to the processing. A small clinic and a bank do not need the same volume of documents, but both need a defensible decision trail. Article 24(3) allows approved codes of conduct or certification mechanisms to be used as an element of demonstrating compliance. They are an element, not a complete answer.

## The controller is the anchor

Article 4(7) defines the controller as the person or body that determines the purposes and means of processing, alone or jointly with others. The EDPB's topic page on controller and processor puts the point directly: controllers and processors are the actors responsible for compliance, the controller decides the purpose and means, and the processor processes on the controller's behalf.

The controller cannot outsource its accountability by hiring a vendor. Article 24 places the responsibility for the measures on the controller. Article 28 requires the controller to use only processors that give sufficient guarantees and to put a contract in place. The processor has its own duties, including acting on documented instructions, assisting with data subject rights and notifying breaches. If a processor decides the purposes and means for part of the processing, Article 28(10) treats it as a controller for that part.

## Joint controllers and processors

Where two or more controllers jointly determine purposes and means, Article 26 makes them joint controllers. They must determine their respective responsibilities transparently by an arrangement, unless law fixes the allocation. The arrangement must reflect their roles toward data subjects, and its essence must be made available to them. Whatever the arrangement says, a data subject may exercise rights against each controller.

For a processor, Article 28(3) requires a contract or other legal act that sets out the subject matter, duration, nature and purpose of processing, the data types and categories of data subjects, and the controller's obligations and rights. Article 28(9) requires that contract or other legal act to be in writing, including in electronic form. The contract must cover processing on documented instructions, confidentiality, security, sub-processor rules, assistance with rights and other obligations, deletion or return at the end, and information and audit rights. Sub-processors need prior specific or general written authorisation, and a general authorisation requires notice of intended changes so the controller can object.

The EDPB's Guidelines 07/2020, which set out its reading of controller and processor concepts, explain how to apply these roles when several parties design a processing operation. The label in a contract is not decisive. Look at who really decides why the data is processed and how. Brightwell, for example, may use a delivery platform that also uses the data for its own analytics. That decision can make the platform a controller for that separate use, even if the contract calls it a processor.

## What an accountability programme contains

An accountability programme is the set of documents, controls and reviews that lets the controller answer who decided what, on which basis, with which safeguards and how it checked. The table lists the core parts and the evidence they produce.

| Component | What it shows | Evidence a reviewer may ask for |
|---|---|---|
| Policies and governance | Article 24(2) measures and ownership | Policy versions, owner, approval date, training completion |
| Record of processing | Article 30 map of activities | Current record, update date, purposes and recipients |
| Lawful basis register | Article 6 decision per activity | Basis selected, reasoning, review date |
| Risk and DPIA file | Article 35 assessment of high-risk processing | Assessment, DPO advice, mitigations, review trigger |
| Vendor contracts | Article 28 allocation and controls | Signed contracts, sub-processor list, audit reports |
| Rights and breach logs | Chapter III and Article 33(5) handling | Requests, responses, breach record, lessons learned |
| Monitoring and audit | Article 24(1) review and Article 32(1)(d) testing | Test results, audit report, corrective actions closed |

The rows connect. A policy that says data is deleted after two years is not evidence if the record of processing shows no retention period and no deletion job exists. A DPIA that lists a mitigation is not evidence if no test confirms the control works.

## Risk-based measures and proportionality

Article 24(1) asks the controller to weigh the nature, scope, context and purposes of processing against the likelihood and severity of risks to individuals. A payroll system and a children's learning app carry different risks and justify different measures. The EDPB's small business guide makes the same point for security: controllers and processors adapt measures to the context, taking account of the state of the art and the risk.

Proportionality does not excuse gaps in the basics. Every controller needs a lawful basis for each purpose, a record of processing, a way to handle rights requests, a breach process and contracts with processors. What changes with risk is the depth of assessment, the frequency of testing and the seniority of oversight.

## Responding to a regulator or a customer audit

Article 31 requires the controller and processor to cooperate with the supervisory authority on request. Article 30(4) requires the record of processing to be made available to the supervisory authority on request. Article 33(5) requires breach documentation that lets the authority verify compliance. Article 28(3)(h) gives the controller audit and information rights over the processor.

When the retailer's questionnaire arrives, treat it as an evidence request rather than a writing exercise. Confirm the scope and the deadline. Assign one owner. Pull the current record, policies and contracts. Check that each answer matches the document rather than the other way round. Where a gap exists, state the gap and the remediation date. Log the request and the response. This sequence is also what a supervisory authority will expect to see if it asks similar questions later.

:::warning A policy is not the programme

A policy says what should happen. Accountability asks what did happen and how you know. A signed policy with no training records, no vendor contract review and no retention log will not demonstrate compliance. Pair every policy with an owner, a date, a sample of evidence and a review trigger.

:::

## A worked review for Brightwell

1. List every processing activity and name the controller, any joint controller and each processor. Check the facts against the contract labels.
2. Confirm a lawful basis for each purpose and record the reasoning. Flag any activity where the team is relying on consent out of habit.
3. Check every processor contract for the Article 28(3) terms and the sub-processor authorisation route.
4. Confirm the Article 30 record is current, including transfers, retention periods and security measures.
5. Sample the evidence: two rights requests, one breach log entry, one vendor audit and one training report. Note what the sample does not prove.
6. Set a review cycle. Assign the next review date and the person who will report exceptions to management.

:::exam-lens Responsibility, role and evidence

This objective asks you to separate who is responsible, what they must do and how they show it. The controller carries the accountability duty under Article 24 even when a processor does the work. Joint controllers share the purpose and means decision and must make the essence of their arrangement available. A processor acts on documented instructions and must not become a controller by choosing purposes. Common confusions include treating a processor contract as a transfer of liability, assuming a certification proves full compliance, and accepting a policy document as evidence that controls operate. A scenario may ask what the controller should produce first; pick the record or measure that shows the decision was made and is reviewed.

:::
