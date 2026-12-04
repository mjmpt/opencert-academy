---
id: ccna-l-2.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: en
title: "Show commands and device logs: reading interface, ARP, MAC, routing and logging output"
summary: "A working set of show commands for Layer 2 and Layer 3 troubleshooting, how to read the log buffer, and the order that finds a fault quickly."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol"
    checked: 2026-11-23
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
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

At 08:40 a user in the finance VLAN reports that the ERP application is unreachable. No change ticket exists. You are on the access switch with one terminal and ten minutes before the morning rush. You need a short list of commands that tells you whether the problem is the port, the VLAN, the MAC address, the gateway or the route, and a log that tells you what changed overnight.

## What you need to know

### The command set by layer

| Question | Command |
|---|---|
| Are ports up and what speed? | `show interfaces status`, `show ip interface brief` |
| Errors on a port? | `show interfaces <id>`, `show interfaces counters errors` |
| Right VLAN and trunks? | `show vlan brief`, `show interfaces trunk`, `show interfaces <id> switchport` |
| Where is a MAC learned? | `show mac address-table`, `show mac address-table address <mac>` |
| Is ARP resolving? | `show ip arp` (or `show arp`) |
| Routing table and next hop | `show ip route`, `show ip route <address>` |
| Neighbors | `show cdp neighbors`, `show lldp neighbors`, `show ip ospf neighbor` |
| Spanning tree | `show spanning-tree vlan <id>` |
| Device health | `show version`, `show processes cpu sorted`, `show memory statistics` |
| Configuration | `show running-config`, `show running-config interface <id>` |
| Logs | `show logging` |

Useful output modifiers: `| include text`, `| exclude text`, `| begin text`, `| section text`. For example `show running-config | section interface Vlan` prints the SVI blocks only.

### Reading the log

`show logging` prints the logging settings and the buffer of recent messages. Each message follows a pattern:

```
*Nov 23 03:12:45.221: %LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
```

The parts are a timestamp, a **facility** (LINK), a **severity** number (3), a **mnemonic** (UPDOWN) and the text. Severity runs from 0 (emergencies) to 7 (debugging), which the syslog lesson covers. Three habits make logs useful:

- Set timestamps with dates: `service timestamps log datetime msec`. Without a date, messages show uptime only.
- Make sure the clock is right (NTP), or timestamps cannot be matched across devices.
- Buffer messages: `logging buffered 16384 informational`. The size and level are settings, and the default buffer is small.

Useful log message families:

| Mnemonic | Meaning |
|---|---|
| `%LINK-3-UPDOWN`, `%LINEPROTO-5-UPDOWN` | An interface or its protocol changed state |
| `%SPANTREE-...` | Spanning tree events, such as topology changes and BPDU guard |
| `%PM-4-ERR_DISABLE` | A port was err-disabled, with the reason |
| `%SW_MATM-4-MACFLAP_NOTIF` | A MAC address moves between ports, a loop sign |
| `%DUAL`, `%OSPF-5-ADJCHG` | Routing neighbor changes |
| `%SYS-5-CONFIG_I` | Someone changed the configuration, with the user |

### A method that finds the fault

1. Confirm the symptom from the user's port: `show interfaces status | include <port>`.
2. Confirm the host is learned: `show mac address-table interface <port>`.
3. Confirm ARP for the host and the gateway: `show ip arp <address>` on the gateway.
4. Confirm the route toward the destination: `show ip route <destination>`.
5. Check the log for changes close to the time the user reports: `show logging | include <port>`.

### Filtering long output

Show commands on a busy switch can print hundreds of lines. IOS output modifiers cut them down: `| include` keeps matching lines, `| exclude` drops them, `| begin` starts at the first match, and `| section` prints a whole configuration block such as `show running-config | section router ospf`. For example, `show interfaces | include line protocol|CRC` prints only the state and error lines for every interface. Filtering saves time during an outage and makes it easier to paste exactly the right evidence into a ticket.

## How it works in practice

The finance user's port Gi1/0/14.

```
SW-FIN# show interfaces status | include Gi1/0/14
Gi1/0/14  fin-desk-14   err-disabled 40         auto   auto  10/100/1000BaseTX

SW-FIN# show logging | include Gi1/0/14
Nov 23 03:12:45.221: %PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state
Nov 23 03:12:44.980: %SPANTREE-2-BLOCK_BPDUGUARD: Received BPDU on port Gi1/0/14 with BPDU Guard enabled. Disabling port.
```

The log shows the cause: someone plugged a small switch into the desk port at 03:12 (a cleaner moved a desk). Find who by checking the neighbor and then fix the physical cause first:

```
SW-FIN# show interfaces status err-disabled
Port      Name           Status       Reason               Err-disabled Vlans
Gi1/0/14  fin-desk-14    err-disabled bpduguard            40
```

After the rogue device is removed, reset the port:

```
SW-FIN(config)# interface GigabitEthernet1/0/14
SW-FIN(config-if)# shutdown
SW-FIN(config-if)# no shutdown
```

You can also let the switch recover by itself with `errdisable recovery cause bpduguard` and an interval, but only when the cause is safe to retry. Check the result:

```
SW-FIN# show interfaces status | include Gi1/0/14
Gi1/0/14  fin-desk-14   connected    40         a-full a-1000 10/100/1000BaseTX
SW-FIN# show mac address-table interface Gi1/0/14
Vlan    Mac Address       Type        Ports
40      0050.b6a1.0e14    DYNAMIC     Gi1/0/14
```

The MAC is learned in VLAN 40. On the gateway:

```
DS1# show ip arp 10.40.0.114
Protocol  Address      Age (min)  Hardware Addr   Type   Interface
Internet  10.40.0.114        2   0050.b6a1.0e14  ARPA   Vlan40
```

The ARP entry matches the MAC, so Layer 2 and the gateway are fine. Remaining checks are the route to the ERP server and any access list. That sequence moved from the physical port to the gateway in five commands.

### Enabling useful logging

```
SW-FIN(config)# service timestamps log datetime msec
SW-FIN(config)# logging buffered 32768 informational
SW-FIN(config)# logging host 10.10.10.60
SW-FIN(config)# logging trap informational
SW-FIN(config)# ntp server 10.10.10.1
```

With `terminal monitor`, a Telnet or SSH session also prints the messages as they happen. Remember `terminal no monitor` when done.

## Common pitfalls

- **Debugging with `debug` on a busy device.** It can overload the CPU. Prefer show commands, and use `undebug all` afterwards.
- **Reading a log without a date or a clock source.** You cannot tie a message to the ticket.
- **Clearing counters or logs too early.** `clear logging` removes the evidence.
- **Resetting an err-disabled port without finding the cause.** The port fails again.
- **Looking at only one end.** A link fault needs both ends.
- **Taking `show running-config` as proof of behavior.** Check `show` output for the operational state too.

## Exam focus

- Choose the show command that answers a given question and read its output.
- Interpret log messages: facility, severity, mnemonic, and what they say about the fault.
- Follow a port to MAC, ARP and route to find where connectivity breaks.
- Use filters (`include`, `section`) to find lines in long output.

## Summary

- Work from the port up: status, VLAN, MAC, ARP, route.
- Log messages show a facility, a severity and a mnemonic. Dated timestamps and a good clock make them useful.
- `show interfaces status err-disabled` shows the reason a port was shut.
- Filters such as `include` and `section` shorten long output.
- Fix the cause before resetting a port.
