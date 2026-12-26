---
id: jsec-l-014
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-3
lang: en
title: Build and verify a site-to-site IPsec connection
summary: Follow the Junos configuration dependencies for IKE and IPsec, align peer identity and selectors, then
  isolate failures by control and data plane.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-ipsec-vpn-configuration-overview.html
  title: IPsec VPN Configuration Overview
  checked: '2026-12-13'
  expect:
  - Configure Phase 1 of the IPsec VPN tunnel
  - remote peer’s IKE ID
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-route-based-ipsec-vpns.html
  title: Route-Based IPsec VPNs
  checked: '2026-12-13'
  expect:
  - route through a secure tunnel interface
  - 'Example: Configuring a Route-Based VPN'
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
A distribution company reports that its new warehouse can reach the internet but cannot access the inventory service at headquarters. The SRX shows the remote gateway as reachable, yet the VPN does not carry the warehouse subnet. The change engineer has a short window to inspect peer identity, Phase 1 and Phase 2 compatibility, routing, and policy without weakening the approved security profile.
:::

## What you need to know

### Build the dependency chain in order

A route-based site-to-site VPN has several related configuration objects. Interfaces and zones establish the network context. Address-book entries describe protected prefixes used by policy. IKE proposals and policies describe Phase 1 negotiation. An IKE gateway points to the peer and references its IKE policy. IPsec proposals and policies describe Phase 2 protection. The VPN references the gateway and IPsec policy, then binds to the secure tunnel interface. Finally, routing directs remote destinations through that interface and security policies permit the intended flows.

Juniper’s configuration overview presents these as a sequence because later objects refer to earlier ones. A VPN cannot use an IKE gateway that has not been correctly defined. A route to a remote subnet does not create IPsec negotiation parameters. A policy permit does not bind an st0 unit to a VPN. During a change, compare the effective configuration at each level instead of pasting a large configuration block and hoping that a commit proves interoperability.

### IKE identity is a peer validation value

An IKE gateway address identifies where packets are sent. The IKE ID is the identity asserted by the peer during negotiation. Those values can be different. For example, a peer can send an FQDN identity while using a public interface address as its transport endpoint. If the SRX expects the gateway address as the peer ID but receives another identity, validation can fail even though the peer is reachable.

The local and remote identity settings must agree with what the opposite endpoint actually sends and expects. Juniper documents the `remote-identity` setting for a remote ID that differs from the gateway address. When both sides are SRX devices, compare one side’s local identity with the other side’s expected remote identity. Treat identity strings, certificate distinguished names, and peer addresses as distinct configuration fields.

### Phase 1 and Phase 2 must both match

IKE Phase 1 establishes a protected negotiation relationship between peers. Its parameters include authentication and cryptographic choices. IPsec Phase 2 negotiates the SAs that protect user traffic. Both endpoints need compatible proposals and compatible traffic selectors or proxy IDs. A Phase 1 success followed by Phase 2 failure often points to an IPsec proposal, PFS, or selector mismatch. A Phase 1 failure more often directs attention to reachability, authentication, identity, or IKE proposal compatibility.

Use a documented, approved set of algorithms. Do not solve a mismatch by enabling weak algorithms broadly. First compare the intended settings on each peer and the exact negotiation failure. If the remote peer is managed by another team, exchange the proposal and selector details through the approved change channel. Keep preshared keys and private key material out of tickets and lesson examples.

Traffic selectors define which traffic the peers protect. In route-based deployments, policy and routing determine which traffic is sent through the VPN, but Phase 2 negotiation still has to agree on the peer’s protected traffic definitions where applicable. A selector mismatch can leave the IKE relationship established while no usable child SA covers the desired prefixes. Validate local and remote protected networks on both devices.

### Forwarding requires a complete path

For traffic from a warehouse host to a headquarters server, determine the source address after any NAT, the destination address, ingress interface and zone, route lookup, policy match, VPN binding, and return path. Check whether a more specific route overrides the intended route. Check whether a policy matches the actual source and destination objects rather than similarly named but incorrect objects. Verify that address translation does not change traffic outside the selector expected by the peer.

Upstream firewalls must also allow the negotiated traffic. A ping failure alone does not prove a cryptographic fault because a target may block ICMP.

### Use state and counters as evidence

Operational commands can answer different questions. IKE status indicates whether the peer negotiation is established. IPsec SA output indicates whether traffic-protection SAs exist and may expose packet counters. Route lookup shows the forwarding choice. Security flow sessions and policy counters show whether packets matched the expected policy. Interface state shows whether the local transport and st0 units are usable.

Capture a baseline before changing configuration. Record the peer and SA counters. Generate one controlled test flow, then compare counters. If outbound encapsulation increases but inbound decapsulation does not, investigate the peer, transit path, return policy, and remote selector. If counters do not move, confirm that the source host sends traffic through the SRX and that the route and policy select the VPN. This evidence-based order avoids unnecessary cryptographic changes.

## How it works in practice

The warehouse uses `10.42.16.0/20`; headquarters uses `10.90.4.0/23`. Headquarters peer address is `198.51.100.40`, but it sends the IKE identity `vpn-hq.example.net`. The local SRX must use the peer identity expected by the headquarters gateway. The following commands illustrate the route and remote identity portions only. They are not a complete VPN configuration.

```text
set security ike gateway hq-gw address 198.51.100.40
set security ike gateway hq-gw remote-identity hostname vpn-hq.example.net
set security ipsec vpn hq-vpn bind-interface st0.21
set routing-options static route 10.90.4.0/23 next-hop st0.21
```

The change plan must also document the local identity, IKE authentication method, compatible IKE and IPsec proposals, the IPsec policy and VPN references, tunnel interface configuration, zones, policies, and the peer’s matching values. Use the Juniper route-based VPN example for full hierarchy and platform context. Review configuration with the remote administrator before the window, while protecting authentication secrets.

During the window, use a small diagnostic sequence:

```text
show interfaces terse | match "ge-|st0.21"
show security ike security-associations
show security ipsec security-associations
show route 10.90.4.15
show security policies hit-count
```

Confirm exact syntax and available options on the deployed Junos release. First check whether the WAN interface is operational and the peer route is reachable. If no IKE SA exists, inspect peer address, identity, authentication, and IKE proposal compatibility. If IKE is up but no IPsec SA covers the prefixes, compare Phase 2 proposals, PFS settings, and selectors. If SAs are present, verify the route, policy match, NAT behavior, and return route. Test an application flow that policy permits, then check counters on both sides. A successful commit is a configuration validation event, not an end-to-end service test.

| Observation | Likely layer to inspect | Evidence to collect |
|---|---|---|
| Peer address does not respond | Underlay reachability | Interface state, route to peer, upstream filtering |
| IKE SA absent | Phase 1 and identity | IKE logs, peer ID, authentication and proposal agreement |
| IKE up, IPsec SA missing | Phase 2 | IPsec proposal, PFS and traffic selector agreement |
| SAs present, outbound counters unchanged | Local forwarding | Route lookup, source host path, zone policy and NAT |
| Outbound rises, inbound remains flat | Remote side or transit | Remote policy, return route, selector and WAN path |
| Both directions rise, application fails | Host or service | Endpoint firewall, service listener, application logs |

:::warning Common pitfalls
- **Confusing peer address with IKE identity.** Compare the asserted identity with the configured expected identity.
- **Changing Phase 2 settings to fix Phase 1.** Diagnose the stage that fails before editing proposals.
- **Assuming established IKE means usable data SAs.** Check IPsec SAs and selectors separately.
- **Ignoring NAT and return routing.** Verify the actual translated source and the remote path back.
- **Using a ping as the only test.** ICMP may be blocked; test an authorized application and inspect counters.
- **Broadening algorithms or policies during an outage.** Preserve the approved profile and isolate the precise mismatch first.
:::

:::exam-lens Exam focus
- Describe the dependencies among IKE policy, gateway, IPsec policy, VPN, and st0 binding.
- Explain how an IKE ID mismatch can fail peer validation despite IP reachability.
- Separate Phase 1 failures from Phase 2 negotiation and data-plane failures.
- Trace route, policy, selector, and return-path requirements for site traffic.
- Choose operational evidence that narrows a fault to a specific layer.
:::

```oca-lab
{
  "id": "jncis-sec-014-peer-identity-change-branch",
  "type": "branch",
  "title": "Resolve an IKE identity mismatch",
  "prompt": "Follow the change evidence from peer identity through a controlled VPN validation.",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "After a peer replacement, IKE negotiation fails. The change record confirms a new remote gateway address, while the configured remote IKE ID still names the retired gateway. What should be verified before editing?",
      "choices": [
        {
          "label": "Confirm the approved peer identity with the remote VPN owner and compare it with the configured remote IKE ID and certificate identity requirements.",
          "verdict": "best",
          "next": "validate",
          "outcome": "The identity mismatch is checked against the agreed peer design",
          "explain": "A changed address does not establish the peer's expected IKE identity. Confirm the authoritative identity and authentication method before changing the local gateway configuration."
        },
        {
          "label": "Disable peer identity checking and retry so negotiation can proceed with any responding gateway.",
          "verdict": "avoid",
          "outcome": "Peer authentication assurance is weakened",
          "explain": "Removing identity validation can accept an unintended peer and does not resolve the documented mismatch safely. Establish the correct identity with the change owner and retain authentication checks."
        }
      ]
    },
    "validate": {
      "prompt": "The remote owner confirms the new IKE ID, and the approved local change is committed. IKE is now established, but the application test still fails. What evidence should determine the next investigation?",
      "choices": [
        {
          "label": "Repeat the IKE identity edit because a failed application test proves the peer identity remains wrong.",
          "verdict": "avoid",
          "outcome": "A resolved negotiation issue is reopened without supporting evidence",
          "explain": "IKE is established after the approved identity update. The remaining failure must be localized using IPsec and forwarding evidence rather than repeating an edit to a control that now succeeds."
        },
        {
          "label": "Check IPsec SA state and selectors, then verify the route, tunnel interface binding, and policy for the documented test addresses.",
          "verdict": "best",
          "outcome": "Control-plane recovery is separated from data-plane delivery",
          "explain": "Established IKE confirms negotiation of the control relationship, not application forwarding. Follow the protected flow through child SA, selector, route, interface, and policy evidence."
        }
      ]
    }
  }
}
```

:::predict The remote peer has confirmed its new IKE ID, and IKE status is established after the identity change. A user still cannot reach the remote application subnet. Should the administrator keep changing Phase 1 proposals?
No. Established IKE is evidence that the control relationship completed. Check the IPsec SA and traffic selectors, then follow the test flow through route selection, secure tunnel interface, and security policy. A Phase 1 proposal change is not supported by the current symptom and could destabilize the working negotiation.
:::

## Summary

- Configure and review the VPN objects in dependency order.
- Peer address and IKE identity are related but distinct values.
- IKE and IPsec negotiation establish different security associations.
- Matching selectors, a route, a permitting policy, and a return path are all needed.
- SA counters, route lookups, policy counters, and controlled traffic provide useful evidence.
- Restore service by correcting the identified mismatch, not by weakening the security profile.
