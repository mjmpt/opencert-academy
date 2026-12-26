---
id: sscp-l-1.8
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.8]
lang: en
title: "Collaboration with physical security operations"
summary: "Physical controls protect people, devices and media where logical controls cannot reach. Collaboration joins badge, camera and guard processes with identity and incident records. Visitor, tailgating and secure area rules need reception discipline and rehearsal. Physical logs become security evidence when they are retained and reviewed. Safety of people outranks asset protection in every physical incident decision."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/glossary/term/access_control
    title: "NIST glossary, access control (NIST)"
    checked: 2026-12-10
    expect: ["access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Computer Security Log Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A data centre technician finds a cleaner badge that should have expired last month still opening a server room door, and the camera covering that door has been pointing at a wall since a shelf move. Nobody is harmed and no server is touched, yet the IT security lead must decide whether this is a housekeeping issue or a reportable control failure. The facilities manager controls badges and cameras, IT controls the servers inside, and each side assumed the other was checking. This lesson covers the joint working that closes such gaps: shared ownership, lifecycle discipline for physical access, and evidence both teams can use.
:::

## What you need to know

### Why physical security is part of systems security

Logical controls assume trustworthy surroundings. A strong password does not stop someone walking out with a laptop, a backup drive or a paper file, and network encryption does not help if a server can be powered off by a passer by. Physical controls protect the environment systems depend on: buildings, rooms, racks, cabling, media stores and the people who operate them. Locks, badges, guards, cameras, lighting, fences and secure disposal form the physical layer of defense in depth. Collaboration matters because responsibilities split naturally. Facilities manages doors and cameras, IT manages systems and data, and human resources manages who is employed or contracted. A gap at any join, such as an expired contractor badge still working, becomes a systems risk owned by nobody. Exam stems signal this split with unmatched records between badge lists and account lists. The correct move is joint reconciliation with named owners on both sides, not a memo telling the other team to try harder.

### Physical access lifecycle

Physical access needs the same lifecycle discipline as logical access. Request and approval define who enters which areas and why. Provisioning creates badges and PINs scoped to those areas and times. Review removes access when roles change, contracts end or people leave, including cleaners, builders and vendors who are easy to forget. Periodic reconciliation compares badge holders with current staff and contract lists, and tests doors and cameras on the same schedule. Visitors follow a stricter path: reception checks identity, hosts escort guests in sensitive areas, badges visibly expire, and visitor logs are retained. Guests must never share an employee badge or hold a door for a crowd, a practice called tailgating that defeats door controls without breaking any lock. Emergency access needs a break glass procedure with alarms and next day review. In exam stems, expired access that still works is almost always the intended flaw. Choose the fix that adds provisioning gates, review cycles and reconciliation between the physical and logical lists.

### Cameras, logs and evidence

Cameras deter misconduct and record events, but only reviewed and retained recordings help after an incident. Camera placement should cover entrances, loading areas and equipment rooms, with periodic checks that sight lines survive furniture moves and maintenance. Badge logs, guard rounds and visitor registers are security records too. They need the same care as system logs: protected storage, defined retention, time synchronisation so events line up with network logs, and review after incidents or anomalies. A badge event at 02:00 on a server room door gains meaning when matched with login records, camera footage and change tickets. Collaboration routines make that matching routine rather than heroic: joint incident reviews, shared contact lists, and agreed escalation paths when a door alarm sounds at night. Where logs conflict, people and physical evidence usually decide what happened, since digital records can be altered by the same intruder who entered the room. Exam answers that pair physical logs with logical logs beat answers that treat cameras as decoration.

### Working routines between teams

Effective collaboration has a rhythm. Weekly or monthly meetings reconcile joiners, movers and leavers across badge and account systems. Joint checks verify doors close and latch, cameras view the right zones, visitor procedures are followed at reception, and secure media containers are emptied as scheduled. Incident roles are agreed in advance: guards secure the scene and protect people, IT preserves digital evidence, and both teams log times and handoffs. Exercises rehearse the joins, such as a fire alarm that empties the building while servers keep running, or a suspected intruder spotted on camera. Safety rules override asset rules whenever they conflict. Nobody re enters a hazardous area for a laptop, and evacuation routes stay clear even when they pass equipment. Exam stems often test priority under pressure: protect life first, then contain the physical risk, then preserve evidence and restore service. Answers that put equipment recovery ahead of people fail that priority test.

## How it works in practice

The two teams run a joint reconciliation and fix the join. The extract below shows the actions recorded on the shared ticket.

```text
Joint physical and systems actions, server room door D4
Badge reconciliation:
  3 expired contractor badges found active, removed same day
  Cleaner badge list moved to monthly review owned by facilities
Door and camera checks:
  Door closer repaired, latch test passed this week
  Camera re-aimed to door approach, test recording reviewed
  Badge clock synchronised with server time source
Shared routine agreed:
  Monthly joiners, movers and leavers comparison, both lists signed
  Visitor escort rule restated at reception, log kept 12 months
  Any out of hours door alarm calls guard and IT duty lead together
```

The expired badge and the misaimed camera were one failure, not two housekeeping slips. Each sat at a join between teams: badge lifecycle sat between facilities and contracts, camera sight lines sat between shelf moves nobody told facilities about, and time sources sat between two administrations. The fixes therefore pair technical repairs with a shared routine and named owners on both sides. Retention and synchronisation turn badge events into usable evidence for the next incident. For the exam, whenever a stem splits responsibility between facilities, IT and contractors, look for the reconciliation step and the safety priority. Joint ownership with a schedule beats blame passed across the fence.

### Comparison

| Physical element | Systems link | Joint routine |
| --- | --- | --- |
| Badge access | Account lists for the same people | Monthly joiners, movers and leavers comparison |
| Door alarms | Login and change records inside the room | Guard and IT duty lead called together |
| Camera views | Incident timelines and investigations | Sight line checks after any room change |
| Visitor handling | Escort rules protect sensitive areas | Reception log retained and spot checked |
| Secure disposal cages | Data classification on waiting media | Emptied on schedule with signed handover |

Physical and logical records describe the same people and places. Reconciling them on a schedule is what turns two lists into one control.

:::predict A visitor badge was returned at noon. A door event for the same badge appears at 12:08, but the reception log uses a different clock. What should the analyst establish before attributing the entry?
Preserve both records, check clock offsets and confirm whether the badge was reassigned. Ask physical security to validate the access event through its approved records before linking it to a person.
:::

:::warning Common pitfalls
- Treating expired contractor badges as harmless because no theft has been noticed yet.
- Installing cameras without checks that sight lines survive room changes and maintenance.
- Letting visitors tailgate through controlled doors while staff watch politely.
- Storing badge and visitor logs with no retention, protection or time synchronisation.
- Prioritising equipment recovery over life safety during a physical incident.
:::

:::exam-lens Exam focus
- Apply request, provision, review and removal discipline to physical access.
- Reconcile badge holders with staff, contract and account lists on a schedule.
- Use cameras and access logs as retained, time aligned security evidence.
- Define joint incident roles with life safety first and evidence preserved.
- Close hand off gaps between facilities, IT, contractors and human resources.
:::

## Summary

- Physical controls protect people, devices and media where logical controls cannot reach.
- Collaboration joins badge, camera and guard processes with identity and incident records.
- Visitor, tailgating and secure area rules need reception discipline and rehearsal.
- Physical logs become security evidence when they are retained and reviewed.
- Safety of people outranks asset protection in every physical incident decision.
