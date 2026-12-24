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
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
Eighteen months into the laboratory project, monthly reporting shows trouble. The work completed to date was planned to cost 100000 in this period, actually earned value of 85000, while 95000 was spent. The total budget at completion is 400000 for the measured scope. Ground risk materialised and equipment prices moved. The finance committee asks whether the project needs more money, who releases it, and whether current performance will recover or must be forecast honestly. The project manager must monitor variance through governance, manage reserves by their rules, and present a forecast the committee can act on.
:::

## Controlling spend and forecasting completion

### Variance analysis separates cost, schedule, and scope effects

**Variance analysis separates cost, schedule, and scope effects**: Monitoring financial variations starts by decomposing variance into causes. Cost variance compares earned value with actual cost: 85000 earned minus 95000 spent gives negative 10000, meaning work accomplished cost more than it earned. Schedule variance compares earned with planned: 85000 minus 100000 gives negative 15000, meaning less work was accomplished than planned. The two variances tell different stories. Overspend with full accomplishment suggests price or efficiency problems. Underspend with low accomplishment suggests delay. Here both are negative, indicating ground problems slowed work while costing extra, a compound cause needing different responses for cost recovery and schedule recovery. Reporting one blended red number hides which lever to pull.

Judge variance analysis by whether cost and schedule variances are computed separately with causes named.

### Indices turn variance into comparable performance signals

**Indices turn variance into comparable performance signals**: Cost performance index divides earned value by actual cost: 85000 divided by 95000 equals 0.895, so each unit of spend earns about 0.89 of planned value. Schedule performance index divides earned by planned: 85000 divided by 100000 equals 0.850. Indices below one confirm the variance story in ratio form that travels well across periods and packages. Trend matters as much as level: three months of CPI near 0.89 establishes a pattern unlikely to self correct without intervention, which justifies forecasting on current efficiency rather than hoping for reversion. Governance receives indices with the variance causes, so the committee sees both performance level and the reasons behind it.

Judge index reporting by whether CPI and SPI are computed, trended, and explained with causes.

### Forecasting applies performance honestly to remaining work

**Forecasting applies performance honestly to remaining work**: Estimating final cost projects current efficiency onto remaining work. Estimate at completion using the cost index is budget at completion divided by CPI: 400000 divided by (85000/95000) is approximately 447059. Estimate to complete is that forecast minus spend to date: 447059 minus 95000 is about 352059. Variance at completion is 400000 minus 447059, about negative 47059, the forecast overrun at current efficiency. The forecast states its assumption plainly: future work proceeds at the demonstrated cost efficiency. If the ground risk has ended and remaining work has a different cost profile, build a documented bottom-up estimate to complete (ETC) and calculate EAC as actual cost plus that ETC. For this case, divide BAC by CPI for an EAC of about $447,059. Subtract AC from EAC for an ETC of about $352,059. That performance-based scenario assumes future work continues at the observed CPI. A bottom-up alternative must price accepted remaining scope, open purchase orders, escalation, testing, and closeout. Compare the methods and explain why one better represents remaining work. Any baseline change still needs approval through change control.

Judge forecasting by whether EAC, ETC, and VAC are computed with the efficiency assumption stated.

### Reserves and governance turn forecasts into decisions

**Reserves and governance turn forecasts into decisions**: Monitored through governance, the forecast triggers reserve decisions by rule. Priced ground risk draws on contingency held for exactly that purpose, released by the project board with the variance record attached. The remaining forecast overrun beyond contingency is a management reserve question for the finance committee, or a descope and refinance decision. The project manager presents indices, forecast, reserve balances, and options together: fund the overrun, descope equipment, or resequence to recover efficiency. Financial control ends in a governed decision, not in a red chart circulated without consequence. That closure is what separates managing finance from reporting it.

Judge closure by whether reserve releases and funding decisions are recorded against the forecast that prompted them.


## Interpreting variance with earned value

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

## Common missteps to avoid

- **One blended red number.** Undifferentiated variance hides whether to fix cost, schedule, or both.
- **Averaging away trends.** A single month index without trend invites hope based forecasting.
- **Forecast at planned efficiency.** Assuming instant recovery understates overrun until reserves are gone.
- **Reserves spent informally.** Releases without governance records destroy the reserve logic.
- **Reporting without decision.** Red charts circulated with no options waste the committee meeting.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Earned value tracking and cost forecasting loop",
  "caption": "Comparing planned, earned, and actual performance to forecast total project cost.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Cost Baseline",
      "sub": "PV & BAC"
    },
    {
      "id": "ev",
      "label": "Measure Work",
      "sub": "EV vs AC"
    },
    {
      "id": "var",
      "label": "Variance Ratios",
      "sub": "CPI & SPI"
    },
    {
      "id": "fc",
      "label": "Forecast & Act",
      "sub": "EAC, VAC & changes"
    }
  ],
  "steps": [
    {
      "label": "1. Baseline Budget",
      "note": "Track time-phased Planned Value (PV) summing to Budget at Completion (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Capture Actuals",
      "note": "Compare Earned Value (EV of completed work) against Actual Cost (AC) paid.",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Analyze Indexes",
      "note": "CPI = EV/AC (< 1 means over budget); SPI = EV/PV (< 1 means behind schedule).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Re-forecast",
      "note": "Calculate Estimate at Completion (EAC) and raise corrective actions before reserves deplete.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict At mid-project, `EV = $400k`, `AC = $500k`, and `PV = $400k`. What do `CPI` and `SPI` indicate?
`CPI = EV / AC = 0.80` (over budget: earning \$0.80 of value per \$1.00 spent) and `SPI = EV / PV = 1.00` (on schedule). Focus corrective action on cost efficiency and re-forecast **EAC** immediately.
:::

:::warning Do not assume early cost overruns fix themselves
A low cumulative CPI is a warning signal, not a universal rule about when performance will recover. PMI library articles discuss historical observations about cumulative CPI stabilization, but they do not prove this laboratory will follow that pattern. Compare several consistent status periods, verify the cost cutoff, and inspect remaining work before choosing a forecast. A one-time excavation invoice can depress one period; repeated labor inefficiency across comparable work packages supports a different conclusion.
:::

### Pairing earned value with operational reality

Quantitative metrics like `CPI`, `SPI`, and `EAC` flag variances quickly, yet numbers alone never explain root cause. Pair variance trends directly with team insights, supplier status, and scope logs before selecting corrective actions so interventions fix real bottlenecks rather than masking symptoms.

When evaluating scenario options, first identify whether the team operates in a predictive, adaptive, or hybrid environment and which governance threshold applies. Next, compare each candidate action against documented baselines, stakeholder agreements, and verified performance evidence so you pick the proactive, ethical step that protects value rather than patching symptoms temporarily. Document the resulting decision, accountable owner, and follow-up review date inside the appropriate project artifact.

:::exam-lens What the July 2026 ECO tests
- Decompose variance into cost and schedule effects with causes.
- Compute and trend CPI and SPI with explanations for governance.
- Forecast EAC, ETC, and VAC on stated efficiency assumptions.
- Route reserve releases and funding choices through governance with records.
:::


## Source notes

PMI’s current [earned value overview](https://www.pmi.org/blog/earned-value-management) defines the common measures and presents EAC as a current-efficiency projection. PMI’s [earned value practice article](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) discusses progress measurement, forecast assumptions, and historical CPI observations. Treat historical observations as context for investigation, not a guarantee about this project.
