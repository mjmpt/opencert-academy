---
id: vault-l-2b
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-2b
lang: en
title: Read Vault policy path syntax
summary: Read Vault policy path syntax.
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
A platform team moves an application from a KV v1 mount named `secret` to a KV v2 mount named `team-kv`. The secret’s human-facing name remains `deploy/registry`, so the deployment engineer assumes the old policy will still match. The application receives a denial because KV v2 inserts API path segments that were absent from the previous request. The change review must translate the mount and engine version into the actual request path.
:::

## What you need to know

### A policy path is an API route

Vault policies match API paths, not filesystem locations and not necessarily the labels displayed in the UI. A path begins after the Vault API prefix. It includes the secrets engine mount name and the operation-specific route. Before writing a policy, identify the engine mount, its version, the resource path, and the request type used by the client. A policy that looks close to a secret’s display name can still match nothing.

KV v1 uses a direct route beneath the mount for a secret. KV v2 separates versioned data operations from metadata operations. For a mount at `team-kv/`, reading the value at `deploy/registry` uses `team-kv/data/deploy/registry`. Listing or managing metadata uses routes beneath `team-kv/metadata/`. Thus, two requests referring to the same conceptual secret can require different path stanzas and capabilities. The mount path itself is an operator choice, so use the name shown by `vault secrets list` or the deployment configuration.

An exact path rule covers exactly the named route. It does not silently extend to children or similar prefixes. A pattern ending in `*` acts as a prefix match. The asterisk is supported only at the end of the policy path, and it matches a string prefix, not a regular-expression directory selector. For example, `team-kv/data/deploy/*` covers paths below that prefix, while `team-kv/data/deploy*` also matches names whose text continues directly after `deploy`. Place the slash before the final asterisk when the intended boundary is a child path.

The `+` wildcard matches any number of characters inside one path segment. It does not cross a slash. A rule such as `team-kv/+/deploy/registry` can match a single segment in the second position, such as `team-kv/data/deploy/registry`; it cannot match multiple nested segments there. Use it when that segment is variable but the surrounding route remains fixed. Do not treat `+` like a glob for arbitrary descendants.

Path specificity matters when several patterns match. Vault documents priority rules that consider where the first wildcard occurs, whether a pattern ends in a glob, the number of plus segments, path length, and lexical order. The most-specific applicable path rule takes priority across different patterns. Identical patterns can accumulate capabilities from different policies, while explicit `deny` takes precedence. Policy stanzas are not processed top to bottom like firewall rules. A reviewer should reason about the actual matching patterns rather than their visual order in a file.

`list` has an additional path consideration. A list operation works on a prefix, and Vault sanitizes request paths to prefixes for matching. A policy meant to allow listing should therefore express a prefix that covers the route being enumerated. The returned child names are not filtered by ACL policies. Teams should not place confidential business details in secret key names, even when values themselves are protected.

A successful path match does not establish that the selected capability is correct. The path pattern chooses a candidate rule; its capability list authorizes operations such as read or list. Conversely, an appropriate capability on the wrong route grants nothing to the request. Review these as two separate dimensions in a matrix: the routes the client reaches, and the operations it performs on those routes.

### Work from observed routes, then minimize scope

Capture a safe request trace or inspect the client library configuration to identify the method and path. Redact tokens and values. For each policy stanza, write one route that should match and one near miss that must not. Include a sibling application, a route with an extra nested segment, and a metadata route when those boundaries matter. This turns abstract wildcard interpretation into a testable claim.

Mount changes deserve policy review even when the secret names remain stable. Renaming `secret/` to `team-kv/` changes the API path. Upgrading from KV v1 to KV v2 also changes the route shape. Update the policy and client configuration as one migration plan, test both old and new mount behavior, then remove obsolete grants after consumers move. Keeping old and new broad rules indefinitely can leave access to a retired namespace.

| Pattern form | Example | Matching behavior | Typical review question |
|---|---|---|---|
| Exact route | `team-kv/data/deploy/registry` | One route only | Does the client call precisely this path? |
| Trailing glob after slash | `team-kv/data/deploy/*` | Prefix and descendant routes | Should every child under this subtree be reachable? |
| Trailing glob attached to text | `team-kv/data/deploy*` | Any route with that text prefix | Could a neighboring name also match? |
| Single-segment wildcard | `team-kv/+/deploy/registry` | Any characters in one segment | Is only this one route segment variable? |

## How it works in practice

The migration ticket asks the team to allow a deploy agent to read the registry credential and list deployment records. The engine is mounted at `team-kv/` and is KV v2. First, the engineer records the client’s actual routes. The read uses `team-kv/data/deploy/registry`. The enumeration uses the metadata route `team-kv/metadata/deploy`. Those paths are not interchangeable, and the API method for each request determines which capabilities are required.

The proposed policy intentionally separates values from key enumeration:

```hcl
path "team-kv/data/deploy/registry" {
  capabilities = ["read"]
}

path "team-kv/metadata/deploy" {
  capabilities = ["list"]
}
```

This policy grants no write, delete, or broad child access. If the agent later needs to read a credential whose name varies under `deploy/`, the team can consider a trailing glob on the data route. Before doing so, it should determine whether secret names such as `deploy/admin` or `deploy/production-root` would fall within the intended grant. A wildcard changes the set of possible routes, not just the current record.

The reviewer evaluates a path set:

| Test route | Intended result | Reason |
|---|---|---|
| `team-kv/data/deploy/registry` | Match | Exact value read is approved |
| `team-kv/data/payroll/registry` | No match | Another application boundary |
| `team-kv/metadata/deploy` | Match for list | Enumeration uses metadata route |
| `team-kv/data/deploy/registry/history` | No match | Exact read policy has no descendant glob |

After saving, the engineer checks the mounted engine version and runs tests with the deploy identity. A policy inspection command can show the ACL text, while the token capabilities command can report effective grants on selected paths. The review should also test an actual safe request because capability inspection does not validate every request parameter or application-level assumption. If the route is denied, compare every segment and the HTTP operation. Do not widen the path until the mismatch is understood.

A controlled migration can keep service available without leaving excess grants behind. Deploy the new policy and client settings in a test environment, then move one worker and observe the expected data route. Verify a negative case against the payroll path. After production rollout, inspect use of the old mount and retire its policy stanza only when logs and owners confirm the previous client is gone. Document the removal date and rollback condition. A rollback should restore a known-good route, not a mount-wide wildcard.

### Diagnostic follow-up

A deploy agent can read `team-kv/data/deploy/registry`, but its startup LIST against `team-kv/metadata/deploy` returns 403. The read grant is on the data route; enumeration uses the metadata route. Inspect the KV version, actual method, mount path, and policy read-back before editing. If listing deployment names is approved, add `list` only to the required metadata prefix and test that a payroll metadata path remains denied. Do not grant list on all of `team-kv/` or add write capability to solve an enumeration error. Keep actual secret values and tokens out of the ticket.

:::predict The deploy read succeeds, but startup LIST on `team-kv/metadata/deploy` is denied. Which route and operation should be checked before policy change?
Confirm KV v2, the `team-kv` mount, and that the request is LIST to the metadata route. If enumeration is approved, add only `list` to the required metadata prefix and verify an unrelated payroll path remains denied. Do not broaden the data read or mount-wide scope.
:::

```oca-lab
{
  "id": "vault-l-2b-repair-a-kv-v2-list-ro",
  "type": "branch",
  "title": "Repair a KV v2 list route narrowly",
  "prompt": "Keep data reads and metadata enumeration on their correct routes.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Deploy read works on `team-kv/data/deploy/registry`, but LIST on `team-kv/metadata/deploy` is denied. What evidence guides the change?",
      "choices": [
        {
          "label": "Add list and read to every path under the mount.",
          "verdict": "avoid",
          "outcome": "Mount-wide grants expose unrelated data and names.",
          "explain": "Limit route and capability to approved operations."
        },
        {
          "label": "Confirm the mount is KV v2 and the client sends LIST to the deployment metadata route.",
          "verdict": "best",
          "outcome": "This distinguishes an enumeration route from the successful data read.",
          "explain": "Keep token and secret contents out of the evidence.",
          "next": "second"
        },
        {
          "label": "Change the credential read policy to write access.",
          "verdict": "avoid",
          "outcome": "Write does not address metadata enumeration.",
          "explain": "Match the policy capability to the observed LIST request."
        }
      ]
    },
    "second": {
      "prompt": "The owner confirms deployment-name enumeration is needed. What policy and test should follow?",
      "choices": [
        {
          "label": "Grant list on all metadata and data paths for convenience.",
          "verdict": "avoid",
          "outcome": "This expands visibility beyond the deployment directory.",
          "explain": "Use the narrow metadata prefix."
        },
        {
          "label": "Disable the startup list and leave the failure undocumented.",
          "verdict": "avoid",
          "outcome": "The application contract remains unresolved and may fail unpredictably.",
          "explain": "Either document the need and grant narrowly or change the client intentionally."
        },
        {
          "label": "Grant list only on the approved metadata prefix, then test a successful deployment list and denied payroll metadata access.",
          "verdict": "best",
          "outcome": "The grant matches the route and proves the neighboring boundary remains closed.",
          "explain": "Keep data read, list, and write permissions distinct."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Writing the UI secret name as the API route.** Add the engine mount and version-specific route segments shown by the request.
- **Assuming KV v1 and KV v2 share path syntax.** Verify the enabled engine version before creating a stanza.
- **Putting `*` in the middle of a path.** Vault’s glob must be at the end, so use `+` for a variable single segment.
- **Using `+` to match a nested subtree.** It spans characters within one segment and stops at a slash.
- **Forgetting that metadata listing differs from data reads.** Authorize the metadata route only when enumeration is required.
- **Reading policy stanzas procedurally.** Evaluate specificity and explicit deny behavior instead of assuming later text overrides earlier text.
:::

:::exam-lens Exam focus
- Translate a KV engine mount and version into its API route structure.
- Distinguish exact path matching, trailing prefix globbing, and single-segment wildcard matching.
- Determine whether a list operation needs a metadata prefix rather than a data path.
- Predict which of several overlapping rules has priority and how explicit deny affects the result.
- Identify the sibling routes that a broad prefix may unintentionally include.
:::

## Summary

- ACL paths name Vault API routes, including the configured engine mount.
- KV v2 data and metadata requests use distinct path prefixes.
- A final `*` is a prefix glob; `+` spans characters inside one path segment.
- Matching priority follows Vault rules, not the order of stanzas in the file.
- List operations apply to prefixes, and returned names are not policy-filtered.
- Test intended and excluded routes after mount or engine-version changes.
