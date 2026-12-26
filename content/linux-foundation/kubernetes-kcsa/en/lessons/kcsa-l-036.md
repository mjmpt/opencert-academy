---
id: kcsa-l-036
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.4
lang: en
title: Secure workload communication with a service mesh
summary: Use workload identity, mutual TLS, authorization policy, and telemetry as separate mesh controls.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/concepts/security/
  title: Security (Istio)
  checked: '2026-12-13'
  expect:
  - strong identity
  - client- and server-side PEPs
- url: https://istio.io/latest/docs/ops/best-practices/security/
  title: Security Best Practices (Istio)
  checked: '2026-12-13'
  expect:
  - accept both mutual TLS and plaintext traffic
  - authentication, not authorization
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
A healthcare software team runs claims, eligibility, and reporting workloads in separate Kubernetes namespaces. A network firewall permits broad east-west traffic because service addresses change during scaling. The security review asks for authenticated encrypted service calls and a clear rule that only the claims API may call the eligibility endpoint.
:::

## What you need to know

### The mesh adds a service communication layer

A service mesh manages communication among workloads through a control plane and data-plane proxies. In Istio, Envoy proxies act as policy enforcement points for traffic. The control plane distributes authentication and authorization configuration, and a certificate authority supports workload credentials. Application code can continue using normal service connections while the proxies handle configured security functions. This does not remove the need to secure the Kubernetes API, nodes, images, or application itself.

A mesh identity represents a workload, commonly tied to its Kubernetes service account and namespace. This identity is more stable for policy than a Pod IP, which can change during rescheduling. The proxy uses credentials to establish the peer identity. Operators must still protect the control plane, certificate authority, keys, proxy configuration, and workload service-account assignment. If an attacker can deploy arbitrary code under a trusted service account, identity-based policy may faithfully identify the compromised workload rather than prevent the compromise.

### Authentication, encryption, and authorization differ

Mutual TLS authenticates both peers and encrypts the connection between mesh proxies. During the handshake, the client validates the server identity against the intended service identity. This protects traffic against passive observation and helps prevent an unauthenticated peer from impersonating a mesh service. TLS does not decide whether an authenticated caller may invoke a particular operation. Authorization policies make that decision using workload identity, namespace, request attributes, or other supported conditions.

Istio authorization policies can define ALLOW, DENY, and CUSTOM actions. Policies apply at mesh, namespace, or workload scope according to their configuration. When designing an allow-list, verify the selector and namespace carefully. A policy that does not select the intended workload leaves it governed by other applicable rules. For workloads with no authorization policy, Istio allows requests by default. Therefore, installing a mesh alone is not equivalent to least-privilege authorization.

Peer authentication controls how a workload accepts transport authentication. Istio proxies can use permissive mode to accept both mutual TLS and plaintext. This assists gradual adoption and traffic from clients without sidecars, but leaves a plaintext path. When all legitimate clients are ready, strict mutual TLS removes that plaintext acceptance for the selected scope. Migration should be staged: inventory traffic, onboard clients, inspect telemetry, and enforce strict mode after confirming compatibility. A premature strict policy can break health checks or legitimate non-mesh clients.

### Policy rollout and observability

Mesh configuration is distributed to proxies. Updates may not reach every workload at exactly the same instant, so rollout planning matters. Istio recommends an intermediate permissive phase when moving between disabled and strict peer authentication. Operators can use telemetry to confirm adoption, then apply the final enforcement setting. During migration, preserve a clear rollback path and check both inbound and outbound traffic patterns.

Service mesh telemetry can help show workload identity, connection security, and policy outcomes. Logs and metrics may establish that a connection was denied, while application traces can show the effect on a user transaction. The mesh does not automatically make every event a durable audit record. Decide which security events must be retained, forward them to a protected backend, and monitor delivery. Avoid logging credentials, tokens, or unnecessary sensitive request data.

A mesh complements Kubernetes NetworkPolicy. NetworkPolicy controls allowed network flows at the Pod and namespace network layer, subject to the cluster network plugin's implementation. Mesh policies add identity-aware controls at the proxy for supported traffic. Use defense in depth: network boundaries reduce reachability, mTLS authenticates and protects service connections, and authorization limits which authenticated identities may call which workload. Avoid treating any one of these as a universal substitute for the others.

### Comparison of mesh controls

| Control | Primary purpose | What it does not establish by itself |
|---|---|---|
| Peer authentication with strict mTLS | Require authenticated encrypted proxy-to-proxy connections | Permission to invoke a particular API operation |
| AuthorizationPolicy | Allow or deny requests according to configured attributes | Encryption of the connection or identity proof without required mTLS context |
| Kubernetes NetworkPolicy | Restrict network reachability between Pods and endpoints | Application-level identity and HTTP method decisions |
| Mesh telemetry | Show selected traffic and policy behavior | Durable evidence unless retention and forwarding are configured |

## How it works in practice

The healthcare team inventories all callers to the eligibility service. It confirms that each internal client has a sidecar, checks readiness probes and external integrations, and identifies the service account assigned to each workload. The platform team then observes existing traffic in permissive mode and establishes a baseline. It tests a namespace-scoped strict policy in a staging environment before a production rollout.

For Istio, a peer policy can select the eligibility workload and require strict transport authentication. An authorization policy can then permit only the claims workload identity. A simplified example follows. The service account and labels must match the actual deployment, and policy behavior should be tested before production application.

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: eligibility-strict
  namespace: care
spec:
  selector:
    matchLabels:
      app: eligibility
  mtls:
    mode: STRICT
---
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: eligibility-callers
  namespace: care
spec:
  selector:
    matchLabels:
      app: eligibility
  action: ALLOW
  rules:
  - from:
    - source:
        principals:
        - cluster.local/ns/care/sa/claims
```

The exact principal format depends on the mesh trust domain and deployment configuration. The team checks it from the platform's identity configuration instead of copying a sample string blindly. It also confirms that the authorization attributes used in policy are supported for the traffic protocol. Source principal checks depend on mutual TLS identity being available. Avoid relying on source identity while permitting unauthenticated plaintext for that path.

After applying a test policy, the team checks proxy synchronization, exercises an allowed request from claims, and confirms that an unrelated reporting workload is denied. It also checks that a legitimate health probe still works. A policy review should include both positive and negative tests because an overly broad ALLOW can make a narrower allow rule ineffective. In Istio, multiple policy actions have precedence rules, so operators should read the current policy semantics rather than infer behavior from YAML order.

For production, the rollout is staged by namespace or workload cohort. The team observes connection telemetry, checks for plaintext clients, and only then enforces strict mode across the intended scope. It retains a change record describing the principal, selector, expected callers, test results, and rollback condition. A mesh certificate rotation plan and control-plane access review are included in routine operations. A security boundary is only dependable when identity issuance and policy delivery remain trustworthy.

### A denied service connection

A service team reports that requests from `checkout` to `ledger` fail after a mesh policy rollout. The service identity is present in the workload record, and the destination reports that encrypted connections arrive, but the authorization decision denies the caller. The application owner suspects certificate rotation because the change window included certificate work. The platform operator compares the identity in the request with the principal allowed by the destination policy and finds they differ. Encryption alone does not grant authorization. Correct the intended policy subject through review and test the allowed and denied paths in the staged environment. Do not disable mutual authentication to make the request pass.

:::predict What evidence distinguishes an authorization mismatch from a failed encrypted connection?
The destination reports an encrypted connection and records an authorization denial, with a caller identity that does not match the policy subject. That points to policy identity selection, not failed transport encryption. Update and validate the policy under change control.
:::

:::warning Common pitfalls
- **Equating encryption with permission.** mTLS authenticates peers and protects traffic. Add authorization policy to limit allowed callers.
- **Leaving permissive mode indefinitely.** It accepts plaintext as well as mutual TLS. Migrate clients and enforce strict mode when compatibility checks pass.
- **Assuming mesh installation denies traffic by default.** Istio allows requests where no authorization policy applies. Define and test intended access rules.
- **Using unstable Pod IPs as identity.** Prefer workload identity and verify the actual trust domain and service account mapping.
- **Applying source principal rules without mTLS.** Identity attributes require authenticated peer context. Establish strict transport expectations first.
- **Ignoring non-mesh clients and probes.** Inventory these paths before enforcement, then confirm health checks and integrations after rollout.
:::

:::exam-lens Exam focus
- Explain how mesh proxies, control-plane configuration, and certificate authorities contribute to workload communication security.
- Distinguish peer authentication and mTLS from request authorization.
- Compare permissive and strict modes and recognize plaintext acceptance in permissive mode.
- Describe staged policy rollout and the role of telemetry in validating adoption.
- Explain how mesh controls complement network segmentation and Kubernetes controls.
:::

## Summary

- Mesh proxies can enforce identity-aware controls without requiring each application to implement transport security itself.
- Mutual TLS authenticates peers and encrypts a connection, while authorization decides what a caller may do.
- Permissive mode accepts plaintext, so it is an adoption aid rather than the final enforcement posture.
- Policy selectors, service accounts, trust domains, and protocols must match the real deployment.
- Mesh security complements NetworkPolicy, host controls, API security, and protected telemetry retention.
