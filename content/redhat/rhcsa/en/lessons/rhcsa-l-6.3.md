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
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/pdf/configuring_and_managing_networking/systemd-network-targets-and-services
    title: "RHEL 10 systemd network targets and services"
    checked: 2026-12-23
    expect:
      - "NetworkManager-wait-online"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-Reboot Incident: Production Server Returns Offline After Maintenance
During a weekday maintenance window, a RHEL 10 web server had working IPv4 connectivity and active services. When the host rebooted overnight, SSH was unreachable and application services failed to bind their listening IP. Console inspection exposes three classic boot-networking faults: `connection.autoconnect` was disabled on the `prod` profile, an older DHCP profile had a higher autoconnect priority and hijacked `ens192`, and a custom application daemon started before networking finished configuring.
:::

## The four-link boot networking chain on RHEL 10

Network availability after reboot depends on four links working in sequence. If any single link breaks, manual daytime testing succeeds while post-reboot grading fails:

| Chain link | What it controls | Verification command |
|---|---|---|
| **1. `NetworkManager.service`** | Daemon managing NICs and reading `/etc/NetworkManager/system-connections/` | `systemctl is-enabled NetworkManager` |
| **2. `connection.autoconnect`** | Whether a connection profile activates automatically when its NIC appears at boot | `nmcli -f NAME,AUTOCONNECT,AUTOCONNECT-PRIORITY,DEVICE con show` |
| **3. Device binding & priority** | Which profile wins when two profiles match the same NIC (`ens192`) | `nmcli device status` + `connection.interface-name` |
| **4. `network-online.target`** | Ensures network-dependent services wait until IP addresses & routes are assigned | `systemctl is-enabled NetworkManager-wait-online.service` |

### Why competing profiles hijack interfaces at boot

Whenever multiple connection profiles target the same interface (or have no `connection.interface-name` restriction), NetworkManager selects the profile with the **highest `connection.autoconnect-priority`** (default `0`; higher integers like `10` win, negative values like `-10` lose). If priorities tie, NetworkManager prefers the most recently activated profile.

During a rebuild, an engineer often leaves a stale `Wired connection 1` DHCP profile behind while manually activating `prod` via `nmcli connection up prod`. Everything looks fine until reboot, when `prod` stays down (`autoconnect=no`) or loses to the stale profile. Delete obsolete profiles (`nmcli connection delete "Wired connection 1"`) or bind `prod` explicitly to `ens192` with `autoconnect yes` and a positive priority.

## Ordering network services with `network-online.target`

Systemd distinguishes two networking targets:

- **`network.target`**: minimal low-level readiness meaning network management software has started, **not** that an interface has an IP address yet.
- **`network-online.target`**: waits until `NetworkManager-wait-online.service` confirms configured connections are actually up with IP addresses.

Any custom service that binds to a specific static IP (instead of `0.0.0.0`) or contacts a remote database/NFS server at startup should declare both ordering and pull dependency in its `[Unit]` section:

```ini
[Unit]
Description=Internal ERP API Server
After=network-online.target
Wants=network-online.target
```

Remember that `After=` sets startup order only; without **`Wants=network-online.target`**, systemd will not pull `network-online.target` into the boot transaction unless another unit already requires it.

## Auditing, fixing, and proving boot-time networking

```bash
# 1. Confirm NetworkManager and wait-online service are enabled
systemctl is-enabled NetworkManager NetworkManager-wait-online.service

# 2. Audit every connection profile, autoconnect flag, priority, and bound device
nmcli -f NAME,UUID,DEVICE,AUTOCONNECT,AUTOCONNECT-PRIORITY connection show
nmcli device status

# 3. Bind prod explicitly to ens192 with autoconnect enabled and higher priority
sudo nmcli connection modify prod \
  connection.interface-name ens192 \
  connection.autoconnect yes \
  connection.autoconnect-priority 10

# 4. Disable or delete the stale competing profile so it cannot hijack ens192
sudo nmcli connection modify "Wired connection 1" connection.autoconnect no
# Or remove completely if unneeded:
# sudo nmcli connection delete "Wired connection 1"

# 5. Confirm keyfile on disk, enable dependent network services, and prove via reboot
nmcli -f connection.id,connection.uuid,connection.autoconnect,ipv4.method,ipv6.method connection show prod
sudo systemctl enable --now httpd
sudo systemctl reboot
```

After the host returns from reboot, validate every layer from the kernel outward:

```bash
nmcli device status
ip -br addr show ens192
ip route show
systemctl is-active httpd && ss -tlnp | grep :80
```

When debugging slow boots caused by an unattached secondary NIC, inspect `systemd-analyze blame | head -n 15` to see whether `NetworkManager-wait-online.service` timed out waiting for a disconnected cable. Setting `connection.autoconnect no` on unused or air-gapped interfaces prevents a 30-second boot stall while keeping `prod` online cleanly. Recording the final `nmcli device status`, `ip -br addr`, and `systemctl is-enabled NetworkManager` outputs after reboot proves all four links of the boot-networking chain hold cleanly without manual intervention.

## Quick reference: resolving boot-networking failures

| Post-reboot symptom | Root cause to check | Immediate fix |
|---|---|---|
| Interface `ens192` shows `disconnected` after reboot | `connection.autoconnect` set to `no` | `nmcli con mod prod connection.autoconnect yes` |
| Wrong IP assigned after reboot | Higher-priority stale profile hijacked NIC | Delete stale profile or raise `autoconnect-priority` |
| `httpd` / custom app fails binding static IP at boot, works manually later | Missing `After=network-online.target` + `Wants=network-online.target` | Add via `systemctl edit <unit>` |
| All interfaces unconfigured at boot | `NetworkManager.service` disabled | `systemctl enable --now NetworkManager` |

## Verify which network condition the unit actually depends on

The Red Hat Enterprise Linux 10 guide explains that `network-online.target` is delayed by NetworkManager's wait-online service until NetworkManager considers startup complete. This is a startup condition. It is not a continuous probe of a remote application dependency. On a default dual-stack configuration, NetworkManager can consider the connection activated when only one address family is ready. A service requiring IPv6 must be verified via a specific IPv6 check instead of assuming that reaching a generic target proves both families work.

```console
$ systemctl status NetworkManager-wait-online.service --no-pager
$ nmcli -f NAME,UUID,DEVICE,AUTOCONNECT connection show
$ journalctl -b -u NetworkManager.service -u httpd.service --no-pager
```

Compare timestamps so you can see which endpoint or daemon appeared first. A profile selected successfully after a manual command does not prove that the correct one will be selected at boot. Check the activation policy, device binding, priority and any incompatible profiles before disabling another connection. An unexpectedly active profile may belong to a separate network or backup path that is still required by the change plan.

A unit that truly needs a network dependency normally expresses both ordering and demand. Verify the documented behavior of the application, since a service able to retry can remain healthy when DNS or its remote backend is briefly unavailable. After the approved change, check the selected profile, the required addresses and routing, and the service operation from its usual client after a full boot. This distinguishes a green local status in the current shell from an actual startup recovery.

Do not use the wall-clock order of two log events alone to infer their systemd relationship. Inspect the configured dependency as well, because two services can start independently in parallel and happen to appear in the expected order once.

:::predict Predict before checking: you create a new static profile `prod` on `ens192`, activate it with `nmcli connection up prod`, and confirm `ip addr` shows the right static IP. You forget to disable `autoconnect` on the original `ens192` DHCP profile, which has `autoconnect-priority 20`, while `prod` has default priority `0`. What happens after reboot?
At boot, NetworkManager evaluates all autoconnect-enabled profiles matching `ens192` and activates the highest priority (`20`), bringing the server up on the old DHCP profile instead of `prod`. Always inspect all profiles via `nmcli -f NAME,AUTOCONNECT,AUTOCONNECT-PRIORITY con show` and delete or disable stale profiles.
:::

:::warning Common boot-networking pitfalls
- **Assuming `nmcli connection up prod` enables autoconnect**: `up` activates a profile for the current boot only; check `connection.autoconnect` explicitly.
- **Leaving leftover DHCP profiles on the same interface**: delete unused profiles or set their `autoconnect` to `no` so boot behavior is deterministic.
- **Using `After=network.target` for services binding a specific IP**: `network.target` fires before DHCP or static addressing completes; use `After=network-online.target` paired with `Wants=network-online.target`.
- **Skipping the post-reboot check**: always prove network profiles and listening sockets (`ip -br addr`, `ip route`, `ss -tlnp`) after an actual reboot.
:::

:::exam-lens EX200 objective rhc-6.3 boot networking checklist
- Verify `NetworkManager.service` and `NetworkManager-wait-online.service` enablement.
- Configure `connection.autoconnect yes`, `connection.autoconnect-priority`, and `connection.interface-name` cleanly while removing competing profiles.
- Order network-dependent services cleanly with `After=network-online.target` and `Wants=network-online.target`, and prove end state after reboot.
:::
