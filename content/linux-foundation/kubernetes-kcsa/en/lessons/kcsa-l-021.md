---
id: kcsa-l-021
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.4
lang: en
title: Scope Kubernetes authorization with RBAC
summary: Map identities to the minimum API verbs and resources needed for a namespaced
  support task.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Using RBAC Authorization (Kubernetes)
  checked: '2026-12-13'
  expect:
  - resourceNames
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization (Kubernetes)
  checked: '2026-12-13'
  expect:
  - If all modules have no opinion on the request, then the request is denied
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional healthcare software team has split its Kubernetes cluster into namespaces for billing, reporting, and development. An engineer assigned to billing needs to inspect failed Pods and read their logs during a support shift. The security review finds that the engineer’s role can also create role bindings across the cluster. The platform team must preserve useful troubleshooting access while removing the path to grant broader permissions.

## What you need to know

### Authorization follows authentication

Kubernetes authentication establishes the identity presented to the API server. Authorization then evaluates whether that identity may perform a requested action on a resource. Admission control can evaluate a request later in the API request path, but it does not replace authorization. A user who authenticates successfully can still receive a forbidden response because no authorizer grants the requested verb, resource, and scope.

The request is evaluated using attributes such as the user, groups, verb, API group, resource, namespace, and sometimes a resource name. A `get` request for a Pod is distinct from `create` on Pods or `get` on Secrets. A permission to list objects may disclose more than a permission limited to one named object. Review the actual API operation used by the client instead of inferring it from a screen label.

### RBAC objects and scope

Role-based access control (RBAC) is configured with API objects. A `Role` defines rules in one namespace. A `ClusterRole` defines reusable rules that can cover cluster-scoped resources or namespaced resources when bound appropriately. A `RoleBinding` grants the referenced Role or ClusterRole within one namespace. A `ClusterRoleBinding` grants a ClusterRole across the cluster. The binding is the grant: creating a role definition alone does not give a subject permissions.

Subjects can be users, groups, or service accounts. Kubernetes does not provide a built-in user database in the API. User and group identity typically comes from the configured authentication mechanism. Service accounts represent identities intended for workloads. Keep human access and workload access separate, because their credentials, lifetimes, and operational owners differ.

RBAC permissions are additive. There is no deny rule that subtracts a grant from another binding. A narrow RoleBinding does not cancel a broader ClusterRoleBinding that applies to the same user or group. Effective access therefore requires inspecting every relevant binding and group membership. Least privilege means the union of grants is narrow enough for the job, not that one manifest looks narrow in isolation.

### Rules describe API operations

A rule names API groups, resources, and verbs. Core resources use an empty API group string. For example, Pods belong to the core API group, while Deployments belong to `apps`. Verbs include API operations such as `get`, `list`, `watch`, `create`, `update`, `patch`, and `delete`. These are not shell commands. A read-only troubleshooting role can grant `get`, `list`, and `watch` on Pods and `get` on Pod logs, while withholding mutation verbs and access to Secret objects.

Subresources matter. Logs are requested through the `pods/log` subresource. A permission to read Pods does not automatically grant access to Pod logs. Conversely, logs may contain credentials or personal data, so adding `get` on `pods/log` requires the same care as other sensitive read permissions. Wildcards in API groups, resources, or verbs can silently cover future resources or operations. Prefer explicit lists and revisit them as the task changes.

A RoleBinding can refer to a ClusterRole to reuse its rule set, but the binding limits the grant to the namespace where the RoleBinding exists. The ClusterRole’s rules may include namespaced resources, and that binding applies those rules only in its namespace. A ClusterRoleBinding applies the rules cluster-wide. Namespace scope of a binding and scope of an object are separate concepts; cluster-scoped resources cannot be confined to a namespace by placing a RoleBinding nearby.

### Escalation and binding permissions

Permission to create or change RBAC objects can be more powerful than ordinary workload access. The API server prevents a caller from granting permissions they do not themselves hold, unless the caller has specific escalation or binding authority. This safeguard reduces privilege escalation through a new Role or binding, but it does not make broad RBAC editing safe. An administrator with authority to bind a powerful existing role can grant that role to another identity.

Review `bind`, `escalate`, and `impersonate` permissions as sensitive capabilities. Also inspect whether an identity can create workloads that use powerful service accounts, mount sensitive volumes, or run in privileged configurations. Authorization is one layer in a wider control system. A user who cannot read a Secret directly may still access its value through a workload if permitted to create or alter that workload in a namespace where the Secret is mounted.

### Choosing a grant

Start with the exact support task, then identify API requests it requires. Use a namespaced RoleBinding for work confined to one namespace. Use a ClusterRoleBinding only when the job truly spans cluster-wide or cluster-scoped resources. Avoid granting access to Secrets as a shortcut for fixing an application. Separate identities by purpose and remove time-limited access after the support window.

| Need | Suitable RBAC shape | Review concern |
|---|---|---|
| Inspect Pods in one team namespace | Role plus RoleBinding | Include only needed read verbs and resources |
| Reuse a standard read rule in several namespaces | ClusterRole with separate RoleBindings | Each binding still grants in its own namespace |
| Manage nodes or other cluster-scoped resources | ClusterRole and carefully controlled ClusterRoleBinding | Grant reaches cluster-wide resources |
| Allow a workload identity to read one configuration object | Consider a narrowly scoped Secret permission | Secret values remain sensitive even when access is narrow |

## How it works in practice

For the support ticket, first confirm the engineer’s authenticated username and groups through the organization’s identity integration. Then list the RBAC bindings that can apply to the user and groups. Do not assume a namespace-specific role is the only grant. Check the billing namespace and cluster-wide bindings, and inspect referenced roles for wildcards, Secret access, mutation verbs, and RBAC administration verbs.

A minimal namespaced troubleshooting role can be expressed as follows:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  namespace: billing
  name: pod-triage
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
- apiGroups: [""]
  resources: ["pods/log"]
  verbs: ["get"]
```

Bind it to the external group used by the identity provider. The exact group string must match the authenticated identity data in the cluster:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  namespace: billing
  name: pod-triage-support
subjects:
- kind: Group
  name: billing-support
  apiGroup: rbac.authorization.k8s.io
roleRef:
  kind: Role
  name: pod-triage
  apiGroup: rbac.authorization.k8s.io
```

Apply reviewed manifests through the team’s normal change process, then test the resulting access as the intended identity. `kubectl auth can-i` can answer a specific authorization question. For example, ask whether the support identity can list Pods in billing and whether it can get Secrets there. A positive result is a useful check, not a complete audit: test both required access and important prohibited access, and inspect other bindings for overlapping grants.

The platform team should remove the old cluster-wide binding after verifying that no other support workflow depends on it. If access is temporary, track its expiry in the ticket and remove the binding at the end of the window. Keep the role manifest under version control so reviewers can see the exact verbs and resources. Record who approved the change and which identity was tested. Do not copy tokens or kubeconfig credentials into the ticket.

## Common pitfalls

- **Treating a Role as a grant.** A Role only defines rules. Check the bindings that attach it to subjects.
- **Assuming a namespaced binding limits every permission.** It limits namespaced resources in that namespace, but cluster-scoped resources have different scope.
- **Using wildcards for convenience.** Enumerate required verbs and resources to avoid accidental future access.
- **Forgetting group grants.** Inspect every group attached to the authenticated user and all bindings for those groups.
- **Giving Secret access to solve a log problem.** Logs and Secret objects are separate resources. Grant only the access the task requires.
- **Ignoring workload-mediated access.** Review who can create or modify Pods and service account use, not only direct Secret reads.

## Exam focus

- Distinguish authentication, authorization, and admission control in the request path.
- Select Role, ClusterRole, RoleBinding, or ClusterRoleBinding based on resource scope.
- Read a rule by API group, resource, subresource, and verb.
- Recognize additive grants and inspect group membership when calculating effective access.
- Identify RBAC editing, binding, escalation, and impersonation as sensitive capabilities.

## Summary

- Authentication identifies a caller; authorization decides whether the request is permitted.
- A Role defines namespaced rules, while bindings attach rules to subjects.
- RoleBinding scope and resource scope must both be considered.
- RBAC grants add together, so inspect overlapping user and group bindings.
- Pod logs, Secret objects, and Pod creation are separate permissions with different risks.
