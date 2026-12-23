---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: en
title: "Value stream mapping and management"
summary: "Explain the purpose of mapping and management, the relationship between them, and the elements of a useful map."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Hospital Discharge Trolley-Wait Review
After a winter of severe emergency-department trolley waits, a hospital team sketched its patient discharge workflow on a conference-room whiteboard showing twelve boxes and three arrows. Nobody recorded actual work minutes, queue wait minutes, step owners, or how often pharmacy sent discharge summaries back to wards for missing dosage signatures. Two months later the whiteboard was obsolete and bottlenecks had shifted. Turning a static poster into an operational engine requires pairing **Value Stream Mapping** with ongoing **Value Stream Management**.
:::

## Mapping diagnoses; Management sustains

The relationship between **Value Stream Mapping (VSM)** and **Value Stream Management** is direct and complementary:
- **Value Stream Mapping** creates measured, end-to-end visibility of the **current state** (where work waits, bounces back, or stalls) and defines an evidence-backed **future state** targeting the real constraint.
- **Value Stream Management** is the continuous weekly/monthly governance discipline that reviews live flow metrics, removes blockers, tracks migrating bottlenecks, and updates the map as demand and staffing shift.

Mapping once without ongoing management leaves teams fixing last quarter's bottleneck while waits migrate downstream.

```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Hospital discharge value stream: exposing hidden wait time and rework loops",
  "caption": "Separating work time from queue wait time and bounce-back rework reveals the true discharge constraint so weekly management fixes the right step.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "trig", "role": "Trigger", "label": "Discharge Decision" },
    { "id": "ward", "role": "Step 1 (Ward)", "label": "Discharge Summary" },
    { "id": "pharm", "role": "Step 2 (Pharmacy)", "label": "Medication Dispense" },
    { "id": "trans", "role": "Step 3 (Supplier)", "label": "Patient Transport" },
    { "id": "bed", "role": "Outcome", "label": "Bed Released" }
  ],
  "edges": [
    { "from": "trig", "to": "ward", "label": "wait 25m" },
    { "from": "ward", "to": "pharm", "label": "38% bounce-back" },
    { "from": "pharm", "to": "trans", "label": "wait 95m" },
    { "from": "trans", "to": "bed", "label": "clean & clear" }
  ],
  "steps": [
    {
      "label": "1. Anchor the map to the trigger and measured current state",
      "note": "Walk 20 recent discharges using real system timestamps instead of guesswork. Record active work minutes separately from queue wait minutes at every step.",
      "activeNodes": ["trig", "ward"],
      "activeEdge": "trig->ward",
      "states": { "trig": "Clinician sign-off", "ward": "Work 15m / Wait 25m" },
      "badge": "Boxes without measured times are opinions, not a map"
    },
    {
      "label": "2. Expose the measured constraint and rework loop",
      "note": "Measurement reveals 38% of ward summaries bounce back from Pharmacy for missing signatures, refilling queues and adding 95+ minutes of downstream delay.",
      "activeNodes": ["ward", "pharm"],
      "activeEdge": "ward->pharm",
      "states": { "pharm": "Rework loop found" },
      "badge": "Fixing ward entry completeness cuts pharmacy queues fast"
    },
    {
      "label": "3. Include external suppliers and enabling handoffs",
      "note": "External patient transport scheduling is mapped with its own owner and wait time so external bottlenecks stay visible alongside internal hospital wards.",
      "activeNodes": ["pharm", "trans"],
      "activeEdge": "pharm->trans",
      "states": { "trans": "Supplier SLA tracked" },
      "badge": "Leaving suppliers off the map hides real consumer waits"
    },
    {
      "label": "4. Manage the future state weekly as constraints migrate",
      "note": "The Stream Owner reviews total flow time, bounce-back rate, and bed-release throughput weekly, updating the map as the bottleneck moves from Pharmacy to Transport.",
      "activeNodes": ["trans", "bed"],
      "activeEdge": "trans->bed",
      "states": { "bed": "Weekly VSM review" },
      "badge": "Mapping diagnoses once; Management keeps flow improving"
    }
  ]
}
```

## Essential elements of an actionable Value Stream Map

A conference-room sketch with anonymous boxes cannot guide investment. An actionable map records six concrete elements tied to dated data sources:

| Map element | What must be captured | Decision it supports |
|---|---|---|
| **Trigger & Outcome** | Exact start event (clinician discharge order) and consumer outcome (safe discharge + bed released) | Defines end-to-end boundaries cleanly |
| **Steps & Named Owners** | Every internal step, enabling step, and external supplier step with one accountable owner | Shows exactly who can change a broken step |
| **Work Time vs Wait Time** | Active processing minutes separated from queue waiting minutes (including peak periods, not quiet averages) | Exposes where elapsed flow time actually accumulates |
| **Handoffs & Rework Loops** | Bounce-back counts, percentage complete-and-accurate (`%C&A`), and top rejection reasons | Pinpoints where missing data refills upstream queues |
| **Data Source & Date** | System log source and sampling date | Prevents acting on stale six-month-old estimates |
| **Outcome & Flow Metrics** | Total flow time, throughput (discharges/day), rework rate, and quality safeguard (readmission watch) | Verifies whether future-state changes truly improved value |

## Designing the Future State from measured reality

Design the **future state** by attacking the single largest measured wait or rework loop with small, reversible changes (such as a ward mandatory completeness check before handing off to Pharmacy) rather than launching a disruptive 12-month full-hospital redesign. Assign one named **Value Stream Owner** to track whether the constraint shifts elsewhere after the first fix lands.

:::predict Predict before checking: why does Value Stream Mapping insist on recording **active work time** and **queue wait time** separately for every step?
Because in almost all IT and service workflows, **waiting in handoff queues accounts for the majority of total elapsed flow time**. Combining work and wait into one blended number hides idle queues and tricks managers into trying to speed up active typing instead of removing handoff waits and rework loops.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-5.2 checkpoints
- Distinguish **Value Stream Mapping** (creating measured visibility of current and future state) from **Value Stream Management** (ongoing cadence reviewing flow metrics and resolving migrating constraints).
- Recall all core map elements: **trigger**, **steps and owners** (including enabling steps and suppliers), **work vs wait times**, **handoffs and rework loops**, **dated data sources**, and **outcome metrics**.
- Base future-state changes on **measured peak-time constraints** tested iteratively rather than static whiteboard sketches or quiet-period averages.
:::
