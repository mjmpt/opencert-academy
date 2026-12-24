---
id: mist-l-7.2
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-7.2]
lang: en
title: "Mist support evidence and Junos read-only checks"
summary: "Collect scoped AP and switch evidence, open a support ticket through current dashboard labels, and avoid treating missing telemetry as proof of hardware failure."
origin: ai-draft
sources:
  - url: https://networkingdocs.hpe.com/documentation/us/en/hardware/ap43/shared-content/topics/task/ap-request-rma.html
    title: "Request an RMA for an AP"
    checked: 2026-12-23
    expect: ["Support Tickets", "I still need to create a ticket", "Utilities", "Send AP Log to Mist"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-poe-interface.html
    title: "show poe interface"
    checked: 2026-12-23
    expect: ["Operational status", "Power consumed", "IEEE PD Detected"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-lldp-neighbors.html
    title: "show lldp neighbors"
    checked: 2026-12-23
    expect: ["Local Interface", "Chassis Id", "System name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An access point in a clinic is offline and staff report a flashing LED. The switch is reachable, but the ticket does not yet include port evidence. The support engineer needs a concise case with the device identity, observed symptom, and safe checks already performed. You will use Junos read-only commands for one physical port, interpret the fields conservatively, and follow the current Mist support flow. Missing LLDP or an empty output is a clue to investigate, not proof that the AP hardware has failed.

## What you need to know

### Build a useful support record

Before opening a case, record the tenant and site, AP name and MAC address, approximate start time with time zone, exact LED behavior, whether the issue affects one or several devices, and the changes immediately before the incident. Keep observations separate from conclusions. “No LLDP neighbor appeared on this port at 09:14” is evidence. “The AP is dead” is a conclusion that needs more evidence.

For an AP RMA request, HPE's current workflow asks for relevant device and diagnostic information. Useful evidence can include the AP MAC address, exact LED blink pattern or a short video, whether the switch sees the AP, PoE status, whether the device obtains an IP address, gateway reachability, and troubleshooting already performed. Include sanitized logs when available. Do not attach unrelated user data or secrets.

### Read-only Junos evidence

On the switch that directly feeds the AP, first confirm the physical interface from the site record or wiring map. Then use supported read-only commands for that one interface:

```junos
show poe interface ge-0/0/12
show lldp neighbors interface ge-0/0/12
```

The Junos command reference documents `show poe interface [interface-name]` and `show lldp neighbors interface <interface-name>`. A platform may not support PoE, and an AP may be connected through an intermediate device. Check the switch model and topology before interpreting the result. Do not change port configuration as part of evidence collection.

For PoE, fields include **PoE Interface**, **Administrative status**, **Operational status**, **Operational status detail**, **Power limit on the interface**, **Power consumed**, **Class of power device**, and **PoE Mode**. Record the values exactly. For LLDP, useful fields include **Local Interface**, **Chassis Id**, **Port info**, and **System name**. A neighbor entry can corroborate that a device is advertising LLDP on the selected link. Absence can result from cabling, an intermediate device, LLDP configuration, a port mismatch, or an offline endpoint. It does not alone identify which cause applies.

### Current Mist ticket path

Open the help menu with `?`, then choose **Support Tickets** and **Create a Ticket**. Select the current ticket type that best matches the problem. The HPE workflow may offer a documentation search first. If it does not resolve the request, use **I still need to create a ticket**. Include a short summary, impacted sites or devices, the incident description, time context, and supporting evidence.

If logs are needed and the AP can still be reached, the AP page provides **Utilities > Send AP Log to Mist**. The documented operation takes about 30 seconds to one minute. Do not reboot the AP during that collection interval. A disconnected or powered-off device may not be able to send logs, so say so in the case rather than claiming that a log was collected.

When hardware replacement may be appropriate, use the support case to document symptoms and request the vendor's assessment. Do not promise that an RMA will be approved from a single PoE or LLDP result. Support can ask for more evidence, and a suspected hardware issue should be compared with power, link, addressing, and site context.

## How it works in practice

The AP at site `sim-clinic-east` is reported offline. The technician confirms switch port `ge-0/0/12` from the wiring record and runs only the two reads above.

**Simulated training output:**

```text
show poe interface ge-0/0/12
PoE Interface             : ge-0/0/12
Administrative status     : Enabled
Operational status        : ON
Operational status detail : IEEE PD Detected
Power limit on the interface: 30.0W
Power consumed            : 7.2W
Class of power device     : 4
PoE Mode                  : 802.3at

show lldp neighbors interface ge-0/0/12
Local Interface : ge-0/0/12
Chassis Id      : 00:11:22:33:44:55
Port info       : eth0
System name     : sim-ap-clinic-07
```

This fabricated example shows PoE reported ON and an LLDP neighbor name. It does not prove that the simulated neighbor is the ticket's AP unless the chassis ID or other inventory identity matches. Nor does PoE ON establish that the AP booted fully or that its management path works. The operational detail should be included exactly and compared with current platform documentation.

Next, confirm the AP identity against Mist inventory. If it is reachable enough to provide logs, use **Utilities > Send AP Log to Mist** and wait for the collection to finish before rebooting. Open `? > Support Tickets > Create a Ticket`, select the appropriate current type, and include the confirmed AP MAC, symptom timeline, exact switch outputs, and any known tests. If the documentation search does not answer the case, select **I still need to create a ticket**. Request support guidance on replacement only after the evidence is attached.

```oca-lab
{
  "id": "mist-l-7-2-ap-support-evidence",
  "type": "branch",
  "title": "Prepare an AP support case",
  "prompt": "An AP is offline. A switch is reachable and the exact port is confirmed. Choose the next evidence-based action.",
  "trademark": "HPE and Juniper are trademarks of Hewlett Packard Enterprise and Juniper Networks. OpenCert Academy is independent and is not affiliated with or endorsed by HPE or Juniper Networks.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "Which check collects useful evidence without changing the switch?",
      "choices": [
        {"label": "Run show poe interface ge-0/0/12 and show lldp neighbors interface ge-0/0/12, then record exact fields", "next": "d2", "verdict": "best", "outcome": "Scoped read-only evidence", "explain": "Both documented Junos commands can inspect one selected interface without changing configuration."},
        {"label": "Disable and re-enable PoE on the port before recording its current state", "verdict": "avoid", "outcome": "Unapproved change", "explain": "That changes service and destroys the initial evidence. Gather the documented read-only output first."},
        {"label": "Run show poe interface on every switch port and assume the AP is the first result", "verdict": "avoid", "outcome": "Scope is ambiguous", "explain": "Use the confirmed physical interface and correlate the returned neighbor identity with inventory."}
      ]
    },
    "d2": {
      "prompt": "The PoE output says ON, but no LLDP neighbor is listed. What should the technician conclude?",
      "choices": [
        {"label": "Record both observations, confirm topology and identity, then include them in the support case", "verdict": "best", "outcome": "Evidence kept separate from diagnosis", "explain": "Missing LLDP alone can have several causes and does not prove hardware failure."},
        {"label": "Declare the AP hardware failed and promise an RMA", "verdict": "avoid", "outcome": "Diagnosis exceeds evidence", "explain": "PoE and LLDP are partial evidence. Support may need identity, LED, IP, gateway, and log details."}
      ]
    }
  }
}
```

## Support evidence checklist

| Evidence item | Example | Why it helps |
|---|---|---|
| Device identity | AP name and MAC from inventory | Ties the case and switch observations to one device |
| Time and symptom | LED description and first failure time | Establishes when and how the issue appears |
| PoE output | Operational status and consumed power | Shows switch-reported power state on the selected port |
| LLDP output | Chassis Id and System name if present | Helps correlate the link neighbor with the AP |
| IP and gateway test | Result, source, and time | Adds management reachability context |
| AP log | Sent through the AP page when available | Gives support device diagnostics; do not reboot during send |

## Common pitfalls

- **Treating a missing LLDP entry as proof of AP hardware failure.** Check interface, topology, LLDP behavior, and identity.
- **Calling PoE ON proof that the AP is healthy.** Power state does not establish boot, management, or service health.
- **Changing the port while gathering evidence.** Keep first observations intact and use the site's change process for remediation.
- **Using a broad or guessed port command.** Confirm the interface and use the documented interface argument.
- **Rebooting during AP log transfer.** Wait for **Send AP Log to Mist** to finish.
- **Stating an RMA is guaranteed.** Submit evidence and let support assess the request.

## Exam focus

Know the current `? > Support Tickets > Create a Ticket` path and the **I still need to create a ticket** step when the documentation search does not resolve the case. Recognize **Utilities > Send AP Log to Mist** and its collection interval. Identify valid scoped Junos reads and fields from PoE and LLDP output. Explain why a missing neighbor or a power indication is evidence to correlate, not a complete hardware diagnosis.

## Summary

A useful support case joins verified AP identity, exact symptom and time, and scoped switch evidence. `show poe interface ge-0/0/12` and `show lldp neighbors interface ge-0/0/12` are read-only checks when run on the relevant Junos switch. Interpret the vendor fields conservatively. Use the current Mist support flow and wait for AP log collection before rebooting. Missing data narrows the investigation; it does not by itself prove failure.
