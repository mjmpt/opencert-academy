---
id: sscp-l-6.7
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.7]
lang: en
title: "Securing and monitoring Internet of Things devices"
summary: "IoT inventory identifies devices, owners, data flows and update paths before controls are set. Weak defaults, unpatchable firmware and cloud dependencies create the main IoT risks. Segmentation confines limited devices to narrow paths with no general network reach. Monitoring watches device behaviour because many IoT endpoints cannot run agents. Lifecycle ownership covers procurement checks, credential changes, updates and disposal."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/213/final
    title: "NIST SP 800-213, IoT Device Cybersecurity Guidance (NIST)"
    checked: 2026-12-10
    expect: ["IoT Device Cybersecurity Guidance for the Federal Government"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines on Firewalls and Firewall Policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A warehouse installs temperature sensors, badge readers and camera units from three vendors, all joining the same network as office laptops. Months later sensors report to a vendor cloud over plain factory credentials, cameras phone home to unexpected addresses, and nobody knows which devices still receive updates. The operations manager wants the sensing benefits without giving constrained devices a route into office systems. This lesson covers IoT inventory, hardening by procurement, segmentation and behavioural monitoring for devices that cannot protect themselves.
:::

## What you need to know

### IoT inventory and risk profile

Internet of Things devices sense, actuate or record in the physical world: sensors, cameras, badge readers, building controls, medical adjuncts and industrial controllers. Their risk profile differs from laptops. Many ship with default credentials, limited patching, obscure update paths and cloud management dependencies. They may hold sensitive data such as video, locations, health readings or access events. Inventory must capture device type, owner, location, firmware version, management path, data sent, vendor cloud dependency and support horizon. Discovery scans plus procurement records plus physical walks find devices nobody registered, such as a visiting contractor sensor left behind. Each device class then gets a risk rating based on data sensitivity, network reach and physical safety impact. Exam stems signal IoT risk with factory passwords, unknown cloud calls or unsupported firmware. The first remedy is an owned inventory, because controls cannot be assigned to devices that official records deny exist.

### Procurement and hardening requirements

Security starts at purchase. Procurement requirements should demand unique credentials per device with forced change at setup, signed firmware updates, vulnerability disclosure practices, encryption for management and data paths, a stated support period, and a secure decommissioning method. Factory defaults shared across a product line fail the moment manuals publish them. Management interfaces must authenticate strongly, disable unused services, and avoid exposing web panels to general networks. Physical access matters because many devices lack tamper alarms, so ports and reset buttons need awareness in placement decisions. Vendors promising cloud convenience must disclose what data leaves the site, to which regions, and under what retention. Exam answers should shift left to procurement terms where fleets are involved. Hardening a thousand default credential devices one by one is less reliable than refusing to buy the next thousand.

### Segmentation for constrained devices

IoT devices usually need narrow paths: sensors report to a collector, cameras stream to a recorder, controllers accept commands from a management service, and almost nothing needs to browse office shares or the general internet. Dedicated device networks, VLANs and firewall rules enforce those flows with default deny elsewhere. Vendor cloud dependencies complicate outbound rules and deserve explicit destination lists with review when vendors change endpoints. Local breakout versus central recording choices affect privacy and resilience. Safety related devices need special care, because aggressive blocking can break physical processes, so changes go through operational testing and change windows. Exam stems plant IoT devices on user networks reaching sensitive servers. The correction segments device classes first, then permits only documented flows. A sensor needing to reach a collector never needs the finance database, whatever the vendor installation guide assumes.

### Monitoring devices that cannot run agents

Most constrained devices cannot run endpoint agents, so network behaviour becomes their telemetry. Baselines capture normal destinations, volumes, schedules and update windows. Deviations such as new countries contacted, sudden scanning, unusual outbound volume or management logins at odd hours trigger investigation. Flow records, DNS queries, proxy logs and device gateway logs feed that monitoring. Firmware and configuration audits at intervals catch drift and missed updates where devices support reporting. Physical tamper reports and missing device alerts join technology monitoring. Alert tuning needs operational context, because a firmware rollout legitimately changes destinations fleet wide. Exam answers should monitor behaviour from the network, reconcile alerts with maintenance windows, and keep an updatable inventory. IoT fleets fail silently by design, reporting happily to attackers who inherited the default password. Behavioural watching is the compensating sense organ.

## How it works in practice

The warehouse inventories devices and segments each class. The extract below shows the resulting flow rules and monitoring checks.

```text
IoT segmentation extract, warehouse devices
Inventory classes found: temperature sensors, badge readers, cameras, vendor gateway
Network design:
  Sensors -> collector VLAN on report port only, no office or internet paths except vendor update window
  Badge readers -> access controller only, events forwarded to security log platform
  Cameras -> recorder and viewing workstations by named application path
  Vendor gateway -> approved vendor cloud destinations listed in firewall object
Monitoring checks weekly:
  New destination addresses per device class reviewed against vendor list
  Outbound volume anomalies and after hours management logins investigated
  Firmware versions compared with support status, unsupported units isolated
Defaults audit: every device credential unique, factory accounts disabled, evidence filed
```

Segmentation turned vague worry into enforceable flows. Each device class kept the paths its function requires and lost general reachability, while the vendor cloud dependency became an explicit reviewed destination list instead of silent trust. Behavioural monitoring watches what agents cannot, reconciled with update windows so legitimate change does not hide real anomalies. For the exam, inventory first with owners and firmware, buy securely with credential and update duties, segment by device class, and monitor network behaviour. Constrained devices need networks designed around their limits.

### Comparison

| IoT control | Device reality | Warehouse application |
| --- | --- | --- |
| Inventory | Devices arrive operated by vendors and projects | Owner, firmware and data classification per unit |
| Procurement terms | Defaults persist through fleets | Unique credentials, signed updates, support period required |
| Segmentation | Devices need narrow fixed flows | Sensors to collector only, cameras to recorder only |
| Behaviour monitoring | No room for endpoint agents | Destination and volume baselines per device class |
| Lifecycle response | Unsupported firmware stays silent | Isolate or replace at support end with owner decision |

Inventory ownership, procurement duties, narrow segmentation and network behaviour monitoring compensate for devices that cannot protect themselves.

:::predict A facilities team wants a smart meter kept online after vendor support expires. It reports readings every 15 minutes and has no documented owner. Which evidence should the security team request?
Identify the accountable owner, supported replacement date, required destinations and current software status. Review the consequence of a missed reading with facilities. If temporary operation is approved, document the restricted network paths, monitoring and exception expiry. Confirm that representative readings still reach the collection service after controls are applied. A regular reporting interval shows the device is active, but cannot establish supportability or acceptable residual risk.
:::

```oca-lab
{
  "id": "sscp-6.7-review",
  "type": "branch",
  "title": "Review a meter exception",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The meter needs one collector. A proposed rule allows access to all office systems. What scope should be reviewed?",
      "choices": [
        {
          "label": "Limit the proposal to the documented collector flow and verify reporting.",
          "verdict": "best",
          "outcome": "The review links access to a business requirement.",
          "explain": "The collector provides a specific destination for the required readings.",
          "next": "second"
        },
        {
          "label": "Approve the office segment because facilities manages it.",
          "verdict": "avoid",
          "outcome": "Unnecessary paths remain available.",
          "explain": "Administrative ownership alone does not justify every destination."
        }
      ]
    },
    "second": {
      "prompt": "The replacement is delayed past the exception date. What should happen next?",
      "choices": [
        {
          "label": "Remove the expiry date from the ticket.",
          "verdict": "avoid",
          "outcome": "The record no longer reflects the approval.",
          "explain": "Changing a date cannot authorize continued exposure."
        },
        {
          "label": "Route updated risk and monitoring evidence to the authorized owner for a new decision.",
          "verdict": "best",
          "outcome": "Continued operation requires an explicit decision.",
          "explain": "The earlier approval had a defined end date."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Joining sensors and cameras to the office network with general reachability.
- Leaving factory default credentials in place because devices seem unimportant.
- Trusting vendor cloud destinations without an explicit reviewed list.
- Waiting for endpoint agents on devices that cannot run them.
- Ignoring support end dates until unpatchable devices remain safety critical.
:::

:::exam-lens Exam focus
- Inventory IoT devices with owners, firmware, data flows and cloud dependencies.
- Set procurement duties for credentials, signed updates, encryption and support periods.
- Segment device classes to narrow documented flows with default deny elsewhere.
- Monitor network behaviour baselines for destinations, volumes and logins.
- Replace or isolate unsupported devices at lifecycle end with owner decisions.
:::

## Summary

- IoT inventory identifies devices, owners, data flows and update paths before controls are set.
- Weak defaults, unpatchable firmware and cloud dependencies create the main IoT risks.
- Segmentation confines limited devices to narrow paths with no general network reach.
- Monitoring watches device behaviour because many IoT endpoints cannot run agents.
- Lifecycle ownership covers procurement checks, credential changes, updates and disposal.
