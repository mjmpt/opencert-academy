---
id: ocif-l-1.2
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-1.2]
lang: en
title: "OCI regions, realms, Availability Domains, and Fault Domains"
summary: "Learn how OCI organizes physical infrastructure into realms, regions, Availability Domains, and Fault Domains to isolate failures and support global workloads."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/General/Concepts/regions.htm
    title: "Regions and Availability Domains (Oracle)"
    checked: 2026-12-30
    expect: ["Regions and Availability Domains", "availability domain", "fault domain"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/overview.htm
    title: "Networking Overview (Oracle)"
    checked: 2026-12-30
    expect: ["Networking Overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief New tenancy provisioning ticket
A financial services team is creating its first OCI tenancy and deploying a three-tier web application. During kickoff, two engineers disagree on whether creating subnets in separate Fault Domains isolates them from a datacenter power outage, and another team member asks why their commercial tenancy cannot subscribe to a government region in the Console. Clear physical hierarchy terminology resolves both questions immediately.
:::

## How OCI structures physical infrastructure

Oracle Cloud Infrastructure arranges physical datacenters into four nested layers of isolation, moving from the broadest logical boundary down to individual server racks:

1. **Realm**: A logical collection of regions completely isolated from other realms (no shared data, identities, or networks).
2. **Region**: A localized geographic area such as Ashburn (`us-ashburn-1`), Frankfurt (`eu-frankfurt-1`), or Tokyo (`ap-tokyo-1`).
3. **Availability Domain (AD)**: One or more physically independent datacenters located within a single region.
4. **Fault Domain (FD)**: A grouping of hardware and infrastructure within an Availability Domain that serves as an anti-affinity boundary inside that datacenter.

Understanding what each boundary protects against is a foundational skill for OCI Foundations Associate (`ocif-1.2`).

## Realms and home regions

A **realm** sits at the top of the OCI physical hierarchy. Each realm operates its own separate IAM plane and network perimeter, and a tenancy belongs to **exactly one realm** for its entire lifetime. You cannot peer a Virtual Cloud Network (VCN) or share an IAM user across realms.

Examples of OCI realms include:

- **OC1**: The standard commercial public cloud realm used by most organizations worldwide.
- **OC2 / OC3 / OC4**: Isolated United States and United Kingdom Government realms for public sector compliance.
- **OC8 / OC9 / OC10**: Isolated sovereign realms such as the Japan Dedicated Region or Oracle EU Sovereign Cloud (`OC19` and other sovereign realm identifiers).

When you sign up for an OCI tenancy, you select a **home region** inside your realm. Your home region holds your master **IAM resources** (users, groups, policies, compartments, and identity domains). Whenever you create or modify an IAM policy, OCI performs the write in your home region and replicates the updated IAM definitions asynchronously to every other region to which your tenancy subscribes.

You can subscribe to additional regions inside the same realm from the Console at any time so teams can deploy workloads close to end users or replicate backups for disaster recovery.

## Regions: single-AD and multi-AD topologies

An **OCI region** is a localized geographic area containing one or more Availability Domains. Regions are separated by large geographic distances (hundreds or thousands of kilometers) so a regional weather event, flood, or power grid failure affecting one region does not impact another.

OCI builds two regional topologies:

- **Multi-AD regions**: Regions containing **three Availability Domains** (such as US East Ashburn, US West Phoenix, Germany Central Frankfurt, and UK South London). Each AD is spaced several kilometers apart inside the metropolitan area, with dedicated power, cooling, and network paths, connected by ultra-low-latency, high-bandwidth encrypted fiber (typically sub-millisecond or under 1 millisecond round-trip).
- **Single-AD regions**: Regions containing **one Availability Domain** (such as many newer metro regions like Tokyo, Osaka, Sao Paulo, or Zurich). Even in a single-AD region, workloads still gain physical hardware redundancy through **Fault Domains** and can replicate data to a paired second region in the same country or geography for disaster recovery.

:::exam-lens Regions versus Availability Domains on 1Z0-1085-26
Exam questions often ask what separates two Availability Domains inside the same region from two separate regions. Remember that **Availability Domains within one region are isolated from single-datacenter failures** (independent power, cooling, and networking) while sitting close enough for synchronous database replication. **Regions** are geographically distant (often in different cities or countries) to protect against wide-area disasters and satisfy regional data residency laws.
:::

## Availability Domains (ADs)

An **Availability Domain** represents one or more datacenters located within a region. Availability Domains are isolated from one another, fault tolerant, and very unlikely to fail simultaneously. Because Availability Domains do not share physical infrastructure such as power feeds, backup generators, cooling loops, or internal datacenter networks, a localized fire, transformer failure, or fiber cut inside `AD-1` does not take down `AD-2` or `AD-3`.

Within a multi-AD region:

- **Virtual Cloud Networks (VCNs) and regional subnets span all Availability Domains** by default. You do not need separate VCNs to run instances in AD-1 and AD-2.
- **Synchronous replication** across ADs works well because ADs in the same region are connected by low-latency, high-bandwidth private fiber.
- **AD-specific resources** include Compute instances, Block Volumes, and local subnets (if explicitly scoped to an AD), meaning a Block Volume created in `AD-1` attaches only to Compute instances in `AD-1`.

## Fault Domains (FDs)

Within every Availability Domain, OCI divides physical compute servers into **three Fault Domains**: `FAULT-DOMAIN-1`, `FAULT-DOMAIN-2`, and `FAULT-DOMAIN-3`. A Fault Domain acts as a logical datacenter inside an Availability Domain.

Fault Domains group compute servers that share underlying rack-level infrastructure:

- **Independent power supply and top-of-rack switches**: Placing two web servers in `FD-1` and `FD-2` ensures they do not sit in the same physical server rack, share the same top-of-rack network switch, or draw power from the same rack PDU.
- **Protection against planned maintenance and hardware failures**: OCI staggers planned hypervisor and host firmware maintenance across Fault Domains. When Oracle patches hosts in `FD-1`, your instances in `FD-2` and `FD-3` remain online.
- **Essential in single-AD regions**: When a region has only one Availability Domain, spreading redundant instances across all three Fault Domains is your primary defense against rack failures and maintenance restarts inside that AD.

If you launch an instance without specifying a Fault Domain, OCI automatically selects one on your behalf using best-effort anti-affinity placement, though production high-availability designs specify Fault Domains explicitly (or use Instance Pools, which distribute nodes automatically across ADs and FDs).

| Hierarchy layer | Scope and independence | What failures it isolates | Key OCI resource scope examples |
|---|---|---|---|
| **Realm** | Logical group of regions | Complete IAM, legal, and network isolation | Tenancy, IAM realm boundary (`OC1`, Government, EU Sovereign) |
| **Region** | Metropolitan geography (hundreds of km apart) | Regional disasters, national compliance, user latency | VCNs, Object Storage buckets, regional subnets, Autonomous Database |
| **Availability Domain (AD)** | One or more datacenters in a region | Datacenter power, cooling, or facility outage | Compute instances, Block Volumes, Load Balancer primary/standby nodes |
| **Fault Domain (FD)** | Server racks inside one AD (3 per AD) | Rack hardware, top-of-rack switch, planned host maintenance | Compute VMs and bare metal placement within an AD |

:::predict Your tenancy is created in the commercial realm (`OC1`) with home region `us-ashburn-1`. You deploy a critical database into `uk-london-1`, and an earthquake or regional power outage later knocks `us-ashburn-1` offline temporarily. Can existing users still authenticate to resources in `uk-london-1`, or can you create new IAM users right away?
Existing workloads in `uk-london-1` keep running and cached IAM tokens continue working for regional API operations, because IAM policies are replicated regionally. However, **creating or modifying IAM users, groups, or policies** requires the **home region** (`us-ashburn-1`) to be reachable, so IAM writes pause until the home region recovers.
:::

## Scope of core OCI resources across regions, ADs, and FDs

To design resilient architectures in OCI, you must recognize whether an OCI resource lives at the **tenancy/realm**, **region**, or **Availability Domain** level.

- **Global (Tenancy / Realm level)**: IAM users, groups, dynamic groups, policies, compartments, and tag namespaces. Created in your home region and replicated globally across all subscribed regions in your realm.
- **Regional level**: Virtual Cloud Networks (VCNs), regional subnets, Internet Gateways, NAT Gateways, Service Gateways, Dynamic Routing Gateways (DRGs), Object Storage buckets, Load Balancers, and File Storage mount targets (note: File Storage targets sit in an AD while regional endpoints/snapshots coordinate regionally, and Object Storage automatically replicates across ADs in multi-AD regions or across Fault Domains in single-AD regions).
- **Availability Domain level**: Compute instances, Block Volumes, Boot Volumes, and ephemeral local NVMe drives.

:::warning Avoid assuming a Block Volume spans Availability Domains
A **Block Volume** or **Boot Volume** lives inside a single Availability Domain. You cannot attach a Block Volume created in `PHX-AD-1` directly to a Compute instance running in `PHX-AD-2`. To move or recover a Block Volume in another AD, take a **Block Volume Backup** (which is stored regionally in Object Storage) or enable **cross-region/cross-AD volume replication** and restore it into the target AD.
:::

By combining regional resources (like VCNs and Object Storage) with multi-AD or multi-FD placement for AD-scoped compute and block storage, you isolate failures at every layer of the OCI physical hierarchy.
