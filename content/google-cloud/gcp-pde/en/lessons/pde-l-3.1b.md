---
id: pde-l-3.1b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.1]
lang: en
title: "Storage trade offs: consistency, query shape, scale and cost patterns"
summary: "Consistency sits on a priced spectrum from strong to eventual. Indexes, row keys, and partitions each make different questions cheap. Every store hits a ceiling first; name it in the design. Billing units follow mechanics and belong in selection. Splitting stores by trade off beats stretching one store across all shapes."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/postgres/introduction
    title: "Cloud SQL for PostgreSQL introduction (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud SQL"]
  - url: https://cloud.google.com/firestore/docs
    title: "Firestore documentation (Google Cloud)"
    checked: 2026-12-10
    expect: ["Firestore"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A marketplace grows from one region to nine countries. Product catalogue reads explode, seller payouts must never double pay, and the analytics team wants joins the operational database cannot serve. The old single database now shows every trade off at once: strong consistency where money moves, eventual reads where catalogue staleness is acceptable, and analytical load hurting transactional latency when both share one box. The architect must split stores by trade off and explain each split in terms of query shape, scale ceiling, and cost pattern.
:::

## What you need to know

### Consistency is a spectrum with prices

Strong consistency guarantees every read sees the latest committed write, which money movement and invariant checks require. Eventual consistency allows replicas to converge over time, which catalogue reads and session data usually accept. Spanner provides external consistency globally at a premium. Cloud SQL provides strong consistency within a regional primary with read replicas that lag. Bigtable and Firestore offer configurable consistency behaviours suited to keyed and document workloads. The trade off is latency, cost, and operational shape against correctness risk. Exam stems phrase the requirement as must never double pay, may be minutes stale, or must survive a regional outage. Each phrase selects a point on the spectrum. Paying for global strong consistency on catalogue data wastes money the stem will complain about. Accepting eventual consistency for payouts creates the incident the stem describes.

### Query shape decides indexing economics

Relational stores index secondary keys so joins and filters stay fast, and the bill arrives as write amplification and storage. Wide column stores index by row key design, so queries must be designed around known access paths, and ad hoc questions become scans. Warehouses invert the model: columnar scans over partitions make analytical questions cheap without indexes, while point transactions become awkward. Firestore documents favour fetching whole aggregates by path, while cross document joins push work to the client or to a warehouse export. Selecting a store therefore means selecting which questions are cheap forever and which become projects. The marketplace catalogue query by identifier is cheap in a keyed store. The analyst question by seller and month is cheap in the warehouse. Forcing either store to answer both shapes evenly is the expensive compromise exams punish.

### Scale ceilings arrive suddenly

Each family scales differently. Relational primaries scale vertically and with read replicas until write throughput or hot rows cap growth. Bigtable scales by splitting ranges across nodes, provided row keys distribute load instead of concentrating it. Spanner scales writes globally through its distributed design, with cost following usage. Warehouse scans scale by partitioning effort across the fleet, provided queries prune. Filestore and object storage scale capacity independently of query shape. The planning task is to name the ceiling each workload will hit first: write rate, hot key, scan bytes, or file count. Exam stems mention growth multipliers and regional expansion for this reason. The answer that names the ceiling and the splitting or partitioning strategy that raises it beats the answer that merely promises scalability.

### Cost patterns follow the mechanics

Storage cost is never only gigabytes. Transactional stores bill for instance capacity and storage, including replicas and backups. Key value stores bill for nodes and operations at throughput. Warehouses bill for bytes scanned or reserved slots plus storage. Object stores bill per gigabyte month by class, with retrieval charges on cold classes. A design that ignores the billing unit invites a surprise invoice in the stem sequel. Hot partition scans in a warehouse, idle always on clusters for batch work, and cross region replication for data that tolerates delay are the recurring waste patterns. The optimisation lessons later in this course develop the controls. At selection time, the duty is simpler: match the billing unit to the workload rhythm. Bursty batch work wants capacity that exists during the run. Steady transactional work wants provisioned capacity sized to peak with headroom.

### Hot partitions and skew as scale ceilings

Scale ceilings often arrive as skew rather than total volume. A popular seller, a celebrity post, or a regional event concentrates writes and reads onto one range, partition, or shard while neighbours idle. Row key design in wide column stores must salt or hash time series keys so load spreads across ranges. Warehouse clustering and partitioning suffer analogous skew when one account dominates a partition, and query costs follow the heavy slice. Relational primaries feel skew as hot rows and lock contention that vertical scaling postpones briefly. Monitoring per key and per partition distributions reveals skew before it headlines an outage. Exam stems mention one customer, store, or region causing disproportionate load for this reason. The remedies are distribution aware: key design, partition granularity, caching for hot reads, and workload isolation for heavy tenants. Total capacity numbers hide skew. Distribution metrics expose it while remedies still cost little.

## How it works in practice

The marketplace keeps payouts in Cloud SQL with a regional high availability configuration, serves catalogue reads from a keyed store, and exports orders nightly to BigQuery for analysis. The gcloud call below creates the payouts instance, regionally configured, as the transactional anchor of the split.

```bash
gcloud sql instances create payouts-prod \
  --project=data-prod-01 \
  --region=us-central1 \
  --database-version=POSTGRES_15 \
  --cpu=4 \
  --memory=16GiB \
  --availability-type=regional
```

Payout transactions keep strong consistency where double payment is unacceptable, catalogue reads scale by key range without touching the transactional primary, and analysts stop scanning the order database because nightly exports feed the warehouse. Each store now operates inside the trade off it was chosen for. The design discussion in review focuses on ceilings: payout write rate per region, catalogue hot ranges, and warehouse bytes scanned per report, each with a named owner watching it.

Analysing marketplace hot spots, the team finds one seller generating forty percent of catalogue reads from a single key range. The read path adds a cache for hot items and the write path spreads new inventory keys with a prefix component, flattening range load within a week. Warehouse reports for the same seller move to a dedicated serving table so its scans stop dominating shared partitions. Skew becomes a named metric with an owner rather than a recurring mystery at peak events.

### Comparison

| Trade off axis | Strong consistency end | Eventual or scan end |
| --- | --- | --- |
| Correctness need | Payouts and invariants | Catalogue and clickstream |
| Query economics | Indexed joins and point transactions | Partition pruned analytical scans |
| Scale mechanism | Regional primary or global design | Range splits and scan parallelism |
| Billing unit | Provisioned instance capacity | Nodes, operations, or bytes scanned |

Place each workload on all four rows before choosing a product. Disagreement between rows signals a split design.

:::warning Common pitfalls
- Buying global strong consistency for staleness tolerant catalogue reads.
- Accepting eventual consistency for money movement and invariants.
- Designing row keys that concentrate load on one hot range.
- Ignoring the billing unit until the invoice arrives.
- Running analytical scans against the transactional primary at peak hours.
:::

:::exam-lens Exam focus
- Price consistency against correctness risk per workload.
- Choose stores by which query shapes must stay cheap.
- Name the first scale ceiling and the mechanism that raises it.
- Match billing units to workload rhythm at selection time.
:::

:::predict The catalog accepts occasional stale product descriptions, but inventory decrement must never oversell and the current key design shows a single hot range during launches. Which consistency and key decision should the design record?
Use a consistency choice appropriate to the catalog’s staleness tolerance, preserve strong invariant protection for inventory, and review key distribution to spread launch traffic. One global consistency setting does not satisfy both workloads, and the hot-range evidence calls for key redesign.
:::

## Summary

- Consistency sits on a priced spectrum from strong to eventual.
- Indexes, row keys, and partitions each make different questions cheap.
- Every store hits a ceiling first; name it in the design.
- Billing units follow mechanics and belong in selection.
- Splitting stores by trade off beats stretching one store across all shapes.
