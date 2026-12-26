---
id: vcfadm-l-4.1b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.1]
title: "Prepare the site and deployment inputs for VCF"
summary: "Validate hardware, networking, DNS, NTP, and software inputs before running the VCF Installer."
scenario: "A deployment team has a change window to create a VCF 9 instance. The host list is complete, but the network worksheet has two unresolved VLAN assignments and no confirmed DNS records. The team must decide whether the environment is ready to deploy."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["planning and preparation", "configuration, compatibility and connectivity checks", "choose the most suitable deployment pathway"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["vcf installer appliance", "minimum of 4 hosts for the management cluster", "management domain"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A deployment team has a change window to create a VCF 9 instance. The host list is complete, but the network worksheet has two unresolved VLAN assignments and no confirmed DNS records. The team must decide whether the environment is ready to deploy.

VCF deployment is an orchestrated workflow across physical hosts, vSphere, storage, network, identity, and management components. The installer cannot compensate for missing physical connectivity or inconsistent host data. Resolve design questions and validate inputs before the deployment window. A clean readiness review reduces retries that consume the maintenance period or leave inventory in a partial state.
:::

## What you need to know

### Select a deployment path before collecting final inputs

VCF 9 offers distinct paths: deploy a new VCF instance, expand an existing fleet, converge an existing vCenter deployment, or import a vCenter deployment as a workload domain. The path determines the target management scope and the state of the existing vSphere environment. A new deployment establishes a management domain. Converge repurposes an existing environment as the management domain. Import adds an existing environment to an already established instance as a workload domain. Fleet expansion adds another VCF instance under shared fleet management.

Do not treat these as interchangeable installer choices. Confirm the current vCenter ownership, whether VCF already exists, which clusters are in scope, and which environment should manage them after the change. The change record should name the target VCF instance, management or workload domain, vCenter, clusters, and rollback boundaries.

### Validate the physical hosts and compatibility

Inventory each host's model, processors, memory, network adapters, storage adapters, firmware, and ESX version. Verify the hardware against the applicable Broadcom Compatibility Guide and the supported VCF bill of materials. Hosts in one cluster should meet the selected design and have consistent firmware and adapter configurations. Do not rely on a successful ESX boot as evidence that the full VCF stack supports the host.

The management cluster for a new VCF 9 instance has a documented minimum host requirement. The deployment-pathways article describes a minimum of four hosts for that new management cluster. Specific pathways and storage topologies can have their own host requirements. Verify the current guide for the selected model instead of transferring the minimum from one design to another. Reserve capacity for management appliances and failure recovery.

### Design address and name services

Build an address plan for ESX management, vMotion, storage, host overlay or transport, appliance management, and workload connectivity as applicable. Assign each VLAN or network to the intended traffic type and confirm MTU end to end. Ensure switch ports, uplinks, LACP settings, and physical routing match the design. Avoid using an address range that overlaps management, existing workload, or routed networks.

Create DNS records and reverse lookups for the components that require them. Confirm forward and reverse resolution from the installer or deployment network. Validate NTP sources and time synchronization. Certificate issuance, authentication, and component communication can fail when names resolve inconsistently or systems have significant clock skew. Record the approved FQDN, IP, gateway, DNS, and NTP for each endpoint in one controlled worksheet.

### Confirm storage and software readiness

Choose the management domain storage topology supported by the selected hardware and pathway. VCF 9 deployment guidance describes vSAN, NFS, and VMFS on Fibre Channel options for the management cluster, subject to supported configurations. Verify the required storage devices, paths, zoning, datastore capacity, and compatibility before the change. The selected storage design affects resilience and future lifecycle operations.

Download the required VCF software and confirm the versions and checksums from official sources. Check installer and component version compatibility, licensing, credentials, certificates, and password requirements. Where a deployment uses existing vCenter inventory, collect configuration details and run the supported validation workflow before making changes. Track any findings to resolution and retain the generated report.

| Readiness area | Validate before deployment | Evidence to retain |
|---|---|---|
| Path and scope | New instance, converge, import, or fleet expansion | Approved design naming instance, domain, vCenter, and clusters |
| Hosts | Hardware, firmware, adapters, ESX, host count | Compatibility review and reconciled host inventory |
| Network | VLANs, MTU, uplinks, IP ranges, routes | Reviewed network worksheet and switch readiness |
| Services | DNS, reverse lookup, NTP, certificates, credentials | Resolution and time checks from the deployment network |
| Storage | Supported topology, devices, paths, capacity | Compatibility and datastore readiness review |
| Software | Installer and component versions, licensing | Verified package inventory and checksums |

## How it works in practice

The team will deploy a new VCF instance with a four-host management cluster. Two host management addresses are missing from DNS, and the storage team has not confirmed the NFS export path.

1. Confirm this is a new VCF deployment and document the intended management domain and initial workload-domain plan.
2. Verify each host model, firmware, adapters, and ESX build against the current compatibility requirements.
3. Ask the network team to confirm management and storage VLAN assignments, switch ports, MTU, uplinks, gateways, and required routes.
4. Create and test forward and reverse DNS records for hosts and appliances from the deployment network. Verify NTP reachability and consistent time.
5. Have the storage owner confirm NFS export readiness, network path, permissions, and capacity. Do not start with an unverified datastore path.
6. Confirm the VCF Installer and component versions, licensing, credentials, and certificates. Preserve package verification evidence.
7. Walk through the parameter sheet with owners for host, network, DNS, NTP, storage, and identity fields. Mark all unresolved dependencies as blockers to the deployment window.
8. Start the installer only after the readiness record is complete, then monitor and retain the workflow output.

If the change window arrives before DNS and storage are confirmed, move the deployment rather than substituting temporary values into the production design. Unplanned substitutions create records and dependencies that later lifecycle operations must preserve. A repeatable deployment begins with controlled inputs, not with improvised values in the wizard.

:::predict The host list is complete, but two VLAN assignments and DNS records remain unconfirmed. Should the team use temporary values to preserve the change window?
No. Hold deployment until the network and DNS inputs are confirmed and tested from the deployment network. Temporary substitutions can create persistent host and appliance dependencies. Retain the completed worksheet and validation evidence so the installer receives values aligned with physical connectivity and name services.
:::

```oca-lab
{
  "id": "vcfadm-41b-deployment-readiness-branch",
  "title": "Decide whether the deployment inputs are ready",
  "prompt": "Use the unresolved VLAN and DNS evidence to decide how to handle the change window.",
  "start": "readiness-gate",
  "nodes": {
    "readiness-gate": {
      "prompt": "The new VCF host list is complete, but two VLAN assignments and required DNS records are unconfirmed. What is the safe readiness decision?",
      "choices": [
        {
          "label": "Mark the unresolved network and DNS inputs as blockers, confirm them with owners, and test resolution from the deployment network before running the installer.",
          "verdict": "best",
          "outcome": "The gate reflects actual dependencies",
          "explain": "The host inventory does not establish physical connectivity or name-service readiness. The deployment guidance calls for planning and configuration checks, so these unresolved values are material blockers.",
          "next": "evidence-review"
        },
        {
          "label": "Enter temporary VLAN IDs and host names so the installer can begin during the reserved window.",
          "verdict": "avoid",
          "outcome": "Temporary values can become platform dependencies",
          "explain": "Installer progress does not validate the physical switch configuration or DNS. Substitutions can persist in appliance and host configuration and complicate later operations."
        }
      ]
    },
    "evidence-review": {
      "prompt": "The network owner confirms VLAN mappings and DNS records. Which evidence should the change record retain before deployment?",
      "choices": [
        {
          "label": "Keep only a screenshot of the completed installer parameter page.",
          "verdict": "avoid",
          "outcome": "The parameter page does not prove dependency readiness",
          "explain": "Entered values can still be wrong or unreachable. A screenshot does not establish DNS answers or that the physical VLAN assignments match the design."
        },
        {
          "label": "Keep the reviewed network worksheet, forward and reverse resolution results from the deployment network, and confirmed owner sign-off with the other readiness checks.",
          "verdict": "best",
          "outcome": "The inputs can be traced and rechecked",
          "explain": "The worksheet documents intended values, while resolver checks test the path the installer will use. Owner confirmation connects logical assignments to the physical environment."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- Choosing an installer path before confirming whether the target is a new instance, a converted environment, or an imported workload domain.
- Assuming hardware compatibility from ESX installation alone.
- Reusing a four-host minimum from a new management-domain design for another pathway without checking its requirements.
- Leaving DNS, reverse lookup, NTP, MTU, or VLAN assignments unresolved until deployment begins.
- Using storage that has not been validated for path, permissions, capacity, and supported topology.
- Mixing software versions or retaining unverified installation media.
- Treating a completed worksheet as proof that physical network and storage teams have completed their work.
:::

:::exam-lens Exam focus
- Match deployment path to the current environment and intended VCF ownership.
- Identify host, storage, network, name service, and software readiness checks.
- Understand why management-domain minimums and pathway requirements must be verified for the chosen design.
- Use an approved parameter worksheet and validation results before deployment.
:::

## Summary

- VCF deployment paths establish different management scopes and inventory ownership.
- Validate hardware and software compatibility before opening the deployment workflow.
- Confirm physical network, DNS, NTP, certificate, and storage readiness with their owners.
- Treat host counts as path-specific requirements and check the applicable design.
- Retain the completed worksheet and validation evidence for operations and lifecycle work.
