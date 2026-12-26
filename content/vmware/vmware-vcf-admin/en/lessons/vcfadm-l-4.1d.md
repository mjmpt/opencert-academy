---
id: vcfadm-l-4.1d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.1]
title: "Commission hosts and create a workload domain"
summary: "Prepare unassigned hosts and use the VCF 9 workload domain workflow with an explicit target design."
scenario: "An existing VCF instance is ready to add an application workload domain. The hosts appear as unassigned in vCenter, but their network pools and target vCenter configuration are not yet approved. The operator must prepare the hosts and select a supported creation path."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
    title: "10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations"
    checked: 2026-12-18
    expect: ["new workload domains are deployed through vcf operations", "host commissioning and decommissioning", "network pool creation/expansion/deletion"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["each workload domain is built with its own vcenter server", "additional virtual infrastructure (vi) workload domains"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An existing VCF instance is ready to add an application workload domain. The hosts appear as unassigned in vCenter, but their network pools and target vCenter configuration are not yet approved. The operator must prepare the hosts and select a supported creation path.

In VCF 9, adding workload capacity involves more than creating a vSphere cluster. A workload domain has its own vCenter Server and a defined host, storage, and network scope. The operator must ensure the intended hosts are available, prepare networking, create the domain through the supported workflow, and verify that the resulting inventory is managed by the expected VCF instance.
:::

## What you need to know

### Understand the VCF 9 workflow boundaries

The VCF 9 Day 2 workflow article describes a shift in where common tasks are performed. New workload domains are deployed through VCF Operations. Host commissioning and decommissioning for workload domains are performed through vCenter. Network pool creation and management also occur through vCenter, subject to the required VCF SSO and vCenter Server Linking configuration for workload domains.

Use the supported interface for the task and product version. Do not follow an older SDDC Manager navigation path simply because it was used in a previous VCF release. The product workflow may distribute a larger operation across VCF Operations and vCenter. The domain creation step and the host/network preparation steps have different owners in the interface.

### Confirm host ownership and readiness

Review unassigned hosts in vCenter and reconcile their identity, ESX version, firmware, network adapters, storage access, and lifecycle state. Confirm each host is intended for this workload domain and is not still owned by an existing cluster or management task. The host set must meet the chosen design and current compatibility requirements.

Commission only the approved host set. Confirm that hosts can reach the required management and storage networks and that the network pool includes the needed transport or workload network details. If hosts have different adapter counts or physical connectivity, verify the intended uplink and teaming model before assigning them. A host should not be added merely because vCenter labels it Unassigned.

### Prepare domain networking and vCenter linking

The workload domain's network plan should identify management, vMotion, storage, and NSX or workload traffic as applicable. Network pools must contain the IP ranges and configuration required by the selected architecture. Confirm VLANs, MTU, gateways, DNS, NTP, and physical switch connectivity. Validate that the IP ranges do not overlap with management or existing workload domains.

VCF 9 domain networking can require VCF SSO and vCenter Server Linking for operations on workload domain networks and pools. Validate this prerequisite before the change window. Confirm the target workload vCenter, identity relationship, and permissions used by the workflow. A missing link can make a network task unavailable or lead the operator to alter a different vCenter than intended.

### Create the workload domain with explicit ownership

In VCF 9, use VCF Operations to initiate a new workload domain. Select the target VCF instance, approved host set, storage topology, and network plan. The workflow creates the separate vCenter-managed boundary. Validate the selected name, DNS entries, IP allocation, storage design, and intended ownership before committing the request.

After the workflow completes, verify the workload domain appears in the VCF instance inventory and that its vCenter manages the intended cluster. Confirm host membership, storage health, NSX or network readiness, and lifecycle inventory. A cluster visible in vCenter but absent from VCF Operations is not yet a complete management handoff. Check the workflow and registration state before adding workloads.

Reconcile the result in both interfaces. In VCF Operations, confirm the domain is associated with the intended instance and the workflow has no unresolved task. In vCenter, confirm the expected datacenter, cluster, hosts, and networks are present. Check that the vCenter is linked to the VCF identity and that the operator's role is scoped to the target domain. These checks catch a common class of errors where the physical cluster is present but is associated with the wrong administrative boundary.

Do not add production VMs until the operational contacts have confirmed the domain's backup, monitoring, and maintenance arrangements. A workload domain deployment creates the management boundary and supporting components. Application onboarding is a separate readiness decision. Capture the completed design, deployed object names, address reservations, and any deviations from the approved parameter sheet. That record helps the operations team distinguish intentional design choices from later configuration drift.

| Work item | VCF 9 workflow owner | Validation result |
|---|---|---|
| Workload domain deployment | VCF Operations | Domain is present under the intended VCF instance |
| Host commission/decommission | vCenter | Only approved hosts are assigned to the domain |
| Network pool operations | vCenter | Required IP ranges and workload network details are available |
| Domain networking prerequisite | VCF SSO and vCenter Server Linking where required | Target domain network objects are manageable |
| Post-deployment verification | VCF Operations and vCenter | Inventory, host, storage, network, and lifecycle state agree |

## How it works in practice

The team will add a four-host application domain to an existing VCF instance. The hosts are unassigned, and the domain requires NSX workload networking.

1. Confirm the target VCF instance, workload-domain name, vCenter, and approved host set.
2. Verify host compatibility, ESX state, firmware, adapters, storage access, and physical switch paths.
3. Configure or expand the network pool through the supported vCenter workflow. Confirm required VCF SSO and vCenter Server Linking for the workload domain.
4. Commission only the four approved hosts and verify their unassigned state has cleared as expected.
5. In VCF Operations, start workload-domain deployment and select the target VCF instance and design values.
6. Validate management and workload network values, storage topology, DNS, NTP, and component sizing before deployment.
7. Monitor the workflow. After completion, confirm the new vCenter, domain inventory, host membership, NSX state, and lifecycle details.
8. Run health checks and record which team owns the new vCenter, network pools, host lifecycle, and domain operations.

If the workload domain is missing a network pool, stop before commissioning additional hosts. Check the vCenter network pool view, required SSO and linking state, and the pool's IP configuration. If the domain was created but is not in the Fleet inventory, resolve registration and workflow state rather than creating a duplicate domain.

:::predict A commissioning record shows two hosts in the proposed workload domain, but the third host still appears assigned to a different cluster. Which fact must be resolved before the domain creation change proceeds?
Confirm host ownership and readiness for all proposed hosts, then reconcile the third host with its current cluster owner. Inventory visibility does not make a host available for a new domain. Stale inventory is a competing explanation, so validate current assignment and discovery before treating the record as proof of availability.
:::

:::warning Common pitfalls
- Creating a vSphere cluster and assuming it is automatically a VCF workload domain.
- Starting domain deployment before confirming host ownership and network readiness.
- Using older SDDC Manager paths for tasks moved to VCF Operations or vCenter in VCF 9.
- Skipping VCF SSO or vCenter Server Linking requirements for workload domain network operations.
- Assigning hosts with inconsistent uplink or storage configuration without validating the design.
- Confusing host commissioning with workload domain creation. They are separate workflow steps.
- Closing the change before VCF Operations and vCenter show consistent inventory and health.
:::

:::exam-lens Exam focus
- Identify which VCF 9 interface initiates workload domain deployment.
- Distinguish workload domain deployment from host commissioning and network pool tasks.
- Validate host, network, storage, and vCenter relationship prerequisites.
- Verify domain registration and inventory after creation.
:::

## Summary

- VCF 9 workload domains are deployed through VCF Operations.
- Host commissioning and network pool operations use vCenter workflows.
- Workload domains have their own vCenter and explicit capacity and network boundaries.
- Confirm VCF SSO and vCenter Server Linking where workload-domain network operations require them.
- Verify that VCF Operations and vCenter agree on host, storage, network, and domain inventory.
