---
id: cdl-l-2.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.1]
lang: en
title: "The role of data: databases, warehouses, lakes, data types, the data supply chain and governance"
summary: "Why data matters, how databases, data warehouses and data lakes differ, which kinds of data exist, how data moves from creation to action, and why governance and openness prevent silos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-a-data-lake
    title: "What is a data lake? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data lake"]
  - url: https://cloud.google.com/learn/what-is-a-data-warehouse
    title: "What is a data warehouse? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/knowledge-catalog/docs/metadata-overview
    title: "About metadata in Knowledge Catalog (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Knowledge Catalog", "formerly Dataplex Universal Catalog"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data project ticket: four conflicting definitions of "total sales"
A grocery chain operating 300 stores collects rich data everywhere: point-of-sale registers write transactions to store databases, the mobile loyalty app logs customer clicks separately, marketing buys weather and demographic datasets externally, and delivery trucks stream GPS telemetry. Yet every department brings a different spreadsheet to Monday's review showing conflicting "total sales" numbers. The new Chief Data Officer opens a foundational modernization ticket: "Build one trusted, governed data view enabling accurate demand forecasting and AI-powered restocking."
:::

## Four ways enterprise data creates business value

Raw storage creates cost; well-organized data creates measurable competitive advantage across four areas:

- **Real-time business insights**: spotting sudden stockouts (for instance, sandwich bread running low across urban stores before noon) while managers can still act.
- **Trend identification**: detecting shifting customer preferences over months (rising plant-based demand or seasonal promotions).
- **Informed strategic decisions**: backing expansion plans, pricing changes, and supplier negotiations with verifiable evidence rather than intuition.
- **Fueling AI and machine learning**: predictive models and generative AI ground their answers in enterprise data; noisy, siloed, or incomplete datasets guarantee unreliable AI outcomes.

## Databases, data warehouses, data lakes, and lakehouses

Choosing the right data repository prevents forcing one tool to perform poorly at conflicting jobs:

| Repository type | What it holds | Primary optimization | Typical consumer |
|---|---|---|---|
| **Operational database** | Current, structured transactional records | High-speed small reads/writes with consistency | Live applications (POS, ERP, booking) |
| **Data warehouse** | Cleaned, curated, structured historical data | Complex analytical queries and BI dashboards (**BigQuery**) | Analysts, executives, BI teams |
| **Data lake** | Raw structured, semi-structured, and unstructured files | Low-cost durable storage and open exploration (**Cloud Storage**) | Data engineers, data scientists, ML |
| **Lakehouse** | Unified architecture spanning raw lake and curated warehouse | Single governed query plane across open table formats | Both BI analysts and AI teams |

Transactional databases power day-to-day business operations (`INSERT` a receipt, `UPDATE` inventory count). Analytical warehouses aggregate millions or billions of historical rows (`SUM` weekly sales by region over five years). Data lakes store raw JSON logs, CCTV frames, PDFs, and sensor dumps affordably until teams decide how to transform them.

## Classifying data by origin and by structure

Data leaders classify datasets along **two independent dimensions** so contracts, privacy controls, and storage choices align automatically:

**By source (origin):**

- **First-party data**: collected directly by your organization from its own customers, apps, and sensors (POS receipts, loyalty app taps). Highest relevance and ownership clarity.
- **Second-party data**: another organization's first-party data shared directly with you under a trusted partnership agreement (a bakery supplier sharing store delivery schedules).
- **Third-party data**: aggregated and sold broadly by external brokers who did not originally generate the raw interaction (purchased demographic or macro weather feeds).

**By structure (format):**

- **Structured data**: adheres to rigid tables with defined columns and data types (financial ledgers, inventory SKUs, sales transactions).
- **Semi-structured data**: uses flexible keys, tags, or nested hierarchies without fixed table columns (JSON mobile telemetry, XML invoices, server logs).
- **Unstructured data**: lacks any predefined schema (product photos, customer review text, call-center audio, PDF contracts). Most enterprise data today is unstructured, making modern AI essential for extracting value from it.

## The six-stage data supply chain and activation

Data generates business ROI only when it flows all the way to **activation**:

1. **Data genesis**: created at the moment a sale rings up, a truck broadcasts GPS coordinates, or a shopper taps a mobile screen.
2. **Data collection**: ingested reliably through batch uploads or real-time streaming pipelines.
3. **Data processing**: cleaned, deduplicated, validated, enriched, and transformed into usable schemas.
4. **Data storage**: persisted inside the appropriate repository (raw lake on Cloud Storage, curated warehouse on BigQuery).
5. **Data analysis**: queried via SQL, BI dashboards, forecasting models, or AI agents to extract patterns.
6. **Data activation**: converted into concrete operational action (triggering automated bakery restock orders or sending targeted loyalty coupons).

Data that sits safely stored and analyzed on unused dashboards creates overhead rather than value. **Activation** closes the loop.

:::predict A retail team builds a modern cloud data lake holding five years of POS receipts and sends weekly PDF charts to managers, yet store stockouts stay unchanged. Which stage of the data supply chain is missing?
**Data activation.** Collecting, storing, and even visualizing insights delivers zero operational payoff until automated workflows or clear human processes **act** on those insights (for example, adjusting automated replenishment quantities directly inside inventory software).
:::

## Data governance, Knowledge Catalog, and openness

**Data governance** combines policies, assigned roles, quality rules, and access guardrails ensuring enterprise data stays accurate, compliant, and trustworthy. It defines **who owns each dataset**, **who may read or export it**, **which quality checks run automatically**, **how long records are retained**, and **how privacy obligations are honored**. On Google Cloud, **Knowledge Catalog (formerly Dataplex Universal Catalog)** centralizes metadata discovery, lineage, quality monitoring, and unified governance policies across both data lakes and warehouses.

Equally critical is **openness and interoperability**. **Data silos** arise when individual departments lock valuable records inside disconnected tools that cannot share schemas. **Vendor lock-in** traps data inside proprietary binary formats that cost a fortune to export later. Adopting open formats (such as Parquet, Apache Iceberg, and standard SQL) lets data move cleanly across analytics engines, AI models, and multicloud environments.

## Resolving the grocery chain's "total sales" conflict

```text
Stage        Grocery chain implementation                    Platform / tool
-----------  ----------------------------------------------  ----------------------
Genesis      POS checkout scan, app tap, truck GPS ping      Store systems, sensors
Collection   Real-time event ingestion per store             Streaming pipeline
Processing   Deduplicate receipts, normalize tax/currency    Managed ETL jobs
Storage      Raw JSON/files -> lake; curated -> warehouse    Cloud Storage, BigQuery
Analysis     Single executive dashboard + demand forecast    Looker, BigQuery ML
Activation   Automated bread reorder + personalized coupon   Inventory & app APIs
Governance   1 owner for "total sales", quality SLAs, RBAC   Knowledge Catalog
```

Governance teams enforce automated quality gates before publishing numbers to dashboards: zero missing store IDs, zero duplicate receipt hashes, and maximum 15-minute ingestion lag. Those identical checks protect downstream AI models from learning distorted demand signals.

## Building data literacy and overcoming organizational silos

Technology platforms alone never fix fragmented reporting. Most enterprises discover that **data silos reflect org-chart boundaries**, not technical limits: marketing guards campaign exports, finance recalculates revenue offline, and store operations maintains private spreadsheets. Appointing clear **data owners** for core business domains (customers, orders, inventory), publishing canonical metrics inside **Knowledge Catalog**, and giving analysts governed self-service access eliminates duplicate reconciliation work and builds executive confidence before launching advanced AI pilots. Pair catalog policies with automated lineage tracking so finance and legal teams trace every dashboard KPI directly back to its raw store-register source table. Clear retention schedules and automated access expiry keep storage lean, protect customer privacy commitments, and prevent stale duplicate datasets from quietly driving expensive, inconsistent business decisions.

:::warning Do not confuse data lakes with warehouses or governance with security
A **data lake** accepts raw, mixed formats cheaply for exploration and ML; a **data warehouse** holds cleaned, structured tables optimized for SQL analytics. And **data governance** extends far beyond access security: it includes business ownership, shared definitions (like "total sales"), lineage, data quality, and retention lifecycles.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-2.1
Match business scenarios to **database vs. warehouse vs. lake**, classify data as **first-, second-, or third-party** and **structured, semi-structured, or unstructured**, order the **six stages of the data supply chain** (especially **activation**), and explain why **governance** (**Knowledge Catalog**) and **open formats** eliminate silos and vendor lock-in.
:::
