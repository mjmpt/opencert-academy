---
id: vcfarch-l-1.3
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-1.3]
title: "Differentiate between requirements, assumptions, constraints and risks"
summary: "Classify project statements accurately as requirements, assumptions, constraints, or risks to expose hidden dependencies before a VMware Cloud Foundation 9.0 design is finalized."
scenario: "During a mid-project design review for a VCF 9.0 refresh, a missing dual-site fiber contract forces a sudden redesign because nobody flagged network readiness as an assumption."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["tag management"]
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

## Scenario

Two weeks before the scheduled rack-and-stack window for a VCF 9.0 deployment, your project team discovers that the secondary data center lacks redundant dark fiber paths required for stretched storage replication. The design team thought dark fiber was already provisioned; the facilities team never received a work order. On the same call, finance reminds everyone that the approved hardware budget is capped and cannot expand to cover additional WAN appliances, while security mandates that audit logs remain inside the country.

Every one of those statements shapes your architecture, yet they play completely different roles. Misclassifying an unverified expectation as a confirmed fact creates blind spots that erupt during implementation. Distinguishing **requirements**, **assumptions**, **constraints**, and **risks** (often tracked together as the RACR log) keeps your VCF 9.0 design transparent, defensible, and resilient to surprises.

## What you need to know

### The four pillars of architectural intake

Each category answers a distinct question during VCF 9.0 planning:

1. **Requirement**: What must the solution deliver or achieve? Requirements are mandatory objectives tied to business outcomes or technical capabilities. A design fails acceptance if it does not satisfy them. Example: "Workloads must remain available during a single rack failure using configured fault domain boundaries."
2. **Assumption**: What are we accepting as true for planning purposes without current proof? Assumptions bridge information gaps so design work can move forward, but they **must** be validated before deployment. Every unvalidated assumption carries a hidden risk. Example: "Sufficient rack power, cooling, and 25 GbE switch ports are already available in the primary data hall."
3. **Constraint**: What hard boundary limits our design choices? Constraints are non-negotiable restrictions imposed by budget, schedule, regulation, existing contracts, physical space, or corporate policy. Unlike requirements (which describe what the system must do), constraints restrict *how* you are allowed to build it. Example: "The project must reuse existing core aggregation switches until the Q4 lease expires."
4. **Risk**: What uncertain event could negatively affect the project, schedule, cost, or runtime platform if it occurs? Risks are probabilistic statements with a likelihood and an impact. They often describe what happens when an assumption turns out to be false or when a tight constraint leaves zero margin. Example: "If the dark fiber circuit delivery slips past the cutover date, stretched cluster availability cannot be enabled at launch."

### Comparing requirements, assumptions, constraints, and risks

| Category | Core question | Certainty | Example in a VCF 9.0 project | Required follow-up action |
| --- | --- | --- | --- | --- |
| Requirement | What must the solution do or achieve? | Mandatory target | "Support automated tag management across all workload domains for quarterly chargeback." | Trace to design decisions and verify in acceptance testing. |
| Assumption | What are we treating as true without proof? | Unverified | "Existing Active Directory and DNS servers have capacity for VCF fleet authentication." | Assign an owner and due date to confirm or disprove before build. |
| Constraint | What limits or dictates how we design? | Fixed boundary | "All production data must reside inside Germany due to statutory residency rules." | Respect in every domain, storage, and backup design choice. |
| Risk | What could go wrong and hurt the outcome? | Uncertain event | "Reusing older switches without sufficient port buffers may cause vSAN latency spikes." | Rate likelihood/impact and document a mitigation strategy. |

### How the four categories interact

Requirements, assumptions, constraints, and risks do not exist in silos. A single constraint often triggers a risk, and a single unvalidated assumption can turn into an active incident if left unchecked:

- **Assumption to Risk**: Suppose you assume the operations team already has experience managing policy-driven virtual networks and VCF lifecycle workflows. That assumption introduces a risk: if staff lack training, misconfigurations during a change window may cause outages. Validating skills early allows you to add training or runbook tasks before go-live.
- **Constraint to Design Decision to Risk**: A hard budget cap (constraint) prevents buying a fourth server rack for dedicated fault domain isolation. You decide to consolidate workloads onto three racks (design decision). That decision creates a higher blast radius if an entire rack loses power (risk), which must then be accepted by leadership or mitigated through application-level high availability.
- **Constraint versus Requirement**: Candidates often confuse these two because both sound mandatory. Use this quick test: a **requirement** describes a *desired capability or outcome* (for example, "encrypt data at rest"), whereas a **constraint** restricts your *freedom of choice* (for example, "must use the existing corporate hardware security module vendor"). When an executive says "use only Dell servers under our master purchase agreement," that is a procurement constraint, not a technical requirement.

### Positive versus negative phrasing

Watch how phrasing changes classification. "The solution must provide fault domain resilience across three racks" is a **requirement**. "We believe the three racks are powered by independent PDUs" is an **assumption**. "Only three racks are allocated in the colocation cage" is a **constraint**. "Losing two racks simultaneously during utility maintenance would exceed cluster fault tolerance" is a **risk**. Practicing this translation on real stakeholder statements builds sharp judgment for both client workshops and exam scenarios.

## How it works in practice

Maintain a living **RACR register** (Requirements, Assumptions, Constraints, Risks) from day one of discovery through production handover:

1. **Log every statement immediately with an ID prefix.** Use `REQ-xx`, `ASM-xx`, `CON-xx`, and `RSK-xx`. Never leave notes buried in email threads or chat messages where peer reviewers cannot inspect them.
2. **Assign a validation date to every assumption.** An assumption without a deadline stays unverified until cutover weekend. Mark assumptions with clear states: *Open*, *Validated (True)*, or *Disproved (Converted to Constraint or Risk)*.
3. **Link risks to their trigger.** For each `RSK-xx`, reference the parent `CON-xx`, `ASM-xx`, or design decision that created it. This helps leadership understand *why* a mitigation option costs money or time.
4. **Review the register at every design gate.** Before moving from Conceptual Model to logical design, and again before physical design sign-off, walk through every open assumption and high-impact risk. If an assumption fails validation (for example, the facility confirms only two independent power feeds exist instead of three), immediately update the fault domain design and document the revised risk posture.
5. **Convert settled items cleanly.** Once an assumption is proven true, keep it in the log marked *Validated* with evidence (such as a facilities sign-off ticket number). Once proven false, retire the assumption and open either a new constraint (if unchangeable) or a remediation task and risk entry.

During VCF 9.0 planning, this discipline avoids common late-stage surprises such as missing DNS reverse lookup entries, undersized top-of-rack switch uplinks, unapproved tag management taxonomies, or mismatched fault domain expectations between application and infrastructure teams.

## Common pitfalls

- **Treating assumptions as facts.** Phrases like "we expect the network team will open firewall ports in time" sound harmless in a slide deck, yet unverified expectations cause the majority of deployment schedule slips.
- **Confusing vendor-locked constraints with requirements.** Recording "Must use existing five-year-old backup software" as a business requirement hides the real constraint: an active license contract that cannot be broken before renewal.
- **Listing vague risks without cause or consequence.** Writing "Risk: downtime" provides zero guidance to reviewers. Effective risk statements use a cause-event-impact format: "Because existing core switches have single power supplies (cause), a PSU failure during maintenance (event) may isolate workload domain management traffic (impact)."
- **Failing to re-classify after discovery.** When an assumption about dark fiber bandwidth proves false, leaving it in the assumptions table instead of moving it to risks and updating the design destroys auditability.

## Exam focus

Objective `vmware-vcf-arch-1.3` on the 2V0-13.25 exam tests whether you can read a short stakeholder statement and classify it correctly without second-guessing:

- Look for **mandatory outcomes or capabilities** ("must achieve," "must support," "must deliver") to identify **requirements**.
- Look for **unproven planning premises** ("assumed," "expected to be ready," "believed to have sufficient capacity") to identify **assumptions**.
- Look for **fixed boundaries limiting design freedom** ("budget capped at," "deadline of Q3," "must reuse existing switches," "data must stay inside country X," "must use approved vendor list") to identify **constraints**.
- Look for **uncertain future negative events** ("could fail," "may exceed," "if X slips, Y occurs") to identify **risks**.

When a question asks which item *must be validated before implementation*, choose the **assumption**. When it asks which item *requires a mitigation plan*, choose the **risk**.

## Summary

- **Requirements** define what the solution must deliver; **assumptions** record unverified facts accepted temporarily for planning; **constraints** impose fixed limits on design options; **risks** capture uncertain events that could negatively impact outcomes.
- Unvalidated assumptions frequently convert into risks or new constraints during discovery and build phases.
- Keeping all four categories separated in a structured RACR register with owners, validation dates, and linked triggers protects VCF 9.0 deployments from late-stage redesigns.
- Applying strict phrasing checks makes classification fast and reliable during both real architecture reviews and 2V0-13.25 exam scenarios.
