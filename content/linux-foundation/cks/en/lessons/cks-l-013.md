---
id: cks-l-013
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.2
lang: en
title: Stop workloads inheriting an unnecessary default identity
summary: Audit namespace default identities and prevent Pods that do not call the Kubernetes API from
  receiving API credentials.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: ServiceAccount credential mounting
  checked: '2026-12-13'
  expect:
  - automatically mounted service account credentials
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - default API discovery permissions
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
A healthcare analytics team finds that several batch Pods in the `reports` namespace never call the Kubernetes API, yet each receives a service account token. The namespace also contains a workload that reads a ConfigMap through the API. The security lead asks the platform team to remove unnecessary credentials without breaking the one legitimate client.
:::

## What you need to know

### Identity is assigned even when nobody asks

Kubernetes creates a ServiceAccount named `default` in each namespace. When a Pod specification omits `serviceAccountName`, the control plane assigns that namespace's `default` identity. This is a useful compatibility behavior, but it does not mean every application needs credentials. The account name identifies the Pod to the API server. Authorization is a separate question, decided by the configured authorization system, commonly RBAC.

With RBAC enabled, default service accounts receive Kubernetes default API discovery permissions. Those permissions support API discovery and are not broad read access to application data. A cluster administrator should still inspect bindings instead of assuming that an identity has no permissions or that its name implies a safe permission set. A RoleBinding in the same namespace or a ClusterRoleBinding can grant additional access to the default identity. Those bindings can affect every Pod that inherits it.

A service account token is a bearer credential. A process that can read the mounted token can present it to the API server as that identity. If the process has no API task, the token creates an avoidable credential path. If an attacker gains code execution in that container, the attacker may try to use whatever API rights the identity has. Limiting token delivery reduces exposure, while RBAC limits what a delivered credential can do. These controls address different parts of the risk.

### Disable automount where API access is not needed

The `automountServiceAccountToken` field can be set on a ServiceAccount or on an individual Pod. Setting it to `false` opts out of automatic API credential mounting. The Pod field takes precedence if both the Pod and its ServiceAccount specify a value. That precedence matters during incident response: a Pod can explicitly opt back in even when the account-level value is false, so review the rendered Pod template rather than only the ServiceAccount object.

For a namespace whose workloads do not need Kubernetes API access, setting the namespace's default ServiceAccount to not automount tokens can establish a useful baseline. It is not a namespace-wide admission policy. A Pod can select a different ServiceAccount, and an individual Pod spec can override the account's automount choice. Admission controls or policy engines can enforce a wider rule, but their behavior depends on the cluster configuration and is outside this manifest-level control.

When a workload needs the API, use a dedicated identity and grant only the needed permissions. Do not solve a token error by binding a broad role to the default account. Name identities for an application or function, keep them within the workload's namespace unless cross-namespace access is justified, and bind the minimum verbs and resources needed. Review both RoleBindings and ClusterRoleBindings for unintended grants.

### Compare the controls

| Control | What it changes | Appropriate use | What it does not do |
|---|---|---|---|
| Pod-level `automountServiceAccountToken: false` | Stops automatic token mounting for that Pod | A single workload has no API client | It does not prevent explicit volumes or other credentials |
| ServiceAccount-level automount false | Sets a default for Pods using that identity | A dedicated identity should not receive automatic credentials | A Pod-level value can take precedence |
| RBAC Role or ClusterRole binding | Authorizes API actions for an identity | A workload has a defined API task | It does not prevent token delivery |
| Admission policy | Can reject or mutate noncompliant Pods | A cluster needs consistent enforcement | It must be configured and tested separately |

## How it works in practice

The platform engineer first inventories service accounts, Pods, and bindings in the affected namespace. `kubectl auth can-i` checks a particular identity and verb against a resource; use it to validate effective authorization, not to infer whether a token is mounted. The Pod specification and its running volume mounts answer the credential-delivery question.

```sh
kubectl get serviceaccounts -n reports
kubectl get pods -n reports -o custom-columns=NAME:.metadata.name,SA:.spec.serviceAccountName,AUTOMOUNT:.spec.automountServiceAccountToken
kubectl get rolebindings,clusterrolebindings -A
kubectl auth can-i get configmaps --as=system:serviceaccount:reports:report-reader -n reports
```

The team marks the unused default account to opt out. It then assigns a separate account to the API-reading worker. This example shows only identity assignment and token behavior; a Role and RoleBinding still need to grant the worker's documented API permissions.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: default
  namespace: reports
automountServiceAccountToken: false
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: report-reader
  namespace: reports
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: archive-exporter
  namespace: reports
spec:
  replicas: 2
  selector:
    matchLabels:
      app: archive-exporter
  template:
    metadata:
      labels:
        app: archive-exporter
    spec:
      serviceAccountName: default
      automountServiceAccountToken: false
      containers:
      - name: exporter
        image: registry.example.invalid/reports/exporter:v2
```

The image name above is illustrative and cannot be pulled. In production, the team uses its approved immutable image reference. The API-reading deployment instead sets `serviceAccountName: report-reader` and receives a token only if that Pod or account permits automounting. The security review checks the final Pod template after Helm, Kustomize, or another deployment tool renders it. A correct base manifest does not prove that an overlay preserved the setting.

Next, the operator creates a disposable test Pod using the same account and template settings. The test verifies that the application still performs its business function and that a process cannot read an automatically mounted API token when automount is disabled. The operator also runs `kubectl auth can-i` for the expected and unexpected verbs. The expected operation should succeed for the dedicated identity; unrelated reads and writes should be denied. Testing both sides catches accidental overgranting.

A running Pod does not retroactively change identity just because an account object was edited. Roll out the workload template so replacement Pods are created from the approved specification. During rollout, observe readiness and application errors. If the application fails because it relied on API access, restore service with a dedicated identity and narrow binding. Do not re-enable a broad default account merely to silence the symptom.

Record the namespace, workload, selected service account, automount setting, bindings reviewed, and test results in the change ticket. This creates a repeatable baseline for later workload changes. For critical services, add a policy check in deployment review that flags omitted service account choices or unexpected automount settings. The check should account for workloads that genuinely require Kubernetes API access rather than treating every token as automatically forbidden.

:::warning Common pitfalls
- **Treating `default` as an authorization guarantee.** Inspect RoleBindings and ClusterRoleBindings because either can expand its rights.
- **Disabling automount only on the account.** A Pod-level value takes precedence, so inspect the actual Pod template.
- **Confusing authentication with authorization.** Token delivery gives a process an identity; RBAC determines permitted API actions.
- **Assuming the setting blocks every credential path.** It controls automatic service account credential mounting, not explicit volumes or external secrets.
- **Changing a ServiceAccount and assuming existing Pods changed.** Roll out and inspect replacement Pods.
- **Testing only the allowed request.** Verify that unnecessary reads and writes are denied as well.
:::

:::exam-lens Exam focus
- Identify the namespace `default` ServiceAccount assignment when a Pod omits an identity.
- Distinguish automatic token mounting from RBAC authorization.
- Select Pod-level or ServiceAccount-level automount control and account for precedence.
- Inspect bindings before deciding whether a default identity has excessive privileges.
:::

:::predict A batch Pod in namespace reports mounts a projected service account token, but its manifest omits serviceAccountName and the application only writes to an external queue. What should the administrator change and verify?
Set automountServiceAccountToken to false on the Pod or its dedicated ServiceAccount, then recreate the Pod and verify the projected token volume is absent while queue delivery still works. The namespace default identity can supply credentials even when the workload does not name an account.
:::

## Summary

- Each namespace has a `default` ServiceAccount, and Pods use it when no identity is specified.
- The default identity can receive permissions through RBAC bindings, so inspect effective grants.
- Set `automountServiceAccountToken: false` when a workload does not need automatic API credentials.
- A Pod-level automount value takes precedence over the ServiceAccount value.
- Use a dedicated account with narrowly scoped RBAC for workloads that do need API access.
