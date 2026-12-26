---
id: vaultadv-l-035
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-7b
lang: en
title: Author and troubleshoot Vault ACL policies
summary: Design least privilege policies, deploy them safely, and diagnose path and capability mismatches.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/policies
  title: Policies (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Policies are deny by default
  - Policies are written in HCL or JSON
- url: https://developer.hashicorp.com/vault/api-docs/system/policies
  title: System policies API (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Create/Update ACL policy
  - takes effect immediately to all associated users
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
A healthcare platform team separates application secrets by environment. A production service can read its own database credential but must not list or modify other teams' secrets. A recent policy change caused a 403 after a KV v2 mount migration, so the on-call administrator needs to identify the path mismatch and restore only the intended access.
:::

## What you need to know

### Policies describe capabilities on paths

Vault authorizes requests through policies associated with a token. The policy language describes a path and the capabilities allowed there. ACL is deny by default: a token has no access to a path unless an applicable policy grants a capability. This makes policy review a question of both scope and operation. A path that looks narrow can still grant powerful operations, while a read capability on one exact path does not imply access to its neighbors.

The common capabilities include create, read, update, patch, delete, list, and sudo. Capabilities are not interchangeable. `read` retrieves data, while `list` enumerates keys. `update` writes a complete value, while `patch` applies a partial update where the engine supports it. `sudo` is needed for selected privileged system operations. Use only the capabilities required by the workload. Do not use wildcard paths simply to silence an authorization error.

### Match the API path, not the user-facing mount name

KV version 2 inserts `data/` for secret reads and writes and `metadata/` for listing and metadata operations. If a KV v2 engine is mounted at `kv/`, a secret read uses a path such as `kv/data/apps/payments`; listing keys uses `kv/metadata/apps`. A policy written for `kv/apps/payments` will not match those API routes. This is a frequent cause of a 403 after an engine version change.

Path patterns have different meanings. A terminal `*` is a prefix glob. `+` matches a single path segment. An exact path avoids accidental sibling matches. For example, `kv/data/apps/payments` targets one secret, while `kv/data/apps/*` covers paths with that prefix. A pattern is an authorization boundary, so test nearby names as well as the intended path.

### Separate policy authoring, storage, and assignment

A policy document is authored in HCL or JSON and stored in Vault by name. Authentication configuration maps an identity or role to policies, and a token receives the policies assigned through that mapping. Uploading a policy does not itself assign it to a caller. Similarly, changing an auth mapping does not repair an incorrect path expression in the policy.

Policy names act as references to policy content. Updating a named policy affects its associated users immediately. Treat an update like a production access change: review the diff, validate against a nonproduction mount or test token, stage the change, then verify both allowed and denied operations. Avoid deleting a policy name until you understand which tokens or roles refer to it. A deleted policy on a token behaves as an empty policy, which can create outages while remaining fail-closed.

### Capabilities are evaluated across applicable policies

A token can have multiple policies. A matching grant in one policy does not cancel a deny rule. Explicit deny takes precedence. The effective permission is determined by the applicable path rules and request operation, not by the most generous policy name. This is why a developer may see a policy attached and still receive permission denied: the request path can differ from the rule, the needed capability may be absent, or another applicable rule may deny it.

Use Vault's capability inspection endpoint or CLI to ask what a token can do on a concrete path. Check the exact API path and the operation implied by the client request. A web UI may list a path and then read it, requiring both list and read on the relevant routes. Do not infer access from a successful login or from a policy document alone.

### Comparison table

| Policy design | Scope | Typical use | Main review risk |
|---|---|---|---|
| Exact path | One API path | A service reads one credential | KV v2 path may be mistaken |
| Prefix glob | A path family | A workload owns a subtree | Neighbor paths may also match |
| Single-segment wildcard | One segment at a known depth | Shared structure across teams | Segment boundaries are overlooked |
| Broad system path | Many administrative endpoints | Controlled platform administration | Unintended privilege escalation |

## How it works in practice

The operator confirms that the mount is KV v2 at `kv/`, and the service needs read access to one credential. The policy should name the data API path. It should not grant list over the whole mount or write access for a read-only runtime identity.

```hcl
path "kv/data/apps/payments/db" {
  capabilities = ["read"]
}
```

Save the file as `payments-read.hcl`, then upload it with a controlled administrator token:

```sh
vault policy write payments-read payments-read.hcl
vault policy read payments-read
vault token capabilities kv/data/apps/payments/db
vault token capabilities kv/data/apps/payments/other
```

The last two checks ask Vault to evaluate the current token on the intended and neighboring paths. A deployment pipeline should authenticate as the service identity and repeat those checks there. The administrator's token is not evidence that the workload token has the same policies.

For an access error, gather the requested path from the audit entry or application request, confirm the mount version, and compare the literal path to the policy. Then inspect the token's attached policies and evaluate capabilities. Correct the smallest mismatch, update the named policy, and retest the operation. For KV v2, if the client is trying to list children, the route is under `metadata/` and needs `list`; adding `read` on `data/` will not make that list request succeed.

Before deploying an expansion, build a small test matrix. Include the intended secret, a sibling secret, a similarly prefixed path, a list operation, and a write operation. The expected result should include both allowed and denied cases. Keep test credentials short-lived and do not print secret values during validation. An authorization test only needs status and capability results.

A safe rollout also records the policy revision and the identity mapping changed with it. If access fails, rollback the policy content or mapping that changed, not the entire auth method. Because policy updates affect associated users immediately, schedule the change with the application owner and retain a way for administrators to reach Vault if the workload becomes unavailable.

## Worked case: A KV v2 migration causes a 403

The service ticket names one intended credential, `kv/data/apps/payments/db`. The mount inventory confirms KV v2 at `kv/`. The workload token has `payments-read` attached, and the stored policy grants `read` on `kv/apps/payments/db`. Audit evidence records a read request to the `data/` route and a permission denial. A neighboring secret must remain inaccessible, and the runtime must not list or write. The competing explanations are a missing assignment, an incorrect API path in the policy, or an overly restrictive capability. The attached policy rules against a missing assignment. `read` is appropriate for the observed data read, while the missing `data/` segment explains why the rule does not match. Correct the path narrowly, inspect the stored policy, then evaluate the workload token's capabilities on the intended and neighboring paths. A successful administrator test is not sufficient. Avoid granting a prefix wildcard, list, or write capability: none is supported by this evidence and each would enlarge access beyond the ticket.

:::predict The workload token has `payments-read`; audit records a denied read of `kv/data/apps/payments/db`, but policy names `kv/apps/payments/db`. What is the smallest supported correction?
Change the policy path to the observed KV v2 API route `kv/data/apps/payments/db`, retain only `read`, and verify effective capabilities with the workload token. The assignment exists and the requested operation is a read, so adding broad paths or capabilities is unjustified.
:::

```oca-lab
{
  "id": "vault-advanced-l-035-evidence-branch",
  "type": "branch",
  "title": "Resolve the KV v2 authorization failure",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The workload token has `payments-read`. Audit records a read of `kv/data/apps/payments/db`; the stored rule grants read on `kv/apps/payments/db`. The neighboring secret must stay denied.",
      "choices": [
        {
          "label": "Correct the rule to the exact observed KV v2 data path and keep only the read capability.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The rule now names the requested KV v2 path.",
          "explain": "The assignment exists and the request is a read. The missing `data/` segment explains the mismatch without requiring broader privileges."
        },
        {
          "label": "Grant read and list over `kv/data/apps/*` to make the error disappear.",
          "verdict": "avoid",
          "outcome": "Other application paths are unnecessarily included.",
          "explain": "A broad prefix and list capability exceed the requested single-secret read and could expose sibling names or values."
        }
      ]
    },
    "verify": {
      "prompt": "The revised policy is stored, but only the administrator token has been checked so far. The service identity must read the intended secret and remain unable to read its neighbor or write either path.",
      "choices": [
        {
          "label": "Use the administrator token's successful read as proof, then close the ticket.",
          "verdict": "avoid",
          "outcome": "Only the administrator access path has been verified.",
          "explain": "An administrator's capabilities do not establish the workload token's effective policy or verify the denied boundary."
        },
        {
          "label": "Evaluate capabilities and perform safe status-only checks with the workload identity on the intended, neighboring, and write paths.",
          "verdict": "best",
          "outcome": "The workload identity is tested on its intended path.",
          "explain": "The workload token is the relevant principal. Positive and negative cases verify both the requested grant and its boundary."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault administration exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Writing a KV v2 rule without `data/` or `metadata/`.** Confirm the API route from the client request and engine version.
- **Assuming `read` includes `list`.** Grant each operation deliberately and on the correct route.
- **Using `*` to repair a 403.** Test the exact path and fix the narrowest mismatch.
- **Uploading a policy and assuming users receive it.** Verify the auth or identity mapping and the resulting token policies.
- **Testing with an administrator token.** Reproduce the request with the workload identity.
- **Forgetting immediate effect.** Stage and review policy changes because attached users are affected as soon as the policy changes.
:::

:::exam-lens Exam focus
- Translate a service requirement into a path and the minimum capabilities.
- Distinguish exact, prefix-glob, and single-segment path matching.
- Diagnose KV v2 data and metadata path errors.
- Separate policy storage from identity or auth assignment.
- Validate effective token permissions on the actual request path.
:::

## Summary

- ACL policies grant capabilities on Vault API paths, and access is denied by default.
- KV v2 uses distinct data and metadata routes, which require different capabilities.
- Policy upload and token assignment are separate administrative steps.
- Explicit deny rules and path matching can explain an unexpected 403.
- Test intended access and neighboring denied access as the workload identity.
