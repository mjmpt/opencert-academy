---
id: cks-l-014
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.2
lang: en
title: Give API clients dedicated service accounts and bounded tokens
summary: Create workload identities for real API tasks, grant only the required RBAC permissions, and
  prefer projected short-lived credentials.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service account permissions
  checked: '2026-12-13'
  expect:
  - grant the minimum permissions required
- url: https://kubernetes.io/docs/reference/access-authn-authz/service-accounts-admin/
  title: Managing Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The kubelet fetches time-bound tokens using the TokenRequest API
  - using TokenRequest to obtain short-lived API access tokens is recommended instead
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
A logistics platform runs a controller in the `dispatch` namespace. It watches Jobs created by a separate maintenance process and updates status on its own custom resource. The controller currently uses the namespace default account, and a legacy deployment mounts a manually created token Secret. The cluster security team needs a separate identity with only the required API access and a migration plan for the older credential.
:::

## What you need to know

### Separate identity, permission, and credential

A ServiceAccount is an identity for a process running in a Pod or an external client. Creating an account does not grant application permissions by itself. A binding connects that identity to a Role or ClusterRole, which lists allowed API groups, resources, and verbs. The Pod must then select the account using `spec.serviceAccountName`. These are three distinct decisions: who the process is, what it may do, and how it proves its identity.

Use a dedicated ServiceAccount for a workload with a defined API purpose. This avoids coupling unrelated applications to one identity. If an account is shared, every Pod with access to its credentials has the same effective API identity, making it harder to attribute actions and contain a compromise. A distinct identity supports narrower bindings and clearer logs. It does not isolate a workload from other risks in its namespace, so combine it with appropriate Pod and namespace controls.

RBAC is additive. A Role grants namespaced access and is bound with a RoleBinding. A RoleBinding can also refer to a ClusterRole while limiting the grant to the RoleBinding's namespace. A ClusterRoleBinding grants its ClusterRole across the cluster. Choose the narrowest scope that satisfies the task. Avoid wildcard resources and verbs when exact API needs are known. `get`, `list`, and `watch` are separate verbs. A controller that watches Jobs generally needs the appropriate read verbs, while a status update needs the API's status subresource and write verb. Verify the exact API group and resource names used by the application.

### Prefer automatically managed projected credentials

In current Kubernetes, the kubelet obtains a short-lived service account token through the TokenRequest API and presents it to the Pod through a projected volume. The token can be rotated, and the bound token becomes invalid when the Pod or ServiceAccount is deleted. The token is still sensitive while valid. Do not log it, copy it into tickets, or bake it into an image.

A manually created Secret containing a service account token is a legacy pattern. Such a token may be long lived and does not rotate like the automatically projected credential. The Kubernetes documentation recommends TokenRequest for short-lived API access. Some integrations may still require an externally obtained token or a nonstandard audience. In that case, request a token with an explicitly justified lifetime and audience, protect its delivery, and document revocation and renewal. Do not create a long-lived token Secret just because an older tutorial shows one.

The audience identifies the intended recipient of a token. A token intended for the Kubernetes API should not be casually reused with an unrelated service. For application validation, use the expected audience and an appropriate validation mechanism. A short expiration limits exposure but does not reduce RBAC authority while the token is valid. Least-privilege authorization remains necessary.

### Compare role and token choices

| Choice | Scope or lifetime | Use when | Review point |
|---|---|---|---|
| Role plus RoleBinding | Namespace-scoped permissions | The controller operates on namespaced resources | Check API groups, resources, verbs, and namespace |
| ClusterRole plus RoleBinding | ClusterRole rules restricted by the binding namespace for namespaced resources | Reusing a reviewed rule set in one namespace | Confirm the binding is a RoleBinding, not a ClusterRoleBinding |
| ClusterRoleBinding | Cluster-wide grant for the rules in a ClusterRole | The task truly needs cluster-wide access | Require explicit justification and review wildcard rules |
| Projected token | Automatically managed, short-lived credential | A Pod needs its service account identity | Protect the mounted token and validate the audience |
| Manually created token Secret | Persistent credential unless separately managed | A specific legacy integration requires it | Document storage, rotation, and removal plan |

## How it works in practice

The platform team asks the controller owner to list every API operation. The result is a short permission matrix: read Jobs in `maintenance`, update the `dispatches/status` subresource in `dispatch`, and no access to Secrets. The team confirms the actual API groups and status behavior in a test cluster before writing RBAC. The following example illustrates the separation of identity and authorization; adapt resource names to the API served by the installed controller.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: dispatch-controller
  namespace: dispatch
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: dispatch-status-writer
  namespace: dispatch
rules:
- apiGroups: ["delivery.example.invalid"]
  resources: ["dispatches/status"]
  verbs: ["get", "update", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: dispatch-status-writer
  namespace: dispatch
subjects:
- kind: ServiceAccount
  name: dispatch-controller
  namespace: dispatch
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: dispatch-status-writer
```

The example API group is deliberately illustrative, not a claim about a standard Kubernetes API. The controller also needs read-only access to Jobs in another namespace. That can be represented by a Role in `maintenance` and a RoleBinding there whose subject is the `dispatch-controller` ServiceAccount in `dispatch`. The binding belongs in the namespace where access is granted. This avoids giving the controller a cluster-wide grant merely to cross one namespace boundary.

The Deployment selects the account. With standard automatic mounting enabled, Kubernetes provides a projected credential to the Pod. If the application does not need the API in a particular sidecar, configure the Pod so the token is not mounted there, or separate that sidecar into a workload with a different credential need. Review which containers can read a shared Pod volume; a Pod identity is not automatically isolated per container.

```yaml
spec:
  serviceAccountName: dispatch-controller
  containers:
  - name: controller
    image: registry.example.invalid/dispatch/controller:v4
```

After applying the manifests in a controlled environment, check authorization using the exact service account name and namespace. Test each required operation and representative prohibited operations. `kubectl auth can-i` checks authorization for a request identity; it does not prove that the controller's token is present, valid, or accepted by an external audience. Review a running Pod's volume mounts and application logs without printing credential contents.

```sh
kubectl auth can-i list jobs --as=system:serviceaccount:dispatch:dispatch-controller -n maintenance
kubectl auth can-i get secrets --as=system:serviceaccount:dispatch:dispatch-controller -n dispatch
kubectl get rolebindings -n maintenance
kubectl get pod -n dispatch -l app=dispatch-controller -o yaml
```

For the migration, deploy the new identity and bindings first, then update the controller's Pod template. Verify readiness, expected API calls, and denied unrelated calls. Once the new Pods are healthy, remove the old Secret reference and any obsolete binding. Search manifests and deployment values for the old Secret name so a later rollout does not reintroduce it. If the legacy credential was exposed outside the cluster, treat that as a credential incident and follow the cluster's token invalidation process.


:::warning Common pitfalls
- **Assuming account creation grants access.** Bind an appropriate Role and test the resulting permissions.
- **Using ClusterRoleBinding for a namespaced task.** Prefer a RoleBinding in each required namespace where that scope is sufficient.
- **Granting `list` on Secrets for convenience.** Identify the specific resources and actions the application needs.
- **Treating a short-lived token as harmless.** Protect it while valid and restrict the identity's RBAC rights.
- **Assuming a RoleBinding in the Pod namespace governs another namespace.** Create the binding where the namespaced resource access is needed.
- **Leaving the old token Secret after migration.** Remove references and bindings, then verify no workload still depends on it.
:::

:::exam-lens Exam focus
- Explain why a ServiceAccount needs a binding before it receives additional RBAC permissions.
- Choose RoleBinding or ClusterRoleBinding based on the scope of the API task.
- Recognize projected TokenRequest tokens as the preferred short-lived Pod credential pattern.
- Identify manually created long-lived token Secrets as a legacy approach that needs explicit justification.
:::

:::predict A controller can get a named ConfigMap but its list request still returns forbidden. The Role uses resourceNames for that ConfigMap, and the request has no field selector. What is the appropriate resolution?
Use a named get if the controller can operate on one known object, or constrain list with a matching metadata.name field selector and verify the exact client request. A resourceNames rule alone does not make an unconstrained collection list succeed.
:::

```oca-lab
{
  "id": "cks-l-014-admin-branch",
  "type": "branch",
  "title": "Resolve a name constrained RBAC request",
  "prompt": "Use the supplied administrative evidence to select a scoped, supportable decision.",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "A controller needs one known ConfigMap but sends an unconstrained list. What should be checked first?",
      "choices": [
        {
          "label": "Determine whether named get works; otherwise use a matching metadata.name field selector and verify the actual request.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The request matches the object restriction",
          "explain": "The rule and request shape must align. Named get or a matching selector preserves narrow scope."
        },
        {
          "label": "Remove resourceNames and grant list on every ConfigMap.",
          "verdict": "avoid",
          "outcome": "Access expands beyond the ticket",
          "explain": "The issue concerns one object, so namespace-wide listing has no supporting need."
        }
      ]
    },
    "verify": {
      "prompt": "The selected request succeeds for the target ConfigMap. How should the controller change be closed?",
      "choices": [
        {
          "label": "Add wildcard verbs to cover future controller changes.",
          "verdict": "avoid",
          "outcome": "Unsupported permissions are added",
          "explain": "Future behavior needs its own review. Current evidence does not justify wildcards."
        },
        {
          "label": "Confirm the target is returned, unrelated ConfigMaps are not exposed, and record the request and rule.",
          "verdict": "best",
          "outcome": "Both success and boundary are checked",
          "explain": "A positive and negative check verify the configured name constraint."
        }
      ]
    }
  }
}
```

## Summary

- Give each API-using workload a dedicated ServiceAccount where practical.
- Define the exact API groups, resources, verbs, and namespace before creating bindings.
- Use the narrowest binding scope that meets the task.
- Projected TokenRequest credentials are short lived and automatically managed by Kubernetes.
- Keep tokens private and remove obsolete static credentials after migration.
