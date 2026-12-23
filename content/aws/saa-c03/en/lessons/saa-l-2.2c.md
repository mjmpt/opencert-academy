---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "Resilient data tier: RDS Multi-AZ, Aurora, DynamoDB, S3 durability and RDS Proxy"
summary: "Choose data protection and failover options, then verify that the application can reconnect and protect committed orders."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Orders stayed offline after the database restarted
A retailer has a stateless web tier and a single RDS for MySQL database. During maintenance the database restarts. Web servers open connections at once and checkout stays unavailable for 20 minutes. The team must shorten recovery from a database instance failure while preserving committed orders. It also needs to prove that a later restore can recover from a mistaken bulk update.
:::

## Give each data store a recovery requirement

An order row represents a transaction that must survive a failed database host. A session can have a different recovery requirement if the customer can sign in again. An invoice object needs durable retention and a way to retrieve a previous version when an operator overwrites it. Start with a separate loss and recovery expectation for each item. This makes it possible to compare a storage policy with the actual behavior expected by the business.

Durability concerns whether the stored bytes survive. Availability concerns whether a request for those bytes succeeds when it is made. Amazon S3 Standard is designed for 99.999999999 percent durability and 99.99 percent availability over a year. S3 Standard can sustain the loss of an entire AZ. S3 One Zone-IA stores data redundantly within one AZ and fits data the team can recreate if that AZ is lost. For the retailer's invoice history, choose a class that meets the AZ requirement and enable S3 Versioning if the team needs older versions after an overwrite. Test how an operator locates and restores a previous version. Retention and deletion controls are separate choices based on what the invoice archive must preserve.

An EC2 instance with a single-AZ EBS volume remains subject to that volume's AZ boundary. A snapshot provides a recovery point that the team can use to create another volume. Mounting a volume from a snapshot does not replay orders created after that recovery point. Supported gp3 and io2 Multi-AZ volumes can synchronously replicate to a standby AZ. The [EBS Multi-AZ volume guide](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) explains how to fail over the volume, mount it on a standby instance and restart the application. The standby replica cannot be used for reads or writes until failover. If several instances need live shared files across AZs, evaluate a Regional Amazon EFS file system or an appropriate Multi-AZ Amazon FSx deployment for the protocol the application supports.

## Select the database layout and the endpoint

An RDS Multi-AZ DB instance deployment has one synchronous standby in a different AZ. RDS can fail over to that standby. Application reads use the primary database because the standby exists for failover. If the requirement includes serving reads from standby instances, an RDS Multi-AZ DB cluster for supported engines provides a writer and two readable standbys in three AZs. Check the engine, version and Region before choosing that option. An asynchronous read replica is another way to offload reads, with its own replication lag and promotion behavior.

Aurora replicates the cluster volume across storage nodes in multiple AZs even if the cluster has only one DB instance. For compute failover, place an Aurora Replica in a different AZ from the writer. Aurora can promote an existing replica. Without one it may need to create a replacement DB instance, which takes longer. Use the cluster endpoint for order writes. It connects to the current writer and allows applications to reconnect with the same endpoint after a promotion. Use the reader endpoint for reporting that can tolerate replica lag. It balances connections to replicas, so a client holding one persistent connection should not expect every query to move to a different replica.

An Aurora Global Database adds secondary Regions for reads and disaster recovery. Replication from the primary Region is asynchronous. A planned switchover and an unplanned failover are different operations. For an outage exercise, determine the latest recovered transaction and time to resume writes in the selected Region. A storage design that provides high availability inside the primary Region has a different failure boundary from this cross-Region design.

## Inspect the connection configuration before testing failover

The [Aurora endpoint guide](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) shows how to retrieve endpoint attributes using `describe-db-clusters`. This read-only version limits the inspection to one sandbox cluster and selects its endpoints and members. Replace `orders-training` and the Region with the values from the sandbox.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

Record the member marked as the writer and the endpoints before the exercise. After an approved failover in the sandbox, inspect the output again. Check that the selected member now has the writer role and that the application's connection configuration still uses the cluster endpoint or its intended proxy. Record which instance and AZ hosted each member. The member list alone cannot establish that the database instances were placed in separate AZs or that the customer-facing checkout recovered.

RDS Proxy pools and reuses database connections. This can prevent a burst of short-lived application connections from exhausting the database and can reduce disruption when connections need to move to a new writer. Some application behaviors pin a client session to a database connection. Measure the connection count and pinning behavior with the real driver and query pattern before assuming that every request can share a small pool. A transaction that was interrupted can still return an error. When its outcome is uncertain, look up the order's stable client submission ID before retrying. Keep a database constraint to prevent two orders with the same submission ID.

Consider a checkout that records the order and then loses its database connection before the driver receives the commit acknowledgement. If the retry uses the same submission ID, the service can verify whether the order exists and return that result to the shopper. If the reporting replica is behind, a lookup there can miss the newly committed order. Use the writer endpoint for the outcome check. Instrument errors separately for connection acquisition and transaction execution so the exercise shows whether the application is being delayed by a connection pool, a promotion or a busy query.

## Separate failover, replication and point-in-time recovery

For DynamoDB sessions that need access in multiple Regions, decide on the consistency mode for global tables at creation. Multi-Region eventual consistency (MREC) replicates asynchronously and resolves concurrent changes to an item with last-writer-wins behavior. Multi-Region strong consistency (MRSC) is a distinct option with requirements for the replica arrangement and Regions. Verify supported Regions and ensure the application's operations and latency budget fit the selected mode. A single-Region session table can still use DynamoDB point-in-time recovery (PITR). Configure a recovery window from 1 to 35 days. When restoring to a new table, test how the application will reach the new table and confirm its required settings before serving requests.

A bad SQL update can be reflected in the redundant database copies almost immediately. Rehearse restoring a known point before an intentionally bad training update in an isolated database. Compare a sample of order IDs and totals with the expected values. In the separate failover exercise, capture the time of the last successfully acknowledged order, the first reconnection, the first successful post-failure write and the number of duplicate submissions. This produces separate evidence for the infrastructure recovery, the data recovery and the customer's experience.

:::exam-lens Choose the mechanism for the failure described
Use a standby deployment for automatic failover, a readable replica or reader endpoint for read traffic, and a recovery point for logical data loss. Add RDS Proxy when connection pressure is part of the failure. Ask whether the desired resilience must span AZs or whole Regions before choosing the database mode.
:::
