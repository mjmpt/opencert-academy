---
id: kcsa-l-032
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.7
lang: en
title: Recognize Kubernetes privilege escalation paths
summary: Evaluate how workload settings and powerful API permissions can expand an
  attacker’s authority.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container
  checked: '2026-12-13'
  expect:
  - Set the security context for a Pod
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards
  checked: '2026-12-13'
  expect:
  - Privileged Pods disable most security mechanisms and must be disallowed.
  - Host Namespaces
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices
  checked: '2026-12-13'
  expect:
  - Avoid providing wildcard permissions when possible
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts
  checked: '2026-12-13'
  expect:
  - ServiceAccounts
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
A software company investigates a compromised build worker in a shared Kubernetes cluster. The worker's Pod ran as root, requested a host-mounted directory, and used a service account with permission to create RoleBindings. The incident team must determine which boundaries failed and stop the route from a container foothold to broader cluster authority.
:::

## What you need to know

### Escalation is a change in effective authority

Privilege escalation occurs when a user or process gains authority beyond the rights originally granted. In Kubernetes, an attacker may start with code execution inside a container and then exploit the Pod's Linux privileges, node access, mounted credentials, or Kubernetes API permissions. These are related but distinct control planes. A secure workload should minimize each path rather than relying on one setting.

A container process running as UID 0 is not automatically equivalent to host root when the container is correctly isolated. However, root inside a container can increase the consequences of a runtime or configuration weakness. A privileged container disables many isolation mechanisms and can access host devices and kernel interfaces. Host PID, IPC, or network namespaces also share parts of the node environment. A hostPath mount can expose host files to the Pod. If such a workload is compromised, the attacker may read node data, alter files, inspect other workloads, or reach credentials associated with node services.

Linux capabilities divide traditionally broad root powers into smaller units. Adding a capability such as `SYS_ADMIN` or `NET_ADMIN` expands what a process can do. Drop unnecessary capabilities and add a specific one only when an application requirement is documented. The `allowPrivilegeEscalation` field controls whether a process can gain more privileges than its parent process; it is not a general substitute for non-root execution, capability reduction, or Pod admission policy. Set `allowPrivilegeEscalation: false` for ordinary workloads unless a concrete requirement prevents it.

### Pod security policy and admission

Pod Security Standards define the Privileged, Baseline, and Restricted profiles. The Restricted profile applies stronger controls for common workloads, including constraints on privilege, host namespaces, capabilities, and privilege escalation. Pod Security Admission can enforce a selected standard at namespace scope with labels. Admission helps reject unsafe Pod specifications before they run. It does not repair a running workload, remove an excessive Role, or protect a cluster from every control plane permission.

A namespace configured for enforcement can still have workloads that need exceptions. Treat exemptions as a narrow operational record, not as a reason to run the whole namespace permissively. Use audit or warning modes during a rollout to find incompatible specifications, then move to enforcement after owners correct them. Check the version label used for the policy because a pinned policy version gives predictable behavior when the cluster version changes.

### Kubernetes API routes to greater authority

A service account is an identity for processes that run in Pods. Workloads receive an assigned service account, and token projection or mounting can make credentials available to a container. If the application does not call the Kubernetes API, turn off automatic token mounting for that Pod or service account. If it does call the API, grant only the needed verbs and resources in the relevant namespace.

Some RBAC permissions are especially sensitive. `escalate` allows creation or update of roles with permissions the caller does not already have. `bind` can let a user attach a powerful role to an identity. `impersonate` allows acting as another user or service account. Creating TokenRequests for service accounts can produce tokens for those identities. Permissions over `nodes/proxy`, certificate signing requests, admission webhooks, or Pod creation can also provide routes to execution or expanded access. Review complete permission combinations, because a harmless-looking verb on a sensitive resource can have broader effects than its name suggests.

The API server's authorization decision is based on the authenticated identity and the requested verb, resource, and scope. A RoleBinding in one namespace does not grant the same namespaced rights everywhere, while a ClusterRoleBinding can grant cluster-wide scope. Avoid wildcards. Use separate service accounts for separate workloads so compromise of one application does not automatically inherit another application's API rights.

## How it works in practice

The build worker only needs to read a config object from its own namespace. First determine whether it uses the Kubernetes API. If not, omit a token from its Pod and avoid binding a Role. Then check the Pod template for root execution, privileged mode, host namespaces, hostPath mounts, and added capabilities. A restricted example makes the intent visible:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: build-worker
  namespace: ci
spec:
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: runner
    image: registry.example.invalid/ci/runner:v3
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities:
        drop: ["ALL"]
```

This is a pattern to adapt and validate with the cluster version, runtime, and image. `runAsNonRoot` requires the image to support a non-root identity. A read-only root filesystem may require explicit writable volumes for temporary data. Those volumes should be scoped and mounted only where needed. The Pod Security Standards and Admission policy should enforce constraints consistently, while workload-specific checks verify that the image actually operates under them.

Next inspect the worker's RBAC bindings and test authorization without reading sensitive objects:

```sh
kubectl auth can-i create rolebindings \
  --as=system:serviceaccount:ci:build-worker -n ci
kubectl auth can-i create token \
  --as=system:serviceaccount:ci:build-worker -n ci
kubectl auth can-i get nodes/proxy \
  --as=system:serviceaccount:ci:build-worker
```

A “yes” answer identifies a permission to investigate. It does not mean the user should exercise it. Trace each binding to its subject and role. Remove the unnecessary binding through the reviewed change process. If the workload genuinely needs to read one configuration object, grant only the narrow operation and scope that the application requires. Record why it exists and who owns renewal.

| Escalation route | Example signal | Defensive control |
|---|---|---|
| Container to node | Privileged mode or hostPath access | Enforce Pod security and avoid host mounts |
| Process gains Linux powers | Root identity or added capabilities | Run non-root, drop capabilities, disable escalation |
| Pod to API identity | Unneeded service account token | Disable automount or use a dedicated account |
| Identity to broader RBAC | `bind`, `escalate`, or wildcard grants | Remove sensitive verbs and review bindings |
| Workload to node API | `nodes/proxy` permission | Deny unless a tightly controlled operator requires it |
| Admission control to cluster control | Webhook configuration rights | Restrict configuration updates to trusted operators |

During an incident, preserve relevant audit logs and Pod specifications before changing resources. Contain the compromised workload, revoke or rotate credentials that may have been exposed, and remove excessive bindings. A container restart alone does not remove a malicious RoleBinding or invalidate a copied token. Review other Pods using the same service account and examine node-level evidence when a host boundary may have been crossed.

### Admission checks for new Pods

A namespace review finds a service account allowed to create Pods, and an existing Deployment whose container security context disables privilege escalation. An engineer claims the setting proves that workloads cannot gain additional privileges. A second reviewer notes that the service account can create a different Pod and that admission rules are not shown in the ticket. The actual evidence establishes a constrained setting on one declared container and a separate workload creation permission. It does not establish that all submitted Pods receive the same constraints. The team should review the effective security context and admission coverage for the namespace, then reduce Pod creation rights if the service account does not need them. Keep the approved Deployment unchanged while the review runs.

:::predict Does the existing Deployment’s `allowPrivilegeEscalation: false` setting prove every Pod created by this service account is constrained?
No. The evidence applies to the container in that Deployment. The service account’s Pod creation permission is a separate authority path, and the ticket has no evidence that admission applies the same restriction to other Pods. Inspect effective settings and namespace admission coverage before concluding broader enforcement.
:::

:::warning Common pitfalls
- **Treating a non-root UID as the entire defense.** Also inspect capabilities, host namespaces, mounts, service account access, and admission policy.
- **Assuming Pod Security Admission controls RBAC.** It evaluates Pod specifications. Review API permissions separately.
- **Leaving an API token mounted by default.** Disable token automounting for workloads with no API requirement.
- **Granting `bind` or `escalate` to simplify deployment.** Use a controlled administrator or deployment process instead of giving applications role-construction powers.
- **Using wildcard permissions for future flexibility.** Name exact API groups, resources, and verbs, then review them as APIs evolve.
- **Deleting the compromised Pod and stopping there.** Inspect persistent bindings, credentials, node state, and other workloads sharing its identity.
:::

:::exam-lens Exam focus
- Identify the difference between container privilege and Kubernetes API authorization.
- Recognize privileged mode, host namespace sharing, hostPath, capabilities, and root execution as risk signals.
- Explain what `allowPrivilegeEscalation` contributes and why it does not replace other controls.
- Identify sensitive RBAC verbs and permissions that can enable impersonation, token access, or workload execution.
- Choose layered prevention, least privilege, and incident response actions for an escalation path.
:::

## Summary

- Escalation can cross Linux, container, node, and Kubernetes API boundaries.
- Pod security standards and admission can reject risky workload specifications.
- Service account tokens and RBAC determine what a process can do through the API.
- Permissions such as `bind`, `escalate`, and `impersonate` require close control.
- Least privilege and separate identities reduce the impact of a compromised workload.
- Incident response must address credentials and API objects as well as the Pod.
