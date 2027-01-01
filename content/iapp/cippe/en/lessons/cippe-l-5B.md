---
id: cippe-l-5B
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5B]
title: "Surveillance by public authorities and interception of communications"
summary: "Explains the confidentiality of communications under the ePrivacy Directive, the Article 15 route for lawful interception, the Charter and ECHR rights behind the rule, and how a private organisation should triage a public authority request for data."
sources:
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/2009-12-19/eng
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["confidentiality of the communications", "traffic data", "location data"]
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the processing of personal data by competent authorities for the purposes of the prevention", "processing is necessary for compliance with a legal obligation", "the right to lodge a complaint with a supervisory authority"]
  - url: https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:12012P/TXT
    title: "Charter of Fundamental Rights of the European Union, EUR-Lex"
    checked: 2027-01-01
    expect: ["everyone has the right to respect for his or her private and family life", "such data must be processed fairly for specified purposes", "compliance with these rules shall be subject to control by an independent authority"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/data-protection-eu_en
    title: "Legal framework of EU data protection, European Commission"
    checked: 2027-01-01
    expect: ["data protection is a fundamental right in the eu", "this right is enshrined in article 8 of the eu charter of fundamental rights", "the law enforcement directive (led)"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-022024-article-48-gdpr_en
    title: "Guidelines 02/2024 on Article 48 GDPR, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 02/2024 on article 48 gdpr"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Bracken Telecom subscriber request

Bracken Telecom provides mobile and broadband services to 2.4 million subscribers. A police unit sends a written request for the name, address, IP session records and call detail records of one subscriber, citing an investigation into a fraud ring. The request arrives by email from an officer's work address, refers to an incident number and asks for a response within 24 hours. The same week, a tax authority asks for subscriber records for a different customer, and a foreign court order arrives for data stored in Bracken's Dublin data centre. The legal team asks how to triage each request.

:::

## The confidentiality rule in Article 5 of the ePrivacy Directive

The ePrivacy Directive starts from a simple rule: communications are confidential. Article 5(1) requires Member States, through national legislation, to ensure that communications and related traffic data carried over public communications networks and publicly available electronic communications services are confidential. It prohibits listening, tapping, storage and other kinds of interception or surveillance of communications and related traffic data by persons other than the users, without the users' consent, except where legally authorised in accordance with Article 15(1).

The rule covers traffic data as well as content. Traffic data includes routing, duration, time, volume, the network on which a communication originates or terminates, and the location of the terminal equipment. Location data can refer to latitude, longitude, altitude, direction of travel and the network cell where a device was registered. Subscriber data such as name, address, billing details and IP session records can identify a person and is protected under the GDPR even where the ePrivacy confidentiality rule does not cover it.

Article 5(2) preserves a narrow business practice: a legally authorised recording of communications and related traffic data made during lawful business activity, to provide evidence of a commercial transaction or another business communication. A recorded sales call for contract evidence fits that description better than routine recording of every employee call.

Article 5(3) covers storing information on, or gaining access to information held on, a subscriber’s or user’s terminal equipment, such as cookies and similar technologies. The subscriber or user must first give consent after receiving clear and comprehensive information about the purposes. Consent is not required where storage or access is solely for carrying out the transmission of a communication, or is strictly necessary for a service explicitly requested by the subscriber or user.

Article 6 adds retention rules for traffic data held by providers. Providers must erase traffic data or make it anonymous once it is no longer required for transmitting a communication, subject to limited exceptions for billing, interconnection payments, marketing or value added services with consent, and the Article 15(1) route. Billing permits use of necessary traffic data only while the customer can legally challenge the bill or the provider can pursue payment. This is why a provider cannot keep call detail records indefinitely for convenience.

## Article 15: the narrow door for restrictions

Article 15(1) is the provision that allows Member States to restrict the confidentiality rule. Member States can pass laws that limit the rights and duties in Article 5, Article 6, Article 8(1) to (4) and Article 9 where the limit is a necessary, appropriate and proportionate step in a democratic society to protect national security (state security), defence, public security, and to prevent, investigate, detect and prosecute criminal offences or unauthorised use of the electronic communication system.

The same paragraph lets Member States pass laws that require data to be retained for a limited time where those grounds justify it. All measures must comply with the general principles of Community law, including those in Article 6(1) and (2) TEU. Recital 11 of the directive adds that these measures must be appropriate and strictly proportionate to the intended purpose, and necessary in a democratic society, with adequate safeguards drawn from the European Convention on Human Rights.

For a provider, three consequences follow. First, the authority must point to a national legislative measure that authorises the request. A general willingness to cooperate is not a legal basis. Second, the measure must cover the type of data and the interference involved: subscriber data, traffic data and content sit at different levels of intrusion. Third, the request must be specific enough to be proportionate. A demand for every subscriber in a postcode over five years is a different proposition from a court order naming one account and a two-week window.

Article 15 is transposed differently in each Member State. The form of order, the authority that can issue it, the review available and the rules on urgent requests come from national law. A provider should have the national forms and contacts ready before a request arrives.

## Charter and ECHR: rights behind the rule

The ePrivacy rule reflects two fundamental rights. Article 7 of the Charter of Fundamental Rights protects private and family life, home and communications. Article 8 of the Charter protects personal data: each person has a right to protection of their personal data, and that data must be handled fairly, for stated purposes and on a lawful basis such as consent or another ground set out in law. Article 8 also provides a right of access and rectification, and requires that compliance with these rules be subject to control by an independent authority.

The European Convention on Human Rights protects private and family life, home and correspondence in Article 8. The European Court of Human Rights has developed the standard test for surveillance: a basis in law that is accessible and foreseeable, a legitimate aim, necessity in a democratic society, proportionality, and adequate safeguards against abuse, including independent oversight and an effective remedy. The Charter and the Convention do not replace the ePrivacy directive, but they shape how national surveillance law must be interpreted and how supervisory authorities and courts assess it.

The Commission's data protection page puts the framing directly: data protection is a fundamental right in the EU, and the EU Charter of Fundamental Rights sets it out in Article 8. That matters when a private company decides how to respond to a request. A disclosure that is technically possible under a contract or a vague statutory power may still fail the proportionality test if it is broader than the law allows.

## GDPR, the Law Enforcement Directive and the boundary

Three instruments sit around the request. The ePrivacy Directive governs the confidentiality of communications and the conditions under which providers may disclose them. The GDPR governs a private provider's processing of personal data for its own purposes, including security, billing, fraud prevention and compliance with legal obligations. The Law Enforcement Directive governs processing by competent authorities to prevent, investigate, detect or prosecute criminal offences, or to carry out criminal penalties, including safeguarding against and preventing threats to public security. The GDPR itself excludes that processing from its scope in Article 2(2)(d), and the Commission's page identifies the law enforcement directive as a separate instrument.

When Bracken discloses data to the police, the disclosure is a processing operation by Bracken. Its lawful basis is usually legal obligation under Article 6(1)(c), where the disclosure is required by Union or Member State law, or, in a narrow case, legitimate interests under Article 6(1)(f), which may cover legal claims. But Article 6(1)(c) does not override Article 5 of the ePrivacy Directive. The provider still needs the legal authorisation that satisfies Article 15(1) and the national implementing law. Once the police receive the data, their own processing falls under the Law Enforcement Directive and national police law, not under the GDPR.

Article 23 of the GDPR allows Member State law to restrict data subject rights, including transparency and access, when the restriction respects the essence of fundamental rights and is necessary and proportionate to safeguard national security, defence, public security, or the prevention and investigation of crime. Article 15 of the ePrivacy Directive plays a similar role for communications data. So a provider may be legally prohibited from telling a subscriber that a request was received. That prohibition must come from law, not from a preference for secrecy.

Requests from outside the EU need a separate check. Article 48 of the GDPR provides that a court judgment or an administrative decision from a third country that orders a controller or processor to hand over personal data can be recognised or enforced only when a treaty between that country and the Union or a Member State is in force, for example a mutual legal assistance agreement. The EDPB has published Guidelines 02/2024 on Article 48 GDPR. A foreign court order is not automatically a legal obligation under EU law, and a provider should route it through legal counsel and the mutual legal assistance process rather than disclose on the strength of the order alone.

## Triage: a request lands in the legal mailbox

A defensible process treats every request the same way until the facts justify a different route.

1. Verify the requester. Confirm the authority, the officer's identity and the official channel. Call the published number or use the official portal. Do not reply to an email address that has not been verified, and do not send data to a personal mailbox.
2. Identify the legal instrument. Is it a court order, a warrant, a statutory production notice or an urgent request under a specific provision? Check that the instrument covers the data categories and the time period requested.
3. Check scope and proportionality. Ask for clarification if the request is broad, and push back in writing if it is a fishing expedition. A request for one subscriber and a two-week window is easier to assess than a demand for every subscriber in a region.
4. Classify the data. Separate subscriber data, traffic data and content. Content and communications data need the strongest authority. Do not treat IP session records as ordinary subscriber data without checking national law.
5. Check confidentiality. Can the subscriber be notified? National law or the order may prohibit tipping off. Record the reason if notification is withheld.
6. Minimise and secure the disclosure. Provide only the authorised records, in a secure format, to a verified recipient. Do not send bulk exports.
7. Log the decision. Record the requester, the legal instrument, the data categories, the reviewer, the date and the disclosure made. Keep the record for the period set in the legal retention policy.
8. Escalate. Legal counsel, the DPO and senior management should see unusual requests, foreign orders and emergency demands.

| Request | Typical legal route | What to check | Can the customer be told? |
|---|---|---|---|
| Domestic police fraud investigation | Court order, warrant or statutory production notice under national law implementing Article 15 | Named account, period, data categories, issuing authority | Often restricted by the order or national law |
| Tax authority request | Statutory tax information power | Legal basis, scope, proportionality, tax secrecy rules | Check national tax rules |
| Foreign court order | International agreement or mutual legal assistance; Article 48 GDPR | Whether an agreement applies and what it covers | Do not disclose before legal review |
| Emergency missing person request | National emergency procedure | Immediate risk to life, minimum data, retrospective review | Document the decision and notify if allowed |
| Civil litigation disclosure | Civil court order | Relevance, proportionality, rights of third parties | Usually known to the parties |

## Building a defensible request process

The process starts before a request arrives. Keep a single intake mailbox for legal requests, publish the route to staff, and train customer service and retail teams never to release subscriber data to a caller. A fake police email or a phone call with an incident number is a common social engineering attempt. Verification protects the subscriber and the provider.

Use a request log with fields for the requester, authority, instrument, scope, data disclosed, decision and reviewer. Keep template responses for clarification requests and for refusals. Define an escalation matrix: who signs off a routine court order, who handles an emergency, who contacts external counsel for a foreign order. Store disclosed records separately from ordinary customer data so that the disclosure itself can be audited.

Transparency reports are a useful accountability tool. Where national law permits, publish aggregate figures on the number of requests received, the number complied with and the categories of authority. Do not publish information that would compromise an investigation or breach a non-disclosure order. Review the process once a year with legal, security and the DPO, and update it when national law or a court decision changes the rules.

If Bracken releases records by mistake, start its breach procedure immediately. For publicly available electronic communications services, check ePrivacy Article 4(3), the applicable implementing rules and deadlines. Notify the competent national authority without undue delay and assess likely adverse effects on the subscriber for individual notification. Apply GDPR Article 95 to avoid duplicating equivalent obligations. Check Articles 33 and 34 separately for processing outside that specific regime.

:::exam-lens Separating the instruments in a surveillance request

Bracken should verify the police request through an independent channel. The incident number and requested 24-hour turnaround establish no power to compel disclosure. Ask for the statutory authority, date range and scope for traffic data. Check the tax authority's powers separately. For an order from a third country, check recognition under Article 48, a lawful basis and a Chapter V route before disclosing anything.

:::

:::warning A polite email is not a legal order

A request from a police officer's email account, or a screenshot of a court document, is not enough to release subscriber data. Verify the requester through an official channel, confirm the legal instrument and its scope, and record the decision. Urgent requests exist, especially where life or safety is at risk, but they should follow the emergency procedure in national law and be reviewed afterwards. If the request comes from a foreign authority, check whether an international agreement applies before any disclosure.

:::
