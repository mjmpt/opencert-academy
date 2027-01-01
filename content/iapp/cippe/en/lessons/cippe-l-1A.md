---
id: cippe-l-1A
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-1A]
title: "Why European data protection exists: origins and historical context"
summary: "Explains the historical and human rights roots of European data protection, from post-war record keeping concerns and early international instruments to the Charter and the GDPR, and why the fundamental rights framing changes compliance decisions."
sources:
  - url: https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:12012P/TXT
    title: "Charter of Fundamental Rights of the European Union, EUR-Lex"
    checked: 2027-01-01
    expect: ["everyone has the right to the protection of personal data concerning him or her", "everyone has the right to respect for his or her private and family life"]
  - url: https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:12012M/TXT
    title: "Treaty on European Union, EUR-Lex"
    checked: 2027-01-01
    expect: ["the union is founded on the values of respect for human dignity", "fundamental rights, as guaranteed by the european convention for the protection of human rights and fundamental freedoms"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/data-protection-eu_en
    title: "Legal framework of EU data protection, European Commission"
    checked: 2027-01-01
    expect: ["data protection is a fundamental right in the eu", "this right is enshrined in article 8 of the eu charter of fundamental rights"]
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["this regulation protects fundamental rights and freedoms of natural persons", "this regulation lays down rules relating to the protection of natural persons"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northbridge Health archive migration

Northbridge Health is moving twenty years of paper patient files into a new records platform. A director asks why the project needs a rights assessment when the trust already has a legal duty to keep clinical records. The data protection officer answers that the duty explains why the records exist, not how the organisation must behave while it holds them. She points to old admission ledgers that recorded religion, nationality and past treatments in the same row. The discussion moves from storage to dignity.

:::

## A file about a person is a file about power

Every registration form creates a record, and every record creates an asymmetry. The organisation knows something about the person. The person often cannot see the record, check it or stop it being shared. Industrial administration made that asymmetry ordinary. Payroll lists, insurance registers and mainframe databases let institutions classify large populations by health, religion, ethnicity, union membership and political views. The concern was not only that the information might be false. It was that the information could follow a person for decades and shape what that person could do.

The European response grew in layers rather than from one event. After the Second World War, the Council of Europe and the European project built a rights framework around human dignity. The Treaty on European Union sets out the Union's founding values: human dignity, freedom, democracy, equality, and the rule of law, plus respect for human rights. Those values explain why data protection is a constraint on how organisations may act, not a service an organisation may choose to offer.

Article 1 of the GDPR says the regulation safeguards the fundamental rights and freedoms of natural persons, especially their right to personal data protection. Recital 4 adds two limits that matter in daily decisions: processing should be designed to serve mankind, and the right to data protection is not absolute. The right has to be weighed against its role in society and balanced against other fundamental rights through proportionality. A compliance argument that treats the right as either unlimited or unimportant has missed both halves of the design.

## Two rights, not one

European law protects two related but separate interests. Article 7 of the Charter protects respect for private and family life, home and communications. Article 8 protects personal data. The first is older and familiar from the European Convention on Human Rights. The second addresses a more specific modern condition: decisions about a person are increasingly made from files held by someone else.

The distinction is practical. A camera in a changing room interferes with private life. A payroll system that sends salary data to an analytics vendor engages data protection, even if nobody's private life is intruded on in any dramatic sense. A clinic reception desk that calls out a patient's name may affect privacy. A database that keeps that patient's diagnosis for ten years after the visit is a data protection question.

| Question | Article 7 privacy | Article 8 data protection |
|---|---|---|
| What is protected | Private and family life, home, communications | Personal data about a person |
| Typical trigger | Intrusion, observation, exposure | Collection, storage, sharing, analysis |
| Who controls | The person's private sphere | The rules for the controller holding the file |
| Supervisory check | Courts and human rights bodies | Independent data protection authority |
| Link to the GDPR | Recital 4 lists it among rights the regulation respects | Article 1 and Article 5 build the regime |

Article 8 has three paragraphs, and each one echoes in the GDPR. Paragraph 1 states the right. Paragraph 2 requires fair processing for specified purposes, a lawful basis such as consent or another legitimate basis laid down by law, access and rectification. Paragraph 3 requires control by an independent authority. Article 5 of the GDPR turns paragraph 2 into principles. Articles 15 and 16 turn access and rectification into rights. Article 51 requires each Member State to provide one or more independent supervisory authorities. The Charter is not background reading. It is the short version of the architecture.

## Where the rules came from

The first international instruments were written when computers were large, expensive and mostly held by governments and banks. The OECD Privacy Guidelines of 1980 set out principles that still sound familiar: limits on collection, purpose specification, use limitation, security safeguards, openness, individual participation and accountability. They were recommendations rather than binding law, but they spread a common vocabulary across legal systems.

The Council of Europe's Convention 108, opened for signature in 1981, turned that vocabulary into a binding treaty. It was the first international convention devoted to the protection of individuals with regard to automatic processing of personal data. It required parties to protect the rights and freedoms of individuals, to collect data fairly and lawfully, to keep it for specified purposes, to ensure accuracy and security, and to give people access and rectification. A modernisation protocol adopted in 2018 extended the convention to new technologies and strengthened its safeguards. Convention 108 belongs to the Council of Europe, a separate organisation with a wider membership than the EU.

The European Community followed with Directive 95/46/EC in 1995. The directive required Member States to protect fundamental rights and freedoms in processing and to allow personal data to move freely between them. Because a directive needs national transposition, each Member State wrote its own implementing law. The texts converged on the principles but diverged on details, exemptions and supervisory practice. By the 2010s, the Commission pointed to fragmentation and unnecessary administrative burden. Recital 9 of the GDPR adds legal uncertainty to that picture. A single EU regulation was proposed to replace the patchwork.

Each layer added an enforcement mechanism. The OECD guidelines supplied shared principles. Convention 108 supplied a treaty obligation. Directive 95/46 supplied an EU legal basis and national authorities. The Charter and the Lisbon Treaty supplied a higher-level right and a clearer legislative competence. The GDPR supplied direct application and stronger accountability.

## Why the rights frame changes a compliance decision

A rights frame asks three questions that a security checklist does not. What does this processing do to the person's ability to control their own information? Is the interference proportionate to the purpose? Can the person see the file and challenge it? A lawful basis answers the second question only partly. It authorises the processing, but it does not make every design choice proportionate.

Northbridge Health wants to add a risk score to its patient portal so that staff can prioritise follow-up calls. The score uses appointment attendance, postcode, age and a free-text note field. The lawful basis might be the provision of health care. The rights frame still asks whether the free-text field is necessary, whether the score will be explained to patients, whether a patient can ask for a correction, and whether the score could disadvantage someone from a particular postcode. A security review would have passed the design. A rights review sends it back for changes.

This is why the GDPR mixes principles, rights and accountability in one instrument. The principles set the standard. The rights give the person a way to enforce it. The accountability rules require the controller to show how it decided. The structure reflects the historical lesson that a rule without a remedy tends to be ignored.

:::warning A lawful basis is not a complete answer

Teams often treat the lawful basis as the finish line. They choose legitimate interests or contract, write it in the record, and move on. The rights frame says the basis only makes processing lawful at the threshold. Proportionality, fairness, transparency, data minimisation and the person's ability to exercise rights all still apply. A project that cannot explain why it needs each field, or cannot answer a rectification request, is not compliant merely because the basis is documented. Treat the basis as the entry ticket, not the destination.

:::

## A sequence for the first review

When a new processing idea reaches your desk, run this sequence before the detailed checklist.

1. Describe the person's relationship to the data. What does the organisation know, and what can it infer?
2. Identify which rights are engaged. Is this mainly private life, data protection, or both?
3. Find the legal instrument. Is this the GDPR, the Law Enforcement Directive, the EUDPR, or a sector rule such as the ePrivacy Directive?
4. Test the purpose and the fields against the principles in Article 5.
5. Check the lawful basis and, where relevant, the Article 9 condition.
6. Check the person's route to access, correction and complaint.
7. Record the decision, including the trade-offs you accepted.

For Northbridge, the sequence turns a vague concern about old ledgers into a design rule. The new platform will not carry religion or ethnicity into the active record unless a clinical need is documented, and the free-text field will be restricted and explained to patients.

## Separating the right to privacy from data protection

:::exam-lens Separating privacy, data protection and history

This objective asks you to distinguish the right to privacy from the right to data protection, and to place the early instruments in the right order and organisation. A scenario may ask whether you know that Article 7 of the Charter protects private and family life while Article 8 protects personal data, that Convention 108 belongs to the Council of Europe rather than the EU, and that the OECD guidelines were recommendations rather than binding law. Common confusions include treating data protection as a branch of IT security, assuming the right is absolute, thinking the Charter created the first data protection rules, and attributing the 1995 directive to the Council of Europe. If the question is about how an organisation holds a file, think Article 8. If it is about an intrusion into someone's private sphere, think Article 7.

:::
