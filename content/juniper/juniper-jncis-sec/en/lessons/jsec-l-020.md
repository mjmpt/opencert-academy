---
id: jsec-l-020
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-4
lang: en
title: Turning ATP Cloud findings into controlled traffic remediation
summary: Follow an infected-host or command-and-control finding through a deliberate SRX policy action and validation.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/task/atp-cloud-infected-host-configuring.html
  title: Configure the SRX Series Firewall to Block Infected Hosts (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - need to be quarantined from communicating with other devices
  - only when the infected host profile is configured and enabled in a firewall policy
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/atp-cloud-infected-host-overview.html
  title: 'Compromised Hosts: More Information (Juniper Networks)'
  checked: '2026-12-13'
  expect:
  - Block close is valid only for TCP traffic
  - show services security-intelligence statistics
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
A managed service provider receives an ATP Cloud alert that a workstation contacted a command-and-control destination and was later assessed as compromised. The customer asks the network team to contain the workstation without disrupting the rest of the office. The change owner must connect the cloud finding to the right SRX feed, choose an enforceable action, and confirm that the policy is actually matching traffic.
:::

## What you need to know

### Remediation has two stages

ATP Cloud supplies detection and threat information. The SRX Series Firewall applies enforcement according to its security-intelligence profile and security policy configuration. A host appearing in an ATP Cloud portal is not equivalent to a firewall quarantine. The operational path includes a cloud finding, inclusion in the relevant feed, feed delivery to the SRX, a configured profile, a policy that invokes it, and traffic that matches the policy. If one link is absent, the alert may be visible while traffic continues.

An infected-host feed represents local devices that ATP Cloud assesses as potentially compromised. Juniper documents the feed as a list of hosts that need to be quarantined from communicating with other devices. The feed is downloaded to an SRX only when the infected-host profile is configured and enabled in a firewall policy. This is a key dependency for troubleshooting. A feed may be healthy in the portal but not consumed at the edge because the SRX policy is incomplete.

C&C indicators represent remote destinations associated with command and control. A policy can evaluate outbound attempts to those destinations. Infected-host indicators identify local systems and can inform enforcement for traffic to and from the affected host. Keep these functions distinct. Blocking a known bad destination reduces communication to that destination. Quarantining a compromised source host limits its broader ability to communicate while responders investigate.

### Actions and traffic behavior

ATP Cloud presents host threat information and recommends that administrators use security policies to enforce actions. The selected action needs to match the response goal. A drop action silently discards matching traffic. A close action terminates a matching TCP session. Juniper notes that block close is valid only for TCP; non-TCP traffic uses block drop even if block close is configured. This distinction matters when interpreting logs or testing a remediation policy with ICMP or UDP.

Policy scope is as important as action. A narrowly scoped policy can contain one infected host or a defined category without blocking unrelated clients. A broad source or destination match can produce an outage. Confirm zones, direction, address family, application match, policy order, and default behavior in the actual deployment. The ATP Cloud documentation provides configuration examples, but an example profile name or threat threshold should not be copied without matching the local design and current Junos syntax.

Some workflows support allowlisting, manual inclusion, or investigation status updates in the portal. These actions change how a host appears in or is handled by the infected-host feed. An operator should not use an allowlist simply to clear an alert from a dashboard. First establish whether the finding is a false positive, whether a system is remediated, and which change owner has authority to release the host. A host can remain listed until an administrator investigates and determines it is safe.

### Validation and safe release

Validation must show both that the expected data reached the device and that the policy applied the intended outcome. Juniper documents `show services security-intelligence statistics` as a quick report of processed sessions and action counts. It also documents `show security dynamic-address category-name Infected-Hosts` to inspect the installed infected-host list. These views answer different questions. One reports policy processing; the other shows the host addresses in the dynamic category.

An incident record captures the host, investigation status, feed inclusion, affected firewall, policy, observed action, and timestamp. If the host is a false positive or has been cleaned, the responder should confirm the investigation result and release criteria before changing feed inclusion. Removing an indicator before containment and endpoint remediation are complete can restore the attacker's path.

| Response choice | What it targets | Validation evidence | Operational concern |
|---|---|---|---|
| Block C&C destination | Outbound communication to a known remote indicator | C&C feed state, policy match, session log | Other command channels may remain |
| Block infected host | Traffic associated with a local compromised host | Infected-host list and profile statistics | Can interrupt legitimate host services |
| Permit or allowlist a host | A known exception or resolved case | Approved exception and updated feed state | Can suppress future protective enforcement |
| Investigate without release | Uncertain or active incident | Host details, endpoint evidence, owner decision | Keep containment until release criteria are met |

## How it works in practice

A workstation at `192.0.2.45` appears as an infected host after repeated C&C detections. The address here is reserved for documentation examples. The operations engineer checks the ATP Cloud Hosts view, confirms the correct customer and host record, and records the incident number. The engineer then checks whether the SRX has the host in the `Infected-Hosts` dynamic category and whether the infected-host profile is attached to the intended firewall policy.

The review can proceed as follows:

1. Confirm that the host is still marked for inclusion in the infected-host feed and review its threat and investigation details.
2. Confirm that the SRX has received the feed entry with `show security dynamic-address category-name Infected-Hosts`.
3. Confirm that the profile is enabled in the policy for the correct traffic direction and zones.
4. Review the policy's configured action. Use a scoped block action that matches the incident containment objective.
5. Generate or observe an authorized test flow from the affected host, then inspect policy logs and `show services security-intelligence statistics`.
6. Confirm containment with the endpoint team and record whether a C&C destination rule also needs to remain in place.

If the configured action is block close, test the expected behavior with TCP. Do not conclude that the rule failed because an ICMP probe was dropped rather than gracefully closed. Juniper's documented behavior is that non-TCP traffic is block dropped even when block close is configured. For UDP and ICMP, explain the observed behavior using the protocol-specific limitation.

The host is not released merely because traffic counters increased. Verify that the counter corresponds to the relevant profile and policy, that the flow was generated by the correct source, and that logs identify the expected action. When remediation is complete, the incident owner can update the investigation status and feed handling according to approved procedure. The network operator should verify the resulting feed and policy state after the change. A release must have a reason, approver, and time so later responders can understand why the host was permitted.

For a C&C-only event without a confirmed compromised local host, the network team can still block the remote indicator according to policy. This narrows the intervention to the known destination while endpoint investigation continues. If evidence later supports host compromise, the team can add infected-host containment. Choosing the smaller effective control reduces collateral disruption while preserving a path to stronger response when the evidence warrants it.

:::warning Common pitfalls
- **Assuming the portal alert performs quarantine.** Check feed delivery and the SRX policy that consumes it.
- **Confusing a malicious destination with an infected source.** Use the correct category and scope for each condition.
- **Expecting block close to apply to every protocol.** It is TCP-only; non-TCP traffic is block dropped.
- **Testing the wrong policy path.** Verify zones, direction, address, ordering, and profile association.
- **Removing a host as soon as the alert is inconvenient.** Require investigation evidence and an approved release decision.
- **Treating a counter as complete proof.** Pair statistics with the dynamic category, policy logs, and a controlled flow.
:::

:::exam-lens Exam focus
- Trace a cloud infected-host assessment to SRX enforcement.
- Distinguish blocking a C&C destination from containing an infected local host.
- Recognize the profile and policy dependency for downloading the infected-host feed.
- Select a response action that matches traffic type and containment scope.
- Validate feed installation and policy processing with the appropriate operational evidence.
:::

:::predict An ATP Cloud infected-host alert appears, but the SRX dynamic category does not contain the workstation address. The policy includes an infected-host profile. Can the team report that the workstation is quarantined based only on the portal alert and policy attachment?
No. Confirm that the infected-host entry is delivered to the SRX and that the relevant policy processes the affected traffic. The profile attachment is a prerequisite for feed use, while the portal alert represents detection evidence. Validate the installed dynamic address, policy statistics, and logs with an authorized flow before declaring containment.
:::

## Summary

- ATP Cloud detection and SRX enforcement are related but separate steps.
- The infected-host feed reaches an SRX only when its profile is enabled in a firewall policy.
- A C&C block targets a destination, while infected-host remediation targets a local system.
- Block close applies only to TCP. Non-TCP traffic uses block drop.
- Validate installed indicators, policy processing, and observed logs before closing an incident.
- Release a host only through an evidenced, approved remediation decision.
