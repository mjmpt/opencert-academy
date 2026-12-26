---
id: vaultadv-l-020
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-2b
lang: en
title: Keep audit devices reliable and investigate gaps
summary: Evaluate audit device availability, interpret missing records, and plan safe collection, rotation, and
  troubleshooting.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/audit
  title: Audit Devices (HashiCorp)
  checked: '2026-12-13'
  expect:
  - guarantees that it saves to at least one
  - Vault refuses to service the corresponding API request
- url: https://developer.hashicorp.com/vault/docs/audit/best-practices
  title: Best practices for audit logging (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Enable at least two audit devices
  - send Vault an HUP signal
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A financial services team sees sporadic authentication failures during a storage maintenance window. Vault process logs show no restart, but the audit collector has a forty-minute gap from one cluster node. A second audit destination continued receiving events. The operations lead must decide whether the gap means requests were not served, identify the likely failure boundary, and restore collection without weakening audit controls.
:::

## What you need to know

### Audit availability is part of request availability

Vault sends each audit event to all enabled audit devices and guarantees that it saves the event to at least one enabled device. If it cannot log a request to at least one configured device, Vault refuses to service that request. When every enabled audit device is unavailable, the cluster can effectively stop serving client requests. Audit storage is therefore a dependency in the request path, not an optional reporting sidecar.

This behavior has two operational consequences. First, an audit backend outage can appear to application teams as Vault request failures even when the Vault process remains up. Second, enabling a second device of a different type can reduce the chance that one failure disables all writes. Redundancy does not remove the need for capacity planning, alerting, and failure testing. Both devices must be reachable and writable from all nodes to which the configuration applies.

HashiCorp recommends at least two devices of different types, with one forwarding to a remote system for analysis and long-term retention. Analyze records across all configured devices to build a complete view. One destination may contain an event absent from another. Deduplication by request ID is appropriate for duplicate copies, but absence from one stream should be reported as a collection discrepancy rather than silently discarded.

### Device scope and cluster behavior

Audit device configuration is replicated across nodes in a cluster. Before enabling a destination, ensure every relevant node can write to it. A file path that exists only on the active node is not sufficient if another node can become active. A remote syslog service or socket receiver also needs capacity and network reachability from the applicable nodes. Validate permissions, mount availability, routing, firewall rules, and receiver behavior under a production-like workload.

Vault Enterprise replicates audit device configurations to performance and disaster recovery secondary clusters. A device marked `local` is not replicated to performance secondary clusters, although its configuration is replicated to disaster recovery secondary clusters. A disaster recovery secondary does not write to audit devices until it is promoted to primary. Monitoring expectations must account for these roles. An apparently idle destination on a standby cluster may be expected; it is not automatically evidence of failure.

### Capacity and rotation

A file audit device needs durable capacity. HashiCorp recommends a dedicated volume or partition so unrelated workloads cannot consume the space reserved for audit logs. Define an appropriate rotation process. For file rotation, the documented pattern uses a purpose-built tool such as logrotate and sends Vault an `HUP` signal so it starts writing to the new file. Rotation configuration should be tested. A collector that tails only the old inode may miss events after rotation even though Vault is writing successfully.

Remote destinations need their own operational controls: queue depth, disk capacity, transport monitoring, access controls, retention, and alerts for rejected or delayed writes. A successful Vault write to a local buffer does not necessarily mean the event reached a long-term analysis system. Track Vault-side delivery and collector-side ingestion separately. Protect audit data because it can include sensitive request or response details, and restrict broad search access.

| Condition | Likely interpretation | Investigation path |
|---|---|---|
| Vault request failures and all destinations unhealthy | Audit write dependency may be blocking requests | Check device status, node reachability, and destination capacity |
| One destination has events, another has a gap | Partial collection or destination-specific failure | Compare device health and receiver ingestion times |
| File stops at rotation boundary | Collector may follow the old file or HUP was omitted | Check rotation and reopen behavior |
| DR secondary has no audit writes | May be expected before promotion | Confirm cluster role and replication state |
| Performance secondary has no local-device events | May follow `local` device semantics | Confirm device scope and cluster topology |
| Server process log reports disk warning | Operational signal, not the transaction record | Correlate with audit device and host storage evidence |

## How it works in practice

During the storage maintenance, operators first establish scope. They check whether client requests failed, whether the Vault process is healthy, and whether the audit devices are reachable from each relevant node. They compare timestamps in the local file stream, remote collector, and monitoring pipeline. They do not infer that the forty-minute collector gap means there were no API requests, because the second destination continued receiving records.

The team then inspects a sample transaction from the time window by matching request and response entries through `.request.id`. It checks whether the response contains an error, and records the source device for each copy. If the file stream contains the transaction but the remote system does not, the Vault audit device may have worked while forwarding or ingestion failed. If neither stream has entries and clients report failures, device unavailability is a plausible cause, but operators still correlate Vault operational logs and storage metrics before assigning root cause.

For a file destination, the operator confirms the dedicated volume has free capacity and correct permissions on each applicable node. They inspect rotation timestamps and determine whether Vault received the configured HUP after the file moved. They verify the collector follows the active file after rotation. For a remote destination, they check connection errors, queue saturation, receiver disk, and ingestion lag. The first action is to restore a healthy path and verify fresh test events. They do not disable the only working audit device merely to clear an alert.

A safe change plan uses a non-production environment that closely matches production and includes performance benchmarking under production-like load. This helps expose latency and throughput effects before they affect client traffic. In production, the team schedules the change, documents rollback, confirms both destinations are healthy, applies one change at a time, and observes API error rates and audit delivery. The goal is to preserve the at-least-one-device condition throughout the work.

For a new cluster, enable an audit device immediately after initialization so subsequent configuration requests, including root token revocation, are captured. A production runbook should list the configured devices, their types, node reachability requirements, owners, escalation contacts, storage thresholds, rotation process, and verification query. Do not put credentials or sensitive raw event fragments in the runbook. For a cluster-wide configuration change, verify the expected device state on every node and any applicable Enterprise secondary clusters.

If a device must be replaced, establish and test the replacement path before removing the healthy destination. Confirm all nodes can write to it. Observe both streams during a controlled verification request, correlate by request ID, and make sure the remote analytics path receives the event. Preserve logs from the old device according to retention rules. A device disable stops new writes to it and can affect later hash computation for its associated entries, so treat disablement as a consequential configuration change with a documented evidence plan.

:::predict During a collector outage, the local audit file continues to receive entries and Vault clients report successful requests, while the remote destination has a gap. Does the remote gap show that Vault failed to serve requests?
No. The local stream and successful client reports are evidence against that conclusion for the observed interval. Vault guarantees an audit write to at least one enabled device, so investigate the remote device or downstream collection path, including connectivity, receiver capacity, and ingestion lag. Preserve the local records and correlate by request ID when comparing destinations. Report this as a destination-specific collection gap until evidence points to a Vault-side request failure.
:::

:::warning Common pitfalls
- **Treating audit delivery as best-effort telemetry.** Vault can refuse a request when it cannot write to any enabled device.
- **Assuming two devices guarantee identical copies.** Analyze all destinations and track gaps by device.
- **Testing configuration only on a quiet development server.** Benchmark under production-like conditions before rollout.
- **Rotating a file without coordinating Vault and the collector.** Confirm the HUP and verify collection from the new file.
- **Expecting a DR secondary to emit audit entries before promotion.** Interpret device activity in light of cluster role.
- **Disabling the remaining healthy device during troubleshooting.** Restore or validate an alternate path first.
:::

:::exam-lens Exam focus
- Explain how audit-device failure can affect Vault API availability.
- Choose diverse device types and a remote analysis destination for resilience.
- Determine whether a gap is Vault-side, device-side, or downstream ingestion.
- Account for file rotation, node reachability, and Enterprise secondary behavior.
- Describe a safe test and change process that preserves an audit path.
:::

## Summary

- Vault requires an audit write to at least one enabled device before it serves a request.
- Multiple device types reduce dependence on a single destination, but all streams need monitoring.
- Device configuration and node reachability affect cluster behavior.
- File storage, rotation, and downstream collection each need explicit capacity and verification.
- Performance and DR secondary roles affect where events are expected.
- Test logging changes under production-like load and maintain one healthy audit path during changes.
