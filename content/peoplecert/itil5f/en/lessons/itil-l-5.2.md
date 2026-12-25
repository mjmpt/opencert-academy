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
- **Value Stream Management** is the continuous weekly or monthly governance discipline that reviews live flow metrics, removes blockers, tracks migrating bottlenecks, and updates the map as demand, staffing, and supplier performance shift.

Mapping once without ongoing management leaves teams fixing last quarter's bottleneck while waits migrate downstream. In the hospital discharge case, eliminating the 38% pharmacy bounce-back cuts pharmacy queue time dramatically, which immediately reveals that external patient transport scheduling, previously hidden behind pharmacy delays, has become the new binding constraint holding up emergency-department bed release. Only ongoing **Value Stream Management** catches that shift within days rather than waiting for next winter's crisis audit.

### Gathering real current-state evidence without slowing clinical wards

Hospital teams often resist VSM because they picture months of consultants with stopwatches. Instead, effective mapping samples **20 to 30 recent completed discharges** directly from electronic health-record, pharmacy, and transport timestamps, supplemented by a 45-minute walkthrough with one ward nurse, one pharmacist, and one transport coordinator. Sampling real peak-period discharges (such as Monday morning and Friday afternoon surges) prevents quiet Sunday-night averages from disguising the queues that actually strand patients on emergency trolleys.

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

### Running the weekly hospital Value Stream Management huddle

Once the ward completeness check goes live, the Value Stream Owner holds a 20-minute weekly huddle with Ward, Pharmacy, and Patient Transport leads reviewing four numbers on one shared dashboard:

```text
Hospital discharge VSM weekly scorecard:
- Flow time:        Clinician discharge order -> Bed released (Baseline 265m -> Current 175m)
- Rework (%C&A):    Ward -> Pharmacy clean pass rate (Baseline 62% -> Current 91%)
- Migrating wait:   Pharmacy -> Transport wait (rising to 95m during 16:00 shift change)
- Safety guardrail: 7-day unplanned readmission rate stable (no premature discharges)
```

Notice how the **safety guardrail** (7-day readmission rate) protects clinical quality against rushing discharges just to make bed-release minutes look faster. Meanwhile, tracking the **migrating wait** surfaces the 16:00 patient-transport shift bottleneck immediately so the Stream Owner and external transport supplier can adjust pickup slots next week.

### Avoiding the three deadliest Value Stream Mapping errors

Even well-intentioned clinical or IT teams undermine Value Stream Mapping when they skip data discipline or ignore upstream handoffs:
- **Mapping ideal policy instead of real behaviour**: Drawing how discharge is *supposed* to work on a poster hides the informal phone calls, duplicate medication checks, and missing dosage signatures that actually consume 95 minutes per patient. Always trace real completed timestamps from the last 20 to 30 discharges.
- **Combining peak and off-peak periods into one average**: Averaging quiet 03:00 discharges with 16:00 shift-change rushes conceals the exact queue spike that fills emergency-department trolleys. Measure peak-window flow times explicitly alongside overall medians.
- **Leaving external suppliers off the map**: When patient transport or external cloud authentication sits outside the diagram as a black box, teams cannot see or negotiate the wait times sitting across organizational boundaries. Include every internal enabling team and external supplier step with a named owner and SLA source.

### Running a closed-loop future-state experiment

Rather than rewriting hospital discharge policy for every ward at once, the Value Stream Owner pilots the mandatory summary completeness check on Ward B for ten working days. Ward nurses and pharmacists review `%C&A` and wait minutes daily; once Pharmacy bounce-backs drop below 10%, the team standardizes the checklist across remaining wards and turns its focus to the 16:00 transport pickup queue. Every map update records the sampling date and data source so clinical leadership always knows whether numbers reflect last week's winter surge or an outdated baseline. Comparing weekly metrics against that dated baseline proves whether the Ward B completeness check truly shortened discharge waits without increasing readmissions.

### Differentiating similar exam options on itil-5.2

Exam scenarios on Value Stream Mapping and Management test what separates an actionable map and living flow governance from static wall charts:
- Distinguish **Value Stream Mapping** (creating measured current-state and future-state visibility) from **Value Stream Management** (ongoing cadence tracking flow, quality guardrails, and migrating bottlenecks).
- Reject answers relying on unmeasured box diagrams, quiet-period averages, or maps that omit external suppliers, enabling steps, `%C&A` rework loops, or dated data sources.
- Prefer answers that separate **active work time** from **queue wait time**, attack the single largest measured constraint iteratively, and pair speed metrics with quality/safety guardrails under one named **Value Stream Owner**.

:::predict Predict before checking: why does Value Stream Mapping insist on recording **active work time** and **queue wait time** separately for every step?
Because in almost all IT and service workflows, **waiting in handoff queues accounts for the majority of total elapsed flow time**. Combining work and wait into one blended number hides idle queues and tricks managers into trying to speed up active typing instead of removing handoff waits and rework loops.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-5.2 checkpoints
- Distinguish **Value Stream Mapping** (creating measured visibility of current and future state) from **Value Stream Management** (ongoing cadence reviewing flow metrics and resolving migrating constraints).
- Recall all core map elements: **trigger**, **steps and owners** (including enabling steps and suppliers), **work vs wait times**, **handoffs and rework loops**, **dated data sources**, and **outcome metrics**.
- Base future-state changes on **measured peak-time constraints** tested iteratively rather than static whiteboard sketches or quiet-period averages.
:::
