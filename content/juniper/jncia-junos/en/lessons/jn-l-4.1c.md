---
id: jn-l-4.1c
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-4.1]
lang: en
title: "Configuration groups, system logging, tracing, NTP, SNMP, archival and the rescue configuration"
summary: "How groups keep many devices consistent, how syslog and traceoptions differ, why time and SNMP matter for operations, and how archival and the rescue configuration protect you from mistakes."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/configuration-groups-usage.html
    title: "Configuration groups (Juniper documentation)"
    checked: 2026-11-24
    expect: ["apply-groups"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/topic-map/junos-rescue-configuration.html
    title: "Rescue configuration (Juniper documentation)"
    checked: 2026-11-24
    expect: ["request system configuration rescue save"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli/topics/task/junos-software-system-management-router-configuration-archiving.html
    title: "Archive configurations (Juniper documentation)"
    checked: 2026-11-24
    expect: ["archive"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/time-mgmt/topics/concept/ntp-time-servers.html
    title: "NTP time servers (Juniper documentation)"
    checked: 2026-11-24
    expect: ["NTP"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After a weekend outage, the post-incident review finds three problems. Router logs from different sites could not be lined up because the clocks were minutes apart. Two of the 40 branch switches had a different syslog server from the others, so their logs were missing. And when an engineer broke a switch's uplink configuration, nobody had a recent known-good copy. The network lead opens three action items: one standard block of system settings for all devices, consistent time, and a reliable way back from bad changes. Junos has a feature for each.
:::

## What you need to know

### Configuration groups

A **configuration group** is a named block of configuration that is written once and inherited where you apply it.

- Define it under `[edit groups <name>]` with the same hierarchy as the normal configuration.
- Apply it with `apply-groups <name>` at the top level or at a lower level.
- Statements written directly in the configuration take priority over inherited ones, so a device can override a group value locally.
- Groups support wildcards in names, for example `interfaces <ge-*>` to set the same MTU on every Gigabit Ethernet interface.
- `apply-groups-except` excludes one object from a group applied higher up.
- `show | display inheritance` shows the configuration with inherited statements expanded, so you can see what the device really uses.

### System logging

System log (syslog) messages record events: interface changes, commits, logins, protocol state changes, hardware alarms.

- Local files: `set system syslog file messages any notice` writes messages of severity notice and higher, from any facility, to `/var/log/messages`.
- Remote hosts: `set system syslog host 10.0.0.20 any notice`.
- Useful facilities: `any`, `authorization`, `interactive-commands`, `change-log`, `daemon`, `kernel`, `firewall`.
- Severities from most to least severe: emergency, alert, critical, error, warning, notice, info. A level includes everything more severe.

### Tracing

**Traceoptions** give detailed, protocol-specific debug output. They are configured under the feature, for example `protocols ospf traceoptions`, write to a file under `/var/log`, and are used briefly while troubleshooting.

| Feature | Syslog | Traceoptions |
|---|---|---|
| Purpose | Ongoing event record | Short-term detailed debugging |
| Scope | System-wide facilities and severities | One protocol or process |
| Volume | Low to moderate | High; can fill storage |
| Typical life | Permanent | Minutes to hours, then removed |

### NTP and time

Junos uses NTP to keep its clock accurate. Correct time matters for log correlation, certificate checks, commit history and scheduled commits. Configure servers with `set system ntp server <address>`, optionally marking one with `prefer`, and set the time zone with `set system time-zone`. Check with `show ntp associations` and `show ntp status`. A large initial offset can be corrected once with the operational command `set date ntp <server>`.

### SNMP

SNMP lets a network management system poll counters and receive traps. Basic settings are `snmp location`, `snmp contact`, a community with `authorization read-only` limited by `clients`, and a `trap-group` that sends traps to the NMS. SNMPv3 adds user authentication and encryption and should be preferred where the NMS supports it.

### Configuration archival

**Archival** copies the configuration to a remote server automatically. `transfer-on-commit` sends a copy on every commit; `transfer-interval` sends one on a schedule. The archive site is given as a URL, such as an SCP or FTP location. This gives you history beyond the 50 local rollback files and a copy that survives a hardware failure.

### The rescue configuration

The **rescue configuration** is a known-good configuration you save on purpose, for example after a successful build. `request system configuration rescue save` saves the active configuration as the rescue file. In configuration mode, `rollback rescue` loads it into the candidate, then you commit. Some platforms raise a chassis alarm until a rescue configuration exists.

### Where log and trace files live

Local log files and trace files are written under `/var/log`. Read them with `show log <file>`, for example `show log messages | last 30`. Junos rotates files when they reach a size limit and keeps a set number of old copies, so a busy file does not grow without bound. Trace files follow the same idea when you set `size` and `files` in the traceoptions `file` statement.

## How it works in practice

### One base group for all branches

```text
set groups BRANCH-BASE system time-zone Europe/Lisbon
set groups BRANCH-BASE system ntp server 10.0.0.10 prefer
set groups BRANCH-BASE system ntp server 10.0.0.11
set groups BRANCH-BASE system syslog host 10.0.0.20 any notice
set groups BRANCH-BASE system syslog host 10.0.0.20 authorization info
set groups BRANCH-BASE system syslog file messages any notice
set groups BRANCH-BASE system syslog file interactive-commands interactive-commands any
set groups BRANCH-BASE snmp location "Branch, see inventory"
set groups BRANCH-BASE snmp community nms-ro authorization read-only
set groups BRANCH-BASE snmp community nms-ro clients 10.0.0.50/32
set groups BRANCH-BASE system archival configuration transfer-on-commit
set groups BRANCH-BASE system archival configuration archive-sites "scp://backup@10.0.0.30/branch-configs"
set apply-groups BRANCH-BASE
```

The same file is loaded on all 40 switches with `load set`. Each switch keeps its own hostname, addresses and a local `snmp location` that overrides the group value. The archive site needs credentials, which are configured on the device and kept out of tickets.

### Checking inheritance and saving the rescue

```text
user@br-17> show configuration system syslog | display inheritance
user@br-17> show ntp associations
user@br-17> request system configuration rescue save
```

When a bad change breaks the uplink later, the engineer connects to the console and runs `rollback rescue` and `commit` in configuration mode.

### Separate shared defaults from device evidence

A configuration group is a source of inherited statements, not a second active configuration that automatically overrides local values. When two branches have different syslog destinations, inspect the effective configuration on each device before loading a replacement group. `show configuration system syslog | display inheritance` can show whether the expected group statement appears and whether a local statement is taking precedence. A group definition that is never applied cannot correct either device. For the two exceptions, decide whether the local value is intentional or stale, then remove or retain it according to the approved standard.

Keep operational time and log delivery in the same review because timestamps are only useful when they can be compared. NTP synchronization gives events a common time basis; remote syslog preserves records away from the device that produced them. Neither substitutes for the other. When validating a branch, check NTP associations and inspect the remote log receiver for a new event from that device. A configured server line proves intent, while a received event and synchronized association provide stronger operational evidence.

Use traceoptions only for a bounded diagnostic question. They can provide detailed protocol information that ordinary syslog does not, but their volume can consume storage. Define which symptom is being investigated, where the trace file is written, how long it should run, and who will remove the temporary setting. Confirm that normal syslog continues to work while tracing. This keeps a short investigation from becoming a long-running storage problem.

The rescue configuration and configuration archival serve different recovery needs. A rescue file is a deliberately saved known-good configuration on the device. Archival provides copies away from the device and can preserve a sequence of committed configurations. Saving a rescue after a successful baseline makes later recovery more useful, while off-box archival helps if the device or its local storage fails. Neither feature proves that a particular rollback is safe without checking its contents and the change history. Record when the rescue was saved, which approved baseline it represents, and whether the remote archive received the latest commit.

:::predict Evidence: two branch switches use a different syslog destination, clocks differ by minutes, and the shared group may be overridden locally. Which evidence separates a missing group application from a local override?
Answer: inspect the effective hierarchy with `show configuration system syslog | display inheritance`, confirm `apply-groups` is present, and compare the local statement with the inherited value before changing the group.
:::

:::warning Common pitfalls
- **Expecting a group to override local statements.** Local statements win. Remove the local value if the group should apply.
- **Forgetting `apply-groups`.** A group that is defined but not applied does nothing.
- **Leaving traceoptions on.** Trace files grow and can fill `/var/log`. Remove the statement after troubleshooting.
- **Logging only to local files.** If the device fails, the logs are gone. Send them to a remote server too.
- **Assuming rollback files are a backup.** They live on the same device. Use archival for off-box copies.
- **Never updating the rescue configuration.** An old rescue file can be as wrong as the bad change. Save a new one after each approved baseline change.
:::

:::exam-lens Exam focus
- Explain what configuration groups do and how `apply-groups` and inheritance work.
- Distinguish syslog from traceoptions and pick the right one for a need.
- Explain why NTP and SNMP are part of a standard build.
- Describe configuration archival and the rescue configuration and the commands to use them.
:::

## Summary

- Groups hold shared configuration; `apply-groups` inherits it; local statements win.
- `| display inheritance` shows what a device really uses.
- Syslog records events by facility and severity; traceoptions give short-term protocol debugging.
- NTP keeps clocks aligned for logs and certificates; SNMP feeds the monitoring system.
- Archival copies configurations off the device on commit or on a schedule.
- `request system configuration rescue save` stores a known-good configuration; `rollback rescue` restores it.
