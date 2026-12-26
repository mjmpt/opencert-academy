---
id: kcn-l-orch-2b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-2
lang: en
title: Pod admission policy and least-privilege access
summary: Roll out Pod Security Admission and scope RBAC grants to the actual workload
  need.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission
  expect:
  - Pod Security Standards
  - enforce
  - warn
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards
  expect:
  - Privileged
  - Baseline
  - Restricted
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RBAC Authorization
  expect:
  - RoleBinding
  - ClusterRoleBinding
  - resourceNames
  checked: '2026-12-12'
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
A health network is onboarding a vendor-managed reporting workload into a shared cluster. The security review finds that the namespace permits Pods with host networking, while the vendor asks for cluster-wide read access to inspect configuration. The platform team must select a Pod Security Admission rollout mode and determine whether any API permission is actually required.
:::

## What you need to know

### Pod Security Standards and Admission

Pod Security Standards define three policy levels for Pod specifications. Privileged is intentionally unrestricted. Baseline blocks known privilege escalations while allowing common workload patterns. Restricted applies a more stringent set of controls intended to enforce current Pod hardening best practices. These levels help teams state a consistent policy without writing a custom admission rule for each Pod field.

Pod Security Admission is the built-in admission controller that applies these standards. Namespace labels select a level and an enforcement mode. The `enforce` mode rejects a new Pod that violates the selected policy. The `audit` mode records a violation in the audit context, and `warn` returns a warning to the API client. A namespace may use different levels for the three modes while a team prepares for a stricter transition.

For example, a team may first configure `warn` and `audit` at the intended level while keeping `enforce` at a compatibility level. That exposes workloads that need changes without immediately blocking deployments. After reviewing warnings and fixing manifests, the team can raise enforcement. This is a staged migration, not a way to waive the eventual policy. Existing Pods are not retroactively evicted solely because a namespace label changes; the policy is evaluated on relevant admission requests. Workload controllers may create replacement Pods later, so assess their templates before changing labels.

A policy version label can pin behavior to a Kubernetes minor version. Pinning can prevent a cluster upgrade from silently changing the standards applied to a namespace. Teams should explicitly choose whether to pin or follow the cluster version, and test the selected policy against representative workloads. The cluster must have the admission controller enabled, and its control-plane configuration can vary by distribution or managed service.

### RBAC should follow the actual API workflow

The vendor's request for broad read access needs to be translated into API operations. If the application only reads its own mounted configuration and sends data to an external endpoint, it may need no Kubernetes API permissions. If an operator tool must read one ConfigMap, a namespaced Role can grant that specific verb and resource. Avoid granting access to every object simply because a client library can discover the API.

A Role can grant namespaced permissions. A ClusterRole can grant cluster-scoped permissions or be reused for a namespaced grant. The binding determines where the grant applies. A RoleBinding in one namespace can bind a ClusterRole but still limits the grant to that namespace. A ClusterRoleBinding applies the referenced ClusterRole to subjects cluster-wide. This is a common distinction in administrative tasks: a role's definition and a binding's scope are separate decisions.

RBAC permissions are additive. Kubernetes RBAC has no deny rule that subtracts a grant made by another binding. To understand effective access, inspect all applicable bindings for the identity and its groups. A ServiceAccount subject includes its namespace and name. Human identity and group strings are supplied by the authenticator, so verify their exact form before creating a binding.

Narrow resource names can further reduce exposure for some operations. A `resourceNames` restriction can constrain requests to named objects, but it does not work with every verb or request shape. In particular, list and watch requests must include a matching field selector to be restricted by resource name. Do not copy a rule without checking its compatibility with the actual client request. Test the permission with `kubectl auth can-i` and, where possible, a non-production identity.

### Pod fields and defense in depth

Restricted workloads commonly need an explicit security context. Depending on the policy version, relevant fields can include running as non-root, dropping Linux capabilities, disabling privilege escalation, using an allowed seccomp profile, and constraining volume or host namespace use. The precise requirements are defined by the selected standards version. A workload can fail admission because one required field is missing even when its container image itself is safe.

Security context settings operate at Pod or container scope. Set the field at the correct level, because a container-specific value can override or supplement a Pod-level value according to the API field's semantics. Validate manifests against the target cluster rather than assuming a local schema or a different minor version is identical. A restricted policy is a compatibility contract for workload authors as well as an admission barrier.

Admission policy does not replace operational controls. Namespace resource quotas limit aggregate consumption. Network policies govern selected traffic when the network implementation supports enforcement. Image scanning and signature verification address supply-chain concerns. RBAC controls Kubernetes API requests. Each control should be selected for its own threat and failure mode.

## How it works in practice

The platform team observes the vendor deployment in warning mode at the target profile. The workload requests host networking and runs as root, so those settings are examined with the vendor. The team removes host networking, adjusts the image to support a non-root UID, and checks whether the application makes API requests. It does not. Therefore the application receives no additional RBAC grant.

A namespace configuration can express a staged policy. The level and version values should match the cluster's intended policy and supported minor version.

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: vendor-reports
  labels:
    pod-security.kubernetes.io/enforce: baseline
    pod-security.kubernetes.io/enforce-version: v1.35
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/audit-version: v1.35
    pod-security.kubernetes.io/warn: restricted
    pod-security.kubernetes.io/warn-version: v1.35
```

This configuration enforces Baseline while reporting Restricted violations. The operator reviews warning and audit findings, then plans a separate change to enforce Restricted after application owners remediate them. Pinning `v1.35` is only suitable when that is the policy version the cluster team selected and supports; do not copy it blindly to another cluster.

For an API client that genuinely needs one named ConfigMap, define the narrow permission in the target namespace and bind it only to the client identity. This example permits reading the named object, not listing all Secrets or changing workloads.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: report-config-reader
  namespace: vendor-reports
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["report-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: report-config-reader
  namespace: vendor-reports
subjects:
- kind: ServiceAccount
  name: report-agent
  namespace: vendor-reports
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: report-config-reader
```

The reviewer verifies both the identity and the denied adjacent actions. The following authorization checks answer different questions and help detect an accidental broader grant.

```bash
kubectl auth can-i get configmap/report-settings -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl auth can-i list configmaps -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl auth can-i get secrets -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl get rolebinding -n vendor-reports
kubectl get namespace vendor-reports --show-labels
```

A successful `can-i` check does not prove that the process is secure or that admission will accept its Pod. It only answers an authorization question for the evaluated identity and request. The deployment review separately checks the Pod's security context, namespace labels, image behavior, and network requirements. The release ticket captures the intended policy level, warning findings, and permission test results.

## Comparison

| Choice | Result | Appropriate use |
|---|---|---|
| `enforce` | Rejects violating Pod requests | Apply a policy after workload compatibility is established |
| `audit` | Records policy violations for audit processing | Measure gaps and retain evidence during rollout |
| `warn` | Returns violations to the API client | Give workload authors immediate feedback |
| Role plus RoleBinding | Namespaced permission grant | Permit an application to perform limited work in one namespace |
| ClusterRole plus RoleBinding | Reusable permission definition, still namespace-limited | Apply a common namespaced rule in selected namespaces |
| ClusterRoleBinding | Permission grant across cluster scope | Use only when the subject truly needs cluster-wide authority |

:::warning Common pitfalls
- **Switching directly to Restricted without inventorying workloads.** Observe audit and warning findings, remediate templates, then enforce deliberately.
- **Assuming audit or warn rejects a request.** Only enforcement mode rejects the violating Pod request.
- **Treating a ClusterRole as automatically cluster-wide in every use.** A RoleBinding can scope its grant to one namespace.
- **Using ClusterRoleBinding for a namespaced application need.** Prefer the narrowest binding scope that serves the workflow.
- **Granting API access because a library supports discovery.** Confirm which calls the application actually makes.
- **Copying `resourceNames` rules without testing list or watch behavior.** Name restrictions depend on supported verbs and request selectors.
:::

:::exam-lens Exam focus
- Compare Privileged, Baseline, and Restricted at a high level.
- Identify the effects of namespace `enforce`, `audit`, and `warn` labels.
- Explain how a RoleBinding affects the scope of a referenced ClusterRole.
- Select least-privilege RBAC resources, verbs, subjects, and binding scope.
- Recognize that Pod admission, API authorization, and network enforcement solve different problems.
:::

:::predict A deployment request is rejected with a Pod Security Admission enforcement message for a hostPath mount. The same service account can create Pods in the namespace, and its RoleBinding has no permission to update namespace labels. Which control rejected this request, and what evidence should guide the remediation?
Pod Security Admission rejected the Pod at admission because the namespace enforcement profile disallows the requested field. RBAC allowed the create request to reach admission. Review whether the workload can use an approved volume and the namespace policy before considering any controlled profile change; granting more RBAC does not fix a Pod security violation.
:::

## Summary

- Pod Security Admission applies selected Pod Security Standards at admission time.
- Enforcement rejects violations, while audit records and warn reports them.
- Staged policy rollout reveals compatibility gaps before enforcement changes.
- The binding determines the scope of an RBAC grant, even when it references a ClusterRole.
- Test the intended identity and adjacent denied actions before approving a permission change.
