---
id: vcfarch-l-3.7
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.7]
title: "Design for Performance"
summary: "Engineer predictable VCF performance across compute, NVMe-based vSAN ESA storage, global deduplication, network throughput, and pre-production cluster benchmarking."
scenario: "An analytics platform experiences unpredictable write latency spikes during end-of-quarter batch jobs, and your team must redesign the VCF cluster sizing, storage efficiency settings, and validation baselines before the next fiscal close."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/10/16/why-vsan-esa-only-supports-nvme-solid-state-storage-devices/
    title: "Why vSAN ESA Only Supports NVMe Solid State Storage Devices"
    checked: 2026-12-18
    expect: ["support of vsan osa on all-flash configurations continues"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/19/global-deduplication-in-vsan-esa-for-vmware-cloud-foundation-9-0/
    title: "Global Deduplication in vSAN ESA for VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["deduplication in esa is a post processing activity", "cluster-wide deduplication"]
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
During last quarter's financial close, a data analytics batch job ran four hours behind schedule. Support tickets pointed to high storage write latency and CPU ready spikes on the shared workload cluster. Meanwhile, finance flagged rising storage capacity costs across virtual desktop and cloned database pools.

Before the next quarterly close, the engineering director asks you to produce a VCF performance design. You must eliminate I/O bottlenecks, determine whether to migrate batch clusters to NVMe-based vSAN ESA, evaluate how VCF 9.0 global deduplication impacts write performance versus capacity savings, verify network throughput paths, and define a repeatable benchmarking plan before moving new clusters into production.
:::

## What you need to know

### Core principles of performance design

Performance design in VCF is about meeting measurable workload targets consistently, not chasing peak theoretical benchmarks. Start every design by capturing baseline and peak metrics from existing telemetry:

- **Compute**: Peak vCPU demand, pCPU-to-vCPU consolidation ratios, CPU ready percentages, NUMA node locality, and memory ballooning or swapping thresholds.
- **Storage**: Average and 95th-percentile IOPS, read/write ratios, block sizes, throughput (MB/s or GB/s), and target latency (typically sub-millisecond to low single-digit milliseconds for tier-1 databases).
- **Network**: Peak east-west and north-south bandwidth, packet drop rates, TCP retransmissions, overlay encapsulation overhead, and storage resync traffic spikes.

Always design for the **peak concurrent workload plus failure mode**. A cluster that performs well with all eight hosts online can breach latency SLAs immediately when one host enters maintenance mode or fails during a busy batch window, because remaining hosts absorb both live workloads and vSAN rebuild traffic.

### Storage performance: vSAN ESA, NVMe architecture, and vSAN OSA

Storage architecture drives overall platform responsiveness. vSAN Express Storage Architecture (ESA) supports only NVMe solid-state storage devices because NVMe delivers far higher queue depths, parallelism, and lower protocol overhead than SATA or SAS SSDs. Its single-tier architecture removes the traditional dedicated cache tier bottleneck, allowing every drive to participate directly in both performance and capacity workloads.

For existing hardware estates, support of vSAN OSA on all-flash configurations continues. While all-flash vSAN OSA remains capable for many general-purpose workloads, its two-tier disk group model funnels writes through a dedicated cache tier before destaging to capacity devices. Under sustained heavy writes or large resync events, cache-tier saturation can create latency spikes if sizing does not account for write buffers and drive endurance classes.

| Performance dimension | vSAN ESA (NVMe-only) | vSAN OSA (All-Flash) | Design implication |
| :--- | :--- | :--- | :--- |
| Drive protocol overhead | NVMe native parallelism and deep queues | SATA/SAS controller queue limits (or NVMe via cache) | Choose ESA for high-concurrency and low-latency tiers |
| Write path architecture | Single-tier log-structured pool across all drives | Two-tier disk group (cache tier then capacity tier) | OSA requires careful cache-tier endurance and sizing |
| Compression and efficiency | High-efficiency per-object compression and global deduplication | Disk-group-scoped deduplication and compression | ESA reduces CPU overhead and widens dedupe scope |
| Rebuild and resync impact | Distributed across all NVMe devices with lower latency impact | Concentrated on disk groups and cache devices | Size network headroom higher during recovery windows |
| Network baseline | 25 GbE, 100 GbE, or higher redundant links | 10 GbE minimum, 25 GbE or higher recommended | Match NIC speed to NVMe throughput to avoid network choke |

### Global deduplication in vSAN ESA for VCF 9.0

In VCF 9.0, vSAN ESA introduces global deduplication, providing cluster-wide deduplication rather than limiting duplicate block elimination to a single disk group. This significantly improves space efficiency for environments with high block similarity, such as virtual desktop pools, cloned test environments, and standardized OS templates.

A critical architectural detail for performance design is that deduplication in ESA is a post processing activity. Because deduplication runs after the write is acknowledged rather than inline in the critical write path, incoming application writes avoid immediate deduplication latency penalties. However, architects must still account for the background CPU, memory, and storage I/O overhead required when post-processing executes, and leave headroom in cluster sizing so peak batch windows do not compete aggressively with background efficiency tasks.

Do not assume every workload benefits equally from deduplication. Encrypted database tables, compressed media files, and unique analytics datasets have low block similarity and consume background cycles for minimal capacity savings. Apply global deduplication selectively based on measured data reduction ratios rather than blindly enabling it for every cluster.

### Compute, memory, and network performance tuning

Even fast NVMe storage cannot rescue an improperly sized compute or network layer:

- **NUMA alignment**: Size latency-sensitive virtual machines (such as large databases) to fit within a single physical NUMA node whenever possible. Remote memory access across CPU interconnects adds measurable latency under heavy load.
- **CPU reservations and contention**: Avoid over-allocating vCPUs on latency-sensitive clusters. Monitor CPU ready time and CPU co-stop during peak hours, keeping room for HA failover events.
- **Memory headroom**: Avoid active swapping or ballooning in production. Populate DIMM channels symmetrically across sockets so every host operates at full memory bandwidth.
- **MTU and NIC offload settings**: Enforce consistent MTU (for example, 9000 bytes end-to-end across vDS, VMkernel, and physical switch ports) for vSAN, vMotion, and Geneve overlay traffic. Use NICs with hardware offload support for overlay encapsulation so CPU cores stay dedicated to workloads.
- **Workload isolation**: Separate noisy batch analytics or backup proxy VMs from latency-sensitive transactional workloads using dedicated clusters or resource controls.

### Benchmarking new clusters with VCF Operations

Performance design should never rely on untested assumptions. VCF Operations provides holistic views for vSAN clusters that include built-in diagnostics and benchmarking workflows. Always perform benchmarking on new clusters prior to moving into production.

Establishing pre-production benchmarks accomplishes three goals:

1. **Catches hardware and network defects early**: Identifies a misconfigured switch MTU, degraded NVMe drive, mismatched optic, or outdated NIC firmware before customer data touches the cluster.
2. **Validates design targets**: Proves empirically that the built cluster delivers the IOPS, throughput, and latency defined in the logical and physical designs.
3. **Creates a Day 2 reference baseline**: Records expected cluster behavior inside VCF Operations so support teams can quickly verify whether future slowdowns stem from workload growth or infrastructure degradation.

## How it works in practice

When building a VCF performance design for a demanding workload, follow this workflow:

1. **Collect workload telemetry**: Gather at least 30 days of CPU, memory, storage IOPS, read/write ratio, block size, and network throughput data, ensuring month-end or quarter-end peaks are captured.
2. **Model failure-mode headroom**: Size compute, memory, network, and storage capacity for N+1 or N+2 host failures plus simultaneous vSAN rebuild traffic. Never size solely for steady-state normal operation.
3. **Select the right vSAN architecture**: Standardize on NVMe-based vSAN ESA for latency-sensitive, high-concurrency, or greenfield clusters. Keep vSAN OSA all-flash only where existing certified SATA/SAS hardware must be retained for acceptable workloads.
4. **Plan data efficiency features thoughtfully**: Enable global deduplication on vSAN ESA clusters with high duplicate ratios (VDI, cloned dev/test, OS images). Confirm cluster CPU and memory headroom accounts for post-processing activity during busy windows.
5. **Eliminate network bottlenecks**: Size redundant 25 GbE or 100 GbE uplinks for NVMe-backed hosts, verify end-to-end MTU consistency, and check overlay offload compatibility on selected NICs.
6. **Tune compute placement**: Align large VMs to physical NUMA boundaries, populate DIMM channels evenly, and separate bursty batch jobs from interactive tier-1 workloads.
7. **Benchmark before production cutover**: Run holistic vSAN cluster benchmarking in VCF Operations prior to moving workloads into production, archive baseline screenshots and metrics, and configure proactive latency alerts.

:::predict The quarter-end batch shows simultaneous CPU ready spikes and vSAN write latency, while cloned database pools consume more capacity. ESA global deduplication is under consideration. What should the architect establish before enabling it as the performance fix?
Answer: Separate compute contention from storage latency with time-correlated workload and cluster telemetry, then benchmark the proposed ESA configuration against the measured batch profile. Global deduplication is post-processing, so its capacity benefit does not by itself prove it will remove the observed latency or CPU constraint.
:::

```oca-lab
{
  "id": "vcfarch-37-close-window-diagnosis",
  "type": "branch",
  "title": "Diagnose the quarter-end batch delay",
  "start": "correlate",
  "nodes": {
    "correlate": {
      "prompt": "At 22:10 the batch has high CPU ready and elevated vSAN write latency. A deduplication change is proposed. What evidence should be collected before choosing the change?",
      "choices": [
        {"label": "Compare only total datastore capacity before and after the proposed setting", "verdict": "avoid", "outcome": "Capacity may improve while the batch bottleneck remains in compute or write processing.", "explain": "The ticket reports two time-correlated performance symptoms. Capacity totals cannot identify whether CPU scheduling, device path, network, or storage processing is driving the delay."},
        {"label": "Correlate batch timestamps with CPU ready, device and vSAN latency, throughput, and network drops", "verdict": "best", "outcome": "The investigation can distinguish a compute queue from a storage or network constraint.", "explain": "The measurements follow the reported window and competing symptoms. A time-aligned baseline gives the benchmark a workload profile rather than a single headline metric.", "next": "validate"}
      ]
    },
    "validate": {
      "prompt": "Telemetry shows write latency remains elevated after CPU ready returns to baseline, and capacity pressure is concentrated in cloned database pools. What is the sound next design step?",
      "choices": [
        {"label": "Benchmark the candidate ESA and global deduplication design against the same batch pattern, recording latency and capacity results", "verdict": "best", "outcome": "The team can weigh measured capacity savings against batch-window performance.", "explain": "Post-processing deduplication can change the capacity picture, but only a representative benchmark can show whether the candidate meets the batch service target."},
        {"label": "Enable the setting in production immediately because cloned pools usually contain repeated blocks", "verdict": "avoid", "outcome": "The change is made without evidence that it resolves the measured write path.", "explain": "Repeated data suggests a possible capacity benefit, not a guaranteed latency improvement. The change needs a controlled representative benchmark and a rollback threshold."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Sizing only for average utilization**: A cluster averaging 35% CPU and 500 IOPS can still stall completely during a two-hour end-of-quarter batch spike or a single-host rebuild event.
- **Expecting inline deduplication behavior on vSAN ESA**: Forgetting that deduplication in ESA is a post processing activity leads to misunderstandings about write-path behavior and unexpected background CPU usage during peak periods.
- **Pairing fast NVMe drives with undersized networking**: Running an all-NVMe vSAN ESA cluster over congested 10 GbE uplinks turns the network into the primary storage bottleneck and wastes the investment in NVMe hardware.
- **Ignoring NUMA node boundaries**: Assigning more vCPUs or RAM than a single socket provides forces cross-socket memory fetches and introduces jitter for sensitive database engines.
- **Enabling deduplication indiscriminately on unique or encrypted data**: Spending background CPU cycles on data that cannot deduplicate wastes resources without reclaiming usable storage.
- **Skipping pre-production benchmarking**: Moving straight to production without running VCF Operations benchmarking hides cabling errors, firmware bugs, and MTU mismatches until live users report slowdowns.
:::

:::exam-lens Exam focus
For objective `vmware-vcf-arch-3.7`, focus on identifying performance bottlenecks, selecting appropriate VCF 9.0 storage efficiency options, and validating clusters systematically. Expect questions covering:

- Why vSAN ESA only supports NVMe solid-state storage devices for performance and concurrency, while vSAN OSA all-flash support continues.
- Understanding VCF 9.0 global deduplication in vSAN ESA: cluster-wide scope and post-processing execution model.
- Sizing for peak workloads and N+1 failure headroom rather than steady-state averages.
- Tuning NUMA alignment, memory channel population, NIC offloads, and end-to-end MTU consistency.
- Using VCF Operations holistic views for benchmarking new clusters prior to moving into production.
:::

## Summary

A strong VCF performance design balances compute, storage, and network resources against real peak demand and failure-mode headroom. By aligning latency-sensitive workloads with NVMe-based vSAN ESA, applying cluster-wide global deduplication with awareness of its post-processing behavior, enforcing clean NUMA and end-to-end MTU configurations, and benchmarking every new cluster in VCF Operations before production cutover, you deliver consistent, verifiable performance for business-critical applications.
