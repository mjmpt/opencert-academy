---
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
lang: en
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
id: gcpnet-l-011
objective_ids:
- gcp-nw-2.2
title: Select routes by destination, source, and routing policy
summary: Compare static, dynamic, and policy-based routes and apply route order and priority to a concrete packet
  path.
sources:
- url: https://cloud.google.com/vpc/docs/routes
  title: Routes
  checked: '2026-12-13'
  expect:
  - single destination prefix
  - policy-based routes are evaluated before any other type of route
- url: https://cloud.google.com/vpc/docs/policy-based-routes
  title: Policy-based routes
  checked: '2026-12-13'
  expect:
  - Policy-based routes don't support matching traffic based on port
  - unique priorities
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/overview
  title: Cloud Router overview
  checked: '2026-12-13'
  expect:
  - Border Gateway Protocol
---

:::brief Scenario
A media company sends application traffic from Google Cloud to two on-premises data centers. A new inspection appliance must receive a selected source subnet’s traffic, while other destinations continue over the preferred BGP link. A static default route was proposed as a quick fix, but it would redirect far more traffic than the ticket allows. The network engineer must select the narrowest suitable routing mechanism and prove the resulting path.
:::

## What you need to know

### Route components and scopes

A VPC route pairs one destination prefix with a next hop. The VPC has a distributed routing system rather than a customer-managed central router. Applicable routes are delivered to VM controllers, and updates propagate with eventual consistency. A route’s presence in the network does not mean every VM uses it: applicability and route evaluation matter. System-generated subnet routes provide local subnet reachability. Custom static routes express operator-defined destination paths. Dynamic routes are learned through Cloud Router using BGP and can vary by region and dynamic routing mode. Inspect the route’s next hop and effective applicability before changing it. The route table is defined at VPC level, although some routes apply selectively according to their type and configuration.

### Destination matching and route priority

For ordinary custom routes that compete for a destination, Google Cloud uses route selection rules that include destination specificity and priority. A more specific destination range can be selected over a less specific route. For routes with equivalent destination ranges and comparable route type, lower numeric priority indicates higher priority. Static and dynamic routes have different selection behavior and constraints, so do not reduce every route choice to a single number. Check the current routing order and the route type involved. A route with priority 100 is preferred over one with priority 200 when their destination and type conditions make them competitors. If one prefix is more specific, inspect the documented selection rules before assuming the numeric value decides the outcome.

### Dynamic routes and Cloud Router

Cloud Router exchanges routes with a peer router using BGP. It learns prefixes and can advertise subnet ranges or custom prefixes according to configuration. Dynamic routing mode determines whether learned dynamic routes are available in the region of the Cloud Router or across the VPC’s regions. Route advertisements and peer state should be checked when a hybrid path is missing. A static route can coexist with dynamic routes, but an operator must reason about prefix specificity, priorities, and next-hop reachability. A healthy BGP session alone does not prove that the desired prefix is advertised or installed for the source VM. Confirm the peer has announced the right CIDR, the Cloud Router accepted it, and the route applies where the workload runs.

### Policy-based route matching

Policy-based routes select traffic using criteria beyond destination address, including source address and protocol. They are evaluated before subnet routes and custom static or dynamic routes, after special routing paths. A policy-based route redirects matching packets to an internal passthrough Network Load Balancer. Its backend VMs need IP forwarding enabled. Policy-based routes do not match ports and do not use longest-prefix matching to choose among equal-priority matches. Google recommends unique priorities in a VPC to avoid ambiguous selection. Routes are not exchanged through VPC Network Peering or NCC, so they affect the configured VPC’s applicable traffic rather than becoming shared routing policy. The route can be scoped to VMs by network tags, or to supported attachment traffic, so test the intended applicability.

### Internal load balancer next hops

An internal passthrough Network Load Balancer can act as a next hop for supported static routes and as the target of policy-based route redirection. This provides a way to insert a network appliance or a pool of appliances into a path. Health checks and forwarding rule configuration determine backend availability, while the backend still must forward packets correctly. A route pointing to an internal address alone is not equivalent to a valid load balancer next hop. Confirm the referenced forwarding rule and network, backend reachability, IP forwarding setting, and return path. Asymmetric paths can cause stateful inspection devices to drop otherwise permitted flows. The appliance’s own firewall and forwarding configuration remain operational dependencies even after Google Cloud selects the correct route.

## How it works in practice

The company writes a narrow objective: traffic from `10.60.8.0/24` to a defined partner prefix must pass through inspection. Other sources must keep their BGP path. The engineer captures effective routes and checks Cloud Router advertisements for the partner prefix. The BGP session is established, but the prefix is missing, so the team corrects the advertised range before considering a broad static route.

For the selective inspection path, the team creates a policy-based route matching the approved source range, destination range, and protocol. It directs traffic to an internal passthrough Network Load Balancer. The route has a unique priority in the VPC and selects the intended VM tag applicability. Backend VMs have IP forwarding enabled. Since a policy-based route cannot filter on a TCP port, a firewall policy or appliance policy handles port-level restrictions. The route is not used as a security rule.

The test plan checks one matching source and one nonmatching source. It confirms the matching flow reaches the appliance, the nonmatching flow still follows the expected BGP route, and return traffic follows a compatible path. The team also tests appliance health failure and confirms the operational alert is visible. If an ordinary static route is used for a stable destination-only requirement, the team selects the smallest destination prefix that meets the need and checks priority against competitors.

The rollout starts on a test subnet. Because policy-based routes are not exported through peering, the network team checks whether traffic originates in the VPC where the policy is attached. It documents this boundary for connected project teams. Route updates can take time to reach VM controllers, so validation allows for propagation and uses a packet trace rather than immediately repeating create commands. The change record stores the intended packet selectors, current route table, load balancer health, and observed source and destination addresses.

## Comparison

| Route type | Match basis | Typical source | Key check |
|---|---|---|---|
| System subnet route | Destination subnet range | Created with subnet lifecycle | Is destination range part of an applicable subnet? |
| Custom static route | Destination prefix and configured next hop | Network administrator | Prefix specificity, priority, and next-hop health |
| Dynamic route | Destination prefix learned or advertised through BGP | Cloud Router | BGP state, advertisements, mode, and installed route |
| Policy-based route | Source, destination, protocol, and applicability | Network administrator | Unique priority and valid internal passthrough load balancer |

:::warning Common pitfalls
- Assuming an established BGP session guarantees the required prefix is advertised and installed.
- Adding a default static route to solve a problem limited to one destination prefix.
- Expecting a policy-based route to match on TCP or UDP port.
- Using equal priorities and relying on longest-prefix matching among policy-based routes.
- Expecting policy-based routes to be exchanged over peering or NCC.
- Ignoring return-path symmetry and IP forwarding on appliance backend VMs.
:::

:::predict The BGP session is established, but the partner prefix is absent from installed routes; should the team add a default static route?
No. Verify the peer advertisement and Cloud Router acceptance for the specific partner prefix, then confirm applicability to the source VM. An established session proves adjacency, not that this destination was advertised. A default route would redirect destinations beyond the approved range.
:::

:::exam-lens Exam focus
- Identify route type and applicability before comparing candidates.
- Distinguish route priority from destination prefix specificity.
- Know that policy-based routes precede subnet and custom routes and target an internal passthrough Network Load Balancer.
- Use BGP evidence to diagnose dynamic routing and verify route advertisements.
:::

## Summary

- VPC routes pair a destination prefix with a next hop.
- Static routes are configured, while dynamic routes depend on Cloud Router BGP exchange.
- Policy-based routes match source, destination, and protocol, not ports.
- Policy-based routing uses an internal passthrough Network Load Balancer and unique priorities.
- Test matching and nonmatching traffic, including return paths.
