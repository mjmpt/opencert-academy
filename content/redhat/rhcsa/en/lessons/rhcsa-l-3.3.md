---
id: rhcsa-l-3.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-3.3]
lang: en
title: "Tuning profiles, logs, and journals"
summary: "Manage tuning profiles with tuned, locate and interpret system logs and journals, and preserve journals across reboots."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["journal", "messages"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A latency sensitive service shares a host with batch analytics. Default tuning treats both alike, batch IO periodically stalls the service, and after the next reboot the pre-crash logs everyone needs have vanished because the journal lived only in memory. The administrator must apply a suitable tuned profile for the workload, read the journal with filters that isolate the service, and enable persistent journal storage so evidence survives the reboot that testing requires.

## What you need to know

### Tuned profiles bias kernel settings for workloads

The tuned service applies collections of sysctl, scheduler, and device settings per profile. Listing profiles with tuned-adm list shows available choices such as throughput-performance for batch heavy hosts and latency-performance for interactive services, plus virtual-guest considerations. The active profile with tuned-adm active shows what is actually applied. Switching profiles changes settings immediately and records the choice for boot persistence through the tuned service. Profiles are workload decisions, not magic faster settings: a throughput profile can harm latency sensitive services sharing the host, which is the scenario tradeoff to reason about rather than blindly maximising benchmarks.

Choose profiles by workload sensitivity. The fastest sounding profile is often the wrong one for neighbours.

### The journal is the primary system log

systemd services log to the journal, queryable with journalctl by unit, priority, time range, boot, and message filters. journalctl -u servicename isolates one service. journalctl -p err surfaces errors only. The -b flag restricts to the current boot, and -b -1 reaches the previous boot after a restart, which is how pre-reboot evidence is recovered when persistence is enabled. Verbose output includes _SYSTEMD_UNIT and priority fields machine readable records. Traditional text logs under /var/log remain for services that write files directly, and both sources belong in a serious investigation.

Filter by unit, priority, and boot before reading volume. Unfiltered journals bury the signal.

### Persistent storage must be enabled deliberately

By default the journal may live only in volatile storage under /run/log/journal, vanishing at reboot. Creating /var/log/journal with proper ownership, or setting Storage=persistent in journald.conf, switches to disk backed storage under /var/log/journal that survives reboots. That detail matters less than the consequence: evidence preservation across the reboot your test requires. Disk quotas for journal storage live in the same configuration, preventing log floods from filling the filesystem. Exam tasks check for the directory and resulting persistence after reboot, so creating the directory before restarting logging services is the graded act.

Create /var/log/journal before the reboot whose logs you will need. Persistence after the fact is impossible.

### Log locations divide by writer, not by habit

Services logging through systemd appear in the journal. Services writing files appear under /var/log with names such as secure for authentication, maillog for mail, and cron for scheduled jobs. rsyslog forwards or files journal messages when configured. Knowing the writer decides the location: asking the filesystem for service messages the journal owns wastes the investigation. The administrator combines journalctl filters for service truth with targeted /var/log files for file-based writers, then cites precise timestamps in the ticket. Log fluency is really provenance fluency.

Ask who wrote the message to decide where it lives. Provenance beats habit.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the latency service journal preservation and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Apply a latency profile, enable persistent journals, and extract one service's errors.

1. List tuned profiles and identify the active one.
2. Apply the latency suitable profile and confirm with tuned-adm active.
3. Create persistent journal storage and restart the journal service.
4. Extract errors for the target service from the current boot with journalctl filters.
5. Reboot and prove the previous boot journal survived with journalctl --list-boots.

```bash
tuned-adm list
tuned-adm active
tuned-adm profile latency-performance
mkdir -p /var/log/journal
systemd-tmpfiles --create --prefix /var/log/journal
systemctl restart systemd-journald
journalctl -u myservice -p err -b --no-pager | tail -30
journalctl --list-boots | head
```

Profile listing precedes switching so the change is a decision rather than a guess. Creating the journal directory before restarting journald puts persistence in place for the coming reboot test. Filters by unit, priority, and boot turn a flood into evidence, and list-boots proves previous boot survival afterwards.

| Need | Command | Evidence |
|---|---|---|
| Active tuning profile | tuned-adm active | Current profile name |
| Service errors this boot | journalctl -u unit -p err -b | Filtered error lines |
| Previous boot errors | journalctl -b -1 -p err | Prior boot preserved on disk |
| Persistent journal ready | ls /var/log/journal | Directory with machine ID subdir |

## Common pitfalls

- **Maximising benchmarks with the wrong profile.** Neighbour workloads pay. Choose by sensitivity.
- **Assuming journals survive reboots.** Volatile storage vanishes. Create /var/log/journal first.
- **Reading unfiltered journals.** Volume hides signal. Filter by unit, priority, and boot.
- **Forgetting text log writers.** File-based services log under /var/log. Check provenance.
- **Switching profiles without verification.** tuned-adm active is the proof. Query after changing.

## Exam focus

- Apply and verify tuned profiles for the workload.
- Locate and interpret logs and journals with precise filters.
- Enable persistent journal storage before reboot tests.
- Prove previous boot evidence survives with list-boots.

## Summary

- The latency service journal preservation comes first: read the current state before changing anything.
- **Tuned profiles bias kernel settings for workloads**: The tuned service applies collections of sysctl, scheduler, and device settings per profile.
- **The journal is the primary system log**: systemd services log to the journal, queryable with journalctl by unit, priority, time range, boot, and message filters.
- **Persistent storage must be enabled deliberately**: By default the journal may live only in volatile storage under /run/log/journal, vanishing at reboot.
- **Log locations divide by writer, not by habit**: Services logging through systemd appear in the journal.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
