---
id: vcfadm-l-2.4b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.4]
title: "Configure a virtual networking fabric"
summary: "Choose between VPC-based networking and vSphere VLAN connectivity for workload needs."
scenario: "A platform team is onboarding two application groups that use overlapping private IP ranges. One group needs isolated self-service subnets. The other needs a simple connection to a legacy VLAN. The network administrator must choose the fabric and configure the required boundary without creating IP conflicts."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["virtual private cloud (vpc)-ready out of the box", "full compatibility with existing vsphere vds vlan-based networking architectures", "isolated, policy-driven virtual networks"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
    title: "VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking"
    checked: 2026-12-18
    expect: ["custom ip addressing, routing, and security policies", "subnet access mode", "private and isolated"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A platform team is onboarding two application groups that use overlapping private IP ranges. One group needs isolated self-service subnets. The other needs a simple connection to a legacy VLAN. The network administrator must choose the fabric and configure the required boundary without creating IP conflicts or exposing one group's traffic to the other.

VCF 9 supports VPC consumption alongside existing vSphere Distributed Switch (vDS) VLAN-based networking. The choice is not a forced migration from VLANs to VPCs. Select a model based on the workload's isolation, service, and physical connectivity needs.
:::

## What you need to know

### VPC provides an isolated logical fabric

A VPC provides a logical network boundary with subnets, routing, and security policies. VPCs support tenant-style separation and can allow different groups to use overlapping private address ranges because routing domains are separated. A VPC administrator manages network resources within the delegated boundary, subject to broader enterprise policy and quota controls.

This model works when application teams need self-service networks and the platform team wants to keep central governance. The administrator defines which projects can create VPCs, which address pools are available, and what external connectivity is allowed. Each group can receive a bounded network workspace instead of asking for a new physical VLAN for every application subnet.

### vDS VLAN connectivity remains available

Existing vDS VLAN-based networking remains compatible with VCF 9. It can suit workloads that already depend on physical VLANs or require a straightforward Layer 2 connection to an existing network. The network team remains responsible for switch configuration, VLAN assignment, and the physical uplink path.

Do not treat a VLAN-backed network and a VPC subnet as identical. A VLAN is part of the physical network segmentation and must be available along the relevant switch path. A VPC subnet is a logical network construct delivered through the virtual network platform. Both can provide VM connectivity, but their routing and ownership boundaries differ.

| Fabric option | Isolation and address model | Physical network dependency | Suitable when |
|---|---|---|---|
| VPC and subnets | Logical isolation, VPC routing, and delegated policies | Depends on the chosen external connectivity model | Teams need self-service and isolated network spaces |
| vDS VLAN network | VLAN-backed Layer 2 segment | VLAN and uplink must be configured on the physical fabric | Workloads must connect directly to an existing VLAN design |
| VPC with external connection | VPC subnets route through centralized or distributed connectivity | Requires approved external route, address pools, and physical handoff | Workloads need logical isolation plus outside access |

### Keep the physical and virtual fabric aligned

The virtual fabric still relies on the physical network for host uplinks, transport connectivity, and external routes. The physical network administrator must provide the VLANs and paths required by the chosen design. The VCF administrator should document the host uplink mapping, network names, IP blocks, and any physical router peering.

VCF 9 networking is ready for VPC consumption through the installed platform workflows, but “ready” does not mean every network is pre-routed or every physical dependency is provisioned. The VPC still needs a defined project, subnet address range, access mode, and connectivity policy. A public subnet may be advertised externally, while private VPC subnets stay scoped to their VPC and private Transit Gateway subnets use the shared gateway scope. The access mode therefore changes who can route to the subnet. It is an architectural decision that should be made before an application is attached.

An administrator should also distinguish a management interface from a workload path. Host management, vMotion, storage, and virtual machine traffic may have separate port groups or VLANs. A successful ESX management ping proves only that one host service path works. It does not prove that the VPC transport, external routing, or application security policy is correct. Capture a source and destination, the expected gateway, and the intended policy action for each verification test. This makes the change record useful if a VM can reach its gateway but cannot reach a shared service.

Integration between NSX and vSphere Configuration Profiles helps synchronize and manage ESX, vDS, and NSX configurations at cluster level. This does not remove the need to verify physical switch configuration. The team should compare the intended virtual uplinks with switch port settings before a change window.

### Configure the boundary before connecting workloads

For a VPC, define the project, IP blocks, subnet, access mode, gateway, and allowed security policy. Confirm that address pools do not overlap with physical networks or other pools where routing must work. For a VLAN-backed network, verify VLAN availability end to end and identify which port group VMs should use.

Apply the least network scope the application needs. A development VM may need only an isolated subnet and an approved route to a shared test database. It may not need direct access to every service in the data center. A narrow design reduces the chance of accidental routing or policy exposure.

## How it works in practice

The two application groups have a shared `10.20.0.0/16` address plan, but they must remain isolated. One group also needs a legacy VLAN:

1. Assign each team to a separate project or VPC administrative boundary.
2. Allocate non-overlapping VPC pools where transit routing or external advertisement requires unique addresses. If overlapping private ranges are used, keep their routing domains isolated.
3. Create each team's VPC and subnet with the requested private access mode.
4. Configure the shared database route and security policy only for the application group that needs it.
5. For the legacy application, confirm the required VLAN is carried on the physical switch path and mapped to the approved vDS port group.
6. Verify host uplinks and NSX or vDS configuration match the network plan.
7. Test that each group can reach its intended destination and cannot reach the other group's subnet.

The administrator records the address pools, VLAN path, project owner, and policy owner. This makes later troubleshooting and IP allocation review repeatable.

:::predict The application teams report overlapping RFC 1918 ranges. One asks for self-service isolated subnets, while the other only needs an existing legacy VLAN. Should both be moved to VPC networking to standardize the platform?
No. Keep the VLAN-connected group on the vDS VLAN model if that meets its simple connectivity need. Use a VPC for the isolated self-service group, and verify its custom addressing and policy boundary. The documented coexistence of VPC and VLAN architectures means standardization does not require an unnecessary migration.
:::

:::warning Common pitfalls
- Migrating every VLAN workload to VPC without a workload reason. VCF 9 continues to support vDS VLAN networking.
- Assuming VPC isolation means all external routes are blocked or automatically safe. Configure access mode, route, and policy explicitly.
- Reusing an address pool that must be advertised externally. Check route scope and address overlap.
- Creating a VLAN port group without confirming the VLAN exists on the physical path. Validate switch and uplink configuration.
- Giving VPC administrators broader access than the project boundary permits. Use delegated roles and quotas.
- Connecting overlapping IP ranges through a shared router without keeping their routing domains isolated.
:::

:::exam-lens Exam focus
- Choose VPC or vDS VLAN networking based on isolation, delegation, and existing physical connectivity.
- Configure address, subnet, access mode, and policy boundaries for a VPC.
- Identify when physical VLAN and uplink coordination is required.
- Verify virtual and physical fabric alignment before connecting a workload.
:::

## Summary

- VCF 9 supports VPC networking and existing vDS VLAN designs.
- VPCs provide logical network isolation and delegated policy control.
- VLAN-backed networks depend on physical switch and uplink configuration.
- Keep address pools, routing scope, and security boundaries explicit.
- Test intended and prohibited connectivity after configuration.
