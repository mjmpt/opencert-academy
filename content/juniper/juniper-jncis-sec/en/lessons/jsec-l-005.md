---
id: jsec-l-005
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-idp-3
lang: en
title: Build an IDP policy from traffic scope to response
summary: Structure an IDP policy around scoped rules, attack criteria, actions, and logging, then attach
  it to permitted transit traffic.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-policies-overview.html
  title: IDP Policies (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - rule base contains a set of rules
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-policy-rules-and-rulebases.html
  title: IDP Policy Rules and IDP Rule Bases (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Match conditions specify the type of network traffic
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-basic-configuration.html
  title: IDP Basic Configuration (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Enable IDP in a Security Policy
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
A regional hospital is moving a patient scheduling service behind an SRX firewall. The change ticket asks the security team to inspect traffic from the application zone to the internet, block selected attack traffic, and retain useful incident records. A previous pilot created an IDP rule but never attached the policy to the permitting security policy, so traffic passed without inspection.
:::

## What you need to know

### Policy, rulebase, and rule

An IDP policy is the container for inspection logic. It contains rulebases, and each rulebase contains ordered rules. A rule describes the traffic scope, attack criteria, response, and notification behavior. This separation matters during review: a well-defined rule has no effect on a session unless the traffic reaches IDP processing and the policy is selected for that traffic.

Junos supports an IPS rulebase and an exempt rulebase. IPS rules match traffic and attack objects, then invoke configured actions. Exempt rules narrow cases that should not trigger a matching IPS response, such as a known false positive tied to a specific source and destination. Treat an exemption as a precise exception with an owner and review date. A broad exemption can suppress useful detections beyond the original incident.

Rules use match conditions such as source zone, destination zone, addresses, and application. A broad value such as `any` expands the rule's scope. Use it only when the intended inspection scope really is broad. Where the application field uses `default`, Juniper documents that it can match the default and automatically detected protocols implied by attack objects. This helps the object determine the relevant protocol, but it does not replace checking whether the rule's zones and addresses fit the ticket.

### Attack criteria and outcomes

An attack object identifies a known pattern or protocol anomaly. A rule can refer to an object or an attack group. Juniper's predefined groups can change as the signature database changes, while a custom group has explicitly selected members. Dynamic groups update membership according to their filters. These choices affect maintenance: a predefined or dynamic group can include new matching entries after database updates, so the operational owner should understand the group criteria and review changed coverage.

The action is separate from the match. For example, logging without a blocking action can support a monitoring phase. A drop-packet response discards a matching packet but does not close the whole connection. Connection closing actions terminate a session. Selecting an action should follow the service impact assessment and the security objective. A severe response can disrupt legitimate work if the match is too broad or a signature produces a false positive.

Notifications control what information is recorded for a rule. Attack logging and alert flags help an operator distinguish an event that needs attention from routine telemetry. Logging does not itself block traffic. Conversely, a blocking action without useful logging can make a change difficult to diagnose. Define the required incident evidence before enabling enforcement, and confirm the downstream log destination can receive and retain those records.

### Getting traffic into IDP

The security policy decides which transit traffic is permitted and whether IDP application services are enabled for that flow. Juniper's examples require a permitting security-policy action for traffic that should be inspected. A deny rule is not a way to send denied traffic through IDP. The security policy's match order also matters because the first matching policy can determine treatment. Review the entire zone pair and policy ordering, not only the new IDP rule.

Junos can have multiple IDP policies configured. In a unified policy deployment with multiple applicable IDP policies, a default IDP policy resolves the initial policy choice when relevant policy matches are not yet determined. When the final matched security policy differs, Junos can re-evaluate and use the policy assigned to that final match. The practical review task is to verify the intended IDP policy at the security-policy layer and any required default, instead of assuming a named policy is globally active.

| Component | Question to answer | Review evidence |
|---|---|---|
| Security policy | Which permitted sessions enter inspection? | Zone pair, match order, application services |
| IDP policy | Which policy is selected for those sessions? | Policy name on security policy, default where required |
| IPS rule | Which traffic and attacks match? | Zones, addresses, application, objects or groups |
| Rule response | What happens after a match? | Action and notification settings |
| Exempt rule | Which narrowly defined case is excluded? | Exact traffic scope and documented justification |

## How it works in practice

The hospital change owner first maps the source and destination zones for the scheduling service and confirms the existing security policy permits the required egress. The security engineer drafts an IDP policy rule for the relevant application traffic and a reviewed attack group. The following illustrates the rule structure from configuration mode; it assumes the zones and policy are already defined and the chosen group is appropriate for the deployed signature database.

```text
set security idp idp-policy sched-policy rulebase-ips rule sched-egress match from-zone app to-zone untrust source-address any destination-address any application default
set security idp idp-policy sched-policy rulebase-ips rule sched-egress match attacks predefined-attack-groups "HTTP - Critical"
set security idp idp-policy sched-policy rulebase-ips rule sched-egress then action drop-connection
set security idp idp-policy sched-policy rulebase-ips rule sched-egress then notification log-attacks alert
set security policies from-zone app to-zone untrust policy sched-egress then permit application-services idp-policy sched-policy
```

This example uses a service-specific rule name and makes the inspection policy attachment visible in the security policy. Before committing, the reviewer compares the zones with the ticket, checks whether `any` addresses are necessary, confirms the group is available, and inspects the actual security-policy match order. If the application has fixed network objects, explicit addresses may reduce accidental coverage. If the group covers unrelated protocols, the match conditions need further narrowing.

After the candidate configuration is committed, verify both configuration and runtime state. `show security idp` helps inspect configured policy details. `show security idp status` reports whether IDP is operating and can help establish whether the intended policy loaded. A commit success message alone is not sufficient proof that the data plane is using the expected policy, especially when policy compilation can continue after commit.

For rollout, the team can begin with a logging-focused response in an approved observation window, review events against normal scheduling activity, then make an explicit enforcement change. This staged approach is an operational choice, not a substitute for selecting the right action in the final rule. The change record should name the tested flows, expected event fields, rollback condition, and the engineer responsible for validating user impact.

If an alert reveals a false positive, do not immediately exempt a whole zone or disable IDP. Identify the signature, source, destination, and affected service. Decide whether the match criteria can be narrowed or whether a specific exempt rule is warranted. Check that the exception does not hide other attacks in a broad group. Record the evidence and schedule a review because application behavior and attack database membership can change.

:::warning Common pitfalls
- **Creating a policy without attaching it to transit traffic.** Verify that the permitting security policy enables IDP application services.
- **Assuming policy names imply activation.** Check the policy reference on the matching security rule and the running status.
- **Using broad `any` values by habit.** Compare the intended flow with zones, address objects, and applications.
- **Treating a log action as prevention.** Logging records an event; choose an enforcement action if the requirement is to stop the matched traffic.
- **Adding a broad exemption for one false positive.** Scope exceptions to the verified source, destination, and attack context.
- **Trusting commit completion as runtime proof.** Check IDP status and logs for the actual loaded policy.
:::

:::predict A branch policy proposal includes a broad attack group, but the approved ticket names one public web service and one protected server. A test shows unrelated application traffic enters the candidate rule. Should the operator enable it and rely on the action setting to contain scope?
No. Reconcile rule match criteria with approved traffic scope first. Action controls what happens after a match; it does not narrow an overbroad match. Confirm zones, addresses, application or service context, and intended attack objects, then validate positive and negative test cases.
:::

:::exam-lens Exam focus
- Explain how policies, rulebases, and rules relate.
- Identify match conditions, attack criteria, actions, and notifications in an IPS rule.
- Determine how a permitting security policy directs matching traffic to IDP inspection.
- Distinguish an IPS rule from a narrowly scoped exempt rule.
- Select verification evidence that confirms the policy is operating.
:::

## Summary

- IDP policies group ordered rulebases and rules.
- Rules combine traffic scope, attack criteria, response, and logging.
- A security policy must permit the flow and enable the intended IDP policy.
- Exemptions reduce false positives but should remain specific and reviewable.
- Verify runtime status after commit instead of relying on the commit message alone.
