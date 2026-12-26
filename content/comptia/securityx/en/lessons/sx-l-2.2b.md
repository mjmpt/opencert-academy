---
id: sx-l-2.2b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.2]
lang: en
title: "Manage software suppliers and system retirement"
summary: "Track third-party components, hardware assurance, supplier dependencies, and end-of-life decisions as part of secure design and operations."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "NIST SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management Practices"
    checked: 2026-12-19
    expect: ["supply chain risk management"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, Secure Software Development Framework"
    checked: 2026-12-19
    expect: ["Secure Software Development Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A transit operator runs a scheduling platform built from a commercial application, vendor libraries, specialized network equipment, and a long-supported database. A supplier announces that one library will reach end of support before the next major upgrade. Operations asks whether it can ignore the notice because no incident has occurred. The security architect must map dependencies, set a proportionate response, and plan a supported migration without creating an unsafe emergency change.
:::

## What you need to know

### Treat supplier relationships as system dependencies

Supply chain risk management considers how products and services are acquired, built, changed, supported, and retired. A supplier can affect confidentiality, integrity, availability, and the organization's ability to correct a defect. The relevant chain can include a direct provider, its subcontractors, software dependencies, hardware components, update services, technical support, and the distribution channel.

The depth of review should match the service and its consequences. Record the service owner, supplier contact, components, data handled, administrative access, update path, support term, and recovery dependency. Confirm the supplier's responsibility and the customer's responsibility. A contract may define notifications and support, but the organization still needs to know whether the product is used in a critical workflow and what alternatives exist.

Due diligence can use contract review, product documentation, assurance reports, service history, and supplier responses. Check the report period and scope. Ask what the supplier will disclose when a component or service is affected, how corrections are delivered, and what assistance is available during transition. A vendor questionnaire is a point-in-time input. Reassess after ownership, architecture, data, or support changes.

### Use component records to make change decisions

An SBOM is a structured record of software components in a product or release. It can help an organization understand what it depends on and route supplier notices to an owner. A component list is useful only when linked to product versions, service inventory, deployment context, and responsible teams. It does not prove that a component is secure or that a reported issue affects the deployment.

Package monitoring and change governance help keep dependency records current. Define who reviews supplier notices, who checks the affected product and version, and who approves the response. A notice may result in an update, configuration change, compensating safeguard, vendor clarification, or documented acceptance for a limited time. Record why the choice is appropriate and what evidence closes the issue.

Avoid unplanned upgrades to critical systems. Check compatibility, support constraints, data formats, licensing, rollback, and maintenance windows. Test the candidate version in a representative environment using approved functional and security acceptance criteria. After deployment, verify service health, access, logging, and business records. Keep the prior supported version or another recovery option when the architecture and contract permit it.

### Consider hardware and software assurance together

Hardware assurance concerns the provenance, validation, configuration, and maintenance of physical components. Procurement controls can identify approved suppliers and authorized parts. Receiving and asset processes can record model, firmware, warranty, support dates, and system assignment. Configuration baselines help operators identify changes to approved settings. A hardware certificate or supplier statement is evidence about defined characteristics, not a general guarantee that the deployed system is risk free.

Software assurance also depends on the build and update process. Protect signing and publishing roles. Verify that updates originate from an approved supplier channel and follow the organization's change process. Retain the release identifier and approval evidence. A rushed replacement from an unknown source can create a new dependency and weaken provenance.

Formal verification can provide stronger confidence for a defined property, such as a critical state transition or protocol requirement. It requires a precise model, qualified review, and a clear statement about what was verified. It does not prove that all system behavior is correct or that the deployed configuration matches the model. Use it where the assurance goal justifies its cost and expertise.

### Plan for end of support and retirement

End-of-life is a lifecycle event, not just a procurement date. Unsupported products may no longer receive fixes, but immediate replacement may not be feasible. Identify affected systems, exposure, business criticality, data sensitivity, external connections, and available alternatives. Set a decision date while time remains to test a migration.

If the organization must continue using the component, get an authorized risk decision. Define compensating controls, access limits, monitoring, backup, and the deadline for replacement. Record the person who can accept the risk and the trigger for escalation. A temporary exception without expiry becomes an unreviewed permanent dependency.

Retirement needs a controlled sequence. Confirm data export and retention obligations. Schedule users, suppliers, integrations, and dependent services for transition. Revoke system and vendor accounts, remove network routes, retrieve or destroy equipment according to policy, preserve required logs, sanitize storage, close licenses, update the inventory, and confirm that monitoring no longer expects a retired service. The owner should retain an approval record showing that the service is no longer processing production data.

## How it works in practice

The transit operator learns that a database library will lose support in nine months. The library is present in two scheduling environments and one reporting service.

1. Map the component to product versions, environments, data, owners, suppliers, and dependent services.
2. Confirm the supplier's end-of-support date, update options, compatibility notes, and support commitments.
3. Rank the affected services by safety role, operational impact, exposure, and recovery options. Do not infer low risk solely from the absence of a known incident.
4. Test a supported replacement with representative scheduling and reporting data in a controlled environment.
5. Define deployment, validation, rollback, and communication steps. Assign a decision owner and a date before support ends.
6. If a service cannot migrate in time, obtain time-limited risk acceptance and document the compensating controls and escalation trigger.
7. After migration, verify versions, logs, service behavior, and access. Update the inventory and close the exception only when evidence meets the acceptance criteria.

A supplier dependency record might show:

```text
Component: Scheduling database library
Affected releases: Production A, Production B, reporting service
Support end date: Supplier-published date
Owner: Transit application service owner
Decision: Move to supported release after compatibility validation
Interim safeguards: Restricted administration and enhanced change review
Closure evidence: Deployed version, service test, access review, updated inventory
```

The organization begins migration before the deadline and retains evidence for the decision. It does not mistake a quiet incident history for proof that an unsupported dependency is acceptable.

## Comparison table

| Option | Suitable when | Required evidence | Main concern |
|---|---|---|---|
| Update a component | A supported release meets compatibility and acceptance needs | Supplier notes, test results, change approval | A rushed upgrade may affect dependent services |
| Replace the product | The current product cannot meet service or support needs | Architecture review, migration test, data plan | Replacement creates new supplier and integration dependencies |
| Apply compensating controls temporarily | Migration cannot complete before support ends | Risk owner, control plan, expiry date, escalation trigger | Temporary exceptions can become permanent |
| Retire the service | Business use has ended or a safe replacement is ready | Data disposition, account removal, inventory update | Residual integrations or records may be overlooked |
| Accept residual risk | An authorized owner approves a bounded exposure | Scope, rationale, safeguards, approval, reassessment | Acceptance is not remediation and needs review |

:::predict A supplier notice names a component version used by the transit scheduling product, while operations reports no service issue and procurement confirms active support for the overall product. What is the next defensible decision?
Verify the deployed product version and component relationship with the supplier and service owner, then assess applicability, exposure, support options, and business impact. No observed incident does not show that the component is unaffected, and product-level support does not resolve a component-specific notice. Record the evidence and choose tested remediation or monitored treatment through change control.
:::

:::warning Common pitfalls
- Treating a component list as proof of safety. Link it to deployed versions, context, owners, and supplier notices.
- Waiting until end of support to identify a replacement. Start migration planning while testing time remains.
- Updating a critical dependency without compatibility and rollback planning. Use a representative environment and clear acceptance criteria.
- Assuming a supplier owns every consequence. Define shared responsibilities and internal service ownership.
- Accepting an unsupported product without a time limit. Record the authorized owner, safeguards, and replacement trigger.
- Retiring software but leaving access or data behind. Include identities, routes, records, storage, licenses, and monitoring in closure.
:::

:::exam-lens Exam focus
- Identify direct and indirect supplier dependencies that affect service risk.
- Use component and asset records to scope a supplier notice.
- Choose an update, replacement, temporary safeguard, or retirement based on evidence and service impact.
- Understand the assurance value and limitations of software and hardware records.
- Plan end-of-life actions that remove access, preserve required data, and update service dependencies.
:::

## Summary

- Suppliers and components are part of the system's risk and recovery model.
- SBOM and asset records help locate dependencies but do not prove safety.
- Validate changes in context and preserve approval, provenance, and rollback evidence.
- Time-limited safeguards require an authorized owner and a replacement plan.
- Retirement includes data, identity, network, supplier, and inventory closure.
