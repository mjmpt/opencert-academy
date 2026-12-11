---
id: rhcsa-l-5.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-5.3]
lang: en
title: "Time service clients"
summary: "Configure time service clients with timedatectl and chronyd so system time stays synchronised."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["journal", "messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Authentication failures spike at 09:00 because a server clock drifted eleven minutes over the weekend, outside the Kerberos tolerance window. Certificate validation warnings multiply for the same reason. The administrator must inspect clock state, configure chronyd with internal time sources when external NTP is blocked, and prove synchronisation with tracking output. Time is infrastructure that fails silently until security mechanisms notice.

## What you need to know

### timedatectl reports the four clock questions

timedatectl shows local time, universal time, RTC time, time zone, and whether the system clock is synchronised. NTP active or inactive tells whether a time daemon is managing the clock. The timezone setting affects displayed local time while UTC stays fixed underneath. Setting the zone with timedatectl set-timezone writes /etc/localtime consistently. Exam tasks check timedatectl output fields literally, so knowing which line answers which question matters. A synchronised: no answer with NTP active points at daemon or source trouble rather than missing configuration.

Read all four lines before changing anything. Synchronised no has causes in both daemon and sources.

### chronyd disciplines the clock against sources

chronyd compares the system clock against configured NTP servers and steers it smoothly, slewing small errors and stepping large ones at startup within limits. Server directives in /etc/chrony.conf name sources, with iburst for fast initial acquisition at boot. chronyc tracking shows stratum, skew, offset, and synchronisation state. chronyc sources shows per-source offset and reachability. Internal networks point at domain controllers or stratum appliances when internet NTP is blocked by policy. Logging through syslog or file options aids diagnosis when sources flap.

Tracking output is the proof. Configured is not synchronised until tracking says so.

### Drift breaks security mechanisms first

Kerberos tickets tolerate minutes of skew, commonly five. TLS certificates validate against clock time at both ends. Log correlation across hosts becomes impossible when timestamps disagree, sabotaging incident investigation. Scheduled jobs fire at wrong wall times. These failures present as authentication, certificate, and scheduling bugs while the root cause is one summary line in timedatectl. Restoring sync fixes families of symptoms at once, which is why time checks belong near the top of any multi-symptom triage.

Multi-symptom security weirdness invites a clock check early. Cheap to test, expensive to miss.

### Persistence across reboot is daemon enablement

Chronyd must run now and be enabled at boot, the service quadrant lesson applied to time. RTC synchronisation with hwclock or timedatectl set-local-rtc choices affect dual-boot and hardware clock expectations on servers, fed by the synchronized clock at shutdown. Exam verification reboots or at minimum checks is-enabled plus tracking after a restart. Internal source environments also need firewall rules for UDP 123 to the chosen servers. Time configuration is complete when tracking shows a selected source with low offset after restart, not when the config file merely looks right.

Enable the daemon and prove tracking after restart. Config files do not steer clocks.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the eleven-minute Kerberos drift and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Fix the drifted server clock and prove synchronisation.

1. Read timedatectl output to confirm drift and synchronisation state.
2. Configure chronyd sources for the internal environment with iburst.
3. Restart chronyd and inspect chronyc tracking and sources.
4. Enable chronyd at boot and verify with is-enabled.
5. Confirm Kerberos-acceptable skew and correct timezone display.

```bash
timedatectl
timedatectl set-timezone Europe/Lisbon
systemctl enable --now chronyd
chronyc tracking
chronyc sources
timedatectl status | grep synchronised
```

The diagnosis reads clock state before touching configuration. Internal sources suit the blocked network, iburst converges fast at boot, and tracking plus sources prove selection and offset numerically. Enablement completes persistence, and the synchronised line closes the loop that Kerberos cares about.

| Command | Answers | Healthy sign |
|---|---|---|
| timedatectl | Clock, zone, sync state | Synchronised: yes |
| chronyc tracking | Stratum, offset, skew | Selected source, small offset |
| chronyc sources | Per-server reachability | Reach 377 on selected |
| systemctl is-enabled chronyd | Boot persistence | enabled |

## Common pitfalls

- **Trusting configured sources as sync.** Tracking output proves selection. Files only intend it.
- **Debugging Kerberos before clocks.** Skew mimics credential failure. Check timedatectl early.
- **External NTP in blocked networks.** Internal sources exist for this. Configure what the network permits.
- **Forgetting boot enablement.** Sync today, drift next month. Enable and verify.
- **Ignoring timezone as cosmetic.** Logs and schedules read local time. Set the zone deliberately.

## Exam focus

- Inspect clock state with timedatectl fields.
- Configure and verify chronyd against reachable sources.
- Enable time synchronisation persistently at boot.
- Recognise drift symptoms across security mechanisms.

## Summary

- The eleven-minute kerberos drift comes first: read the current state before changing anything.
- **timedatectl reports the four clock questions**: timedatectl shows local time, universal time, RTC time, time zone, and whether the system clock is synchronised.
- **chronyd disciplines the clock against sources**: chronyd compares the system clock against configured NTP servers and steers it smoothly, slewing small errors and stepping large ones at startup within limits.
- **Drift breaks security mechanisms first**: Kerberos tickets tolerate minutes of skew, commonly five.
- **Persistence across reboot is daemon enablement**: Chronyd must run now and be enabled at boot, the service quadrant lesson applied to time.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
