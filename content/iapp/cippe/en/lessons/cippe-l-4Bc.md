---
id: cippe-l-4Bc
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4B]
title: "DPIAs, DPOs, records and audits"
summary: "Matches each accountability instrument to its trigger: the DPIA under Article 35, prior consultation under Article 36, the mandatory DPO under Articles 37 to 39, the Article 30 record and the audit cycle."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["a data protection impact assessment", "the controller and the processor shall designate a data protection officer", "each controller and, where applicable, the controller's representative, shall maintain a record", "the data protection officer is involved, properly and in a timely manner"]
  - url: https://www.edpb.europa.eu/topics/accountability-and-compliance-tools/data-protection-impact-assessment_en
    title: "Data protection impact assessment, EDPB topic page"
    checked: 2027-01-01
    expect: ["data controllers need to carry out a dpia before any processing likely to result in a high risk", "data protection impact assessments (dpia) help organizations identify and manage risks"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/data-protection-officer_en
    title: "Data protection officer, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["what is a dpo and does your organisation need one", "to monitor data protection compliance", "to act as a contact point for the data protection authority"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/data-protection-officer_en
    title: "Data Protection Officer, EDPB"
    checked: 2027-01-01
    expect: ["data protection officer"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Harbor Bank voice biometrics and credit scoring

Harbor Bank plans to replace branch identity checks with voice biometrics and to score loan applicants with an automated model that can decline an application without human review. The compliance manager asks four questions: is a data protection impact assessment required, can the bank launch if residual risk stays high, must a data protection officer be appointed, and what records must be kept for the supervisor. Each question has its own trigger and its own output.

:::

## When a DPIA is required

Article 35(1) requires the controller to carry out a data protection impact assessment before processing where a type of processing, in particular one using new technologies, is likely to pose a high risk to individuals' rights and freedoms. The assessment takes account of the nature, scope, context and purposes of the processing. A single assessment may cover a set of similar operations that present similar high risks.

Article 35(3) lists three cases where a DPIA is required in particular. The first is a systematic and extensive evaluation of personal aspects based on automated processing, including profiling, on which decisions with legal effects or similarly significant effects are based. The second is large-scale processing of special category data or criminal conviction and offence data. The third is systematic monitoring, on a large scale, of an area that is accessible to the public.

Supervisory authorities publish lists of processing that requires a DPIA under Article 35(4), and may publish lists of processing that does not under Article 35(5). The EDPB topic page on the DPIA explains that assessments help organisations identify and manage risks to personal data and that controllers must complete one before processing likely to result in high risk. The EDPB's guidelines on high risk processing give the analytical framework.

For Harbor Bank, both projects hit a listed case. Voice biometrics used for unique identification is biometric data, a special category, processed for every customer at scale. The credit model makes automated decisions with significant effects on applicants. A DPIA is required before the pilot.

## What the assessment contains and who is involved

Article 35(2) requires the controller to seek the advice of the DPO where one is designated. Article 35(7) sets the minimum content: a systematic description of the processing and its purposes, an assessment of necessity and proportionality, an assessment of the risks to individuals, and the measures envisaged to address those risks, including safeguards, security measures and mechanisms to demonstrate compliance.

Article 35(8) requires due account to be taken of approved codes of conduct. Article 35(9) says the controller should seek the views of data subjects or their representatives where appropriate, without prejudice to commercial or public interests or security. Article 35(11) requires a review when the risk changes.

A useful DPIA is not a compliance essay. It should let a reader trace a risk to a control and a control to evidence. For voice biometrics, the risk of a false match leading to account access should connect to a threshold setting, a liveness check, a fallback process and a test result. For the credit model, the risk of an unexplained refusal should connect to the model documentation, the human review route and the explanation given to the applicant.

## Prior consultation

Article 36(1) requires the controller to consult the supervisory authority before processing where a DPIA shows that the processing would pose a high risk if no mitigating measures are taken. Prior consultation is not required for every DPIA. It follows a DPIA that leaves high residual risk.

The supervisory authority must provide written advice within up to eight weeks of receiving the request, a period that may be extended by six weeks for complex processing. If the authority extends the period, it must inform the controller, and where applicable the processor, within one month of receiving the request for consultation and give the reasons for the delay. The authority may use its powers under Article 58 if it considers the intended processing would infringe the regulation.

When consulting, Article 36(3) requires the controller to provide the responsibilities of the controller, joint controllers and processors, the purposes and means, the safeguards, the DPO contact details where applicable, the DPIA and any other information the authority requests. Member State law may impose prior authorisation for public interest processing under Article 36(5).

## The DPO: when the role is mandatory

Article 37(1) requires a DPO in three situations: processing by a public authority or body, except courts acting in a judicial capacity; core activities that involve systematic, regular monitoring of data subjects on a large scale; and core activities that consist of large-scale processing of special category data or criminal conviction and offence data.

The EDPB's small business guide on the DPO explains the same three triggers and unpacks the terms. Core activities are the operations key to achieving the controller's objectives, not ancillary functions such as payroll or standard IT support. Large scale depends on the volume of data, the number of individuals, the duration and the geographic scope. Regular and systematic monitoring includes tracking and profiling online, behavioural advertising and location tracking, and also offline monitoring such as CCTV.

The guide gives examples that help calibrate. A hospital processing patient records as part of its day-to-day care is large scale. A single general practitioner processing patient data is not. A search engine running behavioural advertising is large scale. A processor whose core service is website analytics and targeted advertising must appoint a DPO.

A group may appoint a single DPO if the person is easily accessible from each establishment. The DPO may be a staff member or work under a service contract. Article 37(5) requires designation based on professional qualities, especially a strong grasp of data protection law and practice plus the capacity to carry out the tasks. Article 37(7) requires the controller to publish the contact details and communicate them to the supervisory authority.

## Independence, tasks and conflicts

Article 38(1) requires the controller and processor to ensure the DPO takes part, correctly and without delay, in every matter concerning the protection of personal data. Article 38(2) requires resources, access to data and processing operations, and support for the DPO's expert knowledge. Article 38(3) is the independence core: the DPO must not receive instructions on the exercise of the tasks, must not be dismissed or penalised for performing them, and must report directly to the highest management level.

Article 38(5) binds the DPO by secrecy or confidentiality. Article 38(6) allows other duties but forbids conflicts of interest. The EDPB guide explains that the DPO cannot hold a position that determines the purposes and means of processing. It lists management roles such as chief executive, chief operating officer, chief financial officer, head of human resources, head of IT and managing director as examples of conflicting functions.

Article 39 lists the tasks: inform and advise the organisation and its employees; monitor compliance, including awareness, training and audits; advise on the DPIA and monitor its performance; cooperate with the supervisory authority; and act as the contact point for the authority and for individuals. The EDPB guide also notes that the DPO is often assigned the record of processing operations in practice.

## Records of processing and audits

Article 30(1) requires each controller and, where applicable, its representative to maintain a record of processing activities. The record includes the controller and DPO contact details, the purposes, categories of data subjects and data, recipients, transfers and safeguards, retention periods where possible, and a general description of security measures where possible. Article 30(2) requires processors to keep a record of the processing carried out on behalf of each controller. Article 30(3) requires writing, including electronic form, and Article 30(4) requires the record to be available to the supervisory authority on request.

Article 30(5) exempts organisations employing fewer than 250 people only if the processing is occasional, does not likely result in risk, and does not include special categories or criminal conviction data. The exemption is narrow and conditional.

Audits connect the instruments. Article 32(1)(d) requires a process for regularly testing and evaluating security measures. Article 39(1)(b) includes audits in the DPO's monitoring task. Article 24(1) requires measures to be reviewed and updated. Article 35(11) requires the DPIA to be reviewed when the risk changes.

| Instrument | Trigger | Output |
|---|---|---|
| DPIA | Likely high risk, including the Article 35(3) cases | Risk assessment, controls, DPO advice, review date |
| Prior consultation | Residual high risk after mitigation | Supervisory authority advice before go-live |
| DPO | Public authority, large-scale monitoring or large-scale sensitive data | Designated role, published contact, independent reporting |
| Article 30 record | Processing within scope, subject to the narrow exemption | Written record available to the authority on request |

:::warning A DPIA is not a one-time form

A DPIA is a process and a record. It must be done before processing and reviewed when the risk changes. If the model is retrained, a new data source is added or the purpose shifts, reopen the assessment. Filing the original document and moving on leaves the bank unable to show that the controls still match the processing.

:::

## A worked sequence for Harbor Bank

1. Screen both projects against Article 35(1) and the Article 35(3) cases. Record the conclusion for each.
2. Run the DPIA for voice biometrics and automated credit scoring before the pilot. Seek the DPO's advice and record it.
3. Identify residual high risk. If it remains, prepare the Article 36 prior consultation with the DPIA and the information required by Article 36(3).
4. Confirm the DPO designation, publish the contact details and check that the role has no conflict of interest.
5. Update the Article 30 record with the new purposes, data categories, recipients, transfers, retention and security measures.
6. Set review dates for the DPIA, the model and the security tests. Keep the evidence available for the supervisory authority.

:::exam-lens Triggers, outputs and independence

This objective asks you to match each accountability tool to its trigger. A DPIA is triggered by likely high risk and by the Article 35(3) categories. Prior consultation follows only when the DPIA shows high residual risk. A DPO is mandatory on the three Article 37 triggers, not on headcount alone. Records under Article 30 are separate from the DPIA and the DPO role. Common confusions include consulting the supervisory authority for every DPIA, treating the DPO as the person who decides processing, and assuming the small-enterprise exemption always removes the record duty. A scenario may give a fact pattern and ask which step comes next; identify the trigger before choosing the document or the authority.

:::
