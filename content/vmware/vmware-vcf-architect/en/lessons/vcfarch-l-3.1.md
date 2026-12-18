---
id: vcfarch-l-3.1
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.1]
title: "Gather and analyze business objectives and requirements"
summary: "Run structured stakeholder discovery to separate business objectives, requirements, constraints, and assumptions for a VCF 9.0 private cloud."
scenario: "Three business units submit conflicting demands during a VCF 9.0 kickoff workshop, calling every preference a mandatory requirement and blocking architecture progress."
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

You are facilitating the kickoff discovery workshop for a healthcare network planning a VMware Cloud Foundation (VCF) 9.0 private cloud. Halfway through the session, ticket PRJ-4410 accumulates forty-two conflicting bullet points. The clinical applications VP demands self-service provisioning in under ten minutes. The finance director caps capital spend at an exact dollar figure for the fiscal year. The infrastructure manager insists the project must reuse existing rack PDUs. The compliance lead states, "We assume our external identity provider stays reachable during maintenance windows."

If you dump all forty-two statements straight into the technical design, engineers will argue over hardware before agreeing on what success looks like. Your role is to gather missing stakeholder inputs, classify every statement accurately as a business objective, requirement, constraint, or assumption, and analyze conflicts before any conceptual model is drawn.

## What you need to know

Successful VCF 9.0 architecture begins with business discovery, not cluster sizing. A clear discovery record turns subjective wishes into testable engineering inputs that survive budget reviews and audits.

### The four discovery classification buckets

Every statement captured during stakeholder interviews must be sorted into one exact category. Misclassifying a constraint as a requirement, or an assumption as a fact, introduces hidden risk into the design.

| Category | Definition | How to Test It | Example from a VCF 9.0 Workshop |
| --- | --- | --- | --- |
| Business Objective | High-level measurable outcome tied to organization strategy | Does it describe business value rather than technology? | Reduce application environment delivery time from 14 days to under 1 hour using private cloud automation |
| Requirement | Specific, verifiable condition the solution must satisfy | Can you prove pass or fail in a validation test? | Provisioned workloads must carry mandatory environment and cost-center tags through tag management |
| Constraint | Non-negotiable limit imposed on the architect | Does violating this break a contract, law, or budget? | Total phase-one hardware spend cannot exceed the approved fiscal-year capital budget |
| Assumption | Condition treated as true for planning until confirmed | What happens to the design if this turns out false? | Existing datacenter cooling capacity supports higher server density in Row B |

### Functional versus non-functional requirements

Requirements split into two distinct types. **Functional requirements** describe what the platform must do, such as providing self-service VM catalogs through VCF 9.0 automation or enforcing tag management rules at provisioning time. **Non-functional requirements** describe how well the platform must operate. Architects organize non-functional requirements using the AMPS framework:

- **Availability**: Target uptime percentages and tolerance for planned or unplanned outages.
- **Manageability**: Patching windows, automation goals, monitoring visibility, and tag management consistency.
- **Performance**: Latency ceilings, throughput targets, and concurrent provisioning rates.
- **Recoverability**: Recovery time objectives (RTO), recovery point objectives (RPO), and site-failover needs.
- **Security**: Access control, encryption, segmentation, and regulatory compliance mandates.

### Running effective stakeholder discovery

Interviewing only infrastructure administrators produces a design that solves yesterday's tickets while missing executive goals. Structure discovery sessions across four stakeholder groups:

1. **Executive sponsors**: Confirm budget boundaries, strategic private cloud goals, timelines, and acceptable risk levels.
2. **Application owners**: Gather growth forecasts, latency sensitivity, peak batch schedules, and self-service automation expectations.
3. **Security and compliance teams**: Capture data residency rules, audit evidence expectations, retention periods, and encryption standards.
4. **Operations staff**: Identify staffing skills, on-call escalation workflows, maintenance window limits, and existing tag management or CMDB processes.

### Documenting out-of-scope items and change control

Just as important as recording what the VCF 9.0 private cloud will deliver is recording what it will not deliver in the current phase. Explicitly listing out-of-scope items, such as legacy mainframe migrations or third-party backup appliance replacements, stops scope creep during build sprints. Pair that list with a simple requirement change-control rule: any new request raised after sign-off must be evaluated for budget, schedule, and design impact before entering the register.

### Analyzing conflicts and turning wishes into measurable facts

Vague phrases such as "high availability," "fast provisioning," or "enterprise security" cannot be designed against. During analysis, convert every qualitative adjective into a number. Ask "How many minutes of downtime can billing tolerate during a rack outage?" or "How many simultaneous catalog deployments must automation support on Monday mornings?"

When objectives conflict, for example demanding maximum uptime while enforcing a strict capital cap, escalate the tradeoff to executive sponsors immediately. Document the agreed priority order in the requirements register so the design team has clear authority when making later architecture decisions.

## How it works in practice

Use a repeatable five-step workflow to complete discovery for ticket PRJ-4410.

1. **Capture raw statements verbatim with attribution.** Record who made each statement, their role, and the workshop date. Keeping the original wording prevents misunderstandings when stakeholders review the finalized register.
2. **Classify each item into objective, requirement, constraint, or assumption.** Move the fiscal-year spending cap to Constraints, the PDU reuse limit to Constraints, the ten-minute self-service target to Requirements linked to the private cloud automation objective, and the identity provider uptime note to Assumptions.
3. **Flag unverified assumptions for immediate validation.** Every assumption is a potential project blocker. Assign an owner and due date to inspect Row B cooling logs and verify identity provider maintenance behavior. Once confirmed, promote the statement to a fact or constraint; if disproven, update affected requirements immediately.
4. **Map requirements to AMPS and planning prerequisites.** Check VCF 9.0 readiness items such as tag management standards early during discovery. Asking "Who owns cost-center tags?" during kickoff prevents automation rework during deployment.
5. **Conduct a formal sign-off walkthrough.** Present the cleaned, numbered requirements register back to sponsors. Ask each stakeholder to confirm that high-priority goals are represented accurately and that out-of-scope items are explicitly noted.

## Common pitfalls

- **Letting technology lead discovery**: Opening a workshop by proposing cluster counts or specific storage products anchors stakeholders on hardware before business objectives are understood.
- **Accepting unquantified adjectives**: Recording "needs good performance" guarantees arguments during validation testing when engineers and application owners define "good" differently.
- **Confusing preferences with constraints**: An administrator preferring a familiar tool is not a legal or contractual constraint. Challenge preferences diplomatically so viable VCF 9.0 capabilities are evaluated fairly.
- **Leaving assumptions unvalidated**: Unchecked assumptions about network capacity, rack power, or DNS architecture routinely cause emergency change-window cancellations during build week.
- **Skipping operations and compliance stakeholders**: Designing purely for application speed creates platforms that operations cannot patch and auditors refuse to certify.

## Exam focus

Exam items under `vmware-vcf-arch-3.1` test your ability to classify stakeholder statements accurately and convert vague business wishes into structured architectural inputs.

- Practice distinguishing **requirements** (must satisfy), **constraints** (limits you cannot change), **assumptions** (believed true until verified), and **risks** (potential negative impacts).
- Know the difference between **functional** requirements (specific actions or services, such as self-service automation or tag management workflows) and **non-functional** requirements (AMPS quality attributes).
- Watch for scenarios where a stakeholder demands two conflicting outcomes, such as zero downtime with zero additional budget. The right answer clarifies priorities with executive sponsors and records the tradeoff rather than silently guessing.
- Notice how VCF 9.0 private cloud capabilities, including automation and planning prerequisites like tag management, appear inside business discovery scenarios as measurable operational goals rather than low-level installation steps.

## Summary

Gathering and analyzing business objectives turns noisy stakeholder input into a disciplined engineering foundation for VMware Cloud Foundation 9.0. By classifying every statement as an objective, requirement, constraint, or assumption, quantifying vague goals with AMPS attributes, validating assumptions early, and confirming priorities across executive, application, security, and operations teams, architects prevent costly rework in every downstream design phase.
