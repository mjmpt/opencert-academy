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

:::brief 08:40 Morning Incident: Finance Workstation Offline With No Overnight Change Ticket
At 08:40 a Finance analyst cannot reach the ERP server and no maintenance ticket was filed. Armed with one SSH session and 10 minutes before trading opens, you need a crisp, layered `show` command sequence plus Cisco syslog parsing to prove whether the break lies at the physical jack, MAC table, ARP cache, routing table, or an overnight protection trigger.
:::

## Layered IOS XE `show` command reference and pipe filters

| Troubleshooting layer | Core IOS XE `show` commands | What it proves |
|---|---|---|
| **L1 Physical & State** | `show interfaces status`, `show interfaces <id>`, `show interfaces status err-disabled` | Link state, speed/duplex, error counters, err-disable cause |
| **L2 VLANs, Trunks & STP** | `show vlan brief`, `show interfaces trunk`, `show spanning-tree vlan <id>` | VLAN existence, allowed/forwarding trunks, STP root & blocked ports |
| **L2 MAC Learning** | `show mac address-table [interface <id> \| address <mac>]` | Exact port learning the host's MAC (or MAC flapping loops) |
| **L2/L3 ARP Binding** | `show ip arp [<ip> \| vlan <id>]` | Whether the gateway resolved the host's IP to its MAC |
| **L3 Routing & Neighbors** | `show ip interface brief`, `show ip route [<ip>]`, `show cdp neighbors`, `show lldp neighbors`, `show ip ospf neighbor` | SVI/routed-port health, best longest-prefix route, protocol adjacencies |
| **Control Plane & Logs** | `show logging`, `show processes cpu sorted`, `show running-config \| section ...` | Overnight state changes, err-disable reasons, config edits, CPU spikes |

Cut hundreds of lines down to exact evidence with **IOS pipe modifiers**:
- `| include <regex>`: keep matching lines (`show interfaces | include line protocol|CRC`).
- `| exclude <regex>`: drop noise (`show ip interface brief | exclude unassigned`).
- `| begin <regex>`: start printing from the first match onward.
- `| section <regex>`: display complete indented config stanzas (`show running-config | section router ospf`).

## Decoding Cisco IOS XE syslog anatomy

```text
*Nov 23 03:12:45.221: %PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state
```

Every syslog entry follows **`Timestamp : %FACILITY-SEVERITY-MNEMONIC: Message text`**:
- **Facility (`PM`, `LINK`, `SPANTREE`, `SW_MATM`, `OSPF`, `SYS`)**: IOS subsystem generating the alert.
- **Severity (`0` to `7`)**: lower number = higher urgency (`0` Emergencies, `1` Alerts, `2` Critical, `3` Errors, `4` Warnings, `5` Notifications, `6` Informational, `7` Debugging).
- **Mnemonic**: concise event code (`%SW_MATM-4-MACFLAP_NOTIF` = MAC movement within a VLAN; `%SYS-5-CONFIG_I` = configuration change; `%SPANTREE-2-BLOCK_BPDUGUARD` = BPDU Guard port shutdown).

Make logs usable before an incident hits by synchronizing NTP (`ntp server 10.10.10.1`), enabling dated millisecond timestamps (`service timestamps log datetime msec`), buffering locally (`logging buffered 32768 informational`), and forwarding to a central collector (`logging host 10.10.10.60`, `logging trap informational`). Over SSH, toggle live console alerts temporarily with `terminal monitor` (and disable with `terminal no monitor` before disconnecting).

## Interactive Cisco IOS XE CLI console: triage Finance port `Gi1/0/14` on `SW-FIN#`

Run the bottom-up `show` sequence on `SW-FIN#` to uncover why Finance workstation `Gi1/0/14` went offline overnight:

```oca-lab
{
  "id": "ccna-l-2-4-show-triage-cli",
  "type": "terminal",
  "title": "Diagnose Overnight Port Outage on SW-FIN Using Show & Logging Commands",
  "prompt": "SW-FIN#",
  "welcome": "Catalyst 9200 Access Switch SW-FIN (lab console)\nTicket: Finance desk on Gi1/0/14 cannot reach ERP at 08:40. No change ticket exists.\nTry real IOS XE commands: show interfaces status, show interfaces status err-disabled, show logging, show mac address-table interface Gi1/0/14",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show interfaces status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/13  fin-desk-13    connected    40         a-full a-1000 10/100/1000BaseTX\nGi1/0/14  fin-desk-14    err-disabled 40         auto   auto   10/100/1000BaseTX\nGi1/0/15  fin-desk-15    connected    40         a-full a-1000 10/100/1000BaseTX",
    "show interfaces status err-disabled": "Port      Name           Status       Reason               Err-disabled Vlans\nGi1/0/14  fin-desk-14    err-disabled bpduguard            40",
    "show logging": "Syslog logging: enabled (0 messages dropped)\nLog Buffer (32768 bytes):\nNov 23 03:12:44.980: %SPANTREE-2-BLOCK_BPDUGUARD: Received BPDU on port Gi1/0/14 with BPDU Guard enabled. Disabling port.\nNov 23 03:12:45.221: %PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state",
    "show mac address-table interface Gi1/0/14": "          Mac Address Table\n-------------------------------------------\nVlan    Mac Address       Type        Ports\n----    -----------       --------    -----\n(no dynamic MAC addresses currently learned on Gi1/0/14)",
    "show int status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/13  fin-desk-13    connected    40         a-full a-1000 10/100/1000BaseTX\nGi1/0/14  fin-desk-14    err-disabled 40         auto   auto   10/100/1000BaseTX\nGi1/0/15  fin-desk-15    connected    40         a-full a-1000 10/100/1000BaseTX",
    "show int status err-disabled": "Port      Name           Status       Reason               Err-disabled Vlans\nGi1/0/14  fin-desk-14    err-disabled bpduguard            40"
  },
  "tasks": [
    {
      "prompt": "Check port operational status across the Finance switch using show interfaces status",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status$"
      ],
      "hint": "Run: show interfaces status",
      "success": "Spotted Gi1/0/14 in err-disabled state while neighboring Finance desks Gi1/0/13 and Gi1/0/15 are connected."
    },
    {
      "prompt": "Identify the exact protection trigger using show interfaces status err-disabled",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status\\s+err-disabled$"
      ],
      "hint": "Run: show interfaces status err-disabled",
      "success": "Confirmed Reason: bpduguard on VLAN 40."
    },
    {
      "prompt": "Check timestamped overnight events with show logging to establish when and why BPDU Guard fired",
      "accept": [
        "^show\\s+logging$"
      ],
      "hint": "Run: show logging",
      "success": "Pinpointed the exact 03:12:44 event: %SPANTREE-2-BLOCK_BPDUGUARD (Severity 2 Critical) triggered when a rogue switch was plugged into desk 14."
    }
  ]
}
```

## Safe err-disabled recovery and end-to-end verification

After physically removing the unauthorized desk switch from jack 14, bounce the interface to clear `err-disabled` (or configure automated timer recovery with `errdisable recovery cause bpduguard` where policy allows), then confirm MAC learning on the switch and ARP resolution on the distribution gateway:

```text
SW-FIN(config)# interface GigabitEthernet1/0/14
SW-FIN(config-if)# shutdown
SW-FIN(config-if)# no shutdown
SW-FIN# show mac address-table interface Gi1/0/14
40      0050.b6a1.0e14    DYNAMIC     Gi1/0/14

DS1# show ip arp 10.40.0.114
Internet  10.40.0.114        2   0050.b6a1.0e14  ARPA   Vlan40
```

Matching MAC `0050.b6a1.0e14` in both the access switch MAC table and the gateway ARP table proves L1 and L2 end-to-end; if ERP still fails after that, inspect `show ip route <erp-ip>` and any SVI ACLs. Avoid running raw `debug` commands on busy production devices (they can spike CPU to 100%); prefer non-intrusive `show` commands and always finish any controlled debug session with `undebug all`.

### Reading interface error counters and CPU/control-plane health

When `show interfaces status` reports `connected` yet users report severe slowness or intermittent drops, inspect `show interfaces GigabitEthernet1/0/14` directly:
- **Rising `CRC` and `input errors`** alongside `runts` or `giants`: points to a damaged copper patch cord, dirty SFP/LC fiber optic, or failing transceiver at Layer 1.
- **`late collisions`** on a 100 Mbps copper port: classic **duplex mismatch** (one side hardcoded full duplex, the other auto-negotiating to half duplex).
- **`output drops`**: port queue congestion (for instance a 10G server pushing bursts down to a 1G printer/access port), whereas **`reliability 255/255`** and zero errors exonerate the physical cable.
- **Control-plane vs data-plane checks**: running `show processes cpu sorted` confirms whether a broadcast storm or STP recalculation (`Spanning Tree` / `IP Input` high 5-second CPU%) is starving routing protocols, while `show logging | include CONFIG_I|LINK-3-UPDOWN` exposes unauthorized mid-day config edits (`%SYS-5-CONFIG_I: Configured from console by ...`) or flapping uplinks immediately.
- **Reading syslog severity traps vs local buffer**: remember `logging buffered 32768 informational` captures severities `0` through `6` (`emergencies` down to `informational`) in RAM, whereas `logging trap warnings` filters remote syslog exports to severities `0` through `4` only. If you set `logging trap errors` (severity `3`), helpful `%LINK-5-CHANGED` and `%LINEPROTO-5-UPDOWN` (severity `5` notifications) or `%SYS-5-CONFIG_I` audit events never reach your central syslog server, leaving blind spots during post-incident reviews.

### Change-window verification and exam-option differentiation

Before declaring the `SW-FIN` incident resolved, verify four states in order: `show interfaces Gi1/0/14 status` must read `connected` on VLAN 40 with expected `a-full` / `a-1000` negotiation, `show mac address-table interface Gi1/0/14` must list the workstation's `DYNAMIC` MAC, `DS1# show ip arp 10.40.0.114` must resolve the identical MAC, and `show logging | include Gi1/0/14` must show zero new `%PM-4-ERR_DISABLE` alerts after port recovery. On CCNA exam questions, reject answers that advise wiping counters (`clear counters`) or clearing logs before diagnosing, bouncing an `err-disabled` port before unplugging the offending loop/rogue switch, or running broad `debug ip packet` on a live core switch.

`Nov 23 09:04:11.004: %SW_MATM-4-MACFLAP_NOTIF: Host 0050.56a1.1122 in vlan 20 is flapping between port Gi1/0/3 and port Gi1/0/19`

:::predict Decode this syslog message before checking: what subsystem, severity level, and fault occurred?
Facility = **`SW_MATM`** (switch MAC address table manager), Severity = **`4` (Warning)**, Mnemonic = **`MACFLAP_NOTIF`**. The switch learned the same source MAC on two ports in VLAN 20. Check what connects to each port. A wireless client roaming between access points or a failover can move a MAC. If many addresses alternate repeatedly between these ports, inspect cabling and spanning tree for a loop.
:::

:::warning Common IOS XE troubleshooting and logging pitfalls
- **Running `clear logging` or `clear counters` before recording evidence**: wipes out the exact proof needed to diagnose root cause.
- **Bouncing an `err-disabled` port before fixing the underlying trigger**: `shutdown` / `no shutdown` only restores the port for seconds before BPDU Guard or Port Security disables it again.
- **Enabling verbose `debug` on a production core switch**: floods CPU and console; use targeted `show` commands with `| include` / `| section` instead.
- **Assuming `show running-config` proves operational state**: config shows *intent*, whereas `show interfaces status`, `show ip route`, and `show spanning-tree` show *actual runtime state*.
- **Leaving `service timestamps log datetime msec` off**: uptime-only timestamps (`00:42:18`) cannot be correlated across devices during multi-switch outages.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.4 show & logging checklist
- Select the exact IOS XE `show` command and pipe filter (`include`, `exclude`, `begin`, `section`) to verify port status, err-disable reason, VLANs, MAC tables, ARP entries, routes, and CPU/memory.
- Decode `%FACILITY-SEVERITY-MNEMONIC` syslog entries (severity 0..7, `MACFLAP_NOTIF`, `ERR_DISABLE`, `BLOCK_BPDUGUARD`, `CONFIG_I`) and configure NTP + dated logging + `terminal monitor`.
- Follow the disciplined L1 -> MAC -> ARP -> Route -> ACL workflow and fix root cause before resetting `err-disabled` ports.
:::
