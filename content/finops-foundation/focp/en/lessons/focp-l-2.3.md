---
id: focp-l-2.3
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-2.3]
lang: en
title: "Reports people can defend: scope, basis, persona and freshness"
summary: "What a cost report has to declare before anyone argues with it, how reporting maturity changes the view, and why the same number needs one name across personas."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/reporting-analytics/
    title: "Reporting and Analytics (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "reports state their data boundary, currency, cost basis, and last successful refresh"
      - "analytics results are pushed into dashboards and work queues used by engineering teams"
  - url: https://www.finops.org/framework/capabilities/data-ingestion/
    title: "Data Ingestion (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "provide and ensure everyone with a need to access information can do so"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Two numbers for the same platform
Northwind's monthly review opens with a slide that says platform spend rose 8 percent. The engineering director has a dashboard open that shows the same platform flat for the same month. Both numbers are real. One is amortized and includes a shared network allocation, the other is billed and excludes it. Neither screen says which basis it uses, when it last refreshed, or which accounts are in scope. The meeting spends forty minutes on a definition and never reaches the question it was called to answer.
:::

## Reporting is where the other capabilities show up

The FinOps Foundation calls reporting and analytics the ability to gain insights by creating reporting mechanisms that serve the needs of the organization's persona groups. It also calls it "one of the most important and critical of the finops capabilities", because almost every other capability consumes its output. Chargeback, forecasting, budgeting, sustainability work, and the whole optimize domain all depend on a report somebody can read.

Note how wide the definition is. Reporting is "inclusive of paper or electronic reports, and also dashboards, customized data feeds, or apis" of structured information. A spreadsheet, a dashboard, a scheduled export to a finance system, and an API feed are the same capability with different delivery. That matters for exam questions that describe a feed or a work queue and ask whether it counts as reporting.

The framework also lists the reporting use cases: ad hoc reporting, investigative reporting, showback reporting, and routine structured reporting for automation or communication. A practice that only produces the monthly pack has one of four.

## Who reads it, and what they are allowed to see

Reporting is not one report. It is a set of mechanisms matched to personas, with a shared vocabulary and explicit rules about sensitivity. The framework asks the practice to "define common terminology, taxonomy to be used in reporting", to identify data sensitivity and inclusion guidelines per persona, and to train people on the tools they are expected to use.

The sensitivity point is practical. Engineering may see resource level detail and internal cost rates. A product manager may see unit cost per customer. Finance may need the reconciliation to the invoice. Some of those audiences should not see all of those views, and some of them should. Writing the inclusion rules down avoids both a leak and a bottleneck, where every report request goes through one analyst because nobody else is trusted with the data.

Self-service is the direction of travel. At crawl, teams lean largely on the central FinOps team to find answers. At run, "most (if not all) teams find value in self-service reporting and analytics". The way to get there is not to hand everyone a query tool. It is to publish a curated dataset with defined measures, then let teams build views on it. The framework's own measure of success includes reduced investigative time for analysis questions, which is the number to watch if you want to know whether self-service is working.

:::warning The dashboard nobody opens
The framework describes mature reporting as "putting reporting in the path of different personas", and its run stage says "analytics results are pushed into dashboards and work queues used by engineering teams". A cost dashboard on a FinOps portal is not in anyone's path. A cost column on the deployment review, or a weekly digest posted in the team channel, is. If your report requires someone to remember a URL, you have built a library, not a habit.
:::

## Say the boundary, and show the estimate beside the actual

This is the single most useful line in the capability for day to day practice: "reports state their data boundary, currency, cost basis, and last successful refresh", and they "distinguish actual, estimated, and forecast values". If your report header carries those six facts, most review meetings get shorter.

A header block that does the job:

```
Report: Platform cost by business unit
Cost basis: EffectiveCost, amortized, USD
Data boundary: accounts 1001 to 1044, provider A only, shared network allocated
Charge period: 2026-11-01 to 2026-11-30
Values: actual to 2026-11-28, estimated 2026-11-29 to 2026-11-30, forecast to month end
Last successful refresh: 2026-12-30 04:12 UTC, source load 03:58 UTC
```

Two failure modes disappear with that block. The first is the argument in Northwind's review: the two screens differ because they are on different bases and different boundaries, and the header says so before anyone speaks. The second is false confidence. A number that is half estimated should look different from a number that is final, and the framework expects variances caused by late or incomplete data or by mismatched cost bases to be identified before they reach decision makers.

The framework goes further in its measures of success: reports should flag stale or incomplete periods. That is a feature of the report, not a disclaimer added later. If the export for the last two days has not landed, the report says so at the top rather than showing a dip that someone will explain as optimization.

The boundary block covers the past. The framework also describes a shift in reporting maturity that is easy to miss. At crawl, "reports show actual spend and trend only". At walk, "reports add a projected-versus-actual view for decisions that carried a documented estimate". At run, projected-versus-actual variance is surfaced automatically the moment a threshold is breached, which closes the loop back to planning and estimating.

The mechanism behind walk is described directly: the same report that shows actual spend also shows the estimate it was checked against, so a reader can see projection accuracy at a glance. That is a small design change with a large effect. A trend line tells you what happened. A projected line beside the actual tells you whether the people who plan your spend are getting better or worse, and it makes the estimate a document with a date rather than a memory.

## From canned reports to a shared dataset

The maturity ladder for this capability is worth reading as a sequence of capabilities, not as a score.

| Stage | What the reporting looks like | What the team does |
|---|---|---|
| Crawl | canned reports with basic filtering, actuals and trend, limited granularity, manual communication | central team answers most questions |
| Walk | custom views and aggregations, granular reporting for KPIs and showback, enriched data with business logic, dashboards | teams begin to self-serve |
| Run | datasets combined into one location using a common schema, complex business logic, advanced forecasting, results in dashboards and work queues | most teams self-serve, and variance surfaces on threshold |

Two things change between the stages. The data gets combined into one source location, which the framework ties to using a common schema such as FOCUS. And the analysis moves closer to where decisions are made. Neither change is about prettier charts.

:::exam-lens Reporting scope and maturity
Questions here often ask which action fits the reporting capability rather than the data or allocation capability. Watch the boundary. Normalizing provider columns is data ingestion. Deciding which tag maps to which product is allocation. Choosing what a persona sees, how a number is labeled, and where the report is delivered is reporting. A second confusion is that mature reporting means more reports. The framework's measures point to self-service, reduced investigative time, and reports that state their basis and flag stale periods, which is about trust and reach rather than volume. A third is treating the projected-versus-actual view as forecasting. The estimate comes from planning and estimating; reporting is where it is shown beside the actual.
:::

:::predict A team asks for a single number they can trust across four dashboards
Question: what does the reporting capability require before that number exists?
Answer: one definition and one basis, declared on each report. The framework asks for common terminology defined precisely, for reports that state data boundary, currency, cost basis and last refresh, and for actual, estimated and forecast values to be distinguished. Four dashboards can share a number only if they share those definitions, which usually means one curated dataset underneath.
:::

## What Northwind changes

Northwind adds the header block to every report and retires the slide that had no basis. The platform report now says effective cost, amortized, includes shared network, actual to the 28th, and the engineering dashboard is pointed at the same dataset with the same labels. The 8 percent and the flat line turn out to be a basis difference and an allocation difference, both visible in one line each.

The review still argues about the number. It now argues about whether the platform is worth its cost, which is the conversation the report was supposed to start.
