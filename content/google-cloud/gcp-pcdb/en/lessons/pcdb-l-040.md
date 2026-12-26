---
id: pcdb-l-040
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-4.1
lang: en
title: Deploy and validate Bigtable replication
summary: Configure a Bigtable cluster topology for workload needs and test replication and recovery behavior.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigtable/docs/replication-overview
  title: Bigtable replication overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - replication
  - clusters
- url: https://docs.cloud.google.com/bigtable/docs/overview
  title: Bigtable overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Bigtable overview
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
A media company stores device activity in Bigtable. A new ingestion pipeline must keep accepting writes during a zone disruption, while analysts read from a separate serving location. You need to design the cluster placement, understand replication behavior, and verify that the application can tolerate changes in the serving cluster.
:::

:::predict A Bigtable write is acknowledged in one cluster but is not immediately visible through the remote read profile. What should the operator check first?
Verify the exact row key, write acknowledgment, and deployed app profile, then allow for and measure asynchronous replication visibility. Do not infer a replication guarantee from one observation. Check routing and repeat with a controlled test before changing capacity.
:::

## What you need to know

### Instances, clusters, and replication

Bigtable organizes data in instances that contain clusters. A cluster resides in one zone, and an instance can have clusters in multiple locations subject to product configuration and limits. Replication copies data among clusters in a replicated instance. The placement should match the application's latency, availability, and data location requirements. A second cluster is not merely a backup destination: it participates in the live serving topology and affects capacity planning.

Replication is asynchronous. A write acknowledged in one cluster may take time to become visible in another. This means applications that write in one location and immediately read from another must account for replication delay. A replicated topology does not provide a universal guarantee of zero-lag cross-cluster reads. Design the application so it understands which cluster it writes to and what consistency it requires for subsequent reads.

Bigtable's data model is a sorted map indexed by row key, with column families and timestamped cells. The row key is central to distributing work. Poorly distributed keys can concentrate traffic on a small range, creating hotspots even when the instance has substantial capacity. Replication copies the same data model; it does not repair a poor key design. Monitor throughput and latency by workload, and review key distribution when one range receives disproportionate traffic.

### Cluster roles and routing

Applications can connect to a specific cluster or use an app profile that controls routing behavior. A profile can help direct requests for a workload to a cluster, and routing policy affects which cluster handles reads and writes. Keep separate profiles for distinct application behaviors where useful, such as ingestion and analytical reads. This makes routing choices visible and reduces the chance that a new client silently uses an unintended path.

Routing does not eliminate application-level failure handling. A client must respond to retryable failures, refresh or reestablish connections as needed, and avoid unbounded retry loops. A failover procedure may change which cluster serves a workload. Test the actual client library, profile, and identity used by the service. A console view of healthy clusters does not prove that the deployed application can reach them.

### Capacity and recovery boundaries

Each cluster has capacity that must support the traffic it may serve. If a location might take over more traffic during a disruption, size and test it for that role. Do not divide expected load evenly across clusters unless routing and workload evidence supports that assumption. Monitor CPU utilization, storage, request latency, and errors. A high-latency event can result from load, key skew, client throttling, network distance, or application behavior. Capacity changes should follow evidence from the workload.

Replication helps with availability and geographic serving, but it is not a point-in-time backup. Deletes and incorrect writes can propagate. Use supported backup and restore capabilities for protection from logical mistakes, and rehearse a restore independently. A disaster recovery plan should define the trigger, decision owner, traffic routing, verification query, and criteria to return to normal service. Record the expected replication lag and data-loss tolerance for each workload.

### Topology comparison

| Design | Useful when | Main point to test |
|---|---|---|
| Single cluster | One location meets the latency and availability need | Zone failure and restore procedure |
| Replicated clusters | Workload needs multi-location availability or serving | Replication lag, routing, and per-cluster capacity |
| Separate serving profile | Ingestion and reads need distinct routing behavior | Application selects the intended profile |
| Backup and restore | Recovery from deletion or bad writes is required | Restore duration and data validation |

## How it works in practice

The engineer starts by documenting the ingestion rate, row-key pattern, serving locations, acceptable replication delay, and data recovery target. They select cluster locations that satisfy business and data requirements, then create the instance and clusters through the supported console or `gcloud bigtable` commands after checking current syntax. The change request includes the workload owner, app profile names, cluster capacity assumptions, and monitoring dashboard.

Create separate application configurations for write-heavy ingestion and regional reads if that matches the design. Keep the profile identifier in deployment configuration, not as an undocumented code constant. In a staging environment, write a uniquely identified test row in the ingestion path. Poll from the remote read path until the row is visible, record the delay, and repeat under representative load. This produces workload evidence for the team’s actual replication expectations without inventing a fixed service guarantee.

The recovery test should include a controlled routing change or approved failover exercise. Before changing traffic, confirm that the candidate cluster is healthy and has capacity for the expected load. Redirect a limited test workload, execute reads and writes, and verify row contents and timestamps. Watch latency, error rates, CPU, and replication behavior. Return to the normal path using the documented procedure, then verify that both the intended route and the data view are correct.

Use a compact runbook:

```text
1. Confirm incident scope and database health.
2. Select the approved serving cluster and routing profile.
3. Shift a small client cohort and verify read and write operations.
4. Observe latency, errors, capacity, and replication status.
5. Expand traffic only after the owner approves the evidence.
6. Record the route change and the condition for returning.
```

A failover test that only changes configuration is incomplete. The application must prove it can authenticate, connect, perform a representative operation, and respect the consistency behavior of its workload. Include a read-after-write check where the business flow requires it. If that check fails due to replication delay, decide whether to read from the write cluster, wait with a bounded policy, or revise the workflow. Do not conceal a consistency gap by retrying forever.

After the test, record measured replication delay under normal and peak load, the cluster that served each request, and the time needed to restore the normal route. If a cluster cannot handle the transferred workload, lower the failover traffic target or resize it and repeat the exercise. Review backup restoration separately, including permissions and application validation. The operational owner should know which recovery path protects against a location event and which protects against bad data.

:::warning Common pitfalls
- **Assuming replication is synchronous.** Test cross-cluster visibility and design for observed delay.
- **Treating a second cluster as a backup.** Maintain backups for logical data loss.
- **Ignoring row-key skew.** Investigate hotspots before increasing capacity blindly.
- **Failing to test app profiles.** Verify the profile configured in the real client deployment.
- **Sending all failover traffic to an undersized cluster.** Test capacity under the transferred workload.
:::

:::exam-lens Exam focus
- Explain how clusters and replication affect availability and data visibility.
- Choose routing behavior that matches read and write requirements.
- Include capacity and row-key distribution in deployment validation.
- Separate replication-based availability from backup-based recovery.
:::

## Summary

- Bigtable instances contain clusters, and replication copies data among configured clusters.
- Replication is asynchronous, so applications must account for cross-cluster visibility delay.
- Routing profiles, key distribution, and capacity all affect real deployment behavior.
- Test application failover and backup restoration as separate recovery procedures.
