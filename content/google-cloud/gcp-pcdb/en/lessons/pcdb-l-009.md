---
id: pcdb-l-009
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.3
lang: en
title: Choose a Cloud SQL connection path
summary: Compare direct IP connectivity, the Cloud SQL Auth Proxy, and connectors against an application tier's
  network and identity needs.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/connect-overview
  title: Connect to Cloud SQL from external applications (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud SQL Auth Proxy
- url: https://docs.cloud.google.com/sql/docs/mysql/sql-proxy
  title: About the Cloud SQL Auth Proxy (Google Cloud)
  checked: '2026-12-13'
  expect:
  - does not provide a new connectivity path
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
A retail company moves a reporting service from a data center to Compute Engine. The service must reach a Cloud SQL for MySQL instance, and the security review asks how network reachability and database authorization will be controlled. The team must choose a connection path that fits its topology without confusing transport protection with user permissions.
:::

## What you need to know

### Treat connectivity as several decisions

A database connection has a network path, a transport protection mechanism, and an authentication identity. These solve different problems. A route or private address determines whether packets can reach the instance. TLS or a supported proxy path protects the connection. IAM and database credentials determine whether the caller can establish a session and what it can do after connecting. A strong design records each decision instead of calling a connection simply “secure.”

Cloud SQL offers public and private IP connectivity options, and application connection methods vary by environment. The right method depends on where the client runs, how its identity is supplied, and whether operators want a local proxy process or a direct socket. The Cloud SQL Auth Proxy and language connectors use Google Cloud APIs and supported authentication to establish connections. They do not create an alternate network route around firewall and IP configuration. Confirm the instance's connectivity configuration before installing a client-side component.

### Proxy and connector behavior

The Cloud SQL Auth Proxy provides a local endpoint for an application and handles connection establishment to Cloud SQL. It can simplify certificate and authorization handling compared with implementing those details in every application. It does not expose a database to the internet by itself, and it does not replace database user accounts or SQL grants. The workload identity used by the proxy needs the required Cloud SQL permissions, and the database still evaluates the database user used by the application.

A language connector offers a similar managed connection pattern integrated with an application's runtime. Choose a connector when its language support and deployment model fit the service. Choose the proxy when a local process is easier to operate across an application that cannot use a connector library. Direct connections may be appropriate where network paths and TLS are deliberately managed and the application can safely maintain those settings. Review failure behavior, credential rotation, observability, and ownership before selecting.

### Match the path to the network

Private IP is useful when clients can communicate over an appropriately configured VPC path and the organization wants database traffic to remain on private addressing. Public IP can serve clients that cannot use private connectivity, but it requires deliberate authorized-network configuration and secure transport. A proxy does not make a client on an unrelated network able to reach a private address. Cloud VPN, Cloud Interconnect, VPC peering, or another supported network design may be required for a remote environment.

Do not infer that a private address automatically means the database is unreachable by unauthorized principals. Network reachability narrows exposure, while IAM and database access controls still matter. Similarly, a public address does not mean every source can connect when access is restricted. Keep the route decision and the identity decision in separate review checklist items.

### Compare common patterns

| Pattern | Useful when | Main review point |
|---|---|---|
| Cloud SQL Auth Proxy | The app benefits from a local endpoint and proxy-managed connection setup | Verify workload IAM, process lifecycle, and a valid path to the instance |
| Language connector | The runtime has a supported connector and library lifecycle is manageable | Track library updates, identity, and connection limits |
| Direct connection | The team explicitly manages network access and TLS in the client | Validate certificate handling, routes, firewall rules, and credential rotation |
| Private IP | Client and instance have a supported private network relationship | Confirm VPC configuration, DNS or address use, and route reachability |

## How it works in practice

A platform engineer first records the instance connection name and the chosen client identity. The application runs on a Compute Engine VM with a service account. The team enables the Cloud SQL Admin API, grants the identity the required Cloud SQL connection permission, installs the proxy as a managed service, and configures the app to use its local listener. Database credentials are provisioned separately and restricted to the reporting schema.

The operational review can follow this sequence:

1. Confirm the Cloud SQL instance's IP configuration and the VM's network location.
2. Verify that the VM identity has only the required Cloud SQL IAM permission.
3. Run the proxy under the service manager with the instance connection name.
4. Configure the application to connect to the local address and expected port.
5. Test a read-only query, then inspect proxy and database logs.
6. Rotate the database credential through the approved secret process and retest.

The exact proxy invocation and deployment flags should be taken from the current product guide for the operating system and release. Avoid copying an old command from an incident ticket without checking its flags. The architectural point is that the proxy binds a local endpoint while authenticated Google Cloud APIs help establish the connection. Application SQL still traverses a database session with its own user and privileges.

For a service hosted outside Google Cloud, the design review must include network access to the instance and a supported way to authenticate the proxy or connector. A private instance address is reachable only from networks with the required connectivity. If the service uses public IP, authorized networks and TLS settings become explicit controls. A proxy alone cannot remedy a missing route or a denied source range.

During a failure, test each layer independently. Check whether the workload can reach its configured endpoint, whether the proxy or connector can authenticate, whether Cloud SQL accepts the connection, and whether the database user can execute the requested statement. This avoids responding to an IAM denial by opening a firewall or responding to a route issue by broadening SQL grants. Capture timestamps and connection errors without logging secrets.

### Connection capacity and ownership

The connection method also affects operations at scale. A proxy or connector can make authentication easier, but the application remains responsible for opening and closing database sessions sensibly. A burst of short-lived serverless instances can create a connection spike even when each instance is correctly authenticated. Use bounded connection pools where the runtime supports them, set pool sizes from the database capacity plan, and monitor active sessions. A pool is not a substitute for capacity planning: it limits concurrency at one client boundary, while the database may have many other clients.

Assign ownership for the proxy process or connector library. The service team should know who patches it, where its logs go, how it restarts, and how credentials are delivered. If a VM restart leaves the application healthy but the proxy stopped, the symptom looks like a database outage. A managed service definition, health check, and alert can make that dependency visible. For a library connector, include its release and configuration in the application's deployment record.

The team should also decide what information is safe to log. Connection errors and instance identifiers help operators find a failed path. Passwords, access tokens, and full connection strings can grant access and should not appear in ordinary logs or tickets. Review debug logging before enabling it during an incident, then return it to the normal level after diagnosis. Audit records and application logs answer different questions: one identifies database or administrative activity, while the other helps link a request to an application operation.

:::warning Common pitfalls
- **Treating a proxy as a network tunnel.** Verify that the client has a supported path to the instance.
- **Treating IAM as a database role.** Grant connection permissions and SQL privileges in their respective systems.
- **Assuming private IP removes access control work.** Restrict identities and database grants as well as routes.
- **Using public IP with a broad source range for convenience.** Limit authorized sources and document exceptions.
- **Sharing a database password in service configuration.** Use a controlled secret delivery and rotation method.
:::

:::exam-lens Exam focus
- Separate network reachability, connection authentication, and database authorization.
- Select a proxy, connector, or direct connection based on client environment and operations.
- Recognize that a proxy does not create missing network connectivity.
- Identify the additional controls needed for public and private IP designs.
:::

:::predict A Compute Engine reporting service needs Cloud SQL access. Its VM uses a service account, but the instance route and database user are configured separately. What should the review verify before selecting the proxy?
Confirm a supported network path to the instance, grant only the needed Cloud SQL IAM permission to the VM identity, and separately verify database credentials and SQL grants. The proxy does not create a missing route or replace database authorization.
:::

```oca-lab
{
  "id": "pcdb-connection-path",
  "type": "branch",
  "title": "Choose connectivity: Cloud SQL",
  "prompt": "A Compute Engine service needs Cloud SQL access. Network and identity controls are separate.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "What must be verified before enabling the proxy?",
      "choices": [
        {
          "label": "Assume the proxy creates a route to any private instance.",
          "verdict": "avoid",
          "outcome": "A missing private route remains unresolved.",
          "explain": "A proxy does not create missing network connectivity."
        },
        {
          "label": "Verify a supported route and the VM identity’s needed Cloud SQL connection permission.",
          "next": "action",
          "verdict": "best",
          "outcome": "The review covers both the network path and connection identity.",
          "explain": "The proxy needs network reachability and authorized workload identity."
        }
      ]
    },
    "action": {
      "prompt": "The proxy connects, but the SQL query is denied. What should the team inspect?",
      "choices": [
        {
          "label": "Grant broader proxy IAM permissions to fix SQL grants.",
          "verdict": "avoid",
          "outcome": "Additional proxy permissions do not authorize a SQL operation.",
          "explain": "IAM connection permission does not grant SQL privileges."
        },
        {
          "label": "Check the application database user and SQL grants separately from proxy IAM.",
          "verdict": "best",
          "outcome": "SQL privileges can be checked for the actual database user.",
          "explain": "Connection permission and database authorization govern different layers."
        }
      ]
    }
  }
}
```

## Summary

- A connection design includes a route, a protected transport, and an identity.
- Proxies and connectors simplify connection setup but do not replace database permissions.
- Private IP requires a valid network relationship between the client and instance.
- Public IP should use narrow source access and the required secure connection settings.
- Troubleshoot each layer separately before changing controls.
