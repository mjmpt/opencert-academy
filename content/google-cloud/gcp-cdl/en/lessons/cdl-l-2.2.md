---
id: cdl-l-2.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: en
title: "Choosing a Google Cloud data product: Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery and Cloud Storage"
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
  - url: https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console
    title: "Load and query data (BigQuery documentation)"
    checked: 2026-12-23
    expect: ["Preview table data", "Query table data", "assigned_sex_at_birth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture review: five workloads, no more "one database fits all"
A global travel company is rebuilding its digital platform and brings five workloads to the architecture review board: a worldwide booking engine needing uninterrupted strong consistency, a mobile trip-itinerary app requiring offline sync on airplanes, high-velocity flight sensor streams arriving from partner airlines, a demanding finance system already built on PostgreSQL, and an analytical hub covering ten years of historical bookings. The chair's directive sets the tone: "Stop squeezing every workload into one database. Match each business requirement to the right managed Google Cloud data product."
:::

## Core data models: relational, NoSQL, and object storage

Selecting the right managed product requires understanding four foundational terms:

- **Relational database**: stores structured records in tables of rows and columns linked by keys, enforcing strict schemas and transactional integrity (payment and seat reservation commit together or roll back cleanly together).
- **SQL (Structured Query Language)**: the open-standard language used to query and manage relational data across tools and vendors.
- **Non-relational (NoSQL) database**: organizes data as flexible documents, key-value pairs, or wide columns rather than rigid normalized tables, favoring elastic horizontal scale, low latency, and agile schemas.
- **Object storage**: stores unstructured binary objects (images, PDFs, videos, backups, raw lake files) inside flat **buckets** with rich metadata rather than row-by-row database queries.

## Google Cloud's seven flagship data products compared

| Product | Data model & category | Sweet spot / business strength | Ideal travel example |
|---|---|---|---|
| **Cloud SQL** | Managed relational (MySQL, PostgreSQL, SQL Server) | Standard enterprise apps, easy migration | Regional back-office CRM |
| **AlloyDB for PostgreSQL** | Managed PostgreSQL-compatible, high performance | Demanding PostgreSQL + real-time mixed analytics | Finance ledger with live reporting |
| **Spanner** | Globally distributed relational, **horizontal scale** | Strong consistency, SQL, 99.999% global availability | Worldwide flight booking engine |
| **Bigtable** | Managed NoSQL **wide-column** | Massive scale, single-digit ms low-latency key lookups | Partner airline flight telemetry |
| **Firestore** | Serverless NoSQL **document** database | Real-time sync, **offline mobile support**, flexible JSON docs | Mobile trip itinerary app |
| **BigQuery** | Serverless enterprise **data warehouse** | Petabyte-scale SQL analytics, BI, and embedded ML | Ten years of historical bookings |
| **Cloud Storage** | Scalable **object storage** | Unstructured media, backups, archives, raw data lakes | Boarding passes, hotel photos |

Every one of these services is **fully managed** or **serverless**, meaning Google Cloud handles underlying server provisioning, OS patching, replication mechanics, and durability engineering while customer teams focus on data modeling, security policies, and business value.

### Compare table preview and query results in BigQuery

The travel team plans to query years of bookings in its warehouse. Start with a small public example to see where an analyst checks source columns and where they read a report. The captures use Google’s baby-names quickstart. The example table, `babynames.names_2024`, is loaded in that guide.

```oca-walkthrough
{
  "id": "cdl-l-2-2-bigquery-console",
  "mode": "screen",
  "platform": "Google Cloud console: BigQuery",
  "title": "Compare table preview and query results in BigQuery",
  "trademark": "Google supplied both screenshots in its BigQuery quickstart. They are reproduced here for instruction under Google’s screenshot guidance. The highlight is rendered separately. Google Cloud and BigQuery are trademarks of Google LLC.",
  "steps": [
    {
      "label": "Open Preview",
      "img": "/static/course/gcp-cdl/bigquery-table-preview.webp",
      "alt": "Open Preview",
      "hotspots": [
        {
          "x": 32.02846975,
          "y": 0.79681275,
          "w": 16.72597865,
          "h": 14.34262948
        }
      ],
      "note": "Read the name, assigned_sex_at_birth, and count columns in sample table rows before writing the query."
    },
    {
      "label": "Open Results",
      "img": "/static/course/gcp-cdl/bigquery-query-results.webp",
      "alt": "Open Results",
      "hotspots": [
        {
          "x": 38.52242744,
          "y": 19.26229508,
          "w": 23.4828496,
          "h": 14.75409836
        }
      ],
      "note": "After running the SQL query, read the five rows returned by the filter and ordering in Results."
    }
  ]
}
```

```sql
SELECT name, count
FROM `babynames.names_2024`
WHERE assigned_sex_at_birth = 'M'
ORDER BY count DESC
LIMIT 5;
```

The Preview tab shows sample source rows, including values excluded by the query. In the console’s SQL editor, the example selects male birth records, sorts by count, and returns five names. The Results tab shows the rows selected by that specific job.

Capture credits ([Google BigQuery documentation](https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console), [Google screenshot guidance](https://about.google/brand-resource-center/guidance/)).

## Translating technical picks into executive rationale

When briefing non-technical executives at the travel company, avoid database jargon and lead directly with business capabilities:

```text
System                 Product picked         One-line business justification
---------------------  ---------------------  ----------------------------------------------------
Worldwide bookings     Spanner                Scales globally without splitting DBs by country
Mobile itinerary app   Firestore              Syncs seamlessly offline when travelers board flights
Flight telemetry feed  Bigtable               Ingests billions of sensor rows with ms reads
Finance (PostgreSQL)   AlloyDB for PostgreSQL Keeps PostgreSQL skills with faster live reporting
Regional back-office   Cloud SQL (MySQL)      Lowest friction, fully managed, zero OS patching
10-year BI warehouse   BigQuery               One serverless SQL hub for finance and marketing
Documents & images     Cloud Storage          Durable, low-cost object storage for any file size
```

Notice how separating **operational stores** from **analytical warehouses** prevents customer-facing latency spikes. Analysts running ten-year aggregation queries inside **BigQuery** never slow down live ticket checkouts processing inside **Spanner** or **Cloud SQL**.

## Deeper look: relational versus NoSQL trade-offs for leaders

Business leaders frequently ask why one database cannot cover every application. Each model optimizes fundamentally different workload physics:

- **Cloud SQL**: best default landing spot for existing MySQL, PostgreSQL, or SQL Server workloads running within a single region. Google Cloud manages automated backups, point-in-time recovery, OS patching, and optional high-availability failover across zones so small IT teams shed routine DBA maintenance immediately.
- **AlloyDB for PostgreSQL**: built for PostgreSQL applications that outgrew standard instance performance limits or need **hybrid transactional and analytical processing (HTAP)** without setting up complex overnight ETL pipelines. Teams retain full PostgreSQL compatibility and developer familiarity.
- **Spanner**: solves the hardest distributed-database problem: delivering **global horizontal scaling** *and* **strict relational SQL consistency** simultaneously. Retailers, banks, and booking platforms operating across continents rely on Spanner to avoid fragile manual database sharding across countries.
- **Bigtable**: trades rich SQL joins for raw throughput and **consistent single-digit millisecond latency** over petabytes of wide-column records. Time-series telemetry, IoT sensor ingestion, clickstreams, and real-time fraud feature stores thrive on Bigtable.
- **Firestore**: removes server administration completely for interactive **web and mobile apps**. Built-in real-time listeners push updates immediately to connected screens while automatic **offline persistence** keeps apps responsive inside subways, flights, or poor rural cellular coverage.

## Storage placement, backups, and data lifecycle integration

Database and object-storage choices work together as one coherent architecture. Operational records live in **Cloud SQL**, **AlloyDB**, **Spanner**, **Bigtable**, or **Firestore**; large binary attachments (receipts, PDFs, high-resolution images, video clips) belong inside **Cloud Storage** buckets referenced by lightweight pointers or URLs inside the database row. That pattern keeps database backups small, fast, and inexpensive while letting **Cloud Storage** handle durability, lifecycle tiering, and CDN delivery.

Across every choice, confirm **regional residency** and **high availability** settings match regulatory requirements and customer expectations before moving live traffic. Managed replication handles hardware failures cleanly, yet accidental deletions or schema errors still call for automated scheduled backups tested regularly inside isolated recovery projects.

## Why managed data services shorten time to market

Self-hosting database clusters on bare VMs ties up senior engineers on kernel updates, storage resizing, failover testing, and midnight paging. Adopting **fully managed** and **serverless** Google Cloud data services shifts that undifferentiated toil back to Google, letting internal teams invest time in better customer experiences, faster analytical reporting, and clean AI-ready data pipelines.

When auditing existing applications before migration, record four quick facts per database: **total size**, **peak transactions per second**, **acceptable downtime**, and **engine compatibility**. Those four measurements resolve almost every selection debate between Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, and BigQuery cleanly without prolonged proofs of concept. Review those picks annually as user counts, geographic footprints, and analytics expectations expand.

Always confirm **export and interoperability paths** alongside database selection. Standard SQL engines (**Cloud SQL**, **AlloyDB**, **Spanner**, **BigQuery**) connect smoothly with existing BI platforms, migration tooling, and disaster-recovery pipelines, lowering long-term switching cost while letting teams focus on customer value instead of custom storage adapters. Consistent documentation keeps operational handoffs clean as workloads grow.

:::predict A developer suggests storing 5 MB hotel hero images directly inside a Cloud SQL PostgreSQL column and running 10-year marketing aggregations against that same production instance. What are the two better alternatives?
Move all media files into **Cloud Storage** (saving only object URLs or metadata inside Cloud SQL), and replicate historical sales records into **BigQuery** so analytical reports run on a serverless data warehouse without burdening live customer transactions.
:::

:::warning Avoid over-buying Spanner or misusing BigQuery for OLTP
**Spanner** excels at global multi-region horizontal scale; picking it for a modest regional CRM adds unnecessary cost and complexity when **Cloud SQL** fits cleanly. Conversely, never use **BigQuery** as a live transactional checkout database.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-2.2
Memorize the clean trigger phrase for every product: **Cloud SQL** (managed MySQL/PostgreSQL/SQL Server), **AlloyDB** (high-performance PostgreSQL + mixed analytics), **Spanner** (global horizontal relational scale), **Bigtable** (massive low-latency NoSQL time-series/IoT), **Firestore** (serverless NoSQL docs + offline mobile sync), **BigQuery** (serverless SQL data warehouse), and **Cloud Storage** (unstructured object storage).
:::
