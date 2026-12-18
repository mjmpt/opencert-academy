---
id: ncpmci-l-2.4
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-2.4]
lang: en
title: "Convert VM workloads"
summary: "Plan, execute, and validate cross-hypervisor and cross-cloud VM migrations to AHV using Nutanix Move, pre-migration checks, VirtIO driver preparation, and low-downtime cutovers."
scenario: "A datacenter consolidation project requires migrating 40 production VMs from VMware vSphere and Hyper-V clusters onto Nutanix AHV with minimal downtime and verified rollback options."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/move
    title: "Nutanix Move"
    checked: 2026-12-18
    expect: ["nutanix move", "vddk-less", "vsphere, hyper-v", "automate vm cut-over"]
  - url: https://www.nutanix.com/blog/flexible-vm-migrations-to-the-nutanix-cloud-platform-with-move-directpath
    title: "Flexible VM Migrations with Move DirectPath"
    checked: 2026-12-18
    expect: ["nutanix move migration tool", "orchestrated workflow that helps prepare, validate, and migrate workloads"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your company is retiring a legacy virtualization cluster and consolidating forty business workloads onto Nutanix AHV. Application owners will only approve short weekend cutover windows, and several Windows and Linux VMs use static IP addresses tied to strict firewall rules. Migrating manually with offline exports takes too long and invites driver errors. You need to deploy Nutanix Move, validate prerequisites, seed data in advance, and run rehearsed low-downtime cutovers.

## What you need to know

### Nutanix Move architecture and capabilities

Nutanix Move is a purpose-built migration appliance that orchestrates VM conversions across hypervisors and clouds into Nutanix AHV (on-premises or on Nutanix Cloud Clusters). It supports source environments such as VMware vSphere (ESXi), Microsoft Hyper-V, AWS, Azure, and other supported targets without requiring application refactoring or code changes.

Modern Nutanix Move workflows support VDDK-less migration options on supported versions, simplifying deployment by removing the need to install extra proprietary transfer libraries. Administrators can drive migrations through the guided Move web UI or automate bulk waves using REST APIs.

### Pre-migration discovery and compatibility checks

Before creating migration plans, inventory every source VM thoroughly:

- Guest operating system version and support status on AHV.
- Disk format, total size, thin versus thick allocation, and attached raw device mappings (RDMs) or shared cluster disks.
- Network adapters, VLAN mappings, and whether static IP addresses must be retained after cutover.
- Snapshot chains on the source hypervisor (clear stale snapshots before seeding).
- Available storage capacity, CPU, and memory headroom on the target AHV cluster.

Ensure network connectivity exists between the source hypervisor management plane, the Nutanix Move appliance, and the target Prism Central/Prism Element cluster. Confirm firewall rules permit required data transfer ports so initial bulk seeding runs at full throughput.

### Guest preparation and driver injection

Moving a VM from ESXi or Hyper-V to AHV changes the virtual hardware presented to the guest operating system. Nutanix Move automates guest preparation during the migration workflow: it can inject VirtIO drivers into Windows guests, configure network IP retention scripts, uninstall or disable conflicting legacy guest tools where appropriate, and prepare the target VM configuration.

For automatic preparation to work smoothly, verify that guest credentials supplied in the migration plan have local administrator or root privileges. Test at least one pilot VM for each major OS family (for example, Windows Server, RHEL/CentOS, and Ubuntu) before scheduling a twenty-VM production wave.

### Data seeding, delta sync, and cutover phases

Nutanix Move minimizes downtime by separating bulk data transfer from final cutover:

1. **Seeding (Initial Full Copy):** Copies the source VM's disks to the target AHV container while the source VM stays online serving production traffic.
2. **Continuous / Periodic Delta Sync:** Captures changed blocks since the last sync and transfers only the differences, keeping the target copy nearly current.
3. **Cutover:** During the approved maintenance window, Move triggers a final delta sync, gracefully shuts down the source VM, completes the final transfer, converts virtual hardware, and powers on the target VM on AHV with the mapped network settings.

Keep the source VM powered off (not immediately deleted!) after cutover. Retaining the untouched source VM for an agreed rollback period (such as 48 to 72 hours) provides a fast recovery option if an unexpected application issue surfaces after go-live.

### Post-migration validation

After a VM boots on AHV, verify guest IP address, DNS resolution, default gateway, disk mounts, application services, and monitoring agents. Confirm Nutanix Guest Tools (NGT) are installed and healthy if required for backups or DR policies. Apply the VM's Prism Central categories so Flow security policies and protection policies attach immediately.

| Migration phase | Source VM state | Main activity |
|---|---|---|
| Discovery & prep | Online | Check OS support, disks, NICs, firewalls, and target capacity |
| Pilot test | Online (test VM) | Validate VirtIO injection, IP retention, and app startup |
| Initial seeding | Online | Transfer full disk images to target AHV container |
| Delta sync | Online | Replicate changed blocks repeatedly to shrink cutover lag |
| Cutover | Gracefully powered off | Final delta sync, hardware conversion, target VM boot on AHV |
| Validation & soak | Powered off (rollback copy) | Verify app health, NGT, categories, and monitoring |

## How it works in practice

Run a controlled migration wave for ten production VMs using Nutanix Move:

1. Deploy the Nutanix Move appliance VM inside the target environment, assign a static IP, DNS, and NTP settings, and sign in to the Move UI.
2. Add both the source environment (vSphere or Hyper-V) and the target Nutanix Prism environment as registered endpoints inside Move.
3. Verify firewall reachability and clear old snapshots from the ten source VMs.
4. Create a migration plan grouping the ten VMs, map source networks to target AHV VLAN or overlay subnets, select the target storage container, and choose IP retention settings.
5. Run automated pre-checks inside Move to catch missing credentials, unsupported disk types, or insufficient target space before seeding begins.
6. Start the plan during business hours so initial seeding and delta syncs complete well ahead of the weekend change window.
7. During the cutover window, trigger Cutover for the wave. Move stops the source VMs, completes the final sync, and boots the VMs on AHV.
8. Validate application health, assign Prism Central categories, confirm backups/protection policies, and hold the powered-off source VMs until the rollback window closes.

## Common pitfalls

- **Migrating unsupported raw disks or clustered disks blindly.** Shared cluster disks or RDMs require special handling (such as Nutanix Volumes) rather than standard vDisk conversion.
- **Forgetting to test IP retention on a pilot VM.** Network driver swaps can reset static IPs to DHCP if guest preparation fails silently.
- **Deleting source VMs immediately after target boot.** Removing the source copy eliminates your fastest rollback path during the post-cutover soak period.
- **Leaving stale snapshots on source VMs.** Deep snapshot chains slow down change tracking and inflate seeding time.
- **Skipping Prism Central categories after migration.** Uncategorized VMs can miss Flow microsegmentation rules or DR protection policies on day one.

## Exam focus

- Know the supported sources and capabilities of Nutanix Move (including vSphere, Hyper-V, cloud sources, VDDK-less workflows, and automated cutover).
- Understand the separation between initial seeding, delta sync, and final cutover to minimize downtime.
- Remember why VirtIO drivers, guest credentials, and IP retention validation matter before bulk waves.
- Always keep the source VM powered off as a rollback copy until post-migration verification completes.

## Summary

- Nutanix Move orchestrates low-downtime VM migrations from vSphere, Hyper-V, and public clouds to AHV without refactoring.
- Pre-migration checks catch unsupported disks, snapshot chains, firewall blocks, and target capacity limits early.
- Bulk seeding and delta syncs keep source workloads running while minimizing final cutover outage time.
- Automated guest preparation injects VirtIO drivers and preserves IP configuration on supported guests.
- Validate application health, attach categories, and retain powered-off source VMs through the rollback period.
