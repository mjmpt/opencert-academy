---
id: focp-l-3.2
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-3.2]
lang: en
title: "Forecasting spend the business has agreed to"
summary: "How a forecast becomes a documented expectation with named owners, which techniques a model can combine, and how accuracy, variance and drift are measured without pretending the future is knowable."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/forecasting/
    title: "Forecasting (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "forecasting defines a model of future spending for a particular scope"
      - "the budget owner for that application must live up to the forecast"
      - "forecast models are rolling and trend-based"
      - "acceptable levels of forecasting accuracy translates to an agreed upon maximum variance from actual spend"
  - url: https://www.finops.org/framework/capabilities/planning-estimating/
    title: "Planning & Estimating (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "forecasting represents anticipated spending and value creation"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "use historical information and future plans to forecast"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Contoso Logistics misses by a season
Contoso Logistics runs a parcel-tracking platform that has grown steadily for three years. The finance analyst builds next quarter's forecast by extending the last six months of spend, adds a small allowance for inflation, and publishes it. Two weeks later the product team ships a route-optimization feature that calls a managed AI service on every scan. Nobody told the forecaster. The quarter closes 34 percent over the number, and the platform owner discovers she is accountable for a target she never saw.
:::

## An expectation with an owner

The FinOps Foundation describes forecasting as creating a model of the anticipated future cost and value of IT systems, using statistical methods, historical spend patterns, planned changes and related metrics. The definition of the capability is narrower than that: "forecasting defines a model of future spending for a particular scope", whether that scope is a system, a service or an application.

The distinction from estimating is the one exam writers like. Estimating is investigative. Forecasting is "establishing an expectation among all stakeholders of future cloud spending and value". An estimate can be one of three competing scenarios; a forecast is the scenario the organization now plans around, with a name attached. The framework states that once a forecast model is agreed for an application, "the budget owner for that application must live up to the forecast, or be responsible for seeking variance funding to address shortfalls".

Ownership changes who does the work. Engineering typically drives estimating, while forecasting involves product personas consulting finance and leadership to build models and KPIs that align with business goals. The forecasting strategy is driven collaboratively by FinOps, engineering, product, finance and leadership personas. A practitioner who writes the forecast alone, without the owner of the workload in the room, produces a number nobody has agreed to.

Estimates feed the model, and the model feeds budgeting. The framework warns that in smaller organizations the three capabilities can look simultaneous, but they remain three distinct capabilities. Recognizing that separation is what lets you say which document a question is about.

## What a model actually contains

A forecast model is not a growth rate on a chart. The framework asks the model to document the timing and implementation details of the system, the pricing models to be used and when they will be implemented, and the total cost of ownership for the scope being forecast. That is what turns a trend line into a plan the business can act on.

Three model styles appear in the maturity guidance:

- **Trend-based.** Extend historical spend. It is the default at crawl maturity, where models are created manually and are primarily based on historical spending because workloads are stable or simple.
- **Rolling.** Rebuild the forecast on a regular cadence, so each period extends the horizon. At walk maturity forecast models are rolling and trend-based, and updates happen on a regular cadence but are not automated.
- **Driver-based.** Model the business drivers that generate consumption, such as orders processed or active tenants, rather than the spend line itself. At run maturity models combine rolling, trend-based and driver-based methods and include usage optimization opportunities.

Rate optimization and commitment discounts belong inside the model from walk maturity onward. A forecast that assumes list price while the organization holds commitments will show a permanent, unexplained gap.

The inputs matter as much as the technique. Forecasts take cost and usage information from reporting and analytics, estimates from planning and estimating, and functional and non-functional requirements from architecture and governance work. The framework also points out a dependency that is easy to skip: a foundational element of this capability is the ability to fully categorize and allocate technology costs. If a third of the invoice lands in an untagged bucket, the forecast for that third is a guess.

## Accuracy, variance and drift

Forecasting has its own family of measures, and they answer different questions.

| Measure | Formula or basis | Question it answers |
|---|---|---|
| Forecast accuracy rate (spend) | (Forecasted public cloud spend minus actual public cloud spend) divided by forecasted public cloud spend | Did the money land where we said it would |
| Forecast accuracy rate (usage) | Same shape, applied to a resource measure for a specific service name, service category or SKU | Did we buy the capacity we said we would |
| Forecast drift rate | (New forecast minus previous forecast) divided by previous forecast | How much did our view of the future move, and why |
| Forecast accuracy rate for carbon emissions | Forecasted emissions minus actual emissions, divided by forecasted emissions | Did the environmental expectation hold |

The spend measure is the headline, but the usage measure catches what spend hides. A quarter can land within two percent of the spend forecast while one instance family was over-forecast by a third and another was under-forecast by a third, because price and mix netted out. The framework recommends measuring usage accuracy by service type, service name, SKU or category for exactly this reason.

Drift is the measure people forget. It evaluates how a forecast changes over time because of priority shifts, workload variations, rightsizing or commitment impacts. High drift with good accuracy means the organization is constantly re-planning; low drift with poor accuracy means the model is stable and wrong.

Acceptable variance is a policy decision, not a universal number. The framework says "each organization defines its acceptable variance", and that acceptable levels of forecasting accuracy translate to an agreed maximum variance from actual spend. The practice also expects stakeholder notifications when a forecast variance threshold is exceeded and budget overspend is at risk.

:::exam-lens Which measure answers which question
Expect stems that describe a symptom and ask for the metric. A revised forecast for the same scope moving month over month is drift. A per-SKU capacity miss is usage accuracy. A total spend miss is spend accuracy. Confusing drift with accuracy is the most common error: drift compares two forecasts, accuracy compares a forecast with actuals. A second trap is treating the variance threshold as a fixed percentage; the framework leaves it to each organization.
:::

:::predict A platform team's quarterly spend lands within three percent of forecast, but the finance analyst finds that GPU hours were forecast at twice the actual level while storage was under-forecast by a similar amount. Which measure would have surfaced this, and why did spend accuracy not?
Forecast accuracy rate (usage), measured for a specific service name, service category or SKU. Spend accuracy aggregates price, mix and volume into one number, so an over-forecast in one service and an under-forecast in another can cancel out. Usage accuracy measures the quantity of each service separately, which is where the planning error actually lives.
:::

:::warning A forecast that is accurate and useless
A model that reproduces last quarter's total within one percent looks excellent in a variance report and tells you nothing about the AI feature that starts next month. Aggregate accuracy can coexist with a completely wrong composition. Review the model by service and by driver, not only by total, and require planned changes to be documented in the model rather than absorbed into a general growth assumption. The same warning applies in reverse: a forecast that is frequently revised is not automatically a bad one. Drift caused by newly approved work is the system working.
:::

## When the forecast moves against the plan

The framework describes a clear handoff. Engineering generates estimates that are vetted for accuracy and compared with the current baseline model, or established as new models and fed to budgeting. When actual costs exceed forecasts, or it is indicated that they will, the owners of the forecast model must take action to seek additional funding from budget owners, in coordination with the budgeting capability.

Not every change needs a new approval. Changes to systems that fall inside the scope of an existing budget can be estimated and the forecast updated without further approval. That is the practical value of keeping estimating, forecasting and budgeting separate but connected: the routine updates stay cheap, and the exceptions get escalated.

FinOps teams also work the other direction. The framework asks practitioners to explore optimization opportunities with teams that are forecast to overspend, and to provide granular reporting on forecasted spend by business-centric dimensions so that each team sees its own number. Forecast data feeds budgeting, and the budgeting capability in turn sets the variance thresholds that trigger notifications.

## Back at Contoso

Contoso's error was structural, not arithmetic. The forecast was built by extending history, with no documented planned changes, and the product team that shipped the AI feature had no forecast model of its own. The correction has three parts. The feature gets its own model, with the pricing assumption and the launch date written down. The spend and usage accuracy rates are reported by service so a mix shift shows up before the total does. And the platform owner now signs the forecast before it goes to finance, which is what makes her able to seek variance funding rather than discover a shortfall.

The next quarter's forecast is less accurate than the old trend line in one sense: it includes a new service with no history, so its range is wide. It is far more useful, because the assumptions behind it are visible and the person accountable for them agreed to them.
