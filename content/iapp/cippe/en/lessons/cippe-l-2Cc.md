---
id: cippe-l-2Cc
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-2C]
title: "Consent, restrictions and the limits of data subject rights"
summary: "Explains consent under Articles 4(11) and 7, children's consent under Article 8, withdrawal, and how Article 23 restrictions and the built-in limits of the rights work in practice."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processing shall be lawful only if and to the extent that at least one of the following applies", "the data subject shall have the right not to be subject to a decision based solely on automated processing"]
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/2009-12-19/eng
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["the gaining of access to information already stored", "electronic mail for the purposes of direct marketing"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rules-business-and-organisations/legal-grounds-processing-data_en
    title: "Legal grounds for processing data, European Commission"
    checked: 2027-01-01
    expect: ["for consent to be freely given", "withdrawing consent", "consent of the individual concerned"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-102020-restrictions-under-article-23-gdpr_en
    title: "Guidelines 10/2020 on restrictions under Article 23 GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 10/2020 on restrictions under article 23 gdpr"]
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

:::brief Linden Learning consent and access ticket

Linden Learning runs a homework app used by secondary schools. The marketing team wants to switch its analytics emails to consent and asks whether a pre-ticked box on the sign-up screen will do. The product team is launching a version for pupils aged 14 and wants to know who must agree. Meanwhile, a parent has asked for a copy of her son's activity record, and the company has received a court order asking it to delay that response while a fraud investigation is active. The privacy lead has three different legal questions on one ticket.

:::

## What valid consent requires

Article 4(11) defines consent as any indication of the person's wishes that is freely given, specific, informed and unambiguous, made through a statement or a clear affirmative action that signals agreement to processing. Article 6(1)(a) makes consent one of the lawful bases, and Article 9(2)(a) requires explicit consent for special categories.

The Commission's guidance lists the practical conditions. Consent must be freely given, informed, given for a specific purpose, clear and expressed through an affirmative act such as a tick box the person has to select or a signature. The request must use clear and plain language, be clearly visible, state the reasons for processing, and say that consent can be withdrawn. For consent to be freely given, the person must be able to refuse or withdraw without disadvantage. A clear imbalance, such as an employer and employee, undermines free choice, and so does making access to a service conditional on consent to processing that is not necessary for the contract. The Commission calls that tied consent.

Article 7 adds the record-keeping and presentation rules. The controller must be able to demonstrate that consent was given. Where consent sits inside a written declaration that covers other matters, the request must be clearly distinguishable, intelligible and easy to access, in plain language. Article 7(3) gives the right to withdraw at any time and requires withdrawal to be as easy as giving consent. Article 7(4) tells the controller to take utmost account of whether a contract is conditional on consent to unnecessary processing.

## Withdrawal and the limits of a consent record

Withdrawal stops processing that relies on consent. It does not undo processing that was lawful before withdrawal, and it does not prevent processing on a separate lawful basis that already applied to the same purpose. The person must be told about the right before giving consent. A consent record that captures a tick box but cannot show which purpose, which version of the notice and which date was agreed is weak evidence. The EDPB guide for small business adds that a controller should be able to show the individual consented, and that consent covers only the purposes for which it was given.

For Linden Learning, a pre-ticked box is not a clear affirmative action. A separate, unticked box for the analytics emails, with the purpose stated next to it and an unsubscribe route as easy as the sign-up, fits Article 4(11) and Article 7. Bundling that consent into the terms of service that a school needs to use the app would raise the tied consent problem.

## Children and information society services

Article 8 applies where Article 6(1)(a) is the basis for offering information society services directly to a child. The processing is lawful where the child is at least 16. Below 16, consent must be given or authorised by the holder of parental responsibility. Member States may set a lower age, but not below 13. The controller must make reasonable efforts to verify that parental consent was given, taking available technology into account. Article 8(3) leaves general contract law untouched.

The age check is not a one-off checkbox. A 14-year-old signing up for a school homework app sits below the default age of 16 unless the Member State has lowered it, and the school relationship may change the analysis. Linden Learning should confirm the age rule in each market where it operates, decide how it verifies parental consent, and record the method. Where the processing is not based on consent, Article 8 does not supply the basis; another Article 6 ground and the transparency rules still apply.

## Consent as a basis compared with consent as a gate

Consent appears in two different roles, and mixing them up causes bad decisions. As a lawful basis, consent justifies processing under the GDPR and brings Article 7 duties. As a condition in other rules, consent controls access to terminal equipment under Article 5(3) of the ePrivacy Directive or unsolicited electronic marketing under Article 13. A cookie banner that collects consent does not automatically provide a GDPR basis for the analytics that follow, and a legitimate interest basis for marketing does not remove a consent requirement in the ePrivacy rules.

| Question | Consent as a lawful basis | Consent for cookies or marketing |
|---|---|---|
| Source | GDPR Article 6(1)(a), Article 9(2)(a) for special categories | ePrivacy Directive Article 5(3) or Article 13, plus national law |
| What it authorises | The processing purpose described | Storage or access to terminal equipment, or the communication |
| Standard | Freely given, specific, informed, unambiguous | Consent under the GDPR definition, read with ePrivacy rules |
| If refused | Choose another basis or do not process | Do not set the cookie or send the marketing |
| Withdrawal | Stops future processing; as easy as giving | Same, and the banner must allow refusal as easily as acceptance |

The Commission's guidance on marketing lists makes the link plain: a company using email for direct marketing must comply with the ePrivacy Directive as well as the GDPR, and a list bought from another company must be checked for the scope of consent and for objections.

## Restrictions under Article 23

Article 23 lets Union or Member State law restrict the scope of obligations and rights in Articles 12 to 22 and Article 34, and the corresponding parts of Article 5. The restriction must be made by a legislative measure. It must respect the essence of fundamental rights and freedoms and be necessary and proportionate in a democratic society. The permitted aims are listed: national security, defence, public security, prevention, investigation, detection or prosecution of criminal offences, execution of criminal penalties, other important public interests such as economic or financial interests, protection of judicial independence and proceedings, ethics for regulated professions, monitoring or regulatory functions, protection of the data subject or others, and enforcement of civil law claims.

Article 23(2) requires the law to contain specific provisions, where relevant, on the purposes, categories of data, scope of the restriction, safeguards against abuse, controllers, storage periods, risks and the right to be informed about the restriction. A restriction written as a general clause in an internal policy or a contract fails the legislative measure test. A valid restriction must also be foreseeable, and the law must be precise enough for people to understand the limits.

For Linden Learning, the court order is not a licence to ignore the parent's request indefinitely. The company should check whether a valid legal restriction applies, what it covers, and how long it lasts. If it does, the company tells the parent about the restriction only where that does not defeat its purpose, and records the decision. If the order is only a request from an investigator without a legal basis, it does not restrict the GDPR rights at all.

## Limits that are not restrictions

Some limits are built into the rights themselves. Article 11(2) says that a controller unable to identify the person is not required to acquire additional information solely to comply with Articles 15 to 20; if the person provides additional information that enables identification, those rights apply. This rule does not disapply Articles 21 and 22. A copy must not harm the rights of others. Erasure yields to a legal retention duty. Portability excludes public task processing. These are not general exemptions and they do not let a controller refuse a request because it is inconvenient.

:::warning Policies are not restrictions

A private company cannot create an Article 23 restriction through its privacy notice, a contract clause or an internal procedure. Only a legislative measure by the Union or a Member State can restrict the rights, and only for a listed aim with the safeguards in Article 23(2). If a team proposes a blanket "investigations exception" in a policy, treat it as a request to check the law, not as a valid restriction.

:::

## A decision sequence for the Linden Learning ticket

1. For the analytics emails, identify the lawful basis. If it is consent, replace the pre-ticked box with a separate affirmative choice, state the purpose, and make withdrawal as easy as sign-up.
2. For the 14-year-old users, confirm the age threshold in each Member State and the method for parental consent or authorisation. Record the verification method.
3. For the parent's access request, log the date and check whether a legislative restriction actually applies to the specific data and period.
4. If no valid restriction applies, answer within one month with the Article 15 information and any redactions for third-party rights.
5. If a valid restriction applies, limit the response only as far as the law requires, inform the person where permitted, and record the legal basis for the delay.

:::exam-lens Consent, restriction and the edge of rights

This objective asks you to separate consent as a lawful basis from consent as a cookie or marketing gate, and to recognise when a right is limited by law rather than by preference. Check the four consent qualities, the Article 7 duties, the Article 8 age rules and the Article 23 test. Common confusions are treating a pre-ticked box as consent, assuming parental consent is always required below 18, using consent as the only route for marketing, and treating a policy or a police request as an Article 23 restriction. Test a proposed restriction for a legislative measure, a listed aim, necessity and proportionality, and the specific provisions required by Article 23(2).

:::
