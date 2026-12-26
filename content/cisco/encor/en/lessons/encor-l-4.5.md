---
id: encor-l-4.5
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-4.5]
lang: en
title: "Cisco Catalyst Center for configuration, monitoring and management workflows"
summary: "Catalyst Center inventories devices and models sites for managed networks. Templates apply consistent configuration to device groups with variables. Assurance monitoring triages health while devices prove mechanism locally. Compliance reports expose configuration drift against golden intent. Traditional CLI remains for exceptions and out of scope devices."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc6241.txt
    title: "RFC 6241, Network Configuration Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Network Configuration Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8040.txt
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-12-10
    expect: ["RESTCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc3411.txt
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks (IETF)"
    checked: 2026-12-10
    expect: ["Simple Network Management Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An enterprise with nine hundred switches applies configuration changes by logging in to each device. Audits find three different SSH settings, two SNMP community patterns and one dormant local account on a closet switch. The operations director adopts Cisco Catalyst Center, formerly Cisco DNA Center, to inventory devices, push templates, monitor health and automate recurring wireless and wired workflows. The engineer must explain which tasks move to the controller, which device functions remain local and how traditional CLI work coexists during adoption.
:::

## What you need to know

### Catalyst Center centralizes lifecycle tasks

Cisco Catalyst Center is a management platform for campus and branch networks that inventories devices, provisions configuration through templates and workflows, monitors health and supports design modeling for sites and fabrics. Device discovery and inventory establish the managed set. Design settings define reusable site profiles. Provisioning workflows push role based configuration to switches, routers and wireless controllers. Assurance views collect telemetry, health scores and event information for troubleshooting. The exam expects that functional grouping: configuration application, monitoring and management through traditional and newer workflows. The controller does not replace the device forwarding plane. A switch continues to forward locally from its running configuration even if the management platform becomes unavailable, although new changes and visibility depend on controller reachability. That limit belongs in every design answer. Centralization improves consistency and auditability while concentrating change risk, so template testing and staged deployment remain professional requirements rather than optional ceremony

### Templates and workflows replace repeated CLI edits

A configuration template encodes reusable device settings for a role, such as access switch SSH hardening, SNMPv3 parameters, syslog destinations and interface descriptions. Variables supply site specific values such as VLAN identifiers, IP addressing and device hostnames. Provisioning applies resolved templates to device groups and records success or failure per device. Compliance checks compare running configuration against intended golden settings and report drift. Day N operations then use workflows for tasks such as software image distribution, certificate related steps and device replacement. The exam contrast is with manual per device CLI, where the same hardening sequence can be typed correctly on ten devices and incorrectly on the eleventh. Template discipline does not remove IOS XE knowledge. Engineers still read template generated configuration, interpret commit failures and understand the underlying commands. A template that embeds a wrong interface name fails consistently at scale, which is why pilot groups and preview diffs belong in the workflow. Consistency is a benefit only when the template content is correct

### Monitoring through assurance and device telemetry

Monitoring workflows aggregate device health, client health, interface state and application visibility data into views an operator can search by site, device or client. Telemetry sources can include SNMP polling, syslog streams, streaming telemetry and flow records depending on design and licensing. Assurance issue correlation links a client complaint to device, RF or path evidence so the operator starts from impact rather than raw logs on one switch. The exam-level expectation remains descriptive: Catalyst Center is used to monitor and manage the network, with newer AI assisted workflows described in the next lesson of this objective pair. Students should not claim that a dashboard replaces interface counters or packet captures. Dashboards direct attention. Device CLI and protocol output prove mechanism. A health score that drops for a switch prompts counter and syslog checks on that switch. That two stage habit, controller for triage and device for proof, is the operational pattern the scenario expects. Monitoring design also inherits the earlier SNMP and syslog lessons through device reachability, credentials and time synchronization requirements

### Traditional workflows remain during adoption

No large estate converts every device on one weekend. Traditional CLI and configuration management continue for unsupported devices, emergency changes and platforms outside the controller scope. Coexistence needs a clear ownership rule: devices managed by Catalyst Center receive changes through templates unless an emergency exception is recorded and reconciled afterward. unmanaged devices remain in the manual process with their own audit cadence. Generator or template exports can document intended state for review even before enforcement expands. Exam stems signal traditional workflows with per device login language and signal controller workflows with template, inventory, assurance or provisioning language. The correct descriptive answer often accepts both with a scoped boundary. A blanket claim that Catalyst Center configures every network device or that CLI becomes forbidden misstates deployment reality. The blueprint wording says the platform is used to apply configuration, monitoring and management using traditional and AI powered workflows, which implies coexistence rather than replacement absolutism. Naming the scope of each workflow is the precise answer habit

## How it works in practice

The pilot provisions twelve access switches from a hardening template and checks compliance. The Catalyst Center workflow evidence below is paired with IOS XE verification on one pilot device.

```text
Template: ACCESS-HARDEN v3 (pilot group PILOT-12)
  Variables: hostname, management VLAN, syslog server
  Preview diff: ssh version 2, snmpv3 group NETOPS, login banner
  Result: 12 succeeded, 0 failed, compliance 100 percent
PILOT-SW12# show run | section line vty
line vty 0 4
 transport input ssh
 logging synchronous
 login local
PILOT-SW12# show snmp user
User name     EngineID          Auth Protocol  Priv Protocol
NETOPS        remote              SHA            AES128
```

The paired evidence shows the two stage habit working. The controller record proves that the template resolved variables and committed successfully on all twelve pilot devices. The device output proves the resulting local state: VTY access limited to SSH with local login and an SNMPv3 user using authentication and privacy protocols. Compliance reporting then gives the audit team a repeatable check instead of a one time memory that hardening was applied. When a thirteenth device later appears with telnet enabled, compliance drift identifies it without a manual estate wide login tour.

The rollout plan keeps emergency CLI access documented as an exception path. An operator who changes a pilot switch by hand must reconcile the device back to template intent or update the template through review. That rule prevents the controller and the CLI from becoming two competing sources of truth. The exam expects the descriptive version of the same rule: Catalyst Center applies configuration and monitoring at scale, while device level knowledge remains necessary to verify templates and handle exceptions.

### Comparison

| Workflow family | Controller contribution | Device remains responsible for |
| --- | --- | --- |
| Inventory and design | Device catalog, site model and role assignment | Forwarding packets from live configuration |
| Template provisioning | Resolved configuration pushed to device groups | Executing and storing the running configuration |
| Assurance monitoring | Health views, issues and client correlation | Generating counters, logs and telemetry locally |
| Compliance audit | Drift reports against golden intent | Retaining the actual command state on disk |

:::warning Common pitfalls
- Pushing an untested template to the full estate and scaling one typo to every access switch.
- Claiming the controller forwards user traffic when devices forward from local configuration.
- Treating a dashboard health score as proof of a Layer 2 or routing mechanism.
- Letting emergency CLI changes drift away from template intent with no reconciliation step.
- Assuming every legacy device joins the controller scope without inventory or credential checks.
:::

:::exam-lens Exam focus
- Name Catalyst Center roles in inventory, provisioning, monitoring and compliance.
- Separate controller template intent from device running configuration proof.
- Describe traditional CLI coexistence with scoped ownership and reconciliation.
- State the availability limit: local forwarding continues, changes and visibility depend on reachability.
:::

:::predict A template reports success for 18 switches, but the ticket covers 20 and two inventory records are stale. What evidence separates execution failure from omitted targets?
Compare the intended target set with task logs, last-seen status, and device configuration for reachable targets.
:::

## Case review and decision evidence

A scheduled template reports success on 18 distribution switches, but the change ticket lists 20. The dashboard shows two devices with stale inventory timestamps and no current task result. One explanation is that the template failed on those two devices; another is that they were unreachable or excluded before execution. Distinguish these by checking the workflow target set, task log, device last-seen time, and resulting configuration on a reachable sample. A green workflow summary describes completed tasks, not automatically the complete intended fleet. Validate rendered variables and device role before expanding a template across sites. A shared template can reduce drift, but an incorrect interface value can also replicate consistently. Compare intended values with a known-good device and use a staged group. Confirm change records, rollback steps, and post-change operational state, including routing adjacency and interface errors where relevant. Traditional CLI remains useful for a bounded diagnostic or an emergency, but unrecorded edits create divergence from the controller source of truth. Reconcile such edits through the approved workflow after service is stable.

A controller task status is evidence about execution, not evidence that every intended device was included or that the resulting service works. Tie the target inventory to post-change device state.

## Summary

- Catalyst Center inventories devices and models sites for managed networks.
- Templates apply consistent configuration to device groups with variables.
- Assurance monitoring triages health while devices prove mechanism locally.
- Compliance reports expose configuration drift against golden intent.
- Traditional CLI remains for exceptions and out of scope devices.
