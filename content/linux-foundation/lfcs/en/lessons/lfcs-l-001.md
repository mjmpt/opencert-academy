---
id: lfcs-l-001
exam: lfcs
objective_ids:
- lfcs-operations-deployment-1
lang: en
title: Apply kernel parameters for the right lifetime
summary: Choose runtime, persistent, and boot-time methods for kernel settings, then verify the effective value.
origin: ai-draft
sources:
- url: https://www.man7.org/linux/man-pages/man8/sysctl.8.html
  title: sysctl(8), procps-ng
  checked: '2026-12-13'
  expect:
  - sysctl is used to modify kernel parameters at runtime
  - The parameters available are those listed under /proc/sys/
- url: https://man7.org/linux/man-pages/man5/sysctl.d.5.html
  title: sysctl.d(5), Linux manual pages
  checked: '2026-12-13'
  expect:
  - Configure kernel parameters at boot
  - Files in /etc/ override files with the same name
- url: https://docs.kernel.org/admin-guide/kernel-parameters.html
  title: The kernel’s command-line parameters
  checked: '2026-12-13'
  expect:
  - Set a sysctl parameter, right before loading the init process
- url: https://docs.kernel.org/networking/ip-sysctl.html
  title: "Linux kernel IP sysctl reference"
  checked: '2026-12-23'
  expect:
  - "Forward Packets between interfaces."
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

:::brief Restore forwarding after restart
A hosting provider receives a change ticket after a service migration exposes a need for IPv4 forwarding on a Linux gateway. The on-call administrator enables forwarding for a test, but the value returns to zero after a reboot. The change must survive restart, remain easy to audit, and avoid changing unrelated network settings.
:::

## Kernel settings and their lifetime

### Runtime controls and persistence

Linux exposes many tunable kernel values through the virtual `/proc/sys` tree. The `sysctl` utility reads and writes those controls using dotted names such as `net.ipv4.ip_forward`. These settings affect the running kernel. A successful runtime write does not by itself create a persistent configuration file. That distinction explains why a value changed during incident response may disappear on restart.

Use `sysctl -n name` to read a value without the `name =` label. Use `sysctl name` when the label helps an operator confirm which value was returned. `sysctl -w name=value` applies a runtime change. The utility’s writable values depend on the running kernel and its enabled features. A parameter absent from `/proc/sys` cannot be assumed to exist on every host.

For durable settings on a system using systemd, place local assignments in a `.conf` file under `/etc/sysctl.d/`. The systemd sysctl service reads those files early during boot. The `sysctl.d` format uses dotted or slash-separated keys. Dotted names are familiar from `sysctl` commands and reduce transcription errors when the same key appears in an incident ticket and a configuration file.

### Precedence and activation

Configuration precedence matters when a vendor package or an older local file sets the same key. The directories are considered in priority order, and files are sorted lexicographically. A later filename can override an earlier assignment. A same-named local file in `/etc` overrides the lower priority file with that name. Before changing a value, search the active configuration set and identify the effective assignment. Otherwise, a correct edit may be silently superseded later in the load order.

Editing a file does not change the running kernel. Apply one file with `sysctl -p /etc/sysctl.d/60-gateway.conf`, or use the systemd sysctl service to reload configured values where supported. Confirm the value after applying it, then repeat the check after a controlled reboot if persistence is part of the change acceptance criteria. Do not equate service success with proof that every intended key has the expected value.

### Kernel command line versus sysctl

Boot parameters are supplied to the kernel by the boot loader. They are parsed before the normal init process starts. Some kernel options have no corresponding runtime sysctl interface, and module parameters may need to be supplied before a module is loaded. Kernel documentation also describes a `sysctl.*` kernel command-line form that sets selected sysctl values before loading init. This is a boot-time mechanism, separate from a persistent `sysctl.d` assignment.

Use a kernel command-line parameter when the setting must influence early kernel initialization or when its documentation specifies that interface. Use a sysctl file for a supported `/proc/sys` control that should be applied consistently at boot. The two mechanisms are not interchangeable. An unsupported spelling on the command line can be ignored or passed onward, while a sysctl file can report a missing key during boot processing.

### Safe change planning

Kernel settings can affect every process or network interface in a host. Record the old value, the requested value, the reason, the scope, and the rollback method. Validate syntax on a representative system or maintenance window. For a test, use a runtime write first if the setting can be changed safely while running. If the behavior is wrong, restore the recorded value before making the persistent edit. Some settings are one-way or have substantial side effects, so always consult the parameter’s specific documentation before writing it.

| Method | When it fits | Lifetime and verification |
|---|---|---|
| `sysctl -w` | Temporary test or immediate incident change | Running kernel only; read the key back |
| `/etc/sysctl.d/*.conf` | Supported value that must apply at boot | Persistent configuration; reload and verify, then verify after reboot |
| Boot loader kernel command line | Early boot option or documented kernel parameter | Takes effect on next boot; inspect `/proc/cmdline` and the resulting behavior |

## Apply forwarding to one gateway

The gateway ticket requests IPv4 forwarding and identifies the maintenance window. First, record the current state and locate conflicting assignments:

```text
$ sysctl net.ipv4.ip_forward
net.ipv4.ip_forward = 0
$ grep -R --line-number 'net\.ipv4\.ip_forward' /etc/sysctl.conf /etc/sysctl.d /run/sysctl.d /usr/lib/sysctl.d 2>/dev/null
```

The `grep` output is an investigation aid. It does not prove which assignment wins until filenames and directory precedence are considered. If an earlier local file sets the key, update the existing policy file when that is the team convention. Otherwise, create a clearly named file whose ordering expresses the intended override. For a locally managed gateway policy, the administrator writes:

```text
# /etc/sysctl.d/60-gateway.conf
net.ipv4.ip_forward = 1
```

Before a reboot, apply and inspect the setting:

```text
$ sudo sysctl -p /etc/sysctl.d/60-gateway.conf
net.ipv4.ip_forward = 1
$ sysctl -n net.ipv4.ip_forward
1
```

The command output confirms the current value. It does not prove the host can route traffic. The operator separately checks the gateway’s interface addresses, routes, firewall policy, and a permitted end-to-end test. These are separate controls. Forwarding enabled without an appropriate filtering policy could expose traffic paths the ticket did not authorize.

If the test fails, roll back by restoring the recorded runtime value and correcting or removing the persistent assignment according to change control. If a team temporarily needs a one-off test, a runtime-only change is less durable and easier to forget. A persistent file should not be used just because it is convenient. Its scope and expected lifetime belong in the ticket.

For a boot-only kernel option, inspect the boot loader’s configured command line and use the distribution’s supported boot configuration process. After reboot, inspect `/proc/cmdline` to confirm what was passed. Kernel parameters have documented names and valid values. Do not copy an option from a different kernel version without checking whether the current kernel recognizes it. The kernel documentation notes that command-line parsing ends at `--`; arguments after that delimiter are passed to init rather than treated as kernel options.

The closeout record states the effective value, the source file or boot option that controls it, the verification performed, and any network checks completed. A useful record also names the rollback file or previous value. This makes the next incident response faster because an administrator can distinguish configuration drift from a failed application of the change.

The Linux kernel documents a special side effect of changing `net.ipv4.ip_forward`. The change resets IPv4 configuration parameters to host or router defaults. On the test gateway, capture the relevant IPv4 values and the forwarding and firewall policy before switching the flag. After loading the file, check any settings the gateway relies on, such as reverse path filtering, before testing a permitted transit flow. Rolling back the forwarding flag alone can reset those defaults again. Reapply the recorded local settings in the order validated on the test host. The values in this gateway example and the terminal exercise are simulations.

```oca-lab
{
  "id": "lfcs-001-gateway",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read the live forwarding flag",
  "prompt": "Read-only terminal simulation. The output shows the configuration after loading the local settings.",
  "promptText": "[learner@gateway ~]$",
  "hostTitle": "learner@gateway:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The output shows the configuration after loading the local settings.",
  "tasks": [
    {
      "id": "read-live",
      "prompt": "Print only the running IPv4 forwarding value.",
      "hint": "Use sysctl -n net.ipv4.ip_forward.",
      "accept": [
        "^sysctl\\s+\\-n\\s+net\\.ipv4\\.ip_forward$"
      ]
    }
  ],
  "commands": {
    "sysctl -n net.ipv4.ip_forward": "1"
  }
}
```

## Forwarding policy and change risks

- **Changing a runtime value and assuming it persists.** Put supported long-lived settings in the proper configuration file and verify after restart.
- **Editing a file without applying it.** Reload the setting through the documented tool, then read the live value.
- **Ignoring ordering.** Search for duplicate assignments and understand directory and filename precedence before adding another file.
- **Treating a sysctl as a boot parameter.** Check the specific kernel documentation and use the interface documented for that control.
- **Enabling forwarding without checking packet policy.** Confirm the routing and firewall change together under the approved scope.
- **Assuming a successful write proves service health.** Validate the intended behavior separately from the kernel value.

:::exam-lens Runtime, persistent or boot-time
- Distinguish immediate runtime writes from persistent settings loaded during boot.
- Select a kernel command-line option when early initialization requires it.
- Read and set a kernel parameter with `sysctl` and verify the resulting value.
- Recognize that configuration precedence can make one assignment override another.
:::

## Evidence for the gateway change

- `sysctl` exposes supported runtime controls under `/proc/sys`.
- A runtime write does not automatically create persistent configuration.
- Local persistent settings commonly belong in `/etc/sysctl.d/*.conf` on systemd systems.
- File order and directory precedence can determine the effective value.
- Kernel command-line parameters serve boot-time needs and have their own parsing rules.
- Verify both the parameter value and the operational behavior requested by the change.
