---
id: itil-l-3.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
lang: en
title: "Acquire and build activities"
summary: "Explain acquiring and building offerings, including make, buy, and partner choices."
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

:::brief Logistics Fleet Replacement Decision
A regional logistics company must replace aging route-planning software across twelve depots. Finance is staring at three very different proposals: a standard off-the-shelf SaaS tool with the lowest year-one license fee, a ground-up internal custom build, and a regional partner platform adapted for three specialized cold-chain depots. Choosing wisely in **Acquire and Build** means evaluating total lifecycle cost (including integration, training, support, and exit terms), guarding standard product upgrade paths through configuration discipline, and proving **operability** before Transition.
:::

## Comparing Make, Buy, and Partner on total lifecycle value

Headline license price or initial development cost tells only a fraction of the financial and operational story. A SaaS subscription that looks 40% cheaper in year one often becomes the most expensive option by year three once custom connectors, depot training, vendor change fees, and contract exit penalties are counted. Every Acquire or Build choice must weigh six factors together over the offering's full useful life:
1. **Outcome fit**: How cleanly does the option support the twelve depots' routing constraints, temperature rules, and dispatch accuracy?
2. **Total lifecycle cost**: Sum build or license fees, data migration, API integration, depot staff training, ongoing support payroll, and **contract exit or replacement cost** across a realistic three-to-five-year horizon.
3. **Time to value**: How fast can depots achieve measurable routing improvements without waiting eighteen months for an internal custom build?
4. **Operational and delivery risk**: What happens if key internal developers leave, or if a SaaS vendor changes pricing or drops a regional compliance feature?
5. **Required internal skills**: Does the company actually have the product engineering, security patching, and 24/7 support skills required to own a custom application long term?
6. **Upgrade and exit flexibility**: Can the company adopt vendor security and feature updates cleanly, and can it export historical depot data without prohibitive fees if it switches later?

| Sourcing option | Primary strength | Hidden lifecycle cost to price upfront | Governance discipline required |
|---|---|---|---|
| **Acquire (Buy standard)** | Faster time to value, vendor roadmap and support | Integration effort, fit gaps, data migration, and contract exit lock-in | Prefer **configuration** over deep core customization so upgrades keep working |
| **Build (Make internally)** | Exact fit for unique legal or competitive rules | Ongoing engineering payroll, security patching, on-call support, staff turnover risk | Build **operability** (monitoring, runbooks, rollback, access control) alongside features |
| **Partner (Co-adapt)** | Domain expertise and shared regional delivery | Partner dependency, shared IP/change rights, contractual notice clauses | Define clear adaptation boundaries, joint governance, and clean exit terms |

### Disciplining configuration versus customization in acquired tools

When depots request changes to a standard SaaS product, separate **configuration** (using built-in vendor settings, business rules, and supported fields) from **customization** (rewriting core code or maintaining bespoke vendor forks). Configuration preserves automatic vendor upgrades and standard support SLAs. Deep customization breaks upgrade paths, forces expensive regression testing before every security patch, and locks the buyer into bespoke vendor retainers. Reserve custom extensions strictly for verified legal mandates or genuine competitive differentiators, and simplify legacy depot habits to fit standard software wherever outcomes stay intact.

## Interactive decision lab: choosing and gating the route-planning build

Work through two consecutive Acquire and Build governance calls for the twelve-depot logistics rollout.

```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Governing the route-planning make, buy, or partner decision",
  "prompt": "Make two consecutive Acquire and Build decisions that protect total lifecycle value and operational readiness.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Step 1: The off-the-shelf SaaS vendor has the lowest year-one license fee, but depot managers demand rewriting 14 core vendor modules so the software mimics every legacy spreadsheet quirk. What should the service owner recommend?",
      "choices": [
        {
          "label": "Compare total lifecycle cost (integration, training, support, exit) across options, adapt the standard product via configuration only for true legal/outcome rules, and pilot in one depot before fleet rollout",
          "outcome": "Protects standard fit and lifecycle value",
          "verdict": "best",
          "explain": "Configuration preserves vendor support and future upgrades while keeping total lifecycle cost honest. A single-depot pilot exposes operational fit gaps before signing multi-depot commitments.",
          "next": "a2"
        },
        {
          "label": "Sign the cheapest year-one SaaS license immediately and pay the vendor extra to deeply customize all 14 legacy depot workflows",
          "outcome": "Destroys upgrade path and hides lifecycle cost",
          "verdict": "avoid",
          "explain": "Deeply customizing a standard product breaks future upgrades, inflates ongoing support fees, and erases the cost advantage of buying standard software."
        }
      ]
    },
    "a2": {
      "prompt": "Step 2: Development finishes all route-optimization features two weeks early, but monitoring alerts, depot support runbooks, and rollback procedures have not been built or tested yet. Engineering asks to move straight into Transition next Monday. How should you decide?",
      "choices": [
        {
          "label": "Approve Transition immediately since all functional features passed unit tests and support can write runbooks after go-live",
          "outcome": "Hands an inoperable service to Transition",
          "verdict": "avoid",
          "explain": "A feature-complete build without monitoring, runbooks, access controls, or tested rollback turns launch day into an incident generator."
        },
        {
          "label": "Hold the exit gate until operability artefacts (monitoring dashboards, tested rollback, support runbooks, and trained desk handover) are verified alongside features",
          "outcome": "Enforces built-in operability",
          "verdict": "best",
          "explain": "Acquire and Build deliverables include operability and transition-readiness artefacts from the start, not just working code or configured screens."
        }
      ]
    }
  }
}
```

## Operability as a non-negotiable Build deliverable

Whether you buy, build, or partner, **Build is never finished when code compiles**. Operability must be designed and tested inside Acquire and Build before Transition starts:
- **Telemetry and alerting**: Automated health checks, latency thresholds, and dispatch-feed failure alerts visible on shared operational dashboards.
- **Tested deployment and rollback procedures**: Documented fallback steps rehearsed in staging so a bad route-table release reverses in minutes rather than stranding twelve depots overnight.
- **Security, access, and recovery proof**: Role-based depot access controls, verified backup/restore drills, and known-error runbooks ready for first-line analysts.
- **Trained support handover**: Service desk staff and depot coordinators walked through common dispatch faults before the first live depot pilot opens.

### Gating the twelve-depot rollout with a single-depot pilot

Rather than signing a twelve-depot enterprise lock-in on vendor promises, the logistics service owner structures Acquire and Build around a measurable exit gate:

```text
Acquire & Build exit record (Route-Planning Platform):
- Sourcing mix:    Standard SaaS core configured for 9 depots + partner cold-chain module for 3 depots
- Lifecycle cost:  3-year TCO modeled (licenses + API integration + training + exit data-export clause)
- Customization:   12 of 14 legacy spreadsheet quirks dropped; 2 statutory cold-chain rules configured
- Operability:     Alert thresholds, tested rollback (< 15 min), and depot runbooks verified in pilot
- Gate rule:       Multi-depot Transition opens only after 14-day pilot passes operability & dispatch SLA
```

If the single-depot pilot reveals missing GPS telemetry alerts or unclear cold-chain exception handling, fixes happen cheaply inside Build before eleven more depots depend on the tool.

### Managing partner dependencies and contract exit terms before signing

When an organization partners with a regional vendor for specialized capabilities, such as adapting cold-chain temperature routing for three of the twelve depots, Acquire and Build governance must settle commercial and operational boundaries before code is integrated:
- **Adaptation scope boundary**: Specify which cold-chain rules are configured inside the partner module versus custom-coded, and confirm who maintains those extensions when base platform APIs update.
- **Shared incident and change protocol**: Define response timers and joint triage ownership when a temperature alert fails between the core SaaS route planner and the partner cold-chain module.
- **Clean exit and data portability**: Require standardized route-history export formats, documented API deprecation windows, and fixed transition assistance rates so the logistics company never faces prohibitive lock-in if it switches providers in year four.

### Verifying built-in operability through an actual dry run

Paper checklists alone do not prove operability. Before exiting Acquire and Build, the logistics team executes one tabletop failure drill in staging: simulate a corrupted depot schedule import, verify that automated telemetry fires an alert within five minutes, confirm the support analyst locates the exact known-error runbook, verify access-control audit logs record the operator action cleanly, and execute the rollback procedure back to the prior route table in under fifteen minutes. Passing that live drill ensures Transition receives an operable, supportable service rather than an untested feature set.

### Differentiating similar exam options on itil-3.3

Questions on Acquire and Build test financial realism, upgrade discipline, and built-in operability. Apply three rules to select the right option:
- Reject options comparing proposals on **year-one license price** or **initial build hours** alone; require **total lifecycle cost** including integration, ongoing support, training, and exit terms.
- Prefer **standard configuration** (plus simplifying legacy habits) over deep customization of commercial products so vendor support and upgrades stay intact.
- Reject answers moving code into Transition before **operability artefacts** (monitoring, tested rollback, security controls, runbooks, and trained support) pass verification.

:::predict Predict before checking: why does ITIL strongly warn against heavy customization of an acquired off-the-shelf product when standard configuration plus minor process adaptation would meet the same business outcome?
Because **heavy customization breaks standard upgrade paths**, multiplies regression testing cost on every vendor patch, and weakens standard vendor support, turning an economical buy decision into high permanent maintenance debt.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-3.3 checkpoints
- Evaluate **Make, Buy, and Partner** choices on **total lifecycle cost** (license/build, integration, training, support, and **exit terms**), fit, speed, skills, and risk, never year-one price alone.
- Favor **configuration** over heavy customization to protect standard product upgrades and vendor support.
- Treat **operability artefacts** (monitoring, tested rollback, runbooks, security, trained support) as mandatory **Acquire and Build exit criteria** before Transition begins.
:::
