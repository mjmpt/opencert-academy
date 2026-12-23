---
id: itil-l-4.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: en
title: "Value chain terms and activities"
summary: "Explain value chain terms and the activities that turn demand into value."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Parcel Network Capacity Breakdown
A national parcel carrier keeps missing evening delivery promises. Sales teams sell late-cutoff next-day upgrades without checking sorting-hub load, regional depots absorb overflow informally with expensive overtime, and finance cannot pinpoint where margin is leaking. Each department defends its own local numbers, yet the customer sees one broken promise. Mapping the **Value Chain** and its **Value Streams** exposes where demand signals, activity handoffs, and feedback loops actually break.
:::

## Value Chain versus Value Stream: knowing the exact distinction

Exam questions frequently test the difference between the system-level **Value Chain** and a specific operational **Value Stream**:

| Concept | Scope | Definition | Parcel-network example |
|---|---|---|---|
| **Value Chain** | Operating model (system level) | The connected set of core activities (**Plan**, **Improve**, **Engage**, **Design and transition**, **Obtain/build**, **Deliver and support**) that together convert demand/opportunity into products, services, and value | The carrier's complete operating model linking sales engagement, capacity planning, sorting/transport delivery, and service improvement |
| **Value Stream** | Specific demand path (flow level) | One concrete end-to-end path of steps through a specific combination of value chain activities and practices for **one particular type of demand** | Three distinct paths: *Standard Parcel Stream*, *Evening Priority Upgrade Stream*, and *Damaged-Item Returns Stream* |

Remember the rule of thumb: **system coherence questions belong at the Value Chain level; flow delay, queue, and handoff questions belong at the Value Stream level**.

## Connecting activities with entry criteria, exit criteria, and feedback

Value chain activities do not operate in a rigid fixed sequence, nor do they operate in isolation. Every activity takes **inputs** (demand, constraints, resources, partner outputs, feedback) and produces **outputs** for downstream activities or consumers.

Most operational failures sit **at the boundary between activities**, not inside one single team:
- **Engage** must pass clear, capacity-verified customer promises to **Plan** and **Deliver and support**. When sales sells evening upgrades without checking depot sorting caps, the handoff boundary fails.
- **Design and transition** must pass tested, support-ready procedures to **Deliver and support**.
- **Deliver and support** must pass real exception rates, overtime costs, and consumer complaints back into **Improve** and **Engage** so commercial promises stay honest.

Defining explicit **entry and exit criteria** at each activity boundary stops teams from pushing incomplete or impossible commitments downstream and hiding the damage in informal depot overtime.

```text
Parcel value-chain handoff audit:
- Input signal:     Evening priority upgrades sold per postal zone
- Weak boundary:    Engage (sales promise) -> Deliver (depot sorting capacity cap)
- Hidden cost:      Informal evening overtime + manual courier re-routing
- Boundary repair:  Live hub capacity check as mandatory exit criterion before confirming cutoff
- Feedback output:  Actual on-time rate & exception cost routed weekly back to Engage and Plan
```

:::predict Predict before checking: the parcel carrier's sorting hub buys faster barcode scanners that boost sorting speed by 25%, yet total next-day on-time delivery does not improve because sales still overbooks courier vans after the 18:00 cutoff. What value-chain principle explains why local speed failed?
**Optimizing one isolated activity link cannot improve end-to-end value when a downstream constraint or broken handoff dominates flow.** Value chain changes must be judged by end-to-end consumer outcome and downstream impact, not isolated departmental speed.
:::

:::warning Value Chain and Value Stream anti-patterns
- **Mapping org-chart boxes instead of end-to-end flow**: department diagrams hide the exact handoffs where waiting and rework accumulate.
- **Ignoring informal compensating work**: off-the-books overtime and manual firefighting conceal true activity cost.
- **Confusing the Value Chain with a single Value Stream**: multiple distinct value streams (standard, priority, returns) travel through the same value chain at different speeds and controls.
- **Dropping feedback outputs**: without routing delivery exceptions back to Engage and Plan, commercial promises repeat the same overload every peak season.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-4.4 value chain checkpoints
- Distinguish the **Value Chain** (system-level connected operating activities) from a **Value Stream** (one specific end-to-end path for a defined demand type).
- Trace demand end to end across **inputs -> activities -> handoffs -> outputs -> feedback**, including hidden informal exception cost.
- Diagnose recurring boundary breakdowns by checking missing **entry and exit criteria** between activities rather than blaming only the last team in line.
:::
