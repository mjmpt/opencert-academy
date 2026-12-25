---
id: ccna-l-5.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.4]
lang: en
title: "SNMP in network operations: managers, agents, MIBs, polls, traps and versions"
summary: "How SNMP collects device data and sends alerts, the roles of manager, agent, MIB and OID, the operations and ports, the security differences between SNMPv2c and SNMPv3, and a safe IOS configuration."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks (IETF)"
    checked: 2026-11-25
    expect: ["SNMP"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-17/configuration_guide/nmgmt/b_1717_nmgmt_9300_cg/configuring_simple_network_management_protocol.html
    title: "Network Management Configuration Guide, Cisco IOS XE 17.17.x (Catalyst 9300 Switches), Configuring Simple Network Management Protocol [Cisco Catalyst 9300 Series Switches]"
    checked: 2026-12-25
    expect: ["SNMP agent", "authPriv", "informs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monitoring Security Audit: Retiring Cleartext `public` SNMPv2c and Unreliable Traps Across 200 Devices
An audit flags 200 routers and switches running SNMPv2c with the default cleartext community string `public` and zero ACL restrictions, while last month's WAN outage missed several link-down alerts sent as unacknowledged traps. Migrating to **SNMPv3 `authPriv`**, restricting queries via an NMS ACL, and switching critical alerts from **Traps** to acknowledged **Informs** closes every finding cleanly.
:::

## SNMP architecture: Manager, Agent, MIB, and OID

- **SNMP Manager (NMS)**: central monitoring server that polls metrics for graphs and listens for asynchronous event notifications.
- **SNMP Agent**: daemon running on each router/switch that responds to polls and emits event notifications.
- **MIB (Management Information Base)**: hierarchical tree schema defining every readable/writable variable (e.g., `IF-MIB` interface counters). Under standard `mib-2` (`1.3.6.1.2.1`), **32-bit counters** (`ifInOctets`) wrap back to zero at `2^32` bytes (~4.29 GB), which takes just **3.4 seconds** on a saturated **10 Gbps** link and produces jagged sawtooth bandwidth graphs; **SNMPv2c/v3 64-bit high-capacity counters** (`ifHCInOctets`) eliminate counter wrap across 5-minute polling intervals.
- **OID (Object Identifier)**: unique dot-separated numeric address of a single MIB variable (for instance, `1.3.6.1.2.1.1.3.0` queries `sysUpTime`). Notice the difference between **`Get`** (reads one exact OID including its `.0` instance suffix), **`GetNext`** (walks to the next OID in tree order), and **`GetBulk`** (retrieves large interface or routing tables in far fewer UDP round-trips).

### Operations and exact UDP ports (memorize!)

| SNMP Operation | Direction | UDP Port | Role |
|---|---|---|---|
| **`Get` / `GetNext` / `GetBulk`** | Manager -> Agent | **UDP `161`** | Polls OID values (`GetBulk` fetches large tables efficiently in v2c/v3) |
| **`Set`** | Manager -> Agent | **UDP `161`** | Modifies device config (avoid/disable in production unless strictly required) |
| **`Trap`** | Agent -> Manager | **UDP `162`** | **Unacknowledged** fire-and-forget alert (lost silently during congestion) |
| **`Inform`** | Agent -> Manager | **UDP `162`** | **Acknowledged** alert (agent retries until NMS confirms receipt; v2c/v3) |

## SNMP version comparison and SNMPv3 security levels

| Version | Authentication | Encryption | Security Verdict |
|---|---|---|---|
| **SNMPv1** | Cleartext community string | None | Legacy; insecure |
| **SNMPv2c** | Cleartext community string | None | Adds `GetBulk`, 64-bit counters, `Inform`; still cleartext |
| **SNMPv3 `noAuthNoPriv`** | Username only (no hash) | None | Weak; avoid |
| **SNMPv3 `authNoPriv`** | **Hash (SHA)** | None | Authenticates sender, payload still readable |
| **SNMPv3 `authPriv`** | **Hash (SHA)** | **AES encryption** | **Production gold standard** (always pair with an NMS ACL) |

## Hardened IOS XE SNMPv3 `authPriv` configuration and verification

Remove legacy cleartext communities, lock SNMP queries to the NMS IP with an ACL, create a MIB view, group (`v3 priv`), user (`auth sha ... priv aes 128`), and acknowledged `informs`:

```text
no snmp-server community public RO
access-list 20 remark NMS monitoring server only
access-list 20 permit host 10.0.0.70

snmp-server view ALL iso included
snmp-server group MON v3 priv read ALL access 20
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server trap-source Loopback0
snmp-server host 10.0.0.70 informs version 3 priv nms
snmp-server enable traps snmp linkdown linkup
```

**Important IOS XE operational details and troubleshooting**:
- **`snmp-server user` lines NEVER appear in `show running-config`** for security reasons, because IOS XE hides localized SNMPv3 auth/priv key material. Always inspect active SNMPv3 users, groups, engine ID, and error counters via dedicated `show` commands:

```text
core-sw1# show snmp user
core-sw1# show snmp group
core-sw1# show snmp engineID
core-sw1# show snmp
```

- **Why `snmp-server trap-source Loopback0` matters**: without a fixed source interface, a router with redundant uplinks sends Traps and Informs from the outgoing physical link IP, which the NMS may drop or fail to match against inventory.
- **Reading `show snmp` error counters**: **`Unknown user names`**, **`Authentication failures`**, or **`Decryption errors`** point directly to mismatched `nms` username, SHA algorithm/password, or AES-128 privacy key (or a stale `engineID` after copying configs between chassis), whereas zero incoming packets alongside ACL counters points to **ACL `20`** or a firewall blocking **UDP `161`**.
- **Change-window rollout rule**: configure the SNMPv3 user, group, ACL, and `informs` host on the NMS **before** removing the legacy `no snmp-server community public RO` line so monitoring graphs never go blind during migration.

### Exam-option differentiation: SNMP versions, operations, and ports

- **Requirement mandates guaranteed delivery of link-down notifications**: choose **`Inform`** (`UDP 162`, acknowledged by NMS), never `Trap` (`UDP 162`, unacknowledged).
- **Requirement mandates BOTH message integrity/auth AND encrypted polling payloads**: choose **SNMPv3 `authPriv`** (`auth sha ... priv aes 128`), never `authNoPriv` or SNMPv2c.
- **NMS polling fails while router still sends alerts**: inspect **UDP `161`** reachability and NMS **ACL `20`** (`Informs`/`Traps` use outbound **UDP `162`**).
- **Need to verify SNMPv3 user parameters on IOS XE**: run **`show snmp user`**, never `show running-config`.

## Scalable NMS polling, `Set` restrictions, and Trap storm control

Understanding how NMS tools actually walk MIBs prevents polling storms and blind spots across a 200-device fleet:
- **`snmpget` vs `snmpwalk` vs `snmpbulkwalk`**: a single `Get` (`ifOperStatus.1`) fetches one exact scalar OID; `snmpwalk` issues sequential `GetNext` requests one row at a time (slow across 48-port switch stacks over high-latency WAN links); **`snmpbulkwalk`** leverages `GetBulk` (`SNMPv2c/v3`) to pull dozens of interface rows per UDP packet, dramatically reducing polling time and router CPU load.
- **Diagnosing `ifAdminStatus` vs `ifOperStatus`**: in `IF-MIB`, `ifAdminStatus=down(2)` proves an engineer configured `shutdown`, whereas `ifAdminStatus=up(1)` combined with `ifOperStatus=down(2)` points to a physical cable, SFP, or Layer 1 carrier fault.
- **Trap filtering and avoiding `SNMP Set` in production**: never enable blanket `snmp-server enable traps` without scoping categories (`snmp linkdown linkup`, `bgp`, `envmon`), because noisy MAC-notification or minor syslog traps can flood the NMS queue and bury critical `linkdown` alerts. Likewise, omit any **`write`** view from `snmp-server group MON v3 priv` so SNMP remains strictly read-only monitoring while configuration edits move exclusively to SSH/TACACS+, Ansible, or NETCONF/RESTCONF. Finally, if a switch hardware chassis is replaced via RMA, remember that its auto-generated `snmp-server engineID` changes, requiring you to re-synchronize the SNMPv3 user's localized auth/priv keys on both the switch and the NMS.

:::predict Diagnose before checking: why did `show running-config | include snmp-server user` return zero lines right after configuring SNMPv3 user `nms`?
IOS XE **intentionally hides `snmp-server user` definitions from `show running-config`** to protect authentication and privacy keys. Confirm the user exists and verify its auth/priv algorithms using **`show snmp user`**.
:::

:::warning Common SNMP pitfalls on CCNA 200-301 v2.0
- **Mixing up UDP 161 and UDP 162**: polling (`Get`/`GetBulk`/`Set`) targets agent **UDP 161**; notifications (`Trap`/`Inform`) target manager **UDP 162**.
- **Assuming Traps guarantee alert delivery**: Traps are unacknowledged UDP packets; configure **`informs`** when guaranteed delivery matters.
- **Configuring SNMPv3 `authNoPriv` thinking it encrypts traffic**: only **`authPriv`** (`v3 priv`) encrypts SNMP payloads (using AES).
- **Leaving `public`/`private` or RW communities without an ACL**: exposes sensitive topology data and allows unauthorized modifications across the network.
- **Polling 10 Gbps links with legacy 32-bit counters**: counters wrap around within seconds, corrupting bandwidth graphs; use v2c/v3 64-bit `IF-MIB` counters.
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.4 SNMP checklist
- Define Manager, Agent, MIB, and OID, and match operations to exact ports (`Get`/`GetNext`/`GetBulk`/`Set` on **UDP 161**; `Trap`/`Inform` on **UDP 162**).
- Contrast unacknowledged **Traps** vs acknowledged **Informs**, and compare SNMPv1/v2c cleartext communities against SNMPv3 `noAuthNoPriv`, `authNoPriv`, and **`authPriv`**.
- Read and build a hardened IOS XE SNMPv3 `authPriv` config (ACL, view, group, user, host `informs`) and verify via `show snmp user`, `show snmp group`, and `show snmp`.
:::
