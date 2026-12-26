---
id: ccna-l-2.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: en
title: "Layer 2 and Layer 3 interfaces: switchports, routed ports, SVIs and inter-VLAN routing on a multilayer switch"
summary: "The difference between switchports and routed ports, how an SVI gives a VLAN a gateway, and the commands to build and verify inter-VLAN routing."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers"
    checked: 2026-11-23
    expect: ["Requirements for IP Version 4 Routers"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-18/configuration_guide/rtng/b_1718_rtng_9300_cg/configuring_ip_unicast_routing.html
    title: "Configuring IP Unicast Routing (Cisco Catalyst 9300, IOS XE 17.18)"
    checked: 2026-12-25
    expect: ["no switchport", "show ip route"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief New-Office Turn-Up: Staff in VLAN 10 Cannot Reach Printers in VLAN 20
A new branch floor separates staff (`VLAN 10`, `10.1.10.0/24`) from network printers (`VLAN 20`, `10.1.20.0/24`). Both VLANs work internally, yet staff PCs cannot print, and the uplink on `Gi1/0/48` to the WAN edge router rejects `ip address`. Building hardware-speed inter-VLAN routing on a Catalyst multilayer switch requires enabling `ip routing`, bringing up Switch Virtual Interfaces (SVIs), and converting the router uplink into a Layer 3 routed port (`no switchport`).
:::

## Switchports (Layer 2) vs Routed Ports (Layer 3)

On a Cisco Catalyst multilayer switch, every physical port begins as a Layer 2 **switchport**. Converting a physical port to a pure Layer 3 **routed port** requires **`no switchport`**:

| Characteristic | Switchport (Layer 2) | Routed Port (Layer 3) |
|---|---|---|
| IOS XE command | `switchport` (default) | **`no switchport`** |
| IP address assigned directly? | No (rejects `ip address`) | **Yes** (`ip address ...`) |
| VLAN membership | Access VLAN or 802.1Q trunk | **None** |
| Runs Spanning Tree (STP)? | Yes | **No** (shrinks broadcast & STP domain) |
| Verification (`show int ... switchport`) | `Switchport: Enabled` | **`Switchport: Disabled`** |
| Typical campus role | Hosts, APs, L2 access uplinks | Point-to-point link to WAN router, firewall, or core L3 switch |

## Switch Virtual Interfaces (SVIs) and the 3 up/up conditions

An **SVI (`interface Vlan10`)** is a virtual Layer 3 gateway interface inside a multilayer switch. For an SVI to show **`up/up`** (and install its `C` connected route in the RIB), **all three conditions** must hold simultaneously:
1. The VLAN **exists** in the local VLAN database (`vlan 10` in `show vlan brief`).
2. At least **one Layer 2 port** carrying that VLAN (either an up access port in VLAN 10 or an up trunk allowing VLAN 10) is in **STP forwarding state**.
3. The SVI itself is **not administratively shut down** (`no shutdown`).

Even when both SVIs are `up/up`, the switch will **not forward packets between VLANs** until global **`ip routing`** is enabled. Note also how Catalyst Layer 3 switchports differ from pure Layer 2 access/trunk switches: an access switch (`Switchport: Enabled` on all ports) can host a single management SVI (`Vlan99`) with an `ip default-gateway` purely for SSH management, whereas a multilayer distribution switch running **`ip routing`** ignores `ip default-gateway` and routes traffic across SVIs and `no switchport` links using its full IP routing table (`ip route 0.0.0.0 0.0.0.0 ...`).

### Inter-VLAN routing designs compared

| Design | Mechanism | Best fit |
|---|---|---|
| **Multilayer switch with SVIs** | Wire-speed ASIC routing directly between internal SVIs | Campus distribution & core switches (standard enterprise design) |
| **Router-on-a-Stick (ROAS)** | Single 802.1Q trunk to an external router using `.10` / `.20` subinterfaces | Small branch offices without an L3 switch |
| **Legacy 1 physical link per VLAN** | Separate router NIC per VLAN | Obsolete (wastes ports) |

## Interactive Cisco IOS XE CLI console: verify SVIs, routed port, and ARP on `DS1#`

Inspect multilayer switch `DS1#` after deploying SVIs `Vlan10`/`Vlan20`, routed uplink `Gi1/0/48`, and `ip routing`:

This lab uses a dedicated routed uplink. Only `Gi1/0/48` connects to the upstream router. On that port, `no switchport` removes Layer 2 switching and VLAN membership. Do not apply it to the printer access port `Gi1/0/15`. The console shows selected rows from a working post-change capture.

```oca-lab
{
  "id": "ccna-l-2-1-mls-cli",
  "type": "terminal",
  "title": "Verify Multilayer Switch SVIs, Routed Port, and Routing Table on DS1",
  "prompt": "DS1#",
  "welcome": "Catalyst 9300 Multilayer Switch DS1 (lab console)\nVLAN 10 (10.1.10.1/24), VLAN 20 (10.1.20.1/24), Routed uplink Gi1/0/48 (10.1.255.1/30).\nTry real IOS XE commands: show ip interface brief, show ip route, show interfaces Gi1/0/48 switchport, show ip arp vlan 20, show vlan brief, show spanning-tree vlan 20",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip interface brief": "Interface              IP-Address      OK? Method Status                Protocol\nVlan10                 10.1.10.1       YES manual up                    up\nVlan20                 10.1.20.1       YES manual up                    up\nGigabitEthernet1/0/48  10.1.255.1      YES manual up                    up",
    "show ip int brief": "Interface              IP-Address      OK? Method Status                Protocol\nVlan10                 10.1.10.1       YES manual up                    up\nVlan20                 10.1.20.1       YES manual up                    up\nGigabitEthernet1/0/48  10.1.255.1      YES manual up                    up",
    "show ip route": "Gateway of last resort is 10.1.255.2 to network 0.0.0.0\n\nS*    0.0.0.0/0 [1/0] via 10.1.255.2\n      10.0.0.0/8 is variably subnetted, 6 subnets, 3 masks\nC        10.1.10.0/24 is directly connected, Vlan10\nL        10.1.10.1/32 is directly connected, Vlan10\nC        10.1.20.0/24 is directly connected, Vlan20\nL        10.1.20.1/32 is directly connected, Vlan20\nC        10.1.255.0/30 is directly connected, GigabitEthernet1/0/48\nL        10.1.255.1/32 is directly connected, GigabitEthernet1/0/48",
    "show interfaces Gi1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show interfaces GigabitEthernet1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show int Gi1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show ip arp vlan 20": "Protocol  Address      Age (min)  Hardware Addr   Type   Interface\nInternet  10.1.20.1           -   0050.56a0.0114  ARPA   Vlan20\nInternet  10.1.20.15          3   0021.5a3c.7788  ARPA   Vlan20",
    "show int GigabitEthernet1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show vlan brief": "VLAN Name                             Status    Ports\n---- -------------------------------- --------- -------------------------------\n10   STAFF                            active    Gi1/0/4\n20   PRINTERS                         active    Gi1/0/15",
    "show spanning-tree vlan 20": "VLAN0020\n  Spanning tree enabled protocol rstp\n  Root ID    Priority    32788\n             Address     0050.56a0.0114\n             This bridge is the root\n\nInterface           Role Sts Cost      Prio.Nbr Type\n------------------- ---- --- --------- -------- --------------------------------\nGi1/0/15            Desg FWD 4         128.15   P2p Edge"
  },
  "tasks": [
    {
      "prompt": "Check whether VLAN 20 is active and identify the printer port.",
      "accept": [
        "^show\\s+vlan\\s+brief$"
      ],
      "hint": "Run: show vlan brief",
      "success": "PRINTERS is active on Gi1/0/15. VLAN membership alone does not establish forwarding."
    },
    {
      "prompt": "Verify the spanning-tree state of the VLAN 20 access port.",
      "accept": [
        "^show\\s+spanning-tree\\s+vlan\\s+20$"
      ],
      "hint": "Run: show spanning-tree vlan 20",
      "success": "Gi1/0/15 is designated and forwarding (Desg FWD). Check the SVI next."
    },
    {
      "prompt": "Confirm Vlan10, Vlan20, and routed uplink Gi1/0/48 are all up/up with show ip interface brief",
      "accept": [
        "^show\\s+ip\\s+int(erface)?\\s+brief$"
      ],
      "hint": "Run: show ip interface brief",
      "success": "Verified Vlan10 (10.1.10.1), Vlan20 (10.1.20.1), and Gi1/0/48 (10.1.255.1) are up/up."
    },
    {
      "prompt": "Inspect connected (C), local (L), and default static (S*) routes with show ip route",
      "accept": [
        "^show\\s+ip\\s+route$"
      ],
      "hint": "Run: show ip route",
      "success": "Confirmed ip routing is active with C/L entries for both VLANs plus S* 0.0.0.0/0 via 10.1.255.2."
    },
    {
      "prompt": "Prove Gi1/0/48 is configured as a Layer 3 routed port with show interfaces Gi1/0/48 switchport",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/48\\s+switchport$"
      ],
      "hint": "Run: show interfaces Gi1/0/48 switchport",
      "success": "Confirmed Switchport: Disabled, proving Gi1/0/48 operates purely at Layer 3 with no VLAN or STP."
    },
    {
      "prompt": "Check the VLAN 20 ARP entry for printer 10.1.20.15 after test traffic.",
      "accept": [
        "^show\\s+ip\\s+arp\\s+vlan\\s+20$"
      ],
      "hint": "Run: show ip arp vlan 20",
      "success": "10.1.20.15 maps to 0021.5a3c.7788 on Vlan20. This confirms address resolution, not that the printer accepted a job."
    }
  ]
}
```

## Complete IOS XE configuration and packet rewrite trace

```text
DS1(config)# ip routing
DS1(config)# vlan 10
DS1(config-vlan)# name STAFF
DS1(config-vlan)# vlan 20
DS1(config-vlan)# name PRINTERS
DS1(config-vlan)# exit
DS1(config)# interface Vlan10
DS1(config-if)# ip address 10.1.10.1 255.255.255.0
DS1(config-if)# no shutdown
DS1(config-if)# interface Vlan20
DS1(config-if)# ip address 10.1.20.1 255.255.255.0
DS1(config-if)# no shutdown
DS1(config-if)# interface GigabitEthernet1/0/48
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.1 255.255.255.252
DS1(config-if)# no shutdown
DS1(config-if)# exit
DS1(config)# ip route 0.0.0.0 0.0.0.0 10.1.255.2
```

When PC `10.1.10.50` sends a print job to `10.1.20.15`, the PC ARPs for its gateway `10.1.10.1` (SVI `Vlan10`). `DS1` strips the ingress Ethernet header, decrements the IPv4 **TTL by 1** (keeping Source IP `10.1.10.50` and Destination IP `10.1.20.15` unchanged), looks up `10.1.20.0/24` on `Vlan20`, resolves `10.1.20.15`'s MAC via ARP in VLAN 20, and wraps the packet in a fresh Ethernet header (`src MAC = Vlan20 SVI`, `dst MAC = printer MAC`).

### Reading `show ip route` subnet/mask summaries and isolating SVI vs ARP failures

Two verification habits prevent subtle misdiagnoses when inspecting a multilayer switch during a cutover:

1. **Audit actual prefix entries in `show ip route` rather than skimming the header line**: notice the connected (`C`) and local host (`L`) routes inside `10.0.0.0/8` above include **`10.1.10.0/24`**, **`10.1.10.1/32`**, **`10.1.20.0/24`**, **`10.1.20.1/32`**, **`10.1.255.0/30`**, and **`10.1.255.1/32`**. That is **6 subnets across 3 distinct mask lengths (`/24`, `/30`, and `/32`)** (an IOS header showing `2 masks` would only match if the `/30` uplink were absent or sitting in another major network). Always inspect every `/24`, `/30`, and `/32` route entry directly to confirm the SVI and uplink prefixes are actually installed in the RIB.
2. **Distinguish missing forwarding VLAN members from post-SVI ARP failure**:
   - **Missing forwarding VLAN member (`Vlan20` is `down/down`)**: the SVI itself fails Condition 2 because no active access port (`show vlan brief`) or unpruned forwarding trunk port (`show interfaces trunk`) currently carries VLAN 20. Until a port enters STP forwarding in VLAN 20, `10.1.20.0/24` does not even appear in `show ip route`.
   - **ARP failure after SVI `up/up` (`Vlan20` is `up/up`, yet printer unreachable)**: `10.1.20.0/24` *is* in the RIB because at least one port is forwarding VLAN 20, yet **`show ip arp vlan 20`** shows **`Incomplete`** (or no entry) for `10.1.20.15`. That points immediately to a Layer 2 isolation issue on the printer side (printer plugged into wrong access VLAN, trunk pruned VLAN 20 downstream, or printer powered off/wrong local subnet mask).

### Exam-option differentiation: Catalyst multilayer vs ROAS vs L2 management SVI

- **Routed uplink port rejects `ip address`**: missing **`no switchport`** on the physical interface (`show interfaces <id> switchport` still reads `Switchport: Enabled`).
- **Both SVIs show `up/up`, host pings own SVI, cross-VLAN pings fail**: missing global **`ip routing`** command.
- **VLAN 10 reaches VLAN 20 locally, yet Internet/WAN pings fail**: missing **`ip route 0.0.0.0 0.0.0.0 <next-hop>`** default static route (or dynamic routing neighbor) on the distribution switch.

You created `vlan 20`, assigned `ip address 10.1.20.1 255.255.255.0`, and ran `no shutdown` on `interface Vlan20`, yet `show ip interface brief` reports `Vlan20 down down`.

:::predict Diagnose before checking: why does `Vlan20` show `down/down` right after `no shutdown`?
Check `show vlan brief` and `show interfaces trunk`: **no active up access port or trunk currently carries VLAN 20** in forwarding state. An SVI automatically stays `down/down` until at least one forwarding port belongs to that VLAN.
:::

:::warning Common multilayer switch & SVI pitfalls on CCNA 200-301 v2.0
- **Forgetting global `ip routing`**: hosts can ping their own SVI gateway, yet traffic between VLAN 10 and VLAN 20 drops completely.
- **Typing `ip address` before `no switchport` on a Catalyst physical port**: IOS XE rejects the command because the port is still a Layer 2 switchport.
- **Forgetting why an SVI stays `down/down`**: verify all 3 rules (VLAN exists in DB, >=1 up forwarding port in that VLAN, SVI `no shutdown`).
- **Missing a default route (`ip route 0.0.0.0 0.0.0.0 ...`) on the distribution switch**: VLAN 10 reaches VLAN 20, yet neither VLAN reaches the WAN or Internet.
- **Thinking Layer 3 routing rewrites source/destination IP addresses**: routing rewrites **Layer 2 MAC headers** and decrements **TTL by 1**; source/destination IPs stay unchanged (unless NAT runs).
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.1 multilayer switching checklist
- Contrast Layer 2 switchports vs Layer 3 routed ports (`no switchport`, verified via `Switchport: Disabled`).
- Configure SVIs, global `ip routing`, routed uplinks, and default routes, and diagnose the 3 exact conditions required for an SVI to reach `up/up`.
- Trace Layer 2 MAC rewrites, TTL decrement, and `show ip route` (`C`/`L`/`S*`) and `show ip arp vlan <id>` outputs during inter-VLAN forwarding.
:::
