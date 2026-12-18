---
id: vcfarch-l-2.1
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-2.1]
title: "Based on a scenario, differentiate between VCF architecture options"
summary: "Compare VMware Cloud Foundation 9.0 deployment pathways, fleet topologies, and storage models to select the right option for a given scenario."
scenario: "An IT director asks whether to rebuild four legacy vSphere clusters from scratch, import them into VCF 9.0, or deploy a second VCF instance with external NFS and VMFS storage."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["all clusters within the vcenter server are imported and configured as part of a workload domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/announcing-availability-of-vsan-9-0/
    title: "Modernize Storage with VMware vSAN in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["external storage options with vmfs and nfs datastore types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

You are leading architecture discovery for a manufacturing company running four mature vSphere clusters inside a single existing vCenter Server instance. Two clusters support shop-floor ERP workloads backed by an existing enterprise Fibre Channel array using VMFS datastores. The other two clusters run analytics workloads on local NVMe hardware. The CIO submits planning ticket ARC-3108 asking you to recommend a VMware Cloud Foundation (VCF) 9.0 target architecture before the next hardware refresh budget closes.

Stakeholders propose three competing paths: wipe and rebuild everything as a single greenfield VCF instance, import the existing vCenter Server directly into a VCF 9.0 workload domain, or split the footprint across multiple VCF instances inside one VCF Fleet. To make a defensible recommendation, you need to compare deployment pathways, fleet scope, and storage options side by side against real operational constraints.

## What you need to know

VCF 9.0 gives architects more flexibility than earlier releases, both in how environments are onboarded and in how fleets and storage are structured. Differentiating between options requires matching each capability to the scenario's constraints rather than chasing a one-size-fits-all template.

### Comparing core VCF 9.0 architecture options

The table below summarizes the key decisions an architect must weigh when evaluating VCF 9.0 deployment pathways, multi-instance design, and storage models.

| Architecture Dimension | Option A | Option B | Key Differentiator in a Scenario |
| --- | --- | --- | --- |
| Deployment Pathway | Greenfield VCF deployment | Import existing vCenter Server environment | Greenfield gives a clean baseline; import preserves running workloads when hardware is already eligible |
| Import Scope | Single workload domain import | Separate vCenter Server per target domain | When importing, all clusters within the vCenter Server are imported and configured as part of a workload domain |
| Management Topology | Single VCF instance | Multiple instances of VCF in a VCF Fleet | A VCF Fleet groups multiple instances under unified operations while keeping separate fault or upgrade boundaries |
| Primary Storage Model | vSAN 9.0 hyperconverged storage | External storage options with VMFS and NFS datastore types | vSAN fits standardized NVMe refresh builds; VMFS/NFS preserves existing SAN or NAS investments |

### Deployment pathways: greenfield versus brownfield import

A greenfield deployment installs a fresh management domain and new workload domains on unallocated hardware. Choose greenfield when existing hosts are end-of-life, when legacy network designs violate target standards, or when security teams demand a clean rebuild with zero inherited drift.

When existing infrastructure meets VCF 9.0 prerequisites, importing reduces migration effort and downtime. However, architects must understand the exact import boundary rule: when you convert an existing environment, all clusters within the vCenter Server are imported and configured as part of a workload domain. You cannot cherry-pick half the clusters in a single vCenter Server and leave the rest unmanaged during import. If shop-floor ERP clusters and analytics clusters must belong to different workload domains with separate maintenance policies, they cannot remain inside the same vCenter Server during the import operation.

### Single instance versus multiple instances in a VCF Fleet

In VCF 9.0, a VCF Fleet is a new VCF 9.0 term for the top-level operational grouping that brings private cloud operations and governance together. Multiple instances of VCF can be deployed within a single VCF Fleet.

- Choose a **single VCF instance** when all workloads share one datacenter region, operate under unified compliance rules, and can tolerate coordinated platform lifecycle management. This minimizes management component footprint.
- Choose **multiple instances of VCF** inside a VCF Fleet when distinct business units, sovereign regions, or high-risk production tiers require independent upgrade windows, separate failure domains, or isolated management planes while still benefiting from shared VCF Fleet visibility.

### Storage options: vSAN 9.0 versus external storage

Storage often decides whether a brownfield scenario is financially viable. VCF 9.0 supports vSAN 9.0 for software-defined, policy-driven storage built directly on ESXi host drives. Alongside vSAN, VCF 9.0 also supports external storage options with VMFS and NFS datastore types.

- Use **vSAN** when refreshing compute and storage together, when predictable scale-out capacity is needed, and when teams want tight lifecycle and policy alignment inside VCF.
- Use **external storage (VMFS or NFS)** when existing SAN or NAS arrays still have multi-year depreciation remaining, when specialized array replication is mandated by disaster recovery contracts, or when compute and storage must scale independently.

## How it works in practice

Apply a structured elimination workflow when answering scenario ticket ARC-3108.

1. **Inspect existing vCenter Server boundaries first.** Because all clusters within the vCenter Server are imported and configured as part of a workload domain, evaluate whether all four clusters share the same lifecycle and security requirements. In this scenario, ERP and analytics have very different change-window tolerances.
2. **Check storage lifecycle and array contracts.** The ERP clusters already sit on supported Fibre Channel storage with VMFS datastores. Leveraging external storage options with VMFS and NFS datastore types avoids forcing an unnecessary storage hardware rip-and-replace during the current budget year.
3. **Evaluate VCF Fleet topology.** Ask whether separate datacenter locations or independent regulatory upgrades justify multiple instances of VCF. If both ERP and analytics reside in the same facility under one IT operations team, a single VCF instance inside one VCF Fleet reduces overhead. If regional plant sovereignty requires independent upgrade schedules, deploy multiple instances of VCF joined into a single VCF Fleet.
4. **Decide between import and rebuild.** If the existing vCenter Server hosts are compatible and the team accepts grouping all four clusters into one workload domain, import saves months of VM migration. If ERP and analytics must sit in separate workload domains, plan a phased migration where new analytics hardware starts greenfield and legacy ERP clusters follow separately.
5. **Document the tradeoff for leadership.** Present both cost impact and operational risk side by side. Never hide the fact that greenfield costs more upfront in temporary swing hardware, while brownfield import carries legacy configuration baggage that must pass pre-checks.

## Common pitfalls

- **Assuming selective cluster import from one vCenter Server**: Architects often design an import path that grabs two of four clusters while leaving two behind. In VCF 9.0, all clusters within the vCenter Server are imported and configured as part of a workload domain.
- **Forcing vSAN where external storage is required**: Ignoring external storage options with VMFS and NFS datastore types leads to inflated budgets and failed proposals when customers already own viable SAN or NAS arrays.
- **Over-engineering multi-instance topologies**: Deploying multiple instances of VCF without a concrete isolation, sovereignty, or scale requirement adds management footprint and operational complexity for zero business benefit.
- **Confusing VCF Fleet with a single workload domain**: A VCF Fleet is a broader operational construct that can span multiple instances of VCF, not a synonym for a single vCenter Server or cluster group.
- **Ignoring change-window alignment**: Placing latency-sensitive production ERP workloads and experimental analytics workloads inside the same lifecycle boundary creates scheduling conflicts whenever patching windows arise.

## Exam focus

Objective `vmware-vcf-arch-2.1` presents realistic customer scenarios and asks you to select the best-fit VCF 9.0 architecture option.

- Read import scenarios carefully for the number of clusters inside each existing vCenter Server. Remember that all clusters within the vCenter Server are imported and configured as part of a workload domain.
- Know what a VCF Fleet represents in VCF 9.0 and when multiple instances of VCF should be deployed inside a fleet versus staying with a single instance.
- Watch for storage hints such as existing Fibre Channel arrays, remaining depreciation, NFS shares, or independent compute-to-storage scaling. Those cues point toward external storage options with VMFS and NFS datastore types rather than replacing everything with vSAN.
- Weigh operational overhead against isolation requirements. When a scenario states "one datacenter, one team, lowest management footprint," favor simpler single-instance options. When it highlights separate failure domains, regional isolation, or independent upgrade cycles, favor multiple instances of VCF.

## Summary

Differentiating between VCF 9.0 architecture options starts with matching scenario constraints to platform capabilities. Greenfield builds offer clean baselines while brownfield imports save migration time under one critical rule: all clusters within the vCenter Server are imported and configured as part of a workload domain. A VCF Fleet unifies operations across single or multiple instances of VCF, and storage design can pair vSAN 9.0 with external storage options using VMFS and NFS datastore types where business needs demand it.
