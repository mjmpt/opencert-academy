---
id: aiio-l-2.4
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.4]
lang: en
title: "On premises versus cloud AI infrastructure"
summary: "Weigh control, cost, capacity, data gravity, security, and portability for on premises and cloud AI infrastructure."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-cloud/
    title: "NVIDIA DGX Cloud (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "virtual"]
  - url: https://www.nvidia.com/en-us/data-center/
    title: "NVIDIA Data Center Platform (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance review demands a single answer on whether the AI estate should sit in the company data center or in cloud capacity. Engineering reports one experiment that was cheaper rented and another that was cheaper owned, and both sides suspect the other of cherry picking. Your comparison must separate steady state training from spiky experiments and from serving, then state the deciding factor for each pattern.
:::

## What you need to know

### Core ideas for this decision

**Control and customisation**: On premises infrastructure gives direct control over hardware pairing, fabric topology, scheduling policy, and maintenance timing. That control suits steady large training estates, at the price of owning procurement, facilities, and lifecycle refresh. Choose owned capacity for steady state control.

**Elastic capacity**: Cloud capacity rents accelerator scale for experiments, peaks, and short programmes without a capital purchase or a facilities project. Elasticity is most valuable when demand is spiky or uncertain, and least valuable for a flat always busy training load. Rent for spikes, own for the steady baseline.

**Unit economics over time**: Owned hardware economics depend on utilisation, lifetime, power, and staff, while cloud economics depend on reservation terms, instance choice, and data egress. Comparing list prices without utilisation produces whichever answer the presenter prefers. Model cost per useful device hour for both.

| Pattern | Often favoured home | Deciding factor |
|---|---|---|
| Steady large training | On premises or reserved cloud | Utilisation and unit cost |
| Spiky experiments | Cloud rental | Elasticity and speed to start |
| Regulated datasets | Constrained region or on premises | Custody and audit duties |
| Global serving | Cloud or edge placement | Latency to users |

### How the pieces fit together

**Data gravity and egress**: Large datasets and checkpoint flows make moving workloads expensive when storage and compute sit apart. Data location can decide placement more strongly than device price, because egress charges and transfer time tax every experiment. Place compute near the data it trains on.

**Security and compliance placement**: Regulated data may require specific regions, tenancy, or on premises custody, and those constraints can remove options before cost is discussed. The placement decision record should state the constraint, not only the price result. Apply compliance constraints before cost models.

## How it works in practice

The numbers are illustrative placeholders for vendor quotes and measured utilisation. The structure is the lesson: divide the hourly rate by the useful fraction before comparing homes for a workload.

```bash
python3 - <<'PY'
# Illustrative break even framing: effective cost divides by useful hours
owned_rate=2.0; util_owned=0.75
cloud_rate=3.5; util_cloud=0.95
print('owned effective', round(owned_rate/util_owned,2))
print('cloud effective', round(cloud_rate/util_cloud,2))
PY
```

The two experiments in the ticket stopped being contradictory once utilisation entered the model. The steady job amortised owned hardware across busy hours, while the spiky experiment wasted owned capacity standing idle and won on rental. Data gravity and compliance then bound the choice for each pattern, so one estate wide answer was the wrong deliverable. The recommendation should therefore be a placement policy by workload pattern, with utilisation targets that trigger rebalancing as demand changes.

:::warning Common pitfalls
- **Comparing list prices.** Utilisation decides the effective rate on both sides.
- **Moving compute away from data.** Egress and transfer time tax every run.
- **Renting steady load at spike prices.** Elasticity is wasted on flat demand.
- **Ignoring custody duties.** Regulated placement can remove options before costing.
- **Signing without exit terms.** Format and egress choices shape switching cost later.
:::

:::exam-lens Exam focus
Price a recurring baseline separately from occasional peaks. For owned equipment, include the commitment during idle periods. For a cloud experiment, include the time and cost of moving inputs, staging the environment and retrieving results. If a team can finish a burst on a rented cluster before a deadline, compare that cost with the additional capacity it would otherwise maintain between bursts. State the assumed number of runs per month. A change in that assumption may reverse the recommendation.
:::

## Case review: compare placement using the workload record

A research group has one recurring training run and a burst of short experiments before each model review. Finance reports that owned accelerators cost less per hour on the asset sheet. The cloud team reports that its burst completed sooner because capacity was available immediately. Both statements can be true. The asset sheet omits idle time, power, support, and refresh. The cloud comparison omits reservations, data transfer, storage, and the staff time needed to prepare each environment. Resolve the dispute by comparing equivalent useful work over the same period, not by choosing the rate that belongs to one team's budget.

For the recurring job, collect allocated hours, productive hours, failed-run hours, power and operational costs, and the capacity actually used. For the experiments, record request-to-start delay, the number of accelerator hours consumed, setup time, and whether the environment can be shut down between runs. Keep dataset location and transfer volume in the record. A cheaper rental price can lose after repeated data movement; a purchased system can lose if experiments occupy it only briefly. These measurements separate utilisation from nominal capacity and reveal whether the apparent winner is paying for idle time in a different ledger.

Security and portability are constraints before they are cost weights. The data owner must identify permitted locations, access controls, retention duties, and audit evidence. The platform owner must identify required drivers, libraries, fabric behaviour, and model formats. An environment that cannot meet those conditions is not a valid candidate even if its spreadsheet total is low. Then compare a small representative workload in each eligible environment and include the effort to export data and reproducibly rebuild the job. A portable container does not automatically make data portable, and a successful test does not prove a long-term reservation is economical.

The resolution is a workload placement rule with review triggers. Keep predictable baseline work where measured utilisation and control justify it. Use elastic capacity for uncertain bursts when start time matters and terms are understood. Revisit the split when utilisation, transfer volume, demand shape, or custody requirements change. The decision record should state assumptions and who owns each measure, so the next budget review can challenge the calculation without restarting the argument.

```oca-lab
{
  "id": "nca-aiio-24-placement-review",
  "type": "branch",
  "title": "Choose a workload placement",
  "prompt": "Use measured workload shape, utilisation, and data constraints to choose the next review action.",
  "start": "baseline",
  "nodes": {
    "baseline": {
      "prompt": "A recurring training job uses owned capacity 82 percent of scheduled hours. Short experiments use it 18 percent of the time, and the dataset is already on premises. What should the review do first?",
      "choices": [
        {"label": "Keep the baseline job in the owned capacity comparison and price elastic capacity for the short experiments, including data movement and setup.", "next": "burst", "verdict": "best", "outcome": "The workloads are evaluated against their measured shapes", "explain": "The recorded utilisation supports a separate baseline and burst analysis. Data location and setup cost belong in the experiment comparison before a placement is approved."},
        {"label": "Move every job to cloud because experiments started sooner there.", "verdict": "avoid", "outcome": "A burst result is generalized to steady demand", "explain": "Start time for a short experiment does not establish lower cost for a recurring job. Compare equivalent useful work and include transfer, reservation, and operating costs."}
      ]
    },
    "burst": {
      "prompt": "The burst candidate meets custody requirements, but the quote excludes outbound data charges and environment setup. What is the defensible next step?",
      "choices": [
        {"label": "Approve the quote because the hourly accelerator rate is lower.", "verdict": "avoid", "outcome": "The estimate omits material workload costs", "explain": "A unit rate cannot settle the comparison when transfer and setup are excluded. Request a complete estimate using the recorded experiment volume and setup effort."},
        {"label": "Complete the cost model with transfer, setup, storage, and productive hours, then pilot one representative burst before setting the placement rule.", "verdict": "best", "outcome": "The recommendation is based on comparable evidence", "explain": "A representative pilot validates both the cost assumptions and operational fit. The resulting rule can preserve elasticity while accounting for the data path."}
      ]
    }
  }
}
```

:::predict Owned capacity is busy for recurring training but mostly idle between short experiments. The cloud quote omits data transfer and setup. Is the quote enough to move both workloads?
No. Complete a comparable cost model for each workload, including productive utilisation, transfer, storage, setup, and reservation terms, then pilot an eligible burst. The evidence supports separate placement decisions, subject to custody requirements.
:::

## Summary

- Control and customisation: Choose owned capacity for steady state control.
- Elastic capacity: Rent for spikes, own for the steady baseline.
- Unit economics over time: Model cost per useful device hour for both.
- Data gravity and egress: Place compute near the data it trains on.
- Security and compliance placement: Apply compliance constraints before cost models.
