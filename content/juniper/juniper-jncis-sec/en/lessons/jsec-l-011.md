---
id: jsec-l-011
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-2
lang: en
title: Following a protected packet through tunnel mode
summary: Trace how an SRX encapsulates, protects, and forwards a packet through an IPsec tunnel.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-ipsec-basics.html
  title: IPsec Basics (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - unidirectional agreement
  - full bidirectional communication requires at least two SAs
- url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/topic-map/ipsec-security-associations-overview.html
  title: IPsec Security Associations Overview (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - security parameter index (SPI)
  - security protocol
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
A regional medical supplier reports that its warehouse cannot reach an application in the head office after a WAN change. The SRX pair shows an established VPN, but the help desk sees only encrypted packets on the public interface. The network engineer must explain what the firewall does to one selected LAN packet and where to look for evidence without exposing patient data.
:::

## What you need to know

### The packet has two addressing jobs

In tunnel mode, the original packet keeps its own source and destination addresses as the inner packet. The Juniper gateway wraps that packet with an outer IP header addressed to the remote VPN endpoint. Intermediate routers use the outer destination to forward the encrypted packet across the WAN. After the remote gateway accepts and processes it, the inner destination still identifies the actual application host. This distinction helps diagnose a common confusion: a packet can reach the peer gateway successfully while the protected host remains unreachable.

For example, a workstation at 10.44.8.25 sends to an application at 10.72.4.19. The local SRX encrypts and encapsulates the original packet. The WAN packet is addressed to the peer's public address, such as 198.51.100.18, while the inner packet remains addressed to 10.72.4.19. The public route does not need to know the warehouse subnet. It only needs a path to the peer endpoint.

### Encapsulation and protection

A tunnel-mode IPsec packet contains an outer IP header, an IPsec protocol header and protected original traffic. The outer header is necessary for delivery between gateways. With ESP, the protected tunneled packet is protected, while the outer header remains available for routing. AH has different integrity coverage and does not provide encryption. For normal gateway-to-gateway VPNs on Juniper devices, tunnel mode is the operational model to understand. It protects traffic that originated behind the gateway rather than only traffic addressed to the gateway itself.

Protection is determined by the negotiated security association (SA). An SA is directional, so a bidirectional conversation requires a pair, one for each direction. The SA associates the peer destination and security protocol with the SPI, algorithms, keys, mode, key-management method, and lifetime. Do not picture a single shared duplex object that independently figures out both directions. Each inbound packet must match the receiving device's SA information, and outbound protected traffic uses the SA associated with its VPN.

### From policy decision to protected output

The security policy and routing decision answer related but different questions. A policy decides whether traffic between zones is permitted. The route chooses the egress path for the destination. With a route-based VPN, a route can direct a destination prefix to a secure tunnel interface, commonly an st0 unit bound to the VPN. The policy still determines whether the flow is allowed. A route to st0 without an appropriate permit policy does not by itself authorize a flow, and a permit policy does not invent a route to the remote network.

This split is useful during troubleshooting. If an IKE or IPsec SA is active, peer negotiation has progressed, but that alone does not establish that the local host's traffic matches the expected policy, route, or remote selector. Verify each layer with low-risk test traffic and counters. Start with one source and destination pair from the ticket. Avoid broad temporary policies because they hide the matching error and can permit unintended traffic.

### Inbound processing and identity

An inbound IPsec packet arrives with the remote gateway's outer address and a security protocol identifier. Junos uses the destination address, protocol and SPI to locate the SA. The packet must then pass integrity and replay checks and be decrypted when encryption is used. Once decapsulated, the inner packet is processed toward its final destination through the expected zone and policy path. If the SA lookup fails, the packet cannot be interpreted as protected traffic for that association. If the SA is found but the inner flow is rejected, the fault lies later in the path.

A useful operational model is a sequence of questions: Did an outer packet arrive? Could the device associate it with an inbound SA? Was it accepted and decapsulated? Does the inner packet have the expected addresses? Does routing and policy permit delivery? On the return direction, does the reply select the reciprocal route and outbound SA? This sequence narrows the search while keeping each check tied to an observable fact.

### Comparison of the two modes

| Property | Tunnel mode | Transport mode |
|---|---|---|
| Main use | Protect traffic between hosts behind gateways | Protect traffic between the communicating hosts themselves |
| Addressing | Adds an outer header for the IPsec peers | Retains the original IP header as the packet header |
| Protected unit with ESP | The tunneled original packet | The higher-layer content, not the original IP header |
| Gateway transit traffic | The expected model for Juniper gateway VPNs | Not the mode for gateway protection of transit hosts |

## How it works in practice

A change ticket says that 10.44.8.0/24 must reach 10.72.4.0/24 through a route-based VPN. Before changing configuration, the engineer records the expected peer public addresses, the two protected prefixes, the applicable zones and the intended st0 path. The route table should send the remote prefix toward the tunnel interface. The security policy should permit only the required application and source/destination objects. The peer must have reciprocal selectors or equivalent traffic matching, and compatible proposals must already establish the SAs.

The engineer validates the current state from operational mode. The precise output varies by platform and release, so commands are used to answer narrow questions rather than treated as a script that proves everything:

```text
show security ike security-associations
show security ipsec security-associations
show route 10.72.4.0/24
show security flow session source-prefix 10.44.8.25/32 destination-prefix 10.72.4.19/32
```

First, IKE status indicates whether the peer relationship is established. Next, IPsec SA output indicates whether directional data SAs exist and whether packet or byte counters move. The route lookup checks the actual forwarding choice for the destination. A flow session can help determine whether the test traffic matched policy and entered the expected forwarding path. Command availability and displayed fields vary, so use the platform's Junos OS 24.4 command reference for the installed device and feature set.

The operator sends a controlled application probe from 10.44.8.25 to 10.72.4.19 during an approved window. If outbound SA counters increase but inbound counters do not, investigate the peer path, remote policy, selectors, or return route. If neither direction increases, confirm source address, routing, security policy match, and whether the probe uses the expected routing instance. If inbound counters increase but the application still fails, inspect the inner destination, destination-side policy, host route, and service listener. This use of counters localizes the failure without assuming that “VPN up” means “application reachable.”

For packet capture or traffic monitoring, use a test endpoint and filter narrowly. The outer interface may show only ESP or other encrypted tunnel traffic, not readable application content. A capture on the protected side may show inner traffic, subject to the platform's capture point and processing path. Store any diagnostic files according to the organization's data policy. Do not capture unrelated users' traffic just to make a tunnel diagram easier to see.

### Worked address walk

| Processing point | Source | Destination | What the address means |
|---|---|---|---|
| Original packet before encapsulation | 10.44.8.25 | 10.72.4.19 | Protected workstation to application |
| Outer packet across WAN | 203.0.113.9 | 198.51.100.18 | Local gateway to remote VPN peer |
| Decapsulated packet at remote site | 10.44.8.25 | 10.72.4.19 | Original protected flow restored |

The example addresses use documentation ranges and are illustrative. In an incident, substitute the actual endpoint and peer values from the approved network diagram. If the outer destination is wrong, investigate the IKE gateway and tunnel peer binding. If the outer destination is right but the inner destination is wrong, investigate source traffic, route selection and traffic selectors. If both are correct and counters advance, move to security policy and destination service checks.

:::warning Common pitfalls
- **Treating the peer address as the application destination.** The outer header addresses the VPN endpoint. The inner header identifies the protected host.
- **Assuming an established IKE SA proves data forwarding.** Check IPsec SAs, routes, policy matches and packet counters separately.
- **Thinking one SA protects both directions.** SAs are directional. Confirm inbound and outbound state.
- **Assuming encryption hides all routing addresses.** The outer header must remain usable by the WAN.
- **Changing broad policy during diagnosis.** Test the exact approved source, destination and application, then correct the narrow matching issue.
:::

:::exam-lens Exam focus
- Distinguish the inner protected destination from the outer peer destination.
- Explain why the two directions use separate SAs.
- Trace the control of a route, policy and SA in the forwarding decision.
- Describe what ESP protects in tunnel mode and what remains available for transit routing.
:::

:::predict A maintenance ticket shows that the branch router forwards a packet to the tunnel, but the receiving SRX reports no matching inbound SA. The outbound SA counters increase while the return direction remains unchanged. Does one active SA prove that the protected exchange is bidirectional?
No. An SA is unidirectional. The outbound counter proves that one direction is being protected, but the receiver must also have the corresponding inbound SA and the peer must have an outbound SA for return traffic. Compare both endpoints' SPI, protocol, and direction before changing encryption settings. The evidence points to an incomplete or mismatched reverse-direction association, not proof that the entire tunnel is healthy.
:::

## Summary

- Tunnel mode wraps an original packet in an outer packet addressed to the IPsec peer.
- The inner addresses remain the addresses of the communicating protected hosts.
- An SA supplies directional security parameters, and a pair is used for bidirectional traffic.
- Routes, security policies and SAs answer separate forwarding questions.
- Counters and narrow test flows help isolate where traffic stops.
