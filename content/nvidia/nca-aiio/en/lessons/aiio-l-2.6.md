---
id: aiio-l-2.6
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.6]
lang: en
title: "Facility requirements for AI data centers"
summary: "Cover site selection, structural limits, electrical and cooling plant, fire and water safety, and room operations for AI facilities."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/
    title: "NVIDIA Data Center Platform (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "ethernet"]
  - url: https://www.nvidia.com/en-us/data-center/dgx-systems/
    title: "NVIDIA DGX Systems (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power", "cooling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A leased hall looks ideal on rent per square metre until structural covers limit rack weight, the electrical service cannot grow, and the fire design predates liquid cooled racks. The project team needs a facility requirements list that a landlord engineer can price without discovering fatal gaps after contract signature. Your list must sequence structural, electrical, cooling, and safety checks in dependency order.
:::

## What you need to know

### Core ideas for this decision

**Structural capacity**: Floor loading, ceiling height, and freight access decide whether dense racks and their cable trays can be installed and serviced at all. Weight limits that look generous for office floors can fail immediately under accelerated racks plus cooling plant. Verify floor loading with the heaviest planned row.

**Electrical service and growth**: Utility capacity, switchgear space, and distribution routes must cover day one load plus a credible growth step, with maintenance bypasses that keep critical load alive. A service sized exactly to the first order forces a second construction project for the first expansion. Design electrical headroom with the growth plan.

**Cooling plant and water**: Chillers or dry coolers, pipe routes, and condensate handling must match the chosen air or liquid method and its failure modes. Water near high value electronics demands leak detection and isolation procedures as part of the facility design. Design water paths with leak response included.

| Requirement | Verified by | Late discovery cost |
|---|---|---|
| Floor loading | Structural assessment | Rack refusal |
| Electrical headroom | Service study | Second construction project |
| Cooling capacity | Thermal design | Throttling and trips |
| Fire design | Code review | Approval refusal |
| Access and staging | Layout walkthrough | Unsafe maintenance |

### How the pieces fit together

**Fire and life safety**: Detection, suppression media compatible with the equipment, egress, and local code approvals bound what may be installed in the hall. Suppression choices made for a legacy room can be wrong for liquid cooled rows, so the safety design follows the cooling design. Review fire design after cooling choices.

**Room operations and access**: Loading routes, staging areas, spare parts storage, and separated work zones let maintenance happen without blocking live rows. Facilities that ignore operations space discover the cost during the first emergency repair at midnight. Plan staging and maintenance space explicitly.

## How it works in practice

The arithmetic converts a rack count and a per rack draw into the service size the landlord must confirm. Growth is applied before any contract language about capacity is accepted.

```bash
python3 - <<'PY'
# Facility intake arithmetic, illustrative constants only
racks=20; kw_per_rack=35; growth=0.25
load_kw=racks*kw_per_rack
print('day-one MW:', load_kw/1000)
print('with growth MW:', round(load_kw*(1+growth)/1000,2))
PY
```

The hall failed on sequencing rather than on any single number. Structural limits, electrical headroom, cooling plant, and fire approval each depend on decisions made in the others, so a rent based shortlist missed the fatal constraints. Pricing the facility from the heaviest row and the growth case exposes those constraints while negotiation is still possible. The same sequence protects the build schedule, because electrical and cooling construction lead times dominate the programme once equipment is ordered.

:::warning Common pitfalls
- **Selecting by rent alone.** Structural and service limits can veto a cheap hall.
- **Sizing to day one only.** Growth construction beside live racks is slow and risky.
- **Treating water as plumbing only.** Leak detection belongs in the safety design.
- **Copying a legacy fire design.** Liquid cooled rows change the risk assessment.
- **Ignoring staging space.** Emergency work needs room to happen safely.
:::

:::exam-lens Exam focus
Follow capacity from the building supply to the proposed rack. A spare megawatt at the site does not establish that the row can deliver the requested load or remove the resulting heat. Ask for the distribution limits, cooling design and remaining capacity during the required maintenance state. Compare these with the planned equipment under sustained load. If a single unavailable feed would exceed an approved limit, reduce density or obtain a revised design before installation.
:::

## Case review: reject a site that fails a dependency check

A proposed leased hall has adequate floor area and an attractive monthly price. The landlord provides a power statement that describes total service capacity, but not the path to the planned row. A structural note covers distributed floor load, not concentrated rack feet. Cooling drawings show air handling for the existing tenant, while the equipment plan assumes dense accelerator racks and liquid loops. The project lead argues that spare electrical capacity and portable cooling units can close the gaps after move-in. That is a competing explanation for schedule risk, but it has no measurements or approved design behind it.

Resolve the issue in dependency order. First, submit the heaviest planned rack and its placement to a structural engineer, including concentrated and distributed loads and the route from loading dock to room. Second, have electrical engineers confirm service, switchgear, distribution, redundancy, and growth headroom at the actual row. Third, match the cooling design to the selected rack configuration and document heat rejection, water routes, leak detection, isolation, and maintenance access. Finally, obtain fire and life-safety review for the actual cooling and electrical plan. A general building capacity statement cannot substitute for these row-level approvals.

The project should keep a decision register with the evidence owner, document date, unresolved assumption, and contract milestone for each requirement. If structural loading is unknown, the site is not cleared for rack placement. If service capacity is known only at the building entrance, row capacity remains unresolved. If liquid cooling is proposed, a water route without detection and response ownership is an incomplete design. The correct outcome may be to select another hall or to negotiate a priced remediation plan with schedule protection. Choosing a site first and asking engineers to bless it later shifts uncertainty into the most expensive stage.

For the ticket in this case, the requirement is not merely “sufficient power.” It is a verified path from utility and protective equipment to the rack, with defined behaviour during maintenance or loss of one feed. The same specificity applies to cooling and access. A site decision is resolved only when the project can point to evidence for every dependency and identify the party responsible for any gap.

:::predict A landlord states that the building has spare power, but cannot provide row distribution capacity or a structural assessment for concentrated rack loads. Is the hall ready for approval?
No. Obtain structural evidence for the planned rack placement and electrical confirmation through the row distribution path, then complete cooling and safety reviews in dependency order. A building-level spare-capacity statement does not clear these requirements.
:::

## Summary

- Structural capacity: Verify floor loading with the heaviest planned row.
- Electrical service and growth: Design electrical headroom with the growth plan.
- Cooling plant and water: Design water paths with leak response included.
- Fire and life safety: Review fire design after cooling choices.
- Room operations and access: Plan staging and maintenance space explicitly.
