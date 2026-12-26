---
id: vcfarch-l-1.2
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-1.2]
title: "Differentiate between a Conceptual Model, logical design and physical design"
summary: "Distinguish the purpose, level of detail, and artifact outputs of conceptual, logical, and physical designs in a VMware Cloud Foundation 9.0 architecture."
scenario: "A global manufacturing company asks your architecture team to deliver a single design package for a multi-instance VCF 9.0 private cloud covering factory-floor workloads and corporate IT."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["tag management"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
    title: "VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds"
    checked: 2026-12-18
    expect: ["isolated, policy-driven virtual networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
You are leading the design workshop for a global manufacturer replacing siloed virtualization stacks across three regional plants and one central headquarters. During the first review meeting, the plant operations director holds up a whiteboard sketch showing high-level boxes for "Factory Production," "Corporate ERP," and "Central Operations," while a senior network engineer simultaneously interrupts with a spreadsheet of BGP autonomous system numbers, /24 management subnets, and optical transceiver part numbers.

Trying to debate executive scope and fiber optics in the same spreadsheet guarantees confusion. The executive sponsor loses track of whether the overall architecture meets availability targets, and the implementation team risks building IP plans before workload domain boundaries are approved. Separating the architecture into three progressive layers (the Conceptual Model, the logical design, and the physical design) gives each audience the exact level of abstraction needed to review, approve, and build the VMware Cloud Foundation 9.0 platform accurately.
:::

## What you need to know

### The Conceptual Model establishes executive alignment

The Conceptual Model sits at the highest level of abstraction. Its goal is to translate business requirements, assumptions, constraints, and risks into a clear visual and narrative picture of **what** the solution delivers and how major functional blocks relate. It intentionally omits IP addresses, hostnames, VLAN IDs, hardware SKUs, and detailed protocol timers.

In a VCF 9.0 engagement, the Conceptual Model captures:

- **Major business capabilities and user personas**: application owners, platform operators, security auditors, and automated CI/CD consumers.
- **High-level architectural domains**: for example, a shared management plane spanning multiple instances of VCF grouped under a VCF fleet, distinct production and non-production workload areas, and external integration boundaries such as identity, backup, and SIEM.
- **Guiding constraints and assumptions**: regional data sovereignty rules, existing WAN bandwidth limits, or refresh schedules.
- **Quality attribute targets**: headline expectations for availability, manageability, performance, recoverability, and security (AMPRS).

A CIO, compliance officer, or business unit leader should be able to read the Conceptual Model in ten minutes and verify whether the architect understood their problem.

### The logical design defines relationships and decisions

The logical design converts the Conceptual Model into an implementable blueprint of components, relationships, policies, and resource pools **without** locking every detail to specific rack units or IP allocations. This is where architectural design decisions are formally recorded, justified, and mapped to AMPRS qualities.

In VCF 9.0, a logical design typically specifies:

- **VCF fleet and instance topology**: deciding how many VCF instances exist and how management and workload domains separate failure, compliance, or lifecycle boundaries.
- **Compute and storage architecture**: choosing vSAN ESA or external storage per workload domain, defining cluster sizing rules, availability policies (failures to tolerate), and CPU/memory reservation strategies.
- **Network and security architecture**: designing isolated, policy-driven virtual networks, tenant separation boundaries, ingress/egress routing concepts, and firewall policy tiers.
- **Operations and governance model**: standardizing RBAC roles, monitoring dashboards, lifecycle automation cadence, and tag management schemas for cost reporting and workload ownership.
- **Design decision records**: documenting each choice, the alternatives considered, its justification, and its implications on AMPRS.

The logical design answers **how the system behaves and fits together**. If hardware vendors changed between design approval and procurement, the core logical design would still remain largely intact.

### The physical design provides exact build specifications

The physical design translates every logical component into concrete, vendor-specific, bill-of-materials and configuration values that an engineer can execute during deployment with zero guesswork. Every hostname, subnet, rack elevation, cable label, license key tier, and policy threshold belongs here.

In a VCF 9.0 deployment, physical design deliverables include:

- **Hardware and firmware baseline**: exact server models, CPU core counts, DIMM population, NVMe drive capacities, NIC speeds, BMC firmware versions, and HCL confirmation.
- **Network addressing and routing tables**: exact VLAN IDs, CIDR blocks for management, vMotion, vSAN, and host overlay TEP networks, BGP ASNs, peer IPs, DNS records, and NTP servers.
- **Platform deployment parameters**: FQDN naming conventions, VCF fleet component placement, IP pools, certificate authority templates, and exact tag category/key strings.
- **Storage and backup sizing**: datastore capacities, exact stripe/erasure coding settings, snapshot schedules, and backup repository targets.

A deployment engineer following the physical design should be able to build the environment consistently during a scheduled change window and hand it off to operations with exact as-built documentation.

### Comparing Conceptual Model, logical design, and physical design

| Attribute | Conceptual Model | Logical design | Physical design |
| --- | --- | --- | --- |
| Primary purpose | Align stakeholders on scope, outcomes, and big-picture relationships | Define architecture, component interactions, policies, and design decisions | Provide exact build parameters for deployment and operations |
| Primary audience | Executive sponsors, business owners, compliance leads, architects | Enterprise architects, security engineers, domain leads, peer reviewers | Implementation engineers, network/storage admins, day-two operators |
| Abstraction level | High; technology-agnostic or platform-level blocks only | Medium; technology-aware capabilities and logical relationships | Low; exact product parameters, counts, names, addresses, and SKUs |
| Key contents | Business drivers, personas, high-level domains, R/A/C/R summary | VCF fleet layout, domain boundaries, AMPRS policies, design decisions | Hostnames, VLANs, CIDRs, BGP ASNs, server specs, rack layouts, sizing |
| Sensitivity to hardware change | None | Low | High |
| Typical example statement | "Separate factory operations from corporate IT under centralized governance." | "Deploy separate workload domains with isolated, policy-driven virtual networks." | "Assign management subnet `10.20.10.0/24` on VLAN `110` with gateway `10.20.10.1`." |

## How it works in practice

Think of the three design layers as a progressive gate process inside a real VCF 9.0 project:

1. **Gate 1: Sign off the Conceptual Model.** Present the high-level diagram alongside business requirements, assumptions, constraints, and risks. Obtain formal approval from business sponsors before scheduling deep engineering sessions. This prevents wasting weeks calculating storage erasure coding for a site that leadership later removes from scope.
2. **Gate 2: Author and peer-review the logical design.** Start from the approved Conceptual Model. Group workloads into logical VCF instances and workload domains based on compliance, lifecycle, or availability needs. Document each decision (such as unifying operations across multiple instances of VCF using a VCF fleet, or enforcing tag management standards for chargeback) in a structured decision table. Peer architects validate that every logical decision satisfies AMPRS targets without creating unmitigated risks.
3. **Gate 3: Generate the physical design and deployment workbook.** Bind the approved logical design to real facility constraints: rack power budgets, top-of-rack switch ports, corporate IPAM allocations, DNS zones, and purchased server SKUs. Export the exact configuration sheet used to drive VCF automated deployment workflows.
4. **Maintain strict upward traceability.** When a physical discovery forces a change (for example, a top-of-rack switch lacks 25 GbE ports during rack-and-stack), trace that change upward to the logical design and Conceptual Model to verify whether performance or availability targets are affected before approving the exception.

:::predict A plant director approves a conceptual model showing production sites and a shared service platform. The logical draft says workloads must remain manageable during a WAN interruption, but the physical appendix lists host SKUs, rack positions, and switch ports without defining local operator responsibilities. What should the review board request before approving the physical appendix?
Request an accepted logical design that defines workload and management boundaries, WAN dependencies, and local operating behavior during disconnection. The physical appendix can then show how specific hosts, racks, and network connections implement those decisions. Hardware detail cannot close a missing service-boundary decision.
:::

:::warning Common pitfalls
- **Premature physical detail.** Putting IP subnets, DNS names, or specific rack numbers inside a Conceptual Model distracts executive reviewers and creates churn when IPAM teams assign different ranges later.
- **Skipping the logical layer.** Jumping directly from a whiteboard sketch to a physical deployment spreadsheet leaves no documented rationale explaining *why* a particular domain split, storage policy, or routing model was chosen. Six months later, during an outage or audit, nobody can explain the trade-off.
- **Mixing design layers inside one table.** Combining conceptual phrases like "high availability" with physical strings like `10.10.20.0/24` in the same row hides gaps in logical policies such as failover behavior, quorum rules, or fault-domain boundaries.
- **Treating the physical design as static after day one.** If operators change VLAN allocations, DNS records, or tag management keys during a maintenance window without updating the physical design workbook, the documentation quickly drifts from reality and slows incident response.
:::

In this case, the physical appendix appears precise because it names products and locations. Its precision is misleading. A list of switch ports cannot establish whether a plant operator can see local health, whether the plant can administer its workloads when central services are unreachable, or which services depend on the WAN. Those decisions belong in the logical model, where reviewers can compare the required behavior with the proposed relationships before committing to equipment.

The competing explanation is that the plant only needs extra capacity, so physical redundancy should be enough. The evidence contradicts that shortcut: the requirement is manageability during a WAN interruption, not just compute availability. A redundant host pair can keep virtual machines running and still leave operators unable to manage them if the relevant control or identity dependency is remote. The board should therefore require the logical model to identify local and central responsibilities and the dependencies behind each.

Then the physical design can be tested against a concrete scenario. During the stated interruption, can the plant team inspect the required health information and carry out the approved local actions? Which network paths and platform components support those actions? What central functions become unavailable, and how is the transition back to normal operations handled? The answers should be traceable from logical decisions to physical placements and connections. This review catches an architecture gap while changes remain inexpensive.

:::exam-lens Exam focus
On the 2V0-13.25 exam, `vmware-vcf-arch-1.2` questions frequently present short excerpts from a design document and ask which design layer each item belongs to. Use a fast three-part filter:

- Does the statement describe **business intent, high-level capabilities, stakeholder personas, or broad blocks** with no product implementation detail? Classify it as **Conceptual Model**.
- Does the statement describe **component relationships, domain separation, policy behavior, sizing formulas, or a technology-aware decision** without exact hostnames, IPs, or SKUs? Classify it as **logical design**.
- Does the statement contain **specific hostnames, IP subnets, VLAN IDs, BGP ASNs, rack elevations, drive counts, or exact configuration values**? Classify it as **physical design**.

Pay special attention to questions that ask *which artifact* resolves a specific stakeholder concern. Executive scope alignment belongs to the Conceptual Model; AMPRS policy rationale belongs to the logical design; exact cabling, addressing, and deployment scripts belong to the physical design.
:::

## Summary

- Architecture progresses cleanly through three distinct layers: **Conceptual Model**, **logical design**, and **physical design**.
- The Conceptual Model aligns executives and business stakeholders on scope, outcomes, and high-level domain relationships without technical clutter.
- The logical design translates conceptual intent into VCF fleet layouts, domain boundaries, isolated policy-driven network models, operations governance, and justified design decisions.
- The physical design delivers exact, repeatable build specifications including hardware SKUs, IP addressing, VLANs, FQDNs, and storage parameters so deployment engineers can execute without ambiguity.
