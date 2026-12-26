---
id: vcfarch-l-3.6
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.6]
title: "Design for Manageability"
summary: "Design scalable Day 0 through Day 2 VCF operations covering fleets, centralized VCF Operations, host lifecycle workflows, RBAC governance, and holistic cluster monitoring."
scenario: "After acquiring a regional competitor, your operations team must manage two VCF environments across four sites with the same headcount and reduce ticket resolution times during maintenance windows."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
    title: "10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations"
    checked: 2026-12-18
    expect: ["host commissioning and decommissioning for existing or new workload domains"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/08/07/holistic-views-for-vsan-clusters-using-vcf-operations/
    title: "Holistic Views for vSAN Clusters using VCF Operations"
    checked: 2026-12-18
    expect: ["benchmarking", "new clusters prior to moving into production"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
Your company just acquired a regional logistics provider with its own data centers. Overnight, your infrastructure operations team inherits a second private cloud footprint with inconsistent naming standards, separate monitoring dashboards, manual ESXi patching spreadsheets, and ad-hoc host decommissioning tickets.

The CIO sends a clear mandate: do not double the operations headcount. Instead, produce a VCF manageability design that unifies visibility across existing and newly acquired sites, streamlines Day 2 tasks like host commissioning and decommissioning, standardizes role-based access control, and gives administrators a single place to validate cluster health and benchmark new clusters before workloads move into production.
:::

## What you need to know

### Core goals of a manageability design

In the VCF design methodology, manageability addresses how efficiently administrators can deploy, monitor, update, troubleshoot, scale, and retire the platform over its entire lifecycle. A strong manageability design answers four practical questions:

- **Visibility**: Can an on-call engineer diagnose a storage, network, or compute bottleneck from a unified interface without jumping across five separate consoles?
- **Repeatability**: Are routine actions such as commissioning hosts, deploying workload domains, applying patches, and rotating certificates automated and standardized?
- **Governance**: Do teams have least-privilege access tied to corporate identity, with clear audit trails for every change window?
- **Lifecycle safety**: Can upgrades and decommissioning tasks execute predictably with pre-checks and rollback awareness?

### VCF fleets and centralized operations

In VMware Cloud Foundation 9.0, a VCF fleet is a new VCF 9.0 term introduced to simplify large-scale private cloud management. Multiple instances of VCF can be deployed within a single VCF fleet, giving platform teams unified governance across geographic regions, business units, or acquired environments without forcing everything into one massive management domain.

VCF Operations serves as the central operational plane for the fleet. Instead of maintaining disconnected monitoring stacks per site, operators track fleet-wide capacity, inventory, licensing, cost metrics, alerts, logs, and configuration compliance from one unified console. When a ticket comes in reporting degraded application latency, engineers trace symptoms from the virtual machine through networking and storage layers without exporting CSV files across multiple vCenter Servers.

For organizations operating at scale, VCF 9.0 also separates operational responsibilities cleanly across teams:

| Operational role | Primary scope | Key VCF manageability capabilities | Typical access boundary |
| :--- | :--- | :--- | :--- |
| Fleet Administrator | Entire VCF fleet and shared governance | Fleet lifecycle oversight, licensing, identity federation, global policies | Global read/write across fleet operations |
| Infrastructure Administrator | VCF instances and workload domains | Host commissioning/decommissioning, cluster scaling, network/storage config | Assigned VCF instance or workload domain |
| Security and Auditor | Compliance, certificates, and audit trails | Certificate lifecycle tracking, log retention checks, drift reports | Read-only plus security policy management |
| Application Owner / Tenant | Virtual machines and virtual networks | Self-service consumption, VM console, app-level metrics | Scoped project or tenant namespace only |

### Simplifying Day 2 operations and host lifecycle

Operational overhead accumulates fastest during Day 2 maintenance rather than initial deployment. VCF 9.0 introduces streamlined workflows for Day 2 tasks, including host commissioning and decommissioning for existing or new workload domains. Rather than tracking manual checklists across spreadsheets and running disconnected CLI scripts to wipe drives, remove DNS records, and update inventory, administrators use guided, automated VCF lifecycle workflows.

To design Day 2 manageability well, define explicit standards for:

- **Naming conventions**: Predictable prefixes and suffixes for VCF instances, workload domains, clusters, ESXi hosts, vDS switches, port groups, storage policies, and datastores. For example, encode site code, environment (`prod` or `dev`), role (`mgmt`, `wld`, `edge`), and sequence number.
- **Host lifecycle procedures**: Document prerequisites for bringing new hosts into the free pool, assigning them to clusters, and safely evacuating workloads and vSAN data before decommissioning retired hardware.
- **Upgrade rings and maintenance windows**: Group non-production workload domains into Ring 0, secondary regional domains into Ring 1, and mission-critical production domains into Ring 2. Validate every patch in Ring 0 before scheduling production change windows.
- **Certificate and password management**: Automate credential rotation schedules and certificate expiration alerts so an expired TLS certificate never causes an unexpected weekend outage.

### Holistic vSAN visibility and pre-production benchmarking

Manageability is proactive, not just reactive alerting after an outage. VCF Operations provides holistic views for vSAN clusters that consolidate cluster capacity, resilience status, performance diagnostics, and hardware health into unified dashboards.

A key operational capability in these holistic views is benchmarking new clusters prior to moving into production. Before migrating mission-critical databases or virtual desktop pools onto freshly built hardware, administrators run repeatable health and performance checks to establish baseline throughput, latency, and IOPS metrics. Recording those baselines in VCF Operations allows support teams to distinguish a genuine post-migration regression from normal peak-hour behavior.

### Identity, RBAC, logging, and configuration drift

A scalable manageability design eliminates local shared accounts and manual password spreadsheets. Integrate the VCF fleet with the organization's enterprise identity provider (using SAML/OIDC or LDAP as appropriate) so employee onboarding and offboarding automatically adjust platform access. Map security groups to least-privilege RBAC roles at the fleet, instance, domain, and tenant layers.

Pair identity governance with centralized logging and configuration drift detection. Forward ESXi, vCenter, NSX, SDDC Manager, and vSAN logs into centralized log management within VCF Operations (and export security-relevant audit streams to the corporate SIEM). Define desired-state cluster profiles and alerting thresholds so unplanned manual edits made during an emergency troubleshooting call are flagged during the next compliance scan.

## How it works in practice

When authoring a VCF manageability design for an enterprise environment, work through these practical steps:

1. **Establish fleet and instance ownership**: Decide which sites and business units join the same VCF fleet. Confirm whether regional teams need separate VCF instances for independent maintenance windows while keeping unified visibility in VCF Operations.
2. **Standardize naming and tagging**: Publish a naming convention table covering every logical and physical object, plus mandatory metadata tags (cost center, application owner, environment, backup tier).
3. **Design RBAC and identity integration**: Map enterprise directory groups to fleet, instance, domain, and tenant roles. Enforce MFA through the identity provider and reserve break-glass local accounts strictly for emergencies.
4. **Document Day 2 host lifecycle workflows**: Standardize procedures for host commissioning and decommissioning for existing or new workload domains, including burn-in checks, firmware baselines, DNS cleanup, and asset retirement tickets.
5. **Configure holistic monitoring and alerts**: Enable VCF Operations holistic views for vSAN clusters. Tune alert thresholds to minimize noisy warnings and route critical notifications directly into the ITSM ticketing platform.
6. **Build a pre-production benchmarking gate**: Add a mandatory checklist item to every cluster build ticket requiring baseline benchmarking in VCF Operations before moving production workloads onto the cluster.
7. **Schedule lifecycle rings and backup validation**: Define quarterly patching windows grouped by upgrade ring, plus automated verification tests for management-plane backups and configuration restores.

:::predict Two VCF instances now span four acquired sites. Operators need shared fleet visibility, but a WAN interruption must not prevent local maintenance at the distribution site. Which manageability decision meets both constraints?
Answer: Use the VCF Fleet for centralized visibility across the instances, while documenting and validating the local operational procedures and dependencies each site needs during loss of fleet connectivity. Central visibility does not remove local recovery requirements.
:::

:::warning Common pitfalls
- **Inconsistent naming across sites or acquisitions**: Keeping legacy hostnames like `esxi-temp-04` slows down incident triage during outages and breaks automation scripts that parse site or environment codes.
- **Over-privileged shared admin accounts**: Giving every engineer global administrator rights across the entire VCF fleet increases blast radius and destroys audit accountability when a misconfiguration occurs.
- **Skipping pre-production cluster benchmarking**: Moving production VMs onto a newly commissioned cluster without benchmarking makes it impossible to detect a misconfigured NIC firmware, degraded NVMe drive, or MTU mismatch until users complain.
- **Manual, undocumented host decommissioning**: Pulling a host offline without following VCF decommissioning workflows leaves stale DNS entries, orphaned inventory records, and unbalanced vSAN components.
- **Alert fatigue from default thresholds**: Sending every low-severity warning to an on-call pager causes operators to mute notifications and miss genuine critical outages.
- **No defined upgrade rings**: Patching the primary production workload domain first turns critical business systems into the test environment.
:::

:::exam-lens Exam focus
For objective `vmware-vcf-arch-3.6`, focus on operational decisions that reduce manual toil, standardize governance, and keep large VCF deployments predictable. Expect questions on:

- How VCF 9.0 fleets group multiple VCF instances under unified governance and centralized VCF Operations visibility.
- Designing streamlined Day 2 workflows, including host commissioning and decommissioning for existing or new workload domains.
- Using VCF Operations holistic views for vSAN clusters, specifically benchmarking new clusters prior to moving into production.
- Structuring RBAC, enterprise identity integration, audit logging, naming standards, and upgrade rings across multi-domain environments.
- Balancing centralized operational visibility with delegated administrative boundaries for security, infrastructure, and tenant teams.
:::

## Summary

Designing for manageability transforms a complex multi-site VCF deployment into a repeatable, observable private cloud platform. By organizing multiple VCF instances into a VCF fleet, centralizing diagnostics and holistic vSAN cluster views in VCF Operations, benchmarking new clusters before production cutover, and automating Day 2 host commissioning and decommissioning, operations teams scale efficiently without growing headcount. Clear naming standards, least-privilege RBAC, and structured upgrade rings keep every change window safe and auditable.
