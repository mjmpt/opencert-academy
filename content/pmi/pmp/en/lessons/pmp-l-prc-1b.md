---
id: pmp-l-prc-1b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-1]
lang: en
title: "Develop an integrated plan: build and dependencies"
summary: "Create the integrated plan, estimate effort and resources, and check consolidated plans for gaps and value."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
The museum programme sponsor approves the hybrid approach. Six weeks later the subproject plans exist side by side and contradict each other. The build team schedules gallery handover in month fourteen. The exhibit team needs mounts installed in month thirteen. The funding body expects a sustainability report in month twelve that needs energy data from a building model nobody has commissioned. The programme manager must now create one integrated plan from the parts, estimate consolidated effort and resource demand, and expose dependency gaps while they are still cheap to close.
:::

## Building integrated plans and dependencies

### The integrated plan is one artefact, not a folder of plans

**The integrated plan is one artefact, not a folder of plans**: An integrated project management plan consolidates scope, schedule, budget, resources, quality, communication, and governance into a coherent whole with cross references and one version. Subproject plans feed it, but do not replace it. The museum folder failed because each plan optimised locally: the build met its handover date, the exhibits met their mount needs, and both truths collided in month thirteen. Integration means reading across the plans for shared milestones, shared people, shared money, and shared risks, then rewriting the conflicting pieces into a single sequence with one accountable owner per seam. The sponsor reads the integrated plan. Nobody reads six subplans hoping to spot the contradiction.

Judge integration by whether one consolidated version exists that a sponsor can approve without the subplans beside it.

### Estimates must consolidate effort and resource demand

**Estimates must consolidate effort and resource demand**: Consolidated estimating totals work effort and resource requirements across components, then tests them against availability. The curator team appears in three subplans at forty percent each, which is one hundred twenty percent of two people, a gap invisible until consolidation. Resource histograms by month reveal the exhibit installation peak colliding with the build snagging peak for the same electricians. Estimating also uses ranges where uncertainty is honest, such as three point estimates rolled into the plan with contingency held visibly. Consolidation converts local optimism into a programme reality check while staffing changes are still possible.

Judge consolidation by whether shared people, peaks, and money are totalled and tested against availability.

### Dependency review finds gaps, clashes, and missing value

**Dependency review finds gaps, clashes, and missing value**: Assessing consolidated plans means tracing every dependency between components and verifying continued business value. The month twelve sustainability report has no commissioned energy model, a gap found only by tracing the report dependency backwards. The mount installation dependency adds a month to the shell handover sequence. Value review asks whether each component still serves the programme outcome: one exhibit subproject has drifted into a standalone attraction the sponsor no longer funds. Dependency and value review is scheduled work with a checklist, not a hope that reviewers notice collisions while skimming.

Judge the review by whether every dependency is traced to an owner, a date, and a predecessor delivered.

### Maintenance keeps the integrated plan alive

**Maintenance keeps the integrated plan alive**: An integrated plan approved once and never maintained becomes historical fiction within a quarter. Maintenance means applying approved changes across all affected components, updating baselines through governance, and reissuing the consolidated version with a change log. When the council moves the consent hearing by three weeks, the build dates, exhibit fit, and funding report all shift together through one managed update. The manager also collects and analyses delivery data monthly, comparing actual progress against the integrated plan, so decisions rest on current facts. A maintained plan is the programme single source of truth, and its version discipline is what makes that claim believable.

Judge maintenance by whether the latest approved change is reflected consistently in every affected component date.


## Connecting scope, schedule, cost and risk

Consolidate the six museum subproject plans into one integrated plan and close the dependency gaps found.

1. Merge scope, schedule, budget, resource, quality, and governance elements into one versioned integrated plan.
2. Total effort and resource demand across components by month, and test shared people against availability.
3. Trace every cross component dependency to a predecessor, owner, and date, and list gaps found.
4. Check each component against continued business value and flag drift for sponsor decision.
5. Apply the consent hearing shift through one managed update across build, exhibits, and funding report.
6. Set the monthly data review comparing actuals to the integrated plan, with variance actions assigned.

```text
integrated plan v3 (extract)
shell handover: month 14, mounts install pulled to month 13.5, owner build lead
curator demand: 120 percent of 2 people, gap 0.4 FTE, hire action day 20
sustainability report month 12: energy model commissioned, delivery month 10
monthly review: actuals vs plan, variances over 5 percent escalated
version: integrated plan v3 supersedes subplans v1 to v6 for sponsor use
```

The extract shows integration doing real work. The mount date clash is resolved in the consolidated sequence instead of surfacing in month thirteen. The curator overallocation becomes a hiring action with a date, not a burnout surprise. The sustainability gap closes by commissioning the energy model two months before the report needs it, which is the difference between a dependency discovered and a dependency suffered.

| Gap type | Found by | Fix recorded |
|---|---|---|
| Date clash | Dependency trace | Mounts to month 13.5 |
| Overallocation | Resource consolidation | Hire action day 20 |
| Missing predecessor | Backward trace | Energy model month 10 |

## Practical pitfalls in delivery

- **A folder called a plan.** Locally optimised subplans collide exactly at the seams nobody owns.
- **Estimating per component only.** Shared people booked three times stay invisible until the peak month.
- **Skimming for dependencies.** Untraced predecessors like the energy model arrive as surprises at the deadline.
- **Value review skipped.** Drifted components consume consolidation effort long after their funding logic died.
- **Approving once, never maintaining.** First change renders the consolidated plan fictional.

:::predict Two teams working inside one integrated plan keep discovering missed API handoffs two days before sprint end. What planning artifact closes this gap?
Maintain an explicit **dependency map** (inside the integrated plan or cross-team board) naming each upstream deliverable, downstream consumer, handoff date, acceptance criterion, and accountable lead, reviewed in weekly syncs.
:::

:::warning Do not assemble plans in isolated silos
A schedule built separately from the budget, risk register, and resource plan hides conflicts immediately. Validate cross-plan consistency whenever any baseline or major assumption changes.
:::

### Stress-testing integrated plan assumptions

Walk through your integrated plan end to end with functional leads before baselining to catch circular dependencies, unstated holidays, lead-time gaps on vendor environments, and missing compliance review windows. Early cross-team validation avoids cascading mid-execution surprises that force expensive emergency schedule recovery.

### Close the museum plan at its dependency seams

The programme manager owns the integrated plan and keeps the dependency register with it. Each subproject lead owns the dates and evidence for their deliverables; the manager resolves cross-team seams, while the sponsor decides unresolved scope, funding, or value trade-offs. Before the next monthly review, the build lead and exhibit lead must resolve the apparent clash between the month 14 shell handover and the month 13.5 mount milestone. They check the actual predecessor and propose one feasible sequence; the sponsor approves any baseline date change. Until that dependency is explicit, the plan must show the seam as unresolved rather than imply both dates can stand as written. The facilities lead must commission the energy model by the recorded date so its data is ready for the month 12 sustainability report. The resource owner must resolve the curator demand of 120 percent across two people, with the hire action due on day 20. These are named work and dates in the versioned plan.

Acceptance evidence is a consolidated plan extract with every cross-component dependency showing predecessor, accountable owner, and required date; monthly resource totals showing no unassigned peak above available capacity; and a change log linking each approved update to affected components. At each monthly review, the manager compares actuals with plan and escalates variances above the existing 5 percent threshold with a cause and recovery decision. The sponsor accepts the integrated version only when the six subplans reconcile to it and the funding report, build, and exhibit dates tell the same sequence. If a date or assumption changes, the affected leads update their entries before the next release, and the manager republishes one superseding version.

:::exam-lens What the July 2026 ECO tests
- Consolidate all management elements into one versioned plan the sponsor can approve.
- Total effort and resources across components and test them against real availability.
- Trace every dependency to owner and date, and review components for continued value.
- Maintain the plan through managed updates and monthly actuals comparison.
:::
