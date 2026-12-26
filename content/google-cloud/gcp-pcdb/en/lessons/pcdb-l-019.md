---
id: pcdb-l-019
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.1
lang: en
title: Enable IAM database authentication safely
summary: Configure Cloud SQL IAM login and trace how an IAM principal becomes a database
  user.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/postgres/iam-authentication
  title: IAM authentication for Cloud SQL for PostgreSQL
  checked: '2026-12-13'
  expect:
  - uses IAM to authenticate a user by using an access token
  - SSL required
- url: https://docs.cloud.google.com/sql/docs/postgres/connect-auth-proxy
  title: Connect using the Cloud SQL Auth Proxy
  checked: '2026-12-13'
  expect:
  - the Cloud SQL Client role
  - Wraps the connection in a SSL/TLS layer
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
A healthcare analytics team is replacing database passwords stored in a deployment secret with IAM database authentication for a Cloud SQL for PostgreSQL instance. The first test succeeds from an engineer’s laptop but fails from the production workload. The platform owner needs a repeatable setup that accounts for identity, feature enablement, transport, user registration, and SQL privileges.
:::

## What you need to know

### IAM database authentication changes how the database user proves identity

Cloud SQL supports built-in database authentication and IAM database authentication. Built-in authentication checks a database username and password. IAM database authentication uses an access token associated with a Google Cloud principal. The database still has a user identity for the connection, and the engine still evaluates privileges after login. Moving to IAM authentication centralizes the authentication identity, but it does not automatically grant access to application tables.

For a user or service account to authenticate to a Cloud SQL instance through IAM, the principal needs the Cloud SQL permission `cloudsql.instances.login`, included in the Cloud SQL Instance User role. The principal also needs permission to establish the connection, commonly Cloud SQL Client when using the Auth Proxy or a connector. These roles cover different actions. A principal that can connect may still be unable to log in as a database user. A principal that can log in may still have no useful SQL grants.

IAM database authentication requires encrypted network traffic. The Auth Proxy provides a TLS-protected connection to Cloud SQL and can manage the connection to either public or private IP endpoints. A direct connection must meet the applicable TLS requirements itself. Do not remove encryption because authentication relies on a temporary token. Tokens are credentials and must be protected while they are used.

### Register and authorize the database identity

The administrator enables IAM database authentication on the instance and adds the appropriate IAM user or service account as a database user. The principal identifier format and supported user types depend on the database engine and Cloud SQL’s documented behavior. Follow the specific PostgreSQL or MySQL procedure. The database user name is not always identical to a normal SQL account name, particularly for service accounts where the platform may transform the identity into an engine-compatible form.

After the identity can log in, grant database privileges using the engine’s normal authorization mechanisms. A reporting service might need `CONNECT` on a database, `USAGE` on a schema, and `SELECT` on particular tables. It should not receive ownership or write access unless the application needs those actions. The IAM policy determines which Google principal can authenticate. SQL grants determine what that database identity can do after authentication.

### Manage people through groups where supported

Cloud SQL IAM group authentication can centralize IAM roles and database privileges through a Cloud Identity group. Members use their individual identities and credentials. They do not share one group login. This helps preserve individual activity attribution in audit logs and makes team changes easier to manage. Adding a person to the group grants the inherited access configured for that group. Removing them removes privileges inherited through that membership, though another group or individual binding may still provide access.

Group-based access needs clear membership ownership. Before moving an existing individual IAM user to a group, follow the product’s documented procedure. Google notes that an account with existing individual IAM authentication access should first be removed as an individual database user before adding it through group authentication. Otherwise, access may be difficult to reason about or produce duplicate management paths.

### Compare authentication approaches

| Method | Identity material | Central access management | Important check |
|---|---|---|---|
| Built-in database user | Database username and password | Database user lifecycle | Store and rotate password securely |
| Individual IAM database user | Google identity and access token | IAM principal plus database grants | Grant login permission and register user |
| IAM group authentication | Individual member identity and token | Group IAM binding and inherited grants | Audit membership and alternate access paths |

## How it works in practice

For the production service, begin with the runtime service account rather than the engineer’s laptop identity. Verify the Cloud SQL Admin API is enabled and that the instance has IAM database authentication enabled. Confirm the service account has the required IAM connection permission for the chosen connector and the Cloud SQL Instance User role for IAM login. Add the service account as a database user using the PostgreSQL-specific Cloud SQL procedure. Then grant only the SQL privileges needed by the workload.

A safe rollout separates configuration from access. First test in a nonproduction instance with a service account configured like production. Verify the proxy or connector can reach the expected instance. Next confirm that IAM token authentication succeeds. Finally run one authorized query and one query that should be denied. A successful `SELECT` alone does not demonstrate least privilege. If a disallowed write succeeds, correct the SQL grants before moving the same design to production.

The proxy can run as a separate process or as a container alongside the application, depending on deployment architecture. The application connects to its local endpoint, while the proxy uses the workload credentials to establish the Cloud SQL connection. Keep the service account identity bound to the workload’s runtime environment. Avoid copying a service account key into a container image or committing it to source control.

Use the Console or `gcloud` to review IAM bindings and the instance configuration. A typical inspection can include:

```sh
gcloud sql instances describe analytics-db \
  --format='yaml(settings.databaseFlags,ipAddresses,connectionName)'
gcloud projects get-iam-policy health-prod \
  --flatten='bindings[].members' \
  --filter='bindings.members:serviceAccount:analytics-api@health-prod.iam.gserviceaccount.com' \
  --format='table(bindings.role,bindings.condition.expression)'
```

The first command provides instance configuration context; confirm the exact flag name and supported values for the engine and current Cloud SQL version before changing it. The second command helps find relevant project bindings, but it does not show database-native grants or every inherited policy. Inspect parent policy scopes and the service’s runtime identity as separate checks.

For an access failure, classify the error before changing permissions. A proxy authorization error points toward Cloud SQL connection IAM or API configuration. A database login rejection points toward IAM login permissions, feature enablement, token handling, or user registration. A SQL “permission denied” response after login points toward database grants. Keep the incident record specific: principal, instance, connection method, failing phase, and denied action. This shortens future handoffs and avoids solving an SQL grant issue by broadening Google Cloud IAM.

### IAM database login checklist

| Check | Expected evidence |
|---|---|
| Workload identity | Runtime service account matches the intended principal |
| Connection authorization | Cloud SQL connection role or required permission is present |
| Database login authorization | Cloud SQL Instance User permission is granted |
| Instance setup | IAM database authentication is enabled for the engine |
| Database user | IAM principal is registered on the instance |
| Query authorization | SQL grants match required operations only |
| Transport | TLS requirement is met by proxy, connector, or direct client |

:::predict An engineer authenticates to PostgreSQL with an IAM token through the proxy, but the production service receives a database login rejection; its runtime principal differs from the engineer and has Cloud SQL Client. What should the administrator verify next?

Verify the production service account has IAM database login permission, that IAM authentication is enabled, and that the correct principal is registered as a PostgreSQL database user. Cloud SQL Client covers connection establishment, not IAM database login. After login succeeds, verify SQL grants separately and preserve the required encrypted transport.
:::

```oca-lab
{
  "id": "pcdb-019-iam-login",
  "type": "branch",
  "title": "Trace IAM database login",
  "start": "pcdb019-a",
  "nodes": {
    "pcdb019-a": {
      "prompt": "The proxy reaches PostgreSQL with TLS. Production login is rejected, but an engineer succeeds. The service account has Cloud SQL Client. What is the next check?",
      "choices": [
        {
          "label": "Verify Instance User permission and registration of the production service account as a database user",
          "verdict": "best",
          "outcome": "The proxy reaches PostgreSQL with TLS. Production login is rejected, but an engineer succeeds. The service account has Cloud SQL Client. What is the next check?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The engineer and workload are different principals. Connection permission does not grant IAM database login; check login authorization and engine-specific user registration.",
          "next": "pcdb019-b"
        },
        {
          "label": "Grant the service account broad SELECT privileges",
          "verdict": "avoid",
          "outcome": "The proxy reaches PostgreSQL with TLS. Production login is rejected, but an engineer succeeds. The service account has Cloud SQL Client. What is the next check?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The error occurs at login, before SQL object privileges are evaluated. Confirm the service identity and login setup first."
        }
      ]
    },
    "pcdb019-b": {
      "prompt": "IAM login now succeeds, query is denied",
      "choices": [
        {
          "label": "Inspect PostgreSQL grants for the registered service database identity",
          "verdict": "best",
          "outcome": "IAM login now succeeds, query is denied: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "Successful login proves identity authentication. A query denial is now an engine authorization issue, so grant only the needed database, schema, and object privileges."
        },
        {
          "label": "Grant Cloud SQL Client again at project scope",
          "verdict": "avoid",
          "outcome": "IAM login now succeeds, query is denied: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The connection already succeeds, and project-wide connection permission does not grant PostgreSQL object access. Keep the fix at the database authorization layer."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a token as a SQL grant.** A token proves identity; database grants still control operations.
- **Granting only Cloud SQL Client.** Connection permission does not automatically grant IAM database login.
- **Granting Instance User and stopping there.** Register the database user and assign the necessary engine privileges.
- **Testing with a laptop credential.** The production service account has a separate policy and may have different access.
- **Turning off TLS to debug authentication.** IAM database authentication requires encrypted traffic; inspect the supported connector setup.
- **Assuming group removal revokes every path.** Check individual grants and other group memberships as well.
:::

:::exam-lens Exam focus
- Explain the difference between Cloud SQL connection IAM and IAM database login.
- Trace identity from a workload service account through token authentication to SQL authorization.
- Select built-in, individual IAM, or group authentication based on administration needs.
- Diagnose login and query failures at the correct layer.
:::

## Summary

- IAM database authentication uses an access token tied to a Google principal.
- Cloud SQL connection and login permissions are distinct checks.
- IAM database users still need database-native privileges for useful work.
- IAM database authentication requires encrypted transport.
- Group authentication centralizes assignment while retaining individual identities and audit attribution.
