---
id: gcpnet-l-026
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.2
lang: en
title: Operate Classic VPN and plan a safe HA migration
summary: Operate Classic VPN and plan a safe HA migration.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
  title: Cloud VPN overview
  checked: '2026-12-13'
  expect:
  - Only static (policy-based, route-based) routing
- url: https://cloud.google.com/network-connectivity/docs/vpn/how-to/creating-ha-vpn
  title: Create an HA VPN gateway to a peer VPN gateway
  checked: '2026-12-13'
  expect:
  - Make sure that your peer VPN gateway supports Border Gateway Protocol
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
A manufacturing site still uses a Classic VPN with static routes. A new audit asks for clearer failover behavior, but the site cannot tolerate a rushed gateway replacement. The engineer must understand Classic VPN routing modes and stage an HA VPN migration without confusing route exchange with encrypted tunnel state.
:::

## What you need to know

### What Classic VPN provides

Classic VPN is the earlier Cloud VPN gateway type. Google Cloud's comparison describes Classic VPN as supporting static policy-based and route-based routing. It has a 99.9 percent SLA. Its external IP address and forwarding rules are created as part of the gateway setup. HA VPN differs: it uses dynamic BGP, Google-assigned interface addresses, and supports a higher documented SLA for qualifying topologies. These differences affect the routing architecture and migration plan.

A policy-based VPN defines local and remote traffic selectors. Those selectors describe which traffic is eligible for the IPsec connection. A route-based arrangement uses routes to direct eligible traffic through a tunnel, subject to the gateway and tunnel configuration supported by the deployment. These modes are not BGP. Routes and selectors both need review because a packet can fail to enter a tunnel when the source or destination does not match the configuration, even if the gateway resource exists.

### Classic versus HA decisions

Do not infer that Classic VPN is unsuitable merely because it is older. It may be operating within its documented design and an organization may have a separate availability plan. The decision to migrate should come from a need for dynamic routing, a supported HA topology, IPv6 capabilities, or a refreshed architecture. Compare the routing protocol, peer capabilities, IP address dependencies, route advertisement boundaries, and maintenance constraints. HA VPN requires a peer that supports BGP. A peer that only supports static selectors cannot participate in the same HA VPN BGP design without a peer-side upgrade or different architecture.

A migration typically creates new resources alongside the old gateway. This allows tunnel and route checks before traffic moves. It also creates a risk of duplicate or competing routes. Plan whether the peer will advertise the same prefix over both paths, which route preference will win, and how the old path will be withdrawn. Do not rely on undocumented assumptions about route priority. Define the desired route behavior in both Google Cloud and the remote network, and stage the change with a test prefix or isolated workload where possible.

| Attribute | Classic VPN | HA VPN |
|---|---|---|
| Routing | Static policy-based or route-based | Dynamic BGP through Cloud Router |
| Google gateway IP setup | Create external addresses and forwarding rules | Google assigns gateway interface addresses |
| Peer requirement | Compatible IPsec peer | Peer must support BGP for the documented setup |
| Availability design | Classic topology, documented 99.9 percent SLA | Two-interface topology can qualify for 99.99 percent SLA |
| Migration concern | Existing selectors and static routes | ASN, BGP sessions, advertised and learned prefixes |

### Review the existing state

Inventory the Classic VPN gateway, tunnel, peer address, forwarding rules, traffic selectors, static routes, firewall rules, and any monitoring or alerting. Identify the actual application flows. A route table entry can exist without proving the peer accepts the return traffic. Record local and remote CIDRs and whether the peer uses policy selectors, route-based forwarding, or both. Ask the remote operator for the corresponding configuration. The migration plan must account for both sides.

Then define the target HA arrangement. Choose the VPC and region, local ASN, remote ASN, peer gateway interfaces, tunnel count, and prefixes to exchange. Avoid changing the existing peer configuration until the new tunnel endpoints and route policy are agreed. If the peer is a managed service, confirm that it supports the required tunnel topology and BGP features before creating production resources.

## How it works in practice

A plant network has a Classic VPN to a Google Cloud VPC. The site advertises no BGP routes. A static route directs 10.92.0.0/16 through the Classic tunnel, and the peer has a selector for 10.40.0.0/16. The project team proposes HA VPN because it wants automatic route exchange and a second peer path.

First, the engineer documents the current source and destination ranges, tunnel status, route table, and production dependencies. Next, the peer team confirms two interfaces and BGP support. The cloud team provisions the HA VPN gateway, external peer resource, Cloud Router, and tunnels in parallel with the existing path. Each tunnel receives an independent BGP session. The teams configure a narrow test prefix or a nonproduction range to confirm route exchange. They verify the Cloud Router learned route and the VPC dynamic route, then verify the remote route table.

Before cutover, the change owner states exactly how the production prefix will move. For instance, the peer may announce a dedicated test range first, then announce the production range after the cloud route and firewall policy are verified. The team confirms the old static route will not unexpectedly remain preferred for the same destination. It also checks return traffic. If both directions use different paths, stateful firewalls or selectors may reject the flow.

The change window includes a stop condition: if the expected BGP session or route is absent, do not withdraw the Classic path. If application probes fail, remove only the new test advertisement and return to the known route. After production traffic is confirmed on HA VPN, retain the Classic path for an agreed observation period if policy permits. Then withdraw its static route and remove old resources through a separate reviewed step. This makes rollback concrete rather than relying on recreating the previous tunnel under pressure.

### Operational checks

Use tunnel status to confirm IPsec negotiation. Use Cloud Router status to confirm BGP establishment. Inspect learned and advertised routes to confirm the intended prefix set. Check the VPC route table to confirm a usable path exists. On the peer, inspect its route table and selectors. Finally, run an application test from representative source and destination networks. Record timestamps and the observed route so that a later incident can compare the post-change state with the approved design.

For a Classic-only environment, keep the same layered method. Confirm the local and remote selectors or route-based ranges, verify the external address and forwarding rule configuration, and ensure the static route points to the intended tunnel. Check that firewall rules on both networks allow the tested protocol. A status check must be paired with traffic evidence. If a tunnel is down, first confirm endpoint addresses and IKE parameters, then inspect peer reachability and negotiated security parameters using the device's supported diagnostics.

:::warning Common pitfalls
- **Assuming Classic VPN has BGP because Cloud Router exists.** Classic VPN supports static routing modes; Cloud Router's BGP role is optional in that context.
- **Changing the peer before the replacement path is ready.** Build and test the new design while retaining the current working path.
- **Leaving duplicate routes without a preference plan.** Decide which route should carry traffic and how the old route will be removed.
- **Testing only one traffic direction.** Verify return routing and selectors as well as the forward path.
- **Treating a successful IPsec tunnel as a completed migration.** Check route exchange or static routes, firewall policy, and application health.
- **Deleting the old gateway in the same cutover step.** Separate traffic migration from cleanup so rollback remains available.
:::

:::predict A Classic VPN inventory shows a healthy tunnel and static route, while a migration proposal assumes the same route behavior will appear automatically after moving to HA VPN. Is that assumption sufficient for approval?
No. A healthy Classic VPN tunnel and its static route describe current state, not the target HA VPN routing design. Inventory peer configuration, address ranges, route ownership, and application dependencies. Plan the HA VPN gateways, tunnels, Cloud Router and BGP exchange, then validate routes in both directions during a controlled migration. Keep the existing path available until the new path and rollback criteria are verified.
:::

:::exam-lens Exam focus
- Identify the static routing nature of Classic VPN and the BGP requirement for HA VPN.
- Compare the gateway address and forwarding-rule responsibilities.
- Plan a staged migration with explicit route ownership and rollback.
- Diagnose the difference between tunnel establishment and usable application reachability.
:::

## Summary

- Classic VPN supports static policy-based and route-based routing.
- HA VPN uses Cloud Router BGP and a peer capable of BGP.
- A migration changes routes and peer configuration as well as gateway resources.
- Keep the existing path until the replacement tunnel, routes, and application traffic are verified.
- Separate cutover from cleanup to preserve a clear rollback path.
