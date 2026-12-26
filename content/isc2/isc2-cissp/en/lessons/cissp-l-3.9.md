---
id: cissp-l-3.9
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.9]
lang: en
title: "Design site and facility security controls"
summary: "Controls for wiring closets, server rooms, media and evidence storage, restricted areas, utilities and power, HVAC and environment, and fire prevention, detection and suppression."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/physical_access_control
    title: "Physical access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["physical access"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-25
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
During an annual audit, the auditor walks through a mid-size company's headquarters and writes three findings before lunch. The network wiring closet on the second floor is propped open and used to store cleaning supplies. The server room is cooled by a single office split unit that failed twice last summer. And in the security office, the key to the evidence locker hangs on a hook beside it, with no log of who opened it. The CISO must answer each finding with a design, an owner and a date. Each finding is a failure of a specific facility control, and each has a standard answer.
:::

## What you need to know

### Wiring closets and distribution facilities

Wiring closets, intermediate distribution frames and main distribution frames hold switches, patch panels and cabling for whole floors. Anyone with access can tap traffic, plug in a rogue device or simply pull cables. Controls: a locked door with badge or key control, an access log, a camera on the door, no shared use as storage, and environmental monitoring for temperature. NIST SP 800-53 treats this under physical access control and protection of system distribution and transmission lines.

### Server rooms and data centers

- **Access**: badge plus a second factor such as a PIN or biometric, with access limited to named staff.
- **Access control vestibules** (mantraps): two doors that cannot both be open at once, so only one person passes per authentication. They stop **tailgating** and **piggybacking**.
- **Monitoring**: cameras on entrances and aisles, door-held-open alarms, and logs reviewed regularly.
- **Construction**: no exterior windows, walls that run from true floor to true ceiling, so nobody climbs over through a false ceiling.
- **Cabling**: raised floors or overhead trays, labeled and protected.

### Media and evidence storage

**Media storage** for backup tapes and drives needs locked, fire-rated safes or vaults, an access log, and the right temperature and humidity for the media type. Offsite copies need the same protection in transit.

**Evidence storage** must preserve the **chain of custody**: who collected each item, when, where it was stored and every time it moved. Controls are a locked room or locker with very few key holders, a log entry for every item in and out, tamper-evident bags and seals, and separation from general storage. In the audit finding, the key beside the locker breaks the chain of custody, because anyone could have opened it.

### Restricted and work areas

Divide the building into zones by sensitivity. Visitors are registered, badged and escorted. Staff badges open only the zones they need. A clean desk policy keeps papers and removable media off desks after hours. Screens in public view use privacy filters.

### Utilities and power

Know the names of power problems:

| Event | Short duration | Long duration |
|---|---|---|
| Loss of power | Fault | Blackout |
| Low voltage | Sag | Brownout |
| High voltage | Spike | Surge |

Controls: dual power feeds from separate substations where possible, an **uninterruptible power supply (UPS)** to bridge short outages and clean the power, a **generator** with fuel contracts for long outages, surge protection, and regular tests under load. A UPS is sized to run until the generator takes over, not for hours.

### HVAC and environment

Electronic equipment needs controlled temperature and humidity. Air that is too dry encourages static discharge; air that is too humid causes condensation and corrosion. Industry guidance such as the ASHRAE recommendations for data centers is commonly used to set ranges. Other controls:

- **Hot aisle and cold aisle** layout so that equipment intakes face cold air.
- **Positive pressure** in the room, so air flows out when doors open and dust or smoke stays outside.
- Redundant cooling units (N+1), so one failure does not overheat the room.
- **Water detection** under raised floors and near cooling units; no water pipes over equipment.
- Seismic bracing for racks in earthquake zones.

### Fire prevention, detection and suppression

Fire needs heat, fuel and oxygen, plus the chemical chain reaction. Suppression removes one of these.

**Prevention**: no combustible storage in equipment rooms, good housekeeping, cable management, training.

**Detection**: **ionization** smoke detectors react quickly to fast flaming fires; **photoelectric** detectors react to smoldering fires; heat detectors react to a temperature or rate of rise; flame detectors see infrared or ultraviolet light. Very early smoke detection systems sample air continuously in data centers.

**Fire classes** (US convention): A ordinary combustibles such as paper and wood; B flammable liquids and gases; C energized electrical equipment; D combustible metals; K cooking oils and fats.

**Water sprinkler types**:

| Type | How it works | Fit |
|---|---|---|
| Wet pipe | Pipes always full; each head opens by heat | Offices; fastest, but leaks and accidents cause water damage |
| Dry pipe | Pipes hold air; water enters when a head opens | Unheated areas where pipes could freeze |
| Pre-action | Dry pipes; water enters only after a detection system triggers, then a head must open | Data centers and computer rooms; two events needed before water flows |
| Deluge | All heads open at once | High-hazard areas, not computer rooms |

**Gaseous suppression** with clean agents or inert gases suppresses fire without water damage, which suits equipment rooms. Halon is no longer produced because it damages the ozone layer; modern clean agents and inert gas systems replaced it. Rooms protected by gas need alarms and evacuation time before discharge, because some systems lower oxygen levels.

## How it works in practice

### Answering the three audit findings

```text
Finding 1: wiring closet open, used as storage
  Fix: remove storage, install badge reader and door alarm, camera on door,
       quarterly access review. Owner: facilities + network team. Due: 30 days.

Finding 2: server room cooled by one office split unit
  Fix: two precision cooling units (N+1), temperature and humidity sensors with
       alerts to the NOC, hot and cold aisle containment. Owner: facilities. Due: 90 days.

Finding 3: evidence locker key beside the locker, no log
  Fix: key in a safe held by two named custodians, evidence log for every access,
       tamper-evident bags, review by legal. Owner: security office. Due: 7 days.
```

### Choosing fire protection for the new server room

The facilities team proposes extending the office wet-pipe system into the server room. The CISO pushes back: a damaged head or an accidental knock would flood the racks. The agreed design is very early smoke detection, a clean agent gas system for the room, and a pre-action sprinkler system as the building-code backup, so water flows only after detection and heat both occur.

:::predict Evidence: the wiring closet is open, cooling has failed twice, and the evidence-room key is unlogged beside the locker. Which corrective action should be scheduled first?
Secure the open wiring closet immediately: restrict and log access, and remove unrelated stored materials. In parallel, assign owners to the repeated cooling failures and the unlogged evidence-room key, with monitored failover and controlled key custody. Separate tickets should each state the failure mode, verification evidence, owner, and due date.
:::

:::warning Common pitfalls
- **Treating wiring closets as storage.** They carry traffic for whole floors and need the same care as small server rooms.
- **Relying on badge access alone.** Without a vestibule or monitoring, one badge lets several people in.
- **Sizing a UPS for hours.** The UPS bridges to the generator; the generator handles long outages.
- **Using wet pipe in computer rooms by default.** Pre-action reduces accidental water damage.
- **Forgetting people in gas-protected rooms.** Discharge needs warning and evacuation time.
- **Breaking chain of custody with weak key control.** One unlogged access can make evidence unusable.
:::

:::exam-lens Exam focus
- Choose controls for wiring closets, server rooms, media and evidence storage.
- Name power problems by duration and choose UPS, generator or surge protection.
- Explain HVAC needs: temperature, humidity, positive pressure, redundancy.
- Match fire classes, detector types and suppression systems to situations.
- Prefer pre-action sprinklers and clean agent systems for computer rooms.
:::

## Summary

- Wiring closets and server rooms need logged, limited access and monitoring.
- Vestibules stop tailgating; full-height walls stop entry over false ceilings.
- Evidence storage protects chain of custody with logs, seals and few key holders.
- Fault and blackout are power losses; sag and brownout low voltage; spike and surge high voltage.
- Keep temperature and humidity in range, with redundant cooling and positive pressure.
- Pre-action sprinklers need two events before water flows; gas systems avoid water damage.
