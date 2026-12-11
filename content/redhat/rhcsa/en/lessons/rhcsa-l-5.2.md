---
id: rhcsa-l-5.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-5.2]
lang: en
title: "Service enablement and the default boot target"
summary: "Start and stop services, configure services to start automatically at boot, and set the system boot target."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A patched service runs perfectly until the next reboot, when it is absent. The change ticket said restart the service, and everyone assumed boot behaviour followed. The administrator must now distinguish runtime state from boot persistence for a fleet of services, enable the right ones, disable the obsolete, and confirm the default target brings the system to full multi-user operation. Half of service administration is this distinction.

## What you need to know

### Runtime state and boot state are independent

A unit has a runtime state, active or inactive or failed, and a boot state, enabled, disabled, masked, or static. systemctl start and stop affect now. systemctl enable and disable affect boot through symlinks in .wants directories. A service started manually but left disabled vanishes at reboot, the scenario fault. A disabled service started by dependency still runs sometimes, confusing audits. Exam tasks grade both states, typically by rebooting and checking status. The enable verb answers the persistence question, and verification uses is-enabled output read literally rather than assumed from running state.

State both quadrants in every service answer. Running now and starting at boot are different claims.

### Dependencies order the boot transaction

Units declare Requires, Wants, After, and Before relationships that systemd resolves into a boot transaction. Wants pulls units in without failing the boot if they fail. Requires pulls them in and propagates failure. After orders execution without pulling anything in. Target units such as multi-user pull the wanted-by set. Enabling a service usually means adding its WantedBy target symlink, which is what enable creates. Masking overrides everything with a null symlink for emergency disablement. Understanding wants versus requires prevents both surprise absences and surprise dependencies at boot.

After orders, Wants pulls softly, Requires pulls hard. Choose pull strength deliberately.

### The default target decides the landing state

systemctl set-default writes the default.target symlink, commonly to multi-user.target on servers or graphical.target on workstations. get-default reads it back. Booting without an explicit target lands there. Exam recovery tasks fail students who repair services correctly but leave the default at rescue, because the graded reboot lands in the wrong place. Setting the default to multi-user after rescue work and verifying with get-default closes the loop. The target choice interacts with enablement: services wanted by graphical may not start under multi-user default and vice versa.

Prove the landing target with get-default and a reboot. Defaults are graded state.

### Status output integrates all service answers

systemctl status combines loaded file location, active state with description, documentation links, main PID, memory and CPU accounting, and recent journal excerpts. That density makes status the single best triage view, provided the reader parses each field rather than skimming for green. Failed state with exit code details points to the journal lines below. FragmentPath distinguishes vendor units from local overrides in /etc/systemd/system. Exam evidence gathers naturally from status output pasted into tickets, because graders and reviewers read the same fields.

Parse status field by field. Green text without load and enablement details is not a diagnosis.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the service that vanished at reboot and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Make patched services survive reboot and land the system at multi-user.

1. Audit runtime and boot state for the patched service set with is-active and is-enabled.
2. Enable the services that must persist and disable the obsolete test service.
3. Confirm mask state is absent for services meant to run.
4. Set the default target to multi-user and verify with get-default.
5. Reboot and prove every service is active with correct enablement afterwards.

```bash
systemctl status httpd --no-pager | head -15
systemctl is-enabled httpd
systemctl enable httpd
systemctl disable oldtest.service
systemctl set-default multi-user.target
systemctl get-default
systemctl reboot
```

The audit separates runtime from boot state before changes. Enable creates the boot symlink without implying anything about now, disable does the reverse, and get-default proves the landing target before the reboot that verifies the whole arrangement. Status after reboot is the graded evidence.

| Verb | Affects | Verify with |
|---|---|---|
| start / stop | Runtime state now | is-active |
| enable / disable | Boot persistence | is-enabled |
| mask / unmask | Hard block or release | is-enabled reports masked |
| set-default | Next boot landing target | get-default |

## Common pitfalls

- **Assuming running means enabled.** Reboots expose the gap. Check is-enabled explicitly.
- **Enabling without starting.** Boot persistence set, service still down now. Do both when both are needed.
- **Masking by accident during cleanup.** Masked units refuse starts mysteriously. Check load state in status.
- **Forgetting the default target.** Reboots land in rescue despite perfect services. Verify get-default.
- **Skipping the proof reboot.** Persistence claims without reboot evidence are guesses. Reboot and recheck.

## Exam focus

- Enable and disable services for boot persistence correctly.
- Read runtime, load, and enablement state from status output.
- Set and verify the default boot target.
- Prove service arrangements with a reboot.

## Summary

- The service that vanished at reboot comes first: read the current state before changing anything.
- **Runtime state and boot state are independent**: A unit has a runtime state, active or inactive or failed, and a boot state, enabled, disabled, masked, or static.
- **Dependencies order the boot transaction**: Units declare Requires, Wants, After, and Before relationships that systemd resolves into a boot transaction.
- **The default target decides the landing state**: systemctl set-default writes the default.
- **Status output integrates all service answers**: systemctl status combines loaded file location, active state with description, documentation links, main PID, memory and CPU accounting, and recent journal excerpts.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
