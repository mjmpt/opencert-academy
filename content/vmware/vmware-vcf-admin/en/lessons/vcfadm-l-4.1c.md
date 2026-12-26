---
id: vcfadm-l-4.1c
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.1]
title: "Build a VCF instance and management domain"
summary: "Choose the appliance model and validate the management domain deployment sequence."
scenario: "An organization approved a new VCF instance for a production site. The architect must choose the appliance model and make sure management services have the compute and network capacity they need before the first workload domain is added."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["a high availability model is recommended for production environments", "sddc manager 9 is installed or upgraded", "management domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["each workload domain is built with its own vcenter server", "a vcf fleet can comprise of multiple vcf instances", "a high availability model is recommended for production environments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An organization approved a new VCF instance for a production site. The architect must choose the appliance model and make sure management services have the compute and network capacity they need before the first workload domain is added.

A VCF instance includes a management domain and can include one or more VI workload domains. The management domain hosts the components that build and manage the environment. Workload domains isolate virtual infrastructure capacity for application workloads. Plan both layers before deployment because the management domain supports the lifecycle and operations of the environment that depends on it.
:::

## What you need to know

### Management domain responsibilities

The management domain contains the core VCF management components and their supporting vSphere infrastructure. It provides the control plane for the VCF instance, including management services such as vCenter, NSX, SDDC Manager, VCF Operations, and other selected components according to the deployment model. The exact deployed appliances differ between models and releases. Keep the management domain sized for the services it hosts, their availability requirements, and future fleet growth.

Each workload domain is built with its own vCenter Server for management. It uses its own cluster and associated network and storage design. This separation gives administrators a clear boundary for workload capacity, ownership, and lifecycle operations. Do not treat a workload domain as merely a folder or resource pool under the management domain.

### Select an appliance model for availability

The deployment-pathways article describes a Simple Model and a High Availability Model with different appliance footprints. The Simple Model uses fewer appliances and may fit evaluation, nonproduction, or smaller environments where the reduced availability characteristics are acceptable. The article recommends the High Availability Model for production environments. It deploys additional appliances to improve protection against component or hardware failure.

The exact appliance counts in product articles are release-specific. Confirm the currently supported bill of materials, sizing guidance, and design requirements for the version being installed. Compare the model against workload criticality, recovery objectives, infrastructure capacity, and operational staffing. A smaller footprint is not a production availability plan by itself. A larger footprint also requires adequate host, storage, network, and backup capacity.

| Planning factor | Simple Model consideration | High Availability Model consideration |
|---|---|---|
| Appliance footprint | Fewer management appliances and lower initial resource use | Additional management appliances consume planned capacity |
| Availability | Review the failure protection that the selected topology provides | Designed for stronger availability across selected management services |
| Site use | Use when the documented availability level matches the environment | Recommended in the cited VCF 9 guidance for production environments |
| Operations | Validate recovery and backup procedures for each component | Validate placement, network, storage, and recovery across appliance nodes |

### Sequence the first deployment

The VCF Installer collects deployment parameters, validates them, and orchestrates the selected workflow. The deployment sequence establishes the management cluster and its storage and network configuration, deploys the management domain components, and registers the environment for ongoing operations. If the Supervisor option is selected in the cited deployment pathway, a VKS appliance is also deployed. Follow the workflow for the chosen version rather than assuming an appliance appears in every model.

Before starting, verify host readiness, DNS and time services, storage paths, network mappings, licenses, and credentials. Review the appliance sizing and placement plan. Confirm the management network can reach the services required for deployment, and that certificates and names align with the approved FQDN plan. Keep a copy of the input parameters and validation outputs.

After the workflow completes, verify component health and inventory registration. Confirm that management vCenter can manage the intended cluster, VCF Operations can see the instance, lifecycle inventory is populated, and required components report healthy. A successful installer completion is one checkpoint. Operational readiness also requires component health, backup coverage, access control, and documented ownership.

### Keep production capacity and recovery in view

Management appliances consume compute, memory, storage, and network bandwidth. Reserve room for growth, temporary lifecycle operations, and failure recovery. Use the supported placement design to distribute availability components. Verify that a single host or datastore failure does not invalidate the availability assumptions in the architecture.

Plan management component backups and recovery procedures. Keep credentials, certificates, DNS, NTP, and network dependencies documented and managed. Recovery testing should verify that the team can restore management access and resume operations. The management domain is not an ordinary application cluster, so its recovery dependencies deserve explicit runbooks and ownership.

## How it works in practice

The organization chooses the production High Availability Model for a new instance and intends to add a VKS-enabled workload domain after initial deployment.

1. Confirm the new-instance deployment path and the target site, management domain, and initial workload domain scope.
2. Select the supported High Availability Model for the installed VCF version. Check the latest appliance sizing and bill of materials.
3. Reserve cluster compute, storage, and management network capacity for all management appliances plus growth and lifecycle operations.
4. Validate host compatibility, VLANs, IP pools, DNS, reverse lookup, NTP, credentials, licenses, and certificates.
5. Review the deployment parameter sheet with network, storage, identity, and operations owners. Resolve every blocker before the maintenance window.
6. Run installer validation, review failures and warnings, and correct the underlying input or dependency.
7. Deploy the management domain and wait for component workflows to finish. Verify vCenter, SDDC Manager, VCF Operations, and other selected components.
8. Confirm backup and recovery ownership, document the VCF inventory, then plan the workload domain and Supervisor activation as separate follow-on work.

If the management deployment completes but VCF Operations does not discover the expected inventory, check registration and management connectivity before creating workload domains. Do not continue scaling on a partially registered platform. Correct the management-plane integration and verify the fleet view first.

:::predict The production plan selects the High Availability Model, but the management domain has no reserved storage for additional appliances or recovery. Is the model choice alone sufficient readiness evidence?
No. The selected model must be supported for the installed release and backed by compute, storage, network, placement, and recovery capacity. Production guidance recommends the High Availability Model, but that recommendation does not establish that the site can host and recover its components.
:::

:::warning Common pitfalls
- Choosing an appliance model based only on initial resource cost rather than availability requirements.
- Treating the management domain as an ordinary workload domain.
- Assuming appliance counts from an older article apply unchanged to every release.
- Under-sizing compute or storage for management services, upgrades, or recovery.
- Starting the installer with incomplete DNS, network, storage, or certificate inputs.
- Treating installer completion as proof that backups, access controls, or inventory registration are ready.
- Adding workload domains before validating management component health.
:::

:::exam-lens Exam focus
- Explain the role of the management domain and its relationship to workload domains.
- Select an appliance model based on availability and production requirements.
- Identify validation and sequencing steps for a new VCF instance.
- Verify component health and management registration after deployment.
:::

## Summary

- The management domain hosts the core services that operate a VCF instance.
- Workload domains have separate vCenter-managed compute and workload boundaries.
- Choose the appliance model and sizing from current release guidance and availability needs.
- Validate deployment inputs and preserve installer evidence.
- Confirm inventory registration, health, backup, and recovery plans before scaling.
