---
id: lfcs-l-002
exam: lfcs
objective_ids:
- lfcs-operations-deployment-2
lang: en
title: Diagnose processes and manage systemd services
summary: Trace a service from unit state to its process, logs, resource use, and controlled recovery.
origin: ai-draft
sources:
- url: https://freedesktop.org/software/systemd/man/latest/systemd.service.html
  title: systemd.service
  checked: '2026-12-13'
  expect:
  - Commands that are executed when this service is started
  - the process started via this command line will be considered the main process
- url: https://man7.org/linux/man-pages/man1/systemctl.1.html
  title: systemctl(1), Linux manual pages
  checked: '2026-12-13'
  expect:
  - Control the systemd system and service manager
  - may be used to introspect and control the state
- url: https://man7.org/linux/man-pages/man1/ps.1.html
  title: ps(1), procps-ng
  checked: '2026-12-13'
  expect:
  - report a snapshot of the current processes
- url: https://www.freedesktop.org/software/systemd/man/257/systemctl.html
  title: "systemctl manual, systemd 257"
  checked: '2026-12-23'
  expect:
  - "start rate limit counter"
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

:::brief A failed payroll service and a surviving helper
A regional payroll application stops accepting connections shortly after a planned configuration update. The service unit reports a failure, while a helper process remains visible and consumes CPU. The administrator must determine whether the unit failed to start, whether its main process exited, and whether a safe restart will preserve useful diagnostic evidence.
:::

## Unit state and process evidence

### A service is more than a process

A service manager tracks units and their desired state. A process is a running execution instance with a PID, parent relationship, credentials, open files, and resource use. A service unit can manage one process or a group of related processes. Therefore, a process existing in `ps` output does not prove that the service is healthy, and a failed service state does not guarantee that every descendant has already disappeared.

`systemctl status` gives a concise view of a unit’s state, recent log messages, and often its main PID. `systemctl show` can expose machine-readable properties such as `ActiveState`, `SubState`, `MainPID`, and `Result`. Use `systemctl cat` to inspect the unit and its drop-ins. These commands answer different questions: status summarizes, show exposes properties, and cat reveals configuration sources.

### Process inspection and signals

Use `ps` to capture a process snapshot. For a service investigation, include PID, PPID, user, state, elapsed time, CPU, memory, and command. `pgrep -a` can narrow a search by process name, while `pstree -ap` can reveal parent-child relationships if installed. Process names can be ambiguous, so compare executable path, unit cgroup, user, and command arguments before signaling a PID.

Signals request process behavior. `SIGTERM` asks a process to terminate and gives it an opportunity to clean up. `SIGKILL` cannot be caught or ignored and stops a process immediately. Prefer the service manager’s stop or restart operation because it knows the unit’s process group and configured lifecycle. A direct `kill` is appropriate when the owner and target are established and the manager cannot safely handle the situation. Avoid using `kill -9` as a first response. It can leave incomplete writes or external work in an uncertain state.

### Unit state and service types

The systemd service `Type=` setting tells the manager when startup has reached its defined milestone. For `Type=exec`, startup is considered successful after the service binary has been executed. For `Type=notify`, the program signals readiness. For `Type=forking`, the initial process forks and exits, and a PID file can help identify the continuing main process. A service with the wrong type can appear ready too early or fail to track its process reliably.

`ActiveState=active` means the unit is active according to its model. It does not establish application-level health. A daemon can be active while listening on the wrong address or returning errors. Conversely, a oneshot unit may complete its task and become inactive by design. Check the unit type and expected behavior before interpreting a state as an outage.

| Observation | What it tells you | Next useful check |
|---|---|---|
| Unit is failed | The manager recorded a failure condition | `systemctl status`, journal, `Result` and exit status |
| Main PID is zero | No tracked main process is currently running | Unit type, recent logs, restart policy and process list |
| Process remains after stop | A child or unrelated process may remain | Inspect cgroup, PPID, command and unit configuration |
| Unit is active but clients fail | The manager sees the service as active | Listener, application log, dependency and health endpoint |

### Logs and recovery controls

`journalctl -u name.service` filters journal entries for a unit. Add `-b` for the current boot or `--since` for a time boundary. Correlate timestamps with the change record and the service’s restart events. `systemctl reset-failed` clears the failed counter and state marker; it does not repair the cause. Restarting a service also does not correct a bad configuration unless the configuration is fixed first.

Before a restart, preserve a useful status snapshot and relevant journal interval. Confirm whether the service is stateful and whether a restart interrupts active work. Inspect `Restart=`, start limits, dependencies, and recent configuration edits. If the binary exits immediately, repeated restarts can create noise and obscure the first useful error. Resolve the cause, then restart once and verify both manager state and application behavior.

## Follow the payroll failure through the journal

The payroll ticket names `payroll-api.service` and reports failure at 14:05 UTC. The administrator first captures unit state and recent messages:

```text
$ systemctl status payroll-api.service
$ systemctl show payroll-api.service -p ActiveState -p SubState -p MainPID -p Result
$ journalctl -u payroll-api.service --since '2026-12-13 13:55:00 UTC' --no-pager
```

The status output shows a failed start and an exit status. The journal includes the application’s configuration parse error at the first restart. The operator reads the effective unit and drop-ins before changing anything:

```text
$ systemctl cat payroll-api.service
$ systemctl show payroll-api.service -p Type -p Restart -p FragmentPath
```

The process list is then checked for a surviving helper. A portable focused command is:

```text
$ ps -eo pid,ppid,user,stat,etime,%cpu,%mem,args --sort=-%cpu | head
```

Suppose PID 2480 is a helper launched by the service, but its parent has exited. The administrator does not immediately kill every process with a similar name. They compare PID, PPID, full command, user, and service cgroup. If the helper belongs to the unit and is hung, first use the manager’s stop operation and observe whether it exits:

```text
$ sudo systemctl stop payroll-api.service
$ systemctl status payroll-api.service
```

If the process remains, confirm the PID still refers to the same executable before sending a termination signal. PIDs can be reused. A graceful termination is preferable when application cleanup matters. Escalate only after the configured stop timeout and operational policy permit it. Document the reason before any forced termination.

The configuration error is corrected and validated using the application’s own safe validation command. Then the administrator starts the service and checks its state, logs, and listener or health endpoint. `systemctl start` returning successfully demonstrates that the manager accepted the start operation. It does not prove that payroll requests now succeed. A small synthetic request or the application’s documented health check supplies that evidence.

The final ticket records the first failure message, the configuration correction, the process cleanup, the restart time, and the health check result. This order matters. If an operator restarts first and gathers evidence later, transient logs may rotate or the failure condition may disappear. A concise evidence record helps distinguish a successful recovery from a temporary green state followed by another crash.

The systemd 257 manual distinguishes the configured unit files from the unit configuration loaded in the manager. After a unit definition or drop-in changes, `systemctl daemon-reload` reloads the definitions and rebuilds dependencies. A change to the application's own configuration follows the application reload or restart procedure. In the payroll ticket, compare `systemctl cat` with `systemctl show` before assuming the manager has read the on-disk files. If start throttling blocks a restart, use `systemctl reset-failed` only after preserving the original failure and correcting the cause. That command resets the per-unit start rate and service restart counters.

```oca-lab
{
  "id": "lfcs-002-payroll",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Inspect a stopped systemd service",
  "prompt": "Read-only terminal simulation. A failed payroll start left a nonzero result and no tracked main PID.",
  "promptText": "[learner@payroll ~]$",
  "hostTitle": "learner@payroll:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. A failed payroll start left a nonzero result and no tracked main PID.",
  "tasks": [
    {
      "id": "show",
      "prompt": "Display the service properties ActiveState, SubState, MainPID and Result.",
      "hint": "Use systemctl show with -p before each property, in the order listed.",
      "accept": [
        "^systemctl\\s+show\\s+payroll\\-api\\.service\\s+\\-p\\s+ActiveState\\s+\\-p\\s+SubState\\s+\\-p\\s+MainPID\\s+\\-p\\s+Result$"
      ]
    },
    {
      "id": "journal",
      "prompt": "Read messages for payroll-api.service from the current boot without a pager.",
      "hint": "Use journalctl -u payroll-api.service -b --no-pager.",
      "accept": [
        "^journalctl\\s+\\-u\\s+payroll\\-api\\.service\\s+\\-b\\s+\\-\\-no\\-pager$"
      ]
    }
  ],
  "commands": {
    "systemctl show payroll-api.service -p ActiveState -p SubState -p MainPID -p Result": "MainPID=0\nResult=exit-code\nActiveState=failed\nSubState=failed",
    "journalctl -u payroll-api.service -b --no-pager": "Dec 23 14:05:07 payroll payroll-api[2481]: config: missing backend_url\nDec 23 14:05:07 payroll systemd[1]: payroll-api.service: Failed with result 'exit-code'."
  }
}
```

## Service signals and escalation

- **Treating a process name as identity.** Confirm PID, executable, user, parent, and unit ownership before acting.
- **Using `SIGKILL` first.** Try the manager’s stop path or graceful termination so the application can clean up.
- **Assuming active means healthy.** Verify the listener or application response expected by the service owner.
- **Clearing failed state as a repair.** `reset-failed` only clears manager bookkeeping; diagnose the original failure.
- **Ignoring `Type=`.** Read the unit type before deciding whether a short-lived or forked process is abnormal.
- **Restarting before saving evidence.** Capture status and the relevant journal window before changing the service state.

:::exam-lens Process control and readiness
- Inspect a service’s active state, main PID, result, unit definition, and logs.
- Relate process hierarchy and resource usage to a failed or degraded service.
- Choose a manager operation or signal appropriate to the target and recovery stage.
- Distinguish process existence from service readiness and application health.
:::

## Prove the payroll service has recovered

- A systemd unit tracks lifecycle state; `ps` inspects process snapshots.
- Unit state, main PID, process tree, and logs should be read together.
- `Type=` controls the manager’s view of startup completion.
- Prefer service-manager actions for services it owns, and reserve forced signals for justified cases.
- Save diagnostic evidence before restarting or clearing failure state.
- Confirm recovery with an application-level check after the manager reports success.
