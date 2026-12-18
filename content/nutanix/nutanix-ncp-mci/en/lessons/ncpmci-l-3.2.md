---
id: ncpmci-l-3.2
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-3.2]
lang: en
title: "Configure Prism Central-based DR for VMs and Volumes"
summary: "Design and operate policy-driven Nutanix Disaster Recovery using Availability Zones, Protection Policies, Recovery Plans, RPO tiers, and automated failover testing."
scenario: "Business continuity stakeholders mandate strict RPO and RTO targets for two mission-critical applications spanning primary and DR datacenters. You must build category-driven Protection Policies and sequenced Recovery Plans in Prism Central."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["multi-cluster management", "single console", "native encryption"]
  - url: https://www.nutanix.com/library/datasheets/nci-edge
    title: "Nutanix Cloud Infrastructure Edge"
    checked: 2026-12-18
    expect: ["built-in data replication and recovery", "tunable redundancy factor with choice of rf2 or rf3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A financial services firm operates two datacenters connected by a high-speed WAN link. An audit mandates 15-minute or better RPO for its core payment application and 1-hour RPO for its internal reporting suite, plus automated boot ordering so database servers start before web servers during a failover. Managing individual VM lists manually caused drift whenever new servers launched. You will build Prism Central-based Disaster Recovery using Availability Zones, category-driven Protection Policies, and orchestrated Recovery Plans.

## What you need to know

### Two-tiered DR model: Protection Policies and Recovery Plans

Prism Central-based Nutanix Disaster Recovery separates *data replication* from *application recovery orchestration*:

- **Protection Policies** control **RPO** (Recovery Point Objective): which entities are protected (via categories), how frequently recovery points are captured, where they replicate (local and remote Availability Zones), and how long snapshots are retained.
- **Recovery Plans** control **RTO** (Recovery Time Objective): how protected VMs and Volume Groups power on at the recovery site, in what boot stages, with what interstage delays, which production/test networks they map to, how IP addresses update, and what custom scripts execute post-failover.

Always configure and verify a replicating Protection Policy first. A Recovery Plan cannot orchestrate entities that have no healthy replicated recovery points.

### Availability Zones (AZs)

Before creating cross-site policies, pair the primary and recovery Prism Central instances as **Availability Zones**. Availability Zone pairing establishes trusted control-plane communication between sites so policies, categories, recovery points, and failover orchestration synchronize cleanly. Each site can host one or more registered Prism Element clusters.

### Replication tiers and RPO options

Choose the replication schedule matching business tolerance for data loss and available WAN bandwidth/latency:

- **Synchronous Replication (0-second RPO):** Writes commit to both sites simultaneously for zero data loss. Requires very low round-trip network latency between sites and matched infrastructure design.
- **NearSync Replication (1 to 15-minute RPO):** Captures lightweight, high-frequency snapshots replicated asynchronously. Ideal when zero data loss is not required or latency exceeds synchronous limits, yet hourly snapshots are too coarse.
- **Asynchronous Replication (1 hour or more RPO):** Standard scheduled snapshots suited for broader WAN distances and lower-tier workloads.

Use **retention policies** (linear or rollup) deliberately so remote clusters do not fill up with forgotten daily snapshots.

### Category-based protection and consistency groups

Attach Prism Central categories (such as `DRTier:Gold` or `AppType:Payments`) to VMs and Volume Groups. When a Protection Policy targets a category, any newly provisioned VM or Volume Group assigned that category automatically enters replication without manually editing the policy.

For multi-VM applications or VMs paired with external Volume Groups where write ordering must match across disks at the moment of capture, include those related entities inside a **consistency group** so their snapshots reflect a single point in time.

### Recovery Plan stages, networking, and testing

Recovery Plans let you structure startup sequence into ordered stages with optional delays: for example, Stage 1 starts Active Directory and DNS, Stage 2 starts database VMs and attaches Volume Groups, and Stage 3 starts application and web servers.

Define separate **Production** and **Test** network mappings inside the Recovery Plan. Mapping a Test failover to an isolated network lets you run **non-disruptive Test Failovers** during business hours without colliding with live production IP addresses or disrupting users. For VMs changing subnets after failover, configure automatic IP remapping and install Nutanix Guest Tools (NGT) so guest IP updates and post-recovery scripts run smoothly.

| DR component | Primary responsibility | Key configuration elements |
|---|---|---|
| Availability Zone (AZ) | Site-to-site Prism Central pairing | Primary and recovery PC trust and reachability |
| Protection Policy | Data replication and RPO | Categories, Sync/NearSync/Async RPO, retention |
| Consistency Group | Point-in-time alignment | Related VMs and Volume Groups snapshotted together |
| Recovery Plan | Orchestration and RTO | Boot stages, delays, network maps, IP remapping, NGT scripts |
| Test Failover | Non-disruptive DR validation | Runs on isolated test network with live prod unaffected |
| Planned / Unplanned Failover | Real cutover execution | Reverses replication cleanly (planned) or starts latest RP (unplanned) |

## How it works in practice

Build and validate Prism Central-based DR for the payment application:

1. Verify that both primary and recovery Prism Central instances are healthy, licensed, and paired as Availability Zones with validated firewall and WAN bandwidth.
2. Ensure Nutanix Guest Tools (NGT) is installed on all VMs needing automated IP remapping or guest failover scripts.
3. Assign categories (`DRTier:Gold` and `AppType:Payments`) to every payment VM and associated Volume Group.
4. Create a Protection Policy targeting `DRTier:Gold`, choose NearSync (15-minute RPO) or Sync (0-second RPO) based on measured WAN RTT, select the remote Availability Zone, and set retention counts.
5. Wait for initial seeding to complete and verify green replication health with current recovery points at the recovery site.
6. Create a Recovery Plan referencing the protected category. Place databases in Stage 1, middleware in Stage 2, and web servers in Stage 3 with appropriate interstage delays. Map both Production and isolated Test networks.
7. Run a **Test Failover** into the isolated test network during business hours, verify application boot order and database connectivity, record observed RTO, and clean up the test VMs afterward.

## Common pitfalls

- **Selecting Synchronous Replication over a high-latency WAN link.** Sync replication requires very low RTT; excess latency degrades primary write performance or blocks policy creation.
- **Mapping Test Failover onto the live production VLAN.** Booting cloned test VMs on the production subnet creates immediate IP conflicts and outages.
- **Forgetting Volume Groups in multi-tier Protection Policies.** Recovering database VMs without their replicated Volume Groups leaves applications missing data at startup.
- **Skipping NGT on VMs requiring automated IP reassignment.** Without NGT, failover VMs may keep unreachable source-site IP addresses.
- **Never running a Test Failover.** Untested Recovery Plans frequently hide DNS, startup-order, or firewall gaps until a real emergency occurs.

## Exam focus

- Distinguish Protection Policies (RPO, replication, retention) from Recovery Plans (RTO, staging, network mapping, scripting).
- Compare Synchronous (0s), NearSync (1-15 min), and Asynchronous (1h+) replication requirements.
- Explain how Availability Zones, categories, and consistency groups simplify scalable DR for VMs and Volume Groups.
- Know the difference between Test Failover, Planned Failover, and Unplanned Failover.

## Summary

- Prism Central-based DR pairs Availability Zones to orchestrate replication and automated failovers across sites.
- Protection Policies automate category-driven RPO schedules and retention for VMs and Volume Groups.
- Recovery Plans automate boot sequencing, network mapping, IP remapping, and custom NGT scripts to meet RTO targets.
- Use consistency groups for multi-VM or VM-plus-Volume-Group applications requiring point-in-time alignment.
- Run non-disruptive Test Failovers on isolated networks regularly to validate real recovery readiness.
