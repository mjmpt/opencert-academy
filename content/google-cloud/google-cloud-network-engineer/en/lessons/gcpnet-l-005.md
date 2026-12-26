---
id: gcpnet-l-005
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.3
lang: en
title: Design hybrid links and controlled route exchange
summary: Choose resilient hybrid connectivity and constrain route exchange across Google Cloud, on-premises, and
  multicloud networks.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
  title: NCC overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - orchestration framework that simplifies network connectivity
  - exchange subnet routes
  - same routing VPC network
- url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
  title: Cloud VPN overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - VPN connection encrypts traffic traveling between the networks
  - only dynamic routing (BGP)
  - Only static (policy-based, route-based) routing
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/overview
  title: Cloud Router overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - BGP session management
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
A regional health services company is connecting its Google Cloud analytics VPC to two clinics and a second cloud provider. A primary private circuit carries routine traffic, while encrypted VPN paths provide recovery connectivity. The network team also wants selected sites to reach one another through Google Cloud, but must prevent route leaks and address overlap before enabling that path.
:::

## What you need to know

### Pick the connection by its job

Hybrid design begins with traffic requirements, not a product name. Cloud VPN provides site-to-site IPsec encryption between a peer network and a VPC. HA VPN supports dynamic BGP routing and redundant gateway interfaces. Classic VPN uses static routing and has a single interface. A VPN is suitable for encrypted connectivity across an IP network, including as a backup to another connection. It does not provide a client dial-in service or a route to the public internet.

Cloud Interconnect provides private connectivity to Google Cloud. Dedicated Interconnect uses a direct physical connection at a supported colocation facility. Partner Interconnect uses a supported service provider. Cross-Cloud Interconnect provides a managed physical connection to supported cloud providers. Select based on where the peer is, capacity and availability needs, and how the organization wants to procure and operate the circuit. If encryption is required over an Interconnect path, HA VPN over Cloud Interconnect places IPsec tunnels over VLAN attachments. Private transport and encryption are separate design properties.

Cloud Router exchanges routes using BGP for supported hybrid connections. It is a control-plane service, not a packet-forwarding appliance. Its BGP sessions learn and advertise prefixes; Google Cloud's network forwards packets according to installed routes. Therefore, a BGP session being established does not by itself prove that the correct prefix is advertised, imported, or selected.

### Addressing and route ownership

Build an address inventory for every VPC subnet, on-premises network, and connected cloud before creating links. Record owners, purpose, region, and planned growth. Overlap can make a destination ambiguous or prevent route exchange. Renumbering after applications depend on an address range is costly, so reserve ranges deliberately and test them against existing allocations.

For an HA VPN design, verify that both sides have compatible IP stack settings, that peer devices support BGP, and that redundant tunnels terminate on appropriately independent peer interfaces or devices. Advertise the intended prefixes consistently across redundant links. Use route priorities or BGP attributes according to the required preferred and failover paths. A lower preference should not accidentally make a recovery path carry normal traffic.

Maximum transmission unit (MTU) planning matters when traffic crosses encapsulating links. VPN and other overlays add headers, reducing the payload that fits in a packet. Establish a supported path MTU across every segment and test large transfers, not only small health checks. If path MTU discovery is blocked, large requests can stall while small probes pass. Document the effective end-to-end value and account for encapsulation rather than copying the LAN setting blindly.

### Use Network Connectivity Center intentionally

Network Connectivity Center (NCC) organizes connectivity resources as spokes attached to a hub. VPC spokes can exchange subnet routes. Hybrid spokes can represent HA VPN tunnels, Interconnect VLAN attachments, or Router appliance VMs. The hub can connect VPC networks to external networks and can support site-to-site connectivity when configured for the appropriate use case.

Route exchange is controlled. A VPC spoke exports subnet ranges to the hub and imports routes according to the hub and spoke configuration. Hybrid spokes can use export and import filters. Filters are a safety boundary: they help restrict what a site advertises into the hub and what it learns from other spokes. A connected hub does not mean every route is automatically appropriate for every site.

A hybrid spoke has consistency requirements. Its resources must be of the same connectivity type, use one routing VPC network, and be in one region. The connectivity resources and routing VPC must be in the same project as the spoke. If site-to-site data transfer is enabled, the participating hybrid spokes must use the same routing VPC network. These constraints affect project boundaries and regional design before implementation.

### Compare patterns

| Pattern | Route behavior | Useful when | Design check |
|---|---|---|---|
| HA VPN | Encrypted IPsec with BGP | Secure site-to-site path or backup | Redundant peer and tunnel design |
| Dedicated or Partner Interconnect | Private connectivity with Cloud Router route exchange | Predictable private access to Google Cloud | Circuit location, provider, capacity, and failover |
| NCC with VPC and hybrid spokes | Controlled route exchange across attached networks | Multiple sites and VPCs need an intentional hub topology | Spoke constraints, filters, and transitivity requirements |
| Router appliance spoke | Appliance-managed routing through NCC | A supported virtual network appliance must participate | Appliance health, route exchange, and same-VPC rules |

## How it works in practice

The company has an analytics VPC in `us-central1`, clinic networks in two locations, and a second-cloud VPC. The network team first inventories ranges and finds no overlap with the proposed Google subnet ranges. It documents which prefixes each site should advertise, and which remote prefixes each site needs. The clinic prefixes are allowed into the hub; a lab range is explicitly excluded.

For the primary path, the team provisions the selected Interconnect service and VLAN attachments, then configures Cloud Router BGP sessions with the peer routers. It checks learned routes and advertised routes on both ends. The team tests reachability in both directions and confirms the intended route is selected. It separately establishes redundant HA VPN tunnels for encrypted backup. The VPN configuration uses BGP so route changes can follow tunnel availability. The peer-side configuration and Google Cloud advertisements are reviewed together.

Next, the operator creates an NCC hub and adds the VPC and hybrid spokes. Before enabling site-to-site transfer, the team verifies that participating hybrid spokes use the required common routing VPC. It applies route filters so the analytics network receives only clinic and application prefixes. The team does not assume that a prefix visible in a BGP session is already reachable through every spoke. It inspects route exchange and tests specific source and destination pairs.

A practical change record might contain the following checks:

```text
[ ] VPC, clinic, and peer-cloud ranges have no overlap
[ ] Cloud Router advertises only approved prefixes
[ ] BGP sessions are established on primary and backup paths
[ ] Preferred path and failover behavior match the design
[ ] NCC spokes satisfy type, region, VPC, and project constraints
[ ] Import and export filters exclude lab and management ranges
[ ] Large-packet tests confirm expected path MTU
[ ] Return path exists for every approved flow
```

During a maintenance exercise, the team shuts down the primary BGP session in a controlled window. It observes route withdrawal, validates that the backup route becomes usable, and restores the session. A one-way ping is not sufficient evidence. The test should include application probes in both directions and logs or route state from each boundary. After restoring service, the operator confirms the preferred path returned and records any convergence time observed, without treating that observation as a universal service guarantee.

:::warning Common pitfalls
- **Treating a BGP session as proof of end-to-end reachability.** Check advertised and learned prefixes, route selection, firewall policy, and return routes.
- **Assuming Interconnect encrypts traffic.** Decide whether encryption is required and design HA VPN over Interconnect when appropriate.
- **Mixing resource types in one hybrid spoke.** Keep each spoke's backing connectivity resources consistent with the documented type requirement.
- **Enabling site-to-site transfer before checking the routing VPC.** Confirm participating spokes meet the common VPC constraint.
- **Ignoring address overlap until rollout.** Compare all connected ranges in a central inventory before choosing subnet allocations.
- **Testing only small packets.** Validate large payload behavior and MTU across encapsulated paths.
:::

:::predict A branch has two VPN tunnels, but both terminate on one on-premises router. Does this meet the logistics company’s stated requirement for resilience to a router failure?
No. Two tunnels do not remove their shared router failure domain. Document the required failure scenarios, add independent termination and path diversity where required, inspect BGP route behavior, and test failover while observing both forward and return routes.
:::

:::exam-lens Exam focus
- Select a hybrid connectivity pattern from requirements for encryption, private transport, routing, and redundancy.
- Distinguish HA VPN dynamic routing from Classic VPN static routing.
- Explain Cloud Router's role in BGP route exchange.
- Plan address ranges and route filters to avoid overlap and unintended propagation.
- Recognize NCC hybrid spoke constraints and site-to-site data transfer requirements.
:::

## Summary

- Cloud VPN, Interconnect, and NCC solve different parts of a hybrid architecture.
- HA VPN uses IPsec and BGP, while Cloud Router exchanges routes rather than forwarding packets.
- NCC hubs and spokes make route exchange explicit, and filters limit propagation.
- Address inventory, MTU, return paths, and failover tests belong in the design phase.
- Site-to-site NCC designs have VPC and spoke constraints that should be checked before deployment.
