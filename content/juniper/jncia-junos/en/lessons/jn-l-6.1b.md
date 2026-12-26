---
id: jn-l-6.1b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-6.1]
lang: en
title: "Routing instances and static versus dynamic routing, with OSPF basics"
summary: "What a routing instance is and which types exist, how instances keep routing tables apart on one device, when to use static or dynamic routing, and how a basic OSPF configuration is built and checked on Junos."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/topics/concept/routing-instances-overview.html
    title: "Routing instances overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["routing instance"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/static-routing/topics/topic-map/config_static-routes.html
    title: "Configuring static routes (Juniper documentation)"
    checked: 2026-11-24
    expect: ["static route"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/bgp/topics/concept/routing-protocols-default-route-preference-values.html
    title: "Default route preference values (Juniper documentation)"
    checked: 2026-11-24
    expect: ["static"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A conference center runs one pair of Junos routers for three networks: corporate staff, event guests and building systems (cameras, door controllers, HVAC). The security officer's audit finding is blunt: "Guest devices can reach the building systems subnet." At the same time, the network has grown from two to eleven subnets, and each new subnet means editing static routes on four devices, which caused two outages last quarter. The network lead wants two changes: separate routing domains on the same hardware, and a dynamic protocol for the corporate network. This lesson explains routing instances, the trade-off between static and dynamic routing, and the OSPF basics needed for the second change.
:::

## What you need to know

### What a routing instance is

A **routing instance** is a separate routing domain inside one Junos device. It has its own routing table, its own interfaces and its own routing protocol configuration. Interfaces placed in an instance belong to it alone, and routes learned there stay there. The default instance, often called the master instance, uses `inet.0`. Other instances get tables named after them, such as `GUEST.inet.0`.

Because tables are separate, a guest host cannot reach the building systems network unless someone deliberately leaks routes between instances. Junos has tools for controlled leaking, such as RIB groups and instance import policies, but by default there is no route between instances.

### Instance types

| Instance type | Use |
|---|---|
| `virtual-router` | A separate Layer 3 routing domain on one device, without VPN signaling. Fits guest, lab or management separation |
| `vrf` | A Layer 3 VPN routing instance with route distinguishers and route targets, used by service providers and large enterprises |
| `forwarding` | Filter-based forwarding: a firewall filter sends selected traffic to a different table |
| `virtual-switch` | A separate Layer 2 bridging domain on platforms that support it |

For the conference center, `virtual-router` instances for GUEST and BUILDING are the simple fit.

### Static routing

A static route is a route you configure by hand under `routing-options static`. It has preference 5 by default.

Strengths: no protocol traffic, no CPU for route calculation, fully predictable, easy to read. Weaknesses: it does not adapt. If a link fails, the static route stays until its next hop becomes unreachable on a directly connected interface, and a failure further away is invisible. Every new subnet means manual edits on every device that needs to reach it.

Static routes fit stub sites with one exit, default routes toward a provider, and small, stable networks.

### Dynamic routing

Dynamic routing protocols exchange reachability information between routers and recalculate paths when something changes.

- **Interior gateway protocols** (IGPs) such as OSPF and IS-IS run inside one organization. They learn the whole topology and choose the lowest-cost path.
- **BGP** exchanges routes between organizations, or between large parts of one network, and applies policy at scale.
- **RIP** is a simple distance-vector protocol, now rare outside small or legacy networks.

Strengths: automatic reaction to failures, no manual edits for new subnets, scale. Costs: CPU and memory, protocol traffic, more to learn and troubleshoot, and a need for good design.

| Factor | Static | Dynamic |
|---|---|---|
| Configuration effort | Grows with every subnet and device | Mostly once per interface |
| Reaction to failures | Only for directly connected next hops | Automatic, network-wide |
| Resource use | None | CPU, memory, bandwidth |
| Predictability | Very high | Depends on design |
| Best fit | Stub sites, defaults, small networks | Growing or redundant networks |

### OSPF basics on Junos

OSPF routers form **neighbor adjacencies** on shared links, exchange link-state advertisements, and each runs the shortest path first calculation. Networks are grouped into **areas**; area 0 (`0.0.0.0`) is the backbone. On Junos you enable OSPF per interface inside an area. The loopback interface is usually added as **passive**, so its address is advertised but no neighbors are formed on it. The router ID is normally set explicitly to the loopback address.

## How it works in practice

### Separating guest and building systems

```text
set routing-instances GUEST instance-type virtual-router
set routing-instances GUEST interface ge-0/0/5.0
set routing-instances GUEST interface ge-0/0/6.0
set routing-instances GUEST routing-options static route 0.0.0.0/0 next-hop 198.51.100.1
set routing-instances BUILDING instance-type virtual-router
set routing-instances BUILDING interface ge-0/0/7.0
```

GUEST has its own internet line on `ge-0/0/6` and a default route in `GUEST.inet.0`. BUILDING has no default route at all. Neither table has routes to the other.

### OSPF for the corporate network

```text
set routing-options router-id 10.255.0.1
set protocols ospf area 0.0.0.0 interface ge-0/0/1.0
set protocols ospf area 0.0.0.0 interface ge-0/0/2.0
set protocols ospf area 0.0.0.0 interface lo0.0 passive
```

### Verifying

```text
user@cc-rtr1> show route instance
user@cc-rtr1> show route table GUEST.inet.0
user@cc-rtr1> show ospf neighbor
Address          Interface              State     ID               Pri  Dead
10.1.1.2         ge-0/0/1.0             Full      10.255.0.2       128    36
user@cc-rtr1> show ospf interface
user@cc-rtr1> show route protocol ospf
user@cc-rtr1> ping 10.70.0.10 routing-instance GUEST
```

The ping to a building systems address from the GUEST instance fails, which closes the audit finding. Neighbors in state **Full** show working OSPF adjacencies, and new corporate subnets now appear in `inet.0` as `[OSPF/10]` routes with no static edits.

### Worked diagnostic: a successful ping can test the wrong routing table

The guest and building interfaces are assigned to `GUEST.inet.0` and `BUILDING.inet.0`, while the default table remains `inet.0`. A technician runs `ping 10.70.0.10` from the router and sees a response, then concludes that guest isolation failed. Before changing routes, confirm the source routing instance used by the test. The documented guest test is `ping 10.70.0.10 routing-instance GUEST`; the lesson's expected result is failure because GUEST has no route to BUILDING. Also inspect `show route table GUEST.inet.0` and the interface assignments. A test from the master table proves only that the master table can reach the address. Routing instances separate routing; they are not packet-inspection firewalls, so apply additional controls if the design needs them.

:::predict A ping from the router reaches `10.70.0.10`, but the command omitted a routing-instance. Guest interfaces are assigned to `GUEST.inet.0`, which has only its own default route. What should the technician verify before declaring isolation broken?
Repeat the check with `ping 10.70.0.10 routing-instance GUEST` and inspect `GUEST.inet.0` plus its interface membership. The original ping used the default table and does not demonstrate guest reachability. If the instance-scoped test fails as expected, the routing separation works; use packet filters or security policy for inspection controls.
:::

:::warning Common pitfalls
- **Expecting instances to be isolated firewalls.** They separate routing, not inspection. Add filters or security policies where traffic must be controlled.
- **Forgetting to move the interface.** An interface not listed under the instance stays in the master instance.
- **Testing from the wrong table.** `ping` without `routing-instance` uses `inet.0`. Add the instance name to test from inside it.
- **Using static routes for a growing, redundant network.** Each change becomes manual work and a chance for errors.
- **Not making the loopback passive in OSPF.** It still works, but sending hellos on an interface with no neighbors is pointless and adds clutter.
- **Mixing up instance types.** `vrf` needs VPN parameters; for simple separation, use `virtual-router`.
:::

:::exam-lens Exam focus
- Explain what a routing instance is and name common instance types.
- Pick `virtual-router` for separating routing domains on one device.
- Compare static and dynamic routing and choose one for a situation.
- Recognize basic OSPF configuration on Junos: area, interface, passive loopback.
- Identify routing instance tables by name, such as `GUEST.inet.0`.
:::

## Summary

- A routing instance is a separate routing table with its own interfaces and protocols.
- `virtual-router` separates Layer 3 domains; `vrf` is for Layer 3 VPNs.
- Instance routes live in `<name>.inet.0`, separate from `inet.0` unless leaked on purpose.
- Static routes are simple and predictable but do not adapt; dynamic routing adapts and scales at a cost.
- OSPF on Junos is enabled per interface in an area, with the loopback usually passive.
- `show ospf neighbor` should show Full; `ping ... routing-instance` tests from inside an instance.
