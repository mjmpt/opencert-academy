---
id: cks-l-011
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.1
lang: en
title: Shape RBAC roles around a team's actual work
summary: Translate a support team's read-only duties into narrow Kubernetes rules and validate what those
  rules permit.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Namespace-scoped roles
  checked: '2026-12-13'
  expect:
  - A Role always sets permissions within a particular namespace
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC least privilege
  checked: '2026-12-13'
  expect:
  - Least privilege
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
A regional hospital runs separate namespaces for its patient portal and internal reporting systems. The service desk needs to inspect Pod health and read recent logs during incidents, but staff must not change workloads or inspect Secret values. An access review found that a cluster-wide administrator group had been added to help with troubleshooting. The platform team must replace that broad grant with permissions that match the ticket workflow.
:::

## What you need to know

### Authorization evaluates a request

Kubernetes authentication establishes an identity. Authorization then decides whether that identity may perform a requested action on an API resource. RBAC is one authorization mode. A rule combines API groups, resources, and verbs. The verb describes the requested action, such as `get`, `list`, `watch`, `create`, `update`, `patch`, or `delete`. Resource names may further constrain access. A user who can read Pods does not thereby gain permission to edit Deployments unless another rule grants that capability.

The distinction between resources and verbs matters during reviews. `get` reads a named object, `list` retrieves a collection, and `watch` receives changes over time. A console that continuously refreshes may need `watch` in addition to `list`. If the service desk only uses one command that fetches a named Pod, it may need only `get`. Confirm actual client behavior before adding permissions. Broad verbs such as `*` make later API additions available without a review of the role.

### Roles define permissions, bindings assign them

A `Role` defines permissions inside one namespace. A `ClusterRole` defines permissions that can be used cluster-wide or bound into a namespace. A `RoleBinding` grants the permissions of a Role or ClusterRole within one namespace. A `ClusterRoleBinding` grants a ClusterRole across the cluster. A binding can name a user, group, or ServiceAccount as its subject. The separation lets administrators define a reusable permission set and connect it to the appropriate identity separately.

Treat the binding as carefully as the role. A narrow Role attached through a ClusterRoleBinding can still reach namespaced resources throughout the cluster. Similarly, a RoleBinding in the `portal` namespace does not grant access in `reports`, even when the same ClusterRole is referenced. Reuse does not mean global scope; the binding kind and namespace determine where the permission applies.

### Narrow rules reduce accidental access

Least privilege starts from required tasks, not from a standard role someone copied from another team. Enumerate the objects and actions needed for the workflow. The service desk may need read access to Pods, Pod logs, and Events. It likely does not need write access to Deployments, Secrets, or RoleBindings. Reading `pods/log` is a separate subresource permission from reading Pod objects, so include it explicitly when logs are part of the task.

Avoid granting access to Secrets unless a job requires it. Secret read permissions can expose credentials even when the user cannot alter a workload. Avoid permissions that let a subject create or modify RoleBindings, Roles, or ClusterRoleBindings, because those actions can expand access. Wildcards in API groups, resources, and verbs also deserve special scrutiny. They can grant authority over resource types that were not considered when the role was first written.

## How it works in practice

The platform team creates a reusable read-only ClusterRole, then binds it separately into each namespace where the help desk works. The role omits Secrets and all write verbs. The following example permits reading Pods, Pod logs, and Events. The team first tests this in a non-production namespace.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: service-desk-observer
rules:
- apiGroups: [""]
  resources: ["pods", "pods/log", "events"]
  verbs: ["get", "list", "watch"]
```

The binding below confines that permission set to `portal`. A second RoleBinding can use the same ClusterRole in `reports` after the owner confirms the need.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: service-desk-observer
  namespace: portal
subjects:
- kind: Group
  name: service-desk
  apiGroup: rbac.authorization.k8s.io
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: service-desk-observer
```

Before applying, inspect the manifest and confirm that the group name matches the identity provider's Kubernetes group claim. Apply through the reviewed change process. Then impersonate a representative group identity for authorization checks. `kubectl auth can-i` answers a specific authorization question; it does not prove that every needed command works or that an identity provider emits the expected groups.

```sh
kubectl apply --dry-run=server -f service-desk-rbac.yaml
kubectl auth can-i list pods -n portal --as-group=service-desk
kubectl auth can-i get pods/log -n portal --as-group=service-desk
kubectl auth can-i get secrets -n portal --as-group=service-desk
kubectl auth can-i list pods -n reports --as-group=service-desk
```

The expected answers are yes for the first two checks and no for the last two, unless a separate binding grants access. A denial is useful evidence when it is expected. If `kubectl auth can-i` reports yes for Secrets, inspect every binding that covers the identity, not only the manifest being reviewed. Effective authorization can be the union of multiple grants.

### Compare the RBAC building blocks

| Object | Permission scope | Typical use |
|---|---|---|
| Role | One namespace | Namespace-specific permissions |
| ClusterRole | Cluster resources or reusable permission definition | Nodes, non-resource URLs, or reused namespaced rules |
| RoleBinding | One namespace | Attach a Role or ClusterRole in that namespace |
| ClusterRoleBinding | Cluster-wide | Attach cluster-scoped access across the cluster |

The team records the business owner, group source, required verbs, and namespaces in the change ticket. During periodic review, it checks both definitions and bindings. Removing a subject from one binding may not remove permission if another binding grants the same action. Likewise, a role edit can affect every binding that references it, so a reusable ClusterRole needs an inventory of its consumers before modification.

:::warning Common pitfalls
- **Using `edit` for read-only support.** Define the exact resource and verbs required by the support commands.
- **Granting `get` on Secrets for convenience.** Secret values are sensitive. Keep them out of general diagnostic roles.
- **Confusing a RoleBinding with a ClusterRoleBinding.** Check the binding kind and namespace to establish the actual reach.
- **Assuming `list` is equivalent to `get`.** The API evaluates verbs separately. Verify collection and named-object operations independently.
- **Using wildcards to avoid future maintenance.** Explicitly enumerate resources and verbs, then review changes when needs evolve.
- **Reviewing only a Role.** Inspect every binding and the identity's groups because permissions accumulate across grants.
:::

:::exam-lens Exam focus
- Distinguish authentication from authorization and identify the role of RBAC.
- Select a Role or ClusterRole based on resource scope and reuse needs.
- Match API groups, resources, subresources, and verbs to a stated task.
- Choose the binding type and namespace that confine a grant.
- Verify allowed and denied actions with authorization checks.
:::

:::predict In the portal namespace, the support group can list Pods and read pods/log but cannot open the dashboard because it continuously watches the Pod collection. The dashboard makes list then watch requests. Which narrow change matches the evidence?
Add watch to the namespace-scoped Pod rule after confirming the dashboard identity and retest list, watch, logs, and a denied Deployment update. Do not grant edit or a wildcard. The observed missing verb explains the failure; a broader role would add unrelated write authority.
:::

## Summary

- RBAC rules express allowed verbs on API groups and resources.
- Roles define permissions, while bindings assign those permissions to subjects.
- A RoleBinding confines a grant to its namespace, even when it references a ClusterRole.
- Access to `pods/log` and access to Secret data should be considered explicitly.
- Multiple bindings can combine, so review effective permissions across the cluster.
- Authorization checks help verify both necessary access and intended denials.
