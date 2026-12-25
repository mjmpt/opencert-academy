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

Notice why blending these three hides real harm: celebrating green **Operate** dashboards (uptime) masks broken **Deliver** workflows (duplicate jobs) and weak **Support** communications (confusing resident updates). Each activity also requires distinct operational metrics so leadership sees all three clearly during normal weeks and storm surges:
- **Operate metrics**: Infrastructure availability, cloud autoscaling headroom, security patch compliance, and external SMS gateway delivery latency.
- **Deliver metrics**: First-visit repair completion rate, percentage of crew dispatches without duplicate job entries, and on-time completion of leakage isolation windows.
- **Support metrics**: Time to first clear resident update, call abandonment rate, repeat status-check call volume, and mean time to restore user guidance.

When all three metric groups appear side by side on one operational dashboard, a green server chart can never disguise duplicate field dispatches or an overwhelmed resident call center.

## Turning Support into a lifecycle sensor instead of a defect sink

Support teams hear the first honest truth about every product and service. If incident trends, repeat resident calls, and field-crew workarounds stay trapped inside help-desk KPIs, **Design** and **Build** teams ship the exact same defects into the next release. Treating Support as a passive ticket queue forces agents to apologize faster for the exact same broken SMS message every storm season.

Healthy service organizations wire a **structured hand-back path** from Support into **Problem Management** and product backlogs:
- Quantify recurring support themes (for example, 420 repeat calls traced to ambiguous storm SMS wording and 68 duplicate field crew dispatches traced to unmerged intake queues).
- Route verified root causes (the dual dispatch queues and unclear templates) directly to engineering and service design with real ticket evidence and affected zip codes attached.
- Pair temporary workarounds (like manual dispatch deduplication) with a named fix owner and target sprint so temporary patches do not become permanent operational toil.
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

### Reviewing storm-week recovery across all three live activities

After the storm week passes, the utility service owner conducts one 45-minute live-operations review inspecting all three pillars together before the next seasonal weather alert:
1. **Operate check**: Confirm autoscaling absorbed 3x alert volume without gateway throttling or database lockouts.
2. **Deliver check**: Audit field dispatch logs to prove the deduplication rule eliminated duplicate crew dispatches and preserved first-visit repair completion.
3. **Support and hand-back check**: Confirm repeat status-check calls dropped after switching to plain-language ETA templates, and verify that both root-cause tickets entered the engineering backlog with target dates.

### Preventing temporary operational workarounds from turning into permanent toil

During storm week, field dispatch supervisors often survive by running manual spreadsheet deduplication every two hours to stop two crews driving to the same burst main. That temporary workaround protects residents on Tuesday, yet becomes dangerous organizational debt if left untouched after the storm clears.

In healthy live operations, every temporary workaround triggers three follow-through actions inside Support and Problem Management:
1. **Document the known error clearly**: Publish the temporary deduplication steps and symptom signature in the support knowledge base so every shift handles it consistently while a fix is built.
2. **Quantify the hidden labor cost**: Record how many supervisor hours and delayed dispatches the workaround consumed across the week so product owners prioritize the permanent queue merge accurately against feature requests.
3. **Verify permanent closure in live use**: Once engineering merges the two dispatch queues, audit the next heavy-rain alert surge to confirm duplicate dispatches drop to zero, check that field crews report accurate single-job routing, and formally retire the manual spreadsheet workaround from supervisor shift checklists.

### Differentiating similar exam options on itil-3.4b

Exam questions on Operate, Deliver, and Support test whether you separate technical health from outcome handover and human recovery:
- Assign infrastructure health, capacity, patching, and security monitoring to **Operate**, timely accurate outcome handover to **Deliver**, and restoring/guiding affected people to **Support**.
- Reject options claiming a service is performing well solely because **Operate** uptime is 99.98% while **Deliver** outcomes fail or **Support** queues flood.
- Prefer options wiring recurring **Support** incidents and workarounds into **Problem Management** and **Design/Build** backlogs under a single accountable Service Owner.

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
