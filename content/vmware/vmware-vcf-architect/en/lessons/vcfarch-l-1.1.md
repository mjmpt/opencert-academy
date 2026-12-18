---
id: vcfarch-l-1.1
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-1.1]
title: "Differentiate between business and technical requirements"
summary: "Separate stakeholder business outcomes from measurable technical capabilities so a VMware Cloud Foundation 9.0 design traces every platform decision to organizational value."
scenario: "A regional insurer opens a private cloud RFP to replace aging three-tier clusters and consolidate two branch data centers into a single VCF 9.0 platform."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/whats-new-in-vmware-cloud-foundation-9-0/
    title: "What's New in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["what's new in vmware cloud foundation 9.0", "private cloud", "automation"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["tag management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Scenario

Your architecture team receives a change intake packet from a regional insurer preparing to retire six legacy virtualization clusters across two aging facilities. During the kickoff call, the CFO states that the new platform must reduce capital refresh cycles by 20 percent over five years and pass quarterly insurance regulator audits without exception findings. In the same meeting, the infrastructure manager insists that every workload cluster run 25 GbE dual-homed uplinks, use vSAN ESA with deduplication enabled, and deploy automated tag management across all workload domains.

If you record all five statements in one flat list labeled "Requirements," downstream design reviews stall quickly. Finance teams reject hardware bills because nobody tied 25 GbE switches to an audit or cost outcome. Meanwhile, engineers treat vendor product choices as immutable mandates even when a simpler VCF 9.0 topology would satisfy the actual business goal. Your job as a VCF Architect is to separate business requirements from technical requirements, link the two cleanly, and verify every technical choice against a measurable organizational outcome.

## What you need to know

### Business requirements define the outcome

A business requirement states **what** the organization must achieve and **why** the project exists. It is written in business language, avoids naming specific hypervisor versions or storage protocols, and reflects priorities from executive sponsors, legal counsel, finance leaders, or line-of-business owners. Typical examples include lowering total cost of ownership, entering a new regional market within six months, meeting a regulatory retention mandate, or keeping customer-facing billing services available during a defined operating window.

In a VCF 9.0 private cloud initiative, business requirements often cluster around four themes:

- **Financial efficiency**: predictable capacity growth, reduced licensing sprawl, or lower power and cooling overhead per workload.
- **Compliance and governance**: auditability, data residency inside a country or region, and documented change approvals.
- **Agility and time to value**: faster provisioning of developer and application environments through self-service automation rather than multi-week ticket queues.
- **Business continuity**: maximum tolerable downtime and maximum tolerable data loss for revenue-generating applications, expressed in business impact rather than storage replication settings.

A well-formed business requirement survives technology replacement. If the organization swapped its virtualization vendor tomorrow, the requirement to deliver a new policy-quoting environment in under two hours would remain valid.

### Technical requirements define the system capability

A technical requirement translates one or more business requirements into **how** the IT platform must behave to deliver those outcomes. It uses measurable engineering terms: latency ceilings, throughput targets, encryption standards, network isolation boundaries, identity integration protocols, API compatibility, or operational automation thresholds. Notice the difference between a technical requirement and a premature product specification. Saying "east-west traffic between production and test environments must be isolated by policy with centralized logging" is a technical requirement. Saying "deploy VLAN 402 on switch pair B" is a physical design choice.

Within VMware Cloud Foundation 9.0 planning, technical requirements typically address:

- **Compute, storage, and memory profiles**: sustained IOPS, latency bounds, CPU overcommit limits, and memory reservation guarantees for tier-one workloads.
- **Network and security controls**: isolated virtual networks, micro-segmentation boundaries, TLS versions, role-based access control, and certificate lifecycle automation.
- **Operations and lifecycle management**: centralized fleet visibility, automated patch orchestration, consistent configuration drift detection, and structured tag management for chargeback and reporting.
- **Integration points**: compatibility with existing LDAP or SAML identity providers, SIEM log collectors, backup targets, and CI/CD automation pipelines.

Every technical requirement should trace upward to at least one business requirement. If a technical statement cannot answer "which business requirement does this support?", it may be a legacy habit, a vendor preference, or unapproved scope creep.

### Comparing business and technical requirements

| Dimension | Business requirement | Technical requirement |
| --- | --- | --- |
| Primary question | Why is the organization doing this, and what outcome is needed? | What measurable capability must the platform provide to meet that outcome? |
| Typical owner | Executive sponsor, CFO, legal, compliance, product owner | Enterprise architect, infrastructure lead, security engineer, operations team |
| Language and framing | Revenue, risk, cost, SLA, audit posture, delivery speed | Throughput, latency, protocol, isolation, encryption, RPO, RTO, API support |
| Technology independence | Independent of specific vendors, models, or protocols | Tied to architecture capabilities, standards, and integration behavior |
| Example statement | "Reduce new environment delivery time from 15 business days to under 4 hours." | "Expose an automated self-service catalog API integrated with corporate SSO and approval workflows." |
| Verification method | KPI review, audit result, financial report, stakeholder sign-off | Load test, failover test, security scan, acceptance criteria checklist |

### Functional versus non-functional alignment

Both business and technical requirements can be further grouped into functional and non-functional statements. A functional requirement describes a specific action or service the platform must perform, such as onboarding a tenant workload domain or generating monthly chargeback exports using tag metadata. A non-functional requirement specifies quality attributes such as availability, manageability, performance, recoverability, and security (AMPRS). Keeping business versus technical separate from functional versus non-functional prevents double-counting and ensures your traceability matrix remains easy to read during a design defense.

## How it works in practice

Use a structured five-step traceability workflow during discovery workshops and design review boards:

1. **Interview stakeholders by role.** Hold separate sessions with business sponsors and technical operators. Business sponsors rarely speak in IOPS or MTU values, and operations staff often state existing workaround habits as if they were business mandates.
2. **Capture raw statements verbatim with an owner.** Assign every statement a unique ID (such as `BR-01` for business and `TR-01` for technical), record the requester's role, and write down the exact phrasing before rewriting it for clarity.
3. **Classify and normalize each statement.** Rewrite vague wishes into testable statements. If an executive says "we need zero downtime," ask what business loss occurs after five minutes or one hour of outage. If an engineer says "we must use dual 100 GbE switches," ask what peak replication bandwidth and failover requirement drives that figure.
4. **Build a bidirectional traceability matrix.** Map each `BR-xx` to one or more `TR-xx` entries, and verify that no `TR-xx` hangs orphaned without a parent business requirement. During VCF 9.0 planning, this matrix directly anchors design decisions such as automation workflows, workload domain separation, and tag management schemas.
5. **Confirm acceptance criteria before logical design.** Ask business sponsors to sign off on the `BR-xx` list and confirm priority order. When trade-offs appear later in the project, priority order tells you whether cost reduction outranks peak throughput or vice versa.

For our regional insurer, the normalized mapping looks like this:

- `BR-01`: Pass quarterly insurance audits with zero critical findings on workload segregation and access control. Maps to `TR-01` (isolate production, staging, and test workloads using policy-driven virtual networks with immutable audit logs) and `TR-02` (enforce role-based access control integrated with corporate SSO).
- `BR-02`: Provision compliant developer sandboxes in under four hours instead of three weeks. Maps to `TR-03` (deliver private cloud self-service automation with standardized blueprints and automated tag management for cost allocation and lifecycle expiration).
- `BR-03`: Reduce five-year platform capital and operational spend by 20 percent across consolidated sites. Maps to `TR-04` (consolidate legacy clusters onto a unified VCF fleet with shared operations tooling and standardized hardware profiles).

## Common pitfalls

- **Disguising vendor features as business requirements.** Writing "The business requires vSAN Express Storage Architecture" confuses a solution choice with a business outcome. The real business requirement is predictable transaction latency or lower storage cost per gigabyte.
- **Accepting unmeasurable adjectives.** Words such as "fast," "modern," "scalable," or "secure" cannot be tested during validation. Replace them with concrete metrics, percentages, time windows, or named compliance standards.
- **Omitting requirement owners.** Without an accountable sponsor, conflicting statements from two departments remain unresolved until deployment week, causing expensive rework during a change window.
- **Ignoring the business cost of gold-plating.** Engineers sometimes carry forward strict technical requirements from a previous high-frequency trading or defense project into a standard corporate workload domain. Orphaned technical requirements inflate bill-of-materials costs without adding measurable business value.
- **Skipping reverse traceability.** Checking only that every business requirement has a technical response misses unnecessary technical mandates. Always verify in both directions.

## Exam focus

On the 2V0-13.25 exam, scenario questions for `vmware-vcf-arch-1.1` routinely mix stakeholder quotes and ask you to classify a single statement as a business requirement, a technical requirement, or a specific design choice. Watch for these clues:

- Statements citing **revenue, regulatory penalties, audit passage, merger timelines, budget reductions, or customer SLA promises** are business requirements.
- Statements citing **bandwidth, latency, encryption protocols, directory integration, automated tagging, uptime percentages translated to cluster design, or API endpoints** are technical requirements.
- Statements naming **specific VLAN IDs, IP subnets, switch SKUs, or exact disk group layouts** go beyond requirements into physical design choices unless framed as an unchangeable constraint.
- Expect multi-step reasoning where you identify which technical requirement satisfies a stated business goal without violating cost or timeline priorities. Always select the answer that maintains strict traceability between business outcomes and platform capabilities.

## Summary

- Business requirements capture the **why** and the desired organizational outcome in vendor-neutral language owned by business stakeholders.
- Technical requirements capture the **how** as measurable platform capabilities, standards, and integrations owned by engineering and architecture teams.
- A bidirectional traceability matrix (`BR-xx` to `TR-xx`) links every technical choice to a business driver, prevents orphaned scope, and anchors downstream Conceptual, logical, and physical designs in VCF 9.0.
- Replacing vague adjectives with concrete numbers and clear owners turns workshop notes into testable acceptance criteria for validation.
