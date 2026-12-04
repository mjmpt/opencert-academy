---
id: ccna-l-2.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.2]
lang: en
title: "Edge ports for hosts: access VLANs, voice VLANs, PoE and port-level settings"
summary: "How to configure an access port for desktops, printers and IP phones, including the voice VLAN, PortFast and Power over Ethernet."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.3bt/6749/
    title: "IEEE 802.3bt, Power over Ethernet"
    checked: 2026-11-23
    expect: ["Power"]
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A floor of 40 new desks needs a data VLAN and a voice VLAN. Each desk has an IP phone with a PC plugged into the phone. The phones must get power from the switch, and a printer on the same floor needs a quiet access port with no risk of loops. You must configure the ports so that voice and data are separated and PoE budget is respected.

## What you need to know

### Access port

An **access port** carries one VLAN, untagged. The command set for a host port is short:

- `switchport mode access` makes the port an access port and turns off trunk negotiation.
- `switchport access vlan <id>` places it in the data VLAN.
- `spanning-tree portfast` lets the port forward at once, because only a host is behind it.
- `spanning-tree bpduguard enable` shuts the port down if a switch is plugged in.

Without `switchport access vlan` the port stays in VLAN 1.

### Voice VLAN

An IP phone with a built-in switch has a PC behind it. The switch port connects to the phone, and the PC connects to the phone. The phone sends its own traffic **tagged** in a **voice VLAN** and passes the PC traffic **untagged** in the access (data) VLAN.

`switchport voice vlan <id>` configures this. The switch tells the phone the voice VLAN number through CDP or LLDP-MED. The port still counts as an access port, but it carries two VLANs: data untagged and voice tagged.

Separate voice and data for three reasons: QoS can mark and prioritize voice, security policy differs, and broadcast traffic from PCs stays away from phones.

### Power over Ethernet

PoE delivers power on the copper pairs. The switch is the **power sourcing equipment (PSE)** and the phone or AP is the **powered device (PD)**.

| Standard | Common name | PSE power per port | Power at the device (about) |
|---|---|---|---|
| IEEE 802.3af | PoE | 15.4 W | 12.95 W |
| IEEE 802.3at | PoE+ | 30 W | 25.5 W |
| IEEE 802.3bt Type 3 | PoE++ | 60 W | 51 W |
| IEEE 802.3bt Type 4 | PoE++ | up to 100 W | 71 W |

The switch detects a PD and classifies how much power it needs. The device can be classified by hardware or by CDP and LLDP-MED power negotiation. The switch has a total **power budget**. If every port asks for its maximum, the budget runs out and the last devices stay unpowered.

Commands: `power inline auto` (default, detect and power), `power inline never` (no power), `power inline static max <milliwatts>` (reserve a fixed amount), `power inline police` (limit consumption to what was allocated).

### Port channel and LACP at the edge

Some hosts need more than one link or a resilient one: servers, storage appliances, hypervisor hosts. They connect with an LACP bundle (previous lesson). The switch ports are in a `channel-group` with identical VLAN settings.

## How it works in practice

Configure the 40 desk ports using a range:

```
SW-F3(config)# vlan 30
SW-F3(config-vlan)# name DATA-F3
SW-F3(config-vlan)# vlan 130
SW-F3(config-vlan)# name VOICE-F3
SW-F3(config-vlan)# exit
SW-F3(config)# interface range GigabitEthernet1/0/1, GigabitEthernet1/0/2, GigabitEthernet1/0/3
SW-F3(config-if-range)# description DESK
SW-F3(config-if-range)# switchport mode access
SW-F3(config-if-range)# switchport access vlan 30
SW-F3(config-if-range)# switchport voice vlan 130
SW-F3(config-if-range)# spanning-tree portfast
SW-F3(config-if-range)# spanning-tree bpduguard enable
SW-F3(config-if-range)# power inline auto
```

In practice you list the whole range of ports. Verify the port and the voice VLAN:

```
SW-F3# show interfaces GigabitEthernet1/0/1 switchport
Name: Gi1/0/1
Switchport: Enabled
Administrative Mode: static access
Operational Mode: static access
Access Mode VLAN: 30 (DATA-F3)
Voice VLAN: 130 (VOICE-F3)

SW-F3# show vlan brief | include 30
30   DATA-F3       active    Gi1/0/1, Gi1/0/2, Gi1/0/3
130  VOICE-F3      active    Gi1/0/1, Gi1/0/2, Gi1/0/3
```

The port appears in both VLANs. Check the PoE state and budget:

```
SW-F3# show power inline
Available:740.0(w)  Used:132.4(w)  Remaining:607.6(w)

Interface Admin  Oper       Power   Device              Class Max
                           (Watts)
--------- ------ ---------- ------- ------------------- ----- ----
Gi1/0/1   auto   on         6.3     Cisco IP Phone 8851 3     30.0
Gi1/0/2   auto   on         6.3     Cisco IP Phone 8851 3     30.0
Gi1/0/3   auto   off        0.0     n/a                 n/a   30.0
```

Port 3 shows `off`. Either no powered device is connected, or the device is not a PoE device (a printer has its own power supply), or a fault stops detection. For a printer, use a plain access port with `power inline never` if you want to be sure no power is offered.

To see the phone and its voice VLAN through the discovery protocols:

```
SW-F3# show cdp neighbors GigabitEthernet1/0/1 detail
SW-F3# show lldp neighbors GigabitEthernet1/0/1 detail
```

### How the phone learns the voice VLAN

When the phone starts, it runs at the access VLAN with no tag and sends CDP or LLDP-MED frames. The switch answers with the voice VLAN ID. The phone then restarts its network stack in the voice VLAN, sending tagged frames, and requests an address by DHCP in that VLAN. If the switch port has no `switchport voice vlan`, or if the neighbor protocol is disabled on the port (`no cdp enable`, `no lldp transmit`), the phone stays in the data VLAN, gets the wrong DHCP scope and fails to register. The PC behind the phone is unaffected, which makes the fault look mysterious until you check the port.

You can also set the voice VLAN to `dot1p` or `untagged`, which tell the phone to use priority tagging only or no tag. Normal designs use a real voice VLAN number.

### A common failure

The phone gets power but never registers. The voice VLAN is not configured, or the phone's DHCP scope for VLAN 130 is missing. The PC works because the data VLAN is fine. Check `show interfaces switchport` for the voice VLAN, then DHCP for that VLAN (option 150 or the vendor option for phone provisioning).

## Common pitfalls

- **Leaving ports in VLAN 1.** Always set the access VLAN and mode.
- **Using trunk mode toward an IP phone.** Use access with a voice VLAN.
- **PortFast without BPDU guard.** A switch plugged into the desk port can cause a loop.
- **Ignoring the PoE budget.** A stack of PoE+ devices can exceed the total.
- **Forgetting LLDP-MED or CDP on the port.** The phone cannot learn its voice VLAN.
- **Forcing PoE on a non-PoE device.** Use `power inline never` on ports that should not power anything.

## Exam focus

- Configure an access port with data and voice VLANs.
- Know that PortFast and BPDU guard belong on host ports.
- Name the PoE standards and their approximate power.
- Read `show power inline`, `show interfaces switchport` and `show vlan brief` to find a missing voice VLAN or power problem.

## Summary

- An access port carries one VLAN. A voice VLAN adds a tagged second VLAN for a phone.
- The switch tells the phone its voice VLAN through CDP or LLDP-MED.
- PoE: 802.3af about 15 W, 802.3at 30 W, 802.3bt up to 60 or 100 W. Watch the total budget.
- PortFast and BPDU guard protect and speed up host ports.
- Servers and appliances that need more bandwidth use LACP bundles at the edge.
