---
id: cippe-l-4Bb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-4B]
title: "Data protection by design and by default"
summary: "Explains Article 25 and the EDPB Guidelines 4/2019, separating design measures from protective defaults, and works through a product design review that tests what happens when a user changes nothing."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the controller shall implement appropriate technical and organisational measures", "data protection by design and by default"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-42019-article-25-data-protection-design-and_en
    title: "Guidelines 4/2019 on Article 25 Data Protection by Design and by Default, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 4/2019 on article 25 data protection by design and by default"]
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

:::brief Trellis Health booking app

Trellis Health runs 12 clinics and is launching a patient appointment app. In the first build, new patient profiles are visible to other patients by default, the app keeps location tracking on after check-in, and marketing messages are pre-selected. The product manager says the team will add a privacy notice at launch and a settings page in the next release. The data protection officer asks for a design review before the pilot, because the default settings already decide how much data the app collects and who can see it.

:::

## Article 25(1): building safeguards into the design

Article 25(1) requires the controller to implement appropriate technical and organisational measures, such as pseudonymisation, that are designed to put data protection principles into effect. The measures must be built in both when the means of processing are determined and when processing takes place. The obligation is not satisfied by a document written after launch.

The factors in Article 25(1) are the state of the art, the cost of implementation, the nature, scope, context and purposes of processing, and the risks of varying likelihood and severity for individuals. A booking app that handles health data needs stronger controls than a public events calendar. The measures should implement principles such as data minimisation and integrate safeguards into the processing so that the requirements of the regulation are met.

The EDPB's Guidelines 4/2019 on Article 25 explain that data protection by design is about how the controller chooses the architecture, processes and settings. Pseudonymisation, access controls, separate databases, automatic deletion and clear data models are design choices. So is the decision to collect a field at all.

## Article 25(2): by default only what is necessary

Article 25(2) addresses what happens when the individual does nothing. The controller must implement measures so that, by default, only personal data necessary for each specific purpose are processed. That applies to the amount of data collected, the extent of processing, the storage period and accessibility. In particular, by default personal data must not be made accessible to an indefinite number of people without the individual's intervention.

A patient should not have to hide a new profile. Leave marketing consent unchecked. Stop navigation on arrival and enforce retention limits, including any statutory minimum. Trellis chooses automated deletion to prevent missed deadlines.

Defaults also affect security and access. A staff portal that shows every patient record to every receptionist until someone changes a role is not privacy by default. Role-based access, minimum necessary fields and short default retention periods are design measures that apply without user action.

## What the EDPB Guidelines 4/2019 expect

The EDPB Guidelines 4/2019 treat Article 25 as a continuous obligation across the lifecycle. Controllers should act at the design stage, before processing starts, and keep reviewing when the processing or the risk changes. The guidelines connect Article 25 to the accountability principle: the controller must be able to show why a measure was chosen and how it works.

Design determines whether the app can limit access by role. Defaults determine which records a new receptionist can see on first login. Test both.

Article 25(3) allows an approved certification mechanism under Article 42 to be used as an element in demonstrating compliance with Article 25(1) and (2). Certification does not replace the controller's own assessment. It adds evidence.

## A design review table for Trellis

The table turns the first build into specific decisions. Each row names the principle at stake and the change required before the pilot.

| Feature | Default in first build | Principle at stake | Required change |
|---|---|---|---|
| Patient profile visibility | Visible to all patients | Data minimisation, confidentiality | Private by default, sharing opt-in per contact |
| Location tracking | On after check-in | Data minimisation, storage limitation | Use only on request for directions and stop on arrival |
| Marketing messages | Pre-selected | Fairness, consent | Leave the box empty and separate from service messages |
| Appointment history | Kept indefinitely | Storage limitation | Retention schedule with automated deletion |
| Analytics SDK | Collects contacts and device IDs | Data minimisation | Remove contact access, minimise identifiers |

The first row is the clearest failure. A patient who never opens the settings page has not chosen to share health information with other patients. The fix is not a better notice; it is a different default. The same logic applies to the analytics SDK: if the app does not need the contact list to book an appointment, the design should not request it.

## Technical and organisational measures

The EDPB's small business guide on securing personal data describes security as appropriate technical and organisational measures that ensure a level of security appropriate to the risk, adapted to the context, the state of the art and the risk to individuals. Article 25 uses a similar set of factors for design.

Technical measures include encryption, pseudonymisation, access control, logging, backup and automated deletion. Organisational measures include policies, training, clear ownership of settings, change control and vendor review. A design review should check both. An encrypted database with a shared administrator account still allows excessive access. A strict access policy with no logging cannot show who viewed a record.

## Evidencing design decisions

The controller has to demonstrate that the measures were chosen deliberately and still operate. Useful evidence includes the design record, the data inventory for the feature, DPO advice, any DPIA, the configuration baseline, test results for a fresh account and the change log for later releases.

Test the defaults, not only the settings page. Create a new patient account, change nothing, and record what is visible, collected and retained. Repeat the test after each release that touches permissions or retention. If a certification is used under Article 25(3), keep the scope statement and check that the certified features match the live build.

:::predict A clinic app lets patients choose who can see their appointment details. By default, the setting is "visible to all patients". A patient never opens the settings page. Does the design meet Article 25(2)?

No. By default, personal data should not be accessible to an indefinite number of people without the individual's intervention. The patient's silence is not an intervention. The default should be private, with sharing available only after a deliberate choice.

:::

## Worked decision sequence for Trellis

1. List the data the feature collects, the purpose of each field and who can see it. Remove fields that are not necessary for booking or care.
2. Set the defaults: private profile, location off unless needed, marketing off, shortest workable retention.
3. Add technical controls: role-based access, encryption, audit logging and automated deletion.
4. Test a new account without touching settings and record what happens.
5. Write the design record: principle, measure chosen, reason, owner and review date.
6. Reopen the review before any release that adds a data source, a recipient or a new purpose.

:::exam-lens Design, default and evidence

Create two test accounts. If the second account can see the first patient's appointments without permission, that disclosure is unnecessary for booking even in a closed group. Correct the default and repeat the test. Before sharing health data, verify both an Article 6 basis and an Article 9 condition.

:::
