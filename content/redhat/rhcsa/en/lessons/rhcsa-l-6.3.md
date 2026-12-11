---
id: rhcsa-l-6.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-6.3]
lang: en
title: "Network services starting automatically at boot"
summary: "Configure network services and connections to start automatically at boot with NetworkManager and systemd ordering."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip manual page (man7.org)"
    checked: 2026-12-11
    expect: ["address", "show"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server configures perfectly in a maintenance window and returns next boot with no network. The connection profile existed but autoconnect was off, and a secondary management connection took the cable instead. Boot-time networking involves connection autoconnect flags, NetworkManager enablement, device binding, and target ordering. Runtime success without boot configuration is the recurring exam trap this lesson eliminates.

## What you need to know

### Autoconnect decides which profiles activate at boot

Each NetworkManager connection has an autoconnect flag. nmcli connection show displays it per profile. At boot, NetworkManager activates autoconnect profiles for available devices. Profiles with autoconnect off stay dormant until manually raised, however perfect their addressing. Priority values order competing profiles for the same device. The scenario connection worked when raised manually yet never at boot because autoconnect was disabled during a hasty rebuild. Verification reads the flag from the profile rather than inferring it from current connectivity.

Autoconnect off means boot silence regardless of profile quality. Read the flag.

### NetworkManager itself must be enabled

The NetworkManager service unit carries its own enablement quadrant from the services lesson. A disabled NetworkManager leaves profiles inert. Modern RHEL boots network-online.target after dispatcher completion, which services requiring network order themselves against with After=network-online.target and Wants=network-online.target. Services that start before interfaces configure race DHCP and fail spottily. Exam tasks check NetworkManager enablement, connection autoconnect, and ordering units together, because boot networking is a chain rather than a single switch.

Enable the manager, autoconnect the profiles, order the dependents. All three links matter.

### Device binding chooses the intended profile

When several profiles match one device, priority and interface-name matching decide the winner. A stale experimental profile with higher priority can hijack the production cable at boot while looking correct in daytime manual tests. nmcli device status shows state per device and its active connection. Removing or deprioritising stale profiles prevents boot identity theft. The scenario cable carried the management profile at boot exactly this way. Listing connections with their UUIDs, priorities, and interface bindings is the audit that finds hijackers before the reboot does.

Ambiguous bindings resolve by priority at boot. Audit competing profiles before rebooting.

### Verification reboots or simulates the boot path

Proof takes one of two forms: systemctl reboot followed by device and address checks, or nmcli connection down and up cycles demonstrating autoconnect behaviour short of full reboot. Graded exam states usually inspect profile flags directly plus runtime state. The administrator verifies NetworkManager enabled, intended profile autoconnect yes, address present, default route present, and no competing profile unexpected. Boot networking taught as configuration plus proof replaces the rebuild-and-pray cycle that produces the scenario outage every maintenance window.

Prove boot behaviour by reboot or controlled reactivation. Flags plus runtime together are evidence.

Verification means proving the system state, not remembering the commands you ran. Re-run the read only check for the vanishing boot network and compare each field with the task requirement: the exact path, permission bits, unit state, mount source, or group membership. Then test persistence where the exam demands it: configurations must survive a reboot without intervention, so confirm boot entries, fstab lines, enabled services, and permanent firewall rules rather than trusting runtime state. Check neighbours too. A new mount must not shadow the directory beneath it, a group change must not break the primary group of another user, and a firewall rule added to the wrong zone passes a glance while failing the grader. Record before and after output with the commands used, because on a performance exam the end state is the only evidence that counts. Build a second-source check into every repair: read the same fact through a different tool such as systemctl status beside journalctl, getent beside dig, or lsblk beside parted print, because two independent views agreeing is stronger evidence than one command repeated. When tools disagree, trust the kernel-visible state shown by tools such as findmnt, ss, or ps over configuration intentions, then fix the source layer feeding the mistaken view. Record tool outputs with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which host, user, or moment produced the evidence. Finish by asking what the next reboot, reload, or fresh login will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session.

## How it works in practice

Make a rebuilt server network-correct at every boot.

1. Audit NetworkManager enablement and every connection profile with autoconnect flags.
2. Identify competing profiles for the production device and their priorities.
3. Set autoconnect and priority deliberately on the intended profile.
4. Remove or deprioritise the stale hijacking profile.
5. Reboot and verify device state, addresses, routes, and active connection.

```bash
systemctl is-enabled NetworkManager
nmcli connection show
nmcli -f NAME,UUID,AUTOCONNECT connection show
nmcli device status
nmcli connection modify prod connection.autoconnect yes connection.autoconnect-priority 10
systemctl reboot
```

The audit reads enablement, flags, and device state before editing, because each layer can independently cause boot silence. Priority assignment resolves competition explicitly instead of hoping enumeration order agrees. The reboot closes the loop with kernel-visible proof rather than profile reading alone.

| Layer | Boot question | Verify by |
|---|---|---|
| NetworkManager unit | Enabled? | is-enabled |
| Connection profile | Autoconnect yes? | nmcli show flag |
| Device binding | Right profile wins? | device status active connection |
| Dependents ordering | Services wait for network? | network-online wants |

## Common pitfalls

- **Manual up mistaken for boot readiness.** Autoconnect off hides until reboot. Read flags.
- **Competing profiles.** Priority decides at boot, daytime tests may use the other. Audit all matches.
- **Manager disabled.** Perfect profiles stay inert. Enable NetworkManager itself.
- **Services racing DHCP.** Works sometimes, fails others. Order against network-online.
- **Proving by profile reading only.** Devices and routes after reboot are runtime truth. Check both.

## Exam focus

- Audit NetworkManager enablement and profile autoconnect flags.
- Resolve competing connection assignments by priority and binding.
- Order dependent services against network-online correctly.
- Prove boot networking with reboot verification.

## Summary

- The vanishing boot network comes first: read the current state before changing anything.
- **Autoconnect decides which profiles activate at boot**: Each NetworkManager connection has an autoconnect flag.
- **NetworkManager itself must be enabled**: The NetworkManager service unit carries its own enablement quadrant from the services lesson.
- **Device binding chooses the intended profile**: When several profiles match one device, priority and interface-name matching decide the winner.
- **Verification reboots or simulates the boot path**: Proof takes one of two forms: systemctl reboot followed by device and address checks, or nmcli connection down and up cycles demonstrating autoconnect behaviour short of full reboot.
- Prove the end state with a fresh read only check and confirm it persists after reboot where required.
