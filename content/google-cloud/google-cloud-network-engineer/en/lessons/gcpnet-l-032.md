---
id: gcpnet-l-032
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.4
lang: en
title: Resolve NCC route propagation and transitivity gaps
summary: Trace route advertisements across hybrid spokes and separate NCC site-to-site transfer from VPC peering
  and ordinary hub connectivity.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
  title: NCC overview
  checked: '2026-12-13'
  expect:
  - site-to-site data transfer
  - dynamic routes whose next hops are a hybrid spoke
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/route-exchange
  title: Route exchange
  checked: '2026-12-13'
  expect:
  - route exchange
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
A manufacturing company connects a plant and a logistics site to Google Cloud through separate hybrid links. Each site reaches a cloud application, but traffic between the two external sites fails. The team assumed that attaching both links to a hub automatically enabled transit. The repair requires checking the intended NCC feature, route advertisements, VPC scope, and return path.
:::

## What you need to know

### Connectivity is not the same as route propagation

NCC organizes connectivity through hubs and spokes, but each spoke still has a specific backing resource and route behavior. VPC spokes exchange subnet routes. Hybrid spokes represent supported external connectivity resources. A topology diagram that shows both spokes connected to one hub is not enough to prove every desired prefix is advertised to every remote router.

Site-to-site data transfer enables a specific route propagation pattern. For hybrid spokes in one routing VPC, dynamic routes with hybrid spoke next hops can be advertised to an on-premises network by BGP sessions of other hybrid spokes in that VPC. This allows external sites to communicate through the cloud network when the route and policy design supports it.

The feature has scope rules. Participating site-to-site spokes must use the same routing VPC. Their resources must satisfy hybrid spoke placement rules as well. If the sites use different routing VPCs, first redesign the network scope or use a different supported connectivity architecture. Do not expect a static route on a remote device to make NCC propagate a dynamic route that is not eligible for advertisement.

### Keep peering and NCC concepts distinct

VPC Network Peering provides connectivity between peered VPC networks, but it does not provide general transitive routing through a peer. If network A peers with B and B peers with C, do not infer that A can transit through B to reach C. NCC is a separate connectivity framework with its own supported spoke types and route exchange controls.

This distinction helps troubleshoot common diagrams. Identify whether the path depends on VPC peering, NCC VPC spokes, hybrid spokes, or site-to-site transfer. Each mechanism has its own route visibility and constraints. A hybrid site route visible in one BGP session does not prove another peer learned it.

### Trace both directions

For each flow, record source prefix, destination prefix, ingress link, expected next hop, and return route. Then examine the NCC hub's spoke status, the routing VPC, and the route tables at both sites. On BGP peers, verify received and advertised routes. On the VPC side, inspect effective routes and firewall policy.

Look for overlapping prefixes before investigating metrics. If two sites advertise the same prefix, the network cannot unambiguously route to both destinations. Resolve address planning first. Then confirm that the remote peers accept the intended advertisements and that no route policy filters them.

### Use an evidence-based change

Change one route propagation setting at a time. Capture current routes, implement the approved adjustment, and compare the resulting route tables. Test a controlled connection from each direction. If a route appears but traffic still fails, examine firewall policy and workload health rather than repeatedly changing BGP configuration.

For a router appliance spoke, confirm that the appliance itself forwards packets and advertises the expected prefixes. NCC attachment does not automatically configure vendor-specific routing inside a VM. Maintain the appliance's software, interfaces, and route policy under its normal change process.

## How it works in practice

The plant and logistics sites each connect through a hybrid spoke in `shared-transit`. The team verifies that both spokes use the same routing VPC and that their resources meet type, project, and regional constraints. It enables site-to-site data transfer on the participating spokes, then confirms that the plant prefix is advertised through the logistics BGP session and vice versa.

The change ticket lists expected routes before and after the change:

```text
Plant:     10.70.0.0/16
Logistics: 10.80.0.0/16
Cloud app: 10.90.4.0/22
Expected plant routes: 10.80.0.0/16, 10.90.4.0/22
Expected logistics routes: 10.70.0.0/16, 10.90.4.0/22
```

The operator inspects NCC spoke status and the VPC effective routes. The site router owner checks BGP received and advertised routes. A test host in each site initiates an approved connection to a service in the other site. The service owner confirms the return path and firewall allowance.

If the plant learns the cloud subnet but not the logistics subnet, inspect whether the logistics hybrid spoke participates in the supported site-to-site transfer configuration. If both routes are present but the connection times out, check return routing and policy. This sequence narrows the failure without broad route advertisements.

Keep a before-and-after capture of the route tables at both sites. Include the peer address, prefix, next hop, and route source where the platform exposes them. These details help distinguish a route that was never advertised from one that was received and rejected by a local import policy. If the remote peer applies prefix lists, compare those rules with the approved route inventory rather than changing them from memory.

The cloud change should have a rollback criterion. For example, stop the rollout if a site learns an unapproved prefix or if a previously stable route disappears. Restore the last approved spoke and route policy, then verify both control-plane route state and a representative application flow. A rollback is not complete merely because the console shows the earlier configuration. The remote BGP tables and return path must also return to the expected state.

Document limitations discovered during testing. A successful ping can prove basic IP reachability but not application availability, and a failed ping might reflect an intentional policy. Use the protocol and endpoint that represent the real service, with the service owner aware of the test. This keeps route troubleshooting focused on evidence that maps to the user's impact.

| Symptom | First evidence to inspect | Likely area |
| --- | --- | --- |
| Cloud routes absent at a site | NCC spoke status and BGP advertisements | Spoke configuration or route exchange |
| One site route absent at another | Site-to-site transfer and shared VPC scope | NCC eligibility or route policy |
| Route exists, packets fail | Return route, firewall decision, workload listener | Data plane or application path |
| Duplicate destinations appear | Prefix inventory at both sites | Address overlap and route selection |

```oca-lab
{
  "id": "gcpnet-l-032-site-route-branch",
  "title": "Resolve the missing site route",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Plant learns 10.90.4.0/22 but not logistics 10.80.0.0/16. Plant uses shared-transit; logistics uses site-transit. What should the operator verify first?",
      "choices": [
        {
          "label": "Add a broad firewall allow from plant to logistics and assume the hub will propagate the missing route.",
          "verdict": "avoid",
          "outcome": "A firewall edit cannot create the absent advertisement",
          "explain": "The missing prefix is a control-plane visibility issue. A firewall allow cannot make an ineligible dynamic route appear and may widen access without resolving the path."
        },
        {
          "label": "Compare hybrid spoke routing VPC scope and site-to-site transfer eligibility, then capture both BGP route tables.",
          "verdict": "best",
          "next": "flow",
          "outcome": "The route exchange scope is tested directly",
          "explain": "The route evidence and different routing VPCs point to spoke eligibility. Confirm the supported shared routing VPC requirement and compare received and advertised prefixes before changing firewall policy."
        }
      ]
    },
    "flow": {
      "prompt": "After scope is corrected, both BGP peers show the expected prefixes, but the service test still times out and the destination has no return route to the plant. What is the next action?",
      "choices": [
        {
          "label": "Enable every available route advertisement from both sites to force convergence.",
          "verdict": "avoid",
          "outcome": "Unscoped advertisements add risk without evidence",
          "explain": "The intended prefixes already appear. Broadening advertisements can expose unrelated networks and does not repair the missing return route."
        },
        {
          "label": "Inspect the return route and effective firewall decision for the exact test tuple, then repeat a service-level test.",
          "verdict": "best",
          "outcome": "Troubleshooting moves from propagation to the data path",
          "explain": "Both advertised prefixes are now present, so the remaining evidence points to return routing or policy. Test both directions before declaring the application restored."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- Assuming a hub automatically makes every attached route transitive. Enable and validate the intended route exchange feature.
- Treating VPC Network Peering as a transit router. Use a supported NCC or hybrid design for transit requirements.
- Checking only the cloud route table. Confirm what each external BGP peer sends and receives.
- Ignoring asymmetric return paths. Trace both source-to-destination and destination-to-source routes.
- Broadening advertisements to mask a missing prefix. Correct the scoped route policy and verify approved prefixes.
:::

:::predict Plant BGP is established and the plant receives cloud prefix 10.90.4.0/22, but not logistics prefix 10.80.0.0/16. The logistics spoke is attached to the same hub, yet its routing VPC is `site-transit`; plant uses `shared-transit`. Is the leading explanation an application firewall, a missing site-to-site route exchange, or ordinary VPC peering transitivity?
The differing routing VPCs are the strongest evidence for an ineligible site-to-site transfer arrangement. Confirm spoke type and scope, then compare advertised and received BGP prefixes at both peers. Firewall policy becomes the leading explanation only after the route is present and the test flow is denied or fails beyond routing. A shared hub diagram does not make VPC peering transitive. Resolve the supported routing scope and recheck both directions before changing application rules.
:::

:::exam-lens Exam focus
- Explain what site-to-site data transfer changes about dynamic route advertisements.
- Recognize the shared routing VPC requirement for participating hybrid spokes.
- Avoid inferring transitivity from VPC peering or a hub diagram alone.
- Troubleshoot route visibility separately from firewall and application behavior.
:::

## Summary

- A hub attachment does not by itself prove end-to-end route propagation.
- Site-to-site transfer advertises eligible hybrid routes through other hybrid BGP sessions.
- Participating spokes must meet the shared routing VPC requirement.
- VPC peering is not general transitive routing.
- Inspect routes in both directions before changing policy or testing applications.
