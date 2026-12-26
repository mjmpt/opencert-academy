---
id: cnpa-l-012
exam: cnpa
objective_ids:
- cnpa-2.4
lang: en
title: Kubernetes security controls for workloads and operators
summary: Apply layered Pod security and least privilege controls to a shared cluster.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Pod Security Standards define three different policies
  - Baseline
  - Restricted
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Assign permissions at the namespace level where possible
  - Avoid providing wildcard permissions when possible
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A healthcare software group is moving internal services into a multi-tenant Kubernetes cluster. A security review finds broad service account permissions, containers requesting host access, and inconsistent namespace defaults. The platform operator must reduce workload privilege without interrupting an approved node-monitoring agent.
:::

## What you need to know

### Pod Security Standards

Kubernetes defines three cumulative Pod Security Standards profiles. Privileged is intentionally unrestricted and suits trusted system-level workloads requiring broad host access. Baseline prevents known privilege escalations while permitting a minimally specified Pod configuration. Restricted applies stronger hardening expectations. These are policy profiles, not substitutes for application threat modeling. A workload that needs an exception should have a reason and a narrow boundary.

Pod Security Admission enforces these standards through namespace labels. A namespace can use separate settings for enforcement and for warning or audit feedback. This supports migration: observe existing workloads, correct manifests, and then enforce. A namespace-wide setting is easy to understand, but it also means all workloads there share the selected posture. Separate teams with different trust or operational needs may require separate namespaces and access controls.

### Identity and authorization

Kubernetes RBAC grants permissions to users, groups, or service accounts. A Role grants access within a namespace, and a RoleBinding associates subjects with roles in that namespace. Cluster-scoped permissions use cluster-level objects. Assign permissions at namespace scope when possible and avoid wildcards. Wildcards may also grant access to resource types introduced later, which makes the permission's future scope difficult to predict.

A Pod's service account is an identity for its API interactions. Applications that do not call the Kubernetes API should not receive unnecessary credentials or permissions. A RoleBinding to a tightly scoped Role is easier to review than a ClusterRoleBinding that covers every namespace. Workload security also depends on the container security context, image provenance, network policy, secret handling, and node configuration. No single control creates a secure workload.

| Control | Primary question | Example |
|---|---|---|
| Pod Security Admission | What Pod configurations are allowed here? | Enforce a namespace profile |
| RBAC | Which API actions can this identity perform? | Read ConfigMaps in one namespace |
| NetworkPolicy | Which traffic paths are permitted? | Restrict ingress to selected workloads |
| Security context | Which runtime privileges does a container request? | Avoid privileged execution |

## How it works in practice

The operator first inventories namespaces, service accounts, bindings, and Pod specifications. They identify workloads with host networking, host path mounts, privileged mode, or capabilities beyond the workload's needs, then confirm the owning team and whether each setting is essential. The node-monitoring agent has a concrete infrastructure need; a business API does not inherit that exception merely because both currently share a namespace.

The team divides workloads by ownership and trust boundary. It applies a less restrictive profile while reporting violations, then fixes the product templates. The exception agent is isolated and access to its namespace is limited. The platform team tests both a representative compliant Pod and a deliberately noncompliant Pod. It checks the admission response and the namespace labels before escalating the profile. A rejected deployment should identify the violated control so developers can fix the manifest rather than guess.

For API access, the team lists permissions required by each controller. A deployment reconciler may need to update Deployments in its namespace, while an application process may need no Kubernetes API access. The team creates namespace-scoped grants where feasible and removes wildcard verbs and resources. It checks both the Role and its bindings: a narrow Role bound broadly can still create broad access, while an unused Role grants no access by itself.

During review, the operator traces an identity path from Pod to service account, binding, role, and resource. It also examines human operator access separately. Namespace isolation does not protect against a principal with broad cluster permissions. After the change, the team observes rollout status, admission warnings, and application health. It preserves a rollback path and verifies that reverting a policy change does not also restore obsolete broad permissions.


### Worked case: a workload passes admission but exceeds its authority

A team reports that a newly deployed worker can list Secret objects in its namespace. The Pod passes the organization’s admission checks and runs with a non-root security context. The deployment owner points to both facts as evidence that the worker is safe. The audit record, however, shows a successful API request made with the Pod’s service account. A developer proposes removing the service account from the Pod, while the platform operator proposes blocking all Pods that mount projected tokens.

Admission policy and runtime identity answer separate questions. Admission can enforce properties of the object at creation time. A security context can reduce process privilege. Neither proves that an identity has only the required Kubernetes API permissions. The audit record identifies the service account and the `list` action. The team inspects its RoleBindings and discovers that a broad role was attached for a different controller task. The worker does not need to list Secrets to process its queue.

The service owner documents the actual API calls required by the worker. The administrator removes the unrelated binding, then verifies that the worker’s required requests still work and the Secret listing is denied. They also check whether another workload shares the same service account before changing it, since narrowing shared identity can affect other consumers. Removing a token would be appropriate only if the workload needs no Kubernetes API identity and the platform’s configuration supports that design. Blocking every projected token would hide the underlying overbroad authorization and may disrupt legitimate controllers. The resolution uses evidence from the audit trail, the effective binding, and a post-change request. Passing an admission rule remains useful, but it is one layer in a layered review of workload configuration and authority.

:::predict What should be changed first when the audit trail identifies an unnecessary Secret list by a service account?

Review and remove the specific overbroad RoleBinding after checking its consumers, then verify required calls and confirm the list is denied. Admission success does not establish least privilege.
:::

:::warning Common pitfalls
- Selecting Privileged for ordinary workloads to avoid fixing manifests. Use the least permissive compatible profile.
- Assuming a namespace label changes RBAC. Admission and authorization are distinct controls.
- Granting `*` for convenience. Enumerate required resources and verbs.
- Giving every Pod a powerful service account. Separate runtime identities by responsibility.
- Treating a Role as safe without reviewing its bindings. Effective access depends on both.
- Moving an exception workload without rechecking its admission and API access requirements.
:::

:::exam-lens Exam focus
- Compare Privileged, Baseline, and Restricted profiles.
- Explain namespace-level enforcement and staged migration.
- Identify the difference between Pod configuration policy and RBAC authorization.
- Apply least privilege to service accounts and bindings.
:::

## Summary

- Pod Security Standards provide progressively restrictive profiles.
- Admission policy governs Pod configuration; RBAC governs API permissions.
- Namespace boundaries help scope both policy and authorization.
- Prefer explicit, minimal permissions over wildcards.
- Validate exceptions and application health after policy changes.

### Pod configuration as a set of layers

A secure workload starts with a clear boundary between what the application needs and what the node can do. A container that only serves HTTP usually does not need host networking, host process visibility, privileged mode, or writable access to host paths. Each such setting increases the impact of a compromised process. Review the rendered Pod specification because Helm charts, operators, and admission mutation can change the object from the source manifest. The live object is the evidence of what the scheduler and runtime receive.

Security context settings express runtime constraints for a Pod or individual container. Teams should understand which fields are inherited and which are set at container level, then test the effective configuration. Dropping unnecessary Linux capabilities reduces kernel operations a process can request. A read-only root filesystem can limit changes to the image filesystem, but the application may still need a specifically mounted writable directory. These controls must be tested with actual startup and health checks; otherwise a hardening change can produce a restart loop that looks like an application defect.

Images are another part of the trust boundary. Prefer a reviewed image source and a versioned reference that can be traced to a build. A mutable tag can point to different content over time, complicating rollback and incident analysis. Admission policy can enforce organizational rules on references, while the pipeline can verify provenance before publishing. The cluster policy and build controls complement each other: admission sees the request, while the pipeline can use build metadata unavailable in the Pod object.

### Network and secret boundaries

NetworkPolicy provides controls for allowed Pod traffic when the cluster networking implementation supports it. A policy is not a universal firewall, and its actual effect depends on network plugin behavior and the selected Pod and namespace labels. Start by documenting required flows, then test both permitted and denied paths. A policy that selects the wrong labels may leave workloads unrestricted or cut off required DNS and service traffic. Validate connectivity from representative Pods after applying changes.

Kubernetes Secrets need access control and operational care. Limit which identities can read them, avoid exposing secret values in command output or application logs, and rotate credentials when exposure is suspected. RBAC controls API access to Secret objects, but applications may receive secret data through mounted volumes or environment variables. Review both the authorization path and the workload configuration. A Pod that does not need cluster API credentials should not receive a token simply because it uses a service account.

### Review effective permissions

To understand a workload's API authority, trace its service account to RoleBindings and ClusterRoleBindings, then inspect the referenced Roles and ClusterRoles. Consider verbs, API groups, resources, resource names, and namespace scope together. A Role is restricted to its namespace, while a ClusterRole can describe cluster-wide or reusable permissions. Binding a ClusterRole through a RoleBinding grants its permissions within the binding namespace; a ClusterRoleBinding applies the grant across the cluster. This is why reading a role definition without its binding can misstate effective access.

Human access requires a separate review. A developer who can create Pods in a namespace may be able to run a Pod as a service account available there, depending on cluster controls. Namespace write access therefore affects the practical security of identities and secrets in that namespace. Define clear ownership, constrain who may create or update sensitive resources, and treat broad cluster administrator access as a separate risk requiring explicit operational controls.

| Review layer | Evidence to inspect | Question to answer |
|---|---|---|
| Admission | Namespace labels and policy results | Does this Pod configuration meet the selected profile? |
| Runtime | Pod and container security context | What host or process privileges are requested? |
| Authorization | Service account, roles, and bindings | Which Kubernetes API actions can the workload take? |
| Network | NetworkPolicy selectors and observed flows | Which traffic paths are intended and tested? |
| Supply chain | Image reference and build record | Can the deployed artifact be traced and reviewed? |
