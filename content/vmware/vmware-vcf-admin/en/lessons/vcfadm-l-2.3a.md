---
id: vcfadm-l-2.3a
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.3]
title: "Choose and configure storage for a vSphere workload"
summary: "Match workload storage needs to vSAN or supported external datastore choices."
scenario: "An infrastructure change adds a reporting workload to a VCF workload domain. The application owner asks for resilient storage, but the ticket does not say whether the cluster should use vSAN, NFS, or VMFS on Fibre Channel. The administrator must gather requirements before choosing the datastore design."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/announcing-availability-of-vsan-9-0/
    title: "Modernize Storage with VMware vSAN in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["modernize storage with vmware vsan", "vmfs and nfs datastore types", "vvols will be deprecated beginning with vvf/vcf 9.0"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["clusters configured using external storage using nfs, vmfs on fc, iscsi", "vcf 9 provides several deployment pathways"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An infrastructure change adds a reporting workload to a VMware Cloud Foundation (VCF) workload domain. The application owner wants resilient storage for the virtual machines. The ticket does not say whether the cluster should use vSAN or an external datastore such as NFS or VMFS on Fibre Channel. The storage team also has a maintenance window and an existing array contract to consider.

The administrator should gather workload and platform requirements before selecting a datastore. Storage choice affects capacity planning, host connectivity, failure handling, operations ownership, and how the VM storage policy is expressed. The selection should follow the supported VCF design for that workload domain.
:::

## What you need to know

### Define the storage requirement

Start with the workload's required capacity, performance, availability, growth, and recovery behavior. Record the expected number of VMs, disk sizes, I/O profile, and retention needs. Ask whether data must remain on a particular array or whether the platform team can provide storage from host-local devices. Confirm who monitors capacity and who responds to a storage alert.

Do not treat “resilient storage” as a complete requirement. It could mean the VM must tolerate a device failure, a host failure, or a site event. Those are different failure scopes. The requirement should state which event the service must withstand and what recovery time is acceptable. The storage design and policy can then reflect the actual service objective.

### Compare vSAN and external datastore choices

vSAN uses storage devices in ESX hosts to provide a distributed datastore for a vSphere cluster. In VCF 9, vSAN is integrated with the platform and supports cluster-based management and policies. An external datastore can be provided through supported NFS, VMFS on Fibre Channel, or iSCSI configurations. The organization may already have an array, data protection procedure, and storage operations team for those options.

These options have different ownership and operational paths. With vSAN, host devices, cluster health, storage policies, and capacity are managed as part of the vSphere environment. With external storage, the team must ensure host connectivity to the storage network, supported multipathing, datastore presentation, array capacity, and coordination with the storage administrator. The exact design must follow the current compatibility and product documentation.

| Storage choice | Typical management boundary | Questions to resolve |
|---|---|---|
| vSAN datastore | vSphere cluster and its storage policies | Are host devices and cluster design supported? Which resilience and capacity policies match the workload? |
| NFS datastore | External storage service presented over the IP network | Are network paths, permissions, capacity, and storage ownership defined? |
| VMFS on Fibre Channel | External array presented through the storage fabric | Are zoning, paths, multipathing, datastore ownership, and array operations ready? |
| iSCSI datastore | External block storage over the IP network | Are dedicated network paths, target access, multipathing, and operations responsibilities confirmed? |

The table gives review questions, not a universal ranking. Select the storage option the VCF design supports and the operations team can maintain.

### Confirm vSAN architecture and hardware fit

If the team selects vSAN, check whether the cluster uses the Express Storage Architecture (ESA) or Original Storage Architecture (OSA). Their hardware and design characteristics differ. A cluster's existing devices may not meet the requirements for a different architecture. Do not select an architecture based only on a feature comparison or a capacity estimate. Confirm the host configuration against the current VMware Compatibility Guide and vSAN design documentation.

For new VCF 9 deployments, the vSAN ESA option may be available depending on the supported hardware and deployment model. Existing clusters can continue with an appropriate supported architecture. The choice should account for current hardware, performance needs, available capacity, and the team's upgrade path.

### Configure storage access as part of the host design

The datastore must be visible to the hosts that will run the workload. For external storage, verify the storage network or fabric, permissions, paths, and host presentation. For vSAN, verify that each host and device is eligible and that the cluster configuration follows the intended design. In either case, check that vCenter displays the expected datastore and that the target cluster can use it.

The administrator should avoid making storage changes during VM placement without checking their scope. A datastore mounted on one host may not be available to the full cluster. A shared datastore can also be presented with inconsistent permissions or paths. Confirm the storage view from each participating host before assigning production workloads.

### Account for current product support

VCF 9 storage decisions must use current product names and support information. VMware states that vVols begin deprecation in VVF and VCF 9.0, while VMFS and NFS remain supported external datastore types. Deprecation is a lifecycle status, not proof that existing data can be removed without a migration plan. If a workload still depends on vVols, review its migration and support requirements before upgrading or changing the storage design.

## How it works in practice

The reporting service has 12 VMs, each with a 200 GB data disk. The team expects moderate read activity during business hours and needs the VMs to tolerate a host failure. It also must retain reports under the existing backup policy. The administrator works through this sequence:

1. Confirm the storage objective and failure scope with the service owner. Record capacity, performance, recovery, and retention requirements.
2. Ask the platform and storage teams which VCF-supported storage choices they can operate for this workload domain.
3. If using vSAN, verify the cluster architecture, host devices, capacity, and policy options. If using external storage, verify the datastore type, host paths, access, and array capacity.
4. Confirm the datastore is visible and usable from every host that may run the VMs.
5. Apply the storage policy that corresponds to the approved requirement and verify its compliance.
6. Deploy a non-production VM, confirm disk placement and access, then check monitoring and backup coverage.
7. Record the selected datastore, policy, capacity owner, and operational contact in the change record.

This process separates application requirements from the storage implementation. If the requirement changes from host failure tolerance to site-level recovery, the team should revisit the design rather than assuming the same datastore policy covers both.

:::predict The reporting workload needs resilient storage, but its request does not state datastore preference, host access, or failure objective. Is “resilient” enough to select vSAN?
No. Gather the failure objective, capacity and performance needs, host connectivity, and supported architecture constraints first. Compare vSAN, NFS, and VMFS on Fibre Channel against that evidence before selecting a datastore.
:::

:::warning Common pitfalls
- Choosing storage before clarifying the failure scope. Determine whether the service needs device, host, or site resilience.
- Assuming vSAN and an external array have the same management responsibilities. Identify who handles capacity, connectivity, and alerts.
- Selecting ESA without confirming device and host compatibility. Check current vendor support and design requirements.
- Treating datastore visibility on one host as cluster-wide access. Verify all participating hosts and paths.
- Ignoring a deprecation notice for a workload that depends on vVols. Plan its lifecycle before a platform change.
- Applying a policy without checking compliance. Confirm that the VM receives the intended storage service level.
:::

:::exam-lens Exam focus
- Match workload capacity, performance, and availability needs to a supported datastore design.
- Distinguish vSAN from external NFS, VMFS, and iSCSI storage responsibilities.
- Verify host, cluster, and datastore compatibility before deployment.
- Identify when an existing storage dependency requires a migration or lifecycle review.
:::

## Summary

- Translate the workload's service objective into measurable storage requirements.
- vSAN and external datastores differ in architecture and operational ownership.
- Check the current vSAN architecture and hardware support before choosing it.
- Verify storage connectivity and visibility from every host in the target cluster.
- Apply and validate a policy that matches the approved service requirement.
