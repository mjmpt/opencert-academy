---
id: rhcsa-l-3.4
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-3.4]
lang: en
title: "Controlling services and transferring files securely"
summary: "Start, stop, and check the status of network services, and transfer files between systems securely."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man1/ssh.1.html
    title: "ssh manual page (man7.org)"
    checked: 2026-12-11
    expect: ["Secure Shell", "remote"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Outage Ticket: Failed Web Service & Stale Monitoring Port
Monitoring still shows green on TCP port 80 after a release, yet customers receive wrong responses because `httpd.service` failed to start while a rogue test process held port 80. You need to diagnose `httpd`'s exact systemd runtime and boot states, identify which process owns TCP port 80 with `ss`, pull the verified config bundle securely over SSH without leaking credentials, and restore `httpd` so it runs now and survives reboot.
:::

## Reading systemd unit states: runtime vs boot persistence

Every systemd service occupies two independent axes: **runtime state** (`active`, `inactive`, `failed`) and **boot enablement** (`enabled`, `disabled`, `static`, `masked`):

| State axis | Command | Meaning & operational consequence |
|---|---|---|
| **Loaded / Masked** | `systemctl status <unit>` | A **masked** unit symlinks to `/dev/null` and cannot start even manually until `systemctl unmask <unit>` |
| **Runtime active** | `systemctl is-active <unit>` | Returns `active`, `inactive`, or `failed` (exit `0` only if active) |
| **Boot enabled** | `systemctl is-enabled <unit>` | Returns `enabled` (starts at boot), `disabled`, `static`, or `masked` |
| **Both at once** | `systemctl enable --now <unit>` | Enables for next boot **and** starts immediately in one command |
| **Config reload vs restart** | `systemctl reload` vs `restart` | `reload` re-reads config without dropping active connections (when supported); `restart` stops and starts a new PID |

Always list every broken unit across the system quickly with `systemctl --failed`. Whenever you edit a unit file under `/etc/systemd/system/`, run **`systemctl daemon-reload`** before restarting the service so systemd re-reads the unit definition.

## Triangulating unit state, journal logs, and listening sockets

A service claiming `active (running)` is only half the story; confirm the kernel's live socket table with **`ss`** (`socket statistics`, replacing legacy `netstat`):

- **`ss -tlnp`**: lists **TCP (`-t`) listening (`-l`) numeric (`-n`) sockets with owning process (`-p`)**. Add `-u` (`-tulnp`) to include UDP listeners.
- If `httpd` fails with `Address already in use`, `ss -tlnp | grep :80` immediately names the exact conflicting PID and binary holding TCP port 80.

## Hands-on RHEL 10 SSH lab: systemd service triage & socket check

Diagnose the failed `httpd` unit, inspect TCP port 80 ownership, unmask/enable/start `httpd`, and verify both runtime and boot persistence right at the RHEL 10 console:

```oca-lab
{
  "id": "rhcsa-l-3-4-systemctl-ss-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Triangulate httpd with systemctl & ss",
  "prompt": "Inspect TCP port 80, unmask and start+enable httpd persistently, and verify active + enabled status.",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/etc/httpd/conf/httpd.conf": "Listen 80\nServerName web01.example.com\n"
  },
  "commands": {
    "systemctl status": "x httpd.service - The Apache HTTP Server\n     Loaded: masked (Reason: Unit httpd.service is masked.)\n     Active: inactive (dead)",
    "ss": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      511          0.0.0.0:80          0.0.0.0:*    users:((\"httpd\",pid=2410,fd=4))\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "systemctl unmask": "Removed \"/etc/systemd/system/httpd.service\".",
    "systemctl enable": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "systemctl start": "Started httpd.service.",
    "systemctl restart": "Restarted httpd.service.",
    "systemctl is-active": "active",
    "systemctl is-enabled": "enabled"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "List all listening numeric TCP sockets with process names using ss.",
      "hint": "Try: sudo ss -tlnp (or ss -tulnp)",
      "accept": [
        "^(sudo\\s+)?ss\\s+-[a-z]*t[a-z]*l[a-z]*n[a-z]*p[a-z]*(\\s*\\|\\s*grep.*)?$",
        "^(sudo\\s+)?ss\\s+-[a-z]*l[a-z]*t[a-z]*n[a-z]*p[a-z]*(\\s*\\|\\s*grep.*)?$",
        "^(sudo\\s+)?ss\\s+-[a-z]*t[a-z]*u[a-z]*l[a-z]*n[a-z]*p[a-z]*(\\s*\\|\\s*grep.*)?$"
      ],
      "success": "Listed listening TCP sockets with owning processes via ss.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?netstat", "why": "On RHEL 10, ss replaces legacy netstat. Use: sudo ss -tlnp" },
        { "match": "^(sudo\\s+)?ss\\s+-tln$", "why": "Add -p (ss -tlnp) so ss displays the owning process name and PID for each port." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Unmask httpd.service so systemd allows it to start.",
      "hint": "Try: sudo systemctl unmask httpd",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+unmask\\s+httpd(\\.service)?$"
      ],
      "success": "Removed the /dev/null mask symlink on httpd.service.",
      "diagnostics": [
        { "match": "systemctl\\s+(start|enable)\\s+httpd", "why": "httpd.service is currently masked! Run 'sudo systemctl unmask httpd' first." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Enable httpd to start at boot AND start it immediately in one command.",
      "hint": "Try: sudo systemctl enable --now httpd",
      "accept": [
        "^(sudo\\s+)?systemctl\\s+enable\\s+--now\\s+httpd(\\.service)?$",
        "^(sudo\\s+)?systemctl\\s+enable\\s+httpd(\\.service)?\\s+--now$"
      ],
      "success": "Enabled httpd.service persistently and started it immediately.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?systemctl\\s+start\\s+httpd", "why": "start alone does not survive a reboot! Use 'sudo systemctl enable --now httpd'." },
        { "match": "^(sudo\\s+)?systemctl\\s+enable\\s+httpd(\\.service)?$", "why": "enable alone does not start the service now! Add --now: sudo systemctl enable --now httpd" }
      ]
    }
  ]
}
```

## Transferring verified config bundles securely over SSH

Before restarting `httpd` with new configuration, transfer the bundle from the build server over SSH (`scp` or `sftp` with key auth, never embedding passwords on command lines where `ps` and `~/.bash_history` expose them) and verify its `sha256sum`:

```bash
scp -i ~/.ssh/id_ed25519 deploy@build:/bundles/httpd-conf.tar.gz /root/
sha256sum /root/httpd-conf.tar.gz
# Compare checksum against build server output, then test config syntax before restart:
sudo httpd -t
sudo systemctl restart httpd
systemctl is-active httpd && systemctl is-enabled httpd
sudo ss -tlnp | grep :80
```

:::predict Predict before checking: you edit a service configuration, run `sudo systemctl start httpd`, confirm `curl http://localhost` succeeds, and move on without running `enable`. After the EX200 grader reboots the VM, does the task pass?
No. `systemctl start` activates the unit for the current runtime session only. Every EX200 service objective requires persistence across reboot, which demands `systemctl enable --now httpd` (confirmed by `systemctl is-enabled httpd` returning `enabled`).
:::

:::warning Common service control and transfer mistakes
- **Trying to `start` or `enable` a masked unit**: masked units symlink to `/dev/null`; unmask them first with `systemctl unmask <unit>`.
- **Enabling without starting (or starting without enabling)**: verify **both** `systemctl is-active` and `systemctl is-enabled` independently.
- **Restarting a service before checking config syntax**: `httpd -t` or `sshd -t` catches broken syntax before you knock a running service offline.
- **Trusting `scp` exit code `0` without checking path and checksum**: confirm destination placement and `sha256sum` before extracting configs into `/etc`.
:::

:::exam-lens EX200 objective rhc-3.4 services & secure transfer checklist
- Inspect and control units (`systemctl status`, `is-active`, `is-enabled`, `start`, `stop`, `restart`, `reload`, `enable --now`, `disable --now`, `mask`/`unmask`, `daemon-reload`, `--failed`).
- Verify live network listeners and owning PIDs with `ss -tlnp` / `ss -tulnp`.
- Transfer files over SSH (`scp`, `sftp`, `rsync -e ssh`) with key authentication and verify integrity via `sha256sum`.
:::
