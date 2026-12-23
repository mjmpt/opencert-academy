---
id: dva3-l-1.3
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.3, dva3-1.1]
lang: en
title: "Amazon DynamoDB data modeling: keys, partitions and item operations"
summary: Tables, items and attributes, partition and sort keys, high-cardinality key design, the core item operations, conditional writes and batch limits.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html
    title: "DynamoDB core components"
    checked: 2026-12-13
    expect: ["partition key", "sort key"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html
    title: "Best practices for designing and using partition keys effectively"
    checked: 2026-12-13
    expect: ["partition key", "uniform"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
    title: "Working with items and attributes"
    checked: 2026-12-13
    expect: ["getitem", "putitem"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
    title: "Condition expressions"
    checked: 2026-12-13
    expect: ["condition"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-13
    expect: ["batchgetitem", "batchwriteitem"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Poor partition key design concentrates reads on a single item group
An e-commerce team moves its orders from a relational database to Amazon DynamoDB. The first design used `status` as the partition key because "we always list open orders". Load tests show throttling at a fraction of the expected traffic, even though the table has plenty of capacity. The cause is a design problem, not a capacity problem: every open order sits under one key value. You will learn how DynamoDB stores data and how to choose keys so traffic spreads.
:::

## Model DynamoDB partition keys, sort keys, and item operations

### Tables, items and attributes

DynamoDB is a fully managed NoSQL key-value and document database. A **table** holds **items** (rows), and an item is a set of **attributes** (fields). Apart from the key, the schema is flexible: each item can have different attributes. Attribute values are scalars (string, number, binary, boolean, null), documents (map, list) or sets. An item, including attribute names and values, can be up to 400 KB.

### Primary key

Every table needs a **primary key** that uniquely identifies each item. There are two kinds:

- **Simple primary key**: a **partition key** only. DynamoDB hashes its value to choose the physical partition where the item lives.
- **Composite primary key**: a **partition key plus a sort key**. Items with the same partition key are stored together, ordered by the sort key. The pair must be unique.

The key attributes must be scalars of type string, number or binary.

### Why partition key design matters

DynamoDB spreads data and traffic across partitions by the hash of the partition key. Throughput is not shared evenly by magic: it is only balanced if requests are spread across many distinct partition key values. A **high-cardinality** partition key (many distinct values, used about equally often) gives balanced access. A **low-cardinality** key, or a few "hot" values, concentrates reads and writes on one partition, which then throttles while the rest idle. The documentation tells you to choose a partition key with a large number of distinct values and to request keys uniformly.

Good partition keys: `customerId`, `orderId`, `deviceId`, `userId`. Bad: `status`, `date` (when everyone writes today), `country` (if one country dominates), a constant.

If you must key by something hot (for example today's date), use **write sharding**: add a random or calculated suffix (`2026-11-23#7`) to spread writes over N logical keys, and read all N keys and merge on the way out.

### Designing around access patterns

Unlike in a relational database, you design the table **from the questions you will ask**. List the access patterns first ("get an order by id", "list a customer's orders newest first", "get items of an order"), then choose keys and indexes that answer each with a `GetItem` or a `Query`, without scans. A common approach is a composite key with a generic `PK` and `SK`:

| PK | SK | Attributes |
|---|---|---|
| `CUSTOMER#42` | `PROFILE` | name, email |
| `CUSTOMER#42` | `ORDER#2026-11-20#9001` | total, status |
| `CUSTOMER#42` | `ORDER#2026-11-23#9017` | total, status |
| `ORDER#9017` | `ITEM#1` | sku, qty |

One `Query` on `PK = CUSTOMER#42` and `begins_with(SK, "ORDER#")` returns this customer's orders sorted by date. Several entity types can live in one table (the single-table style), or you can use a table per entity when access patterns are simple. The exam asks you to reason from patterns to keys, not to memorize one style.

### Core item operations

| Operation | What it does | Capacity note |
|---|---|---|
| `PutItem` | Creates or fully replaces an item | Rounded up to 1 KB writes |
| `GetItem` | Reads one item by full primary key | Rounded up to 4 KB reads |
| `UpdateItem` | Changes some attributes, or creates the item if missing | Uses the larger of before and after size |
| `DeleteItem` | Removes an item | Based on the deleted item size |
| `BatchGetItem` | Up to 100 items from one or more tables | Each item counted individually |
| `BatchWriteItem` | Up to 25 `PutRequest` or `DeleteRequest` items (no updates) | Not atomic, can return `UnprocessedItems` |
| `Query` | Items with one partition key, optional sort key condition | Reads only the matching partition |
| `Scan` | Reads the whole table | Expensive, avoid on large tables |

`UpdateItem` supports **update expressions**, including atomic counters (`SET views = views + :one`) and list appends, so you can change a value without reading it first.

### Conditional writes and optimistic locking

A **condition expression** makes a write succeed only if a condition holds. If it fails, DynamoDB returns `ConditionalCheckFailedException` and still consumes write capacity. Typical uses: `attribute_not_exists(PK)` to insert only if the item is new (this also gives idempotency), and a **version attribute** for **optimistic locking**: `SET version = :new` with `ConditionExpression: version = :expected`. If another writer got there first, the condition fails and you re-read and retry. Two people editing the same record cannot overwrite each other silently.

### Serialization

With the low-level API, values carry type descriptors (`{"N": "5"}`, `{"S": "abc"}`). The SDK document and resource interfaces (boto3 `resource`, the JavaScript `DynamoDBDocumentClient`, the Java enhanced client) convert native types for you. Numbers are sent as strings to keep precision, and Python's boto3 returns `Decimal`, which is why `json.dumps` on a result fails until you convert. To store objects you serialize them to maps, or to a JSON string or compressed binary blob in one attribute when you never query inside it.

**Ignoring item size.** Items above 400 KB are rejected. Store large blobs in S3 and keep the pointer in DynamoDB.

## Design access-pattern-driven keys for even distribution

Fix the order table. The patterns are "get an order", "list a customer's orders newest first" and "list open orders for the warehouse".

```bash
aws dynamodb create-table \
  --table-name Orders \
  --attribute-definitions AttributeName=customerId,AttributeType=S \
                          AttributeName=orderKey,AttributeType=S \
  --key-schema AttributeName=customerId,KeyType=HASH \
               AttributeName=orderKey,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
```

Writing and reading with the SDK:

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")

# insert only if it does not exist yet (idempotent create)
t.put_item(
    Item={"customerId": "42", "orderKey": "2026-11-23#9017",
          "total": 1999, "status": "OPEN", "version": 1},
    ConditionExpression="attribute_not_exists(customerId)",
)

# newest orders first for one customer
resp = t.query(
    KeyConditionExpression=Key("customerId").eq("42") & Key("orderKey").begins_with("2026-"),
    ScanIndexForward=False,
    Limit=20,
)

# optimistic locking: change status only if the version is still 1
t.update_item(
    Key={"customerId": "42", "orderKey": "2026-11-23#9017"},
    UpdateExpression="SET #s = :s, version = version + :one",
    ConditionExpression="version = :v",
    ExpressionAttributeNames={"#s": "status"},      # status is a reserved word
    ExpressionAttributeValues={":s": "SHIPPED", ":v": 1, ":one": 1},
)
```

Notice `ExpressionAttributeNames`: DynamoDB has reserved words (`status`, `name`, `size` and many more) that must be replaced with a placeholder starting with `#`, or the call fails with a validation error.

Now `customerId` is the partition key. Orders of all customers spread across partitions. "List open orders for the warehouse" needs a different key, which the next lesson solves with a **global secondary index** instead of putting `status` in the base table's partition key.

:::predict Why should you derive DynamoDB keys from real query access patterns before creating the table?
DynamoDB indexes only the primary key and secondary indexes, so matching access patterns avoids expensive full-table Scans.
:::

:::warning Avoid choosing low-cardinality values like status as a partition key
- **Low-cardinality partition key** (`status`, `type`, a date). Hot partition, throttling at low overall load.
- **Designing like SQL and scanning.** If an access pattern needs a `Scan`, change the keys or add an index.
- **Reserved words in expressions.** Use `ExpressionAttributeNames`.
- **Forgetting that `BatchWriteItem` is not atomic.** Retry `UnprocessedItems` with backoff.
- **Using `PutItem` where you meant update.** It replaces the whole item and erases other attributes.
- **Floats and `Decimal`.** DynamoDB numbers are decimals. Convert for JSON, and avoid binary floats for money (store cents as integers).
:::

:::exam-lens Distinguish GetItem, PutItem, UpdateItem, and ConditionExpression
- Choose partition and sort keys from a list of access patterns, and identify a hot-key design.
- Know the primary key types and the item size limit.
- Use conditional writes for idempotency and optimistic locking, and recognize `ConditionalCheckFailedException`.
- Choose the right operation: `GetItem` for a full key, `Query` for one partition, `BatchGetItem` and `BatchWriteItem` for batches.
- Understand serialization with the SDK document interface and reserved words.

Key takeaways:

- A DynamoDB table needs a primary key: partition key alone, or partition key plus sort key.
- Throughput is balanced only when requests spread across many partition key values. Pick high-cardinality keys.
- Design from access patterns. Use `Query` on a partition, not `Scan`.
- Conditional expressions give idempotent inserts and optimistic locking.
- Batch calls are not atomic and can return unprocessed items.
:::
