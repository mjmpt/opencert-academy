---
id: encor-l-4.3
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-4.3]
lang: en
title: "SPAN, RSPAN and ERSPAN packet capture configuration"
summary: "SPAN copies selected source traffic to a dedicated monitor port. RSPAN carries copies in a reserved VLAN across trunk links. ERSPAN encapsulates copies in GRE across routed networks. Destination capacity and filters decide whether a capture proves absence. Session records must name source, filter, destination and collection window."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc3176.txt
    title: "RFC 3176, sFlow: A Method for Monitoring Traffic (IETF)"
    checked: 2026-12-10
    expect: ["sFlow"]
  - url: https://www.rfc-editor.org/rfc/rfc3954.txt
    title: "RFC 3954, Cisco Systems NetFlow Services Export Version 9 (IETF)"
    checked: 2026-12-10
    expect: ["NetFlow Services Export Version 9"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A voice gateway intermittently drops registration packets that never appear in syslog and SNMP shows clean interfaces. The engineer needs wire evidence at the access switch without disconnecting users or installing a hardware tap during business hours. The plan uses a local SPAN session to a monitor port for initial capture, then considers RSPAN across trunks and ERSPAN toward a remote analyzer for a follow up window. The lesson must state what mirroring cannot fix and how session filters keep capture files readable.
:::

## What you need to know

### SPAN mirrors selected traffic to a monitor port

Switched Port Analyzer, SPAN, copies frames from source ports or VLANs to a destination monitor port where an analyzer connects. The destination port is dedicated to capture traffic and should not carry normal user endpoints. Source selection can be a physical port, a port channel or a VLAN. Direction choices include received traffic only, transmitted traffic only or both. Packet selection can narrow capture by VLAN, encapsulation or other platform filters. The operational value is visibility without altering the production path: users keep forwarding normally while a copy goes to the analyzer. The limit follows directly. A destination port that lacks capacity for the copied rate drops copies without affecting production forwarding, so missing packets in a capture do not prove missing packets on the wire. Analyzer placement and destination capacity are therefore part of capture validity. Exam stems that describe clean production counters but incomplete captures often test destination saturation rather than a forwarding fault. Naming that limit in the ticket protects the investigation from a false conclusion

### RSPAN carries copies across VLAN trunks

Remote SPAN extends the copy across intervening switches by placing copied traffic into a dedicated remote span VLAN that crosses trunk links. The source switch sends selected frames into the RSPAN VLAN, transit switches forward only that VLAN tagging context and the destination switch delivers copies to its monitor port. The RSPAN VLAN must be reserved for mirroring, carried consistently on trunks and kept free of normal access ports. Failure modes follow the extra path: a trunk that blocks the RSPAN VLAN breaks remote delivery while local capture still works, and mixing user traffic into the RSPAN VLAN creates confusing captures plus security exposure. Exam questions contrast local and remote scope through placement language. Traffic sourced and analyzed on one switch points toward SPAN. Traffic sourced on one switch and delivered through trunks to another points toward RSPAN. The verification rhythm checks source configuration, RSPAN VLAN trunk carriage and destination session state in that order. Skipping the trunk carriage check produces the classic remote capture that never starts despite a valid source statement

### ERSPAN carries copies across routed networks

Encapsulated Remote SPAN wraps copied frames in GRE IP packets so capture traffic can cross routed Layer 3 boundaries toward a remote analyzer. The source switch gains routed reachability to the analyzer instead of depending on a trunk VLAN path. ERSPAN sessions define source traffic, destination IP address and session identifiers that platforms use to separate concurrent captures. That routed flexibility explains ERSPAN use across buildings and data centers. The tradeoffs are encapsulation overhead, MTU budget on the capture path and policing or routing policy on intermediate networks. A capture path that drops large copied frames can bias analysis toward small packets, so destination delivery evidence matters as much as source health. Exam stems signal ERSPAN with routed distance between source switch and analyzer. RSPAN signals trunk distance inside a Layer 2 domain. SPAN signals one switch. Those placement signals are the reliable discriminator and should be read before any command syntax is considered. The objective asks students to configure all three, so the routing between source frames and analyzer is the conceptual core of the selection

### Filters and session hygiene keep captures usable

Useful captures are narrow. Source direction, VLAN selection and analyzer filters should reflect the hypothesis: registration packets between the gateway and its call manager during the fault window. Capturing both directions on a busy trunk without filters creates files too large to inspect and can saturate the destination port. Session hygiene follows a fixed rhythm: inspect existing sessions before creating a new one, name sessions meaningfully where platform syntax allows, verify source and destination state, capture for a bounded window, stop the session state that is no longer needed and document the capture point in the ticket. Authorization also matters because mirrored traffic can contain sensitive application data. Capture access should be limited to operators with a ticket reason and capture files should be retained according to policy. Exam options that propose mirroring an entire production core indefinitely describe neither safe operations nor valid troubleshooting. The professional answer pairs a named source, a sized destination and a bounded collection window with the evidence question the capture must answer

## How it works in practice

The voice gateway fault is captured first on the local access switch with a filtered SPAN session to the analyzer port. The IOS XE fragments show source selection, destination assignment and session verification.

```text
ACCESS1(config)# monitor session 1 source interface Gi1/0/10 both
ACCESS1(config)# monitor session 1 filter vlan 40
ACCESS1(config)# monitor session 1 destination interface Gi1/0/48
ACCESS1# show monitor session 1
Session 1
---------
Type   : Local Session
Source Ports   : Gi1/0/10
Destination Ports: Gi1/0/48
  Encapsulation : Native
  Ingress: Disabled
ACCESS1# show monitor session 1 detail | include State
```

The session output confirms the capture point precisely. Source traffic from the gateway port is copied to analyzer port Gi1/0/48, filtered to voice VLAN 40, while production forwarding on Gi1/0/10 continues unchanged. During the fault window the analyzer shows registration retries that never reach the call manager VLAN interface, which converts a vague voice complaint into a routed path question. The capture also records its own limit: destination counters show no copy drops during collection, so the absence of manager replies in the file is meaningful evidence rather than capture loss.

The follow up plan chooses ERSPAN for the next window because the analyzer team sits in another building across routed core links. RSPAN would require reserving and trunking a capture VLAN across that path, while ERSPAN can deliver to the remote analyzer over routed reachability with an MTU check on the capture path. The ticket records session numbers, source ports, filters, capture windows and analyzer file names for both stages. That record lets the next engineer reproduce the exact observation point instead of capturing a different segment and drawing a different conclusion from a different vantage.

### Comparison

| Method | Copy path | Choose when |
| --- | --- | --- |
| SPAN | Source port to monitor port on one switch | Analyzer sits on the same switch |
| RSPAN | Copies travel in a dedicated VLAN over trunks | Analyzer is on another switch in the Layer 2 domain |
| ERSPAN | Copies encapsulated in GRE over routed paths | Analyzer is across Layer 3 boundaries |
| Flow export | Conversation records sent to a collector | Volume and top talker evidence is enough |

:::warning Common pitfalls
- Connecting a user workstation to the SPAN destination port and expecting normal endpoint service.
- Building an RSPAN session while the RSPAN VLAN is blocked on an intervening trunk.
- Concluding that production packets are missing when only destination copies were dropped.
- Capturing both directions on a busy trunk with no filter and producing an unusable file.
- Leaving sessions active indefinitely and exporting sensitive mirrored traffic without a ticket reason.
:::

:::exam-lens Exam focus
- Select SPAN, RSPAN or ERSPAN from same switch, trunk domain or routed analyzer placement.
- Configure source, filter, destination and session verification on IOS XE.
- State destination saturation as a capture validity limit separate from production forwarding.
- Reserve the RSPAN VLAN for mirrored traffic and carry it consistently on trunks.
:::

:::predict SPAN counters rise on Gi1/0/12, but the analyzer capture is empty and its NIC runs at 1 Gb/s while the source uplink is 10 Gb/s. What should the technician check before deciding the endpoint sent no packets?
Compare source and destination rates and analyzer drop or buffer counters, then verify the monitor path.
:::

## Case review and decision evidence

SPAN session shows source Gi1/0/12 and destination Gi1/0/48, but the capture contains no DHCP exchange for the affected workstation. The switch counters show the source port is up and carries the expected VLAN. A competing explanation is that the workstation never sent DHCP; the capture alone cannot establish that because the monitor destination is connected to an analyzer that negotiates at 1 Gb/s while the source uplink is 10 Gb/s. Compare mirrored packet counts with ingress counters and verify the monitor NIC and capture buffer before concluding the client is silent. If the source and destination are on the same switch, local SPAN is the narrowest path. RSPAN is justified only when the analyzer is remote across a Layer 2 domain, and ERSPAN only when routed transport is required. Each added transport stage introduces VLAN or tunnel dependencies and can drop or reorder evidence. Record the session source, direction, filters, destination, and analyzer interface state in the ticket. Remove the session after the maintenance window because monitoring destinations can affect normal port use.

SPAN can omit packets when the destination cannot accept the aggregate mirrored rate. A quiet capture is therefore not proof of quiet source traffic. Check both ends of the observation path before narrowing the fault to an endpoint.

## Summary

- SPAN copies selected source traffic to a dedicated monitor port.
- RSPAN carries copies in a reserved VLAN across trunk links.
- ERSPAN encapsulates copies in GRE across routed networks.
- Destination capacity and filters decide whether a capture proves absence.
- Session records must name source, filter, destination and collection window.
