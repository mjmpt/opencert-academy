---
id: cisa-l-4B4
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4B4]
title: "Evaluate business continuity planning"
summary: "A regional office loses network connectivity, and staff discover that the continuity plan lists alternate phone numbers but gives no decision path for serving customers or reconciling delayed work."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Business Continuity Plan", "ability to continue business operations"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "Contingency Planning Guide for Federal Information Systems"
    checked: 2026-12-31
    expect: ["contingency plan", "business impact analysis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A regional office loses network connectivity. The continuity plan lists alternate phone numbers but gives no decision path for serving customers, moving work to another location, or reconciling delayed transactions. Local staff improvise while executives wait for a status report.
:::

## Understand the continuity objective

A business continuity plan (BCP) describes how an organization sustains or resumes priority business activities during disruption. It connects business impact analysis, response authority, continuity strategies, people, facilities, technology, suppliers, communications, and recovery. A plan is effective when intended users can make decisions and perform defined actions under pressure.

A BCP differs in emphasis from an IT disaster recovery plan. The BCP addresses business operations and coordinated continuity. Disaster recovery focuses on restoring information systems and related capabilities. They must work together: business priorities inform technology recovery, and available technology shapes operational alternatives. A document boundary should not create a gap between the two.

For the regional office, the issue is not missing phone numbers alone. Staff need to know who declares a disruption, which services continue, where work moves, how customer requests are prioritized, what records must be captured, and how normal operations resume. The auditor should trace these decisions to approved recovery objectives and actual operating procedures.

## Examine governance, authority, and activation

Review plan ownership, approval, version control, distribution, and maintenance. Identify the executive or delegated role authorized to activate the plan and the conditions that support a decision. A plan should explain how uncertainty is handled when the full impact is not yet known. Activation should not depend on one unavailable person or an unclear chain of approval.

Check whether roles and responsibilities are actionable. Incident leadership, business process owners, site coordinators, technology teams, communications, human resources, security, and suppliers may all have defined tasks. Verify that alternates are named and contact information is protected yet available when ordinary systems fail. Role titles should map to current people and authority.

Look for thresholds and escalation routes that connect local events to enterprise coordination. A site may handle a short interruption locally, but a prolonged outage or safety event may require broader response. Plans should identify when to notify customers, regulators, partners, or insurers according to applicable organizational procedures. Avoid assuming that a single generic threshold works for every service.

## Align continuity strategies with impact

Strategies should reflect the BIA's priorities and the resources available. Options may include alternate locations, remote work, cross-trained staff, manual procedures, alternate suppliers, redundant communication, or reduced service modes. Evaluate the capacity and duration of each option. “Work from home” is not a complete strategy if staff lack secure access, equipment, connectivity, or authority to handle sensitive information.

A manual workaround can preserve service but may change control risk. Paper processing could introduce duplicate customer requests, incomplete approvals, or delayed reconciliation. Plans should say how transactions are recorded, protected, approved, and entered after systems return. Define the point at which the workaround must stop because accuracy or customer impact becomes unacceptable.

Review dependencies and constraints. Alternate sites may rely on the same network or power provider. Remote access may depend on identity systems hosted at the affected location. A substitute supplier may have limited capacity. Confirm that strategy assumptions are documented and that management understands residual gaps.

## Make the plan usable under stress

Plan content should be organized for rapid use. Checklists, decision trees, role cards, contact paths, and concise procedures can help, provided they are current and consistent. Determine whether copies can be accessed when collaboration tools are unavailable. Sensitive plan information needs protection, but access controls should not prevent authorized responders from obtaining it during an event.

Communications procedures should identify audiences, channels, message approval, and fallback methods. Consider staff safety and welfare, customers, suppliers, leadership, and public communications. A single email channel may fail with the network. The plan should coordinate accurate updates and avoid releasing unverified statements.

Review how staff report status and request assistance. Useful status information includes affected activities, impact, decisions needed, resources, next update, and confidence level. The regional office in the scenario lacks a clear way to report operational state, so executives cannot coordinate capacity or communicate impact.

## Test the plan and improve it

Exercises should have defined objectives and scenarios. A tabletop can test activation, authority, communications, and decisions. A functional exercise can involve multiple teams and simulate information flow. A full interruption or relocation may test operations more directly, but introduces higher risk and cost. Select exercise scope based on service criticality and approved risk controls.

Review objectives, participants, assumptions, observations, timings, evidence, and corrective actions. Ask whether the exercise tested actual dependencies and staff behavior. An exercise that merely reads plan sections aloud does not validate whether customers can be served or work can be reconciled. Include suppliers when their role is material and practical.

Exercise findings need owners, deadlines, and follow-up. Check whether the organization closes findings based on evidence rather than rewriting the plan. Incidents, staff changes, new products, facility moves, and supplier changes should also trigger updates. Verify that revisions are communicated and that obsolete copies are removed or clearly marked.

| Plan component | Audit evidence | Practical test |
| --- | --- | --- |
| Activation authority | Approved roles and thresholds | Can a substitute make the decision? |
| Alternate work method | Procedure, staffing, tools | Can users serve customers securely? |
| Communications | Channels and message roles | Does a fallback work without normal network? |
| Dependency support | Supplier and technology arrangements | Is the dependency available in the scenario? |
| Return to normal | Reconciliation and approval steps | Are delayed transactions complete and unique? |

## Work through a network outage

The auditor selects a scenario in which regional connectivity is unavailable for a defined period. Trace the decision from detection through escalation. Determine whether staff can access the plan, whether a backup communication channel is known, and who can authorize relocation or reduced service. Ask process owners to demonstrate how customer work is captured and protected.

Then follow restoration. Confirm how the site proves connectivity is stable, how queues are reconciled, which transactions take priority, and who approves return to normal processing. Compare the exercise or incident record with the procedure. If no evidence exists, report that the capability has not been demonstrated rather than claiming that it would fail.

A sound conclusion considers governance, business alignment, practicality, communication, exercises, and maintenance. Recommendations should address the observed gap. In this case, management may need an operational decision path, secure alternate communications, documented work capture, and a tested reconciliation method. Follow-up should confirm that staff can carry out the revised approach.

:::exam-lens Test decisions and sustained operations
Evaluate whether the plan is approved, accessible, aligned with business priorities, executable, exercised, and updated. Continuity requires coordinated actions before, during, and after disruption.
:::
