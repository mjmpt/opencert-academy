---
id: cissp-l-7.14
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.14]
lang: en
title: "Implement and manage physical security"
summary: "Running perimeter and internal physical security day to day: barriers, lighting, surveillance, access control systems, guards, locks, intrusion detection, visitor management, monitoring and testing."
origin: ai-draft
sources:
  - url: https://www.cisa.gov/topics/physical-security
    title: "Physical Security (CISA)"
    checked: 2026-11-25
    expect: ["physical security"]
  - url: https://csrc.nist.gov/glossary/term/physical_access_control
    title: "Physical access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["physical access"]
  - url: https://csrc.nist.gov/glossary/term/fail_secure
    title: "Fail secure (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["fail"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A red team hired by a pharmaceutical company gets into the research building in under 20 minutes. One tester follows employees through the staff entrance carrying two coffee cups. Another finds a fire door propped open with a wedge near the loading dock. Inside, a lab with sensitive research data has a badge reader, but the door's alarm has been switched off because it "kept going off". The cameras recorded everything, but nobody watched the footage until the report arrived. The site security manager has controls on paper; the problem is how they are operated. This lesson covers implementing and managing physical security as a daily practice.
:::

## What you need to know

### Perimeter controls

- **Fences and walls** define the boundary and delay intruders; height and topping (such as anti-climb designs) set how much delay they give.
- **Gates** control vehicle and pedestrian entry; staffed or automated with access control.
- **Bollards and barriers** stop vehicles from reaching buildings.
- **Lighting** deters and supports cameras; it must cover approaches and entrances without blind spots, and be maintained.
- **Surveillance**: cameras (CCTV) with coverage of entrances, perimeters and critical areas, retention long enough for investigations, and monitoring or analytics that raise alerts.
- **Perimeter intrusion detection**: sensors on fences, motion detection in open areas.

### Building and internal controls

- **Access control systems**: badges, PINs, biometrics, with access levels by zone and time; logs of every access attempt.
- **Access control vestibules** (mantraps) and turnstiles to prevent **tailgating** (following someone without their knowledge) and **piggybacking** (following with their consent).
- **Locks**: mechanical locks with key control, combination and electronic locks; master key systems need strict management.
- **Door alarms**: forced-door and door-held-open alarms.
- **Intrusion detection inside**: motion sensors, glass-break sensors, contact sensors on doors and windows.
- **Guards**: can make judgments, respond to events and deter; they need training, clear post orders and supervision. Dogs are sometimes used for perimeter patrol.
- **Visitor management**: registration, ID check, visible badges, escorts, sign-out and badge return.

### Fail-safe and fail-secure

When power or a control system fails, an electric lock either **fails safe** (releases) or **fails secure** (stays locked). NIST describes fail secure as a mode in which security controls remain in force when a failure occurs. Egress doors on escape routes must let people out, so life safety codes require them to fail safe or allow free exit from the inside. Doors to areas that people do not need to escape through, such as storage cages, can fail secure.

### Detect, delay, respond in operation

Physical controls work as a system. Barriers **delay**, sensors and cameras **detect**, and guards or police **respond**. Operating the system means making sure each part works every day: alarms are acted on, cameras are working and watched, doors close and lock, and response times are known.

### Managing the program

| Activity | Purpose |
|---|---|
| Access reviews | Remove badge access no longer needed; review high-security zones more often |
| Alarm management | Fix the causes of nuisance alarms instead of disabling alarms |
| Patrols and inspections | Find propped doors, broken locks, failed lights |
| Camera health checks | Confirm cameras record, have correct views and keep footage for the set period |
| Key and badge control | Inventory, issue and return; disable lost badges at once |
| Testing | Red team visits, tailgating tests, alarm response drills |
| Awareness | Staff challenge unbadged people and report propped doors |
| Metrics | Forced and held-open alarms, response times, tailgating test results |

### Integration with logical security

Physical access systems are IT systems too: controllers, servers and cameras on the network need patching, segmentation, strong credentials and logging. Badge data combined with IT logs can reveal anomalies, such as a remote login from someone who is badged into the building.

### Visitor and contractor management in practice

Visitors and contractors are a common route for intruders because staff are used to strangers in these roles. A good process checks identity against a pre-registered visit, issues a dated badge that is visually different from staff badges, assigns a named host who escorts the visitor in restricted zones, and collects the badge at exit. Contractors who visit often get time-limited access tied to their contract, reviewed by the hiring manager, and are briefed on site rules such as clean desk and photography limits.

## How it works in practice

### The pharmaceutical company's corrective actions

```text
Tailgating:      turnstiles with anti-tailgate sensors at the staff entrance;
                 awareness campaign: "one badge, one person"; monthly test visits
Propped fire door: door-held-open alarm to the security desk after 30 seconds;
                 patrol checks every 2 hours; fire door stays fail-safe for egress
Lab door alarm:  root cause found (door closer too weak) and fixed; alarm re-enabled;
                 nuisance alarms tracked weekly instead of being switched off
Cameras:         analytics alert on door-held-open and after-hours motion;
                 operator reviews alerts live; footage kept 30 days
Access control:  quarterly review of lab access by lab managers; badge controllers
                 moved to a segmented network with patching and logging to SIEM
```

### Measuring improvement

After three months, tailgating tests succeed 2 times out of 20 instead of 17 out of 20, door-held-open alarms drop by 60 percent after door repairs, and every lab alarm is answered within four minutes.

:::predict The research lab badge reader records entries, but its door-held-open alarm was disabled after repeated alerts and nobody reviews camera footage during the shift. What should the site manager restore first?
The manager should restore an actionable door alarm and assign a named response role for each shift. Facilities should inspect the door and sensor to find why alerts repeat, while security keeps the alarm enabled and documents temporary compensating patrols if repair takes time. Camera recording can support a later investigation, but it does not replace timely detection and response. The manager should verify the event path from sensor to notification to responder, record the response time, and confirm the door closes and locks. The review should also check who can change alarm settings and whether each change is logged. After the repair, a controlled test during an occupied shift can confirm that the alert reaches the right person and that staff know how to respond without delaying safe egress. Repeat tests and trend records show whether the fix holds.
:::

```oca-lab
{
  "id": "cissp-714-door",
  "type": "branch",
  "title": "Verify the laboratory door alarm",
  "start": "shift",
  "nodes": {
    "shift": {
      "prompt": "Facilities has fixed the door closer. The alarm now reaches a mailbox checked only on weekdays. What must change before the weekend?",
      "choices": [
        {
          "label": "Route alerts to the on-duty responder and confirm coverage at handover.",
          "outcome": "Every shift has someone responsible for acknowledging the alert.",
          "explain": "A working sensor still needs a monitored notification path during weekend access.",
          "verdict": "best",
          "next": "check"
        },
        {
          "label": "Ask the weekday supervisor to review weekend footage on Monday.",
          "outcome": "A door left open on Saturday could go unattended for two days.",
          "explain": "Video can help reconstruct events later. The lab needs a timely response when the alarm sounds.",
          "verdict": "avoid"
        }
      ]
    },
    "check": {
      "prompt": "During an approved weekend test the panel records the alarm, but nobody arrives. What should the manager verify?",
      "choices": [
        {
          "label": "Accept the panel entry as evidence that the repair is complete.",
          "outcome": "The test ends without confirming a response.",
          "explain": "The entry proves the panel detected the condition. It says nothing about delivery or acknowledgement.",
          "verdict": "avoid"
        },
        {
          "label": "Trace delivery, acknowledgement and dispatch with the on-duty responder, then repeat the test.",
          "outcome": "The manager can identify the missed handoff and measure response after correction.",
          "explain": "Comparing the panel time with delivery and dispatch records distinguishes a routing problem from an unstaffed response.",
          "verdict": "best"
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Disabling alarms because of false alarms.** Fix the cause; a silent alarm protects nothing.
- **Cameras nobody watches.** Recording helps investigations; detection needs monitoring or analytics.
- **Relying on badges alone at busy doors.** Tailgating defeats them; add turnstiles, vestibules and awareness.
- **Making escape doors fail secure.** Life safety requires free egress.
- **Forgetting physical security systems are IT systems.** Controllers and cameras need patching and segmentation.
- **Not reviewing access levels.** Badge access accumulates like IT access.
:::

:::exam-lens Exam focus
- Select perimeter and internal controls for a site and explain their deter, detect, delay and respond roles.
- Explain tailgating and piggybacking and the controls against them.
- Choose fail-safe or fail-secure for a door and justify it.
- Describe the daily operation, testing and metrics of a physical security program.
:::

## Summary

- Perimeter controls define, deter and delay; internal controls limit movement by zone.
- Vestibules, turnstiles and awareness stop tailgating and piggybacking.
- Guards add judgment and response; cameras need monitoring to detect, not just record.
- Egress doors fail safe; non-egress secure areas may fail secure.
- Operate the program: access reviews, alarm management, patrols, tests and metrics.
- Physical security systems are networked IT systems and need the same protection.
