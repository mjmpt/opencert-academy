---
id: vaultadv-l-033
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-6d
lang: en
title: Filter performance replication by secondary
summary: Select replicated mounts and namespaces with a per-secondary allow or deny path filter.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/replication/performance
  title: Performance replication (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Performance replication copies every shared mount by default
  - Allow mode replicates only the listed mount and namespace paths
- url: https://developer.hashicorp.com/vault/api-docs/system/replication/replication-performance
  title: Performance replication API (HashiCorp)
  checked: '2026-12-13'
  expect:
  - This endpoint is used to modify the mounts and namespaces that are filtered to a secondary
  - secondary_id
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
A healthcare software company runs Vault Enterprise in a central region and performance secondaries near its application teams. A new secondary is approved for a country where only the shared `payments/` and `transit/` mounts may be present. The security reviewer asks for a repeatable way to constrain replication to that cluster and prove which identity the filter targets.
:::

## What you need to know

### Replication is not a copy of every cluster detail

Performance replication lets a secondary serve clients near their workloads. Shared configuration, policies, and secrets are replicated from a primary. Reads of replicated data and common Transit operations can be served locally. Writes to replicated state are forwarded to the primary. Each performance secondary has its own tokens and leases. A token issued in one cluster is not valid in another, so client routing must keep a client on its selected cluster.

Replication is asynchronous. A secondary can briefly return older replicated data, especially after a primary update. A performance secondary is not a disaster recovery replacement. It does not receive the primary's tokens, leases, or local mounts. Plan separate disaster recovery protection for each performance cluster when that is required.

### Filter semantics

Shared mounts replicate by default. A path filter changes which mount and namespace paths reach one performance secondary. In allow mode, only the listed paths are replicated. In deny mode, all paths replicate except the listed ones. Choose allow mode when the requirement names a small approved set. Choose deny mode when nearly all shared data should replicate and a small set must be withheld.

Filters are set on the primary and are specific to a secondary. The API path includes the secondary cluster ID, which is exposed as `secondary_id` in that secondary's replication status. An operator-provided label such as `country-west` is not a substitute for this identifier. When a new activation token is generated and used to update the primary connection, the filter must be recreated for the secondary. Put this step in the secondary replacement procedure.

A deny entry can remove an already replicated mount from the secondary. Therefore, a filter edit can change the data available to local clients, not merely prevent future data from arriving. Review the paths and the effect on applications before applying. Local mounts are a different mechanism: a mount created with `-local` does not replicate to performance secondaries. A local mount can be useful for secondary-only data, but the same mount path must not conflict with a shared mount. Changing a mount from local to shared requires disabling and recreating it.

### Choosing a design

| Requirement | Filter or mount choice | Operational consequence |
|---|---|---|
| Replicate only a few approved paths | Allow filter | New paths remain excluded until explicitly added |
| Replicate broadly except a restricted path | Deny filter | Newly created shared paths replicate unless denied |
| Store data only on one cluster | Local mount | Data is local and is not shared with performance secondaries |
| Protect a performance cluster for recovery | DR replication | Separate relationship; performance replication alone is insufficient |

A filter is not a substitute for access control. A path that replicates can still require an ACL policy, and a path excluded from replication will not be available there even to a privileged client. Data residency requirements should be checked against the actual namespaces, mounts, and any local mounts in the target design. Record an owner for each allowed path and review that list whenever a mount is added, renamed, or retired.

## How it works in practice

Assume the performance secondary has been activated and its status response contains `secondary_id` value `a1b2c3`. The primary operator posts an allow filter using that exact identifier. The command below illustrates the API shape; use an authorized root-namespace token and a protected shell environment. Do not place a real token in a ticket or shell history.

```sh
export VAULT_ADDR='https://vault-primary.example.net'
read -s VAULT_TOKEN
export VAULT_TOKEN
vault write sys/replication/performance/primary/paths-filter/a1b2c3 \
  mode=allow paths='payments/,transit/'
vault read sys/replication/performance/primary/paths-filter/a1b2c3
```

The API endpoint requires the root namespace. The secondary identifier belongs in the endpoint path. The path list contains mount or namespace paths, not a policy name. After writing, inspect the returned filter and check replication status. Confirm that the intended secret engines are mounted at exactly those paths. If the team has nested namespaces, include the appropriate namespace path rather than assuming a mount name is globally unique.

For a deny design, the request uses `mode=deny` and lists the paths to exclude. A deny filter is appropriate when the replicated set is stable and broad, but it raises a review question for every future mount. Keep an inventory of shared mounts and include filter review in the mount creation process. For allow mode, the review question is whether each newly needed path has been deliberately approved and added.

During a controlled change, first capture the current filter and the secondary ID. Verify the proposed path strings against the mount table and namespace hierarchy. Apply the filter during a change window if removing an existing path could interrupt readers. Then read the filter back and examine the secondary's replication status. Finally, test a representative authorized read from a client routed to that secondary. A successful status response alone does not prove that the correct application path is present.

When a secondary is rebuilt, do not copy the old filter command blindly. Read the new cluster's status after activation and use its current `secondary_id`. If the activation flow generated a new token and the primary was updated, create the filter again. Keep the approved path list in controlled configuration, but treat the cluster identifier as deployment-specific data that must be verified at execution time.

## Worked case: A rebuilt country secondary

The replacement secondary is active and its status reports `secondary_id` `c7d91e`. The change ticket still lists the old secondary identifier `b4a210`, and an operator has drafted an allow filter for `payments/` and `transit/`. The residency requirement permits only those two paths. A friendly inventory label says `country-west`, but no API operation should use that label as the cluster identifier. Three explanations are under review: the filter is already attached because the label is unchanged, the old ID remains correct after replacement, or the new status ID is the filter target. The status response is the authoritative evidence for this activated secondary. Allow mode matches the small explicitly approved set. Before applying it, confirm both strings against the current mount and namespace inventory, because an excluded path will not be available locally even to a privileged client. After writing, read the filter back and test representative authorized reads on the secondary. Keep the change record updated with the new identifier and repeat this check after any future activation workflow that changes the secondary identity.

:::predict The replacement status shows `secondary_id` `c7d91e`; only `payments/` and `transit/` are approved. What should the operator target and configure?
Target `c7d91e` from current replication status and use an allow filter containing the verified `payments/` and `transit/` paths. The old ID and friendly label do not identify the active replacement. Read back the filter and verify data availability.
:::

```oca-lab
{
  "id": "vault-advanced-l-033-evidence-branch",
  "type": "branch",
  "title": "Resolve the secondary filter identity",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The replacement secondary status reports `secondary_id` `c7d91e`. Its approved residency list contains `payments/` and `transit/`; the old ticket ID is `b4a210`.",
      "choices": [
        {
          "label": "Use `c7d91e` from current status as the filter target and verify the two approved paths against the mount inventory before applying allow mode.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The filter targets the current secondary.",
          "explain": "The current status identifies the active secondary. Allow mode expresses the requirement to replicate only the enumerated paths."
        },
        {
          "label": "Keep the old ID because the friendly inventory name has not changed, then apply deny mode.",
          "verdict": "avoid",
          "outcome": "The filter still refers to the previous secondary ID.",
          "explain": "The old identifier belongs to the replaced secondary, and deny mode would replicate paths beyond the small approved list."
        }
      ]
    },
    "verify": {
      "prompt": "The filter readback names `c7d91e` and allow mode with the two verified paths. A representative read from `payments/` succeeds on the secondary; an unapproved shared path is absent.",
      "choices": [
        {
          "label": "Add a broad wildcard to make all application paths available, then rely on ACL policies to satisfy residency.",
          "verdict": "avoid",
          "outcome": "Unrelated paths become eligible for replication.",
          "explain": "ACLs control capabilities, not replication presence or residency. A wildcard would violate the explicit allow list."
        },
        {
          "label": "Record the filter and current secondary ID, then verify expected approved-path availability and keep the unapproved path excluded.",
          "verdict": "best",
          "outcome": "The application paths are checked against the intended replication scope.",
          "explain": "Readback and representative access checks confirm the intended scope. Recording the deployment-specific ID supports the next replacement procedure."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault administration exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Using a friendly secondary label in the API URL.** Read `secondary_id` from replication status and target that value.
- **Assuming the default is restrictive.** Shared mounts replicate by default, so establish an explicit policy for residency boundaries.
- **Confusing local mounts with filters.** A local mount is cluster-local storage; a filter governs replicated paths for one secondary.
- **Treating a filter as an ACL.** Replication scope controls data presence, while policies govern capabilities.
- **Forgetting filter recreation after reactivation.** Include it after a new activation token and update-primary operation.
- **Ignoring removal effects.** A deny filter can remove data that already reached the secondary, so assess application impact.
:::

:::exam-lens Exam focus
- Choose allow mode when only enumerated mount or namespace paths should replicate.
- Choose deny mode when a small set must be excluded from a broad replicated set.
- Locate the secondary's `secondary_id` and use it to identify the filter target.
- Distinguish path filters, local mounts, ACL policies, and DR replication.
:::

## Summary

- Performance secondaries serve local requests while forwarding writes to replicated state to the primary.
- Shared mounts replicate by default, and path filters scope replication per secondary.
- Allow mode includes listed paths; deny mode excludes listed paths.
- The filter target is the secondary ID reported by replication status.
- Recreate filters after the relevant activation and primary update workflow.
