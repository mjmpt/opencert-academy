---
exam: lpi-devops-200
lang: en
id: lpidev-l-004
objective_ids:
- lpi-devops-200-701.2
level: Professional
title: Set boundaries for managed cloud services
summary: Compare managed cloud services with open source components and choose boundaries that preserve portability,
  operational ownership, and recovery options.
audience: Linux administrators and developers designing deployable services.
goal: Select a suitable platform component by matching service requirements to the operational responsibilities
  retained by the team.
scenario: A regional logistics company is moving a shipment API from two hand-built virtual machines. The change
  board wants fewer maintenance tasks, but the security lead requires a documented recovery path and a tested exit
  plan.
topics:
- Managed services and operational responsibility
- Open source counterparts and portability
- Service boundaries, data ownership, and recovery
origin: ai-draft
status: draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: DevOps Tools Engineer Exam 701 Objectives (LPI)
  checked: '2026-12-13'
  expect:
  - Standard Components and Platforms
  - Features and concepts of computing services / IaaS
- url: https://kubernetes.io/docs/tutorials/
  title: Kubernetes Tutorials
  checked: '2026-12-13'
  expect:
  - Kubernetes Basics
  - Kubernetes
exam_version: 2.0 (objectives 2.0.0)
---

:::brief Scenario
The logistics team runs its API and PostgreSQL database on two virtual machines. Patching, failover, backups, and capacity planning consume the on-call rotation. The cloud proposal replaces the database with a managed database service and puts the API in a managed container platform. The board asks what work disappears, what remains, and whether the company can still recover without the original provider.

The correct answer is not that managed means responsibility-free. The provider operates some layers. The application team still owns its configuration, data classification, identity choices, deployment process, and recovery evidence. The architecture must make those boundaries explicit before migration.
:::

## What you need to know

### Managed services change the responsibility boundary

A cloud platform service bundles infrastructure and operational work behind an API or console. A managed database may handle host provisioning, routine patching, and replication mechanics. A managed container platform may schedule containers and replace failed workers. These are service capabilities, not a transfer of every risk to the provider.

The customer still chooses who can administer the service, which network paths can reach it, what data enters it, and how application versions are released. The customer must understand the provider's backup and recovery controls, configure them, and prove that the application can use the recovered data. A backup setting that nobody has restored is an assumption, not a recovery procedure.

An open source counterpart can supply a similar function under the team's control. PostgreSQL can run on a virtual machine or in a Kubernetes cluster. Kubernetes can schedule application containers across nodes. Prometheus can collect metrics from reachable targets. These components offer control over deployment and configuration, but the team must provision, upgrade, secure, monitor, and recover the infrastructure around them.

### Compare total operational ownership

Compare the entire service boundary, not just the software license. With a self-managed database, the team owns operating-system maintenance, database installation, replication configuration, disk growth, backups, restore drills, and failover automation. A managed database can reduce host duties, while leaving schema design, query behavior, access policy, retention requirements, and application compatibility with the customer.

The same distinction applies to compute. A managed container platform may operate the control plane and worker lifecycle. The team still packages a correct image, defines resource requests, configures health checks, handles secrets, and observes application behavior. A platform does not correct an application that leaks memory or retries a failed dependency forever.

### Evaluate portability as a practical cost

Portability is the ability to move a workload or its data without unacceptable redesign, downtime, or cost. It is not achieved merely because a service uses containers or an open standard. Provider-specific identity integrations, proprietary queue semantics, database extensions, and managed event triggers can create dependencies outside the container image.

A useful review lists the portable and provider-specific parts separately. Identify the authoritative copy of each dataset. Record export formats, schema migration steps, network assumptions, identity mappings, and any provider API calls. Then estimate the engineering and outage effort required to move each part. A documented exit plan should name the target environment and a tested sequence, rather than say only “we can move later.”

### Choose where a managed boundary helps

A small team with a strict uptime target may rationally pay for a managed database because it lacks staff to operate failover safely. A team with a validated Kubernetes platform and special database requirements may run its own database. Neither is universally better. The choice depends on skills, service guarantees, data constraints, latency, cost controls, and recovery objectives.

Use a managed service when its operational features match the requirement and its limits are acceptable. Use a self-managed component when control, supported extensions, deployment environment, or predictable behavior outweigh the additional operations work. A mixed design is common. For example, a managed database can back an application deployed to an open source Kubernetes distribution.

## How it works in practice

The change owner creates a decision record with evidence rather than selecting a service by label. The team starts with a short inventory:

```text
API compute: container image, Linux/amd64, stateless after request completion
Database: PostgreSQL, 420 GB, private network only
Recovery target: restore service within 2 hours
Data loss target: no more than 15 minutes
Current backup: nightly VM snapshot, restore never rehearsed
```

The team tests each proposal against the same criteria. For a managed database, it confirms that the selected service supports the required PostgreSQL version and extensions. It verifies private connectivity, encryption settings, identity integration, backup retention, and point-in-time recovery behavior in the vendor's current service documentation. It creates a disposable database, restores a backup, and times the full application recovery. It also checks whether exports preserve required schema and data types.

For a self-managed alternative, the team writes down who patches the operating system and database, how replicas are promoted, how backups are encrypted, where copies are stored, and which alert pages the operator. It runs the same recovery drill. If the team cannot meet the recovery targets with its available staff, the lower infrastructure bill does not make the design operationally cheaper.

A Kubernetes deployment can make the API runtime more replaceable, but it does not make its database portable by itself. The team stores the image in an OCI registry, keeps deployment manifests or Helm values in version control, and avoids putting persistent data inside an ephemeral container filesystem. The data migration plan remains a separate work item.

Finally, the owner writes a provider exit runbook. It includes a tested data export, destination sizing, credentials and network prerequisites, DNS or routing changes, validation queries, a rollback point, and the decision maker who approves cutover. The runbook also lists proprietary features that would need replacement. A quarterly tabletop exercise can expose stale assumptions before a real outage.

| Choice | Provider or team operates | Usually still owned by application team | Good fit when |
|---|---|---|---|
| Managed database | Database hosts and service control plane | Schema, access policy, query behavior, restore validation | Staff capacity or recovery operations are constrained |
| Self-managed database | Only underlying infrastructure provider | Installation, patching, replication, backup, failover | Special control or extensions justify operational work |
| Managed container platform | Platform control plane and some worker lifecycle | Images, deployment config, health, identity, application reliability | Teams want a managed runtime boundary |
| Self-managed Kubernetes | Infrastructure provider only | Cluster lifecycle, network, upgrades, scheduling policy | Team has platform expertise and needs cluster control |


### Worked diagnostic: managed database latency after maintenance

The operations dashboard shows a rise in database p95 latency during the provider's announced maintenance window. Application request latency rose at the same time, while CPU on the application workers remains stable. Connection failures are concentrated in one region; the database service status page reports a maintenance event there. These signals support a provider-boundary investigation, but they do not prove that the application is uninvolved. A connection pool leak or burst of retries could amplify a provider slowdown.

Capture the time range, affected region, request and database latency, connection-pool utilization, retry counts, and provider event identifier. Compare the affected region with a healthy region using the same workload and measurement window. Check whether error and retry rates rose before or after database latency. If retries climbed first, inspect application timeout and retry behavior before increasing capacity. If provider latency rose first while pool use stayed within its normal range, coordinate with the provider owner and use the documented continuity plan. Do not fail over solely because a status page is yellow; verify data replication health, write ownership, and failback criteria first.

After recovery, update the service runbook with the ownership boundary: which team checks the application pool, which team contacts the provider, and who can authorize failover. Managed service operation reduces some infrastructure work but does not transfer application-level correctness or incident decisions automatically.
:::predict Evidence: regional database p95 and application latency rose together during provider maintenance; application CPU is steady, but retry counts are not yet checked. What should be compared before failover?
Compare retry and pool signals over the same time window in affected and healthy regions, then verify replication and write ownership before any approved failover. Provider status alone is not sufficient evidence.
:::

:::warning Common pitfalls
- Treating a managed label as proof that backups are enabled. Verify settings and perform a restore.
- Comparing only monthly infrastructure charges. Include staff time, incident exposure, migration work, and recovery exercises.
- Assuming container packaging removes provider dependence. Inventory APIs, identity, storage, and data services too.
- Choosing self-managed software because it is open source, then leaving no owner for patching or failover.
- Calling an export format a complete exit plan. Test whether the application can run against the exported and restored data.
- Confusing provider uptime commitments with application availability. The application can still fail through bad releases, exhausted quotas, or broken dependencies.
:::

:::exam-lens Exam focus
- Identify the operational tasks transferred to a platform service and those retained by the customer.
- Compare a managed component with an open source counterpart using control, staff skill, recovery, and portability.
- Recognize that containers improve packaging consistency but do not automatically make data or service integrations portable.
- Select service boundaries based on workload requirements rather than assuming either managed or self-managed is always preferred.
- Explain why backup configuration and a successful restore test are different evidence.
:::

## Summary

- Managed services reduce selected infrastructure duties, not application ownership.
- Open source components provide control while adding patching, monitoring, and recovery work.
- Portability requires reviewing data, identity, APIs, and operational procedures.
- Compare choices against the same service requirements and recovery targets.
- A tested exit and restore procedure makes architectural claims measurable.
