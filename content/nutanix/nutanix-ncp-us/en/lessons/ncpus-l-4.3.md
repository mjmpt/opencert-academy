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

:::brief Scenario
Two block-storage tickets arrive during the same week. First, a systems administrator building a new physical analytics server configures the iSCSI initiator, points it at the Nutanix cluster, and reports that zero LUNs appear. Second, during a rolling maintenance window, an existing Windows Server Failover Cluster (WSFC) experiences a brief disk disconnect alert when a single CVM restarts. You must diagnose both issues across licensing, external data services IP (DSIP) connectivity, IQN whitelisting, CHAP authentication, MPIO configuration, and AOS storage health.
:::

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

:::predict A physical host reaches the configured DSIP on TCP 3260 and discovers the target. Login fails, and the host's IQN differs by one character from the Volume Group client entry. What is the next correction to validate?
Have the storage administrator verify and correct the approved client IQN entry to match the value reported by the host, then retry login from that same initiator. Discovery and TCP reachability show that the network path is functioning. The mismatch directly explains authorization failure. Keep the whitelist enabled and do not change CHAP unless the post-correction login evidence still points to a credential mismatch.
:::

```oca-lab
{
  "id": "ncpus-l-4-3-volumes-triage-branch",
  "type": "branch",
  "title": "Separate discovery from path redundancy",
  "prompt": "Use the DSIP, IQN, and path-count evidence to select the next safe validation.",
  "start": "login_failure",
  "nodes": {
    "login_failure": {
      "prompt": "The physical host reaches the DSIP on TCP 3260 and discovers a target. Login fails, and the host-reported IQN has one character that differs from the Volume Group whitelist. What is the best next step?",
      "choices": [
        {
          "label": "Verify the host-reported IQN and make a narrowly approved correction to the Volume Group client entry, then retry from that host.",
          "next": "path_count",
          "verdict": "best",
          "outcome": "Authorization is tested against the direct mismatch",
          "explain": "Reachability and discovery succeeded, while the recorded IQNs differ. Correcting the approved entry tests the strongest explanation without opening access to other initiators."
        },
        {
          "label": "Remove the IQN whitelist and retry so any host on the network can log in.",
          "verdict": "avoid",
          "outcome": "The security boundary is removed without need",
          "explain": "A specific initiator mismatch can be checked directly. Wildcard access expands who may reach the Volume Group and is not justified by this evidence."
        }
      ]
    },
    "path_count": {
      "prompt": "After login is corrected, the WSFC node reports one active iSCSI path before the next maintenance window. What should the operator verify?",
      "choices": [
        {
          "label": "Assume the AOS cluster's multiple nodes guarantee host multipathing and proceed with the restart.",
          "verdict": "avoid",
          "outcome": "Cluster scale is confused with host path redundancy",
          "explain": "Multiple storage nodes do not prove that this host has established multiple usable iSCSI paths. The observed count is one, so host path configuration remains unresolved."
        },
        {
          "label": "Check MPIO binding and configured redundant sessions, then verify the active path count on both cluster nodes during an approved validation.",
          "verdict": "best",
          "outcome": "Failover readiness is measured before maintenance",
          "explain": "A single active path leaves no host-side alternate path to carry the session through a serving path interruption. Validate configuration and observed paths before relying on redundancy."
        }
      ]
    }
  },
  "trademark": "Illustrative Nutanix Volumes troubleshooting exercise. Nutanix is a trademark of Nutanix, Inc. OpenCert Academy is not affiliated with or endorsed by Nutanix."
}
```

:::warning Common pitfalls
- **Typing IQNs manually instead of copy-pasting.** A single typo causes silent discovery failures that waste hours during a change window.
- **Disabling IQN whitelisting to "make it work."** Opening a Volume Group to wildcard clients creates severe security and data-corruption risks.
- **Enabling jumbo frames on only one switch or NIC.** Partial MTU configuration causes small pings to pass while large database writes stall unpredictably.
- **Forgetting MPIO on physical or in-guest iSCSI clients.** Redundancy at the AOS layer cannot protect a host that only connects through a single path.
- **Mounting a shared Volume Group on non-clustered servers.** Two independent file systems writing to the same block device will corrupt data rapidly.
:::

:::exam-lens Exam focus
- Apply a layered troubleshooting workflow: licensing/VG state, DSIP and TCP 3260 network path, IQN whitelist/CHAP, shared vs exclusive attachment, MPIO/timeouts, and AOS performance.
- Explain why missing DSIP, blocked TCP 3260, or IQN typos stop discovery and login.
- Diagnose disk disconnects during CVM restarts as missing MPIO or overly short OS timeouts.
- Recognize partial jumbo-frame MTU mismatches (small pings work, large writes stall).
- Explain why shared Volume Groups require cluster-aware software and why thin provisioning requires monitoring physical usable capacity.
:::

### Interpret discovery and path evidence separately

A host reporting no disks has not yet demonstrated a storage performance problem. Record the initiator IQN from the host itself, the discovery address used, the timestamp, and whether the client receives any target response. First establish that the expected DSIP resolves or routes through the intended storage network and that TCP 3260 is reachable from the host's iSCSI interface. A general ping to another cluster address is not proof that the DSIP path works. If transport is unavailable, compare VLAN tagging, route, firewall state, and MTU across the host NIC and network path before editing Volume Group authorization.

If the DSIP is reachable and discovery returns a target but login fails, focus on authorization. Compare the exact host IQN against the Volume Group client list, including punctuation and suffix. Confirm whether CHAP is enabled and whether the approved secret is configured consistently. Do not paste a CHAP secret into a ticket or disable the whitelist to see what happens. A target that is visible but rejects login is materially different evidence from a target that cannot be discovered at all. Preserve that distinction while escalating.

Once the host logs in, verify the expected vDisks and their presentation to the intended host. Shared presentation requires the relevant cluster-aware application and configuration. It is unsafe to mount the same writable filesystem independently on unrelated hosts. For the WSFC ticket, compare path counts on both nodes before and after the CVM restart. If a node had one path before maintenance, the event exposes missing redundancy rather than proving that the CVM restart caused a storage failure. If multiple paths existed but all drop together, investigate a shared network or service dependency and align the event timestamps with cluster alerts.

### Use workload measurements to test latency claims

“Slow disk” is a symptom, not a diagnosis. Gather host-side latency, application timing, Volume Group latency, and relevant AOS health at the same time interval. If host latency rises while the Volume Group and AOS indicators remain stable, investigate host queueing, multipath policy, or the network path. If both the Volume Group and underlying storage show a matching rise during a rebuild or other cluster activity, contention becomes more plausible. Compare with a baseline for the same workload rather than an unrelated quiet period. Check whether the workload changed its request size or concurrency before attributing the result to storage.

For thin provisioning, compare logical allocation with physical usable capacity and the rate of change. Cluster free space can decrease even when a host's filesystem reports unused logical capacity. Snapshot retention can also keep data that an application believes it deleted. Confirm the affected container or pool and its growth trend before expanding capacity or deleting snapshots. Preserve recovery points until their owner and retention requirement are known.

A disciplined resolution changes one variable at a time. If the correction is an IQN entry, repeat discovery and login from the same host. If it is a network correction, retest the DSIP path before changing credentials. If MPIO is corrected, verify the active path count and conduct a planned failover test in an approved window. Record before and after evidence, including which host and vDisk were tested. This gives the next shift a clear basis for deciding whether the incident is resolved or whether a wider cluster issue remains.

## Summary

Troubleshooting Nutanix Volumes begins with verifying the network and security boundary around each Volume Group: cluster licensing (NUS PRO), external DSIP reachability on TCP 3260, exact IQN whitelisting, and matching CHAP secrets. When disks connect but drop during maintenance, missing MPIO or aggressive OS disk timeouts are the primary suspects. Checking MTU consistency end-to-end, confirming cluster-aware access on shared volumes, and monitoring thin-provisioned pool headroom keep block workloads stable and resilient.
