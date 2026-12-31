---
id: focp-l-1.7
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-1.7]
lang: en
title: "Five technology categories, five different buying models"
summary: "Explains how public cloud, SaaS, data center, data cloud platforms, and AI differ in procurement, pricing, and cost visibility, and why the same framework capabilities produce different work in each."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/technology-categories/
    title: "Technology Categories (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "each with its own procurement models, pricing constructs, cost visibility characteristics, and operational dynamics"
      - "technology categories represent types of technology through which organizations consume and spend"
      - "how billing and usage data from each category can be unified using the finops open cost and usage specification"
      - "finops capabilities are applied to workload telemetry (queries, jobs, pipelines, and platform metadata)"
  - url: https://www.finops.org/framework/scopes/
    title: "FinOps Scopes (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "a scope may span multiple products, cost centers, or environments"
      - "scopes reflect decision context, not infrastructure boundaries"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Five bills, one question

Ashgrove University spends on five things in the same month: a public cloud account for the student portal, a SaaS learning platform billed per seat, a data center in the basement of the library, a data cloud platform that runs the analytics warehouse, and a growing line for AI inference behind the advising assistant. The chief financial officer has one question for the FinOps practitioner: which of these can we forecast, and why is the AI line moving every month? The practitioner has cost data for all five, in five formats, and a single dashboard that adds them together.

:::

## What makes a technology category different

Technology categories represent types of technology through which organizations consume and spend on IT resources and services, each with its own procurement models, pricing constructs, cost visibility characteristics, and operational dynamics that shape how FinOps is applied. Each technology category page on the framework describes considerations for defining FinOps scopes, explains how FinOps capabilities support key activities, how FinOps personas are involved, which KPIs and metrics help measure success, and how billing and usage data from each category can be unified using FOCUS.

The category is not a taxonomy exercise. It tells you which capabilities do the heavy lifting and which persona you need in the room. A university that runs one process for all five will spend its effort on rightsizing server instances while a seat-based contract quietly renews 400 unused licences.

## The five categories on the framework

The framework currently names five: public cloud, SaaS, data center, data cloud platforms, and AI. Each has a one-line purpose that tells you where the value sits.

- **Public cloud.** Managing and optimizing cloud-based consumption in support of business outcomes such as cost efficiency, scalability, and delivery velocity. Capabilities are applied to cloud usage to enable informed decisions, shared accountability, and continuous alignment between cloud investment and business value.
- **SaaS.** Governing and optimizing managed software spending to support organizational value creation. Capabilities are applied to SaaS usage data to improve visibility, strengthen accountability, and enable data-driven decisions across decentralized purchasing models.
- **Data center.** Improving visibility and decision-making for on-premises infrastructure investments. Capabilities are applied to data center usage and costs to support planning, allocation, and optimization decisions that align capacity, consumption, and business demand.
- **Data cloud platforms.** Governing and optimizing consumption-based data and analytics spend. Capabilities are applied to workload telemetry (queries, jobs, pipelines, and platform metadata) to improve visibility, strengthen accountability across shared compute, and enable data-driven decisions.
- **AI.** Addressing the cost complexity, faster development cycle, spend unpredictability, and the need for a greater degree of policy and governance to support innovation. Capabilities are applied through allocation, forecasting, and optimization decisions that align consumption, investment, and business value.

| Category | How it is bought | The visibility problem | Where the effort lands |
|---|---|---|---|
| Public cloud | On-demand consumption with optional commitments | Thousands of small lines, changing hourly, discount mechanics | Allocation, rightsizing, commitment coverage |
| SaaS | Subscription, often per seat, often by department | Purchases happen outside IT, usage is not billed | Seat utilization, renewals, vendor rationalization |
| Data center | Capital purchase and depreciation | Cost is fixed and allocated, not metered | Capacity planning, allocation of shared hosts, refresh timing |
| Data cloud platforms | Consumption of compute and storage for analytics | Shared compute, cost driven by queries and jobs | Workload telemetry, chargeback to consumers |
| AI | Tokens, endpoints, or managed inference | Usage is new, variable, and hard to predict | Forecasting, governance, allocation of experimentation |

## Reading the mixed invoice

Here is the same month for Ashgrove, reduced to five lines and one question each. The amounts are invented for the scenario.

```text
category            march cost  buying model        first question
public cloud        84,000      consumption         which team owns the untagged 11 percent
saas                31,500      per seat            how many of the 1,050 seats were used last month
data center         46,000      capital, depreciated is any host below 30 percent utilization
data cloud platform 22,800      consumption         which queries account for the top ten cost days
ai                  6,400       tokens, variable    is the monthly growth from experiments or from production
```

The AI line is the smallest at 6,400 and the only one that moved 40 percent month over month. The data center line is the largest single block that nobody can reduce this quarter, because the hardware is owned and depreciating. The SaaS line hides 400 unused seats, which is a renewal decision, not a technical one. The public cloud line has an allocation gap. The data cloud line can be traced to individual queries, which makes it the most actionable of the five.

Four different first questions, one dashboard. That is the practical case for categories: the numbers can be added, but the decisions cannot.

## One framework, several shapes

The same capabilities appear in every category with different inputs. Data ingestion in a SaaS context means pulling entitlement and usage data from the vendor, not only an invoice. Allocation in a data center means apportioning a shared host across the teams that run on it. Forecasting in AI means handling a series that may double in a quarter while the business still wants a range it can plan against. The framework's guidance is to adapt the approach to the differences without reinventing how FinOps works.

Two framework ideas tie the categories together. The first is FOCUS, which the technology categories page points to as the way billing and usage data from each category can be unified. Normalized columns let one report compare a cloud line with a SaaS line without a spreadsheet of manual mappings. The second is the principle about the variable cost model: an increasing share of every category is becoming consumption-based, granular, and more variable, so the skills built on cloud transfer to SaaS, data cloud platforms, and AI.

Scopes matter here as well. A scope may span multiple products, cost centers, or environments, and the framework states that scopes reflect decision context, not infrastructure boundaries. Ashgrove's advising assistant is billed through AI inference, a data cloud job, and a SaaS feature. A scope built around the advising investment crosses all three categories; a scope built around the public cloud account sees one third of it.

:::exam-lens Which category, which buying model

The objective tests whether you can describe each technology category and match it to its procurement and visibility characteristics. The common errors are assuming FinOps applies to public cloud only, treating data center cost as metered consumption when the framework describes it as on-premises investment, and describing SaaS as a consumption model when the page highlights decentralized purchasing. Expect a question on the AI category where the distinguishing features are cost complexity, a faster development cycle, spend unpredictability, and the need for policy and governance. Expect another on data cloud platforms where workload telemetry is the input that matters. If an option says every category needs the same optimization tactic, it ignores the differences the framework is built on.

:::

:::predict A SaaS contract renews in six weeks with 400 unused seats out of 1,050. Which capability does this belong to, and which tactic from public cloud would be the wrong tool?

This is a licensing and SaaS problem, resolved with seat utilization data, a renewal negotiation, and a decision about how many seats the university will actually use. Rightsizing an instance or buying a commitment is the wrong tool: there is no instance to resize and no rate to commit to. The right move is to bring usage evidence to procurement before the renewal date and to decide whether the unused seats are a contract change or a deployment problem.

:::

:::warning Cloud tactics applied to everything

The most common category error in practice is importing cloud optimization habits into categories that do not behave like cloud. Teams try to right-size SaaS seats, which is a contract conversation. They try to buy commitments for a data center, where the cost is capital and the decision is a refresh cycle. They apply anomaly thresholds tuned for steady cloud workloads to an AI line that is supposed to grow quickly, and every alert becomes noise. Before choosing a tactic, name the buying model. Consumption, subscription, and capital each need a different question, a different persona, and often a different cadence.

:::

## Back to Ashgrove

The practitioner did not answer the chief financial officer with a single forecast. The answer came in five parts. Public cloud could be forecast to within a few percent once the untagged 11 percent was allocated. SaaS was predictable in total and controllable at renewal, where the seat evidence changed the negotiation. Data center cost was flat by construction and would only move at refresh. The data cloud platform could be forecast from query patterns. The AI line needed a range, a monthly review, and a policy on which experiments could run without an owner.

That is what the categories give you: five different shapes of the same framework, each with its own buying model and its own first question. Add the numbers if you like. Decide them separately.
