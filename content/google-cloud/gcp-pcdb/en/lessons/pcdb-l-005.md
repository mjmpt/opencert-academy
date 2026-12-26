---
id: pcdb-l-005
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.2
lang: en
title: Protect a Cloud SQL service from a zone failure
summary: Select regional high availability when a managed relational workload must recover from a zonal failure,
  and define the limits of that protection.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/availability
  title: Availability in Cloud SQL
  checked: '2026-12-13'
  expect:
  - For applications that require high availability
  - automatically brings up the instance in the secondary zone
- url: https://docs.cloud.google.com/sql/docs/mysql/high-availability
  title: About high availability in Cloud SQL
  checked: '2026-12-13'
  expect:
  - primary and secondary zone within the configured region
  - standby instance becomes the new primary instance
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
A payroll provider runs a Cloud SQL for PostgreSQL instance in one zone. A service review finds that a zonal outage would require a manual restore, while the application team expects database service to resume without changing its configured endpoint. The platform owner must select an availability design and document what failure it covers.
:::

## What you need to know

### Zonal and regional availability

A standalone Cloud SQL instance has zonal availability. Cloud SQL can recover it automatically from a VM host failure, but a standalone instance is not automatically recovered from an entire zone outage. Restoring it in a healthy zone or promoting a read replica requires an operator decision and takes a recovery window. This may be acceptable for a development database or a workload whose recovery time objective (RTO) allows manual action.

Regional availability, also called high availability (HA), places the primary and standby resources in separate zones in the selected region. Cloud SQL synchronously replicates writes to persistent disks in both zones. If the primary becomes unavailable, Cloud SQL performs a failover and brings up the instance in the secondary zone. Applications continue to use the same instance IP address. That behavior addresses a zonal failure, not every possible outage. A regional design does not protect against a region-wide loss, accidental deletion, corrupted data, a bad schema change, or application credentials being compromised.

HA is a resilience mechanism, not a backup. Replication copies valid writes as they occur. If an operator deletes a table or an application writes incorrect values, the standby reflects those changes. Backups and point-in-time recovery address logical mistakes and provide a separate recovery path. A disaster recovery plan should name both kinds of control and assign tested recovery procedures.

### Requirements before selecting HA

Start with the business impact and recovery targets. Ask how long the service may be unavailable, how much committed data the business can lose, and which failure domain matters. Cloud SQL HA is appropriate when a workload needs automatic recovery from a zone failure and can use a regional instance. It does not by itself satisfy a requirement to survive regional unavailability. Cross-region replicas or another documented recovery design may be needed for that requirement.

Confirm the engine and edition support the needed configuration, the selected region is acceptable, and the application can reconnect after a database failover. Connection pools may hold stale sessions. Clients should use bounded retries with backoff and should not assume an interrupted transaction committed. Validate idempotency before automatically retrying writes. The database endpoint remains stable, but existing TCP sessions do not become uninterrupted sessions.

A standby is not a read scaling target. If the workload needs read capacity, plan a read replica or a different service configuration for that purpose. A replica can also be part of a manual DR plan, but it does not become an HA standby merely because it is in another region. Distinguish the role, failover behavior, replication mode, and operator action required for each resource.

### Comparing the recovery controls

| Control | Main failure addressed | Recovery behavior | Limitation |
| --- | --- | --- | --- |
| Zonal standalone | VM host failure | Managed host recovery; zone recovery needs a manual restore or replica promotion | Not automatic for a zonal outage |
| Regional HA | Primary-zone failure | Managed failover to a standby in another zone | Does not protect against region loss or logical corruption |
| Read replica | Read scaling or planned recovery option | Reads can be served separately; promotion is an operator action | Not equivalent to synchronous HA |
| Backup or PITR | Deletion, corruption, or historical recovery | Restore a database to a selected recovery point | Restore takes time and needs a recovery runbook |

## How it works in practice

A retail analytics service has a primary PostgreSQL database in `us-central1`. Its objective allows a short reconnect window but does not permit a full-day manual rebuild after a zone failure. The team chooses regional HA in that region, retains backups for logical recovery, and creates a separate regional DR runbook for a region-level incident.

Before the change, the operator records the instance name, engine version, region, maintenance preferences, private connectivity settings, backup policy, and dependent services. In the console, the operator opens the instance, edits the availability configuration, selects regional availability, and confirms the secondary zone. In an infrastructure deployment, the equivalent setting is expressed in the Cloud SQL instance resource's availability configuration. The team reviews the proposed change and any restart or failover impact before applying it.

The application team then rehearses a failure response in a nonproduction environment. A test client opens a connection, runs a short transaction, observes a forced or simulated failover using the documented procedure, and reconnects. The test records interruption time, retry behavior, and whether the client can distinguish an uncertain transaction result. Operators alert on database availability and application connection errors, not only on a successful cloud resource health check.

The recovery record distinguishes the active HA path from the regional DR path. For a zonal incident, Cloud SQL manages the standby transition. For a regional incident, the on-call lead follows the separate replica or restore procedure, validates the selected recovery point, and coordinates application routing. This separation prevents a team from promising multi-region recovery based on a same-region standby.

A useful review table for the change request is:

| Review question | Evidence to record |
| --- | --- |
| Which failure is covered? | Loss of the primary zone within the chosen region |
| What address does the client use? | The instance endpoint retained through HA failover |
| How does the app recover? | New connections, bounded retries, transaction handling |
| What is outside this design? | Region loss, logical corruption, deletion, and credential misuse |
| How is data restored? | Backup or PITR runbook tested separately |

The owner should also confirm that the maintenance plan and backup schedule remain appropriate after enabling HA. Availability configuration affects the failure model, but it does not remove the need to test application behavior or restore procedures. Record test evidence with the change so the next operator knows which assumptions were validated.

:::warning Common pitfalls
- **Treating a standby as a backup.** Replication preserves current database changes, including harmful ones. Keep independent backup and PITR procedures.
- **Assuming the standby serves reads.** HA protects availability. Select a read replica or another read scaling approach when the workload needs more read capacity.
- **Promising regional recovery from same-region HA.** A zonal standby does not cover loss of the whole region. Write a separate regional DR plan.
- **Assuming sessions survive failover.** Clients must reconnect, handle transient errors, and account for transactions with uncertain outcomes.
- **Using HA without a target.** Choose the configuration from stated RTO, recovery point, and failure-domain requirements, not from a generic preference for redundancy.
:::

:::exam-lens Exam focus
- Distinguish zonal standalone recovery from regional HA failover.
- Match HA to a zone failure requirement and identify what it does not cover.
- Separate availability failover from backup and point-in-time recovery.
- Include application reconnection behavior in a practical availability design.
:::

:::predict The payroll Cloud SQL instance is zonal, and the recovery plan requires manual restore after a zone outage. The service objective allows only a short reconnect window. Which availability design fits the evidence?
Use regional high availability for zonal failover, then verify reconnect behavior against the objective. Keep backups for data recovery and a separate plan for region-level failure.
:::

## Summary

- Cloud SQL regional availability places the primary and standby in separate zones.
- HA can recover from a zone failure while retaining the instance address.
- A standalone instance needs manual recovery after a zonal outage.
- HA does not protect against regional loss or logical data corruption.
- Backups, replicas, and client retry behavior serve different recovery needs.
