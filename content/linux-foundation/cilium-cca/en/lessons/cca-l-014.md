---
id: cca-l-014
exam: cilium-cca
objective_ids:
- cilium-cca-service-mesh-2
lang: en
title: Protecting service traffic in transit
summary: Separate node-to-node packet encryption from workload authentication and choose a sidecarless or sidecar
  design that fits the security boundary.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/network/encryption-wireguard/
  title: WireGuard Transparent Encryption (Cilium)
  checked: '2026-12-13'
  expect:
  - secure WireGuard tunnel between it and all other known nodes
  - Packets are not encrypted when they are destined to the same node
  - cilium_wg0
- url: https://docs.cilium.io/en/stable/network/servicemesh/mutual-authentication/mutual-authentication/
  title: Mutual Authentication (Cilium)
  checked: '2026-12-13'
  expect:
  - both the client and the server to authenticate each other
  - considered beta
  - SPIFFE
- url: https://docs.cilium.io/en/stable/network/servicemesh/
  title: Service Mesh (Cilium)
  checked: '2026-12-13'
  expect:
  - Protocols at the application layer such as HTTP, gRPC, and DNS are parsed using a proxy such as Envoy
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A healthcare software team moves two Kubernetes worker nodes into separate network zones after an infrastructure audit. The application owner needs pod traffic between those nodes protected in transit, while the security team separately asks how one service proves its identity to another. The team must select controls that match each boundary and validate the actual packet path without treating encryption as a substitute for authorization.
:::

## What you need to know

### Define the traffic boundary first

“Encrypt service traffic” can refer to several different paths. A client browser may use TLS to an ingress endpoint. A pod may use application TLS to a backend. Node-to-node pod traffic may be protected by transparent encryption in the Cilium datapath. A service-to-service authentication handshake can establish peer identity. These mechanisms can coexist, but their endpoints and guarantees differ.

Begin a design with the threat boundary. If the concern is that packets crossing an untrusted underlay between Kubernetes nodes could be observed, node-level transparent encryption is relevant. If the concern is whether the caller is the intended workload, authentication and authorization are relevant. If a client must authenticate a public server, ordinary TLS at the application or ingress endpoint may be the right control. Naming the endpoints avoids configuring a control that protects a different segment than the one in the finding.

### Cilium WireGuard transparent encryption

Cilium’s WireGuard integration establishes encrypted tunnels among known cluster nodes. The Cilium agent on each node creates a key pair and publishes its public key through the CiliumNode resource. Other nodes use those keys to protect traffic to and from Cilium-managed endpoints on that node. This is transparent to the application. The application continues using its normal service address and protocol; the node datapath handles the tunnel.

The documentation describes an intentional same-node behavior: packets destined to the same node are not encrypted by WireGuard. The raw traffic can be observed on that node, so encrypting it through a node-to-node tunnel would not address the stated boundary. This detail matters during audits. A test that sends traffic between pods on one node cannot demonstrate that an inter-node tunnel protects traffic across the underlay.

The tunnel endpoint uses UDP port 51871. Node firewalls and network ACLs must allow the required node-to-node reachability on that port. If this path is blocked, the intended peer relationship may not form and encrypted pod communication can fail. The team should verify this requirement with its network operators before enabling the feature in production. It should also assess MTU and fragmentation behavior where CNI chaining is used, because the documentation specifically calls out MTU configuration in that case.

WireGuard provides network-layer protection for the traffic path. It does not interpret an HTTP route, decide that one service may call another, or prove that a particular application process is authorized to perform a business action. Keep network policy and application authorization in the design. Also keep key distribution and node membership in scope, since the tunnel peers are derived from known cluster nodes.

### Authentication is a different control

Mutual TLS requires both parties to authenticate each other, unlike the usual one-way client verification of a server. Cilium documents mutual authentication based on SPIFFE identity management and a SPIRE server and agent model. This supplies workload identity context for a service-to-service handshake. The Cilium documentation currently labels this feature beta and describes limitations. Operators must read the live limitations before relying on it for a production security requirement.

This status distinction is important. A feature can be technically useful for a lab or evaluation without meeting an organization’s production acceptance criteria. The current documentation says the capability remains in development, is tested with the supplied SPIRE installation, is limited to a Cilium-managed cluster, and has compatibility limitations with Cluster Mesh and external mTLS solutions. Those facts should lead to a documented maturity review, not an assumption that all standard mesh authentication behavior is ready for every deployment.

Encryption and authentication often appear together in a security diagram, but they answer separate questions. Encryption asks whether an observer on a network path can read or alter traffic. Authentication asks who the peer is. Authorization asks whether that peer may perform the requested action. A security policy should state all three where relevant. One mechanism should not be credited with guarantees it does not provide.

### Sidecar versus sidecarless security handling

In a sidecar architecture, each workload pod has a local proxy for selected application-layer connections. This creates a per-workload boundary but adds container lifecycle, resource, injection, and update work. In a sidecarless approach, Cilium uses eBPF for common network processing and a proxy such as Envoy for protocols that need parsing. This simplifies pod specifications while shifting operational focus to Cilium configuration, traffic redirection, and shared proxy deployment.

Neither placement by itself proves that traffic is encrypted. Sidecar proxies may provide application TLS behavior when configured to do so, while Cilium WireGuard protects node-to-node traffic at the network layer. Confirm the exact feature, endpoints, and mode in use. Do not infer encryption simply because a workload has a proxy or because a cluster uses Cilium.

| Requirement | Relevant mechanism | What it does not establish by itself |
|---|---|---|
| Protect pod packets across nodes from underlay observation | Cilium WireGuard transparent encryption | Application authorization or HTTP method policy |
| Authenticate both service peers | Mutual TLS with an identity framework, subject to feature maturity | Permission for every authenticated request |
| Restrict which workloads may connect | Network policy using the intended identities and selectors | Confidentiality of packet contents on every path |
| Inspect HTTP or gRPC behavior | Supported L7 proxy processing | A universal guarantee that all traffic is encrypted |

### Validate the selected protection

Validation should mirror the threat model. For inter-node encryption, verify Cilium peer status and the tunnel path using endpoints on different nodes. For same-node traffic, record the documented behavior. For identity and authorization, test an allowed and a disallowed caller separately. Keep the effective configuration, firewall rules, peer status, and test result with the change record. A successful request proves reachability, not encryption or identity enforcement.

## How it works in practice

For the inter-node audit, the operator first checks that the cluster version and Cilium installation support the selected WireGuard configuration. The operator verifies node firewall policy permits UDP 51871 between cluster nodes, then enables encryption through the documented Helm or Cilium CLI settings in a staged environment. A CLI installation example uses:

```bash
cilium install \
  --set encryption.enabled=true \
  --set encryption.type=wireguard
```

The operator then checks the Cilium agent status from a Cilium pod:

```bash
cilium-dbg status | grep Encryption
```

The result should report WireGuard and its peer information. The number of peers should align with the cluster topology for that node. The operator next runs test traffic between pods known to reside on different nodes and confirms that the traffic traverses the WireGuard interface. A same-node test is recorded separately because the documentation says same-node packets are not encrypted by this tunnel. If peers are missing, check node reachability, firewall rules, and CiliumNode public key distribution before changing application settings.

The security team tracks service identity as a separate review. If evaluating Cilium mutual authentication, it checks the beta status and limitations, tests the SPIFFE/SPIRE workflow, and confirms that the supported deployment matches the cluster design. If maturity does not meet the control, the team selects an approved alternative. The audit record separates path encryption from identity and authorization evidence.

### Worked diagnostic: choose a test that crosses the protected boundary

A same-node pod test can confirm that workloads communicate, but it cannot demonstrate Cilium WireGuard protection across the underlay. Record the node placement of both test endpoints first. For the encryption requirement, use a controlled pair on different nodes, confirm the Cilium agents report WireGuard peer information, and verify node-to-node reachability on UDP 51871. If the peer is absent, investigate firewall reachability and CiliumNode public-key distribution before changing application TLS or network policy.

Keep the same-node result as a separate expected behavior: the documented node tunnel does not encrypt packets destined to the same node. Then evaluate workload identity and authorization independently. A successful cross-node request supports reachability, while tunnel status and path evidence support the encryption claim. Neither alone proves that the calling service is authorized for every application action.

:::predict Two test pods communicate successfully, but both are scheduled on the same Kubernetes node. The audit asks whether Cilium WireGuard encrypts pod traffic across the underlay. Is this test enough to close the finding?
No. The documented behavior is that packets destined to the same node are not encrypted through the WireGuard node tunnel. Repeat the controlled test with endpoints on different nodes, verify peer status and the UDP 51871 path, and record the same-node result separately. Do not treat application reachability as encryption evidence.
:::

:::warning Common pitfalls
- **Expecting same-node WireGuard encryption.** Validate inter-node traffic because same-node packets are intentionally not sent through the node tunnel.
- **Forgetting the node firewall.** Allow the documented UDP tunnel port between nodes and confirm peer establishment.
- **Treating a successful request as proof of encryption.** Check tunnel status and the path, not only application reachability.
- **Calling encryption mutual authentication.** Encryption and peer identity are separate properties.
- **Assuming an authenticated workload is authorized for every action.** Retain explicit policy and application-level access checks.
- **Skipping the beta and limitation review.** Cilium mutual authentication is documented as beta, with stated constraints that affect production suitability.
:::

:::exam-lens Exam focus
- Match WireGuard transparent encryption to inter-node traffic protection.
- Recall that Cilium WireGuard does not encrypt same-node traffic through its node tunnel.
- Distinguish confidentiality, peer authentication, network authorization, and L7 inspection.
- Compare sidecar proxy placement with Cilium’s datapath plus shared proxy model.
- Treat feature maturity and documented limitations as part of an operational decision.
:::

## Summary

- Define the traffic path and threat boundary before choosing an encryption feature.
- Cilium WireGuard creates node-to-node tunnels for Cilium-managed endpoint traffic.
- Same-node traffic is intentionally not encrypted by the WireGuard node tunnel.
- Mutual TLS supplies peer authentication concepts, and Cilium’s documented support is beta with limitations.
- Sidecarless network processing can still use Envoy for application-layer features.
- Verify encryption, identity, authorization, and L7 behavior with separate evidence.
