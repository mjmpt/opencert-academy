---
id: vcfadm-l-2.4c
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.4]
title: "Select and configure VPC connectivity and routing"
summary: "Choose centralized or distributed external connectivity and validate its route dependencies."
scenario: "An application VPC must reach a shared services network and a partner API. The change ticket asks for high availability but does not state whether NSX Edge services are required. The administrator must select the external connectivity model and prepare routing inputs with the physical network team."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/25/vpc-centralized-network-connectivity-with-guided-edge-deployment/
    title: "VCF 9.0 Networking: VPC Centralized Network Connectivity with Guided Edge Deployment"
    checked: 2026-12-18
    expect: ["the transit gateway forwards traffic to a tier-0 gateway", "no edge vms or tier-0 gateways", "coordination with the physical networking team is essential"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
    title: "VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking"
    checked: 2026-12-18
    expect: ["centralized (ctgw)", "distributed (dtgw)", "route tables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An application VPC must reach a shared services network and a partner API. The change ticket asks for high availability but does not state whether NSX Edge services are required. The administrator must select the external connectivity model and prepare routing inputs with the physical network team.

VCF 9 provides centralized and distributed Transit Gateway connectivity. Both connect VPC gateways northbound, but the path and available network functions differ. Select the topology based on required services, resiliency, address advertisement, throughput, and physical design. A request that says only “provide external access” is not enough to decide.
:::

## What you need to know

### Trace the VPC path before choosing a topology

Inside a VPC, its gateway routes between its subnets. The Transit Gateway connects VPC gateways in the project and aggregates north-south traffic. The northbound connection can go through a Tier-0 gateway on NSX Edge VMs or directly to a VLAN shared by ESX hosts. That choice defines where routing and services run.

In centralized connectivity, the Transit Gateway forwards traffic to a Tier-0 gateway hosted on NSX Edge VMs. The Tier-0 connects VPC networks to physical routers. This topology supports centralized services and provides an explicit routing handoff. The Edge cluster and its uplinks become part of the application path, so their placement, capacity, teaming, and failure domains matter.

In distributed connectivity, the Transit Gateway maps directly to a VLAN shared across ESX hosts. There are no NSX Edge VMs or Tier-0 gateways in that northbound path. This can simplify the external connection and reduce hops. It also means the physical VLAN and routing design carry more responsibility, and centralized Edge services are unavailable on that path.

| Design point | Centralized external connection | Distributed external connection |
|---|---|---|
| Northbound path | Transit Gateway to Tier-0 on NSX Edge, then physical router | Transit Gateway to shared VLAN and physical fabric |
| Edge and Tier-0 | Required for this connection | Not used for the northbound path |
| Service placement | Centralized services can run on Edge | Use supported distributed capabilities |
| Physical coordination | BGP or static route, uplink VLANs, peer addresses | Shared VLAN, host uplinks, and physical routes |
| Typical choice | Need Tier-0 service functions or a central handoff | Want a direct fabric path without Edge appliances |

Do not treat “distributed” as synonymous with “no routing.” The VPC gateway and Transit Gateway still route traffic. The distinction is that the external northbound handoff is distributed onto a VLAN rather than centralized through the Edge Tier-0 path.

### Prepare centralized routing inputs

For a centralized connection, deploy NSX Edge VMs in a vSphere cluster and group them into an Edge cluster. The deployment workflow collects the cluster name, Edge VM size, overlay MTU, compute placement, management network, and teaming policy. The teaming policy maps Edge data interfaces to host uplinks. Confirm the selected uplink port groups and physical switch configuration before deploying.

The Tier-0 gateway connects the Transit Gateway to external routers. BGP is a common dynamic routing choice. The administrator needs the Tier-0 and peer autonomous system numbers, uplink VLAN identifiers, local interface addresses, BGP peer addresses, and any MTU, password, or BFD settings. Static routes are also supported, but require an explicit plan for reachable prefixes and failover behavior.

Address blocks are a separate dependency from BGP peering. VPC external IP blocks are owned by VCF and must not overlap ranges used elsewhere on the physical network. The Tier-0 advertises these external ranges to routers through BGP. Private Transit Gateway IP blocks are scoped to that project's Transit Gateway and are not advertised externally. Do not mix the two pools or allocate them without checking existing IPAM records.

### Evaluate availability and traffic flow

Centralized connectivity can use active/active or active/standby service router deployment. The mode changes supported services and the path behavior. The design must account for Edge VM failure, upstream router failure, link failure, and maintenance. Two Edge VMs alone do not prove that the configured service is available. Verify the supported mode for each required function and confirm the physical router sees the expected routes after failover.

Distributed external connectivity avoids deploying Edge VMs for that connection, but it does not eliminate host or physical network dependencies. A VLAN must be carried to the participating hosts, uplink teaming must match the switch design, and the physical network must route the relevant ranges. Test across more than one host to detect a VLAN or uplink mismatch hidden by a single-host test.

## How it works in practice

The ticket needs a VPC application to reach an external partner over BGP. The application also requires a gateway firewall and SNAT. The team has a two-node Edge cluster in the workload domain.

1. Select centralized connectivity because the request needs centralized Tier-0 services, not just a direct VLAN handoff.
2. Confirm that the Edge cluster has the required capacity and that management and data interfaces use the intended port groups.
3. Obtain the Tier-0 ASN, partner router ASNs, uplink VLAN IDs, local and peer IP addresses, MTU, and BFD requirement from the network team.
4. Reserve a non-overlapping VPC external IP block and a separate private Transit Gateway block in the project.
5. Configure the Tier-0 and its BGP neighbors. Verify the BGP sessions and the received and advertised prefixes.
6. Configure the required gateway firewall and SNAT behavior, then test from a workload using a known source and destination.
7. Test failover by validating route recovery and application reachability after a planned Edge or uplink interruption.

If the requirement changes to direct connectivity with no centralized gateway services, reassess distributed connectivity. Confirm the shared VLAN, host reachability, and physical route ownership before changing the Transit Gateway attachment. A design change affects where packets are forwarded and which services can inspect them.

:::predict The ticket requests partner API access and high availability but does not identify any Edge service requirement. What must be established before choosing centralized or distributed Transit Gateway connectivity?
Clarify the required network services and physical routing design with the application and network owners. Centralized connectivity uses an Edge and Tier-0 path, while distributed connectivity avoids Edge VMs and Tier-0 gateways. The service need and route advertisement requirements decide the model; the phrase “high availability” alone does not.
:::

```oca-lab
{
  "id": "vcfadm-24c-partner-route-branch",
  "title": "Choose the partner connectivity path",
  "prompt": "Use the partner API request and missing Edge service decision to establish the routing path.",
  "start": "service-need",
  "nodes": {
    "service-need": {
      "prompt": "The application VPC needs a partner API route. The ticket mentions high availability but names no Edge service. What should the administrator do first?",
      "choices": [
        {
          "label": "Confirm required network functions, resiliency expectations, and route advertisement with application and physical network owners before selecting a Transit Gateway mode.",
          "verdict": "best",
          "outcome": "The path decision has usable requirements",
          "explain": "The supplied evidence does not establish whether centralized Edge services are necessary. Confirming requirements resolves the ambiguity and gives the physical network team the inputs needed for routing.",
          "next": "route-review"
        },
        {
          "label": "Select distributed connectivity immediately because the ticket says high availability.",
          "verdict": "avoid",
          "outcome": "The topology is selected from an incomplete phrase",
          "explain": "High availability does not identify service needs or route behavior. Distributed connectivity avoids Edge VMs and Tier-0 gateways, so choosing it without checking requirements could omit a needed function."
        }
      ]
    },
    "route-review": {
      "prompt": "The owners confirm that the partner route requires centralized Edge connectivity and provide the physical handoff and advertisement details. What should be recorded before deployment?",
      "choices": [
        {
          "label": "Create a route entry from the VPC prefix alone and ask the network team to infer the partner next hop after deployment.",
          "verdict": "avoid",
          "outcome": "A required route dependency remains undefined",
          "explain": "A VPC prefix does not identify the partner handoff or advertisement. Leaving that dependency until after deployment risks a built VPC with no usable northbound path."
        },
        {
          "label": "Record the centralized Edge and Tier-0 path, confirmed route inputs, and the owners who will validate reachability after the change.",
          "verdict": "best",
          "outcome": "The intended path and validation responsibility are explicit",
          "explain": "This records the service path and the physical dependencies that the initial ticket omitted. The post-change check can now compare expected and observed partner reachability."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- Choosing distributed connectivity while expecting services that require a centralized Tier-0 path.
- Deploying Edge VMs before confirming compute placement, MTU, teaming, and physical uplink readiness.
- Treating a BGP session as proof that the correct application subnet is advertised or reachable.
- Reusing an external IP pool that overlaps the data center or partner network.
- Advertising private Transit Gateway addresses to external routers when they are scoped to the project.
- Validating only from one ESX host or one workload.
- Assuming two Edge VMs guarantee high availability without confirming service mode and upstream path failover.
:::

:::exam-lens Exam focus
- Trace VPC subnet traffic through its VPC gateway and Transit Gateway.
- Distinguish centralized Tier-0 and Edge routing from direct distributed VLAN connectivity.
- Identify Edge deployment, BGP, VLAN, and address pool inputs.
- Match topology to required services and test route behavior across failure conditions.
:::

## Summary

- Centralized connectivity forwards the Transit Gateway through a Tier-0 gateway on NSX Edge.
- Distributed connectivity connects the Transit Gateway directly to a shared VLAN without Edge VMs or Tier-0.
- BGP and external IP blocks require coordination with the physical network team.
- Private Transit Gateway blocks are project scoped and are not externally advertised.
- Verify routes, services, and failover from representative workloads and hosts.
