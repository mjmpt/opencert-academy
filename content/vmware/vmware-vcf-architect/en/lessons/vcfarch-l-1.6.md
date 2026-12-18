---
id: vcfarch-l-1.6
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-1.6]
title: "Document design decisions"
summary: "Record VMware Cloud Foundation 9.0 design decisions with clear justification, implications, alternatives, and traceability to requirements."
scenario: "A change review board rejects a VCF 9.0 workload domain proposal because the design document lists cluster counts and storage choices without explaining why alternatives were discarded."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["tag management"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/whats-new-in-vmware-cloud-foundation-9-0/
    title: "What's New in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["what's new in vmware cloud foundation 9.0", "private cloud", "automation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

You are the lead architect on a VMware Cloud Foundation (VCF) 9.0 private cloud refresh for a regional bank. Two days before the scheduled change window for the management domain build, the Architecture Review Board places a hold on ticket CAB-4821. The reviewers agree with the target hardware bill of materials, yet they reject the design specification. It states that the environment will deploy two VCF instances joined into a single VCF Fleet, use centralized tag management for workload classification, and expose automation catalogs to two business units. It does not explain why a single VCF instance was rejected, what operational tradeoffs a VCF Fleet introduces, or which business requirement forced separate lifecycle boundaries.

Your job before the next review gate is to rewrite the design decisions into an auditable decision register. Operations teams, security auditors, and future architects must be able to read every choice months later during an outage or upgrade and understand the exact reasoning behind it.

## What you need to know

A VMware Cloud Foundation design document succeeds or fails on the quality of its recorded decisions. Lists of IP addresses, host counts, and license keys tell engineers what to build, not why the platform is structured that way. When requirements shift or hardware fails, teams without documented decisions tend to reverse intentional safeguards by accident.

### Core elements of a design decision record

Every material decision in a VCF 9.0 design should carry a unique identifier and a concise, testable statement. Behind that statement, record four supporting parts:

1. **Justification**: The specific business requirement, constraint, or assumption that drove the choice. Link directly to requirement IDs such as `REQ-AVL-01` or `CON-REG-02`.
2. **Assumptions**: Conditions assumed true when the decision was made. Examples include rack power availability, fiber link diversity, or vendor firmware compatibility.
3. **Implications**: Both positive outcomes and negative tradeoffs. A decision that lists only benefits is incomplete and invites pushback from reviewers.
4. **Alternatives considered**: At least one realistic option that was evaluated and rejected, along with the concrete reason it lost.

### Traceability across design layers

In a VCF 9.0 architecture, decisions flow from abstract business goals down to physical settings. Keeping traceability intact prevents drift between executive expectations and deployment tickets.

| Design Artifact | Primary Audience | Level of Detail | Example VCF 9.0 Entry |
| --- | --- | --- | --- |
| Decision Register | Review board, auditors, future architects | Choice, ID, justification, implications, rejected options | `DEC-OPS-03`: Deploy two VCF instances inside one VCF Fleet to isolate production and non-production fault domains |
| Logical Design | Platform engineers, security leads | Components, relationships, policies, no IP addresses | Centralized tag management taxonomy linking workload tiers to VCF Automation placement policies |
| Physical Design | Build engineers, network and storage admins | Exact hostnames, VLANs, MTU, storage policies | Dedicated ESXi host clusters, exact vCenter Server sizing, and confirmed port allocations |
| Runbook / Build Sheet | Change executors, operations center | Ordered execution steps, rollback criteria | Pre-deployment validation checklist and post-build VCF Operations onboarding steps |

### Documenting VCF 9.0 platform decisions clearly

VCF 9.0 introduces terminology and architectural options that must be documented explicitly so operations teams do not rely on habits from older releases.

- **VCF Fleet and multi-instance scope**: In VCF 9.0, a VCF Fleet is a new VCF 9.0 term representing a unified management grouping where multiple instances of VCF can be deployed and operated together. If your design uses two instances in one fleet, document the exact boundary rationale: regulatory separation, upgrade window isolation, or geographic distance.
- **Private cloud automation boundaries**: Modern private cloud designs use automation to deliver self-service catalogs, infrastructure blueprints, and quotas. Document which teams can request workloads, how chargeback or showback policies map to business units, and why manual ticket fulfillment was rejected.
- **Tag management and metadata governance**: VMware planning guidance highlights tag management as a foundational planning item for successful VCF 9.0 deployments. Record the exact tag categories, cardinality rules, and ownership matrix before deployment begins. An undocumented tagging scheme breaks reporting, backup targeting, and policy-driven automation within months.

### Handling constraints and design risks

Not every choice is made freely. Sometimes a design is forced by an existing fiber contract, a compliance mandate, or a fixed datacenter cooling envelope. Separate genuine decisions from imposed constraints. Constraints belong in a constraints table and are referenced as justification inside the affected decision records. When a decision creates residual risk, such as reduced redundancy during a host maintenance outage or higher initial memory overhead for management components, log that risk with an owner and mitigation plan.

## How it works in practice

When building a VCF 9.0 decision register during a live project, follow a disciplined four-step sequence.

1. **Assign stable identifiers before workshops end.** Use predictable prefixes grouped by domain: `DEC-CMP` for compute, `DEC-NET` for networking, `DEC-STO` for storage, `DEC-OPS` for operations, and `DEC-SEC` for security. Never renumber an ID after a review cycle. Mark superseded choices as `Replaced by DEC-OPS-09` so audit history stays intact.
2. **Write the decision as a falsifiable engineering statement.** Avoid vague wording like "The platform will be resilient and scalable." Write "The VCF Fleet will consist of two VCF instances managed under shared VCF Operations to isolate major upgrade windows between regulated production and development workloads."
3. **Quantify implications in operational terms.** Translate architecture choices into staff actions. If you select dual VCF instances, state clearly that operations teams gain independent instance maintenance windows, while accepting additional management component footprint and inter-instance certificate lifecycle tasks.
4. **Attach verification criteria to each decision.** Name the exact check that proves the decision was implemented correctly after the change window. For a tag management decision, verification means confirming every required category exists with the specified cardinality and test VMs inherit expected policies.

During the CAB-4821 rework, you convert the rejected prose into twelve structured records. Each record links directly to a requirement ID, names at least one discarded alternative, and pairs the operational benefit with its maintenance cost. When the board reconvenes, reviewers can evaluate each tradeoff individually instead of holding up the entire deployment.

## Common pitfalls

- **Listing only benefits**: Omitting negative implications makes a design look sales-driven rather than engineered. Reviewers immediately ask what maintenance burden, failure domain risk, or license cost was hidden.
- **Mixing logical choices with physical parameters**: Hardcoding IP subnets or VLAN IDs inside high-level decision records causes constant document churn whenever network teams adjust allocations. Keep exact values in the physical design and reference them by label.
- **Treating rejected options as straw men**: Writing "Single instance rejected because it is bad" fails audit scrutiny. State the real tradeoff, such as shared upgrade blast radius or cross-region latency limits.
- **Leaving decisions unlinked to requirements**: An isolated technical preference without a requirement ID is vulnerable to budget cuts. When management asks why extra hosts were purchased, the traceability link answers the question immediately.
- **Failing to update decisions after change-window deviations**: If an outage or hardware delay forces engineers to deploy with an alternate configuration, leaving the original decision record unchanged creates dangerous inaccuracy during future troubleshooting.

## Exam focus

Exam items for objective `vmware-vcf-arch-1.6` test whether you can identify well-formed design decisions versus incomplete statements, assumptions, or constraints.

- Expect scenario questions showing a snippet of a design document and asking which missing component weakens the decision record, usually implications, justification, or rejected alternatives.
- Be ready to distinguish a **constraint** (a non-negotiable limit imposed on the architect) from a **decision** (a choice made by the architect to satisfy requirements within constraints).
- Watch for traceability prompts where a decision must map back to an AMPS quality attribute: Availability, Manageability, Performance, Recoverability, or Security.
- Remember that VCF 9.0 terminology matters. When documenting multi-instance operations, use accurate terms such as VCF Fleet rather than informal labels, and record why multiple instances of VCF are deployed.
- Prioritize operational clarity. If two answers look technically valid, favor the option that records explicit justification, measurable implications, and a documented alternative.

## Summary

Documenting design decisions turns a VMware Cloud Foundation 9.0 blueprint into an auditable engineering contract. Every decision record needs a stable ID, clear statement, requirement-backed justification, explicit assumptions, balanced positive and negative implications, and rejected alternatives. Linking decisions to traceability layers, including VCF Fleet scope, automation boundaries, and tag management standards, protects the platform during upgrades, audits, and incident response.
