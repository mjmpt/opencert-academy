---
id: pcd-l-4.1a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.1]
lang: en
title: "Connect application workloads to managed databases"
summary: "Choose a database client path, use workload identity, and bound connection pools for reliable application reads and writes."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/connect-run
    title: "Connect Cloud Run to Cloud SQL"
    checked: 2026-12-19
    expect: ["Cloud SQL Auth Proxy", "Cloud Run"]
  - url: https://cloud.google.com/sql/docs/mysql/manage-connections
    title: "Manage database connections"
    checked: 2026-12-19
    expect: ["connection pool", "Cloud SQL database connections"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A reservation service moves from a single VM to Cloud Run. Each instance opens a new database connection for every request. During a traffic spike, the Cloud SQL instance reaches its connection limit and requests fail, even though Cloud Run has available capacity. The team must choose a supported connection method, use the right identity, and bound aggregate connections.
:::

## What you need to know

### Select a client path that fits the compute platform

Google Cloud databases offer different client and connectivity patterns. Cloud SQL can be accessed by applications using a connector or Auth Proxy approach that handles connection authorization and encryption for supported configurations. Direct IP connections may also be possible with appropriate networking and SSL settings. Confirm the selected method for the database engine and runtime platform.

Cloud Run instances are replaceable and can scale horizontally. An application should not assume that one instance remains available indefinitely or that local state persists. Use a connection pool within each instance, but bound its size because the total pool size multiplies by the number of instances. Include rollout overlap and background jobs in the calculation.

Spanner and Firestore use different client libraries and scaling models from Cloud SQL. Use the supported service client rather than inventing a SQL connection pattern. BigQuery is intended for analytical queries rather than each transactional web request. Choose the datastore and client based on the data access pattern.

### Keep authentication separate from database authorization

The Cloud Run runtime service account is the workload identity. It can be granted permissions needed by the selected connector or API. Database-level users and roles may still apply, depending on the database engine and connection method. Do not assume that IAM alone grants every SQL statement or that a database password alone satisfies cloud API authorization.

For password-based database access, store credentials in Secret Manager and grant the runtime identity access to the specific secret. Rotate credentials and test the application after rotation. Never put passwords in source control, build args, container layers, or exception messages. For IAM database authentication where supported, evaluate the service and engine requirements and least-privilege model.

### Bound pools and plan transaction behavior

Connection pools avoid repeated handshakes and help cap active database connections. A pool that is too small queues requests inside the application; one that is too large can exhaust database connections. Calculate the worst-case pool count across all Cloud Run instances, jobs, admin tools, and deployment overlap. Consider using a maximum instance limit as an additional protection.

Keep transactions short. Do not hold a database transaction while waiting for an external API or user response. Use parameterized queries to prevent SQL injection and make query plans predictable. Handle transient connection failures safely, and make write operations idempotent where callers may retry after a timeout.

| Access concern | Design choice | Validation |
|---|---|---|
| Network path | Connector, proxy, or controlled direct connection | Confirm reachability and encryption |
| Cloud identity | Runtime service account | Test with deployed identity, not developer credentials |
| Database identity | IAM or database user as supported | Restrict schema and statements |
| Connections | Bounded per-instance pool and service maximum | Calculate aggregate worst case |
| Secret rotation | Secret Manager version or IAM auth | Verify new credential before disabling old |

## How it works in practice

The team uses the documented Cloud SQL connection method for Cloud Run. The runtime account receives only the Cloud SQL connection permission and access to the required database credential if password authentication is used. It is not granted project-wide administration. The application initializes a bounded pool and reuses it across requests within an instance.

The database team provides a connection budget. Suppose the database can reserve 240 connections for the service and each instance pool allows 8. The service maximum should stay below 30 instances, with additional headroom for migrations and rollout overlap. The team validates actual connection behavior in a load test rather than assuming every request uses one connection for its full duration.

```text
Connection budget
service connection allowance: 240
per-instance pool maximum: 8
theoretical instance ceiling: 240 / 8 = 30
planned service maximum: below 30 to reserve headroom for overlap and jobs
```

The release test verifies database access from a deployed Cloud Run revision. It checks a read, a parameterized write, timeout behavior, and pool cleanup. The team measures connection count and request latency while increasing traffic. If connection use grows faster than expected, it investigates pool initialization and request lifecycle before raising the database limit.

When a deploy changes the runtime service account, the team verifies access before sending user traffic. When rotating a secret, it adds a new version, deploys or reloads the application, confirms successful database connections, and only then disables the prior version. Operators monitor connection failures and database health during that change.

Network configuration is part of database connectivity. A private IP database needs a route from the runtime through an appropriate VPC connection path. A connector or proxy does not automatically create every firewall rule or private route the application needs. Validate DNS resolution, route selection, egress configuration, and database authorization from the deployed service. A local laptop test may use a different network path and cannot prove production reachability.

Consider transaction and connection behavior during shutdown. Cloud Run may stop an instance when scaling down. The application should close pools gracefully and avoid relying on process-local connection state after termination. For a database failover or maintenance event, clients should reconnect with bounded retry and avoid a synchronized reconnect storm. Monitor connection churn as well as active connection count.

## Case evidence: Connection pool incident

At 10:14 UTC, Cloud Run request volume stayed near 42 requests per second while open database connections rose from 68 to 198. The Cloud SQL connection limit is 200. The deployment at 10:02 changed maximum instances from 8 to 24, and each instance has a pool maximum of 10. CPU on the database is 38 percent, and query latency is unchanged. The strongest explanation is connection multiplication from the larger instance ceiling, rather than a slow query or database CPU saturation. Confirm by comparing active instances, pool settings, and connection metrics over the same interval. A credential failure would usually produce authorization errors, not a connection count that tracks instance growth. A safe response is to cap concurrency and instance growth within the approved service budget, then measure queueing and error rate. Do not lower the pool blindly: that can move pressure into application wait time. Record the original values and rollback before changing configuration.

:::predict The service has 198 of 200 database connections in use after the instance ceiling rose, but query latency and database CPU remain stable. Which evidence should drive the first response?
Treat the instance and pool multiplication as the leading hypothesis. Compare active instances with per-instance pool limits, then apply an approved cap and watch connection count, latency, and errors. The evidence does not support a query performance fix yet.
:::

:::warning Common pitfalls
- **Opening a new connection per request.** Reuse a bounded pool.
- **Multiplying pool size by one instance only.** Include autoscaling and rollout overlap.
- **Using a developer credential in production.** Test the runtime service account.
- **Assuming the connector grants database data access.** Check both cloud and database authorization.
- **Holding transactions during external calls.** Keep transaction scope short.
- **Rotating a password without observing consumers.** Validate the new secret before disabling the old one.
:::

:::exam-lens Exam focus
- Select the documented client and connection approach for the database and runtime.
- Separate workload IAM permissions from database privileges.
- Estimate maximum connections from pool size and instance count.
- Apply secure credential storage and rotation.
- Make retries and writes safe under connection interruptions.
:::

## Summary

- Managed databases use service-specific connection and client patterns.
- The runtime identity and database permissions solve different access layers.
- Pool size multiplies across scaled instances and rollout overlap.
- Bound connections and transactions to protect latency and database capacity.
- Test using the deployed identity and monitor connections during changes.
