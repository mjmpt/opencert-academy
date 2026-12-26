---
id: vcfadm-l-2.4a
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.4]
title: "Differentiate VCF networking components"
summary: "Map VPCs, subnets, gateways, NSX, vDS, and physical connectivity to their roles."
scenario: "An application team asks for an isolated network with access to a shared database and an external API. The ticket mentions a VPC but does not identify which gateway provides external connectivity or where physical VLANs are needed. The administrator must map the network components before choosing a connectivity design."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
    title: "VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking"
    checked: 2026-12-18
    expect: ["a vpc delivers a simplified, self-service networking model", "a dedicated logical router for the vpc", "a shared gateway that facilitates interoperability between multiple vpcs"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["virtual private cloud (vpc)-ready out of the box", "isolated, policy-driven virtual networks", "transit gateways simplify the integration with the physical fabric"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An application team asks for an isolated network with access to a shared database and an external API. The ticket mentions a Virtual Private Cloud (VPC) but does not identify which gateway provides external connectivity or where physical VLANs are needed. The administrator must map the VCF networking components before selecting a connectivity model.

VCF 9 networking combines logical networks with the physical network fabric. Each component has a role. Confusing a VPC gateway with a Transit Gateway can produce the wrong routing boundary or expose a network that should remain private.
:::

## What you need to know

### VPC and subnet

A VMware VPC is an isolated logical network environment inside the broader VCF private cloud. It provides a self-service boundary for network creation and security policy. A VPC contains subnets. A subnet defines an IP range where VM network adapters connect without configuring the physical environment for each logical network.

The VPC's isolation does not mean that traffic can never leave it. Connectivity depends on subnet access mode, gateway configuration, routing, and policy. A private subnet can remain inside the VPC, while a public or transit-connected subnet may participate in broader routing. The administrator must map the requested destinations and the allowed paths.

### VPC Gateway and Transit Gateway

The VPC Gateway is the logical router dedicated to a VPC. It handles north-south traffic to and from the Transit Gateway and east-west traffic between subnets within the VPC. The Transit Gateway is shared at the project level and connects VPC gateways. It can also aggregate north-south connectivity toward an external network.

The terms describe different boundaries. The VPC Gateway belongs to a VPC. The Transit Gateway connects multiple VPCs in a project. A VPC that needs an external API may route through the Transit Gateway and then use the selected external connectivity architecture.

### NSX fabric and vSphere Distributed Switch

NSX provides the advanced networking and security functions for VCF VPCs. The VCF network framework uses virtual networking constructs over the ESX hosts. The vSphere Distributed Switch (vDS) connects host virtual networking to the physical uplinks and VLANs. A physical VLAN is still required where the chosen design connects virtual traffic to the physical network.

An overlay VPC is not a request to create a physical VLAN for every tenant subnet. The physical network still carries the transport and external connectivity needed by the selected architecture. Keep the logical subnet design separate from the physical uplink and VLAN plan.

### Tier-0 gateway and NSX Edge

For centralized external connectivity, the Transit Gateway forwards traffic to a Tier-0 gateway. The Tier-0 gateway runs on NSX Edge virtual machines and connects the virtual network to physical routers. This creates a centralized path for north-south traffic. The design requires the edge placement, uplinks, address allocation, and routing parameters to align with the physical network team.

For distributed external connectivity, the Transit Gateway can connect directly to a VLAN shared across ESX hosts. This design does not use NSX Edge VMs or a Tier-0 gateway for that path. The choice changes where routing occurs and which services are available. Confirm the need for edge-based services before selecting the distributed option.

| Component | Role | Design question |
|---|---|---|
| VPC | Isolated network boundary with delegated subnet and policy control | Which workloads and tenant belong inside it? |
| Subnet | Logical IP range attached to VM adapters | What addressing and access mode are required? |
| VPC Gateway | Routes between subnets and toward the Transit Gateway | Which traffic should leave this VPC? |
| Transit Gateway | Connects VPC Gateways within a project and toward external connectivity | Which VPCs and destinations should communicate? |
| Tier-0 gateway on NSX Edge | Centralized connection from virtual to physical routing | Are Edge services and centralized routing required? |
| vDS and physical VLAN | Connects host networking to physical uplinks | Which transport and external VLAN paths are approved? |

### Trace the path before configuring it

For each application flow, identify source subnet, destination, gateway, policy enforcement point, and physical egress if required. A VM connecting to another subnet in the same VPC uses the VPC routing boundary. A flow to another VPC may traverse the project Transit Gateway. A flow to an external API needs an external connectivity path and any required address translation or firewall policy.

This map helps the administrator decide which component to configure and what to ask the physical networking team. It also exposes a missing route or policy before the application is placed into the new network.

## How it works in practice

For the API request, the administrator writes the path before using vCenter or NSX Manager:

1. Assign the application VM to a private subnet in its VPC.
2. Confirm whether the shared database is in the same VPC or a different VPC in the project.
3. If it is in another VPC, identify the Transit Gateway path and the policies that allow the connection.
4. For the external API, choose centralized connectivity through Tier-0 and NSX Edge, or distributed connectivity through the shared physical VLAN.
5. Confirm the required subnet blocks, uplinks, VLANs, and physical router configuration with the network team.
6. Add only the needed firewall and routing rules, then test each source-to-destination flow.

The administrator records the path and its owner in the change ticket. This gives the application team a concrete network boundary and lets operations trace a failed connection without guessing which gateway should carry it.

:::predict The application needs an isolated subnet, another VPC’s database, and an external API. Which boundaries and connectivity evidence must the administrator map before configuring routes?
Map the application VPC and subnet, its VPC Gateway, the project Transit Gateway path to the database VPC, and the approved external path through Tier-0 and NSX Edge or the distributed VLAN design. Confirm policies and physical connectivity with their owners before adding routes.
:::

:::warning Common pitfalls
- Treating VPC Gateway and Transit Gateway as synonyms. One routes within a VPC. The other connects VPCs and external paths.
- Assuming logical subnet creation requires one physical VLAN per subnet. Map the selected fabric and physical uplink design.
- Choosing distributed external connectivity without checking service needs. Review which services require centralized Edge routing.
- Forgetting the physical networking team. Confirm VLAN, uplink, IP, and routing coordination.
- Adding a broad route because an application needs one external API. Define the exact flow and policy boundary.
- Troubleshooting only the VM subnet when the missing route is at the Transit Gateway or external edge.
:::

:::exam-lens Exam focus
- Identify the role of VPCs, subnets, VPC Gateways, Transit Gateways, Tier-0, NSX Edge, vDS, and physical VLANs.
- Trace a workload flow to another subnet, VPC, or external network.
- Select centralized or distributed connectivity based on the services and physical connection required.
- Identify which team or component owns each segment of the path.
:::

## Summary

- VPCs provide isolated logical network boundaries, and subnets define their IP ranges.
- VPC Gateways route within a VPC and toward a Transit Gateway.
- Transit Gateways connect multiple VPCs and external connectivity.
- NSX Edge and Tier-0 provide a centralized external path. Distributed connectivity uses a shared VLAN path.
- Map each traffic flow before configuring gateways, policies, and physical connectivity.
