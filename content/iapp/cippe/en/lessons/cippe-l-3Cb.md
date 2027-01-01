---
id: cippe-l-3Cb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-3C]
title: "Privacy notices: layered notices, icons and version control"
summary: "Builds on the Article 13 and 14 content and timing rules covered in the transparency lesson, and focuses on the design of privacy notices: layered notices, standardised icons, just-in-time prompts, updates and version control."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["collected for specified, explicit and legitimate purposes", "the existence or absence of an adequacy decision by the commission"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/reform/rights-citizens_en
    title: "Information for individuals: rights under the GDPR, European Commission"
    checked: 2027-01-01
    expect: ["right to be informed"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/respect-individuals-rights_en
    title: "Respect individuals' rights, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["right to be informed", "the data controller is under an obligation to respond to requests of data subjects"]
  - url: https://www.edpb.europa.eu/sme/be-compliant/process-personal-data-lawfully_en
    title: "Process personal data lawfully, EDPB data protection guide for small business"
    checked: 2027-01-01
    expect: ["consent must be free, specific, informed and unambiguous"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A parking app rebuilds its notice

ParkLine operates a mobile app that lets drivers pay for street parking in four cities. The app collects location while it is open, payment card details, licence plate and, on Android, the device advertising identifier. The current privacy notice is a single screen of dense legal text behind a link on the payment confirmation page. The product team is rebuilding the onboarding flow and asks the privacy team for a notice that will pass an app store review, satisfy Article 12 and survive a supervisory authority query. The team also wants to know whether it needs one notice or several.

:::

## What a notice is for

A privacy notice is the public face of Article 12. It does not replace the lawful basis, the security measures or the record of processing. It tells the person what the controller will do with the data, before or at the point where the data are collected, in language they can understand. The Commission's rights page describes the right to be informed as the right to obtain information about the processing of personal data, and lists the items a person should receive.

A mobile app may also have platform-specific privacy disclosure and review requirements. Check each store's current rules separately; those disclosures do not replace the GDPR notice. A notice that lists "analytics" while a software development kit sends advertising identifiers may fail both a platform review and Article 12.

A notice also has to work as evidence. When a complaint arrives, the question is often what the person saw at the moment of collection, not what the notice says today. That is why the design, the version and the date belong in the same file as the text.

## Where the content rules live

The full Article 13 and Article 14 checklist, the timing triggers and the one month rule are set out in the transparency lesson (cippe-l-3C). This lesson builds on that material and does not repeat the lists. Carry three points into the design work.

First, direct collection under Article 13 and indirect collection under Article 14 do not carry the same content. Article 14 adds the source of the data and the categories of data, while Article 13 adds the statutory or contractual requirement item. Second, timing is part of the design: a notice on a receipt after payment is late for direct collection. Third, one detail is easy to miss when a transfer is described. Article 13(1)(f) treats a transfer under the second subparagraph of Article 49(1) in the same way as a transfer under Article 46 or 47, so the notice needs a reference to the safeguards for that route as well.

A designer who copies a generic template without checking which article applies will miss those differences. The template may also carry a recipient list from another product, which is how a notice ends up describing a processor the app no longer uses.

## Layered notices: what goes in the first layer

The GDPR does not use the term layered notice. Article 12(1) asks for information in a concise, transparent, intelligible and easily accessible form, and Article 12(7) allows standardised icons to give an easily visible, intelligible and clearly legible overview of the intended processing. In practice, a short first layer followed by a full notice meets those words better than one long page, because the reader sees the essentials at the point of decision and can open the detail if they want it.

A first layer for a parking app might contain:

| First layer element | Example for ParkLine | Why it belongs here |
|---|---|---|
| Who is responsible | ParkLine Ltd, with a contact address and DPO contact where applicable | The person knows who to ask |
| Core purposes | Managing parking sessions, payment and receipts | The reason the person is using the app |
| Optional purposes | Marketing and advertising measurement, with a separate choice | The person can refuse without losing the service |
| Lawful bases | Contract for the parking session; a separate valid consent for advertising where required, subject to applicable ePrivacy rules | The basis shapes the rights that apply |
| Main recipients | Payment provider, parking enforcement partners | The person expects some sharing and should see the rest |
| Transfers | Whether data leave the EEA and the tool used | A transfer is a decision point for the reader |
| Rights and complaint | Short list of rights and the supervisory authority | The person knows what they can ask for |
| Link | Full notice and a contact route | Detail is one tap away |

A first layer should stand on its own for the decision the person is making on that screen. It should not be a sales summary that omits a recipient or a transfer the person would care about. If the first layer says that location is used to manage parking sessions, it must not hide that the same signal feeds advertising measurement. The test is whether a reader can answer who controls the data, why it is collected, who receives it and what choice they have without opening the full text.

The full notice then carries the retention criteria, the categories of recipients, the safeguards for transfers, the right to withdraw consent, the automated decision-making statement and the source of any data received from partners. Keep one approved text and use it to prepare the app, website and customer service script so that their information stays consistent.

Some organisations use more than two layers, for example a short prompt, a one page summary and the full notice. More layers can help if each layer is consistent and the last layer is complete. They fail when the layers contradict each other or when a layer is used to bury an item that belongs in the first layer. Keep one master text and generate each layer from it so that a change to a recipient or a purpose reaches every version.

## Icons and just-in-time prompts

Article 12(7) lets a controller combine the Article 13 and 14 information with standardised icons. Where the icons are presented electronically, they must be machine-readable. An icon is a summary, not a substitute: the written notice still has to exist and still has to be complete.

An icon also has to be clear without a legend. A padlock, a location pin or a clock can suggest security, location or retention, but the meaning depends on the context and on the written notice. If the icon is ambiguous or is used only as decoration, it adds nothing and may confuse. Article 12(7) allows icons to give an overview; it does not remove any Article 13 item from the written text. Article 12(8) gives the Commission power to adopt delegated acts on the information presented by standardised icons, so check the current text before treating a symbol as settled.

Just-in-time prompts are a different device. A prompt asks for location or advertising consent when the feature first needs it, rather than in a bundle at install. That pattern serves the intelligibility test in Article 12 and the consent rules at the same time, because the person sees the request in context. The prompt does not remove the duty to give the Article 13 information; it moves the explanation to the moment when it means something.

A prompt should not be a trap. If the app asks for location when the user taps a parking session, the prompt should explain why the feature needs it and what happens if the user declines. A prompt that appears on first launch before the person has seen the service, or that blocks the core function until the person accepts optional advertising, fails the free choice test. Keep the accept and decline paths equally easy to find, and record which prompt version the person saw.

## Updates and version control

A notice needs review when a purpose, recipient, processor or transfer changes. Article 13(3) and Article 14(4) specifically require information about a new purpose before the further processing begins. For other changes, check whether the existing notice remains accurate and whether another applicable duty requires an update or advance communication. Keep the previous versions with dates, because a complaint or an audit may ask what the person saw when the data were collected. If the app shows a notice version identifier in the settings screen, support staff can answer that question without a search.

A simple version record has five fields: version number, date the version went live, author or approver, the purpose or recipient that changed, and the route to the archived copy. The record should link to the signed text and to the screen or email that delivered it. When a purpose changes, tell the person about the new purpose before further processing begins. For other substantive changes, determine whether updated information or advance communication is required. A cosmetic change such as a corrected typo may not need a new notification, but it still needs a new version if the meaning could change.

Watch for drift between the notice and the systems that feed it. A new analytics kit, a new support vendor or a new payroll processor can change the recipients without anyone editing the notice. Add the notice review to the change process for new vendors and new features, not only to the annual privacy review. The worked review below turns that into a short checklist.

:::predict The ParkLine team proposes to put the full Article 13 text in a modal at first launch, with a single "continue" button. Is that enough?

No. A modal can present a complete Article 13 notice, but the team must ensure that it is clear, accessible and provided at collection. A continue button cannot serve as consent for optional advertising. Where consent is required under the GDPR or applicable ePrivacy rules, ask for it separately and explain the choice in context.

:::

## A worked review of the ParkLine notice

1. Read the notice as a driver, not as a lawyer. Can you tell who controls the data, why location is collected and how long the receipt is kept after one read?
2. Match every purpose in the notice to a lawful basis in the record of processing. A purpose with no basis is a finding before the notice is even published.
3. Check the recipients against the software development kit inventory. An advertising identifier sent to a broker is a recipient the notice must cover.
4. Check the transfer section. If the analytics provider stores data outside the EEA, the notice must say so and name the tool or the adequacy decision.
5. Check the retention statement. "As long as necessary" is a criterion only if the notice also explains how the controller decides.
6. Check the optional purposes. Marketing and advertising measurement need a separate choice, and where consent is the basis the notice must explain the right to withdraw.
7. Check the first layer against the full notice. Every purpose, recipient and transfer in the first layer must match the full text.
8. Record the version, the date and the person who approved it.

:::exam-lens Telling content, timing and design apart

This objective asks you to distinguish what must be said, when it must be said and how it is presented. The content and timing rules are set out in cippe-l-3C; the design decisions are the focus here. The content decision turns on the difference between Article 13 and Article 14: the source of the data and the categories of data belong to indirect collection, while the statutory or contractual requirement item belongs to direct collection. The timing decision turns on the earliest trigger: collection for Article 13, and for Article 14 the earlier of one month, first communication or first disclosure. The design decision turns on Article 12(1) and 12(7): concise, intelligible, easily accessible language and optional icons. Common confusions include treating a layered notice as a legal requirement rather than a design technique, assuming a notice can be shortened by dropping the lawful basis, and forgetting that a change of purpose needs information before the new processing starts.

:::
