---
id: ncpus-l-1.3
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-1.3]
lang: en
title: "Perform upgrades and maintenance for Files and Objects implementations"
summary: "Plan non-disruptive upgrades, run pre-upgrade checks, coordinate AOS and storage service compatibility, and execute routine maintenance for Nutanix Files and Objects."
scenario: "A quarterly maintenance ticket requires upgrading a production Nutanix Files cluster and a companion Objects store to close a security advisory. You must verify compatibility, run pre-upgrade health checks, schedule the rolling update, and confirm client continuity."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/files
    title: "Nutanix Files Storage"
    checked: 2026-12-18
    expect: ["update non-disruptively with a single click", "virtual file server controllers are deployed across nodes", "supporting smb and nfs on top of nutanix aos"]
  - url: https://www.nutanix.com/products/objects
    title: "Nutanix Objects Storage"
    checked: 2026-12-18
    expect: ["s3 compatible storage tier on top of your nutanix aos platform", "object versioning for deeper storage protection", "amazon s3 rest api"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your security team flags an advisory that requires updating both Nutanix Files and Nutanix Objects software in production before the end of the month. Both services run on a cluster supporting clinical shares, VDI user profiles, and nightly backup archives. Downtime for all users is not acceptable. You are assigned to prepare the maintenance plan, verify compatibility across AOS, Prism Central, Files, and Objects, execute pre-checks, run the rolling upgrade cleanly, and confirm healthy operations afterward.
:::

## What you need to know

### Non-disruptive rolling upgrades

Both Nutanix Files and Nutanix Objects are designed for rolling, non-disruptive upgrades. In Nutanix Files, the platform updates one FSVM at a time while peer FSVMs continue serving SMB and NFS requests. Files exposes single-click non-disruptive upgrades through Prism, reducing manual intervention during maintenance windows.

In Nutanix Objects, upgrades roll through service components and worker VMs so the S3 endpoint remains available to client applications. Even though the upgrade mechanism is non-disruptive, applications should still tolerate brief reconnects or retries, and you should schedule high-impact maintenance outside peak backup storms or shift changes.

### Compatibility and dependency checks

Never click Upgrade simply because a newer version appears in the portal. Always check compatibility across the entire stack before approving the change ticket:

- **AOS and hypervisor compatibility:** Verify the target Files or Objects version is supported on the currently running AOS and AHV (or other hypervisor) releases.
- **Prism Central compatibility:** Objects management and Files integration features depend on compatible Prism Central versions. Upgrade Prism Central first when the release notes require it.
- **Data Lens and analytics integration:** Confirm any connected analytics agent or Data Lens integration remains supported on the target release.
- **Replication partner alignment:** If Files or Objects replicates to a DR cluster, verify whether source and target clusters must stay within a documented version gap.

### Pre-upgrade checklist

Most failed upgrades stem from skipped pre-checks rather than software defects. Complete these checks at least 24 hours before the maintenance window:

1. **Cluster health checks:** Run Nutanix Cluster Check (NCC) and resolve any critical or warning findings affecting storage, networking, DNS, or NTP.
2. **Capacity headroom:** Ensure the cluster has enough free CPU, memory, and storage space to accommodate temporary staging files and failover load when one FSVM or worker VM goes offline for patching.
3. **Active tasks and alerts:** Confirm no node rebuilds, disk replacements, migrations, or replication backlogs are currently running.
4. **Backup and snapshot verification:** Confirm recent metadata and workload snapshots are complete and healthy.
5. **External service checks:** Verify Active Directory, DNS, LDAP, and NTP servers are reachable from all FSVMs and Objects VMs.
6. **Upgrade path verification:** Confirm whether a direct upgrade to the target version is supported or if an intermediate hop is required.

### Routine maintenance tasks beyond upgrades

Keeping Files and Objects healthy involves more than version bumps. Schedule recurring maintenance checks covering:

- **FSVM or worker scaling:** Adding compute, memory, or additional VMs when CPU/memory utilization or request latency climbs steadily.
- **Certificate rotation:** Tracking TLS expiration dates on Objects S3 endpoints and management interfaces so backup jobs never fail unexpectedly on an expired cert.
- **Capacity monitoring:** Reviewing usable TiB against licensed NUS entitlements and evaluating cold-data tiering before hitting capacity thresholds.
- **Log and alert review:** Triaging recurring warnings from Insights and Prism before they escalate into client-facing outages.

| Maintenance activity | Nutanix Files focus | Nutanix Objects focus | Key safeguard |
|---|---|---|---|
| Software upgrade | Rolling update across FSVMs | Rolling update across Objects VMs | Check AOS, Prism Central, and DR version matrix |
| Pre-upgrade health | NCC, SMB/NFS client load, AD/Kerberos | NCC, S3 workload load, TLS/DNS | Resolve critical alerts before starting |
| Capacity expansion | Add FSVM resources or add FSVMs | Scale worker VMs or add cluster nodes | Keep headroom for failover during updates |
| Certificate maintenance | AD/LDAPS or management certs if used | S3 endpoint TLS certificate rotation | Test client trust after rotation |
| Post-upgrade validation | Check share mount, ACLs, failover state | Check bucket list, PUT/GET, replication | Monitor task logs and alerts for 24 hours |

### Life Cycle Manager (LCM) and upgrade sequencing

When performing full-stack maintenance, use Life Cycle Manager (LCM) where applicable to coordinate inventory and supported software updates across the cluster. Always follow the documented upgrade order in the release notes. A typical safe order upgrades Prism Central first (when required), followed by AOS/cluster components, and then storage services like Files and Objects, pausing to confirm health between each major layer.

## How it works in practice

To execute the quarterly upgrade window cleanly, follow this step-by-step runbook:

1. **Review release notes and compatibility matrix:** Download the exact Files and Objects release notes. Record any known issues, minimum AOS or Prism Central versions, and intermediate upgrade hops.
2. **Run NCC and clear blockers:** Run NCC on the target cluster and fix any issues related to time skew, DNS resolution, disk usage, or high memory pressure on FSVMs or Objects VMs.
3. **Confirm active workload state:** Pause non-urgent bulk migrations or ad-hoc backup jobs if they can wait for the maintenance window. Notify application owners that a rolling upgrade is starting.
4. **Stage the upgrade package:** Upload or download the approved software bundle through the management interface (LCM or the Files/Objects upgrade console) and verify checksum/integrity.
5. **Run built-in pre-upgrade checks:** Trigger the pre-upgrade validation step. Do not force or bypass failed checks without understanding the root cause.
6. **Start the rolling upgrade:** Initiate the Files upgrade first, monitor Prism task progress as each FSVM updates and rejoins, and confirm the file server reports healthy with all shares accessible.
7. **Upgrade Nutanix Objects:** Repeat the pre-check and rolling upgrade process for Objects in Prism Central. Watch worker VM health and endpoint availability.
8. **Verify end-to-end functionality:** Mount an SMB and NFS share to confirm read/write access and authentication. Run an S3 list/PUT/GET smoke test against the Objects endpoint. Confirm replication schedules resume normally.
9. **Close the change ticket:** Record the new running versions, upgrade start/end timestamps, any warnings observed, and post-upgrade health snapshots.

### Diagnose maintenance symptoms and document the handoff

A growing Objects replication backlog can reflect a busy but healthy processing path, a network constraint, a paused or failed relationship, or resource pressure. Compare the trend, age, throughput, error details and network state with a normal interval. Ask the data owner whether the archive volume was expected. For a Files warning, compare its timestamp with client reports and service events. Check SMB and NFS operations with representative clients and identities. Success for an administrator on the management network cannot establish that clinical clients on another subnet can use their shares.

Before closing the change, record the old and new versions, timestamps, sequence, prechecks, health and client results. Assign outstanding warnings and ask the application owner to confirm normal operation. For each reported issue, capture the protocol, source subnet, user or application identity, time, operation and error. Compare the report with the update timeline. Separate name resolution, authentication, share permissions and service health for Files access problems. Distinguish Objects authentication failures from TLS trust and endpoint reachability. Preserve logs and change one relevant factor at a time.

:::predict The maintenance review finds the target Files release requires a newer AOS level, the cluster has an active node rebuild, and the Objects endpoint certificate expires in twelve days. Which evidence should block the current window, and what should be sequenced first?
The active rebuild and the documented version prerequisite both require resolution before the storage service update. Follow the vendor supported sequence for the required platform level, pausing between layers for health checks. The certificate expiry is an independent maintenance item that should be scheduled and client-tested, but it does not by itself establish upgrade incompatibility. Do not start a rolling service update while resiliency work is active or skip the required AOS prerequisite.
:::

:::warning Common pitfalls
- **Skipping the compatibility matrix.** Upgrading Files or Objects without checking AOS, Prism Central, and DR partner requirements can cause unsupported states or blocked features.
- **Starting an upgrade with insufficient CPU or memory headroom.** During a rolling update, remaining FSVMs or worker VMs carry extra traffic. Saturated clusters risk latency spikes or stalled upgrades.
- **Forgetting TLS certificate expiration dates.** Even on an up-to-date Objects store, an expired S3 endpoint certificate breaks backup and analytics clients immediately.
- **Running upgrades during active node rebuilds or replication storms.** Layering maintenance on top of degraded resiliency increases risk if another component faults.
- **Neglecting post-upgrade validation.** Always test real protocol operations (SMB, NFS, S3) instead of assuming a green task bar guarantees healthy client access.
:::

:::exam-lens Exam focus
- Explain how rolling, non-disruptive upgrades work in Nutanix Files (one FSVM at a time) and Nutanix Objects.
- List the critical pre-upgrade checks: compatibility matrix, NCC health, capacity headroom, active tasks, and DNS/NTP/AD reachability.
- Identify the safe sequencing order across Prism Central, AOS, and storage services.
- Describe routine maintenance tasks including scaling VMs, TLS certificate rotation, and capacity monitoring.
- State the required post-upgrade validation steps for SMB, NFS, and S3 endpoints.
:::

## Summary

Upgrading and maintaining Nutanix Files and Objects relies on disciplined preparation rather than speed. Both services support non-disruptive rolling updates that keep shares and S3 endpoints online, but safe execution requires verifying version compatibility, clearing NCC alerts, confirming cluster headroom, and checking external dependencies like DNS, NTP, and directory services beforehand. After the upgrade finishes, validate real client traffic over SMB, NFS, and S3, verify replication health, and document final running versions to complete the change window.
