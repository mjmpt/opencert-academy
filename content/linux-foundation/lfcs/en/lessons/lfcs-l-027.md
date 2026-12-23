---
id: lfcs-l-027
exam: lfcs
objective_ids:
- lfcs-essential-commands-4
lang: en
title: Trace application constraints from process limits to service policy
summary: Diagnose why a service cannot open files or spawn workers by separating process resource limits, login
  policy, and service manager configuration.
origin: ai-draft
sources:
- url: https://www.man7.org/linux/man-pages/man1/prlimit.1.html
  title: prlimit(1) Linux manual page
  checked: '2026-12-13'
  expect:
  - "get and set process resource limits"
  - "the soft limit must be lower or equal to the high limit"
- url: https://man7.org/linux/man-pages/man5/limits.conf.5.html
  title: limits.conf(5) Linux manual page
  checked: '2026-12-13'
  expect:
  - "The pam_limits.so module applies ulimit limits"
  - "all limit settings are set per login"
- url: https://man7.org/linux/man-pages/man1/prlimit.1.html#OPTIONS
  title: "util-linux prlimit report columns"
  checked: '2026-12-23'
  expect:
  - "output columns"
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

:::brief Worker processes run out of file descriptors
A regional payroll service begins rejecting requests after a deployment increases its worker count. Logs show “too many open files,” while the service still has memory and CPU available. The on-call administrator must establish which limit the process inherited, determine where that value came from, and apply a durable correction without raising limits for unrelated users.
:::

## Per-process limits and service policy

### Limits are properties of a running process

Linux resource limits are maintained by the kernel for each process. They cover resources such as open file descriptors, process count, CPU time, address space, and stack size. A command that prints a shell's limits describes that shell and its future children. It does not automatically describe a daemon started earlier by systemd, a container runtime, or another supervisor. Diagnose the actual service process before changing policy.

Each resource generally has a soft limit and a hard limit. The soft value is the current operating threshold applications encounter. The hard value is a ceiling that an unprivileged process cannot raise beyond. A process can lower its soft limit, and it may raise it up to the hard ceiling. A privileged administrator can set both when launching a process, subject to kernel and service-manager rules. A displayed value of `unlimited` means no finite limit is imposed by that particular resource limit. It does not mean the host has infinite memory, descriptors, or process slots.

Resource limits are different from overall system capacity. Raising `nofile` may allow one process to hold more descriptors, but the host still has a finite system-wide file table and memory. Raising `nproc` does not create CPU capacity. A limit is one constraint among application configuration, kernel policy, cgroup controls, and physical resources. Confirm the observed failure matches the limit before changing it.

### Identify the policy source

Interactive login sessions commonly receive limits through PAM's `pam_limits` module. Its configuration uses four fields: domain, type, item, and value. A domain can identify a user or group. The type can set a soft value, a hard value, or both. The item names the resource, such as `nofile` or `nproc`. The value expresses the configured threshold. The module reads `/etc/security/limits.conf` and configuration files in `/etc/security/limits.d` when the PAM stack invokes it.

These settings apply per login session. Editing a PAM limit does not retroactively alter already-running processes. A service launched directly by systemd may not pass through the same login path as an SSH session. Systemd unit properties can set service resource controls, and cgroups can impose additional limits. Therefore inspect the process's actual limits and its launch mechanism. Do not assume a `limits.conf` edit governs every daemon.

`ulimit` is a shell built-in on many shells. It reports or changes limits for that shell process, and child commands inherit applicable limits. It is useful for a controlled test, but it does not modify a different service's process. `prlimit` can inspect a process by PID and can launch a command with selected limits. Use it to compare the live service with a test process, while taking care that changing a running production process is an operational change.

### Translate symptoms into a resource check

“Too many open files” can indicate a process reached its `nofile` soft limit. It can also result from a descriptor leak, an unexpected traffic pattern, or a stale socket. Check the process limit and descriptor count together. A low current limit with usage near that value supports a limit diagnosis. A high limit with usage far below it points toward another cause or a different process than the one being measured.

A worker creation failure may involve `nproc`, memory allocation, a cgroup process limit, or application-level worker settings. CPU throttling is not measured by `nproc`. A process can also fail to create workers because the application has exhausted memory even when process limits appear generous. Correlate timestamps, service logs, process state, and kernel messages instead of treating a limit increase as the first response.

## Compare the running PID and launch configuration

A service administrator receives a ticket naming PID 2480 and the message “too many open files.” First inspect the process's current limits. `prlimit` takes a PID and can show all resources or a selected one.

```sh
sudo prlimit --pid 2480
sudo prlimit --pid 2480 --nofile
```

Compare the soft and hard `nofile` values with the number of descriptors currently open. On Linux, process descriptors can be counted in `/proc/<pid>/fd`; this is an observation, not a policy setting. Record the PID, service unit, limit values, and timestamp. Confirm that PID 2480 is the failing service and has not been replaced by a restart.

Next inspect the launch context. If systemd owns the service, identify the unit and examine its effective properties and drop-in files using the host's supported systemd tools. If a scheduled job or container starts it, inspect that launcher and its resource controls. For an interactive user session, review PAM configuration, including both the main limits file and applicable drop-ins. Determine whether the login stack actually includes `pam_limits`.

A narrowly scoped PAM rule might look like this:

```text
payroll soft nofile 4096
payroll hard nofile 8192
```

The username and values are examples, not universal recommendations. The soft threshold is the normal operating value. The hard value is the maximum that the user process may request without additional privilege. Validate the resource need with the application owner and host capacity data. A large descriptor allowance can hide a leak and increase pressure on shared kernel resources.

After changing a login limit, establish a new login session and inspect that session's values. Existing sessions retain their inherited limits. For a systemd-managed service, use the systemd unit's documented resource-limit setting instead of expecting a PAM login rule to propagate. Apply the unit change through the team's change procedure, reload manager configuration when required, restart during the approved window, then inspect the new main PID. Compare its live values with the intended policy.

For a temporary, isolated reproduction, launch a test command with a controlled limit:

```sh
prlimit --nofile=1024:2048 -- ./worker --check-config
```

This constrains the test command and its descendants. It is not a permanent service configuration. The command syntax separates the selected resource limit from the command to run. Confirm the test process reports the expected values before using it to reproduce a failure. Never use a diagnostic launch against production if the command could perform writes or contact live dependencies.

Keep an evidence record with the observed process limit, the policy layer that supplied it, the exact change, and the post-change verification. If the limit is already high, return to application behavior and inspect descriptor ownership, worker growth, memory, and cgroup status. A useful incident note explains why the change addresses the measured constraint and how the team will detect recurrence.

| Control | Scope | Typical use | Important boundary |
|---|---|---|---|
| `ulimit` | Current shell and children | Inspect or constrain a test shell | Does not alter an unrelated daemon |
| `prlimit` | Selected process or launched command | Inspect live limits or reproduce with a limit | A live adjustment is a process change, not durable policy |
| PAM limits | New sessions using the configured PAM stack | Set login-session defaults for users or groups | Existing sessions keep inherited values |
| Service manager limit | A managed service unit | Set service-specific launch constraints | Does not describe every process on the host |

The util-linux `prlimit` reference allows an output column list. Record the resource, soft limit, hard limit and unit for the specific process with the current time. Use the same command against the new PID after a controlled restart because the original PID may exit or be reused. Compare those values with the manager's configured limits and the application's observed number of open descriptors.

```console
$ sudo prlimit --pid 2480 --nofile --output RESOURCE,SOFT,HARD,UNITS
```

## Wrong limit layer and ineffective changes

- **Checking the administrator shell instead of the daemon.** Query the service PID. Shell defaults can differ from a systemd unit.
- **Editing PAM policy for a systemd service.** Confirm the launch path first. Configure the service manager when it controls the daemon.
- **Raising a hard ceiling without a measured need.** Compare actual use, error logs, and host capacity. Set a service-specific value supported by evidence.
- **Expecting a live process to inherit a new file value.** Start a new session or restart the managed service through the approved change path.
- **Treating `unlimited` as unlimited host capacity.** Other kernel, cgroup, application, and hardware constraints remain.
- **Using `nproc` to solve CPU saturation.** It limits process count, not CPU scheduling capacity. Check the symptom's actual resource dimension.

:::exam-lens Soft, hard and inherited limits
- Distinguish soft resource limits from hard ceilings.
- Identify whether limits apply to a login session, a shell child, or a managed service.
- Use process-level evidence to test whether a resource limit explains an application failure.
- Choose a scoped and persistent configuration layer for the process launcher.
:::

## Record the limit of the replacement process

- Resource limits belong to processes and are inherited at launch.
- Soft values govern normal use, while hard values cap what an unprivileged process can request.
- PAM limits affect sessions that use `pam_limits`; existing sessions do not change automatically.
- Inspect the real service process and its supervisor before editing policy.
- Verify the new process after a controlled restart and retain the evidence.
