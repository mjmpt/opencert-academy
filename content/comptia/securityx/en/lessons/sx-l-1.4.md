---
id: sx-l-1.4
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-1.4]
lang: en
title: "Use threat models to set defensive priorities"
summary: "Review system purpose, data flows, trust boundaries, and business impact to choose proportionate controls before and after a design change."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/glossary/term/threat_modeling
    title: "NIST CSRC glossary, threat modeling"
    checked: 2026-12-19
    expect: ["threat modeling"]
  - url: https://www.nist.gov/cyberframework
    title: "NIST Cybersecurity Framework"
    checked: 2026-12-19
    expect: ["Cybersecurity Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional payroll provider plans to let customers upload employee data through a new portal. The design includes a cloud storage service, a vendor support team, and an export to a payroll processor. The change board asks security to identify what must be protected and which safeguards belong in the release plan. The security architect uses a threat model to structure defensive decisions without running tests against a live service.
:::

## What you need to know

### A threat model is a risk record about a system

Threat modeling gives a team a repeatable way to consider how a system could be harmed and what protections should reduce that risk. It starts with the system's purpose, users, assets, data, dependencies, and boundaries. It records significant concerns and the control decisions made in response. It is an architecture and risk activity, not permission to probe systems or attempt to exploit weaknesses.

Keep the model tied to a decision. A change to a data flow, identity provider, storage location, supplier, or public interface can alter exposure. Reviewing the model before a release can make owners resolve unclear requirements while the design is still changeable. Revisit it after significant changes, incidents, new obligations, or material provider changes. A diagram that no longer describes the service can mislead reviewers.

### Describe trust boundaries and important information

Start with a simple system context: which people or services interact with the product, what business task it performs, and which systems exchange information. A data flow diagram can show the main components and flows. Mark boundaries where responsibility or trust changes, such as a customer browser entering the provider's cloud, an internal service calling a third-party API, or support staff accessing a production environment.

Classify information according to its business and privacy impact. Payroll identifiers, salary data, authentication records, and service telemetry may need different handling. Record where each class is stored, processed, transmitted, backed up, and deleted. Include suppliers and shared services that can reach the data. A data owner can confirm allowed uses and retention, while technical owners identify system dependencies and control points.

Do not treat every box in a diagram as equally important. Focus on the assets whose loss, disclosure, alteration, or unavailability would affect business goals or people. Record the assumptions about user populations, service availability, integrations, and data residency. When an assumption is uncertain, make it an open decision with a named owner and due date.

### Use structured prompts without writing attack instructions

Frameworks provide prompts that help a team avoid looking at only one kind of harm. STRIDE groups review questions around impersonation, unauthorized changes, disputes about actions, information disclosure, service disruption, and excessive permissions. The team can use those categories to ask whether the design needs stronger identity proof, protected change records, audit evidence, data controls, resilience, or privilege limits. The categories are labels for review, not instructions for carrying out an attack.

Other models focus on different needs. A business abuse case can describe an unacceptable outcome in plain terms, such as a payroll export going to an unapproved recipient. Privacy prompts can focus on unnecessary collection, unclear purpose, excessive retention, or lack of user control. An organization-wide model can consider critical services, suppliers, and recovery dependencies. Choose a method that fits the decision. Adding several frameworks without a reason makes the record harder to use.

Threat actor characteristics can help size defensive assumptions at a high level. A team may consider whether a service is exposed to opportunistic activity, a targeted business dispute, a supplier issue, or an insider mistake. The purpose is to decide what level of assurance and monitoring to fund. Do not write operational details about how an actor would gain access, bypass a control, or execute a technique. Those details are outside this course's defensive scope and are not needed to assign control owners.

### Convert concerns into accountable control choices

For each concern, state the affected asset or boundary, the possible business impact, existing safeguards, and what remains uncertain. Then choose a response: reduce the risk with controls, change or remove a feature, share a defined obligation with a provider, or accept a bounded residual risk through an authorized decision. Record why the choice fits the service and who owns the remaining work.

Controls should be specific enough to test. “Protect payroll data” is too broad. A useful requirement names a data owner, an access approval process, a permitted transfer path, monitoring responsibility, retention, and a recovery expectation. The design might require service identities instead of shared human accounts, separate production and test data, encryption managed under a defined key process, and an alert when an approved data flow stops reporting. The chosen controls must fit the actual architecture and obligations.

Prioritize by impact and context. A low likelihood does not remove a high consequence from consideration, especially when sensitive information or essential operations are involved. At the same time, a model should not label every theoretical concern as critical. Use the organization's assessment criteria, record assumptions, and send high residual risk to the person with authority to accept it. Link a control to evidence so later reviews can check whether it was implemented and operated.

### Keep the model current and useful

The model should be small enough for owners to maintain. Include version, service boundary, participants, date, decisions, open items, and links to architecture or change records. Assign someone to update it when the system changes. A review cadence helps, but event-based updates are also needed because a new supplier or integration can change the risk before the next calendar review.

Validation means confirming that the model reflects the real design and that agreed controls have an owner and evidence. It does not mean running an offensive test. Ask service owners to confirm data paths, cloud responsibilities, and support roles. Ask privacy, legal, and operations staff to check their requirements. Verify that the release record links to completed approvals and control implementation evidence.

## How it works in practice

The payroll architect gathers a product owner, cloud administrator, privacy lead, and support manager for a focused design review.

1. State the business purpose and review boundary: customer uploads, cloud processing, support access, and export to the payroll processor.
2. Identify the data classes, owners, allowed use, retention needs, and systems that store or move the data.
3. Draw the main components and flows. Mark responsibility changes at the customer interface, cloud service, support boundary, and external processor.
4. Use a short set of risk prompts to consider unauthorized access, alteration, disclosure, service interruption, and unclear accountability.
5. Link each material concern to an existing or proposed control, its owner, and evidence expected before release.
6. Route unresolved privacy, supplier, or risk acceptance decisions to the authorized owner. Record an expiry or reassessment event for any accepted exposure.
7. Revisit the model when a new integration or storage region is proposed, or after an incident changes the assumptions.

The decision log might contain:

```text
Concern: Payroll export could reach an unapproved destination
Boundary: Provider export service to external payroll processor
Business impact: Disclosure of employee compensation records
Control decision: Allow only the approved integration identity and destination
Owner: Payroll platform owner
Evidence: Approved integration record and access review
Open item: Confirm processor's retention and deletion terms
```

This record guides architecture and operations. It does not include steps to discover external assets or test a target. If the organization separately authorizes a security assessment, that activity requires its own scope, rules, approvals, and qualified personnel.

## Comparison table

| Review method | Best use | Example question | Output |
|---|---|---|---|
| Data flow and boundary review | Understand what crosses systems and responsibility lines | Which service receives employee records from the portal? | Diagram, owners, and boundary controls |
| STRIDE prompts | Check common security properties in a design | How are access decisions and changes recorded? | Concerns grouped by property and control |
| Privacy review | Check collection, purpose, access, and retention | Does the export contain only approved fields? | Privacy actions and data handling rules |
| Business impact review | Set priorities based on service and user impact | What payroll work cannot wait for the next processing cycle? | Recovery and resilience requirements |
| Threat model refresh | Keep assumptions aligned with system changes | Did a new provider receive access to production data? | Updated risk decisions and assigned work |

:::predict An incident report shows a suspicious sign-in alert, a help-desk password reset, and a later account lockout, but the three systems use different time zones and no shared case identifier. What should the response lead do before attributing the events to one cause?
Normalize timestamps with their source offsets, preserve original event values, and correlate the records using identity, event sequence, and available request references. The sequence may represent one incident, a benign reset followed by a separate lockout, or delayed ingestion. Preserve those competing explanations until evidence supports one, and document uncertainty rather than merging events solely because they concern the same account.
:::

```oca-lab
{
  "id": "sx-securityx-14-event-timeline",
  "type": "branch",
  "title": "Correlate the incident timeline",
  "start": "timeline",
  "nodes": {
    "timeline": {
      "prompt": "The sign-in alert, password reset, and account lockout use different time zones and have no shared case identifier. What should be checked first?",
      "choices": [
        {
          "label": "Preserve raw timestamps and offsets, normalize to a common timeline, and correlate identity and event details while retaining alternate explanations.",
          "verdict": "best",
          "outcome": "Events can be ordered consistently.",
          "explain": "Offsets allow the original local times to be reconstructed.",
          "next": "follow"
        },
        {
          "label": "Merge the events into one confirmed incident because the same username appears in each.",
          "verdict": "avoid",
          "outcome": "Separate events could be conflated.",
          "explain": "A username alone cannot establish a causal link."
        }
      ]
    },
    "follow": {
      "prompt": "The reset precedes the alert by 22 minutes, but its ticket names a different requester. What next?",
      "choices": [
        {
          "label": "Discard the original offsets and attribute the events based on proximity.",
          "verdict": "avoid",
          "outcome": "The timeline loses its audit trail.",
          "explain": "Proximity cannot resolve conflicting requester details."
        },
        {
          "label": "Keep both explanations open, validate the requester and authentication evidence with service owners, and document facts that support or weaken each explanation.",
          "verdict": "best",
          "outcome": "The requester discrepancy is investigated.",
          "explain": "The ticket may explain why the reset occurred independently."
        }
      ]
    }
  },
  "trademark": "Illustrative security administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Treating a diagram as the final result. Record concerns, owners, decisions, and evidence beside it.
- Writing a generic threat list unrelated to service data or boundaries. Tie each concern to an actual component or business outcome.
- Turning threat modeling into unauthorized probing. Keep it a design review unless a separately approved assessment is in scope.
- Modeling only the cloud service and omitting suppliers or support roles. Include dependencies that handle data or administer the service.
- Marking every concern critical. Apply consistent impact criteria and assign residual risk to an authorized owner.
- Letting the model go stale after a release. Add event-driven updates to architecture and supplier change processes.
:::

:::exam-lens Exam focus
- Identify assets, information flows, trust boundaries, and assumptions that affect control choices.
- Use threat categories as defensive review prompts rather than operational instructions.
- Connect a modeled concern to impact, an appropriate control, an owner, and evidence.
- Choose modeling scope and method to fit the service decision.
- Refresh a model when architecture, suppliers, data, or obligations change.
:::

## Summary

- Threat modeling structures risk decisions about a defined system and business purpose.
- Data flows and trust boundaries show where responsibilities and safeguards matter.
- Structured prompts help teams consider confidentiality, integrity, availability, accountability, and privacy.
- Record control decisions, owners, evidence, assumptions, and accepted residual risk.
- Keep the model aligned with system and supplier changes.
