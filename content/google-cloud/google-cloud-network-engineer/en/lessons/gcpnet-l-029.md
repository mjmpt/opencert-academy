---
id: gcpnet-l-029
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.4
lang: en
title: Build hybrid connectivity with Network Connectivity Center
summary: Model hybrid links as NCC spokes, then validate their routing VPC, region, resource type, and advertised
  routes before connecting sites.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
  title: NCC overview
  checked: '2026-12-13'
  expect:
  - An NCC hub is a global resource
  - All connectivity resources must use the same routing VPC network
- url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/route-exchange
  title: Route exchange
  checked: '2026-12-13'
  expect:
  - Network Connectivity Center (NCC) lets you manage network connectivity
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
A regional healthcare provider has a data center, a recovery site, and a Google Cloud application VPC. The network team wants both sites to reach cloud services and to exchange routes through a centrally managed hub. A change review finds that one proposed spoke combines an HA VPN tunnel with an Interconnect attachment. The design must be corrected before route exchange is enabled.
:::

## What you need to know

### Hub and spoke roles

Network Connectivity Center (NCC) is a connectivity orchestration framework. A hub is the central global resource; spokes associate connectivity resources with that hub. A hub can have spokes in multiple regions. The hub does not replace the underlying transport. VPN tunnels, Interconnect VLAN attachments, or router appliance virtual machines still provide the actual connectivity.

VPC spokes exchange subnet routes between VPC networks. Hybrid spokes represent external connectivity and can be backed by HA VPN tunnels, Cloud Interconnect VLAN attachments, or router appliance VMs. The distinction matters during design. A VPC spoke connects cloud networks to the hub. A hybrid spoke brings an external network connection into the hub's topology.

### Hybrid spoke constraints

The resources within one hybrid spoke must be of the same connectivity type. Several HA VPN tunnels can belong to a spoke, but a VPN tunnel and VLAN attachment cannot be mixed in the same spoke. They can still be represented by separate spokes on the hub when other constraints are met.

Resources in a hybrid spoke must use the same routing VPC network and be in one region. The connectivity resources and routing VPC must also be in the project that contains the hybrid spoke. These constraints are easy to miss when separate teams own transport and hub configuration. Confirm the project, region, and VPC with each owner before creating the spoke.

Router appliance VMs let an organization use a supported network virtual appliance as the hybrid connectivity resource. They are useful when the existing network design requires appliance-based routing. They remain subject to the hybrid spoke structure. A VM is not a shortcut around route exchange or VPC scope requirements.

### Route exchange and site-to-site transfer

With VPC and hybrid spokes on a hub, NCC supports any-to-any connectivity across those spokes, subject to routes and policies in the environment. Site-to-site data transfer addresses another need: external sites connected through hybrid spokes can exchange traffic through the Google Cloud network. When enabled, dynamic routes whose next hops are hybrid spokes can be advertised by other hybrid spokes' BGP sessions in that VPC.

There is a key scope condition. Hybrid spokes using site-to-site transfer must use the same routing VPC network. Their underlying connectivity resources therefore need to be in a common project. This is not a general permission for arbitrary transit between every attached network. Check route import and export behavior, address overlap, firewall policy, and the intended traffic path independently.

### Plan the packet path

Start with the packet path. Identify the source site, destination prefix, transport, routing VPC, and BGP session that should advertise the prefix. Then map each transport to its own spoke. This makes incompatible resources visible before configuration.

Next establish ownership. The central network team may own the hub, while site teams own VPN gateways or attachments. Define who can create spokes and who approves route propagation. A successful spoke attachment does not prove that the remote router accepts the advertised prefix or that firewall policy allows application traffic.

Finally, check transitivity assumptions. VPC Network Peering does not become a general transit fabric just because a peer is also attached elsewhere. NCC's hub-and-spoke model is the deliberate connectivity mechanism. Confirm the resource type and route exchange feature rather than inferring reachability from a diagram.

## How it works in practice

The provider has two HA VPN tunnels in `us-central1` attached to the same routing VPC and project. The cloud team creates a hybrid spoke for those tunnels. An Interconnect attachment in the same region uses a separate spoke because its resource type differs. The second site uses its own BGP peer and advertises only approved site prefixes.

Before a change, capture the intended inventory:

```text
hub: enterprise-hub
spoke: dc-vpn-us-central1
project: net-prod
routing VPC: hybrid-core
region: us-central1
resource type: HA VPN tunnels
site prefixes: 10.44.0.0/16, 10.45.0.0/16
```

Use the Google Cloud console's Network Connectivity Center page to inspect the hub and spokes, or use the documented NCC `gcloud` commands for the resource types in the design. First confirm that each tunnel is healthy and attached to the expected VPC. Then inspect the spoke's status and route exchange. On the remote router, confirm that only approved cloud and site prefixes appear in the BGP table.

The change plan should state expected routes in both directions. The data center should learn the application subnet, while the application VPC should learn the data center prefix. A route visible in one direction does not establish a symmetric path. Check return routing before testing an application connection.

Treat the spoke inventory as a deployment contract. If a link is replaced or moved, update the project and region records before changing the hub attachment. A stale inventory can leave a spoke pointing at an unexpected transport, making incident ownership unclear. Keep the hub owner, site owner, and service owner in the change review so that route intent and application impact are reviewed together.

### Comparison

| Design element | Purpose | Important check |
| --- | --- | --- |
| VPC spoke | Connects a VPC to the NCC hub | Confirm exported subnet ranges and route exchange |
| HA VPN hybrid spoke | Represents VPN connectivity to an external network | Keep resources in one region, VPC, project, and type |
| Interconnect hybrid spoke | Represents a VLAN attachment to an external network | Use a separate spoke from VPN resources |
| Router appliance hybrid spoke | Uses a VM appliance for routing connectivity | Validate appliance routes and its VPC placement |

```oca-lab
{
  "id": "gcpnet-029-ncc-hybrid-spoke-design",
  "type": "branch",
  "title": "Separate NCC hybrid transports",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "An active NCC hybrid spoke contains an HA VPN tunnel and an Interconnect VLAN attachment. What should the network team do before enabling the intended route exchange?",
      "choices": [
        {
          "label": "Keep the mixed spoke because active status proves both resource types are supported together.",
          "verdict": "best",
          "outcome": "Separate NCC hybrid transports: start decision 2 meets the evidence requirement",
          "explain": "Active status is not proof that the mixed resource-type design meets the documented spoke constraint.",
          "next": "validate"
        },
        {
          "label": "Split the transports into separate hybrid spokes and verify each resource uses the approved project, region, and routing VPC.",
          "verdict": "avoid",
          "outcome": "Separate NCC hybrid transports: start decision 1 misses the evidence requirement",
          "explain": "This is the right corrective step, but route exchange should wait for each spoke inventory and constraints to be verified."
        }
      ]
    },
    "validate": {
      "prompt": "Choose the action that resolves the design issue and validates the resulting path.",
      "choices": [
        {
          "label": "Separate VPN and Interconnect into distinct spokes, check project, region, and routing VPC, then verify routes in both directions.",
          "verdict": "best",
          "outcome": "Separate NCC hybrid transports: validate decision 1 meets the evidence requirement",
          "explain": "Distinct spokes satisfy the resource-type separation and the remaining scope and route checks establish intended connectivity."
        },
        {
          "label": "Delete the hub and recreate it because a global hub cannot contain different transport types.",
          "verdict": "avoid",
          "outcome": "Separate NCC hybrid transports: validate decision 2 misses the evidence requirement",
          "explain": "The hub can organize different spokes; the issue is mixing types inside one hybrid spoke."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Combining different hybrid resource types in one spoke. Create separate spokes for VPN, Interconnect, and appliance resources.
- Assuming a global hub removes regional constraints. The hub is global, but resources grouped in a hybrid spoke must meet the regional rule.
- Enabling site-to-site transfer across different routing VPCs. Align the participating spokes on one routing VPC first.
- Treating attachment status as end-to-end reachability. Verify BGP advertisements, return routes, firewall rules, and application health.
- Advertising broad prefixes without approval. Use an explicit route inventory and review what the remote peer will learn.
:::

:::predict An NCC hybrid spoke is active, but its inventory combines an HA VPN tunnel and an Interconnect VLAN attachment in one spoke. Should the team use the active status as evidence that the design is valid?
No. Active status does not remove the hybrid spoke resource-type constraint. Separate the VPN and Interconnect resources into distinct spokes, then confirm each spoke uses the intended project, region, and routing VPC. Check route exchange and remote BGP advertisements after restructuring. The hub can organize both transports, but each transport still needs a compatible spoke and independently verified route path.
:::

:::exam-lens Exam focus
- Distinguish VPC spokes from hybrid spokes by the network being connected.
- Select a spoke structure that does not mix connectivity resource types.
- Apply the common routing VPC, region, and project constraints.
- Recognize site-to-site data transfer as route propagation among hybrid spokes, not a replacement for route and firewall validation.
:::

## Summary

- NCC hubs organize connectivity; underlying resources provide transport.
- Hybrid spokes can represent HA VPN, Interconnect attachments, or router appliance VMs.
- One hybrid spoke groups resources of one type in one region and routing VPC.
- Site-to-site transfer requires participating hybrid spokes to share a routing VPC.
- Validate routes in both directions and test policy separately from attachment health.
