---
id: vaultadv-l-038
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-7e
lang: en
title: Use namespaces to organize Vault tenants
summary: Vault Enterprise namespaces provide isolated environments and delegated administration within
  one Vault instance. Namespace context changes login and API paths, while policies still govern capabilities.
  Plan tenant boundaries, parent and child relationships, and cross-namespace administration explicitly.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/namespaces
  title: Namespace and secure multi-tenancy support in Vault
  checked: '2026-12-13'
  expect:
  - Namespaces support secure multi-tenancy
  - separate login paths
  - X-Vault-Namespace
- url: https://developer.hashicorp.com/vault/docs/enterprise/namespaces/namespace-structure
  title: Best practices for namespaces and mount paths
  checked: '2026-12-13'
  expect:
  - Everything in Vault is path-based
  - Best practices for namespaces and mount paths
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
A software company operates one Vault Enterprise cluster for three product divisions. Each division needs its own authentication methods, secret engines, policies, identities, and delegated administrators. The central security team must retain platform oversight while avoiding accidental access between tenant data.
:::

## What you need to know

### A namespace is an administrative boundary

Vault Enterprise namespaces provide secure multi-tenancy inside one Vault instance. Each namespace has a separate login path and can contain its own secrets engines, authentication methods, ACL policies, entities, groups, and tokens. This makes a namespace useful when teams need delegated control over a coherent tenant environment. It is not simply a folder label on a secret path. Namespace selection changes the context in which Vault interprets operations and policies.

Namespaces require an appropriate Vault Enterprise license or HCP Vault Dedicated cluster. Do not design a Community Vault deployment around namespaces. A team using the Community edition can isolate data with mount paths and policy design, but that is a different boundary with different administration properties. Verify the product edition and target environment before planning a migration.

### Namespace paths and API context

Vault API paths are scoped. A request can express a namespace as an absolute path or use the `X-Vault-Namespace` header. Relative paths in that header are interpreted as child namespaces of the caller's namespace. The request path and namespace header work together to locate the mount and secret. A command that succeeds in one namespace can return a not-found or permission error in another because the mount or policy is different there.

For example, the mount path `secret/` in a `payments` namespace is distinct from a mount with the same name in `engineering`. A policy path is also contextual. A policy created for a tenant does not automatically grant access to similarly named data in a sibling tenant. The operator must identify the caller's namespace, token namespace, requested namespace, and full API path while troubleshooting.

### Parent and child relationships

Namespaces can contain child namespaces, giving administrators a hierarchy such as `products/payments/prod`. A child can inherit elements from a parent, and parent namespaces can assert policies on identities within children through supported group policy application behavior. Inheritance is a design option to configure and understand, not a reason to assume every parent policy applies everywhere. Validate the specific inheritance and identity relationships in the deployed version.

A hierarchy should reflect ownership, administration, or isolation needs. It should not be made arbitrarily deep to mimic every folder in an org chart. Each layer adds naming and operational decisions. Decide who creates a namespace, who operates it, what central controls apply, and how the team will move or retire a tenant before creating a large tree.

### Delegation and the root namespace

System administrators can grant delegated administrators the rights needed to manage a tenant. Depending on their assigned permissions, delegates can manage resources within a namespace, create child namespaces, and assign rights to subordinate administrators. The root namespace remains the place for instance-wide administration. Delegation avoids giving every tenant operator a highly privileged root token.

Treat initial namespace creation and broad administrative grants as privileged changes. Use a short-lived, controlled administrative workflow, then delegate the smallest set of capabilities needed. Administrative namespaces provide a way to grant a predefined subset of privileged endpoints when configured, but they are not equivalent to unrestricted root access. Validate exactly which operations are available and keep the configuration under change control.

### Isolation has boundaries

Namespaces isolate many tenant resources, but central Vault administrators can still apply global policies across namespaces through the supported API. Some system endpoints are restricted to root-namespace calls or root-level capabilities. Therefore, namespace tenancy is an administrative and policy boundary within a shared Vault instance, not a separate Vault server with independent infrastructure ownership.

If a tenant requires independent operational control over the Vault server, its seal, or its host infrastructure, a separate Vault deployment may be necessary. Namespaces do not create an independent cluster, separate availability domain, or independent storage backend. Document shared responsibility for upgrades, audit devices, replication, backup, and cluster recovery.

### Names, mounts, and lifecycle planning

Namespace names cannot contain spaces, cannot end with a slash, and cannot use reserved names such as `root`, `sys`, `auth`, or `identity`. Keep names stable and descriptive. Teams often include environment or business ownership in the hierarchy, but the naming scheme should remain short enough for CLI and API use. Mount paths are separate names within a namespace and should also be standardized.

Before onboarding a tenant, decide whether its auth methods and engines are provisioned centrally or by delegates. Establish how policies are reviewed, how identities map to groups, and how audit events are retained. Before decommissioning, inventory tokens, leases, mounts, auth methods, child namespaces, and dependencies. A namespace that appears empty can still have active consumers or credentials.

## How it works in practice

A central team creates a child namespace for a payments production tenant, then a delegate configures resources in that context. The exact namespace CLI invocation should be checked against the installed Vault version and run by a sufficiently privileged operator.

```bash
vault namespace create products/payments-prod
vault namespace list
```

A client can set the namespace header in its environment for subsequent CLI operations:

```bash
export VAULT_NAMESPACE="products/payments-prod"
vault auth list
vault secrets list
```

The header is not a permission grant. The token must still be valid for the namespace and carry policy capabilities for the requested path. First confirm the namespace name, then authenticate using the intended auth method in that namespace. Enable or inspect the expected mount, review the token's policies, and test a permitted read plus a denied operation. For HTTP clients, send `X-Vault-Namespace` with the namespace path and keep the API path relative to the selected context. Avoid mixing absolute namespace prefixes and headers without a clear convention.

For a child namespace request from a parent context, a relative namespace header is resolved beneath the caller's namespace. That can be convenient for delegated automation, but it can also target the wrong child if the client context changes. Production scripts should make their intended namespace explicit and log the selected tenant identifier without logging secret values or tokens.

## Comparison

| Isolation design | Scope | Use when |
|---|---|---|
| Namespace | Separate tenant environment and delegated administration within Enterprise Vault | Tenants need independent mounts, auth methods, identities, and policies |
| Dedicated mount path | Separate secrets engine path under a namespace | Teams share administration but need path-level organization and policies |
| Separate Vault deployment | Independent cluster and infrastructure lifecycle | Tenants require stronger operational separation or distinct failure domains |

## Worked case: A tenant can authenticate but cannot find its mount

A tenant administrator logs in successfully using the tenant's namespace context, but a request to the expected secrets path returns not found. The parent platform team confirms the mount exists in a sibling namespace, not in the tenant's child namespace. The tenant's token has a policy with a matching-looking path, and the API request includes the tenant namespace header. Competing explanations include a bad token, a missing ACL grant, and namespace-local mount context. A successful login establishes identity, not that a mount exists in that namespace. The sibling mount's presence does not make it appear in the child namespace. Verify the namespace context and mount inventory at the exact boundary, then decide whether the tenant should receive its own mount or whether the service should call the owning namespace under an explicitly approved design. Do not copy root credentials into the tenant or assume policies create mounts. Keep ownership and lifecycle clear, because namespaces share an underlying Vault instance and are not separate clusters.

:::predict The tenant login succeeds, the request carries the child namespace, and the mount exists only in a sibling namespace. What best explains the not-found response?
The request is correctly scoped to the child namespace, where that mount is absent. Authentication and a matching policy do not create or expose a sibling mount. Resolve the ownership and mount placement design at the namespace boundary.
:::

:::warning Common pitfalls
- Assuming a namespace is available in every Vault edition. Confirm Enterprise or HCP Vault Dedicated requirements.
- Treating a namespace name as a secret mount path. Namespace context and mount path are separate routing components.
- Sending a correct API path with the wrong `X-Vault-Namespace` header. Confirm both pieces during troubleshooting.
- Giving tenant administrators a root token for convenience. Use scoped delegation and review administrative permissions.
- Assuming tenant isolation prevents central administrators from enforcing global policies. Understand shared control paths.
- Building an excessively deep hierarchy without ownership and lifecycle rules. Keep the structure aligned to real administration boundaries.
:::

:::exam-lens Exam focus
- Explain how namespaces provide Enterprise secure multi-tenancy and delegation.
- Resolve API routing using namespace context and mount paths.
- Distinguish namespace isolation from separate Vault infrastructure.
- Identify when parent-child relationships and administrative delegation matter.
:::

## Summary

- Namespaces create tenant environments within Vault Enterprise or HCP Vault Dedicated.
- Each namespace has separate login paths and can manage its own Vault resources.
- API namespace context and the request path jointly determine routing.
- Delegation limits routine tenant work without distributing root credentials.
- Namespaces share an underlying Vault instance and do not create independent clusters.
