---
id: pmp-l-bus-4
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-bus-4]
lang: en
title: "Remove impediments and manage issues"
summary: "Evaluate, prioritise, and remove impediments, and resolve issues when risks materialise."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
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
A hospital laboratory automation project runs daily standups where the same blockers repeat. Test environment access takes nine days per request. A critical analyser interface specification is owned by a vendor who answers monthly. Two risks from the register have quietly become issues: the single integration engineer is on extended leave, and the sterile consumables supplier missed two deliveries. The team works harder each week and ships less. The project manager must evaluate impediment impact, prioritise ruthlessly, apply interventions matched to each blocker, and treat materialised risks as issues with owners and resolution paths.
:::

## Removing impediments and managing issues

### Impediments are evaluated by impact on flow

**Impediments are evaluated by impact on flow**: Evaluating impediments means measuring how each blocker affects delivery flow, milestone risk, and team waiting time, not merely listing frustrations. Nine day environment access delays every test cycle, so its impact multiplies across the plan. The vendor specification delay gates one interface while other work proceeds around it. Extended leave of the sole integration engineer stops a whole workstream, the highest impact despite low visibility in standup chatter. Impact evaluation ranks blockers by delay cost and dependency breadth, which usually surprises teams: the politest recurring complaint is rarely the costliest. Quantified impact turns standup venting into a prioritisation input governance can fund and escalate against.

Judge evaluation by whether each impediment carries delay cost and dependency breadth against the plan.

### Prioritisation focuses intervention where flow stops

**Prioritisation focuses intervention where flow stops**: Prioritising impediments applies the same logic as prioritising work: highest flow impact first, with aging as a secondary signal. The project manager works the list in impact order, securing environment access reform before chasing the vendor specification, because test flow unblocks ten developers while the specification gates one interface with workaround available. Highlighting impediments to governance uses the same ranked evidence, replacing the loudest complaint with measured delay cost. Prioritisation also defines what waits. Lower impact impediments receive dated attention rather than instant heroics, and the team sees a deliberate order instead of whoever shouted last. Visible ranking builds trust that management attention follows evidence.

Judge prioritisation by whether intervention order follows measured flow impact, with waits stated openly.

### Intervention strategy matches the blocker type

**Intervention strategy matches the blocker type**: Determining and applying an intervention strategy means diagnosing each impediment: process delay, external dependency, resource absence, or decision vacuum, each accepting a different intervention. Environment access needs process redesign with pre approved standard environments, not escalation heroics per request. Vendor specification needs contractual leverage and a dated escalation through the account manager. Engineer leave needs cross training acceleration and planned cover, applied before leave started ideally, now as damage control with borrowed integration capacity. Reassessing continually closes the loop: interventions are checked weekly for effect, and strategies that fail get replaced rather than repeated. Intervention without reassessment becomes ritual process theatre around unchanged blockers.

Judge interventions by whether strategy matches blocker type and weekly reassessment replaces failures.

### Issues are risks that materialised and need resolution paths

**Issues are risks that materialised and need resolution paths**: Recognising when a risk becomes an issue means the uncertain event has happened and now requires resolution rather than monitoring. The consumables supplier missing deliveries is no longer a risk to discuss; it is an issue with stock consequences this week. The project manager converts it to the issue log with owner, impact, workaround decision, and stakeholder agreed resolution approach: split orders across two suppliers this month while qualifying a permanent second source. Collaborating with stakeholders on resolution matters because workarounds often need operations, procurement, and quality agreement. Issue closure requires evidence the impact ended, not merely that meetings occurred. The risk register then updates the materialised item to actual consequences learned, feeding future estimates.

Judge issue handling by whether materialised risks move to owned resolution paths with closure evidence.


## Driving active problems to accountable closure

Clear the laboratory automation impediments and convert materialised risks into owned issues.

1. Measure each standup blocker by delay cost and dependency breadth against the milestone plan.
2. Rank impediments by flow impact and publish the order with dated attention for lower items.
3. Apply typed interventions: environment process redesign, vendor escalation, integration cover.
4. Reassess intervention effect weekly and replace strategies that fail to restore flow.
5. Convert the consumables and engineer leave risks to issues with owners, workarounds, and stakeholder agreement.
6. Close issues only on evidence the impact ended, and update the risk register with actual consequences.

```text
impediment and issue board (extract)
P1 environment access 9 days: standard environments pre approved, wait under 1 day
driver: vendor analyser spec, escalation via account manager, date day 10
P1 integration engineer leave: borrowed capacity 3 days weekly, cross training started
issue I-07 consumables: split order placed, second supplier qualifying
issue I-08 engineer absence: workstream replanned around cover roster
weekly reassessment: flow impact ranked, 2 interventions replaced
```

The board shows management by flow impact rather than complaint volume. Environment reform attacks the multiplier blocker with process change, ending per request heroics. The vendor item escalates through commercial leverage with a date, matching its dependency type. Materialised risks become issues with workarounds agreed by the stakeholders who must live with them, and closure waits for evidence. Weekly reassessment keeps failed interventions from becoming permanent rituals.

| Blocker | Type | Intervention |
|---|---|---|
| Environment access | Process delay | Pre approved standard environments |
| Vendor specification | External dependency | Contractual escalation dated |
| Supplier deliveries missed | Materialised risk issue | Split order, qualify second source |

## Where project plans break down

- **Standup repetition without ranking.** The same blockers recited weekly while flow impact goes unmeasured.
- **Loudest first prioritisation.** Complaint volume starves the multiplier blockers that actually stop delivery.
- **One intervention style.** Escalation heroics cannot fix process design or absent people.
- **Risks watched after materialising.** Occurred events need resolution paths, not monitoring language.
- **Closure by meeting held.** Issues close on evidence of ended impact, not attendance.

:::predict An agile team flags the same environment-provisioning delay as an impediment in four consecutive daily standups, yet no owner has acted. What should the project manager do?
Convert the recurring impediment into a tracked issue with one accountable owner, a target resolution date, and an explicit escalation trigger if unresolved before the next sprint commitment.
:::

:::warning Separate active issues from potential risks
A risk is an uncertain event that might happen; an issue is an active problem occurring right now. Keep risks inside the risk register with response plans and triggers, and move realized threats into the issue log with immediate corrective ownership.
:::

### Escalating persistent impediments cleanly

When a blocker exceeds the project team's authority (such as cross-department security sign-off or shared lab access), link the issue entry directly to the affected milestone or sprint goal so sponsors see concrete delivery impact. Keep one accountable owner named on every active issue, confirm the next review date, and verify the fix actually removed the bottleneck before moving the item to closed.


:::exam-lens What the July 2026 ECO tests
- Evaluate impediments by flow impact and dependency breadth.
- Prioritise intervention by measured delay cost, with waits stated openly.
- Match intervention strategy to blocker type and reassess weekly.
- Move materialised risks into owned issue resolution with closure evidence.
:::


### Review the laboratory board at the next weekly checkpoint

The team’s first measure is elapsed waiting time, not the number of complaints. Environment access has taken nine days per request. The proposed pre-approved standard environment reduces the target wait to under one day; the owner must compare timestamps for the next requests to confirm whether the change worked. The analyser specification remains with the vendor. The account manager owns the escalation, with a response date on day 10. Until the document arrives, the interface team records what work can proceed and what is blocked. No schedule recovery is claimed until the dependency is resolved and the plan is recalculated.

Two events have materialized. The integration engineer’s extended leave is now issue I-08, with the workstream replanned around a cover roster. Borrowed capacity is three days each week and cross-training has started. The project lead tracks which integration tasks the cover can complete and the handover gaps that remain. The consumables supplier has missed two deliveries, so I-07 records stock on hand, the next required delivery date, quality approval for split orders, and the procurement owner. A second supplier is being qualified, but qualification is not counted as supply until quality and procurement accept it.

At the weekly review, the PM compares actual wait days, blocked work items, milestone forecast, and owner actions with the previous review. If standard environments still take more than the target, the process owner investigates the queue rather than repeating the same request-by-request workaround. If the vendor misses day 10, the account manager uses the contract’s confirmed escalation route. If stock cannot cover the next work period, procurement and quality decide whether the split order is acceptable. The issue stays open until the impact is contained and evidence supports closure.

These case figures and dates are illustrative. No contractual remedy or supplier qualification rule is assumed. PMI’s public [PMP exam page](https://www.pmi.org/certifications/project-management-pmp) is the blueprint reference, not a source for the local operational thresholds.
