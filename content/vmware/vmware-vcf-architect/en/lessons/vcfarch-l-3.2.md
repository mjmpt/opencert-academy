---
id: vcfarch-l-3.2
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.2]
title: "Given a set of business objectives, create a conceptual model"
summary: "Translate gathered business objectives into a vendor-neutral conceptual model that aligns stakeholders before logical and physical VCF 9.0 design begins."
scenario: "Executives cannot understand a 40-page logical topology filled with VLANs and cluster specs, stalling approval for a new VCF 9.0 private cloud initiative."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/whats-new-in-vmware-cloud-foundation-9-0/
    title: "What's New in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["what's new in vmware cloud foundation 9.0", "private cloud", "automation"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/announcing-availability-of-vsan-9-0/
    title: "Modernize Storage with VMware vSAN in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["external storage options with vmfs and nfs datastore types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
After two weeks of discovery workshops, your team prepares a forty-page infrastructure proposal for a retail company expanding its private cloud. The deck jumps straight into IP addressing schemes, ESXi cluster counts, port channels, and storage protocol tables. At the executive steering committee meeting for initiative PRJ-5520, the CFO and COO stop the presentation after slide four. They do not care about MTU settings or host NIC counts yet. They want a single clear view showing how the platform supports online checkout availability, seasonal traffic bursts, multi-region operations, and automated developer self-service.

Your task is to step back and build a conceptual model from the approved business objectives. Only after business leaders agree on that high-level model should your team move into detailed logical and physical VMware Cloud Foundation (VCF) 9.0 design.
:::

## What you need to know

The conceptual design is the first architectural model created after discovery. It translates business objectives, requirements, constraints, and assumptions into a high-level blueprint that both executives and technical leads can understand without reading low-level hardware specifications.

### Conceptual versus logical versus physical models

Keeping the three design layers cleanly separated prevents scope creep and executive confusion.

| Design Layer | Primary Question Answered | What Belongs Here | What Stays Out |
| --- | --- | --- | --- |
| Conceptual Model | What business outcomes and high-level capabilities must exist? | Objectives, requirements, constraints, assumptions, high-level domains, capability blocks | IP addresses, VLAN IDs, specific host SKUs, exact port numbers |
| Logical Design | How do components interact to deliver those capabilities? | VCF Fleet relationships, workload domain roles, automation policies, storage types such as vSAN or external VMFS/NFS | Cable maps, rack elevations, serial numbers, exact IP allocations |
| Physical Design | How is it built on real hardware and networks? | Hostnames, BIOS versions, subnet masks, datastore names, switch ports | High-level executive vision statements |

### Core building blocks of a VCF 9.0 conceptual model

A conceptual model presents a clear, stakeholder-friendly structure built from five core blocks:

1. **Business context and objectives**: Concise statements of what the organization wants to achieve, such as faster application delivery through private cloud automation or unified operations across regional sites.
2. **Requirements, constraints, and assumptions summary**: A clean reference table separating non-negotiable limits from testable goals and open assumptions.
3. **High-level capability groups**: Broad functional zones showing what the platform provides without prematurely naming low-level SKUs. Typical zones include Self-Service Automation, Multi-Instance Fleet Operations, Compute and Workload Hosting, Storage Services, Security and Governance, and Data Protection.
4. **Relationship and boundary diagram**: A visual map showing how users, developers, operations teams, and business systems interact with the platform, including major fault-domain or regional boundaries.
5. **High-level mapping to AMPS qualities**: Clear links showing which capability groups satisfy Availability, Manageability, Performance, Recoverability, and Security goals.

### Reflecting VCF 9.0 capabilities at the conceptual level

Even though a conceptual model avoids low-level product tuning, it still reflects strategic architectural choices driven by business goals:

- **Private cloud automation**: When business objectives demand rapid developer onboarding and reduced ticket queues, depict an explicit self-service consumption layer that abstracts infrastructure from application teams.
- **Fleet-level operational scope**: In VCF 9.0, a VCF Fleet is a new VCF 9.0 term for grouping operational governance across environments where multiple instances of VCF can be deployed. Conceptually, represent regional or regulatory separation as distinct operating domains governed by one unified operations layer.
- **Flexible storage consumption**: Do not lock storage into one rigid vendor protocol on a conceptual slide. Show policy-driven storage services that can support hyperconverged workloads alongside existing enterprise storage tiers (which later map logically to vSAN 9.0 or external storage options with VMFS and NFS datastore types).

## How it works in practice

Use a structured five-step process to turn discovery outputs into an executive-ready conceptual model for PRJ-5520.

1. **Anchor the top of the model on approved business objectives.** Place the three or four measurable outcomes across the top of the diagram: keep online checkout available during peak sales, deliver developer environments in minutes through automation, and manage regional datacenters through one operations team.
2. **Group requirements into abstract service domains.** Avoid drawing twenty separate boxes for individual appliances. Combine related needs into readable domains: Consumption and Automation, Unified Operations, Workload Execution, Storage and Data Services, Network Connectivity, and Security and Compliance.
3. **Draw clear boundaries for risk, compliance, and scale.** Show a visible boundary line separating regulated payment workloads from general corporate systems, and show geographic regions clearly. When stakeholders see those boundaries visually, later decisions about deploying multiple instances of VCF inside a VCF Fleet make immediate sense.
4. **Overlay constraints and assumptions explicitly.** Annotate the diagram margin with key limits such as budget ceilings, datacenter power envelopes, and legacy storage contracts that must remain active. This stops reviewers from proposing unrealistic designs during the meeting.
5. **Validate alignment before advancing to logical design.** Walk executives through each objective and trace a path straight down to the capability domain that delivers it. Once the steering committee signs off on the conceptual model, freeze it as the baseline input for logical and physical engineering.

When you return to the steering committee with this single-page conceptual model and summary table, executives approve the architecture direction in twenty minutes. Engineers then have unambiguous scope to design the logical VCF Fleet, automation blueprints, and storage mappings.

:::predict The steering group for PRJ-5520 approves a 15-minute recovery target for checkout and a requirement to keep payment systems separate from corporate workloads, while the facilities team has not confirmed rack power capacity; which content belongs in the conceptual model now, and why should exact host counts wait?
Record the recovery target and payment versus corporate boundary as approved business requirements, then show high-level recovery and isolation capabilities that trace to them. Record rack power capacity as an open assumption or constraint pending facilities confirmation. Exact host counts belong in later design work because the capacity evidence is not confirmed and the conceptual model must align stakeholders around outcomes and boundaries before selecting implementation quantities.
:::

```oca-lab
{
  "id": "vcfarch-32-conceptual-boundaries",
  "type": "branch",
  "title": "Shape the PRJ-5520 conceptual model",
  "start": "outcomes",
  "nodes": {
    "outcomes": {
      "prompt": "PRJ-5520 has an approved 15-minute checkout recovery target and a payment versus corporate separation requirement. Facilities has not confirmed rack power capacity. What should appear in the conceptual model?",
      "choices": [
        {
          "label": "Show recovery and isolation capability blocks, trace each to the approved requirement, and mark rack power as unconfirmed",
          "next": "review",
          "outcome": "Stakeholders can review the business commitments and see the unresolved facility input.",
          "verdict": "best",
          "explain": "This preserves approved evidence, makes the security boundary visible, and labels the capacity question without inventing a value."
        },
        {
          "label": "Estimate host counts from the recovery target and draw those counts as an approved commitment",
          "outcome": "An unvalidated implementation estimate is presented as a business decision.",
          "verdict": "avoid",
          "explain": "A recovery objective alone does not establish workload demand, host sizing, or facility capacity. The prompt explicitly says rack power remains unconfirmed."
        }
      ]
    },
    "review": {
      "prompt": "The COO asks why the conceptual diagram does not contain VLAN IDs, while facilities still has no rack power estimate. What is the sound response?",
      "choices": [
        {
          "label": "Explain that the model captures outcomes and boundaries; track VLAN planning and rack capacity as downstream design inputs",
          "outcome": "The approval stays focused while open implementation dependencies remain visible for follow-up.",
          "verdict": "best",
          "explain": "The conceptual layer answers what the platform must achieve. VLAN allocation and rack capacity require later engineering evidence and belong in the tracked design work."
        },
        {
          "label": "Add placeholder VLAN IDs so the executive diagram looks implementation-ready",
          "outcome": "The model now implies network decisions that have not been made and distracts from the approved outcome.",
          "verdict": "avoid",
          "explain": "VLAN values are logical or physical design detail. Invented placeholders create false precision and do not resolve the missing facility evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Leaking physical details into the conceptual model**: Adding IP subnets, vCenter Server FQDNs, RAID levels, or server model numbers overwhelms business stakeholders and traps architects in premature implementation debates.
- **Drawing an inventory diagram instead of a conceptual model**: A conceptual model explains capabilities, boundaries, and relationships tied to business outcomes, not a list of software licenses the company owns.
- **Omitting constraints and assumptions**: Presenting a clean picture without showing budget, compliance, or facility limits creates false expectations that the final build will disappoint.
- **Breaking traceability to objectives**: If a capability box on the conceptual diagram cannot be traced back to at least one business objective or requirement, it represents gold-plating and should be removed.
- **Skipping stakeholder sign-off**: Moving straight into logical design before executives endorse the conceptual model causes painful late-stage redesigns when priorities change.
:::

:::exam-lens Exam focus
Questions covering `vmware-vcf-arch-3.2` evaluate whether you can translate a short business scenario into the correct level of architectural abstraction.

- If an answer choice includes VLAN IDs, IP addresses, specific ESXi host counts, or exact hardware SKUs, eliminate it immediately when the prompt asks for a **conceptual** model.
- Look for choices that link high-level **business objectives** directly to abstract capability blocks, constraints, assumptions, and fault-domain boundaries.
- Remember how conceptual models bridge into VCF 9.0 logical design: unified operations and multi-site boundaries map forward to a VCF Fleet with multiple instances of VCF; self-service speed goals map to private cloud automation; existing enterprise storage preservation maps to external storage options with VMFS and NFS datastore types alongside vSAN.
- Prioritize clarity for both technical and non-technical stakeholders. A good conceptual model answers *what* the architecture must achieve and *why*, leaving *how* and *with which exact values* to later layers.
:::

## Summary

A conceptual model bridges business strategy and technical VMware Cloud Foundation 9.0 engineering. By stripping away IP addresses and hardware specs, it lets executives and architects align on objectives, requirements, constraints, assumptions, service capabilities, and high-level boundaries. Establishing and signing off on this clean baseline keeps downstream logical design decisions, including VCF Fleet topology, automation layers, and storage models, firmly anchored to measurable business value.
