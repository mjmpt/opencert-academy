---
id: ccna-l-4.7
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.7]
lang: en
title: "Layer 2 security: DHCP snooping, dynamic ARP inspection, storm control, RA guard and port security"
summary: "The switch features that stop rogue DHCP servers, ARP spoofing, broadcast storms, rogue IPv6 routers and unauthorized devices, how they depend on each other, and how to verify and recover from violations."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/port-security-dhcp-snooping.html
    title: "DHCP snooping (Juniper documentation, vendor-neutral concepts)"
    checked: 2026-11-25
    expect: ["DHCP snooping"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/example/port-security-protect-from-arp-spoofing.html
    title: "Protecting against ARP spoofing (Juniper documentation)"
    checked: 2026-11-25
    expect: ["ARP"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/rate-limiting-storm-control-understanding.html
    title: "Understanding storm control (Juniper documentation)"
    checked: 2026-11-25
    expect: ["storm control"]
  - url: https://www.rfc-editor.org/rfc/rfc6105
    title: "RFC 6105, IPv6 Router Advertisement Guard (IETF)"
    checked: 2026-11-25
    expect: ["Router Advertisement Guard"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/port-security-mac-limiting-and-mac-move-limiting.html
    title: "MAC limiting (Juniper documentation, the equivalent of port security)"
    checked: 2026-11-25
    expect: ["MAC limiting"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/ip/b_1715_ip_9300_cg/configuring_dhcp.html
    title: "IP Addressing Services Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Configuring DHCP (Cisco)"
    checked: 2026-12-25
    expect: ["DHCP Snooping", "trusted interfaces", "DHCP snooping binding database"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-13/configuration_guide/sec/b_1713_sec_9300_cg/configuring_dynamic_arp_inspection.html
    title: "Security Configuration Guide, Cisco IOS XE 17.13.x (Catalyst 9300 Switches), Configuring Dynamic ARP Inspection (Cisco)"
    checked: 2026-12-25
    expect: ["Configuring Dynamic ARP Inspection", "DHCP snooping binding database", "IP-to-MAC address bindings"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sec/b_1715_sec_9300_cg/configuring_port_based_traffic_control.html
    title: "Security Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Port-Based Traffic Control (Cisco)"
    checked: 2026-12-25
    expect: ["Port-Based Traffic Control", "Storm Control", "threshold level"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sec/b_1715_sec_9300_cg/configuring_ipv6_first_hop_security.html
    title: "Security Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Configuring IPv6 First Hop Security (Cisco)"
    checked: 2026-12-25
    expect: ["IPv6 Router Advertisement Guard", "block or reject unwanted or rogue Router Advertisement", "the RA is dropped"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sec/b_1715_sec_9300_cg/port_security.html
    title: "Security Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Port Security (Cisco)"
    checked: 2026-12-25
    expect: ["Port Security", "restrict input to an interface by limiting and identifying MAC addresses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Campus Security Overhaul: Stopping Five Distinct Layer 2 Attacks in Correct Dependency Order
Within 30 days, a university campus suffers five Layer 2 incidents that perimeter firewalls never saw: (1) a dorm student's home router hands out rogue DHCP leases, (2) a lab laptop runs ARP spoofing MITM, (3) a looped cable floods a building with broadcasts, (4) a rogue IPv6 Router Advertisement hijacks library traffic, and (5) unauthorized devices plug into lecture-hall jacks. Hardening access switches requires deploying all five Cisco Layer 2 defenses in strict **dependency order**.
:::

## Mapping each Layer 2 attack to its exact switch defense

| Layer 2 Threat | Switch Defense Feature | Core Mechanism |
|---|---|---|
| **Rogue DHCP server / starvation** | **DHCP Snooping** | All ports start **untrusted** (drop `DHCPOFFER`/`DHCPACK`); only uplink toward legit DHCP server is **`trust`**; builds **DHCP Snooping Binding Table** (MAC + IP + VLAN + Port + Lease) |
| **ARP spoofing / MITM** | **Dynamic ARP Inspection (DAI)** | Validates ARP replies on **untrusted** ports against the **DHCP Snooping Binding Table** (and **ARP ACLs** for static-IP hosts); uplinks marked **`ip arp inspection trust`** |
| **Broadcast / multicast / unknown-unicast flood** | **Storm Control** | Drops traffic exceeding a configured bandwidth percentage or PPS threshold; optional `action trap` or `action shutdown` |
| **Rogue IPv6 Router Advertisements** | **IPv6 RA Guard (RFC 6105)** | Drops ICMPv6 RA messages arriving on `device-role host` access ports while permitting legitimate routers |
| **Unauthorized MACs / CAM table flood** | **Port Security** | Caps allowed MAC addresses on static access/trunk ports (static, dynamic, or `sticky` saved into `running-config`) |

### Port Security violation modes (memorize all 3)

| Violation Mode | Drops Violating Frames? | Sends Syslog & Increments Counter? | Port State |
|---|---|---|---|
| **`protect`** | Yes | **No** | Stays `up` |
| **`restrict`** | Yes | **Yes** | Stays `up` |
| **`shutdown`** (default) | Yes | **Yes** | Moves to **`err-disabled`** |

### Two critical operational dependencies

1. **DHCP Snooping MUST populate its binding table BEFORE enabling DAI**: turning on `ip arp inspection vlan 10,20` while the binding table is empty (or without ARP ACLs for static printers/servers) drops legitimate ARP traffic across the VLAN. In production cutovers, enable `ip dhcp snooping vlan 10,20` first, wait at least one full DHCP lease cycle (or trigger client `ipconfig /renew` across classrooms) while verifying entries in `show ip dhcp snooping binding`, and only then activate `ip arp inspection vlan 10,20`. For devices with static IPs (printers, cameras, servers), create an **`arp access-list STATIC-HOSTS`** (`permit ip host 10.10.0.10 mac host 0011.2233.4455`) and bind it via **`ip arp inspection filter STATIC-HOSTS vlan 10`** before turning on DAI.
2. **Option 82 caveat (`no ip dhcp snooping information option`)**: Cisco switches inject DHCP Option 82 (Circuit ID / Remote ID) by default on untrusted ports with **`giaddr = 0.0.0.0`**, which many DHCP relays and servers reject as malformed unless you disable Option 82 insertion on Layer 2 access switches. Also set **`ip dhcp snooping limit rate <pps>`** (for example `10` pps) on host ports so a rogue client running a DHCP starvation attack cannot flood `DHCPDISCOVER` frames and exhaust the entire DHCP scope.
3. **Inter-switch trunks need explicit trust for BOTH DHCP Snooping and DAI**: every trunk link leading toward the distribution switch, DHCP server, or IPv6 first-hop router requires **`ip dhcp snooping trust`** and **`ip arp inspection trust`**, while **`ipv6 nd raguard attach-policy HOSTS`** (`device-role host`) belongs strictly on host-facing access ports (apply a `device-role router` policy or omit RA Guard on router uplinks).

## Interactive Cisco IOS XE CLI console: audit Layer 2 defenses on `SW-DORM#`

Inspect active DHCP Snooping trust, client bindings, DAI drop statistics, and Port Security state directly on `SW-DORM#`:

```oca-lab
{
  "id": "ccna-l-4-7-l2sec-cli",
  "type": "terminal",
  "title": "Audit DHCP Snooping, DAI, and Port Security on Access Switch SW-DORM",
  "prompt": "SW-DORM#",
  "welcome": "Catalyst 9200 Access Switch SW-DORM (lab console)\nUplink Te1/1/1 connects to Distribution Switch DS1; Gi1/0/1-48 serve dorm/lecture jacks.\nTry real IOS XE commands: show ip dhcp snooping, show ip dhcp snooping binding, show ip arp inspection statistics, show port-security interface Gi1/0/20",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip dhcp snooping": "Switch DHCP snooping is enabled\nDHCP snooping is configured on following VLANs: 10,20\nInsertion of option 82 is disabled\nInterface                  Trusted    Allow option    Rate limit (pps)\n-----------------------    -------    ------------    ----------------\nTenGigabitEthernet1/1/1    yes        yes             unlimited\nGigabitEthernet1/0/20      no         no              10",
    "show ip dhcp snooping binding": "MacAddress          IpAddress        Lease(sec)  Type           VLAN  Interface\n------------------  ---------------  ----------  -------------  ----  --------------------\n00:50:56:AA:10:20   10.10.0.45       84210       dhcp-snooping  10    GigabitEthernet1/0/20\n00:50:56:BB:20:31   10.20.0.88       83900       dhcp-snooping  20    GigabitEthernet1/0/21",
    "show ip arp inspection statistics": "Vlan      Forwarded        Dropped     DHCP Drops      ACL Drops\n----      ---------        -------     ----------      ---------\n10             1420             17             17              0\n20              984              0              0              0",
    "show port-security interface Gi1/0/20": "Port Security              : Enabled\nPort Status                : Secure-up\nViolation Mode             : Restrict\nAging Time                 : 0 mins\nMaximum MAC Addresses      : 2\nTotal MAC Addresses        : 1\nSticky MAC Addresses       : 1\nSecurity Violation Count   : 3",
    "show port-security interface GigabitEthernet1/0/20": "Port Security              : Enabled\nPort Status                : Secure-up\nViolation Mode             : Restrict\nAging Time                 : 0 mins\nMaximum MAC Addresses      : 2\nTotal MAC Addresses        : 1\nSticky MAC Addresses       : 1\nSecurity Violation Count   : 3"
  },
  "tasks": [
    {
      "prompt": "Verify DHCP Snooping VLANs, Option 82 status, and trusted uplink Te1/1/1 using show ip dhcp snooping",
      "accept": ["^show\\s+ip\\s+dhcp\\s+snooping$"],
      "hint": "Run: show ip dhcp snooping",
      "success": "Confirmed VLANs 10,20 snooped, Option 82 disabled, Te1/1/1 Trusted=yes, and host ports untrusted with 10 pps rate limit."
    },
    {
      "prompt": "Inspect learned IP-to-MAC leases feeding DAI using show ip dhcp snooping binding",
      "accept": ["^show\\s+ip\\s+dhcp\\s+snooping\\s+binding$"],
      "hint": "Run: show ip dhcp snooping binding",
      "success": "Verified active snooping bindings for VLAN 10 (Gi1/0/20) and VLAN 20 (Gi1/0/21)."
    },
    {
      "prompt": "Check whether DAI dropped forged ARP frames using show ip arp inspection statistics",
      "accept": ["^show\\s+ip\\s+arp\\s+inspection\\s+statistics$"],
      "hint": "Run: show ip arp inspection statistics",
      "success": "Confirmed DAI blocked 17 spoofed ARP packets on VLAN 10 via DHCP binding verification while forwarding 1,420 valid ARPs."
    }
  ]
}
```

## Complete hardened access-switch template (in dependency order)

```text
! 1. DHCP Snooping (enable FIRST + trust uplink + disable Option 82 on L2 access)
ip dhcp snooping
ip dhcp snooping vlan 10,20
no ip dhcp snooping information option
interface TenGigabitEthernet1/1/1
 ip dhcp snooping trust
interface range GigabitEthernet1/0/1 - 48
 ip dhcp snooping limit rate 10

! 2. Dynamic ARP Inspection (depends on snooping bindings + trust uplink)
ip arp inspection vlan 10,20
interface TenGigabitEthernet1/1/1
 ip arp inspection trust

! 3. Storm Control & IPv6 RA Guard on host-facing ports ONLY
ipv6 nd raguard policy HOSTS
 device-role host
interface range GigabitEthernet1/0/1 - 48
 storm-control broadcast level 5.00
 storm-control action trap
 ipv6 nd raguard attach-policy HOSTS

! 4. Port Security (requires static switchport mode access first!)
interface GigabitEthernet1/0/20
 switchport mode access
 switchport port-security
 switchport port-security maximum 2
 switchport port-security mac-address sticky
 switchport port-security violation restrict
```

Support all five controls with baseline Layer 2 hygiene: `shutdown` unused ports in a parking VLAN, enforce `switchport mode access` + `switchport nonegotiate` on host jacks, move users off VLAN 1, and align unused native VLANs on trunks. When using **`switchport port-security mac-address sticky`**, remember that learned sticky MAC addresses are written dynamically into `running-config` (`switchport port-security mac-address sticky 0050.56aa.1020`), so you must run **`copy running-config startup-config`** if those port bindings must survive a switch reload.

## Diagnosing err-disabled ports, recovery options, and exam differentiation

When Port Security (`violation shutdown`), Storm Control (`action shutdown`), or BPDU Guard trips, the switch places the interface into **`err-disabled`** (`line protocol down (err-disabled)`). Troubleshoot and recover safely in three steps:
- Run **`show interfaces status err-disabled`** and **`show errdisable recovery`** to identify the exact trigger (`psecure-violation`, `storm-control`, `bpduguard`, or `dhcp-rate-limit`) rather than blindly bouncing ports.
- Clear the offending rogue hub, loop, or unauthorized device first, then either reset manually (**`shutdown`** followed by **`no shutdown`**) or configure controlled auto-recovery (**`errdisable recovery cause psecure-violation`** with **`errdisable recovery interval 300`**).
- Inspect per-feature counters via **`show storm-control`**, **`show ipv6 nd raguard policy`**, and **`show port-security address`** during routine audits.

### Exam-option differentiation: choosing the exact Layer 2 defense

- **Symptom: users receive `192.168.x.x` leases from a student's Wi-Fi router**: enable **DHCP Snooping** (untrusted host ports, **`trust`** on server uplink).
- **Symptom: workstation ARP cache maps the gateway IP to an attacker laptop MAC**: enable **DAI** (backed by DHCP Snooping bindings + **ARP ACLs** for static hosts).
- **Symptom: Port Security stops unknown MACs silently vs logs vs disables port**: **`protect`** = drop silently; **`restrict`** = drop + syslog/counter (port stays up); **`shutdown`** = drop + syslog/counter + **`err-disabled`**.
- **Symptom: switch drops legitimate DHCP immediately after enabling snooping**: missing **`ip dhcp snooping trust`** on the uplink or missing **`no ip dhcp snooping information option`**.

:::predict Diagnose before checking: why did every client on VLAN 10 lose DHCP immediately after `ip dhcp snooping vlan 10` was applied?
Because **every port starts untrusted by default**, and the engineer forgot **`ip dhcp snooping trust`** on uplink `Te1/1/1` (or left Option 82 enabled when the relay rejects `giaddr=0.0.0.0` Option 82 packets). Trusting the uplink toward the DHCP server/relay immediately allows `DHCPOFFER` and `DHCPACK` through.
:::

:::warning Common Layer 2 security pitfalls on CCNA 200-301 v2.0
- **Forgetting `ip dhcp snooping trust` / `ip arp inspection trust` on switch uplinks**: blocks legitimate DHCP offers and ARP traffic across the entire access switch.
- **Enabling DAI on a VLAN containing static-IP servers without configuring ARP ACLs**: DAI drops every ARP from static hosts not listed in the DHCP snooping binding table.
- **Enabling Port Security on a port still in `dynamic auto` mode**: IOS XE rejects `switchport port-security` until you explicitly configure `switchport mode access` (or `trunk`).
- **Confusing Port Security `protect` vs `restrict` vs `shutdown`**: `protect` drops silently (no log/counter); `restrict` drops + logs/counts (port stays up); `shutdown` (default) drops + logs + **err-disables** the port.
- **Applying IPv6 RA Guard (`device-role host`) on the uplink to the real IPv6 router**: blocks legitimate Router Advertisements and breaks SLAAC for the entire VLAN.
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.7 Layer 2 security checklist
- Map rogue DHCP, ARP spoofing, broadcast storms, rogue IPv6 RAs, and unauthorized MACs to DHCP Snooping, DAI, Storm Control, RA Guard, and Port Security.
- Explain trusted vs untrusted ports, Option 82 (`no ip dhcp snooping information option`), the DHCP Snooping -> DAI dependency (plus ARP ACLs for static hosts), and Port Security `sticky` + `protect`/`restrict`/`shutdown` modes.
- Verify operation with `show ip dhcp snooping [binding]`, `show ip arp inspection statistics`, `show storm-control`, and `show port-security interface`.
:::
