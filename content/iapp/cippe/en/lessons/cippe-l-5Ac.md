---
id: cippe-l-5Ac
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5A]
title: "BYOD, works councils and whistleblowing"
summary: "Explains how to design a bring your own device programme that separates personal and work data, how works councils and employee representatives fit into the decision, and how to run a whistleblowing channel that protects reporter identity."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["data protection by design and by default", "the controller shall implement appropriate technical and organisational measures", "processing is necessary for the purposes of the legitimate interests"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["legitimate interests", "special categories of personal data", "for consent to be freely given"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["data controllers need to rely on a \"legal basis\" in order to process personal data lawfully", "consent must be free, specific, informed and unambiguous"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/secure-personal-data_en
    title: "Secure personal data, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["organisational measures", "technical measures"]
  - url: https://eur-lex.europa.eu/eli/dir/2019/1937/oj/eng
    title: "Directive (EU) 2019/1937, Articles 6, 8, 9 and 16"
    checked: 2027-01-01
    expect: ["50 or more workers", "identity of the reporting person"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Lumen Retail mobile and hotline review

Lumen Retail lets 600 head office staff and 120 area managers use personal phones for work email, approvals and store visits. The IT team wants mobile device management that can read device identifiers, installed apps and location, and wipe the whole phone if it is lost. Separately, the compliance team is launching a whistleblowing hotline and asks whether reports can be stored in the same case system as HR grievances. The works council has requested a briefing on both plans.

:::

## Why BYOD is a data protection decision

Bring your own device looks like an IT savings project and behaves like a data protection project. The employer gains flexibility and lower hardware cost. The employee uses a familiar device and avoids carrying two phones. The compliance risk arrives when work email, customer records and approval tokens sit beside personal photos, private messages, banking apps and family calendars on one handset.

The employer determines why and how Lumen processes work data. Employees following its instructions act under its authority (Article 29). Using a private phone does not make an employee a separate processor under Article 28. A written policy can be an organisational measure. Under Articles 5(2) and 32 Lumen must also show how its controls address the risks. Test a selective wipe on a sample phone. Verify that a cached work attachment disappears and a private photo remains.

Check each purpose separately. Article 6(1)(b) requires objective necessity for performance of the contract. Requiring a work app hardly establishes a need to track a private phone. For Article 6(1)(f), document the interest, necessity and balance against employee rights. An equivalent company phone helps employees decline BYOD without penalty. Power imbalances can still undermine free consent.

Data minimisation drives the design. The employer does not need the employee's personal contact list, photo library or installed personal apps. It needs to know that the device meets the security standard, that the work container is encrypted and that work data can be removed when the person leaves. Collect only what supports those goals.

## Designing separation: work profile and selective wipe

The technical design should make the boundary between work and personal data visible to both sides. A container or work profile keeps work apps and data in a managed space that the employer can control, while personal apps and files stay outside it. The table contrasts common approaches.

| Design choice | Weak approach | Better approach |
|---|---|---|
| Device management | Full device administrator access to apps, files and location | Work profile that manages only work apps and work data |
| Wipe on loss | Remote wipe of the entire phone | Selective wipe of the work container, explained in advance |
| App inventory | Collect the full list of installed apps | Collect only managed work apps and the operating system version |
| Monitoring | Read personal messages or personal browsing | Log access inside the work container only |
| Personal use | Ban all personal use or ignore it | Allow personal use outside the container under a clear policy |
| Exit | Leave work data on the device | Remove the work account and confirm deletion |

The policy should state what IT can see and do in plain language. Employees need to know that a lost phone will trigger removal of work email and files, and that personal photos and messages will not be touched by a selective wipe. If the organisation cannot technically guarantee a selective wipe, it must say so before enrolment rather than discovering the limit after a theft.

Other controls belong in the standard: minimum operating system version, screen lock, encryption, multi-factor authentication for work apps, an approved app list, blocking copy and paste between the container and the personal side, disabling local backups of work data, and a rule that lost or stolen devices are reported within a set time. The time limit is a policy choice, not a statutory deadline.

The policy also needs an exit path. On the last working day, remove the work account, confirm that the container is gone, recover any company assets and tell the leaver what remains on the device. Keep a record of the removal. If the employee installed a work app that stores data locally outside the container, the organisation has a gap to fix.

## Involving works councils and employee representatives

Works councils and similar employee representative bodies sit in a different legal layer from the GDPR. Their rights come from national employment law and collective agreements. In some Member States they have a right to information; in others they must be consulted before monitoring technology is introduced, and in some they have a right of co-determination that amounts to approval. The GDPR does not create those rights, and a works council agreement does not by itself supply an Article 6 lawful basis.

Article 88 gives Member States room to adopt more specific rules for employment processing by law or collective agreement. Its list includes recruitment, performance of the contract, management and organisation of work, equality and diversity, health and safety, protection of employer or customer property, employment rights and benefits, and termination. Article 88(2) requires those rules to include suitable and specific measures that protect human dignity, legitimate interests and fundamental rights, particularly as regards transparency, transfers within a group and monitoring systems at the workplace.

For a BYOD rollout, the practical sequence is to brief the works council early, share the impact assessment and the draft policy, explain why the chosen controls are proportionate and what alternatives were rejected, and record the feedback and the changes made. The same applies to location tracking on personal phones, device management agents, hotline systems and any monitoring tool. Late consultation tends to turn a technical project into a dispute about trust.

National variation is real. A works council may have a legal right to co-determine the introduction of monitoring software in one country and only a right to information in another. Check local law and the applicable collective agreement. In countries without a works council, employee representatives or trade unions may still have consultation rights. The DPO can advise on the data protection assessment, but the DPO does not replace the employee representative body.

## Assessing risks in a reporting channel

A report can identify witnesses, disclose a medical condition or allege fraud. Assess retaliation, unauthorised access and harm from false allegations. Where high risk is likely, conduct a DPIA before processing (Article 35).

Start with the national law implementing Directive (EU) 2019/1937. Lumen has 720 staff, above the general private sector threshold of 50 workers in Article 8. Identify processing necessary to meet the legal obligation under GDPR Article 6(1)(c). For voluntary extensions, assess a separate basis such as legitimate interests with a necessity and balancing test. Health information also requires an Article 9 exception. For offence data check official authority or legal authorisation with safeguards under Article 10.

Check national rules on anonymous reports. Under Article 16 protect identifying details even when a name is missing. Without explicit consent, disclosure beyond authorised staff requires a necessary and proportionate legal obligation in an investigation by national authorities or judicial proceedings. Apply the safeguards, including prior information unless that would jeopardise the investigation or proceedings.

## Protecting identity and handling reports

Identity protection is a design requirement, not a promise in a policy. A reporter will not use a channel that forwards the report to the line manager who is named in it. Use a case management system separate from the general HR file, restrict access to named investigators, assign a case reference instead of using the reporter's name in subject lines, and keep a log of who opened the record. Lumen chooses to assess anonymous reports where permitted.

Conflict of interest checks matter. Lumen routes reports about its finance director outside that director’s reporting line. Decide in advance who takes over when the usual recipient is named or connected to the report. Independent investigators, or an external provider for sensitive cases, can reduce the risk.

The handling sequence should be written down:

1. Receive the report through the confidential channel and acknowledge receipt in line with the national rules.
2. Run a conflict check and assign an investigator who is not named in the report.
3. Triage for immediate risk: safety, destruction of evidence, ongoing harm or a criminal offence.
4. Plan the investigation, collect only relevant evidence and interview witnesses on a need-to-know basis.
5. Keep the reporter informed of progress where the law requires and confidentiality allows.
6. Decide the outcome, take remedial action and record the reasons.
7. Close the case, set a retention period and delete the file when the period ends.
8. Report statistics to the board and the works council without identifying individuals.

The person named in a report has rights too. Access, rectification and erasure requests must be handled under the GDPR, but national law may restrict those rights during an investigation, and disclosure of the reporter's identity can be refused where confidentiality is protected. Balance the right to a fair process against the promise of confidentiality, and take legal advice before disclosing identities.

## Connecting the three at Lumen Retail

Lumen can run the two projects on one governance track without merging the systems.

1. Map the devices and roles. Decide that the employer is controller for work data in the container and that IT will not collect personal app lists.
2. Choose a containerised device management tool with selective wipe. Set a short retention for device compliance logs.
3. Write the BYOD policy and an employee notice that explains what IT can see, what a wipe removes and how to report a lost phone.
4. Complete an impact assessment for the device management tool and for any location feature used by area managers.
5. Brief the works council with the assessment summary, record its questions and change the policy where the feedback identifies a real risk.
6. Design the hotline in a separate case system with named investigators, a conflict rule, encrypted access and a retention period.
7. Train managers to recognise a report, route it to the channel and avoid investigating it themselves.
8. Review both systems after six months, using access logs, complaints and case statistics.

The outcome is not zero risk. It is a set of documented choices: IT sees the work container and compliance status, the employee keeps personal data out of the employer's reach, the works council has a record of the consultation, and the hotline protects the reporter's identity with access controls that can be tested.

:::exam-lens Separating device, representation and reporting questions

This objective asks you to separate three decisions that often arrive in one project: what the employer may see on a personal device, what employee representatives are entitled to discuss, and how a report about wrongdoing is protected. BYOD questions turn on data minimisation, transparency, selective wipe and security measures. Works council questions turn on national employment law and collective agreements, not on the GDPR lawful basis. Whistleblowing questions turn on a lawful basis, Article 9 and Article 10 conditions where the report contains sensitive facts, confidentiality of the reporter and access controls. Common confusions include treating works council approval as a lawful basis, assuming an employee's consent to a full phone wipe is freely given, and placing hotline records in the same system as ordinary HR files.

:::

:::warning A hotline that identifies the reporter

A whistleblowing channel fails if the reporter's identity is visible to the person named in the report or to the line manager who administers the inbox. Keep the case record in a separate system with role-based access, use a case reference instead of a name where possible and record who opened the file. If national law requires disclosure during an investigation, take legal advice and document the decision. Promise confidentiality only to the extent the organisation can actually deliver it.

:::
