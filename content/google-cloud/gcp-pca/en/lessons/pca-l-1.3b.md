---
id: pca-l-1.3b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: en
title: "Choosing storage and databases on Google Cloud"
summary: "How to select object, file, block and database services: Cloud Storage classes and locations, Filestore, persistent disks, Cloud SQL, AlloyDB, Spanner, Firestore, Bigtable, Memorystore and BigQuery, by access pattern and scale."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Cloud Storage storage classes"
    checked: 2026-11-24
    expect: ["nearline", "coldline"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview"
    checked: 2026-11-24
    expect: ["spanner"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview"
    checked: 2026-11-24
    expect: ["bigtable"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview"
    checked: 2026-11-24
    expect: ["firestore"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview"
    checked: 2026-11-24
    expect: ["alloydb"]
  - url: https://cloud.google.com/filestore/docs/overview
    title: "Filestore overview"
    checked: 2026-11-24
    expect: ["filestore"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Global checkout service evaluates Spanner, Cloud SQL, and Bigtable
A connected-car company collects telemetry from 2 million vehicles every 10 seconds, keeps customer accounts and subscriptions, stores over-the-air software images, runs a global parts-ordering system, and lets data scientists analyze five years of driving data. The current platform puts everything in one large PostgreSQL database that is failing under load. The architect must choose the right storage service for each type of data.
:::

## Match object, relational, analytical, and NoSQL storage services

### Storage types

- **Object storage (Cloud Storage)**: files and blobs of any size accessed by key over APIs. Highly durable, scales without limit. Classes: **Standard** (frequent access), **Nearline** (about once a month, 30-day minimum), **Coldline** (about once a quarter, 90-day minimum) and **Archive** (about once a year, 365-day minimum). Locations: regional, **dual-region** or **multi-region**.
- **File storage (Filestore)**: managed NFS shares for applications that need a POSIX file system, such as content management, rendering or lift-and-shift apps.
- **Block storage (Persistent Disk and Hyperdisk)**: disks for VMs, zonal or regional, with performance tiers.

### Databases

| Service | Model | Strengths | Typical use |
|---|---|---|---|
| Cloud SQL | Relational (MySQL, PostgreSQL, SQL Server) | Managed, familiar, HA in a region | Line-of-business apps, web apps |
| AlloyDB for PostgreSQL | Relational, PostgreSQL compatible | High performance, analytics acceleration | Demanding PostgreSQL workloads |
| Spanner | Relational, horizontally scalable, strongly consistent, multi-region | Global transactions, very high availability | Global inventory, financial ledgers |
| Firestore | Document database, serverless | Mobile and web apps, real-time sync, offline | User profiles, app data |
| Bigtable | Wide-column NoSQL | Very high throughput, low latency at huge scale | Time series, IoT, ad tech |
| Memorystore | In-memory (Redis, Valkey, Memcached) | Sub-millisecond reads | Caching, sessions, leaderboards |
| BigQuery | Serverless data warehouse | SQL analytics over petabytes | Reporting, BI, ML on data |

### How to choose

Ask in order:

1. **Is it analytics over large historical data?** BigQuery.
2. **Is it files or blobs?** Cloud Storage (or Filestore if it needs a file system).
3. **Does it need relational transactions?** Cloud SQL for regional scale; AlloyDB for high-performance PostgreSQL; Spanner for horizontal scale or multi-region strong consistency.
4. **Is it huge-volume key access with low latency (time series, IoT)?** Bigtable.
5. **Is it document data for apps, with real-time sync?** Firestore.
6. **Is it a cache?** Memorystore.

Also consider consistency (strong versus eventual), latency targets, data size and growth, query patterns (key lookups, ranges, joins, full scans), availability needs and cost model.

### Locations and data residency

Pick regional storage for data residency and lowest latency to compute in one region; dual-region for higher availability with control of the two regions; multi-region for global content. Databases like Spanner offer regional, dual-region and multi-region configurations with different availability SLAs.

### Consistency, latency and cost together

Three properties often decide between two plausible stores:

- **Consistency**: Spanner and Cloud SQL give strong transactional consistency; Bigtable offers strong consistency within a cluster and eventual consistency between replicated clusters; Firestore gives strong consistency for reads and queries. If a scenario says "users must never see stale stock levels", that rules out eventual designs for that data.
- **Latency**: Memorystore answers in under a millisecond, Bigtable in single-digit milliseconds at very high throughput, relational databases in milliseconds for indexed queries, and BigQuery in seconds for analytical scans. Match the store to the latency the user or process needs.
- **Cost model**: Cloud SQL, AlloyDB, Spanner and Bigtable charge for provisioned capacity (with autoscaling options), Firestore and BigQuery on-demand charge mostly for operations or bytes processed, and Cloud Storage charges for storage plus operations and retrieval in colder classes. A workload with spiky, low average usage may be cheaper on a serverless model; a steady heavy workload is often cheaper on provisioned capacity with commitments.

Write the three properties next to each dataset in the design. They explain the choice better than product names alone.

```oca-lab
{
  "id": "pca-l-1-3b-storage-choice",
  "type": "branch",
  "title": "Select the right Google Cloud storage or database",
  "prompt": "Match workload access patterns to the optimal managed data service.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "start": "kind",
  "nodes": {
    "kind": {
      "prompt": "You need petabyte-scale SQL analytics over append-only event logs with serverless scaling. Which service fits?",
      "choices": [
        {
          "label": "BigQuery",
          "next": "oltp",
          "verdict": "best",
          "outcome": "Serverless SQL analytics scale smoothly across petabytes",
          "explain": "BigQuery is Google Cloud's serverless enterprise data warehouse."
        },
        {
          "label": "Cloud SQL (MySQL)",
          "verdict": "avoid",
          "outcome": "Single-instance relational limits bottleneck petabyte analytics",
          "explain": "Cloud SQL targets OLTP workloads, not petabyte analytical scans."
        }
      ]
    },
    "oltp": {
      "prompt": "Next, a regional e-commerce backend needs low-latency, single-row time-series writes at huge throughput. Which fits?",
      "choices": [
        {
          "label": "Cloud Bigtable",
          "verdict": "best",
          "outcome": "Single-digit ms latency at massive wide-column scale",
          "explain": "Bigtable handles high-throughput NoSQL time-series and IoT workloads."
        },
        {
          "label": "Cloud Storage Archive",
          "verdict": "avoid",
          "outcome": "Not designed for low-latency mutable database reads/writes",
          "explain": "Archive object storage targets infrequent compliance retention."
        }
      ]
    }
  }
}
```

## Choose consistency, latency, and scale characteristics accurately

The architect's storage map for the connected-car platform:

| Data | Volume and pattern | Choice | Reason |
|---|---|---|---|
| Vehicle telemetry | 200,000 writes per second, read by vehicle and time range | Bigtable, row key `vehicleId#reverseTimestamp` | Huge write throughput, fast range scans |
| Accounts and subscriptions | Relational, moderate volume, one region | Cloud SQL for PostgreSQL with HA | Familiar, managed, transactional |
| Global parts ordering | Transactions from three continents, strong consistency on stock | Spanner multi-region | Global consistent transactions |
| Software images | Large files, downloaded worldwide | Cloud Storage multi-region with Cloud CDN | Durable, global distribution |
| Five years of driving data | Petabytes, analytical SQL | BigQuery, partitioned by date, clustered by vehicle model | Serverless analytics |
| Mobile app user settings | Documents, offline sync | Firestore | Mobile SDKs, real-time updates |
| API cache | Hot reads | Memorystore | Sub-millisecond latency |

Telemetry also streams to BigQuery through Pub/Sub and Dataflow for analytics. A Bigtable table with a garbage collection rule keeps raw telemetry for 90 days:

```bash
cbt -instance=telemetry createtable vehicle_metrics families=m:maxage=90d
```

The old PostgreSQL database keeps only accounts and subscriptions after migration.

Map every workload by four criteria first: structured vs unstructured, transactional vs analytical, regional vs global strong consistency, and target read/write latency.

:::predict Which managed database offers global strong consistency and horizontal write scaling for relational SQL workloads?
Cloud Spanner combines relational SQL semantics and ACID transactions with horizontal global scale and external consistency.
:::

:::warning Avoid placing high-frequency transactional OLTP updates in BigQuery
- **One database for every workload.** Different access patterns need different engines.
- **Spanner for a small regional app.** It is excellent at scale but costs more than Cloud SQL for simple needs.
- **Bigtable with sequential row keys.** Timestamps first create hotspots. Design keys that spread writes.
- **Cloud Storage classes chosen by price only.** Retrieval costs and minimum storage durations apply to colder classes.
- **Running analytics on the OLTP database.** Heavy queries slow transactions. Use BigQuery.
- **Ignoring data residency.** Multi-region locations may store data outside a required country.

- **Choosing a database without a migration path.** Moving from one engine to another later is expensive. Check how the data will grow over three to five years and pick a store that scales with it, or plan the migration point in advance.
:::

:::exam-lens Pick the exact Google Cloud storage or database for each access pattern
- Choose between object, file and block storage, and Cloud Storage classes and locations.
- Select Cloud SQL, AlloyDB, Spanner, Firestore, Bigtable, Memorystore or BigQuery from access pattern, scale and consistency.
- Consider latency, availability, residency and cost in storage choices.
- Design Bigtable row keys and BigQuery partitioning at a basic level.

Key takeaways:

- Match storage to access pattern: objects, files, blocks, relational, document, wide-column, cache, analytics.
- Cloud Storage classes trade storage price against access cost and minimum duration.
- Cloud SQL and AlloyDB for regional relational needs, Spanner for global scale and consistency.
- Bigtable for massive key-based throughput, Firestore for app documents, BigQuery for analytics.
- Location choices balance availability, latency and residency.
:::
