---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: en
title: "Choosing high-performing databases: engines, relational versus non-relational and purpose-built options"
summary: "Match the data model, access pattern and freshness requirements to a database and verify the cost of a representative lookup."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A gaming launch mixes four database workloads
A mobile game needs profile lookups by player ID, an inventory ledger for purchased items, a leaderboard and a nightly retention report. The initial prototype puts all of them in one MySQL instance. The report scans enough data to delay profile requests during the evening peak. The architecture ticket needs a separate data model and a performance check for each flow.
:::

## Write the read and write contract first

Describe what the application knows before it asks for data. A profile lookup knows the player ID and reads one item. A leaderboard queries the top hundred scores and accepts a short update delay. A purchase must record an order and an inventory change together. A retention report scans an event history, groups records and joins several data sets. Each operation has a different request shape and consistency requirement. Copying the schema of one operation into the other systems can make the new write and read paths expensive or hard to verify.

| Operation | Candidate | Reason to check it |
|---|---|---|
| Fetch or update one player by a stable identifier | DynamoDB | Direct item lookup and ability to distribute traffic across many player keys |
| Record a purchase and reconcile related inventory | Amazon RDS or Amazon Aurora | Relational schema, joins, constraints and transaction semantics |
| Rank scores with fast changes and reads from memory | ElastiCache with a compatible engine, or MemoryDB | Decide whether another store is the source of truth or a durable primary in-memory database is required |
| Scan and aggregate retention history | Redshift or an analytics design using Athena and S3 | Analytical work can run independently from the profile and purchase path |

Amazon RDS supplies managed relational engines. Choose the engine for application compatibility, SQL features and migration requirements. Aurora offers MySQL- and PostgreSQL-compatible engines and a distributed cluster volume. The supported maximum cluster volume varies by engine version. Current AWS documentation lists up to 256 TiB for compatible versions and lower limits including 128 TiB for others. Verify support for extensions and size constraints with the exact engine version in the plan. Use the cluster writer for a read whose result needs to reflect the just-committed purchase.

For a leaderboard, a sorted set can keep a score and provide rank operations. Check the behavior when two players have the same score and when an update arrives twice. Decide whether the ranking can be rebuilt from a durable set of match results. A rebuildable ranking can live behind a cache, whereas a stateful service that uses in-memory data structures as its primary database needs a durability design. Amazon MemoryDB offers Valkey and Redis OSS compatibility. Compare the chosen engine and command versions with the application client and use a representative rank query in the benchmark.

Specialized data stores can express other access patterns directly. Amazon Neptune fits a traversal across relationships. Amazon DocumentDB fits supported MongoDB-compatible document workloads after a feature compatibility assessment. Amazon OpenSearch Service fits search and log analytics. Assess a time-series offering for timestamped metrics. Amazon Timestream for LiveAnalytics closed access to new customers in June 2025, so check an available time-series option when designing a new deployment.

## Measure read capacity on a representative DynamoDB key

Model the profile table around the key the service already knows. With a partition key of `playerId`, one request can get the item for that player. If the table also uses a sort key, supply both parts for `GetItem`. If support needs to list many players by a different key, create an appropriate query path and include its cost and write effects in the design. Avoid overloading a single key with every event from a busy day. A key with many distinct values helps only if the actual traffic spreads across them.

The [AWS CLI DynamoDB GetItem example](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html) retrieves one item and reports its consumed read capacity. The following read-only adaptation assumes an existing training table with a string partition key `playerId` and no sort key. Substitute the table name, test player ID and Region. Use a disposable profile with a measured item size between 4 KB and 8 KB for the example calculation.

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

The [DynamoDB read and write guide](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html) describes reading items in 4 KB units. For an item of 6 KB, round up to two units. In this example a strongly consistent read consumes two units. An eventually consistent read of that same item consumes one, and a transactional read of equivalent size consumes four. In provisioned mode, an estimated 500 strongly consistent reads per second of such items require 1,000 read capacity units for those requests. Traffic elsewhere on the table or its indexes needs capacity too. The read-only command projects the actual consumption without printing the profile.

On-demand capacity is useful when arrival patterns are hard to predict. It still has quotas and scaling behavior, so exercise the expected burst and monitor throttled requests and request latency. Provisioned mode makes it possible to define capacity for a stable demand pattern and use Auto Scaling. Model item size distribution, peak throughput and write amplification for indexes in either mode. A load test with only tiny profiles fails to represent a production table with large inventory attributes.

For the inventory design, compare the cost of loading a single profile with all historical items against a key that retrieves only the active loadout. If limit checks and most gameplay screens need only that loadout, it may need a different item from archived cosmetics. Use actual serialized attribute sizes in the measurement. Check whether the player data is small enough to stay under the first read-unit boundary and what happens as players add items. Preserve the transaction or validation rules for changes that span items.

## Check service boundaries with transactions and analytics

During the rehearsal, create a synthetic payment and inventory change and verify that the application records both together according to the agreed transaction contract. Verify a profile read with the appropriate consistency setting. Exercise the same match result twice and confirm that the ranking reflects the intended update policy. Run a small known event set through the retention query before testing production-sized input. Include the count of parsed and rejected records and the report cutoff time. That evidence lets the team check database and analytics behavior independently.

To compare the redesigned application with the old prototype, run the retention report during the same controlled player traffic used in the original benchmark. Measure report completion and profile request latency independently. Inspect whether a shared ingestion dependency is saturated before changing the profile database size. Check that the isolated nightly report still uses the expected purchase and player history when some arrivals are late.

If a point lookup has a microsecond-scale latency target, measure what proportion of reads are repeated and can tolerate eventual consistency before choosing an accelerator. A cache miss or a strongly consistent read can require access to the underlying DynamoDB table. Compare the full mixed workload as well as cached requests. If one item grows much larger over time, separate data the profile path rarely uses so repeated reads can stay small when the access model supports that change.

:::exam-lens Decide from the access pattern and correctness requirement
Use relational storage for the transactions and joins that the application needs, DynamoDB for designed key access, and an analytics engine for large scans. Different workload shapes may use the same event history with different representations. Check consistency and item size before turning a request rate into a capacity estimate.
:::
