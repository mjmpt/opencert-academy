---
id: ccna-l-5.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.3]
lang: en
title: "Network management approaches: device-based, cloud-based, controller-based, automation and infrastructure as code"
summary: "How networks are managed, from box-by-box CLI to cloud dashboards, controllers, automation and declarative infrastructure as code, with northbound and southbound APIs, NETCONF, RESTCONF and YANG."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, Network Configuration Protocol (NETCONF) (IETF)"
    checked: 2026-11-25
    expect: ["NETCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8040
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-11-25
    expect: ["RESTCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8199
    title: "RFC 8199, YANG Module Classification (IETF)"
    checked: 2026-11-25
    expect: ["YANG"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retail chain manages 300 stores, each with a router, two switches and three access points. Today engineers SSH into each device to make changes. Last quarter a new VLAN for payment terminals took two weeks to roll out, two stores were missed, and one store got a typo that took its tills offline for a morning. The IT director asks the network team to compare four options before the next budget meeting: a cloud-managed platform, an on-premises controller, an automation toolchain, and infrastructure as code with configurations stored in Git. You write the comparison.

## What you need to know

### Five management approaches

| Approach | How it works | Strengths | Weaknesses |
|---|---|---|---|
| **Device-based** | CLI or web GUI on each device, one at a time | Full control, nothing extra to run | Slow at scale, configuration drift, human error |
| **Cloud-based** | Devices connect to a vendor's cloud dashboard, for example Cisco Meraki | Fast rollout, zero-touch provisioning, central view from anywhere | Depends on internet access and the vendor; less low-level control; subscription cost |
| **Controller-based** | An on-premises or private controller, for example Cisco Catalyst Center, manages devices with central policies | Central policy, assurance, analytics, inventory | The controller is a critical system to run and protect |
| **Automation-based** | Tools and scripts, such as Ansible or Python, push changes over SSH or APIs | Repeatable, fast, fewer manual mistakes | Needs skills, testing and source control |
| **Infrastructure as code (IaC)** | The desired state lives in version-controlled files and a pipeline applies it | Peer review, history, rollback, consistency | Process change; a bad change spreads fast if review is skipped |

These approaches combine. A team can use a controller and drive it from an IaC pipeline through the controller's API.

### Controller architecture

A controller sits between people and devices:

- **Northbound APIs** let applications, scripts and dashboards talk to the controller, usually as REST APIs over HTTPS.
- **Southbound APIs** let the controller talk to devices, using protocols such as NETCONF, RESTCONF, SSH CLI and SNMP.

The controller turns a policy, such as "payment VLAN in every store", into device configuration and checks the result.

### Model-driven programmability

Traditional automation sends CLI text and parses CLI output, which breaks when output formats change. Model-driven interfaces exchange **structured data** described by **YANG** models.

| Protocol | Transport | Encoding | Notes |
|---|---|---|---|
| **NETCONF** | SSH | XML | Operations such as get-config and edit-config; supports candidate configurations and validation on platforms that offer them |
| **RESTCONF** | HTTPS | JSON or XML | REST style: GET, POST, PUT, PATCH, DELETE on YANG-defined resources |

**YANG** is a data modeling language. A YANG model describes, for example, what an interface configuration contains and which values are valid. Vendors publish native models, and standards bodies publish common models.

### Imperative and declarative

- **Imperative**: you list the steps. "Create VLAN 40, name it, add it to the trunk."
- **Declarative**: you describe the end state. "VLAN 40 named PAY exists and is allowed on the uplink." The tool works out the steps and changes nothing if the state already matches.

IaC is usually declarative and **idempotent**: applying the same files twice gives the same result.

### Infrastructure as code workflow

1. The desired state lives in a Git repository, for example YAML files per site.
2. A change is proposed as a pull request.
3. Automated checks validate syntax and policy, and a colleague reviews it.
4. After approval, a pipeline applies it, often to a test site first.
5. The repository history shows who changed what and when, and a revert rolls it back.

### Configuration drift

Drift is the slow gap that opens between how devices should be configured and how they really are. An engineer fixes one switch by hand during an outage and forgets to record it, or a store is skipped in a rollout. Device-based management makes drift likely, because nothing compares devices with a standard. Controllers, automation tools and IaC pipelines can all compare the running configuration with the intended state and report or correct the difference. Regular drift reports turn hidden differences into tickets before they cause the next outage.

## How it works in practice

### Enabling programmable interfaces on IOS XE

```text
netconf-yang
restconf
ip http secure-server
```

`netconf-yang` starts the NETCONF agent, and `restconf` with the HTTPS server enables RESTCONF. Access still needs a user with the right privilege, through local accounts or AAA.

### A RESTCONF read

```text
GET https://10.10.1.1/restconf/data/ietf-interfaces:interfaces/interface=GigabitEthernet1
Accept: application/yang-data+json
```

The reply is JSON with the interface's name, description and enabled state, ready for a script to use without parsing CLI text.

### The comparison for the director

```text
Need                               Device  Cloud  Controller  Automation  IaC
Roll out a VLAN to 300 stores fast  no      yes    yes         yes         yes
Zero-touch new store deployment     no      yes    yes         partial     partial
Review and history of every change  no      partial partial    partial     yes
Works if the internet link is down  yes     limited yes        yes         yes
Low-level troubleshooting           yes     limited yes        yes         n/a
```

The team recommends a central platform (cloud or controller) for zero-touch store deployment and assurance, with IaC on top so every change goes through review and has a history. Device CLI remains for troubleshooting. The payment VLAN rollout becomes one reviewed change applied to all stores in a single maintenance window.

## Common pitfalls

- **Confusing northbound and southbound.** Northbound faces applications; southbound faces devices.
- **Mixing up NETCONF and RESTCONF transports.** NETCONF uses SSH; RESTCONF uses HTTPS.
- **Thinking IaC is just scripts.** IaC means version-controlled desired state with review and repeatable application.
- **Ignoring dependencies of cloud management.** Devices need a path to the cloud for management changes.
- **Skipping review in a pipeline.** Automation applies a mistake to every site at once.

## Exam focus

- Describe device-based, cloud-based, controller-based, automation-based and IaC management.
- Compare their strengths and weaknesses for a scenario.
- Explain northbound and southbound APIs in a controller architecture.
- Recognize NETCONF, RESTCONF and YANG and their transports.
- Distinguish declarative from imperative approaches and explain idempotency.

## Summary

- Device-based CLI does not scale; central and automated approaches reduce errors and time.
- Cloud-based management uses a vendor dashboard; controller-based uses an on-premises controller.
- Controllers expose northbound APIs to applications and use southbound protocols to devices.
- NETCONF over SSH and RESTCONF over HTTPS exchange structured data defined by YANG.
- Infrastructure as code keeps desired state in version control with review, history and rollback.
