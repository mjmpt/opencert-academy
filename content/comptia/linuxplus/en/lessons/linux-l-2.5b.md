---
id: linux-l-2.5b
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-2.5]
lang: en
title: "Advanced systemd: writing and debugging service units"
summary: "Write a correct service unit with dependencies, restart policy, and sandboxing hints, then debug failures with status and journal."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man5/systemd.unit.5.html
    title: "systemd.unit manual page (man7.org)"
    checked: 2026-12-09
    expect: ["unit", "systemd"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://www.freedesktop.org/software/systemd/man/latest/systemd.unit.html
    title: "systemd.unit (freedesktop.org)"
    checked: 2026-12-09
    expect: ["Unit", "systemd"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A custom reporting service installed by a developer keeps failing after reboots on one host and running forever on another, because the developer copied a desktop example unit with the wrong ordering and no restart policy. The operations ticket requires a corrected unit file with clear After ordering against the network, a User setting that avoids running as root, a Restart policy matched to the failure behaviour, and an EnvironmentFile for configuration. After installing the unit, the administrator must prove daemon reload, enablement, a clean start, and journal evidence, then explain how to override a packaged unit without editing the vendor file.

## What you need to know

### Core ideas for this ticket


**Unit file sections**: A systemd service file separates Unit metadata and dependencies, Service execution settings, and Install boot enablement settings into named sections. ExecStart carries the absolute path to the program, and relative paths or shell syntax in ExecStart are common causes of immediate failure. Use absolute paths in ExecStart and WorkingDirectory.

**Dependencies in practice**: After orders startup but does not imply a requirement, while Requires pulls in units that must start and Wants requests them without failing the dependent unit if they fail. Network ordering often needs After=network-online.target plus Wants for the online target on network dependent services. Pair After with Requires or Wants deliberately.

**Restart policy**: Restart=no leaves failures for humans, Restart=on-failure restarts only failed exits, and Restart=always also restarts clean stops which suits some daemons and surprises operators on others. StartLimit settings can stop restart loops that would otherwise hammer a broken dependency. Match Restart to the service failure contract.

| Setting | Good default | Why it matters |
|---|---|---|
| User | Dedicated service account | Avoid running as root |
| After | network-online.target | Correct startup ordering |
| Restart | on-failure | Recover from crashes |
| EnvironmentFile | /etc/reporting/env | External configuration |

### How the pieces fit together

**Configuration loading**: EnvironmentFile loads variables from a file before the process starts, Environment sets individual values in the unit, and ExecStartPre can run validation commands. Secrets belong in files with restrictive permissions rather than in the unit file that may be committed to version control. Keep secrets out of unit files in version control.

**Overrides and drop ins**: systemctl edit creates drop in files under .d directories that override packaged units without modifying vendor files in /lib. systemctl cat shows the merged result in precedence order, which is the authoritative view for debugging unexpected values. Override with systemctl edit and verify with cat.

**Debugging a failed unit**: Status shows the result and recent journal lines, journalctl -xe adds explanatory messages, and systemctl show exposes properties such as MainPID, Result, and NRestarts. The exit code and signal fields separate application crashes from configuration and permission failures. Read Result and exit code before changing settings.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect remote access. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded modules, and already open sessions can hide a mistake. Finish by confirming permissions, ownership, and persistence across the expected restart path.

### Reading output and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a status field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

The unit below is a complete service definition. After writing it to /etc/systemd/system/reporting.service, run systemctl daemon-reload, then enable and start, then inspect status and journal.

```bash
[Unit]
Description=Reporting service
After=network-online.target
Wants=network-online.target

[Service]
User=reporting
WorkingDirectory=/srv/reporting
EnvironmentFile=/etc/reporting/reporting.env
ExecStart=/usr/bin/reporting --config /etc/reporting/reporting.conf
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

The Unit section states the purpose and orders the service after network-online.target while requesting that target with Wants, so networking is ready without making a network failure silently skip the service in a confusing way. The Service section runs as the dedicated reporting user rather than root, sets the working directory explicitly because units do not inherit your shell directory, loads variables from an EnvironmentFile with restricted permissions, and starts the program by absolute path. Restart=on-failure with a five second delay recovers from crashes without creating a tight restart loop against a broken dependency. The Install section links the unit into multi-user.target when enabled. After writing the file, daemon-reload makes systemd reread definitions, enable creates the boot symlink, and start proves the current runtime state, followed by status and journal checks. To debug the original failure on the second host, systemctl cat would have shown a drop in overriding Restart to a harmful value, a reminder that the effective merged unit, not the file you expect, is what runs. Exam scenarios test that merged view, the difference between After and Requires, and why unit files must not contain shell redirection or pipes in ExecStart.

## Common pitfalls

- **Using shell syntax in ExecStart.** systemd does not run a shell there, so pipes and redirection belong inside a script.
- **Running custom services as root by default.** Set User to a dedicated account with least privilege.
- **Editing packaged units in place.** Use systemctl edit drop ins so updates do not erase local settings.
- **Omitting daemon-reload after edits.** systemd continues with the previously loaded definition.
- **Setting Restart=always blindly.** Clean stops then restart too, surprising operators and deployments.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For advanced systemd: writing and debugging service units, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Unit file sections: Use absolute paths in ExecStart and WorkingDirectory.
- Dependencies in practice: Pair After with Requires or Wants deliberately.
- Restart policy: Match Restart to the service failure contract.
- Configuration loading: Keep secrets out of unit files in version control.
- Overrides and drop ins: Override with systemctl edit and verify with cat.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
