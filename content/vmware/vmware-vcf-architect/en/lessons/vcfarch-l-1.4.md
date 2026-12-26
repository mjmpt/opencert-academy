---
id: vcfarch-l-1.4
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-1.4]
title: "Differentiate between availability, manageability, performance, recoverability and security (AMPRS)"
summary: "Map stakeholder non-functional requirements accurately to the five AMPRS design qualities and balance trade-offs in a VMware Cloud Foundation 9.0 architecture."
scenario: "A healthcare provider consolidates clinical imaging, billing, and research clusters onto VCF 9.0 and asks your team to classify competing non-functional requirements without conflating availability with recoverability."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
    title: "Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation"
    checked: 2026-12-18
    expect: ["fault domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
    title: "Why VCF 9.0 Improves IT Operations and Management"
    checked: 2026-12-18
    expect: ["network metrics and properties", "network operations"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
    title: "Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads"
    checked: 2026-12-18
    expect: ["unauthorized file changes", "auto-remediates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
During a design review for a regional healthcare system, three department leads submit conflicting tickets. The radiology director asks for zero unplanned interruptions when a single server chassis or rack loses power. The compliance officer demands automated detection and rollback of unauthorized file changes across clinical workloads, along with verifiable backups that restore patient billing systems within two hours after a ransomware event. Meanwhile, the IT operations director asks for a single operational dashboard displaying network metrics and properties alongside storage health so a small night-shift team can triage incidents quickly.

All of these statements are non-functional requirements (NFRs), yet solving them requires completely different architectural controls. In VMware Cloud Foundation design methodology, architects classify every NFR using the **AMPRS** framework: **Availability**, **Manageability**, **Performance**, **Recoverability**, and **Security**. Getting the classification right ensures you design the proper control, avoid paying twice for the wrong feature, and explain trade-offs clearly to leadership.
:::

## What you need to know

### The five AMPRS design qualities

**Availability** measures the ability of a system or service to remain accessible and operational when components fail or maintenance occurs. It is about *staying up* and eliminating single points of failure. In VCF 9.0, availability mechanisms include vSphere HA, redundant host uplinks, dual top-of-rack switches, and vSAN fault domain configurations that tolerate host or rack failures without stopping production workloads. Availability targets are often stated as uptime percentages (such as 99.95% or 99.99%) or tolerance statements (such as surviving N+1 host failure).

**Manageability** measures how efficiently the platform can be deployed, monitored, patched, upgraded, scaled, and operated over its lifecycle. It focuses on day-two operations, visibility, repeatability, and human effort. In VCF 9.0, manageability encompasses centralized fleet operations, unified dashboards that surface network metrics and properties to streamline network operations, automated lifecycle upgrades, standardized naming and tagging, and infrastructure-as-code templates that eliminate manual ticket queues.

**Performance** measures how fast and predictably the platform executes workloads under normal and peak demand. It covers throughput, latency, IOPS, CPU ready time, memory contention, and network packet loss. In VCF 9.0, performance decisions include NVMe storage tiers, CPU overcommit ratios, NUMA alignment, dedicated NIC bandwidth allocation, and quality-of-service policies that prevent noisy-neighbor workloads from degrading latency-sensitive databases.

**Recoverability** measures how quickly and cleanly a service can be restored *after* a disruptive failure, data corruption, site outage, or cyber incident. It is governed by **RPO** (Recovery Point Objective: maximum acceptable data loss measured in time) and **RTO** (Recovery Time Objective: maximum acceptable time to restore service). Unlike availability (which prevents downtime during normal component failures), recoverability focuses on coming back after downtime already happened using backups, snapshots, replication, orchestrated disaster recovery plans, and tested restoration runbooks.

**Security** measures how effectively the platform protects confidentiality, integrity, and availability of systems and data against unauthorized access, tampering, or policy drift. In VCF 9.0, security spans identity federation and MFA, least-privilege RBAC, encryption in transit and at rest, isolated virtual networks, micro-segmentation, certificate lifecycle automation, and continuous compliance enforcement that detects unauthorized file changes and auto-remediates configuration drift.

### Comparing the five AMPRS qualities

| Quality | Core question | Key metrics and targets | Typical VCF 9.0 mechanisms | Example statement |
| --- | --- | --- | --- | --- |
| Availability | Does the service stay up when a component fails? | Uptime %, N+1/N+2 redundancy, single points of failure | vSphere HA, vSAN fault domain design, redundant NICs/ToRs, DRS | "Clinical apps must survive a full rack loss without outage." |
| Manageability | How easily can staff operate, monitor, and upgrade it? | MTTR, patch window length, operator-to-host ratio | Centralized network operations, network metrics and properties, lifecycle automation, tagging | "Operators must view cluster and network health from one console." |
| Performance | How fast and responsive is it under load? | IOPS, latency (ms), throughput (Gbps), CPU ready %, packet loss | vSAN ESA, CPU/memory sizing, QoS limits, 25/100 GbE uplinks | "Database write latency must stay below 2 ms during peak billing." |
| Recoverability | How fast and completely can we restore after a disaster? | RPO, RTO, backup success rate, DR test pass rate | Immutable backups, replication, orchestrated DR failover, runbooks | "Restore billing databases to the secondary site within 2 hours with 15-minute RPO." |
| Security | How well are systems and data protected from threats and drift? | Zero critical CVEs, audit findings, drift remediation time | RBAC, MFA, micro-segmentation, encryption, auto-remediation of unauthorized file changes | "Detect and remediate unauthorized OS config drift continuously." |

### Differentiating Availability from Recoverability

The single most common point of confusion on both real projects and certification exams is separating **Availability** from **Recoverability**. Remember this distinction:

- **Availability prevents or masks a failure** so users keep working with little or no interruption (for example, configuring three or more vSAN fault domains so a rack failure does not drop storage quorum).
- **Recoverability restores a service after a failure or corruption** that availability could not prevent, such as a ransomware attack, accidental database drop, or regional power loss (for example, restoring clean data from immutable backups or failing over via DR orchestration).

Redundancy and high availability do **not** replace backups. If an administrator accidentally deletes a critical table, synchronous replication faithfully replicates the deletion in milliseconds. Recoverability protects you from logical errors and disasters; availability protects you from component failures.

### Balancing AMPRS trade-offs

AMPRS qualities frequently pull against one another, and every design decision improves some qualities while pressuring others:

- **Security versus Manageability**: Strict network isolation, jump hosts, and manual firewall approvals reduce blast radius (higher security) but can slow troubleshooting and self-service delivery (lower manageability). Automation and continuous compliance enforcement that auto-remediates drift help preserve both qualities simultaneously.
- **Security versus Performance**: Enabling payload inspection, heavy encryption, or deep packet logging increases CPU overhead and latency (lower performance). Architects offset this with hardware offload capabilities or scoped policies.
- **Availability versus Cost and Manageability**: Adding extra fault domains, dual-site replication, or dedicated standby hardware raises uptime (higher availability) while increasing capital spend and operational complexity.
- **Recoverability versus Performance**: Aggressive backup or snapshot schedules lower RPO (higher recoverability) but can consume storage IOPS and network bandwidth during busy windows (lower performance).

## How it works in practice

When evaluating any VCF 9.0 design decision, score its impact across all five AMPRS qualities using a consistent decision-impact table:

1. **Tag every non-functional requirement with one primary AMPRS letter.** Avoid assigning three letters to one requirement; if a statement genuinely spans two concerns (such as "encrypted backups restored within 1 hour"), split it into one Security requirement (encryption) and one Recoverability requirement (1-hour RTO).
2. **Design controls specific to that letter.** Match `A` to redundancy and fault domain layout, `M` to unified visibility (including network metrics and properties for network operations) and lifecycle automation, `P` to capacity sizing and latency budgets, `R` to RPO/RTO backup and DR architecture, and `S` to identity, segmentation, encryption, and drift remediation.
3. **Document positive and negative impacts explicitly.** For every major design decision (for example, enabling vSAN encryption at rest or consolidating two clusters into one), write a short justification plus a clear statement of its impact on Availability, Manageability, Performance, Recoverability, and Security.
4. **Verify whether mitigations are needed.** Whenever a decision introduces a *negative* AMPRS impact (such as reduced performance due to synchronous encryption), either accept it with stakeholder sign-off or add a compensating control (such as hardware AES-NI offload and CPU headroom).

:::predict The billing cluster meets its 2 ms write-latency target in normal operation. During a rack maintenance window, latency rises to 5 ms, while workloads remain online and the latest backup restore test met its recovery objective. The service owner reports slow transactions, not an outage. Which AMPRS quality is directly failing, and why do the other observations not change that classification?
Performance is directly failing because measured write latency exceeds the stated 2 ms target. Continued service availability and a successful restore test describe separate qualities. They are useful evidence, but neither proves that the latency requirement is met during maintenance.
:::

:::warning Common pitfalls
- **Using high availability as a substitute for backups.** Configuring stretched clusters or high fault tolerance does not protect against ransomware, malware, or operator deletion. Always document dedicated Recoverability controls.
- **Treating compliance solely as paperwork.** Modern Security design requires continuous technical enforcement, such as detecting unauthorized file changes and automatically remediating drift, not just annual audit checklists.
- **Overlooking Manageability during sizing.** A hyper-optimized cluster architecture that saves five percent on hardware can double troubleshooting time if it mixes inconsistent hardware profiles, lacks standardized tagging, or hides network operations telemetry across disconnected tools.
- **Ignoring the downstream impact of Performance limits.** Setting overly strict QoS caps or high CPU overcommit ratios to save money often creates cascading latency spikes during failover events, turning a Performance shortcut into an Availability incident.
:::

The maintenance window gives the operations team a useful competing explanation: the cluster stayed online, so the incident might appear to be an availability success. That is true but incomplete. Availability describes whether a service remains usable through a component event. The service owner supplied a measurable response-time target, and the observation is 5 ms against a 2 ms limit. The performance requirement is breached even though availability did not fail.

The restore test also matters, but it answers a different question. A restore that met its recovery objective demonstrates evidence about recovery after a failure. It does not explain the maintenance latency or show that a production transaction meets its response target. Mixing these categories can create a false green status in a review packet. Keep the observations as separate rows and link each to its own acceptance evidence.

Resolution starts with scope and measurement. Confirm that the 2 ms target applies during maintenance, determine whether it is an average or a percentile bound, and compare the same measurement window and workload mix. If the threshold is confirmed, investigate contention and capacity behavior during the maintenance event, then evaluate a design or operational mitigation. The evidence here does not identify a root cause, so an architect should not blame storage, network, or CPU prematurely. Record online service as availability evidence, the restore result as recoverability evidence, and the measured latency exceedance as a performance issue with an accountable owner.

:::exam-lens Exam focus
Objective `vmware-vcf-arch-1.4` on the 2V0-13.25 exam asks you to classify requirements and design decisions into **A**, **M**, **P**, **R**, or **S**. Memorize the trigger words:

- **Availability**: uptime, no single point of failure, survive host/rack failure, N+1, fault domain, continuous access during maintenance.
- **Manageability**: ease of administration, single pane of glass, automated patching, consistent naming, network operations visibility, network metrics and properties, reduced MTTR.
- **Performance**: latency, throughput, IOPS, bandwidth, response time, CPU ready, no noisy neighbors, sizing headroom.
- **Recoverability**: RPO, RTO, backup, restore, disaster recovery, failover test, data corruption recovery, ransomware restoration.
- **Security**: RBAC, least privilege, encryption, MFA, micro-segmentation, compliance enforcement, unauthorized file changes, auto-remediation, audit logging.

When a question describes a trade-off, carefully identify which quality is *improved* and which quality is *negatively affected*.
:::

## Summary

- **AMPRS** groups non-functional requirements into five distinct design qualities: **Availability**, **Manageability**, **Performance**, **Recoverability**, and **Security**.
- **Availability** keeps workloads running during component failures; **Recoverability** restores workloads and data after downtime or corruption using defined RPO and RTO targets.
- **Manageability** reduces operational friction through unified tooling, automation, and clear network operations visibility; **Performance** ensures predictable speed and latency; **Security** defends confidentiality, integrity, and compliance continuously.
- Every VCF 9.0 design decision should explicitly document its AMPRS impacts and compensating controls so trade-offs remain transparent to stakeholders.
