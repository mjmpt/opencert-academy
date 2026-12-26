---
id: jsec-l-016
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-5
lang: en
title: Isolate an established IPsec tunnel that carries no traffic
summary: Use Junos operational evidence to separate IKE and IPsec establishment from routing, policy, interface
  binding, and packet-flow faults.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-route-based-ipsec-vpns.html
  title: Route-Based IPsec VPNs
  checked: '2026-12-13'
  expect:
  - route that determines which traffic is sent through the tunnel
  - Verify the IKE Status
  - encrypted and decrypted packet counters
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/task/troubleshoot-vpn-that-is-up-not-passing-traffic.html
  title: Troubleshoot a VPN That Is Up But Not Passing Traffic
  checked: '2026-12-23'
  expect:
  - Troubleshoot a VPN That Is Up But Not Passing Traffic
  - route to the remote network through the st0 interface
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
A regional hospital has a route-based IPsec VPN between its data center and a backup facility. The change team reports that both firewalls show an active tunnel, but database replication stopped after a routing update. The on-call administrator must find whether the fault is in the security associations, the route to the remote subnet, the tunnel binding, or a security policy, while avoiding an unnecessary renegotiation during the recovery window.
:::

## What you need to know

### Establishment is not forwarding

IKE negotiates the control relationship and IPsec security associations protect traffic. Junos exposes these states separately. `show security ike security-associations` reports IKE associations; `show security ipsec security-associations` reports IPsec associations. An active SA pair demonstrates that the tunnel's security negotiation reached an established state. It does not prove that the routing table directs the application packets into the tunnel or that the SRX policy permits them.

For route-based VPNs, the route to a destination selects a secure tunnel interface, commonly an `st0` logical interface bound to the VPN. A policy then controls whether traffic between the relevant zones and addresses may pass. Thus, a fault can occur after successful negotiation: the remote prefix can point to the wrong next hop, the VPN can bind to a different `st0` unit, the traffic can match a deny rule, or the remote side may not have a return route.

Use the evidence in layers. Confirm the peer and IKE state, then the IPsec SA and its VPN. Inspect the route for a remote host, tunnel binding, and security policy. Compare counters during a controlled test. This narrows the failure without changing configuration during diagnosis.

### Reading Junos operational output

Run the association commands from operational mode. In IKE output, verify the remote address and that the state is `UP`. If no SA appears, investigate IKE policy parameters, external interface, authentication material, and proposal compatibility at both peers. In IPsec output, inspect the gateway and the two directional entries. Juniper documents the security association details and statistics commands for examining algorithms, identities, lifetime, and traffic.

On route-based designs, inspect the route selected for the destination address rather than relying only on a summary route. Confirm its next hop is the intended `st0` unit. In configuration mode, inspect the VPN's `bind-interface` and IKE gateway reference. A route pointing to `st0.1` cannot use a VPN bound to `st0.0` as intended. A correct route and binding still require a policy that permits the relevant source, destination, and application between the configured zones.

| Observation | What it establishes | Next check |
|---|---|---|
| IKE SA is absent or down | IKE negotiation is incomplete | Peer address, external interface, IKE policy and proposal |
| IKE is up, IPsec SA absent | IKE succeeded, but IPsec negotiation did not complete | IPsec policy, selectors or proxy identity, logs, binding |
| Both SA types are present | Negotiation established associations | Route, `st0` binding, policy and return path |
| Encrypted counter rises, decrypted does not | Local traffic is being encapsulated without corresponding inbound processing | Peer path, remote policy, return route, counters at both ends |
| Neither counter changes during a test | The test may not reach the VPN path | Host route, SRX route, policy match and test source |

Counters are observations over time. Take a baseline, generate one controlled flow, and read the counters again. A single snapshot cannot show whether traffic is progressing. Do not clear counters before collecting the baseline, because doing so removes useful context for other operators.

### Route-based and policy-based checks

A route-based VPN uses a tunnel interface and routing to select traffic. A policy-based VPN associates traffic selectors or proxy identities with the tunnel. This changes which configuration object deserves the first inspection. For route-based operation, start with route lookup and the `st0` binding. For policy-based operation, verify that the local and remote selector values match the traffic and the peer configuration.

Security policy remains important in either design. A route is a forwarding decision; it does not grant authorization. A policy permit is an authorization decision; it does not create a route to the remote network. Keep these functions separate when reading a configuration diff. If the route is correct but the policy does not match the application or address pair, the traffic can still fail.

The return path matters too. A request can leave through the tunnel while the peer lacks a route to the source network. Inspect both peers and compare observed source addresses with the expected subnet. Do not change source NAT to conceal a route mismatch unless the design requires translation and its effects are reviewed.

### Safe troubleshooting discipline

Treat the production tunnel as a shared service. Record symptoms, test endpoints, timestamps, and SA state before changing anything. Start with read-only commands. If correction is necessary, make one targeted approved change and validate the same flow. Unneeded renegotiation can disrupt users and erase evidence.

Use logs to explain a missing Phase 2 SA when command output alone is insufficient. Juniper's troubleshooting material directs operators to examine VPN status messages on the responder side. Collect relevant log lines and peer context; do not expose preshared keys or private identity material in a ticket. If a local check is inconclusive, coordinate with the remote administrator to compare proposal, selector, and counter evidence at the same time.

## How it works in practice

For the hospital incident, the administrator first captures `show security ike security-associations` and confirms the expected peer is `UP`. Next, `show security ipsec security-associations` shows active directional entries for that gateway. These outputs move the investigation beyond basic tunnel negotiation, but they do not prove replication packets are taking the tunnel.

The administrator checks the route for a database host at the backup facility. The active route points through `st0.1`, while the configured VPN is bound to `st0.0`. The recent routing update selected a stale tunnel unit. The operator verifies the intended interface and VPN relationship, checks the trust-to-vpn and vpn-to-trust policy matches, and confirms the remote side has a return route to the data center prefix. After the approved route correction, the operator records baseline IPsec statistics, runs a permitted test from the replication host, and checks that encrypted and decrypted counters advance on the expected peers.

Operational commands used for the evidence collection include:

```text
show security ike security-associations
show security ipsec security-associations
show route 10.80.24.18
show security ike
show security ipsec
show security ipsec statistics
```

The exact route lookup target should be an address in the remote subnet used by the application test. In configuration output, follow the VPN's IKE gateway reference and confirm its external interface. Then locate `bind-interface` under the VPN definition. For policy review, inspect the source zone, destination zone, address objects, application, and action for the specific flow. If output differs from the intended design, capture it before editing.

If IKE is down, investigate establishment. If IKE is up but IPsec is absent, compare IPsec proposals and selectors and review responder logs. If both are active, inspect forwarding. Correct a wrong `st0` route; otherwise verify binding and policy. If traffic leaves without replies, compare the remote route and peer counters. This avoids replacing a working SA to fix a routing regression.

:::warning Common pitfalls
- **Treating an active tunnel as proof of working service.** Confirm the route, policy, and data counters for the tested flow.
- **Reading IKE output as IPsec status.** Check IKE and IPsec SAs separately because they represent different negotiation layers.
- **Checking only the destination prefix summary.** Inspect the active route for a real host address in the application's remote subnet.
- **Confusing policy with forwarding.** A permit does not add a route, and a route does not authorize the flow.
- **Ignoring the interface binding.** Verify that the VPN binds to the same `st0` unit selected by the route.
- **Changing multiple variables at once.** Collect state, make one approved correction, then reproduce the same test and compare counters.
:::

:::exam-lens Exam focus
- Choose the IKE or IPsec SA command that corresponds to the reported negotiation layer.
- Explain why active SAs do not establish that application traffic is routed or permitted.
- Trace a remote destination through route selection to the VPN's bound `st0` interface.
- Separate a security policy decision from a routing decision.
- Use directional packet counters and peer-side evidence to localize loss.
:::

:::predict A route lookup selects st0.7 and the IKE and IPsec SAs are established. During a controlled test, the local encrypted counter rises but the remote decrypted counter does not. Which side of the path should the operator investigate first?
Investigate the peer-facing delivery path and paired IPsec receive evidence first. Local encryption shows that the SRX processed the outbound flow, but it does not prove that the peer received or accepted it. Compare selectors, SA identity, underlay reachability, and remote decrypt counters for the same test interval before changing the application policy or declaring the tunnel healthy.
:::

## Summary

- IKE and IPsec associations are distinct and should be checked independently.
- Route-based VPN traffic follows a route to the `st0` interface bound to the VPN.
- Security policy permits or denies traffic but does not choose its route.
- Compare counters before and after a controlled test to establish packet movement.
- Check the remote return path when local traffic is encrypted but replies do not arrive.
- Capture evidence and change one variable through the approved process.
