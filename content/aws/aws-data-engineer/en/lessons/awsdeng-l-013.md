---
id: awsdeng-l-013
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-store-3
lang: en
title: Design DynamoDB models around access patterns
summary: Choose keys, item collections, and indexes from the reads an application must serve.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/data-modeling.html
  title: Data modeling for DynamoDB tables
  checked: '2026-12-13'
  expect:
  - high cardinality and horizontally scalable attribute as a partition key
  - secondary indexes are often needed to support additional query patterns
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/dynamodb-data-modeling/best-practices.html
  title: Best practices for DynamoDB data modeling
  checked: '2026-12-13'
  expect:
  - Use a high-cardinality partition key to distribute load evenly
  - Store only metadata inside the table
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
A regional food distributor is replacing a service that reads shipment status from a relational database. Dispatch staff need a shipment's latest state, while support staff need its event history and auditors need to locate shipments by carrier reference. The team is considering DynamoDB and must design around these reads before choosing keys or adding indexes.
:::

## What you need to know

### Start with the workload's reads and writes

DynamoDB is a key-value and document database. Its table design should begin with the access patterns the application must perform, not with a direct copy of relational tables. Write each request as a concrete operation: get a shipment by identifier, list its events in time order, or find a shipment from a carrier reference. Identify required response fields, expected request frequency, and whether the operation must be strongly consistent. This list reveals which attributes belong in keys and which alternate queries need an index.

A primary key can be a partition key alone, or a composite key made from a partition key and sort key. The partition key identifies an item in a simple-key table. In a composite key, the pair identifies an item, and multiple items may share the same partition key. DynamoDB hashes partition key values to distribute data. A key with many evenly used values generally distributes load better than a key that puts most requests on one value. A popular constant such as `STATUS#OPEN` is a poor partition key for a high-write workload because many writes converge on it.

The sort key orders items within a partition key's item collection. It can encode a hierarchy or type prefix, such as `EVENT#2026-12-13T10:15:00Z#e-392`. This lets an application query a shipment's events and apply a sort-key range or prefix condition. It does not create a global ordering across every partition. The access pattern must supply the partition key value.

### Model item collections deliberately

An item collection groups items that share a partition key. A shipment record and its event records can share `PK=SHIPMENT#s-1048`, with sort keys such as `META` and `EVENT#timestamp#event-id`. This supports a metadata lookup and an event range query without filtering unrelated shipments.

DynamoDB allows non-key attributes to vary among items. That flexibility does not remove the need for a data contract. Producers and consumers still need agreed names, types, null behavior, and meanings. A missing attribute can mean not collected, not applicable, or deleted. Those interpretations should be explicit. If analytics exports these items to a lake, preserve the item type and schema version in the export contract so downstream transformations do not treat different shapes as identical.

Single-table designs place multiple entity types in one table using key prefixes. They can serve related access patterns, but key conventions need clear documentation. Separate tables can be simpler when entities have distinct retention, access, or throughput needs. Choose the simplest model that serves required reads without scans or excessive duplication.

### Add indexes only for named query patterns
A secondary index exposes another key arrangement over selected attributes. A local secondary index shares the base partition key and adds an alternate sort key. A global secondary index can use different keys. GSIs support queries such as finding shipments by carrier reference, but add storage, write work, and distribution considerations.

### Relational normalization is not the target

Relational systems often normalize repeated entities and join them at query time. DynamoDB favors retrieving data by designed keys. Duplicated values can serve reads without joins, but updates then need clear ownership and propagation. Large binary objects belong in S3 with a locator in DynamoDB. Represent an unbounded event history as queryable items or archive old events. Include retention needs in the model.

## How it works in practice

The distributor documents three reads: fetch shipment metadata by shipment ID, retrieve events for that shipment between two timestamps, and locate a shipment by carrier reference. The team chooses a composite primary key for the first two patterns and a GSI for the third. The following records illustrate the key shape. Attribute names and values are application conventions, not reserved DynamoDB syntax.

```text
Base table
PK                  SK                                      itemType
SHIPMENT#s-1048     META                                    Shipment
SHIPMENT#s-1048     EVENT#2026-12-13T09:10:00Z#e-391        Event
SHIPMENT#s-1048     EVENT#2026-12-13T10:15:00Z#e-392        Event

GSI1
GSI1PK              GSI1SK                                  itemType
CARRIER#c-77        SHIPMENT#s-1048                          Shipment
```

The operator and application team work through the design in this order:

1. List each required request and the attributes it must return. Confirm that shipment ID is present for every direct lookup and that carrier reference searches need a separate key path.
2. Select `PK=SHIPMENT#<id>` to gather one shipment's related items. Use `SK=META` for its summary and an `EVENT#<timestamp>#<id>` prefix for event items. The event identifier breaks ties when timestamps match.
3. Use a `Query` for the item collection. For a time range, provide the exact partition key and a sort-key condition spanning the encoded timestamps. Do not describe this as a query by timestamp alone, because the partition key is still required.
4. Add `GSI1PK` and `GSI1SK` only to shipment summary items that need carrier lookup. Query the GSI with the carrier key, then use the returned shipment ID for a base-table read if the response needs fields not projected to the index.
5. Test realistic distributions. Include the largest carrier, busiest shipment, event bursts, and the expected ratio of metadata reads to event reads. Inspect consumed capacity and throttling metrics during a representative load test.
6. Document write behavior. When a carrier reference changes, update the summary's GSI key attributes. When an event arrives, write a distinct event item. Define what happens when two event records share a timestamp or arrive late.

The resulting comparison helps the team explain why each key exists:

| Design element | Query it supports | Main design check |
| --- | --- | --- |
| Shipment ID partition key | Shipment summary and related events | High enough cardinality and stable identifier |
| Event timestamp sort key | Ordered events for one shipment | Consistent timestamp format and tie breaker |
| Carrier-reference GSI | Find shipment from a carrier value | Cardinality, item projection, and write maintenance |
| S3 object locator attribute | Retrieve a large proof-of-delivery file | Object access control and lifecycle are managed separately |

Before production, the team verifies that no required screen depends on a table scan. A scan may be suitable for controlled administration or infrequent analysis, but it reads broadly and is a poor fit for a latency-sensitive lookup that can be represented as a key query. They also confirm that the GSI's eventual consistency behavior is acceptable for the support workflow, since GSIs do not provide strongly consistent reads. If support requires immediate read-after-write behavior, the workflow may need to read the base item or use another design.

:::predict Dispatchers know the shipment ID when they check status. A new screen asks for every open shipment at one depot in departure order. Will a direct shipment lookup support the new screen efficiently?
The depot screen starts with different information. Define the depot and status access pattern, then test a key or index design that orders the matching departures. Measure traffic at the busiest depot before rollout.
:::

:::warning Common pitfalls
- **Copying normalized tables without access patterns.** Write the required reads first, then decide whether entity types should share a table.
- **Using a low-cardinality partition key for a busy workload.** Estimate key frequency and choose a value that distributes requests across many keys.
- **Expecting a sort key to support a table-wide search.** A query still needs a partition key; add a suitable index for an alternate lookup.
- **Adding a GSI for every report.** Confirm the read is operationally needed and account for index write work, storage, and projection.
- **Treating a flexible item shape as a contract.** Define item types, attribute types, missing-value meaning, and producer responsibilities.
- **Embedding large files or unbounded history in one item.** Store large objects in S3 and represent event history as bounded, queryable records.
:::

:::exam-lens Exam focus
- Translate read patterns into partition-key and sort-key choices.
- Distinguish a base-table key from an alternate access path provided by a secondary index.
- Recognize why high-cardinality partition keys help distribute workload.
- Choose item collections for one-to-many data that is retrieved together.
- Identify when an S3 object reference or index is a better fit than oversized or scanned data.
:::

## Summary

- DynamoDB models should follow concrete reads and writes.
- A partition key determines an item's distribution and is required for a query.
- A sort key orders related items within one partition key value.
- GSIs support different key patterns and add write, storage, and distribution considerations.
- Flexible attributes still need an explicit application contract.
- Keep large objects in S3 and model histories as queryable items with a retention plan.
