---
id: cippe-l-5Bb
exam: cippe
exam_version: "body of knowledge 1.3.3 effective 2025-09-01"
lang: en
objective_ids: [cippe-5B]
title: "CCTV, geolocation and biometrics"
summary: "Explains how the GDPR and EDPB guidance apply to video surveillance, vehicle and device geolocation, and biometric systems such as fingerprint clock-in, using a warehouse review to show the decisions in order."
sources:
  - url: https://eur-lex.europa.eu/eli/reg/2016/679/oj
    title: "Regulation (EU) 2016/679 (GDPR), EUR-Lex"
    checked: 2027-01-01
    expect: ["processing of personal data revealing racial or ethnic origin", "kept in a form which permits identification of data subjects for no longer than is necessary", "a data protection impact assessment"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-32019-processing-personal-data-through-video_en
    title: "Guidelines 3/2019 on processing of personal data through video devices, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 3/2019 on processing of personal data through video devices"]
  - url: https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-052022-use-facial-recognition-technology-area_en
    title: "Guidelines 05/2022 on facial recognition technology in law enforcement, EDPB"
    checked: 2027-01-01
    expect: ["guidelines 05/2022 on the use of facial recognition technology in the area of law enforcement"]
  - url: https://www.edpb.europa.eu/topics/ai-and-technology/technology_en
    title: "Technology, EDPB topic page"
    checked: 2027-01-01
    expect: ["these technologies bring numerous benefits, they also come with new risks and challenges"]
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Cobalt Warehousing camera and clock-in review

Cobalt Warehousing operates a 40,000 square metre distribution centre with a yard, loading docks and a staff entrance. An internal audit found that a proposed canteen camera covers the first aid room door and that the security team wants to keep footage for 90 days. Security also proposes 60 cameras across every aisle and a live feed to the operations desk. HR wants fingerprint clock-in to stop buddy punching at shift start, and the operations director asks why card clock-in is not enough. The CCTV notice and retention schedule are due before the next shift change.

:::

## Video surveillance is processing of personal data

A camera image of an identifiable person is personal data. It does not need a name on the file. A rota, a badge record or a distinctive uniform can link an image to an employee, and visitors and delivery drivers are identifiable too. The employer is the controller for its camera system, and a security firm that monitors the feed or stores recordings acts as a processor under a written contract.

The lawful basis for workplace CCTV is usually legitimate interests under Article 6(1)(f). The employer has a real interest in protecting people, property and goods, but it must show that the cameras are necessary and that the intrusion is proportionate. Consent is a poor fit in an employment relationship because employees cannot freely refuse a security measure. A public body may rely on public task or a legal obligation where the law provides for the camera system.

The EDPB's Guidelines 3/2019, which cover processing of personal data with video devices, set out how the GDPR applies to camera systems: purpose limitation, legal basis, transparency, retention, access, security and the need for an impact assessment where the processing is high risk. The guidelines treat video surveillance as a processing operation in its own right, not as a neutral security appliance.

Article 5 principles translate into camera design choices. Purpose limitation means a camera installed for loading bay security should not be repurposed to monitor break times. Data minimisation means the field of view, resolution and frame rate should be no greater than the purpose requires, and audio should be off unless there is a specific justified need. Storage limitation means recordings should overwrite on a short cycle unless a clip is preserved for a real investigation. Integrity and confidentiality means the recording system is access controlled and logged.

Special category data can be captured by accident. A camera covering a first aid room, a prayer room, a health screening area or the edge of a changing room may record health, religious belief or union activity. Article 9 then applies, and the processing is hard to justify. Reposition or mask the camera. If the area cannot be covered without capturing that data, remove the camera and use another control.

## CCTV notices, access and retention

Transparency for CCTV starts before the monitored area. Signs at the entrance, the yard gate and the loading dock should tell people that cameras are operating, who the controller is, the purpose, the contact point for rights and where to find the full notice. The full notice should explain the legal basis, the retention period, who can view recordings, how to request access and how to complain. A sign the size of a business card behind a door is not meaningful transparency.

Retention should follow the purpose. A warehouse that keeps 90 days of footage by default needs a reason for 90 days. If the purpose is investigating incidents, a short cycle of days or weeks is usually enough, with a hold process for clips connected to a specific incident. The hold should have an owner, an expiry date and a deletion action. Access should be limited to named security staff, with an audit trail of who viewed or exported a clip. Live feeds should not sit on a shared screen in the operations office where anyone can watch employees at work.

| Element | Good practice | Common failure |
|---|---|---|
| Signage | Visible before entering, controller, purpose, contact and rights | One small sign at the rear entrance |
| Full notice | Layered, plain language, retention, access and complaints | Policy buried on the intranet |
| Retention | Short default overwrite, incident hold with expiry | Ninety days kept by habit |
| Access | Role-based, audit trail, confidentiality | Live feed on a shared monitor |
| Audio | Disabled unless a specific need is documented | Microphone enabled by default |
| Sensitive areas | Excluded or masked | Camera over the first aid room |
| Law enforcement | Written request verified and logged | Clip sent after an informal call |

## Geolocation: vehicles, devices and people

Location data is personal data under the GDPR, which lists location data as an identifier in Article 4(1). Fleet telematics, delivery scanners, lone worker apps and mobile device management can all produce it. The ePrivacy Directive has additional rules for location data processed by publicly available electronic communications services, but fleet tracking usually sits outside that provider relationship. The data remains personal data and the GDPR principles apply.

The purpose decides the design. Route optimisation needs the vehicle's position during a shift. Insurance or safety needs event data such as harsh braking, speeding or a geofence breach. Payroll needs start and end times at a site, not a continuous trail. Tracking a vehicle rather than a driver is less intrusive where the vehicle is shared. Event-based reporting is less intrusive than a continuous map, and a privacy mode outside working hours prevents a record of where an employee goes after the shift.

The legal basis is usually legitimate interests or contract, with a documented balancing test for the monitoring element. Consent is rarely free in employment. Works councils and employee representatives often have consultation rights over tracking, especially where it can be used for discipline. Drivers should know what is recorded, who sees it, how long it is kept and whether it is used for performance scoring. Customers may also need notice when a delivery tracker shows a driver's location.

Retention should be short for raw location traces. Keep the trip record long enough to resolve a delivery dispute or an insurance claim, then aggregate or delete. If the telematics provider hosts data outside the EEA, check the transfer route before the service starts.

## Biometrics and facial recognition

Article 4(14) defines biometric data as personal data produced by specific technical processing of a person's physical, physiological or behavioural characteristics, where that processing allows or confirms unique identification. A fingerprint template used for clock-in is biometric data. Under Article 9(1), biometric data used to identify a natural person uniquely is a special category, and processing is prohibited unless an Article 9(2) condition applies.

The conditions are narrow in an employment context. Explicit consent under Article 9(2)(a) is unreliable because of the imbalance between employer and employee. The employment condition in Article 9(2)(b) requires a law or collective agreement that authorises the processing and provides safeguards. The substantial public interest condition in Article 9(2)(g) needs a supporting law. Article 9(4) allows Member States to add further conditions for biometric data, and several countries restrict or prohibit employer fingerprint systems. Check national law and any collective agreement before choosing biometrics.

A less intrusive alternative should be tested first. A badge, PIN or QR code can prevent buddy punching without collecting biometric data. If biometrics is still justified, store a template rather than the fingerprint image, match on the device where possible, encrypt the template, avoid a central database that links the template to other records, and delete it when employment ends. Complete an impact assessment and consult the works council.

Facial recognition raises the risk further. A private employer using live facial recognition for access control or attendance is processing biometric data for unique identification, often through a systematic monitoring system. It needs an Article 9 condition, a lawful basis, national law that permits it and a compelling necessity case where less intrusive controls fail. The EDPB's Guidelines 05/2022, which deal with facial recognition technology used by law enforcement, address police use rather than private employers, but they show how closely the regulator examines necessity and proportionality. The EDPB technology page notes that facial recognition, connected vehicles, AI and the internet of things bring numerous benefits and also new risks and challenges, and that EU data protection law interacts with other rules such as the AI Act. For a warehouse, the practical answer is usually no facial recognition when a badge works.

## A worked review for Cobalt Warehousing

Run the review in order, because each step narrows the next.

1. Inventory every camera, its location, its purpose and its field of view. Mark the canteen, smoking area and any health or changing space for removal or masking.
2. Confirm the legal basis for CCTV as legitimate interests, document the balancing test and check national law and the works council agreement.
3. Complete an impact assessment for the large-scale camera system and for the fingerprint clock-in proposal, consulting the DPO and the works council.
4. Rewrite the notices: signs at the entrance, yard gate and loading dock, with a layered notice covering purpose, retention, access, rights and complaints.
5. Set a default retention period tied to the security purpose, with an incident hold that has an owner and an expiry date.
6. Restrict live feeds and recordings to named security staff and enable audit logging.
7. Reject fingerprint clock-in in favour of badge or PIN clock-in. If HR still wants biometrics, require the Article 9 condition, the national law check and a less intrusive alternative assessment in writing.
8. Review the camera map, retention and access log once a year and after any incident.

For Cobalt, the review removes the canteen and smoking area cameras, disables audio, cuts retention from 90 days to a justified short period, restricts the live feed and keeps card clock-in. The works council receives the assessment summary and the camera map. The outcome is a system that still protects the yard and loading docks without turning every break into a recorded event.

## Deciding whether a camera or biometric is necessary

Use four questions before adding any sensor. What risk are you addressing, and is there evidence of it? What is the least intrusive measure that addresses the risk? Who will see the data, and for how long? Have the impact assessment and the required consultation been completed? If the answer to the first question is vague, the technology is probably not necessary.

:::exam-lens Separating video, location and biometric controls

This objective asks you to separate three technologies that often sit in one security proposal and match each to its rule. Video surveillance turns on the GDPR principles, transparency signage, retention, access controls, impact assessment for large-scale systematic monitoring and care over special category data captured incidentally. Geolocation turns on purpose limitation, data minimisation, transparency and consultation. Biometrics turns on the Article 9 prohibition and condition, national law restrictions, less intrusive alternatives and an impact assessment. Common confusions are assuming workplace CCTV falls outside the GDPR, treating a 90-day retention period as a legal requirement, treating a fingerprint template as ordinary data, and assuming the EDPB facial recognition guidelines apply directly to a private employer. A scenario on this objective may ask for the first step: identify the purpose and the least intrusive means before choosing a technology.

:::

:::warning A camera pointed at the first aid room

A camera that covers a first aid room, a prayer room, a health screening area or the edge of a changing room can capture special category data about employees and visitors. A sign does not solve the problem. Reposition or mask the camera, restrict the field of view and record the decision. If the area cannot be covered without capturing that data, remove the camera and use a different control.

:::
