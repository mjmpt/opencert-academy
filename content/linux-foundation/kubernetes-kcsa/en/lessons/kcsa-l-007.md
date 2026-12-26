---
id: kcsa-l-007
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.1
lang: en
title: Protecting the Kubernetes API server
summary: Trace an API request through authentication, authorization, admission, persistence,
  and audit controls.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API
  checked: '2026-12-13'
  expect:
  - Transport security
- url: https://kubernetes.io/docs/reference/command-line-tools-reference/kube-apiserver/
  title: kube-apiserver command reference
  checked: '2026-12-13'
  expect:
  - The Kubernetes API server validates and configures data for the API objects
  - --authorization-mode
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
A regional hospital runs several Kubernetes clusters for internal services. An audit finds that a shared automation credential can create workloads in every namespace, and the team cannot tell which identity changed a sensitive ConfigMap. The platform lead asks you to explain the API server's request path and recommend controls that restrict access while preserving an investigation trail.
:::

## What you need to know

### The API server as the control plane front door

The API server exposes the Kubernetes API. Administrators and controllers use it to read or change cluster objects. Nodes also communicate with the control plane through authenticated API interactions. In a typical cluster, clients do not write directly to etcd. The API server validates requests, applies configured access controls, and coordinates persistence. That makes it a critical trust boundary. A protected API server does not make every workload safe, but a compromised or overexposed server can affect the whole cluster.

Treat the request path as several decisions rather than one permission check. A client first establishes a connection to the API endpoint. The server processes credentials to identify the caller. Authorization decides whether that identity can perform the requested verb on the requested resource. Admission runs for applicable operations and can validate or mutate an object. The server then validates the object and persists accepted changes. Audit policy can record request metadata and, depending on configuration, request or response content. These stages solve different problems. A valid RBAC rule does not bypass admission policy.

### Authentication identifies, it does not grant access

Kubernetes can accept client credentials through configured authentication mechanisms. Common deployment patterns include client certificates, bearer tokens, and integration with an external identity provider. The API server maps accepted credentials to a username and groups. Kubernetes does not generally maintain a separate end-user password database as part of the core API.

Use distinct identities for people and automation. A shared credential destroys useful attribution and makes revocation disruptive. Limit how credentials are distributed, rotate them through the organization's supported identity process, and avoid placing long-lived credentials in source control or container images. Authentication proves which principal is making a request according to the configured mechanism. It does not determine the principal's permitted actions.

### Authorization evaluates the requested action

After identity comes authorization. The request includes an operation such as `get`, `list`, `create`, `update`, `patch`, or `delete`, as well as a resource and sometimes a namespace or subresource. Role-based access control (RBAC) is commonly used to express these permissions. A `Role` applies within one namespace, while a `ClusterRole` can describe cluster-scoped permissions or reusable rules. Bindings associate a role with users, groups, or service accounts.

Review effective access, not only the name of a role. A rule granting `create` on `pods` can permit a user to launch a workload, which may have access to mounted data or network services. Wildcards in API groups, resources, or verbs broaden permissions. A `ClusterRoleBinding` grants its role to subjects across the cluster, while a namespaced `RoleBinding` limits where its permissions apply. For the hospital's automation, identify which namespace and object types it needs, then remove broad cluster-wide grants. Keep the ability to inspect access separate from permission to change resources where practical.

### Admission and audit add distinct safeguards

Admission controllers run after authorization for operations that create, update, or delete objects. They can reject an object that violates policy or modify it before persistence. Examples include enforcing Pod Security Standards or validating required labels. Admission is useful for constraints that should apply consistently even when an authorized user submits a manifest. It is not a replacement for authentication or RBAC. A rejected request may be properly authenticated and authorized but still fail policy validation.

Auditing records activity at the API boundary. An audit policy selects which events to record and at what level. Metadata-level records can identify the user, verb, resource, and request outcome without storing full object bodies. Higher audit levels can include request or response bodies and therefore require careful treatment of secrets and personal data. Audit events are only useful if they are retained, protected from tampering, and available to responders. A logging rule that writes sensitive payloads into a widely readable location can create a second data exposure.

| Control | Main question answered | Example failure it addresses |
|---|---|---|
| Authentication | Which principal made this request? | An unknown or expired credential cannot establish an accepted identity |
| Authorization | May this principal perform this action here? | A workload identity cannot delete resources outside its role |
| Admission | Does the proposed object meet enforced policy? | An allowed user cannot submit a privileged Pod that policy rejects |
| Audit | What request was made and what happened? | Responders can investigate who changed a resource and when |

### Secure the endpoint and its dependencies

Protect network reachability to the API endpoint. Use the platform's supported private endpoint or firewall design where available, and restrict administrative access to approved networks and identity-aware access paths. Encryption in transit protects connections from passive observation and tampering, but it does not replace credential validation. Verify certificates and endpoint names through the cluster's supported client configuration. Do not copy an insecure bootstrap kubeconfig into routine administrative use.

## How it works in practice

The hospital receives a ticket to limit a deployment pipeline to updating Deployments in the `records-staging` namespace. First determine the pipeline's actual identity and groups using the identity provider and cluster's approved access review process. Then inspect the binding and referenced role. Do not infer identity from the pipeline name or from a successful `kubectl` command on an engineer's workstation.

For example, the intended namespace-scoped permission can be represented as follows. The service account belongs to the pipeline namespace, and the role only allows operations on Deployments. The example deliberately omits Pod creation, Secret reads, and wildcard resources.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: deployment-releaser
  namespace: records-staging
rules:
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list", "watch", "patch", "update"]
```

Create a separate `RoleBinding` in `records-staging` that refers to this Role and the intended service account. Review the binding subject carefully. A Role alone grants no principal access. A role binding to a broad group can quietly restore the access the change was meant to remove. Ask the platform owner to test the pipeline's required operation in a nonproduction namespace, then confirm that a prohibited action is denied. A test that checks only success is incomplete.

Next review admission policy. If the cluster uses Pod Security Admission, ensure the namespace labels reflect the organization's intended policy and enforcement mode. Also confirm that any custom validating admission policies or webhooks are healthy. A webhook timeout or policy mismatch can block valid deployments, so coordinate policy changes with application owners and monitor API errors after rollout. Admission should enforce a documented baseline. Avoid relying on an undocumented exception list maintained outside change control.

Finally, check audit coverage for the sensitive ConfigMap. Verify the policy records the relevant resource and write verbs, confirm the destination is protected, and ensure the retention period meets the hospital's incident response requirements. Use metadata-level auditing unless responders require object bodies and the privacy owner approves that exposure. Run a harmless change in a test namespace, then locate the corresponding event and confirm identity, namespace, resource, verb, and outcome are visible. Keep test data free of real patient information.

:::predict API server case: A client receives 403 from the API endpoint. Its certificate is accepted, and audit evidence records the intended user, but the request is outside that user’s role. Should the team change endpoint exposure or authentication?

No. The evidence indicates successful authentication followed by an authorization denial. Keep endpoint exposure and authentication unchanged. Review the specific request, subject, namespace, and applicable Role or ClusterRole bindings, then grant only the needed permission if the work is approved. Verify both the intended request and a neighboring out-of-scope request. A network change cannot correct a 403 after the API server has identified the caller, and broadening a role would exceed the evidence.
:::

:::warning Common pitfalls
- **Treating a valid credential as permission.** Authentication establishes identity. Inspect the authorization rule for the requested verb and resource.
- **Granting `cluster-admin` to avoid pipeline errors.** Find the specific denied request and grant only the needed namespace and resource access.
- **Using a ClusterRoleBinding by habit.** Confirm whether access must cross namespaces. Prefer a RoleBinding when the intended scope is one namespace.
- **Assuming admission replaces RBAC.** Admission evaluates objects after authorization. Both stages need a clear policy purpose.
- **Logging every request body without review.** Request bodies may carry secrets or personal data. Choose audit levels with privacy and retention owners.
- **Assuming managed control planes remove customer duties.** Confirm who manages the API endpoint, identity, authorization, audit export, and policy configuration.
:::

:::exam-lens Exam focus
- Trace API requests through identity, authorization, admission, validation, and persistence.
- Distinguish the question each security control answers.
- Compare namespaced RoleBindings with cluster-wide bindings when limiting access.
- Explain why API audit events need protected retention and suitable detail levels.
- Identify API endpoint and credential exposure as control-plane risks.
:::

## Summary

- The API server is the control plane interface used by clients and cluster components.
- Authentication identifies the caller, while authorization evaluates the requested operation.
- Admission can enforce object policy but does not replace identity or permission checks.
- Audit policy supports investigation and must account for sensitive request data.
- Narrow identities, scoped RBAC, controlled reachability, and verified audit delivery reduce API server risk.
