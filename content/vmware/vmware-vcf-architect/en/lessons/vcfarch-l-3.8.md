---
id: vcfarch-l-3.8
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.8]
title: "Design for Recoverability"
summary: "Plan backup, restore, replication, and disaster recovery strategies in VMware Cloud Foundation to meet business RPO and RTO targets."
scenario: "A regional healthcare provider requires documented recovery designs for both its VCF management components and clinical workloads after a ransomware outage."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
    title: "Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation"
    checked: 2026-12-18
    expect: ["fault domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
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
During a quarterly risk review, a regional healthcare provider asks the platform architecture team to redesign recoverability for its VMware Cloud Foundation (VCF) private cloud. Two months earlier, a storage firmware defect corrupted a shared datastore and caused a six-hour delay on a secondary site. Leadership now wants a formal recovery design that covers both infrastructure management components and tenant workloads.

Business stakeholders define two recovery tiers. Tier 1 clinical applications need a Recovery Point Objective (RPO) of 15 minutes and a Recovery Time Objective (RTO) of 1 hour. Tier 2 administrative workloads accept an RPO of 4 hours and an RTO of 8 hours. The security team adds a third requirement: backups must survive credential compromise or ransomware encryption on the primary production site. The architect must translate these requirements into clear VCF recovery decisions, document fault domain boundaries, and account for how multiple instances of VCF fit into a broader recovery topology.
:::

## What you need to know

Recoverability is the R in the AMPRS design framework (Availability, Manageability, Performance, Recoverability, Security). Availability keeps services running during isolated component failures. Recoverability restores data, configurations, and operations after severe events such as site loss, logical corruption, ransomware, or failed upgrades. An architect must never treat availability mechanisms as substitutes for recoverability. A vSAN fault domain or a stretched cluster protects against host or rack failure, yet it immediately replicates corrupted files or deleted databases to surviving copies.

### Core recovery objectives and metrics

Every recoverability design begins with measurable business targets:

- **Recovery Point Objective (RPO):** The maximum acceptable amount of data loss measured in time. An RPO of 15 minutes means replication or backup snapshots must complete at least every 15 minutes.
- **Recovery Time Objective (RTO):** The maximum acceptable downtime from outage declaration until the service is usable again. RTO includes detection, decision making, failover execution, validation, and DNS or network cutover.
- **Maximum Tolerable Downtime (MTD):** The outer limit beyond which business impact becomes unacceptable. Your RTO plus validation buffer should remain below MTD.
- **Work Recovery Time (WRT):** The time needed after infrastructure recovery to reconcile transactions, run database integrity checks, and verify application sign-in.

When requirements conflict with budget or bandwidth, record the gap as a design decision and risk. For example, if WAN latency or link capacity cannot sustain a 15-minute RPO for all workloads, narrow the strict RPO tier to critical databases and place file shares on a longer interval.

### Protecting VCF management versus workload domains

VCF separates platform management from tenant workloads through management and workload domains. A resilient recovery design handles both planes in the correct order. If a disaster wipes out the primary site, you cannot simply start restoring tenant virtual machines before identity, vCenter, NSX, and VCF Operations components are reachable and consistent.

File-based backups cover management appliances such as vCenter Server and NSX Manager. Configuration backups and export snapshots cover automation blueprints, network policies, and VCF Fleet inventory. When you operate a VCF Fleet where multiple instances of VCF can be deployed across sites, document which instance owns shared fleet services and how identity or DNS dependencies resolve if one instance goes offline.

### Fault domains and failure isolation

Fault domains limit the blast radius of hardware failures. In vSAN designs, placing hosts into distinct fault domains (such as separate racks with independent power and top-of-rack switches) prevents a single rack failure from exhausting data availability. At the application layer, distributing database replicas or web nodes across fault domains reduces correlated outages.

Still, fault domains do not protect against operator error or malicious encryption. Pair fault-domain placement with immutable backups, isolated recovery credentials, and off-site replication.

### Comparison of recovery mechanisms

| Mechanism | Primary protection scope | Typical RPO | Typical RTO | Protects against logical corruption |
| --- | --- | --- | --- | --- |
| vSAN fault domains | Host, rack, or chassis failure | Zero (synchronous within cluster) | Seconds to minutes | No |
| Stretched cluster | Single site outage or metro link loss | Zero (synchronous) | Minutes | No |
| Asynchronous replication | Regional site disaster | Minutes to hours | Minutes to hours | Partially (with point-in-time snapshots) |
| File-based management backup | Appliance config loss or failed patch | Hours to daily | 30 minutes to several hours | Yes |
| Immutable off-site backup | Ransomware, deletion, total site loss | Hours to daily | Hours to days | Yes |

### Upgrade and compatibility rollback planning

Planned changes create recoverability risk too. Before upgrading VCF components, check hardware and firmware compatibility with 9.0 across hosts, storage controllers, and network adapters. Verified compatibility prevents boot failures or unsupported storage driver states after maintenance. Always capture fresh configuration and file-based backups immediately before a change window, and document rollback criteria so operators know when to abort and restore instead of troubleshooting past the maintenance limit.

## How it works in practice

Start a VCF recoverability design with a dependency map and a tiered recovery catalog. Work through these steps during the architecture workshop:

1. **Classify workloads into recovery tiers.** Group clinical databases, identity services, billing platforms, and lab workloads by business impact. Assign one RPO, one RTO, and one retention period to each tier. Avoid creating custom targets for every single virtual machine, because exceptions multiply operational complexity during an outage.
2. **Design the management plane recovery sequence.** Document the exact boot and restore order: physical network and out-of-band management, DNS and NTP, Active Directory or identity provider, storage fabric, vCenter Server, NSX Managers, VCF Fleet operations components, and then workload domains. Store offline copies of emergency runbooks and break-glass credentials outside the primary VCF environment.
3. **Separate fault domains from recovery domains.** Use vSAN fault domains and cluster affinity rules to survive rack failures inside a data center. Place backup repositories, replication targets, and DR orchestration appliances in a separate failure domain with distinct administrative credentials and network access controls.
4. **Harden backups against ransomware.** Enforce immutability and retention locks on backup targets. Require separate identity scopes for production admins and backup admins so one compromised account cannot delete both primary data and recovery points. Route replication traffic over dedicated, encrypted network segments with firewall policies that allow only the required ports.
5. **Account for multi-instance topologies.** If your organization deploys multiple instances of VCF in a VCF Fleet, decide whether each site operates independently during recovery or depends on a central fleet management service. Confirm that local site operators can still log in and restart workloads if WAN connectivity to the peer instance drops.
6. **Build a repeatable validation schedule.** Schedule quarterly restore drills for Tier 1 backups into an isolated test network. Measure actual RTO from incident alert to verified application sign-in, not merely from power-on command to hypervisor boot. Track findings in a risk register and update runbooks after every upgrade or network change.

During the healthcare provider's change window, the architect documents an explicit escalation rule. If a pre-upgrade backup fails verification, the change does not proceed. If a host firmware update introduces storage instability and cannot be reversed within 30 minutes, the team invokes the rollback plan rather than improvising under pressure.

:::predict Tier 1 clinical workloads require a 15-minute RPO and a one-hour RTO. During ransomware response, replicated data at the secondary site is also encrypted. Which recovery design element addresses the remaining evidence gap?
Answer: Keep isolated, immutable point-in-time backups with a verified restore path and include management-plane dependencies in the timed recovery exercise. Replication alone carries logical corruption to its target and does not demonstrate that the service can be restored within the RTO.
:::

:::warning Common pitfalls
- **Confusing replication with backup.** Synchronous replication copies accidental deletions, corrupted blocks, and ransomware writes immediately to the secondary site. Always pair replication with point-in-time, immutable backups.
- **Ignoring management plane dependencies.** Teams frequently test restoring application VMs onto a healthy lab cluster while assuming vCenter, NSX, and identity services will already be online. In a real site loss, recovery stalls until management components return.
- **Setting RPO and RTO without measuring bandwidth or restore speed.** Promising a 15-minute RPO across a saturated WAN link guarantees missed targets. Similarly, restoring multi-terabyte databases from low-throughput archive storage routinely breaks a 1-hour RTO.
- **Skipping compatibility checks before upgrades.** Upgrading software without confirming hardware and firmware compatibility can leave hosts unable to rejoin a cluster, turning a planned maintenance window into an unplanned recovery event.
- **Leaving recovery credentials inside the failing environment.** Storing runbooks, password vaults, or break-glass tokens solely on VMs inside the primary cluster creates a circular dependency during a total outage.
- **Testing only VM power-on.** A booted operating system does not equal a recovered service. Validation must include database consistency checks, network reachability, certificate validity, and end-user login tests.
:::

:::exam-lens Exam focus
For exam `2V0-13.25` objective `vmware-vcf-arch-3.8`, expect scenario questions that test your ability to match recovery technologies to stated business constraints and requirements:

- Distinguish **availability** (preventing downtime during isolated failures) from **recoverability** (restoring after catastrophic, logical, or site-level loss).
- Select the right mechanism for a given RPO and RTO. Know when synchronous protection is insufficient because logical corruption or ransomware is mentioned in the prompt.
- Recognize **fault domain** boundaries as local resilience controls rather than disaster recovery solutions.
- Identify backup protection design principles: immutability, credential separation, air-gapped or isolated repositories, and regular restore validation.
- Map management plane dependencies (DNS, NTP, identity, vCenter, NSX, operations) ahead of workload recovery.
- Justify design decisions with explicit trade-offs across cost, bandwidth, storage capacity, and operational complexity, and record gaps as risks with mitigations.

Read every scenario carefully for subtle constraints such as limited WAN bandwidth, single-site budget caps, or compliance retention rules. The strongest answer meets all stated requirements without introducing unrequested complexity.
:::

## Summary

Designing for recoverability in VMware Cloud Foundation means translating business RPO and RTO targets into layered controls across both management and workload domains. High availability features such as vSAN fault domains and stretched clusters handle localized infrastructure outages, while immutable off-site backups, asynchronous replication, and tested runbooks protect against logical corruption, ransomware, and site loss. Plan management restore order first, verify hardware and firmware compatibility before upgrades, isolate backup credentials, and validate actual end-to-end recovery times on a regular schedule.
