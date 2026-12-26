---
id: cks-l-031
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.4
lang: en
title: Encrypting traffic between workloads
summary: Select and verify a cluster mechanism that encrypts Pod traffic across nodes.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/network/encryption-wireguard/
  title: WireGuard Transparent Encryption (Cilium)
  checked: '2026-12-13'
  expect:
  - transparent encryption of traffic between Cilium-managed endpoints
  - Packets are not encrypted when they are destined to the same node
- url: https://istio.io/latest/docs/concepts/security/
  title: Security (Istio)
  checked: '2026-12-13'
  expect:
  - To defend against man-in-the-middle attacks, they need traffic encryption
  - mutual TLS as a full stack solution for transport authentication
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
A health services company has moved two internal APIs into a Kubernetes cluster. The security review finds that traffic between Pods on different nodes crosses the data center network without encryption. The team must protect workload communication and demonstrate which traffic is covered, while preserving the existing application protocol and checking that the rollout does not break service calls.
:::

## What you need to know

### Encryption is a property of the path

Pod networking commonly gives each Pod an IP address and lets workloads send ordinary IP traffic. NetworkPolicy can limit which endpoints may communicate, but an allow rule does not encrypt packets. Encryption and reachability solve different problems. A restricted path can still expose readable application payloads to a network observer if the transport itself is plaintext.

The objective concerns communication between Pods. That can mean Pod-to-Pod requests across nodes, including requests routed through a ClusterIP Service. It does not automatically mean node management traffic, external ingress, storage traffic, or traffic from a client outside the cluster. A security design should name each path and map it to the mechanism that protects it.

Two common approaches operate at different layers. A network datapath such as Cilium can encrypt traffic transparently between managed endpoints using WireGuard. A service mesh such as Istio can use mutual TLS between workload proxies. Both can protect service traffic without requiring application code to implement encryption, but their coverage and operational dependencies differ.

### Node tunnel encryption and workload mTLS

With Cilium WireGuard, each node establishes a secure tunnel to other known nodes. Cilium uses node public keys to protect packets for managed endpoints on a remote node. The application still sends its normal request to the destination Pod address. This is useful when the requirement is broad encryption for cross-node Pod traffic and the cluster already uses Cilium as its network provider.

The documented Cilium behavior has an important boundary: packets destined to a Pod on the same node are not encrypted by WireGuard. The documentation explains that the traffic remains observable on that node, so encrypting it with the node tunnel would add no protection against a local observer. Therefore, a policy requiring encryption on every Pod-to-Pod hop needs an explicit same-node threat analysis and possibly an application or mesh layer as well.

Istio mTLS establishes an authenticated TLS connection between the client-side and server-side proxies. The proxies use workload identity and certificates; applications can continue using their ordinary local connection to the proxy. This gives the operator a service identity to use with authorization policy. mTLS provides transport encryption and peer authentication. It does not alone decide whether an authenticated workload is authorized to call a particular API.

Istio migration settings matter. Permissive mode accepts both mTLS and plaintext, which can help during adoption but does not prove that all traffic is encrypted. Strict mode enforces mTLS for workloads governed by the policy. A gradual rollout can use telemetry to identify workloads that have not joined the mesh, then move them to strict enforcement. Policy scope must match the intended namespace or workload boundary.

### Coverage, dependencies, and evidence

A tunnel mechanism typically protects packet transport over node links for selected endpoint classes. A service mesh protects proxy-mediated service connections. Neither label should be accepted as evidence by itself. Confirm that the actual source and destination participate, that the selected policy applies, and that the observed connection uses the protected path.

For mTLS, verify that both sides have the required proxy or supported ambient dataplane participation. A call from a workload outside the mesh may be accepted in permissive mode and rejected after strict mode. Inventory clients before enforcement. Keep authorization review separate: successful TLS negotiation proves a protected authenticated channel, not that the requested operation was allowed by least-privilege policy.

### Comparison

| Mechanism | Typical coverage | Identity signal | Main operational check |
|---|---|---|---|
| Cilium WireGuard | Encrypted traffic between remote Cilium-managed endpoints | Node keys protect tunnel traffic | Confirm peers, endpoint path, kernel support, and same-node exception |
| Istio mTLS | Proxy-mediated service-to-service connections | Workload identity from certificates | Confirm proxy participation, policy scope, and strict-mode telemetry |
| NetworkPolicy | Permitted or denied network flows | No encryption identity by itself | Confirm rules select the intended Pods and do not mistake isolation for encryption |

## How it works in practice

The health services team uses Cilium and decides that remote Pod traffic must be encrypted. The change is prepared in a maintenance window, reviewed against the installed Cilium release, and first exercised in a test cluster. The example uses the Cilium CLI configuration shown in its documentation:

```sh
cilium install \
  --set encryption.enabled=true \
  --set encryption.type=wireguard
```

This is a cluster-level Cilium installation setting. An operator should not run it blindly over an existing production installation. Confirm the deployment method, version, current Helm values, kernel capability, and supported upgrade procedure first. Record the previous values and make the change through the cluster’s established configuration source so reconciliation does not undo a manual edit.

After rollout, inspect status from a Cilium agent Pod using the diagnostic command documented by Cilium:

```sh
kubectl -n kube-system exec -ti ds/cilium -- cilium-dbg status
```

The status output should identify WireGuard encryption and list peers. Compare the peer count to the known node inventory rather than accepting a nonempty field. If one node is absent, inspect agent health, node reachability, and the CiliumNode public-key annotation. A missing peer can leave traffic involving that node outside the expected encrypted path.

Next create a controlled test request between two known application Pods on different nodes. Confirm placement with `kubectl get pods -o wide -n payments`, record the source and destination Pod IPs, and run a harmless health endpoint request. In parallel, inspect Cilium status and the tunnel interface using approved diagnostic tooling. The Cilium guide demonstrates observing traffic on `cilium_wg0`; packet capture on that interface helps establish that the test flow enters the protected tunnel. Do not infer payload confidentiality merely because a connection succeeds.

Then test a same-node pair. The expected behavior differs: WireGuard does not encrypt traffic whose destination is on the sending node. This is a coverage boundary, not a failed installation. If the policy requires protection for that case, document the gap and evaluate a workload-level TLS or mesh design. Keep the two tests separate so successful cross-node evidence does not conceal local-path assumptions.

Before closing, review application errors, latency, and network metrics. Cilium documents MTU considerations for some chained CNI setups. If symptoms appear, compare the path with its baseline and use the controlled rollback process if service health is at risk.

For a mesh deployment, the equivalent verification begins with policy scope and workload membership. Start in permissive mode only as a migration step. Watch telemetry for plaintext connections, fix clients that lack proxies, and then apply strict peer authentication to the intended namespace or workloads. Verify a successful service call and a rejected plaintext path from an isolated test client. Add authorization policy separately when the goal includes restricting which authenticated identities may call an operation.

### Change record

The change record should identify the selected mechanism, affected namespaces, node or workload inventory, configuration revision, test endpoints, observed evidence, and known exceptions. State whether the guarantee covers cross-node Pods, same-node Pods, external clients, or node traffic. This precision helps incident responders understand whether a captured flow should have been encrypted and prevents a network restriction from being misreported as cryptographic protection.

:::predict Cross-node payments-api Pods on worker-a and worker-c return healthy requests; Cilium lists both as WireGuard peers, while same-node traffic appears outside the tunnel. What coverage conclusion is justified?

The cross-node path is consistent with WireGuard protection, while same-node traffic is outside the documented Cilium WireGuard encryption coverage. Keep the two paths as separate evidence and evaluate workload-level TLS if local-path confidentiality is required.
:::

:::warning Common pitfalls
- **Treating NetworkPolicy as encryption.** It controls permitted communication. Use a transport encryption mechanism for confidentiality.
- **Assuming every WireGuard path is covered.** Cilium documents the same-node exception. Test and record it.
- **Calling permissive mTLS fully enforced.** It accepts plaintext during migration. Use telemetry and move applicable workloads to strict mode.
- **Equating authentication with authorization.** A certificate identifies a peer; an authorization policy determines what that peer may access.
- **Ignoring node and dataplane prerequisites.** Verify kernel support, node connectivity, policy scope, and workload participation before rollout.
- **Using a successful request as the only evidence.** Prove the protected path with status, telemetry, and a controlled plaintext rejection test where applicable.
:::

:::exam-lens Exam focus
- Distinguish encryption from network access control.
- Match a broad cross-node tunnel requirement to a datapath encryption mechanism.
- Recognize proxy-mediated mTLS as workload transport protection with identity.
- Identify the coverage boundary for same-node traffic and nonparticipating clients.
- Separate confidentiality, peer authentication, and authorization.
:::

## Summary

- Pod reachability controls do not encrypt application packets.
- Cilium WireGuard protects traffic between managed endpoints on different nodes, with a documented same-node exception.
- Istio mTLS protects proxy-mediated service connections and supplies workload identity.
- Permissive mesh mode can accept plaintext; strict mode enforces mTLS within its policy scope.
- Verify actual path coverage, prerequisites, telemetry, and service health during rollout.
- Record which traffic remains outside the encryption guarantee.
