---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: en
title: "Plan and manage finance: control spend and forecast"
summary: "Monitor financial variance, work with governance, and forecast final cost with earned value."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Eighteen months into the laboratory project, monthly reporting shows trouble. The work completed to date was planned to cost 100000 in this period, actually earned value of 85000, while 95000 was spent. The total budget at completion is 400000 for the measured scope. Ground risk materialised and equipment prices moved. The finance committee asks whether the project needs more money, who releases it, and whether current performance will recover or must be forecast honestly. The project manager must monitor variance through governance, manage reserves by their rules, and present a forecast the committee can act on.

## What you need to know

### Variance analysis separates cost, schedule, and scope effects

**Variance analysis separates cost, schedule, and scope effects**: Monitoring financial variations starts by decomposing variance into causes. Cost variance compares earned value with actual cost: 85000 earned minus 95000 spent gives negative 10000, meaning work accomplished cost more than it earned. Schedule variance compares earned with planned: 85000 minus 100000 gives negative 15000, meaning less work was accomplished than planned. The two variances tell different stories. Overspend with full accomplishment suggests price or efficiency problems. Underspend with low accomplishment suggests delay. Here both are negative, indicating ground problems slowed work while costing extra, a compound cause needing different responses for cost recovery and schedule recovery. Reporting one blended red number hides which lever to pull.

Judge variance analysis by whether cost and schedule variances are computed separately with causes named.

### Indices turn variance into comparable performance signals

**Indices turn variance into comparable performance signals**: Cost performance index divides earned value by actual cost: 85000 divided by 95000 equals 0.895, so each unit of spend earns about 0.89 of planned value. Schedule performance index divides earned by planned: 85000 divided by 100000 equals 0.850. Indices below one confirm the variance story in ratio form that travels well across periods and packages. Trend matters as much as level: three months of CPI near 0.89 establishes a pattern unlikely to self correct without intervention, which justifies forecasting on current efficiency rather than hoping for reversion. Governance receives indices with the variance causes, so the committee sees both performance level and the reasons behind it.

Judge index reporting by whether CPI and SPI are computed, trended, and explained with causes.

### Forecasting applies performance honestly to remaining work

**Forecasting applies performance honestly to remaining work**: Estimating final cost projects current efficiency onto remaining work. Estimate at completion using the cost index is budget at completion divided by CPI: 400000 divided by (85000/95000) is approximately 447059. Estimate to complete is that forecast minus spend to date: 447059 minus 95000 is about 352059. Variance at completion is 400000 minus 447059, about negative 47059, the forecast overrun at current efficiency. The forecast states its assumption plainly: future work proceeds at the demonstrated cost efficiency. If the committee believes ground risk is now exhausted, it can request a blended forecast, but the efficiency based figure remains the honest baseline for decision.

Judge forecasting by whether EAC, ETC, and VAC are computed with the efficiency assumption stated.

### Reserves and governance turn forecasts into decisions

**Reserves and governance turn forecasts into decisions**: Monitored through governance, the forecast triggers reserve decisions by rule. Priced ground risk draws on contingency held for exactly that purpose, released by the project board with the variance record attached. The remaining forecast overrun beyond contingency is a management reserve question for the finance committee, or a descope and refinance decision. The project manager presents indices, forecast, reserve balances, and options together: fund the overrun, descope equipment, or resequence to recover efficiency. Financial control ends in a governed decision, not in a red chart circulated without consequence. That closure is what separates managing finance from reporting it.

Judge closure by whether reserve releases and funding decisions are recorded against the forecast that prompted them.

Verification needs a fresh observation, not a memory of the action just taken. Reopen the record for the finance committee pack with earned value forecast and compare the before value, the decision made, and the after value in the same fields. Check persistence as well as the immediate result: an agreement stored in the wrong place, a revised date that never reached the shared schedule, or a stakeholder note filed under the wrong group will pass a quick glance and fail at the next review. Look sideways at neighbours too. If a plan changed, confirm the related register, backlog, or communication list still points at the current version. Record the exact source consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to reconstruct the reasoning. That habit turns a plausible answer into evidence, and evidence is what scenario options reward when two choices sound helpful but only one matches the stated goal, constraint, and moment in the project life cycle.

## How it works in practice

Present the laboratory variance, indices, forecast, and reserve decision to the finance committee.

1. Compute cost and schedule variance separately for the period and name the compound causes.
2. Calculate CPI and SPI, trend them over three months, and attach causes to the committee pack.
3. Forecast EAC, ETC, and VAC on current efficiency, stating the assumption in the paper.
4. Present contingency and management reserve balances with release rules beside the forecast.
5. Offer governed options: release reserves, descope, resequence for efficiency, or refinance, each costed.
6. Record the committee decision and update the baseline and tracking plan accordingly.

```text
finance committee pack (extract, month 18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
decision requested: release contingency for ground risk, committee decision on residual
```

The pack gives the committee arithmetic it can audit in minutes. Separate variances show ground problems both slowing and costing, which points at remediation rather than generic exhortation. The forecast at demonstrated efficiency stays honest while still allowing the committee to weigh whether remaining risk justifies a blended assumption. Reserve balances beside the forecast turn the decision into governance: contingency for the priced risk that happened, committee judgement for the rest.

| Signal | Value | Meaning |
|---|---|---|
| Cost variance | -10000 | Earned less than spent |
| CPI | 0.895 | Under 1, inefficient cost |
| Forecast overrun | About 47059 | VAC at current efficiency |

## Common pitfalls

- **One blended red number.** Undifferentiated variance hides whether to fix cost, schedule, or both.
- **Averaging away trends.** A single month index without trend invites hope based forecasting.
- **Forecast at planned efficiency.** Assuming instant recovery understates overrun until reserves are gone.
- **Reserves spent informally.** Releases without governance records destroy the reserve logic.
- **Reporting without decision.** Red charts circulated with no options waste the committee meeting.

## Exam focus

- Decompose variance into cost and schedule effects with causes.
- Compute and trend CPI and SPI with explanations for governance.
- Forecast EAC, ETC, and VAC on stated efficiency assumptions.
- Route reserve releases and funding choices through governance with records.

## Summary

- Variance analysis separates cost, schedule, and scope effects: keep the named owner, the current evidence, and the next review point together in one record.
- Indices turn variance into comparable performance signals: keep the named owner, the current evidence, and the next review point together in one record.
- Forecasting applies performance honestly to remaining work: keep the named owner, the current evidence, and the next review point together in one record.
- Reserves and governance turn forecasts into decisions: keep the named owner, the current evidence, and the next review point together in one record.
- Work the finance committee pack with earned value forecast in a fixed order: observe, decide with the right people, record, then verify with a fresh read.
- Choose the option that protects the project objective and the people who must use the result, not the option that merely looks active.
