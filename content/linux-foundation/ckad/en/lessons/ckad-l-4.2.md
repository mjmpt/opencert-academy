---
id: ckad-l-4.2
exam: ckad
exam_version: "CKAD curriculum v1.37; exam environment Kubernetes v1.37"
objective_ids: [ckad-4.2]
lang: en
title: "Tracing an API request through access controls"
summary: "Tracing an API request through access controls. Follow a repeatable workflow grounded in observable Kubernetes state."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/security/controlling-access/
    title: "Controlling Access to the Kubernetes API"
    checked: 2026-12-12
    expect: [human users and Kubernetes service accounts]
  - url: https://kubernetes.io/docs/reference/access-authn-authz/authentication/
    title: "Authenticating (Kubernetes)"
    checked: 2026-12-12
    expect: [All Kubernetes clusters have two categories of users]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A delivery pipeline can list Deployments in `staging` but cannot update one after a new service account was introduced. A teammate proposes binding `cluster-admin` to the pipeline identity to unblock the release. The security reviewer asks for a narrower fix and an explanation of where authentication, authorization, and admission control act. The engineer must identify the request identity and grant only the needed namespace permissions.
:::

## What you need to know

### Authentication identifies the caller

A Kubernetes API request first needs an identity. Authentication establishes who or what is making the request. Human users are commonly represented through an external identity mechanism, while workloads use service accounts. A client presents credentials such as a certificate, bearer token, or an external authenticator’s credential. The API server validates the credential and associates the request with a username and groups.

Authentication does not grant permission to perform an operation. A valid identity can still receive `Forbidden` when authorization denies the verb, resource, namespace, or subresource. A missing or invalid credential commonly produces an authentication failure. Read the exact response and confirm which kubeconfig context and identity the client is using before editing RBAC. A correctly written RoleBinding is irrelevant if the pipeline is presenting credentials for a different service account.

### Authorization decides whether the identity may act

Authorization evaluates the authenticated identity against the requested action and object. Kubernetes supports authorization modes, and RBAC is a common policy mechanism. A Role defines permissions within one namespace. A RoleBinding grants a Role or ClusterRole to subjects in that namespace. A ClusterRole defines reusable permissions, while a ClusterRoleBinding grants those permissions across the cluster. A binding’s subject can be a user, group, or service account.

RBAC permissions are additive. A rule names API groups, resources, verbs, and sometimes resource names. A RoleBinding to a ClusterRole still limits the grant to the RoleBinding’s namespace. A ClusterRoleBinding applies cluster-wide. Avoid wildcard verbs or resources unless the task specifically requires them. Use `kubectl auth can-i` with the intended identity where available to test a specific action. The check is useful evidence, but it does not replace inspecting the binding and namespace.

### Admission evaluates a request after authorization

Admission control intercepts API requests after authentication and authorization, before the object is persisted. Admission controllers can validate, reject, or mutate requests. A request can therefore be authenticated and authorized yet rejected by admission policy. Examples include a policy requiring resource limits or denying a disallowed image registry. Admission is not a substitute for identity or RBAC; it governs whether an otherwise permitted request may be accepted in its current form.

This sequence helps classify failures. An authentication error points to credentials or identity mapping. A `Forbidden` response usually points to authorization, though the exact server response should be read. A policy rejection can include a message describing a validation constraint. Inspect the object and server response rather than responding to every failure by adding permissions.

### Service accounts connect workloads to API identities

A Pod can run as a service account in its namespace. The service account provides an identity for API requests made by processes in the Pod. Set `spec.serviceAccountName` when a workload needs a specific identity. The default service account is not a safe place to accumulate unrelated application permissions. Bind a dedicated service account to only the required verbs and resources.

Modern clusters can provide projected service account tokens to Pods, and token handling is controlled by Kubernetes mechanisms. Do not copy a token into a manifest or assume every Pod needs API access. When the application does not call the Kubernetes API, disable automatic token mounting where appropriate. When it does, verify the service account, binding, namespace, and requested API group together.

## How it works in practice

First identify the pipeline context and service account. In an administrative session, inspect the relevant objects:

```sh
kubectl -n staging get deploy release-runner -o jsonpath='{.spec.template.spec.serviceAccountName}'
kubectl -n staging get role,rolebinding
kubectl get clusterrole,clusterrolebinding
```

Assume the Pod uses `release-bot`, and the pipeline needs to read and update Deployments in `staging`. A namespace Role can express that boundary:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: deployment-releaser
  namespace: staging
rules:
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list", "watch", "patch", "update"]
```

Bind only that Role to the service account:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release-bot-deployments
  namespace: staging
subjects:
  - kind: ServiceAccount
    name: release-bot
    namespace: staging
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: deployment-releaser
```

After applying through the approved change path, test both a needed action and an action that should remain denied:

```sh
kubectl auth can-i patch deployments.apps -n staging --as=system:serviceaccount:staging:release-bot
kubectl auth can-i delete secrets -n staging --as=system:serviceaccount:staging:release-bot
kubectl -n staging describe rolebinding release-bot-deployments
```

Impersonation checks require the operator running them to have impersonation permission. If the patch check succeeds but the real pipeline still fails, verify that it uses the same cluster, namespace, and service account. If the API reports policy rejection after authorization, investigate the admission message and object fields instead of broadening RBAC.

| Stage | Question answered | Common failure clue |
|---|---|---|
| Authentication | Who is making this request? | Invalid or absent credentials |
| Authorization | May this identity perform this action here? | `Forbidden`, denied verb or resource |
| Admission | May this object be accepted in this form? | Policy validation or mutation result |
| Persistence and reconciliation | Was it stored and did controllers act? | Object absent, pending status, or later controller error |

When investigating an access failure, record the API server, context, namespace, verb, resource, and authenticated username before editing a binding. `kubectl auth can-i` asks the authorization layer about a specific request, but the result depends on the identity and context used for that check. A successful check does not prove that a controller or admission policy will accept the object. Conversely, an admission denial does not mean the caller needs more RBAC permissions. Use the server's response message and audit information, when available, to identify the stage that rejected the request. Keep a test for a permitted action and another for an action that must remain denied. This makes a least-privilege change reviewable and catches accidental access expansion.

:::warning Common pitfalls
- **Granting cluster-admin to solve a namespace problem.** Define the smallest required Role and bind it in the target namespace.
- **Editing permissions before checking identity.** Confirm kubeconfig context and service account first.
- **Confusing `Forbidden` with a bad manifest.** Separate authorization denial from admission policy rejection.
- **Using a ClusterRoleBinding by habit.** A RoleBinding can bind a ClusterRole while keeping the grant namespace-scoped.
- **Giving a workload’s default service account broad access.** Use a dedicated identity for a distinct application function.
- **Assuming a successful `can-i` proves the whole workflow.** Confirm the real client identity and any admission or controller behavior.
:::

:::exam-lens Exam focus
- Put authentication, authorization, and admission in the correct request sequence.
- Choose Role and RoleBinding for namespace scope and cluster bindings for cluster scope.
- Identify a Pod’s service account and reason about its API permissions.
- Distinguish an RBAC denial from an admission rejection using the response evidence.
:::

:::predict A request from a workload receives an authorization denial while name resolution succeeds; what should be compared to identify whether the denial is from identity or network reachability?
Inspect the request’s authenticated identity and the applicable authorization policy decision, while treating DNS success as evidence only for name resolution.
:::

## Summary

- Authentication maps credentials to an identity.
- Authorization evaluates the identity’s requested action against policy.
- Admission can validate or mutate a request before persistence.
- RBAC grants are additive, so narrowly scoped rules reduce excess access.
- Verify the client identity and test both allowed and denied actions.
