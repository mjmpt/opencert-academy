---
id: vcfadm-l-2.3b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.3]
title: "Select between vSAN ESA and OSA"
summary: "Compare the two vSAN architectures against hardware, performance, capacity, and lifecycle requirements."
scenario: "An organization plans a VCF 9 refresh for a cluster whose existing storage devices are still supported. A new server proposal uses a different device layout. The storage lead must decide whether to retain vSAN OSA or move the new cluster to ESA."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/12/18/upgrading-vmware-cloud-foundation-5-2-to-9-0-the-top-10-questions-answered/
    title: "Upgrading VMware Cloud Foundation 5.2 to 9.0: The Top 10 Questions Answered"
    checked: 2026-12-18
    expect: ["hardware requirements for the vsan express storage architecture (esa) are significantly different", "check hardware and firmware compatibility with 9.0"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/10/16/why-vsan-esa-only-supports-nvme-solid-state-storage-devices/
    title: "Why vSAN ESA Only Supports NVMe Solid State Storage Devices"
    checked: 2026-12-18
    expect: ["support of vsan osa on all-flash configurations continues", "deprecation of hybrid clusters in vsan osa was announced in the vcf 9.0 release notes"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/announcing-availability-of-vsan-9-0/
    title: "Modernize Storage with VMware vSAN in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["next-generation express storage architecture", "vmfs and nfs datastore types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An organization plans a VCF 9 refresh for a cluster whose existing storage devices remain supported. A new server proposal uses a different device layout. The storage lead must decide whether to retain vSAN Original Storage Architecture (OSA) or use vSAN Express Storage Architecture (ESA) for the new cluster. The decision affects hardware qualification, capacity planning, policy behavior, and the upgrade path.

The two architectures are not a simple old versus new switch. VMware's October 2026 guidance says support for vSAN OSA all-flash configurations continues, while deprecation of OSA hybrid clusters was announced in the VCF 9.0 release notes. ESA has different hardware requirements and design characteristics. The administrator must identify the current OSA device layout and check the applicable lifecycle status before planning a VCF 9 refresh.
:::

## What you need to know

### Understand the architecture choice

vSAN is distributed storage integrated with vSphere. OSA and ESA describe different ways vSAN organizes and processes storage. The architecture choice determines which hardware design is supported and which storage capabilities and tradeoffs apply. A cluster's architecture must match the host device configuration and the supported VCF release.

VMware's current guidance distinguishes OSA all-flash from hybrid. Support for OSA all-flash configurations continues. Hybrid OSA clusters were deprecated in the VCF 9.0 release notes. The team should identify which type it operates and plan according to the appropriate product lifecycle. A VCF 9 adoption does not mean every OSA cluster has the same support status.

VMware's VCF 9 upgrade guidance also notes that ESA hardware requirements are significantly different and may not match existing hardware. The team should not assume an OSA server can run ESA just because it is already used for vSAN. Validate the full server and storage configuration before selecting a design.

### Compare hardware and lifecycle fit

Before choosing ESA, review the server model, storage controller, devices, firmware, and current compatibility requirements. Use the VMware Compatibility Guide and the current vSAN design documentation. Do not rely on a device name alone. Firmware and controller combinations can affect support.

For an existing OSA cluster, check that its hardware and firmware remain supported for the target VCF version. Plan upgrades according to the product lifecycle and interoperability requirements. For a new ESA cluster, validate the proposed hardware before purchase or deployment. This avoids discovering after delivery that the intended architecture is not supported on the selected server configuration.

### Evaluate workload needs

Compare the workload's performance, capacity, resilience, and operations requirements with what each architecture supports. Review the storage policy settings available for the target architecture. An old policy may include settings that have different applicability in another architecture. Do not copy a policy without checking its rules and the resulting compliance state.

Also consider the team's operational readiness. A storage design is not successful if operators do not know how to monitor capacity, review health, or respond to a policy compliance alert. Include the support model and staff training in the decision record.

| Decision area | Retain or deploy OSA | Select ESA |
|---|---|---|
| Existing hardware | Confirm whether the cluster is all-flash or hybrid and check its current lifecycle status | Check whether devices and server configuration meet ESA requirements |
| New hardware | Confirm the selected devices remain appropriate for OSA and supported | Validate the planned ESA hardware and firmware before deployment |
| Lifecycle plan | Continue a supported OSA lifecycle path and record future refresh decisions | Plan a new design or supported transition based on the workload and hardware |
| Storage policies | Review the existing rules and compliance state | Choose policies based on ESA capabilities and the current product guide |

The comparison does not imply a performance ranking. Use vendor-supported measurements and the workload's own requirements to make the choice.

### Separate architecture from datastore layout

The architecture is not the same decision as whether a workload uses an internal vSAN datastore or an external datastore. VCF may also use supported NFS and VMFS datastores. Confirm both the vSAN architecture and the overall datastore design. A team can choose supported external storage when that better matches its operational model or existing array requirements.

If the organization runs OSA and ESA clusters at the same time, label the architecture and capacity clearly in inventory and operations documentation. This helps service owners select the correct target and prevents an operator from applying an unsuitable storage policy to a different cluster type.

### Plan for change and validation

Changing architecture is a design and lifecycle project. It can involve new hardware, data movement, workload scheduling, storage policy review, capacity headroom, and recovery planning. Build a plan that identifies which VMs move, which datastore receives them, how the service will be validated, and how the team will respond if a migration fails.

For an upgrade, check the exact supported upgrade sequence and hardware compatibility for the current environment. Keep the existing supported architecture until the team has validated a replacement design. Do not treat a marketing name or a desired feature as evidence that the hardware is ready.

## How it works in practice

The team compares its existing OSA cluster with a proposed ESA refresh:

1. Record the current VCF and vSAN versions, host models, devices, controllers, firmware, and storage policies.
2. Verify that the existing OSA design remains supported for the planned VCF 9 target.
3. Collect the proposed ESA server and device specifications, then validate them against current vendor compatibility information.
4. Compare workload capacity, performance, resilience, and data placement needs with the policy options for each design.
5. Estimate the migration effort, required headroom, backup coverage, and time needed to validate the service.
6. Document whether the existing cluster will remain on OSA and whether new workloads justify a separate ESA cluster.
7. Test a representative workload and policy in the selected target before moving production VMs.

If the current OSA hardware is supported and meets the service objectives, the team can keep it while planning an ESA refresh separately. If the proposed ESA hardware is not supported, revise the design before ordering or deployment.

:::predict The existing OSA all-flash devices remain supported, while the proposed new servers have a different layout. Does this evidence require converting the existing cluster to ESA?
No. It supports evaluating the existing OSA all-flash cluster separately from the new server design. Check ESA hardware qualification and lifecycle guidance for the new cluster, and do not infer a mandatory conversion from a different proposed device layout.
:::

:::warning Common pitfalls
- Assuming all OSA configurations have the same lifecycle status. Distinguish all-flash from hybrid and check the current vendor notice.
- Assuming an ESA feature comparison is enough to qualify hardware. Validate the full server, device, controller, and firmware combination.
- Treating OSA and ESA as just different labels for the same cluster. Check architecture support and policy behavior.
- Reusing storage policies without reviewing their applicable rules. Confirm policy compliance on the target architecture.
- Migrating workloads without checking capacity and recovery plans. Estimate headroom and validate backups first.
- Replacing supported hardware just to use a newer architecture. Tie the change to workload needs and a supported design.
:::

:::exam-lens Exam focus
- Choose between ESA and OSA based on workload, supported hardware, and lifecycle requirements.
- Distinguish continued OSA all-flash support from the VCF 9.0 deprecation of OSA hybrid clusters.
- Review storage policy rules for the architecture in use.
- Plan architecture changes with compatibility, migration, and validation evidence.
:::

## Summary

- ESA and OSA are distinct vSAN architectures with different hardware requirements.
- OSA all-flash support continues, while OSA hybrid clusters were deprecated in VCF 9.0.
- Validate server, device, controller, firmware, and VCF compatibility before choosing ESA.
- Review storage policies and lifecycle requirements for the selected architecture.
- Make the architecture decision from workload needs and an operationally supported design.
