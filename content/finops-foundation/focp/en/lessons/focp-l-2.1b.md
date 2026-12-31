---
id: focp-l-2.1b
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-2.1]
lang: en
title: "The FOCUS dataset: four cost columns and the keys that make them usable"
summary: "How the common billing schema separates list, contracted, billed and effective cost, and which identity columns turn a charge row into something a team can own."
origin: ai-draft
sources:
  - url: https://focus.finops.org/focus-specification/
    title: "FOCUS Specification (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "focus is an open specification for billing data"
      - "defines a common schema for billing data"
  - url: https://focus.finops.org/focus-columns/
    title: "FOCUS Column Library (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "contracted cost contracted unit price effective cost list cost"
      - "resource id resource name resource type tags"
  - url: https://learn.microsoft.com/en-us/azure/cost-management-billing/dataset-schema/cost-usage-details-focus
    title: "FOCUS cost and usage details file schema (Microsoft Learn)"
    checked: 2026-12-31
    expect:
      - "a charge serving as the basis for invoicing, inclusive of all reduced rates and discounts"
      - "the amortized cost of the charge after applying all reduced rates, discounts"
  - url: https://focus.finops.org/docs/specification/v1-5/columns/cost-and-usage/charge-category/
    title: "FOCUS 1.5 Charge Category (FinOps Foundation)"
    checked: 2026-12-31
    expect: ["including refunds"]
  - url: https://focus.finops.org/docs/specification/v1-5/columns/cost-and-usage/resource-id/
    title: "FOCUS 1.5 Resource ID (FinOps Foundation)"
    checked: 2026-12-31
    expect: ["a charge is not related to a resource"]
  - url: https://focus.finops.org/docs/specification/v1-5/columns/cost-and-usage/allocated-tags/
    title: "FOCUS 1.5 Allocated Tags (FinOps Foundation)"
    checked: 2026-12-31
    expect: ["allocated tags column represents"]
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief The acquisition file uses different column names
Northwind's acquisition runs in a third provider and delivers billing rows in that provider's own vocabulary. The team wants to union the two datasets in one query and hand a combined cost pack to Finance. The first attempt joins on names that do not exist in one of the files. The second maps everything by hand into a spreadsheet that nobody can maintain. The engineering lead proposes the FOCUS column set as the target schema and asks the analyst which columns the report actually needs.
:::

## One schema, several datasets

FOCUS is "an open specification for billing data". It "defines a common schema for billing data" and "defines a minimum set of requirements for billing data", with the stated aim of giving billing data generators clear guidelines so that a practice can run chargeback, allocation, budgeting, and forecasting against any conforming dataset. The specification is not a product and not a tool. It is a column contract.

In version 1.5 the data model is organized into datasets rather than one flat table: cost and usage, billing period, invoice detail, contract commitment, and SKU price. Most practices start with cost and usage. The column library groups those columns into families such as account, allocation, billing, charge, contract, invoice, location, pricing, requester, resource, service, sku, and timeframe. When you design a target table, you are choosing from those families.

## The four cost columns

The column library lists four cost columns, and each answers a different question about the same charge.

| Column | What it is for | Question it answers |
|---|---|---|
| ListCost | Cost at the provider's published prices | What would this have cost with no discounts at all |
| ContractedCost | Agreed unit price multiplied by pricing quantity | What would the full quantity cost at the negotiated rate |
| BilledCost | "a charge serving as the basis for invoicing, inclusive of all reduced rates and discounts", before amortization of upfront charges | What is on the invoice |
| EffectiveCost | "the amortized cost of the charge after applying all reduced rates, discounts", plus the applicable portion of prepaid purchases | What did this charge really cost this period |

Two details are worth holding on to. BilledCost excludes the amortization of upfront charges, so a prepaid commitment shows up as a purchase row in one period rather than spread across the term. EffectiveCost is the amortized column. Microsoft's description of its own FOCUS export makes the point directly: effective cost is the amortized cost of the charge after applying reduced rates, discounts, and the applicable portion of relevant, prepaid purchases that covered the charge.

You will still meet the name AmortizedCost in older material and in conversation. In the current column library the amortized view is delivered by EffectiveCost. If a study guide lists AmortizedCost as a column, check it against the library before you build a query on it.

A worked example using one resource under a committed rate:

| Column | Amount | Reading |
|---|---|---|
| ListCost | 1,200 | published price for 100 units at 12.00 |
| ContractedCost | 1,020 | agreed price of 10.20 per unit |
| BilledCost | 1,020 | the charge on the invoice for the period |
| EffectiveCost | 1,020 | the same here, because no prepaid purchase covered it |

Change one thing and the table changes. If a prepaid commitment covered this resource, the purchase would sit in its own row with its own BilledCost, and the usage row would carry an EffectiveCost that includes the amortized share, while its BilledCost could be zero. That is the whole reason the schema needs two columns rather than one.

## A row is a charge, not an invoice line

In the cost and usage dataset, ChargeCategory distinguishes Usage, Purchase, Tax, Credit and Adjustment. A refund may appear as a negative amount in the original category. For example, a refund on a purchase can still have ChargeCategory set to Purchase. Do not look for a separate Refund category. ChargeClass identifies corrections to charges invoiced in an earlier billing period. Use ChargePeriodStart and ChargePeriodEnd to place a charge in time, then compare the billing period to see when it reached the invoice.

A single invoice can therefore contain charges for several charge periods, and a single charge period can reappear in a later billing period after a correction. This is where most reports that do not match the invoice end their argument. You are not comparing like with like until you decide whether you are grouping by billing period or by charge period.

## The keys that make a row usable

Four identity columns do most of the work in allocation and in anomaly detection:

- ServiceName, "an offering that can be purchased from a provider", gives you the provider's service label, such as a virtual machine service or a SaaS database.
- ResourceId can link a charge to utilization and inventory records. Check the provider and account before joining. Charges unrelated to a resource have a null ResourceId.
- SkuId groups related prices for a product offering in the provider’s catalog. Check the applicable price and unit when comparing charges for the same SKU. Look up the team responsible for the charge separately.
- Tags stores key-value pairs as a JSON object. If a data generator splits a charge, check AllocatedTags for metadata specific to the allocated portion.

Two supporting columns matter as much. SubAccountId identifies the grouping of resources used to manage access or cost, which on most providers maps to the account, subscription, or project a business unit already owns. BillingAccountId identifies the payer. If your hierarchy stops at the sub account, you can still allocate most spend. Where tags are missing, try a verified resource-to-application map and flag any unresolved costs.

:::warning A Tags column is not a tagging program
A Tags column does not improve tagging compliance. If a resource was launched without the owner tag, the Tags value is simply empty or short, and the specification will faithfully carry the gap. The framework's data ingestion capability asks the practice to ensure that tags or labels created in the cloud platforms are gathered and mapped to internal allocation metadata. The mapping is your work; the column is transport. Plan a fallback path, such as sub account ownership or a resource to application mapping table, before you promise Finance that every row has an owner.
:::

:::exam-lens Picking the right cost column
Check that you can choose the right cost column for a question, not whether you can recite a schema. Three traps recur. First, using BilledCost for a monthly team trend when a prepaid commitment is in play: the purchase lands in one month and that team's number jumps. Second, comparing realized spend with ListCost. It uses published prices and ignores discounts. Compare EffectiveCost for equivalent usage over the same period to include discounts and amortization. Third, treating EffectiveCost as a forecast or an estimate. It is a real cost view built from the purchase that covered the charge. When a question mentions reconciling to an invoice, look for BilledCost. When it mentions amortizing a prepayment, look for EffectiveCost. When it mentions the price before any negotiation, look for ListCost.
:::

:::predict Finance asks for one number per cost center that will not move when a commitment is bought
Question: which column and which grouping would you give them, and why?
Answer: EffectiveCost grouped by cost center through SubAccountId and Tags, with the report labeled as amortized. BilledCost moves in the month of purchase, while EffectiveCost spreads the purchase across the charge periods it covers, so the monthly number stays comparable. Keep a BilledCost view beside it so both can be tied back to the invoice.
:::

## What Northwind does with the schema

Northwind maps both providers to the cost and usage dataset, keeps the four cost columns under their specification names, and documents which one each report uses. The acquisition's odd column names disappear at the edge of the pipeline and the union becomes a plain select. The team also writes down the columns it is not using yet, such as the contract commitment dataset, so the next report does not rediscover them.

The payoff is not elegance. It is that a question about a number has one answer: which column, which grouping, which period. That is what lets the same dataset serve Finance, the platform team, and the anomaly review without three competing definitions of cost.

Cost column examples adapted from the [FOCUS schema](https://learn.microsoft.com/en-us/azure/cost-management-billing/dataset-schema/cost-usage-details-focus) by Microsoft (Microsoft Learn), licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
