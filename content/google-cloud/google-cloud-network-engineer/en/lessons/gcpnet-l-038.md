---
id: gcpnet-l-038
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-6.2
lang: en
title: Enforcing VPC and Cloud NGFW policy boundaries
summary: Apply hierarchical firewall policies, segmentation, logging, and supported Layer 7 inspection with controlled
  rollout.
origin: ai-draft
sources:
- url: https://cloud.google.com/firewall/docs/about-firewalls
  title: Cloud NGFW overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - stateful inspection
  - Layer 7 application control
- url: https://cloud.google.com/firewall/docs/firewall-policies
  title: Hierarchical firewall policies (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Lower-level rules cannot override
  - goto_next
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A healthcare analytics organization has twelve Google Cloud projects managed by separate product teams. An audit finds that one project allows broad administrative access to VM management ports, while teams maintain inconsistent VPC firewall rules. The network group needs organization-wide guardrails, controlled exceptions for approved service accounts, and Layer 7 inspection for selected egress traffic. The design must preserve central authority without creating an invisible rule that blocks every application.
:::

## What you need to know

### Firewall layers and scope

Google Cloud firewall controls can be applied at different scopes. VPC firewall rules control traffic for a particular VPC network. Firewall policies group rules and can be associated with an organization or folder. Hierarchical policies are evaluated through the resource hierarchy, so an organization-level decision can constrain projects below it. A lower-level rule cannot override a higher-level decision that has already matched. This gives central administrators a place to enforce mandatory boundaries.

Cloud NGFW is a distributed firewall service. Its capabilities include stateful inspection, standard network controls, and, in supported configurations and tiers, application-layer controls. Network rules commonly decide based on addresses, protocols, ports, and targets. Layer 7 inspection can apply controls to application traffic such as URLs or detected threats. Those are different inspection layers. A port 443 allow permits a network flow; it does not by itself mean the destination hostname is approved or that the HTTP request is safe.

Policy type and placement matter. Hierarchical firewall policies attach at organization or folder resources. Global and regional network firewall policies cover other use cases and scopes. VPC firewall rules remain useful for network-specific controls. Do not select a policy solely because its name contains “firewall.” Map the requirement to the traffic direction, target resources, scope, and inspection layer, then confirm compatibility with the chosen network and load balancer.

### Evaluation and delegation

A hierarchical policy can allow, deny, or use `goto_next` to delegate evaluation to lower-level policies or VPC firewall rules. This lets a central team enforce a small set of non-negotiable restrictions and let project teams manage workload details after central evaluation is delegated. A matched higher-level deny is not undone by a permissive project rule. Design exceptions at the correct hierarchy level and make them explicit.

A policy must be associated with an organization or folder to apply. Creating the policy object alone does not attach it. Association applies its rules to VM instances under that resource. Before attaching a new policy, inventory inherited policies and evaluate what rules will be effective. A policy swap can affect many instances at once. Treat association as a production change with a target list, tests, and rollback procedure.

Hierarchical policies do not target instances by network tags. Targeting can use a VPC network or service account. This is important during migration from VPC rules that rely on tags. If teams depend on tag-based targeting, translating those rules mechanically may change coverage. Map each old target to a supported network or service account design and verify service account assignment governance.

### Segmentation and Layer 7 inspection

Segmentation limits which workloads can communicate. Secure tags and service account targets can make policy intent more specific than large source CIDR lists. A tier boundary might permit application instances to reach a database service on its required port while denying unrelated lateral traffic. Keep rules aligned with service ownership and dependencies. Overly broad internal allows turn a segmented network into a flat one, while an incomplete deny can interrupt monitoring, backup, or health checks.

Cloud NGFW’s advanced features can send matching traffic to inspection through security profiles and firewall endpoints. Layer 7 controls are not universally available for every traffic path. Confirm the supported load balancer, network, region, tier, and policy type in the current product documentation. Inspection adds dependencies and operational visibility requirements. Plan what logs or counters operators will use to verify that traffic was inspected and what happens when an inspection path is unavailable.

Firewall rule logging provides evidence of selected matches. Enable it where investigation or audit needs justify the volume. Logging is not identical across rule actions and policy types; for example, hierarchical policy logging is supported for allow and deny rules, but not `goto_next` rules. Build observability before a rollout so the team can answer whether a packet matched, which rule applied, and whether later evaluation was delegated.

### Migration and governance

A safe migration begins with effective behavior, not just a list of configuration objects. Export current VPC rules, document target tags and priorities, and gather flow evidence. Group rules by purpose and owner. Create the higher-level policy in a non-disruptive stage, then associate it with a test folder or limited organizational scope. Compare observed connectivity with the expected service map before wider association.

Use a temporary migration window in which old and new controls can be compared. A new organization rule may expose an implicit dependency that was never documented. Coordinate with application owners and schedule tests for deployment, monitoring, backups, and support access. Record approved exceptions with a reason and expiration or review date. Persistent exceptions should have a named owner and evidence that the broader control remains effective.

## How it works in practice

The audit finding is broad SSH access to production VMs. First identify the organization and folder tree, then list which projects and VM service accounts need administrative access. Create a hierarchical policy at the narrowest parent scope that provides the required governance. Add an explicit deny or constrained allow according to the policy’s evaluation design. For approved automation, target the designated service account rather than relying on a mutable network tag.

Before associating the policy broadly, check inherited rules and use `goto_next` only where lower-level evaluation is intended. Apply it to a test folder. Test an approved administration path, an unapproved source, monitoring, and deployment automation. Inspect effective firewall rules on representative VMs and review logs. If a required workflow fails, identify the matching rule and refine the target or create an approved exception at the right level. Do not add a lower-level allow expecting it to defeat a higher-level deny.

For egress inspection, define the outbound destinations and workloads that require application-layer controls. Confirm the selected Cloud NGFW capability supports that traffic path. Build a policy rule that sends only the intended traffic to the relevant security profile group. Validate DNS resolution, TLS behavior where inspection applies, application response, and logs. Expand to additional folders only after the application owner confirms expected behavior and central operations can monitor the inspection path.

Keep migration evidence with the ticket: old rule export, new policy revision, test matrix, association scope, and rollback steps. Use a staged association so a central policy change does not simultaneously affect every product. After rollout, periodically review unused rules and exceptions. A rule that has no owner or no observed matches may be obsolete, but remove it only after confirming that low-frequency maintenance tasks do not depend on it.

## Comparison

| Control | Scope and strength | Use when |
|---|---|---|
| VPC firewall rule | Applies within one VPC network | Workload owners need network-specific flow controls |
| Hierarchical firewall policy | Organization or folder inheritance | Central team needs non-overridable guardrails |
| `goto_next` action | Delegates evaluation downward | Central policy allows lower-level decisions for a traffic class |
| Layer 7 security profile | Inspects supported application traffic | URL or threat-aware decisions are required beyond ports |

:::warning Common pitfalls
- **Assuming a created policy is active.** Confirm association with the intended organization or folder.
- **Expecting a lower-level allow to defeat a central deny.** Design the exception at the authoritative level.
- **Migrating network tags literally.** Hierarchical rules use supported network and service account targets instead.
- **Treating TCP 443 as an approved web destination.** Port filtering does not validate hostname or URL policy.
- **Applying inspection without checking support.** Confirm the service, region, tier, and traffic path first.
- **Logging every rule without a plan.** Identify the audit questions and expected log volume before enabling collection.
:::

:::predict A project owner says an allowed VPC firewall rule should permit a service flow. The effective evaluation shows a matching organization-level hierarchical policy deny, and the lower-level rule has `goto_next` only for a different traffic class. Which decision controls the flow, and what evidence justifies the next change?
The matching higher-level deny controls this flow. The project rule does not override it, and the delegation applies only to its defined traffic class. Confirm the organization policy scope, exact tuple, priority and business owner approval, then propose the narrowest policy adjustment consistent with the boundary. Do not broaden the project rule or assume that a local allow defeats inherited policy. Validate the effective result after an authorized change.
:::

:::exam-lens Exam focus
- Compare VPC rules with hierarchical and network firewall policies by scope.
- Predict how resource hierarchy and `goto_next` affect rule evaluation.
- Select supported target identities during a tag-based migration.
- Distinguish Layer 3 and Layer 4 control from Layer 7 inspection.
- Stage policy association and use logging to verify effective behavior.
:::

## Summary

- Cloud NGFW provides distributed firewall controls, including stateful and application-aware capabilities.
- Hierarchical policies can apply central controls across organizations and folders.
- A higher-level matched decision is not overridden by a lower-level rule.
- Association activates the policy, so scope changes require deliberate staging.
- Secure targets and Layer 7 inspection support more specific segmentation where supported.
- Migration should preserve effective intent, observability, and a tested rollback path.
