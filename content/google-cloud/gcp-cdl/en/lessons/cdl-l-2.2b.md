---
id: cdl-l-2.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: en
title: "\"Cloud Storage classes, Autoclass and moving databases to Google Cloud\""
summary: "How Standard, Nearline, Coldline and Archive trade storage price against access, what Autoclass does, and the ways to migrate or modernize an existing database."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Nearline", "Coldline", "Archive", "30-day", "90-day", "365-day"]
  - url: https://cloud.google.com/storage/docs/autoclass
    title: "Autoclass (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Autoclass"]
  - url: https://cloud.google.com/database-migration/docs/overview
    title: "Database Migration Service overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Database Migration Service", "minimal downtime"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A law firm keeps every case file for at least seven years. New files are opened daily by lawyers. Files from closed cases are opened a few times a year for appeals. Files older than three years are almost never touched, but must be kept. The firm also runs its billing system on a self-managed MySQL server in its office, and the server's warranty ends next quarter. The IT manager has two tickets: "Cut the storage bill without losing anything" and "Move billing off the old server with as little downtime as possible."

## What you need to know

### Storage classes in Cloud Storage

Every object in Cloud Storage has a **storage class**. All classes have the same high durability and the same low-latency access: you read an Archive object as fast as a Standard one. What changes is the price model and the availability target.

+ **Standard**: no minimum storage duration and no retrieval fee. Best for "hot" data that is read often, such as active case files, website content or data being analyzed.
- **Nearline**: lower storage price, a retrieval fee, and a **30-day minimum storage duration**. For data read about once a month or less, such as recent backups.
- **Coldline**: lower again, higher retrieval cost, a **90-day minimum storage duration**. For data read about once a quarter, such as disaster recovery copies.
- **Archive**: the lowest storage price, the highest access cost, and a **365-day minimum storage duration**. For data kept for legal or long-term reasons and read less than once a year.

The minimum duration means you pay for at least that many days even if you delete or move the object sooner.

| Class | Minimum storage duration | Typical access | Example |
|---|---|---|---|
| Standard | None | Frequent | Active case files |
| Nearline | 30 days | About monthly | Last month's backups |
| Coldline | 90 days | About quarterly | Closed case files |
| Archive | 365 days | Less than yearly | Files kept for legal retention |

### The cost tradeoff

Colder classes cost less to store and more to read. Putting frequently read data in Archive costs more, not less, because of retrieval and operation charges. The right class depends on how often the data is actually read.

### Lifecycle rules and Autoclass

You can set the class per object, or let rules do it:

+ **Object Lifecycle Management** applies rules you write, such as "move to Coldline after 365 days" or "delete after seven years".
- **Autoclass** lets Cloud Storage manage the class for you. It moves objects that are not accessed to colder classes over time, and moves an object back to Standard when it is read. It fits buckets where access patterns are unknown or mixed.

Use lifecycle rules when you know the pattern and have a retention policy. Use Autoclass when you do not know the pattern and want Google to optimize for you.

### Ways to move a database

The exam guide asks how an organization can **migrate or modernize** a database. There are three common paths:

1. **Lift and shift to a VM**: install the same database engine on Compute Engine. Fastest, but you still patch and back it up.
2. **Move to a managed service with the same engine**: for example MySQL to Cloud SQL for MySQL, or PostgreSQL to AlloyDB or Cloud SQL for PostgreSQL. Google handles operations; the application barely changes.
3. **Modernize to a different database**: for example from a commercial database to PostgreSQL-compatible AlloyDB, or to Spanner for global scale. More work, more long-term benefit.

### Database Migration Service

**Database Migration Service** moves databases into Google Cloud with minimal downtime. It supports:

+ **Homogeneous migrations**: same engine family, such as MySQL to Cloud SQL for MySQL, or PostgreSQL to AlloyDB for PostgreSQL.
- **Heterogeneous migrations**: different engines, such as Oracle to PostgreSQL. It helps convert schemas and code, with Gemini-powered conversion features.

It works by copying the existing data and then continuously replicating changes, so the source stays live until a short cutover.

| Path | Effort | Operations after | When it fits |
|---|---|---|---|
| Database on a VM | Low | You run it | Unsupported version, quick exit from hardware |
| Same engine, managed | Low to medium | Google runs it | Standard MySQL, PostgreSQL, SQL Server |
| New engine (modernize) | High | Google runs it | Cut licensing costs, need new scale or features |

## How it works in practice

The IT manager writes both plans in one change request.

```text
CR-2208  Case files and billing database
Part A: storage
  Bucket: firm-case-files (region: europe-west2)
  New files: Standard
  Lifecycle rules:
    age 365 days   -> Coldline
    age 1095 days  -> Archive
    age 2555 days  -> delete (7-year retention), legal hold excluded
  Bucket: firm-scans-misc  -> Autoclass on (access pattern unknown)
Part B: billing database
  Source: MySQL 8.0 on office server
  Target: Cloud SQL for MySQL, high availability on
  Tool: Database Migration Service (homogeneous, continuous)
  Steps: full copy -> continuous replication -> test reports
         -> freeze writes 18:00 Friday -> promote -> repoint app
  Expected downtime: minutes during cutover
```

### Why these choices

Active files stay in Standard because lawyers open them every day. After a year most case files go quiet, so Coldline saves money while staying readable at once if an appeal arrives. After three years, Archive is the cheapest place to meet the retention rule. A bucket of mixed scans with no clear pattern gets Autoclass.

For billing, the firm keeps MySQL, so a homogeneous migration to Cloud SQL is the lowest-risk path. Google takes over backups, patches and failover. The application connection string is the main change.

### Checking the bill

Next month the storage report shows most bytes in Coldline and Archive. The firm also stops paying for the old server's support contract. The modernization option (moving billing to a different engine) is noted for a later review, not done now.

## Common pitfalls

+ **Assuming Archive is slow to read.** In Cloud Storage, all classes have low-latency access; the difference is price and minimum duration.
- **Ignoring minimum storage durations.** Moving or deleting an object early still charges the remaining days.
- **Putting frequently read data in a cold class.** Retrieval fees can cost more than the storage saved.
- **Rewriting a database when a managed move would do.** Start with the least risky path that meets the goal.
- **Planning a long outage for migration.** Continuous replication lets the source stay live until a short cutover.

## Exam focus

+ Choose Standard, Nearline, Coldline or Archive from access frequency and retention.
- Recall the 30, 90 and 365 day minimum storage durations.
- Explain when Autoclass is better than hand-written lifecycle rules.
- Describe the paths to migrate or modernize a database and what Database Migration Service does.

## Summary

+ Storage classes trade storage price against access cost; durability is the same.
- Nearline, Coldline and Archive have 30, 90 and 365 day minimum durations.
- Lifecycle rules apply known policies; Autoclass manages classes automatically.
- Databases can move to a VM, to a managed service with the same engine, or to a new engine.
- Database Migration Service supports homogeneous and heterogeneous migrations with minimal downtime.
