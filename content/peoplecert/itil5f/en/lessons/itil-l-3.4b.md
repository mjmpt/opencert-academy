---
id: itil-l-3.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: en
title: "Operate, deliver, and support activities"
summary: "Explain operating, delivering, and supporting services after transition."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Storm-Week Utility Service Review
A regional water utility runs leakage alerts, resident SMS notifications, and field repair crew dispatch on one digital platform. During a severe storm week, alert traffic triples: platform servers stay at 99.98% uptime, yet two uncoordinated dispatch queues send duplicate repair jobs to field crews and vague resident SMS templates trigger a flood of repeat phone calls. Explaining why a "100% green server dashboard" coincided with angry customers requires separating **Operate**, **Deliver**, and **Support** activities.
:::

## Drawing clear boundaries: Operate vs Deliver vs Support

Once a service passes Transition into live use, three distinct operational activities protect value every day. Each activity owns a different object and a different set of performance measures:

| Live activity | Object it owns | Core question | Storm-week evidence |
|---|---|---|---|
| **Operate** | Running technical capabilities and infrastructure | Are platform components available, secure, patched, and within capacity? | Platform uptime 99.98%, cloud capacity headroom held |
| **Deliver** | Ongoing handover of the agreed outcome to consumers | Are accurate outcomes reaching residents and crews cleanly on time? | **Failed**: two overlapping queues dispatched duplicate crew jobs; missed visits rose |
| **Support** | Restoring and guiding people when faults or confusion occur | Are affected residents and staff informed, assisted, and recovered quickly? | **Failed**: vague SMS templates triggered repeat calls and long hold queues |

Notice why blending these three hides real harm: celebrating green **Operate** dashboards (uptime) masks broken **Deliver** workflows (duplicate jobs) and weak **Support** communications (confusing resident updates).

## Turning Support into a lifecycle sensor instead of a defect sink

Support teams hear the first honest truth about every product and service. If incident trends, repeat resident calls, and field-crew workarounds stay trapped inside help-desk KPIs, **Design** and **Build** teams ship the exact same defects into the next release.

Healthy service organizations wire a **structured hand-back path** from Support into **Problem Management** and product backlogs:
- Quantify recurring support themes (for example, 420 repeat calls traced to ambiguous storm SMS wording).
- Route verified root causes (the dual dispatch queues and unclear templates) directly to engineering and service design with real ticket evidence attached.
- Track how many recurring support defects actually convert into permanent fixes so customers experience fewer failures instead of merely faster apologies.

## Coordinating peak-mode triggers across all three activities

Severe storms, tax deadlines, and seasonal retail peaks stress **Operate**, **Deliver**, and **Support** simultaneously. Instead of improvising during a crisis, define pre-agreed **peak-mode triggers** that shift all three together:

```text
Water utility storm-mode trigger (Alert rate > 2x baseline):
- Operate:  Verify auto-scaling capacity and supplier SMS gateway throughput
- Deliver:  Enforce single merged crew dispatch queue with deduplication rule
- Support:  Activate plain-language storm SMS templates (next step + ETA) + surge call rota
- Proof:    First-visit repair accuracy holds; repeat status-check calls drop by half
```

:::predict Predict before checking: during a winter storm outage, engineers restore the backend database in 20 minutes, yet customer satisfaction plunges because residents received zero updates for two hours and kept phoning an overwhelmed call center. Which two live activities diverged?
**Operate** succeeded quickly (technical restoration in 20 minutes), while **Support** (and consumer communication) failed to guide affected people during recovery. In ITIL, restoring technical components and supporting affected people are distinct duties that must run together.
:::

:::warning Live-operations anti-patterns
- **Reporting server uptime as total service success**: customers experience completed visits and clear updates, not green CPU charts.
- **Measuring busyness as delivery**: dispatching duplicate field jobs inflates activity volume while degrading actual outcomes.
- **Fixing technical root causes without updating support communication**: clear resident templates preserve trust while repair crews are still in transit.
- **Treating Support as a dead-end ticket sink**: recurring incidents and workarounds must feed Problem Management and Design backlogs.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-3.4 live-service checkpoints
- Separate **Operate** (running capability health/capacity), **Deliver** (accurate, timely consumer outcome handover), and **Support** (restoring and guiding people through incidents and requests).
- Judge **Delivery** by consumer outcome accuracy and timeliness, never by internal activity volume or server uptime alone.
- Route recurring **Support** themes and workarounds back into **Problem Management** and **Design/Build** backlogs as continuous lifecycle input.
:::
