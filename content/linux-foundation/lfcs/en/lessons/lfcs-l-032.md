---
id: lfcs-l-032
exam: lfcs
objective_ids:
- lfcs-users-and-groups-3
lang: en
title: Applying resource limits to sessions and services
summary: Select PAM limits, shell limits, or systemd controls according to the process scope and verify the effective
  setting.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man5/limits.conf.5.html
  title: limits.conf(5), Linux-PAM
  checked: '2026-12-13'
  expect:
  - "all limit settings are set per login"
  - "hard limit or soft limit of a resource is set to a valid value"
- url: https://man7.org/linux/man-pages/man8/pam_limits.8.html
  title: pam_limits(8), Linux-PAM
  checked: '2026-12-13'
  expect:
  - The pam_limits PAM module sets limits on the system resources
  - Only the session module type is provided
- url: https://www.freedesktop.org/software/systemd/man/latest/systemd.resource-control.html
  title: systemd.resource-control
  checked: '2026-12-13'
  expect:
  - MemoryHigh= as the main control mechanism
  - MemoryMax= as the last line of defense
- url: https://www.freedesktop.org/software/systemd/man/257/systemd.exec.html
  title: "systemd execution process limits, version 257"
  checked: '2026-12-23'
  expect:
  - "colon-separated pair"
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

:::brief Set different limits for shells and build workers
A build account launches many compiler workers during a nightly job, and an interactive user occasionally opens too many files. The service owner asks for a reliable ceiling without changing unrelated users or mistaking a shell-session limit for a service-wide memory control. The administrator must choose the policy layer, apply it through the system's supported mechanism, and test a newly created process.
:::

## PAM session limits and systemd service controls

### What a resource limit controls

Linux exposes process resource limits through the `getrlimit` and `setrlimit` interfaces. A process has soft and hard values for applicable limits. The soft value is the current enforceable limit; an unprivileged process can generally raise it only as far as its hard value. The hard value is the ceiling that an unprivileged process cannot raise. A child process inherits resource limits across process creation, so a limit set before launching a program can constrain that program and its descendants. Existing processes do not retroactively receive a new limit because an administrator edited a configuration file.

`nofile` controls the number of open file descriptors available to a process. `nproc` on Linux is a per-real-user process limit, not a general CPU quota. `core` controls core dump size. `fsize` limits the size of files a process may create. `cpu` expresses a maximum CPU time in minutes, rather than a percentage of processor capacity. A limit does not always solve the operational problem that inspired it: for example, `nofile` does not limit the number of network connections if each connection uses no file descriptor, and `nproc` does not reserve CPU time.

### PAM session limits

The Linux-PAM `pam_limits` module reads `/etc/security/limits.conf` by default and may also read configuration fragments from `/etc/security/limits.d/`. It applies limits during a PAM session only when the relevant service's PAM session stack invokes the module. A line in `limits.conf` is not sufficient evidence that SSH, a desktop login, or a batch service actually uses it. Confirm the PAM stack for the entry point you are changing.

A rule has four fields: a user or group selector, a limit type, a resource item, and a value. The selector can identify one user, a group using `@group`, or a wildcard. The type is usually `soft`, `hard`, or `-` for both. The item names the resource, such as `nofile` or `nproc`. Fragment names are read in lexical order, so inspect existing fragments and their order before adding a rule that could overlap another selector.

PAM limits are associated with login sessions. They do not form a universal cgroup for every process owned by a user, and they may not be applied to a system service started by PID 1. They also do not rewrite limits of existing sessions. A user who has an old shell open after a configuration change needs a new session to receive the new values. Use `ulimit -a` or `prlimit --pid PID` to inspect process limits, and check the target service's PAM path when the observed result differs from the intended rule.

### Shell builtins and systemd service controls

Bash's `ulimit` builtin displays or changes limits in the current shell. It is useful for a one-off command or for testing inheritance: set a value in a shell, launch a child, and inspect that child's limits. A value set interactively is not durable across future logins. A startup file can set selected limits for that shell, but this is not the best policy for all services or users. The `ulimit -H` and `ulimit -S` forms select hard and soft values, while `ulimit -a` reports current limits.

Systemd service resource control is a separate mechanism. Unit settings such as `TasksMax=`, `CPUQuota=`, and `MemoryMax=` configure cgroup controls for a service and its processes. These controls can target a service boundary, which is often the correct way to constrain a daemon independent of human login sessions. `MemoryHigh=` applies memory pressure and throttling as the primary control; `MemoryMax=` is an absolute cap and can result in an out-of-memory kill inside the unit when usage cannot be contained. A unit is also subject to limits inherited from parent slices, so an effective value may be stricter than its local setting.

| Requirement | Appropriate mechanism | Scope to verify |
|---|---|---|
| Limit open files for new PAM logins by group | `pam_limits` rule such as `@build soft nofile 4096` | PAM session stack, new login, soft and hard values |
| Test a limit for one command | Shell `ulimit` before launching it | Current shell and child process |
| Constrain a daemon's memory use | systemd `MemoryHigh=` and possibly `MemoryMax=` | Unit and parent slice cgroup settings |
| Cap tasks created by a service | systemd `TasksMax=` | Unit process tree, with inherited controls |
| Limit a user's CPU share or quota | systemd CPU controls or scheduler policy | Service/cgroup workload, not `ulimit -u` |

## Compare interactive and managed processes

The build account needs a soft open-file limit for new PAM sessions. First inspect active policy and verify PAM integration for the login service. Then add a dedicated fragment, for example `/etc/security/limits.d/60-build.conf`:

```text
@build soft nofile 4096
@build hard nofile 8192
```

This example sets distinct soft and hard ceilings for members of the `build` group. The chosen values are local policy, not universal defaults. The hard value should be high enough to permit the intended soft value, but not so high that it defeats the capacity plan. Confirm the account belongs to the group with `id buildbot`, and inspect the existing files for later matching rules. Check that the relevant PAM configuration includes `session required pam_limits.so`; do not blindly add duplicate PAM lines across services.

A current shell remains unchanged. Open a new login session as `buildbot` and verify:

```bash
ulimit -Sn
ulimit -Hn
ulimit -a
```

The first command prints the soft open-file limit, and the second prints the hard value. If they do not match expectations, check the actual login service, PAM session stack, group membership at session creation, matching rules, and whether a later fragment changes the effective value. A command launched with `su`, SSH, a desktop manager, or a scheduler can traverse different PAM paths. Do not conclude that the rule failed until testing the same entry path that production uses.

For a systemd managed worker, define service-level policy instead of relying on the operator's login environment. A drop-in might contain:

```ini
[Service]
TasksMax=256
MemoryHigh=2G
MemoryMax=2500M
```

After saving the drop-in, run `systemctl daemon-reload`, restart the service when approved, then inspect the unit properties with `systemctl show compiler.service --property=TasksMax --property=MemoryHigh --property=MemoryMax`. `systemd-cgtop` can show resource use by control group. Check the parent slice and host memory before choosing values. At the high boundary, reclaim can slow the process; at the maximum, the unit can experience an OOM kill. Monitor service health after deployment.

Test a new rule with a disposable account or service, inspect its effective value, and exercise a harmless workload near the boundary. Record expected behavior and a rollback step.

The systemd 257 execution manual documents the soft and hard pair form for `LimitNOFILE=`. A service may use `LimitNOFILE=4096:8192` when its requirements and application support justify those values. This sets process limits for the service on its next start. It does not impose a shared total of open descriptors across all processes. Read the actual worker's limits after the managed restart and verify the service's representative workload.

## Limits applied at the wrong launch boundary

- **Editing limits.conf and checking an old shell.** Existing processes keep the limits they inherited. Test with a new session or newly launched service process.
- **Assuming PAM limits affect every entry point.** The relevant PAM session stack must call `pam_limits`; inspect the configuration used by the actual login method.
- **Setting only a soft value without considering the hard value.** The soft value cannot be raised by an unprivileged process above its hard ceiling. Configure both deliberately when required.
- **Using `nproc` as a CPU percentage control.** It limits process count per real user on Linux. Use a scheduler or cgroup CPU control for CPU allocation.
- **Using a user profile to constrain a system service.** Services are launched by the service manager. Put service-wide controls in the unit or an appropriate slice.
- **Treating a memory cap as a graceful throttle.** `MemoryMax` is an absolute safeguard and may trigger an OOM kill. Use `MemoryHigh` as the main pressure control where suitable and observe the workload.

:::exam-lens Resource limits and cgroup controls
- Read the selector, soft or hard type, resource item, and value in a limits rule.
- Explain why PAM configuration and a fresh session are required for session limits to take effect.
- Distinguish process limits such as `nofile` and `nproc` from cgroup controls for service CPU, memory, or tasks.
- Verify effective values on the process or unit that actually runs the workload.
:::

## Verify the launched process values

- Process limits are inherited when a child is created and do not change retroactively for existing processes.
- `pam_limits` applies resource limits during configured PAM sessions, using limits.conf and fragments.
- Bash `ulimit` is useful for the current shell and its children, while PAM policy covers eligible new sessions.
- Systemd cgroup controls are usually the right boundary for daemon task, CPU, and memory policy.
- Check the effective configuration, launch path, parent controls, and workload behavior after every change.
