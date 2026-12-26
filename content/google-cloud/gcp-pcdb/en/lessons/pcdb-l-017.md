---
id: pcdb-l-017
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.1
lang: en
title: Separate network reachability from database identity
summary: Trace a connection from workload to database and assign a distinct control
  to each access boundary.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/connect-auth-proxy
  title: Connect using the Cloud SQL Auth Proxy
  checked: '2026-12-13'
  expect:
  - Works with both public and private IP endpoints
  - Wraps the connection in a SSL/TLS layer
- url: https://docs.cloud.google.com/sql/docs/mysql/roles-and-permissions
  title: Cloud SQL roles and permissions
  checked: '2026-12-13'
  expect:
  - the account must have the Cloud SQL > Client role
  - the account must have the Cloud SQL > Client role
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
A claims processing service on Cloud Run times out when connecting to a Cloud SQL for PostgreSQL instance after a network change. The service account already has database read privileges, but the team has not checked whether it can establish the managed connection. The incident lead asks for a troubleshooting sequence that distinguishes routing, Cloud SQL connection permission, and database authorization.
:::

## What you need to know

### A database connection crosses separate boundaries

A successful database session depends on multiple checks. The workload first needs a network path to an endpoint. A connector or direct client then establishes a connection to the Cloud SQL instance. Google Cloud IAM can authorize a principal to connect to the instance. The database engine authenticates a database identity and checks its SQL privileges for the requested operation. These controls answer different questions. A network firewall does not grant a database role. A SQL `SELECT` grant does not create a route or give a service account Cloud SQL connection permission.

Cloud SQL Auth Proxy and language connectors handle the connection to the instance. The proxy uses Google credentials to validate the caller and establishes an encrypted connection authorized for the target instance. It supports both public and private IP endpoints. The proxy does not make the application’s SQL statements valid, create database tables, or decide which rows the application may read. Those remain database responsibilities.

### Pick an endpoint that fits the workload

A public IP endpoint can be reached over a public network path, subject to the configured connection method and network restrictions. A private IP endpoint requires the client to have network connectivity to the relevant VPC path. Private connectivity can reduce exposure, but it does not eliminate identity checks. The Auth Proxy can connect to either endpoint type, so the choice of proxy does not itself determine whether the instance is public or private.

A direct database client can be appropriate when network access, TLS configuration, and credential handling are deliberately managed. The Auth Proxy is useful when the team wants the connector to handle instance authorization and the encrypted transport. Applications on Google Cloud can use their attached service account rather than embedding a downloaded key. Keep the principal attached to the workload narrowly scoped and avoid sharing a human administrator identity with an application.

### IAM connection permission is not SQL privilege

For Cloud SQL, `roles/cloudsql.client` contains `cloudsql.instances.connect`, which authorizes connecting to Cloud SQL instances in the project. Google documentation also describes an IAM condition as a way to narrow a binding to a particular instance. This role does not grant a SQL user permission to query application tables. IAM database authentication adds a different IAM permission, `cloudsql.instances.login`, typically through Cloud SQL Instance User. The principal must also exist as a database user and receive database privileges when that authentication mode is used.

An application can use built-in database authentication or IAM database authentication. With built-in authentication, the database username and password are checked by the engine. With IAM database authentication, an access token is used to establish the database identity. Transport encryption remains a requirement for IAM database authentication. Avoid treating the token as a replacement for the network path or SQL grants.

### Distinguish workload credentials from user credentials

A human diagnostic client may use a user identity. A Cloud Run service should use its runtime service account. Separate identities improve audit and revocation. A shared service account obscures which service acted, while per-workload accounts require lifecycle ownership.

A project-level binding can affect every Cloud SQL instance in that project. An instance-specific condition may narrow connection permission. Database grants can restrict access to selected schemas or tables. Document ownership of each binding and database principal.

### Compare connection patterns

| Pattern | Connection control | Database identity | Main operational concern |
|---|---|---|---|
| Auth Proxy with built-in database user | IAM authorizes proxy connection; proxy encrypts transport | Database username and password | Protect and rotate database credentials |
| Auth Proxy with IAM database authentication | IAM connection and login permissions; proxy encrypts transport | IAM principal represented as database user | Enable the feature and manage database grants |
| Direct client with private IP | VPC path and client TLS configuration | Built-in or supported IAM database identity | Own network, TLS, and credential configuration |
| Public endpoint with allowlisted client | Public reachability and configured source restrictions | Built-in or supported IAM database identity | Restrict sources and monitor configuration changes |

## How it works in practice

For the claims service, identify the instance connection name, endpoint type, and Cloud Run service account. Determine whether it uses the Auth Proxy or a direct connector. Check Cloud SQL Client. For IAM database authentication, also check Cloud SQL Instance User and feature configuration. Finally, verify SQL grants.

Use a read-only diagnostic sequence. Do not grant broad roles just to see whether the timeout disappears. A controlled test can check the IAM binding and the instance configuration before deploying a new revision:

```sh
gcloud run services describe claims-api --region=us-central1 \
  --format='value(spec.template.spec.serviceAccountName)'
gcloud projects get-iam-policy claims-prod \
  --flatten='bindings[].members' \
  --filter='bindings.members:serviceAccount:claims-api@claims-prod.iam.gserviceaccount.com' \
  --format='table(bindings.role,bindings.condition.expression)'
gcloud sql instances describe claims-db --format='value(ipAddresses[].type,connectionName)'
```

The first command reports the runtime identity. The policy query shows connection roles and conditions. The instance query reports endpoint types and its connection name. These checks do not prove VPC reachability or SQL grants. Verify Cloud Run VPC configuration for private IP, then inspect database users and grants.

If the service uses the Auth Proxy, the application commonly connects to a local proxy endpoint. The exact deployment mechanism differs by runtime. In a containerized service, the proxy can run as a sidecar or as an integrated Cloud SQL connection mechanism. Confirm that the proxy is configured for the intended instance and listening endpoint. Check proxy logs for authorization or instance lookup failures. Check application logs separately for database authentication failures and SQL permission errors.

Change one control at a time. If Cloud SQL Client is missing, add the narrow binding and deploy or restart only as required by the runtime. If the instance requires private IP, confirm that the workload has a route to the VPC before changing SQL users. If IAM login works but queries fail with a permission error, the database grant is the relevant fix. Record the observed failure layer, the identity tested, and the change made in the incident ticket.

### Connection triage sequence

| Symptom | Likely boundary to inspect | Evidence to collect |
|---|---|---|
| Timeout before database handshake | Network route, endpoint, or listener | Endpoint type, VPC attachment, proxy logs |
| Proxy reports permission denied | IAM connect authorization or target instance | Runtime principal, role binding, condition |
| Login rejected for IAM user | IAM database login setup or user registration | Login role, feature state, database user list |
| Login succeeds but query is denied | Database privilege | Database role membership and object grants |

:::predict After a VPC route change, the Cloud SQL Auth Proxy reports that it cannot reach the private endpoint; the service account has Cloud SQL Client and the database role allows SELECT. Which check comes first, and why do the two grants not resolve the observed failure?

First verify private endpoint reachability and the workload network path, including the route and applicable connectivity configuration. IAM connection permission authorizes the managed connection, and SQL SELECT authorizes a database operation after login. Neither creates network reachability, so changing database grants cannot repair this reported stage.
:::

```oca-lab
{
  "id": "pcdb-017-connect-path",
  "type": "branch",
  "title": "Separate reachability from authorization",
  "start": "pcdb017-a",
  "nodes": {
    "pcdb017-a": {
      "prompt": "Cloud Run cannot reach a Cloud SQL private address after a route update. Cloud SQL Client is present and an SQL SELECT grant is documented. Which evidence comes first?",
      "choices": [
        {
          "label": "Add broader SQL table privileges",
          "verdict": "avoid",
          "outcome": "Cloud Run cannot reach a Cloud SQL private address after a route update. Cloud SQL Client is present and an SQL SELECT grant is documented. Which evidence comes first?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "SQL privileges apply after a database session exists. Broadening them cannot resolve a connection timeout to the private endpoint."
        },
        {
          "label": "Inspect the workload network path and private endpoint reachability",
          "verdict": "best",
          "outcome": "Cloud Run cannot reach a Cloud SQL private address after a route update. Cloud SQL Client is present and an SQL SELECT grant is documented. Which evidence comes first?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The reported failure is before database authorization. Verify the route and connectivity path first; the two grants do not create network reachability.",
          "next": "pcdb017-b"
        }
      ]
    },
    "pcdb017-b": {
      "prompt": "Route works, proxy still rejects connection",
      "choices": [
        {
          "label": "Replace the database user password",
          "verdict": "avoid",
          "outcome": "Route works, proxy still rejects connection: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The proxy rejection occurs before SQL password validation in this path. Preserve the staged evidence and inspect connection IAM first."
        },
        {
          "label": "Check the runtime principal and Cloud SQL connection IAM binding for the target instance",
          "verdict": "best",
          "outcome": "Route works, proxy still rejects connection: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "Once reachability is proven, the proxy authorization stage is the next boundary. Confirm the identity actually used by Cloud Run and its connection permission."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating `roles/cloudsql.client` as a database read role.** It authorizes the connection path. Grant SQL privileges through the database engine.
- **Assuming the proxy creates private connectivity.** It can use either endpoint type, but a private endpoint still needs a working VPC path.
- **Giving a workload Owner to clear a timeout.** Identify the missing permission and grant the smallest relevant role at an appropriate scope.
- **Debugging SQL grants while the proxy cannot connect.** Resolve the earliest failing boundary first, then test the next one.
- **Using a human credential in a production service.** Use the workload’s service identity and review its permissions independently.
:::

:::exam-lens Exam focus
- Distinguish network reachability, Cloud SQL connection authorization, database authentication, and SQL authorization.
- Choose an Auth Proxy or connector when encrypted, IAM-authorized Cloud SQL connectivity is needed.
- Recognize that `roles/cloudsql.client` grants connection permission, not application table access.
- Diagnose the failure using evidence from the layer that rejected the connection.
:::

## Summary

- Database access is a chain of independent network, IAM, authentication, and database authorization checks.
- The Cloud SQL Auth Proxy supports public and private IP endpoints and provides an authorized encrypted connection.
- Cloud SQL Client and Cloud SQL Instance User support different permissions.
- A successful connection does not imply that queries are authorized.
- Use workload identities and grant each layer only the access it needs.
