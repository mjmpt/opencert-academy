---
id: vault-l-5d
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-5d
lang: en
title: Understand the secrets engine boundary and mount model
summary: Understand the secrets engine boundary and mount model. Covers the operational
  decision, lifecycle, and access boundary.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/secrets
  title: Secrets Engines | Vault
  checked: '2026-12-12'
  expect:
  - Secrets engines
  - KV secrets engine
- url: https://developer.hashicorp.com/vault/api-docs/system/mounts
  title: Vault system mounts API
  checked: '2026-12-12'
  expect:
    - This endpoint enables a new secrets engine at the given path.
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
A platform team is moving a service from a shared KV mount to a team-owned path. The service stores a deployment endpoint and reads it during startup. The change ticket proposes disabling the old mount as soon as the new path exists. Before approving it, the Vault administrator must explain which engine receives each request, what the mount operation changes, and what data removal means.
:::

## What you need to know

### Engines act on requests

A secrets engine accepts data or an operation, performs its function, then returns a result. KV stores and returns values. The database engine can create credentials using a configured database role. Transit supplies cryptographic operations. These are different contracts even though Vault routes all of them through an API and evaluates policies for access.

The caller addresses an engine through its mount prefix. If KV is mounted at `team-kv/`, its API paths begin there. A request to `team-kv/data/release` is handled by the engine mounted at that prefix. The remaining path and HTTP operation have meanings defined by that engine. `vault path-help` describes available paths. Treating the path as a normal filesystem can lead to incorrect assumptions about list, read, and write behavior.

A mount is an instance boundary. Vault allows the same engine type to be mounted at separate paths, with independent configuration and data. A team-specific mount can separate ownership or lifecycle from another KV instance. The path is case-sensitive, so `kv/` and `KV/` are separate mounts. Path names are part of client configuration, policy rules, runbooks, and monitoring. Renaming one can therefore break callers even when the underlying engine type remains unchanged.

### Lifecycle changes have consequences

Enabling an engine makes its routes available at a mount. Most engines can be enabled, tuned, moved, or disabled. Each action has distinct effects. Tuning changes engine-wide settings such as lease time to live values. Moving changes the route prefix. Disabling removes the engine. HashiCorp documents that disabling revokes secrets when supported and deletes the engine's stored data. Moving revokes leases tied to the old path while retaining engine configuration. Plan either operation as a lifecycle event, not as a cosmetic rename.

The mount path also scopes the engine's storage view. Vault gives an enabled engine a separate data root in the physical storage layer. The engine cannot use relative storage paths to read another engine's data. This isolation is why an operator should choose an engine based on required behavior rather than trying to make one engine inspect another engine's records.

A mount does not grant application access by itself. Policies authorize API operations, while authentication establishes the caller's identity. An application may have permission to read one KV path but not list sibling keys or change mount configuration. An administrator may be allowed to tune or disable the engine without permission to read each stored value. Keep application capabilities and mount administration in separate policies where practical.

### Select by lifecycle and contract

Use KV for values an operator manages and a consumer retrieves. Use a dynamic secrets engine when the consumer needs credentials created for a particular role and lease lifecycle. Use Transit when the application needs Vault to perform cryptographic work without using Vault as a general file store. A response wrapping token serves a separate handoff purpose. It temporarily carries a response for a recipient to unwrap; it is not an engine choice for ongoing application reads.

The operational question is not simply “where should the password live?” Ask what creates the value, who owns rotation, how the client receives it, and how the value expires or is revoked. A static KV value needs a rotation process driven by its owner. A generated database credential depends on database configuration and lease handling. A Transit key has cryptographic lifecycle implications. Those distinctions determine monitoring and recovery procedures.

### Diagnose by layer

When a request fails, inspect the route before changing a policy. A misspelled mount prefix can produce a missing path even when the token is valid. A correct endpoint can return a permission denial when the policy lacks the required capability. A permitted database request can still fail because the database is unreachable or its role configuration is wrong. Record the request path and operation, caller identity, response status, and dependency health. Do not copy token or secret values into the ticket.

## How it works in practice

A team requests a new KV v2 mount at `apps-prod/` for one deployment service. First, the change owner confirms the engine type and mount path. The administrator checks existing mounts and checks whether the proposed path conflicts with another mount. Commands below show the review sequence. Run them only against the intended Vault environment with an authorized administrative token.

```sh
vault secrets list -detailed
vault secrets enable -path=apps-prod kv-v2
vault path-help apps-prod
```

The first command provides the current mount inventory. The second enables KV v2 at the chosen prefix. The third returns the paths and operations exposed by that mount. Enabling the mount does not configure a client policy and does not migrate values from the former mount. The team must explicitly decide which values move and how consumers will switch.

Suppose the service reads `apps-prod/data/deploy`. The policy should name only the API path and capability required for that operation. KV v2 separates its data and metadata API routes, so the administrator should consult the KV documentation and `path-help` rather than guessing a policy path from the CLI shorthand. After policy review, the service authenticates using its assigned method and reads a harmless test value. The deployment record captures the mount, endpoint, policy name, identity, test result, and rollback owner. It contains no token or test secret.

For cutover, publish the new path in the service configuration and deploy to a small instance group. Compare successful reads and error counts. If the service still calls the former prefix, fix its configuration instead of broadening the policy to every path. Keep the old mount available until telemetry shows that supported clients have moved and the owner has confirmed the data transfer. Before disabling it, review the documented destructive effect: engine data is deleted, and supported secrets are revoked. Take the approved backup or migration action before the disable command.

## Comparison

| Choice | Request behavior | Change that needs special review |
|---|---|---|
| KV mount | Store values for later retrieval | Data transfer, version behavior, and owner-led rotation |
| Database mount | Generate credentials from configured roles | Database grants, connection configuration, and lease cleanup |
| Transit mount | Perform cryptographic operations | Key policy, rotation, and application compatibility |
| Move an existing mount | Serve an engine at a new route | Client paths change and active leases are revoked |
| Disable a mount | Remove its routes and stored engine data | Data loss and supported credential revocation |

### Diagnostic follow-up

The new `apps-prod/` KV v2 path returns the test value, but telemetry still shows supported clients requesting the old mount. A mount's existence does not migrate values or prove consumers have switched. Compare the old and new request counts, client configuration revisions, policy paths, and data-transfer verification. Keep the old mount active until owners confirm migration and supported clients are accounted for. Before any disable, review its destructive data and lease effects and the approved backup or migration record. Do not broaden the new policy across both mounts as a substitute for tracing stale callers.

:::predict The new mount serves a test value, but telemetry shows clients still using the old path. What evidence is required before disabling the old mount?
Compare client revisions and request telemetry for both paths, confirm data transfer and owner sign-off, and review the approved backup/migration record and destructive disable effects. A working new mount does not prove consumer cutover.
:::

```oca-lab
{
  "id": "vault-l-5d-cut-over-a-kv-mount-wi",
  "type": "branch",
  "title": "Cut over a KV mount with evidence",
  "prompt": "Verify clients and data before any destructive mount change.",
  "trademark": "Illustrative Vault administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The new KV v2 mount returns a test value, but telemetry shows requests to the old mount. What is the next check?",
      "choices": [
        {
          "label": "Compare client revisions, request telemetry, policy paths, and verified data transfer for both mounts.",
          "verdict": "best",
          "outcome": "The evidence tests actual consumer cutover rather than mount availability.",
          "explain": "Keep old clients supported until owners confirm migration.",
          "next": "second"
        },
        {
          "label": "Disable the old mount now because the new test passed.",
          "verdict": "avoid",
          "outcome": "A test value does not prove all consumers moved; disable can delete data and revoke supported secrets.",
          "explain": "Trace clients and migration evidence first."
        },
        {
          "label": "Grant every service access to both mount prefixes indefinitely.",
          "verdict": "avoid",
          "outcome": "This broadens access and hides which clients remain stale.",
          "explain": "Keep scoped access and identify old callers."
        }
      ]
    },
    "second": {
      "prompt": "Owners confirm clients moved and data transfer is verified. What must be reviewed before disabling the old mount?",
      "choices": [
        {
          "label": "Run disable first and create a backup if an outage appears.",
          "verdict": "avoid",
          "outcome": "This reverses safe sequencing and may destroy data before recovery is available.",
          "explain": "Complete the approved backup or migration beforehand."
        },
        {
          "label": "Delete the old policy only and assume the mount data is safe.",
          "verdict": "avoid",
          "outcome": "Policy removal does not perform the planned data transfer or explain mount lifecycle.",
          "explain": "Validate mount and policy retirement as distinct steps."
        },
        {
          "label": "Review destructive data and lease effects, approved backup/migration evidence, and rollback owner, then disable through change control.",
          "verdict": "best",
          "outcome": "The action follows documented recovery and lifecycle review.",
          "explain": "Record the outcome without tokens or secret values."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a mount path as a display label.** Clients and policies call that prefix. Inventory references before changing it.
- **Assuming enablement migrates values.** A new engine instance has its own data root. Plan and verify the transfer separately.
- **Disabling to clean up an unused path too early.** Confirm consumers have stopped using it and preserve required data first.
- **Using a broad policy to mask a route typo.** Verify the exact mount, endpoint, and operation before changing capabilities.
- **Assuming all engines share KV behavior.** Read the engine API contract and document dependencies, lease behavior, and recovery.
- **Forgetting case sensitivity.** Compare mount names exactly across client config, policies, and inventory.
:::

:::exam-lens Exam focus
- Choose an engine by whether the workload stores values, generates credentials, or performs cryptographic operations.
- Explain how a mount prefix routes a request and how the engine defines its endpoints.
- Distinguish enabling, tuning, moving, and disabling by their effects on configuration, leases, and data.
- Identify the policy and authentication layers separately from the mount itself.
- Diagnose a failing call by checking route, capability, engine configuration, and external dependency.
:::

## Summary

- Engines store, generate, or transform data according to distinct API contracts.
- The mount prefix routes requests and is part of the client interface.
- Separate mounts isolate engine instances and their storage roots.
- Disabling can delete stored data; moving can revoke path-bound leases.
- Policies authorize operations after the caller authenticates.
- Verify exact paths and lifecycle effects before changing production mounts.
