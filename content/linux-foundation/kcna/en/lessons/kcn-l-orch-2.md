---
id: kcn-l-orch-2
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-2
lang: en
title: Kubernetes identity and workload security
summary: Separate API identity, RBAC permissions, Pod admission policy, and secret
  protection.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/overview/
  title: Kubernetes Security Overview
  expect:
  - Authentication
  - Authorization
  - Pod Security Standards
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC good practices
  expect:
  - least privilege
  - RoleBindings
  - ServiceAccounts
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
A regional retailer is preparing a new namespace for a payment reconciliation service. The deployment team requests a service account token, broad access to Secrets, and privileged Pods because an image initialization step fails under the current policy. The platform operator must identify which Kubernetes security controls govern each request and propose a narrow, testable change before the release window.
:::

## What you need to know

### Identity, authentication, and authorization

Kubernetes separates proving an identity from deciding what that identity may do. Authentication identifies a human or workload from the credentials presented to the API server. Authorization evaluates a request against configured policy. A successfully authenticated user can still receive a Forbidden response because the applicable policy does not allow the verb on that resource. This distinction helps operators troubleshoot access without granting broad permissions as a first response.

Kubernetes does not define a general-purpose user object in its API. Human identities are commonly supplied by an external identity provider or certificate configuration. Workloads use ServiceAccounts as identities within a cluster. A Pod can use a ServiceAccount to make API requests, but merely assigning an identity does not grant useful permissions. The authorizations come from bindings and roles that apply to that identity.

RBAC uses Roles and ClusterRoles to describe allowed actions, and RoleBindings and ClusterRoleBindings to connect subjects to those permissions. A Role is namespaced. A ClusterRole can describe permissions at cluster scope or permissions reusable through a namespaced RoleBinding. A RoleBinding grants its referenced permissions within the RoleBinding's namespace, including when it refers to a ClusterRole. A ClusterRoleBinding grants its referenced permissions across the cluster. The binding's scope is therefore as important as the role's name.

An RBAC rule commonly names API groups, resources, and verbs. For example, `get`, `list`, and `watch` are read actions, while `create`, `update`, `patch`, and `delete` can change state. Avoid wildcards when a specific resource and verb set is enough. A rule allowing `get` on Pods does not automatically allow reading Secret objects. However, Pod creation can indirectly expose Secrets if a user may create a Pod that mounts them. Review the effective workflow, not only the direct API calls.

### Workload identity and service account tokens

A Pod uses the ServiceAccount named in its Pod specification. If no account is specified, Kubernetes assigns the namespace's `default` ServiceAccount. That default identity is convenient for workloads that do not call the Kubernetes API. It should not be treated as a shared application identity with permissions added for convenience, because unrelated Pods in the namespace may inherit it.

Modern Kubernetes can provide short-lived, projected ServiceAccount tokens to Pods. These tokens are audience-bound and rotated by the kubelet. The Pod's projected token volume is distinct from manually created long-lived Secret-based tokens. Disable automatic token mounting for a workload that does not need API access by setting `automountServiceAccountToken: false` on the ServiceAccount or Pod. If a workload needs API access, give it a dedicated ServiceAccount and narrowly scoped RBAC, then verify the actual requests it makes.

A token is a credential, not an authorization policy. Copying a token into a manifest or ticket creates a credential exposure risk and does not solve a missing RoleBinding. Protect token material, avoid printing it in logs, and use the platform's supported identity integration where possible. If a service account receives no matching permission, its API request should fail even though the token is valid.

### Admission and Pod security

Authentication and authorization happen before admission controls decide whether an API request may be accepted. Admission controllers can validate or mutate objects. Pod Security Admission applies the Pod Security Standards at namespace level using labels for enforcement, auditing, and warning behavior. The standards define Baseline and Restricted profiles in addition to Privileged, which imposes no restrictions. These profiles address Pod security settings such as privilege escalation, host namespaces, capabilities, and volume types.

Enforcement rejects a violating Pod request. Audit records violations, and warn reports them to the API client without rejecting the request. Teams can start with audit and warning labels to discover incompatible workloads, then move a namespace to enforcement after remediation. The labels include a policy level and version, so pinning the version makes policy behavior more predictable across Kubernetes upgrades. Check the cluster version and its supported admission configuration before planning rollout.

Pod Security Admission is not a full network policy, image trust system, or runtime threat detector. It controls admission based on Pod security context and related fields. NetworkPolicy controls selected network flows when the network plugin implements it. Image provenance and vulnerability policy may require a separate admission integration. Security is layered, and each mechanism answers a different question.

### Secrets and namespace boundaries

Kubernetes Secret objects hold values such as passwords, tokens, or keys. Base64 encoding in a manifest is not encryption. Access to Secrets should be restricted through RBAC, and cluster operators should consider encryption at rest for the backing datastore. Avoid placing secret values in command history, issue comments, or rendered diagnostic output. A namespace provides a useful policy scope, but it does not by itself prevent an authorized cluster-level principal from reading objects across namespaces.

Review access paths carefully. A user who can create Pods in a namespace may be able to arrange for a Pod to consume a Secret that the user cannot directly read through the API. A user who can create or modify a RoleBinding may be able to grant additional permissions, depending on the RBAC escalation checks and existing privileges. Grant only the actions needed for the deployment workflow and test them with the intended identity.

## How it works in practice

The operator first separates the rollout into identity and admission questions. The application only calls an external payment endpoint, so it has no reason to call the Kubernetes API. Its Pod can avoid mounting a ServiceAccount token. The team then inspects existing bindings and checks whether the Pod violates the namespace's current Pod Security Admission policy.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: reconciler
  namespace: payments
  automountServiceAccountToken: false
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reconciliation-worker
  namespace: payments
spec:
  replicas: 2
  selector:
    matchLabels:
      app: reconciliation-worker
  template:
    metadata:
      labels:
        app: reconciliation-worker
    spec:
      serviceAccountName: reconciler
       automountServiceAccountToken: false
      containers:
      - name: worker
        image: registry.example.invalid/payments/worker:v4
        securityContext:
          allowPrivilegeEscalation: false
          runAsNonRoot: true
          capabilities:
            drop: ["ALL"]
```

The manifest is illustrative. In production, use the organization's real registry and verify that the image supports a non-root user. The ServiceAccount field is aligned under metadata in valid YAML; operators should run schema validation against the target cluster before applying a change. The Pod-level token setting makes the intent explicit for this workload. If a future feature needs Kubernetes API access, create a separate workload identity and grant the smallest set of permissions rather than reusing a namespace-wide default identity.

Read-only commands help inspect the policy and effective bindings. Use a context that targets the intended cluster and avoid retrieving Secret data during the review.

```bash
kubectl config current-context
kubectl get namespace payments --show-labels
kubectl get serviceaccount reconciler -n payments -o yaml
kubectl get role,rolebinding -n payments
kubectl get clusterrole,clusterrolebinding
kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:reconciler
kubectl auth can-i create pods -n payments --as=system:serviceaccount:payments:reconciler
```

`kubectl auth can-i` checks an authorization question for the supplied identity. It does not test admission policy, runtime behavior, or whether the application can reach an external endpoint. Check audit and warning output for Pod Security Admission findings, inspect the Pod's security context, and use a representative deployment in a controlled environment. Do not solve an initialization problem by setting `privileged: true` without identifying the specific kernel or device operation that requires it.

The team discovers that the worker has no Kubernetes API calls, while the failing init container tries to write to a root-owned path. The correction is to fix the image's writable directory and run with a compatible non-root user. The operator keeps the namespace policy, validates the manifest, observes rollout status, and records the admission result in the change ticket. This avoids turning a packaging defect into permanent cluster privilege.

## Comparison

| Control | Main question answered | Scope or effect | Example review |
|---|---|---|---|
| Authentication | Who is making the API request? | Request identity | Is the caller the expected user or ServiceAccount? |
| RBAC authorization | May this identity perform this API action? | Resource, verb, and binding scope | Can the reconciler list only its required objects? |
| Pod Security Admission | May this Pod specification enter the cluster? | Namespace policy labels and Pod fields | Does the Pod request privileged mode or host namespaces? |
| NetworkPolicy | Which selected network connections are allowed? | Pod traffic, subject to plugin support | Can the worker reach only its required services? |
| Secret protection | Who can retrieve sensitive configuration? | Secret API access and storage protections | Are access, encryption, and exposure paths controlled? |

:::warning Common pitfalls
- **Treating a valid token as permission.** Authentication establishes identity; RBAC determines whether the API action is allowed.
- **Adding permissions to the default ServiceAccount.** Use a dedicated account so unrelated workloads do not inherit application access.
- **Assuming a namespace is a complete security boundary.** Check cluster-scoped bindings, network controls, and indirect access paths.
- **Confusing Pod Security Admission with runtime protection.** Admission evaluates object requests; it does not detect every later behavior.
- **Calling Base64 encoding encryption.** Protect Secret access and configure storage encryption where required.
- **Using privileged mode to bypass an unclear error.** Identify the specific capability or filesystem requirement and grant only what is needed.
:::

:::exam-lens Exam focus
- Distinguish authentication, authorization, and admission control in a request flow.
- Explain how Roles, ClusterRoles, and their bindings differ in scope.
- Recognize why workloads should have dedicated ServiceAccounts and minimal RBAC.
- Identify the purpose of Pod Security Admission profiles and namespace labels.
- Distinguish Secret handling and network controls from RBAC permissions.
:::

```oca-lab
{
  "id": "kcna-orch-2-payment-identity-admission",
  "type": "branch",
  "title": "Separate payment workload identity from admission",
  "start": "token",
  "nodes": {
    "token": {
      "prompt": "The payment process calls only an external endpoint. Its Pod has an automatically mounted token, and the team asks for Secret list access after receiving Forbidden. What is the narrow first correction?",
      "choices": [
        {
          "label": "Bind the default ServiceAccount to a cluster-wide Secret reader role",
          "verdict": "avoid",
          "outcome": "Unrelated Pods may inherit broad access to Secret objects.",
          "explain": "A Forbidden response is not evidence that Secret access is needed for an external payment call."
        },
        {
          "label": "Disable automatic ServiceAccount token mounting for this Pod and verify its external call",
          "verdict": "best",
          "next": "admission",
          "outcome": "The unused API credential is removed while the real application path remains testable.",
          "explain": "The workload has no Kubernetes API requirement. Forbidden reflects authorization, but granting Secret access would add unnecessary privilege."
        }
      ]
    },
    "admission": {
      "prompt": "After token mounting is disabled, startup still fails because the new Pod specification requests privileged mode and namespace enforcement rejects it. What should the release owner do?",
      "choices": [
        {
          "label": "Inspect why initialization requests privilege and use an approved nonprivileged configuration if possible",
          "verdict": "best",
          "outcome": "The team addresses the rejected Pod field while preserving namespace enforcement.",
          "explain": "Admission policy is the blocker now. RBAC changes cannot make a prohibited Pod specification acceptable."
        },
        {
          "label": "Change the RoleBinding to grant the deployment team more verbs",
          "verdict": "avoid",
          "outcome": "The same Pod specification remains rejected by admission.",
          "explain": "Authorization to submit an object and admission validation of that object are separate controls."
        }
      ]
    }
  }
}
```

:::predict A payment Pod receives a valid projected ServiceAccount token, but its API request to list Secrets returns Forbidden. The Pod does not need Kubernetes API access for its payment endpoint, and the namespace has a Pod Security Admission warning for a requested privileged setting. Which immediate security change addresses the actual workload need without confusing authentication, RBAC, and admission?
Set `automountServiceAccountToken: false` for this workload and remove the unnecessary privileged request after checking the image initialization failure separately. The valid token with Forbidden indicates authorization is missing, while the workload has no API use case. Do not grant Secret access to solve an unrelated admission or startup issue.
:::

## Summary

- Authentication identifies a caller, while authorization decides which API actions it may perform.
- A RoleBinding limits a referenced role to its namespace; a ClusterRoleBinding grants cluster-wide scope.
- Workloads that do not call the API should not need an automatically mounted ServiceAccount token.
- Pod Security Admission evaluates Pod specifications during admission using namespace policy.
- Secret encoding is not encryption, and namespace names do not guarantee isolation.
