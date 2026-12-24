---
id: pmp-l-prc-3b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-3]
lang: en
title: "Help ensure value based delivery: measure and verify"
summary: "Verify benefits measurement is in place, evaluate delivery options, and examine business value throughout."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-24
    expect: ["Estimate at Completion"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
Six months into the charity platform rebuild, fraud losses have fallen and checkout conversion rose from 41 to 48 percent. The board now asks harder questions. Did the redesign work cause the conversion gain, or did the autumn appeal traffic mixture change? Is recurring giving actually growing against the value case, or are one off donors switching labels? The product lead must show a measurement system that tracks benefits honestly, evaluate delivery options against realised value, and examine business value continuously so the board funds the next phase on evidence rather than momentum.
:::

## Measuring and verifying delivered value

### A measurement system is agreed before results arrive

**A measurement system is agreed before results arrive**: Verifying value delivery requires a measurement system defined with stakeholders before outcomes are judged. The charity system fixes baselines from the pre rebuild period, defines each benefit measure, names its source, and sets review cadence with the board. Conversion baseline uses the same traffic definition before and after, preventing mixture changes from masquerading as improvement. Agreeing the system early also stops cherry picking, where each faction cites the metric that flatters its work. The system includes guardrail measures, such as complaint rates and staff reconciliation hours, so a conversion gain bought by confusing donors shows up as harm elsewhere instead of hiding in a single headline number.

Judge the system by whether baselines, definitions, sources, and guardrails were fixed before results were reviewed.

### Benefits are tracked against the original value case

**Benefits are tracked against the original value case**: Examining business value throughout the project means comparing realised benefits with the case that justified funding, component by component. Trust restoration tracks fraud loss rate against the incident baseline. Recurring giving tracks new monthly donors against the forecast that funded phase two. Tracking exposes label switching, where existing donors converted to monthly status inflate growth without new income. Variance from the value case triggers documented responses: investigate, adjust, or revise the case with sponsor approval. Value tracking is therefore a governance loop, not a reporting ritual, and its credibility depends on reporting misses with the same prominence as wins.

Judge tracking by whether variances from the value case carry causes and responses, wins and misses alike.

### Delivery options are evaluated on demonstrated value

**Delivery options are evaluated on demonstrated value**: Evaluating delivery options to demonstrate value means comparing ways of delivering the remaining scope against evidence of what worked. The charity compares continuing with the current vendor increments against bringing checkout optimisation in house, scoring each on demonstrated conversion impact, cost per point gained, and risk to the spring appeal. Demonstrated value disciplines the choice: the option with proven increments carries less forecast risk than the cheaper unproven option. Evaluation also revisits sunk choices honestly, including the storytelling redesign now scheduled after blockers, whose value hypothesis must be tested with a measured pilot before full funding.

Judge option evaluation by whether scores rest on demonstrated results from this project, not vendor promises.

### Earned value adds cost and schedule discipline to benefits

**Earned value adds cost and schedule discipline to benefits**: Benefits tracking shows outcomes, while earned value shows delivery efficiency against the plan. Midway through phase two the charity records planned value 100000, earned value 85000, and actual cost 95000 for the work package set. Cost variance is earned minus actual, negative 10000. Schedule variance is earned minus planned, negative 15000. Cost performance index is 85000 divided by 95000, about 0.89, and schedule performance index is 85000 divided by 100000, 0.85. With a budget at completion of 400000, estimate at completion on cost trend is 400000 divided by 0.895, about 447059, forecasting roughly 47059 over budget unless efficiency improves. Presenting earned value beside benefit measures stops a project that delivers outcomes late and over cost from looking healthy on benefits alone.

Judge earned value reporting by whether variances, indices, and forecast are computed and explained, in money and time alike.


## Tracking benefits beyond output completion

Build the benefits measurement system for the charity platform and evaluate the phase two delivery options.

1. Fix baselines, definitions, sources, and guardrails for each benefit measure with the board before the review.
2. Track each value component against the original case and log variances with causes and responses.
3. Separate genuine recurring growth from label switching using donor cohort data.
4. Score the phase two delivery options on demonstrated value, cost per gain, and appeal risk.
5. Compute earned value for the work package set and present forecast with efficiency assumptions stated.
6. Pilot the storytelling redesign on one appeal segment and gate full funding on measured response.

```text
benefits and earned value review (extract)
conversion: 41 to 48 percent, same traffic definition, complaints flat
recurring: new monthly donors plus 640, label switching excluded by cohort check
earned value: PV 100000, EV 85000, AC 95000
CV -10000, SV -15000, CPI 0.89, SPI 0.85
EAC 447059 against BAC 400000, forecast overrun about 47059 at current efficiency
```

The review answers the board causation question honestly by holding definitions constant and checking cohorts. Label switching is excluded by data rather than by assertion, which protects the funding case. Earned value shows delivery efficiency trailing benefit success, so the board sees both truths: outcomes improving while cost and schedule efficiency need correction before phase two scale up.

| Measure | Baseline | Current |
|---|---|---|
| Checkout completion | 41 percent | 48 percent |
| New monthly donors | Forecast in case | Plus 640, cohorts checked |
| Cost performance index | 1.00 planned | 0.89 actual |

## Where project plans break down

- **Measuring after the fact.** Definitions chosen once results arrive invite cherry picking by every faction.
- **Headline metrics without guardrails.** Conversion bought by donor confusion hides harm outside the chart.
- **Reporting wins only.** A value case reviewed selectively loses credibility with the first miss.
- **Options scored on promises.** Vendor forecasts without demonstrated project results misprice the risk.
- **Benefits without efficiency.** Healthy outcomes delivered late and over cost still threaten funding.

:::predict A software platform launches on time and under budget, yet six months later customer churn stays unchanged. Did the project succeed on value delivery?
Output delivery succeeded, but **benefits realization** fell short. Track post-launch outcome KPIs (adoption, cycle time, energy savings, retention) inside the benefits realization plan and diagnose adoption or workflow barriers promptly.
:::

:::warning Outputs are not outcomes
Counting shipped features or closed story points proves activity, not business impact. Pair every major milestone with a measurable outcome indicator tied back to the original business case.
:::

### Transitioning benefit ownership cleanly

Because most financial and customer-adoption benefits materialize weeks or months after project closure, assign a named business **benefit owner** inside operations well before handover. Supply baseline measurements, tracking dashboards, and review dates so value verification continues smoothly after the project team disbands.

### Keep benefit ownership active after the project team leaves

For the charity’s phase-two gate, the product lead should report two truths together: checkout completion moved from 41 to 48 percent, a seven-percentage-point increase under the same traffic definition, while the work package set is behind plan and over cost. The board should not attribute that gain to the redesign until the product owner checks traffic mix and the cohort analysis. The fundraising lead owns the recurring-giving benefit and verifies that the reported 640 new monthly donors exclude one-time donors who simply changed labels. The finance lead owns the value-case comparison and the earned-value calculation. The benefit owner in operations receives the baseline definitions, dashboard, and review calendar before the project team disbands.

The earned-value arithmetic is: CV = EV − AC = $85,000 − $95,000 = −$10,000; SV = EV − PV = $85,000 − $100,000 = −$15,000. CPI = EV / AC = 85,000 / 95,000 = 0.8947, or about 0.89. SPI = EV / PV = 85,000 / 100,000 = 0.85. With BAC of $400,000 and the assumption that current cost efficiency continues, EAC = BAC / CPI = 400,000 / (85,000 / 95,000) = about $447,059, or roughly $47,059 above budget. These are forecasts based on the stated assumption, not a guaranteed final cost. The finance lead verifies the source values and explains any rounding before the board uses them.

At the next monthly review, acceptance requires the same conversion definition and traffic cohort, the recurring-donor cohort check, complaint and reconciliation guardrails, and an explanation of the cost and schedule variances. The sponsor decides whether to approve the next increment, change its scope, or request a recovery plan. The project manager records the decision, owner, and date; operations continues benefit tracking after closure. If the redesign is piloted on one appeal segment, full funding remains gated on measured donor response, not on completion of the visual work.

:::exam-lens What the July 2026 ECO tests
- Fix the measurement system with baselines and guardrails before judging results.
- Track benefits against the original value case, reporting misses with equal prominence.
- Evaluate delivery options on demonstrated value from this project.
- Pair benefit measures with earned value variances, indices, and forecast.
:::
