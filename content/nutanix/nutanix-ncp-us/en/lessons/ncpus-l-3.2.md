---
id: ncpus-l-3.2
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-3.2]
lang: en
title: "Describe how to monitor performance and usage"
summary: "Monitor latency, throughput, IOPS, CPU/memory health, share usage, quotas, and capacity growth trends across Nutanix Files, Objects, and Volumes."
scenario: "A monthly operations review flags rising latency on a VDI profile share and steadily shrinking free space on an Objects archive cluster. You need to explain which metrics to inspect in Prism and File Analytics to distinguish bottlenecks from growth trends."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/files
    title: "Nutanix Files Storage"
    checked: 2026-12-18
    expect: ["visibility for capacity utilization", "identify growth patterns and trends", "administer quota enforcement"]
  - url: https://www.nutanix.com/products/volumes
    title: "Nutanix Volumes Block Storage"
    checked: 2026-12-18
    expect: ["performance scales in parallel with nutanix clusters", "provision storage with one-click through", "access block storage resources from vms and iscsi simultaneously"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two tickets arrive in your storage operations queue on the same Monday morning. First, VDI users report slow logon times between 8:00 AM and 9:00 AM, pointing at a distributed Nutanix Files share. Second, finance reports a 75% capacity warning on the cluster hosting Nutanix Objects and Volumes backups. Before requesting expensive hardware expansion, your manager wants you to gather concrete performance and usage metrics from Prism and File Analytics to separate temporary spikes from structural bottlenecks or runaway growth.
:::

## What you need to know

### Core performance metrics across NUS services

Monitoring Nutanix Unified Storage requires inspecting both the **protocol service layer** (FSVMs, Objects worker VMs, iSCSI targets) and the **underlying AOS cluster layer** (CVMs, disks, network):

- **Latency (ms):** Measures how long a read or write operation takes to complete. Rising latency is usually the first symptom users feel (such as slow VDI logons or stalled database commits).
- **IOPS (Input/Output Operations Per Second):** Measures request concurrency. Small-file shares and transactional Volume Groups stress IOPS and metadata processing.
- **Throughput (MB/s or GB/s):** Measures data transfer rate. Large video surveillance writes, backups, and analytics scans stress throughput and network bandwidth.
- **Compute and memory utilization:** Tracks CPU and RAM pressure on FSVMs, Objects worker VMs, and host nodes. High FSVM CPU during peak hours signals the need to scale up vCPU/RAM or scale out FSVMs.
- **Client connections and active sessions:** Shows whether load is balanced evenly across FSVMs (distributed shares) or concentrated on a single FSVM (standard share).

### Capacity utilization and usage visibility

Raw disk numbers rarely tell the full story. Track capacity across three distinct lenses:

1. **Cluster usable capacity vs raw capacity:** Accounts for resiliency overhead, compression, deduplication, and erasure coding. Always plan procurement against usable headroom, not raw installed drives.
2. **Per-share, per-bucket, and per-Volume Group usage:** Pinpoints exactly which department, application, or user is consuming space. File Analytics exposes histograms of file types, file size distribution, growth patterns, and capacity runway.
3. **Licensed usable TiB (NUS entitlement):** Tracks total usable TiB consumed including data tiered to cloud or secondary Objects clusters (which must be licensed at the primary source cluster).

### Recognizing growth patterns and trends

A single snapshot of utilization can mislead capacity planners. Compare usage over 30, 90, and 180-day windows to distinguish normal seasonal growth from runaway scripts or orphaned archives:

- **Steady linear growth:** Predictable business expansion; schedule node or capacity additions ahead of threshold alerts.
- **Sudden step-function jumps:** Often indicate a bulk migration, failed cleanup job, or database backup loop. Investigate the owning share or bucket before ordering disks.
- **File size distribution shifts:** A sudden surge in millions of tiny files increases metadata load on FSVMs even if total terabytes barely moves.

| Monitoring dimension | Nutanix Files focus | Nutanix Objects focus | Nutanix Volumes focus |
|---|---|---|---|
| Key latency/IO metrics | SMB/NFS latency, metadata ops, connections | S3 GET/PUT latency, request rate, throughput | iSCSI read/write latency, IOPS, bandwidth |
| Service health focus | FSVM CPU/RAM balance across nodes | Worker VM CPU/RAM & load balancer health | CVM/DSIP path balance & MPIO session count |
| Usage visibility | Share usage, file types, per-user quotas | Bucket size, object count, version bloat | vDisk allocation vs thin-provisioned actual |
| Common early warning | Single hot FSVM on standard share | Orphaned multipart uploads / old versions | Spiking latency during backup windows |

### Using baseline metrics to guide scaling decisions

When performance degrades steadily despite healthy cluster disks, match the bottleneck to the correct scaling action:

- **Scale up:** Add vCPU or memory to existing FSVMs or Objects VMs when compute/memory saturates while disk latency remains healthy.
- **Scale out:** Add more FSVMs, worker VMs, or cluster nodes when total concurrency, network bandwidth, or cluster storage throughput hits sustained ceilings.
- **Rebalance workloads:** Convert heavily used standard shares into distributed shares or move noisy backup jobs off peak user login hours.

## How it works in practice

To answer both Monday morning tickets with data, follow this monitoring workflow:

1. **Check overall cluster health first:** Open Prism and confirm there are no degraded nodes, active disk rebuilds, or network errors skewing latency metrics.
2. **Investigate the VDI logon slowdown:** Open the Files performance view for the 8:00 AM to 9:00 AM window. Compare latency, IOPS, throughput, and CPU/memory across every FSVM. Check whether connections are skewed toward one FSVM.
3. **Correlate with AOS storage latency:** Compare Files-level latency against underlying AOS storage container latency. If AOS latency is low while FSVM CPU is pegged above 85%, the bottleneck is inside the FSVM tier rather than the physical disks.
4. **Analyze the 75% capacity warning:** Inspect per-share usage, per-bucket capacity (including non-current versions), and Volume Group thin-provisioned consumption.
5. **Review file size distribution and top consumers:** Use File Analytics views to identify file types driving growth (for example, old ISO archives, uncompressed logs, or temporary simulation output) and verify whether per-user quotas are enforcing limits as designed.
6. **Calculate capacity runway:** Project the 90-day growth rate against remaining usable TiB and licensed NUS capacity. Check whether cold data can be tiered off to object storage before buying new hardware.
7. **Set proactive alerts:** Configure threshold alerts for capacity runway, sustained latency spikes, and FSVM CPU pressure so future trends trigger tickets weeks before impact.
8. **Publish findings:** Document charts, identified root causes, and recommended actions (scaling up FSVMs, enabling quotas, expiring old object versions, or ordering capacity) in the weekly review packet.

:::predict Between 08:00 and 09:00 the VDI share has rising latency, one FSVM has sustained CPU pressure, peer FSVMs are lightly loaded, and AOS storage latency stays near its baseline. Which investigation should come first?
Inspect connection distribution and share placement for concentration on the pressured FSVM. The evidence points to service-layer imbalance because peer FSVMs and the AOS baseline remain healthy. Validate the distribution before deciding whether to rebalance or scale the Files service.
:::

```oca-lab
{
  "id": "ncpus-32-vdi-objects-review-branch",
  "type": "branch",
  "title": "Triage the VDI and archive review",
  "prompt": "Use measured service and capacity evidence to choose the next action.",
  "start": "latency",
  "nodes": {
    "latency": {
      "prompt": "The VDI share has higher latency from 08:00 to 09:00. One FSVM is CPU pressured, peer FSVMs are quiet, and AOS latency is at baseline. What should the operator inspect first?",
      "choices": [
        {
          "label": "Order storage nodes immediately because any user latency proves the AOS layer is saturated.",
          "verdict": "avoid",
          "outcome": "This skips evidence that separates service and storage layers.",
          "explain": "AOS latency remains at baseline, while pressure is isolated to one FSVM. Compare connections and placement before considering infrastructure expansion."
        },
        {
          "label": "Check client connection distribution and share placement across the FSVMs before changing resources.",
          "verdict": "best",
          "outcome": "The check tests the imbalance suggested by the service metrics.",
          "explain": "A single pressured FSVM with quiet peers and healthy AOS latency supports a service distribution investigation. The evidence does not yet justify a cluster storage change.",
          "next": "archive"
        }
      ]
    },
    "archive": {
      "prompt": "The Objects alert is 75 percent, and one bucket grew sharply after a backup schedule change. What is the next evidence check?",
      "choices": [
        {
          "label": "Compare that bucket’s dated object and version growth with the backup schedule, then confirm retention with its owner.",
          "verdict": "best",
          "outcome": "The review tests the observed growth cause before changing retention.",
          "explain": "The timing and localized growth make the backup schedule a plausible cause. Bucket-level evidence and owner confirmation distinguish expected retention from a runaway process."
        },
        {
          "label": "Apply short expiration to every bucket now so the alert clears before the review.",
          "verdict": "avoid",
          "outcome": "A broad lifecycle change could remove needed retained data.",
          "explain": "The sharp increase is localized and follows a schedule change. Identify current objects, versions, and the bucket owner’s retention needs before modifying lifecycle rules."
        }
      ]
    }
  },
  "trademark": "Illustrative Nutanix Unified Storage monitoring exercise. Nutanix is a trademark of Nutanix, Inc. OpenCert Academy is not affiliated with Nutanix."
}
```

:::warning Common pitfalls
- **Watching only total cluster TB free.** Total free space hides single-share quota hits, runaway object version bloat, and FSVM metadata bottlenecks.
- **Confusing FSVM CPU saturation with disk failure.** Always compare protocol-layer metrics against underlying AOS storage latency before blaming disks.
- **Reacting to one-hour spikes with hardware purchases.** Check multi-week trends and correlate with scheduled backups, antivirus scans, or bulk migrations first.
- **Ignoring file count and file size distribution.** Millions of tiny files degrade performance far faster than an equal number of gigabytes stored as large sequential archives.
- **Forgetting to monitor thin-provisioned Volumes consumption.** Overcommitted virtual disks can silently exhaust physical pool space if growth goes untracked.
:::

:::exam-lens Exam focus
- List the core monitoring metrics across Files, Objects, and Volumes: latency, IOPS, throughput, CPU/memory, and active client connections.
- Explain how to separate protocol-layer bottlenecks (FSVM/worker VM) from underlying AOS storage bottlenecks.
- Describe how File Analytics tracks capacity utilization, file types, file size distribution, growth trends, and per-user quotas.
- Distinguish scale-up (more vCPU/RAM) from scale-out (more VMs/nodes) decisions based on observed metrics.
- Recall why capacity planning must compare usable TiB, thin provisioning, and NUS licensing (including tiered data).
:::

### Separate service pressure from capacity growth

For the Monday review, preserve the two tickets as distinct investigations. The VDI symptom is a time-bound latency problem. The Objects warning is a capacity trend. They may share a cluster, but one does not explain the other without correlated measurements. Record the exact interval, share or bucket, service, and user impact. Compare the same interval across protocol metrics and AOS health, then compare the capacity report across consistent dates and usable-capacity definitions.

The VDI report has at least two plausible causes. A busy login wave can raise concurrency and throughput, or one FSVM can be overloaded while peers remain idle. A third possibility is underlying storage latency. If all FSVMs show pressure and client connections are balanced, the workload may exceed current service capacity. If one FSVM is hot and the others are quiet, inspect share placement and connection distribution. If protocol latency and AOS latency rise together, investigate the cluster path before adding service resources. These observations lead to different actions, so avoid scaling based on one aggregate chart.

For the Objects warning, inspect growth by bucket and distinguish current objects from retained versions. A sudden jump in one bucket after a backup schedule change suggests an application or retention cause. Smooth growth across several buckets may reflect expected business expansion. Compare object count, byte growth, and dated usage, then consult the owner before changing lifecycle expiration. For thin-provisioned Volumes, compare provisioned size with actual consumption and expected growth. An allocation number alone does not establish imminent exhaustion.

Scaling should follow the bottleneck. More CPU or memory on a service VM addresses measured service pressure when AOS latency is healthy. More service instances or cluster resources can address sustained concurrency or throughput ceilings when evidence supports it. Rebalance a workload only after checking application compatibility and the effect on clients. For capacity, use usable headroom, growth rate, protection overhead, and licensed capacity. Set an alert with enough lead time to procure or reclaim capacity, and document the assumptions behind the runway estimate.

## Summary

Effective performance and usage monitoring connects user symptoms directly to objective metrics across both the protocol service layer and AOS storage. By tracking latency, IOPS, throughput, CPU/memory, and connection balance alongside per-share, per-bucket, and per-Volume Group capacity trends, administrators pinpoint bottlenecks without guessing. Combining Prism performance views with File Analytics growth trends and quota visibility turns reactive incident firefighting into predictable scaling and capacity planning.
