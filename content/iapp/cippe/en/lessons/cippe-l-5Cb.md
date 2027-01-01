---
id: cippe-l-5Cb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5C]
title: "Online behavioural targeting and ad tech"
summary: "Explains how Article 5(3) of the ePrivacy Directive, the EDPB guidance on technical scope and social media targeting, and the GDPR profiling rules apply to cookies, SDKs and programmatic advertising, and where the consent chain breaks."
sources:
  - url: https://eur-lex.europa.eu/eli/dir/2002/58/oj
    title: "Directive 2002/58/EC (ePrivacy Directive), EUR-Lex"
    checked: 2027-01-01
    expect: ["to store information or to gain access to information stored in the terminal equipment", "data relating to subscribers and users"]
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["the data subject shall have the right not to be subject to a decision based solely on automated processing", "collected for specified, explicit and legitimate purposes"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-22023-technical-scope-art-53-eprivacy-directive_en
    title: "Guidelines 2/2023 on Technical Scope of Art. 5(3) of ePrivacy Directive, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 2/2023 on technical scope of art. 5(3) of eprivacy directive"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-82020-targeting-social-media-users_en
    title: "Guidelines 8/2020 on the targeting of social media users, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 8/2020 on the targeting of social media users"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/automated-decision-making-and-profiling_en
    title: "Automated decision-making and profiling, EDPB"
    checked: 2027-01-01
    expect: ["automated decision-making and profiling", "guidelines on automated individual decision-making and profiling"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Wren News programmatic audit

Wren News publishes a free news site supported by advertising. Its consent banner says that continuing to browse means the visitor agrees to cookies, and the ad operations team runs a stack of tags: a consent management platform, a supply side platform, three analytics pixels and a software development kit in the mobile app. The sales director wants a list of every company that receives visitor data. A client audit finds that a bid request with a cookie identifier leaves the page before the visitor touches the banner, and that two recipients are missing from the vendor list. The privacy lead treats the finding as a consent chain problem, not a tag configuration problem.

:::

## Where Article 5(3) starts

Article 5(3) of the ePrivacy Directive is the entry point for cookies and similar technologies. Member States must ensure that storing information on, or gaining access to information held on, the terminal equipment of subscribers and users is permitted only where the person has received clear and comprehensive information about the purposes and has been offered the right to refuse. The rule also has a narrow exception for storage or access that is solely for carrying out the transmission of a communication, or strictly necessary for an information society service that the user has expressly asked for.

The rule is about the device, not only about personal data. The EDPB's Guidelines 2/2023 on the technical scope of Article 5(3) confirm that the provision reaches beyond HTTP cookies. Local storage, tracking pixels, software development kits, device identifiers and other means of reading or writing information on a phone, laptop or connected device can all fall within it. That matters for an ad tech audit: a team that inventories only browser cookies will miss the app SDK and the server side pixel.

Where the information is personal data, the GDPR applies as well. Consent for non-essential storage or access must meet Article 4(11) and Article 7: freely given, specific, informed and unambiguous, shown by a clear affirmative action, demonstrable, and as easy to withdraw as to give. The banner is the interface, not the legal basis.

## From banner to bid request: the consent chain

Programmatic advertising moves data through a chain of actors. A publisher sells space on its page. A consent management platform records the visitor's choices. A supply side platform packages the opportunity and sends a bid request to an ad exchange. Demand side platforms bid on behalf of advertisers, often using audience segments supplied by data management platforms. Measurement vendors count impressions and conversions. Each link may store or read information on the device, and each recipient that processes personal data needs a lawful basis and a transparent description.

The chain breaks in predictable places. The banner asks for consent to the publisher's own cookies but the bid request goes to a dozen vendors that the visitor never saw. A tag fires before the consent platform returns a signal. A vendor appears in the bid stream but not in the vendor list shown in the banner. A withdrawal updates the publisher's cookie but not the identifiers already shared with partners. The app SDK tracks the advertising identifier while the website banner is the only consent surface. A new sub vendor is added to the stack without a new notice. Any of these turns a valid first layer into an invalid chain.

## Consent must name the scope of sharing

Consent is specific. It must cover the purposes, the categories of data and the recipients or categories of recipients that the person is agreeing to. A vague line about partners is weak when the data flows to hundreds of companies for profiling, measurement and cross site tracking. Article 7(1) adds a record keeping duty: the controller must be able to show that the person consented. A useful record includes the banner version, the purposes and vendors shown, the timestamp, the language, the device and the choice made.

Withdrawal is part of the same duty. Article 7(3) requires withdrawal to be as easy as giving consent, and the person must be told about that right before consenting. For ad tech, withdrawal has to travel. If a visitor withdraws on Tuesday, the consent signal sent to every vendor on Wednesday should reflect that choice, and the publisher should be able to show which vendors received the update.

## Social media targeting

Social media adds a second layer of roles. An advertiser that uploads a customer list to build a custom audience is a controller for that list and for the targeting criteria it chooses. The platform is a controller for its own advertising system and, in the analysis of the EDPB's Guidelines 8/2020 about targeting social media users, the platform and the targeter can be joint controllers for the targeting operation. Joint controllership brings an Article 26 arrangement and transparency about who does what.

Hashing email addresses before upload does not change the legal status of the list. A hash is pseudonymisation under Article 4(5) while the advertiser keeps the original addresses and the platform can match the hash to an account. The advertiser still needs a lawful basis for the upload, must inform customers under Articles 13 or 14, and must check that the audience criteria do not single out special categories of data. A lookalike audience built from customers who bought a health product can expand the reach of health related targeting beyond the people who gave consent for it.

## Profiling and Article 22

Profiling under Article 4(4) is automated processing that evaluates personal aspects of a person, such as interests, behaviour, location or preferences. Ad targeting is usually profiling. Article 22 is narrower: it shields a person from a decision made solely by automated means, profiling included, that produces legal effects or similarly significant consequences for them. Building an audience segment is not, by itself, an Article 22 decision. The EDPB guidance on automated decision-making and profiling examines that boundary.

The boundary matters when the system starts deciding something for the person rather than describing them. An automated decision that sets a price, refuses an offer, blocks access or ranks someone in a way that determines a service can cross the threshold. Article 22(2) then permits the decision only where it is necessary for a contract, authorised by law or based on explicit consent. Article 22(3) requires safeguards, including human intervention, a chance to express a view and a route to contest the outcome. Article 22(4) restricts decisions based on special categories of data.

## Checkpoints in the consent chain

The table turns the chain into audit checkpoints. Use it when a client asks where the consent covers the data flow.

| Link | Question to ask | Typical failure | Control |
|---|---|---|---|
| Tag inventory | What reads or writes to the device? | Only cookies listed | Register pixels, SDKs, local storage and identifiers |
| First layer | Is information clear and is refusal easy? | Accept dominant, reject buried | Equal accept and reject controls, plain language |
| Vendor list | Does it match actual recipients? | Unknown bidders receive data | Update list, block unlisted tags, review contracts |
| Consent signal | Do tags wait for a valid choice? | Tag fires on page load | Tag manager gate, pre consent testing |
| Record | Can you prove the choice? | No version or timestamp | Consent log with scope and banner version |
| Withdrawal | Does it reach every partner? | Only publisher cookie cleared | Propagate signal, suppression list, test |
| Social upload | Is the basis and notice in place? | Hashed list treated as anonymous | Basis, notice, role analysis, criteria review |

## Audit sequence for Wren News

1. Inventory every tag, pixel, SDK and storage key on the site and in the app. Classify each as strictly necessary or non-essential, and record who receives the data.
2. Test the first layer in a clean browser. Confirm that no non-essential tag fires before a choice, including tags loaded through the app SDK.
3. Read the banner as a visitor would. Check whether information about purposes is clear, whether refusal is as easy as acceptance and whether any wording implies consent by scrolling.
4. Compare the vendor list in the consent platform with the recipients seen in bid requests and server logs. Add missing recipients or block their tags.
5. Inspect the consent records. Confirm that the purposes, vendors, version and timestamp are stored and that the record can be linked to the signal sent downstream.
6. Test withdrawal. Withdraw consent, then check that the signal changes for every vendor and that a later visit does not restore tracking by default.
7. Review roles and contracts. Identify controller and joint controller relationships, put an Article 26 arrangement in place where needed and keep Article 28 terms for processors.
8. Check any automated decision that goes beyond segmentation, such as automated pricing or eligibility, against Article 22 and Article 35.

## Where the chain most often fails

:::warning Legitimate interest is not a key to the cookie jar

Some consent banners offer a switch that lets the site rely on legitimate interests for advertising cookies instead of consent. That switch does not satisfy Article 5(3) of the ePrivacy Directive. The provision requires clear information and the right to refuse storage or access on the device, and the GDPR standard for consent applies where consent is the route. Article 6(1)(f) is a lawful basis for processing personal data after the device rule is satisfied; it cannot replace the device rule itself. Remove the switch, or limit it to processing that does not involve storage or access on the terminal equipment.

:::

:::exam-lens Separating device rules, data rules and decision rules

This objective asks you to distinguish three layers. Article 5(3) ePrivacy governs access to the terminal equipment and requires information and a right to refuse, with a narrow strictly necessary exception. The GDPR governs the personal data that flows after that: lawful basis, transparency, roles and rights. Article 22 governs solely automated decisions with legal or similarly significant effects, which is a narrower category than profiling. Common confusions include limiting Article 5(3) to cookies, treating a legitimate interest switch as valid consent, ignoring SDKs and pixels, assuming the publisher's consent covers every downstream vendor, and treating every ad segment as an Article 22 decision. In a scenario, trace the data flow first, then test the consent at each link.

:::
