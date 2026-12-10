---
id: acnt-l-3.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-3.2]
lang: en
title: "AOS-CX CLI contexts and basic configuration"
summary: "['AOS-CX scopes commands by context.', 'Config contexts change settings; manager context verifies with show.', 'Every change deserves a proving show command.', 'Build in order: name, VLANs, ports, routing, then save.', 'Descriptions and LLDP tables make ports identifiable.']"
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, LLDP (IEEE)"
    checked: 2026-12-09
    expect: ["Station and Media Access Control Connectivity Discovery"]
  - url: https://standards.ieee.org/ieee/802.1Q/6047/
    title: "IEEE 802.1Q, Virtual Bridged Local Area Networks (IEEE)"
    checked: 2026-12-09
    expect: ["Virtual Bridged Local Area Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, SNMP Management Framework (IETF)"
    checked: 2026-12-09
    expect: ["SNMP"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A technician is handed a factory fresh AOS-CX switch and a change ticket with three tasks: create a staff VLAN, put two ports in it, and prove the result with show output. The switch answers with a restricted prompt that rejects half the commands the trainee types from memory of other vendors. The missing fact is context: AOS-CX commands only exist inside the right mode, and show commands per mode are the verification tool.

## What you need to know

### CLI contexts and modes

AOS-CX uses a structured CLI with contexts. The manager or operator context runs show and diagnostic commands only. The config context, entered with configure terminal or configure, accepts configuration commands and nests subcontexts such as interface and vlan. The prompt changes with context, so the mode is always visible, and commands typed in the wrong context are rejected or ignored. That strictness is a feature: it prevents accidental changes from a monitoring session. Navigation uses exit to leave a subcontext and end to return toward the top. Context help with a question mark lists commands valid in the current mode. Save work by writing memory when the change is proven, following your change process. For the exam, recognise mode names and typical nesting. Interface configuration belongs under interface context entered from config. VLAN creation belongs under vlan context. Verification show commands belong in manager context after the change. A stem describing a rejected command usually tests context, not syntax spelling.

### Show commands that verify reality

Show commands are read only evidence. Common AOS-CX verification includes show interfaces status for link and speed state, show vlan for VLAN membership, show mac-address-table for learned stations, show arp or show ip arp for address resolution, show ip route for layer 3 paths, show spanning-tree for loop protection state, show lldp neighbors for physical topology and show running-config for the saved intent. Exact output varies by software version, so exam stems emphasise command purpose over column trivia. The working habit is pairing: every configuration block gets a show command that would prove it. Created a VLAN? Show it. Assigned a port? Show the port membership. Enabled routing? Show the route table. Troubleshooting follows the same pairings in reverse. No link light becomes show interfaces. Wrong VLAN becomes show vlan. Unknown neighbour becomes show lldp neighbors. Learn the purpose list cold and any stem naming a symptom becomes a command selection exercise.

### A safe basic configuration sequence

Build switches in dependency order. Set the device name and management address first so the box is identifiable and reachable. Create VLANs next, because port assignments depend on them. Configure interface membership, descriptions, speed and duplex expectations, and PoE where needed. Enable layer 3 features such as VLAN interfaces and static routes only after addressing is planned. Turn on logging and time synchronisation so later evidence is trustworthy. Save the configuration once shows confirm the intent. Descriptions deserve special emphasis: a port description naming the room and device saved makes later LLDP and fault work far faster. Change tickets often include a rollback note, which on AOS-CX practice means keeping the prior running configuration output before edits. The exam may order these steps, present a broken snippet under the wrong context, or ask which command verifies a claim. Sequence logic, from identity to VLANs to ports to routing to save, answers all three formats.

### Common syntax patterns

AOS-CX syntax follows a verb object pattern with context doing the scoping. Examples used in labs and exam stems include hostname sw1 under config, vlan 20 and name Staff under the vlan context, interface 1/1/3 to enter a port, no shutdown to enable it, show vlan 20 to verify membership, and show running-config interface 1/1/3 to inspect one port. Access ports carry untagged traffic in one VLAN, while trunk ports carry tagged frames for many VLANs with allowed vlan lists. Layer 3 work uses interface vlan contexts with ip address and no shutdown, plus ip route entries pointing at next hops. Spanning tree and LLDP appear as features toggled under relevant contexts. Exact keywords differ across vendors, so the exam tests recognition of pattern and context placement rather than memorising long command strings. When a stem shows a command sequence, check three things in order: correct context, correct object, correct verification. Most planted errors break exactly one of the three.

## How it works in practice

The change ticket is executed as a labelled sequence. Each step names its context, then a show command proves it before the next step begins.

```text
sw1# configure terminal
 sw1(config)# hostname HQ-ACCESS-1
 sw1(config)# vlan 20
 sw1(config-vlan-20)# name Staff
 sw1(config-vlan-20)# exit
 sw1(config)# interface 1/1/3
 sw1(config-if)# description Staff-PC-Room204
 sw1(config-if)# no shutdown
 sw1(config-if)# exit
 sw1(config)# end
HQ-ACCESS-1# show vlan 20
HQ-ACCESS-1# show interfaces status
HQ-ACCESS-1# show mac-address-table
HQ-ACCESS-1# show lldp neighbors
HQ-ACCESS-1# write memory
```

The shows confirm VLAN 20 exists, the port is up, and a MAC address was learned behind the access port. LLDP neighbours confirm what physically sits at the other end. Only then is the configuration written to memory. Notice the rhythm: configure a little, verify with show, proceed. That rhythm is the practical answer to almost every CLI stem, because the show output is the evidence that separates a typed command from a working network. One further habit protects every CLI session. Capture the show output that proves the starting state before editing, because rollback instructions are only as good as the evidence saved beforehand. Examiners embed that discipline in sequence questions by placing the verification step before the save command.

### Comparison

| Task | Context | Typical command pattern | Verification |
| --- | --- | --- | --- |
| Name the device | config | hostname NAME | show running-config hostname line |
| Create a VLAN | config then vlan | vlan 20, name Staff | show vlan 20 |
| Assign an access port | interface | interface 1/1/3, no shutdown | show interfaces status, show vlan |
| Check learned stations | manager | show mac-address-table | MAC rows per port and VLAN |
| Map neighbours | manager | show lldp neighbors | Neighbour device and port rows |
| Route between VLANs | interface vlan | ip address, no shutdown, ip route | show ip route |

Commands live in contexts. If a stem shows a rejection, check the context before the spelling.

## Common pitfalls

- Typing configuration commands while still in manager context.
- Saving the configuration before any show command proves the change.
- Assigning ports to a VLAN that was never created.
- Trusting typed intent instead of show output as evidence.
- Skipping port descriptions, then hunting blindly during the next fault.

## Exam focus

- Name the CLI contexts and which commands each accepts.
- Select show commands that verify VLANs, MACs, routes and neighbours.
- Order a basic configuration from identity to VLANs to ports to save.
- Spot context and verification errors in command sequences.

## Summary

- AOS-CX scopes commands by context.
- Config contexts change settings; manager context verifies with show.
- Every change deserves a proving show command.
- Build in order: name, VLANs, ports, routing, then save.
- Descriptions and LLDP tables make ports identifiable.
