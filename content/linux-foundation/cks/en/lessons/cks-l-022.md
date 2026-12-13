---
id: cks-l-022
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.2
lang: en
title: Scope Kubernetes API identities to their required actions
summary: Trace authenticated Kubernetes principals to Roles and bindings, then verify that each human
  or workload receives only the API permissions it needs.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Using RBAC Authorization (Kubernetes)
  checked: '2026-12-13'
  expect:
  - If you want to define a role within a namespace, use a Role
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - A service account is a type of non-human account
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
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

A regional hospital separates patient-facing workloads from its reporting namespace. A scheduled report generator needs to read a small set of configuration objects, but its Pod currently uses the namespace's default service account, which has accumulated permissions from an old integration. The security team must identify the actual principal, grant the report job only its required reads, and prove that it cannot modify workloads or read unrelated secrets.

## What you need to know

### Authentication identifies the API caller

Kubernetes API requests arrive with an identity established by the cluster's authentication configuration. Depending on the environment, that identity may represent a human, a service account, or another supported principal. Authentication answers who is making the request. It does not by itself establish which API objects the caller can read or change. An access review must trace the authenticated subject before changing authorization policy.

Service accounts are intended for processes that run in Pods and need to identify themselves to the API. A Pod names a service account in its specification. If it does not name one, Kubernetes assigns the namespace's `default` service account. That default identity is not inherently a privileged account, but Roles and bindings may have been attached to it. Never assume that using `default` means either no permissions or safe permissions. Inspect the live bindings and the workload's configuration.

Human access commonly uses an organization-managed kubeconfig credential. A context selects a cluster, namespace, and user entry, but its name is only a local label. Verify the current context and authenticated user before administrative changes. A stale context can target the wrong cluster. Credentials and RBAC authorization are separate facts.

### RBAC rules describe verbs, resources, and scope

Role-based access control (RBAC) evaluates rules associated with a subject. A rule identifies API groups, resources or non-resource URLs, and verbs. A Role grants permissions within one namespace. A ClusterRole can describe permissions usable at cluster scope or be reused through a namespaced binding. A RoleBinding grants the referenced Role or ClusterRole to subjects within the binding's namespace. A ClusterRoleBinding grants its referenced ClusterRole across the cluster. The binding is what connects a subject to a permission set.

Least privilege means granting only the actions and resources needed for a defined task. If a report job reads ConfigMaps in `reporting`, it should not receive `*` for every resource and verb. Wildcards are especially risky because new resources or verbs can become included as the API evolves. Start with the narrow namespace, API group, resource names if known, and read verbs needed. Avoid `create`, `update`, `patch`, `delete`, or `impersonate` when the task does not require them.

A permission to read Secrets deserves scrutiny because they can contain credentials. A Pod may need a Secret mounted without needing API permission to list Secrets. Match delivery to the workload's need, then verify API authorization and access to delivered data. RBAC controls API requests, not every path by which data reaches a process.

### A binding can expand a narrowly written role

Reviewing a Role alone does not show who can use it. Find every binding that references it and each subject. A RoleBinding can refer to a broad ClusterRole, while a ClusterRoleBinding grants its permissions cluster-wide. Namespaces organize objects and scope Roles, but do not constrain a principal with cluster-wide permissions.

RBAC authorization is additive. A narrow RoleBinding does not cancel permissions from another binding. A user with a read-only Role and an administrator group receives the combined permissions. Review all bindings for the identity, groups, and service accounts, not only the manifest in the ticket.

Use `kubectl auth can-i` to test an effective subject and action. A result of `yes` means authorization allows the request. It does not prove the object exists or admission accepts it. Test required permissions and important denials.

| RBAC object or identity | What it provides | Scope check |
|---|---|---|
| ServiceAccount | Workload identity in a namespace | Which Pod selects it, and which bindings name it? |
| Role | Permissions within one namespace | Are resources, verbs, and names narrower than required? |
| ClusterRole | Reusable permission rules, including cluster resources | Is it bound locally or across the whole cluster? |
| RoleBinding | Connects subjects to a Role or ClusterRole in one namespace | Does the subject include an unexpected user or group? |
| ClusterRoleBinding | Connects subjects to a ClusterRole cluster-wide | Is cluster-wide access necessary for this task? |

### Make identity selection explicit for workloads

Create a dedicated service account for a workload when its API needs differ from other Pods. Set `automountServiceAccountToken: false` when the process does not need a Kubernetes API credential. This prevents automatic token mounting for that Pod or service account setting, but it does not remove RBAC permissions from the identity. If the Pod does not need API access, disabling the token avoids presenting an unused credential to application code. If it does need API access, give the service account a purpose-specific binding and avoid sharing it with unrelated workloads.

Projected service account tokens can be audience-bound and time-limited through supported mechanisms. Never copy tokens into source control, build logs, or static manifests. Follow the cluster's token flow and verify the audience and identity the application expects. Credential rotation and RBAC review address different risks.

## How it works in practice

The reporting application reads two named ConfigMaps in namespace `reporting`, but does not manage Pods or read Secrets. The operator creates a dedicated service account and namespaced Role with explicit resource names.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: report-reader
  namespace: reporting
automountServiceAccountToken: true
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: report-config-reader
  namespace: reporting
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["report-settings", "column-map"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: report-config-reader
  namespace: reporting
subjects:
- kind: ServiceAccount
  name: report-reader
  namespace: reporting
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: report-config-reader
```

Before applying, reviewers confirm the core API group, matching namespaces, and need for `get`. If a mounted ConfigMap can serve the application, disable token automount and remove the binding. Otherwise retain the token and narrow rule.

Apply the approved manifest through the normal change system, then verify the effective decisions. For a service account, specify its full subject form in the authorization check:

```sh
kubectl auth can-i get configmaps/report-settings \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
kubectl auth can-i list secrets \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
kubectl auth can-i delete deployments.apps \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
```

The first request should be authorized and the latter checks denied. The operator needs permission to impersonate the subject for these tests. Inspect the Pod's service account, namespace, and token setting, then confirm no other binding grants broader rights.

For human operators, confirm the context, authenticated subject, and groups. Test required and prohibited actions. Read-only access to deployments in one namespace calls for a narrow Role. A cluster-scoped requirement calls for a ClusterRole with only necessary verbs and the narrowest applicable binding.

Record the purpose, owner, namespace, resources, and verbs. Remove bindings when a job is retired. Review shared ClusterRoles because grants can outlive their original task.

## Common pitfalls

- **Assuming the default service account has no permissions.** Inspect its effective bindings in the workload namespace before relying on that assumption.
- **Writing a narrow Role but overlooking a broad binding.** Search all relevant RoleBindings and ClusterRoleBindings for the subject and referenced role.
- **Using `cluster-admin` to fix a namespace access problem.** Identify the exact API resource and verb, then grant the smallest scope that meets the task.
- **Treating a successful `can-i` check as proof that an operation will succeed.** It tests authorization, not object existence, admission, validation, or connectivity.
- **Leaving an unused API token mounted in a Pod.** Disable automatic mounting when the process does not call the API, and remove unnecessary permissions separately.
- **Assuming namespace boundaries neutralize cluster-wide grants.** Review additive permissions across all bindings and group subjects.

## Exam focus

- Distinguish Kubernetes authentication from RBAC authorization.
- Select Role and RoleBinding for namespaced permissions, and recognize the broader reach of cluster-wide bindings.
- Evaluate a rule by API group, resource, verb, and scope rather than by its name.
- Trace a Pod's service account to every applicable binding before deciding its effective access.
- Use positive and negative authorization checks to verify least privilege after a change.

## Summary

- The authenticated subject and its effective permissions are separate parts of an API request.
- A Role grants namespaced rules; bindings connect subjects to permission sets.
- RBAC grants are additive, so review every binding that applies to a user, group, or service account.
- Dedicated service accounts help separate workloads with different API needs.
- Disable token automount when the process does not require API credentials, and remove unused RBAC grants.
- Verify both allowed and denied actions as the intended principal after each access change.
