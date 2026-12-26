---
id: gcpnet-l-014
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-2.3
lang: en
title: Troubleshoot NCC route propagation
summary: Diagnose missing or excessive routes across hub and spoke networks using filters, topology, and reachability
  checks.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
  title: NCC overview
  checked: '2026-12-13'
  expect:
  - export subnet routes to the hub
- url: https://docs.cloud.google.com/network-connectivity/docs/network-connectivity-center/how-to/working-with-hubs-spokes
  title: Create an NCC hub and spokes
  checked: '2026-12-13'
  expect:
  - Create a hub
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
A logistics company connects its warehouse VPC and central services VPC through an NCC hub. After a network cleanup, warehouse workloads can reach a database but cannot reach a shared DNS forwarder. The routing team sees both spokes as attached and needs to locate whether the fault is route export, import filtering, firewall policy, or DNS configuration.
:::

## What you need to know
### Troubleshoot by layers
NCC connectivity depends on more than spoke status. Begin by confirming that each spoke is active and attached to the intended hub. Confirm the backing VPC and project are correct. A spoke attached to a test hub does not exchange routes with the production hub, even when its display name looks similar.

Next, inspect route exchange. VPC spokes export subnet routes and import routes from their hub's spoke group. Export filters can narrow the prefixes advertised by a VPC spoke. Hybrid spokes have their own route import and export behavior. For site-to-site transfer, check that its participating hybrid spokes meet the common routing VPC constraint. These checks identify whether a route should be present before investigating packet handling.

### Distinguish route faults from service faults
A missing destination prefix points toward an export setting, import filter, incompatible route, or unadvertised source network. A present route with an unreachable next hop points toward the hybrid resource, BGP session, tunnel, or appliance path. A route and healthy next hop with dropped traffic suggests firewall policy, guest OS firewall, or service listener configuration. A successful IP connection with failed name resolution suggests DNS zone visibility, forwarding, or resolver policy.

The route table is the control plane view. Connectivity Tests help evaluate a path and identify configuration blockers. Network Topology provides a broader view of resources and connectivity. Neither removes the need to test from the right source project and network. Select a source VM that follows the same routes and firewall tags or service account as the affected workload. If the test uses a different identity or subnet, its result may not reproduce the incident.

### Control route scope
Route filters help prevent unrelated prefixes from propagating. Start with a known desired prefix list and compare it with the routes exported and imported by each spoke. Check for overly narrow masks, stale ranges after subnet expansion, and a prefix advertised by the wrong site. Keep a record of the intended route owner so two teams do not accidentally advertise the same destination with conflicting paths.

Monitoring should retain useful evidence. Capture the route, next hop, spoke state, Connectivity Test result, firewall decision, and timestamp. NCC topology can expose an unexpected connection pattern, but a diagram alone does not establish why a specific packet failed. Compare the incident time with tunnel or BGP events and route changes.

## How it works in practice
For the DNS incident, write down the failing client IP, DNS resolver IP, and query name. Confirm that the resolver's subnet is exported from the services VPC and imported into the warehouse VPC. Confirm that the warehouse's client subnet is visible to the resolver network for the return path. Check whether either VPC spoke has an export filter that excludes the client or resolver prefix.

From the warehouse workload's VPC, inspect effective routes for the resolver address. If no matching route exists, examine spoke export and import state first. If a route exists, record its destination prefix and next hop. Run a Connectivity Test using the warehouse VM as source and resolver IP as destination. Review each reported step, including route selection and firewall evaluation. Then use a permitted diagnostic query such as `dig @10.60.4.10 internal.example A` from a test instance in the same subnet. A timeout and an `NXDOMAIN` response imply different layers of failure.

If route exchange is missing, make a minimal change to the relevant spoke filter or route advertisement. Review the prefix and direction with the route owner. After the change, confirm route visibility in both VPCs, rerun Connectivity Tests, and query the resolver. If routes are present but the firewall denies UDP or TCP DNS traffic, update the narrow firewall rule through the normal approval process. Do not broadly allow all protocols between the VPCs as a diagnostic shortcut.

For excessive route propagation, identify the source spoke and the exact prefix in the receiving network. Narrow the export filter or correct the source advertisement. Verify that unrelated required prefixes remain. Capture before and after route output. This makes rollback precise and avoids hiding an outage behind an overbroad allow rule.

| Evidence | Likely layer | Next check |
|---|---|---|
| No destination route | Spoke export or import | Filters, prefix, hub association |
| Route present, bad next hop | Hybrid connectivity | BGP, tunnel, attachment, appliance |
| Route and next hop valid, test reports deny | Firewall policy | Rule priority, target, direction |
| IP path succeeds, name lookup fails | DNS | Forwarding, zone visibility, resolver |
| Only one workload fails | Workload context | Subnet, tags, identity, local firewall |

### Evidence and rollback discipline
A route issue can recur after a later subnet or spoke change. Preserve a minimal baseline of spoke state and effective routes for critical prefixes. Avoid recording credentials or sensitive payloads in the ticket. Record resource identifiers, route destinations, test endpoints, timestamps, and the change owner instead.

When the route is restored, ask the application owner to repeat the original failed operation. A network test that succeeds while the service still returns errors may indicate a listener, DNS, or application dependency outside the routing scope. Conversely, an application that happens to recover does not prove that an unintended broad route should remain. Remove temporary diagnostic changes after collecting evidence, and verify that approved paths still work.




### Confirming the operational outcome
For a change affecting several application teams, notify each route owner before the window and agree on a small set of representative test destinations. This avoids treating one successful VM probe as proof that every consumer is healthy. Keep the approved route list with the change, then compare it with the post-change state. If an unrelated prefix appears, stop rollout and identify its source before adding more configuration. A scoped review protects teams that share the same hub and makes the eventual audit trail understandable to an operator who did not attend the change meeting.

```oca-lab
{
  "id": "gcpnet-l-014-ncc-spoke-trace",
  "type": "branch",
  "title": "Trace the missing spoke route",
  "prompt": "Use the supplied operational evidence to select and verify a safe administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The prefix appears in the hub, but a reachability check marks a spoke segment blocked. What should be inspected?",
      "choices": [
        {
          "label": "Inspect the spoke effective route and the firewall rule at the blocked segment.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "The team can locate the blocked spoke segment.",
          "explain": "The hub view does not prove spoke applicability or permission."
        },
        {
          "label": "Delete and recreate the hub.",
          "verdict": "avoid",
          "outcome": "Working spokes may lose connectivity during the rebuild.",
          "explain": "The evidence localizes a spoke fault; rebuilding shared connectivity is unjustified."
        }
      ]
    },
    "resolution": {
      "prompt": "The spoke route applies, but firewall policy denies the intended flow. What is the next change?",
      "choices": [
        {
          "label": "Add another broad route to the destination.",
          "verdict": "avoid",
          "outcome": "The firewall denial still applies to the destination.",
          "explain": "A route cannot override a firewall denial."
        },
        {
          "label": "Add the narrow approved firewall allowance, then rerun the reachability check and workload test.",
          "verdict": "best",
          "outcome": "The retest checks the permitted flow at the former denial point.",
          "explain": "Route presence is established; the observed deny is the remaining supported cause."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google LLC."
}
```

:::warning Common pitfalls
- Stopping when the spoke reports active. Confirm the specific route and data path.
- Using a test source from another subnet. Match the affected workload's network context.
- Changing firewall rules before confirming route existence. A firewall cannot create a route.
- Treating an `NXDOMAIN` response like a packet timeout. They point to different DNS behaviors.
- Removing a broad prefix without checking dependent sites. Validate consumers before narrowing filters.
:::

:::predict A destination route appears in the hub, but the spoke VM fails and reachability marks a spoke segment blocked. What evidence should guide the next step?
Inspect the spoke effective route and the firewall rule at the blocked segment. Hub visibility does not prove spoke applicability or permission. Avoid editing hub filters until the failing segment is identified.
:::

:::exam-lens Exam focus
- Trace NCC route visibility through spoke exports and imports.
- Use route evidence and Connectivity Tests to isolate routing from policy failures.
- Recognize when a hybrid spoke's placement or backing resource affects propagation.
- Choose a narrow corrective action and verify both directions.
:::

## Summary
- A healthy spoke does not prove that a required prefix is propagated.
- Diagnose the route, next hop, firewall, and application layers in order.
- Connectivity Tests need a source that matches the real workload context.
- Route filters limit advertisement; firewall rules control permitted traffic.
- Preserve evidence and validate the affected application after a change.
