---
id: pmp-l-bus-3
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-bus-3]
lang: en
title: "Manage and control changes: process and impact"
summary: "Execute the change control process with impact analysis on cost, schedule, scope, and risk."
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
A university library system migration is eighty percent complete when the examinations office requests a new reporting module for invigilated exam papers. The request arrives by email from a senior manager, the supplier helpfully starts scoping it, and the project team discovers two weeks later that the module needs historical timetable data the migration deliberately excluded. Nobody logged the request. Nobody assessed impact. The project manager must install change control: log every request, analyse impact across the baselines, decide through the proper authority, and make the email request travel the same governed route as every other change.
:::

## Integrated change control and impact analysis

### Change control starts with a log nobody bypasses

**Change control starts with a log nobody bypasses**: Managing changes begins by logging every proposed change on arrival, whoever proposes it and however senior. The exam module request becomes change record one with requester, date, description, and reason, ending the helpful side channel where supplier scoping consumed budget before governance saw the request. Logging is not bureaucracy: it creates the single queue from which impact analysis, decisions, and communications flow. Requests below defined thresholds may travel a fast track, but fast track still means logged and decided. Staff are trained that helpful early work on unlogged changes is waste, because unmeasured scope feels free only until the invoice and the delay arrive together.

Judge control by whether every request, including senior email requests, enters one log on arrival day.

### Impact analysis covers every baseline the change touches

**Impact analysis covers every baseline the change touches**: Before approval, check scope, schedule, cost, resources, quality, risk, contracts, and benefits. The full exam module request would add historical timetable integration. The estimate is three weeks and $42,000. It would also divert the data analyst from migration testing and introduce data quality risk. Check the effect of this request alongside earlier changes to the same milestone. Compare implementing the full request, deferring it to phase two, implementing reduced scope, and rejecting it. Show what each option would displace so the decision maker can see which work competes for the same resources.

Judge analysis by whether all baselines, cumulative drift, and displaced work are stated with options.

### Decision rights match change size and consequence

**Decision rights match change size and consequence**: Change authority is tiered. The project manager decides changes inside tolerance bands for cost, schedule, and scope. A change control board decides baseline affecting changes in the weekly cycle. The sponsor decides changes altering benefits, funding, or contractual commitments. The exam module crosses into supplier contract variation territory, so it goes to the change board with sponsor visibility on the timetable data commitment. Tiering keeps small adaptations fast while protecting baselines from enthusiasm. Decision records state approver, conditions, and required baseline updates, so approval is an auditable act rather than a corridor assent later remembered differently by each party.

Judge tiering by whether authority follows cost, schedule, and commitment consequence with records per decision.

### Update the baselines after the relevant approvals

Record the board’s reduced scope and its conditions in the change log. Procurement prepares the proposed contract variation, the scheduler models the revised milestones, and finance checks the new estimate and who can approve a reserve release. The board’s scope decision alone does not release the $42,000 estimate or authorize a supplier to start work. Give the examinations office the decision and the next review date. Confirm the delivery date once the schedule and funding approvals are recorded.

Judge implementation by whether every baseline artefact reflects the approved change within one cycle.


## Evaluating scope, schedule, cost and risk together

Install change control for the library migration and process the exam reporting module request through it.

1. Log the email request immediately as a numbered change with requester, reason, and date.
2. Analyse impact across scope, schedule, cost, resources, quality, risk, contract, and cumulative drift.
3. Present options to the change board: now, deferred, reduced slice, or reject, each priced.
4. Record the board decision with approver, conditions, and baseline updates required.
5. Update contract, schedule, budget, and documents from the decision record within one cycle.
6. Communicate the decided outcome and delivery date to the requester and affected teams.

```text
change record CR-014 (extract)
request: exam invigilation reporting module, examinations office, week 28
full request estimate: +3 weeks, $42,000, analyst diverted from testing, timetable data risk
cumulative: 9th change this phase, milestone float now 4 days
decision: change board approves reduced scope; sponsor authority for the data commitment to be checked
reduced-scope forecast: +1 week for analysis, revised supplier estimate pending
authorization pending: proposed contract variation 7, revised schedule and funding decision
reserve release: none recorded
```

The record links the request to its effect on analyst capacity and the timetable-data risk. Reviewing the accumulated changes makes the four days of remaining float visible before work is authorized. Procurement, the scheduler, and finance must reconcile the scope, schedule, and authorized budget before issuing a work order.

| Impact area | Assessment | Option effect |
|---|---|---|
| Schedule | Plus 3 weeks for the full request, with 4 days of float remaining | Reduced slice estimated at plus 1 week, subject to schedule review |
| Cost | $42,000 estimated for the full request | Revised estimate and reserve authorization pending |
| Risk | Historical data quality | Sample validation first |

## Common missteps to avoid

- **Senior bypass.** Email requests from authority figures skipping the log teach everyone control is optional.
- **Helpful unlogged scoping.** Supplier effort before approval spends money on ungoverned scope.
- **Impact on cost only.** Schedule, resource, quality, and risk effects surface later as surprises.
- **Ignoring cumulative drift.** Several small approvals can consume the same milestone float.
- **Approval without baseline updates.** Documents telling old stories guarantee delivery disputes.

```oca-walkthrough
{
  "id": "pmp-l-bus-3-change-control",
  "mode": "flow",
  "platform": "PMI Integrated Change Control",
  "title": "Integrated Change Control workflow",
  "caption": "Evaluating every proposed change holistically before updating baselines or executing work.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "req",
      "label": "Log Request",
      "sub": "Change register"
    },
    {
      "id": "imp",
      "label": "Impact Analysis",
      "sub": "Scope, cost, time, risk"
    },
    {
      "id": "ccb",
      "label": "CCB Decision",
      "sub": "Approve / Defer / Reject"
    },
    {
      "id": "upd",
      "label": "Update & Notify",
      "sub": "Baselines & team"
    }
  ],
  "steps": [
    {
      "label": "1. Capture Formally",
      "note": "Log every change request with business rationale and requester details.",
      "activeNodes": [
        "req"
      ]
    },
    {
      "label": "2. Assess Full Impact",
      "note": "Evaluate scope, schedule, budget, quality, sustainability, compliance, and risk effects together.",
      "activeNodes": [
        "imp"
      ]
    },
    {
      "label": "3. Decide via Governance",
      "note": "Route to the authorized decision maker or Change Control Board (CCB) per thresholds.",
      "activeNodes": [
        "ccb"
      ]
    },
    {
      "label": "4. Sync Baselines",
      "note": "Update affected plans, logs, and schedules, and communicate clearly to all impacted stakeholders.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict A stakeholder submits an urgent feature request mid-execution claiming "it costs nothing extra." What must integrated change control still check?
Check hidden impacts across testing effort, security reviews, documentation, regulatory compliance, sustainability targets, vendor contracts, and critical-path dependencies. Zero coding hours rarely means zero total project impact.
:::

:::warning Distinguish change control across predictive and adaptive teams
Predictive projects route changes to baselined plans through a formal Change Control Board (CCB). Adaptive teams re-prioritize the product backlog continuously inside agreed budget and timeboxes, yet still escalate changes affecting fixed contracts, compliance gates, or overall business case outcomes.
:::

### Evaluating non-obvious change impacts

Seasoned project managers look past direct labor hours when sizing a change request. Ask five quick questions before presenting the impact summary: does this touch a critical-path task, alter a fixed vendor contract, introduce new regulatory or AI-bias exposure, change environmental or energy consumption targets, or require retraining end users? Documenting all five impacts ensures the Change Control Board makes a genuinely informed decision.


:::exam-lens What the July 2026 ECO tests
- Log every change on arrival in one queue, regardless of requester seniority.
- Analyse impact across all baselines plus cumulative drift, with priced options.
- Tier decision rights by consequence and record approvers and conditions.
- Implement approved changes into every affected baseline within one cycle.
:::


### Decide CR-014 without allowing the full request to enter delivery

At week 28, the examinations office’s email becomes CR-014, the ninth change request of this phase. The full module is estimated at three weeks and $42,000, requires historical timetable data, and diverts an analyst from migration testing. The milestone has four days of float remaining. The board may approve, defer, request a smaller slice, or reject. Here it approves reduced scope. The decision record specifies included and excluded report fields and the acceptance owner. It records a delivery commitment only after the remaining approvals. The figures describe this case.

Before a supplier starts chargeable scoping, procurement receives the decision and checks the existing contract’s authorization process. The project manager updates the change log with the board’s conditions and checks whether the sponsor must separately authorize the timetable-data commitment. The schedule analyst models the reduced slice against the four-day float, and the finance owner confirms the actual cost and reserve authority. Because the source case does not state the reduced-slice price, the board must not represent the full $42,000 estimate as the approved release without a revised estimate. The amount stays unapproved until that estimate and funding authority are recorded.

The reconciliation check compares the approved scope statement, supplier work order, schedule version, forecast, and requester notification. Each must reference CR-014 and the same approved slice. If the supplier quote still describes the full module, implementation stops while the discrepancy is resolved. At the next weekly review, the project manager checks actual analyst allocation and remaining milestone float against the forecast. A changed date or scope goes back through the agreed authority rather than being silently absorbed.

PMI’s public [governance practice guide page](https://www.pmi.org/standards/governance) provides context for decision frameworks. The case’s board, reserve, dates, and delegation rules are illustrative project assumptions.
