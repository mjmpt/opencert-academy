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
  - url: https://www.freedesktop.org/software/systemd/man/257/journalctl.html
    title: "systemd journal field selection, version 257"
    checked: 2026-12-23
    expect:
      - "comma separated list of the fields"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief An enabled service fails after deployment
A broken service ticket arrives after a deploy: the application is enabled at boot yet returns errors minutes after startup, and restarting it manually appears to fix the problem briefly. The administrator must separate enabled from active, read the unit definition, inspect dependencies and restart policy, and use journalctl to find the first real error rather than the last retry message. The same ticket asks why the host boots into the multi user target on this server while the desktop boots into graphical, and how to change the default target safely. The change must be verified with both systemctl state and journal output before the ticket closes.
:::

## Enablement, active state and startup dependencies

### Unit types, targets and manager state

**Units and unit files**: A unit is any object systemd manages, including service, socket, target, mount, and timer units, each defined by a file such as app.service in a standard directory. Local edits belong in /etc/systemd/system or override directories so package updates do not overwrite them. Name the unit type and file path in tickets.

**Enabled versus active**: Enabled means a symlink exists to start the unit at boot, while active means the unit is running now, and the two states are independent. A service can be enabled and failed, or active and disabled, which explains the deploy symptom in this ticket. Always report is-enabled and is-active separately.

**Control verbs**: systemctl start, stop, restart, reload, enable, and disable act on units, with reload asking the daemon to reread configuration without stopping where supported. daemon-reload refreshes systemd unit definitions after files are edited, before restart requests make sense. Run daemon-reload after editing unit files.

| Question | Command | Answer field |
|---|---|---|
| Runs at boot? | systemctl is-enabled app | enabled or disabled |
| Running now? | systemctl is-active app | active or failed |
| Why did it fail? | journalctl -u app -b | First error lines |
| Boot target? | systemctl get-default | multi-user.target |

### Service lifecycle and logs

**Targets**: Targets group units by state, with multi-user.target for server boot and graphical.target adding a display manager, and default.target links to the chosen boot target. rescue and emergency targets provide minimal recovery environments with different service sets. State the boot target when discussing boot behaviour.

**Dependencies and ordering**: Units declare Wants, Requires, After, and Before relationships that decide start order and failure propagation. A service that starts before its database unit fails in a way that looks like an application bug until the ordering is read. Read After and Requires before blaming the app.

**The journal**: journalctl reads the structured system journal, filterable by unit, priority, and time, and -u for a unit plus -b for the current boot narrows a failure quickly. The first error after the service start timestamp is usually more valuable than repeated retry messages. Filter by unit and boot, then read from the start.

## Find the first error in the deployment interval

Status first, then the two state questions separately, then journal lines for this unit in this boot, and finally the unit definition systemd actually loaded.

```bash
systemctl status app --no-pager -l
systemctl is-enabled app
systemctl is-active app
journalctl -u app -b --no-pager | head -n 60
systemctl cat app
```

systemctl status shows the loaded state, the main PID, and recent journal lines in one view, and adding --no-pager keeps the output script friendly. is-enabled and is-active then answer the boot and runtime questions independently, which in this ticket proves the service was enabled yet had failed after start. The journal filtered by unit and current boot lets you read from the first failure instead of the tail of retries, and head keeps the earliest relevant lines visible. systemctl cat prints the unit file and any drop ins in precedence order, which shows the unit files currently on disk, including the Restart policy and dependency lines. After any unit edit, the sequence is daemon-reload, restart or reload according to the change, then status and journal again. Changing the default target uses systemctl set-default, applied at next boot, while isolate switches the running system immediately and is disruptive on a server. Exam scenarios reward that vocabulary precision: enabled is not active, reload is not restart, and a journal filtered by unit and boot is the fastest path to the first real error.

### Export a small journal slice

The systemd 257 journal manual supports JSON output and an explicit field list. The example journal query isolates the deployment interval, filters by unit and includes timestamps and boot metadata in addition to the selected fields. Querying the current boot is appropriate only if the failed attempt happened in it. Use the boot list to identify the relevant boot when the host has since restarted.

```console
$ journalctl -u app.service -b --since '2026-12-23 09:00:00 UTC' --until '2026-12-23 09:10:00 UTC' --output=json --output-fields=MESSAGE,PRIORITY --no-pager
$ systemctl show app.service -p FragmentPath -p DropInPaths -p ActiveState -p Result
```

A timestamp from the application and one from the change record can use different time zones. Compare normalized times or query the explicit UTC range. Keep a copy of the first error in the incident record before a restart generates new lines. If the service uses its own log destination, the journal may show only manager events. Check where the unit sends output before deciding an empty query means it had no errors.

The example property query helps identify which fragment and drop-ins are loaded. `systemctl cat` prints the files on disk and does not guarantee their latest contents have been reloaded into the manager. Compare the path list and affected property. Run daemon reload only after the unit configuration passes change review. For application-only config changes consult the documented service reload procedure before restarting.

After an approved fix, record enabled and active values and repeat the same user-visible request that failed. If the error returned minutes after startup, keep observing through that interval. Compare a fresh journal range so a recent, healthy operation does not get confused with the older failure you already captured.

## Manager state and journal interpretation errors

- **Treating enabled as running.** Boot enablement and current activity are independent states.
- **Editing a unit without daemon-reload.** systemd keeps using the loaded definition until it rereads the files.
- **Reading the journal tail only.** The first error after start usually explains the later retries.
- **Editing vendor unit files in /lib.** Use /etc overrides so package updates do not erase local settings.
- **Using isolate on a production server casually.** It transitions the live system and can stop unrelated services.

:::exam-lens Read status and effective properties separately
Distinguish enabled from active and read the appropriate boot journal for the first failure. Apply daemon reload when definitions change.
:::

## Confirm the fix through service requests

- Units and unit files: Name the unit type and file path in tickets.
- Enabled versus active: Always report is-enabled and is-active separately.
- Control verbs: Run daemon-reload after editing unit files.
- Targets: State the boot target when discussing boot behaviour.
- Dependencies and ordering: Read After and Requires before blaming the app.
