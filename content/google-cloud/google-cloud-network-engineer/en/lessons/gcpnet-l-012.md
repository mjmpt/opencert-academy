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
id: gcpnet-l-012
objective_ids:
- gcp-nw-2.2
title: Apply route priority and internal load balancer next hops safely
summary: Resolve competing routes, choose internal load balancer next hops, and validate both forward and return
  traffic.
sources:
- url: https://cloud.google.com/vpc/docs/routes
  title: Routes
  checked: '2026-12-13'
  expect:
  - routing order
  - eventually consistent design
- url: https://cloud.google.com/vpc/docs/policy-based-routes
  title: Policy-based routes
  checked: '2026-12-13'
  expect:
  - backend VM instances
  - IP forwarding enabled
  - unique priorities
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/overview
  title: Cloud Router overview
  checked: '2026-12-13'
  expect:
  - Border Gateway Protocol
---

:::brief Scenario
An online retailer has redundant Cloud VPN tunnels to a data center and a pair of inspection appliances behind an internal passthrough Network Load Balancer. After a maintenance change, one workload subnet reaches the data center directly and bypasses inspection. The incident team must explain the route choice, restore the intended path, and preserve the backup route without redirecting unrelated workloads.
:::

## What you need to know

### Read the route table in context

Start with the packet: source VM, source address, destination address, protocol, and relevant network tag. Then list every applicable route and its type. A VPC route is not selected by looking only at its priority column. Route order places policy-based routes before subnet and custom routes, while special paths have their own treatment. Among ordinary custom routes, destination specificity and priority influence selection. Dynamic routes also depend on learned prefixes and routing mode. Record why a candidate applies or does not apply. This turns “the route is wrong” into a testable hypothesis about one packet. The same destination can follow different paths for different sources when policy-based route applicability differs.

### Static and dynamic alternatives

A static route is useful for a stable destination path that the network team intentionally controls. It remains configured until changed and can point to supported next-hop types. Dynamic routing through Cloud Router is useful when peers advertise changing prefixes or redundant hybrid links should exchange reachability. BGP route advertisements, learned routes, and dynamic routing mode determine what reaches workloads. A backup BGP path can be retained with route attributes or priorities appropriate to the topology. Do not create a static route that masks a dynamic path without understanding failover. A manually maintained route may outlive the reason it was created and direct traffic into a failed appliance or obsolete network.

### Load balancer as next hop

An internal passthrough Network Load Balancer can provide a next hop for eligible static routes and policy-based routes. Its forwarding rule and backend configuration form part of the routing dependency. For appliance insertion, backend VMs need IP forwarding enabled so they can process forwarded packets. Health checks determine whether backends are considered healthy, but health does not validate firewall policy, forwarding behavior, or return routing. The inspection appliance must pass permitted traffic and send responses through a compatible path. Validate network tags and route scope so unrelated workloads do not enter the inspection path unexpectedly. For stateful devices, both directions must traverse a compatible inspection path or session state can be lost.

### Priority and ambiguity

Lower numeric route priority means greater preference where priority is the relevant tie-breaker. However, policy-based routing has a special rule: it does not use longest-prefix matching when multiple equally prioritized policy routes match. A packet can match multiple policy-based routes, and equal priorities can lead to selection by an internal algorithm. Assign unique priorities to policy-based routes in the VPC and make match conditions intentionally non-overlapping where possible. For conventional route competition, compare route type, destination prefix, and documented priority behavior together. A numerically smaller priority should not be assumed to override a policy-based route evaluated earlier. Be precise about which routing phase is being compared when explaining an observed path.

### Change validation and rollback

Before rollout, capture route state, BGP peer status, route advertisements, load balancer health, and a baseline trace. Use a test VM with the intended tag and source range. Confirm the forward packet reaches inspection, the destination responds, and the return packet follows the expected path. Test a nonmatching workload too. Define rollback as restoration of the previous route or policy configuration, not an improvised second default route. After changes, wait for distributed route updates to propagate and re-check. Keep the incident record tied to exact route names, priorities, prefixes, and test results. A rollback is safe only when it restores known behavior and does not disable a separate hybrid backup.

## How it works in practice

The incident engineer finds two relevant facts. A broad dynamic route covers the data center prefix, and a policy-based route was created for a tagged workload subnet. The policy route has a unique priority but applies only to IPv4 TCP traffic from the intended source range. The appliance load balancer is healthy, while one backend VM lacks IP forwarding. Route selection is therefore not the only failure: the expected packet reaches the policy next hop but is not forwarded correctly by that backend. The team corrects appliance configuration through the approved change path and retests before changing route priority.

The engineer confirms that the internal passthrough load balancer forwarding rule is the configured next hop and the backend VMs have required forwarding behavior. Firewall rules allow the appliance’s necessary traffic. The appliance has a route to the data center destination and a return route to the source subnet. A trace from a matching test VM reaches the appliance; a second trace from an untagged VM continues through the normal hybrid route. The team checks connection state at the appliance so that successful forward delivery is not mistaken for full bidirectional service.

If policy route criteria overlap, the team assigns distinct priorities and narrows the source or destination ranges. It does not rely on a more specific prefix to resolve equal-priority policy routes. If the requirement were simply to send all traffic for a fixed destination range through a stable next hop, a static route could be the simpler control. If the destination set changes with the data center, Cloud Router BGP may be more appropriate. The decision depends on whether traffic selection is destination-only or depends on packet source and protocol.

The team preserves the redundant VPN route and validates failover with the primary path unavailable in a controlled test. It checks the learned destination prefix and route selected after convergence. The ticket captures the previous route table, corrected backend setting, successful forward and return tests, and rollback command. This evidence helps operations distinguish route-selection defects from an unhealthy appliance or missing return path. It also prevents a later operator from “fixing” the incident with a broad route that masks the actual backend fault.

## Comparison

| Requirement | Better fit | Verification |
|---|---|---|
| Stable destination prefix needs a fixed next hop | Custom static route | Prefix, next-hop support, priority, and health |
| Hybrid peer advertises changing destination prefixes | Cloud Router dynamic route | BGP peer, advertised and learned prefixes, routing mode |
| Select traffic using source and protocol as well as destination | Policy-based route | Applicability, unique priority, internal passthrough load balancer |
| Inspect forwarded packets | Load balancer next hop with forwarding appliance backends | Backend health, IP forwarding, firewall, and symmetric return path |

```oca-lab
{
  "id": "gcpnet-l-012-route-return",
  "type": "branch",
  "title": "Resolve the inspected route path",
  "prompt": "Use the supplied operational evidence to select and verify a safe administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The request uses the inspection next hop, but replies bypass the stateful appliance. What comes first?",
      "choices": [
        {
          "label": "Lower every VPC route priority.",
          "verdict": "avoid",
          "outcome": "Traffic to unrelated destinations may move as well.",
          "explain": "This can redirect unrelated destinations."
        },
        {
          "label": "Compare effective forward and return routes, then align the return path with the approved inspection design.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "The review identifies the bypass on the return path.",
          "explain": "The observed fault is asymmetry, not a missing forward route."
        }
      ]
    },
    "resolution": {
      "prompt": "After correction, how should the owner close the change?",
      "choices": [
        {
          "label": "Test a representative request and reply, confirm both traverse the intended path, and record effective routes and appliance health.",
          "verdict": "best",
          "outcome": "Both directions now pass through inspection in the client test.",
          "explain": "A two-way test proves the behavior involved in the incident."
        },
        {
          "label": "Confirm only that a route entry exists.",
          "verdict": "avoid",
          "outcome": "Forwarding remains untested despite the route entry.",
          "explain": "Entry presence does not prove applicability or forwarding."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google LLC."
}
```

:::warning Common pitfalls
- Reading numeric priority without checking route order and type.
- Assuming a healthy load balancer proves appliance forwarding is configured correctly.
- Forgetting that a return route can bypass a stateful appliance and break a session.
- Using equal policy-based route priorities and expecting prefix specificity to decide.
- Replacing a dynamic route with a broad static route that prevents intended failover.
:::

:::predict The request crosses the inspection appliance, but replies bypass it and stateful sessions fail. What should the change owner validate?
Compare effective forward and return routes, then align the return path with the approved inspection design. The request already reaches the intended next hop, so changing forward priority again does not address the observed asymmetry.
:::

:::exam-lens Exam focus
- Analyze the candidate route against source, destination, protocol, tags, and route type.
- Compare static routing, Cloud Router BGP, and policy-based routing by the information each uses to choose a path.
- Verify the internal passthrough load balancer and its backend forwarding configuration.
- Check forward and return paths and test matching and nonmatching sources.
:::

## Summary

- Route priority is interpreted with route type, scope, and destination specificity.
- Policy-based routes are evaluated before ordinary custom routes.
- Internal passthrough load balancers can direct packets to inspection backends.
- Healthy backends still require forwarding, firewall, and return-path configuration.
- Keep a tested backup path and a concrete rollback plan.
