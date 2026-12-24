---
id: pmp-l-prc-9
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-9]
lang: en
title: "Evaluate project status: metrics and artifacts"
summary: "Evaluate status with tailored metrics and artifacts, reconciled into one trustworthy picture."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["Business Environment 26%", "180 questions", "4 hours"]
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
A transport ministry runs a national ticketing rollout across forty stations. The steering pack shows green status, yet station managers report ticket gates arriving without power connections, training unfinished at eleven stations, and a supplier invoice pattern suggesting hardware delivered twice. Each artifact tells a partial truth. The programme manager must evaluate status properly: define metrics, ensure artifacts are created, reviewed, updated, and accessible, reconcile conflicting signals, and communicate a status the board can act on instead of a colour assembled from optimism.
:::

## Evaluating project status from artifacts

### Status evaluation needs metrics defined for decisions

**Status evaluation needs metrics defined for decisions**: Evaluating project status starts by defining what will be measured and why, per decision the governance makes. The ticketing programme tracks installation completion per station, power readiness, training completion, defect counts by severity, and spend against baseline. Each metric carries a definition, source artifact, owner, and threshold that triggers escalation. Metric definition prevents the green washing pattern where each workstream reports its favourite measure. Thresholds matter as much as definitions: training below ninety percent at a station pauses its gate activation automatically, a rule agreed before anyone needed to defend themselves. Status then becomes evaluation against agreed measures rather than narrative competition between teams.

Judge metrics by whether definition, source, owner, and escalation threshold are recorded per measure.

### Artifacts must be created, reviewed, updated, and accessible

**Artifacts must be created, reviewed, updated, and accessible**: Project artifacts are the evidence base of status: schedules, logs, registers, test results, and reports. Evaluating status includes checking artifact health on four tests. Created: does the artifact exist for the claimed work. Reviewed: has a second pair of eyes challenged it. Updated: does it reflect the current week rather than last month. Accessible: can decision makers and auditors find the current version without asking the author. The ticketing programme finds the training tracker three weeks stale and the power readiness survey missing for six stations, gaps that explain the steering surprise. Artifact tailoring matters too: a forty station rollout needs different artifacts than a five person study, and excess artifacts nobody maintains are worse than a lean set kept current.

Judge artifacts by creation, review, currency, and accessibility tested independently of their content claims.

### Reconciliation turns conflicting artifacts into one picture

**Reconciliation turns conflicting artifacts into one picture**: Reconciliation compares artifacts against each other and against reality checks. Supplier delivery notes claim forty gate sets delivered. Invoice pattern suggests duplicates. Site surveys show thirty four installed. Reconciling these three sources locates six sets in a depot awaiting power, a fact none of the artifacts stated alone. The manager institutes a monthly reconciliation across schedule, finance, and delivery artifacts, logging discrepancies with owners and resolution dates. Reconciliation also applies to metrics: spend earned value against physical completion checks for phantom progress. One reconciled status picture, with discrepancies listed openly, is what governance actually needs. Polished agreement between artifacts is suspect until reconciliation proves it earned.

Judge reconciliation by whether cross artifact discrepancies are logged with owners and cleared on dates.

### Communication and artifact review keep status trustworthy

**Communication and artifact review keep status trustworthy**: Communicating status means presenting the reconciled picture with variance, causes, and decisions required, in the format governance uses. The ministry pack leads with three red stations, the training threshold breach, and the depot hardware finding, each tied to its reconciling artifacts. The manager also reviews artifact management effectiveness itself: which artifacts decision makers actually use, which are maintained for form only, and which are missing entirely. Retiring unused artifacts and adding missing ones keeps the system lean and honest. Trustworthy status is a maintained system, not a monthly writing exercise, and its maintenance cost is repaid the first time a surprise is prevented.

Judge communication by whether the pack surfaces reconciled discrepancies and decisions before the colour summary.


## Separating progress facts from optimism

Evaluate ticketing rollout status across forty stations and reconcile the conflicting artifacts before the steering meeting.

1. Define the status metric set with definitions, sources, owners, and escalation thresholds.
2. Audit artifacts against creation, review, currency, and accessibility, and repair gaps found.
3. Reconcile schedule, finance, delivery, and training artifacts station by station and log discrepancies.
4. Verify physical completion against spend claims for a sample of stations.
5. Build the steering pack from the reconciled picture, leading with breaches and decisions required.
6. Review which artifacts earn their maintenance and retire or add accordingly.

```text
reconciliation extract (station group north)
delivery notes: 40 gate sets, invoices suggest duplicate charge on 3
site survey: 34 installed, 6 in depot awaiting power connections
training: tracker 3 weeks stale, 11 stations under 90 percent threshold
status decision: 3 stations red, activation paused, duplicate invoice disputed
artifact fixes: weekly tracker update owner named, power surveys for 6 stations
```

The reconciliation explains the green pack failure in one view. Hardware exists but sits unpowered, training evidence is stale exactly where risk concentrates, and finance artifacts catch a duplicate the delivery notes hide. Each discrepancy carries an owner and a status consequence, especially the activation pause tied to the agreed training threshold. The board receives decisions instead of colour, which is the point of evaluating status at all.

| Artifact | Claim | Reconciled truth |
|---|---|---|
| Delivery notes | 40 delivered | 34 installed, 6 awaiting power |
| Training tracker | Complete | Stale, 11 stations under threshold |
| Invoices | Per delivery | 3 duplicate charges disputed |

## Practical pitfalls in delivery

- **Status by narrative.** Workstream colours assembled from optimism hide station level reality.
- **Artifacts created once.** Stale trackers steering decisions produce confident wrongness.
- **Single source trust.** Delivery notes, invoices, and surveys must reconcile before status is believed.
- **Metrics without thresholds.** Measures that trigger nothing become meeting decoration.
- **Artifact bloat.** Unmaintained excess hides the few artifacts that matter inside filing noise.

:::predict A technical lead marks a task "90% complete" for three consecutive weekly reports. What objective check cuts through subjective status reporting?
Tie progress reporting to **verifiable completion criteria** (working demo, passing test suite, signed peer review, or binary 0/100 / 50/50 milestone rules) rather than gut-feel percentages.
:::

:::warning Flag trends early, not only single snapshots
One week of minor variance may be noise; three consecutive weeks of declining `SPI` or growing defect backlog signal a systemic trend requiring root-cause analysis and proactive corrective action.
:::

### Using visual radiators for shared status clarity

Shared dashboards, Kanban boards, burnup charts, and concise milestone trackers let stakeholders inspect verified progress continuously rather than waiting for weekly status decks. Keeping one transparent source of truth cuts reporting overhead and focuses meetings directly on decisions and blockers.

### Quick check across predictive, agile, and hybrid settings

### Close the steering report with station-level evidence

The programme manager owns the reconciled status pack. Station managers own the physical installation and power-readiness evidence; the training lead owns the current attendance tracker; finance owns invoice matching; and the supplier must respond to the three suspected duplicate charges. Before the next steering review, the manager reconciles each station’s delivery note, site survey, training record, and invoice reference. The current extract shows 40 gate sets reported, 34 installed, six awaiting power, a training tracker three weeks stale, 11 stations below the agreed 90 percent threshold, and three stations red. Keep those measures separate unless a station-level crosswalk proves overlap. Do not total them as distinct affected stations from the aggregate report alone.

The pack is accepted only when the weekly tracker has a named updater and date, surveys exist for the six power-dependent installations, training status is refreshed for all 40 stations, and finance has either verified or formally disputed each duplicate charge. The activation owner pauses the three red stations as recorded, and reports any changed count only after reconciliation. Each metric retains its definition, source, owner, refresh date, and escalation threshold. The programme manager presents breaches and decisions first, then the overall colour. The board can then decide on activation, supplier payment, or recovery with evidence that links the physical state to the schedule and spend. A sample review should show that each reported station status can be traced to current artifacts and that every discrepancy has an owner and due date before the next cycle.

:::exam-lens What the July 2026 ECO tests
- Define metrics by the governance decisions they serve, with thresholds.
- Test artifacts for creation, review, currency, and accessibility, tailored to project size.
- Reconcile artifacts against each other and physical reality, logging discrepancies with owners.
- Communicate reconciled status with breaches and decisions first, colours second.
:::
