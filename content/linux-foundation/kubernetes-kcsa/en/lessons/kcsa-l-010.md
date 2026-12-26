---
id: kcsa-l-010
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.4
lang: en
title: Protecting kubelet endpoints on worker nodes
summary: Secure the kubelet's HTTPS API with authentication, authorization, configuration
  review, and network restrictions.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/kubelet-authn-authz/
  title: Kubelet authentication and authorization
  checked: '2026-12-13'
  expect:
  - Webhook
- url: https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/
  title: Securing a Cluster
  checked: '2026-12-13'
  expect:
  - Restrict access to etcd
- url: https://kubernetes.io/docs/reference/config-api/kubelet-config.v1beta1/
  title: Kubelet Configuration
  checked: '2026-12-13'
  expect:
  - readOnlyPort is the read-only port for the Kubelet
  - authentication specifies how requests to the Kubelet's server are authenticated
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
A hospital's security team finds worker-node addresses reachable from a general-purpose operations subnet. Their scan reports that kubelet HTTPS endpoints respond, and an older runbook assumes that network access is harmless because Kubernetes RBAC protects the API server. The platform lead must verify kubelet authentication and authorization separately, restrict who can reach the endpoint, and preserve the monitoring agent's approved access. The change needs to reduce exposure without interrupting node management.
:::

## What you need to know

### Why the kubelet API matters

The kubelet manages Pods assigned to a node and exposes an HTTPS API used by control-plane components and, in some designs, monitoring or node-management tools. This API has access to node-local workload information and operations. Direct access is a separate path from a request sent to the Kubernetes API server. API-server admission and audit controls do not automatically wrap a direct connection to a kubelet endpoint. A network path to a node therefore deserves explicit attention even when cluster RBAC is well designed.

Do not treat “HTTPS” as equivalent to “authorized.” TLS protects the connection and lets clients validate the server identity when configured correctly. Authentication determines who made the request. Authorization decides whether that identity can perform the requested operation. Network policy and host firewall rules determine which sources can reach the port at all. These controls address different stages and should be layered.

### Authentication choices and anonymous requests

Kubelet authentication can use client certificates and webhook authentication. With webhook authentication enabled, the kubelet validates bearer tokens by consulting the API server's TokenReview mechanism. This allows cluster identity and credential policy to be reused, but the kubelet must be able to contact the API server and the relevant configuration must be correct. Client certificate authentication depends on a trusted client CA and carefully issued credentials. Avoid placing reusable credentials in general-purpose scripts or broad operator accounts.

Anonymous authentication should not be used to expose node operations. Explicitly inspect the effective kubelet configuration rather than assuming a distribution's defaults. Kubernetes documentation describes secure production settings and warns that installations without an explicit configuration can have overly permissive defaults. Managed services may set different values, so verify their documented behavior and the actual reachable endpoint. A successful unauthenticated request is a security finding even when it returns only metadata.

### Authorization and network reachability

Kubelet authorization can use webhook mode, which asks the API server to authorize a request against Kubernetes permissions. This keeps authorization decisions tied to cluster identities and node-related permissions. `AlwaysAllow` does not apply the same authorization check and is unsuitable for a production endpoint reachable by untrusted clients. A 401 response generally points to authentication, while a 403 indicates that an authenticated request was denied. Preserve these distinctions when troubleshooting.

Authorization alone does not make public exposure acceptable. Restrict node management traffic to trusted control-plane and monitoring addresses using security groups, host firewalls, or equivalent network controls. Avoid broad ranges when a small known set of sources is sufficient. The read-only port is a separate unauthenticated service; set it to zero to disable it. Review node subresource permissions in RBAC as well, because access mediated through the API server may enable specific kubelet operations.

| Control | Primary purpose | Operational check |
|---|---|---|
| TLS and server certificate | Protect transport and identify the node endpoint | Client validates the certificate chain and name |
| Authentication | Establish caller identity | Anonymous access is disabled; trusted identity works |
| Authorization | Limit actions for an authenticated caller | Webhook mode and least-privilege node permissions |
| Network restriction | Reduce reachable sources | Only control plane and approved agents can connect |
| Read-only port setting | Disable a separate unauthenticated endpoint | `readOnlyPort: 0` in effective configuration |

### Configuration management

Kubelet settings can come from a configuration file and command-line flags. Flags that target the same value can override the file, and drop-in files can take precedence according to their merge order. A review of only one file can therefore miss the effective setting. Use the cluster's supported management process, inspect the running configuration where permitted, and compare it with the intended declarative source. Do not edit a managed node's file manually if an upgrade or automation will overwrite it.

Changes to kubelet authentication and authorization can affect control-plane requests, metrics collection, and node operations. Identify each required client and its source network before tightening access. Apply a change to a canary node or maintenance pool when the platform supports it. Confirm the node remains Ready, control-plane operations still work, monitoring has only the required access, and untrusted test sources are denied. Keep a rollback path that restores the prior known-good configuration without reopening the endpoint broadly.

## How it works in practice

The hospital team begins with a configuration and reachability inventory. They identify each node's listener, effective authentication and authorization modes, read-only port, certificate paths, and firewall rules. A Kubernetes configuration fragment may express the relevant security controls as follows:

```yaml
apiVersion: kubelet.config.k8s.io/v1beta1
kind: KubeletConfiguration
authentication:
  anonymous:
    enabled: false
  webhook:
    enabled: true
authorization:
  mode: Webhook
readOnlyPort: 0
```

This example shows intent, not a universal drop-in file for every distribution. The team checks whether its managed cluster supports those fields and whether another source overrides them. It verifies API-server connectivity for webhook checks and confirms that the control-plane identity has the required access. It then restricts the node HTTPS endpoint at the network layer to the documented control plane and monitoring systems.

During a staged rollout, the team tests from both permitted and denied locations. From the approved monitoring host, the expected authenticated check should continue. From a workstation subnet with no approved role, the connection should be blocked by the firewall or rejected after identity checks. Test only endpoints and credentials the organization owns. They also query the kubelet config through the approved administrative path if the distribution exposes that information, but they avoid copying private keys or bearer tokens into incident tickets.

If the monitoring agent starts receiving 401 responses, the team checks whether its token or client certificate is valid and whether webhook authentication can reach the API server. If it receives 403, they inspect the relevant identity and node subresource permissions. If a node becomes NotReady, they check control-plane reachability, certificate trust, and rollout errors before changing authorization to a broad mode. A temporary outage does not justify leaving an unauthenticated endpoint exposed.

The closing evidence records the effective settings, allowed source ranges, test identities, denied test result, monitoring health, and node readiness. The security team schedules a follow-up to verify every node pool, including autoscaled and replacement nodes. A secure setting on existing workers is incomplete if a bootstrap template later creates nodes with weaker flags or opens the endpoint to a larger subnet.

:::predict Kubelet endpoint case: A permitted monitoring host receives 401 after a node configuration rollout, while an unapproved workstation is now blocked at the firewall. What should the responder check before changing authorization?

Keep the firewall restriction because it is producing the intended denial for the unapproved source. A 401 points to authentication, so verify the monitoring client identity, certificate or token validity, and kubelet webhook authentication path to the API server. Do not change authorization mode to AlwaysAllow; that would not repair an identity that failed authentication and would weaken a separate control. After repair, confirm the approved monitor succeeds and the workstation remains unable to connect.
:::

:::warning Common pitfalls
- **Assuming the API server's RBAC protects direct kubelet traffic.** Verify kubelet authentication and authorization independently.
- **Treating HTTPS as authorization.** TLS protects transport; identity and permissions still need review.
- **Leaving anonymous access enabled.** Disable it and test with approved identities.
- **Using `AlwaysAllow` to fix a 403.** Correct the intended identity permissions instead.
- **Forgetting the read-only port.** Confirm it is disabled with `readOnlyPort: 0`.
- **Checking only one config file.** Account for flags, drop-ins, and distribution management.
:::

:::exam-lens Exam focus
- Describe the kubelet as a powerful node-local API endpoint.
- Separate transport security, authentication, authorization, and network controls.
- Recognize anonymous access and an enabled read-only port as exposure risks.
- Explain how webhook authorization relates kubelet requests to API-server permissions.
- Diagnose 401 and 403 responses without weakening controls broadly.
:::

## Summary

- Kubelet endpoints must be protected independently of API-server access controls.
- HTTPS does not replace caller authentication or authorization.
- Disable anonymous access and the unauthenticated read-only service.
- Use restrictive network rules and least-privilege node permissions.
- Inspect the effective configuration because flags and drop-ins can override files.
- Validate both authorized operations and denied paths after each controlled rollout.
