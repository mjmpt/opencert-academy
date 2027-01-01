---
id: cippe-l-4Ab
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4A]
title: "Material scope, the household exemption and other exclusions"
summary: "Walks through Article 2 material scope, the purely personal or household exemption, the Law Enforcement Directive, the EUDPR, anonymous data and deceased persons, with a scope check to run before lawful basis."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["this regulation applies to the processing of personal data wholly or partly by automated means", "the processing of personal data by a natural person in the course of a purely personal or household activity", "the processing of personal data by competent authorities for the purposes of the prevention"]
  - url: https://commission.europa.eu/law/law-topic/data-protection/data-protection-eu_en
    title: "Legal framework of EU data protection, European Commission"
    checked: 2027-01-01
    expect: ["the law enforcement directive (led)", "data protection is a fundamental right in the eu"]
  - url: https://eur-lex.europa.eu/eli/reg/2018/1725/oj
    title: "Regulation (EU) 2018/1725 (EUDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["responsible for monitoring the processing of personal data by the union institutions and bodies"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-32018-territorial-scope-gdpr-article-3-version_en
    title: "Guidelines 3/2018 on the territorial scope of the GDPR (Article 3), EDPB"
    checked: 2027-01-01
    expect: ["guidelines 3/2018 on the territorial scope of the gdpr (article 3)"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Kestrel Lettings corridor camera

Kestrel Lettings manages 200 rented flats in a medium-sized city. A landlord who lives in one of the flats installs a doorbell camera that records the shared corridor and the street outside. A tenant complains. Separately, Kestrel's own lobby has a camera, and the local police ask for footage from a night when a car was vandalised. The operations manager also asks whether a spreadsheet of former tenants must stay on file. Before anyone reaches for Article 6, the team has to decide whether the GDPR applies to each activity, or whether another instrument or no instrument does.

:::

## The two gateways in Article 2(1)

Article 2(1) applies the GDPR to personal data handled by automated means in whole or in part, and to manual processing where those data belong to a filing system or are meant to join one. Almost every digital system meets the first gateway. Paper records meet the second only when they are structured enough to be a filing system.

Article 4(6) defines a filing system as any structured collection of personal data that can be retrieved by specific criteria, whether it is held in one place, in several places or spread across locations. A box of unsorted invoices is not a filing system. A cabinet organised by client name and year is. Loose notes that are never intended to be filed sit outside the GDPR's material scope, although security and confidentiality duties may still apply under other rules.

The distinction matters in small offices. A handwritten visitor book kept at reception is a structured set of names and times, so it is likely a filing system. A stack of sticky notes with phone messages is not. The answer does not change the good practice: keep both secure and dispose of them on time.

## The household exemption

Article 2(2)(c) excludes processing that an individual carries out as part of private or domestic life. Recital 18 explains that this has no connection to a professional or commercial activity. Correspondence, address books, social networking and online activity in a personal capacity are the examples given.

The exemption is narrow and fact-specific. It belongs to a natural person, not to a company. A landlord who rents out property is running a business, even if the property is the landlord's former home. A sole trader who keeps client records in the same address book is processing those records in a professional capacity. A family photo album is personal; a photographer's client gallery is commercial.

Cameras need care. A camera that records only inside a private home for household security is the classic case for the exemption. A doorbell camera aimed at a shared corridor, a neighbour's door or a public street goes beyond the household. In Kestrel's case, the landlord is a natural person, but the camera records a shared space used by tenants and the landlord rents property commercially. The exemption is unlikely to cover it. The processing may fall to the GDPR or to national law on camera surveillance, depending on the facts.

## Activities outside Union law and law enforcement

Article 2(2)(a) excludes processing in the course of an activity outside the scope of Union law. National security is the usual example. Article 2(2)(b) excludes processing by Member States carrying out activities under Chapter 2 of Title V of the TEU, the common foreign and security policy.

Article 2(2)(d) is the law enforcement exclusion. It covers processing by competent authorities that serves to prevent, investigate, detect or prosecute criminal offences, or to carry out criminal penalties, including work to safeguard against and prevent threats to public security. That processing is not left unregulated. Directive (EU) 2016/680, the Law Enforcement Directive or LED, governs it, with national transposition. The Commission's data protection page describes the LED as protecting the fundamental right to data protection when criminal law enforcement authorities use personal data.

When the police ask Kestrel for lobby footage, Kestrel is a private company, not a competent authority. Its own processing of the footage is still assessed under the GDPR. The police's later processing of the copy they receive is assessed under the LED and national law. Kestrel should check the legal basis for the disclosure and record the request. Do not assume the police request converts Kestrel's whole CCTV system into a law enforcement system.

## EU institutions and the EUDPR

Article 2(3) originally pointed to Regulation (EC) No 45/2001 for processing by Union institutions, bodies, offices and agencies. That instrument has since been replaced by Regulation (EU) 2018/1725, the EU Data Protection Regulation or EUDPR. The Commission's page lists the EUDPR alongside the GDPR and the LED as the three main pieces of EU data protection legislation.

The EUDPR applies to EU institutions and bodies, not to private firms or Member State authorities. The European Data Protection Supervisor supervises that processing. A company that supplies a service to an EU institution is not thereby governed by the EUDPR for its own processing; it may be a processor for the institution, while its own obligations under the GDPR depend on its own role and scope.

## Anonymous data, deceased people and national room to move

The GDPR protects natural persons. Anonymous information, meaning data that cannot be linked to an identified or identifiable person, falls outside the material scope. As the earlier lesson on personal data explains, anonymisation is a high bar and pseudonymised data remains personal data.

Recital 27 states that the GDPR does not apply to personal data of deceased persons. Member States may provide their own rules for deceased people, for example for access to medical records by relatives. Check national law before refusing or granting such a request.

Member State law also shapes the GDPR itself. Article 9(4) allows additional conditions for genetic, biometric and health data. Article 23 allows restrictions on rights by legislative measure. Employment, tax, health and research rules often add requirements. Material scope is a European question; several of its details are answered at national level.

| Activity | Likely instrument | Reason |
|---|---|---|
| Kestrel lobby CCTV used for building security | GDPR | Private controller, automated processing of personal data |
| Landlord doorbell camera covering shared corridor | GDPR or national law | Shared space and commercial letting, outside the household |
| Police analysing footage after a report | LED and national law | Competent authority for criminal investigation |
| EU agency processing staff records | EUDPR | Processing by an EU institution or body |
| Family address book kept at home | Outside the GDPR | Purely personal or household activity |

## A scope check before lawful basis

Use this order. It saves rework when a team has already drafted a privacy notice for processing that is not in scope.

1. Is there personal data relating to a living natural person? If the data are genuinely anonymous, stop and record the test.
2. Is the processing automated, or manual within a filing system? If neither, the GDPR does not apply, though other rules may.
3. Is a natural person acting purely for personal or household purposes with no professional or commercial link? If yes, Article 2(2)(c) may exclude it.
4. Is a competent authority processing for law enforcement purposes? If yes, look to the LED and national law.
5. Is an EU institution or body processing? If yes, look to the EUDPR.
6. Does the activity fall outside Union law or within the common foreign and security policy? If yes, the GDPR is excluded.
7. Only then identify the controller, the lawful basis and the obligations that follow.

:::warning "Personal use" is a finding, not a label

Teams sometimes mark a processing activity as personal or household because the data sits on someone's phone or because the volume is small. The exemption asks who is acting and why. A company phone used for client calls is a business tool. A home camera pointed at a shared entrance is not a private diary. Write down the facts that support the exemption and review them when the use changes. If the exemption fails later, the absence of a lawful basis and records is exposed at the worst moment.

:::

## Applying the sequence to Kestrel

The lobby camera is automated processing of images of tenants and visitors by a letting company. The GDPR applies, and Kestrel needs a lawful basis, a notice and a retention period. The landlord's doorbell camera covers a shared corridor. The landlord is a natural person, but the letting relationship and the shared space take the activity outside a purely household one. Kestrel should raise it with the landlord under the tenancy terms and check national rules on camera surveillance.

The police request does not change Kestrel's own role. Kestrel decides whether to disclose, on a lawful basis and under national law, and records the decision. The police handle their copy under the LED. The spreadsheet of former tenants is personal data in a filing system. Kestrel must keep it only as long as needed and should be able to explain the retention period. None of these steps begins with Article 6 until the scope check is complete.

:::exam-lens Scope, exemption and instrument

This objective asks you to decide whether the GDPR applies before you analyse lawful basis. Separate three moves: is the processing within the material scope (automated means or a filing system), does an exclusion apply (household, outside Union law, law enforcement, EU institutions), and which instrument then governs (GDPR, LED, EUDPR, national law). Common confusions include treating a landlord or sole trader as a household, assuming any CCTV is automatically in scope regardless of the household setting, applying the GDPR to police processing that belongs to the LED, and treating anonymised data as pseudonymised. A scenario may ask which instrument applies; answer that first, then explain the consequence.

:::
