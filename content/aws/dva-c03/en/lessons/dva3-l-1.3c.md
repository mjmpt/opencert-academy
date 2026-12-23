---
id: dva3-l-1.3c
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-1.3]
lang: en
title: "DynamoDB capacity, TTL, streams and transactions"
summary: Provisioned versus on-demand capacity, read and write capacity unit math, throttling, time to live, DynamoDB Streams and transactions.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB capacity modes"
    checked: 2026-12-13
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-13
    expect: ["strongly consistent read request of an item up to 4 kb", "transactional"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using time to live (TTL) in DynamoDB"
    checked: 2026-12-13
    expect: ["time to live"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html
    title: "Change data capture with DynamoDB Streams"
    checked: 2026-12-13
    expect: ["stream", "24 hours"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html
    title: "Working with transactions in DynamoDB"
    checked: 2026-12-13
    expect: ["transactwriteitems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Flash sale triggers ProvisionedThroughputExceededException in DynamoDB
The finance team will launch a flash-sale site. The DynamoDB table will see almost no traffic for days and then 20,000 writes per second for ten minutes. Sessions must expire automatically after 30 minutes, an audit service needs every change to the table in near real time, and a money transfer must either debit one account and credit another, or do nothing. You need to pick a capacity mode and use TTL, streams and transactions correctly.
:::

## Manage DynamoDB capacity modes, TTL, streams, and transactions

### Capacity modes

| | On-demand | Provisioned |
|---|---|---|
| You specify | Nothing | Read capacity units (RCU) and write capacity units (WCU) per second |
| Scaling | Instantly accommodates traffic up to table limits | Manual or Application Auto Scaling |
| Billing | Per request (read and write request units) | Per hour for the capacity you set |
| Best for | Unknown or spiky traffic, new tables | Steady, predictable traffic, lowest cost with reserved capacity |

You can switch a table between modes (with a limit on how often). The default table quota is 40,000 read and 40,000 write units per second per table, and it can be raised.

### Capacity unit math (high exam value)

From the read and write documentation:

- **1 RCU** = one strongly consistent read per second of an item **up to 4 KB**; or two eventually consistent reads per second of up to 4 KB; or **one half** of a transactional read (a transactional read costs 2 RCU per 4 KB).
- **1 WCU** = one write per second of an item **up to 1 KB**. A transactional write costs 2 WCU per 1 KB.
- Item sizes are **rounded up**: reads to the next 4 KB, writes to the next 1 KB.

Worked examples:

1. Read 10 items per second, each 6 KB, **strongly consistent**. Each read rounds up to 8 KB, which is 2 RCU. Total 10 x 2 = **20 RCU**.
2. Same reads, **eventually consistent**: half of that, **10 RCU**.
3. Write 5 items per second, each 2.5 KB. Rounded up to 3 KB means 3 WCU each. Total 5 x 3 = **15 WCU**.
4. Same writes in **transactions**: double, **30 WCU**.
5. A `Query` that returns 10 items totaling 40.8 KB is counted as one operation: total size rounded up to 44 KB, 11 units strongly consistent or 5.5 eventually consistent.

`UpdateItem` consumes capacity for the larger of the before and after item size, even when you change one attribute. A conditional write that fails still consumes write capacity.

### Throttling and hot partitions

When requests exceed the capacity (provisioned) or the partition's per-second limits, DynamoDB returns `ProvisionedThroughputExceededException` (HTTP 400) or, for on-demand tables, throttling errors when the table limits are exceeded. The SDKs retry with exponential backoff automatically. Persistent throttling means: add capacity, enable auto scaling, switch to on-demand, or fix the hot key. Burst capacity absorbs short spikes only.

### Time to live (TTL)

**TTL** deletes items automatically without consuming write capacity. You pick an attribute that holds an expiry time as a **Unix epoch timestamp in seconds** (number type). When the time passes, DynamoDB deletes the item in the background, typically within a few days of expiry. It does **not** happen at the exact second, so expired items can still appear in reads until deleted. Filter them in queries (`expiresAt > :now`) if exactness matters. TTL deletions appear in DynamoDB Streams (flagged as performed by the service), which lets you archive them.

### DynamoDB Streams

A **stream** is an ordered log of item-level changes (insert, modify, remove) kept for **24 hours**. You choose what each record shows: `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE` or `NEW_AND_OLD_IMAGES`. Records are ordered **per item**. Consumers include Lambda (an event source mapping) and the Kinesis Client Library. Typical uses: audit trails, replication to search (OpenSearch), cache invalidation, sending a welcome email on insert, and aggregate counters. **Global tables** replicate across Regions using the same idea. For longer retention or more consumers, DynamoDB can also stream changes to Kinesis Data Streams.

### Transactions

`TransactWriteItems` groups up to **100** actions (`Put`, `Update`, `Delete`, `ConditionCheck`) across items and tables in the same Region and account, and applies them **all or nothing**. `TransactGetItems` reads a consistent snapshot. They cost double (two read or write units per unit), because DynamoDB runs a prepare and a commit phase. If a condition fails the whole transaction is cancelled with `TransactionCanceledException`, which lists a reason per action. A `ClientRequestToken` makes the call **idempotent** for a short window, so a retry after a network error does not apply twice. Do not use transactions where a single conditional write is enough.

**Reading expired items and trusting them.** Check the expiry in code.

```oca-lab
{
  "id": "dva3-l-1-3c-dynamodb-throttle",
  "type": "branch",
  "title": "Diagnose DynamoDB throttling during a flash sale",
  "prompt": "Checkout writes hit ProvisionedThroughputExceededException even though aggregate table metrics look moderate. Pick the right diagnostic path.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "check",
  "nodes": {
    "check": {
      "prompt": "All flash-sale writes share one partition key value (productId=PROMO). What explains the throttling?",
      "choices": [
        {
          "label": "A hot partition key concentrates traffic beyond a single partition's limit",
          "next": "fix",
          "verdict": "best",
          "outcome": "You isolate the key skew causing throttling despite spare table capacity",
          "explain": "Uneven key distribution creates hot partitions even when total capacity is high."
        },
        {
          "label": "Disable TTL to free write capacity immediately",
          "verdict": "avoid",
          "outcome": "TTL deletions are background operations and do not fix key skew",
          "explain": "TTL does not consume provisioned write capacity units."
        }
      ]
    },
    "fix": {
      "prompt": "How can the team spread writes evenly across partitions?",
      "choices": [
        {
          "label": "Add a higher-cardinality key or write-sharding suffix and query across shards",
          "verdict": "best",
          "outcome": "Write load distributes across partitions and throttling drops",
          "explain": "Distributing keys removes the single-partition bottleneck."
        },
        {
          "label": "Replace Query calls with parallel Scans during the sale",
          "verdict": "avoid",
          "outcome": "Scans consume far more read capacity and worsen contention",
          "explain": "Scans read the entire table instead of targeting specific items."
        }
      ]
    }
  }
}
```

## Diagnose hot partitions, burst consumption, and atomic updates

Choose **on-demand** for the flash-sale table and enable TTL on `expiresAt`:

```bash
aws dynamodb create-table --table-name Sessions \
  --attribute-definitions AttributeName=sessionId,AttributeType=S \
  --key-schema AttributeName=sessionId,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES

aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification Enabled=true,AttributeName=expiresAt
```

Write a session that expires in 30 minutes:

```python
import time, boto3
t = boto3.resource("dynamodb").Table("Sessions")
t.put_item(Item={"sessionId": "s-81f2", "userId": "42",
                 "expiresAt": int(time.time()) + 30 * 60})
```

The audit service attaches a Lambda function to the stream (see the Lambda event source lesson) and receives each change with the old and new image.

The money transfer, all or nothing:

```python
import boto3
client = boto3.client("dynamodb")

client.transact_write_items(
    ClientRequestToken="transfer-7781",            # idempotency for retries
    TransactItems=[
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-1"}},
            "UpdateExpression": "SET balance = balance - :amt",
            "ConditionExpression": "balance >= :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-2"}},
            "UpdateExpression": "SET balance = balance + :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
    ],
)
```

If account A-1 has less than 250, the condition fails, nothing changes in either account, and the call raises `TransactionCanceledException`.

To size a provisioned table instead: 400 strongly consistent reads per second of 6 KB items need 400 x 2 = 800 RCU. 100 writes per second of 1.5 KB items need 100 x 2 = 200 WCU. Add Application Auto Scaling with a target utilization of about 70 percent so capacity follows the load.

:::predict When should you choose DynamoDB Transactions over separate PutItem and UpdateItem calls?
Use transactions when multiple items must succeed or fail together atomically with ACID guarantees.
:::

:::warning Avoid relying on DynamoDB TTL for exact second-level deletion
- **Forgetting to round item sizes up.** A 1.1 KB write is 2 WCU, a 4.1 KB read is 2 RCU.
- **Using TTL as an exact timer.** Expiry can lag. Filter on the timestamp when correctness matters.
- **TTL in milliseconds.** The attribute must be epoch **seconds**, or items are never or wrongly expired.
- **Assuming the stream keeps data forever.** Records are available for 24 hours. A consumer that is down longer loses them.
- **Transactions everywhere.** They cost double and have limits. Use a conditional write for single-item atomicity.
- **Provisioned capacity for a spiky workload.** Throttling during the spike, waste afterward. Use on-demand or scheduled scaling.
:::

:::exam-lens Pick on-demand, provisioned, transactions, or streams by need
- Compute RCU and WCU for item size, consistency and transactions.
- Pick on-demand or provisioned from the traffic pattern and cost goal.
- Use TTL correctly (epoch seconds, deletion not immediate) and DynamoDB Streams (24 hours, view types) for change processing.
- Choose `TransactWriteItems` for all-or-nothing across items, and `ClientRequestToken` for idempotency.
- Diagnose `ProvisionedThroughputExceededException` and respond with backoff, capacity or key redesign.

Key takeaways:

- 1 RCU is one strongly consistent 4 KB read per second, 1 WCU is one 1 KB write per second. Eventually consistent reads cost half, transactions cost double.
- On-demand fits unknown or spiky traffic, provisioned fits steady load and uses auto scaling.
- TTL deletes expired items for free, but not instantly.
- Streams record item changes for 24 hours and feed Lambda and other consumers.
- Transactions are all-or-nothing across up to 100 actions.
:::
