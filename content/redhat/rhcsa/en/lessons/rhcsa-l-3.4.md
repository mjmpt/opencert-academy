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
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/deploying_web_servers_and_reverse_proxies/setting-up-the-apache-http-web-server
    title: "RHEL 10 Apache HTTP Server guide"
    checked: 2026-12-23
    expect:
      - "/etc/httpd/conf.modules.d/"
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "iproute2 socket display and filtering"
    checked: 2026-12-23
    expect:
      - "sport"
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
- If `httpd` fails with `Address already in use`, `ss -ltnp 'sport = :80'` reports the owner of the exact TCP listening port where process information is available.

## Hands-on RHEL 10 SSH lab: systemd service triage & socket check

Diagnose the failed `httpd` unit, inspect TCP port 80 ownership, unmask/enable/start `httpd`, and verify both runtime and boot persistence in the simulated RHEL 10 console.

```oca-lab
{
  "id": "rhcsa-l-3-4-systemctl-ss-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Triangulate httpd with systemctl & ss",
  "prompt": "Inspect TCP port 80, unmask and start+enable httpd persistently, and verify active + enabled status.",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Inspect TCP port 80, unmask and start+enable httpd persistently, and verify active + enabled status.",
  "files": {
    "/etc/httpd/conf/httpd.conf": "Listen 80\nServerName web01.example.com\n"
  },
  "commands": {
    "systemctl status": "x httpd.service - The Apache HTTP Server\n     Loaded: masked (Reason: Unit httpd.service is masked.)\n     Active: inactive (dead)",
    "ss": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "systemctl unmask": "Removed \"/etc/systemd/system/httpd.service\".",
    "systemctl enable": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "systemctl start": "Started httpd.service.",
    "systemctl restart": "Restarted httpd.service.",
    "systemctl is-active": "active",
    "systemctl is-enabled": "enabled",
    "ss -tlnp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "ss -tulnp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "ss -ltnp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "ss -ltunp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "systemctl unmask httpd": "Removed \"/etc/systemd/system/httpd.service\".",
    "systemctl unmask httpd.service": "Removed \"/etc/systemd/system/httpd.service\".",
    "systemctl enable --now httpd": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "systemctl enable --now httpd.service": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "systemctl enable httpd --now": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "systemctl enable httpd.service --now": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "sudo systemctl status": "x httpd.service - The Apache HTTP Server\n     Loaded: masked (Reason: Unit httpd.service is masked.)\n     Active: inactive (dead)",
    "sudo ss": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "sudo systemctl unmask": "Removed \"/etc/systemd/system/httpd.service\".",
    "sudo systemctl enable": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "sudo systemctl start": "Started httpd.service.",
    "sudo systemctl restart": "Restarted httpd.service.",
    "sudo systemctl is-active": "active",
    "sudo systemctl is-enabled": "enabled",
    "sudo ss -tlnp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "sudo ss -tulnp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "sudo ss -ltnp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "sudo ss -ltunp": "State   Recv-Q Send-Q Local Address:Port  Peer Address:Port Process\nLISTEN  0      128          0.0.0.0:22          0.0.0.0:*    users:((\"sshd\",pid=912,fd=3))",
    "sudo systemctl unmask httpd": "Removed \"/etc/systemd/system/httpd.service\".",
    "sudo systemctl unmask httpd.service": "Removed \"/etc/systemd/system/httpd.service\".",
    "sudo systemctl enable --now httpd": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "sudo systemctl enable --now httpd.service": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "sudo systemctl enable httpd --now": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service.",
    "sudo systemctl enable httpd.service --now": "Created symlink /etc/systemd/system/multi-user.target.wants/httpd.service -> /usr/lib/systemd/system/httpd.service.\nStarted httpd.service."
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "List all listening numeric TCP sockets with process names using ss.",
      "hint": "Try: sudo ss -tlnp",
      "accept": [
        "^(?:sudo\\s+)?ss\\s+\\-tlnp$",
        "^(?:sudo\\s+)?ss\\s+\\-tulnp$",
        "^(?:sudo\\s+)?ss\\s+\\-ltnp$",
        "^(?:sudo\\s+)?ss\\s+\\-ltunp$"
      ],
      "success": "Listed listening TCP sockets with owning processes via ss.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?netstat",
          "why": "On RHEL 10, ss replaces legacy netstat. Use: sudo ss -tlnp"
        },
        {
          "match": "^(sudo\\s+)?ss\\s+-tln$",
          "why": "Add -p (ss -tlnp) so ss displays the owning process name and PID for each port."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Unmask httpd.service so systemd allows it to start.",
      "hint": "Try: sudo systemctl unmask httpd",
      "accept": [
        "^(?:sudo\\s+)?systemctl\\s+unmask\\s+httpd$",
        "^(?:sudo\\s+)?systemctl\\s+unmask\\s+httpd\\.service$"
      ],
      "success": "Removed the /dev/null mask symlink on httpd.service.",
      "diagnostics": [
        {
          "match": "systemctl\\s+(start|enable)\\s+httpd",
          "why": "httpd.service is currently masked! Run 'sudo systemctl unmask httpd' first."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Enable httpd to start at boot AND start it immediately in one command.",
      "hint": "Try: sudo systemctl enable --now httpd",
      "accept": [
        "^(?:sudo\\s+)?systemctl\\s+enable\\s+\\-\\-now\\s+httpd$",
        "^(?:sudo\\s+)?systemctl\\s+enable\\s+\\-\\-now\\s+httpd\\.service$",
        "^(?:sudo\\s+)?systemctl\\s+enable\\s+httpd\\s+\\-\\-now$",
        "^(?:sudo\\s+)?systemctl\\s+enable\\s+httpd\\.service\\s+\\-\\-now$"
      ],
      "success": "Enabled httpd.service persistently and started it immediately.",
      "diagnostics": [
        {
          "match": "^(sudo\\s+)?systemctl\\s+start\\s+httpd",
          "why": "start alone does not survive a reboot! Use 'sudo systemctl enable --now httpd'."
        },
        {
          "match": "^(sudo\\s+)?systemctl\\s+enable\\s+httpd(\\.service)?$",
          "why": "enable alone does not start the service now! Add --now: sudo systemctl enable --now httpd"
        }
      ]
    }
  ]
}
```

## Transferring verified config bundles securely over SSH

Before restarting `httpd` with new configuration, transfer the bundle from the build server over SSH (`scp` or `sftp` with key auth, never embedding passwords on command lines where `ps` and `~/.bash_history` expose them) and verify its `sha256sum`:

```bash
# Transfer and inspect the archive in the private staging example below.
# After approval and installation, test the complete configuration before restarting:
sudo httpd -t
sudo systemctl restart httpd
systemctl is-active httpd && systemctl is-enabled httpd
sudo ss -ltnp 'sport = :80'
```

## Separate the Apache listener check from the configuration transfer

The Red Hat Enterprise Linux 10 Apache guide documents the main configuration under `/etc/httpd/conf/httpd.conf`, additional configuration under `/etc/httpd/conf.d/` and modules under `/etc/httpd/conf.modules.d/`. Capture the existing configuration and its includes before comparing a staged bundle. A transferred archive does not affect the daemon until its reviewed content is installed and the running service loads it. Use a private staging directory owned by the operator so the SSH client's unprivileged user can write the received file.

```bash
staging=$(mktemp -d)
scp -i ~/.ssh/id_ed25519 deploy@build.example.test:/bundles/httpd-conf.tar.gz "$staging/"
tar -tzf "$staging/httpd-conf.tar.gz"
sha256sum "$staging/httpd-conf.tar.gz"
```

The host and archive names are illustrative. Verify the server host key before transferring a configuration that will later be used by a system service. Compare the digest against the expected value delivered through the authenticated build process and review archive paths before staging. The checksum verifies bytes against the trusted expectation. It does not replace checking which site configuration belongs on this host. Back up the reviewed previous configuration and confirm ownership, permissions and SELinux labeling on installed files before validating the complete daemon configuration.

An exact listening-port filter avoids matching a service at port 8080 when the expected port is 80. The ss manual documents filtering by source or local port. An unexpected process on port 80 is a separate ownership decision and should not be stopped just to make the lab pass. Investigate it with the service owner and confirm which port the approved Apache instance should use. The simulated first lab task lists the reachable management socket before the masked service is started.

```console
$ sudo ss -ltnp 'sport = :80'
$ sudo systemctl is-active httpd
$ sudo systemctl is-enabled httpd
```

A successful syntax check establishes that Apache can read the validated configuration. Then verify enabled state, the actual socket and one request through the expected server name. A client on another network can see a different response from the loopback test because firewalld, address selection and virtual host matching are separate controls. For a service that must survive a reboot, test under the same dependency and network conditions as the normal startup. Record the exact live socket owner and request response alongside the startup status.

### Compare the installed configuration with the file you actually transferred

List archive contents under the private staging directory and compare the candidate virtual host configuration with the installed version. A parse check performed before installing the staged file still tests the active set on disk unless you explicitly pass a representative configuration tree. Verify any file the running service includes, such as a separate port or TLS configuration. If it points at a key or certificate outside the archive, check the references without copying private material into the ticket.

The approved start may still fail after configuration syntax passes. Review the unit journal for the precise reason and confirm that the address and port are still available. A stale PID from a previous attempt is not evidence that the new daemon is accepting connections. Run the exact socket query after startup as the appropriate administrator, then match it to the process and response that reached the client. If the check fails, restore the reviewed configuration and repeat the same test from the representative client.

:::predict Predict before checking: you start a previously disabled httpd service and confirm `curl http://localhost` succeeds. Will the service start automatically on the next boot?
Starting the unit covers the current boot. To arrange startup through the unit’s normal installed target, run `systemctl enable httpd`. If it also needs to start now, run `systemctl enable --now httpd`. Check `is-enabled` for the installed state and retest the service after reboot.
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
