---
id: ccna-l-2.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.3]
lang: en
title: "CDP and LLDP: discovering neighbors and validating network documentation"
summary: "How CDP and LLDP advertise device identity, which commands list neighbors, how to compare the output with the network diagram, and when to turn discovery off."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An audit finds that the network diagram shows a printer switch on the third floor connected to port Gi1/0/24 of the distribution switch, but the port actually carries a trunk to an unmanaged site. A contractor also complains that a Juniper switch in the same rack does not show up as a CDP neighbor. You use neighbor discovery to rebuild an accurate picture and to decide where discovery should stay on.

## What you need to know

### Why discovery protocols exist

Network diagrams and spreadsheets go stale. Discovery protocols let each device tell its directly connected neighbors who it is. They operate at **Layer 2**, so they work before any IP address exists and across links that have no IP at all. A neighbor table is the best way to check that cabling matches the documentation.

### CDP and LLDP compared

| Feature | CDP | LLDP |
|---|---|---|
| Origin | Cisco proprietary | IEEE 802.1AB, vendor-neutral |
| Default on Cisco IOS XE | Enabled globally and on interfaces | Disabled |
| Default timers | Advertise every 60 seconds, hold time 180 seconds | Advertise every 30 seconds, hold time 120 seconds |
| Destination | Multicast 01:00:0C:CC:CC:CC | Multicast 01:80:C2:00:00:0E |
| Information carried | Device ID, platform, capabilities, port, IP address, native VLAN, duplex, VTP domain | Chassis ID, port ID, system name and description, capabilities, management address, plus optional TLVs |
| Phone support | Voice VLAN and power through CDP | LLDP-MED for voice VLAN, power and location |

Both protocols send a frame to a reserved multicast address that switches do not forward, so only the directly attached device sees it. A device that is not directly connected never appears.

### CDP and LLDP commands

| Task | CDP | LLDP |
|---|---|---|
| Enable or disable globally | `cdp run` or `no cdp run` | `lldp run` or `no lldp run` |
| Per interface | `cdp enable` or `no cdp enable` | `lldp transmit`, `lldp receive` or the `no` forms |
| Neighbor list | `show cdp neighbors` | `show lldp neighbors` |
| Full detail | `show cdp neighbors detail` | `show lldp neighbors detail` |
| Timers | `cdp timer`, `cdp holdtime` | `lldp timer`, `lldp holdtime` |
| Global info | `show cdp` | `show lldp` |
| Per interface info | `show cdp interface` | `show lldp interface` |

### Timers and what they mean for stale data

Both protocols send advertisements on a timer and keep each neighbor entry for a hold time. On Cisco devices the CDP defaults are a 60 second timer and a 180 second hold time, and LLDP uses a 30 second timer and a 120 second hold time. A cable that was moved a minute ago can therefore still show the old neighbor for a short while. When you validate documentation right after a change, wait for the hold time or clear the table with `clear cdp table` or `clear lldp table` before you trust the output.

## How it works in practice

List the CDP neighbors of the distribution switch:

```
DS1# show cdp neighbors
Capability Codes: R - Router, T - Trans Bridge, B - Source Route Bridge
                  S - Switch, H - Host, I - IGMP, r - Repeater, P - Phone,
                  D - Remote, C - CVTA, M - Two-port Mac Relay

Device ID        Local Intrfce     Holdtme    Capability  Platform  Port ID
CORE1            Gig 1/0/47        150        R S I       C9500     Twe 1/0/1
SW-F3            Gig 1/0/24        162        S I         C9200L    Gig 1/0/48
AP-F3-02         Gig 1/0/12        140        R T         C9120AXI  Gig 0
```

Each line answers: which device, on which local port, which port on the neighbor, what kind of device. Compare it with the diagram. The diagram says Gi1/0/24 goes to the printer switch SW-F3-P, but the neighbor is SW-F3 on its port Gi1/0/48. The diagram is wrong, and you correct the document, not the cable.

For more detail:

```
DS1# show cdp neighbors GigabitEthernet1/0/24 detail
-------------------------
Device ID: SW-F3.corp.example
Entry address(es):
  IP address: 10.1.99.13
Platform: cisco C9200L-48P-4G,  Capabilities: Switch IGMP
Interface: GigabitEthernet1/0/24,  Port ID (outgoing port): GigabitEthernet1/0/48
Holdtime : 162 sec
Version :
Cisco IOS Software [Cupertino], Catalyst L3 Switch Software ...
native VLAN: 999
Duplex: full
```

You also get the neighbor's management IP, platform, software version, native VLAN and duplex, so one command finds a native VLAN or duplex mismatch.

The Juniper switch does not speak CDP, so enable LLDP on both sides:

```
DS1(config)# lldp run
DS1(config)# interface GigabitEthernet1/0/30
DS1(config-if)# lldp transmit
DS1(config-if)# lldp receive

DS1# show lldp neighbors
Capability codes:
    (R) Router, (B) Bridge, (T) Telephone, (C) DOCSIS Cable Device
    (W) WLAN Access Point, (P) Repeater, (S) Station, (O) Other
Device ID           Local Intf     Hold-time  Capability      Port ID
jun-sw-12           Gi1/0/30       120        B,R             ge-0/0/10
Total entries displayed: 1
```

The Juniper device appears with its port name. On the Juniper side LLDP is configured with `set protocols lldp interface all` (Junos has it off by default on many platforms, so check the model).

### Turning discovery off where it does not belong

Neighbor frames carry software versions and addresses. An attacker who connects to an access port can learn a lot. Good practice:

- Keep CDP or LLDP on links between network devices, and on ports that connect phones and access points that need it.
- Turn it off on ports toward users, guests and the Internet: `no cdp enable` and `no lldp transmit` / `no lldp receive`.
- Do not disable it globally on a campus that depends on phones for the voice VLAN.

### What discovery does not show

A hub or an unmanaged switch between two devices hides the real neighbor, or shows several on one port. A device with discovery turned off is invisible. A missing neighbor is not proof of a fault. It may only mean the protocol is off on one end.

## Common pitfalls

- **Assuming CDP finds non-Cisco devices.** Use LLDP.
- **Assuming LLDP is on by default.** On IOS XE it is off until `lldp run`.
- **Reading holdtime as a fault.** It counts down and resets at each advertisement.
- **Trusting an old diagram over the neighbor table.** The table reflects the cables today.
- **Leaving CDP on toward untrusted ports.** It leaks platform, version and addresses.
- **Forgetting that discovery stops at the first Layer 3 hop.** Frames are not routed.

## Exam focus

- Choose CDP or LLDP for a mixed-vendor network and know their defaults.
- Read `show cdp neighbors` and `show lldp neighbors` and find the cabling error.
- Use `detail` output to find the neighbor's IP address, native VLAN or platform.
- Decide where to disable the protocols.

## Summary

- CDP is Cisco only and on by default. LLDP is IEEE 802.1AB and must be enabled on IOS XE.
- Both are Layer 2 and reach only directly connected neighbors.
- `show cdp neighbors` and `show lldp neighbors` list who is on the other end of each port.
- `detail` shows management address, platform and native VLAN.
- Turn the protocols off on ports that face users and untrusted networks.
