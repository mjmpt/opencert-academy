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

:::brief Performance & Observability Ticket: Tuned Profile & Persistent Journal
A latency-sensitive trading API shares a RHEL 10 host with periodic analytics jobs. You must switch the host to the appropriate **`tuned`** profile (matching either the recommended or workload-specific profile) so it persists across reboots, configure **`systemd-journald`** to store journals persistently under `/var/log/journal` so pre-reboot crash logs survive restarts, and filter errors for `myservice.service` quickly with `journalctl`.
:::

## Selecting and persisting kernel profiles with `tuned`

The **`tuned`** daemon applies curated sysctl, CPU governor, scheduler, and disk-elevator settings as named **profiles**, reapplying the selected profile automatically on every reboot:

| Common RHEL `tuned` profile | Workload bias |
|---|---|
| `throughput-performance` | Maximizes sustained disk/network throughput (batch, file, database servers) |
| `latency-performance` | Disables power-saving C-states to minimize scheduling/network latency |
| `virtual-guest` | Optimized default for RHEL virtual machines |
| `balanced` | Compromise between power savings and responsiveness |
| `powersave` | Minimizes electrical consumption |

Essential `tuned-adm` workflow:
- `tuned-adm list`: list all installed profiles plus the currently active profile.
- `tuned-adm active`: print the currently applied profile.
- `tuned-adm recommend`: print the profile RHEL recommends for the detected hardware/hypervisor.
- `sudo tuned-adm profile <name>`: apply `<name>` immediately and persist it across reboots (ensure `systemctl enable --now tuned` is active).

## Enabling persistent journal storage across reboots

By default (when `Storage=auto` in `/etc/systemd/journald.conf` and `/var/log/journal` does not exist), `systemd-journald` writes logs only into volatile RAM under `/run/log/journal`, so **every journal entry disappears on reboot**.

To preserve journals across reboots (a high-frequency EX200 objective):

1. Either create `/var/log/journal` with proper `systemd-journal` group ownership and setgid permissions (`mkdir -p /var/log/journal && systemd-tmpfiles --create --prefix /var/log/journal`), or set `Storage=persistent` in `/etc/systemd/journald.conf` (or a drop-in under `/etc/systemd/journald.conf.d/persistent.conf`).
2. Restart or flush journald (`systemctl restart systemd-journald` or `journalctl --flush`).
3. Confirm `/var/log/journal/<machine-id>/` contains `.journal` files and `journalctl --list-boots` survives a reboot.

## Querying `journalctl` and traditional `/var/log` files

RHEL pairs **systemd-journald** (binary indexed logs) with **`rsyslog`** (plain-text files under `/var/log/` such as `/var/log/messages`, `/var/log/secure` for auth/sudo/SSH, `/var/log/cron`, and `/var/log/maillog`).

| `journalctl` flag | Filter behavior |
|---|---|
| `-u <unit>` | Show entries for one systemd unit (e.g., `-u sshd -u myservice`) |
| `-p <prio>` | Filter by syslog priority (`emerg`, `alert`, `crit`, `err`, `warning`, `notice`, `info`, `debug`) and higher |
| `-b` / `-b -1` | Current boot only (`-b`) or **previous boot** (`-b -1`, requires persistent journal) |
| `--since` / `--until` | Time window (`--since "2026-12-23 08:00:00"`, `--since "1 hour ago"`) |
| `-f` / `-n 30` | Follow live log entries / show last 30 lines |
| `--list-boots` | List all recorded boot indices and timestamps |

## Hands-on RHEL 10 SSH lab: `tuned-adm` and persistent `journald`

Apply the latency profile, enable persistent journal storage, and isolate error logs for `myservice` directly in the RHEL 10 shell below:

```oca-lab
{
  "id": "rhcsa-l-3-3-tuned-journal-term",
  "type": "terminal",
  "title": "RHEL 10 Console: tuned Profiles & Persistent Journal Filtering",
  "prompt": "Complete the three RHEL 10 tuning and journal tasks at the prompt (try 'tuned-adm active' or 'cat /etc/systemd/journald.conf' first).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/etc/systemd/journald.conf": "[Journal]\n#Storage=auto\n#SystemMaxUse=\n"
  },
  "commands": {
    "tuned-adm active": "Current active profile: virtual-guest",
    "tuned-adm recommend": "virtual-guest",
    "tuned-adm list": "Available profiles:\n- balanced\n- latency-performance\n- powersave\n- throughput-performance\n- virtual-guest\nCurrent active profile: virtual-guest",
    "tuned-adm profile": "Applied profile: latency-performance (persisted via tuned.service).",
    "mkdir": "Created directory /var/log/journal",
    "systemd-tmpfiles": "Applied tmpfiles ownership (root:systemd-journal, mode 2755) to /var/log/journal.",
    "systemctl restart": "Restarted systemd-journald.service (flushed runtime journal to /var/log/journal).",
    "journalctl": "Dec 23 08:14:02 rhel10 myservice[1942]: [err] upstream timeout connecting to 10.10.2.5:5432\nDec 23 08:14:18 rhel10 myservice[1942]: [err] circuit breaker opened for db-pool"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Activate the latency-performance tuned profile.",
      "hint": "Try: sudo tuned-adm profile latency-performance",
      "accept": [
        "^(sudo\\s+)?tuned-adm\\s+profile\\s+latency-performance$"
      ],
      "success": "Switched active tuned profile to latency-performance and persisted it for reboots.",
      "diagnostics": [
        { "match": "tuned-adm\\s+active", "why": "tuned-adm active only displays the current profile. Use 'sudo tuned-adm profile latency-performance' to switch." },
        { "match": "tuned-adm\\s+recommend", "why": "recommend prints RHEL's default suggestion; apply latency-performance with 'sudo tuned-adm profile latency-performance'." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Create the persistent journal directory /var/log/journal (using mkdir -p).",
      "hint": "Try: sudo mkdir -p /var/log/journal",
      "accept": [
        "^(sudo\\s+)?mkdir\\s+(-p\\s+)?/var/log/journal/?$"
      ],
      "success": "Created /var/log/journal. Next, run systemd-tmpfiles --create --prefix /var/log/journal and restart systemd-journald on a real host.",
      "diagnostics": [
        { "match": "/run/log/journal", "why": "/run/log/journal is volatile tmpfs wiped on reboot. Persistent storage lives at /var/log/journal." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Query current-boot error-level logs for unit myservice using journalctl (-u myservice, -p err, -b).",
      "hint": "Try: journalctl -u myservice -p err -b",
      "accept": [
        "^(sudo\\s+)?journalctl\\s+.*-u\\s+myservice(\\.service)?.*-p\\s+(err|3).*(-b|--boot)",
        "^(sudo\\s+)?journalctl\\s+.*-p\\s+(err|3).*-u\\s+myservice(\\.service)?.*(-b|--boot)",
        "^(sudo\\s+)?journalctl\\s+.*(-b|--boot).*-u\\s+myservice(\\.service)?.*-p\\s+(err|3)"
      ],
      "success": "Filtered current-boot error entries for myservice cleanly.",
      "diagnostics": [
        { "match": "^(sudo\\s+)?journalctl\\s*$", "why": "Unfiltered journalctl dumps thousands of lines. Add -u myservice -p err -b." }
      ]
    }
  ]
}
```

## Proving persistence after reboot

```bash
sudo mkdir -p /var/log/journal
sudo systemd-tmpfiles --create --prefix /var/log/journal
sudo systemctl restart systemd-journald
ls -ld /var/log/journal /var/log/journal/*
journalctl --list-boots
tuned-adm active && systemctl is-enabled tuned
```

After a reboot, `journalctl --list-boots` shows both `-1` (previous boot) and `0` (current boot), proving pre-reboot evidence survived cleanly.

:::predict Predict before checking: you create `/var/log/journal` with `mkdir -p /var/log/journal`, do **not** run `systemd-tmpfiles` or restart `systemd-journald`, and immediately check `journalctl --disk-usage`. Why does journald still report logging only under `/run/log/journal`?
`systemd-journald` checks for `/var/log/journal` on startup or flush (`systemctl restart systemd-journald` or `journalctl --flush`). Until journald restarts or flushes, it continues writing exclusively into volatile `/run/log/journal`.
:::

:::warning Common tuning and journal pitfalls
- **Assuming `Storage=auto` persists journals without `/var/log/journal`**: if the directory does not exist, `auto` falls back to volatile RAM storage.
- **Applying `tuned-adm profile` while `tuned.service` is disabled**: confirm `systemctl is-enabled tuned` so the chosen profile reapplies after reboot.
- **Forgetting disk quotas on noisy servers**: cap persistent journal growth with `SystemMaxUse=500M` in `/etc/systemd/journald.conf` if logs grow rapidly.
- **Reading raw unfiltered `journalctl`**: always narrow by `-u`, `-p`, `-b`, and `--since` to isolate incidents rapidly.
:::

:::exam-lens EX200 objective rhc-3.3 tuning & logging checklist
- List, recommend, apply, and verify **`tuned`** profiles (`tuned-adm list / active / recommend / profile`) with `tuned.service` enabled.
- Enable **persistent systemd journals** (`/var/log/journal` + `systemd-tmpfiles` + `systemctl restart systemd-journald`, or `Storage=persistent`) and confirm across reboots with `journalctl --list-boots` and `-b -1`.
- Filter journals accurately (`-u`, `-p`, `-b`, `--since`, `--until`) and check traditional `/var/log/{messages,secure,cron}` logs when relevant.
:::
