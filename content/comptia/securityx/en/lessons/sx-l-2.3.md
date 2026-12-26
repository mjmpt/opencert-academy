---
id: sx-l-2.3
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.3]
lang: en
title: "Integrate controls across a hybrid architecture"
summary: "Coordinate identity, segmentation, monitoring, data handling, and supplier controls so protection remains consistent across cloud and on-premises services."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-12-19
    expect: ["Security and Privacy Controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "NIST SP 800-207, Zero Trust Architecture"
    checked: 2026-12-19
    expect: ["Zero Trust Architecture"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional manufacturer runs finance systems in its data center, collaboration services in a public cloud, and production planning on a hosted platform. An audit found inconsistent access reviews, duplicate security alerts, and uncertainty about where controlled drawings are stored. The security architect must coordinate the controls across providers and internal teams without assuming that one product sees the whole environment.
:::

## What you need to know

### Build a layered control design

An architecture uses multiple controls with different responsibilities. Identity controls determine which person, device, or service can request an action. Segmentation limits which systems can communicate. Data controls govern how information is classified, stored, transferred, and retained. Monitoring provides evidence about access and service behavior. Recovery plans help restore service when prevention does not work as intended.

Defense in depth means that one failed control does not remove every safeguard. It does not mean adding as many products as possible. Each layer should address a risk, have an owner, and produce useful evidence. Overlapping products can increase cost and create alert duplication without improving detection or response. A control map can show which risk each layer addresses, what evidence it creates, and which team responds.

Hardening sets approved configurations that reduce unnecessary services, permissions, and exposure. Baselines should match system purpose and operational requirements. Legacy components may not support current controls, so isolate them, restrict administration, monitor their required communication, and plan replacement. If a necessary exception remains, record its owner, compensating safeguards, expiry, and review trigger.

### Apply consistent controls across hybrid systems

Hybrid architecture includes on-premises systems, cloud services, managed platforms, and external integrations. Responsibility differs by service model. A provider may manage physical facilities and platform components while the customer still manages identities, data, configuration, and access. Document that division for each service. Avoid assuming that a control operated by the provider also covers customer-specific requirements.

Use common identity lifecycle, approval, and logging practices where services support them. Separate human identities from service identities. Limit each identity to the resources and actions required for its purpose. Review privileged access and integration credentials on a defined schedule and after role or supplier changes. Keep emergency access controlled, monitored, and tested as a recovery path.

Third-party integrations are trust relationships. Record the data exchanged, purpose, service owner, authentication method, permission scope, availability dependency, and incident contact. Prefer constrained interfaces and explicit identities. If a supplier changes its service or access model, evaluate the effect on the architecture and contract. Remove integrations that no longer have an owner or business purpose.

### Classify and protect information through its life cycle

Classification gives staff and systems a shared way to decide how information may be used. Labels or tags can identify sensitivity, owner, retention, and handling requirements. Use them consistently in storage, collaboration, transfer, backup, and disposal workflows. A label that appears only in a document title may not be sufficient for systems that need to enforce a rule.

Data loss prevention (DLP) controls can apply to data at rest and in transit. At rest controls can identify sensitive records in managed repositories and limit access or sharing. In transit controls can inspect approved communication paths and enforce organization-defined rules. Discovery functions can help identify stored data that needs review, but this course does not cover discovery workflows. The administrative task is to define scope, validate findings, assign an owner, and govern approved remediation.

Avoid relying on a single label or automated match as the final decision. Classification can be incomplete, context can change, and a false match can block valid work. Define a review and exception process. Test policy changes with representative data and departments before broad enforcement. Provide a clear contact for employees who believe a control blocks approved work.

### Make monitoring useful and measurable

Centralized logging can help connect events from identity services, endpoints, network controls, applications, cloud management, and suppliers. Define which events matter, who owns each source, how time and identifiers are normalized, and how long evidence is retained. Protect the logs from unauthorized changes and restrict access because they may contain sensitive operational information.

Continuous monitoring is a planned activity, not simply a product installation. Establish expected coverage, alert ownership, severity rules, escalation paths, and maintenance responsibilities. Sensor placement should reflect the traffic or system behavior to be observed. A missing source, broken integration, or overloaded collector can create a blind spot. Track these health conditions as control measures.

Metrics should support decisions. Examples include the percentage of critical services with an owner, the age of overdue access reviews, the time to close a policy exception, the share of key sources reporting, or the result of a control exercise. Avoid using a large count of alerts as a performance goal. A metric should have a definition, data owner, reporting period, target or decision threshold, and an action when it falls outside the expected range.

### Assess control effectiveness and adapt

Control effectiveness asks whether a safeguard is suitably designed, correctly implemented, and operating as expected. An assessment can review configuration, observe an approved workflow, inspect evidence, interview owners, or compare actual settings with a baseline. Use a scope and method appropriate to the question. A report should state limitations and the period examined.

Scanning may be one approved assessment activity, but it does not replace architecture review or operational evidence. SecurityX preparation here focuses on selecting safeguards, interpreting results from authorized sources, and assigning remediation. Do not start a system discovery or vulnerability testing workflow from this lesson. Findings should be validated with service owners, prioritized by impact and context, corrected through change management, and closed with evidence.

## How it works in practice

The manufacturer creates a map for controlled engineering drawings shared between an on-premises file service and a cloud collaboration workspace.

1. Assign a data owner and classify the drawings. Record who may view, edit, share, retain, and dispose of them.
2. Map the storage services, user identities, support teams, external integrations, and data transfer paths.
3. Apply common access review and privileged access requirements to both environments. Document provider and customer responsibilities.
4. Configure approved sharing and DLP rules for the classification. Pilot changes with a representative engineering group and define an exception route.
5. Send access, sharing, administrative, and control events to the monitoring service. Confirm source ownership, retention, time consistency, and alert escalation.
6. Measure coverage and exceptions. Review whether staff can complete approved work and whether alerts reach the assigned response team.
7. Assess the design after a supplier change or new integration, then update the control map and data handling rules.

The control record could say:

```text
Information: Controlled engineering drawings
Owner: Product engineering director
Approved stores: Managed file service and approved collaboration workspace
Sharing rule: Named project group only, external sharing requires approval
Monitoring: Access, permission changes, external share events
Exception owner: Engineering security lead
Review event: New supplier integration or classification change
```

This is a governance design, not an instruction to discover systems. The architect relies on the service inventory and owners to define the review boundary.

## Comparison table

| Control area | Cloud service example | On-premises example | Shared governance need |
|---|---|---|---|
| Identity | Cloud role and conditional access | Directory group and privileged workstation | Named owner, approval, review, and emergency access |
| Segmentation | Virtual network or service boundary | Firewall zone and managed switch | Approved communication map and change review |
| Data handling | Storage policy and sharing restriction | File share permissions and backup policy | Classification, retention, owner, and exception process |
| Monitoring | Cloud audit and service events | Endpoint, network, and application logs | Source coverage, time consistency, retention, and escalation |
| Supplier connection | Managed API or support channel | Vendor maintenance path | Contract, identity, scope, data, and offboarding |

:::predict Cloud audit events show successful access reviews, while the on-premises file service has no review record for the same engineering group. A unified dashboard is green because it ingests only cloud events. What does the dashboard establish?
It establishes that the dashboard is receiving configured cloud evidence, not that hybrid access review is complete. Confirm the on-premises source, owner, review population, and reporting health. Reconcile group membership across both environments and record any gap as a coverage issue. A green status based on partial scope should be corrected before it is used as a control effectiveness claim.
:::

```oca-lab
{
  "id": "sx-securityx-23-hybrid-coverage",
  "type": "branch",
  "title": "Check hybrid control coverage",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A dashboard is green from cloud review events, while the on-premises engineering file service has no review record. What should be checked first?",
      "choices": [
        {
          "label": "Treat the green dashboard as proof that the hybrid review is complete.",
          "verdict": "avoid",
          "outcome": "The dashboard overstates coverage.",
          "explain": "The file service supplied no record."
        },
        {
          "label": "Mark evidence scope partial, verify the on-premises source and owner, and reconcile the group across both environments.",
          "verdict": "best",
          "outcome": "The missing service is visible.",
          "explain": "Cloud events cover only part of the review scope.",
          "next": "follow"
        }
      ]
    },
    "follow": {
      "prompt": "The file-service owner says a review ran, but its export failed before reaching the dashboard. What next?",
      "choices": [
        {
          "label": "Preserve the review evidence, repair and verify ingestion, and keep dashboard coverage incomplete until evidence is visible and reconciled.",
          "verdict": "best",
          "outcome": "The export can be reconciled.",
          "explain": "Comparing source and destination verifies delivery after repair."
        },
        {
          "label": "Leave the dashboard green because the owner says the review happened.",
          "verdict": "avoid",
          "outcome": "Ingestion remains broken.",
          "explain": "An owner's statement cannot recover the missing records."
        }
      ]
    }
  },
  "trademark": "Illustrative security administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Assuming cloud provider controls cover customer identities and data. Record shared responsibilities by service.
- Adding duplicate monitoring tools without assigning alert owners. Consolidate useful evidence and define response paths.
- Using labels that do not affect storage or sharing behavior. Connect classification to enforceable rules and employee guidance.
- Blocking a department before testing the policy. Pilot changes, measure false matches, and provide an exception process.
- Treating a control assessment as a scan result. Combine approved evidence with design and operating review.
- Leaving legacy integrations in place after their owner changes. Reconfirm purpose and remove access when it is no longer needed.
:::

:::exam-lens Exam focus
- Combine identity, segmentation, data protection, monitoring, and recovery as separate layers.
- Account for provider and customer responsibilities in hybrid systems.
- Apply classification and DLP rules across storage and transfer without treating automation as final authority.
- Place monitoring and sensor functions to provide useful coverage and response evidence.
- Assess effectiveness through approved scope, evidence, owners, and remediation.
:::

## Summary

- Integrated architecture uses distinct layers with named owners and linked evidence.
- Hybrid services need explicit responsibility and integration records.
- Classification should connect to handling rules throughout the data life cycle.
- Monitoring requires source coverage, alert ownership, protected evidence, and useful measures.
- Assessments should lead to validated, prioritized, and tracked remediation.
