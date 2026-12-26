---
id: vcfarch-l-3.10
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.10]
title: "Design a Workload Migration / Onboarding strategy"
summary: "Plan brownfield convergence, VCF upgrades, and workload migration waves to onboard existing vSphere environments onto VMware Cloud Foundation safely."
scenario: "A manufacturing enterprise needs to onboard 1,400 legacy vSphere virtual machines into VCF 9.0 without disrupting factory production schedules."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/05/how-to-converge-a-vmware-vsphere-environment-to-vmware-cloud-foundation-9-0/
    title: "How to Converge a VMware vSphere Environment to VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["the vcenter will be added as a workload domain", "configuration changes to support the import"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/12/18/upgrading-vmware-cloud-foundation-5-2-to-9-0-the-top-10-questions-answered/
    title: "Upgrading VMware Cloud Foundation 5.2 to 9.0: The Top 10 Questions Answered"
    checked: 2026-12-18
    expect: ["check hardware and firmware compatibility with 9.0"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A global manufacturing enterprise operates four legacy vSphere environments alongside one existing VCF 5.2 deployment, hosting 1,400 virtual machines that run ERP, warehouse tracking, and plant scheduling software. Leadership wants to consolidate onto VMware Cloud Foundation 9.0 over the next nine months while keeping factory shift disruptions near zero.

The architecture team must decide which environments should be converged in place as VCF workload domains, which should upgrade from VCF 5.2 to 9.0, and which workloads should migrate onto freshly built clusters. The plan must account for hardware lifecycle status, firmware readiness, network dependencies, change window limits, and clear rollback criteria before each onboarding wave begins.
:::

## What you need to know

A workload migration or onboarding strategy bridges the gap between a target VCF architecture and day-one production operations. Architects must never treat onboarding as a single bulk file copy. Successful designs evaluate source environment health, choose between convergence, in-place upgrade, and workload migration, sequence workloads into low-risk waves, and verify compatibility before touching production.

### Onboarding paths: converge, upgrade, or migrate

Not every existing environment should follow the same path into VCF 9.0:

- **Converge (import) existing vSphere into VCF:** When existing hardware, licensing, storage, and networking meet VCF requirements, you can converge the environment so the vCenter will be added as a workload domain. Convergence reduces data movement and downtime, though the platform team may need to apply configuration changes to support the import, such as aligning identity, SSO domains, DNS, NTP, certificates, or cluster settings.
- **Upgrade existing VCF (for example, 5.2 to 9.0):** When a site already runs VCF, an upgrade path preserves domain boundaries while advancing management and workload stacks. Before scheduling maintenance, always check hardware and firmware compatibility with 9.0 across servers, storage controllers, and NICs so unsupported components do not block the upgrade.
- **Migrate workloads to a greenfield VCF domain:** When legacy hardware is near end of life, network topology is heavily entangled, or the team wants a clean baseline with new NSX segments and automation guardrails, build a new VCF domain and migrate workloads in planned waves.

### Discovery and dependency mapping

Before choosing a path for any application, complete a structured discovery phase. Inventory virtual machine counts, CPU and memory consumption, storage IOPS, guest operating system versions, virtual hardware levels, snapshots, connected ISOs, and IP addressing. Equally important, map application dependencies: database connections, batch jobs, firewall rules, load balancer pools, authentication endpoints, and backup schedules.

Outdated guest operating systems, hard-coded IP addresses, and legacy clustering configurations frequently dictate whether a workload can move live or requires a scheduled cutover window.

### Comparison of VCF onboarding strategies

| Strategy | Best suited for | Downtime profile | Hardware requirement | Key preparation task |
| --- | --- | --- | --- | --- |
| vSphere convergence (import) | Healthy vSphere clusters staying on current hardware | Minimal to none for workloads | Must satisfy VCF 9.0 compatibility | Apply configuration changes to support the import |
| VCF in-place upgrade | Existing VCF 5.2 environments on supported servers | Controlled maintenance windows | Check hardware and firmware compatibility with 9.0 | Pre-check readiness and validate management backups |
| Greenfield migration | End-of-life hardware, major redesign, messy legacy network | Zero to planned cutover per wave | New target hardware capacity | Build target domain, NSX segments, and wave plan |
| Hybrid phased onboarding | Large estates with mixed hardware ages and app criticality | Varies by tier and wave | Combination of existing and new capacity | Sequence low-risk waves before critical apps |

### Wave planning and cutover design

Organize migrations into repeatable waves rather than moving hundreds of interdependent systems at once. Start with a pilot wave of low-risk internal tools to validate runbooks, network reachability, backup registration, and monitoring alerts. Progress to non-production tiers, then medium-priority business apps, and finish with tightly coupled Tier 1 production services.

For each wave, define entry criteria (backups verified, target capacity confirmed, DNS TTL lowered, stakeholder sign-off), execution steps, post-migration validation tests, and a go/no-go rollback checkpoint.

### Network, IP, and security readiness

Migration speed often depends more on networking than on compute or storage. Decide early whether workloads will retain existing IP addresses via Layer 2 extension during transition or receive new IP addresses on target NSX overlay segments. Confirm firewall rules exist for both source and target subnets so dependent services continue communicating during mixed-state operation. Update monitoring agents, backup jobs, and CMDB records as part of the cutover checklist, not weeks afterward.

## How it works in practice

Turn an onboarding strategy into an executable program using six structured steps:

1. **Inventory and assess every source cluster.** Collect compute, storage, network, ESXi version, vCenter topology, and server hardware details from all legacy sites. Flag end-of-life servers, unsupported firmware, orphaned snapshots, and legacy OS versions immediately.
2. **Verify compatibility and prerequisites.** For environments slated for upgrade or convergence, check hardware and firmware compatibility with 9.0 against official compatibility guides. Document any firmware updates, storage driver alignments, or BIOS changes needed before the import or upgrade window.
3. **Assign an onboarding path per cluster and application.** Group compatible vSphere clusters into convergence candidates where the vCenter will be added as a workload domain. Route existing VCF 5.2 domains to the upgrade track. Assign aging clusters and tightly segmented compliance workloads to greenfield migration onto new VCF clusters.
4. **Remediate blockers before migration windows.** Clear stale snapshots, disconnect stale ISO mounts, standardize NTP and DNS records, and apply required configuration changes to support the import. Lower DNS TTL values ahead of cutover waves that change IP addresses or load balancer endpoints.
5. **Execute pilot and phased waves.** Run a small pilot wave first during a low-impact change window. Measure actual transfer throughput, cutover duration, and validation effort. Adjust wave sizes based on real bandwidth and staff capacity instead of theoretical maximums.
6. **Complete post-migration stabilization and decommissioning.** Confirm backups succeed against the new target, verify monitoring metrics and alerts flow into VCF Operations, and validate security policies. Hold legacy source data or clusters in a short rollback safety window before reclaiming hardware and retiring old vCenter instances.

At the manufacturing enterprise, the architect sequences the two newest plant vSphere clusters for convergence after completing configuration changes and firmware updates. The oldest warehouse cluster is replaced with a greenfield VCF domain, and workloads migrate during scheduled weekend maintenance windows one production line at a time.

:::predict The oldest warehouse cluster has unsupported lifecycle components, while a newer plant cluster appears compatible but still needs import configuration work; what onboarding paths should the architect plan?
Assess the newer cluster for convergence after its import configuration and compatibility gates, and plan the warehouse workloads for a greenfield target with dependency-based waves.
:::

:::warning Common pitfalls
- **Skipping hardware and firmware compatibility checks.** Discovering an unsupported RAID controller or NIC driver during a VCF 9.0 upgrade or import halts the maintenance window and forces a rollback.
- **Migrating blindly without dependency mapping.** Moving a web front-end to a new domain while its database stays behind across a congested or firewalled link degrades performance or breaks application login.
- **Overlooking required import configuration changes.** Treating vSphere convergence as a single-click operation ignores prerequisites such as SSO alignment, DNS/NTP accuracy, certificate trust, and cluster compliance adjustments.
- **Running massive waves before validating a pilot.** Scaling straight to hundreds of VMs hides subtle issues in backup policies, firewall rules, DNS updates, or monitoring registration until dozens of teams are impacted simultaneously.
- **Forgetting Day 2 integrations during cutover.** A migrated VM that runs cleanly yet misses backups, SIEM logging, or vulnerability scanning introduces silent operational and compliance risk.
- **Retiring source capacity too quickly.** Reclaiming or wiping source clusters before a full business cycle and backup verification complete removes your fastest rollback option.
:::

:::exam-lens Exam focus
For exam `2V0-13.25` objective `vmware-vcf-arch-3.10`, expect scenario questions asking you to select and justify the right onboarding strategy:

- Choose among **convergence (import)**, **in-place upgrade**, and **greenfield migration** based on hardware lifecycle, downtime tolerance, network complexity, and target VCF design.
- Recognize that in vSphere convergence to VCF 9.0, **the vCenter will be added as a workload domain**, and pre-work often requires **configuration changes to support the import**.
- Prioritize **hardware and firmware compatibility checks with 9.0** as a mandatory gate before upgrade or convergence execution.
- Apply **wave-based migration planning** with pilots, clear entry and exit criteria, dependency grouping, and rollback checkpoints.
- Balance business downtime constraints against network bandwidth, IP preservation needs, and operational team capacity.

Watch for exam clues such as aging hardware, tight maintenance windows, multi-tier application dependencies, or strict regulatory cutover approvals. Document trade-offs and risks for whichever path you recommend.
:::

### Build waves around service dependencies

A migration inventory becomes useful when it describes relationships and change limits, not just virtual machine totals. For the manufacturing estate, the 1,400 machines should be grouped by application service, plant, owner, criticality, and dependency. ERP database nodes, warehouse scanners, and plant scheduling services can have different outage tolerance even if they share a cluster. Record the source and target network, identity dependencies, backup policy, monitoring owner, and maintenance window for each service group.

The four legacy environments do not imply one universal onboarding path. For each cluster, capture hardware model, firmware, ESXi and vCenter state, storage design, network dependencies, and operational ownership. A convergence candidate needs evidence that its environment meets the relevant VCF 9.0 requirements and that required configuration changes for import are planned. An existing VCF 5.2 domain belongs on an upgrade assessment path, including hardware and firmware compatibility checks. A cluster with end-of-life components or tangled network dependencies may be a stronger greenfield migration candidate. Mark unknown readiness as a blocker, not as presumed compatibility.

The production schedule shapes wave size. A pilot should be small enough to observe and recover, but representative enough to exercise the relevant network, backup, monitoring, and application checks. A low-risk internal service can test the runbook, while a later plant wave needs its own service owner and change window. Do not use a successful pilot for one application to claim that a tightly coupled ERP service is ready. Wave evidence should be specific to the workload class and dependencies tested.

Each wave needs entry criteria that can be checked before the window: source and target capacity, verified backup, approved change, dependency owner availability, and agreed network behavior. The runbook should list execution order, validation steps, the go/no-go checkpoint, and a named decision maker. Define rollback triggers in observable terms, such as failed application transaction checks or unavailable required integrations. “Rollback if issues occur” is too vague to guide a time-limited change.

IP preservation and address change both carry coordination work. If the design retains addresses through a supported transition approach, confirm how the source and target networks coexist and how security controls apply. If addresses change, update DNS, firewall policy, load balancing, monitoring, backup, and CMDB records in the same planned sequence. DNS TTL reduction alone does not update clients that cache results or services configured with fixed addresses. Test the actual application path from its dependent systems.

After a wave, verify service behavior and Day 2 controls before declaring completion. Confirm backup registration and a successful backup, monitoring visibility, security policy application, and owner acceptance. Keep the source available according to the approved rollback period. Decommission only after the responsible owners confirm the evidence and the retention requirements are met. This creates a staged program in which lessons from one wave can change later plans without treating every workload as identical.

## Summary

A strong VMware Cloud Foundation workload migration and onboarding strategy matches each source environment to the right path: converging compatible vSphere clusters so the vCenter is added as a workload domain, upgrading existing VCF domains after verifying hardware and firmware compatibility with 9.0, or migrating workloads in phased waves to greenfield domains. Complete discovery and dependency mapping first, execute required configuration changes ahead of import windows, validate with a pilot wave, confirm Day 2 backups and monitoring after every cutover, and keep documented rollback paths active until workloads stabilize.
