---
id: awsdeng-l-015
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-3
lang: en
title: Shape DynamoDB entities for related reads
summary: Compare relational modeling with DynamoDB item collections, indexes, and deliberate duplication.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/data-modeling.html
  title: Data modeling for DynamoDB tables
  checked: '2026-12-13'
  expect:
  - high cardinality and horizontally scalable attribute as a partition key
  - secondary indexes are often needed to support additional query patterns
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-modeling-nosql.html
  title: Best practices for modeling data in DynamoDB
  checked: '2026-12-13'
  expect:
  - identify the access patterns
  - Single-table design works well when entities have high access correlation and similar operational characteristics
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional equipment rental company is moving reservation data from a relational database to DynamoDB. The dispatch application must show a reservation and its line items together, while an operations report finds reservations by branch and day. The migration team needs to choose between joins, duplicated attributes, and indexes without creating a design that requires table scans.
:::

## What you need to know

### Translate relationships into requested reads

A relational schema captures entities and relationships, then joins rows to answer questions. DynamoDB is a key-value and document database. Its data model should make required reads efficient through keys. Begin by writing down each operation with its input and result: get one reservation by its identifier, list its items, or list a branch's reservations for a date. Identify which operations need low latency, which are occasional reports, and how much data each can return.

Do not begin with a table for every noun or with one large table by default. A single-table design can store several entity types when they share useful access patterns. Separate tables can be simpler when entities have different permissions, retention, or scaling needs. Both are valid modeling choices. The access patterns and operational boundaries decide which fits.

### Use sort keys to group related entities

A composite primary key contains a partition key and sort key. Items with the same partition key form an item collection, and the sort key can distinguish their types or order them. For a reservation, the partition key might be `RESERVATION#r-782`. A sort key of `META` can identify the summary; values beginning `LINE#` can represent individual line items. One `Query` for the partition key can retrieve the collection, and a sort-key condition can narrow the results.

The partition key is required for a `Query`. A sort key does not provide a global index over all items. If the application needs to find reservations from a branch and date without knowing a reservation ID, it needs another key path, such as a global secondary index. A `Scan` reads across the table and applies a filter after reading items. Filters do not turn an unknown-key lookup into a key-based query. Use scans for controlled administrative or analytical work only when their read cost and scope are acceptable.

### Choose duplication with ownership in mind

DynamoDB designs often duplicate a small attribute to avoid a join at request time. A reservation item might repeat `branch_id` and `service_day`, allowing a branch-day index to locate it. This is safe only when the system has a clear owner for updates. If the branch changes, every duplicated copy and index key must be updated consistently. Decide whether the value is authoritative on the reservation summary, copied onto line items, or derived in a read model.

A normalized relational model reduces duplicate values, but each read can require joins. In DynamoDB, prefer the smallest intentional duplication that meets response needs. Avoid copying large or frequently changing structures without a propagation plan.
### Indexes represent alternate access patterns

A global secondary index can use a different partition key and sort key from the base table. A local secondary index uses the base table partition key and a different sort key. An index can project selected attributes so queries can return useful data without an extra base-table read. Projection increases index storage and affects which attributes are available from the index. Index design should name the query it supports and the expected write and read behavior.

A branch-day index could use `BRANCH#b-19` as its partition key and `DAY#2026-12-13#RESERVATION#r-782` as its sort key. That query is useful only if the distribution of branches and request volume is suitable. A very busy branch can concentrate traffic. Test realistic key distributions, not just average rates. An index is not free: writes that affect indexed attributes must maintain index entries, and the index consumes storage and throughput resources.

### Keep the operational contract explicit

For each entity, document key formats, attribute types, required and optional fields, and update ownership. Specify whether absence means unknown, not applicable, or removed. If a data lake export or stream carries these items to another system, include an entity discriminator and stable meaning for each attribute. A flexible item shape does not remove the need for a contract. Downstream consumers need to distinguish a reservation summary from a line item.

## How it works in practice

The rental company lists three access patterns: retrieve a reservation with its line items, locate reservations for a branch and day, and retrieve one reservation's audit events by time range. The team draws a key map before migrating records:

```text
Base table
PK                         SK                                      entity
RESERVATION#r-782          META                                    Reservation
RESERVATION#r-782          LINE#01                                 ReservationLine
RESERVATION#r-782          LINE#02                                 ReservationLine
RESERVATION#r-782          EVENT#2026-12-13T10:20:00Z#e-091        AuditEvent

GSI1
GSI1PK                     GSI1SK
BRANCH#b-19                DAY#2026-12-13#RESERVATION#r-782
```

The data team follows this design review:

1. Confirm that every reservation has a stable reservation ID. Use it in the base partition key so a direct lookup does not depend on branch or date.
2. Put reservation summary and bounded line items in one item collection. Choose sort-key prefixes that are unambiguous and support the needed prefix or range condition. Keep the event identifier as a tie breaker when timestamps can match.
3. Query the collection by its known partition key. For audit events, request only the `EVENT#` range. Do not query solely by timestamp because the base table has no global timestamp key.
4. Add branch and day attributes to the reservation summary, then populate GSI1 key attributes for the branch-day report. Query by the exact branch key and a date range in the sort key when the report needs multiple days.
5. Project only attributes the branch report actually returns. If the report needs full line-item data, retrieve the reservation IDs from the index and fetch the corresponding collections as a separate step.
6. Run a test with a busy branch, a quiet branch, days with no reservations, and the expected number of reservations. Check response size, consumed capacity, throttling, and index maintenance during writes.
7. Define how corrections work. If a reservation moves to another branch or date, update its GSI key attributes and decide whether audit history records the change. Verify the old index entry is no longer returned.
8. Reconcile migrated records against the source system by count and selected reservation IDs. Include empty item collections, duplicate line numbers, and malformed dates in the migration test.

| Access pattern | Key path | Expected result | Review point |
| --- | --- | --- | --- |
| Reservation by ID | Base partition key `RESERVATION#id` | Summary and related items | Confirm collection size is bounded |
| Line items for reservation | Base partition key plus `LINE#` sort-key prefix | Item rows for one reservation | Define line ordering and uniqueness |
| Reservations by branch and day | GSI1 branch partition and day sort key | Reservation summaries | Test hot branches and index write costs |
| Audit events for reservation | Base partition key plus event time range | Events for one reservation | Define time format and tie breaker |

:::predict The reservation page needs one agreement and its equipment lines. Another page needs all reservations for an item over a date range. What should the designer write down before choosing keys?
For each read, list the identifiers available at request time, the required ordering and the maximum result size. Grouping by agreement helps the first page. The second begins with equipment identity and time.
:::

:::warning Common pitfalls
- **Copying normalized tables one for one.** A table per entity can force multiple requests for a read that should be one query. Start with concrete reads and choose boundaries from access and operational needs.
- **Assuming the sort key is globally searchable.** It only orders items within a partition key. Add an appropriate index or a separate read model for cross-partition lookup.
- **Using a scan for a frequent report.** A filter reduces returned items, not the need to examine data. Model a key path for recurring queries and reserve scans for bounded work.
- **Duplicating mutable values without an owner.** Define which record is authoritative and how dependent copies and index entries are corrected.
- **Building an index from average traffic alone.** A single branch or tenant may receive most requests. Test skew and monitor throttling under representative load.
- **Projecting every attribute into an index.** Extra projection increases storage and index maintenance. Include only fields the indexed read must return.
:::

:::exam-lens Exam focus
- Turn stated read patterns into partition keys, sort keys, and index requirements.
- Distinguish item collections from global lookup paths.
- Recognize when a query needs a GSI and when a scan is inefficient.
- Explain the consistency and maintenance cost of duplicated attributes.
- Select single-table or multiple-table boundaries from access and operational requirements.
:::

## Summary

- DynamoDB table design starts with the reads and writes an application must serve.
- A composite key groups related items and orders them inside one partition key value.
- Alternate partition-key searches need an index or a separate read model.
- Duplication can avoid joins when updates have clear ownership and propagation rules.
- Index projection and key distribution affect storage, writes, and read behavior.
- A written entity and query contract helps migrations and downstream consumers preserve meaning.
