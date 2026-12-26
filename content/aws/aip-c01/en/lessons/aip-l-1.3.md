---
id: aip-l-1.3
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.3]
lang: en
title: "Validating data before it reaches a model: Glue Data Quality, Data Wrangler, and CloudWatch"
summary: "Building pre-ingestion data validation workflows with AWS Glue Data Quality DQDL rules, SageMaker Data Wrangler insights, custom Lambda checks, and CloudWatch custom metrics."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/glue/latest/dg/glue-data-quality.html
    title: "AWS Glue Data Quality"
    checked: 2026-12-06
    expect: ["Data Quality Definition Language", "AWS Glue Data Catalog"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/data-wrangler.html
    title: "Prepare ML Data with Amazon SageMaker Data Wrangler"
    checked: 2026-12-06
    expect: ["Data Insights and Quality Report", "built-in data visualization tools"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
    title: "Publish custom metrics (PutMetricData / EMF)"
    checked: 2026-12-06
    expect: ["PutMetricData API", "High-resolution metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail analytics team feeds daily partner product feeds and cataloged Amazon S3 tables into an Amazon Bedrock retrieval and summarization pipeline. Last week, a partner changed a price column to text strings and sent duplicate product descriptions with thousands of blank rows. No pre-ingestion validation gate existed, so the corrupted records entered the pipeline, skewed downstream summaries, and wasted foundation model inference tokens on garbage input. A design review now requires automated checks at rest and in transit, interactive profiling for new feeds, and operational metrics that alert on-call engineers before bad data reaches a model.
:::

## What you need to know

### Why validate data before model consumption

Foundation models and retrieval pipelines amplify upstream data defects. Missing values, unexpected nulls, stale partner files, and schema drift degrade prompt outputs and pollute vector indexes. Under Task 1.3 of the AIP-C01 exam guide, data validation combines managed rule engines, visual profiling tools, custom AWS Lambda checks, and Amazon CloudWatch custom metrics so defects are caught before embedding or inference runs.

A reliable validation architecture separates two concerns. First, governance teams monitor tables already registered in a catalog on an ongoing schedule. Second, ingestion pipelines inspect records in transit and quarantine bad rows before writing to curated storage. Choosing the right service for each stage avoids custom boilerplate while keeping latency and cost predictable.

### AWS Glue Data Quality and DQDL

AWS Glue Data Quality is a managed, serverless service built on the open-source DeeQu framework. You author rules using Data Quality Definition Language (DQDL), a domain-specific language that evaluates characteristics such as completeness, freshness, and referential integrity. Each rule returns a Boolean result, and AWS Glue computes an overall data quality score equal to the percentage of rules that pass in a ruleset. A single ruleset can hold up to 2,000 rules and up to 65 KB of text, and AWS Glue retains up to 100,000 statistics per account for a maximum of two years at no extra storage cost.

DQDL supports more than 25 out-of-the-box rule types plus several advanced capabilities documented for production pipelines:

- **Keywords and filtering.** DQDL supports `NULL`, `BLANKS`, `WHITESPACES_ONLY`, the `NOT` operator, `where` clauses to filter rows before evaluating rules, constants for reusing values across large SQL expressions, and rule labels for stakeholder reporting.
- **File quality rules.** Rules such as `FileFreshness`, `FileSize`, `FileUniqueness`, and `FileMatch` verify incoming files before record parsing runs.
- **Dynamic rules and ML anomaly detection.** Dynamic rules compare current metrics against historical trends, such as `RowCount > avg(last(10))`. Analyzers gather statistics over time so machine learning algorithms can surface observations about unexpected shifts without static thresholds.

AWS Glue Data Quality provides two entry points with distinct trade-offs:

- **Data quality for the AWS Glue Data Catalog.** Evaluates Amazon S3, Amazon Redshift, compatible JDBC sources, Apache Iceberg, Apache Hudi, Delta Lake, S3 Tables, and Amazon Athena views. It supports rule recommendations (including BASIC mode and ADVANCED mode powered by Amazon Bedrock using sampled rows and metadata) and catalog-level or database-level evaluation configurations that automatically cover newly added tables. However, it does not support auto scaling, AWS Glue Flex, or identifying the individual records that failed a check.
- **Data quality for AWS Glue ETL jobs.** Runs proactively inside AWS Glue Studio visual pipelines or ETL scripts before bad data lands in curated storage. It supports auto scaling, AWS Glue Flex, AWS Glue bookmarks for incremental checks, and row-level failure identification so pipelines can quarantine failing records.

Both entry points integrate with Amazon EventBridge, Amazon CloudWatch, and Amazon S3, and can write rule, profiling, distribution, row-level, and observation results to Apache Iceberg tables in the Data Catalog. One structural constraint applies to both: data quality rules cannot evaluate nested or list-type structures directly, so you must flatten nested structs first.

### Amazon SageMaker Data Wrangler

While AWS Glue Data Quality enforces repeatable rules in data lakes and ETL jobs, data scientists and ML engineers often need interactive exploration when onboarding a new dataset. Amazon SageMaker Data Wrangler (available in Amazon SageMaker Studio Classic version 1.3.0 or later with JupyterLab 3, and integrated into Amazon SageMaker Canvas with a natural language interface) provides an end-to-end visual and Python-extensible flow to import, transform, featurize, and analyze tabular and text datasets.

Data Wrangler connects to Amazon S3, Amazon Athena, Amazon Redshift, Snowflake, and Databricks. Inside a data flow, you apply standard transforms for strings, vectors, and numeric values, or featurize text and date/time fields. Its **Generate Data Insights** capability automatically builds a Data Insights and Quality Report that verifies data quality and detects abnormalities. Built-in data visualization tools, including scatter plots and histograms, work alongside target leakage analysis and quick modeling so you can spot correlated or corrupted features before training or fine-tuning. Finished flows export to an Amazon S3 bucket, Amazon SageMaker Pipelines, Amazon SageMaker Feature Store, or a standalone Python script.

### Custom Lambda checks and CloudWatch custom metrics

Managed catalog and ETL checks do not cover every application-specific constraint, such as validating JSON payload structure for an upstream webhook or checking prompt-template placeholders before calling Bedrock. As noted in Exam Guide Skill 1.3.1, teams pair custom AWS Lambda validation functions with Amazon CloudWatch custom metrics published through the `PutMetricData` API or AWS CLI (for new implementations, AWS also recommends evaluating OpenTelemetry).

CloudWatch custom metrics organize measurements by namespace, metric name, and up to 30 key-value dimensions. You choose between two resolutions:

- **Standard resolution.** One-minute granularity, matching default AWS service metrics.
- **High-resolution metrics.** One-second granularity, retrievable at periods of 1, 5, 10, 30, or multiples of 60 seconds, with optional 10-second or 30-second high-resolution alarms. Because every `PutMetricData` call is billed, high-resolution publishing and high-resolution alarms increase cost.

To reduce API charges when a Lambda validator checks high-frequency batches, aggregate data points locally and send a statistic set using `--statistic-values` (`Sum`, `Minimum`, `Maximum`, `SampleCount`) in a single call. Remember that CloudWatch requires raw data points to compute percentiles unless `SampleCount` is 1 or `Minimum` equals `Maximum`. For sporadic pipelines monitored by alarms, publish `0` during idle periods so alarms distinguish healthy zero-defect intervals from broken jobs. Finally, note propagation delays: new metrics take up to 2 minutes to appear in `get-metric-statistics` and up to 15 minutes to appear in `list-metrics`, and CloudWatch only stops receiving custom metrics when your code stops calling `PutMetricData`.

## How it works in practice

The retail analytics team runs an AWS Glue ETL job with DQDL rules to quarantine malformed partner rows and uses a Lambda validator for streaming webhook records that publishes defect counts to CloudWatch. When publishing and querying dimensions via the AWS CLI, note the syntax difference between `put-metric-data` (which uses `MyName=MyValue`) and `get-metric-statistics` (which uses `Name=MyName,Value=MyValue`):

```bash
# Publish a single validation defect count with two dimensions
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --unit Count \
  --value 4 \
  --dimensions Pipeline=PartnerFeed,Dataset=Products

# Publish an aggregated 1-minute statistic set to reduce PutMetricData API calls
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name DataQualityScore \
  --statistic-values Sum=380,Minimum=92,Maximum=98,SampleCount=4 \
  --timestamp 2026-10-14T12:00:00.000Z

# Query aggregated statistics back from CloudWatch
aws cloudwatch get-metric-statistics \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --dimensions Name=Pipeline,Value=PartnerFeed Name=Dataset,Value=Products \
  --start-time 2026-10-14T11:00:00Z \
  --end-time 2026-10-14T13:00:00Z \
  --statistics Sum Maximum Average SampleCount \
  --period 60
```

In this design, the Glue ETL job handles batch files and routes failed records to a quarantine prefix, Data Wrangler profiles new partner schemas before onboarding, and Lambda plus CloudWatch alerts the team within minutes if defect counts spike or heartbeats drop.

### Choosing a data validation tool

| Tool or pattern | Best suited for | Key strengths | Key limitations |
|---|---|---|---|
| Glue Data Quality (Data Catalog) | Ongoing governance of cataloged tables and Athena views | Rule recommendations, catalog/database monitoring, EventBridge alerts | No auto scaling, no Glue Flex, cannot identify failing rows |
| Glue Data Quality (ETL jobs) | Proactive validation in data pipelines before storage | Identifies failing records, auto scaling, Glue Flex, Glue bookmarks | No rule recommendations, no catalog-level config |
| SageMaker Data Wrangler | Interactive profiling and feature prep for new datasets | Data Insights and Quality Report, visualizations, target leakage analysis | Interactive workflow, requires Studio Classic 1.3.0+ or Canvas |
| Custom Lambda + CloudWatch `PutMetricData` | App-specific checks and sub-minute operational alerting | Custom logic, up to 30 dimensions, 1-second high-resolution metrics | Custom code to maintain, per-call `PutMetricData` billing |

:::predict A nightly catalog batch passes its job status check, but the required product identifier rule reports failures in 7% of rows. Should the team publish the batch?
No. The failed identifier rule means affected records cannot be reliably associated with products. Hold the batch, inspect the rule results, assign remediation to the data owner, and publish only after the corrected batch meets the agreed contract.
:::

A validation workflow should distinguish a bad batch from a broken measurement. Start with a defined data contract: required columns, accepted ranges, permitted nulls, and the action for a failed rule. Glue Data Quality rules can express checks and produce results, while Data Wrangler insights can help an analyst inspect distributions and identify unexpected patterns. Neither step should silently repair a value when the intended correction is unknown. Route exceptions to an owner and preserve enough context to reproduce the decision.

For a production ingestion schedule, choose thresholds that match the business consequence. A missing identifier may block a batch because downstream records cannot be matched. A small shift in a numeric distribution may warrant a review rather than a full stop. Publish custom CloudWatch metrics for the conditions operators need to see, such as rejected records or late arrivals, and define an alarm response. A green job status is not a substitute for checking the data quality result. Keep the validation report with the input batch and code version so a later investigation can establish which records were admitted and why.

:::warning Common pitfalls
- **Running Glue Data Quality directly on nested JSON.** DQDL rules cannot evaluate nested or list-type fields, so flatten nested structs in ETL before checking rules.
- **Using Data Catalog checks when row-level quarantine is required.** Only Glue ETL Data Quality identifies individual failing records; Data Catalog checks score the table without isolating bad rows.
- **Publishing statistic sets when percentile alarms are needed.** Aggregating with `--statistic-values` saves API calls, but CloudWatch cannot calculate percentiles unless `SampleCount` is 1 or `Minimum` equals `Maximum`.
- **Omitting zero values on periodic health metrics.** If a validator emits no metrics during clean runs, an alarm checking for missing data will fire falsely; publish `0` explicitly.
- **Using the wrong dimension syntax across CLI commands.** `put-metric-data` expects `Key=Value`, whereas `get-metric-statistics` and `put-metric-alarm` require `Name=Key,Value=Value`, and queries must supply every dimension defined on the metric.
:::

:::exam-lens Exam focus
- Know when to choose Glue Data Quality for the Data Catalog (governance, rule recommendations, catalog-wide monitoring) versus Glue ETL jobs (proactive filtering, identifying failed records, auto scaling, Glue Flex).
- Know DQDL capabilities: dynamic rules such as `RowCount > avg(last(10))`, ML-based anomaly detection, file rules (`FileFreshness`, `FileSize`), `where` clauses, and the 2,000-rule / 65 KB ruleset limit.
- Know SageMaker Data Wrangler's role in generating a Data Insights and Quality Report, detecting target leakage, and exporting flows to S3, SageMaker Pipelines, Feature Store, or Python scripts.
- Know CloudWatch custom metric trade-offs: standard (1-minute) versus high-resolution (1-second) granularity, statistic sets versus raw data points for percentiles, and up to 30 dimensions.
:::

## Summary

- Validate data before it reaches foundation models to prevent hallucinations, wasted token spend, and vector index pollution.
- AWS Glue Data Quality evaluates DQDL rules serverlessly at rest in the Data Catalog or in transit inside Glue ETL jobs, with ETL mode adding row-level failure identification.
- SageMaker Data Wrangler (and its Canvas integration) provides interactive Data Insights and Quality Reports, visualizations, and target leakage checks during dataset preparation.
- Custom Lambda validators publish operational metrics to CloudWatch using `PutMetricData` (or OpenTelemetry), balancing metric resolution and statistic-set aggregation against API cost.
