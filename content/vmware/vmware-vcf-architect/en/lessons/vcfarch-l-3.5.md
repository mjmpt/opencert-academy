---
id: vcfarch-l-3.5
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.5]
title: "Design for Availability"
summary: "Architect resilient VCF environments by balancing infrastructure-level redundancy, vSAN fault domains, application-level high availability, and multi-instance fleet topologies."
scenario: "After a top-of-rack switch outage disrupted a clustered payment service for 14 minutes, leadership asks you to redesign VCF availability boundaries across racks, clusters, and instances to meet strict uptime SLAs."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
    title: "Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation"
    checked: 2026-12-18
    expect: ["fault domain"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/19/network-traffic-separation-in-vsan-storage-clusters-for-vcf-9-0/
    title: "Network Traffic Separation in vSAN Storage Clusters for VCF 9.0"
    checked: 2026-12-18
    expect: ["the network traffic separation feature is only available", "it is not available when a vsan hci deployment option has been selected"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
Last Tuesday at 02:15, a failed firmware reload on a top-of-rack switch triggered a 14-minute outage for a critical payment processing cluster. Although every host had redundant power supplies and the application ran as a three-node cluster, post-incident review revealed that two of the three application nodes resided on hosts in the same rack, and the vSAN storage policy did not enforce rack-level fault domain separation.

Now a priority ticket lands on your desk from the VP of Infrastructure. Before the next quarterly audit, redesign the VCF availability architecture so that single host failures, rack power events, switch reloads, and regional site disruptions are handled deterministically without violating cost targets or over-engineering storage capacity.
:::

## What you need to know

### Understanding availability requirements and failure modes

Designing for availability starts with quantifying uptime targets, tolerable downtime per year, and specific failure modes. An uptime target of 99.9% allows roughly 8.76 hours of downtime per year, while 99.99% permits only about 52.6 minutes. Rather than throwing redundant hardware at every component, match each requirement to the exact failure domain it must survive:

- **Component failure**: Single NIC port, PCIe card, power supply, boot device, or NVMe drive failure.
- **Host failure**: Motherboard failure, kernel panic, or planned host maintenance window.
- **Rack failure**: Top-of-rack switch outage, PDU branch trip, or rack cooling loss.
- **Cluster or domain failure**: Misconfigured cluster policy, storage pool exhaustion, or failed upgrade within a workload domain.
- **Site or instance failure**: Complete data center power loss, fiber cut, or regional disaster.

Every availability design decision must also document recovery expectations. High availability (HA) keeps services running or restarts them quickly after unexpected failures. Recoverability (backup and disaster recovery) restores data and services after catastrophic loss, corruption, or ransomware.

### Application-level versus infrastructure-level high availability

A core architectural decision in VCF with vSAN is deciding how much protection belongs at the infrastructure layer versus the application layer. Both layers serve different purposes and carry distinct capacity and complexity tradeoffs.

With **infrastructure-level high availability**, the virtualization and storage platform keeps virtual machines running and data accessible across hardware failures. vSphere HA restarts crashed VMs on surviving hosts. vSAN uses storage policies and fault domain placement to store mirrored or erasure-coded components on separate hosts or racks. Infrastructure-level HA protects legacy and single-instance applications that have no native clustering capability.

With **application-level high availability**, modern distributed applications (such as NoSQL clusters, Kubernetes worker pools, or database Always On groups) maintain their own replicas and perform health checks and failover across independent nodes. However, application-level redundancy only works if the underlying platform separates those application nodes into different failure boundaries. If two replicas of a database run on the same physical host or in the same rack, a single fault domain failure takes out both replicas simultaneously.

| Availability approach | Primary mechanism | Best workload fit | Fault domain implication | Capacity tradeoff |
| :--- | :--- | :--- | :--- | :--- |
| Infrastructure-level HA | vSphere HA restarts, vSAN RAID-1/5/6, host anti-affinity | Monolithic apps, single-VM databases, legacy appliances | vSAN fault domains protect data replicas across racks or hosts | Higher storage overhead when combined with app replication |
| Application-level HA | Native app clustering, load balancing, cross-node replication | Cloud-native microservices, distributed databases, K8s | VM-to-host and rack anti-affinity rules must isolate app nodes | Lower storage policy overhead if app tolerates node loss |
| Hybrid approach | App clustering plus infrastructure fault domains and tuned FTT | Mission-critical enterprise platforms with strict SLAs | Strict separation of compute replicas and storage replicas | Balanced cost with predictable recovery behavior |

### vSAN fault domains and storage protection

A vSAN fault domain groups one or more ESXi hosts that share a common failure point, such as a server rack connected to a single top-of-rack switch or power circuit. When you configure a storage policy with Failures to Tolerate (FTT) equal to 1 and rack-level fault domains defined, vSAN places data components and witness components across separate fault domains so the entire loss of one rack does not cause data unavailability.

To tolerate one fault domain failure with RAID-1 mirroring, you need at least three fault domains (two for data replicas and one for the witness). For higher efficiency with RAID-5 erasure coding, you need more fault domains (for example, four fault domains for a 3+1 scheme) so that every component lands in a distinct rack. If your facility only has two server racks, rack-level fault domains cannot protect a standard three-domain policy without a witness in a third location, such as a stretched cluster deployment.

For disaggregated vSAN environments, keep traffic resilience in mind as well. In VCF 9.0, the network traffic separation feature is only available for dedicated vSAN storage clusters, and it is not available when a vSAN HCI deployment option has been selected. On dedicated storage clusters, isolating client storage traffic from backend resync traffic prevents a heavy rebuild after a rack outage from starving live workload I/O.

### Availability across VCF fleets, instances, and management plane

Availability is not only about tenant VMs; the VCF management plane must stay reachable during incidents so administrators can diagnose and recover systems. In VCF 9.0, a VCF fleet is a new VCF 9.0 term for grouping operational governance across deployments, and multiple instances of VCF can be deployed within a fleet.

Separating workloads across multiple VCF instances limits blast radius. A regional outage, certificate mistake, or failed lifecycle window in one VCF instance does not bring down another instance in a different region or availability zone. Within a single instance, dedicating a resilient management domain keeps SDDC Manager, vCenter Server, NSX Manager, and VCF Operations separated from noisy tenant workloads.

Control-plane components rely on their own availability designs:

- **vCenter Server**: Protected by vSphere HA restarts (and admission control reservations) so it comes back automatically if a management host fails.
- **NSX Manager cluster**: Deployed as a three-node cluster distributed across separate hosts and fault domains using anti-affinity rules.
- **Edge cluster**: Deployed with at least two edge nodes placed on separate hosts and racks with redundant BGP uplinks to independent upstream routers.
- **Cluster admission control**: Reserve sufficient CPU and memory capacity so surviving hosts can restart every critical VM after a host failure without resource exhaustion.

## How it works in practice

When building an availability design for a VCF platform, follow this sequence:

1. **Map SLAs to failure modes**: For each application tier, document whether it must survive component, host, rack, cluster, or entire site failures, along with target RTO and RPO values.
2. **Inventory workload redundancy models**: Classify workloads into monolithic (needing infrastructure-level HA) and distributed (using application-level HA). Check with application owners before lowering infrastructure FTT settings.
3. **Define physical-to-logical fault domains**: Verify rack power feeds and top-of-rack switch boundaries. Create vSAN fault domains that match real physical failure boundaries rather than arbitrary host naming schemes.
4. **Apply anti-affinity and admission control**: Configure DRS anti-affinity rules to spread control-plane appliances (such as NSX Managers and Edge nodes) and clustered application VMs across different hosts and fault domains. Reserve HA failover capacity based on the largest expected failure event.
5. **Eliminate single points of failure in networking**: Deploy dual NICs on separate PCIe slots connected to independent top-of-rack switches. On dedicated vSAN storage clusters, evaluate vSAN network traffic separation to protect live client I/O during rebuild storms.
6. **Plan multi-instance blast radius containment**: For multi-region or strict uptime requirements, deploy multiple VCF instances inside a VCF fleet so management and lifecycle failures stay contained to one instance.
7. **Validate with failure testing**: Schedule controlled game-day tests during a change window. Disconnect one uplink, place a host in maintenance mode, or simulate a rack switch reload to confirm that workloads meet RTO targets and alerts trigger properly in VCF Operations.

:::predict The payment service has three nodes, but two share rack R2. The R2 top-of-rack switch is down, and the storage policy places all replicas within the same vSAN fault domain. Which single design correction addresses both observed placement gaps?
Answer: Map vSAN fault domains to the physical racks and enforce application-node anti-affinity across those same rack boundaries. That aligns storage replica placement and application compute placement with the switch failure evidence.
:::

```oca-lab
{
  "id": "vcfarch-35-rack-placement-review",
  "type": "branch",
  "title": "Review the payment cluster rack failure",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The switch outage isolated rack R2. Two payment nodes were on R2, and storage replicas were not constrained by rack. What should the design review validate first?",
      "choices": [
        {
          "label": "Add a third payment node in the existing cluster and leave placement unconstrained",
          "verdict": "avoid",
          "outcome": "The node count rises while the shared rack exposure remains unresolved.",
          "explain": "A third node can still land in R2, so the switch failure may remove multiple members. The evidence calls for placement boundaries, not only a larger count."
        },
        {
          "label": "Check host and rack mappings, then align vSAN fault domains and application anti-affinity to the rack boundary",
          "verdict": "best",
          "outcome": "The design now tests the actual shared failure boundary before proposing capacity changes.",
          "explain": "The incident links both symptoms to rack R2. Host redundancy alone cannot establish rack separation. Confirm physical mappings, then validate replica and application placement against them.",
          "next": "policy"
        }
      ]
    },
    "policy": {
      "prompt": "Inventory confirms four racks, but the current vSAN policy is defined only at host level. Which acceptance test best proves the correction?",
      "choices": [
        {
          "label": "Measure average cluster latency during a normal weekday and close the change",
          "verdict": "avoid",
          "outcome": "Normal operation gives no evidence about the failed rack boundary.",
          "explain": "Latency can be healthy while replicas and application nodes remain concentrated. The acceptance evidence must test a rack loss and verify surviving service and storage policy compliance."
        },
        {
          "label": "Simulate loss of one mapped rack in a controlled validation and verify service quorum, replica availability, and recovery capacity",
          "verdict": "best",
          "outcome": "The test checks the failure domain, application behavior, and remaining cluster headroom together.",
          "explain": "A rack-level validation directly covers the switch and power event from the ticket. Record surviving placement and capacity so the design also demonstrates it can rebuild protection."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Creating fault domains that do not match physical power or switching**: Grouping hosts into Fault Domain A and Fault Domain B logically while plugging both racks into the same upstream switch leaves a single point of failure hidden in plain sight.
- **Double-protecting without measuring capacity**: Combining aggressive application-level replication with high infrastructure FTT mirroring multiplies raw storage consumption unnecessarily without improving recovery if anti-affinity is missing.
- **Omitting HA admission control**: Leaving admission control disabled allows a cluster to run overcommitted until a host fails, at which point surviving hosts lack RAM or CPU to restart critical VMs.
- **Forgetting the management plane during outages**: Focusing exclusively on tenant VMs while placing two NSX Manager nodes or two Edge transport nodes on the same physical host causes control-plane loss during a simple host failure.
- **Treating backups as high availability**: Backups protect against corruption and catastrophic loss, but restore times rarely meet five-minute uptime SLAs required for tier-1 transaction systems.
- **Assuming vSAN network traffic separation works on HCI clusters**: Relying on VCF 9.0 traffic separation during rebuild design for a standard HCI cluster fails because the feature is restricted to dedicated storage clusters.
:::

:::exam-lens Exam focus
For objective `vmware-vcf-arch-3.5`, focus on matching availability mechanisms to exact failure modes and SLA requirements. Expect scenario questions on:

- Choosing between application-level HA, infrastructure-level HA, or a hybrid approach with vSAN fault domains.
- Calculating the minimum number of fault domains required for a given vSAN storage policy and rack failure tolerance.
- Ensuring anti-affinity placement and admission control for both management appliances (NSX Managers, Edge nodes, vCenter) and tenant application clusters.
- Leveraging VCF 9.0 fleets and multiple VCF instances to contain blast radius across sites and lifecycle windows.
- Recognizing that vSAN network traffic separation is only available for dedicated storage clusters and not HCI deployments.
:::

## Summary

Designing for availability in VCF means eliminating single points of failure systematically at the component, host, rack, cluster, and instance levels. Align infrastructure-level HA and vSAN fault domains with physical power and switch boundaries, coordinate with application-level redundancy to avoid blind spots or wasteful double protection, and enforce admission control and anti-affinity for both management and workload planes. With multiple VCF instances governed under a VCF fleet and validated through real failover tests, your design delivers predictable uptime when hardware fails.
