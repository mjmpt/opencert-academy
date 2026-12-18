---
id: ncpus-l-2.2
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-2.2]
lang: en
title: "Configure Nutanix Volumes"
summary: "Create Volume Groups, configure iSCSI and VM attachments, apply CHAP authentication and client whitelisting, and leverage AOS data efficiency for block storage."
scenario: "A database team needs shared block storage for a physical Windows failover cluster and two virtualized SQL nodes. You must design a Nutanix Volumes Volume Group, configure secure iSCSI access, and verify multi-pathing and failover."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/volumes
    title: "Nutanix Volumes Block Storage"
    checked: 2026-12-18
    expect: ["scale-out volumes block storage built for the acropolis os", "access block storage resources from vms and iscsi simultaneously", "deduplication, compression, erasure coding, and thin provisioning"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["consolidates file, object, and block storage", "nutanix unified storage has two licenses: starter and pro", "nus is priced per tib of usable capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your enterprise runs a mix of virtualized applications and legacy physical servers that cannot be virtualized during the current fiscal year. The database team submits a request for shared, low-latency block storage to support a Windows Server Failover Cluster (WSFC) running on physical blades alongside virtualized reporting nodes. Rather than buying a separate SAN array, you are asked to configure Nutanix Volumes on your AOS cluster (licensed with NUS PRO) using Volume Groups, secure iSCSI attachments, and AOS storage efficiency features.

## What you need to know

### What Nutanix Volumes provides

Nutanix Volumes is a scale-out block storage service built directly into Nutanix AOS. It allows both virtual machines (via direct VM attachment or in-guest iSCSI) and external physical servers (via iSCSI) to consume AOS block storage simultaneously. Because Volumes runs on the same distributed storage fabric as your cluster VMs, performance scales in parallel as you add Nutanix nodes, avoiding forklift SAN upgrades.

Remember the licensing requirement: on NUS, **PRO** offers Files, Objects, and Volumes for high random IO and low-latency workloads, whereas **STARTER** is hybrid-only and provides Files and Objects only. Confirm licensing before promising Volumes in a project plan.

### Volume Groups and virtual disks (vDisks)

A **Volume Group (VG)** is the logical management container for one or more virtual disks (vDisks) presented together to clients. Using Volume Groups makes it easier to apply consistent policies across all disks belonging to a single database or cluster workload:

- **Shared attachment (multi-client):** Required for clustered applications such as WSFC or Oracle RAC where multiple hosts mount the same block devices concurrently. The cluster operating system handles file-system locking.
- **Exclusive attachment (single-client):** Appropriate for standalone servers or guest OS data disks where only one initiator should write to the volume at a time.
- **One-click provisioning:** Administrators create and modify Volume Groups and vDisks directly through Prism, using the same management plane that controls Files and Objects.

### iSCSI security and connectivity

Because iSCSI runs over standard Ethernet networks, controlling who can discover and attach to a Volume Group is critical:

1. **Client whitelisting (IQN restrictions):** Explicitly authorize each server's iSCSI Qualified Name (IQN) on the Volume Group so unauthorized hosts cannot attach to production disks.
2. **CHAP authentication:** Enable Challenge-Handshake Authentication Protocol (CHAP) secrets for an extra layer of initiator authentication, especially on shared networks.
3. **External data services IP (DSIP):** Ensure the AOS cluster has a dedicated, reachable data services IP address on the storage network so external iSCSI initiators can discover targets reliably and fail over across CVMs without dropping sessions.
4. **Network isolation:** Place iSCSI traffic on a dedicated VLAN with matching MTU settings end-to-end if jumbo frames are enabled. Avoid routing latency-sensitive block storage through congested management interfaces.

### Storage efficiency features

Volume Groups inherit AOS storage efficiency capabilities without requiring separate array licenses:

- **Thin provisioning:** Allocates physical space only when data is written, letting administrators size logical disks for growth while keeping actual consumption low.
- **Compression and deduplication:** Reduce physical disk usage for databases, logs, and cloned test environments with repeating patterns.
- **Erasure coding:** Optimizes capacity for colder block datasets without compromising fault tolerance.

| Access method | Typical client | Security controls | Use case |
|---|---|---|---|
| Direct VM attachment | AHV guest VM | Prism VM assignment | Simple virtualized app disks without in-guest iSCSI |
| In-guest iSCSI | Guest VM needing shared clustering | IQN whitelist, CHAP, DSIP | Windows Server Failover Cluster inside VMs |
| External iSCSI | Physical bare-metal server | IQN whitelist, CHAP, dedicated VLAN | Legacy physical databases or backup hosts |
| Shared Volume Group | Multiple cluster nodes | Cluster-aware OS + strict IQN list | Active/active or active/passive HA clusters |

### Multipathing and resiliency

When configuring external or in-guest iSCSI initiators, enable **multipathing (MPIO)** so each client maintains redundant sessions across cluster nodes. If one CVM reboots during a software upgrade or hardware event, I/O shifts smoothly to healthy sessions without dropping the application disk. Verify initiator timeout settings match Nutanix best practices for the client OS so failover completes cleanly.

## How it works in practice

To deliver shared block storage to the database team's physical WSFC nodes during the change window, perform these steps:

1. **Verify licensing and network readiness:** Confirm the cluster carries NUS PRO (or appropriate AOS Volumes entitlement) and verify the external data services IP is configured and reachable from the physical servers' iSCSI VLAN.
2. **Collect initiator IQNs:** Obtain the exact iSCSI Qualified Name (IQN) from each physical cluster node and any virtual reporting VM that will attach to the Volume Group.
3. **Create the Volume Group in Prism:** Open the Storage view in Prism, choose Create Volume Group, provide a descriptive name (such as `prod-sql-wsfc-vg`), and enable shared attachment for the cluster nodes.
4. **Add virtual disks (vDisks):** Define disk sizes aligned with database layout (data, logs, tempdb, quorum/witness) and assign them to the appropriate storage container with approved compression, deduplication, or thin provisioning policies.
5. **Configure client access and security:** Add each node's IQN to the whitelist and configure CHAP credentials if required by security policy. Disable broad wildcard discovery if unused.
6. **Configure iSCSI initiators on the hosts:** On each Windows server, enable MPIO for iSCSI devices, point the iSCSI initiator to the cluster data services IP, enter CHAP secrets if enabled, and connect to the target Volume Group.
7. **Initialize and verify failover:** On the primary node, bring the disks online, format them according to SQL/WSFC standards, and add them to cluster storage. Test moving the cluster role to the secondary node and verify uninterrupted read/write access.
8. **Document configuration:** Record the Volume Group name, vDisk LUN mappings, IQN list, DSIP address, and MPIO status in the change ticket.

## Common pitfalls

- **Attaching a Volume Group to multiple non-clustered servers.** Allowing two standalone operating systems to mount the same read/write block volume simultaneously will corrupt the file system. Use shared access only with cluster-aware software.
- **Forgetting to add the initiator IQN to the whitelist.** The host will fail to see or log in to the target volume, delaying cutover.
- **Missing or misconfigured external data services IP.** Without a reachable DSIP on the correct VLAN, external iSCSI initiators cannot discover or maintain paths to the cluster.
- **Skipping MPIO configuration on physical servers.** Single-path iSCSI leaves the host vulnerable to disk disconnects during routine CVM upgrades or node maintenance.
- **Using Nutanix Volumes on a STARTER-only NUS license.** Volumes requires NUS PRO; verify license entitlements during design.

## Exam focus

- Recall that Nutanix Volumes provides scale-out block storage built on AOS accessible simultaneously by VMs and external iSCSI clients.
- Identify the storage efficiency features included with Volumes: deduplication, compression, erasure coding, and thin provisioning.
- Explain the role of Volume Groups, IQN whitelisting, CHAP authentication, and the external data services IP.
- Distinguish direct VM attachment from in-guest iSCSI and external physical iSCSI attachment.
- Explain why MPIO is required for high availability during node maintenance or failure.

## Summary

Nutanix Volumes extends AOS distributed storage to both virtual machines and physical servers through a single management interface in Prism. By grouping related disks into Volume Groups, enforcing client whitelisting with IQNs and CHAP, exposing a reliable external data services IP, and configuring MPIO on every host, administrators deliver resilient block storage without a separate SAN array. Pairing thin provisioning, compression, deduplication, and erasure coding with proper cluster-aware shared attachments keeps performance predictable and prevents file-system corruption.
