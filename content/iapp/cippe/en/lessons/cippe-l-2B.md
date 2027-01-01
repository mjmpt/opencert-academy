---
id: cippe-l-2B
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2B]
title: "Security of processing: Article 32 in practice"
summary: "Explains how Article 32 sets a risk-based security standard, how its four statutory factors shape the choice of measures, and how a controller records and defends those choices."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the controller shall implement appropriate technical and organisational measures", "processed in a manner that ensures appropriate security of the personal data"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["implement appropriate technical and organisational measures to ensure a level of security", "data controllers and processors have to adapt these measures to the context"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations_en
    title: "Information for business and organisations, European Commission"
    checked: 2027-01-01
    expect: ["obligations of companies and organisations", "data breaches"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Marlow Logistics server room incident

On a Tuesday morning, the IT team at Marlow Logistics finds a ransom note on the file server that holds driver licence scans and delivery route sheets. A nightly backup exists, but its encryption key was stored on the same server, and the last restore test ran a year ago. Before the board meeting, the operations director asks whether Article 32 was met and what evidence shows the measures were appropriate. The answer cannot be a product list. It has to connect the data, the threats and the decisions taken before the incident.

:::

## What Article 32 requires, and what it does not

Article 32(1) of the GDPR requires the controller and the processor to put in place suitable technical and organisational safeguards that give a level of security appropriate to the risk. It is not a fixed checklist. The regulation does not tell every organisation to buy the same tools or reach the same certification. It sets a standard of appropriateness and gives the organisation the job of showing how its measures meet it.

Two words do a lot of work. Appropriate links the measure to the risk. Technical and organisational means the answer is never only software. The EDPB guide for small business makes the same point: controllers and processors must fit their measures to the circumstances, weighing current technology and the risk for individuals. A small clinic and a national bank can both comply while running very different programmes.

Article 32 also binds processors directly. Unlike some duties that fall only on the controller, the security obligation is written for both actors. A processor that hosts payroll data must implement its own measures and must help the controller meet Article 32, a duty reinforced by Article 28(3)(c) and (f). Article 32 also gives effect to the Article 5(1)(f) principle of integrity and confidentiality and sits beside the Article 24 duty to ensure and demonstrate compliance.

## The four factors in the risk calculation

Article 32(1) lists the inputs to the decision. Read them as questions:

1. State of the art: what do current standards and available technology make possible, and what do comparable organisations treat as a baseline?
2. Costs of implementation: what would the measure cost in money, time and disruption?
3. Nature, scope, context and purposes: what data is involved, how much, in what setting, and why?
4. Risk whose likelihood and seriousness vary for people's rights and freedoms: what could go wrong, how likely is it, and how badly would it affect people?

The fourth factor is often reduced to an IT risk score. Article 32(2) spells out the risks to weigh: data destroyed, lost or altered, or disclosed or accessed without authorisation, whether by accident or unlawfully, and whether the data is transmitted, stored or processed in another way. An availability outage that blocks clinicians from a patient record is a security failure even when no attacker read the file.

A worked comparison shows how the factors move the answer. A marketing team holds 40,000 email addresses in a hosted newsletter tool. A hospital holds 400,000 patient records on an imaging system with remote support access. The hospital faces higher severity because health data and safety-critical availability are involved, so it needs a higher baseline for access control, monitoring, encryption at rest and tested recovery. The marketing team still needs access control, patching and a backup, but a board review of a 20-minute newsletter outage would be wasted effort. Record the reasoning, not just the conclusion.

## The measures Article 32 names

Article 32(1) gives four examples, introduced as appropriate rather than mandatory in every case:

- Pseudonymisation and encryption of personal data.
- The ability to keep processing systems and services confidential, intact, available and resilient over time.
- The ability to bring back timely access to personal data, and the availability of that data, after a physical or technical incident.
- A routine that tests, assesses and evaluates, at regular intervals, how effective the technical and organisational measures are.

The list is not exhaustive, and the words "as appropriate" keep it risk-based. It gives an auditor a useful frame. For each example, ask what the organisation does and how it knows the measure works. Encryption at rest without key management is a partial answer. A backup without a restore test is a hope, not a control. Regular testing covers penetration tests, tabletop exercises, restore drills, access reviews and control sampling.

Article 32(3) adds a limited role for external instruments: following an approved code of conduct under Article 40 or holding an approved certification mechanism under Article 42 can serve as one factor in showing that Article 32(1) is met. One factor, not a substitute. A certificate on the wall does not answer a finding that the production database has a shared administrator password.

Article 32(4) covers people. The controller and processor must take steps so that any person acting under their authority who has access to personal data processes it only on instructions, unless Union or Member State law requires otherwise. That covers staff, contractors and temporary administrators. The EDPB guide recommends unique identifiers, strong authentication, access limited to what each role needs, prompt removal of leavers' accounts and regular reviews of permissions.

## From principle to evidence: a security decision record

A defensible Article 32 record is short and specific. For one processing activity, write the risk, the measure, the owner and the evidence. The table below shows the pattern for Marlow's driver records.

| Risk to individuals | Measure chosen | Evidence kept |
|---|---|---|
| Unauthorised access to licence scans | Role-based access, strong authentication, encryption at rest | Access matrix, key rotation log, quarterly review |
| Loss of records after ransomware | Offline encrypted backup, separate key vault | Restore drill report with date and duration |
| Staff reuse of shared admin accounts | Unique accounts, privileged access vault | Directory export and exception approvals |
| Undetected tampering with route sheets | File integrity monitoring and change alerts | Alert configuration and sampled tickets |

The sequence that makes the record credible is as follows:

1. Describe the processing and the categories of data in the Article 30 record.
2. Identify the threats that matter for that data, including availability and integrity as well as disclosure.
3. Choose measures that answer the highest risks and note why lower risks accept a lighter control.
4. Record the owner and the review date.
5. Test the measure and keep the result.
6. Revisit the decision when the processing, vendor or threat changes.

If the board asks whether Article 32 was met, this record lets the data protection lead answer with decisions and test results. Without it, the organisation can only describe intentions.

## Organisational measures carry as much weight as tools

The EDPB guide splits its advice into organisational and technical measures. The organisational side includes awareness sessions for staff who handle personal data, written operating procedures that are kept current, an internal security policy with binding force, an information classification scheme, confidentiality clauses in employment and supplier contracts, and periodic security audits that end in an action plan owned at senior level. None of these requires a large budget. All of them are frequently the control that fails in an incident.

Technical measures in the same guide cover hardened workstations, patching, session lockouts, firewalls, controlled premises access, multi-factor authentication and documented authorisation profiles. The guide also treats pseudonymisation, encryption, anonymisation, teleworking and BYOD as situations requiring specific choices. Pseudonymised data remains personal data and falls under the GDPR. Properly anonymised data does not, but the organisation must be able to show that re-identification is not reasonably likely.

:::warning A checklist with no risk rationale

An organisation that adopts every item on a generic security checklist can still fail Article 32 if the measures do not match its risks. The checklist answers whether the tool was bought, not whether the level of security is appropriate. Auditors ask why a control exists, what risk it addresses and how its effectiveness is tested. Keep the rationale beside the control, and delete controls that no longer answer a real risk.

:::

:::exam-lens What objective 2B asks you to separate

Evaluate each measure against Article 32: appropriateness to the risk, the state of the art, implementation cost, and the nature, scope, context and purposes of processing. Separate the risk-based standard from a fixed checklist: the question is whether the measure is appropriate to the risk, the state of the art and the cost, not whether a named product is present. Common confusions include treating Article 32 as controller-only, treating a code of conduct or certification as complete proof rather than an element, and reading "technical and organisational" as "technical only". Test any universal tool against the four factors in Article 32(1).

:::

## Closing the Marlow ticket

Marlow's fix is not a single purchase. The team restores from an offline copy, moves keys off the file server, tests a restore and records the result, removes shared administrator accounts and adds the driver records to the next access review. The board receives a one-page decision record: risks, measures, evidence and the remaining gap. That is an appropriate level of security, and what an auditor can verify.
