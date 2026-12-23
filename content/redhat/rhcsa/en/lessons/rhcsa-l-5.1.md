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

:::brief Automation Ticket: One-Shot Maintenance, Nightly Cron & Persistent Timers
Operations has three distinct scheduling requests on a RHEL 10 server: queue a one-time reboot tonight at `02:00`, run `/usr/local/bin/nightly-report.sh` every morning at `01:15` under user `ops`, and trigger `certcheck.service` every six hours with automatic catch-up if the host was powered down during a scheduled run. Matching each task to **`at`**, **`cron`**, or **`systemd` timers** prevents silent missed runs and bare-environment script failures.
:::

## Picking the right RHEL scheduler by job shape

| Scheduler | Best workload shape | Persistence & missed-run behavior | Verification command |
|---|---|---|---|
| **`at`** (`atd.service`) | **One-shot** delayed command | Stored under `/var/spool/at`; runs once when `atd` is running | `atq`, `at -c <jobid>` |
| **`cron`** (`crond.service`) | Classic **recurring calendar** jobs | Skips runs missed while system was off (use `anacron` / `/etc/cron.daily` for catch-up) | `crontab -l [-u user]`, `/etc/cron.d/*` |
| **`systemd` timer** | **Service-coupled** recurring jobs | **`Persistent=true`** catches up missed runs on boot; native `journald` logging & `RandomizedDelaySec` | `systemctl list-timers --all` |

### 1. One-shot scheduling with `at`

Ensure `atd` is installed and active (`sudo systemctl enable --now atd`). Queue commands via stdin, inspect the queue with `atq`, view full job scripts with `at -c <id>`, and cancel with `atrm <id>`:

```bash
echo '/usr/sbin/systemctl reboot' | sudo at 02:00
sudo atq
```

### 2. Recurring calendar jobs with `cron`

User crontabs (`crontab -e`, or `sudo crontab -u ops -e` as root) use five time fields followed by the command:

```text
# min  hour  dom  month  dow   command
  15   1     *    *      *     /usr/local/bin/nightly-report.sh >> /var/log/nightly.log 2>&1
  */5  9-17  *    *      1-5   /usr/bin/logger "workday heartbeat"
```

System drop-ins under `/etc/cron.d/<name>` insert a **sixth field (username)** right after day-of-week (`15 1 * * * ops /usr/local/bin/nightly-report.sh`). Always write **absolute paths** in cron jobs because `crond` runs with a minimal `PATH` (`/usr/bin:/bin`), and redirect output explicitly rather than relying on local mail delivery. Access control lives in `/etc/cron.allow` (if present, only listed users may create crontabs) and `/etc/cron.deny`.

### 3. Service-coupled scheduling with `systemd` timers

A systemd timer pairs two unit files sharing a base name under `/etc/systemd/system/`:

- `/etc/systemd/system/certcheck.service` (`Type=oneshot`, `ExecStart=/usr/local/bin/certcheck.sh`, no `[Install]` needed because the timer activates it).
- `/etc/systemd/system/certcheck.timer`:

```ini
[Unit]
Description=Run certificate renewal check every 6 hours

[Timer]
OnCalendar=*-*-* 00/6:00:00
Persistent=true
RandomizedDelaySec=5m

[Install]
WantedBy=timers.target
```

Validate any `OnCalendar=` expression before enabling it using **`systemd-analyze calendar "*-*-* 00/6:00:00"`**, then run `systemctl daemon-reload` and `systemctl enable --now certcheck.timer`.

## Hands-on RHEL 10 SSH lab: `at`, `crontab`, and `systemd` timers

Verify queued `at` jobs, inspect `ops`'s crontab, and enable + verify `certcheck.timer` directly at the RHEL 10 console below:

```oca-lab
{
  "id": "rhcsa-l-5-1-cron-timer-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Manage at, User Crontabs & Systemd Timers",
  "prompt": "Complete the three scheduling tasks at the RHEL 10 prompt (try 'cat /etc/systemd/system/certcheck.timer' first).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/etc/systemd/system/certcheck.timer": "[Unit]\nDescription=Run certificate check every 6 hours\n\n[Timer]\nOnCalendar=*-*-* 00/6:00:00\nPersistent=true\n\n[Install]\nWantedBy=timers.target\n"
  },
  "commands": {
    "atq": "4\tThu Dec 24 02:00:00 2026 a root",
    "crontab -u ops -l": "15 1 * * * /usr/local/bin/nightly-report.sh >> /var/log/nightly.log 2>&1",
    "crontab -l": "no crontab for admin",
    "systemd-analyze calendar": "  Original form: *-*-* 00/6:00:00\nNormalized form: *-*-* 00/6:00:00\n    Next elapse: Wed 2026-12-23 18:00:00 UTC",
    "systemctl daemon-reload": "Reloaded systemd manager configuration.",
    "systemctl enable": "Created symlink /etc/systemd/system/timers.target.wants/certcheck.timer -> /etc/systemd/system/certcheck.timer.\nStarted certcheck.timer.",
    "systemctl list-timers": "NEXT                        LEFT       LAST PASSED UNIT            ACTIVATES\nWed 2026-12-23 18:00:00 UTC 1h 30m left n/a  n/a    certcheck.timer certcheck.service"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Display the crontab entries scheduled for user ops using crontab.",
      "hint": "Try: sudo crontab -u ops -l",
      "accept": [
        "^(sudo\\s+)?crontab\\s+-u\\s+ops\\s+-l$",
        "^(sudo\\s+)?crontab\\s+-l\\s+-u\\s+ops$"
      ],
      "success": "Verified ops crontab entry running /usr/local/bin/nightly-report.sh daily at 01:15.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?crontab\\s+-l$", "why": "crontab -l without -u checks the current user (admin). Target ops with: sudo crontab -u ops -l" }
      ]
    },
    {
      "id": "t2",
      "prompt": "Enable and start certcheck.timer persistently in one systemctl command.",
      "hint": "Try: sudo systemctl enable --now certcheck.timer",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+enable\\s+--now\\s+certcheck\\.timer$",
        "^(sudo\\s+)?systemctl\\s+enable\\s+certcheck\\.timer\\s+--now$"
      ],
      "success": "Enabled certcheck.timer under timers.target.wants and activated it immediately.",
      "diagnostics": [
        { "match": "certcheck\\.service", "why": "Enable the .timer unit (certcheck.timer), not the .service unit! The timer triggers certcheck.service on schedule." }
      ]
    },
    {
      "id": "t3",
      "prompt": "List all active systemd timers to verify certcheck.timer's next trigger time.",
      "hint": "Try: systemctl list-timers --all (or systemctl list-timers)",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+list-timers(\\s+--all)?$"
      ],
      "success": "Confirmed certcheck.timer is active and scheduled to trigger certcheck.service.",
      "diagnostics": [
        { "match": "systemctl\\s+status", "why": "status checks one unit; run 'systemctl list-timers --all' to inspect next elapse times across all timers." }
      ]
    }
  ]
}
```

## Proving scheduled jobs work end to end

```bash
sudo systemctl is-enabled atd crond certcheck.timer
sudo atq
sudo crontab -u ops -l
systemctl list-timers certcheck.timer
journalctl -u certcheck.service -b
```

:::predict Predict before checking: you create `/etc/systemd/system/certcheck.service` and `/etc/systemd/system/certcheck.timer`, run `systemctl daemon-reload`, and run `systemctl enable --now certcheck.service` instead of `certcheck.timer`. What goes wrong?
Enabling the `.service` unit runs it once at boot (if it had an `[Install]` section), while `certcheck.timer` remains inactive and disabled, so the six-hourly schedule never fires. Always enable and start the **`.timer`** unit (`systemctl enable --now certcheck.timer`).
:::

:::warning Common RHEL scheduling pitfalls
- **Omitting the username column in `/etc/cron.d/*` files**: user crontabs (`crontab -e`) have 5 time fields + command; `/etc/cron.d/*` system files require 5 time fields + **`user`** + command.
- **Using bare relative commands in cron**: write full paths (`/usr/bin/logger`, `/usr/local/bin/nightly-report.sh`) so cron's minimal `PATH` never breaks execution.
- **Forgetting `systemctl daemon-reload` after writing a new `.timer`/`.service` pair**: systemd will not recognize new unit files until reloaded.
- **Using `%` unescaped inside a crontab command**: cron interprets unescaped `%` as a newline; escape it as `\%` (for example `date +\%F`).
:::

:::exam-lens EX200 objective rhc-5.1 task scheduling checklist
- Schedule and inspect one-shot tasks with `at`, `atq`, `atrm`, and `atd.service`.
- Configure user crontabs (`crontab -u <user> -e / -l`) and system `/etc/cron.d/*` jobs with five-field schedules, absolute paths, and explicit redirection.
- Author and activate paired `.service` + `.timer` systemd units (`OnCalendar=`, `Persistent=true`, `systemd-analyze calendar`, `systemctl enable --now *.timer`, `systemctl list-timers`).
:::
