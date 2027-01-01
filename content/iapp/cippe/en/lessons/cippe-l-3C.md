---
id: cippe-l-3C
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3C]
title: "Transparency and the information to provide"
summary: "Explains the transparency principle and Articles 12 to 14: what information a controller must give, when it must arrive, how requests for information are handled, and why a notice cannot supply a missing lawful basis."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processed lawfully, fairly and in a transparent manner", "the data subject shall have the right to obtain from the controller confirmation"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rights-citizens_en
    title: "Information for individuals: rights under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["right to be informed"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/respect-individuals-rights_en
    title: "Respect individuals' rights, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["right to be informed", "the data controller is under an obligation to respond to requests of data subjects"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A missing notice at Caldera Health

Caldera Health runs three private clinics. After a ransomware scare, the privacy lead reviews the patient intake tablet and finds that it asks for name, date of birth, insurance number and a free-text field called "reason for visit". The screen has a checkbox for marketing emails but no link to a privacy notice, no named controller and no retention statement. The clinic manager says the checkbox covers everything because patients tick it before they can book. The privacy lead needs to explain what Article 12 and Article 13 require at the moment of collection, and why a tick box on a marketing field answers neither the transparency rule nor the lawful basis question.

:::

## Transparency is a processing rule, not a page on a website

Article 5(1)(a) requires personal data to be processed lawfully, fairly and in a transparent manner. Transparency sits beside lawfulness and fairness because it shapes how the other principles reach the person concerned. A controller can hold a perfect record of processing activities and still fail this principle if the patient cannot see what is happening to the data.

Article 12 turns the principle into an operating rule. The controller must take appropriate measures to supply the information required by Articles 13 and 14, along with any communication it gives under Articles 15 to 22 and 34. That material must be concise, transparent, intelligible and easy to reach, and it must use plain, clear language. That requirement gets extra weight for information addressed specifically to a child. The information goes in writing or another means, including electronic means, and may be given orally when the data subject asks and identity has been proven by other means.

Three words in Article 12(1) carry most of the audit findings. Concise means short enough to read. Transparent means the controller does not hide a purpose, a recipient or a transfer in a footnote. Intelligible means a patient can understand it without a law degree. The Commission's page for individuals makes the same point: information about processing should be presented in a concise, transparent and intelligible way and drafted in clear and plain language.

## What the notice has to say: direct and indirect collection

Article 13 applies when the controller collects data from the data subject. Article 14 applies when the data comes from another source, such as a broker, a public register, an employer or a partner. The two lists overlap but are not identical, and the differences matter.

| Item | Article 13, collected from the person | Article 14, obtained from another source |
|---|---|---|
| Controller and representative | Identity and contact details | Identity and contact details |
| Data protection officer | Contact details where applicable | Contact details where applicable |
| Purposes and lawful basis | Required | Required |
| Legitimate interests under Article 6(1)(f) | Required | Required |
| Categories of personal data | Not listed as a separate item | Required |
| Source of the data | Not applicable | Required, including publicly accessible sources |
| Recipients | Recipients or categories of recipients | Recipients or categories of recipients |
| Third-country transfer | Fact of transfer, adequacy decision or safeguards reference | Same, for a recipient in a third country |
| Retention | Period or criteria | Period or criteria |
| Rights | Access, rectification, erasure, restriction, objection, portability | Same |
| Consent | Right to withdraw where Article 6(1)(a) or 9(2)(a) applies | Same |
| Complaint | Right to lodge a complaint with a supervisory authority | Same |
| Statutory or contractual requirement | Whether provision is required and consequences of failure | Not listed as a separate item |
| Automated decisions | Existence, logic, significance and consequences | Same |

Both articles add a second layer of information needed for fair and transparent processing. Article 13(2)(f) and Article 14(2)(g), for example, require the controller to say whether automated decision-making including profiling under Article 22(1) and (4) exists, and to give meaningful information about the logic, the significance and the envisaged consequences. This is where many notices fall short: they mention that profiling happens but say nothing about what the profile changes for the person.

Article 13(3) and Article 14(4) cover a change of purpose. If the controller intends to process the data for a purpose other than the one it was collected or obtained for, it must give the person information about that other purpose and the relevant further information before the new processing starts. The EDPB guide for small business applies the same logic to later changes such as a new recipient or a transfer outside the EEA: tell the person before the change takes effect, and earlier when the change is significant.

## Timing: when the information has to arrive

For direct collection, Article 13(1) sets the moment of collection. Caldera's tablet collects data as the patient types, so the notice should be available before the patient starts entering the fields or directly in the collection flow as each field is entered.

For indirect collection, Article 14(3) gives three triggers and the controller must meet the earliest one that applies:

1. Within a reasonable period after obtaining the data, and at the latest one month.
2. If the data will be used to communicate with the person, at the latest at the first communication.
3. If the controller plans to pass data to another recipient, the deadline is the point when that recipient first receives it.

The one month in Article 14 is a maximum, not an entitlement. The EDPB guide for small business states that this maximum cannot be extended, and that where data are used for communication or disclosed to a recipient the earlier trigger governs. That matters for a marketing list bought in January and used in February: the first email is the trigger, not the end of the month.

## Handling a right-of-access request

The right to be informed is one of the rights the Commission lists for individuals. When a person asks what personal data the controller holds or how it uses them, that is generally a right-of-access request under Article 15. Article 12 sets the process for answering it and other rights requests. The EDPB guide for small business puts the core duty plainly: a controller must answer requests made by data subjects and must make it easy for them to exercise these rights.

The controller must reply promptly, and no later than one month after the request arrives. That deadline can be stretched by another two months when the complexity and volume of requests justify it, but the controller must tell the person inside the first month and explain why. Where the request came by electronic form, the answer should be electronic where possible.

Information under Articles 13 and 14, and communications and actions under Articles 15 to 22 and 34, are free of charge. If a request is manifestly unfounded or excessive, in particular because it is repetitive, the controller may charge a reasonable fee or refuse, but it carries the burden of showing why. If the controller doubts who is making a request under Articles 15 to 21, and that doubt is reasonable, it may ask for the extra information it needs to confirm identity. Article 12(6) is a narrow tool: it is not a reason to demand a passport scan for every routine query.

If the controller decides not to act, Article 12(4) requires it to tell the person without delay and at the latest within one month, give reasons, and mention the right to complain to a supervisory authority and seek a judicial remedy. The EDPB has published Guidelines 01/2022 on the right of access, which cover the access side of the same request process.

## Why a privacy notice cannot cure a missing lawful basis

Transparency and lawful basis are separate tests, and a notice passes only the first. Article 6(1) requires a lawful basis for processing: consent, contract, legal obligation, vital interests, public task or legitimate interests. Article 13(1)(c) then requires the notice to state that basis. Writing "we process your data to improve our services" in a notice does not create a basis, and adding a marketing checkbox does not make the processing lawful for the clinic's core patient records.

Consent has its own conditions. The EDPB guide for small business says consent must be free, specific, informed and unambiguous, and that a controller needs to identify the appropriate basis because the choice affects the person's rights. The right to withdraw consent in Article 13(2)(c) exists where consent is the basis, not as a general escape route. Even where legitimate interests is a valid GDPR basis for direct marketing, electronic marketing must also meet the applicable national rules implementing Article 13 of the ePrivacy Directive. Article 21(2) gives the person an unconditional right to object to direct marketing. Listing consent when the patient has no real choice also describes a basis the organisation cannot rely on.

The practical order is: decide the purpose, choose and record the lawful basis, check any Article 9 condition, then write the notice so that it describes what is actually happening. A notice written first and used to justify the processing later is a common audit finding, and it usually comes with a second finding on the record of processing.

## A worked sequence for the Caldera intake form

1. List every field on the tablet and the purpose of each. Name, date of birth and insurance number serve the appointment and billing; the free-text reason for visit may reveal health data under Article 9.
2. Identify the lawful basis for each purpose. Appointment and billing may rest on contract or a legal obligation in health law; marketing rests on consent or legitimate interests, and consent for the clinic's marketing must be separable from care.
3. Confirm the Article 9 condition for the reason-for-visit field. In a clinic this is usually the provision of health care, not consent.
4. Write the Article 13 notice for the moment of collection: controller identity and contact details, DPO contact where applicable, purposes and lawful bases, recipients, retention criteria, rights, complaint route and the right to withdraw consent if consent is used.
5. Make the notice available before the patient enters the first field or at each collection point, with a link to the full text and a short first layer that names the controller, the purposes and the rights.
6. Record the decision in the record of processing activities, and diarise a review when a new recipient or transfer is added.

The marketing checkbox stays, but it becomes a separate choice with its own record. It is not a substitute for the notice and it cannot justify the core processing.

:::warning A notice that lists every purpose is not automatically transparent

A long notice that names twenty purposes, three sub-processors and two transfers can still fail Article 12 if the reader cannot tell which purpose applies to the data they just gave. Match the notice to the collection point. Say what the clinic does with the intake form, then link to the rest. Review the notice when a purpose, recipient or transfer changes, and keep the version that was live when the data was collected. A notice produced once and left for five years describes an organisation that no longer exists.

:::

:::exam-lens Separating the information duty from the lawful basis

This objective asks you to separate three decisions: what information must be given, when it must be given, and whether the processing is lawful. Keep the notice and the basis separate: a complete notice does not cure consent that is not free in an employment relationship, and a solid lawful basis does not excuse a notice that arrives a month late. Common confusions include treating the notice as the lawful basis, treating Article 13 timing as one month rather than at collection, assuming the Article 14 one month period can be extended, and forgetting that Article 14 adds the source of the data and the categories of data. Another trap is the exception: Article 13(4) relieves the controller of the Article 13 duty where the data subject already has the information. Article 14(5) adds further grounds for Article 14, where information proves impossible or disproportionate, where the law expressly lays down the obtaining or disclosure, or where professional secrecy applies. Those extra grounds do not carry across to Article 13. Check which article you are in before choosing an exception.

:::
