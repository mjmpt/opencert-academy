---
id: ocif-l-1.2b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-1.2]
lang: en
title: "High availability, resilience, and choosing regions, ADs, and FDs"
summary: "Apply OCI region selection criteria, Fault Domain anti-affinity, multi-AD deployment patterns, and cross-region disaster recovery strategies."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/General/Concepts/regions.htm
    title: "Regions and Availability Domains (Oracle)"
    checked: 2026-12-30
    expect: ["Regions and Availability Domains", "availability domain", "fault domain"]
  - url: https://docs.oracle.com/iaas/Content/Balance/Concepts/balanceoverview.htm
    title: "Overview of Load Balancer (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Load Balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture resilience review
A retail e-commerce platform is migrating into a single-AD OCI region in Tokyo (`ap-tokyo-1`) while serving customers across Japan and planning an expansion into Europe. Leadership wants answers to three practical questions: how to survive a rack switch failure without moving to another region, why Tokyo uses one AD while Frankfurt uses three, and how to handle a worst-case regional outage.
:::

## Three criteria for choosing an OCI region

Selecting a region is the first architectural decision when deploying a workload in OCI. Rather than picking whichever region appears first in the drop-down list, evaluate three concrete factors:

1. **Data residency and legal compliance**: Laws such as GDPR, healthcare mandates, or national banking rules may require customer records and backups to stay within a specific country or legal jurisdiction (for example, choosing Frankfurt `eu-frankfurt-1` or EU Sovereign Cloud instead of a US region, or pairing Tokyo `ap-tokyo-1` with Osaka `ap-osaka-1` inside Japan).
2. **Proximity to end users and on-premises datacenters**: Lower physical distance reduces round-trip network latency. Place interactive web tiers, VDI hosts, and FastConnect terminations in the region nearest to your users or corporate WAN hubs.
3. **Service availability and AD topology**: Most core OCI services launch globally, yet specialized GPU hardware, newly introduced services, or three-AD configurations may appear first in major hub regions. Always confirm that your target region offers the required Compute shapes and storage services before committing your Terraform templates.

Remember that **home region selection is permanent** for a tenancy. Choose a home region that fits your primary governance jurisdiction and stays highly reliable, because IAM writes always originate from the home region.

## Designing resilience inside a single-AD region

Many OCI metro regions have **one Availability Domain** (for example, Tokyo, Toronto, Zurich, and Sao Paulo). A common misconception is that single-AD regions lack high availability. In practice, OCI builds resilience into single-AD regions using **Fault Domains** and **regional managed services**:

- **Spread stateless nodes across all three Fault Domains**: Place at least three web or API instances across `FAULT-DOMAIN-1`, `FAULT-DOMAIN-2`, and `FAULT-DOMAIN-3`. Even if a top-of-rack switch fails or Oracle reboots hosts in `FD-1` for hypervisor patching, traffic routes reliably to `FD-2` and `FD-3`.
- **Use regional subnets and regional Load Balancers**: A regional subnet spans the entire region, and an **OCI Load Balancer** in a single-AD region automatically deploys its primary and standby load-balancer nodes across separate Fault Domains.
- **Rely on built-in storage durability**: **Object Storage** stores redundant copies of objects across multiple Fault Domains inside a single-AD region (and across multiple ADs in multi-AD regions), and continuously verifies checksums to repair silent data corruption automatically.

## Designing resilience in a multi-AD region

When your workload runs in a **three-AD region** such as Ashburn (`us-ashburn-1`), Phoenix (`us-phoenix-1`), London (`uk-london-1`), or Frankfurt (`eu-frankfurt-1`), combine Availability Domains and Fault Domains for layered protection:

1. **Web and application tiers**: Spread instances across **multiple ADs** (and multiple FDs within each AD) using an **Instance Pool** behind a **regional Load Balancer**. Because the Load Balancer spans ADs inside a multi-AD region, losing an entire datacenter (`AD-1`) shifts 100 percent of new traffic to healthy backend instances in `AD-2` and `AD-3`.
2. **Database tier**: Deploy primary and standby database nodes in **different Availability Domains** (using Oracle Data Guard or synchronous AD replication) so a facility power outage in `AD-1` triggers failover to `AD-2` with zero data loss or minimal recovery point objective (RPO).
3. **Regional VCN design**: Use **regional subnets** rather than AD-specific subnets. Regional subnets allow one CIDR block (`10.10.2.0/24`) to hold instances across `AD-1`, `AD-2`, and `AD-3` while sharing the exact same route table and security rules.

| Failure scenario | Single-FD deployment | Multi-FD (1 AD) | Multi-AD (3 ADs) | Multi-region DR |
|---|---|---|---|---|
| **Rack switch or host reboot** | Outage | Survives | Survives | Survives |
| **Datacenter power or cooling loss** | Outage | Outage | Survives | Survives |
| **Regional fiber cut or natural disaster** | Outage | Outage | Outage | Survives |
| **Cross-node latency** | Lowest (same rack) | Sub-millisecond (same AD) | Low (typically under 1 ms in metro) | Higher (tens of ms) |

:::exam-lens Matching failure scope to OCI placement
Exam questions on `ocif-1.2` test the boundary between **Fault Domains**, **Availability Domains**, and **Regions**:
- Protect against **planned host maintenance or a rack hardware failure** inside one datacenter -> deploy across **Fault Domains**.
- Protect against an **entire datacenter outage** while keeping low latency -> deploy across **Availability Domains** inside a multi-AD region.
- Protect against a **regional catastrophe** or comply with in-country disaster recovery rules -> replicate to a **second OCI region** (for example, Tokyo to Osaka, or Ashburn to Phoenix).
:::

## Cross-region disaster recovery (DR)

Even a three-AD region sits within one metropolitan area, so an extreme regional disruption or country-wide disaster recovery policy requires a **multi-region architecture**. OCI simplifies cross-region DR with native asynchronous replication capabilities:

- **Object Storage Replication**: Automatically replicates newly uploaded objects from a source bucket in Region A to a read-only destination bucket in Region B.
- **Block Volume Cross-Region Replication**: Schedules asynchronous replication of Block Volumes and Boot Volumes to a secondary region so compute instances can boot from replicated volumes during regional failover.
- **Autonomous Data Guard (Cross-Region)**: Maintains a synchronized standby Autonomous Database in a remote OCI region.
- **OCI Traffic Management Steering Policies**: Uses DNS health checks and failover steering to redirect customer DNS queries from the primary region's Load Balancer IP to the secondary region's Load Balancer IP when the primary endpoint becomes unhealthy.

## Operational walkthrough: verifying placement in the Console and CLI

Before launching production nodes, verify the exact Availability Domain names and Fault Domains available in your subscribed region. In the OCI Console under **Compute -> Instances -> Create Instance**, the **Placement** card displays the region's Availability Domains and an optional **Fault Domain** selector (defaulting to automatic placement if left blank). When auditing existing high-availability deployments from the OCI CLI, inspect `availability-domain` and `fault-domain` across your running instances to confirm no two primary peers share the same rack domain:

```bash
oci compute instance list \
  --compartment-id ocid1.compartment.oc1..exampleprod \
  --output table \
  --query "data[*].{Name:\"display-name\",AD:\"availability-domain\",FD:\"fault-domain\",State:\"lifecycle-state\"}"
```

If two active nodes report the same `FAULT-DOMAIN` inside a single-AD region, migrate or recreate one node inside a different Fault Domain (or deploy them through an **Instance Pool**, which spreads instances evenly across ADs and FDs automatically).

## Interactive decision lab: placement and high availability

Use the branching scenario lab below to select the right combination of Fault Domains, Availability Domains, and Regions for three operational requirements.

```oca-lab
{
  "id": "ocif-l-1-2b-ha-placement-branch",
  "type": "branch",
  "title": "Design OCI placement for fault tolerance and DR",
  "prompt": "Walk through three availability requirements for the retail platform and select the OCI physical placement strategy that meets each SLA.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "Scenario 1: You run two stateless API VMs inside Tokyo (a single-AD region). How do you ensure a rack power supply failure or host patching reboot does not take both VMs offline at once?",
      "choices": [
        {
          "label": "Place VM-1 in FAULT-DOMAIN-1 and VM-2 in FAULT-DOMAIN-2",
          "next": "q2",
          "verdict": "best",
          "outcome": "Eliminates single-rack and maintenance overlap",
          "explain": "Fault Domains isolate racks, top-of-rack switches, and staggered OCI maintenance windows inside an Availability Domain."
        },
        {
          "label": "Create two separate VCNs in the Tokyo region, one for each VM",
          "next": "q2",
          "verdict": "avoid",
          "outcome": "Does not change physical hardware placement",
          "explain": "A VCN is a virtual network construct; two VMs in different VCNs can still land on the same physical host or rack."
        },
        {
          "label": "Deploy VM-2 in Frankfurt to protect against a Tokyo rack failure",
          "next": "q2",
          "verdict": "avoid",
          "outcome": "Adds massive latency and violates local placement needs",
          "explain": "Cross-continent traffic introduces high latency when Fault Domains inside Tokyo already protect against rack failures."
        }
      ]
    },
    "q2": {
      "prompt": "Scenario 2: A critical European payment cluster in Frankfurt (multi-AD region) must survive a complete datacenter facility power failure with synchronous failover.",
      "choices": [
        {
          "label": "Distribute primary and standby nodes across AD-1 and AD-2 using regional subnets",
          "next": "q3",
          "verdict": "best",
          "outcome": "Full datacenter isolation with metro low latency",
          "explain": "Availability Domains have independent power, cooling, and networking while remaining close enough for synchronous replication."
        },
        {
          "label": "Spread instances across FD-1, FD-2, and FD-3 inside AD-1",
          "next": "q3",
          "verdict": "avoid",
          "outcome": "Single datacenter failure still takes down all three FDs",
          "explain": "All three Fault Domains inside AD-1 share the same datacenter facility."
        },
        {
          "label": "Run synchronous active-active database writes between Frankfurt and Ashburn",
          "next": "q3",
          "verdict": "avoid",
          "outcome": "Transatlantic latency breaks synchronous performance",
          "explain": "Inter-region WAN latency makes synchronous write commits impractical for transactional payment clusters."
        }
      ]
    },
    "q3": {
      "prompt": "Scenario 3: Japanese banking rules require keeping disaster-recovery copies of Tokyo object data at least several hundred kilometers away, yet strictly inside Japan.",
      "choices": [
        {
          "label": "Enable Object Storage Replication from ap-tokyo-1 to ap-osaka-1",
          "verdict": "best",
          "outcome": "In-country geographic DR meeting residency rules",
          "explain": "Replicating from Tokyo to Osaka separates workloads across distinct Japanese regions while keeping 100 percent of data inside Japan."
        },
        {
          "label": "Rely solely on Tokyo Object Storage automatic durability",
          "verdict": "avoid",
          "outcome": "Protects against disk/FD loss, not a Tokyo regional disaster",
          "explain": "Single-region Object Storage durability stays within Tokyo rather than providing multi-region disaster recovery."
        },
        {
          "label": "Replicate Tokyo buckets to ap-seoul-1",
          "verdict": "avoid",
          "outcome": "Violates strict in-country Japan residency policy",
          "explain": "Seoul is outside Japan; when a country has two OCI regions (such as Tokyo and Osaka), pair them for compliant DR."
        }
      ]
    }
  }
}
```

:::predict Your application in Ashburn uses an AD-specific subnet created inside `AD-1`, and you later decide to expand the application pool into `AD-2` for high availability. Can you attach instances in `AD-2` to that AD-specific subnet?
No. An **AD-specific subnet** can host VNICs only inside its assigned Availability Domain (`AD-1`). For multi-AD expansion inside one CIDR block, create **regional subnets** (the OCI default) so instances in `AD-1`, `AD-2`, and `AD-3` share the same subnet directly without needing a second CIDR block.
:::

:::warning Watch regional subnet defaults vs AD-specific legacy patterns
- **Never choose AD-specific subnets unless explicitly required**: Regional subnets simplify high-availability architectures and work identically in both single-AD and multi-AD regions.
- **Avoid assuming cross-region data transfer is free**: While ingress into OCI is free and intra-region traffic across ADs is structured cleanly, cross-region replication incurs outbound data transfer charges and requires explicit DR planning.
- **Test home region vs workload region dependencies**: Keep IAM automation decoupled from runtime traffic so temporary home-region maintenance never interrupts active applications running in remote workload regions.
:::

Combining Fault Domains within an AD, Availability Domains within a multi-AD region, and paired regions within your compliance boundary builds complete fault tolerance across every layer of OCI.
