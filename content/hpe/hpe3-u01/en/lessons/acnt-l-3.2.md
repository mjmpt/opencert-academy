---
id: acnt-l-3.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-3.2]
lang: en
title: "AOS-CX CLI contexts and basic configuration"
summary: "AOS-CX scopes commands by context. Config contexts change settings; manager context verifies with show. Every change deserves a proving show command. Build in order: name, VLANs, ports, routing, then save. Descriptions and LLDP tables make ports identifiable."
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
  - url: https://arubanetworking.hpe.com/techdocs/AOS-CX/10.17/HTML/fundamentals_8400/Content/Chp_IfaceCfg/Iface_cmds/sho-int-10.htm
    title: "show interface (AOS-CX 10.17 Fundamentals Guide, HPE Aruba Networking)"
    checked: 2026-12-26
    expect: ["Shows active configurations"]
  - url: https://arubanetworking.hpe.com/techdocs/AOS-CX/10.16/HTML/fundamentals_8100-83xx-93xx-100xx/Content/Chp_Dev_disc/LLDP_cmds/sho-lld-nei-inf-10.htm
    title: "show lldp neighbor-info (HPE AOS-CX Fundamentals Guide)"
    checked: 2026-12-12
    expect: ["show lldp neighbor-info"]
  - url: https://arubanetworking.hpe.com/techdocs/AOS-CX/10.18.xxxx/HTML/CLI_832x/vlan-commands/vlan-access.html
    title: "vlan access (HPE AOS-CX CLI Reference)"
    checked: 2026-12-12
    expect: ["vlan access 20"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A technician is handed a factory fresh AOS-CX switch and a change ticket with three tasks: create a staff VLAN, put two ports in it, and prove the result with show output. The switch answers with a restricted prompt that rejects half the commands the trainee types from memory of other vendors. The missing fact is context: AOS-CX commands only exist inside the right mode, and show commands per mode are the verification tool.
:::

## What you need to know

### CLI contexts and modes

AOS-CX uses a structured CLI with contexts. The operator context provides limited monitoring access. The manager context also allows an authorized administrator to enter configuration mode. The config context, entered with configure terminal or configure, accepts configuration commands and nests subcontexts such as interface and vlan. The prompt changes with context, so the mode is always visible, and commands typed in the wrong context are rejected or ignored. That strictness is a feature: it prevents accidental changes from a monitoring session. Navigation uses exit to leave a subcontext and end to return toward the top. Context help with a question mark lists commands valid in the current mode. Save work by writing memory when the change is proven, following your change process. For the exam, recognise mode names and typical nesting. Interface configuration belongs under interface context entered from config. VLAN creation belongs under vlan context. Verification show commands belong in manager context after the change. A stem describing a rejected command usually tests context, not syntax spelling.

### Show commands that verify reality

Show commands are read only evidence. Common AOS-CX verification includes show interface brief for link and speed state, show vlan for VLAN membership, show mac-address-table for learned stations, show arp for address resolution, show ip route for layer 3 paths, show spanning-tree for loop protection state, show lldp neighbor-info for physical topology and show running-config for the active configuration. Exact output varies by software version, so exam stems emphasise command purpose over column trivia. The working habit is pairing: every configuration block gets a show command that would prove it. Created a VLAN? Show it. Assigned a port? Show the port membership. Enabled routing? Show the route table. Troubleshooting follows the same pairings in reverse. No link light becomes show interface brief. Wrong VLAN becomes show vlan. Unknown neighbour becomes show lldp neighbor-info. Learn the purpose list cold and any stem naming a symptom becomes a command selection exercise.

### A safe basic configuration sequence

Build switches in dependency order. Set the device name and management address first so the box is identifiable and reachable. Create VLANs next, because port assignments depend on them. Configure interface membership, descriptions, speed and duplex expectations, and PoE where needed. Enable layer 3 features such as VLAN interfaces and static routes only after addressing is planned. Turn on logging and time synchronisation so later evidence is trustworthy. Save the configuration once shows confirm the intent. Descriptions deserve special emphasis: a port description naming the room and device saved makes later LLDP and fault work far faster. Change tickets often include a rollback note, which on AOS-CX practice means keeping the prior running configuration output before edits. The exam may order these steps, present a broken snippet under the wrong context, or ask which command verifies a claim. Sequence logic, from identity to VLANs to ports to routing to save, answers all three formats.

### Common syntax patterns

AOS-CX syntax follows a verb object pattern with context doing the scoping. Examples used in labs and exam stems include hostname sw1 under config, vlan 20 and name Staff under the vlan context, interface 1/1/3 to enter a port, no shutdown to enable it, show vlan 20 to verify membership, and show running-config interface 1/1/3 to inspect one port. Access ports carry untagged traffic in one VLAN, while trunk ports carry tagged frames for many VLANs with allowed vlan lists. Layer 3 work uses interface vlan contexts with ip address and no shutdown, plus ip route entries pointing at next hops. Spanning tree and LLDP appear as features toggled under relevant contexts. Exact keywords differ across vendors, so the exam tests recognition of pattern and context placement rather than memorising long command strings. When a stem shows a command sequence, check three things in order: correct context, correct object, correct verification. Most planted errors break exactly one of the three.

## How it works in practice

The lab uses two unused ports on a switch that supports routed interfaces. Check the existing configuration before changing port mode. Here, `no routing` puts each port in Layer 2 mode. On a Layer 2 only port, skip that step. Creating VLAN 20 does not assign any ports to it.

```text
sw1# configure terminal
sw1(config)# hostname HQ-ACCESS-1
HQ-ACCESS-1(config)# vlan 20
HQ-ACCESS-1(config-vlan-20)# name Staff
HQ-ACCESS-1(config-vlan-20)# exit
HQ-ACCESS-1(config)# interface 1/1/3
HQ-ACCESS-1(config-if)# description Staff-PC-Room204
HQ-ACCESS-1(config-if)# no routing
HQ-ACCESS-1(config-if)# vlan access 20
HQ-ACCESS-1(config-if)# no shutdown
HQ-ACCESS-1(config-if)# exit
HQ-ACCESS-1(config)# interface 1/1/4
HQ-ACCESS-1(config-if)# description Staff-PC-Room205
HQ-ACCESS-1(config-if)# no routing
HQ-ACCESS-1(config-if)# vlan access 20
HQ-ACCESS-1(config-if)# no shutdown
HQ-ACCESS-1(config-if)# end
HQ-ACCESS-1# show vlan 20
HQ-ACCESS-1# show interface brief
HQ-ACCESS-1# show mac-address-table
HQ-ACCESS-1# show lldp neighbor-info
HQ-ACCESS-1# write memory
```

Check that `show vlan 20` lists both ports as untagged members. Connect the test PCs and check link state with `show interface brief`. Generate traffic from each PC, then match the learned MAC addresses to VLAN 20 and the two ports. A silent PC might have no MAC entry yet. An endpoint that does not advertise LLDP will also be absent from the neighbour list. Neither absence alone proves the VLAN assignment failed. If the checks disagree with the ticket, compare the running configuration of each port with the recorded starting state. Resolve the discrepancy before running the final save command.

### Comparison

| Task | Context | Typical command pattern | Verification |
| --- | --- | --- | --- |
| Name the device | config | hostname NAME | Check hostname in show running-config |
| Create a VLAN | config then vlan | vlan 20, name Staff | show vlan 20 |
| Assign an access port | interface | vlan access 20, no shutdown | show interface brief, show vlan |
| Check learned stations | manager | show mac-address-table | MAC rows per port and VLAN |
| Map neighbours | manager | show lldp neighbor-info | Neighbour device and port rows |
| Route between VLANs | interface vlan | ip address, no shutdown | show ip route |

Commands live in contexts. If a stem shows a rejection, check the context before the spelling.

### Change record: prove the intended port state
A scheduled change creates VLAN 30 for a facilities controller and moves interface 1/1/12 from the general user VLAN. The technician can enter configuration context and apply the access VLAN command, but the ticket remains open until interface state and neighbor evidence agree. The first explanation for a failed controller check is a bad VLAN command. A second is a disconnected endpoint. The running configuration shows VLAN 30 on the interface, link state is up, and the LLDP neighbor table reports the expected controller identity. The controller still has an old address from its prior subnet. The switch configuration is present and the physical neighbor is visible; the remaining issue is client address renewal or DHCP service for VLAN 30.

A reliable CLI workflow separates command context from proof. Configuration commands change state according to the platform workflow. `show` commands inspect resulting state and should answer the ticket's claim. A VLAN listing proves that the VLAN exists. Interface detail proves port mode and operational link. LLDP neighbor output helps connect a port to a device identity, although a missing LLDP entry alone does not prove a cable fault because the endpoint may not advertise LLDP. A ping can test reachability after addressing is valid, but cannot prove the access VLAN assignment by itself.

Before saving, compare interface configuration with the approved change and verify that no neighboring port was touched. Record before and after values and exact device name. If the controller still uses its old lease, coordinate a supported renewal or reboot with the service owner, then verify address, gateway, and application check. Do not broaden the change to a trunk or alter routing to compensate for an endpoint retaining stale settings. Accepted syntax is not proof of correct operational outcome. Each show command should answer one explicit question, and the ticket should retain that evidence for the next administrator.

```oca-lab
{
  "id": "hpe3-u01-3-2-branch-cli-proof",
  "type": "branch",
  "title": "Prove the AOS-CX port change",
  "start": "inspect-port",
  "nodes": {
    "inspect-port": {
      "prompt": "Interface 1/1/12 was assigned to VLAN 30. The controller is still unreachable, LLDP shows the expected neighbor, and the controller reports an address from its former subnet. What should the technician do?",
      "choices": [
        {"label": "Use show output to verify operational VLAN and link, then coordinate a supported endpoint lease renewal.", "next": "close-ticket", "verdict": "best", "outcome": "Switch state and endpoint addressing are checked as separate facts.", "explain": "LLDP identifies the neighbor but does not prove its IP settings. Confirm the configured port behavior before asking the service owner to refresh the old lease."},
        {"label": "Convert the interface to a trunk and add every VLAN used by the facility.", "verdict": "avoid", "outcome": "The port scope would expand without evidence.", "explain": "The ticket specifies an endpoint access port. A stale endpoint address does not justify broadening the port into a multi-VLAN trunk."}
      ]
    },
    "close-ticket": {
      "prompt": "The controller renews its lease, now has the approved VLAN 30 subnet and gateway, and responds to the service check. What closes the change safely?",
      "choices": [
        {"label": "Record the before and after interface evidence, endpoint address, neighbor, and successful service check, then save according to procedure.", "verdict": "best", "outcome": "The ticket contains proof of both configuration and service.", "explain": "The interface state demonstrates the network change, while the lease and service check demonstrate the endpoint outcome. Keep device identity and timing in the record."},
        {"label": "Save immediately without capturing output because the command was accepted and the service now answers.", "verdict": "avoid", "outcome": "The result cannot be audited from the change record.", "explain": "Command acceptance is not evidence of final configuration. Preserve the relevant show output and endpoint result before closing the work."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Typing configuration commands while still in manager context.
- Saving the configuration before any show command proves the change.
- Assigning ports to a VLAN that was never created.
- Trusting typed intent instead of show output as evidence.
- Skipping port descriptions, then hunting blindly during the next fault.
:::

:::predict AOS-CX accepts the access VLAN command on interface 1/1/12, but the endpoint remains unreachable and its neighbor entry shows the expected device while its address is still from the old subnet. What should the technician verify next?
Verify the interface operational VLAN and link state with show output, then coordinate a supported address renewal on the endpoint and confirm its new address, mask, and gateway. LLDP establishes a neighbor identity, not correct IP configuration. Accepted command syntax alone does not prove the operational state or refresh a client lease.
:::

:::exam-lens Exam focus
- Name the CLI contexts and which commands each accepts.
- Select show commands that verify VLANs, MACs, routes and neighbours.
- Order a basic configuration from identity to VLANs to ports to save.
- Spot context and verification errors in command sequences.
:::

## Summary

- AOS-CX scopes commands by context.
- Config contexts change settings; manager context verifies with show.
- Every change deserves a proving show command.
- Build in order: name, VLANs, ports, routing, then save.
- Descriptions and LLDP tables make ports identifiable.
