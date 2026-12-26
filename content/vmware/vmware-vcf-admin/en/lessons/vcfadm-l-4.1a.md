---
id: vcfadm-l-4.1a
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.1, vmware-vcf-admin-4.2]
title: "Select a VCF deployment path and destination"
summary: "Choose a VCF deployment path and identify the vCenter and domain that will own the inventory."
scenario: "An infrastructure team plans to import an existing vSphere cluster into a VCF fleet. The change ticket names the hosts but does not identify which vCenter or domain should manage them. The team must confirm the target model before starting the workflow."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["each esx host is configured as part of a cluster", "each workload domain is built with its own vcenter server", "deployment pathways include"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["deploy a new vcf instance", "converge an existing vcenter deployment to vcf", "import a vcenter deployment into vcf"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A regional service provider has two vSphere clusters managed by an existing vCenter Server. One cluster runs business applications. The second runs development systems and has capacity for a new platform service. The infrastructure team plans to import the second cluster into a VMware Cloud Foundation (VCF) fleet. The change ticket names the ESX hosts but does not name the target vCenter or VCF domain.

Before opening a deployment workflow, the administrator must map the existing inventory to the VCF model. The team needs to decide whether it will create a new VCF instance, converge an existing vCenter environment, or import that environment into an existing VCF deployment. These paths make different changes to the platform. Inventory ownership and the target domain must be clear before the change window.
:::

## What you need to know

### Understand the hierarchy

An ESX host provides compute for virtual machines. Hosts are grouped into vSphere clusters, and a vCenter Server manages the cluster inventory and its workloads. VCF uses these familiar vSphere components as part of a larger private cloud structure.

A workload domain is a logical set of infrastructure resources for workloads. The official VCF 9 deployment guidance describes each workload domain as having its own vCenter Server for management. A VCF instance can contain multiple domains. A fleet can group multiple VCF instances. The private cloud can, in turn, contain multiple fleets.

This hierarchy matters when a team assigns ownership. A host belongs to a cluster. The cluster is managed by a vCenter. The vCenter is associated with a VCF instance and domain model. If the change request names only the host, the administrator still needs to identify the managing vCenter and intended domain.

### Choose the deployment pathway

VCF 9 supports several paths for adopting the platform. The deployment guidance describes creating a new VCF instance, expanding an existing fleet, converging an existing vCenter deployment, and importing a vCenter deployment. Each path starts from a different state.

For a new deployment, the team is building the VCF instance and its management domain. For a convergence path, the team reuses an existing vCenter deployment as a VCF management domain. For an import path, existing vCenter inventory is brought into a VCF instance as a workload domain. The administrator should not treat these as interchangeable labels for the same action.

| Starting state | Candidate pathway | Main decision |
|---|---|---|
| No current VCF instance for the environment | Deploy a new VCF instance | Identify the hosts, storage, network, and management components for the new instance |
| Existing vSphere environment to reuse as the VCF management domain | Converge an existing vCenter deployment | Confirm that the current environment meets the conversion requirements |
| Existing vCenter environment to add as workload capacity | Import a vCenter deployment | Select the target VCF instance and the workload domain placement |
| Existing VCF fleet that needs another VCF instance | Expand the fleet | Decide how the new instance will fit the fleet's operating model |

The table helps frame a change review. It does not replace checking current product prerequisites and compatibility requirements for the selected path.

### Keep the management domain distinct

The management domain hosts core management components for a VCF instance. The first vSphere cluster of a new instance is configured as part of this management domain. Workload domains provide capacity for tenant or application workloads. This separation helps an administrator reason about component placement and change impact.

Do not assume that any cluster can become a management domain simply because it has enough compute. The team must confirm support for the deployment path, available storage, network configuration, and component requirements in the current vendor guidance. The chosen design also determines which vCenter manages the cluster and how later operations are performed.

### Treat vCenter as an ownership boundary

The vCenter inventory is the point where the team sees hosts, clusters, and virtual machines under management. When the team changes a cluster's VCF relationship, it should record the source vCenter, target VCF instance, target domain, and the expected owner after import or convergence. This gives the change team a way to confirm that the operation affected the intended inventory.

The ticket should also state what happens to existing workloads and integrations. Teams may depend on naming conventions, monitoring, backup, access control, and lifecycle procedures attached to the current vCenter. A platform change can affect how operators find resources even if the virtual machines continue to run.

### Confirm before starting

The administrator should compare the planned pathway with the vendor's current deployment documentation. Confirm the VCF version, supported host and cluster state, target vCenter, and storage and network prerequisites. Record the source and destination inventory identifiers. Confirm an owner for application validation and rollback planning.

If the change request cannot identify the target instance or domain, stop the workflow and resolve the design question. Starting an import against a guessed target can create an inventory placement problem that is harder to correct after the change.

## How it works in practice

The provider's change window includes importing its development cluster. The administrator reviews the inventory and writes a small plan before acting:

1. In the current vCenter inventory, verify the cluster name and the ESX hosts assigned to it.
2. Record which vCenter currently manages those hosts and which workloads run there.
3. Confirm that the requested outcome is to add workload capacity to the existing VCF instance, rather than reuse the vCenter as a management domain.
4. Select the import pathway and identify the target VCF instance and workload domain.
5. Review the current VCF 9 documentation for prerequisites and supported cluster configuration.
6. Confirm the application owner and operations team can validate workloads and monitoring after the change.
7. Start the workflow only after the change ticket contains the source inventory, target placement, and validation owner.

After import, the administrator compares the resulting inventory with the planned target. The cluster must appear under the intended VCF instance and workload domain. The application owner then checks workload availability, and the operations team verifies that its normal monitoring and lifecycle process still covers the systems.

This sequence keeps the decision separate from the implementation. The administrator first confirms what kind of change is required, then performs the vendor-supported workflow, and finally validates the ownership boundary.

:::predict The ticket names ESX hosts but not the owning vCenter or target VCF domain. Is that enough to start an import workflow?
No. Identify the existing vCenter, the cluster in scope, the target VCF instance, and the intended workload domain first. Import, converge, and new-instance deployment establish different ownership and management outcomes. Host names alone do not define the destination boundary or change impact.
:::

:::warning Common pitfalls
- Naming only ESX hosts in the change ticket. Record the source vCenter and intended VCF destination.
- Treating import and convergence as equivalent. Choose based on whether the existing vCenter becomes the management domain or joins as workload capacity.
- Assuming the cluster's current configuration is supported. Check the current deployment guidance before the change window.
- Ignoring application and operations owners. Confirm workload health and monitoring after the inventory change.
- Assuming a successful workflow means the placement is correct. Verify the cluster is in the intended instance and domain.
- Treating management and workload domains as arbitrary folders. They have different roles in the VCF instance.
:::

:::exam-lens Exam focus
- Identify the relationship among ESX hosts, vSphere clusters, vCenter Server, workload domains, and VCF instances.
- Select a deployment path based on the environment's starting state and intended outcome.
- Distinguish reuse as a management domain from import as workload capacity.
- Verify ownership and target placement before starting a deployment workflow.
:::

## Summary

- ESX hosts are grouped into vSphere clusters managed by vCenter Server.
- VCF organizes resources into workload domains, instances, and fleets.
- Deployment paths depend on whether the team starts new, reuses an existing vCenter, imports it, or expands a fleet.
- Record the source vCenter and target VCF domain before the change.
- Validate inventory placement, workload health, and operations coverage afterward.
