---
id: ncpmci-l-2.1
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-2.1]
lang: en
title: "Perform VM management"
summary: "Create, clone, template, live-migrate, and govern AHV virtual machines using Prism Central, VM placement policies, high availability, and Nutanix Guest Tools."
scenario: "Application teams request standardized Linux and Windows VMs with strict host separation for database pairs, reliable failover during host maintenance, and clean guest integration for snapshots and IP reporting."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["creating and managing virtual machines (vms)", "high availability (ha)", "live migration", "managed entirely through nutanix prism"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism Datasheet"
    checked: 2026-12-18
    expect: ["vm lifecycle management", "prism central management plane"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise platform team is consolidating dozens of manually built application servers onto AHV. A service request asks for two database VMs that must never run on the same physical host, a web tier built from a repeatable golden image, and verified guest tooling so application-consistent snapshots and Disaster Recovery IP reconfiguration work reliably. Ad hoc VM creation without clear placement rules, resource sizing, and lifecycle templates leads to inconsistent builds and avoidable downtime during host patching.
:::

## What you need to know

### VM provisioning, images, and templates

AHV manages the full VM lifecycle directly through Prism Element and Prism Central. Standardize provisioning by uploading validated OS ISOs and hardened disk images into the Prism Central Image Service. From a golden VM image, you can create VM templates to deploy repeatable builds with approved CPU, memory, disk, and network baselines.

When deploying Windows VMs on AHV, ensure the Nutanix VirtIO drivers are available during installation so the guest operating system recognizes virtual SCSI storage controllers and network adapters cleanly. After OS installation, install Nutanix Guest Tools (NGT) to enable Self-Service Restore (SSR), Volume Shadow Copy Service (VSS) application-consistent snapshots, guest OS IP/script integration during DR failovers, and smooth guest shutdowns.

### Compute sizing and resource management

Right-size vCPU and memory allocations based on real workload baselines rather than over-allocating resources "just in case." On virtualized hosts, oversized vCPU counts can increase CPU scheduling wait times and reduce consolidation efficiency. Monitor CPU Ready or contention indicators in Prism after deployment before adding more vCPUs to a slow VM.

Pay attention to memory reservation and hot-add behavior for production workloads. Verify whether the guest operating system supports hot-adding CPU or memory before assuming a resize can run without a reboot. Document maintenance windows when offline resizing or virtual hardware updates are required.

### High Availability (HA) and live migration

AHV provides built-in High Availability (HA) to protect VMs from physical host failures. If a host fails, AHV HA automatically restarts its affected VMs on surviving hosts in the cluster. Configure HA reservation mode intentionally (such as Best Effort versus Reserve Segments) so critical environments know whether sufficient failover capacity is reserved to restart every protected VM during a single-host outage.

Live migration moves running VMs between healthy hosts in the same cluster without downtime, preserving network and storage access. Operators rely on live migration during host maintenance windows, firmware upgrades, and thermal or load balancing events. Ensure that CPU families or EVC-compatible modes align across hosts in the cluster, and confirm that all destination hosts have identical VLAN trunking for the VM's attached subnets.

### Affinity and anti-affinity policies

Workload placement policies govern which hosts VMs should share or avoid:

- **VM-Host Affinity:** Restricts a VM (or group of VMs) to run on a specific subset of hosts. This is common for strict software licensing boundaries or specialized hardware requirements such as GPUs.
- **VM-VM Anti-Affinity:** Ensures paired VMs, such as Active Directory domain controllers, DNS servers, or clustered database nodes, always run on different physical hosts so one hardware failure cannot take down both peers.

Review affinity rules before every host maintenance event. An overly rigid VM-Host affinity rule tied to too few hosts can block VM evacuation or prevent HA restarts during an unexpected failure.

### Categories, snapshots, and lifecycle hygiene

Attach Prism Central categories to every VM at creation time to represent its environment, application tier, owner, and DR tier. Categories keep security policies, protection policies, and cost reports aligned automatically as VM counts grow.

Treat VM snapshots as short-term rollback points before patching or software upgrades, not as long-term backups. Remove stale snapshots once the change window is verified so storage space and metadata stay clean.

| AHV VM capability | Operational purpose | Key prerequisite or check |
|---|---|---|
| Image Service & Templates | Consistent, repeatable VM builds | Include VirtIO drivers for Windows guests |
| Nutanix Guest Tools (NGT) | VSS snapshots, SSR, DR scripting | Verify guest agent service stays healthy |
| Live Migration | Zero-downtime host evacuation | Matching VLAN trunks and host headroom |
| AHV High Availability (HA) | Auto-restart VMs after host failure | Sufficient failover reserve capacity |
| VM-VM Anti-Affinity | Keep HA peers on separate hosts | At least as many healthy hosts as peer VMs |
| VM-Host Affinity | Pin VMs to licensed or GPU hosts | Avoid pinning to a single host without backup plan |

## How it works in practice

Follow this standard workflow when provisioning a highly available two-node database tier on AHV:

1. Verify target cluster health, CPU/memory headroom, and HA reservation status in Prism Central.
2. Deploy the two database VMs from the approved golden VM template, ensuring the guest OS uses VirtIO storage and network adapters.
3. Mount and install Nutanix Guest Tools (NGT) on both VMs, enabling VSS quiescing and guest mobility as required by the DR plan.
4. Assign the correct Prism Central categories (such as `Environment:Production`, `AppTier:Database`, and `DRTier:Gold`) so security and protection policies attach automatically.
5. Create a VM-VM anti-affinity policy that includes both database VMs, and verify in Prism that they currently reside on different AHV hosts.
6. Test a controlled live migration of one VM to a third healthy host to confirm network connectivity, storage access, and anti-affinity compliance remain intact.
7. Confirm both VMs appear in backups/protection policies and document their names, categories, and assigned policies in the ticket.

### Diagnose placement and guest integration separately

A VM request can combine several goals that require different controls. Host separation is a placement requirement. Repeatable configuration is a provisioning requirement. Restart after host loss is an availability requirement. Guest-aware snapshot or recovery actions depend on guest integration. Treating all four as a template problem creates a polished but incomplete deployment. A template can standardize virtual hardware and selected configuration, but it does not by itself guarantee anti-affinity, validate application recovery, or prove that guest tools work.

For the database pair, first confirm the policy applies to both named VMs and that its scope matches the intended cluster. Check actual host placement after initial power-on and after maintenance. A policy that exists but does not cover one VM is not evidence of separation. If both VMs appear on one host, plausible causes include an incorrect policy scope, a disabled or incompatible rule, or a placement state that has not converged. Do not infer success from the policy label alone. Capture VM names, host names, policy membership, and the time of the observation in the change record.

For the web tier, compare the deployed VM with the approved template: image version, CPU, memory, disk layout, network, and any required VirtIO package. If a VM behaves differently, distinguish a stale image from a guest-specific failure. A clean deployment from the current template provides a comparison point, but it should not overwrite a working production VM before the application owner approves the change. Track image ownership and patch dates so a template remains a controlled baseline rather than a copied legacy state.

HA and live migration answer different questions. Migration moves a running VM during planned work when the source and destination can support it. HA responds to host failure by restarting affected VMs elsewhere, which involves interruption while the guest boots. Therefore, a successful migration test does not prove application recovery after host loss. Validate resource headroom, restart priority, guest boot behavior, and application health through an approved maintenance exercise. Keep the scope small and confirm monitoring and backup jobs remain healthy afterward.

NGT evidence should also be specific. Confirm the guest reports the expected IP information and that the required snapshot or recovery integration is available for that operating system. If an application-consistent snapshot fails, possible causes include absent or unhealthy guest tooling, an application writer problem, or a policy that requests a different consistency method. Review the guest and platform status before reinstalling tools blindly. This diagnostic separation shortens outages and avoids changing a healthy template to solve a guest-local issue.

:::predict Both database VMs are powered on, but Prism shows them on the same host after maintenance. The anti-affinity policy lists only one VM. What should be corrected before declaring host separation restored?
Correct the policy membership so both database VMs are in scope, then verify their host placement after the policy takes effect. A policy name or a one-VM membership cannot establish separation. Record the two VM-to-host mappings before closing the maintenance ticket.
:::

:::warning Common pitfalls
- **Using snapshots as permanent backups.** Snapshots share the cluster fate and should not replace off-cluster replication or backup policies.
- **Over-allocating vCPUs to solve slow performance.** Assigning unnecessary vCPUs increases host scheduling latency rather than speeding up single-threaded apps.
- **Forgetting VirtIO drivers in Windows builds.** Missing drivers block disk detection during setup or degrade storage and network performance.
- **Ignoring anti-affinity rules after hardware maintenance.** Always verify paired critical VMs land on separate hosts after host restarts or evacuations.
- **Skipping NGT installation for DR-protected VMs.** Missing NGT prevents automated post-failover IP scripts and application-consistent VSS snapshots.
:::

:::exam-lens Exam focus
- Know the roles of the Image Service, VM templates, VirtIO drivers, and Nutanix Guest Tools (NGT).
- Explain how AHV High Availability (HA) differs from live migration.
- Distinguish VM-Host affinity from VM-VM anti-affinity and choose the right policy for licensing versus resiliency scenarios.
- Understand why Prism Central categories should be applied consistently during VM provisioning.
:::

## Summary

- Prism Central manages the complete AHV VM lifecycle, from images and templates to live migration and HA.
- Nutanix Guest Tools (NGT) enables application-consistent snapshots, Self-Service Restore, and automated DR guest operations.
- AHV HA restarts VMs after host failure, while live migration moves running VMs with zero downtime.
- Use VM-VM anti-affinity to separate redundant peers and VM-Host affinity for licensing or hardware constraints.
- Assign categories consistently and remove temporary change-window snapshots promptly.
