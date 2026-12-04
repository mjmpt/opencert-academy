---
id: cdl-l-2.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.1]
lang: en
title: "\"The role of data: databases, warehouses, lakes, data types, the data supply chain and governance\""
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
  - url: https://cloud.google.com/dataplex/docs/introduction
    title: "Dataplex Universal Catalog overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Dataplex", "governance"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A grocery chain with 300 stores has data everywhere. Point-of-sale systems keep sales in one database. The loyalty app stores customer profiles in another. Marketing buys weather data and demographic data from outside vendors. Delivery trucks send GPS pings. Each team has its own spreadsheet version of "total sales", and the numbers do not match. The new chief data officer opens a project ticket: "Build one trusted view of the business so we can forecast demand and train AI models."

This objective is about why data has value and how an organization organizes, moves and governs it.

## What you need to know

### Why data is valuable

The exam guide lists four reasons. Data lets you:

- **Generate real-time business insights**, such as seeing which stores are running out of bread right now.
- **Identify trends**, such as rising demand for plant-based products.
- **Inform strategic decisions**, such as where to open the next store.
- **Fuel AI**, because machine learning models learn from data. Poor or scattered data means poor models.

### Databases, data warehouses and data lakes

These three stores serve different purposes.

- A **database** (operational or transactional) stores current data for an application and handles many small reads and writes. The point-of-sale system records each sale in a database.
- A **data warehouse** stores cleaned, structured data from many sources, organized for analysis and reporting. It answers questions like "sales by region by week for three years". BigQuery is Google Cloud's data warehouse.
- A **data lake** stores large amounts of raw data in its native format, structured or not, at low cost. Data scientists explore it and pick what to refine. On Google Cloud, data lakes usually sit on Cloud Storage.

| Store | Holds | Optimized for | Typical user |
|---|---|---|---|
| Database | Current, structured records | Fast transactions for an app | Application |
| Data warehouse | Cleaned, structured history | Analysis, reports, dashboards | Analyst, BI user |
| Data lake | Raw data of any type | Cheap storage, exploration, ML | Data engineer, data scientist |

Many organizations now combine the lake and warehouse ideas in a "lakehouse", where one platform can query both raw and curated data.

### Types of data

**By source:**

- **First-party data**: collected directly by the organization from its own customers and systems. Loyalty app activity and sales records.
- **Second-party data**: another organization's first-party data, shared with you directly under an agreement. A supplier sharing its delivery data.
- **Third-party data**: collected by an outside party that is not the original collector and sold or shared broadly. Purchased demographic data.

**By structure:**

- **Structured**: fits rows and columns with a fixed schema. Sales transactions.
- **Semi-structured**: has some organization, such as tags or keys, but no fixed table schema. JSON from the loyalty app, log files.
- **Unstructured**: no predefined model. Images, audio, video, free text such as customer reviews.

Most data in a typical organization is unstructured, and AI is what makes it useful at scale.

### The data supply chain

The guide describes data moving through stages:

1. **Data genesis**: data is created, by a sale, a sensor or a customer action.
2. **Data collection**: it is captured and brought in, for example streamed from stores.
3. **Data processing**: it is cleaned, transformed and joined.
4. **Data storage**: it is kept in the right store, such as a lake or warehouse.
5. **Data analysis**: people and models query it for insight.
6. **Data activation**: insight drives action, such as an automatic reorder or a personalized offer in the app.

Activation is where value appears. Data that is stored and analyzed but never acted on is a cost, not an asset.

### Data governance

**Data governance** is the set of policies, roles and processes that make data trustworthy, secure and used correctly. It covers who owns each dataset, who may access it, how quality is measured, how long data is kept, and how privacy rules are met. Good governance is why the chain can finally have one definition of "total sales". On Google Cloud, Dataplex Universal Catalog helps discover, catalog and govern data across lakes and warehouses.

### Openness and interoperability

Data **silos** form when each team stores data in its own tool that cannot talk to others. **Vendor lock-in** happens when data sits in a proprietary format that is costly to move. Open formats and interoperable platforms, such as open table formats and standard SQL, let data flow between tools and clouds. That removes silos and keeps future options open.

## How it works in practice

The chief data officer maps the chain's data onto the supply chain.

```text
Stage        Grocery example                       Store / tool
Genesis      sale at till, app tap, truck GPS ping  POS, app, sensors
Collection   events streamed every few seconds      streaming ingestion
Processing   remove duplicates, convert currencies  pipeline jobs
Storage      raw events -> data lake (Cloud Storage)
             curated sales -> data warehouse (BigQuery)
Analysis     dashboards, demand forecast model      BI tool, ML
Activation   auto reorder bread; app coupon         store systems, app
Governance   owner per dataset, access by role, quality checks, retention
```

### Fixing the "total sales" problem

The team agrees on one owner for the sales dataset and one definition. Curated sales land in the warehouse. Each team's dashboard reads from that single table. Spreadsheets stop being the source of truth.

### Measuring quality

The governance group publishes quality checks: no missing store IDs, no duplicate receipts, data no older than fifteen minutes. These checks matter even more once AI models train on the data, because models repeat the errors they learn from.

## Common pitfalls

- **Calling a data lake a warehouse.** A lake holds raw data of any type; a warehouse holds structured, cleaned data for analysis.
- **Confusing second-party and third-party data.** Second-party is shared directly by the organization that collected it; third-party comes from an outside aggregator.
- **Stopping before activation.** Insight that nobody acts on brings no value.
- **Treating governance as only security.** It also covers ownership, quality, definitions and retention.
- **Choosing closed formats for convenience.** It creates silos and lock-in that cost more later.

## Exam focus

- Explain why data is valuable: insight, trends, decisions and AI.
- Tell databases, data warehouses and data lakes apart by purpose and user.
- Classify data as first-, second- or third-party and as structured, semi-structured or unstructured.
- Put the stages of the data supply chain in order and explain activation.
- Explain why governance and openness prevent silos and lock-in.

## Summary

- Data drives insight, trend spotting, strategy and AI.
- Database: current app data. Warehouse: curated analytics. Lake: raw data of any type.
- Data comes from first, second or third parties and can be structured, semi-structured or unstructured.
- The supply chain runs from genesis to activation.
- Governance makes data trustworthy; openness prevents silos and lock-in.
