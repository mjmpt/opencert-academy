---
id: pmp-l-prc-4
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-4]
lang: en
title: "Plan and manage resources: define and plan"
summary: "Define resource requirements from the scope and plan availability, skills, and timing before work starts."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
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
A regional broadcaster migrates playout services to a new facility over nine months. The scope lists studio systems, transmission links, and archive conversion, but nobody has translated that scope into people. Two departments assume the same three engineers are available. The archive conversion needs specialists who only exist in one retiring team. The project manager must define resource requirements by work package, plan skills and availability against the schedule, and expose shortages while hiring or sequencing can still fix them.
:::

## Defining and planning project resources

### Resource definition translates scope into people and means

**Resource definition translates scope into people and means**: Resource planning starts by converting scope into concrete requirements: roles, skills, quantities, timing, and non human resources such as licences, environments, and equipment. Archive conversion becomes two media archivists for five months plus storage throughput per week, not a paragraph in a scope document. Each requirement traces to a work package, so shortages attach to deliverables rather than floating as general anxiety. Requirements also state proficiency levels. A transmission engineer who has commissioned two facilities differs from one who has shadowed a commissioning, and planning that ignores the distinction produces confident rosters that fail at the first fault. Definition quality determines whether procurement, hiring, and scheduling have anything real to work with.

Judge definition by whether every work package lists roles, skills, quantities, timing, and proficiency traced to scope.

### Availability is planned against the schedule, not wished

**Availability is planned against the schedule, not wished**: Planned resources meet the calendar in a resource plan that plots demand by week against supply by person and skill. The broadcaster plot shows the same three engineers demanded by studio fit out and transmission links in month four, an overallocation that sequencing resolves by moving non critical studio snagging two weeks later. Availability also accounts for leave, training, support duties, and the retiring archivists end date, facts that optimistic plans omit. Where demand exceeds supply, the plan records the chosen response: resequence, hire, contract, or descope, with the decision owner named. A resource plan that merely lists needs without confronting supply is a wish presented as a table.

Judge the plan by whether weekly demand is plotted against named supply, with overallocations resolved in writing.

### Skills and capacity include the people behind the names

**Skills and capacity include the people behind the names**: Resource plans fail when they count heads and ignore capability, context, and continuity. The archive team needs archivists who know the legacy metadata quirks, knowledge held by the retiring pair, so the plan pairs successors from month one rather than assuming generic capacity arrives productive. Capacity planning discounts new starters ramp up, subject matter experts splitting time across projects, and key person dependency where one individual gates a work package. The manager records a named deputy for each gated package. These adjustments look pessimistic beside a clean staffing spreadsheet, and they are exactly what separates plans that survive month three from plans that collapse into heroic overtime narratives.

Judge capacity realism by whether ramp up, part time allocation, and key person deputies are explicit.

### Early procurement of scarce resources protects the critical path

**Early procurement of scarce resources protects the critical path**: Some resources cannot be obtained quickly: specialist archivists, test environments, and transmission kits carry lead times counted in months. Planning identifies long lead items early and starts acquisition before the need date bites. The broadcaster contracts archive specialists in month one for a month five start, giving notice periods time to run. Early action also includes securing internal commitments in writing from department heads, because assumed availability evaporates when operational incidents compete. The resource plan therefore contains acquisition actions with owners and dates beside the demand chart, turning staffing from a recurring surprise into managed procurement with lead times honoured.

Judge early planning by whether long lead resources show acquisition actions starting before their need dates.


## Matching skills, capacity and equipment

Define and plan resources for the broadcaster playout migration across all three work streams.

1. Translate each work package into roles, skills, quantities, timing, proficiency, and equipment needs.
2. Plot weekly demand against named supply, including leave, support duties, and retirement dates.
3. Resolve overallocations by resequence, hire, contract, or descope decisions recorded with owners.
4. Discount capacity for ramp up and part time allocation, and name a deputy for every gated package.
5. Start acquisition actions for long lead specialists and equipment, with contract dates ahead of need dates.
6. Obtain written availability commitments from department heads for every named internal resource.

```text
resource plan (extract, month 4 peak)
studio fit out: 3 engineers demanded weeks 15 to 20
transmission links: same 3 engineers demanded weeks 15 to 20
resolution: studio snagging moved weeks 21 to 22, owner programme manager
archive: 2 specialists contracted month 1, start month 5, successors paired from month 1
deputy named: transmission commissioning, deputy starts month 2
```

The extract turns a hidden collision into a dated decision. Sequencing snagging later protects the transmission milestone, which carries the regulatory consequence. Contracting archivists four months ahead honours their notice and notice giving constraints, while pairing successors from month one transfers the retiring knowledge before it leaves. The named deputy ends the single point of failure that a headcount plan would have hidden.

| Resource risk | Plan signal | Action |
|---|---|---|
| Overallocation | Same names twice in peak weeks | Resequence one stream |
| Long lead skill | Need month 5, notice 3 months | Contract in month 1 |
| Key person gate | One commissioner named | Deputy from month 2 |

## Watch for these delivery traps

- **Scope without resource translation.** Paragraphs cannot be rostered, hired, or sequenced against a calendar.
- **Counting heads ignoring proficiency.** Confident rosters fail at the first real fault.
- **Assuming full availability.** Leave, support work, and retirements consume the capacity nobody plotted.
- **No deputy for gated work.** One absence stops a package the schedule treats as unstoppable.
- **Late acquisition.** Specialists ordered at need date arrive a notice period too late.

:::predict A project plan assumes 100% availability from two shared cloud security engineers who also carry production on-call duties. What happens by week three?
Severe schedule slippage and burnout. Model **realistic productive capacity** (accounting for BAU support, meetings, leave, and learning curves) and confirm commitments directly with functional managers before locking the baseline.
:::

:::warning Plan non-human resources alongside people
Missing test environments, GPU compute quotas, specialized hardware, or AI API licenses stall teams just as badly as missing staff. Track physical, digital, and vendor resources inside the same resource plan.
:::

### Factoring ramp-up and sustainability into plans

New team members and external specialists need onboarding time before reaching full productivity, and distributed or energy-intensive infrastructure (such as AI training clusters) carries real cost and sustainability trade-offs. Factor realistic ramp-up curves, holidays, and non-human lead times into baseline resource plans from the start.

### Approve the month-four resource plan from the collision evidence

The programme manager should resolve the weeks 15 through 20 collision before the baseline treats the same three engineers as available to studio fit-out and transmission links at once. The decision in the resource-plan extract is to move studio snagging into weeks 21 and 22, leaving the engineers on transmission commissioning because it carries the regulatory consequence. The programme manager owns that sequence decision and confirms with both department heads that the revised assignments are real commitments, not spreadsheet reservations. The studio lead owns the moved snagging dates; the transmission lead owns the commissioning readiness check and confirms the month-four demand has not changed.

The archive work has a different constraint. Two specialists were contracted in month one for a month-five start, and successors have paired with them from month one. The archive manager owns the weekly transfer log and verifies that each successor can complete a representative conversion task with the legacy metadata rules. The delivery manager tracks the specialists’ notice dates against the work package need date. If the successors cannot complete the task unaided before the specialists leave, the manager raises a residual knowledge risk and proposes a named extension or another approved mitigation rather than counting the role as covered.

The plan is accepted for the next schedule review only after the weekly demand chart shows no double-booking in weeks 15 through 22, the three engineers’ support and leave allocations are included, the archive specialists’ availability is confirmed, and a deputy is named for transmission commissioning. Evidence includes written functional-manager commitments, the resource histogram, the revised studio sequence, and the archive drill record. The manager reviews the plan weekly during the peak period and escalates any new incident or leave conflict while resequencing options remain. A list of names alone is not evidence that the resource is available at the required proficiency and date.

:::exam-lens What the July 2026 ECO tests
- Translate scope into traced requirements: role, skill, quantity, timing, proficiency.
- Plot demand against named supply by week and resolve overallocations in writing.
- Discount for ramp up and part allocation, and deputy every gated package.
- Start long lead acquisition early and secure written availability commitments.
:::
