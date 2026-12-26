---
id: gcpnet-l-013
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-2.3
lang: en
title: Connect VPC networks with NCC spokes
summary: Plan hub and spoke route exchange, inspect filters, and validate Network Connectivity Center reachability.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
  title: NCC overview
  checked: '2026-12-13'
  expect:
  - Network Connectivity Center (NCC) is an orchestration framework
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
A regional health network has separate VPCs for its claims application, analytics platform, and a newly acquired clinic. A change request asks the network team to connect them without adding a mesh of individual peerings. The team must define route exchange deliberately and confirm the participating projects and ranges before production traffic moves.
:::

## What you need to know
### Hub and spoke roles
Network Connectivity Center (NCC) uses a global hub as a central management resource. Spokes attach network resources to that hub. A VPC spoke represents a VPC network and allows subnet routes to be exchanged with other VPC spokes in the hub. VPC spokes can reference networks in another project, including another organization, when the required permissions and configuration are in place. The hub is global, while the connected resources retain their own regions and project ownership.

A hub is not a replacement for subnet planning. Two VPCs with overlapping address ranges cannot communicate reliably just because both are attached. Before creating spokes, inventory primary and secondary subnet ranges, imported dynamic routes, and existing peerings. Include ranges used by Pods, private services, and on-premises networks. Record who owns each range and which teams may advertise it.

### Route exchange and filters
VPC spokes export subnet routes to the hub and import subnet routes and dynamic routes from the hub. NCC supports route exchange among VPC spokes and hybrid spokes. Export filters restrict which subnet ranges a VPC spoke advertises. Filters are a control on route visibility. They are not firewall rules and do not authorize an application protocol. Use firewall policy and workload identity controls for traffic authorization.

A route can be visible yet unusable. Check whether a more specific route exists, whether the next hop is healthy, and whether firewall rules permit the flow in both directions. Return routing matters. A successful request path with a missing response route still appears as an application timeout. For multi-project designs, check route import and export settings on the correct spoke, not only the hub name.

### Hybrid spokes and topology
Hybrid spokes can contain a set of like connectivity resources, such as HA VPN tunnels, VLAN attachments, or router appliance VMs. Their resources must use the same routing VPC and region, and a single hybrid spoke cannot mix resource types. NCC topology can help operators understand the connected networks and route relationships. Treat topology as an operational view, then verify the route table and data path from the affected workload.

Site-to-site data transfer has additional placement constraints. When it is enabled, the participating hybrid spokes must use the same routing VPC network. A design that works for site-to-cloud access may therefore need adjustment before it can relay traffic between two external sites. Review these constraints before enabling transfer during a maintenance window.

## How it works in practice
For the clinic onboarding, the network engineer first captures the existing VPC names, project IDs, subnet CIDRs, and owners. The claims VPC uses `10.40.0.0/16`, analytics uses `10.60.0.0/16`, and the clinic VPC uses `10.80.0.0/16`. The on-premises clinic router advertises `172.20.0.0/16`. The team confirms no overlap with Pod or service ranges and approves the intended flows.

The engineer creates or selects a hub in the network administration project, then creates a VPC spoke for each participating network. The console workflow is Network Connectivity Center, Hubs, select the hub, Add spokes, choose VPC network, and select the backing VPC. For repeatability, the same change can be made with the supported `gcloud network-connectivity spokes create` command after checking its flags in the installed CLI reference. Do not copy a command from a different spoke type: a VPC spoke and a hybrid spoke require different backing resources.

After attachment, inspect each spoke's state and export configuration. Start with only the required subnet ranges where policy requires least route exposure. Confirm the clinic's hybrid spoke advertises the expected on-premises route and that the VPC spoke imports it. Check the effective routes from a test VM in the claims network. Then run a Connectivity Test for the source and destination IPs, followed by a controlled application probe on the approved port. Record route visibility, firewall decision, and probe result separately.

A useful change record includes the pre-change route inventory, hub and spoke identifiers, approved prefixes, filter changes, test source and destination, and rollback step. Rollback should remove or disable the new spoke or restore its prior filters. Do not delete the hub if unrelated teams share it. A maintenance operator should first identify other attached spokes and confirm ownership.

| Design choice | Use it when | Check before rollout |
|---|---|---|
| VPC spoke | Exchanging subnet routes among VPC networks | CIDR overlap, export and import scope |
| Hybrid spoke | Connecting VPN, Interconnect, or router appliances | Same resource type, region, and routing VPC |
| Export filter | Limiting which subnet prefixes enter the hub | Required destinations remain reachable |
| Firewall policy | Allowing or denying traffic between workloads | Both directions and intended protocols |

### Operational ownership and change safety
Cross-project spokes make ownership particularly important. The network team that owns the hub may not own every subnet, so a change should identify both the requester and the network administrator who can approve route visibility. Use a peer review to compare the requested prefixes with the approved inventory. In a regulated environment, preserve a short before-and-after record that an auditor can map to a change ticket. This is useful even when the change is reversible because route propagation can affect workloads outside the immediate project.

Test from a nonproduction VM first when the address plan permits it. Confirm the destination responds only on its intended service port, then compare the outcome with a Connectivity Test. A successful test demonstrates the selected path under the test conditions. It does not certify every source identity, protocol, or destination in the VPC. Keep the scope of the conclusion explicit in the handoff.



:::warning Common pitfalls
- Attaching a spoke and assuming every route is automatically useful. Verify exported and imported prefixes in the affected VPC.
- Treating route filters as security policy. Apply firewall controls separately and test the application flow.
- Ignoring overlapping ranges. Resolve address conflicts before expecting reliable route selection.
- Mixing VPN tunnels and VLAN attachments in one hybrid spoke. Group compatible backing resources as the product requires.
- Checking only forward reachability. Verify the return route and firewall decision too.
:::

:::predict Both VPC spokes are attached to the hub, but a workload cannot reach the other spoke subnet. What should be checked first?
Check that the relevant subnet route is exported and imported through the hub and that spoke configuration permits the exchange. Attachment alone does not establish visibility of this particular route.
:::

:::exam-lens Exam focus
- Distinguish the global hub from the spoke and its backing network resource.
- Predict which subnet routes VPC spokes exchange and how export filters constrain them.
- Identify placement requirements for hybrid spokes and site-to-site transfer.
- Separate route propagation from firewall authorization and application testing.
:::

## Summary
- NCC centralizes connectivity orchestration through hubs and attached spokes.
- VPC spokes exchange subnet routes, subject to configuration and filters.
- Hybrid spokes group compatible VPN, Interconnect, or appliance resources.
- Route visibility does not prove that the data path or firewall permits a flow.
- Validate prefixes, return paths, and application probes after a controlled change.
