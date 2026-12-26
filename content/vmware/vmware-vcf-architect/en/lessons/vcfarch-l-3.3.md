---
id: vcfarch-l-3.3
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.3]
title: "Create VMware Cloud Foundation (VCF) logical designs"
summary: "Translate business requirements and architectural decisions into a vendor-neutral, implementation-ready VCF logical design covering fleets, instances, domains, networking, storage, and operations."
scenario: "An enterprise architecture review board approves your conceptual design for a regulated financial platform and asks for a complete VCF logical design before procurement orders hardware."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["full compatibility with existing vsphere vds vlan-based networking architectures", "isolated, policy-driven virtual networks"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/10/28/application-versus-infrastructure-level-high-availability-with-vsan-in-vmware-cloud-foundation/
    title: "Application Versus Infrastructure-Level High Availability with vSAN in VMware Cloud Foundation"
    checked: 2026-12-18
    expect: ["fault domain"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
You are the lead architect for a global financial services firm. Last week, the architecture review board signed off on the conceptual design for a modernized private cloud platform. That conceptual document captured business goals, regulatory boundaries, recovery objectives, and key stakeholders. Now a new ticket arrives from the program sponsor: deliver the VMware Cloud Foundation (VCF) logical design by Friday so the network, storage, and security teams can validate dependencies before hardware procurement begins.

Your logical design must define how components relate to one another without locking the design to specific server models, switch port numbers, or NVMe drive SKUs. You must decide whether the organization operates a single VCF fleet or several fleets, how many VCF instances belong in each fleet, how management and workload domains are segmented, which networking model supports each tenant tier, and how storage policies map to failure domains. Every choice needs a clear rationale tied to the conceptual requirements and documented risks or assumptions.
:::

## What you need to know

### Purpose and scope of a VCF logical design

In the VCF design methodology, the logical design bridges the conceptual design and the physical design. The conceptual design answers what the business needs. The logical design answers how the platform architecture fulfills those needs using functional components, relationships, dependencies, and design decisions. The physical design later maps those logical components to exact host specifications, rack placements, VLAN IDs, IP subnets, and cabling diagrams.

A strong logical design stays independent of vendor-specific hardware quantities or rack unit coordinates. Instead, it establishes boundaries and contracts. For example, a logical design states that production workloads run in a dedicated workload domain separated from non-production workloads, and that each cluster relies on policy-based storage with rack-level fault domain awareness. It leaves the exact server SKU and rack number to the physical design phase.

Every logical design decision should follow a structured record: decision ID, decision statement, justification, implications, and impacted design qualities (availability, manageability, performance, recoverability, security). This traceability ensures that when a stakeholder asks why two separate workload domains are required instead of one shared domain, you can point directly to a documented compliance or blast-radius requirement.

### VCF fleets, instances, and domain architecture

In VMware Cloud Foundation 9.0, a VCF fleet is a new VCF 9.0 term representing a unified management and operations construct. Multiple instances of VCF can be deployed within a single fleet to support geographic distribution, scale limits, or organizational boundaries, while sharing common operational services and centralized visibility through VCF Operations.

When designing the logical hierarchy, you organize the platform across four primary layers:

1. **VCF Fleet**: Groups one or more VCF instances under a single operational model for lifecycle governance, licensing visibility, monitoring, and identity federation.
2. **VCF Instance**: Represents an independent VCF deployment with its own management domain and zero or more VI workload domains. Separate instances are typically justified by distinct regions, strict regulatory isolation, or independent lifecycle maintenance windows.
3. **Workload Domain**: Separates the management plane from tenant workloads, and separates tenant workloads from each other by security posture, compliance scope, or hardware profile.
4. **Cluster**: Serves as the unit of compute, storage, and failure domain containment inside a workload domain. Clusters group hosts with consistent network connectivity and storage policy capabilities.

Deciding between one shared workload domain and multiple dedicated workload domains requires balancing isolation against operational overhead. Dedicated domains isolate fault boundaries and permit independent upgrade schedules, which helps during strict change windows. However, each domain adds management objects, capacity planning overhead, and licensing or monitoring considerations.

### Logical design layer comparison

| Logical layer | Primary responsibility | Typical reason to create another unit | Key artifacts produced |
| :--- | :--- | :--- | :--- |
| VCF Fleet | Unified operations, governance, and shared visibility across deployments | Distinct corporate entities, hard sovereignty laws, or fully independent IT teams | Fleet boundary diagram, shared services map, identity federation model |
| VCF Instance | Core VCF lifecycle boundary with a dedicated management domain | Geographic site separation, latency limits, or independent maintenance windows | Instance topology, management domain placement, cross-instance routing model |
| Workload Domain | Workload isolation for compliance, blast radius, or resource profiles | PCI or regulated scope, separate dev/test vs prod, dedicated GPU or storage tiers | Domain matrix, RBAC scope map, upgrade ring assignment |
| Cluster | Compute and storage resource pool with consistent availability policies | Different host profiles, fault domain boundaries, or licensing boundaries | Cluster role definitions, admission control model, fault domain layout |
| Virtual Network | Policy-driven traffic isolation and connectivity for workloads | Tenant segmentation, application tiers, micro-segmentation, or legacy VLAN parity | Logical network zones, transit routing diagram, security policy matrix |

### Logical networking architecture

A VCF 9.0 logical networking design must account for both traditional VLAN-backed networks and modern virtual networking. VCF 9.0 provides full compatibility with existing vSphere VDS VLAN-based networking architectures, which allows organizations to onboard brownfield environments or meet strict legacy firewalling requirements without immediate re-architecting. At the same time, VCF 9.0 supports isolated, policy-driven virtual networks that let application teams consume private overlays, NAT, load balancing, and distributed security rules through self-service workflows.

In your logical design, classify every network traffic type before drawing connectivity diagrams. Common logical traffic classes include:

- Management traffic for hypervisors, SDDC components, and operations tooling
- vMotion traffic for live workload migration within and across clusters
- Storage traffic for vSAN or external IP storage replication and rebuilds
- Host overlay or tunnel traffic when virtual networks are used
- External uplink and transit traffic connecting virtual private clouds to core routers and firewalls
- Workload VM traffic segmented by security zone, environment, or tenant

Clearly document where routing and security enforcement occur. For example, state whether north-south egress terminates on an edge cluster serving multiple workload domains or on a dedicated firewall zone. Document how VLAN-backed port groups and virtual networks coexist when legacy appliances must communicate with modernized application tiers.

### Storage and availability modeling

At the logical level, storage design defines data protection policies, capacity growth rules, and failure domain boundaries rather than drive part numbers. Define storage classes mapped to workload requirements: for example, mission-critical databases, general-purpose virtual machines, and development sandboxes. Map each class to failure-to-tolerate rules, fault domain expectations, and recovery objectives.

Consider the relationship between application-level high availability and infrastructure-level high availability. With vSAN fault domains, infrastructure protects against host or rack failures by placing data replicas across separate failure boundaries. Some distributed applications, such as replicated databases or clustered message brokers, already maintain their own data copies across nodes. In your logical design, note where anti-affinity rules and fault domain placement complement application replication, and avoid unnecessary double protection where it wastes capacity without improving recovery.

### Operations, security, and manageability contracts

A logical design is incomplete without operational contracts. Specify how identity providers integrate with the VCF fleet, how role-based access control maps to organizational teams, and how logs, metrics, and alerts flow into VCF Operations and external SIEM platforms. Document backup and restore relationships as logical data flows showing source clusters, protection targets, and retention tiers. Record every assumption, such as "customer core network supports jumbo frames across storage VLANs," and every constraint, such as "production management components cannot share a cluster with tenant workloads."

## How it works in practice

When translating conceptual goals into a VCF logical design during a real project, follow a repeatable workshop sequence:

1. **Extract requirements, constraints, assumptions, and risks**: Open the approved conceptual design and build a traceability matrix. Assign each statement an ID so downstream logical decisions can reference it.
2. **Define the VCF fleet and instance topology**: Sketch how many VCF fleets and instances are needed based on regions, legal boundaries, and operational ownership. Verify that regional latency and administrative teams align with the chosen boundary.
3. **Design the domain and cluster layout**: Place management components in the management domain and group tenant workloads into workload domains by compliance scope, lifecycle cadence, and workload profile. Define logical cluster roles, such as general compute, edge networking, and database clusters.
4. **Build logical network and security zones**: Separate management, storage, vMotion, overlay, and workload traffic. Decide which tiers use existing vSphere VDS VLAN-based networking and which tiers consume isolated, policy-driven virtual networks.
5. **Define logical storage and availability policies**: Map workload tiers to vSAN fault domain rules and protection levels. Align anti-affinity and infrastructure availability with application-level redundancy.
6. **Layer operations, identity, and lifecycle flows**: Add logical diagrams showing VCF Operations data collection, identity federation paths, backup flows, and upgrade rings (for example, test domain first, then regional production domains).
7. **Review and validate against design qualities**: Walk through failure scenarios with stakeholders. Ask what happens if a core link drops, a rack loses power, or a management node fails during a change window. Record any open risks before handing the document to the physical design phase.

:::predict A regulated payments group needs separate maintenance windows and workload isolation from corporate services, but both groups share the same regional operations staff and identity provider; what logical boundary best fits, and why does the evidence not yet justify a separate VCF Fleet?
Create a separate workload domain or equivalent logical workload boundary for the payments group, with its own maintenance cadence and isolation controls, while keeping shared regional operations and identity relationships explicit. The evidence supports a distinct workload and lifecycle boundary. It does not establish a need for a separately governed fleet: the same regional team and identity provider remain shared, and no independent fleet ownership or operational governance requirement is stated. Record the fleet question as an assumption to revisit if regulatory or operational ownership changes.
:::

:::warning Common pitfalls
- **Mixing physical hardware details into the logical design**: Specifying exact server models, switch port assignments, or rack unit numbers too early forces constant rework when procurement substitutes equivalent hardware. Keep the logical design functional and reusable.
- **Creating unnecessary workload domains**: Splitting every department into its own workload domain fragments capacity, multiplies lifecycle tasks, and complicates IP planning. Create a separate domain only when compliance, fault isolation, hardware profile, or maintenance cadence justifies it.
- **Ignoring brownfield networking constraints**: Assuming every workload can move immediately to overlay networking overlooks legacy appliances and security team policies that depend on VDS VLAN-based networking. Document coexistence paths clearly.
- **Skipping decision traceability**: Writing a diagram without explaining why you chose one VCF instance over two makes future audits painful. Every significant architectural choice needs a documented decision record with justification and implications.
- **Overlooking shared services and dependencies**: Forgetting to map DNS, NTP, certificate authority, identity federation, and backup dependencies leaves gaps that surface as outages during deployment or patching.
- **Treating application HA as a replacement for infrastructure planning**: Even replicated applications depend on proper fault domain placement so two application replicas do not accidentally land in the same rack.
:::

:::exam-lens Exam focus
For objective `vmware-vcf-arch-3.3`, focus on distinguishing conceptual, logical, and physical design artifacts and selecting the right logical construct for a stated requirement. Expect scenario questions that test:

- When to deploy a single VCF fleet with multiple VCF instances versus separate fleets.
- How to segment workloads across management domains, workload domains, and clusters based on compliance, lifecycle, or blast-radius constraints.
- How to document logical design decisions with clear justification, implications, risks, and assumptions tied to availability, manageability, performance, recoverability, and security.
- When to use existing vSphere VDS VLAN-based networking versus isolated, policy-driven virtual networks within a logical design.
- How fault domains interact with infrastructure-level and application-level high availability requirements.
:::

## Summary

A VCF logical design translates conceptual business goals into a vendor-neutral functional architecture that guides physical implementation. In VCF 9.0, it defines the hierarchy across fleets, instances, workload domains, and clusters, establishes networking models that support both VLAN-based VDS architectures and isolated policy-driven virtual networks, and aligns storage policies and fault domains with workload availability needs. By pairing clear diagrams with traceable design decisions, documented assumptions, and operational contracts, you hand the physical design and engineering teams a blueprint that withstands review boards, audits, and real-world outages.
