---
id: ocif-l-4.1b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-4.1]
lang: en
title: "Factors affecting OCI costs, data egress, and SLA basics"
summary: "Understand what drives OCI billing across compute, storage, and data transfer egress, OCI's uniform regional pricing, and OCI's three-part SLA model."
origin: ai-draft
sources:
  - url: https://www.oracle.com/cloud/pricing/
    title: "Oracle Cloud Pricing (Oracle)"
    checked: 2026-12-30
    expect: ["pricing", "Universal Credits"]
  - url: https://www.oracle.com/cloud/sla/
    title: "Oracle Cloud Infrastructure Service Level Agreement (Oracle)"
    checked: 2026-12-30
    expect: ["Service Level Agreement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monthly invoice and SLA review
An architecture lead is reviewing two surprises ahead of production launch: first, a data-science team expects to pull terabytes of training datasets *out* of OCI to an external third-party partner over the internet; second, a compliance officer asks whether OCI's Service Level Agreement covers only instance uptime or also guarantees disk throughput and API control-plane responsiveness. Understanding OCI cost drivers and three-dimensional SLAs answers both questions accurately.
:::

## Core drivers of OCI cloud spend

Even with simple pricing, monthly cloud invoices reflect how resources are sized, kept running, and connected across boundaries. Four primary resource dimensions drive OCI costs:

1. **Compute shape, OCPUs, memory, and running hours**: Flexible shapes meter OCPUs and GB of memory independently per second while an instance is in the `RUNNING` state. Stopping a standard Compute VM stops OCPU and memory billing, whereas terminating it releases attached ephemeral resources. On **Dedicated VM Hosts** and **Bare Metal** shapes, billing follows host allocation policies even if guest VMs inside are stopped.
2. **Storage capacity, performance tier, and operations**:
   - **Block Volume** bills per allocated GB per month plus **Volume Performance Units (VPUs)** (higher VPU tiers like 20+ VPU/GB cost more per GB than Lower Cost 0 VPU/GB). Boot volumes and Block Volume backups stored in Object Storage still incur storage fees even when the attached VM is stopped.
   - **Object Storage** bills by stored GB per month depending on tier (**Standard**, **Infrequent Access**, or **Archive**), plus API request volume and retrieval charges on Infrequent Access and Archive (and minimum 31-day / 90-day retention rules if deleted early).
   - **File Storage** bills strictly for actual bytes stored and snapshot deltas (no wasted pre-provisioned block capacity).
3. **Database license mode and shape**: License Included vs BYOL, plus Autonomous Database OCPU/ECPU and storage scaling.
4. **Network data transfer (egress) and managed ports**: Inbound data transfer and intra-region traffic behave very differently from outbound internet or cross-region traffic.

## Data transfer and egress pricing structure

Network transfer charges often surprise cloud newcomers. OCI structures network transfer fees simply across four traffic paths:

- **Data ingress (inbound into OCI)**: **Free** across OCI regions (uploading backups or streaming telemetry into OCI incurs zero ingress fee).
- **Intra-region data transfer (same region, including across Availability Domains)**: **Free** between Compute instances across Availability Domains inside the same OCI region, encouraging multi-AD high availability without a cross-AZ network penalty.
- **Outbound internet data transfer (egress from OCI to the internet)**: OCI includes a generous **monthly free outbound internet egress allowance** per region across standard commercial pricing, and meters outbound traffic beyond that allowance at predictable rates.
- **Cross-region data transfer & FastConnect**: Sending data from one OCI region to another OCI region (such as cross-region Object Storage or Block Volume replication) incurs outbound inter-region transfer charges, while **FastConnect** charges a fixed **hourly port rate** (based on 1 Gbps, 10 Gbps, or 100 Gbps port speed) with **no per-GB data transfer fees** from Oracle over the FastConnect circuit itself.

| Traffic path | Typical OCI billing behavior | Architecture optimization tip |
|---|---|---|
| **Internet -> OCI (Ingress)** | Free | Upload datasets or logs freely into OCI |
| **Same Region (AD-1 <-> AD-2)** | Free | Spread apps across ADs without cross-AD transfer fees |
| **Private subnet -> Object Storage via Service Gateway** | Free (stays inside region) | Always route private Object Storage traffic via **Service Gateway** |
| **OCI -> Internet (Egress)** | Free up to monthly regional allowance, then metered per GB | Keep heavy processing near data; cache static content at edge |
| **OCI Region A -> OCI Region B** | Metered outbound transfer per GB | Replicate only required DR buckets/volumes |
| **OCI FastConnect circuit** | Fixed port-hour fee; zero per-GB Oracle transfer fee | Ideal for sustained high-volume hybrid data flows |

:::exam-lens FastConnect and cross-AD traffic on 1Z0-1085-26
Remember two high-value OCI networking cost facts:
1. **Cross-AD traffic inside the same OCI region is free**, unlike clouds that charge per-GB across Availability Zones.
2. **FastConnect bills by port-hour** (capacity) rather than per-GB metered data transfer, making it cost-effective when moving large volumes consistently between on-premises datacenters and OCI.
:::

## Oracle Cloud Infrastructure support tiers

All paid OCI accounts receive **Oracle Cloud Infrastructure Basic Support** at no extra cost, covering billing inquiries, account issues, service limits, and Console ticket access. Organizations running production workloads can purchase higher enterprise support tiers (such as **Premier Support** or **Oracle Customer Success** offerings) for 24/7 technical assistance, faster target response times, and dedicated Technical Account Managers (TAMs). Note that **Free Tier** accounts rely primarily on community forums and documentation unless upgraded to a paid account.

When preparing operational runbooks for `ocif-4.1`, remember how support requests work inside the OCI Console: administrators open **Service Requests (SRs)** under the **Help** menu, select the severity level matching production impact, and attach compartment or resource OCIDs (never passwords, private keys, or customer PII). Keeping a clear internal escalation path aligned with your Oracle support tier avoids wasted hours during live outages.

## OCI's three-dimensional Service Level Agreement (SLA)

Most cloud vendors publish an **Availability** SLA guaranteeing that a service stays reachable. OCI goes further by offering financially backed SLAs (service credits if Oracle misses a target) across **three operational dimensions** on eligible services:

1. **Availability SLA**: Guarantees uptime and connectivity of running data-plane resources (such as Compute instances deployed across Fault Domains/ADs, Load Balancers, Object Storage, or Autonomous Database).
2. **Manageability SLA**: Guarantees that you can successfully invoke the **OCI control plane** (Console, REST API, CLI, SDKs) to manage, provision, scale, or modify resources when needed.
3. **Performance SLA**: Guarantees measurable **performance throughput or latency** on qualifying services, such as **Block Volume IOPS** (ensuring provisioned VPUs deliver expected IOPS) and **FastConnect** circuit availability/performance.

Exact uptime percentages (such as 99.9%, 99.95%, or 99.995%) vary by individual service and architecture configuration (for example, Compute availability SLAs typically require deploying redundant instances across multiple Fault Domains or Availability Domains). Always verify exact per-service terms on the [Oracle Cloud Infrastructure Service Level Agreement](https://www.oracle.com/cloud/sla/) page and its Pillar Document.

:::predict A database administrator provisions a single standalone Compute VM running in `AD-1`, `FAULT-DOMAIN-1` with a High Performance Block Volume, and asks whether both the VM and the Block Volume's IOPS qualify for OCI's availability and performance SLAs. What is the key distinction?
The **Block Volume** qualifies for OCI's **Performance SLA** (IOPS consistency) and durability guarantees, whereas a **single standalone Compute VM** in one Fault Domain generally does **not** meet Compute's multi-FD/multi-AD redundancy prerequisite for the **Compute Availability SLA**. Deploy at least two instances across separate Fault Domains or Availability Domains to qualify for Compute availability guarantees.
:::

:::warning Watch hidden cost and SLA gaps
- **Leaving stopped VMs with large attached Block Volumes**: Stopping a VM pauses Compute OCPU/memory billing, yet attached Boot Volumes, Block Volumes, and reserved Public IPs/Load Balancers keep accruing charges until deleted.
- **Assuming an SLA prevents downtime automatically**: An SLA is a financial credit commitment if Oracle misses a target; it does not replace designing multi-FD, multi-AD, and cross-region redundancy.
- **Check current pricing and SLA terms directly**: Avoid hardcoding specific dollar-per-GB egress rates or fixed SLA percentages across services in design docs; reference [Oracle Cloud Pricing](https://www.oracle.com/cloud/pricing/) and [OCI SLAs](https://www.oracle.com/cloud/sla/).
:::

By keeping cross-AD traffic inside one region, routing Object Storage through Service Gateways, cleaning up unattached volumes, and meeting multi-FD prerequisites for SLAs, teams keep both monthly invoices and operational uptime predictable.
