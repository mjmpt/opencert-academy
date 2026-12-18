---
id: ncpus-l-4.3
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-4.3]
lang: en
title: "Troubleshoot issues related to Volumes"
summary: "Diagnose iSCSI discovery failures, IQN whitelist blocks, CHAP mismatches, missing DSIPs, MPIO path drops, latency spikes, and snapshot recovery issues in Nutanix Volumes."
scenario: "A newly provisioned physical database server cannot see its Nutanix Volumes disks, and an existing clustered host loses redundancy after a routine CVM restart. You need to troubleshoot IQN whitelists, CHAP, DSIP routing, MPIO, and AOS block performance."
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

Two block-storage tickets arrive during the same week. First, a systems administrator building a new physical analytics server configures the iSCSI initiator, points it at the Nutanix cluster, and reports that zero LUNs appear. Second, during a rolling maintenance window, an existing Windows Server Failover Cluster (WSFC) experiences a brief disk disconnect alert when a single CVM restarts. You must diagnose both issues across licensing, external data services IP (DSIP) connectivity, IQN whitelisting, CHAP authentication, MPIO configuration, and AOS storage health.

## What you need to know

### Structured triage for Nutanix Volumes

Because Nutanix Volumes connects hosts to AOS block storage over standard IP networks (or direct VM attachment), work through each layer in order:

1. **Licensing and Volume Group state:** Confirm the cluster carries **NUS PRO** (Volumes is not included in STARTER) and verify the Volume Group and its vDisks exist and are enabled in Prism.
2. **External Data Services IP (DSIP) and network path:** Confirm the cluster has a configured DSIP reachable over TCP port 3260 from the client's iSCSI VLAN. Check MTU consistency if jumbo frames are enabled.
3. **Initiator authorization (IQN whitelist and CHAP):** Confirm the client's exact IQN is spelled correctly in the Volume Group client list and that CHAP secrets match on both ends.
4. **Attachment mode (shared vs exclusive):** Verify whether shared access is enabled when multiple cluster nodes mount the same Volume Group.
5. **Multipathing (MPIO) and timeouts:** Verify the host OS has MPIO enabled with redundant active paths and Nutanix-recommended timeout values so CVM restarts do not drop disks.
6. **Storage performance and space:** Inspect AOS storage latency, thin-provisioning consumption, and active cluster rebuilds if the host reports timeouts or slow disk IO.

### Common discovery and login failures

When an iSCSI initiator reports zero targets or login failures:

- **IQN typo or mismatch:** Even a single wrong character or case mismatch in the host IQN prevents the Volume Group from exposing targets to that client.
- **Blocked TCP 3260 or wrong VLAN:** Firewalls, missing routes, or tagging mismatches between the physical server NIC and the cluster storage VLAN stop discovery completely.
- **CHAP secret mismatch:** Enabled CHAP on the Volume Group without matching credentials on the initiator blocks session establishment immediately.
- **Missing DSIP:** Without a configured external data services IP on the cluster, external physical servers cannot discover Volumes targets.

### Common stability and failover failures

When disks connect normally but drop during CVM restarts or upgrades:

- **Missing or misconfigured MPIO:** A single-path iSCSI session disconnects the moment its serving CVM restarts. Proper MPIO maintains paths across multiple nodes so failover happens smoothly.
- **Default OS disk timeouts too short:** Short initiator timeouts can declare a disk dead before a CVM finishes failing over. Verify OS settings align with Nutanix best practices.
- **Corrupted or locked file systems:** Attaching an exclusive-mode Volume Group to two non-clustered hosts simultaneously can corrupt the file system. Confirm cluster-aware software (such as WSFC) coordinates shared writes.

| Symptom | Most likely root cause | First diagnostic check |
|---|---|---|
| Zero targets discovered on host | Missing DSIP, blocked TCP 3260, or VLAN mismatch | Ping DSIP; verify port 3260 and VLAN routing |
| Target visible, login fails | IQN whitelist mismatch or CHAP error | Compare host IQN character-by-character and CHAP secret |
| Disk drops during CVM restart | Missing MPIO or aggressive OS disk timeout | Check active MPIO path count and timeout settings |
| Intermittent IO stalls on large writes | MTU mismatch (jumbo frames) or network drop | Test ping with DF bit matching configured MTU |
| Slow database latency on Volumes | Storage contention, rebuilds, or noisy neighbor | Compare VG latency vs AOS container latency in Prism |
| Sudden "out of space" / read-only | Physical pool full with thin provisioning | Check cluster usable TiB and snapshot retention |

## How it works in practice

Resolve both tickets cleanly using this step-by-step runbook:

1. **Inspect Volume Group state in Prism:** Verify `prod-analytics-vg` exists, contains the expected vDisks, and reports healthy. Confirm the cluster has an active external DSIP configured on the expected subnet.
2. **Test network reachability from the physical server (Ticket 1):** Confirm the server's iSCSI NIC sits on the correct VLAN and can reach the DSIP on TCP 3260. If jumbo frames are used, run a non-fragmented ping test matching the configured MTU.
3. **Compare the IQN and CHAP settings:** Copy the exact initiator IQN directly from the physical server OS and compare it against the Volume Group whitelist in Prism. Confirm CHAP is either disabled on both sides or configured with the exact matching secret.
4. **Refresh discovery and confirm LUN visibility:** Rescan iSCSI targets on the server, verify the Volume Group LUNs appear online, and confirm only approved hosts see them.
5. **Inspect MPIO state on the WSFC nodes (Ticket 2):** Run the OS MPIO diagnostic command on both cluster nodes to check how many active iSCSI paths are established. Notice if only one path was active or if MPIO was never bound to Nutanix iSCSI targets.
6. **Enable MPIO and verify timeouts:** Bind MPIO for iSCSI devices, configure redundant sessions to the cluster DSIP, and verify OS disk timeout values match Nutanix recommendations for the guest OS version.
7. **Check AOS performance and thin-provisioning headroom:** Review Prism latency charts and usable TiB remaining so neither host faces disk-full pauses or contention during peak batch jobs.
8. **Verify resilience and close tickets:** Document confirmed IQN, DSIP, MPIO path counts, and MTU test results in the ticket records. Schedule a controlled test failover during the next approved window if cluster validation is needed.

## Common pitfalls

- **Typing IQNs manually instead of copy-pasting.** A single typo causes silent discovery failures that waste hours during a change window.
- **Disabling IQN whitelisting to "make it work."** Opening a Volume Group to wildcard clients creates severe security and data-corruption risks.
- **Enabling jumbo frames on only one switch or NIC.** Partial MTU configuration causes small pings to pass while large database writes stall unpredictably.
- **Forgetting MPIO on physical or in-guest iSCSI clients.** Redundancy at the AOS layer cannot protect a host that only connects through a single path.
- **Mounting a shared Volume Group on non-clustered servers.** Two independent file systems writing to the same block device will corrupt data rapidly.

## Exam focus

- Apply a layered troubleshooting workflow: licensing/VG state, DSIP and TCP 3260 network path, IQN whitelist/CHAP, shared vs exclusive attachment, MPIO/timeouts, and AOS performance.
- Explain why missing DSIP, blocked TCP 3260, or IQN typos stop discovery and login.
- Diagnose disk disconnects during CVM restarts as missing MPIO or overly short OS timeouts.
- Recognize partial jumbo-frame MTU mismatches (small pings work, large writes stall).
- Explain why shared Volume Groups require cluster-aware software and why thin provisioning requires monitoring physical usable capacity.

## Summary

Troubleshooting Nutanix Volumes begins with verifying the network and security boundary around each Volume Group: cluster licensing (NUS PRO), external DSIP reachability on TCP 3260, exact IQN whitelisting, and matching CHAP secrets. When disks connect but drop during maintenance, missing MPIO or aggressive OS disk timeouts are the primary suspects. Checking MTU consistency end-to-end, confirming cluster-aware access on shared volumes, and monitoring thin-provisioned pool headroom keep block workloads stable and resilient.
