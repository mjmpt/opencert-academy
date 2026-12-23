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
  - url: https://www.freedesktop.org/software/systemd/man/257/systemd.unit.html
    title: "systemd unit conditions and dependencies, version 257"
    checked: 2026-12-23
    expect:
      - "ConditionPathExists="
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-Patching Incident: Vanishing Services After Reboot
After a kernel patching reboot, `httpd.service` and `chronyd.service` failed to come back online automatically, while a decommissioned `oldtest.service` unexpectedly started and grabbed a port. The previous change ticket ran `systemctl restart` without ever checking enablement symlinks or the default boot target. You will audit both runtime and boot-persistence axes across services, understand systemd dependency ordering, and prove the landing target survives a clean reboot.
:::

## Runtime state vs boot enablement: four independent quadrants

Every systemd service unit tracks **now** separately from **next boot**:

| Command | Axis controlled | Inspect with |
|---|---|---|
| `systemctl start` / `stop` / `restart` | Current runtime state (`active` / `inactive` / `failed`) | `systemctl is-active <unit>` |
| `systemctl enable` / `disable` | Boot persistence (`.wants/` symlinks under `/etc/systemd/system/`) | `systemctl is-enabled <unit>` |
| `systemctl enable --now` / `disable --now` | **Both** boot persistence and immediate runtime state | Check both `is-active` and `is-enabled` |
| `systemctl mask` / `unmask` | Hard lock symlinking unit to `/dev/null` (blocks manual and dependency starts) | `systemctl is-enabled` prints `masked` |

Notice a subtle state in `is-enabled`: **`static`** means the unit has no `[Install]` section of its own and is started automatically only when another enabled unit depends on it; you cannot `enable` a static unit directly.

## Reading unit dependencies and override paths

Systemd builds the boot transaction graph from four directives inside `.service` and `.target` files:

- **`Wants=`** (soft dependency): starts the listed unit alongside this one, continuing normally even if the wanted unit fails.
- **`Requires=`** (hard dependency): starts the listed unit and fails or stops this unit if the required unit fails.
- **`After=` / `Before=`** (ordering only): controls **startup sequence** (for example `After=network-online.target`) without pulling the other unit into the transaction unless paired with `Wants=` or `Requires=`.
- **`WantedBy=multi-user.target`** (inside `[Install]`): tells `systemctl enable` which target's `.wants/` directory should receive the symlink.

Inspect a unit's full dependency tree with `systemctl list-dependencies httpd.service` (or `--reverse` to see which target pulls it in). Never edit vendor unit files directly under `/usr/lib/systemd/system/`; create clean drop-in overrides under `/etc/systemd/system/<unit>.d/override.conf` using **`sudo systemctl edit <unit>`**, which runs `daemon-reload` automatically on save. When reviewing changes across a fleet, `systemd-delta` lists every local override and extended drop-in file that differs from shipped RPM defaults so auditors see immediately why a host behaves differently from stock RHEL 10. If a service unit enters `failed` state after an upgrade, inspect `journalctl -u <unit> -b --no-pager` alongside `systemctl status` before running `systemctl reset-failed <unit>` and `systemctl restart <unit>`, so you fix the underlying configuration or permission fault rather than hiding the failure counter.

## Inspecting unit health and locking the default boot target

Always read every line of `systemctl status <unit>` rather than glancing at green text:

- **Loaded line**: confirms the exact unit file path (`/usr/lib/systemd/system/...` vs local override in `/etc/systemd/system/...`) and vendor preset / enabled / masked status.
- **Active line**: shows `active (running)`, `active (exited)` (normal for `Type=oneshot` units with `RemainAfterExit=yes`), `inactive (dead)`, or `failed` with exact exit status.
- **Main PID, Memory, CPU, CGroup**: confirms the live process tree.
- **Journal tail**: surfaces the last several log lines directly from `systemd-journald`.

Confirm and persist the system's landing target across reboots:

```bash
# 1. Audit failed units and list all service states
systemctl --failed
systemctl list-unit-files --type=service

# 2. Enforce exact desired runtime + boot states
sudo systemctl enable --now httpd chronyd
sudo systemctl disable --now oldtest.service
# Optional hard block if another unit still pulls oldtest.service:
sudo systemctl mask oldtest.service

# 3. Verify and persist multi-user.target for headless servers
systemctl get-default
sudo systemctl set-default multi-user.target
ls -l /etc/systemd/system/default.target

# 4. Reboot cleanly and prove persistence after boot
sudo systemctl reboot
```

After reboot, verify `systemctl is-active httpd chronyd`, `systemctl is-enabled httpd chronyd oldtest.service`, and `systemctl get-default`.

| Systemd troubleshooting goal | Fastest command |
|---|---|
| List all failed units system-wide | `systemctl --failed` |
| See all currently running services | `systemctl list-units --type=service --state=running` |
| See all installed services & enabled state | `systemctl list-unit-files --type=service` |
| Read effective merged unit file + drop-ins | `systemctl cat <unit>` |
| Add a safe local override | `sudo systemctl edit <unit>` |
| Verify persistent boot target | `systemctl get-default` |

## Check whether the installed unit can participate in startup

The systemd unit reference distinguishes enablement, dependency selection, and conditions checked when the unit starts. A service can be enabled yet skipped when a documented `ConditionPathExists=` is false. A static service can start when another unit requires or wants it. Inspect the actual unit before trying to add a new enablement link. For packaged units, put local changes in the supported drop-in location with `systemctl edit`, and document any change to the startup contract.

```console
$ systemctl cat httpd.service
$ systemctl show httpd.service -p FragmentPath -p DropInPaths -p UnitFileState -p ActiveState -p Result
$ systemctl list-dependencies multi-user.target
```

The first view prints the files on disk and the second displays current manager properties. If the file changed during an incident, compare the affected property after reloading the manager. The final view helps locate the relationship that makes an enabled service available to the default target. It does not prove a specific service's configuration was valid or that a dependency completed successfully on the last boot.

After enabling the approved services, confirm the normal default target and then verify the service's own logs within the relevant boot. If the restart was caused by a deployment, retain the first systemd error before repeating the attempt. Check any failed conditions and required filesystems or environment inputs with the service's identity. The next boot should confirm that the service was activated by the expected path without a one-off manual start.

One change in a service's boot state should not be confused with a fleet-wide operational objective. Before masking an old unit, identify whether another package or timer expects it to be activatable. A mask prevents manual or dependency starts as well as startup from a normal target. If the requirement only removes routine boot activation, use the authorized disablement action and test the resulting dependencies.

:::predict Predict before checking: you run `sudo systemctl disable oldtest.service`, confirm `is-enabled` reports `disabled`, and reboot. After reboot, `oldtest.service` is running again. Why, and how do you stop it permanently?
A **disabled** unit is removed from its own target's `.wants/` directory, yet **another enabled unit can still pull it in** via `Wants=` or `Requires=` (or socket activation). Inspect callers with `systemctl list-dependencies --reverse oldtest.service`, and use **`sudo systemctl mask --now oldtest.service`** (linking it to `/dev/null`) when a unit must be prevented from starting by any trigger.
:::

:::warning Common service enablement and target pitfalls
- **Running `systemctl start` without `enable`**: starts the service for this boot. Check the unit's installation state to confirm it will start again under the intended boot target.
- **Editing `/usr/lib/systemd/system/*.service` directly**: DNF package updates overwrite vendor unit files silently; always use `systemctl edit <unit>` drop-ins under `/etc/systemd/system/`.
- **Assuming `After=network-online.target` automatically starts `network-online.target`**: `After=` sets ordering only; add `Wants=network-online.target` to pull it in.
- **Forgetting to verify `systemctl get-default` after troubleshooting in `rescue.target`**: leaving the default target on rescue breaks subsequent boots.
:::

:::exam-lens EX200 objective rhc-5.2 service enablement & target checklist
- Control both runtime and boot states cleanly (`start`/`stop`/`restart`, `enable --now`, `disable --now`, `mask`/`unmask`, `is-active`, `is-enabled`, `--failed`).
- Interpret `systemctl status`, `systemctl cat`, `systemctl edit`, and dependency directives (`Wants`, `Requires`, `After`, `Before`, `WantedBy`).
- Set and prove the persistent default boot target (`systemctl set-default`, `systemctl get-default`, verified after reboot).
:::
