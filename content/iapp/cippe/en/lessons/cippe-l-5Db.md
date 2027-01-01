---
id: cippe-l-5Db
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5D]
title: "Cookies, social media and dark patterns"
summary: "Explains the Article 5(3) ePrivacy rule for cookies and similar technologies, the EDPB guidance on deceptive design patterns and social media targeting, and how to review a cookie banner and fix what it hides."
sources:
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/oj
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["to store information or to gain access to information stored in the terminal equipment", "confidentiality of the communications"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-032022-deceptive-design-patterns-social-media_en
    title: "Guidelines 03/2022 on deceptive design patterns in social media platform interfaces, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 03/2022 on deceptive design patterns in social media platform interfaces"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-82020-targeting-social-media-users_en
    title: "Guidelines 8/2020 on the targeting of social media users, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 8/2020 on the targeting of social media users"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-22023-technical-scope-art-53-eprivacy-directive_en
    title: "Guidelines 2/2023 on Technical Scope of Art. 5(3) of ePrivacy Directive, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 2/2023 on technical scope of art. 5(3) of eprivacy directive"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Fern and Field banner review

Fern and Field sells clothing online and has just refreshed its cookie banner. The first layer has a large green button labelled Accept all and a small grey link labelled Manage. Visitors who open the second layer find a Reject option below a list of 940 advertising partners, with analytics and personalisation switches already turned on. The close icon in the corner counts as acceptance, and the text says that continuing to browse shows consent. Embedded video and social share buttons load before the banner appears. The marketing director asks whether changing the reject button colour would lift the consent rate.

:::

## From the Article 5(3) baseline to the interface

Article 5(3) of the ePrivacy Directive sets the baseline: information about the purposes of device storage or access, a right to refuse, and a narrow exception for what is strictly necessary. Lesson 5Cb covers the text of the rule, the EDPB Guidelines 2/2023 on its technical scope and the GDPR consent quality requirements in Articles 4(11) and 7. This lesson applies that baseline to the interface: what the first layer says, which design patterns distort the choice, and how social media features load before a visitor decides.

A banner review starts with an inventory. Cookies are only one item. Local storage, tracking pixels, software development kits, device identifiers, video players, social share buttons, font loaders and chat widgets can all read or write information on the device. If the inventory misses one of them, the consent interface is incomplete before a visitor touches a button.

## Anatomy of a compliant banner

A compliant first layer does five things at once. It explains in plain language what will be stored or read on the device and why. It identifies the purposes and the vendors or categories of vendors in a way a person can understand. It offers an accept control and a refuse control with equal prominence and equal effort. It avoids any preselected choice for non-essential purposes. It lets the person make a granular choice where several purposes are used.

The second layer carries the detail: purposes, vendors, data categories, retention and a link to the privacy notice. Acceptance must be recorded with enough detail to prove what was agreed, when and under which version of the text. Withdrawal must be reachable from every page, not only from the banner, and must be as simple as acceptance. After a refusal, the banner should not return on every page to ask again, and non-essential tags should stay off.

Some design choices fail the consent test even when a banner is present. A pre-ticked box is not a clear affirmative action. Continuing to browse is not consent. A close icon that accepts cookies is not a refusal. A wall that blocks access to content unless the person accepts non-essential cookies raises the question whether consent is freely given, especially where the service is not conditioned on tracking. None of these points depends on the visitor's technical knowledge; they depend on what the interface tells the person and what it makes easy.

## Dark patterns in consent interfaces

The EDPB's Guidelines 03/2022 about deceptive design patterns in social media platform interfaces describe six families of design pattern that can undermine a free and informed choice. They apply to consent banners and privacy settings as much as to social feeds.

Overloading floods the person with information, prompts or choices until they give up and pick the default. Skipping uses visual hierarchy or preselected options to move the person past a choice without noticing it. Stirring uses emotional language or social pressure to steer a decision. Obstructing makes one path, usually refusal or withdrawal, harder to find or longer to complete. Fickle changes the interface between visits so the person cannot rely on where controls were. Left in the dark hides or obscures information, for example by using vague labels or unexplained partners.

The table maps each family to a banner symptom and to a compliant alternative.

| Pattern | Banner symptom | Compliant alternative |
|---|---|---|
| Overloading | Hundreds of partners and repeated pop ups | Clear purposes, summarised vendors, one calm choice |
| Skipping | Preselected switches and a dominant accept button | Empty switches, equal accept and refuse controls |
| Stirring | Text shaming visitors who refuse | Neutral wording that states consequences factually |
| Obstructing | Refuse link buried on a second layer | Refuse on the first layer with equal effort |
| Fickle | Buttons move or change label on return | Stable layout and labels across visits |
| Left in the dark | Vague text about partners and legitimate interest | Named purposes, clear language, accessible detail |

## Worked review of the Fern and Field banner

Read the banner in the order a visitor meets it.

1. The first layer offers accept and manage, with no refuse. Refusal requires a second layer, and the reject option sits below a list of 940 partners. This is obstructing, with overloading in the list length. Fix: put a refuse control on the first layer with the same size and visual weight as accept.
2. Analytics and personalisation switches are already on. That is skipping through a preselected choice. Fix: start every non-essential switch off and require an explicit action for each purpose.
3. The close icon accepts cookies. A visitor who wants the banner to disappear has no way to know that closing means yes. Fix: closing must not record consent; the banner should offer accept and refuse or remain until a choice is made.
4. The text says that continuing to browse shows consent. Browsing is not a clear affirmative action. Fix: remove the sentence and rely on the controls.
5. Embedded video and social share buttons load before the banner. Those widgets can read or write device information. Fix: block them until consent, or use a click to load cover that explains what will happen.
6. There is no withdrawal link outside the banner. Fix: add a permanent cookie settings link and make withdrawal as easy as acceptance.
7. The partner list is long and unexplained. Fix: group vendors by purpose, show the main recipients and link to the full list with search and plain descriptions.

The marketing director's question about button colour misses the point. Colour contrast can make a compliant choice clearer, but it cannot cure a missing refuse control, preselected switches or tracking that starts before consent. The fixes above come first; the design polish comes after.

## Social media platforms and embedded content

Social media features sit outside the banner and still touch the device. A page owner that embeds a social plugin, a share button, a comment widget or a hosted video is responsible for the storage and access that the feature performs before the visitor interacts with it. Lesson 5Cb covers the upload side: the advertiser's role for a customer list, joint controllership analysis under the EDPB's Guidelines 8/2020, hashing as pseudonymisation and the special category check on audience criteria. The platform's terms do not decide those roles or remove the page owner's duty to inform visitors.

Platform interfaces add their own pressure. A social network may pre-select an audience, hide the privacy control behind a default setting or use wording that makes sharing look like the only way to use the service. When an organisation runs a page, a group or a campaign on that platform, its own posts, promotions and contests are processing operations it controls. It should describe the page's purpose, the data it receives through insights, messages and lead forms, the retention of that data and the route for access or objection. The EDPB's Guidelines 03/2022 address deceptive design in social media platform interfaces, and the same analysis applies to the organisation's own campaign pages.

Embedded content deserves its own test. A map, a video, a chat widget or a social login button may load from a third country, set identifiers and share the visitor's IP address with the provider. Keep non-essential widgets behind a click to load step that names the provider and the purpose. Check conversion pixels that send purchase or booking data back to a platform: the pixel is device access under Article 5(3), the data flow needs a lawful basis and notice, and the recipient must appear in the vendor list. If the organisation cannot explain what the widget sends, it should not load before consent.

## Reviewing a banner in practice

A repeatable review covers the interface, the tags and the records.

1. List every cookie, local storage key, pixel and SDK that runs on the site and the app. Classify each as strictly necessary or non-essential.
2. Open the site in a clean browser and watch the network log. Confirm that non-essential calls do not fire before a choice.
3. Read the first layer as a visitor. Check for equal accept and refuse controls, clear purposes, neutral wording and no preselected non-essential choice.
4. Open the second layer. Check vendor descriptions, purposes, retention, link to the privacy notice and withdrawal route.
5. Test acceptance, refusal and withdrawal. Confirm the choice is recorded, the tags behave, the banner does not nag after refusal and the withdrawal is easy to find.
6. Check embedded content: video, maps, social plugins, fonts and chat widgets. Put non-essential widgets behind a click to load step.
7. Review records and contracts. Keep the consent log, the banner version, the vendor list and the Article 26 or Article 28 terms for the parties involved.

## When a close icon records consent

:::warning Closing a banner is not a refusal

A close icon that records consent turns the easiest action into agreement. The person may simply want the banner out of the way. Consent requires a clear affirmative action, and a refusal must be as easy as acceptance. If the interface has only one obvious exit and that exit accepts tracking, the design fails the consent standard and the dark pattern guidance on skipping and obstructing. Fix the exit before measuring consent rates.

:::

:::exam-lens Separating information, refusal and consent quality

This objective asks you to judge an interface, not just quote a rule. First check the ePrivacy Article 5(3) baseline: clear and comprehensive information, a right to refuse, and a narrow strictly necessary exception that covers all device access, including pixels and SDKs. Then check the GDPR quality of consent: affirmative action, specificity, demonstrability and easy withdrawal. Then look for deceptive design patterns that make refusal harder or consent less informed. Common confusions include treating a banner as proof of consent, limiting the rule to cookies, assuming a close icon is a refusal, and treating social plugins as the platform's problem alone. In a scenario, identify the pattern, name the rule it undermines and state the design fix.

:::
