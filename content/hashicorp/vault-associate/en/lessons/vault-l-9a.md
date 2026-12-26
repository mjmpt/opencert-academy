---
id: vault-l-9a
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-9a
title: Explain Vault Agent capabilities
summary: Use Vault Agent to authenticate workloads, manage tokens and leases, render secrets, and supervise a process.
origin: ai-draft
lang: en
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
sources:
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/agent
  title: What is Vault Agent? | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - Vault Agent is a client daemon that provides
  - Automatically authenticate to Vault and manage the token renewal process
  - render templates containing the secrets required by your application
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/autoauth
  title: What is Auto-authentication? | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - Auto-auth consists of two parts
  - the desired authentication method for the current environment
  - location where tools save tokens when the token value changes
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/agent/template
  title: Use Vault Agent templates | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - Vault Agent's Template functionality allows Vault secrets to be rendered to files
  - using Consul Template markup
  - The template stanza configures the Vault Agent for rendering secrets
---

:::brief Scenario
A regional billing service runs on a virtual machine and needs a database password that changes on a schedule. Its application team currently reads a long-lived Vault token from a shared file, then writes credentials into a deployment script. During an incident, the token was copied into a support bundle. The platform team proposes a local Vault Agent that authenticates as the workload, renders only the required fields into a protected runtime file, and lets the application read that file.
:::

## What you need to know

### Agent is a local helper, not a Vault server

Vault Agent is a client daemon that runs near an application. It can obtain a token using auto-authentication, manage token renewal, cache eligible tokens and leased secret responses, render secret data using templates, and run in process supervisor mode. It does not replace the Vault server, create a policy boundary, or decide which secrets the workload may read. Vault still authenticates the workload and evaluates its token policies on requests.

This distinction matters during design reviews. The Agent reduces the amount of Vault client logic an application must implement. The server remains the authority for identity, authorization, secret generation, leases, audit records, and revocation. A local helper also creates a local trust boundary: the operating system account that can read a rendered secret or token sink may be able to use that credential. File ownership, permissions, service isolation, and log handling remain part of the design.

### Auto-auth joins a method to a sink

Auto-auth has two main pieces. A method describes how the Agent proves the workload identity in its environment, such as a supported cloud, Kubernetes, or AppRole login. A sink describes where the resulting Vault token is written when its value changes. The method is selected for the runtime trust source, while the sink is a local delivery mechanism. They have separate risks and configuration.

After a successful login, Agent writes the token to configured sinks. It renews eligible tokens and retries failed login attempts with backoff. Renewal is not unconditional. Vault may reject renewal when a token has been revoked, reached its use limit, expired, or otherwise become invalid. Wrapped tokens have special handling: an auth method that returns a wrapped token leaves unwrapping and renewal to the receiving client. Do not design an application around the assumption that a sink makes a token safe from local readers.

A token sink is useful when an existing application already knows how to read a token file. That does not automatically make a file sink the best production choice. Restrict its directory and permissions, avoid world-readable temporary paths, and understand whether the application can reload a changed token. If the application does not need the raw token, templates or the Agent API proxy pattern may reduce direct token handling, subject to the feature’s version and deprecation status.

### Caching handles eligible requests and lifecycles

Agent caching can reduce repeated requests to Vault and help a client use its auto-auth token. For supported leased responses, Agent tracks lease behavior and can renew or refetch according to the response and configuration. Caching is not a universal offline secret database. A cache miss, an unsupported operation, an expired lease, revocation, or a Vault outage can still prevent a request from succeeding. Operators should define what the application does when credentials cannot be refreshed.

Caching is particularly useful when several local requests would otherwise repeat an eligible read, or when the client needs help managing a renewable token or leased secret. It does not grant capabilities. A request still needs an authorized token, and the cache behavior depends on the request type and Agent configuration. Static KV data and dynamic leased credentials do not have identical refresh behavior. Review the current Agent documentation for which paths are cacheable and how invalidation works before promising stale or offline access.

### Templates turn secret responses into application files

Agent’s template engine uses Consul Template markup to render selected secret fields into files. A template stanza points to a source template and a destination. Multiple stanzas can render different outputs. This is often easier for an application than implementing Vault API calls or embedding Vault response parsing. A rendered configuration file can contain a username, password, certificate, or another field required by the process.

The template output is still a secret-bearing artifact. Place it in a directory with access limited to the intended service identity. Do not put secret values in template source, shell history, diagnostics, or a source-control repository. Consider whether the application reloads a changed file or needs a controlled restart. Template rendering can update the destination when secrets change, but it does not guarantee that the application has reloaded them correctly.

The data lifecycle depends on the secret type. Renewable leases can be renewed, nonrenewable leased values are fetched again according to their remaining lifetime and configured threshold, and static secrets use a render interval. Dynamic database credentials and KV values therefore have different freshness behavior. A certificate may also have certificate-specific rendering behavior. Set expectations from the type and the documented Agent behavior, not from the fact that both outputs are files.

### Process supervisor mode injects values into a child

In process supervisor mode, Agent can render template values into environment variables for a child process. The child starts with the generated environment and Agent can coordinate the process with secret updates. This can fit a legacy application that accepts credentials only through environment variables. Environment variables can be visible to privileged local users and may be captured by process inspection or diagnostic tooling, so use this mode only when the operating system and runtime controls fit the sensitivity of the data.

Supervisor mode is distinct from a generic system service manager. Agent is not a substitute for scheduling, host patching, or application health management. It can supervise the configured workload in its own mode, but an organization still needs a service-level design for startup order, crash recovery, shutdown, readiness, and rotation effects. Verify whether the application can tolerate a changing credential and how its connection pool is refreshed.

### Agent and Proxy capabilities are not interchangeable

HashiCorp documents Vault Agent and Vault Proxy as related tools with overlapping auto-auth and caching functions. Vault Agent offers template rendering and process supervisor mode. Vault Proxy focuses on API proxy behavior and static KV caching. The Agent API proxy feature is deprecated in current documentation, so a new architecture requiring that feature should evaluate the supported Proxy path rather than assuming Agent and Proxy are synonyms. For an exam question, identify the requested function first, then map it to the correct helper.

| Need | Vault Agent fit | Design point to verify |
|---|---|---|
| Workload login without custom login code | Auto-auth with a method that matches the runtime identity | Protect the method inputs and resulting token |
| Put selected secret values in a file | Template rendering | File permissions, refresh behavior, and application reload |
| Provide values as child-process environment | Process supervisor mode | Environment exposure and rotation handling |
| Reduce eligible repeated secret requests | Cache | Supported request type, lease behavior, and outage expectations |
| Proxy Vault API traffic | Agent feature is deprecated; evaluate Vault Proxy | Version support and proxy listener controls |

## How it works in practice

A team can keep the Vault server configuration and the workload's Agent configuration as separate files. The following illustrates a local Agent configured for AppRole auto-auth and a template destination. It assumes the AppRole mount, role, and credentials have already been provisioned through an approved process. The example uses a file sink for illustration; production deployments should use protected file ownership and evaluate a runtime identity method that avoids a reusable secret identifier where possible.

```hcl
vault {
  address = "https://vault.service.example:8200"
}

auto_auth {
  method "approle" {
    mount_path = "auth/approle"
    config = {
      role_id_file_path   = "/etc/vault/role-id"
      secret_id_file_path = "/run/credentials/vault/secret-id"
    }
  }
  sink "file" {
    config = {
      path = "/run/billing/vault-token"
      mode = 0600
    }
  }
}

template {
  source      = "/etc/vault/templates/db.ctmpl"
  destination = "/run/billing/database.json"
  perms       = "0600"
}
```

A template could request a database credential and serialize only the required values. The exact secret path and response fields depend on the enabled database engine and role configured by the Vault administrator.

```text
{{ with secret "database/creds/billing-read" }}
{
  "username": "{{ .Data.username }}",
  "password": "{{ .Data.password }}"
}
{{ end }}
```

First, the host service manager launches Agent with the intended configuration and a trusted Vault address. Agent authenticates using the configured method, receives a token, and writes it to the restricted sink. Next, the template engine uses the authenticated token to fetch the database role response and renders the selected fields. The application reads the destination file using its service account. During rotation, Agent obtains updated data according to lease semantics and re-renders; the application team must ensure its process notices and adopts the new credentials.

Review the complete path, rather than only the HCL syntax. Confirm TLS validation and name resolution, the auth mount path, role binding, least-privilege policy, network reachability, sink directory ownership, template destination permissions, and application reload behavior. A successful Agent startup is not proof that the application can use the database or safely refresh a connection pool. Validate those outcomes in a non-production environment with representative renewal and failure cases.

### Worked diagnostic: Agent authenticates but the application reads stale output

Vault Agent logs show successful auto-authentication, and the token sink is present with restrictive permissions. The application still reports that it uses an expired database credential. The template destination's modification time has not changed since the previous lease cycle, and the Agent log records a template render error for the configured secret path. Separate the stages: authentication and sink creation succeeded, but template retrieval or rendering may not have. Check the configured path, the token's effective policy, the documented response fields, and the destination directory permissions without printing secret values. Then determine whether Agent refreshed the file and whether the application reloads it. A file update and a process adopting the new value are distinct checks. Avoid widening policy or exposing rendered contents as a shortcut; capture status and error category only.

:::predict Agent authentication succeeds, but its template destination is unchanged and the log reports a render error for the configured path. Which checks distinguish the likely fault from an application reload problem?
First verify the configured secret path, the token's effective read permission, response field names, and destination write access using redacted evidence. Then check whether the file timestamp/content version advanced and whether the application reloads changed files. Authentication success alone does not prove template retrieval, rendering, or adoption.
:::


```oca-lab
{
  "id": "vault-l-9a-trace-agent-template-refresh",
  "type": "branch",
  "title": "Trace an Agent template refresh safely",
  "prompt": "Separate authentication, template rendering, and application adoption using redacted evidence.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Agent auto-auth succeeded and the sink file exists. The template destination is unchanged, with a render error naming the configured secret path. What should be checked first?",
      "choices": [
        {"label": "Print the rendered file and token into the incident log to see what was returned.", "verdict": "avoid", "outcome": "The log would expose credentials and still would not isolate the configuration layer safely.", "explain": "Use redacted status, path, policy, and error evidence."},
        {"label": "Check the configured path, token's effective read permission, documented response fields, and destination write access without revealing values.", "verdict": "best", "outcome": "These checks distinguish retrieval or rendering faults from successful authentication.", "explain": "A token sink does not prove a template read succeeded.", "next": "second"},
        {"label": "Grant the Agent token broad access to every secret path and restart the application.", "verdict": "avoid", "outcome": "Broad access increases exposure and does not address a possible path or template mismatch.", "explain": "Identify the failing stage before a least-privilege correction."}
      ]
    },
    "second": {
      "prompt": "The path and policy are correct, the destination updates, but the application continues using the old credential. What should the service team verify?",
      "choices": [
        {"label": "Check the application's documented reload or connection-pool behavior and validate adoption in a controlled environment.", "verdict": "best", "outcome": "This tests the remaining handoff from rendered file to running process.", "explain": "Agent can update output without forcing every application to reload it."},
        {"label": "Assume any file timestamp change proves the database connection pool adopted the new value.", "verdict": "avoid", "outcome": "The process may retain old in-memory configuration.", "explain": "Verify the application's own reload and health behavior."},
        {"label": "Copy the new file into a ticket and ask the application team to compare values.", "verdict": "avoid", "outcome": "The ticket would disclose secret-bearing output.", "explain": "Compare redacted versions or generation metadata instead."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating auto-auth as authorization. The login method establishes identity; policies attached to the resulting token still govern access.
- Treating a sink as secret protection. A token file is sensitive and requires restrictive ownership, permissions, and lifecycle handling.
- Assuming every token renews forever. Revocation, expiry, use limits, or wrapped-token behavior can require a new login or client action.
- Assuming caching guarantees offline service. Cacheability and freshness depend on the request type, lease, and configuration.
- Rendering a file without planning application reload. Agent can update output, but the application may keep old values in memory or in a connection pool.
- Putting secrets in environment variables without reviewing local exposure. Privileged process inspection and diagnostics can expose them.
:::

:::exam-lens Exam focus
- Distinguish the auto-auth method from the token sink and identify the role of each.
- Recognize Agent functions: authentication, token and lease management, eligible caching, templates, and process supervision.
- Match template rendering to file delivery and supervisor mode to environment delivery for a child process.
- Separate Agent capabilities from Vault server authorization and from the related Vault Proxy tool.
- Evaluate token, lease, file, and application refresh behavior instead of assuming credentials remain valid indefinitely.
:::

## Summary

- Vault Agent is a local client daemon that reduces application-side Vault integration work.
- Auto-auth obtains a Vault token using a configured method and writes it through one or more sinks.
- Agent caching manages eligible tokens and leased responses, with behavior shaped by the secret type.
- Templates render secret fields into files; supervisor mode can supply values to a child process.
- The Vault server still authenticates, authorizes, issues secrets, and records requests.
- Protect local token and secret outputs, then test how the application reacts to renewal and rotation.
