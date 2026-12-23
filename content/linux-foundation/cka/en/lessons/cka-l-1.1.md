---
id: cka-l-1.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.1]
lang: en
title: "RBAC: roles, bindings, and least privilege"
summary: "Manage role based access control with Roles, ClusterRoles, RoleBindings, and ClusterRoleBindings."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
    title: "RBAC (Kubernetes)"
    checked: 2026-12-23
    expect: ["Role-based access control (RBAC) is a method of regulating access"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-23
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident ticket: broad cluster-admin bindings hid who deleted a namespace
A platform team granted `cluster-admin` to every developer and CI runner to avoid access tickets during a migration window. A month later, a pipeline script deleted a namespace containing shared reporting services. Audit logs showed the authenticated identity, but dozens of users and bots shared the same unrestricted privileges. The security lead asked for a least-privilege redesign: namespace-scoped Roles for delivery teams, dedicated ServiceAccounts per workload, ClusterRoles only where cluster scope is truly required, and proof from `kubectl auth can-i` before closing the ticket.
:::

## Roles, ClusterRoles, and additive RBAC rules

Kubernetes Role-Based Access Control (RBAC) evaluates permissions using API objects in the `rbac.authorization.k8s.io/v1` API group. RBAC rules are strictly additive. There are no explicit deny rules in native RBAC. If no rule grants a subject access to perform a verb on a resource, the API server rejects the request. That additive design means you start from zero permissions and grant only what an identity needs to complete its work.

A `Role` holds rules inside a single namespace. It grants verbs such as `get`, `list`, `watch`, `create`, `update`, `patch`, and `delete` on namespaced resources such as `pods`, `deployments`, `configmaps`, or `secrets`. A `ClusterRole` is not namespaced. You can use a `ClusterRole` in three distinct ways: granting permissions on cluster-scoped resources such as `nodes` and `persistentvolumes`, granting permissions on non-resource endpoints such as `/healthz`, or defining a reusable set of namespaced rules that you bind inside individual namespaces with a `RoleBinding`.

Every rule specifies `apiGroups`, `resources`, and `verbs`. The core API group is represented as the empty string `""` in YAML, which covers `pods`, `services`, `configmaps`, `secrets`, and `nodes`. Workloads such as `deployments` and `statefulsets` live in the `apps` API group. Forgetting the right `apiGroups` entry is one of the most frequent reasons a newly created Role fails to authorize an expected command. You can also narrow a rule with `resourceNames` to restrict access to specific named objects, such as a single ConfigMap, though `resourceNames` cannot restrict `create` requests because the object name is not guaranteed to exist in the URL path before creation.

Verbs matter just as much as resources. Read verbs are not automatically safe. Granting `get`, `list`, or `watch` on `secrets` lets a subject read credentials and tokens in plain base64-encoded form. Granting `create` on `pods` in a namespace where a privileged ServiceAccount exists lets a user schedule a Pod that mounts that account or its Secrets. Treat every verb as a specific capability rather than grouping permissions broadly out of convenience.

| Object | Scope | Valid binding target | Typical administrative use |
|---|---|---|---|
| `Role` | Single namespace | `RoleBinding` in the same namespace | Delivery team access to Pods, Deployments, and ConfigMaps |
| `ClusterRole` | Cluster-wide | `RoleBinding` or `ClusterRoleBinding` | Nodes, PersistentVolumes, CRDs, or reusable namespaced templates |
| `RoleBinding` | Single namespace | Grants a `Role` or `ClusterRole` | Scoping a reusable `ClusterRole` like `view` to one team namespace |
| `ClusterRoleBinding` | Whole cluster | Grants a `ClusterRole` only | Cluster-wide platform controllers and break-glass administration |

## Bindings, subjects, and reusable RoleTemplates

A binding connects one `roleRef` to one or more `subjects`. The `roleRef` field is immutable after creation. If you attach the wrong Role name or kind to a binding, you must delete and recreate the binding rather than patching `roleRef` in place. Subjects can be `User`, `Group`, or `ServiceAccount`. Kubernetes does not store ordinary human User objects inside etcd; external authentication providers, client certificates, or tokens supply usernames and groups at request time.

Pairing a `ClusterRole` with a `RoleBinding` is a standard pattern for multi-team clusters. For example, suppose five application teams all need read-only access to their own namespace. Instead of duplicating five identical Roles, you bind the built-in `view` ClusterRole inside each team's namespace using a separate `RoleBinding`. Each team can inspect its own resources, while cross-namespace access remains denied.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: delivery-reader
  namespace: payments
rules:
  - apiGroups: [""]
    resources: ["pods", "pods/log", "services"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["apps"]
    resources: ["deployments", "replicasets"]
    verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: payments-ci-reader
  namespace: payments
subjects:
  - kind: ServiceAccount
    name: ci-deployer
    namespace: payments
roleRef:
  kind: Role
  name: delivery-reader
  apiGroup: rbac.authorization.k8s.io
```

Subresources such as `pods/log`, `pods/exec`, and `deployments/scale` require explicit entries in `resources`. Granting `get` on `pods` does not grant permission to stream container logs. In the manifest above, adding `pods/log` allows the CI ServiceAccount to read logs for failed rollouts without granting `pods/exec` to open interactive shells inside running containers.

## ServiceAccounts as workload identities

Every namespace contains a `default` ServiceAccount. When a Pod manifest does not specify `spec.serviceAccountName`, Kubernetes assigns `default`. Binding broad permissions to `default` is risky because any container running in that namespace inherits those API privileges automatically if its token is mounted.

For production workloads, create a dedicated ServiceAccount per application or controller and bind only the permissions that workload needs. Disable automatic API token mounting with `automountServiceAccountToken: false` on Pods or ServiceAccounts that never call the Kubernetes API. When you write a binding for a ServiceAccount, its subject `name` and `namespace` must both match the account you created. Notice that a ServiceAccount in namespace `ci-system` can be bound inside namespace `payments` using a `RoleBinding` in `payments`, which lets a central runner operate strictly inside approved namespaces.

When testing ServiceAccount permissions with `kubectl auth can-i`, pass the full RBAC identity format: `system:serviceaccount:<namespace>:<name>`. Leaving off the prefix or misspelling the namespace checks a completely different user identity and produces a misleading result.

## Built-in roles, aggregation, and least-privilege audits

Kubernetes ships with default ClusterRoles including `cluster-admin`, `admin`, `edit`, and `view`. These roles are useful baselines, but you must verify what they actually allow before assigning them. The `view` ClusterRole intentionally omits Secrets and RoleBindings, yet it still exposes topology, Service definitions, and ConfigMaps that may hold non-secret configuration details. The `admin` ClusterRole allows creating RoleBindings inside a namespace, which enables privilege delegation up to the level of the user's own permissions.

Aggregated ClusterRoles combine rules from multiple smaller ClusterRoles automatically using `aggregationRule.clusterRoleSelectors`. The built-in `admin`, `edit`, and `view` roles use this mechanism. When an operator installs a CustomResourceDefinition, it can ship a ClusterRole carrying the label `rbac.authorization.k8s.io/aggregate-to-view: "true"` so users with the `view` role automatically gain read access to the new custom resource. During an audit, inspect the rendered `rules` on aggregated roles, not only your own custom manifests, because label selectors can pull in unexpected rules from third-party charts.

:::warning Avoid wildcard verbs and wildcard resources
Rules containing `verbs: ["*"]` or `resources: ["*"]` grant access to every action or object type in the matching API group, including resources added later by cluster upgrades or new CRDs. During audits, list every binding that references a role with wildcards and require a documented business justification before keeping it.
:::

## Verify effective permissions with kubectl auth can-i

Reading YAML tells you what an operator intended to grant. Running `kubectl auth can-i` asks the API server's authorization layer what a subject can actually do right now. Test both allowed operations and denied escalations. In the incident ticket from the brief, a clean remediation confirms that `ci-deployer` can list Pods and read Deployments in `payments`, while deleting namespaces or reading Secrets remains rejected.

```oca-lab
{
  "id": "cka-l-1-1-rbac-audit",
  "type": "terminal",
  "title": "Audit RBAC permissions for the payments namespace",
  "prompt": "Verify the CI ServiceAccount's allowed and denied actions, then list RoleBindings in the payments namespace.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "admin$",
  "hostTitle": "Kubernetes RBAC audit lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "Simulated cluster after removing cluster-admin from shared accounts. Verify effective permissions for system:serviceaccount:payments:ci-deployer using kubectl auth can-i.",
  "helpText": "Use Hint for the exact kubectl commands supported in this console.",
  "commands": {
    "kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer": "yes",
    "kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer": "no",
    "kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer": "no",
    "kubectl get rolebindings -n payments": "NAME                  ROLE                   AGE\npayments-ci-reader    Role/delivery-reader   14m"
  },
  "tasks": [
    {
      "id": "allow-pods",
      "prompt": "Confirm ci-deployer in payments can list pods in payments.",
      "hint": "kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "Allowed. The delivery-reader Role grants list on core pods inside payments."
    },
    {
      "id": "deny-secrets",
      "prompt": "Confirm ci-deployer in payments cannot get secrets in payments.",
      "hint": "kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "Denied. Reading secrets is excluded from delivery-reader."
    },
    {
      "id": "deny-ns-delete",
      "prompt": "Confirm ci-deployer cannot delete namespaces cluster-wide.",
      "hint": "kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "Denied. Removing the broad ClusterRoleBinding closed the namespace deletion risk."
    },
    {
      "id": "list-bindings",
      "prompt": "List RoleBindings in the payments namespace to confirm the bound role.",
      "hint": "kubectl get rolebindings -n payments",
      "accept": ["^kubectl get rolebindings -n payments$"],
      "success": "Verified. payments-ci-reader binds Role/delivery-reader inside payments."
    }
  ]
}
```

:::predict A developer creates a `Role` granting `get` and `list` on `pods` in namespace `dev`. Then they bind it with a `RoleBinding` whose subject is a ServiceAccount `reporter` in `dev`. When they test with `kubectl auth can-i get pods -n dev --as=reporter`, Kubernetes returns `no`. Why?
The `--as` flag omitted the ServiceAccount prefix. RBAC expects `--as=system:serviceaccount:dev:reporter`, not `--as=reporter`. Without the prefix, the API server evaluates a human username called `reporter` that has no matching binding.
:::

## Fast imperative creation and cleanup

During live troubleshooting or an exam window, imperative commands produce syntactically valid RBAC manifests quickly without typos in `apiVersion` or `roleRef`. Always inspect generated YAML with `--dry-run=client -o yaml` when you need to add `resourceNames` or subresources such as `pods/log`.

```bash
kubectl create serviceaccount ci-deployer -n payments
kubectl create role delivery-reader -n payments \
  --verb=get,list,watch \
  --resource=pods,pods/log,services,deployments.apps
kubectl create rolebinding payments-ci-reader -n payments \
  --role=delivery-reader \
  --serviceaccount=payments:ci-deployer
kubectl get clusterrolebindings -o wide
```

Notice the `deployments.apps` notation in `--resource`: appending the API group directly prevents `kubectl` from defaulting to the wrong group. After applying any binding change, re-run `kubectl auth can-i --list -n payments --as=system:serviceaccount:payments:ci-deployer` on a real cluster to review every rule active for that identity. Keep the output in the change ticket along with the binding names you removed.

:::exam-lens Precision on scope, API groups, and verification
Exam tasks regularly combine creating a ServiceAccount, defining a Role or ClusterRole, binding them together, and verifying access. Double-check whether the prompt requires a namespaced Role or a ClusterRole, remember that `pods/log` is a subresource, keep `roleRef` immutable awareness in mind if you must replace a binding, and always prove both the granted action and a neighboring denied action with `kubectl auth can-i`.
:::
