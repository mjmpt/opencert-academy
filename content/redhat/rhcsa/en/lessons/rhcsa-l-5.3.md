---
id: rhcsa-l-5.3
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-5.3]
lang: en
title: "Time service clients"
summary: "Configure time service clients with timedatectl and chronyd so system time stays synchronised."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["systemctl", "unit"]
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl manual page (man7.org)"
    checked: 2026-12-11
    expect: ["journal", "messages"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/configuring_time_synchronization/using-chrony
    title: "RHEL 10 chrony synchronization guide"
    checked: 2026-12-23
    expect:
      - "sourcestats"
  - url: https://chrony-project.org/doc/4.6/chronyc.html
    title: "Chrony 4.6 reporting commands"
    checked: 2026-12-23
    expect:
      - "sources"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Authentication Outage Ticket: 11-Minute Clock Drift Breaking Kerberos
At 09:00, Kerberos logins and TLS mutual-auth calls start failing across a RHEL 10 application host. Checking `timedatectl` reveals the system clock drifted 11 minutes behind network time, far outside Kerberos's standard 5-minute clock-skew tolerance, while outbound internet NTP is blocked by corporate firewalls. You must set the required timezone, point **`chronyd`** at approved internal NTP servers, enable persistent synchronization, and prove live tracking convergence.
:::

## Diagnosing time and timezone state with `timedatectl`

`timedatectl` inspects and configures system time, hardware RTC mode, timezone (`/etc/localtime` symlink into `/usr/share/zoneinfo/`), and NTP service status in one readout:

```bash
timedatectl
# Key fields to verify:
#   Local time / Universal time / RTC time
#   Time zone: Europe/Lisbon (WET, +0000)
#   System clock synchronized: yes
#   NTP service: active
```

Essential `timedatectl` actions:
- **List valid IANA timezone names**: `timedatectl list-timezones | grep -i lisbon`
- **Set timezone persistently**: `sudo timedatectl set-timezone Europe/Lisbon` (never copy files over `/etc/localtime` manually when `timedatectl` manages the symlink cleanly).
- **Enable NTP synchronization**: `sudo timedatectl set-ntp true` (activates `chronyd.service` on RHEL 10).
- **Keep hardware RTC in UTC**: standard Linux servers store UTC in the motherboard RTC (`RTC in local TZ: no`), letting `TZ` / `/etc/localtime` handle display offsets cleanly across daylight-saving transitions.

## Configuring `chronyd` for internal NTP servers

RHEL 10 documents **`chrony`** as its default time synchronization suite. The daemon reads `/etc/chrony.conf` and any included directories configured on the host.

In an air-gapped or firewalled enterprise network where public `pool.ntp.org` fails, comment out unreachable public pools and configure internal stratum servers (or domain controllers) with **`iburst`** (sends a quick burst of initial polls at startup for rapid convergence):

```ini
# /etc/chrony.conf
server ntp1.corp.example iburst
server ntp2.corp.example iburst
# Or for a round-robin DNS pool:
# pool ntp.corp.example iburst

driftfile /var/lib/chrony/drift
makestep 1.0 3
rtcsync
```

Key directives explained:
- **`makestep 1.0 3`**: normally `chronyd` **slews** (gradually speeds up or slows down) the clock so timestamps never jump backward and break databases; `makestep` permits stepping the clock cleanly during the first 3 updates if offset exceeds 1.0 second.
- **`rtcsync`**: periodically copies synchronized system time into the hardware RTC.
- **Firewall**: NTP uses **UDP port 123**; verify outbound UDP 123 reaches `ntp1.corp.example` (and open `--add-service=ntp` only if this host acts as an NTP server for other clients).

## Verifying true synchronization with `chronyc`

Editing `/etc/chrony.conf` alone proves nothing until `chronyd` restarts and locks onto a reachable peer:

```bash
sudo systemctl enable --now chronyd
sudo systemctl restart chronyd

# 1. Check active selected reference server, stratum, and exact offset
chronyc tracking

# 2. Check per-source reachability and selection flags (-v prints column legend)
chronyc sources -v

# 3. Force immediate step during an emergency recovery if offset is huge
sudo chronyc makestep

# 4. Confirm systemd reports synchronized clock and boot persistence
timedatectl status
systemctl is-enabled chronyd
```

### Decoding `chronyc sources` status symbols

| Column / symbol | Healthy meaning | Failure clue |
|---|---|---|
| `^*` | **Currently selected best NTP source** | Healthy primary lock |
| `^+` | Acceptable backup source combined into clock math | Healthy redundancy |
| `^?` | Unreachable, unsynchronized, or blocked source | Check DNS, routing, or UDP 123 firewall |
| `Reach` = `377` | Octal bitmask `11111111` (all 8 recent polls succeeded) | `0` means zero replies received |
| `Stratum` | Hops from atomic/GPS reference clock (Stratum 1..15) | Check source type, selection markers and tracking status in addition to the reported stratum |

## End-to-end Kerberos clock recovery sequence

```bash
timedatectl
timedatectl list-timezones | grep -i Europe/Lisbon
timedatectl show -p Timezone
# Update /etc/chrony.conf with internal server ntp1.corp.example iburst
sudo systemctl enable --now chronyd
sudo systemctl restart chronyd
sudo chronyc makestep
chronyc sources -v
chronyc tracking
timedatectl | grep -E "Time zone|synchronized|NTP service"
```

Once `chronyc sources` displays `^*` with growing `Reach` (toward `377`) and `timedatectl` prints `System clock synchronized: yes`, repeat a fresh Kerberos authentication and separately validate the TLS check. On multi-host clusters where one RHEL 10 node acts as an internal NTP server for isolated subnets, add `allow 10.20.0.0/24` in `/etc/chrony.conf`, open `firewall-cmd --permanent --add-service=ntp && firewall-cmd --reload`, and verify peer queries with `chronyc clients`. Remember also why accurate clocks matter beyond Kerberos: distributed log correlation across `journalctl` and centralized SIEMs breaks whenever hosts disagree by minutes, and systemd timers or cron jobs fire at unexpected wall-clock intervals if the system timezone was left at UTC on a host expecting local business hours. Verifying both `timedatectl` and `chronyc tracking` after a reboot proves the clock remains locked permanently.

## Distinguish the host's clock from the application's authentication health

The RHEL 10 chrony guide uses `tracking`, `sources`, and `sourcestats` to verify synchronization. Start with the actual application error and compare UTC time with a trusted source on the same maintenance path. A timezone affects what operators see in logs, while clock synchronization controls the underlying time. Changing the display timezone does not repair offset. Keep the intended timezone operation separate when the ticket asks about the clock shared with domain controllers.

```console
$ chronyc tracking
$ chronyc sources -n -v
$ chronyc sourcestats -n
```

The numeric source view is useful when reverse lookup is slow or unreliable. Compare the selected source's address with the approved inventory, then observe several polls to verify sustained reachability. A source may be reachable yet unsuitable because its time quality or offset is unacceptable. Check the actual selection and tracking fields rather than treating a reply as proof that the daemon trusts that source.

Discuss the allowed clock correction with the application owner. A large step can alter the ordering of events, confuse active scheduled jobs, or affect deadlines used by software. Use the approved synchronization procedure and plan any clock step deliberately. When a graceful adjustment is acceptable, record how long it takes to bring the clock within the application's limits. Check source health again after the correction, and collect a fresh application authentication result over the normal client route.

A healthy time-synchronization result is strong evidence for the clock portion of the incident. It does not prove existing authentication sessions immediately replace expired tickets or that an independently expired TLS certificate becomes valid. Prove the user's original action and collect the resulting error if it still fails. Use the same timestamp standard throughout the ticket so later responders can compare chrony and authentication logs.

If the source changed after boot, inspect configured source includes and the automatically supplied DHCP source list. Record which source won selection before and after the network changed, and compare the selected address with the approved time server list.

:::predict Predict before checking: `timedatectl` shows `NTP service: active`, yet `System clock synchronized: no`, and `chronyc sources` displays `^?` with `Reach: 0` on every line. Is `chronyd.service` stopped?
No. `chronyd` is running (`NTP service: active`), but it has received **zero replies** (`Reach: 0`) from its configured servers. Check `/etc/chrony.conf` for unreachable public pools in a firewalled network, DNS resolution of the NTP hostnames, and UDP port 123 connectivity.
:::

:::warning Common time synchronization pitfalls
- **Assuming `NTP service: active` guarantees an accurate clock**: always inspect `chronyc sources` (`^*` and non-zero `Reach`) and `chronyc tracking` to prove actual synchronization.
- **Manually setting the clock with `timedatectl set-time` while NTP is active**: `timedatectl` refuses manual time edits while NTP is enabled; configure `chronyd` sources (and `chronyc makestep` if needed) instead.
- **Forgetting `systemctl enable --now chronyd`**: clock stays accurate during the session and drifts again after reboot.
- **Debugging Kerberos or TLS failures before checking `timedatectl`**: multi-minute skew masquerades as invalid passwords or expired certificates.
:::

:::exam-lens EX200 objective rhc-5.3 time clients checklist
- Inspect clock, RTC, timezone, and sync state with `timedatectl` and set persistent timezones via `timedatectl set-timezone` (discovered with `list-timezones`).
- Configure `/etc/chrony.conf` (`server <host> iburst` / `pool <host> iburst`), enable/restart `chronyd.service`, and verify synchronization via `chronyc sources -v` (`^*`, `Reach 377`), `chronyc tracking`, and `timedatectl`.
:::
