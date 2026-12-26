---
id: cks-l-016
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.3
lang: en
title: Limit API permissions and verify access boundaries
summary: Apply narrow RBAC bindings and validate API access without widening cluster privileges.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RoleBinding scope
  checked: '2026-12-13'
  expect:
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization
  checked: '2026-12-13'
  expect:
  - access is denied by default
  - kubectl provides the auth can-i subcommand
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
A logistics company separates its production, staging, and observability namespaces. A support engineer needs to inspect Pods in staging during a rollout but should not read Secrets, modify Deployments, or inspect other teams' namespaces. The current binding grants a broad cluster role, and an audit has flagged it for review. The platform administrator must narrow access and demonstrate the resulting boundary.
:::

## What you need to know

### Kubernetes authorization evaluates the complete request

An API request has a caller identity, a verb, a resource or non-resource endpoint, and often a namespace and object name. The configured authorizer evaluates those attributes against policy. Kubernetes authorization is deny by default when no configured authorization mechanism allows the complete request. Authorization does not generally inspect arbitrary fields inside an object. Admission controllers handle policy decisions that depend on the contents of particular objects.

RBAC is the standard policy model many clusters use. A Role contains rules within one namespace. A ClusterRole can express permissions for cluster-scoped resources or reusable resource permissions. A RoleBinding grants its referenced role's permissions in one namespace. It can reference a Role in that namespace or a ClusterRole, but a namespaced RoleBinding still confines the grant to its own namespace. A ClusterRoleBinding grants the referenced ClusterRole across the cluster. The binding's scope matters as much as the role's name.

Rules identify API groups, resources, and verbs. The core API group is represented by an empty string. For example, Pods use the core group, while Deployments use the `apps` group. Verbs such as `get`, `list`, and `watch` are distinct from `create`, `update`, `patch`, and `delete`. A read-only troubleshooting role should not include write verbs merely because a built-in role is convenient. Wildcards can silently include new resources or actions later, so explicit rules are easier to audit.

### Namespace scope and resource names need careful reading

A RoleBinding can bind a ClusterRole to a namespace. This is a useful way to reuse a common rule set while limiting where it applies. It does not make a cluster-scoped resource namespaced. Reading Nodes, for example, requires cluster-scoped authorization. Conversely, a developer who needs Pod visibility in one namespace should not receive a ClusterRoleBinding simply because the role definition is a ClusterRole.

`resourceNames` can constrain some permissions to named objects, but it has limits. Top-level create requests cannot be restricted by object name because the name may not yet be known at authorization time. Name-restricted list or watch requests need a matching `metadata.name` field selector. Do not assume that adding `resourceNames` makes every verb safe or effective. Test the exact request shape the client will make.

Service accounts are identities for workloads and controllers. A human user's role and a workload's service account should be reviewed separately. Binding access to the default service account can broaden the impact of many Pods in a namespace. Prefer a dedicated service account and a narrow binding when a workload needs API access, then verify that only the intended workload uses it.

### Verify authorization as the intended identity

`kubectl auth can-i` asks the authorization layer whether a given action is allowed. It is a useful focused check, but it does not prove that the caller can reach the endpoint, authenticate successfully, pass admission, or complete an operation whose object contents violate policy. Use it with the same context and credentials as the real client. Impersonation flags can help an administrator test a named identity only when the administrator is permitted to impersonate it; they do not simulate every external identity provider behavior.

RBAC also has guardrails against privilege escalation. Creating a Role or binding a powerful ClusterRole is constrained: the caller must already hold the permissions being delegated or have the explicit `escalate` or `bind` authority. These protections help prevent a user with object-edit rights from granting themselves broader access. They do not replace review. A privileged administrator can still intentionally create an excessive grant, and broad built-in roles remain risky when bound widely.

## How it works in practice

The support team's requirement is read access to Pods and Deployments in `staging`, with no write verbs and no Secret access. Define a reusable ClusterRole containing only the required reads, then bind it in the target namespace:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: staging-rollout-reader
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: support-staging-reader
  namespace: staging
subjects:
- kind: User
  name: support-engineer@example.invalid
  apiGroup: rbac.authorization.k8s.io
roleRef:
  kind: ClusterRole
  name: staging-rollout-reader
  apiGroup: rbac.authorization.k8s.io
```

The example's identity string is illustrative. In a real cluster, use the username or group emitted by the configured authenticator. A group binding can simplify onboarding when a managed identity provider supplies a stable group, but the group membership must be verified and controlled outside Kubernetes. The ClusterRole is reusable; the RoleBinding keeps this grant in `staging`. A second binding would be needed for another namespace, making scope explicit.

Review the proposed manifest before applying it. Confirm the API groups, resource names, and verbs. Check that no wildcard is present and that the subject matches the authenticated identity. Confirm that the binding is a RoleBinding with the expected namespace, not a ClusterRoleBinding. After applying through the approved change path, evaluate positive and negative checks:

```sh
kubectl auth can-i list pods -n staging --as=support-engineer@example.invalid
kubectl auth can-i get deployments.apps -n staging --as=support-engineer@example.invalid
kubectl auth can-i delete pods -n staging --as=support-engineer@example.invalid
kubectl auth can-i get secrets -n staging --as=support-engineer@example.invalid
kubectl auth can-i list pods -n production --as=support-engineer@example.invalid
```

The expected policy design is that the first two checks are allowed and the latter checks are denied. Impersonation requires the operator's own authorization and is only a way to ask the API's authorization layer about a username. Also test with the engineer's real session when possible, because external authentication may map the identity or groups differently. If a command is denied, inspect the exact resource spelling, API group, namespace, verb, and binding subject before changing scope.

| Mechanism | Scope of grant | Typical fit | Review risk |
|---|---|---|---|
| Role with RoleBinding | One namespace | Team-specific workload permissions | RoleBinding namespace can be overlooked |
| ClusterRole with RoleBinding | One namespace for namespaced resources | Reuse a common narrow rule set | ClusterRole name may be mistaken for cluster-wide scope |
| ClusterRole with ClusterRoleBinding | Cluster-wide | Cluster-scoped resources or deliberate global access | Broad impact across namespaces |
| `kubectl auth can-i` | One queried authorization action | Validate allowed and denied cases | Does not test authentication or admission |

Keep the change record with the requested tasks, role rules, binding scope, identity source, and positive and negative check results. Revisit access when the support rotation ends. If a required task changes, add only the exact verb and resource after documenting the reason. This maintains a narrow permission boundary while leaving an auditable explanation for future operators.

:::warning Common pitfalls
- **Binding a ClusterRole with a ClusterRoleBinding by habit.** Use a namespaced RoleBinding for namespaced access requirements.
- **Assuming a ClusterRole always grants cluster-wide access.** Read the binding kind and namespace; a RoleBinding can scope it to one namespace.
- **Using wildcard resources or verbs for convenience.** Enumerate the required API groups, resources, and actions so later API additions do not expand access unexpectedly.
- **Adding Secret reads to a generic support role.** Separate sensitive access and grant it only when the task and approval require it.
- **Treating `can-i` as an end-to-end test.** It checks authorization for a request; it does not prove successful authentication, network reachability, or admission.
- **Restricting list by name without a field selector.** Test the client's actual request and include the matching selector where required.
:::

:::exam-lens Exam focus
- Choose Role, ClusterRole, RoleBinding, or ClusterRoleBinding based on resource scope and grant scope.
- Read a rule by API group, resource, and verb rather than relying on its displayed name.
- Apply least privilege and avoid wildcard rules for ordinary workloads or users.
- Verify both required access and important denied actions with the intended identity.
- Recognize the limits of `resourceNames` and of authorization-only checks.
:::

:::predict A namespaced workload uses the default ServiceAccount. Its RoleBinding grants read access to a ConfigMap, while the team says only one Pod needs it. What evidence should guide the correction?
Identify the consuming Pod and its namespace, create or select a dedicated ServiceAccount, bind only the required read rule to it, and update that workload. Verify the intended Pod succeeds and another Pod using the default identity is denied. The shared default account makes the existing grant available more broadly.
:::

## Summary

- Authorization decisions depend on the identity, requested action, and target.
- A RoleBinding confines a grant to its namespace, including when it references a ClusterRole.
- A ClusterRoleBinding grants permissions cluster-wide.
- Explicit API groups, resources, and verbs make intent easier to review.
- `kubectl auth can-i` tests an authorization question, not the full request pipeline.
- Validate positive and negative cases and preserve the evidence with the access change.
