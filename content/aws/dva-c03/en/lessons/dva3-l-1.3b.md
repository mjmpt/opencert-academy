---
id: dva3-l-1.3b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.3]
lang: en
title: "DynamoDB indexes, Query versus Scan, and read consistency"
summary: Global and local secondary indexes, projections, Query and Scan behavior, pagination and filters, and strongly versus eventually consistent reads.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html
    title: "Global secondary indexes"
    checked: 2026-12-13
    expect: ["global secondary index"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/LSI.html
    title: "Local secondary indexes"
    checked: 2026-12-13
    expect: ["local secondary index"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.html
    title: "Querying tables in DynamoDB"
    checked: 2026-12-13
    expect: ["query", "key condition"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Scan.html
    title: "Scanning tables in DynamoDB"
    checked: 2026-12-13
    expect: ["scan", "filter"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.ReadConsistency.html
    title: "DynamoDB read consistency"
    checked: 2026-12-13
    expect: ["strongly consistent", "eventually consistent"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Slow admin lookup relies on a costly DynamoDB Scan
The order table from the last lesson is keyed by `customerId` and `orderKey`. Now the warehouse wants "all orders with status `OPEN`, oldest first" and customer service wants "this customer's orders sorted by total". A developer proposes a nightly `Scan` with a filter. The table has 80 million items, so that scan reads everything, costs a fortune and is slow. You will use secondary indexes and `Query`, and explain why a filter does not make a scan cheap. You will also settle a bug report where a user updates an address and sees the old one for a moment.
:::

## Compare LSIs, GSIs, Query versus Scan, and read consistency

### Query and Scan

- **`Query`** finds items using the **partition key value** (an equality condition is required) and optionally a condition on the sort key (`=`, `<`, `>`, `between`, `begins_with`). It reads only that partition's matching range, so cost follows the amount of data returned. Results are sorted by the sort key, ascending by default, descending with `ScanIndexForward=false`.
- **`Scan`** reads **every item** in the table or index and then optionally filters. It is the most expensive way to read. It is acceptable for small tables, one-time jobs or exports. A **parallel scan** (`Segment` and `TotalSegments`) splits the work across workers.

A **filter expression** (on `Query` or `Scan`) is applied **after** items are read. You still consume the read capacity of everything that was read. It only reduces what is sent back. Filtering is not a substitute for a good key.

Both operations return at most **1 MB** of data per call. When the limit is reached the response contains `LastEvaluatedKey`. You pass it as `ExclusiveStartKey` in the next call to continue. A loop that ignores it returns incomplete data. `Limit` caps the number of items evaluated per page, not the total. A `ProjectionExpression` returns only the attributes you ask for, which saves bandwidth but not read capacity.

### Global secondary index (GSI)

A **GSI** is an index with a **different partition key and optional sort key** from the base table. It lets you query on other attributes. Facts to remember:

- A GSI has its own key schema, its **own provisioned throughput** (in provisioned mode), and can be added or deleted at any time.
- A table can have up to **20** GSIs by default.
- GSI reads are **eventually consistent only**. You cannot request strong consistency on a GSI.
- Writes to the base table are copied asynchronously to the GSI. If the GSI cannot keep up (not enough write capacity), it **throttles the base table's writes**. Size GSI write capacity with care.
- GSI keys need not be unique.
- A **sparse index**: only items that have the index key attributes appear in the index. Putting the attribute only on "open" orders and removing it when the order closes gives you a small index of open orders. This is the answer to the warehouse's question.

### Local secondary index (LSI)

An **LSI** has the **same partition key as the table but a different sort key**. Facts:

- It must be created **when the table is created**. You cannot add one later.
- A table can have up to **5** LSIs.
- It shares throughput with the base table.
- It supports **strongly consistent** reads.
- It limits the size of an item collection (all items with one partition key value) to 10 GB.

Use an LSI when you need another sort order inside one partition key and strong consistency, and you knew it at design time. Otherwise a GSI is more flexible.

### Projections

For each index you choose which attributes are copied into it:

| Projection | Copies | Trade-off |
|---|---|---|
| `KEYS_ONLY` | Index and table keys | Smallest, cheapest, but a second `GetItem` is needed for other attributes |
| `INCLUDE` | Keys plus named attributes | Middle |
| `ALL` | Every attribute | Biggest, fastest reads, costs more storage and write capacity |

If a query asks for attributes that are not projected, an LSI fetches them from the table (at extra cost), while a GSI cannot, so it returns only projected attributes.

### Read consistency

DynamoDB stores data in multiple Availability Zones. After a write, a read can be:

- **Eventually consistent** (the default): may return slightly stale data right after a write, uses half the read capacity and has the best availability.
- **Strongly consistent** (`ConsistentRead=true`): returns the latest committed write, uses double the capacity of an eventually consistent read, may have higher latency, and is not available on GSIs or in global tables for cross-Region reads.
- **Transactional** reads use `TransactGetItems` and cost two times a strongly consistent read.

For the bug report: the user updated the address, the next read was eventually consistent and hit a replica that had not caught up. Make that single read strongly consistent, or read the value from the write response (`ReturnValues`).

**Using a `Scan` in the request path.** It does not scale. Add an index.

## Choose strongly consistent versus eventually consistent reads

Add a sparse GSI for open orders. Only open orders carry `openSince`:

```bash
aws dynamodb update-table --table-name Orders \
  --attribute-definitions AttributeName=warehouseId,AttributeType=S \
                          AttributeName=openSince,AttributeType=S \
  --global-secondary-index-updates '[{
    "Create": {
      "IndexName": "open-by-warehouse",
      "KeySchema": [
        {"AttributeName":"warehouseId","KeyType":"HASH"},
        {"AttributeName":"openSince","KeyType":"RANGE"}],
      "Projection": {"ProjectionType":"INCLUDE","NonKeyAttributes":["total","customerId"]}
    }
  }]'
```

(On a table in provisioned capacity mode you also pass `ProvisionedThroughput` for the new index.) Query it, oldest first, paging through all results:

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")
items, start = [], None
while True:
    kwargs = dict(
        IndexName="open-by-warehouse",
        KeyConditionExpression=Key("warehouseId").eq("W7"),
        ScanIndexForward=True,                 # ascending by openSince
    )
    if start:
        kwargs["ExclusiveStartKey"] = start
    resp = t.query(**kwargs)
    items += resp["Items"]
    start = resp.get("LastEvaluatedKey")
    if not start:
        break
```

When the order ships, remove `openSince` from the item with `REMOVE openSince`. It disappears from the index. The index stays small, queries are cheap, and no scan is needed.

A strongly consistent read of one item on the base table:

```python
t.get_item(Key={"customerId": "42", "orderKey": "2026-11-23#9017"}, ConsistentRead=True)
```

Calling the same with `IndexName` set and `ConsistentRead=True` on a GSI fails with a validation error.

To compare costs, a scan filter example:

```python
t.scan(FilterExpression="#s = :o",
       ExpressionAttributeNames={"#s": "status"},
       ExpressionAttributeValues={":o": "OPEN"})
```

This reads the entire table (up to 1 MB per page, many pages) and charges capacity for every item read, even though only open orders come back.

:::predict Can you request strongly consistent reads when querying an Amazon DynamoDB Global Secondary Index (GSI)?
No. GSIs support only eventually consistent reads because updates replicate asynchronously from the base table.
:::

:::warning Avoid adding a Scan inside latency-sensitive request paths
- **Filtering instead of keying.** A filter expression does not reduce consumed capacity.
- **Ignoring `LastEvaluatedKey`.** You get the first 1 MB and think it is everything.
- **Expecting strong consistency from a GSI.** It is not available. Read the base table, or accept staleness.
- **Under-provisioning a GSI.** Its throttling slows base table writes. Use on-demand mode or provision it properly.
- **Planning to add an LSI later.** It must exist at table creation.
- **Projecting `ALL` everywhere.** It multiplies storage and write cost. Project what the query needs.
:::

:::exam-lens Spot when a GSI requires eventual consistency
- Choose a GSI or an LSI from the requirement (new partition key, same partition key, strong consistency, created later).
- Distinguish `Query` and `Scan`, explain what a filter really saves, and paginate with `LastEvaluatedKey`.
- Pick the projection type that satisfies a query at minimum cost.
- Choose eventually or strongly consistent reads and give the capacity consequence.
- Recognize sparse indexes and GSI back-pressure on writes.

Key takeaways:

- `Query` uses the partition key. `Scan` reads everything. Filters apply after reading.
- Calls return at most 1 MB per page. Use `LastEvaluatedKey` to continue.
- GSIs: different keys, any time, up to 20, eventually consistent only, own capacity.
- LSIs: same partition key, different sort key, creation time only, up to 5, allow strong reads.
- Eventually consistent reads cost half of strongly consistent ones.
:::
