---
id: jsec-l-012
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-2
lang: en
title: Reading security associations and traffic selectors in a live VPN
summary: Use directional SA identity, traffic matching, and route-based forwarding to isolate an IPsec data-plane
  fault.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-ipsec-basics.html
  title: IPsec Basics (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - For inbound traffic, Junos OS looks up the SA
  - For outbound VPN traffic, the policy invokes the SA
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-route-based-ipsec-vpns.html
  title: Route-Based IPsec VPNs (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - route through a secure tunnel interface
  - security policy permits traffic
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
A distribution company has two route-based VPNs to a cloud gateway, one preferred and one backup. After the cloud team adds a subnet, a monitoring probe fails only for the new range even though both tunnels report established. The administrator needs to distinguish an SA problem from a missing route, unmatched selector, or policy denial before the next change window closes.
:::

## What you need to know

### A security association is directional state

An IPsec SA is a unidirectional agreement about how traffic is secured. A complete two-way exchange uses one SA in each direction. Each SA contains parameters such as its SPI, destination, protocol and cryptographic settings. The receiving endpoint uses the destination address, security protocol and SPI to identify the SA for an inbound packet. For outbound traffic, the VPN association and policy context select the applicable SA. This is why a tunnel display that lists active SAs is more informative than a single “connected” label.

The SPI is an identifier carried in the IPsec protocol header. It is not a user account, tunnel name, or encryption key. The receiving peer has state that maps the packet's identifying values to the negotiated protection parameters. If a peer is sending with an SA the receiver does not recognize, packets can arrive on the WAN and still be discarded before the protected flow is available to normal forwarding.

### Traffic selectors describe protected traffic

Traffic selectors define which address ranges or flows are associated with IPsec protection. A selector mismatch can prevent the peers from agreeing on the intended protected traffic or can leave traffic outside the SA's scope. Some route-based designs use broad route-based selection, while explicit selectors can create separate Phase 2 SAs for distinct traffic sets. Interoperability with a non-Juniper peer often makes the peer's selector expectations especially important. Check the actual configuration on both ends rather than inferring selector behavior from a route.

A route-based design separates the tunnel as a forwarding path from the policy as a permission decision. A destination route can point to an st0 unit bound to the VPN. The security policy controls whether a flow is allowed into that VPN zone. A broad route does not grant access, and a permit action does not guarantee that the correct next hop is selected. This separation is useful because one tunnel can carry multiple allowed flows under different policies while routing determines their path.

### Counters are directional evidence

Observe inbound and outbound packet or byte counters before and after a known test. Increasing outbound counts with flat inbound counts suggest that the local device selected and emitted protected traffic, but the reply is not being received or accepted. Possible causes include a remote policy or selector, an intermediate network block, an incorrect peer address, or a return route. Increasing counters in both directions show that protected packets traverse the tunnel, but do not prove that the destination application responds correctly.

Flat outbound counters are a different clue. Check the route lookup, policy match, source zone, destination zone, NAT behavior, and the actual source address chosen by the test. A host may use a different gateway or source interface than expected. If counters rise only on the backup tunnel, inspect route preference and failover state before assuming the preferred VPN's cryptography is defective.

### Route-based and policy-based matching

| Question | Route-based VPN | Policy-based VPN |
|---|---|---|
| How does traffic select the VPN? | A route directs a destination through st0 | Policy matching ties traffic to a VPN tunnel |
| What controls permission? | Security policy still permits or denies the flow | The policy match and action govern the protected flow |
| One tunnel with many flows | Multiple policies can regulate traffic over a tunnel | Tunnel selection is more directly coupled to matching policy |
| Useful operational check | Route lookup, policy match, and SA counters | Policy match and the associated SA or tunnel state |

Do not treat “route-based” as “policy-free.” Juniper's documented example has a route to the remote network through st0 and permits traffic between the relevant zones with security policies. That design makes it possible to reason about path selection and access control independently.

### Lifecycle and control plane versus data plane

IKE negotiation establishes peer authentication and key-management relationships. IPsec negotiation establishes data-protection SAs. A successful IKE relationship therefore does not guarantee that the expected data SA exists, matches the traffic, or carries packets. Conversely, data counters can move while a user application still fails because the remote host, DNS, MTU, or application policy is wrong. Use the narrowest available observation that answers the next question.

SA lifetimes and rekey behavior also matter in a recurring failure. If traffic fails around rekey, compare the state on both peers, confirm compatible proposals and clock health, then observe whether new SAs replace old ones. Do not clear all SAs as a first step. Clearing state disrupts every flow that depends on it and destroys evidence about the failing transition. If a controlled clear is required by an approved runbook, capture the relevant status and counters first.

### Encapsulation overhead and delivery

Encapsulation adds bytes to the packet. A path MTU that carried an ordinary packet can be too small for the larger ESP packet. Fragmentation or dropped oversized packets can make small probes succeed while larger application transfers stall. Juniper's route-based VPN example discusses TCP MSS adjustment as one way to fit TCP segments within the available path size. The right value depends on the network path and any additional encapsulation. Measure and validate rather than copying a sample value into a different design without review.

## How it works in practice

The new cloud subnet is 10.96.40.0/24. The local site is 10.18.6.0/24, and the primary tunnel uses st0.3. First, record the expected route, selector scope, zone policy and peer public address from the change record. Then inspect the route and the VPN state before generating a test. Keep the probe source fixed so that policy and selector matching are reproducible.

```text
show route 10.96.40.10
show security ike security-associations
show security ipsec security-associations
show security flow session source-prefix 10.18.6.22/32 destination-prefix 10.96.40.10/32
```

Suppose the route lookup points to st0.3, the outbound SA counter increments after a probe, and no inbound counter changes. The next investigation is remote and return-path oriented. Confirm that the cloud gateway recognizes the local source prefix and that its policy permits the flow. Verify that the new destination range was included in any explicit selector configuration. Then inspect the cloud route back to 10.18.6.0/24. A correct outbound path does not create the reverse route automatically.

If the route lookup instead points to a default Internet interface, correct the routing configuration or route preference under change control. Do not widen a security policy to compensate for an incorrect next hop. If the route is correct but outbound counters remain flat, inspect the flow session and policy log or counters to see whether a rule denies the source, destination, or application. Check whether a more specific route or a different routing instance changes the expected egress.

If both SA counters rise but large transfers fail, compare small and large test payloads and check MTU behavior along the path. Review the current TCP MSS setting and intermediate encapsulations. Use a packet-size test that does not fragment if the platform and operations policy support it. Avoid changing MTU, MSS, selectors, and policy together. One change at a time preserves causal evidence and reduces the chance of creating a second outage.

### Evidence worksheet

| Observation | Likely next check | Avoid assuming |
|---|---|---|
| IKE is active, no expected IPsec SA | Phase 2 proposal and selector compatibility | IKE alone means protected traffic is ready |
| Route uses the WAN default, not st0 | Route table, routing instance, preference | A permit policy overrides routing |
| Outbound count rises, inbound is flat | Peer selector, peer policy, WAN path, return route | Local encryption means the remote host received it |
| Both directions rise, application fails | Inner policy, host route, service, MTU | SA counters prove the application is healthy |
| Only backup SA counts rise | Route preference and failover state | The primary tunnel must be cryptographically down |

This worksheet is a triage aid, not a substitute for checking platform-specific support and the complete configuration. Record timestamps and counter deltas. Absolute counts may include unrelated traffic on a shared SA, so use a controlled probe and correlate it with the test interval.

:::warning Common pitfalls
- **Treating a tunnel state as an end-to-end health check.** Validate the route, policy, directional SAs and application response separately.
- **Assuming the selectors follow every new route automatically.** Compare both peers' selector configuration and negotiated state.
- **Clearing SAs before collecting evidence.** Save status and counters, then follow an approved recovery procedure.
- **Reading combined counters as bidirectional proof.** Compare inbound and outbound values independently over a defined interval.
- **Changing policy to fix a route error.** Repair the forwarding path and keep access rules scoped to the required traffic.
- **Copying an MSS sample without measuring the path.** Account for actual MTU and extra encapsulation in the deployed network.
:::

:::exam-lens Exam focus
- Explain how inbound packets are associated with an SA using packet identifiers.
- Distinguish the role of route, security policy and traffic selector.
- Use directional counter changes to form a next troubleshooting step.
- Recognize why IKE establishment does not guarantee application reachability.
:::

```oca-lab
{
  "id": "jncis-sec-012-selector-direction-branch",
  "type": "branch",
  "title": "Trace the missing return flow",
  "prompt": "Use route, policy, selector, and directional SA evidence to isolate the branch VPN fault.",
  "start": "outbound",
  "nodes": {
    "outbound": {
      "prompt": "A test from 10.20.4.18 to 10.80.7.30 increments the local outbound encrypted counter. The remote host receives nothing, and the remote inbound counter is unchanged. What should the administrator compare next?",
      "choices": [
        {
          "label": "Raise the local tunnel MTU immediately because the remote application did not receive data.",
          "verdict": "avoid",
          "outcome": "A possible secondary issue is treated before locating the drop",
          "explain": "No remote inbound increment is evidence that the packet has not reached the remote IPsec receive path. MTU may matter for larger packets, but first establish whether this test matches the remote selector and inbound SA."
        },
        {
          "label": "Compare the local outbound selector and remote inbound selector, then verify the remote inbound SA identity and decrypt counter for the same test interval.",
          "verdict": "best",
          "next": "return",
          "outcome": "The observation is checked at the receiving boundary",
          "explain": "The local encrypt count only establishes local outbound processing. A selector mismatch or missing remote inbound association can still prevent delivery, so compare the paired direction using the same addresses and time window."
        }
      ]
    },
    "return": {
      "prompt": "The remote inbound SA is active, but its selector expects 10.80.7.0/25 while the local outbound selector sends 10.80.7.0/24. What is the controlled next step?",
      "choices": [
        {
          "label": "Review the approved subnet design with both VPN owners, align the selector pair in a change, and retest one authorized flow while watching both directional counters.",
          "verdict": "best",
          "outcome": "The selector discrepancy is corrected with paired validation",
          "explain": "The prefixes differ, so the receiving peer may not accept the protected traffic as the intended flow. Coordinate both ends and validate one known source and destination after the change."
        },
        {
          "label": "Broaden both selectors to any address so the test is guaranteed to match.",
          "verdict": "avoid",
          "outcome": "The change removes the intended traffic boundary",
          "explain": "An any-address selector expands protected scope and can create unintended reachability. Correct the documented networks and verify the exact flow instead of widening the VPN."
        }
      ]
    }
  }
}
```

:::predict A route points to the secure tunnel interface and outbound encryption rises, but the peer's inbound counter stays flat. Which evidence most directly distinguishes a selector mismatch from a return-path routing issue?
Compare the local outbound and remote inbound selector definitions and their directional SA counters for a single known flow. A selector mismatch can prevent the peer from accepting the protected packet at all. Return-path routing is evaluated after the remote side receives and processes traffic, so a flat remote inbound count does not support blaming that later stage yet.
:::

## Summary

- A pair of directional SAs supports two-way protected communication.
- Inbound SA lookup uses the destination address, protocol and SPI.
- Route-based VPNs use a route through st0, while policy still controls permission.
- Compare selectors and return routes when outbound traffic leaves but replies do not arrive.
- Counter deltas, controlled probes and one change at a time make troubleshooting safer.
