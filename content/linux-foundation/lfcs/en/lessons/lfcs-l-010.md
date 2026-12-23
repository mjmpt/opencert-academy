---
id: lfcs-l-010
exam: lfcs
exam_version: No version identifier published on the current official pages checked
objective_ids:
- lfcs-networking-2
lang: en
title: Synchronize system time and verify the source
summary: Configure the host's approved time service, diagnose unsynchronized sources, and distinguish clock synchronization
  from timezone display.
origin: ai-draft
sources:
- url: https://chrony-project.org/doc/4.6/chronyc.html
  title: chronyc command reference, chrony 4.6
  checked: 2026-12-23
  expect:
  - The system clock is synchronised to the NTP clock
  - This command displays information about the current time sources
  - maximum allowed remaining correction
  - maximum allowed skew
- url: https://www.freedesktop.org/software/systemd/man/latest/timedatectl.html
  title: timedatectl manual
  checked: 2026-12-13
  expect:
  - Show current status of systemd-timesyncd.service
  - Show the same information as timesync-status
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Audit timestamps diverge
A regional logistics company reports that a Linux file server's audit timestamps differ from a trusted source by several minutes. The system uses chrony, but a recent firewall change may have blocked its time sources. You must check synchronization, restore access to an approved source, and avoid a disruptive clock jump while active jobs are running.
:::

## Wall clock, time sources and synchronization

### Clock, timezone, and synchronization are distinct

The system clock is the host's current wall-clock time. Coordinated Universal Time (UTC) is the common reference for timestamps across locations. A timezone controls how local time is displayed and interpreted; changing it does not correct a clock that is drifting. Logs and applications may display local time or UTC depending on configuration, so first compare normalized timestamps and confirm the host's timezone before declaring a synchronization fault.

Network Time Protocol (NTP) lets a host estimate time from configured sources and adjust its clock. A daemon such as chronyd or systemd-timesyncd performs ongoing synchronization. `timedatectl` can show timezone and time synchronization status, and on systems using systemd-timesyncd it can display service status. The command does not mean every Linux machine uses timesyncd. Check which service is installed and active before enabling or configuring anything.

Use one time daemon as the system's active clock discipline service unless the distribution explicitly documents a coordinated arrangement. Two independent daemons can compete to adjust the same clock, making status confusing and corrections unreliable. Check `systemctl status chronyd`, `systemctl status chrony`, and `systemctl status systemd-timesyncd` as appropriate for the distribution. Service names vary. Package names and unit names are not universally identical.

### Sources and status

A configured server is not necessarily a usable source. The host needs working name resolution or a configured IP, network reachability, and allowed traffic through firewalls. Verify the source list, then inspect synchronization state. For chrony, `chronyc sources -v` describes sources and selection state. A `*` indicates the current best source; `+` indicates a source combined with it. A `?` commonly indicates that the source is not currently selectable, often because there are insufficient measurements or reachability. Read the full output rather than relying on one character.

`chronyc tracking` reports system-level tracking information such as the reference identity, stratum, last offset, and leap status. “Not synchronised” is a clear signal that the daemon has not established synchronization. `chronyc sourcestats` provides source measurement statistics. These tools answer different questions: `sources` helps identify which peers are selectable, while `tracking` reports how the local clock relates to the selected reference.

Systemd-timesyncd users can run `timedatectl timesync-status` and `timedatectl show-timesync` for human-readable and machine-readable status. These commands apply to systemd-timesyncd. If chrony is active, use chrony tools for its details instead of treating empty timesyncd output as proof that the host has no time service.

### Slewing and stepping

A clock can be corrected gradually by speeding or slowing it, known as slewing. This avoids discontinuities but may take time when the offset is large. A step sets the clock forward or backward immediately. A step can affect scheduled jobs, log ordering, databases, distributed systems, and authentication checks. Chrony normally uses gradual correction; its `makestep` command can force a jump, but the chrony reference warns that some software can be seriously affected by jumps.

Choose correction behavior based on service impact and policy. A freshly installed host with a large initial offset may be configured to step during a controlled startup window. A busy production host should not receive an ad hoc jump merely because its time is wrong. Confirm the authoritative time sources and evaluate application impact first. Avoid using `date -s` as a substitute for configuring a synchronizer: a manual change does not keep time accurate afterward.

### Compare management tools

| Tool or action | What it answers | Operational limit |
| --- | --- | --- |
| `timedatectl status` | Timezone, local time, and general synchronization state | Does not provide chrony's full source-selection details |
| `chronyc sources -v` | Which chrony sources are reachable and selected | Requires chronyd and its control interface |
| `chronyc tracking` | How the local clock relates to its selected reference | Does not alone explain why an individual source is unreachable |
| `timedatectl timesync-status` | Detailed systemd-timesyncd status | Applies to systemd-timesyncd, not chrony |
| Manual clock setting | Immediate one-time correction | Does not provide ongoing synchronization and can disrupt workloads |

### Configuration ownership

Use approved organizational sources, such as internal NTP servers, when policy requires them. Chrony configuration commonly uses `server` or `pool` directives in its configuration file, with distribution-specific file locations and include mechanisms. Preserve existing vendor or site configuration unless you understand its role. After changing sources, reload or restart the correct daemon according to local service policy, then verify fresh measurements and synchronization. A successful service start proves only that the process ran, not that it selected a source.

Time synchronization also depends on network policy. A source may resolve but be unreachable, or packets may leave without replies. Check resolver state, route selection, host firewall, network firewall, and service logs in that order. Avoid opening broad firewall access; allow only the approved time traffic and source scope specified by the network team.

## Measure chrony recovery

A maintenance ticket identifies `ntp01.office.example` and `ntp02.office.example` as approved sources. The host runs chrony. Begin with current state and service status:

```text
timedatectl status
systemctl status chronyd
chronyc sources -v
chronyc tracking
```

If `chronyc` cannot contact the daemon, verify that chronyd is running and that the local control socket is available to the invoking user. If sources show no recent samples, test name resolution and routing to the approved names. A failed one-shot ping does not prove NTP failure because ICMP may be blocked. Use the organization's approved network diagnostics and inspect chronyd logs.

Review the active configuration before editing it. On a distribution whose configuration uses `/etc/chrony.conf`, a focused source configuration may look like this:

```text
server ntp01.office.example iburst
server ntp02.office.example iburst
```

The file location and whether these lines belong in a drop-in must be confirmed on the host. Do not duplicate source entries that already arrive through an included directory. Apply the change using the distribution's documented service operation, then verify:

```text
sudo systemctl restart chronyd
chronyc sources -v
chronyc tracking
```

Look for a selectable source and a synchronized tracking state. Allow time for measurements where needed. If the source remains unavailable, return to DNS, routing, and firewall evidence rather than repeatedly restarting the daemon. If the clock offset remains large, coordinate a correction window. Do not issue `chronyc makestep` on a production server without understanding the impact and authorizing the jump.

For a system using systemd-timesyncd instead, inspect `timedatectl timesync-status` and the service logs. Configure the approved servers through the active systemd-networkd or timesyncd configuration mechanism documented for that system. Then verify the reported server and synchronization state. Do not configure timesyncd and chrony simultaneously just to obtain a second status display.

Finally, record the source and observed status in the ticket. Compare a UTC timestamp from the host with an independent trusted reference. Keep timezone changes separate: if the clock is synchronized but users see an unexpected local display, correct the timezone policy rather than changing the synchronization sources.

The chrony 4.6 command reference documents `waitsync` for checking synchronization against limits. This example makes up to 30 checks at a two-second interval, allows at most 50 milliseconds of remaining correction, and leaves the skew limit unset with zero. Its failure exit status tells the automation that the synchronization requirement was not met. Pair it with `chronyc sources -v` to confirm that the selected source is approved. Choose the correction limit to match the service's acceptance criteria.

```console
$ chronyc waitsync 30 0.05 0 2
```

## Clock jumps and source misdiagnosis

- **Changing timezone to fix drift.** Timezone alters local display; it does not synchronize the system clock.
- **Assuming an active daemon is synchronized.** Confirm a selected source and tracking status.
- **Using timesyncd commands to diagnose chrony.** Match diagnostic tools to the running daemon.
- **Stepping a production clock without impact review.** A jump can reorder events and affect running applications.
- **Adding public sources against site policy.** Use the approved internal source list.
- **Restarting repeatedly without checking the path.** Resolve DNS, routing, firewall, and service evidence in sequence.

:::exam-lens Interpret time correction evidence
- Determine which time synchronization service manages the clock.
- Read source selection and synchronization status using the daemon's tools.
- Separate time drift from timezone display errors.
- Choose gradual correction or a controlled step based on operational risk.
- Verify source reachability and synchronization after configuration changes.
:::

## Record synchronization after the change

- A timezone changes presentation, while NTP synchronization disciplines the clock.
- Identify the active daemon before changing time configuration.
- Chrony source status and tracking output answer different diagnostic questions.
- systemd-timesyncd status commands do not report chrony's full state.
- Verify synchronization after a persistent source configuration change.
- Treat immediate clock steps as operationally disruptive changes.
