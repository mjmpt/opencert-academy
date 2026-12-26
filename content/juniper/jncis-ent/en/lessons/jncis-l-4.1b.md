---
id: jncis-l-4.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-4.1]
lang: en
title: "Routing instances, RIB groups, load balancing and filter-based forwarding concepts"
summary: "Explain routing instances and their tables, RIB groups that copy routes between tables, Junos load balancing, and filter-based forwarding."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/topics/concept/routing-instances-overview.html
    title: "Routing Instances Overview (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Routing Instances"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/example/logical-systems-filter-based-forwarding.html
    title: "Example: Configuring Filter-Based Forwarding on Logical Systems (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Filter-Based Forwarding"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-policy/topics/concept/firewall-filter-overview.html
    title: "Firewall Filter Overview (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Firewall Filters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two customers share one provider edge router but must never see each other routes, a third traffic class needs equal cost paths spread across two links, and a fourth class must exit through a specific forwarding table regardless of the main table best route. The ticket asks the engineer to explain routing instances, RIB groups, load balancing, and filter-based forwarding as four separate tools before any configuration is written.
:::

## What you need to know

### Core ideas for this ticket

**Routing instances**: A routing instance is a separate routing table set on one device, identified by name and type. The default instance holds the main inet.0 and inet6.0 tables. Virtual router, VRF, forwarding, and other types create additional tables with their own interfaces, protocols, and routes. Customers and VPNs use instances for isolation, and Junos shows instance tables as name.inet.0 in route output. Instance means a separate table set on the same device.

**RIB groups**: A RIB group, configured under routing-options rib-groups, imports routes from listed tables into the tables that reference the group. Interfaces in an instance import interface routes from inet.0 through rib-groups, and protocols join groups per interface. Without the import, a forwarding instance used for steering cannot resolve directly connected next hops even when its static routes look correct. Rib-groups copy routes between tables.

**Load balancing in Junos**: By default Junos installs one best next hop per prefix in the forwarding table. A forwarding-table export policy with a load-balance action installs equal cost next hops as a unilist, and the PFE spreads flows across them by hash. The CLI word per-packet is historical: forwarding is per flow, so packets of one flow keep one path and order is preserved in practice. Load-balance export installs equal next hops together.

### How the pieces fit together

**Per-flow hashing**: Flow hashing uses fields such as source and destination addresses and ports plus protocol to pick a member link or next hop. All packets of a flow hash alike, so a single large flow uses one path while many flows spread across paths. Uneven flow sizes therefore leave links unevenly loaded even when hashing works exactly as configured. One flow, one path; many flows, spread load.

**Filter-based forwarding**: Filter-based forwarding steers packets by filter match instead of by the receiving instance best route. An input firewall filter term matches criteria such as source address, then applies an action that selects a forwarding routing instance. The packet then looks up the forwarding instance table, typically a static default through a chosen next hop, and exits there. FBF moves the packet to another table by filter.

**Instance types that matter**: Forwarding instances hold only a forwarding table and no interfaces of their own, which suits steering targets. Virtual router instances behave like full routers with interfaces and protocols. VRF instances carry route distinguisher and target import and export behaviour for VPNs. Picking the type decides which statements the CLI accepts, so the type is part of the design, not decoration. Type decides interfaces, protocols, and steering role.

### Reading output and choosing safely

Use one packet walk to keep the four tools apart. A packet arrives on an interface bound to a routing instance, so the lookup happens in that instance table and never in a neighbour customer table. Within one table, several equal routes can reach the forwarding table at once only when load balancing policy exports them as a unilist, and the PFE hashes flows across the next hops. A RIB group is the quieter mechanism behind the scenes: it copies selected routes from one table into others, which is how interface routes reach a forwarding instance used by filter-based forwarding. Filter-based forwarding is the steering step: an input firewall filter matches the packet and redirects it into a named forwarding instance, whose table then chooses the exit. Each tool answers a different question: instance is which table, rib-group is how tables share, load balancing is how equal next hops split, and filter-based forwarding is how a packet is moved between tables. Exam options swap those questions freely, so answer the one asked.

Apply the distinctions in this order. Instance means a separate table set on the same device. Rib-groups copy routes between tables. Load-balance export installs equal next hops together. One flow, one path; many flows, spread load. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Create a rib-group importing inet.0 interface routes, a forwarding instance with a static default, and an input filter that steers one source range into that instance, then verify the table and filter counters.

```text
set routing-options rib-groups fbf-group import-rib inet.0
set routing-instances steering instance-type forwarding
set routing-instances steering routing-options static route 0.0.0.0/0 next-hop 192.0.2.2
set firewall family inet filter send-steering term bulk from source-address 198.51.100.0/24
set firewall family inet filter send-steering term bulk then routing-instance steering
set firewall family inet filter send-steering term rest then accept
set interfaces ge-0/0/1 unit 0 family inet filter input send-steering
show route table steering.inet.0
show firewall filter send-steering
```

The rib-group import is what makes the steering instance usable: without imported interface routes, the static default next hop cannot resolve on the directly connected link. The forwarding instance holds its own inet.0 table with the static default through 192.0.2.2, separate from the main table best route. The input filter on ge-0/0/1.0 matches the bulk source range and selects the steering instance for those packets, while the rest term accepts everything else into normal processing. Verification reads the steering table for the imported and static routes and the filter counters for matched packets. Load balancing would be a separate forwarding-table export policy on equal cost routes in the main table, and leaving it out here is deliberate: steering by source is not the same problem as splitting equal routes. Exam options reward naming which of those four tools solves the stated symptom.

### Comparison

| Tool | Question it answers | Visible in |
|---|---|---|
| Routing instance | Which table does lookup use | show route table name.inet.0 |
| RIB group | How do tables share routes | Import-rib list |
| Load balancing | How equal next hops split | Forwarding table unilist |
| Filter-based forwarding | How packets change tables | Filter term and counter |

:::warning Common pitfalls
- **Placing customer interfaces in the default instance.** Tables then share routes the design meant to isolate.
- **Steering into a forwarding instance with no rib-group import.** Its next hops fail to resolve.
- **Reading show route as proof of load balancing.** The forwarding table unilist is the proof.
- **Expecting one flow to spread across paths.** Hashing pins a flow to one member.
- **Applying an FBF filter on the wrong interface or direction.** Packets never meet the term that steers them.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Instance means a separate table set on the same device.
- Use the evidence field that proves the step you changed: Load-balance export installs equal next hops together.
- Reject options that fix the wrong layer when the output points here: One flow, one path; many flows, spread load.
- Sequence observation, one change, commit, and fresh verification: Type decides interfaces, protocols, and steering role.
:::

:::predict Packets from the designated source reach the forwarding instance, but its default route is inactive with an unresolved next hop; the main table has a connected route for that next hop. What table evidence separates a steering-filter fault from a route-sharing fault?
The packet has already reached the forwarding instance, so the filter match is working for this case. Inspect the forwarding instance table for the connected interface route needed to resolve the static next hop, then check whether the relevant RIB group imports that route and is attached at the proper protocol or interface. A main-table route alone does not make the next hop resolvable in another table.
:::

## Summary

- Routing instances: Instance means a separate table set on the same device.
- RIB groups: Rib-groups copy routes between tables.
- Load balancing in Junos: Load-balance export installs equal next hops together.
- Per-flow hashing: One flow, one path; many flows, spread load.
- Filter-based forwarding: FBF moves the packet to another table by filter.
- Instance types that matter: Type decides interfaces, protocols, and steering role.
