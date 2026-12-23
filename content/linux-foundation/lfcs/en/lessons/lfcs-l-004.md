---
id: lfcs-l-004
exam: lfcs
objective_ids:
- lfcs-operations-deployment-3
lang: en
title: Schedule repeatable command execution
summary: Select cron or systemd timers based on the job's runtime needs, missed-run behavior, environment, and logging
  requirements.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man5/crontab.5.html
  title: crontab(5) Linux manual page
  checked: '2026-12-13'
  expect:
  - Each user can define their own crontab
  - SHELL is set to /bin/sh
- url: https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html
  title: systemd.timer manual
  checked: '2026-12-13'
  expect:
  - OnCalendar=
  - Persistent=
  - AccuracySec=
- url: https://www.freedesktop.org/software/systemd/man/257/systemd-analyze.html
  title: "systemd-analyze manual, systemd 257"
  checked: '2026-12-23'
  expect:
  - "next iterations relative to the specified point in time"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief A weekly export with a missed window
A medical billing company receives a nightly export from a partner. The job must run as a restricted service account, write logs for the on-call team, and recover after a maintenance reboot. The previous administrator placed a command in root's crontab, but it silently failed because it relied on an interactive shell variable and a relative path.
:::

## Cron and systemd timer schedules

### Choose a scheduler for the job

Linux systems commonly use cron or systemd timer units for scheduled command execution. Cron is a compact schedule-and-command mechanism. A crontab line expresses calendar fields followed by a command, and a user's crontab runs commands under that user's identity. Cron is well suited to straightforward periodic jobs when the command handles its own locking, logging, environment, and failure reporting.

A systemd timer activates a service unit. The service describes how the job runs, while the timer describes when it runs. This split makes the command's user, working directory, environment, resource controls, and output handling explicit in a service definition. Systemd timers can express calendar events such as a weekly maintenance run or monotonic events such as a delay after boot. A timer may be preferable when the job should use systemd supervision and journal records or needs catch-up behavior after the timer was inactive.

Neither scheduler guarantees that the task's work is correct. The command should return meaningful exit status, avoid unsafe overlap, and handle partial completion. For a transfer job, use a lock or another concurrency strategy so a slow run does not overlap the next scheduled run. Design the operation to be safe if retried after interruption.

### Understand cron fields and execution context

A standard cron command line contains five time fields: minute, hour, day of month, month, and day of week, followed by the command. System crontab files can include a username field. A user's crontab does not include that username field because the crontab owner supplies the identity. If both day-of-month and day-of-week fields are restricted, cron runs when either field matches. This detail can create a much broader schedule than an administrator intended.

Cron is not an interactive login shell. The documented environment includes `SHELL`, `HOME`, and `LOGNAME`, with `SHELL` set to `/bin/sh` by default on the Linux manual page. A cron task may not inherit the user's interactive `PATH`, shell startup files, locale, or application credentials. Use absolute command paths, set only the environment values the task needs, and avoid depending on aliases or shell functions. Redirect output or arrange notification so failure is observable. A command that prints an error to an unattended terminal has not created a useful alert.

### Understand systemd timer behavior

A timer unit usually has the same base name as the service it activates. `OnCalendar=` expresses wall-clock scheduling; monotonic directives such as `OnBootSec=` or `OnUnitActiveSec=` express intervals relative to system events. The timer may have several activation expressions. A systemd timer does not mean every task invocation is queued separately. If a scheduled activation occurs while a timer is inactive and `Persistent=true` is configured for a calendar timer, systemd records the last trigger and activates the service when the timer becomes active if an event was missed. This produces a catch-up run, not a replay of every missed occurrence.

Timer accuracy is a scheduling window rather than a promise to execute at an exact instant. `AccuracySec=` controls how far the event may be shifted within its configured window. The documented default is one minute. For routine maintenance this can help systemd coalesce wakeups. If a strict time boundary matters, test the actual service and timer behavior, and choose a suitable accuracy. Calendar expressions also depend on a correct realtime clock. Systems with unsynchronized clocks can evaluate calendar events at unintended times.

### Separate scheduling, execution, and evidence

A scheduler decides when to activate work. The command or service unit defines what actually runs. Monitoring defines how an operator learns that it succeeded or failed. Keep these responsibilities visible. For a systemd service, specify a dedicated account with the least privileges needed, an absolute executable path, and explicit paths for inputs and outputs. For cron, use a service account's crontab when practical instead of giving a general job unrestricted root access.

The job should log start time, completion status, and enough context to diagnose the result without exposing credentials or sensitive records. Keep logs bounded through the system's normal log management. Set timeouts or use a supervisor where a hung process could block later work. Before a production schedule is enabled, run the command manually as the target identity with the same environment and working directory. Then verify the next scheduled activation and an intentional failure path.

| Requirement | Cron | systemd timer and service |
|---|---|---|
| Simple recurring shell command | Five calendar fields plus command | Calendar timer activates a service |
| Explicit service identity and sandbox settings | Usually managed in command or account setup | Defined in the service unit |
| Catch up after timer was inactive | Behavior depends on cron implementation and host uptime | `Persistent=true` supports a catch-up activation for calendar timers |
| Inspect execution state | Cron logs and command-specific output | `systemctl`, service status, and journal |
| Interval after activation or boot | Usually represented with calendar fields | Monotonic timer directives such as `OnBootSec=` |

## Validate the next export date

For a weekly partner export, first create a script that uses absolute paths, validates input, writes to a temporary output, and atomically renames the completed file. Run the script as the intended account before scheduling it. If using cron, edit that account's crontab rather than adding an undocumented line to root's schedule:

```cron
SHELL=/bin/sh
PATH=/usr/sbin:/usr/bin:/sbin:/bin
MAILTO=ops@example.invalid
15 2 * * 1 /usr/local/sbin/partner-export >> /var/log/partner-export.log 2>&1
```

This runs at 02:15 each Monday according to cron's time interpretation. Confirm the local timezone, file ownership, and log rotation policy. A production mail address must be configured for the site; the example domain is reserved and will not deliver mail. Where supported by the installed `crontab` command, test the file syntax before installing it. A syntax check cannot prove the command has permission to read the input or reach the partner.

For a service already managed with systemd, make the execution details explicit. The service and timer below run the export at 02:15 each Monday, with a catch-up activation if the calendar timer was inactive during a scheduled event:

```ini
# /etc/systemd/system/partner-export.service
[Unit]
Description=Export partner billing records

[Service]
Type=oneshot
User=partner-export
Group=partner-export
ExecStart=/usr/local/sbin/partner-export
```

```ini
# /etc/systemd/system/partner-export.timer
[Unit]
Description=Run partner billing export every Monday

[Timer]
OnCalendar=Mon *-*-* 02:15:00
Persistent=true
AccuracySec=1min

[Install]
WantedBy=timers.target
```

After placing unit files, reload systemd's unit definitions, enable and start the timer, then inspect its state and next activation. A `Type=oneshot` service is appropriate for a command that starts, performs work, and exits. Add service hardening only after checking what the script needs to access. A restrictive setting that prevents access to the input directory can turn a scheduled job into a recurring failure.

```console
$ sudo systemctl daemon-reload
$ sudo systemctl enable --now partner-export.timer
$ systemctl list-timers partner-export.timer
$ sudo systemctl start partner-export.service
$ systemctl status partner-export.service
$ journalctl -u partner-export.service --since today
```

The manual service start validates execution but does not validate the calendar expression. The timer listing helps check the next trigger. Review the journal after the actual scheduled run and verify the resulting export with the consuming application. If a missed window should not trigger a late export, omit catch-up behavior and document that decision. If every interval matters, store work state in the application rather than assuming a scheduler will replay each elapsed time.

Use the systemd 257 calendar analyzer to check the schedule without waiting a week or starting the job. The explicit UTC suffix and fixed base time in this example make the next scheduled event deterministic. The sample shows two lines of the output. The timer file above uses local time because its expression has no time zone. If the partner cutoff is specified in UTC, add the same UTC suffix to the timer's `OnCalendar=` expression and verify the loaded configuration separately.

```console
$ systemd-analyze calendar --base-time='2026-12-23 00:00:00 UTC' 'Mon *-*-* 02:15:00 UTC'
Normalized form: Mon *-*-* 02:15:00 UTC
    Next elapse: Mon 2026-12-28 02:15:00 UTC
```

## Scheduling and execution failures

- **Assuming cron has the interactive environment.** It may use a limited `PATH` and `/bin/sh`. Use absolute paths and set required values explicitly.
- **Misreading day fields.** Restricted day-of-month and day-of-week fields can match with OR behavior. Check the actual run frequency.
- **Putting the username in a user crontab.** The username field is for system crontab formats. A user's own crontab already runs as its owner.
- **Expecting exact timer precision.** `AccuracySec=` permits a scheduling window. Do not promise second-level timing from a general timer.
- **Treating `Persistent=true` as replay of every missed run.** It causes an activation after a missed calendar event, not a backlog of every event.
- **Failing to test failure reporting.** Run under the target account and verify logs, alerts, permissions, and output validation.

:::exam-lens Cron environments and timer activation
- Translate a requested schedule into the correct cron fields or systemd calendar expression.
- Distinguish a user's crontab from a system crontab that includes a username field.
- Explain why cron commands need an explicit environment and absolute paths.
- Choose systemd timers when the execution should be represented and supervised as a service.
- Describe catch-up behavior and accuracy limits for calendar timers.
:::

## Record when the export ran

- Cron and systemd timers schedule commands, but the job must still handle errors, overlap, and partial completion.
- Cron runs with a defined execution identity and a limited environment, so set paths and required variables explicitly.
- A systemd timer activates a service whose identity and execution settings can be reviewed separately.
- `Persistent=true` can trigger a catch-up run after an inactive period, while `AccuracySec=` allows timing variation.
- Validate the command as its target user, inspect scheduler logs, and verify the produced result.
