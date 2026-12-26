---
id: cks-l-015
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.3
lang: en
title: Trace authentication for Kubernetes API requests
summary: Follow a request through transport, identity verification, authorization, and admission.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API
  checked: '2026-12-13'
  expect:
  - Transport security
  - Authentication
  - Admission control
- url: https://kubernetes.io/docs/reference/access-authn-authz/authentication/
  title: Authenticating
  checked: '2026-12-13'
  expect:
  - authentication
  - client certificates
  - bearer tokens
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
A healthcare platform team receives reports that an engineer can reach the API server but receives inconsistent failures when deploying a release. One request returns `Unauthorized`; another returns `Forbidden`. The on-call administrator must distinguish a broken identity path from a missing permission before changing access. The team also needs a repeatable way to verify which kubeconfig context a deployment job actually uses.
:::

## What you need to know

### The request passes through separate security decisions

Kubernetes API access is a sequence, not one permission check. A client first establishes a transport connection. The API server presents a TLS certificate so the client can verify the server endpoint. Depending on cluster configuration, the client can also present a client certificate during TLS. A kubeconfig can hold the server address, certificate authority data, context, and user authentication configuration. Trusting the server certificate protects the client from accepting an unexpected API endpoint. It does not grant permission to change objects.

After transport, an authenticator evaluates the request and identifies a username, often with groups. Kubernetes does not store ordinary human users as `User` API objects. The identity string and group memberships are produced by configured authentication mechanisms. Examples include client certificates, bearer tokens, and external authentication integrations. Different clusters can map the same credential differently, so administrators must inspect the cluster's configured identity source rather than assume that a local account name is authoritative.

An unauthenticated request is normally rejected with HTTP 401. A successfully authenticated identity then reaches authorization. Authorization evaluates who is making the request, what action is requested, and which resource or endpoint is involved. If the identity is known but the policy does not allow the action, the API normally returns HTTP 403. This difference is diagnostically useful: a 401 points toward credential, issuer, expiration, or authenticator configuration; a 403 points toward an authorization policy or request scope. Neither response alone proves the complete cause, so correlate it with the API response and server-side records.

### Authorization is distinct from admission

An allowed request may still be rejected later. Admission controllers can inspect or modify an object being created or changed. For example, an authenticated developer may be allowed to create Pods, yet a policy can reject a Pod that violates the namespace's security requirements. Authorization decides whether the requester may perform an action on a resource. Admission evaluates the proposed object and cluster policy. A 403 can arise at different stages, so inspect the returned message and relevant audit details before editing RBAC.

This separation prevents a common operational mistake: adding broader permissions to solve a policy rejection. If the caller is already authorized and admission rejects an unsafe object, expanding the caller's role does not solve the actual problem. Conversely, an admission policy does not compensate for an identity that can access the API with excessive permissions.

### Kubeconfig selects connection and identity inputs

A kubeconfig organizes cluster, user, and context entries. A context associates a cluster with a user and can include a default namespace. The active context determines the selection used by ordinary `kubectl` commands, unless a command-line option or environment setting overrides it. The default configuration path is `$HOME/.kube/config`; `KUBECONFIG` or `--kubeconfig` can select other files. Merged configurations can make the active selection less obvious, particularly on build agents with inherited environment variables.

Treat kubeconfig as sensitive. It can contain credentials directly or invoke an external credential plugin. Only accept files from trusted sources, because a specially crafted configuration can cause code execution or expose local files when used. Avoid printing full configuration into tickets or CI logs. Instead, record the selected context and cluster identity using approved commands, redact credentials, and verify that the endpoint belongs to the intended environment.

## How it works in practice

A deployment engineer reports a 403 while applying a release. Begin by establishing the client-side selection without exposing credential material:

```sh
kubectl config current-context
kubectl config get-contexts
kubectl config view --minify
kubectl cluster-info
```

`config view --minify` limits output to the active context, but authentication data can still be sensitive depending on the configuration. Review it locally and redact before sharing. Confirm the job's `KUBECONFIG` variable, the command's `--context` or `--kubeconfig` flags, and the namespace. A shell profile or CI wrapper can select a different configuration than the interactive terminal.

Next, reproduce the precise read-only request under the same identity and scope. For example, compare access to read a deployment in the release namespace with the operation that failed. Do not infer identity from the kubeconfig's friendly user entry name. The API server authenticates the credential and assigns the resulting username and groups. Consult the cluster's identity integration and audit records to establish that result. A connection error or certificate validation failure occurs before authorization; changing RoleBindings cannot repair a wrong CA bundle or server address.

Then separate identity from permission. A failure reported as unauthorized calls for inspection of credential validity and authentication configuration. If identity succeeds, test whether the same identity can perform the required verb on the exact API resource and namespace. Use a least-privilege review of the binding rather than granting an administrator role as a diagnostic shortcut. When a request is rejected after authorization, investigate admission policy and the submitted object fields.

| Observation | Likely stage to inspect | Useful evidence |
|---|---|---|
| TLS name or CA validation error | Transport trust | Server address, CA bundle, certificate identity |
| HTTP 401 or unauthenticated identity | Authentication | Credential source, expiry, issuer, authenticator configuration |
| HTTP 403 for a known identity | Authorization or admission | Requested verb, resource, namespace, response detail, audit record |
| Object rejected with policy message | Admission | Submitted object and matching admission policy |
| Works interactively but fails in CI | Client selection or credential environment | Context, environment, flags, plugin and service identity |

Close the incident by documenting the selected context, identity source, exact request, failing stage, and narrow correction. Re-run a read-only check, then verify the intended change through the team's normal approval. This creates a trail showing that the fix addressed the failed stage rather than masking it with broader access.

:::warning Common pitfalls
- **Treating a trusted TLS connection as authorization.** TLS protects the connection and verifies the endpoint. Continue through authentication and authorization checks.
- **Reading 401 and 403 as interchangeable.** Use the response class to choose an investigation path, then confirm with the request detail and audit evidence.
- **Changing RBAC before confirming identity.** Establish the authenticated username and groups first. A binding to a different name cannot help the caller.
- **Assuming the interactive context matches CI.** Inspect the job's environment, explicit flags, and merged configuration at execution time.
- **Sharing raw kubeconfig output.** Review locally and redact tokens, certificates, and plugin arguments before attaching evidence.
- **Expanding roles to fix admission rejection.** Inspect the policy decision and object fields when authorization has already succeeded.
:::

:::exam-lens Exam focus
- Put transport security, authentication, authorization, and admission in the correct request order.
- Distinguish an unknown or unauthenticated caller from an authenticated caller lacking access.
- Explain what context selection in kubeconfig controls and what it does not prove.
- Choose evidence that identifies the failing security stage before proposing a change.
- Avoid using permission expansion to bypass an object policy rejection.
:::

:::predict An API request is allowed after a RoleBinding review finds no matching grant. The API server is configured with another authorizer after RBAC. What should the audit establish before changing the Role?
Trace the request through the configured authorization chain and identify which authorizer returned allow. RBAC is additive within its grants, but another configured authorizer may decide the request. Confirm identity, request attributes, and authorizer configuration before editing a Role that did not cause the observed decision.
:::

## Summary

- API access has distinct transport, authentication, authorization, and admission stages.
- TLS verifies a protected connection; it does not grant Kubernetes permissions.
- Authentication supplies identity information used by later access decisions.
- Authorization evaluates the identity, action, and target resource or endpoint.
- Admission can still reject an object after the request is authorized.
- Kubeconfig selection must be checked in the same execution environment as the failing command.
