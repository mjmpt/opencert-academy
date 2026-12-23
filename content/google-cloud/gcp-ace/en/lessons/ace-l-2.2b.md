---
id: ace-l-2.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: en
title: "Choosing a database: Cloud SQL, Spanner, Firestore, Bigtable and BigQuery"
summary: "Match a data requirement to the correct managed database or analytics service and create the first instance."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["spanner"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["firestore"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigtable"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
Four teams ask for a database in the same week. Orders needs a relational database with transactions for a web shop that runs in one region. A global ledger needs strong consistency across continents. A mobile app needs flexible documents with offline sync. An analytics group wants to query 20 TB of clickstream logs with SQL, and an IoT team needs to ingest millions of sensor writes per second and read them by key. You have to pick a service for each.
:::

## Comparing Google Cloud database services

### The decision in one table

| Service | Type | Scales | Good for | Not for |
|---|---|---|---|---|
| Cloud SQL | Relational (MySQL, PostgreSQL, SQL Server) | Vertically, read replicas | Typical web apps, lift-and-shift | Global scale writes |
| AlloyDB for PostgreSQL | Relational, PostgreSQL-compatible | Vertically, read pools | Demanding PostgreSQL and analytics-heavy workloads | Very small apps |
| Spanner | Relational, horizontally scalable | Horizontally, global | Global consistent transactions, very high scale | Small simple apps |
| Firestore | Document (NoSQL) | Automatically | Mobile and web apps, flexible schema, offline sync | Heavy relational joins |
| Bigtable | Wide-column NoSQL | Horizontally by nodes | Time series, IoT, very high throughput by row key | Ad hoc SQL, transactions across rows |
| BigQuery | Serverless data warehouse | Automatically | SQL analytics over huge datasets | Low-latency row transactions |

A useful first split: is the workload **transactional (OLTP)** or **analytical (OLAP)**? Transactional systems read and write small records quickly and need consistency. Analytical systems scan large volumes to answer questions. BigQuery is analytical. Cloud SQL, Spanner and Firestore are transactional. Bigtable is a high-throughput key-value style store.

### Cloud SQL

**Cloud SQL** is managed MySQL, PostgreSQL or SQL Server. Google handles patching, backups and failover, and you manage schema and queries. For high availability, enable the **high availability** option, which places a standby in another zone of the same region with synchronous replication and automatic failover. **Read replicas** offload reads and can be in other regions, but they are not automatic failover targets for the primary. Storage can grow automatically, but compute is scaled up or down by changing the machine size, which causes a short restart.

### Spanner

**Spanner** is a relational database that scales horizontally and offers strong consistency, including across regions, with SQL and schemas. You size it by processing units or nodes and choose a configuration that is regional or multi-regional. Choose it when a relational model must scale beyond what one Cloud SQL primary can handle, or when users on several continents need consistent writes.

### Firestore

**Firestore** is a serverless document database. Data is stored in collections of documents with flexible fields. It has real-time listeners, offline support in client SDKs, and automatic scaling. Queries are indexed and must match available indexes. It is a strong fit for mobile applications and user profile data.

### Bigtable

**Bigtable** is a sparse, wide-column NoSQL store with very low latency and very high throughput. You design a **row key** that spreads load and supports your read pattern, such as sensor ID plus a reversed timestamp. It has no SQL joins and no multi-row transactions.

### BigQuery

**BigQuery** separates storage from compute, charges for stored data and for query processing (on-demand per bytes processed or by reserved capacity), and runs standard SQL. You load data in batches, stream it, or query it in place from Cloud Storage with external tables. **Partitioning** (usually by date) and **clustering** reduce the data a query scans, which is the main cost control.

## Match workload traits to the right database

Create the orders database as a highly available Cloud SQL for PostgreSQL instance with a private IP:

```bash
gcloud sql instances create orders-db \
  --database-version=POSTGRES_16 \
  --region=europe-west4 \
  --tier=db-custom-4-16384 \
  --availability-type=REGIONAL \
  --network=projects/net-hub-prod/global/networks/retail-vpc \
  --no-assign-ip \
  --backup-start-time=02:00 --enable-point-in-time-recovery

gcloud sql databases create orders --instance=orders-db
gcloud sql users create app --instance=orders-db --password="$(openssl rand -base64 24)"
```

`--availability-type=REGIONAL` enables the high availability standby. Put the generated password into Secret Manager, not into a script.

Create a Firestore database and a BigQuery dataset with a partitioned table:

```bash
gcloud firestore databases create --location=eur3 --type=firestore-native

bq --location=EU mk --dataset ecom-data-dev-4823:clickstream
bq mk --table --time_partitioning_field=event_date --clustering_fields=user_id \
  ecom-data-dev-4823:clickstream.events event_date:DATE,user_id:STRING,page:STRING
```

A Bigtable instance and table for the sensors:

```bash
gcloud bigtable instances create iot-sensors --display-name="IoT sensors" \
  --cluster-config=id=iot-c1,zone=europe-west4-a,nodes=3
cbt -instance=iot-sensors createtable readings
cbt -instance=iot-sensors createfamily readings m
```

### Mapping the five teams

| Team | Choice | Reason |
|---|---|---|
| Orders web shop | Cloud SQL (regional HA) | Standard relational, one region |
| Global ledger | Spanner multi-region | Strong consistency across continents |
| Mobile app | Firestore | Document model, offline sync |
| Clickstream analytics | BigQuery | Serverless SQL over terabytes |
| IoT sensors | Bigtable | High write throughput, key-based reads |

Migrating existing databases is covered by **Database Migration Service** for MySQL, PostgreSQL and other engines, which uses continuous replication to reduce cutover downtime.

### Operating the choice: connectivity, scaling and migration

Picking the service is half of the job. For Cloud SQL, connect applications through the **Cloud SQL Auth Proxy** or the language connectors, which use IAM-based authorization and encrypt traffic, instead of whitelisting public IP ranges. Private IP needs private services access, which reserves a range in your VPC for Google-managed services. The instance's maintenance window and the deny-maintenance period let you keep restarts away from busy days.

For scaling, the ladder is different per service. Cloud SQL scales up by changing the tier (a short restart) and out for reads with replicas. Spanner adds nodes or processing units while online. Firestore scales without action, though hot document writes are limited per second. Bigtable adds nodes online and rebalances. BigQuery scales compute behind the scenes, and for predictable cost you can buy reserved slots with an edition instead of paying per terabyte scanned.

When teams ask about moving an existing database, treat it as a separate decision. Database Migration Service handles homogeneous moves to Cloud SQL and AlloyDB with continuous replication and a controlled promotion. A heterogeneous move, for example from Oracle to PostgreSQL, adds schema conversion and application changes, so budget for testing. Use `bq load` or the BigQuery Data Transfer Service to land files and SaaS data in analytics, and keep operational databases out of analytical queries by replicating or exporting data into BigQuery.

Finally, remember licensing and compliance. SQL Server on Cloud SQL includes the license in its price, while bringing your own license to Compute Engine uses sole-tenant nodes for some rules. Customer-managed keys protect data at rest in Cloud SQL, Spanner, Bigtable, Firestore and BigQuery if policy needs your control of the key.

```oca-lab
{
  "id": "ace-l-2-2b-db-choice",
  "type": "branch",
  "title": "Select the right Google Cloud database or analytics service",
  "prompt": "Match each workload requirement to the recommended Google Cloud managed data service.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "A global payments ledger needs relational SQL schemas, strong ACID consistency across multiple continents, and horizontal write scaling. Which service fits?",
      "choices": [
        {
          "label": "Cloud Spanner",
          "next": "q2",
          "verdict": "best",
          "outcome": "Strong global consistency",
          "explain": "Spanner combines relational SQL with external consistency and horizontal multi-region scaling."
        },
        {
          "label": "Cloud SQL",
          "verdict": "avoid",
          "outcome": "Single-region write limit",
          "explain": "Cloud SQL is regional relational SQL without global horizontal write sharding."
        }
      ]
    },
    "q2": {
      "prompt": "An analytics team wants to run petabyte-scale SQL queries over historical sales Parquet exports with serverless pay-per-query billing. Which service fits?",
      "choices": [
        {
          "label": "BigQuery",
          "next": "q3",
          "verdict": "best",
          "outcome": "Serverless analytics warehouse",
          "explain": "BigQuery is designed for large-scale OLAP SQL analytics with separated storage and compute."
        },
        {
          "label": "Cloud Bigtable",
          "verdict": "avoid",
          "outcome": "Built for low-latency HBase/NoSQL",
          "explain": "Bigtable serves high-throughput key-value time-series workloads, not ad-hoc SQL BI analytics."
        }
      ]
    },
    "q3": {
      "prompt": "An IoT fleet streams 200,000 sensor readings per second requiring single-digit millisecond key lookups by device ID and timestamp. Which service fits?",
      "choices": [
        {
          "label": "Cloud Bigtable",
          "verdict": "best",
          "outcome": "Low-latency wide-column scale",
          "explain": "Bigtable excels at massive time-series and IoT ingestion with single-digit millisecond latency."
        },
        {
          "label": "Firestore",
          "verdict": "avoid",
          "outcome": "Better for app document sync",
          "explain": "Firestore targets mobile/web document data models rather than extreme IoT wide-column throughput."
        }
      ]
    }
  }
}
```

## Operational gotchas to watch for

- **Using Cloud SQL when global scale is a hard requirement.** A single primary has limits. Spanner is the horizontally scalable relational option.
- **Using BigQuery as an application database.** It is built for analysis, not for thousands of single-row updates per second.
- **Treating read replicas as high availability.** Enable the HA option for failover and use replicas for read scaling.
- **A bad Bigtable row key.** Sequential keys such as timestamps cause hotspots. Add a prefix that spreads writes.
- **Unpartitioned BigQuery tables.** Full scans cost more and run slower.
- **Public IP on a database.** Prefer private IP and the Cloud SQL Auth Proxy or connectors.

:::exam-lens What the exam tests
- Choose a database from workload type, scale, consistency and query style.
- Know what the HA option does and what a read replica does not do.
- Know how to cut BigQuery cost with partitioning, clustering and query limits.
- Recognise Bigtable row-key design as the key to performance.
- Create instances with basic gcloud, bq and cbt commands.
:::
