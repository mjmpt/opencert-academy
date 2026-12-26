---
id: cissp-l-7.15
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.15]
lang: en
title: "Address personnel safety and security concerns"
summary: "Keeping people safe and secure: travel security, security training and awareness for safety, emergency management, duress systems and codes, workplace violence and insider concerns, with life safety always first."
origin: ai-draft
sources:
  - url: https://www.cisa.gov/topics/physical-security
    title: "Physical Security (CISA)"
    checked: 2026-11-25
    expect: ["physical security"]
  - url: https://csrc.nist.gov/glossary/term/insider_threat
    title: "Insider threat (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["insider threat"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An energy services company sends engineers to remote sites and to countries with high crime and strict border controls. In one quarter, an engineer's laptop is copied at a border inspection, another engineer is robbed of a phone that holds customer site access codes, and a regional office receives a threatening phone call after a public dispute with a contractor. The CEO asks the CISO and the head of safety to create one program for the safety and security of people, at home and abroad. The guiding principle is simple and absolute: human life and safety come before any asset or data.
:::

## What you need to know

### Life safety first

Every security decision that affects people starts with safety. Evacuation beats asset protection, doors must allow escape, and staff must never be expected to put themselves at risk to protect equipment or data. Security programs support safety: they warn people, guide them, and account for them in emergencies.

### Travel security

Travel exposes staff and their devices to risks they do not face at home.

**Before travel**:

- check destination risk with travel advisories and the organization's risk service;
- brief travelers on local laws, culture, health and crime risks;
- issue **loaner devices** with minimal data for high-risk destinations, with full-disk encryption and up-to-date protection;
- register the trip so the organization knows where staff are.

**During travel**:

- keep devices with you; do not leave them in hotel rooms;
- use VPN on untrusted networks; avoid public charging ports or use data-blocking adapters;
- be aware that border officials in some countries can inspect or copy devices; carry only the data needed;
- follow check-in procedures with the travel security desk.

**After travel**:

- treat devices from high-risk trips as potentially compromised: return loaners for reimaging, change passwords used during the trip, report anything unusual.

### Security training and awareness for safety

Awareness programs cover personal safety as well as information security: how to recognize and report suspicious behavior, how to challenge strangers safely, what to do in an evacuation or lockdown, how to respond to a threatening call, and how to handle a duress situation. Training is matched to roles: receptionists, field staff, executives and frequent travelers have specific needs.

### Emergency management

Emergency management plans cover fires, severe weather, medical emergencies, active threats, chemical releases and other events. Key elements:

- **Emergency action plans** for each site, with evacuation routes, assembly points and shelter-in-place areas.
- **Roles**: floor wardens, first aiders, a site emergency coordinator.
- **Accounting for people**: who is on site (badge data, visitor logs) and who is safe after evacuation.
- **Mass notification**: systems that reach staff by text, call, app and public address.
- **Drills**: regular evacuation and lockdown drills.
- **Coordination** with emergency services and with the BC and crisis management plans.

### Duress

**Duress** is a situation where a person is forced to act against their will, for example by an armed intruder demanding access. Controls:

- **Duress alarms** (panic buttons) at reception, cash points and sensitive areas.
- **Duress codes**: an alternate PIN or phrase that appears to comply but silently signals for help, for example a special code at an alarm panel or a code word in a phone call.
- Training: comply, stay safe, signal silently, observe. Staff are never expected to resist.

### Workplace violence and insider concerns

Threats can come from outside or from current or former staff, contractors or partners. An **insider threat** is the threat that an insider will use authorized access, wittingly or unwittingly, to harm the organization. A program brings together HR, security, legal and management to assess warning signs and respond: threat assessment teams, clear reporting channels, support for staff in distress, and safe handling of terminations. Privacy and fair treatment of employees must be respected.

### Comparison of key controls

| Concern | Main controls |
|---|---|
| Travel | Risk checks, loaner devices, briefings, check-ins, post-trip reimaging |
| Emergencies | Action plans, wardens, mass notification, drills, accounting for people |
| Duress | Panic buttons, duress codes, training to comply and signal |
| Threats and violence | Reporting channels, threat assessment team, access control, safe terminations |
| Awareness | Role-based safety and security training |

### Executive protection

Executives face higher personal risk because they are public figures and hold valuable access. Measures include limiting public information about travel plans and home addresses, secure transport for high-risk trips and extra care with social media.

## How it works in practice

### The energy company's program

```text
Travel:   high-risk countries -> loaner laptop and phone with only project data;
          site access codes held in a mobile app protected by MFA, not in notes;
          daily check-in via app; devices reimaged on return
Theft:    stolen phone wiped remotely within 1 hour (MDM); codes rotated for sites listed
Offices:  panic buttons at reception; duress PIN on alarm panels; receptionists trained
          to log threatening calls with a checklist and alert security
Threat:   threat assessment team (HR, security, legal) reviews the contractor dispute;
          contractor badge disabled; reception given photo and instructions
Emergencies: evacuation and lockdown drills twice a year; mass notification tested
          quarterly; badge data used to account for staff
```

### Handling the border inspection

The engineer reports the inspection the same day, as trained. Because she carried a loaner laptop with only the documents for that job, the exposure is small. The device is reimaged, and the passwords she used during the trip are changed.

:::predict An engineer is traveling with a loaner containing only trip data, but the device is inspected at a border and the traveler reports that it was out of sight. What is the first organizational response after the traveler is safe?
The travel security contact should record the event, arrange return of the loaner for assessment and reimaging, and help the traveler change credentials that were used during the trip. The organization should review what information was on the device and whether any account or customer access needs to be revoked. It should follow the established reporting path and applicable legal advice rather than asking the traveler to confront officials or attempt a technical inspection. The travel plan should include a clear check-in channel and a way to report coercion, loss, or inspection promptly. A later review can determine whether the device carried more data than necessary and whether the briefing prepared the traveler for local requirements. The response protects the person first, then limits possible exposure and records facts while they are fresh.
:::

:::warning Common pitfalls
- **Putting assets before people.** Life safety always comes first.
- **Traveling with full corporate laptops to high-risk countries.** Use loaners with minimal data.
- **Not reimaging devices after high-risk travel.** Treat them as possibly compromised.
- **Duress controls nobody knows.** Train staff and test the signals.
- **Drills that never happen.** People follow what they have practiced.
- **Ignoring warning signs of violence or insider risk.** Provide channels and a team to act on reports.
:::

:::exam-lens Exam focus
- Apply the principle that life safety comes before asset protection.
- Recommend travel security measures before, during and after trips.
- Describe emergency management elements, including accounting for people.
- Explain duress alarms and duress codes and how staff should respond.
- Describe how organizations address workplace violence and insider threats.
:::

## Summary

- Human safety always takes priority over assets and data.
- Travel security uses risk checks, loaner devices, check-ins and post-trip reimaging.
- Emergency plans need wardens, evacuation routes, notification, drills and people accounting.
- Duress alarms and codes let staff signal for help while complying.
- Insider and violence concerns need reporting channels and a threat assessment team.
- Role-based awareness training prepares staff for safety and security events.
