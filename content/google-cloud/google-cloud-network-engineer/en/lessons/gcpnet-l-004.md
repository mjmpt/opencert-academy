---
id: gcpnet-l-004
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.2
lang: en
title: Plan MTU and network appliance insertion
summary: Preserve packet delivery across links with different MTUs and place inspection appliances deliberately.
origin: ai-draft
sources:
- url: https://cloud.google.com/vpc/docs/mtu
  title: VPC MTU overview
  checked: '2026-12-13'
  expect:
  - default MTU of 1,460 bytes
- url: https://cloud.google.com/vpc/docs/routes
  title: VPC routes
  checked: '2026-12-13'
  expect:
  - next hop
  - route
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
A media company reports that small API requests pass between Google Cloud and its data center, but large file transfers stall after a VPN redesign. A separate security ticket asks that selected traffic pass through a managed inspection appliance before reaching a legacy segment. The network team must check packet sizing and routing symmetry before changing production paths.
:::

## What you need to know

### MTU is an end-to-end property
The maximum transmission unit (MTU) (MTU) describes the largest packet that a network interface or path can carry at a given layer without fragmentation. A packet that fits on one segment may exceed a later segment's limit. Encapsulation adds overhead, so tunnels can reduce the payload size available compared with the underlay. The practical path MTU is constrained by the smallest relevant segment along the route.

Google Cloud VPC networks have a configurable MTU, subject to documented supported values and constraints. The selected value must be compatible with connected resources and any external network or tunnel. Check the current MTU documentation before changing it because supported behavior can vary by connectivity type and product. Do not assume that increasing the VPC setting increases the capacity of an on-premises router, VPN path, virtual appliance, or application endpoint.

Symptoms of an MTU mismatch can be deceptive. Short requests may work while larger transfers hang. Some traffic succeeds because the sender performs path MTU discovery, while other traffic stalls when the required feedback is blocked or mishandled. TCP behavior can mask the problem through retransmission. UDP applications may fail differently. Use packet captures or platform diagnostics where permitted, and compare effective MTUs across the full path rather than making an arbitrary reduction.

### Change MTU with a path inventory
Before selecting a value, list the path components: source interface, VPC network, subnet, tunnel or attachment, customer edge, firewall or appliance, destination interface, and application. Record encapsulation and configured MTU at each point. Validate the applicable Google Cloud documentation for the chosen connection type and confirm values with the peer network team. If one device cannot support the chosen value, the design must accommodate that limit or use another path.

A safe change includes a maintenance window, baseline measurements, representative packet-size tests, and rollback criteria. Test both directions because return traffic can traverse a different route. Confirm application behavior after network-level checks. A ping that passes is not sufficient proof that bulk traffic works. Also avoid changing MTU globally to solve one workload's issue without understanding the impact on every attached service.

### Appliance insertion and routing behavior
A network virtual appliance can inspect or transform traffic when a design intentionally routes packets through it. In Google Cloud, next-hop routes and policy-based routes are mechanisms that can direct selected traffic toward an appliance or other supported next hop. The route choice must match the source, destination, protocol, priority, and deployment model. Confirm the current feature constraints for the resource used as next hop.

Appliance insertion is not just a route-table edit. The appliance needs appropriate interfaces, IP forwarding behavior, capacity, health monitoring, and return-path design. A stateful firewall may drop a response if it bypasses the appliance or enters a different instance without synchronized state. A single appliance creates a failure point unless the deployment has an approved high-availability design. Maintenance procedures must account for route changes and established sessions.

Use the narrowest policy that meets the inspection requirement. Policy-based routing can select traffic based on packet attributes, while static routes influence destination reachability more broadly. Their precedence and applicability matter. Review how a route interacts with existing subnet routes and dynamic route sources. Do not assume that a more specific-looking rule will win without checking the documented selection behavior.

### Avoid accidental loops and black holes
An appliance can accidentally send traffic back to a route that points to itself, creating a loop. A route can also point to an unavailable next hop, causing a black hole. Before rollout, diagram both forward and return paths and identify the route source at each hop. Use isolated test ranges where possible. Verify forwarding and health behavior, then introduce the policy gradually with monitoring and a rollback path.

When traffic is asymmetric, stateful inspection is especially sensitive. If a request crosses an appliance but the response returns directly, the appliance may not see the complete session. If both directions traverse appliances but different uncoordinated instances, one may not know the connection state. Design symmetry where required or use a product and architecture that supports the intended topology.

## How it works in practice

For the stalled transfer, the engineer records the sender and receiver interfaces, VPN encapsulation, VPC MTU, customer edge MTU, and any intermediate inspection devices. They compare those values to current product documentation, then run approved tests with increasing packet sizes from both ends. They capture whether oversized packets are fragmented, dropped, or trigger path feedback. The team changes only the component shown to be incompatible and repeats application-level transfer tests during the window.

For appliance insertion, suppose a group of application clients must reach a legacy destination through an inspection tier. The design owner documents the intended flow:

```text
application subnet -> selected route or policy -> healthy inspection appliance
                  -> legacy destination
legacy response    -> inspection appliance -> application subnet
```

The review checks that the appliance can forward traffic, has sufficient capacity, receives both directions, and has a health-based failover plan. Routes are tested in a staging environment before production. Logs and flow observations confirm that the selected traffic crossed the inspection tier while unrelated traffic retained its intended path. If the appliance fails, the documented response is either fail closed or fail open according to the security requirement; the choice must be explicit.

During implementation, the team captures route state before and after the change, validates a permitted test connection, observes packet size and retransmissions, and confirms the destination's application health. They keep rollback criteria concrete: restore the prior route selection if the approved health check fails, if asymmetric return traffic appears, or if transfer performance breaches the agreed threshold. Afterward, the owner updates the network diagram and operational runbook.

## Comparison

| Mechanism or decision | Best fit | Key validation |
|---|---|---|
| Adjust compatible MTU settings | Path components support a common packet size | Test the full bidirectional path and application traffic |
| Static route to an appliance | Destination-based forwarding is appropriate | Confirm route selection and return path |
| Policy-based route | Only selected traffic should use an appliance | Verify match conditions, priority, and supported next hop |
| Direct route around inspection | Inspection is not required for that flow | Confirm the exception is approved and documented |

```oca-lab
{
  "id": "mtu-appliance-review",
  "type": "branch",
  "title": "Review the media transfer path",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "Small requests pass; large transfers stall across a VPN. The inspection appliance records only one direction. Choose the next review action.",
      "choices": [
        {
          "label": "Measure path MTU and tunnel overhead and compare both directions through the inspection appliance.",
          "verdict": "best",
          "outcome": "The team can distinguish packet size limits from asymmetric routing.",
          "explain": "A one-sided capture makes appliance asymmetry plausible, while size-dependent failure supports an MTU hypothesis. Gather both forms of evidence before changing production.",
          "next": "confirm"
        },
        {
          "label": "Reduce the sender MTU and close the incident without checking the return path.",
          "verdict": "avoid",
          "outcome": "The missing direction remains unexplained.",
          "explain": "A smaller MTU might mask one symptom while leaving the missing return path unresolved."
        }
      ]
    },
    "confirm": {
      "prompt": "Both directions now traverse the appliance, and the measured path MTU is lower than the sender assumes. What should the change record require before closure?",
      "choices": [
        {
          "label": "Accept small request success as proof that large transfers and appliance return routing are fixed.",
          "verdict": "avoid",
          "outcome": "Large transfers remain untested.",
          "explain": "Small requests do not validate path MTU for large transfers, and they do not prove symmetric appliance routing."
        },
        {
          "label": "Record both-direction appliance evidence and the measured path MTU, then require a controlled large-transfer retest.",
          "verdict": "best",
          "outcome": "The handoff records both the path correction and the size limit.",
          "explain": "The measurements support two distinct causes; preserve both in the change record and verify the repaired end-to-end flow."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google."
}
```

:::warning Common pitfalls
- **Increasing only the VPC MTU.** The smallest connected link still constrains the path.
- **Testing only small packets.** Validate large transfers and the actual application protocol.
- **Routing through an appliance in one direction.** Stateful inspection may fail on asymmetric traffic.
- **Ignoring forwarding and health checks.** A route to an unready appliance can black-hole traffic.
- **Changing broad route behavior for a narrow flow.** Scope and test the policy against known destinations.
:::

:::predict Small requests pass across the redesigned VPN, but large transfers stall. The VPC MTU is 1460 bytes and the appliance sees only one direction of the test flow. Which two findings should guide the change review?
Treat the symptoms as evidence for both an end-to-end MTU mismatch and asymmetric appliance routing. Compare effective MTU and tunnel overhead across every segment, then confirm both directions traverse the intended appliance and return path. Change one controlled variable at a time and retest small and large flows.
:::

:::exam-lens Exam focus
- Trace a packet-size problem across tunnel and network boundaries.
- Recognize why small packets can pass while large transfers fail.
- Select route or policy mechanisms for intentional appliance insertion.
- Evaluate return-path symmetry, health, capacity, and failure behavior.
:::

## Summary

- End-to-end MTU is bounded by the components on the path, including tunnel overhead.
- Test both directions and use application-relevant packet sizes.
- Appliance insertion depends on route selection, forwarding, health, and return traffic.
- Stateful inspection often requires symmetric flows or a topology designed for state sharing.
- Make fail-open or fail-closed behavior explicit before a production change.
