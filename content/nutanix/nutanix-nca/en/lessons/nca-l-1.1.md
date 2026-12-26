---
id: nca-l-1.1
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-1.1]
lang: en
title: "Recognize Nutanix Cloud Infrastructure components and roles"
summary: "Explain how NCI brings compute, storage, networking, virtualization, and management together, and choose the right platform component for an operations task."
scenario: "An IT team is reviewing a proposed Nutanix cluster for a new business application. The service owner asks which layer runs virtual machines, which layer provides distributed storage, and where operators monitor the system. You need to describe the roles without confusing the platform components with optional products."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["Nutanix AOS: scale-out storage technology", "Nutanix AHV: lightweight cloud hypervisor built into NCI", "Prism: management UI including Prism Element and Prism Central"]
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["built directly into the Nutanix Cloud Infrastructure (NCI) platform", "managed entirely through Nutanix Prism", "modern, enterprise-grade hypervisor developed by Nutanix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional logistics company is replacing three separate systems for compute, storage, and virtualization. The procurement team has a Nutanix Cloud Infrastructure proposal, but the operations team wants to know what it will manage after installation. A change ticket asks you to map each platform component to its job before the first workload is migrated.
:::

## What you need to know

### Nutanix Cloud Infrastructure as a platform

Nutanix Cloud Infrastructure, or NCI, combines infrastructure software that runs on a cluster of servers. Nutanix describes NCI as a distributed platform that pools compute, storage, and networking resources. The goal is to manage those resources as an integrated system instead of operating unrelated appliances for each layer.

This description does not mean that every Nutanix product is the same thing. NCI is the infrastructure offering. AOS, AHV, Prism, Insights, and Life Cycle Manager each have a distinct role. The exact products and entitlements in a deployment depend on its NCI edition and design. When a project plan uses a product name, check the current vendor description instead of inferring its function from the name.

### AOS and distributed storage

Nutanix AOS provides the software storage layer for NCI. It combines storage resources across nodes and exposes storage for workloads. The NCI datasheet calls AOS a scale-out storage technology. As a cluster grows, administrators manage storage through the platform rather than treating each server's local disks as unrelated islands.

The distinction between physical capacity and usable capacity matters during planning. A storage view can show raw capacity, allocated space, and remaining capacity differently. Resiliency settings also affect how much space is available for workloads. Do not promise that all installed disk capacity is usable application capacity. Check the current cluster view and the selected data protection policy before approving a growth request.

### AHV and virtual machines

AHV is Nutanix's native hypervisor. It provides the virtualization layer that runs virtual machines on supported Nutanix infrastructure. Nutanix describes AHV as built into NCI. The AHV administration guide explains that AHV integrates virtualization with networking, infrastructure, and operations management through Prism.

For an operations team, this means the hypervisor is one part of a larger system. VM placement and availability depend on host capacity and cluster health. Virtual networking and storage are also platform concerns. If a VM will not start, looking only at the guest operating system can miss a host, capacity, or platform condition. Start with the VM's state in Prism, then correlate it with the cluster and host information available there.

### Prism and management

Prism is the management interface for Nutanix infrastructure. Nutanix identifies Prism Element and Prism Central as parts of the management experience. In general operational work, Prism Element is associated with a cluster, while Prism Central provides broader management across registered infrastructure. Check the current product guide for the exact workflow and release behavior before following a procedure.

The console helps operators inspect virtual machines, storage, networks, health, and performance. It also provides the interface for many administrative tasks. Prism is not the hypervisor and it is not the storage fabric. It is the management plane through which administrators observe and control platform resources.

### Supporting platform services

NCI includes supporting capabilities for operations and lifecycle work. Insights provides alerts and support information about managed infrastructure. Life Cycle Manager coordinates updates for Nutanix software and supported hardware components. Foundation and Foundation Central support initial deployment tasks. These services address different stages of the system lifecycle.

Do not treat an alerting feature as a replacement for monitoring or for an incident process. An alert is evidence that needs interpretation. A maintenance feature also does not remove the need to check compatibility, prerequisites, and system health before an upgrade. Follow the documented procedure for the specific product and release.

| Component | Main role | Operations question it helps answer |
|---|---|---|
| NCI | Integrated infrastructure platform | Which platform capabilities are part of the deployment? |
| AOS | Distributed storage software | Where does workload storage come from, and how is it managed? |
| AHV | Hypervisor for virtual machines | Which layer runs the guest VM? |
| Prism | Management interface | Where can an operator inspect and manage platform resources? |
| Insights | Health and support information | What alerts or support information need review? |
| Life Cycle Manager | Lifecycle coordination | Which software or firmware updates are available and applicable? |

## How it works in practice

An application team asks for a new test VM and storage for a database. First, identify which platform layer answers each request. The hypervisor runs the VM. The storage layer supplies its disks. The management interface lets an administrator review the request and perform the supported operation.

1. In Prism, locate the target cluster and review its health and available capacity before making a change.
2. Confirm the VM's intended network and storage placement with the application owner.
3. Use the supported Prism workflow to create or deploy the VM. Select the required compute, network, and storage settings.
4. After the operation, confirm that the VM appears in inventory and that its state and resource assignments match the change ticket.
5. Review the relevant health and alert views. Record any warning that needs follow-up before handing the VM to the application team.

This sequence keeps the roles clear. Prism is where the operator carries out and checks the work. AHV runs the virtual machine. AOS supplies its storage. The platform health information helps determine whether the system is ready for the next step.

If the change fails, keep the same separation while investigating. Identify which layer reports the failure and collect the related evidence before retrying the operation.

:::predict A database VM is powered on and visible in Prism, but its owner cannot reach the service network. The VM also has an attached data disk, and the cluster dashboard shows normal capacity. Which evidence should you check first to distinguish a virtual network assignment issue from an AHV compute or AOS storage issue?
Confirm the VM’s assigned virtual network and compare it with the approved service network, then inspect the guest address and relevant connectivity result. The VM being powered on and the disk being attached show that basic compute and storage objects exist, but neither proves the network path is correct. If network assignment matches, continue with guest configuration and the documented network checks. Do not resize CPU or change storage based on a reachability symptom.
:::

:::warning Common pitfalls
- **Calling Prism the hypervisor.** Prism is the management interface. AHV is the hypervisor in an AHV deployment.
- **Treating all local disk capacity as free workload capacity.** Resiliency and existing allocations affect usable capacity. Check the cluster view and protection requirements.
- **Assuming the product bundle is identical in every environment.** Confirm the licensed NCI edition and deployment design before promising a capability.
- **Troubleshooting a VM only from inside its guest operating system.** Check the VM state and related cluster health in Prism as well.
- **Starting an upgrade because an update is listed.** Review compatibility, prerequisites, and health before applying a lifecycle change.
:::

:::exam-lens Exam focus
- Match AOS to the software storage role and AHV to the native virtualization role.
- Explain why NCI is described as an integrated infrastructure platform.
- Identify Prism as the management interface and distinguish it from the components it manages.
- Recognize the separate operational roles of Insights and Life Cycle Manager.
:::

## Summary

- NCI combines compute, storage, and networking resources into an integrated platform.
- AOS provides the scale-out software storage layer.
- AHV is Nutanix's native hypervisor for running virtual machines.
- Prism is the management interface for platform resources.
- Insights and Life Cycle Manager support health review and lifecycle operations.
