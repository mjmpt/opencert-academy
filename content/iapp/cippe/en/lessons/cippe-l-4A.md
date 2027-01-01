---
id: cippe-l-4A
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4A]
title: "Territorial scope: establishment and targeting under Article 3"
summary: "Explains the three routes into the GDPR's territorial scope, the establishment and targeting tests in the EDPB Guidelines 3/2018, the Article 27 representative, and the separate Chapter V question."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the processing of personal data in the context of the activities of an establishment of a controller or a processor in the union", "this regulation applies to the processing of personal data of data subjects who are in the union by a controller or processor not established in the union", "the monitoring of their behaviour as far as their behaviour takes place within the union"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-32018-territorial-scope-gdpr-article-3-version_en
    title: "Guidelines 3/2018 on the territorial scope of the GDPR (Article 3), EDPB"
    checked: 2027-01-01
    expect: ["guidelines 3/2018 on the territorial scope of the gdpr (article 3)"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-052021-interplay-between-application-article-3_en
    title: "Guidelines 05/2021 on the interplay between Article 3 and Chapter V, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 05/2021 on the interplay between the application of article 3"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/data-protection-eu_en
    title: "Legal framework of EU data protection, European Commission"
    checked: 2027-01-01
    expect: ["data protection is a fundamental right in the eu"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Northwind Analytics trade fair lead

Northwind Analytics is a Boston software company with no office in Europe. Its workplace safety app is sold online, its sales team exhibits at a trade fair in Amsterdam, and its marketing team runs campaigns in German and French. The app also tracks how customers move through warehouses and records their browsing inside the app. A Dutch customer sends a deletion request. The general counsel asks two questions: does the GDPR apply to Northwind at all, and if it does, must the company appoint someone in the Union to answer requests like this one? The answers start with Article 3 and the EDPB's Guidelines 3/2018.

:::

## Processing in the context of an establishment

Article 3(1) applies the GDPR when a controller or processor carries out processing tied to what an establishment in the Union does, whether that processing happens inside the Union or elsewhere. The test has two parts: there must be an establishment, and the processing must sit in the context of that establishment's activities.

The EDPB's Guidelines 3/2018 read an establishment as genuine activity carried on through stable arrangements. Legal form is not decisive. A subsidiary, a branch or an office can qualify, and in some circumstances a single employee or agent may be enough. What matters is whether the arrangement is stable and whether real activity is carried on.

The "context of the activities" part is often where cases turn. A US manufacturer with a small Brussels sales office that employs staff, signs contracts and handles customer accounts is processing in the context of that office when it sends those customer records to its US server for support. The server location does not decide the question. The office's activity brings the processing into scope.

Compare that with a foreign company whose products are merely distributed by an independent importer in Europe. The importer may be its own controller for some processing, and the foreign company may have no establishment and no targeting of its own. Distribution alone does not create an establishment for the manufacturer. Document the facts: who employs the people, who signs contracts, who sets prices, and what the EU entity actually does.

## Offering goods or services to people in the Union

Article 3(2)(a) reaches a controller or processor outside the Union that offers goods or services to data subjects in the Union, whether or not payment is involved. Free services fall in scope. The data subject's nationality or residence is not the trigger by itself; the test is whether the person is in the Union when the processing occurs and whether the offering is directed at people there.

The Guidelines 3/2018 list signals that help show targeting. They include advertising or marketing campaigns aimed at data subjects in the Union, mentions of customers or users in the Union, prices in a Member State currency, delivery options to Member States, and customer service or terms offered in a local language. No single signal settles a case. Take them together.

A website that can be opened from Paris or Prague is not enough. A company that sells only domestically, uses one language for its home market and does not ship abroad may still be reachable worldwide without offering anything to people in the Union. Northwind crosses the line: trade fair attendance in Amsterdam, campaigns in German and French, and an app promoted to EU warehouse operators all point toward offering services to people in the Union.

## Monitoring behaviour inside the Union

Article 3(2)(b) covers the monitoring of data subjects' behaviour where that behaviour takes place within the Union. Monitoring includes tracking and profiling online: cookies and similar identifiers, device and IP data, location history, browsing and app analytics, and the construction of behavioural profiles. A controller does not need to be selling anything to fall under this limb.

The Guidelines 3/2018 stress that monitoring must be more than collecting data in passing. A website that logs an IP address for security may not be monitoring behaviour. A service that follows a person across sites, measures engagement over time, builds segments or predicts preferences is. Geographic location matters: if a US retailer tracks a tourist's browsing while the tourist is in Italy, that behaviour takes place within the Union. If the same person is tracked after returning to Brazil, the monitoring of that later behaviour sits outside the Union.

For Northwind, the warehouse movement records and in-app browsing history are used to analyse how workers and customers behave. That is the kind of activity Article 3(2)(b) addresses, even if the company sells only through a US contract.

## Article 3(3) and the limits of territorial scope

Article 3(3) applies the GDPR to a controller with no Union establishment when it operates somewhere Member State law reaches through public international law. Embassies, consulates and similar posts are the usual example. It is a narrow rule.

The three limbs of Article 3 are alternatives, not a sequence. Check them in any order, but record which one applies. The analysis matters for the representative requirement and for transfer questions.

| Limb | Who it catches | Question to ask | Northwind |
|---|---|---|---|
| Article 3(1) | Controller or processor with an EU establishment | Is the processing in the context of that establishment's activities? | No EU establishment |
| Article 3(2)(a) | Non-EU controller or processor offering goods or services | Is the offer directed at data subjects in the Union? | Yes, EU trade fair and local campaigns |
| Article 3(2)(b) | Non-EU controller or processor monitoring behaviour | Does the monitoring track behaviour inside the Union? | Yes, app analytics |
| Article 3(3) | Non-EU controller where Member State law applies by international law | Does public international law extend Member State law? | No |

## The representative in the Union

Where Article 3(2) applies, Article 27 requires the controller or processor to designate a representative in writing. The representative must be established in a Member State where the data subjects are whose data is processed, or whose behaviour is monitored. The representative is the contact point for data subjects and supervisory authorities on processing issues, in addition to or instead of the controller.

Two exemptions matter. The first covers occasional processing that does not include large-scale special category or criminal offence data and is unlikely to create risk for individuals. The second covers public authorities and bodies. A small, regular consumer app with millions of users will not fit the first exemption.

Designating a representative does not move legal responsibility to that person. Article 27(5) says the designation is without prejudice to legal actions against the controller or processor itself. The representative should have a written mandate, access to the processing records, and a route to escalate requests. In practice, a named firm or employee receives correspondence, logs requests and contacts the controller.

## How Article 3 and Chapter V fit together

A company can be in scope under Article 3 and still face a separate question about international transfers under Chapter V. The EDPB's Guidelines 05/2021 on the interplay between Article 3 and Chapter V address when transfer rules apply alongside territorial scope. The practical point is simple: being subject to the GDPR because you target people in the Union does not exempt you from Chapter V when you make personal data available to another controller or processor in a third country.

Northwind collects data from EU customers and sends it to its Boston platform team and to a support vendor in India. The collection is assessed under Article 3(2). The onward disclosures to Boston and India are assessed under Chapter V, with an adequacy decision, appropriate safeguards or a derogation as the possible route. Do not collapse the two analyses into one.

:::warning A single employee is not a loophole

A foreign company sometimes argues that a one-person EU sales office is too small to count. Size is not the test. The Guidelines 3/2018 focus on stable arrangements and real activity. If the person negotiates, sells or services customers on the company's behalf, the processing attached to that activity can fall under Article 3(1). Review the arrangement whenever the role changes.

:::

## A decision sequence for Northwind

1. Does Northwind have an establishment in the Union? List offices, employees, agents and stable arrangements. If none, Article 3(1) is not the route.
2. Is it directing an offer of goods or services at data subjects located in the Union? Record the language, currency, delivery, advertising and customer-facing evidence.
3. Is it monitoring behaviour of data subjects in the Union? Identify the tracking, analytics and profiling, and where the behaviour occurs.
4. If either Article 3(2) limb applies, confirm the Article 27 representative and the written mandate.
5. For each onward disclosure outside the Union, run a separate Chapter V transfer analysis.
6. Document the conclusion and the date, because scope can change when the company opens an office or launches a campaign.

:::exam-lens Establishment, offering and monitoring

This objective asks you to distinguish three routes into scope and to match facts to the right route. Establishment is about stable arrangements and the context of their activities, not where the server sits. Offering is about direction toward people in the Union, not mere accessibility of a website. Monitoring is about tracking behaviour where the behaviour happens. Common confusions include treating an EU customer or an EU passport as sufficient for Article 3(2), treating a foreign distributor as an establishment, and forgetting that Article 3(2) brings the representative duty under Article 27. When a scenario includes a non-EU company, first ask which limb applies, then ask what follows from that limb.

:::

:::predict A US team opens a one-person sales office in Lisbon. The employee signs three customer contracts, and the company processes those customers' data on servers in Texas. Is the GDPR engaged?

Yes. Article 3(1) looks at processing in the context of an establishment's activities. A stable office with an employee who negotiates and signs contracts is an establishment, and the customer processing is in the context of that activity. The Texas servers do not take the processing outside the regulation. The representative question under Article 27 does not arise on this route, because Article 3(2) is not the basis.

:::
