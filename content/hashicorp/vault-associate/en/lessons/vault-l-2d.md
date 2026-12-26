---
id: vault-l-2d
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-2d
lang: en
title: Choose policies for access requirements
summary: Choose policies for access requirements.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/policies
  title: Policies (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Policies are deny by default
  - Policies are written in HCL or JSON
  - describe which paths in Vault a user or machine is allowed to access
- url: https://developer.hashicorp.com/vault/api-docs/system/policies
  title: ACL policies API (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Create/update ACL policy
  - GET /sys/policies/acl
  - policy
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
A finance company separates a nightly ledger export from the service that writes transaction secrets. An access review finds the exporter can update and delete records because both jobs use the same policy. The change request must reduce the exporter's authority without interrupting the writer.
:::

## What you need to know

### Translate operations into capabilities

Vault policies are deny by default. A request succeeds only when a matching policy rule grants the needed capability and the caller's token has that policy. Policy rules name API paths, not abstract business objects. Start with the exact request made by the client, including the secrets engine mount and API version, then map each operation to a capability.

The common capabilities distinguish reading, listing, creating, updating, deleting, and managing a path. `read` retrieves data. `list` returns names below a path and does not return their values. `create` and `update` describe write operations with different endpoint semantics. `delete` removes data. `sudo` is needed for selected privileged system paths. `deny` explicitly blocks a matching request. Avoid treating these names as interchangeable verbs. A KV v2 write, for example, uses an API endpoint whose policy path includes `data`; listing keys uses `metadata` and the `list` capability.

A rule can match more than one path through a wildcard, but a wildcard is a scope decision. `*` can match multiple path segments. `+` matches a single segment. A pattern such as `kv/data/team-a/*` spans descendants under that prefix; it should not be used merely because an exact request path was unknown. Where a worker owns one record, grant its concrete path. Where a documented job must enumerate a bounded directory, add `list` to the metadata path separately from `read` on values.

### Compute effective access

A policy document is not the whole authorization result. A token can carry several named policies. Identity entities and groups can contribute policy names as well. Capabilities from matching grants combine, while an explicit deny takes precedence. Therefore, removing `update` from one policy may leave the caller able to update through another attached policy. Review the token's policy set and identity-derived grants before declaring a reduction complete.

The capability endpoint helps answer what Vault evaluates for a token and a path. It does not show whether the application is making the right request or whether the rule is appropriate. Pair that result with a request trace or client configuration. A denied capability can indicate a missing grant, but it can also reveal a wrong mount, an incorrect KV version, or a stale path in the application.

### Separate duties by consumer

The ledger writer and exporter have different access contracts. The writer may need `create` and `update` on its assigned data prefix. The exporter may need `read` on a report secret and `list` only if it discovers entries. Delete should be absent unless retention behavior requires deletion through Vault. If the exporter stores a cursor, that state may belong in a separate path or database, which prevents a reporting role from inheriting broad secret-write authority.

A policy can be attached to a token at issuance or through an authentication method's role configuration. Naming a policy does not grant it automatically to every user. Keep policy authorship, assignment, and token issuance as separate parts of the access review. A correct policy that is not attached will not help the workload; a narrow policy alongside a broad inherited policy does not narrow effective authority.

### Validate a least-privilege change

Inventory the consumers before modifying a shared policy. Identify which identities receive its name, what requests they make, and which environment each serves. Then split consumers whose path or operation needs differ. Creating a new policy and moving one client at a time gives a clear rollback point. Removing a grant from the old policy before all consumers have moved can cause an outage; leaving the old policy attached after migration preserves the unwanted access.

Use synthetic data for positive and negative checks. A positive test proves a required operation still works. A negative test confirms an unrelated path or forbidden operation remains denied. Test with a representative token, not an administrator token. Root access does not demonstrate the workload's authorization boundary. Record the request path, identity, policy names, and observed capability so a later reviewer can repeat the reasoning without seeing secret values.

## How it works in practice

Assume KV v2 is mounted at `kv/`. The writer maintains `ledger/current`; the export process reads `ledger/current` and lists available ledger keys. The first policy grants write operations to the writer's single key. The second grants read access to that value and list access to the metadata directory. This example avoids a wildcard because the workload has one defined record.

```hcl
# ledger-writer.hcl
path "kv/data/ledger/current" {
  capabilities = ["create", "update"]
}
```

```hcl
# ledger-exporter.hcl
path "kv/data/ledger/current" {
  capabilities = ["read"]
}

path "kv/metadata/ledger" {
  capabilities = ["list"]
}
```

Publish under distinct names and read the stored documents back. The `vault token capabilities` command asks Vault about a token and path; it does not execute the application's read or list request. Run both kinds of check in a non-production namespace using a test identity.

```shell
vault policy write ledger-writer ledger-writer.hcl
vault policy write ledger-exporter ledger-exporter.hcl
vault policy read ledger-exporter
vault token capabilities "$EXPORT_TOKEN" kv/data/ledger/current
vault token capabilities "$EXPORT_TOKEN" kv/data/ledger/another-team
```

For the exporter, the first capability check should include `read`; the second should not show access unless another applicable policy grants it. Also exercise the actual client API call against synthetic data. If enumeration fails while direct reads work, inspect the KV version and list endpoint. Do not repair a metadata-path error by adding broad access to all of `kv/`.

A safe migration has four observable checkpoints. First, the writer still reads or writes its own test value under the new policy. Second, the exporter reads the intended value and lists only its directory. Third, the exporter cannot update a synthetic value or read a neighboring team's path. Fourth, the shared policy is detached from both identities after their replacement grants are active. If any check fails, stop at that checkpoint and examine the actual path and full policy set before changing the rule.

### Path and capability comparison

| Requirement | KV v2 policy path | Capability | Reason |
|---|---|---|---|
| Retrieve one secret value | `kv/data/ledger/current` | `read` | Value access uses the data endpoint |
| Discover keys in a directory | `kv/metadata/ledger` | `list` | Key names are metadata, not secret values |
| Change one owned value | `kv/data/ledger/current` | `create`, `update` | The writer's API operation needs write capabilities |
| Remove a value | `kv/data/ledger/current` | `delete` | Include only when deletion is an approved duty |

### Diagnostic follow-up

The exporter can read `kv/data/ledger/current`, but a capability check also shows `update` on that path and access to a neighboring team. Compare its effective policy set with the intended `read` on the ledger value and `list` on the ledger metadata directory. Determine which shared or identity-group policy supplies the extra grants before editing the new exporter policy; a narrow policy does not cancel other attached policies. In a test namespace, verify the writer still has its required write capabilities, the exporter can read and list only its approved routes, and the exporter cannot update or read a neighbor. Detach the old shared policy only after both replacement identities pass their checks.

:::predict The exporter has required read access but also effective update and neighboring-team access. What should be traced before detaching the shared policy?
Inspect every policy attached through the token, role, entity, and groups to find the source of extra grants. Validate writer and exporter separately in a test namespace, including expected write, read, and list plus denied update and neighboring path, before removing the old shared attachment.
:::

```oca-lab
{
  "id": "vault-l-2d-remove-shared-exporter",
  "type": "branch",
  "title": "Remove shared exporter authority safely",
  "prompt": "Trace inherited grants before replacing the shared policy.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The exporter has read access but also update on its value and access to a neighboring team. What should be inspected first?",
      "choices": [
        {
          "label": "Delete the exporter policy immediately.",
          "verdict": "avoid",
          "outcome": "The required read could be lost while the extra grant remains elsewhere.",
          "explain": "Identify all grant sources first."
        },
        {
          "label": "Grant the writer the exporter token so both jobs use the same identity.",
          "verdict": "avoid",
          "outcome": "Sharing identity increases privilege and hides duty separation.",
          "explain": "Keep writer and exporter principals distinct."
        },
        {
          "label": "Trace every policy attached through the token, auth role, entity, and groups to identify the source of extra capabilities.",
          "verdict": "best",
          "outcome": "The review locates inherited grants instead of assuming the new policy caused them.",
          "explain": "A narrow policy does not cancel other attached permissions.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The extra update comes from the old shared policy. Both replacement policies are ready. What validates safe retirement?",
      "choices": [
        {
          "label": "In test, verify writer write, exporter read/list only on approved routes, and exporter denial for update and neighboring paths; then detach the shared policy after both identities pass.",
          "verdict": "best",
          "outcome": "Each job retains its required duty while excess exporter access is removed.",
          "explain": "Record safe capability results and application checks without tokens or values."
        },
        {
          "label": "Detach the shared policy first and wait to see which job fails in production.",
          "verdict": "avoid",
          "outcome": "This makes production the test and can interrupt required duties.",
          "explain": "Validate both identities in a controlled environment before detach."
        },
        {
          "label": "Keep the shared policy and rely on the exporter not to use update.",
          "verdict": "avoid",
          "outcome": "Unused effective authority remains available and does not meet least privilege.",
          "explain": "Remove the verified source after replacement checks pass."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using the UI path as the policy path.** Check the API path for the mounted engine and version, especially KV v2's `data` and `metadata` routes.
- **Assuming list returns secret contents.** Grant `list` for discovery and `read` for values as separate needs.
- **Removing a capability from only one policy.** Inspect token and identity policy names because another grant may preserve it.
- **Adding a wildcard to fix a path typo.** Reproduce the client's request and repair the specific rule instead.
- **Testing with a privileged token.** Use the workload's authentication method and a synthetic record.
- **Leaving the old shared policy attached after migration.** Confirm detachment, or its grants remain effective.
:::

:::exam-lens Exam focus
- Derive a policy path from the engine mount, version, and API operation.
- Distinguish `read` from `list` and select write capabilities only when required.
- Reason about the combined grants from token and identity policies.
- Choose separate policy scopes for workloads with different duties.
- Interpret capability checks without confusing them with a successful application request.
:::

## Summary

- Vault denies requests unless a matching rule grants a capability.
- API paths and capabilities must both match the workload's actual operation.
- KV v2 separates value access under `data` from key discovery under `metadata`.
- Multiple token and identity policies contribute to effective access.
- Validate required and forbidden operations with a representative identity.
