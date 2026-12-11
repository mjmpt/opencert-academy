---
id: rhcsa-l-5.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-5.1]
lang: en
title: "Scheduling tasks with at, cron, and systemd timers"
summary: "Schedule one-off work with at, recurring work with cron, and service-based schedules with systemd timers."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/crontab.1.html
    title: "crontab manual page (man7.org)"
    checked: 2026-12-11
    expect: ["crontab", "install"]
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

Three jobs need scheduling. A firmware reboot happens once tonight at 02:00. A log rotation report runs nightly at 01:15. A certificate renewal check runs every six hours tied to a service unit. Each scheduler answers a different shape: at for one-shot, cron for calendar recurrence, and systemd timers for service integrated schedules with persistence and missed-run handling. Choosing by shape rather than habit is the skill.

## What you need to know

### at executes once at a stated time

The at command queues a job for a specified time, reading commands from stdin or a file. atq lists pending jobs, atrm removes them by number, and at -c displays a queued job definition. The atd service must run for jobs to fire. One-shot jobs suit maintenance windows and delayed actions. Output defaults to local mail unless redirected in the job definition. Exam tasks create an at job and verify it with atq, then optionally execute a near-term job to prove the mechanism. Timezone awareness matters: at uses local system time unless otherwise specified.

Verify with atq before and after. A queued job nobody listed is a job nobody trusts.

### cron expresses calendar recurrence compactly

User crontabs edited with crontab -e carry five time fields for minute, hour, day of month, month, and weekday, followed by the command. System crontabs under /etc/cron.d add a user field. Preset directories such as cron.daily run scripts on schedules owned by system configuration. The crontab file format in man5 defines special strings such as @daily. Environment in cron is minimal, so absolute paths and explicit PATH or SHELL settings prevent the classic works interactively, fails scheduled bug. Logging goes to syslog or explicit files because cron mail handling varies.

Absolute paths always in cron. The scheduled environment is bare by design.

### Systemd timers schedule units natively

A timer unit with OnCalendar expressions triggers a paired service unit, replacing cron where service integration matters. Persistent=true runs missed schedules after downtime, a behaviour cron lacks. Battery-friendly RandomizedDelaySec spreads load. Timers integrate with journal logging and systemctl list-timers verification. Calendar expressions such as daily, weekly, or *-*-* 01:15:00 express the nightly report elegantly. Exam tasks create timer plus service pairs and verify with list-timers and status output, persistence judged after reboot where relevant.

Persistent timers catch up missed runs. Cron simply skips them. Choose per requirement.

### Choosing the scheduler is a design decision

One-shot maintenance maps to at or a delayed systemd invocation. Calendar recurrence maps to cron or timers. Service-coupled work with logging, ordering, and catch-up maps to timers. User-level convenience maps to user crontabs, guarded by crontab -l review. Each scheduler persists differently across reboots: at jobs survive if atd runs and spools persist, cron persists in user files, timers persist as enabled units. The CERT renewal check needs catch-up after downtime, which selects the timer. Naming the shape first prevents forcing every job into the familiar scheduler.

Shape first, scheduler second. One-shot, calendar, and service-coupled are different shapes.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the three-job scheduling setup and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Schedule tonight's reboot, the nightly report, and the six-hourly certificate check.

1. Queue the 02:00 one-shot reboot job with at and verify with atq.
2. Install the nightly report in a user crontab with absolute paths and output redirection.
3. Create the timer and service pair for the six-hourly check with persistence enabled.
4. Enable and start the timer, then verify with list-timers and status.
5. Dry-check each definition: cron syntax, timer calendar, and at job listing.

```bash
echo 'shutdown -h now' | at 02:00
atq
crontab -l
# 15 1 * * * /usr/local/bin/nightly-report.sh >> /var/log/nightly.log 2>&1
systemctl list-timers --all | head
systemctl status certcheck.timer --no-pager
```

The at queue proves the one-shot with atq rather than trusting submission. The crontab line uses absolute paths and explicit redirection because the scheduled environment provides neither conveniences. The timer pair is verified through list-timers, which shows next elapse and the paired unit. Scheduler choice follows job shape in each case.

| Scheduler | Shape | Persistence and catch-up |
|---|---|---|
| at | One-shot at a stated time | Queued spool, atd driven |
| cron | Calendar recurrence | skips missed runs silently |
| systemd timer | Service unit schedule | Persistent=true catches up |

## Common pitfalls

- **Relative paths in cron jobs.** Bare environments break them. Absolute paths everywhere shared.
- **Cron for catch-up duty.** Missed runs vanish. Timers with Persistent cover downtime.
- **Forgetting atd or timer enablement.** Definitions inert until enabled and started. Verify with listings.
- **Output nowhere.** Default mail handling varies. Redirect job output explicitly.
- **at jobs without atq checks.** Queued state is the proof before the hour strikes. List first.

## Exam focus

- Queue and verify one-off jobs with at and atq.
- Write cron entries with absolute paths and deliberate output.
- Create systemd timer and service pairs with persistence where needed.
- Select schedulers by job shape, not habit.

## Summary

- The three-job scheduling setup comes first: read the current state before changing anything.
- **at executes once at a stated time**: The at command queues a job for a specified time, reading commands from stdin or a file.
- **cron expresses calendar recurrence compactly**: User crontabs edited with crontab -e carry five time fields for minute, hour, day of month, month, and weekday, followed by the command.
- **Systemd timers schedule units natively**: A timer unit with OnCalendar expressions triggers a paired service unit, replacing cron where service integration matters.
- **Choosing the scheduler is a design decision**: One-shot maintenance maps to at or a delayed systemd invocation.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
