---
id: pcdb-l-038
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-4.1
lang: en
title: Build a Cloud SQL high availability plan
summary: Configure regional availability for a relational workload and prove failover behavior before production.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/high-availability
  title: About high availability in Cloud SQL (Google Cloud)
  checked: '2026-12-13'
  expect:
  - high availability configuration
  - failover replica
- url: https://docs.cloud.google.com/sql/docs/mysql/instance-settings
  title: Instance settings (Google Cloud)
  checked: '2026-12-13'
  expect:
  - About instance settings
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
A retail company runs its order database on Cloud SQL for MySQL in one zone. A maintenance event caused a long interruption, and the operations manager asks for regional availability. You must configure a supported topology, make application reconnection behavior explicit, and test the recovery path during a controlled window.
:::

:::predict Cloud SQL reports available after failover, but the order service still returns connection errors from its pool. What should the team verify?
Verify fresh connections with the application identity and determine whether the pool is discarding broken sessions and reconnecting safely. Measure a successful business transaction. A green database status does not establish that existing client sessions recovered.
:::

## What you need to know

### Regional availability and the standby

Cloud SQL high availability uses a primary instance and a standby in another zone in the same region. The service keeps the standby synchronized and can move the primary role after a qualifying failure. This design addresses a zonal failure. It does not create a second independently writable database, and it does not by itself protect against a regional outage. For regional disaster recovery, plan a separate cross-region approach and define how the application will be directed to the recovered service.

The high availability setting is selected when configuring the instance. The settings page distinguishes zonal availability from regional availability. The regional choice has implications for capacity and cost because resources exist in two zones. Evaluate the extra cost against the service recovery objective rather than enabling it as a generic checkbox. The correct decision depends on the maximum interruption the business accepts and the database engine features the service supports.

During failover, the instance endpoint remains the application target, but existing database connections are disrupted. Clients must detect broken sessions, reconnect, and retry operations safely. A transaction interrupted during a failover may have an uncertain outcome from the application's perspective. Use idempotent request handling or transaction identifiers where duplicate processing would cause harm. Database availability does not guarantee that each client request finishes successfully.

### Failover is a service event, not a read replica

A standby used for high availability has a different purpose from a read replica. A read replica serves read traffic and can be part of a migration or recovery design, but it does not automatically take over the primary role in every topology. A high availability standby participates in regional failover and is managed as part of the primary instance configuration. Do not count a read replica as proof that regional HA is enabled.

Maintenance also needs a plan. The service may perform maintenance on the primary and use the standby to reduce the interruption, but applications still need robust connection behavior. Review maintenance windows, notification routes, and client timeouts. Avoid setting a short timeout that causes a retry storm when the database endpoint is transitioning. Backoff and jitter spread reconnect attempts and reduce pressure after service returns.

### The recovery objective includes the application

A database failover test should measure more than the time until the instance reports healthy. Measure when the application can authenticate, execute a representative query, commit a write, and resume the normal request rate. Check connection pools for stale sessions. Verify that monitoring detects both the database event and the customer-visible symptom. A dashboard that only shows instance status can miss a failed application secret, a broken network route, or a pool configured with the wrong endpoint.

The recovery procedure should identify who can initiate a test, who observes the application, and what condition stops the exercise. Capture timestamps for the initiating action, loss of existing sessions, successful reconnect, and completion of an end-to-end transaction. These measurements establish whether the business recovery target is realistic. If the measured interruption is too long, investigate client retry logic and workload behavior before assuming that another database replica alone will solve it.

### Compare availability choices

| Choice | Main failure addressed | Operational note |
|---|---|---|
| Zonal Cloud SQL | Instance-level problems within a zone | Simpler topology, but no cross-zone standby |
| Regional HA Cloud SQL | Failure of the primary zone | Standby is in another zone; clients reconnect |
| Read replica | Read scaling or a replication target | Not equivalent to an HA standby |
| Cross-region recovery design | Regional disaster | Requires separate routing and recovery decisions |

## How it works in practice

A team first inventories the engine, instance configuration, current backup settings, application endpoint, and measured connection behavior. It then schedules a test outside the order-import peak. The change plan identifies the HA setting, application owner, monitoring query, and rollback criteria. Use the Cloud SQL console or the documented `gcloud sql instances patch` workflow to change instance settings only after checking the exact engine and supported configuration. Do not paste an assumed command into a production terminal without reviewing the current CLI reference and instance name.

A small application-side test can demonstrate the recovery contract. The following pseudocode is deliberately database-driver neutral because reconnect APIs differ by language and library:

```text
for attempt in retry_policy:
    connection = pool.acquire()
    try:
        begin transaction
        write order using unique request_id
        commit
        return success
    except connection_lost:
        discard connection
        wait exponential_backoff_with_jitter(attempt)
raise service_unavailable
```

The unique request identifier prevents a client retry from creating a second order if the first commit succeeded but the response was lost. The application must check that key before repeating a non-idempotent operation. Keep retries bounded so an outage does not hold user requests indefinitely.

Before the test, record the primary instance state and run a read and write from the same application path used by users. During the exercise, watch connection errors, request latency, retry counts, and database health. After failover, confirm that a new connection reaches the expected database and that a committed transaction remains present. Do not rely on an old pooled session as the health check. Finally, compare the measured outage with the approved recovery objective and record any gaps as assigned work.

The engineer should also confirm who owns the database setting and who owns the client behavior. A platform team can enable regional availability, but an application team controls pool eviction and retry limits. Put both actions in the same change record. During an incident, operators need a clear contact path and a known decision owner. Without that agreement, one team may declare recovery while users still see failed transactions.

Recovery evidence should be repeatable. Save the test date, instance configuration, client release, workload shape, and measured timestamps. Re-run the exercise after a major driver or connection-pool change because those components influence reconnection behavior. A successful drill proves only the tested configuration and path. It should not be generalized to an untested region or a different database engine.

:::warning Common pitfalls
- **Treating a read replica as the HA standby.** Confirm the instance's actual availability configuration.
- **Assuming the endpoint preserves sessions.** Expect clients to reconnect after existing connections break.
- **Testing only the control plane.** Verify a representative application read and write.
- **Ignoring duplicate retries.** Make writes idempotent or reconcile their outcome before retrying.
- **Calling regional HA regional disaster recovery.** Use a separate cross-region design for regional loss.
:::

:::exam-lens Exam focus
- Distinguish regional Cloud SQL HA from a read replica.
- Match the standby placement to the failure domain being addressed.
- Include application reconnection and retry behavior in recovery planning.
- Validate recovery with a measured end-to-end test.
:::

## Summary

- Cloud SQL regional HA pairs a primary with a standby in another zone in its region.
- Failover interrupts existing connections, so clients need safe reconnect behavior.
- Regional HA and cross-region disaster recovery address different failure scopes.
- A recovery test must verify application transactions and measure elapsed recovery.
