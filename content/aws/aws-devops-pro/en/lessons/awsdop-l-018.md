---
id: awsdop-l-018
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-1
lang: en
title: Regional recovery patterns and tested failover
summary: Choose and validate a recovery pattern against explicit RTO, RPO, data readiness, and traffic switching
  requirements.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain3.html
  title: 'Content Domain 3: Resilient Cloud Solutions'
  checked: '2026-12-13'
  expect:
  - Testing failover of Multi-AZ and multi-Region workloads
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks
  checked: '2026-12-13'
  expect:
  - Route 53 routes your traffic from an unhealthy resource to a healthy resource
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
  title: Configuring and managing a Multi-AZ deployment for Amazon RDS
  checked: '2026-12-13'
  expect:
  - A Multi-AZ DB cluster deployment has standby DB instances that provide failover support and can also serve read
    traffic
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html
  title: What is an Application Load Balancer?
  checked: '2026-12-13'
  expect:
  - A load balancer serves as the single point of contact for clients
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
A financial analytics service operates in one AWS Region and serves customers in several countries. Its business impact analysis states that a full regional failure must not lose more than fifteen minutes of committed data, and customer traffic should return within two hours. The current system has a warm application stack in another Region, but nobody has tested database promotion, DNS behavior, or whether the secondary environment has enough capacity. The architecture team must decide how to validate the recovery model and avoid confusing high availability with disaster recovery.
:::

## What you need to know

### Distinguish local availability from regional recovery

High availability reduces interruption from expected component or Availability Zone failures. Disaster recovery addresses a larger failure, such as a Region becoming unavailable or unusable. A multi-AZ design can automatically handle some zonal failures, but it does not prove that the application can run in another Region. Regional recovery requires a second environment, a usable copy of data, a traffic switching method, and people who know how to execute and verify the procedure.

The recovery time objective (RTO) is the maximum acceptable time to restore service. The recovery point objective (RPO) is the maximum acceptable period of data loss measured in time. A two-hour RTO and fifteen-minute RPO are not satisfied by a design that needs a day to provision or whose replication can lag for several hours. Recovery objectives need measurable tests, not only architecture diagrams.

### Select a recovery pattern based on objectives

Backup and restore usually has the lowest continuously running capacity, but recovery may take longer because infrastructure and data must be restored. A pilot light keeps core data or essential components available, while much of the application capacity is started during recovery. Warm standby runs a scaled-down but functional environment that can be increased. Active-active serves production traffic from multiple Regions and may reduce traffic recovery time, but adds routing, data consistency, and operational complexity.

The labels do not establish an RTO or RPO by themselves. Actual recovery depends on data transfer, service quotas, infrastructure deployment, DNS caching, application startup, validation, and operator decisions. Measure each part. For data, choose a replication or backup strategy compatible with the database engine and consistency requirements. For traffic, decide how clients will reach the recovered endpoint and how stale traffic will be handled.

### Plan traffic failover carefully

Route 53 health checks can monitor a specified resource, another health check, or a CloudWatch alarm. DNS failover can direct traffic from an unhealthy resource to a healthy resource when both resources perform the same function. The health check should represent service availability from the relevant perspective. A server answering TCP while its data is unusable is not necessarily a healthy recovery target.

DNS switching does not instantly change every client’s connection. Resolvers and clients can cache answers, and existing connections may continue to use an old endpoint. Set expectations from measured behavior and test with representative clients. For controlled failover, an operator may need to verify that the secondary data is current, promote or enable the writer, confirm application dependencies, and then direct traffic. If routing changes before the data path is ready, users may reach an endpoint that cannot serve correct results.

### Exercise the complete path

A recovery test should include data state, application startup, identity and access, secrets, certificates, network routes, monitoring, and client routing. It should define who declares the incident, who authorizes failover, and who can fail back. Test the return path too: a successful failover can leave the original Region with divergent data or a changed role. Avoid unplanned bidirectional writes unless the database and application are designed for them.

| Pattern | Typical operating posture | Main trade-off to validate |
|---|---|---|
| Backup and restore | Backups retained; recovery environment created when needed | Restore and provisioning time versus cost |
| Pilot light | Core data or essential services already available | Time to scale and configure application capacity |
| Warm standby | Reduced but functioning secondary environment | Cost of running capacity and scale-up time |
| Active-active | Multiple Regions serve live traffic | Data consistency, conflict handling, and operational complexity |

## How it works in practice

The analytics team begins by turning objectives into a timed runbook. The clock starts when the incident commander declares regional recovery. The RTO ends only after customer requests succeed and business checks pass, not when infrastructure provisioning reports complete. The RPO is measured by comparing the latest committed record in the primary with the recovered data set.

The team inventories regional dependencies: database replication, object storage copies, container images, configuration, secrets, DNS records, certificates, IAM roles, quotas, and monitoring. It verifies that the secondary Region can access required artifacts without relying on a bucket or identity provider that exists only in the primary. It estimates the needed capacity from observed peak demand and load-tests the warm environment before a disaster.

The failover runbook has explicit gates. First, the incident commander confirms the failure boundary and authorizes recovery. Next, the database owner checks replication status and selects the supported promotion or restore procedure. The application operator verifies schema compatibility, connectivity, and background worker behavior. Only after these checks pass does the traffic owner change routing. A Route 53 health check can support DNS failover, but the team documents its exact signal and validates that it does not mark a data-incomplete target healthy.

During a quarterly exercise, the team uses a controlled test hostname and representative clients. They record time to data readiness, application readiness, DNS observation, and successful business transactions. They test a failed promotion and document the safe stop point. Afterwards, they restore the intended operating topology, reconcile writes, and verify alerts. The exercise produces concrete changes: a missing certificate is replicated, a quota request is filed, and the traffic switch is moved later in the sequence.

The team also tests failback separately. Failback can require copying newer data back, changing writer roles, draining traffic, and monitoring for errors. It should not be an automatic reversal triggered merely because the primary Region appears reachable again. The recovery owner decides when the original environment is safe and current enough to resume production.

:::predict The secondary Region has a warm application stack, but the latest restore exercise took three hours and recovered data was older than the stated fifteen-minute limit. Is the current design within the business objectives?
No. The observed recovery exceeds both the two-hour service restoration target and the maximum data loss interval. Identify whether the gap comes from backup frequency, replication lag, capacity startup, dependencies, or the runbook. Update the recovery pattern or operating procedure, then repeat a timed exercise that measures committed-data age and customer-visible service restoration. DNS configuration alone cannot make an unready application or stale data meet either objective.
:::

:::warning Common pitfalls
- **Using RTO and RPO as labels only.** Measure end-to-end recovery and actual data age during exercises.
- **Assuming warm standby meets an objective by definition.** Verify its capacity, data freshness, and promotion steps.
- **Switching DNS before the data service is ready.** Put database and application readiness gates before routing changes.
- **Depending on primary-Region resources during failover.** Replicate artifacts, secrets, and operational dependencies needed by the secondary.
- **Forgetting resolver and connection caching.** Measure client-visible traffic movement instead of assuming instant DNS convergence.
- **Automatically failing back when the primary returns.** Reconcile data and authorize a controlled return procedure.
:::

:::exam-lens Exam focus
- Interpret RTO and RPO as measurable recovery requirements.
- Compare backup and restore, pilot light, warm standby, and active-active patterns.
- Identify dependencies that can invalidate a secondary Region during an outage.
- Place health validation and data readiness before traffic failover.
- Treat failback and recovery testing as explicit parts of the operational plan.
:::

## Summary

- Multi-AZ availability and cross-Region disaster recovery address different failure boundaries.
- Recovery patterns trade ongoing capacity and complexity against achievable recovery time.
- Route 53 health checks and DNS failover need a meaningful signal and a ready destination.
- Test the full recovery path, including data, identity, network, application, and client behavior.
- Measure RTO and RPO during exercises and plan failback as carefully as failover.
