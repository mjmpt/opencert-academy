---
id: linux-l-1.1
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.1]
lang: en
title: "Basic Linux concepts: kernel, shell, and distributions"
summary: "Explain the kernel, user space, shell, distributions, and open source licensing that underpin every Linux administration task."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://www.comptia.org/en-us/certifications/linux/
    title: "CompTIA Linux+ Certification (CompTIA)"
    checked: 2026-12-09
    expect: ["Linux+", "XK0-006"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new junior administrator joins the operations team and opens a ticket asking why the same application install steps differ between the Ubuntu laptop, the RHEL server, and the minimal container image. The team lead wants a short written explanation that separates the Linux kernel from the operating system image, explains what the shell actually does, and names what changes between distributions. A failed boot on a test machine the same morning also needs context: the kernel loaded, but the user space service that should have mounted the data disk never started, so staff must learn to talk about boot stages precisely instead of saying the system simply failed to boot.

## What you need to know

### Core ideas for this ticket


**The kernel**: The kernel is the core program that manages the CPU, memory, devices, and system calls, and it is the only part that must be Linux for a system to be called Linux. User space programs ask the kernel for services through system calls rather than touching hardware directly. Name the kernel only when discussing scheduling, memory, drivers, or system calls.

**User space**: User space contains the shell, utilities, daemons, and applications that run outside kernel privilege. A command such as ls is a user space program that asks the kernel to read a directory and formats the reply for display. Place ls, sshd, and package managers in user space, not in the kernel.

**The shell**: A shell is an interactive command interpreter, commonly Bash, that reads a line, expands variables and globs, runs a program, and reports its exit status. It also provides pipes, redirection, scripting, and job control without being the operating system itself. Distinguish shell features from kernel features in options that mention prompts or variables.

| Layer | Examples | Typical failure symptom |
|---|---|---|
| Firmware and bootloader | UEFI, GRUB | No boot menu entry or wrong disk selected |
| Kernel | Linux kernel, modules | Panic message or missing device |
| Init system | systemd PID 1 | Services never start |
| User space | shell, daemons, apps | Command missing or service errors |

### How the pieces fit together

**Distribution**: A distribution packages the kernel with a package manager, init system, default tools, and support policy, for example Debian based Ubuntu or RPM based Fedora and RHEL. The kernel concepts stay similar while commands such as apt and dnf, file paths, and service defaults differ. Say apt on Debian family systems and dnf on RHEL family systems.

**Free and open source software**: Open source licences such as the GNU General Public License permit use, study, modification, and redistribution under stated conditions, with source code availability as the defining trait. Proprietary Linux applications can still run on a Linux kernel, so the licence of one program does not define the whole system. Separate the licence of the kernel and tools from any proprietary application.

**Boot stages in plain terms**: Firmware starts the bootloader, the bootloader loads the kernel and an initial ramdisk, the kernel mounts an initial root filesystem, and then the init system starts services from user space. A failure at each stage produces a different symptom and a different recovery path. Localise a boot failure to firmware, bootloader, kernel, init, or service before acting.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

On the test machine you first prove which layers you are actually looking at, using only read only commands that cannot disturb the failed boot investigation.

```bash
uname -a
cat /etc/os-release
ps -p 1 -o comm=
echo "$SHELL"
lsb_release -a 2>/dev/null || cat /etc/os-release
```

The output separates four facts that tickets often blur. uname reports the running kernel release and architecture, while the os-release file describes the installed distribution image, and the two can legitimately differ after a kernel update that has not yet rebooted. The PID 1 process name tells you the init system in charge, which is systemd on almost every modern server, and echoing the SHELL variable shows the login shell preference rather than proof of which shell is running this session. In the ticket you would record the kernel release, the distribution name and version, and the init system, then state that the bootloader stage completed because the kernel started. That precision lets the next engineer skip firmware checks and move directly to the service that failed to mount the data disk. If the machine had stopped before any kernel message appeared, the same commands would be unavailable and the investigation would belong to firmware and bootloader media instead.

## Common pitfalls

- **Calling every program the kernel.** The shell, ls, and systemd services are user space programs; only the kernel manages hardware and system calls directly.
- **Confusing distribution with kernel.** Ubuntu and RHEL differ in tools and paths, but the kernel concepts and most core utilities behave the same way.
- **Assuming the login shell is the running shell.** The SHELL variable records a preference, and a user can run a different shell in the current session.
- **Treating open source as free of conditions.** Licences permit use and modification but also impose redistribution and source conditions.
- **Describing a boot failure vaguely.** Firmware, bootloader, kernel, and service failures need different evidence and different fixes.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For basic linux concepts: kernel, shell, and distributions, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- The kernel: Name the kernel only when discussing scheduling, memory, drivers, or system calls.
- User space: Place ls, sshd, and package managers in user space, not in the kernel.
- The shell: Distinguish shell features from kernel features in options that mention prompts or variables.
- Distribution: Say apt on Debian family systems and dnf on RHEL family systems.
- Free and open source software: Separate the licence of the kernel and tools from any proprietary application.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
