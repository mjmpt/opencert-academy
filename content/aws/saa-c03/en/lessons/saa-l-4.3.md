---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: en
title: "Cost-optimized databases: capacity modes, serverless options and commitments"
summary: "Measure database utilization and application latency before comparing on-demand capacity, serverless pause, caching and pricing commitments."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three databases are paid for, but only one is consistently busy
A software company runs an RDS PostgreSQL production database, a DynamoDB session table and a development Aurora cluster. Production CPU looks quiet on a monthly average, while finance reports cause month-end spikes. The session table has a weekday peak and a long quiet period. Developers use Aurora a few hours a day. The ticket requires lower cost without increasing customer timeouts or losing the ability to perform a monthly close.
:::

## Compare what drives cost for each workload

Look at compute, requests, storage, I/O, data movement and retained backups. Add the expected cost of an extra replica or a cache before crediting it with the savings of a smaller primary. Maintain a budget for reporting and failover under representative active load. For example, a database at 20 percent average CPU can still be correctly sized if it spends the critical report interval near saturation or if memory pressure is the real bottleneck. Use CloudWatch Database Insights and application metrics to identify the work that happens during the spike. Compare an indexed query or moving the report before committing the team to a larger primary.

| Workload behavior | Candidate | What to compare |
|---|---|---|
| Transaction workload with predictable, sustained resource use | Right-sized provisioned RDS or Aurora and eligible pricing options | CPU, waits, storage I/O and utilization after the report peak |
| Uncertain or intermittent reads and writes in a DynamoDB table | On-demand capacity | Cost of the actual request mix, prior peak and measured throttling |
| Predictable DynamoDB baseline with daily peaks | Provisioned capacity with Auto Scaling or an appropriate schedule | Provisioned units, used units and capacity during the first minutes of the peak |
| Development cluster idle for hours | Supported Aurora Serverless v2 pause and resume | Actual capacity, idle interval and reconnect latency |
| Repeated, stale-tolerant reads on a busy primary | A measured cache trial | Extra cache spend, latency, hit rate and effect of cold starts |

Some reports can run against a replica when the report and its cutoff can tolerate asynchronous updates. Others can move to a separate analytics path such as a warehouse or a curated S3 export. In the month-end rehearsal, verify both the same report totals and the application's response time. A reader adds compute and possibly other charges, so compare the combined spend with the earlier setup. For an Aurora cluster, compare Aurora Standard I/O charges with the total instance and storage cost of Aurora I/O-Optimized for the same workload.

## Size session capacity from request history

DynamoDB on-demand bills read and write request units. Use current eligibility and pricing for the actual table class, item sizes and regional footprint. An application can produce different request-unit consumption at the same event rate if session items grow or an index adds writes. Provisioned mode charges for the throughput capacity configured. Auto Scaling can follow target utilization, but it does not have instant knowledge of a burst that starts every weekday on the hour. Use the traffic history to design the desired capacity window and compare it with actual throttling and latency. On-demand adjusts to traffic and still has scaling behavior and service limits.

Enable DynamoDB Time To Live (TTL) for sessions that can age out. Store the expiration as a DynamoDB Number containing Unix epoch seconds. Expiration and physical deletion are separate events. The application must enforce the session's expiration when reading it, since TTL deletion can occur within a few days. Keep an estimate for retained storage until the cleanup runs. If the table replicates to other Regions, check the TTL support and charges for the selected global table mode and replicated deletes.

## Inspect the development cluster's pause configuration

AWS documents [Aurora scaling to zero ACUs](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html) for supported engine configurations. Set a minimum of zero on eligible clusters when the workload accepts resume time. Minimum capacity of 0.5 ACU keeps a nonzero floor. Some connections or configurations prevent automatic pause, including an associated RDS Proxy that maintains open connections. Check the actual cluster settings and observed activity rather than assuming development use implies compute pauses.

The [AWS CLI describe-db-clusters reference](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html) documents these values under `ServerlessV2ScalingConfiguration`. This read-only version assumes a training cluster that already exists. Replace the illustrative cluster name and Region with your sandbox values.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

With a supported zero minimum and a configured idle interval, test when the instance really pauses. Check the Database Insights and cluster capacity metrics and record time from the first connection to a successful query after resuming. Keep storage, backups and any other ongoing costs in the comparison. If a probe reconnects every minute, it can alter the behavior of an otherwise idle development database. Test with the production-equivalent connection pattern before deciding how much idle compute the change saves.

## Review commitments after the workload is stable

Reserved DB Instances provide a billing discount for eligible matched RDS usage under their terms. AWS also offers Database Savings Plans for qualified usage across listed database services and current instance generations. Compare the plan's rate coverage and eligible usage with the organization's planned changes. A commitment does not remove other portions of the database bill. Validate current usage eligibility and avoid including object storage, snapshot or transfer expenses in the committed baseline. Keep the forecast and assumptions with the approval record.

Review the month-end query response, end-user latency, DynamoDB consumption and dev capacity after the pilot. Compare cost for comparable workload and retention periods. A workload can become cheaper in one line item while costing more because it offloads processing to another service. Add the cache, data transfer, analytics scans and retained snapshots before marking savings. Confirm the plan preserves the ability to recover from the backups that remain.

:::exam-lens Reduce spend by identifying the unused resource
Choose DynamoDB capacity mode from measured request demand. Use Aurora Serverless v2 scaling and pause where the workload and cluster support them. Match cheap reads and replicas to the actual query pattern. Treat a pricing commitment as the last step after verifying the capacity you need.
:::

## Include maintenance windows and recovery drill charges

Before comparing the next month's database spend, tag each training cluster by workload and record billing periods with a replay, snapshot restore, schema migration or replica test. A cluster can process far more reads during validation than during an ordinary night. Combine that activity with the normal traffic pattern when projecting monthly cost. Keep a second projection based on expected user growth.

For the development cluster, measure time from the first connection attempt after a quiet period to a successful query. Set a separate acceptance criterion for application response time. A pause can reduce compute consumption while a retry delays the first request. If the developer workflow tolerates the delay, keep the configuration in that environment and periodically verify that quiet periods still occur.
