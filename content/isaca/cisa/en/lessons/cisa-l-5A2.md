---
id: cisa-l-5A2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A2]
title: "Evaluate physical and environmental safeguards"
summary: "A data center uses badge access and temperature alerts, but contractors can enter through a loading area without an escort and no one reviews the access exceptions."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Physical and Environmental Controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Physical and Environmental Protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A data center uses badge access and temperature alerts. Contractors can enter through a loading area without an escort, however, and no one reviews the access exceptions. A recent equipment outage also exposed that alerts reach a mailbox monitored only during business hours.
:::

## Protect locations, people, and equipment

Physical and environmental safeguards protect facilities, equipment, media, and people from unauthorized access, damage, disruption, and unsafe conditions. Audit begins by identifying the assets and activities at each location, the threats that matter, and the organization's responsibilities for the site. A control that is adequate for a public lobby may be insufficient for a server room or records archive.

Map facilities and restricted areas, including entrances, loading zones, shared floors, network closets, storage rooms, alternate sites, and provider locations. Determine which areas contain sensitive systems or information. Review the boundary between public and controlled space, how visitors move through it, and how emergency exits affect security. A floor plan, access list, and asset inventory can help identify gaps when compared with observation.

The data center's loading area creates a path around the badge process. The auditor should follow the contractor’s movements from arrival through work and departure. Review how identity is verified, access is approved, escort requirements are communicated, and temporary badges are returned. Procedures that apply only to the main entrance do not cover every route.

## Assess authorization and monitoring

Access should be granted for a defined business need and limited to appropriate areas and times. Review who approves access, who provisions badges, how access changes with job or contract status, and how it is removed. Compare access lists with personnel and supplier records. Investigate generic, dormant, duplicate, or unexplained credentials.

A badge transaction shows that a credential was presented, not necessarily that the authorized person entered. Anti-passback, turnstiles, guards, cameras, or other measures may strengthen detection depending on risk and local design. Evaluate the full control and its limitations. Tailgating, held doors, shared badges, and emergency access require attention.

Visitors and contractors need controls suitable to the work and area. Records may include sponsor, identity check, purpose, entry and exit, escort, badge, and areas visited. Review samples and exceptions. For recurring contractors, verify that access is periodically revalidated and ends when the work or agreement ends.

Logs and video should be protected, retained for defined purposes, and available to authorized investigators. Check clock synchronization, access restrictions, retention, review responsibilities, and event escalation. A camera system that records continuously may still be ineffective if no one can retrieve footage promptly or if blind spots cover the relevant approach.

## Examine environmental protection

Environmental controls address conditions such as fire, water, temperature, humidity, power disruption, smoke, and other hazards relevant to the facility. The auditor should identify design criteria and responsible specialists, then inspect evidence that systems are maintained, monitored, and tested. Avoid making engineering conclusions beyond available competence; obtain appropriate technical review when needed.

Review sensors, alarms, notification paths, thresholds, response procedures, and maintenance records. A temperature alert that reaches an unattended mailbox is not an effective response path. Determine who receives alerts after hours, how acknowledgement is confirmed, who can take action, and how unresolved alerts escalate.

Power protection may include utility arrangements, battery systems, generators, and fuel logistics. Check maintenance, test records, load assumptions, transfer behavior, and dependencies such as cooling. A generator may be present but lack capacity for the current load or a reliable fuel arrangement. Compare documented assumptions with actual equipment and recent changes.

Fire detection and suppression should be suited to the protected space and coordinated with safety requirements. Inspect whether maintenance and inspection evidence is current and whether personnel know the response process. Confirm that environmental protections do not create an unaddressed risk to people, equipment, or adjacent areas.

## Review facility operations and resilience

Examine how maintenance, cleaning, deliveries, construction, and equipment removal are controlled. Work orders can identify who entered, what changed, and whether sensitive equipment was exposed. Verify that restricted-area access is bounded during maintenance and that changes to facility systems receive review.

Consider facility dependencies: building management systems, telecommunications, water, power, cooling, shared security staff, and external providers. A data center can depend on services controlled by a landlord or colocation provider. Review agreements, assurance reports, site visits, incident notifications, and the organization's own monitoring. Provider controls do not remove customer responsibility to understand service impact and access evidence.

Physical controls should support continuity plans. Confirm how staff reach the facility during an incident, whether access control remains available during power or network loss, and how responders enter safely. Review alternate sites and whether capacity, equipment, and local procedures are current. Emergency override is necessary in some circumstances but should be controlled and reviewed.

| Control area | Evidence to inspect | Common assurance gap |
| --- | --- | --- |
| Entry authorization | Approved access lists and changes | Badge remains after role or contract ends |
| Visitor handling | Logs, sponsor, escort, badge return | Contractor bypasses visitor process |
| Environmental alerting | Test records and escalation path | Alert has no accountable after-hours owner |
| Power and cooling | Maintenance, tests, capacity assumptions | Equipment exists but is not tested under load |
| Video and records | Coverage, retention, access, retrieval | Footage cannot be obtained when needed |

## Conduct the audit and report clearly

Use document review, observation, inquiry, and sampling together. Compare access records with observed doors and routes. Trace alarms to acknowledgement and response. Review maintenance and test evidence. Ask staff to demonstrate procedures rather than relying solely on policy statements. Record the scope, date, location, and limitations of observations.

For the loading area, sample contractor visits and compare the log with work orders, badge events, and escort records. Determine whether exceptions were approved and reviewed. If access records are incomplete, avoid claiming that a particular individual entered without evidence. Report the control weakness and the risk that unauthorized access may go undetected.

A finding should describe the specific condition, applicable policy or risk expectation, cause where supported, and potential effect. Recommendations can address route coverage, sponsorship, escort, badge accountability, alert escalation, and periodic review. Follow-up should verify that controls operate at all relevant entrances and that alerts reach responders who can act.

## Reconcile physical access with business records

Access review is strongest when it compares independent sources. Select a contractor entry from the visitor system and trace the sponsor, work order, badge event, area, escort, and departure. Then sample badge holders from the restricted-area list and confirm active employment or contract status. Investigate gaps such as an entry with no exit, an access grant with no request, or an active badge after the work ended. Ask the site owner to explain exceptions and inspect evidence that the explanation was approved.

When a facility shares space with another organization, determine which party controls each boundary and how incidents are communicated. Check whether service staff can distinguish customer-owned equipment from neighboring systems. Shared responsibility should be specific enough to identify who reviews access records, tests alarms, and responds to a suspected intrusion.

:::exam-lens Follow access and environmental events end to end
Evaluate authorization, visitor handling, monitoring, environmental response, maintenance, provider dependencies, and continuity. The presence of equipment or a written procedure does not prove that controls work.
:::
