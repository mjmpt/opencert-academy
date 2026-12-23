---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: en
title: "Database performance: read replicas, caching, connection management and migration"
summary: "Diagnose database pressure using query and connection evidence, then verify the read path and a migration cutover."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fare searches stall at the start of the holiday sale
A travel site sees ten times its normal traffic at the start of a sale. Search requests repeatedly fetch the same routes. The application opens many new database connections. The payment team also observes that the booking summary can briefly show an earlier state after a successful purchase. A separate reporting database is due to move from Oracle to Aurora PostgreSQL. The change ticket needs evidence for the performance changes and the migration.
:::

## Diagnose the query, read path and connection pool separately

Use CloudWatch Database Insights for supported databases to inspect when load increased and which operations contributed to it. Compare database load and waiting with application latency and error rates. If one SQL statement accounts for a disproportionate share of database work, examine its query plan and data access. If many repeated fare searches cause load, try a bounded cache for routes with acceptable staleness. If queries read many distinct rows and can tolerate replication lag, send appropriate work to a reader. If connections increase while the database executes little useful work, measure connection acquisition and reuse before sizing compute.

| Symptom | Change to test | Evidence |
|---|---|---|
| Many identical reads | Application cache such as ElastiCache | Lower read load with acceptable stale results |
| Many distinct reads that tolerate lag | Read replica or Aurora reader endpoint | Report throughput and replica lag within requirements |
| New database sessions for every request | RDS Proxy or application-side pooling | Reduced database sessions at the same application throughput |
| Slow response after commit when reading the summary | Read the authoritative result from the writer | Confirmation reflects the stored booking |
| Need to copy changes during an engine migration | DMS with compatible schema conversion and CDC | Target reconciliation and measured lag before cutover |

An RDS DB instance read replica receives updates asynchronously. It can offload read work and also lag while busy. Aurora reader endpoints distribute connections across eligible readers. Check the client's pool behavior so that a few long-lived connections do not concentrate many queries on one reader. A reader endpoint does not guarantee read-your-writes behavior for the booking confirmation. Read the committed booking from the writer or return authoritative values from the original transaction. Keep a replica for searches and reports whose freshness requirements can tolerate the observed lag.

## Bound the effect of caching stale results

For fares that the business permits to be 120 seconds old, cache a response with the request inputs that determine its result. A cache entry for a route may need to distinguish cabin, currency and travel date. When a fare changes while its older result is cached, a search can still return the older amount. Confirm the current fare at purchase time and explain a change to the traveler before accepting payment. Measure the hit rate and the number of source reads after a cold start. When all hot entries expire together, the source can see a burst of reads.

DynamoDB Accelerator (DAX) uses an in-memory cache for repeated DynamoDB access. A cache hit on an eventually consistent request can reduce latency. DAX forwards a strongly consistent read to DynamoDB and does not cache the response. It can also cache empty responses. If a reader queries a missing item before it is written, test when a later request can see the new item. Match the cache to the required consistency and warm and cold access patterns, then measure the end-to-end response.

Suppose the booking site handles 1,000 cacheable route searches per minute. In a steady interval, eight hundred searches reuse a fare response. That leaves approximately 200 lookups at the underlying data store before adding any reloads or uncached operations. At the start of the sale, a cold cache can send most searches to the data store until entries are populated. Warm representative routes in a test and compare the load while they expire. Keep the booking confirmation check separate from the fare-search result so the team can see which apparent improvement comes from cached searches and which affects bookings.

## Verify the RDS Proxy target from the documented CLI example

The [RDS Proxy troubleshooting guide](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html) uses `describe-db-proxy-targets` to check the proxy's connection to a database. The following read-only adaptation selects target identity, role and health. Substitute the name of an existing proxy in your sandbox and its Region.

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

This simulated projection shows the registered writer is available to the proxy. The health status alone does not establish that the booking client can connect to the proxy or that the writer can meet its query latency requirement.

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy maintains reusable database connections. Some application behavior pins a session to a database connection. Measure database connections and application connection wait with the real driver and query pattern before relying on pooling to absorb spikes. In a sandbox, compare a direct connection and the intended proxy endpoint under the same burst. Then run a representative booking checkout and verify it can still complete when the database endpoint changes after an approved failover.

If the database has 300 sessions and the proxy comparison reduces that to 100 while the site finishes the same number of bookings, check connection wait and errors to confirm the improvement persists through the entire rehearsal. A longer wait upstream can make the database look quieter while clients time out. When completing a booking after a lost connection, use its stable identifier to check whether the transaction committed before replaying the checkout. This read determines how the application replies to the client and whether any retry is necessary.

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "Trace a booking request through the proxy",
  "caption": "Simulated investigation based on the AWS RDS Proxy troubleshooting guide.",
  "trademark": "Amazon RDS and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {"id": "app", "label": "Application", "sub": "Connect to the proxy endpoint"},
    {"id": "pool", "label": "Connection pool", "sub": "Check wait and pinning"},
    {"id": "writer", "label": "Database writer", "sub": "Inspect TargetHealth"},
    {"id": "booking", "label": "Booking result", "sub": "Confirm committed order"}
  ],
  "steps": [
    {"label": "Check the client endpoint", "note": "The connection settings must use the intended proxy endpoint. A valid target can still be unreachable from this client path.", "activeNodes": ["app"]},
    {"label": "Measure the pool under load", "note": "Compare the database connection count and application connection wait. More pinned sessions leave fewer connections available for reuse.", "activeNodes": ["pool"]},
    {"label": "Read the target status", "note": "Inspect TargetHealth for the writer. AVAILABLE means that the proxy can connect to the target.", "activeNodes": ["writer"]},
    {"label": "Verify the transaction", "note": "Use the booking's unique identifier to verify that the application committed exactly the expected purchase.", "activeNodes": ["booking"]}
  ]
}
```

## Validate a migration before stopping the source

For an Oracle-to-Aurora PostgreSQL migration, assess schema and stored procedure compatibility before loading data. AWS DMS Schema Conversion can help convert supported objects and report items that require manual changes. A full load with change data capture (CDC) can keep applying changes from the source after the initial transfer for supported engines and configurations. Measure source and target latency. Keep the existing application traffic on the source until the destination schema and data pass the cutover checks.

Use [AWS DMS data validation](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html) where applicable and verify business totals and representative records independently. At cutover, pause writes using the agreed procedure, confirm changes reached the target and test a report against known results. Record the lag, any mismatched records and the decision about whether to proceed. If the test fails, follow the rehearsed recovery plan for the source and verify how the team will handle writes made to the destination during the cutover window. The configured replication task helps reduce downtime. Cutover duration still depends on the work required to validate and reconnect the application.

For this reporting database, compare the number of tickets sold by date and currency as well as the sum of confirmed purchases. Include a late-arriving booking and a canceled booking in the source test set. Check the equivalent predicates in the converted query and compare results at the same source cutoff time. A count difference can reveal that source filtering or time zone behavior changed during schema conversion even after the replica has caught up.

:::exam-lens Choose a change that addresses the observed bottleneck
Use query evidence for database tuning, a cache for repeated reads, a reader for appropriate read load and a proxy for connection pressure. For migration, distinguish translating the schema, moving the records, applying changes and validating the new read or write path.
:::
