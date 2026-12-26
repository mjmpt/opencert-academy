---
id: cnpe-l-034
exam: cnpe
objective_ids:
- cnpe-5.2
lang: en
title: Secure workload identities and RBAC credentials
summary: Reduce Kubernetes workload access by assigning dedicated ServiceAccounts, minimizing API permissions, and
  controlling token exposure.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts
  checked: '2026-12-13'
  expect:
  - By default, Kubernetes provides the Pod with the credentials for an assigned ServiceAccount
  - set the automountServiceAccountToken field in your Pod specification to false
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices
  checked: '2026-12-13'
  expect:
  - Ideally, minimal RBAC rights should be assigned to users and service accounts
  - Limit the number of nodes running powerful pods
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A media company runs an internal release controller in Kubernetes. It watches a custom resource, updates Deployments, and reads a configuration Secret for one integration. The controller's Pod currently uses the namespace's default ServiceAccount, which also serves several unrelated jobs. During a security review, the team finds a cluster-wide binding that lets the account list Secrets everywhere. The remediation must preserve the controller's needed API calls while reducing credential sharing and scope.
:::

## What you need to know

### A ServiceAccount is a workload identity

Kubernetes ServiceAccounts provide an identity for processes that run in Pods and need to interact with the Kubernetes API. A Pod can name a ServiceAccount in its `serviceAccountName` field. If it does not, Kubernetes assigns the namespace's `default` ServiceAccount. The ServiceAccount's existence does not mean it has custom access. Permissions come from applicable RBAC bindings and any other configured authorization mechanisms.

A dedicated ServiceAccount makes access review easier. Give the release controller an identity named for its function, then bind it only to the API operations it needs. Keep batch jobs, monitoring agents, and application containers on separate identities when their permissions differ. Sharing one powerful ServiceAccount means a compromise in any workload that uses it can exercise the same API grants.

A Pod receives credentials for its assigned ServiceAccount by default. A workload that never calls the Kubernetes API often does not need those credentials. Set `automountServiceAccountToken: false` on the Pod or ServiceAccount to prevent automatic credential injection for that workload. A Pod-level setting takes precedence over the ServiceAccount setting. A workload that needs API access can still be configured to mount credentials deliberately, so disabling automatic mounting should be tested against the application behavior.

### RBAC should follow the controller's API contract

Start by listing the API calls the controller makes. A controller often watches an object type, reads supporting configuration, and updates a narrow set of status or spec fields. Kubernetes RBAC verbs operate on API requests. Common verbs include `get`, `list`, `watch`, `create`, `update`, `patch`, and `delete`. Grant only what the controller's implementation requires, and identify the API group and resource names accurately.

Custom resources are served through their custom API group. A controller watching a custom resource usually needs `get`, `list`, and `watch` on that resource. It may also need update or patch access to a `/status` subresource if it reports observed state. Permission on a parent resource and its subresource should be considered explicitly. Do not grant write access to every custom resource just because the controller reconciles one kind.

Reading Secrets needs special treatment. A controller that reads every Secret in a namespace may expose credentials unrelated to its integration. Prefer designing its configuration so it can access only a named Secret where the authorization rules and access pattern support that restriction. If the application truly needs broad discovery, document the reason, isolate the workload and namespace, and monitor the credential path. Never solve a failed lookup by binding the account to a cluster-wide Secret reader without understanding the resulting reach.

Kubernetes RBAC rules are additive. A narrow RoleBinding does not cancel a broader ClusterRoleBinding. A permission review must trace every binding for the ServiceAccount, including groups or controllers that may create bindings. Also review who can create Pods, modify workload templates, or assign ServiceAccounts. The ability to run a Pod with a privileged identity can undermine the intent of a carefully scoped account.

### Limit the impact of privileged workloads

The RBAC good-practices guidance recommends minimizing permissions for service accounts, limiting where powerful Pods run, and avoiding powerful workloads alongside untrusted or public workloads. These controls address different parts of the risk. RBAC constrains API operations. Namespace separation groups resources and identities. Admission policy can restrict dangerous Pod configurations. Node placement can keep sensitive controllers away from less trusted workloads.

Namespaces are useful tenancy boundaries, but they are not a complete security boundary for every threat. A user who can create arbitrary Pods in a namespace may be able to use volumes or ServiceAccounts available there. Review workload-creation rights alongside data access and privileged Pod controls. Platform teams should define which tenants can select which service accounts and which security contexts are permitted.

| Control | Risk it addresses | Example review question |
|---|---|---|
| Dedicated ServiceAccount | Credential and permission sharing | Does each controller have a distinct identity? |
| Narrow Role and RoleBinding | Excessive API actions or scope | Which resources and verbs are required in this namespace? |
| Disable automatic token mounting | Unneeded API credentials in a Pod | Does this container call the Kubernetes API? |
| Admission controls | Unsafe Pod specifications | Can a tenant request a privileged identity or host access? |
| Placement and isolation | Exposure between workloads on nodes | Where can a powerful controller run? |

## How it works in practice

The team first documents the controller's API contract: watch `releases.ops.example.net`, update the `status` subresource, read one integration Secret, and patch Deployments in the `media` namespace. The exact resources and verbs must be confirmed from the controller's implementation and runtime logs. The following example illustrates a narrow namespace design. It does not grant node access or permissions outside `media`.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: release-controller
  namespace: media
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: release-controller
  namespace: media
rules:
- apiGroups: ["ops.example.net"]
  resources: ["releases"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["ops.example.net"]
  resources: ["releases/status"]
  verbs: ["get", "patch", "update"]
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list", "watch", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release-controller
  namespace: media
subjects:
- kind: ServiceAccount
  name: release-controller
  namespace: media
roleRef:
  kind: Role
  name: release-controller
  apiGroup: rbac.authorization.k8s.io
```

The Secret permission is intentionally omitted from the example because it depends on the controller's actual credential design. Add a specific rule only after confirming the supported API access and the exact Secret requirement. A general Secret list or watch permission can disclose more than the integration needs.

Assign the identity explicitly in the Deployment and disable automatic token mounting for a separate web container that does not make API calls. Do not disable it for the controller until an intentional credential mount or client configuration is in place.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: release-controller
  namespace: media
spec:
  template:
    spec:
      serviceAccountName: release-controller
      containers:
      - name: controller
        image: registry.example.net/platform/release-controller:v3
```

For an unrelated API-free frontend Pod, set `automountServiceAccountToken: false` under `spec.template.spec`. Before rollout, check the rendered Pod template and the controller's expected API behavior. Then apply through the reviewed delivery pipeline and examine the resulting Pods. Test actions as the ServiceAccount rather than as an administrator.

```sh
kubectl auth can-i watch releases.ops.example.net \
  --as=system:serviceaccount:media:release-controller -n media
kubectl auth can-i patch deployments.apps \
  --as=system:serviceaccount:media:release-controller -n media
kubectl auth can-i list secrets \
  --as=system:serviceaccount:media:release-controller -n media
kubectl auth can-i list nodes \
  --as=system:serviceaccount:media:release-controller
kubectl get rolebinding -n media -o yaml
kubectl get clusterrolebinding -o yaml
```

Expected checks follow the approved contract: watch the custom resource and patch Deployments may be allowed; listing Secrets and Nodes should be denied unless a documented requirement exists. A `can-i` check evaluates the specified identity and verb, but it does not prove that the controller works. Run a safe reconciliation in a test namespace, inspect audit events and application logs, and remove temporary permissions after diagnosis. Repeat the access review after controller upgrades because new features can add API calls.

### Diagnostic follow-up

An API-free frontend Pod has a mounted ServiceAccount token, while the release controller reports failed API calls after a credential cleanup. These are separate workloads with different needs. For the frontend, inspect the rendered Pod template and ServiceAccount setting, then disable automatic token mounting if the application has no Kubernetes API contract. For the controller, verify its dedicated `serviceAccountName`, intended token delivery, and effective RBAC before restoring credentials. Do not re-enable a broad default account to suppress the error. Check controller audit and application logs to identify the denied verb and resource, then add only a reviewed permission for that requirement. Validate controller reconciliation and the frontend's lack of API credentials.

:::predict The frontend has an unnecessary token mount, while the controller fails after cleanup. What two independent checks should precede changes to either workload?
Confirm whether the frontend calls the Kubernetes API and inspect its rendered token-mount setting. Separately verify the controller ServiceAccount, credential delivery, denied API verb/resource, and effective bindings. Disable the unused frontend token and restore only the controller permission supported by its API contract.
:::

:::warning Common pitfalls
- **Leaving every workload on `default`.** Unrelated Pods then share the same identity and any grants attached to it. Assign separate accounts when access needs differ.
- **Disabling token mounting without checking the client.** A controller that depends on API credentials will fail to reconcile. Test its configured authentication path.
- **Assuming the RoleBinding removes other grants.** Grants are additive. Search for ClusterRoleBindings and other bindings that name the same ServiceAccount.
- **Granting all Secret access to solve one missing lookup.** Broad Secret reads can expose unrelated credentials. Verify the integration's exact access requirement.
- **Treating a namespace as a complete isolation boundary.** Pod creation and service-account selection can create indirect privilege paths. Review admission and workload permissions too.
- **Testing only as an administrator.** An administrator's successful API request says nothing about the controller's effective privileges. Test as the workload identity.
:::

:::exam-lens Exam focus
- Explain how a Pod obtains its ServiceAccount identity and why dedicated accounts help.
- Decide when automatic ServiceAccount token mounting is unnecessary.
- Map controller API calls to API groups, resources, subresources, and verbs.
- Identify broad Secret access and privileged workload placement as risks.
- Review bindings and Pod-creation controls for indirect privilege escalation.
:::

## Summary

- ServiceAccounts identify workloads to the Kubernetes API.
- Pods use the namespace's default ServiceAccount when no account is specified.
- Dedicated identities reduce permission sharing between workloads.
- Automatic token mounting can be disabled for workloads that do not need API credentials.
- RBAC permissions should match the controller's API contract and namespace scope.
- Review bindings, workload creation, admission controls, and placement together.
