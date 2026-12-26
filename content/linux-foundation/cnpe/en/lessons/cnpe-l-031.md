---
id: cnpe-l-031
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-5.1
lang: en
title: Require authenticated encryption between platform workloads
summary: Apply mesh mutual TLS deliberately, scope strict enforcement, and verify workload identity across a migration.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/security/peer_authentication/
  title: PeerAuthentication
  checked: '2026-12-13'
  expect:
  - PeerAuthentication
  - PeerAuthentication
- url: https://istio.io/latest/docs/tasks/security/authentication/authn-policy/
  title: Authentication policy tasks (Istio)
  checked: '2026-12-13'
  expect:
  - To prevent non-mutual TLS traffic for the whole mesh
  - This peer authentication policy configures workloads to only accept requests encrypted with TLS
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
A regional payment platform runs new services with Istio sidecars, while a settlement adapter still runs outside the mesh. An audit finds that internal requests can arrive as plaintext at several services. The platform team needs to encrypt service traffic and authenticate mesh peers without taking the legacy adapter down during a single change window.
:::

## What you need to know

### What mutual TLS provides

Transport Layer Security (TLS) encrypts a connection and lets the receiver authenticate the presented certificate. Mutual TLS (mTLS) adds authentication in both directions. In a service mesh, workload proxies establish the protected connection, and certificates represent workload identity. Encryption protects traffic from passive observation on the network. Authentication gives policy systems a peer identity to evaluate. Neither property proves that a request is authorized to perform every application action.

Keep three questions separate during a design review. Is a connection encrypted? Which workload identity established it? Is that identity allowed to call this operation? Istio uses peer authentication policy to set incoming mTLS requirements. Authorization policy evaluates access. Kubernetes NetworkPolicy can separately constrain pod traffic at the network layer when the cluster networking implementation supports it. A firewall rule that permits a port does not establish a cryptographic identity, and a valid certificate does not grant application permissions by itself.

### Choosing a peer authentication mode

Istio `PeerAuthentication` defines the mode expected by the receiving workload. `STRICT` requires an mTLS tunnel and a client certificate. `PERMISSIVE` accepts both mTLS and plaintext, which is useful during migration but does not prevent plaintext clients from connecting. `DISABLE` disables the mesh tunnel for the applicable scope. `UNSET` inherits a parent setting, or defaults to permissive when no parent setting applies. Do not interpret permissive as “encryption enabled.” It means encrypted and unencrypted connections may both be accepted.

A policy without a workload selector applies to every workload in its namespace. A mesh-wide policy belongs in the configured root namespace and has no selector. A policy with a selector targets matching workloads in the policy namespace. More specific settings can narrow the rollout, but selector mistakes can leave a workload uncovered or select more workloads than intended. Port-level settings refer to the workload port, not the Kubernetes Service port, and require a workload selector.

### Identity and scope

A successful mTLS connection establishes a peer identity based on the workload certificate and trust domain. For Istio authorization rules that match `principals` or source namespaces, mTLS must be enabled. Istio recommends strict mode when those source identity fields are used, because plaintext traffic cannot provide the same authenticated peer identity. Treat service account naming, namespace, and trust-domain changes as security-sensitive deployment changes. A policy using an old principal can deny a legitimate caller after a service account migration.

A mesh policy is a broad operational change. Before applying it, inventory workloads that do not have proxies, external clients, health checks, and gateways. A strict setting can intentionally reject such traffic. Document each exception and its owner, then plan its removal. Avoid leaving permissive mode as an indefinite compromise because it hides whether clients have completed migration.

### Compare the controls

| Control | Primary decision | Example use | What it does not establish |
|---|---|---|---|
| PeerAuthentication | Which transport security modes a workload accepts | Require mTLS for a namespace | Which HTTP method a caller may use |
| AuthorizationPolicy | Which authenticated sources may access a workload operation | Permit one service account to issue GET requests | Network path encryption by itself |
| Kubernetes NetworkPolicy | Which pod traffic may flow at the network layer | Restrict ingress to selected pods and ports | Certificate identity or HTTP path authorization |

## How it works in practice

The platform team first tests strict mTLS on the settlement namespace. It confirms the root namespace is `istio-system` and checks that the receiver pods have proxies. A namespace policy can then require client certificates for every workload there:

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: default
  namespace: settlement
spec:
  mtls:
    mode: STRICT
```

This policy has no selector, so it applies to workloads in `settlement`. The team checks the deployment inventory and identifies the external adapter as a non-mesh client. It cannot satisfy strict mTLS unless it is onboarded or given a separately designed secure path. The team does not weaken the whole mesh to solve one client's migration gap. Instead, it keeps the namespace in permissive mode during the measured transition, or moves the adapter to a dedicated boundary where the exception can be isolated and monitored.

During the transition, a workload-specific policy can test strict mode on the new ledger service:

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: ledger-mtls
  namespace: settlement
spec:
  selector:
    matchLabels:
      app: ledger
  mtls:
    mode: STRICT
```

The team verifies the selector against the live pod labels before applying. It sends a request from a meshed client and confirms success, then tests a known plaintext client and confirms rejection. It also checks proxy and application logs so a failure is not misdiagnosed as an application outage. A successful request alone is insufficient evidence of encryption if the server still accepts plaintext.

After onboarding the adapter, the team tests peer identity and access policy. It allows only the intended service account to call the ledger read endpoint. Authorization policy is evaluated separately from the transport policy. The team stages that rule in a test namespace, validates expected allowed and denied calls, and records the exact namespace and service account used by the caller. It then removes temporary permissive settings and checks that no unintended port exception remains.

Verification should cover both positive and negative cases. A meshed, authorized caller should connect. A plaintext caller should fail after strict enforcement. A meshed but unauthorized identity should be denied by authorization policy. These checks test different controls. Use the same DNS name, service port, and request method for controlled comparisons, and record timestamps so the mesh configuration and proxy logs can be correlated.

### Diagnostic follow-up

During a migration check, the ledger request succeeds and packet inspection shows TLS, but the client log has no authenticated peer principal. The receiver is still `PERMISSIVE`, and the caller is an external adapter without an Istio sidecar. These observations show that some traffic is encrypted, not that this request used mutual TLS or supplied an identity for authorization. Compare the receiver's effective `PeerAuthentication` scope with the caller's proxy status, then test a controlled plaintext request and a meshed request. If policy requires an authenticated principal, stage `STRICT` on the intended workload after confirming the adapter's migration path. Do not infer identity from source IP or successful application response.

:::predict The ledger request succeeds and TLS is visible, but no peer principal appears in the proxy record. What should the operator verify before claiming mTLS identity is established?
Check the effective peer-authentication policy, caller proxy and certificate path, and observed connection mode. TLS alone does not prove mutual authentication. Test the intended meshed caller and controlled plaintext client, then separate authentication evidence from authorization results.
:::

:::warning Common pitfalls
- **Treating `PERMISSIVE` as encrypted-only.** It accepts plaintext too. Use it as a migration state with an owner and exit condition.
- **Applying mesh-wide strict mode before inventory.** Legacy clients and unmeshed probes can fail. Test scope first, then expand.
- **Confusing Service and workload ports.** Port-level mTLS configuration uses the workload port. Compare the pod specification with the Service mapping.
- **Assuming mTLS grants authorization.** It authenticates a peer and protects transport. Add an authorization rule for the required operation.
- **Using principal rules with plaintext accepted.** Identity-based authorization depends on mTLS. Prefer strict peer authentication for those rules.
- **Skipping negative tests.** A passing meshed request does not prove that plaintext or unauthorized requests are rejected.
:::

:::exam-lens Exam focus
- Choose `STRICT` when a receiving workload must reject non-mTLS connections.
- Distinguish mesh, namespace, workload, and workload-port policy scope.
- Explain why legacy non-mesh callers can fail when strict mTLS is introduced.
- Separate transport authentication from authorization and network reachability.
:::

## Summary

- mTLS encrypts traffic and authenticates the peer workload.
- `PeerAuthentication` sets incoming mTLS requirements; `STRICT` rejects plaintext.
- `PERMISSIVE` is a transition mode that still accepts plaintext.
- Policy scope depends on namespace, selector, and optional workload port.
- Verify allowed and denied cases, including plaintext and unauthorized clients.
