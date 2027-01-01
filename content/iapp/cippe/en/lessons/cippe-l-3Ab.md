---
id: cippe-l-3Ab
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3A]
title: "Minimisation, accuracy, storage limits and accountability"
summary: "Works through data minimisation, accuracy, storage limitation, integrity and the accountability principle, with a retention schedule, a data quality process and a decision model for requests to keep data for a future purpose."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["adequate, relevant and limited to what is necessary", "kept in a form which permits identification of data subjects for no longer than is necessary"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/principles-gdpr_en
    title: "Principles of personal data processing under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["data minimisation", "personal data must be stored for the shortest time possible", "accountability"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["implement appropriate technical and organisational measures to ensure a level of security", "data controllers and processors have to adapt these measures to the context"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Brightwater Recruitment records review

Brightwater Recruitment keeps a database of candidates who applied for temporary office roles. The agency holds CVs, interview notes, right to work documents and assessment scores. A new manager proposes keeping every candidate record for ten years, arguing that a candidate may return and that old CVs help fill urgent roles. At the same time, the finance team asks for candidate bank details to be kept in the same table for faster payroll. The review has to settle how much data the agency needs, how long it may keep it, and who can show why.

:::

## Four principles that limit how much and how long

Article 5(1) adds four limits on the shape of a processing operation beyond lawfulness, fairness and purpose. Data must be adequate and relevant, and no more than the purpose needs. It must be accurate and kept up to date where needed. It must be kept in a form that permits identification for no longer than necessary. It must be processed with appropriate security. Article 5(2) adds accountability: the controller must be able to demonstrate compliance with all of them.

These principles address frequent operational compliance issues. A lawful basis can be correct and the notice can be complete, while the database still holds ten years of CVs and a table of bank details that payroll does not need. An auditor can see the retention schedule and the data model. The auditor cannot see good intentions.

## Data minimisation: what the purpose actually needs

Minimisation asks whether each field is needed for the stated purpose. It is a field-by-field question, not a policy statement. The Commission's guidance uses a car-sharing service to make the point. The service may need a customer's name, address and card number, and it may even need to know about a disability so that it can provide an accessible vehicle. It does not need the customer's racial origin.

| Field in a candidate record | Needed for placement? | Comment |
|---|---|---|
| Name and contact details | Yes | Core identification and communication |
| CV and work history | Yes | Assesses suitability for a role |
| Interview notes | Yes | Records the selection decision |
| Right to work evidence | Yes, when a placement is offered | Keep only the evidence the law requires |
| Bank details | Yes for payroll, not in the candidate table | Move to the payroll system and restrict access |
| Date of birth | Only if a specific role requires it | Avoid using it as a general identifier |

The table shows the pattern. Necessity is judged against a purpose, and a field that is needed for one purpose does not become necessary for another. The finance request fails on that ground: bank details belong in a payroll record with its own retention period, not in the recruitment database where every consultant can read them.

Minimisation also applies to granularity. A note that says the candidate is available for evening shifts is enough for scheduling. A note that records childcare arrangements is more than the purpose requires and may reveal family or health information.

## Accuracy: records must fit the purpose

Article 5(1)(d) requires personal data to be accurate and, where necessary, kept current. The controller must take every reasonable step to erase or rectify inaccurate data without delay, taking account of the purpose.

Accuracy is judged against the purpose. A candidate's salary expectation from five years ago may be accurate as a historical record and useless for a current placement. If the agency uses it to screen candidates for a new role, the record misleads in that context. The Commission's recruitment example makes the same point from the candidate's side: a CV that is never updated stops matching the person, so searches produce poor results for everyone.

An accuracy process needs three simple parts: a route for the person to correct their record, a review point when a record is reused, and a rule for disputed entries. If a candidate disagrees with an interview note, the controller does not have to delete an honest assessment, but it should record the disagreement so the file is not read as settled fact.

## Storage limitation: set a clock and a trigger

Article 5(1)(e) requires data to be kept in a form that permits identification for no longer than necessary. The Commission's guidance puts it plainly: keep personal data only for the shortest period the purpose allows. The period depends on why the organisation holds the data and on any legal duty to keep it, such as labour, tax or anti-fraud rules.

A retention schedule turns that requirement into something staff can follow. Each record type needs a purpose, a retention period, a trigger that starts the clock, and an action at the end.

| Record type | Retention period | Trigger | Action at the end |
|---|---|---|---|
| Unsuccessful candidate CV | Period set by the recruitment purpose and applicable national law | Decision to reject | Delete when the justified period ends; a talent-pool use needs its own defined purpose and lawful basis |
| Placement records | Period set after reviewing applicable tax, employment and claim periods | End of placement | Delete when the applicable period ends |
| Right to work evidence | As required by national law | End of placement | Delete or return |
| Payroll records | Period set by tax law | End of tax year | Delete or archive as required |

The schedule also needs a review habit. The Commission recommends setting time limits to erase or review stored data, because a rule that is never checked is only a sentence in a document. A quarterly report that lists records past their review date gives the DPO something to act on.

There is an exception for archiving in the public interest and for scientific or historical research and statistics. Data may be kept longer for those purposes where Article 89(1) measures protect the rights of individuals, such as pseudonymisation and access controls. The exception is narrow. A wish to have the data later is not an archiving purpose.

## Integrity and confidentiality: the security principle

Article 5(1)(f) requires processing that ensures appropriate security. That covers shielding data from unauthorised or unlawful handling and from accidental loss, destruction or damage, through suitable technical and organisational measures. The EDPB's small business guide describes the same duty in operational terms: controllers and processors must implement appropriate technical and organisational measures, and they must adapt those measures to the context, taking account of the state of the art and the risk to individuals.

Two features of that sentence matter. First, the measures are technical and organisational. Encryption and access control sit beside training, documented procedures and a rule that only named staff can open right to work evidence. Second, the standard is contextual. An agency holding bank details and identity documents faces a higher risk than one holding only names and phone numbers, so the controls should reflect that difference.

Security is also the principle that connects to breach handling. If a laptop with candidate records is lost, the question is not only whether the file was encrypted, but whether the agency can say which candidates were affected, what the laptop held, and why the data was on the laptop at all.

## Accountability: evidence, not assertion

Article 5(2) makes the controller responsible for compliance and requires it to be able to demonstrate compliance. In practice that means documents and records that exist before anyone asks for them: a processing register, a retention schedule, a data protection policy, records of training, and a record of decisions about new uses.

The Commission's guidance notes that controllers may also use voluntary tools such as approved codes of conduct and certification mechanisms to demonstrate compliance. Those tools are optional and do not replace the legal duties. They can be useful evidence in an investigation, because an approved code shows that an independent body has assessed the organisation's arrangements.

For Brightwater, accountability means the responsible business owner approves the retention schedule, the DPO advises where appropriate, payroll data moves to a system with restricted access, and the manager's ten-year proposal is answered in writing with the purpose and legal duty for each record type.

## When the business asks to keep data for a future purpose

The ten-year request touches three principles at once. Purpose limitation asks whether the future use is defined and compatible. Minimisation asks whether every field in the old record is needed for that use. Storage limitation asks how long the data may be kept, and whether the agency can justify the period.

:::predict A manager proposes keeping all candidate records for ten years in case a future analytics project needs them. What should the controller decide?

The controller should reject an open-ended retention period. A future analytics project is not a specified purpose, and storage limitation requires a defined period tied to a purpose or a legal duty. If the agency wants to keep candidates on file for future roles, it should ask for consent, explain what will be kept, set a short review period, and delete the rest when the period ends. If a real project is proposed later, it needs its own purpose, its own compatibility assessment and its own minimisation review.

:::

## Turning a retention decision into a record

For each record type, write the purpose, the fields, the retention period, the trigger and the review owner. For each new use of old data, write the compatibility assessment and the minimisation review together, because a compatible purpose still fails if the fields are excessive. Keep the evidence in the same place so that the accountability record and the operational schedule do not drift apart.

:::exam-lens Matching each principle to the right failure

This objective asks you to recognise which principle a scenario breaches. Excessive fields point to minimisation. A record that is wrong or stale for the purpose points to accuracy. A file kept after the need has ended points to storage limitation. A lost laptop or an open share points to integrity and confidentiality. A missing policy, schedule or record of decisions points to accountability. Common confusions include treating retention as a security question, assuming a legal hold justifies keeping every field, and forgetting that accuracy is assessed against the purpose rather than against some abstract standard of truth. When a scenario describes a database review, check the fields first, then the clock, then the evidence.

:::
