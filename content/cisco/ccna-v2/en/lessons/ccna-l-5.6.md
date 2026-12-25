---
id: ccna-l-5.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.6]
lang: en
title: "Interpreting syslog: message format, severity levels and facilities"
summary: "How to read an IOS log line, the eight syslog severity levels and what a configured level includes, facilities, where logs are sent and stored, and how accurate time makes logs useful."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-25
    expect: ["Emergency", "Debug"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-14/configuration_guide/sys_mgmt/b_1714_sys_mgmt_9300_cg/configuring_system_message_logs.html
    title: "System Management Configuration Guide, Cisco IOS XE 17.14.x (Catalyst 9300 Switches), Configuring System Message Logs [Cisco Catalyst 9300 Series Switches]"
    checked: 2026-12-25
    expect: ["severity level", "Single-digit code from 0 to 7"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 02:13 AM Outage Forensics: Reconstructing a 4-Minute Branch Drop With Incomplete Central Logs
A branch went offline from 02:13 to 02:17. The central syslog server captured `%LINK-3-UPDOWN` yet missed the `%LINEPROTO-5-UPDOWN` and `%OSPF-5-ADJCHG` lines sitting inside the router's local RAM buffer, and timestamps between two routers drifted by 4 minutes. Mastering the **8 syslog severity levels**, **IOS `%FACILITY-SEVERITY-MNEMONIC` syntax**, **`logging trap` filtering**, and **NTP synchronization** guarantees complete, correlatable audit trails.
:::

## Anatomy of a Cisco IOS XE syslog message

```text
*Nov 22 02:13:07.412: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to down
```

- **Leading `*` before timestamp**: indicates the device clock is **NOT synchronized** to an authoritative NTP source (`.` means NTP was configured yet lost sync; no prefix means NTP is synchronized).
- **`%FACILITY-SEVERITY-MNEMONIC`**:
  - **Facility (`LINEPROTO`, `LINK`, `OSPF`, `SYS`, `SPANTREE`)**: IOS subsystem generating the message. (Separately, the RFC 5424 syslog packet header carries a numeric protocol facility code, defaulting to **`local7`** on Cisco IOS, so central servers can sort network logs from Linux servers.)
  - **Severity (`0` to `7`)**: urgency code.
  - **Mnemonic (`UPDOWN`, `ADJCHG`, `RESTART`, `CONFIG_I`)**: concise event identifier.

## The eight syslog severity levels (0 = most severe, 7 = debug)

Memory aid: **"Every Awesome Cisco Engineer Will Need Ice cream Daily"**

| Level | Keyword | Meaning & Classic IOS XE Example |
|---|---|---|
| **`0`** | **Emergency** | System unusable |
| **`1`** | **Alert** | Immediate action required |
| **`2`** | **Critical** | Critical hardware / security failure (`%SPANTREE-2-BLOCK_BPDUGUARD`) |
| **`3`** | **Error** | Error condition (`%LINK-3-UPDOWN` interface physical state change) |
| **`4`** | **Warning** | Warning condition (`%PM-4-ERR_DISABLE`, `%SW_MATM-4-MACFLAP_NOTIF`) |
| **`5`** | **Notification** | Normal but significant (`%LINEPROTO-5-UPDOWN`, `%OSPF-5-ADJCHG`, `%SYS-5-CONFIG_I`) |
| **`6`** | **Informational** | Routine operational info (ACL `log` hits) |
| **`7`** | **Debugging** | Verbose `debug` output |

**Cumulative threshold rule (tested constantly on CCNA)**: configuring a severity level sends **that level AND EVERY LOWER NUMBER (more severe)**.
- `logging trap errors` (level `3`) sends levels **`0, 1, 2, 3`**, which is why the branch sent `%LINK-3-UPDOWN` (`3`) yet dropped `%LINEPROTO-5-UPDOWN` (`5`) and `%OSPF-5-ADJCHG` (`5`).
- Raising the trap threshold to **`logging trap notifications`** (`5`) captures levels **`0..5`**, including OSPF neighbor changes and config edits without flooding the server with level `6`/`7` noise.

## Syslog destinations, UDP 514, NTP, and config-change logging

| Destination | IOS XE Command | Operational Trade-off |
|---|---|---|
| **Console** | `logging console warnings` | Direct serial port; never set to `debugging` on busy routers (can stall CPU) |
| **VTY / SSH Monitor** | `logging monitor informational` + EXEC `terminal monitor` | Live alerts in your SSH session |
| **Local RAM Buffer** | `logging buffered 64000 informational` | Fast local triage (`show logging`), **erased upon reload** |
| **Central Syslog Server** | `logging host 10.0.0.20` + `logging trap notifications` | Default **UDP port `514`**; survives reboots and enables cross-device search |

### Complete production logging & NTP hardening template

```text
ntp server 10.0.0.10
service timestamps log datetime msec localtime show-timezone
service sequence-numbers
logging buffered 64000 informational
logging host 10.0.0.20
logging trap notifications
logging source-interface Loopback0
logging facility local7
logging console warnings
archive
 log config
  logging enable
  notify syslog
```

- **`service sequence-numbers`** numbers every log line sequentially so missing numbers immediately reveal dropped **UDP 514** packets (remember syslog over UDP 514 is unacknowledged; if continuous audit delivery is mandatory, check whether your SIEM supports TCP/TLS syslog).
- **`logging source-interface Loopback0`** ensures the SIEM always sees one stable management IP per router regardless of which uplink carries the packet.
- **`archive` -> `log config` -> `notify syslog`** logs every individual configuration command with the exact username directly to syslog (complementing `%SYS-5-CONFIG_I`, which only records *who entered and exited config mode*, not what commands they typed).
- **Rate-limiting syslog (`logging rate-limit 100 except warnings`)** protects the control-plane CPU and WAN bandwidth if a flapping port or ACL `log` hit floods thousands of informational (`6`) lines per second while still guaranteeing critical/warning (`0..4`) alerts pass.

### NTP verification and security when interpreting timestamps

Forensic correlation across multiple switches fails whenever clocks drift apart. When a log prefix shows `*` (unsynchronized) or `.` (previously synced, now lost), verify synchronization directly via **`show ntp status`** (confirm `Clock is synchronized, stratum <N>, reference is 10.0.0.10`) and **`show ntp associations`** (look for `*` indicating the active selected master peer and `+` indicating candidate backups). Enable **`ntp authenticate`** with trusted keys in production so a rogue host cannot inject fake time offsets and skew SIEM event ordering.

Also inspect **`show logging`** carefully during triage: verify the configured `Trap logging: level notifications` counter (`X message lines logged, Y message lines rate-limited, Z message lines dropped`) so you know whether gaps on the central server came from a high `logging trap` threshold, an ACL blocking UDP 514, or buffer overflow.

### Reconstructing the 02:13 AM incident cleanly

```text
Nov 22 02:13:07.412: %LINK-3-UPDOWN: Interface Gi0/0/0, changed state to down
Nov 22 02:13:07.415: %LINEPROTO-5-UPDOWN: Line protocol on Interface Gi0/0/0, changed state to down
Nov 22 02:13:07.430: %OSPF-5-ADJCHG: Nbr 10.255.0.1 on Gi0/0/0 from FULL to DOWN
Nov 22 02:17:11.902: %LINK-3-UPDOWN: Interface Gi0/0/0, changed state to up
Nov 22 02:17:20.118: %OSPF-5-ADJCHG: Nbr 10.255.0.1 on Gi0/0/0 from LOADING to FULL
```

Because there is no `%SYS-5-RESTART` entry, the router did **not** reload: the evidence proves a 4-minute physical WAN link flap on `Gi0/0/0` ready to attach directly to a carrier ticket.

### Exam-option differentiation: syslog levels, destinations, and timestamp prefixes

- **`logging trap errors` (level `3`) configured, yet `%OSPF-5-ADJCHG` (level `5`) is missing on SIEM**: cumulative downward filtering sends **levels `0..3` only**; raise to `logging trap notifications` (`5`).
- **Logs show `*Nov 22 02:13:07` vs `.Nov 22 02:13:07` vs `Nov 22 02:13:07`**: **`*`** = clock unsynchronized; **`.`** = previously synchronized to NTP, currently unreachable; **no prefix** = synchronized to NTP.
- **Need persistent logs across a switch power outage**: **`logging host`** (`UDP 514` central syslog), never `logging buffered` alone (RAM is erased on reload).
- **Configured `logging monitor informational` yet no live logs appear in SSH session**: missing EXEC-level **`terminal monitor`** command on that VTY session.

## Separating RFC 5424 facilities, ACL `log` hits, and debug cleanup

Two subtle operational details keep central SIEM pipelines clean and prevent CPU overload during live incident triage:
- **IOS subsystem name vs RFC 5424 protocol facility (`local0` to `local7`)**: in `%OSPF-5-ADJCHG`, `OSPF` is the human-readable IOS subsystem name, whereas **`logging facility local7`** sets the numeric facility tag inside the UDP 514 packet header so a central `rsyslog` or SIEM server can route Catalyst switches (`local6`) and core WAN routers (`local7`) into separate retention indexes cleanly.
- **ACL `log` vs `log-input` and mandatory `undebug all`**: adding `log` (level `6` Informational) to an ACL entry requires `logging trap informational` (`6`) to reach the central server (while `log-input` also records the ingress interface and source MAC). Remember that level `7` (`debug ip ospf adj`) bypasses normal rate limits when sent to the console or buffer, so always run **`undebug all`** (alias `u all`) immediately after capturing diagnostic output.

A router has `logging host 10.0.0.20` and `logging trap warnings`. Which of these three events arrive at `10.0.0.20`: (A) `%LINK-3-UPDOWN`, (B) `%PM-4-ERR_DISABLE`, (C) `%OSPF-5-ADJCHG`?

:::predict Determine which messages reach the central syslog server before checking:
**(A) and (B) arrive; (C) does NOT.** `warnings` is level **`4`**, so IOS XE forwards levels **`0` through `4`** (`3` Error and `4` Warning), while dropping level `5` (`Notification`) `%OSPF-5-ADJCHG`.
:::

:::warning Common syslog pitfalls on CCNA 200-301 v2.0
- **Reversing the severity scale**: **`0` (Emergency) is MOST severe**; **`7` (Debug) is LEAST severe**.
- **Forgetting that `logging trap <level>` is cumulative downward (`0..N`)**: `logging trap errors` (`3`) drops level `5` OSPF and line-protocol notices.
- **Ignoring the leading `*` on an IOS timestamp**: `*Nov 22 ...` proves NTP is not synchronized, making multi-router timelines unreliable.
- **Relying exclusively on `logging buffered`**: the local RAM buffer vanishes on reload, losing crash/power-failure evidence; always ship logs to a central **UDP 514** syslog host.
- **Setting `logging console debugging` on a live switch**: serial console I/O is slow and can lock up the control plane under load.
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.6 syslog checklist
- Parse `%FACILITY-SEVERITY-MNEMONIC` lines and explain leading `*`/`.` NTP timestamp indicators and `local7` syslog facility codes.
- Memorize all 8 severity levels (`0` Emergency -> `7` Debug) and predict exact messages forwarded under `logging trap <level>`.
- Configure central syslog (**UDP 514**), `logging buffered`, `logging source-interface`, `service timestamps log datetime msec`, `service sequence-numbers`, NTP, and `archive` config-change logging.
:::
