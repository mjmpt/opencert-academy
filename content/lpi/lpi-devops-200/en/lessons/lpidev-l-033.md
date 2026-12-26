---
id: lpidev-l-033
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.1
lang: en
title: Constrain workload identity and Kubernetes API access
summary: Reduce the impact of a compromised workload by limiting its Kubernetes identity, permissions, and token
  exposure.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Minimal RBAC rights should be assigned to users and service accounts
  - Avoid providing wildcard permissions when possible
  - Workload creation
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicy
  - ValidatingAdmissionPolicy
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
A regional retailer runs a checkout API and a nightly inventory exporter in one Kubernetes cluster. A security review finds that both Pods use the default ServiceAccount, and the exporter can read Secrets across its namespace. The platform team must restrict what a compromised container could do without breaking the exporter’s required API lookup.
:::

## What you need to know

### Identity is attached to requests

Kubernetes separates authentication from authorization. Authentication establishes which identity sent an API request. Authorization decides whether that identity may perform the requested verb on a resource. A ServiceAccount gives a workload an identity for API requests. It is not the same as the Linux user inside the container, and changing `runAsUser` does not limit Kubernetes API permissions.

A Pod can specify a ServiceAccount in its `spec.serviceAccountName`. Kubernetes can make a credential available to the Pod so a client can authenticate to the API server. If software does not call the Kubernetes API, it usually has no reason to receive that credential. The Kubernetes RBAC guidance recommends disabling automatic token mounting when it is not needed. This reduces one path by which a stolen container can make authenticated API requests.

### RBAC scope and privilege

Role-Based Access Control (RBAC) describes permissions as rules, binds a Role or ClusterRole to a user or ServiceAccount, and evaluates API requests against those bindings. A namespaced Role grants permissions within one namespace. A ClusterRole can describe cluster-wide resources or reusable permissions, but its effective scope depends on the binding. A RoleBinding grants a role in one namespace, even when it references a ClusterRole. A ClusterRoleBinding grants its subject permissions across the cluster for the resources in that role.

Start with the exact operation the application needs. For example, an inventory exporter might list and watch `ConfigMaps` in its own namespace. It should not receive `get`, `list`, and `watch` on every resource, and it should not receive access to Secrets unless that is an explicit requirement. Wildcard rules are especially risky because future API resource types can also match. Namespace-level bindings generally reduce the blast radius compared with cluster-wide bindings.

Some permissions appear harmless but can grant indirect access. A principal that can create Pods or Deployments may be able to run a Pod as another ServiceAccount in that namespace. If that ServiceAccount has broad rights, workload creation can become a path to those rights. Permission to create workloads can also expose Secrets or ConfigMaps mounted by a Pod. Treat workload creation, privileged Pod creation, persistent volume creation, and access to sensitive subresources as capabilities requiring careful review.

### Threats in cloud native systems

A cloud native threat often crosses layers. An attacker may exploit an application flaw, gain code execution in a container, read a mounted credential, and then use that credential against the Kubernetes API or a cloud metadata service. An overly broad ServiceAccount can turn a single-container compromise into namespace or cluster compromise. A privileged container or host filesystem mount can expose node resources, and a weak network boundary can let the compromised Pod reach internal services.

Identity controls do not replace workload hardening, network controls, secret handling, or node security. Each limits a different route. The objective is to recognize the chain and put controls at the boundary that can interrupt it. A useful incident question is: if this Pod is fully controlled by an attacker, what identities and destinations can it reach?

### Review identity over time

Permissions tend to accumulate when teams add temporary rules during incidents and never remove them. Periodically review bindings and compare each permission with the workload’s current behavior. A namespace boundary helps organize ownership, but Kubernetes documentation warns that namespace boundaries should be considered weak when a principal can create suitably powerful Pods there. Separate workloads with different trust levels and keep the high-privilege identity away from public-facing or untrusted Pods.

| Control | Limits | Does not establish |
|---|---|---|
| ServiceAccount selection | Which workload identity a Pod uses | Which API actions that identity can perform |
| Role and RoleBinding | Namespaced API permissions | Container process isolation or network filtering |
| ClusterRoleBinding | Cluster-wide permissions described by the role | Whether each permission is necessary |
| Disable token automount | Unneeded API credential exposure | Protection if the application has another credential |
| Pod security admission | Pod configuration allowed at creation | Fine-grained API authorization for the workload |

## How it works in practice

The retailer first checks the exporter’s actual API calls and confirms it only reads a configuration object. The team creates a dedicated ServiceAccount and a Role limited to that resource in the `inventory` namespace. The RoleBinding attaches only that ServiceAccount to the Role. The checkout API uses a separate identity and has automatic token mounting disabled because it does not call the Kubernetes API.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: inventory-exporter
  namespace: inventory
automountServiceAccountToken: false
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: read-export-config
  namespace: inventory
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["export-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: inventory-exporter-config
  namespace: inventory
subjects:
- kind: ServiceAccount
  name: inventory-exporter
  namespace: inventory
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: read-export-config
```

This policy uses `resourceNames` because the exporter reads one named object. If its client must watch a changing set of objects, resource-name restrictions may not fit that API use. Do not copy a narrower-looking rule without confirming the client’s request pattern. First test the exact operation using a non-production identity and an appropriate authorization check. Then run the workload and inspect failures before removing the previous broad binding.

The `automountServiceAccountToken: false` setting prevents automatic mounting of the ServiceAccount token for this workload. If the application has a documented need to call the Kubernetes API, assign its dedicated identity, grant the minimum required verbs and resources, and provide credentials through the supported mechanism. Do not solve an authorization error by binding `cluster-admin`. Identify the denied API request, confirm its namespace and resource, and add only that permission if the application genuinely needs it.

The change proceeds in a controlled sequence. Record the workload owner and API dependency. Add the narrow Role and binding. Deploy to a test namespace with representative data. Confirm the application succeeds and that an unrelated request is denied. Then remove the old binding and review effective access. In production, monitor application errors and API audit events during the change window. A rollback should restore the previous access only for the affected identity and only for the time required to recover service.

For an incident response, rotate exposed credentials where the credential system supports it, remove unnecessary bindings, and inspect audit records for actions performed by the ServiceAccount. Restricting future access does not erase prior actions. Preserve evidence and check whether the identity accessed Secrets, changed workloads, or created additional credentials. Coordinate with the cloud provider if the workload also held cloud credentials, because Kubernetes RBAC does not govern those external permissions.

### Diagnostic follow-up

The exporter starts failing after its broad Secret reader binding is removed. Audit evidence shows a denied `get` request for the named ConfigMap `export-settings`, not a Secret request. Do not restore the broad binding or grant cluster-admin. Check that the exporter uses the dedicated ServiceAccount, that its RoleBinding is in `inventory`, and that the Role names the correct API group, resource, object, and verb. Test the exact request with that identity, then inspect application logs during a controlled reconciliation. If the denied call is genuinely required, adjust the narrow rule; if the request differs from the documented API contract, correct the client instead. Review remaining bindings after recovery.

:::predict The exporter fails after its Secret reader binding is removed, but audit evidence shows a denied `get` on ConfigMap `export-settings`. What should be verified before restoring permissions?
Verify the Pod's ServiceAccount, namespace-scoped RoleBinding, and the Role's API group, ConfigMap name, and `get` verb. Test that exact operation as the workload identity. Do not restore Secret access for a ConfigMap denial.
:::

:::warning Common pitfalls
- **Using the default ServiceAccount for every workload.** Create distinct identities so one application’s permissions do not silently become another’s.
- **Treating a RoleBinding to a ClusterRole as cluster-wide.** Its grant remains limited to the RoleBinding namespace; inspect the binding kind and namespace.
- **Granting wildcard resources or verbs to avoid debugging.** Identify the failed API operation and grant only the needed permission.
- **Assuming namespace separation is a hard security boundary.** Restrict who can create Pods and which ServiceAccounts those Pods may use.
- **Leaving tokens mounted in API-independent workloads.** Disable automatic mounting where the workload has no API dependency.
- **Removing a binding without checking workload behavior.** Test the actual API request pattern and monitor the rollout.
:::

:::exam-lens Exam focus
- Distinguish workload identity from the container’s operating system user.
- Choose namespaced Role and RoleBinding permissions when cluster-wide access is unnecessary.
- Recognize that workload creation can expose namespace resources or powerful ServiceAccounts.
- Reduce credential exposure for workloads that do not call the Kubernetes API.
- Explain why least privilege and periodic RBAC review reduce the impact of compromise.
:::

## Summary

- A ServiceAccount identifies a workload to the Kubernetes API.
- RBAC rules should name the required resources and verbs, with the narrowest practical scope.
- Creating workloads can grant indirect access to other identities and namespace data.
- Disable token automount when the workload does not need Kubernetes API access.
- Identity controls complement Pod hardening, network policy, secret controls, and node security.
