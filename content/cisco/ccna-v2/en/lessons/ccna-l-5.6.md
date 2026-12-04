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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 02:13 a branch went offline for four minutes, and the morning report asks whether the router failed. The router's log buffer holds hundreds of lines, and the central syslog server has only some of them. Timestamps on two devices disagree by several minutes, which makes it hard to line up events. The engineer must find the lines that explain the outage, decide which severity levels should go to the central server, and fix the configuration so the next investigation is easier.

## What you need to know

### What syslog is

Syslog is the standard way network devices report events: interfaces going up and down, routing neighbors changing, configuration changes, logins, hardware warnings. Devices store messages locally and can send them to a central **syslog server**, by default over UDP port 514. Central collection keeps logs when a device reboots and lets you search across devices.

### Reading an IOS message

```text
*Nov 22 02:13:07.412: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to down
```

| Part | Value | Meaning |
|---|---|---|
| Timestamp | `Nov 22 02:13:07.412` | When it happened, if time is set correctly |
| Facility | `LINEPROTO` | The software component that generated the message |
| Severity | `5` | Notice |
| Mnemonic | `UPDOWN` | Short code for the event type |
| Description | Line protocol ... down | What happened |

The format is `%FACILITY-SEVERITY-MNEMONIC: description`. An asterisk before the timestamp on many IOS releases means the clock is not synchronized to an authoritative time source.

### The eight severity levels

| Level | Keyword | Example |
|---|---|---|
| 0 | Emergency | System unusable |
| 1 | Alert | Immediate action needed |
| 2 | Critical | Critical condition, such as a hardware failure |
| 3 | Error | Error condition, such as an interface down (`%LINK-3-UPDOWN`) |
| 4 | Warning | Warning condition |
| 5 | Notice | Normal but significant, such as line protocol changes or OSPF neighbor changes |
| 6 | Informational | Informational messages, such as ACL log hits |
| 7 | Debug | Debug output |

A lower number is more severe. When you set a logging level, the device sends that level **and every more severe level**. `logging trap warnings` sends levels 0 to 4. `logging trap informational` sends 0 to 6. A common memory aid is "Every Awesome Cisco Engineer Will Need Ice cream Daily".

### Facilities

The word "facility" is used two ways:

- In the IOS message, the facility is the component name, such as LINK, LINEPROTO, OSPF or SYS.
- In the syslog protocol, each message also carries a **facility code** that tells the server what kind of source sent it. Network devices often use the local facilities local0 to local7, and IOS uses local7 by default. The server can file messages from different device types into different logs by facility.

### Destinations

| Destination | Command | Notes |
|---|---|---|
| Console | `logging console <level>` | Slows the device if many messages print; keep the level low |
| Terminal sessions | `logging monitor <level>` plus `terminal monitor` in the session | For SSH users |
| Local buffer | `logging buffered <size> <level>` | Lost at reload |
| Syslog server | `logging host <address>` and `logging trap <level>` | Central, searchable |

### Time matters

Logs from several devices only line up if their clocks agree. Configure NTP on every device and add timestamps with milliseconds:

```text
ntp server 10.0.0.10
service timestamps log datetime msec localtime show-timezone
```

`service sequence-numbers` adds a sequence number to each message, which shows when messages are missing.

### Logging configuration changes

IOS can also log every configuration change with the user who made it. The configuration change logger, under the `archive` configuration with `log config` and `logging enable`, records each command entered in configuration mode, and with `notify syslog` it sends those records to the syslog server. During an investigation this answers "what changed just before the outage" without guessing.

## How it works in practice

### Reading the outage

```text
Branch# show logging | include UPDOWN|ADJCHG
Nov 22 02:13:07.412: %LINK-3-UPDOWN: Interface GigabitEthernet0/0/0, changed state to down
Nov 22 02:13:07.415: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to down
Nov 22 02:13:07.430: %OSPF-5-ADJCHG: Process 1, Nbr 10.255.0.1 on GigabitEthernet0/0/0 from FULL to DOWN, Neighbor Down: Interface down or detached
Nov 22 02:17:11.902: %LINK-3-UPDOWN: Interface GigabitEthernet0/0/0, changed state to up
Nov 22 02:17:11.905: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to up
Nov 22 02:17:20.118: %OSPF-5-ADJCHG: Process 1, Nbr 10.255.0.1 on GigabitEthernet0/0/0 from LOADING to FULL, Loading Done
```

The WAN interface went down at 02:13:07 and came back at 02:17:11. OSPF followed it. There is no restart message such as `%SYS-5-RESTART`, so the router did not reload. This is a WAN link flap, and the next step is a ticket with the carrier, with these timestamps.

### Why some lines were missing centrally

```text
Branch# show running-config | include logging
logging host 10.0.0.20
logging trap errors
```

`logging trap errors` sends only levels 0 to 3. The OSPF and line protocol messages are level 5, so they never reached the server. The interface down message is level 3, so it did.

### The new configuration

```text
service timestamps log datetime msec localtime show-timezone
service sequence-numbers
ntp server 10.0.0.10
logging buffered 64000 informational
logging host 10.0.0.20
logging trap notifications
logging source-interface Loopback0
logging facility local7
logging console warnings
```

Levels 0 to 5 now go to the server, which includes neighbor and line protocol changes without the volume of informational messages. The buffer keeps more detail locally. Using a loopback as the source interface makes the server see a stable address for each device.

## Common pitfalls

- **Reading the level backwards.** 0 is the most severe; 7 is debug.
- **Setting the trap level too high in severity**, such as errors, and missing notices like neighbor changes.
- **Logging debug to the console on a busy device**, which can slow or stall it.
- **Unsynchronized clocks**, which make events across devices impossible to order.
- **Relying only on the local buffer.** It is lost at reload.

## Exam focus

- Break an IOS message into timestamp, facility, severity, mnemonic and description.
- Recall the eight severity levels and their numbers.
- Predict which messages a configured level sends.
- Know common destinations and commands for console, buffer, terminal and syslog server.
- Explain why NTP and timestamps matter for log analysis.

## Summary

- IOS messages follow `%FACILITY-SEVERITY-MNEMONIC: description`.
- Severity 0 Emergency is the most severe and 7 Debug the least.
- A configured level includes that level and all more severe ones.
- Syslog servers receive messages on UDP 514; the facility code helps sort them.
- NTP, timestamps and sequence numbers make logs reliable evidence.
