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
- **MIB (Management Information Base)**: hierarchical tree schema defining every readable/writable variable (e.g., `IF-MIB` interface counters, using **64-bit high-capacity counters** in v2c/v3 so Gigabit/10G interface octet counters do not wrap around between 5-minute polls!).
- **OID (Object Identifier)**: unique dot-separated numeric address of a single MIB variable.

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
snmp-server host 10.0.0.70 informs version 3 priv nms
snmp-server enable traps snmp linkdown linkup
```

**Important IOS XE quirk**: **`snmp-server user` lines NEVER appear in `show running-config`** for security reasons. Always inspect active SNMPv3 users, groups, and error counters via dedicated `show` commands:

```text
core-sw1# show snmp user
core-sw1# show snmp group
core-sw1# show snmp
```

`show snmp` exposes bad community/user counters immediately when the NMS reports polling timeouts.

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
