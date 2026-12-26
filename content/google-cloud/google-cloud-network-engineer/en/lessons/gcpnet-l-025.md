---
id: gcpnet-l-025
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.2
lang: en
title: Build an HA VPN path to an on-premises network
summary: Build an HA VPN path to an on-premises network.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
  title: Cloud VPN overview
  checked: '2026-12-13'
  expect:
  - securely extends your peer network
- url: https://cloud.google.com/network-connectivity/docs/vpn/how-to/creating-ha-vpn
  title: Create an HA VPN gateway to a peer VPN gateway
  checked: '2026-12-13'
  expect:
  - configure VPN tunnels on both HA VPN gateway interfaces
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
A retailer is replacing a single VPN tunnel used by its order service. The network change requires encrypted private connectivity and a tested failure path. The engineer must match Cloud VPN topology, peer gateway configuration, routing, and tunnel state before routing production traffic.
:::

## What you need to know

### The gateway roles

Cloud VPN carries private network traffic through IPsec tunnels. An HA VPN gateway is a Google Cloud resource associated with a VPC and region. The peer can be a physical on-premises device or a VPN service in another cloud. The external VPN gateway resource records peer interface addresses and redundancy shape. It does not configure the peer device for you. Both ends must agree on IKE version, shared secret, traffic selectors where applicable, and BGP details for the intended design. Keep the peer configuration under its own change control and compare each interface address carefully.

HA VPN has two Google-assigned external interface addresses. A resilient peer design uses a tunnel from each Google interface to a distinct peer interface or device. The documented 99.99 percent topology requires tunnels on both Google gateway interfaces. A gateway configured with only one active interface is possible, but it does not receive an availability SLA. Availability comes from the complete topology and the remote device arrangement, not the resource name alone. A pair of tunnels that terminate on one unprotected peer can still share a peer-side failure.

### Routing model and Classic VPN

HA VPN supports dynamic routing with BGP. Cloud Router manages the BGP sessions and exchanges prefixes. The VPC route control plane uses learned routes to direct packets, while Cloud Router itself is not a packet forwarding appliance. This separation matters during troubleshooting: an established BGP session can indicate route exchange while firewall policy, missing routes, or an unreachable workload still prevents application traffic.

Classic VPN is a different gateway type. Its routing choices are static policy-based or route-based, while HA VPN uses BGP. Classic VPN has a 99.9 percent SLA. Classic VPN requires external IP addresses and forwarding rules to be configured; HA VPN obtains its interface addresses from a Google pool and does not require forwarding rules. These are configuration differences, not migration toggles. Moving to HA VPN means building and validating a new gateway and peer arrangement, then migrating routes and traffic deliberately.

| Design choice | Route exchange | Gateway address setup | Operational fit |
|---|---|---|---|
| HA VPN | Dynamic BGP through Cloud Router | Google assigns two interface addresses | Redundant tunnel design and dynamic prefixes |
| Classic VPN | Static policy-based or route-based | External addresses and forwarding rules | Existing static design or specific legacy needs |

### Address and route planning

Before deployment, list the local VPC subnets, on-premises prefixes, and any prefixes reachable through other sites. Check that address ranges do not overlap. If two sides both claim the same destination range, route selection cannot make the address plan unambiguous. Decide which prefixes each BGP peer should advertise and which Google Cloud subnet ranges the on-premises network needs. Avoid advertising a broad aggregate that could attract traffic for networks that are not actually reachable through the VPN.

Plan tunnel count from the required failure domains. For two peer devices, connect each Google interface to its own peer device. For one peer device with two interfaces, connect each Google interface to its own peer interface. Confirm that the peer supports BGP and that its ASN differs from the Cloud Router ASN. Define link-local BGP addresses for each tunnel pair, and record the mapping in the change plan. Each tunnel has its own BGP session and should be checked independently.

## How it works in practice

A maintenance ticket asks for a new production VPN to an on-premises fulfillment center. The team first records the VPC, region, local ASN, peer ASNs, peer public addresses, and remote prefixes. It confirms that no remote prefix overlaps a VPC subnet. The team creates the HA VPN gateway, external VPN gateway resource, Cloud Router, and two tunnels. It configures one BGP peer on each tunnel with matching link-local addresses and the intended ASN.

The peer team applies matching configuration on its two interfaces. Both groups compare the peer address to the corresponding Google interface address. A swapped interface mapping can prevent IKE negotiation or attach a tunnel to the wrong failure path. The team then waits for tunnel establishment and BGP session state. It checks that expected prefixes appear as learned routes and that only approved VPC prefixes are advertised. Route presence is not the final service test. A controlled test host verifies the application path in both directions while firewall rules and return routing are reviewed.

For example, the change record can state:

```text
VPC: fulfillment-prod
Region: us-central1
Cloud Router ASN: 64520
Peer ASN: 64570
Google gateway interfaces: 0 and 1
Tunnels: one per Google interface, each to a separate peer interface
Remote prefixes expected: 10.80.0.0/16, 10.81.32.0/20
```

The values are illustrative private addressing. Before announcing production routes, confirm the peer has matching tunnel and BGP configuration. Validate one test prefix first if the device and routing policy allow a staged announcement. Capture tunnel state, BGP state, learned routes, advertised routes, and an application test result. If one tunnel is down, preserve the known-good path while diagnosing the other. Do not remove the working tunnel to force a failover test during an unapproved window.

### Verification sequence

Use the console's VPN page and Cloud Router details, or the corresponding `gcloud` describe commands, to inspect gateway interfaces, tunnel status, peer ASN, and BGP state. Compare these values to the approved plan. A green tunnel alone does not establish that the right routes are exchanged. Check the route table in the VPC and the peer's route table for each expected network. Then verify reachability from a controlled host with a protocol-specific check, because ICMP can be blocked even when the application path is valid.

During a planned resilience test, define which single failure is being tested, who can restore it, and how the team will know traffic moved. Test one tunnel or peer component at a time. Monitor application health and route convergence, then restore the component before testing another. Keep a rollback step that withdraws only the newly advertised prefixes or removes the new path after the original route is confirmed. This prevents a partially removed VPN from leaving asymmetric routes behind.

:::warning Common pitfalls
- **Using HA VPN with one tunnel and expecting the full SLA.** Configure both interfaces and the peer-side redundancy required by the chosen topology.
- **Treating the external VPN gateway resource as peer configuration.** It represents peer identity and interfaces in Google Cloud; configure the remote device separately.
- **Assuming tunnel up means application reachable.** Verify BGP prefixes, VPC routes, firewall policy, return path, and the application itself.
- **Choosing Classic VPN for dynamic BGP.** Classic VPN supports static routing modes; use HA VPN when the design needs BGP.
- **Ignoring overlapping address ranges.** Reconcile address plans before exchanging routes.
- **Failing over both paths during one change.** Test a single failure domain at a time and maintain a rollback path.
:::

:::predict An HA VPN change shows both tunnels established, but the remote router learns only one of the two expected cloud prefixes. Should the team treat tunnel health as proof that route exchange is complete?
No. Tunnel state confirms transport health, not that every intended route is advertised and accepted. Compare Cloud Router advertised routes, peer learned routes, BGP status, and route filters for the missing prefix. Also check whether the prefix is eligible for advertisement and whether the peer rejects it. Restore the expected route set and verify the return path before testing application traffic.
:::

:::exam-lens Exam focus
- Select HA VPN when dynamic BGP and a redundant tunnel design are required.
- Distinguish the Google gateway from the external peer gateway resource.
- Recognize that a two-interface HA design needs two tunnel paths for the stated SLA topology.
- Compare HA VPN and Classic VPN routing and address setup.
- Troubleshoot the tunnel, BGP session, route, firewall, and application layers separately.
:::

## Summary

- Cloud VPN encrypts private connectivity with IPsec.
- HA VPN uses Cloud Router and BGP; Classic VPN uses static routing modes.
- HA VPN interface addresses are assigned by Google Cloud.
- Two tunnel paths must terminate on appropriately redundant peer interfaces or devices.
- Validate both route directions and an application path before cutover.
- A tunnel status indicator alone does not prove end-to-end service.
