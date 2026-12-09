---
id: linux-l-2.5
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.5]
lang: en
title: "Managing Linux with systemd: units, targets, and journalctl"
summary: "Control services with systemctl, inspect units and dependencies, manage boot targets, and read the journal for failures."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man5/systemd.unit.5.html
    title: "systemd.unit manual page (man7.org)"
    checked: 2026-12-09
    expect: ["unit", "systemd"]
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["journal", "messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A broken service ticket arrives after a deploy: the application is enabled at boot yet returns errors minutes after startup, and restarting it manually appears to fix the problem briefly. The administrator must separate enabled from active, read the unit definition, inspect dependencies and restart policy, and use journalctl to find the first real error rather than the last retry message. The same ticket asks why the host boots into the multi user target on this server while the desktop boots into graphical, and how to change the default target safely. The change must be verified with both systemctl state and journal output before the ticket closes.

## What you need to know

### Core ideas for this ticket


**Units and unit files**: A unit is any object systemd manages, including service, socket, target, mount, and timer units, each defined by a file such as app.service in a standard directory. Local edits belong in /etc/systemd/system or override directories so package updates do not overwrite them. Name the unit type and file path in tickets.

**Enabled versus active**: Enabled means a symlink exists to start the unit at boot, while active means the unit is running now, and the two states are independent. A service can be enabled and failed, or active and disabled, which explains the deploy symptom in this ticket. Always report is-enabled and is-active separately.

**Control verbs**: systemctl start, stop, restart, reload, enable, and disable act on units, with reload asking the daemon to reread configuration without stopping where supported. daemon-reload refreshes systemd unit definitions after files are edited, before restart requests make sense. Run daemon-reload after editing unit files.

| Question | Command | Answer field |
|---|---|---|
| Runs at boot? | systemctl is-enabled app | enabled or disabled |
| Running now? | systemctl is-active app | active or failed |
| Why did it fail? | journalctl -u app -b | First error lines |
| Boot target? | systemctl get-default | multi-user.target |

### How the pieces fit together

**Targets**: Targets group units by state, with multi-user.target for server boot and graphical.target adding a display manager, and default.target links to the chosen boot target. rescue and emergency targets provide minimal recovery environments with different service sets. State the boot target when discussing boot behaviour.

**Dependencies and ordering**: Units declare Wants, Requires, After, and Before relationships that decide start order and failure propagation. A service that starts before its database unit fails in a way that looks like an application bug until the ordering is read. Read After and Requires before blaming the app.

**The journal**: journalctl reads the structured system journal, filterable by unit, priority, and time, and -u for a unit plus -b for the current boot narrows a failure quickly. The first error after the service start timestamp is usually more valuable than repeated retry messages. Filter by unit and boot, then read from the start.

Work in a fixed order: confirm the ticket symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because Linux tools often report different layers at once. A service can be enabled yet inactive, a filesystem can be mounted yet full, and a route can exist while the neighbour is down. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.

### Reading output and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a mount that is not in the boot configuration, a service that is enabled but not started, or a rule added to the wrong runtime set will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the parent directory of a new mount, the other users in a group you modified, or the other zones on the same firewall host.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Status first, then the two state questions separately, then journal lines for this unit in this boot, and finally the unit definition systemd actually loaded.

```bash
systemctl status app --no-pager -l
systemctl is-enabled app
systemctl is-active app
journalctl -u app -b --no-pager | head -n 60
systemctl cat app
```

systemctl status shows the loaded state, the main PID, and recent journal lines in one view, and adding --no-pager keeps the output script friendly. is-enabled and is-active then answer the boot and runtime questions independently, which in this ticket proves the service was enabled yet had failed after start. The journal filtered by unit and current boot lets you read from the first failure instead of the tail of retries, and head keeps the earliest relevant lines visible. systemctl cat prints the unit file and any drop ins in precedence order, so override values are seen exactly as systemd loaded them, including the Restart policy and dependency lines. After any unit edit, the sequence is daemon-reload, restart or reload according to the change, then status and journal again. Changing the default target uses systemctl set-default, applied at next boot, while isolate switches the running system immediately and is disruptive on a server. Exam scenarios reward that vocabulary precision: enabled is not active, reload is not restart, and a journal filtered by unit and boot is the fastest path to the first real error.

## Common pitfalls

- **Treating enabled as running.** Boot enablement and current activity are independent states.
- **Editing a unit without daemon-reload.** systemd keeps using the loaded definition until it rereads the files.
- **Reading the journal tail only.** The first error after start usually explains the later retries.
- **Editing vendor unit files in /lib.** Use /etc overrides so package updates do not erase local settings.
- **Using isolate on a production server casually.** It transitions the live system and can stop unrelated services.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For managing linux with systemd: units, targets, and journalctl, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Units and unit files: Name the unit type and file path in tickets.
- Enabled versus active: Always report is-enabled and is-active separately.
- Control verbs: Run daemon-reload after editing unit files.
- Targets: State the boot target when discussing boot behaviour.
- Dependencies and ordering: Read After and Requires before blaming the app.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
