---
id: ckad-l-4.7
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.7
lang: en
title: ServiceAccounts as workload identities
summary: ServiceAccounts as workload identities.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A service account is a type of non-human account
  - Each service account is bound to a Kubernetes namespace
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: Configure Service Accounts for Pods (Kubernetes)
  checked: '2026-12-12'
  expect:
  - serviceAccountName
  - automountServiceAccountToken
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
A scheduled report job must read ConfigMaps in the `reports` namespace and nothing else. The Pod already runs with a dedicated ServiceAccount, but its API request returns 403. The change ticket asks for the smallest authorization repair and evidence that confirms the identity and scope.
:::

## Workload identity and API access

A Pod that calls the Kubernetes API needs an authenticated identity. A ServiceAccount is a namespaced API object that supplies that identity to workload processes. It does not itself grant permission to list, read, create, or modify objects. Authorization is decided separately, usually by the RBAC authorizer using Roles, ClusterRoles, and bindings. Keeping these steps separate makes diagnosis much easier: a request can fail because no usable credential was presented, or because the presented identity lacks the requested verb on the requested resource.

Every namespace has a ServiceAccount named `default`. A Pod without `spec.serviceAccountName` uses that account. The default account is not a useful shared application identity merely because Kubernetes supplies it automatically. Give a workload its own account when it needs API access, when its access must be reviewed independently, or when operators want to make the Pod specification explicit. ServiceAccount names are unique only within a namespace, so `catalog-reader` in `tools` and the same name in `staging` are different principals.

The Pod field is `serviceAccountName`, at Pod spec level. It is not a container-level field, and it does not accept a namespace-qualified value. The account must exist in the Pod's namespace. A Deployment stores this choice in its Pod template; changing an existing Deployment template triggers replacement Pods. A running Pod cannot simply switch its ServiceAccount in place. Check the controller template and the new Pod after the rollout, particularly when a similarly named account exists in several namespaces.

## Authentication and authorization are different

When token automounting is enabled, Kubernetes makes a projected credential available to the Pod. Modern clusters commonly use short-lived, rotating projected tokens rather than a permanent token Secret. Client libraries can use the mounted credential to authenticate to the API server. The token identifies the ServiceAccount. RBAC then evaluates the authenticated username, typically in the form `system:serviceaccount:<namespace>:<name>`, against applicable bindings.

Set `automountServiceAccountToken: false` on a Pod when the application does not need Kubernetes API credentials. The setting can also be placed on a ServiceAccount. A Pod-level value takes precedence for that Pod. Disabling automount reduces credential exposure, but it does not remove permissions from the account or prevent all possible credential delivery methods. Conversely, enabling automount provides a credential, not an authorization grant. An application can still receive `Forbidden` when RBAC denies its request.

RBAC rules match API groups, resources, and verbs. For example, reading ConfigMaps in the core API group requires `get`, `list`, or `watch` as appropriate; reading a named object can often use `get` alone. A Role is namespaced. A RoleBinding in a namespace can refer to a Role in that namespace or to a ClusterRole, but the binding grants the permissions only in the binding's namespace. A ClusterRoleBinding grants its referenced ClusterRole permissions across the cluster. Choose scope from the task requirements, not from the convenience of an existing broad role.

## Least privilege for a catalog worker

Suppose a worker in namespace `catalog` reads one configuration object named `index-settings`. It does not need to discover every ConfigMap, inspect Secrets, or write resources. The following objects give it only `get` on ConfigMaps in that namespace. The workload references its dedicated identity, and token mounting is explicit because the process calls the API.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: catalog-reader
  namespace: catalog
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: read-index-settings
  namespace: catalog
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["index-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: catalog-reader-settings
  namespace: catalog
subjects:
- kind: ServiceAccount
  name: catalog-reader
  namespace: catalog
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: read-index-settings
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog-worker
  namespace: catalog
spec:
  replicas: 1
  selector:
    matchLabels:
      app: catalog-worker
  template:
    metadata:
      labels:
        app: catalog-worker
    spec:
      serviceAccountName: catalog-reader
      automountServiceAccountToken: true
      containers:
      - name: worker
        image: registry.example.invalid/catalog-worker:v1
```

The example's image hostname is illustrative and must be replaced with the organization's real image reference before deployment. `resourceNames` narrows the allowed object name for `get`; it is generally unsuitable for `list` or `watch`, because those requests do not identify a single object in the same way. If the worker later needs to watch all ConfigMaps, that is a different permission request. Update the rule deliberately and record why the broader discovery is needed.

## Verify the chain, not just the YAML

Begin with the actual namespace and controller. `kubectl get deployment catalog-worker -n catalog -o yaml` shows the desired Pod template. `kubectl get serviceaccount catalog-reader -n catalog` confirms the principal exists. Inspect the RoleBinding and its `roleRef`; a correctly written Role that has no binding grants nobody access. Likewise, a binding to the wrong ServiceAccount name or namespace does not authorize the workload identity.

Ask the authorization question with the exact subject and action. For example, `kubectl auth can-i get configmap/index-settings -n catalog --as=system:serviceaccount:catalog:catalog-reader` checks that name. Also ask whether the same identity can read a different ConfigMap or a Secret; those should be denied by this rule. The test account issuing the impersonated query must itself be allowed to impersonate that ServiceAccount. A failed impersonation check is not evidence that the worker's RBAC is wrong.

After applying a Deployment change, wait for the rollout and inspect a newly created Pod. Confirm `spec.serviceAccountName`, namespace, and token projection behavior. If the application reports an authentication error, check whether a credential is mounted and whether the client uses the in-cluster configuration. If it reports authorization denial, inspect the subject, verb, API group, resource, namespace, and binding. Events and application logs can distinguish these cases. `kubectl apply` reporting success confirms object acceptance, not successful API calls from the process.

## Compare identity and scope choices

| Mechanism | Resulting scope | Appropriate use |
|---|---|---|
| `default` ServiceAccount | One namespace identity shared by unspecified Pods | Simple workload with no distinct identity requirement |
| Dedicated ServiceAccount | One named workload principal in a namespace | Separate audit trail or separately managed permissions |
| RoleBinding to a Role | Permissions from that Role in the binding namespace | Access to namespaced resources in one namespace |
| RoleBinding to a ClusterRole | ClusterRole rules limited to the binding namespace | Reuse a rule set without granting cluster-wide access |
| ClusterRoleBinding | ClusterRole permissions across cluster scope | A controller whose documented function requires broad scope |
| Token automount disabled | No automatic projected API credential | Application has no need to authenticate to the Kubernetes API |

:::warning Common pitfalls
- **Treating a ServiceAccount as a permission grant.** It identifies the caller; a binding supplies RBAC authorization.
- **Binding the human operator instead of the Pod identity.** The subject must name the ServiceAccount in the workload namespace.
- **Using a ClusterRoleBinding for one namespace.** A RoleBinding can bind a ClusterRole while retaining namespace scope.
- **Adding `list` because one `get` failed.** Check the exact API request and object name before widening verbs.
- **Disabling token projection while the program calls the API.** Confirm the application no longer needs that credential before turning automount off.
- **Inspecting only a Deployment after changing its identity.** Verify a replacement Pod, since existing Pods retain their original specification.
:::

:::exam-lens Exam focus
- Locate `serviceAccountName` in the Pod specification and identify its namespace.
- Distinguish token-based authentication from RBAC authorization.
- Choose RoleBinding or ClusterRoleBinding according to required scope.
- Read a rule's API group, resource, verb, and optional resource name together.
- Use `kubectl auth can-i` with the ServiceAccount subject to test a specific operation.
:::

## Summary

- ServiceAccounts provide namespaced identities for workloads.
- RBAC rules and bindings decide what an authenticated identity can do.
- Pod-level token automount settings control automatic credential projection.
- RoleBindings can grant a ClusterRole within one namespace.
- Verify the workload template, binding subject, and exact authorization request.

:::predict A report-export Pod receives HTTP 403 from the Kubernetes API. Its Pod spec names `report-reader`, and a RoleBinding exists in namespace `reports`. What evidence distinguishes a wrong identity from an incomplete permission rule?

Inspect the live Pod namespace and ServiceAccount, then inspect the RoleBinding subject and Role rule. Test the exact request with `kubectl auth can-i` as `system:serviceaccount:reports:report-reader`; a denial with matching identity points to the resource, API group, verb, or namespace scope in the rule.
:::
