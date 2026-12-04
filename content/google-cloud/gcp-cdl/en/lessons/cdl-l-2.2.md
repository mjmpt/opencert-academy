---
id: cdl-l-2.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: en
title: "\"Choosing a Google Cloud data product: Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery and Cloud Storage\""
summary: "Relational and non-relational data, SQL and NoSQL, object storage, and which Google Cloud data product fits each business use case."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["PostgreSQL"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Spanner", "horizontal"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Bigtable", "low latency"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["document"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A travel company is rebuilding its platform. The architecture review board has five new systems on the agenda and one question for each: which database? The systems are a booking engine used worldwide, a mobile app that must sync trip details offline, a stream of flight sensor data from partner airlines, a finance system that runs on PostgreSQL today, and a reporting platform for ten years of bookings. The board chair writes in the meeting notes: "No more one-database-fits-all. Pick the right store for each job, and explain it to the business."

The Cloud Digital Leader exam does not ask you to design schemas. It asks you to match a business need to the right Google Cloud data product and to use the basic terms correctly.

## What you need to know

### Key terms

+ **Relational database**: stores data in tables with rows and columns, linked by keys. It enforces a schema and supports transactions, so a payment and a booking update together or not at all.
- **SQL (Structured Query Language)**: the standard language for querying and changing relational data. Because it is an open standard, skills and tools carry across products.
- **Non-relational (NoSQL) database**: stores data in other models, such as documents, key-value pairs or wide columns. It trades some relational features for flexible schemas and very large scale.
- **Object storage**: stores files as objects in buckets, each with data, metadata and a unique name. It is ideal for images, video, backups and data lake files. It is not a database you query row by row.

### The relational choices

**Cloud SQL** is a fully managed relational database service for **MySQL, PostgreSQL and SQL Server**. Google handles patching, backups, replication and failover. It fits most standard business applications, such as a CRM, an e-commerce site or an ERP back end, especially when they already use one of those engines. Moving there needs few changes.

**AlloyDB for PostgreSQL** is a fully managed, PostgreSQL-compatible database built for demanding workloads. It targets higher performance for transactions and adds fast analytical queries on the same data. It fits a PostgreSQL system that has outgrown standard hosting, or an application that needs both transactions and real-time analytics.

**Spanner** is a fully managed relational database that scales **horizontally** across many servers and regions while keeping strong consistency and SQL. It fits global applications that need relational transactions at very large scale and very high availability, such as a worldwide booking engine, a payments ledger or inventory for a global retailer.

### The non-relational choices

**Bigtable** is a fully managed NoSQL wide-column database for very large volumes of data with consistent low latency. It fits time series, IoT sensor data, financial market data, personalization and ad tech, where you write and read huge numbers of rows by key.

**Firestore** is a serverless NoSQL **document** database. Data lives in documents grouped in collections. It fits mobile and web apps that need flexible data, real-time updates and offline sync, such as a trip itinerary that keeps working on a plane.

### The analytics choice

**BigQuery** is Google Cloud's serverless, fully managed **data warehouse**. You load or connect data and run SQL over very large datasets without managing servers. It is built for analysis, not for an application's many small transactions. It fits reporting, dashboards, ad hoc analysis and machine learning with SQL.

### Object storage

**Cloud Storage** holds unstructured objects of any size: images, video, documents, backups and raw files for a data lake. Data is spread for high durability, and you pick a location (region, dual-region or multi-region) and a storage class. Storage classes are covered in the next lesson.

### Comparison

| Product | Type | Best for | Example |
|---|---|---|---|
| Cloud SQL | Relational, managed MySQL/PostgreSQL/SQL Server | Standard business apps | Regional CRM |
| AlloyDB | Relational, PostgreSQL-compatible, high performance | Demanding PostgreSQL, mixed transactions and analytics | Finance system with live reports |
| Spanner | Relational, horizontally scalable, global | Global transactions at scale | Worldwide booking engine |
| Bigtable | NoSQL wide-column | Huge volumes, low latency by key | Flight sensor time series |
| Firestore | NoSQL document, serverless | Mobile and web apps, offline sync | Trip itinerary app |
| BigQuery | Data warehouse, serverless | Analytics on large data | Ten years of bookings |
| Cloud Storage | Object storage | Files, media, backups, data lakes | Passport scans, images |

## How it works in practice

The architecture board fills in a decision table, one row per system, and records why.

```text
System               Need                                 Choice
Booking engine       relational, global, always on        Spanner
Trip app             flexible docs, offline, real time    Firestore
Flight sensors       billions of rows, ms reads by key    Bigtable
Finance (Postgres)   keep Postgres, faster, live reports  AlloyDB for PostgreSQL
Back office CRM      MySQL app, regional, standard        Cloud SQL for MySQL
Reporting            10 years, SQL analysis, dashboards   BigQuery
Documents, images    files of any size, cheap, durable    Cloud Storage
```

### Reading the decisions

Three questions drive most choices:

1. **Is the data relational with transactions?** If yes, pick Cloud SQL, AlloyDB or Spanner. Choose by scale and engine: Cloud SQL for standard needs, AlloyDB for demanding PostgreSQL, Spanner for global horizontal scale.
2. **Is it a huge volume of key-based reads and writes, or flexible app documents?** Bigtable for the first, Firestore for the second.
3. **Is it for analysis rather than running an app?** BigQuery.

Files and media go to Cloud Storage, often with a reference stored in the database.

### The business explanation

The board chair explains the result to the executive team in one line per choice. Spanner lets bookings scale worldwide without splitting the database by country. Firestore keeps the app working offline. BigQuery gives finance and marketing one place to ask questions. Each choice is fully managed, so the team spends no time patching database servers.

## Common pitfalls

+ **Using BigQuery as an application database.** It is built for analytics, not for many small transactions.
- **Choosing Spanner for a small regional app.** Cloud SQL is simpler and cheaper when global scale is not needed.
- **Storing large files inside a database.** Keep media in Cloud Storage and store the link.
- **Thinking NoSQL means no structure.** Firestore and Bigtable have data models; they are just not tables with fixed schemas.
- **Forgetting AlloyDB is PostgreSQL-compatible.** It is the natural step for a PostgreSQL workload that needs more performance.

## Exam focus

+ Define relational, non-relational, SQL, NoSQL and object storage.
- Match a business use case to Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery or Cloud Storage.
- Tell transactional stores from the analytical data warehouse.
- Explain the business value of fully managed data services.

## Summary

+ Relational: Cloud SQL (standard), AlloyDB (high performance PostgreSQL), Spanner (global scale).
- NoSQL: Bigtable (huge, low latency by key), Firestore (documents for apps).
- BigQuery is the serverless data warehouse for analytics.
- Cloud Storage holds objects such as files, media and data lake data.
- Choose by data shape, scale and whether the goal is running an app or analysis.
