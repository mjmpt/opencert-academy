---
id: ccnaauto-l-6.1
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-6.1, ccnaauto-6.2, ccnaauto-6.3, ccnaauto-6.4, ccnaauto-6.5]
title: "Read local and routed network structure"
summary: "An automation job can reach a controller but cannot reach one group of managed devices."
scenario: "An automation job can reach a controller but cannot reach one group of managed devices. The engineer is given a topology diagram, VLAN assignments, interface addresses, routes, and management endpoints."
sources:
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/lan-wan/lan-wan/m_lsw-conf-rout-vlan.html
    title: "Configuring Routing Between VLANs, Cisco IOS XE"
    checked: 2026-12-19
    expect: ["logically segmented", "broadcast domain"]
  - url: https://www.cisco.com/c/en/us/support/docs/ip/routing-information-protocol-rip/13788-3.html
    title: "Configure IP Addresses and Unique Subnets for New Users"
    checked: 2026-12-19
    expect: ["network portion and host portion", "subnet mask"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An automation host can contact its controller but cannot reach devices at a remote site. The diagram shows access switches, VLANs, a router, a firewall, and a management subnet. The engineer must trace the path from the automation host to a device, using Layer 2 membership, IP addressing, routing, and the intended management plane.
:::

## What you need to know
### MAC addresses and VLANs identify local forwarding context
A MAC address identifies a network interface at the data link layer. Ethernet switches learn source MAC addresses on ports and use that table to forward frames within a VLAN. The table maps a MAC address and VLAN context to an egress port. Unknown unicast and broadcast frames can be flooded within the relevant VLAN according to switch behavior. A MAC address does not identify a device globally across all routed networks, and it can change when a virtual interface moves or a system is replaced.

A VLAN is a logical Layer 2 broadcast domain. It groups switch ports and connected systems independently of physical location. An access port typically carries traffic for one configured VLAN. A trunk carries multiple VLANs between network devices and uses tagging to preserve VLAN identity. Both ends of a trunk must agree on allowed VLANs and native VLAN behavior. A port in the wrong VLAN can prevent an otherwise correctly addressed host from reaching its local gateway.

VLANs provide segmentation and limit broadcast scope, but VLAN membership alone is not a security policy between routed segments. Traffic between VLANs needs a Layer 3 routing function and may pass through firewall policy. Do not assume two devices can communicate just because their switch ports are active. Check VLAN ID, port mode, trunk allowance, and gateway placement.

### IP addresses, prefixes, routes, and gateways determine Layer 3 paths
An IP address identifies an interface within an IP network. A prefix length or subnet mask separates the network portion from the host portion. Devices use that information to decide whether a destination is local or must be reached through a router. A default gateway is the next-hop router a host uses for destinations outside its local subnet.

A route associates a destination prefix with a next hop or outgoing interface. Routers compare a destination address with their routing table and choose the most specific matching route, subject to routing policy and availability. A host may have the correct address but an incorrect prefix or gateway. It can reach peers in the local subnet but fail to reach the controller or device management subnet.

Trace both directions. The source host needs a route to the destination. The destination network needs a return route to the source, and a firewall must allow the required flow. An asymmetric route can cause stateful devices to drop responses. NAT can rewrite addresses, so the endpoint may see a translated source rather than the original automation host. Check the actual route and address at each boundary.

IPv4 and IPv6 use different address sizes and configuration details, but both use prefixes and routes. Do not infer the network from an address's visual pattern. Read the prefix. For example, an address with a `/24` prefix shares its first 24 bits with peers in that subnet. A `/32` is a single IPv4 host route. Correct prefix arithmetic matters when validating whether a management endpoint is local or routed.

### Network devices perform distinct forwarding and policy roles
A Layer 2 switch forwards frames within VLANs based on MAC learning. A Layer 3 switch can also route between IP networks. A router forwards packets between networks using routes and can connect different routing domains. A firewall applies security policy to flows, state, and sometimes application identity. A load balancer distributes application requests across service instances and may terminate TLS or maintain session affinity.

These roles can be combined in one physical or virtual product, but the logical function remains distinct. A firewall may also route. A switch may provide access control. A load balancer may perform health checks. When troubleshooting, identify which function is responsible for the failing hop and what evidence it can provide. A blocked firewall flow differs from a missing route or a backend health failure.

### Interpret a topology diagram as a path, not decoration
Read labels, interface names, link types, VLAN IDs, subnets, gateways, and security boundaries. Follow the intended path from client to API or device. Identify alternate links and where failover occurs. A line crossing in a diagram does not necessarily mean links connect unless the symbols show a junction. Confirm whether an address labels a device interface, a subnet, or a virtual service.

Mark the source and destination, then trace each hop. At each Layer 2 segment, check VLAN and MAC learning. At each Layer 3 boundary, check prefix, next hop, and route. At each security boundary, check policy and state. At a load balancer, check virtual service, pool, and backend health. At a proxy, check name resolution and outbound path. This method converts a complex diagram into testable reachability questions.

### Distinguish management, control, and data planes
The management plane carries configuration, monitoring, and administrative access. The control plane makes decisions about network topology and forwarding paths, including routing protocol exchanges. The data plane forwards packets according to those decisions. A controller can centralize management or control functions, but the planes describe roles rather than mandatory separate physical boxes.

An automation job often uses the management plane to reach an API or device interface. Its traffic still depends on data-plane forwarding and control-plane routes. A management API can be healthy while device forwarding is broken, or device traffic can work while the management route is blocked. Test the specific flow and plane that the task requires. Do not treat successful SSH or HTTPS access as proof that user traffic follows the desired path.

| Diagram evidence | Likely layer or function | Next check |
| --- | --- | --- |
| MAC learned on an unexpected port | Layer 2 switching | Trace cabling, VLAN, and interface state |
| Host reaches local peers only | IP prefix or gateway | Compare address, mask, and default route |
| Route exists but traffic is blocked | Firewall or security policy | Check source, destination, port, and state |
| API resolves but connection fails | Routing, ACL, TLS, or service listener | Trace DNS, route, policy, and endpoint health |
| Backend pool has no healthy members | Load balancer or application | Inspect health check and server status |

## How it works in practice
For a management reachability issue, compare the automation host address and prefix with the management subnet. Confirm its gateway and route to the device subnet. Check the switch port's VLAN and any trunk links. Follow the topology through the router and firewall, verifying the management protocol's destination port and return path. If a load balancer or proxy fronts the controller, test the service name and backend health separately.

Use a hop-by-hop method rather than changing credentials when no TCP connection reaches the endpoint. Record the source address observed at each routed boundary, especially if NAT is present. If API access works but a configuration task cannot reach a device, the controller's own management path may be different from the automation host's path. Validate both paths.

:::warning Common pitfalls
- Treating MAC addresses as globally routed identifiers.
- Assuming an active switch port guarantees correct VLAN membership.
- Ignoring the return route or firewall state when tracing one direction.
- Reading an IP address without its prefix or subnet mask.
- Confusing firewall filtering, routing, load balancing, and proxying.
- Treating a topology line crossing as a connection without a junction symbol.
- Assuming management-plane access proves data-plane forwarding works.
:::

:::exam-lens Exam focus
- Explain MAC learning, VLAN segmentation, and trunking context.
- Interpret IP addresses, prefixes, gateways, and routes in a path.
- Distinguish switch, router, firewall, and load balancer roles.
- Trace a topology and identify likely failure boundaries.
- Separate management, control, and data plane behavior.
:::

:::predict A device at 10.44.18.27/24 is reachable from a laptop in VLAN 318 but not from the automation host in VLAN 410. The host can reach its gateway at 10.44.10.1. The router has a route to 10.44.18.0/24, and the firewall log shows no session for the attempted SSH connection. A teammate proposes changing the device mask; another says inspect the switch trunk. Which check best separates these explanations?
The existing route and absent firewall session make source-side forwarding or policy the immediate gap. First verify the automation host route, chosen source address, and VLAN 410 gateway path, then check whether the router forwards that source toward the firewall and whether policy should permit TCP 22. The device mask is not supported as the cause because a host in VLAN 318 already reaches it and its address belongs to the stated /24.
:::

## Decision lab

```oca-lab
{
  "id": "ccnaauto-6-1-vlan-path-branch",
  "type": "branch",
  "title": "Trace the management path",
  "start": "source",
  "nodes": {
    "source": {"prompt": "The host in VLAN 410 reaches 10.44.10.1, but the firewall has no SSH session. What evidence should you collect first?", "choices": [
      {"label": "Check the host route, selected source address, and gateway forwarding path", "verdict": "best", "outcome": "Source path tested", "explain": "Gateway reachability proves only the local hop; source selection and onward forwarding remain unverified.", "next": "policy"},
      {"label": "Change the target device mask to match VLAN 410", "verdict": "avoid", "outcome": "Unjustified endpoint change", "explain": "The device is in its stated /24 and already reachable from VLAN 318, so this change lacks supporting evidence."}
    ]},
    "policy": {"prompt": "Routing sends the host source toward the firewall, but policy has no rule for this management flow. What is the safe resolution?", "choices": [
      {"label": "Permit all traffic from VLAN 410 to the device subnet", "verdict": "avoid", "outcome": "Scope too broad", "explain": "The evidence supports a specific management flow, not unrestricted access from the whole VLAN."},
      {"label": "Request a narrowly scoped, approved SSH rule for the required source and device, then verify return traffic", "verdict": "best", "outcome": "Bounded path restored", "explain": "The rule matches the observed path and preserves least privilege while checking the response route."}
    ]}
  }
}
```

## Summary
- VLAN and MAC learning govern local Layer 2 forwarding.
- Prefixes, routes, and gateways determine the Layer 3 path.
- Network devices have distinct logical roles even when one product combines them.
- A topology diagram should be followed hop by hop across boundaries.
- Management access and user data forwarding depend on different network functions.
