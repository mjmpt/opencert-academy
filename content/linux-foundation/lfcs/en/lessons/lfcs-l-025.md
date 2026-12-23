---
id: lfcs-l-025
exam: lfcs
lang: en
objective_ids:
- lfcs-essential-commands-2
origin: ai-draft
status: draft
title: Build and troubleshoot a systemd service
summary: Create a service unit, activate it, and trace startup failures through systemd status and journal output.
sources:
- title: systemd.service
  url: https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html
  checked: '2026-12-13'
  expect:
  - Commands that are executed when this service is started
  - Unless Type=forking is set
- title: systemctl
  url: https://www.freedesktop.org/software/systemd/man/latest/systemctl.html
  checked: '2026-12-13'
  expect:
  - Reload the systemd manager configuration
  - Start (activate) one or more units
- title: systemd.unit
  url: https://www.freedesktop.org/software/systemd/man/latest/systemd.unit.html
  checked: '2026-12-13'
  expect:
  - "System Unit Search Path"
exam_version: No version identifier published on the current official pages checked
---

:::brief An inventory receiver needs a managed service
A regional food distributor runs a small inventory receiver on a Linux server. The receiver works when an operator starts it from a shell, but it does not return after a reboot, and its error output disappears when the session closes. The operations ticket asks for a managed service with a clear startup result and useful failure evidence.
:::

## Service type, startup and installation

A service unit describes how systemd starts and supervises a process. The unit file names the executable, its working directory and identity where needed, dependencies, and behavior after exit. For a conventional long-running program that stays in the foreground, `Type=exec` is useful because systemd reports a startup failure if executing the binary itself fails. `Type=simple` considers the process started as soon as it is launched, before systemd has confirmed the `execve()` call succeeded. Use a readiness-aware type only if the program implements the notification protocol. A daemon that forks itself may require `Type=forking`, but a foreground mode is generally simpler to supervise.

System unit files commonly live in `/etc/systemd/system`, while vendor-provided units commonly live below `/usr/lib/systemd/system` or `/lib/systemd/system`, depending on distribution. Local administrator changes belong in `/etc/systemd/system`. A unit has sections such as `[Unit]`, `[Service]`, and `[Install]`. `Description=` labels the unit. `ExecStart=` gives the command. `WorkingDirectory=` controls its working directory. `User=` and `Group=` select the account for the process. `Restart=on-failure` can recover from an unclean exit, but repeated failure is subject to start rate limiting. Restart policy does not repair bad configuration or missing files.

Systemd does not interpret `ExecStart=` as a shell command line. It parses arguments and executes the program directly. Shell operators such as `>`, `&&`, pipes, and variable expansion therefore do not work as a shell would process them. If shell behavior is truly needed, explicitly invoke a shell with an appropriate command string, while considering quoting and injection risks. Prefer a dedicated executable and arguments.

A unit file being present does not mean systemd has loaded it. After adding or changing a unit, run `systemctl daemon-reload`. This asks the manager to reread unit definitions. It does not start the service. `systemctl start` starts it now. `systemctl enable` arranges for activation through the unit's installation links at boot. Enablement and current runtime state are separate: a unit may be enabled but stopped, or running but disabled.

| Action | Purpose | Typical command |
|---|---|---|
| Reload unit definitions | Make systemd reread changed files | `systemctl daemon-reload` |
| Start now | Request immediate activation | `systemctl start inventory-receiver.service` |
| Enable at boot | Connect the unit to its install target | `systemctl enable inventory-receiver.service` |
| Inspect state | See loaded state and recent status | `systemctl status inventory-receiver.service` |
| Read unit logs | Inspect service messages | `journalctl -u inventory-receiver.service` |

## Verify and run the receiver unit

The receiver is installed at `/opt/inventory/bin/receiver`, reads files from `/var/lib/inventory/incoming`, and runs under a dedicated `inventory` account. The package administrator has already created that account and granted it access to the data directory. A local unit can be written as follows:

```ini
[Unit]
Description=Inventory file receiver
After=network.target

[Service]
Type=exec
User=inventory
Group=inventory
WorkingDirectory=/var/lib/inventory
ExecStart=/opt/inventory/bin/receiver --watch /var/lib/inventory/incoming
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

`After=network.target` provides ordering relative to that target. Ordering alone does not pull another unit into the transaction, and it does not prove that a remote network service is reachable. If a program needs a specific service, express the dependency that matches the actual requirement and build retries into the application for transient remote failures.

After creating the file, check spelling, paths, account ownership, and executable permissions. Then ask systemd to reload its unit definitions and enable and start the service:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now inventory-receiver.service
sudo systemctl status inventory-receiver.service
sudo journalctl -u inventory-receiver.service -b --no-pager
```

The `--now` option combines enablement with a start request. `status` gives a concise view, including whether the unit is loaded, enabled, active, its main process, and a short log tail. `journalctl -u` narrows the log query to the unit. `-b` limits it to the current boot, which is useful when tracing a boot-time failure. A service can report `active (running)` while the application still fails functional checks, so verify its listening socket or test transaction as appropriate.

For a failure, avoid repeatedly restarting before collecting evidence. Read `systemctl status`, then the unit journal. Messages such as “No such file or directory” commonly point to an incorrect executable or working directory. “Permission denied” can indicate file permissions, account access, or a security policy. A nonzero process exit should be traced to the application's own logs and arguments. Run `systemctl cat inventory-receiver.service` to see the unit systemd has assembled, including drop-in overrides. After correcting a unit file, use `daemon-reload` before another start. Editing the unit does not alter an already-running process; use an explicit restart after reviewing the operational impact.

If a service has hit its start limit during repeated failures, `systemctl reset-failed inventory-receiver.service` clears the recorded failed state and start-rate counter. It does not fix the cause. Correct the binary path, configuration, permissions, or dependency first, then reset and start it. Use `systemctl disable` to remove boot enablement. Disabling does not stop a currently running service unless paired with `--now`.

The systemd 257 documentation includes `systemd-analyze verify` for checking unit files before installation. It can flag unknown directives, unresolved required units and missing or nonexecutable commands. Run it on a representative test host with the intended receiver executable and unit dependencies present. Then test the service under its configured account because parsing the file alone cannot prove access to the incoming directory or that the program can consume a sample file. Compare the simulated preflight error with the `ExecStart=` path above.

```oca-lab
{
  "id": "lfcs-025-inventory",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Find a missing ExecStart executable",
  "prompt": "Terminal simulation of a test fixture with a missing executable. No unit is installed or started.",
  "promptText": "[learner@inventory ~]$",
  "hostTitle": "learner@inventory:~",
  "envBadge": "Simulation",
  "welcome": "Terminal simulation of a test fixture with a missing executable. No unit is installed or started.",
  "tasks": [
    {
      "id": "verify-unit",
      "prompt": "Run the preflight unit check on the local copy.",
      "hint": "Use systemd-analyze verify ./inventory-receiver.service.",
      "accept": [
        "^systemd\\-analyze\\s+verify\\s+\\./inventory\\-receiver\\.service$"
      ]
    }
  ],
  "scripts": {
    "systemd-analyze": {
      "stderr": "inventory-receiver.service: Command /opt/inventory/bin/receiver is not executable: No such file or directory"
    }
  }
}
```

## Execution syntax and restart limits

- **Forgetting `daemon-reload`.** The manager may continue using its previously loaded definition. Reload after every unit-file change.
- **Confusing enable with start.** Enablement affects future boot activation. Start requests current activation. Use `enable --now` when both are intended.
- **Putting shell syntax in `ExecStart`.** Redirection and pipes are not automatically evaluated by a shell. Use a direct executable or explicitly call a carefully quoted shell.
- **Using `Type=forking` for a foreground process.** Systemd may wait for a fork or PID file that never appears. Match `Type=` to the program's startup behavior.
- **Adding automatic restarts without checking logs.** Restart loops can obscure the first useful error and trigger rate limits. Inspect the initial failure before retrying.
- **Treating `After=` as a dependency.** Ordering controls sequence only when both units are in the transaction. Add the dependency separately when required.

:::exam-lens Unit loading and application readiness
- Distinguish unit installation, manager reload, immediate start, and boot enablement.
- Select service type based on whether the application stays in the foreground, forks, or reports readiness.
- Use status and unit-filtered journal output to isolate startup errors.
- Recognize that restart policy helps recover from failure but cannot correct a broken executable, permissions, or configuration.
:::

## Evidence from the unit and workload

- A systemd service unit specifies how a process starts and how the manager tracks it.
- `daemon-reload` reads changed definitions; `start` and `enable` have different effects.
- Foreground programs are easier to supervise than self-forking daemons.
- `systemctl status` and `journalctl -u` provide the first troubleshooting evidence.
- Clear the failure cause before resetting a start limit or enabling automatic recovery.
