---
id: focp-l-2.1
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-2.1]
lang: en
title: "Three exports, one dataset: what ingestion owes the rest of the practice"
summary: "How provider billing exports become a queryable cost dataset, which cost basis each export carries, and the quality checks that decide whether a report can be trusted."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/data-ingestion/
    title: "Data Ingestion (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "gathering, transferring, processing, transforming, and correlating various datasets"
      - "the value in using focus to normalize data shines"
  - url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
    title: "What are AWS Cost and Usage Reports? (AWS Data Exports documentation)"
    checked: 2026-12-31
    expect:
      - "aws updates the report in your bucket once a day in comma-separated value (csv) format"
      - "the report updates that you receive throughout the month are estimates"
  - url: https://www.finops.org/framework/capabilities/budgeting/
    title: "Budgeting (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "discount-adjusted, amortized cloud usage data"
  - url: https://docs.aws.amazon.com/cur/latest/userguide/table-dictionary-cur2-line-item.html
    title: "Line item columns, AWS Cost and Usage Report (AWS documentation)"
    checked: 2026-12-31
    expect:
      - "the unblendedcost is the unblendedrate multiplied by the usageamount"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The Monday number that will not settle
Northwind Logistics runs workloads in two cloud providers and keeps a third tenant from an acquisition. The FinOps analyst downloads the billing export every Friday and rebuilds the cost pack for Monday. Last week the same month produced three different totals across three downloads, and the engineering lead for the warehouse platform says the provider console showed a different figure again. Nobody can say whether the export is late, restated, or simply on a different cost basis. The practice cannot move on to allocation or anomaly work until the pipeline has a defined source list, a defined basis, and checks that say out loud when a period is still moving.
:::

## What ingestion has to deliver

The FinOps Foundation describes data ingestion as gathering, transferring, processing, transforming, and correlating various datasets to create a queryable, contextualized repository at the appropriate level of granularity, accessibility, and completeness. Read that twice. The deliverable is not a file. It is a repository that other capabilities can query, with keys that let them join cost to owners and to business context.

Cost and usage data from providers is the floor, not the ceiling. The framework lists other inputs a practice may need: modified billing data with adjusted or marked up pricing, carbon usage data, utilization and performance data, observability data, on-premises and private cloud data, configuration management database metadata, license and publisher charge data from IT asset management, specialized tooling data such as Kubernetes usage, and business data such as revenue, customer counts, and transaction counts.

Two constraints keep this honest. Ingestion is driven by the requirements of the capabilities that consume it, which in this domain are reporting and analytics, unit economics, and allocation. And the framework is explicit that "the goal of data ingestion is not to amass the largest and most granular dataset available in real-time". You gather the data that provides value at the organization's current maturity. When a service owner asks for per-second metrics, the question back is which decision needs them.

## Three providers, three schemas, one repository

Each provider has its own export. AWS delivers the Cost and Usage Report to a bucket you own, updated once a day in comma-separated value format, broken down by hour, day, or month, by product or resource, or by tags you define. The FinOps measures of success for this capability expect provider data received daily or several times a day, and name the Azure billing export and the Google Cloud billing export as files generated at least once per day.

The schemas do not match. The framework notes that each provider has traditionally used proprietary schemas and data structures, and that this is where "the value in using focus to normalize data shines". A working pipeline therefore answers four questions before anyone writes a line of SQL:

1. Which sources are in scope, and who owns each one.
2. What granularity each source can give: resource level, account level, daily, hourly.
3. Which keys will join the sources: account or subscription id, resource id, tag value, cost center code.
4. Where normalization runs, and which specification it targets.

Answer those in a document, not in one engineer's head. The framework asks the practice to report data ingestion performance to unit economics and to give every persona guidance on how to access the data and what quality to expect.

## Which basis is the number on

Most arguments about a wrong number are arguments about basis. The AWS line item dictionary defines unblended cost as "the unblendedcost is the unblendedrate multiplied by the usageamount", which is the rate actually charged on that line. Add those lines up and you approach the invoice, once fees, credits, and taxes are included.

The second basis is amortized. When a commitment is paid up front, the cash view puts the whole purchase in the period of purchase. An amortized view spreads that purchase across the charge periods it covers, so each month carries its share. The FinOps framework expects budgeting to leverage "appropriate discount-adjusted, amortized cloud usage data", and the forecasting measures of success point the same way. That is a strong hint about which basis belongs in a plan and which belongs in a reconciliation.

A small example makes the difference concrete. Northwind prepays 24,000 for a twelve month commitment and also spends 1,800 a month on usage outside it.

| Month | Unblended view | Amortized view |
|---|---|---|
| Month 1 | 25,800 (24,000 purchase plus 1,800 usage) | 3,800 (2,000 share plus 1,800 usage) |
| Months 2 to 12 | 1,800 each month | 3,800 each month |
| Twelve month total | 45,600 | 45,600 |

Same total, different shape. Compare March against February on the unblended view and you see a cliff that reflects a purchase date and nothing about consumption. Compare on the amortized view and you see a steady number a product team can act on. Neither view is wrong. They answer different questions, and the report has to say which one it is showing.

:::exam-lens Basis and source questions
Expect questions that hand you a dispute and ask which basis or which source settles it. Two confusions recur. The first is treating the amortized view as an adjustment or an estimate; it is a real allocation of a real purchase across the periods it covers, and the total reconciles. The second is assuming every provider export carries the same columns, or that a normalized column means the provider data was changed at source. Normalization happens in your repository; the provider file stays as delivered. When a question asks what to compare against the invoice, the answer is the billed or unblended view. When it asks what to give a product team for a monthly trend, the answer is the amortized view.
:::

## Quality is a set of checks you can name

The framework's measures of success for ingestion are refreshingly operational. Provider data should arrive daily or several times a day at expected times. Data quality checks should complete successfully, and so should FOCUS validator checks on a normalized dataset. Issues raised by automated notifications should be investigated within one business day and resolved within three. Changes in a data source should be identified within one business day of the change.

Three measures are worth memorizing because they name the delays precisely:

- Data currency: time since the last update from a source, compared with the expected update time.
- Ingest time: time from receipt of a new file to storage of the raw data.
- ETL time: time from raw storage to the end of normalization, correlation, and transformation.

Then there is restatement, which is where Northwind's Monday problem lives. AWS states that it updates the report at least once a day until charges are finalized, that each update within a month is cumulative, and that "the report updates that you receive throughout the month are estimates". After the invoice is issued, a provider may still apply refunds, credits, or support fees to that month. A month that closed on paper is not closed in the data until those adjustments land.

:::warning A Friday export is not a closed month
If your cost pack is built from whatever file sat in the bucket on Friday, your month end numbers will move. Two habits prevent most of the damage. Stamp every report with the data currency and the load time of the source it used, so a reader can see the age of the number. Then reconcile your normalized totals against the provider invoice once the invoice arrives, because the framework expects finance to take part in data quality validation with periodic reconciliation against usage data. When the reconciliation breaks, you want to know which of the two numbers moved and when.
:::

:::predict A team asks why the report total dropped by 9,000 after the invoice arrived
Question: the normalized total for last month was 412,000 on the first of the month and 403,000 after the invoice. What should the pipeline have recorded?
Answer: the restatement. A credit or refund was applied to the closed month after invoicing, or an estimated period was replaced by final charges. The pipeline should keep both versions with their load timestamps and show the reconciliation line, rather than overwrite the first number silently.
:::

## What Northwind builds first

Northwind does not need a data lake on day one. It needs a source register, one normalized table with a stated basis per cost column, a load timestamp on every row set, and a weekly reconciliation against the invoice. With those in place, the Monday argument becomes a lookup: the analyst can say which file produced the number, which basis it is on, and how old it is.

The order matters. Ingestion defines what is available. Allocation defines what it means. Reporting makes it visible. Anomaly management watches it. Skipping ahead to reporting on a moving dataset produces confident reports that nobody trusts, which is exactly the position Northwind was in on Monday morning.
