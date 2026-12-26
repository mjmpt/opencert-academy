---
id: lpidev-l-034
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-704.1
lang: en
title: Isolate and harden cloud native workloads
summary: Apply Pod Security Admission and network policy with clear expectations about what each control enforces.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Pod security restrictions are applied at the namespace level when pods are created
  - Pod Security Admission
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Containers must be required to run as non-root users
  - Containers must drop ALL capabilities
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Creating a NetworkPolicy resource without a controller that implements it will have no effect
  - the effects of those egress lists combine additively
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
A software company deploys customer-facing APIs and an internal report worker to the same Kubernetes platform. A review finds that the API container runs as root, can escalate privileges, and has unrestricted outbound traffic. The cluster team needs a safer namespace baseline while preserving the report worker’s approved database connection.
:::

## What you need to know

### Admission checks and Pod Security Standards

A Kubernetes admission controller evaluates API requests after authentication and authorization but before an object is persisted. Pod Security Admission (PSA) is a built-in controller that enforces the Pod Security Standards at namespace scope when Pods are created. The standards define three levels: `privileged`, `baseline`, and `restricted`. Privileged is intentionally permissive. Baseline blocks known privilege escalations while retaining broad compatibility. Restricted applies stronger hardening and can require workload changes.

PSA supports three modes. `enforce` rejects a Pod that violates the selected level. `audit` allows the request but records an audit annotation. `warn` allows it and returns a user-facing warning. A namespace can use several modes at the same time. This allows an operator to first discover violations using audit and warnings, then move to enforcement after application owners have corrected manifests. Labels can pin the policy to a Kubernetes minor version, so a cluster upgrade does not silently change which policy revision is applied.

Restricted workloads commonly need security context changes. Examples include running as a non-root user, disallowing privilege escalation, dropping Linux capabilities, and selecting a seccomp profile. Exact standard requirements depend on the Pod OS and the standard version. Validate the applicable version in the official standards before imposing a fleet-wide policy. A Pod that does not meet the namespace’s enforced level is rejected at creation, which can prevent a deployment rollout if its Pod template is incompatible.

### Network policy as a separate boundary

A NetworkPolicy controls selected Pod traffic at IP and port level, subject to the network plugin implementing enforcement. Creating the Kubernetes object alone does not ensure traffic is filtered. Check the cluster’s Container Network Interface (CNI) provider and test policy behavior in a safe namespace. Without a supporting implementation, a manifest may be accepted while traffic remains unaffected.

Ingress and egress isolation are independent. A Pod is non-isolated for a direction until a policy selects it for that direction. Once isolated, allowed connections are the union of rules in policies that apply to that Pod and direction. Policies are additive. A second policy does not override an earlier allow rule with a deny. For a Pod-to-Pod connection to succeed, source egress and destination ingress controls both need to permit it when both sides are isolated.

Kubernetes NetworkPolicy is not a general application firewall. It is designed for layer 3 and layer 4 traffic. It does not provide TLS inspection, service-name matching, or network event logging through the core API. It also cannot block loopback traffic or traffic from a Pod’s resident node. Use an ingress controller, service mesh, host firewall, or another suitable mechanism when the requirement is outside the API’s scope.

### Defense in depth and threat response

Hardening controls address different stages of an attack. Admission policy can prevent risky Pod specifications from being created. Runtime security settings reduce the kernel privileges available to a process. RBAC limits API actions. Network policy limits reachable peers and ports. Image provenance and vulnerability management address what code is deployed. Secret controls limit credential exposure. No single control makes an untrusted workload safe by itself.

A common threat path starts with vulnerable application code and gains execution inside a container. A privileged process, host path, broad API token, or permissive egress can help an attacker move. Map the likely foothold to each control. Verify dependencies such as CNI support and admission mode instead of assuming a YAML object enforces itself.

| Mechanism | Main decision it enforces | Operational dependency or limit |
|---|---|---|
| Pod Security Admission | Whether a Pod meets a namespace security level | Namespace labels and compatible Pod specifications |
| Security context | Process identity and selected container privileges | Runtime and operating system support |
| NetworkPolicy | Selected Pod ingress and egress at layer 3 or 4 | CNI plugin must implement policy enforcement |
| RBAC | Which API requests an identity may make | Correct role bindings and identity selection |
| Ingress or service mesh policy | Application-layer routing and selected TLS controls | Separate controller or data plane configuration |

## How it works in practice

The platform team starts by labeling a test namespace with `warn` and `audit` at the Restricted level. This reveals incompatible Pods without immediately rejecting them. The team reviews warnings with service owners and updates Pod templates to run as non-root, disallow privilege escalation, drop unnecessary capabilities, and set an approved seccomp profile. After testing every workload and confirming the policy version, the team adds `enforce` for Restricted.

```sh
kubectl label --overwrite namespace checkout \
  pod-security.kubernetes.io/warn=restricted \
  pod-security.kubernetes.io/audit=restricted \
  pod-security.kubernetes.io/enforce=restricted
```

The command changes namespace labels. It does not rewrite existing Pods or guarantee that every external policy is configured. Review the warnings and audit records, then test a replacement rollout. For a production change, use a staged namespace or canary Deployment first. Keep a documented rollback path that removes or adjusts the enforcement label if a critical workload cannot start, while tracking the exception and expiry date.

The team then isolates the report worker’s egress. It first confirms that the CNI supports NetworkPolicy. The policy below selects Pods labeled `app: report-worker`, allows DNS to Pods labeled `k8s-app: kube-dns` in `kube-system`, and allows database traffic to Pods labeled `role: database` on TCP port 5432. The labels and destination are examples that must match the actual cluster. Cluster DNS labels and topology vary, so validate them before rollout.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: report-worker-egress
  namespace: reports
spec:
  podSelector:
    matchLabels:
      app: report-worker
  policyTypes:
  - Egress
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: kube-system
      podSelector:
        matchLabels:
          k8s-app: kube-dns
    ports:
    - protocol: UDP
      port: 53
    - protocol: TCP
      port: 53
  - to:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: data
      podSelector:
        matchLabels:
          role: database
    ports:
    - protocol: TCP
      port: 5432
```

The selector structure matters. A `namespaceSelector` and a `podSelector` in the same peer entry identify Pods matching both selectors. Separate entries have different matching behavior. Test DNS resolution and the database connection from a temporary Pod with the same labels and namespace. Also test that a connection to an unapproved destination fails. If the application calls an external service by DNS name, ordinary NetworkPolicy cannot match the service name; use appropriate egress architecture such as a controlled proxy or supported network extension.

Stage changes by inspecting namespace labels and policies, verifying the CNI, applying the policy to a canary, and testing allowed and denied paths. Observe errors before expanding the selector. Since policies combine additively, inventory all rules matching the Pods. A broad allow elsewhere can preserve access. Evaluate ingress and egress along the full connection path.

During an incident, isolate a compromised workload with a targeted policy or remove its credentials and identity bindings, while preserving service dependencies needed for investigation. NetworkPolicy changes are not a substitute for stopping a malicious process or revoking a leaked external credential. Record the Pod labels, namespace, policy objects, and enforcement provider. That evidence helps determine whether the control was active at the time of the event.

### Diagnostic follow-up

After Restricted enforcement is enabled, the checkout API's replacement Pod is rejected, while the report worker continues to run. Review the admission warning or rejection and the Pod template for the specific incompatible field, such as root execution or privilege escalation. Do not remove all namespace protections as the first remedy. Confirm whether the workload can meet the baseline through a reviewed security-context change, test a canary, and preserve the report worker's database path while validating NetworkPolicy. Also inspect every policy selecting the worker because additive rules can leave an unintended path open. Record the exact exception and expiry if a temporary deviation is approved. A running old Pod does not prove that a new Pod template will pass admission.

:::predict The checkout replacement Pod is rejected after Restricted enforcement, while an older Pod remains Running. What evidence and test should guide remediation?
Read the admission rejection and inspect the new Pod template for the incompatible field. Test a reviewed security-context correction in a canary and verify replacement admission. The existing Pod predates the request and does not prove the new template complies.
:::

:::warning Common pitfalls
- **Turning on enforcement before checking existing Pod templates.** Start with warnings and audit evidence, fix manifests, and then enforce in stages.
- **Assuming a policy object means traffic is filtered.** Confirm the CNI implements NetworkPolicy and test actual packet paths.
- **Expecting a later policy to override an earlier allow.** Applicable rules combine additively, so review every matching policy.
- **Confusing ingress with egress.** They are isolated independently and must both permit a connection when both apply.
- **Using NetworkPolicy for TLS or DNS-name filtering.** Use a control designed for application-layer identity or proxy behavior.
- **Applying Restricted settings without checking OS and version details.** Confirm the Pod OS and pin policy versions where stable behavior matters.
:::

:::exam-lens Exam focus
- Explain the purpose of `privileged`, `baseline`, and `restricted` Pod Security levels.
- Distinguish `enforce`, `audit`, and `warn` behavior.
- Identify the CNI enforcement dependency for NetworkPolicy.
- Reason about additive rules and the separate ingress and egress directions.
- Match a threat to the appropriate identity, admission, runtime, or network control.
:::

## Summary

- Pod Security Admission applies namespace-level Pod policy when Pods are created.
- Audit and warning modes help discover incompatibilities before enforcement.
- Restricted Pod settings reduce container privilege but must fit the workload and Pod OS.
- NetworkPolicy depends on CNI support, and matching allow rules combine additively.
- Use multiple controls because admission, identity, runtime, and network protections cover different risks.
