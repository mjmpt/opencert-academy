---
id: rhcsa-l-8.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-8.1]
lang: en
title: "Firewalld zones, services, and persistent rules"
summary: "Restrict network access using firewalld and firewall-cmd with zones, services, runtime and permanent configuration."
origin: ai-draft
sources:
  - url: https://firewalld.org/documentation/man-pages/firewall-cmd.html
    title: "firewall-cmd manual (firewalld.org)"
    checked: 2026-12-11
    expect: ["manage the runtime and permanent configurations", "Print default zone"]
  - url: https://firewalld.org/documentation/man-pages/firewalld.zone.html
    title: "firewalld.zone manual (firewalld.org)"
    checked: 2026-12-11
    expect: ["A firewalld zone configuration file contains", "firewalld.zone"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/configuring_firewalls_and_packet_filters/using-and-configuring-firewalld
    title: "RHEL 10 firewalld zone and service administration"
    checked: 2026-12-23
    expect:
      - "review the default zone configuration"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Host Firewall Hardening Ticket: HTTPS Office Access & Jump-Host-Only SSH
A RHEL 10 production server must expose HTTPS (`443/tcp`) to the office subnet, restrict SSH (`22/tcp`) exclusively to jump host `10.20.0.10`, and drop unsolicited ports across reboots. Right now the host uses default `public` rules allowing SSH from anywhere. You must assign the active interface cleanly to the `internal` zone, allow `https` permanently, add a source-scoped **rich rule** for SSH, reload `firewalld`, and verify both runtime and permanent state.
:::

## How `firewalld` zones, services, and runtime vs permanent configs work

On RHEL 10, **`firewalld`** manages kernel **`nftables`** rules dynamically through **zones** (trust profiles such as `public`, `internal`, `dmz`, `work`, `home`, `trusted`, `block`, and `drop`):

- **Packet zone selection order**:
  1. A matching source binding can select the packet's zone. Verify the actual architecture and zone priorities when multiple definitions can match.
  2. Otherwise, the zone bound to the **incoming network interface** applies.
  3. Otherwise, the system **default zone** (`firewall-cmd --get-default-zone`, usually `public`) applies.
- **Runtime vs Permanent configuration**:
  - Commands **without** `--permanent` modify **runtime** memory immediately and **vanish** on `--reload` or reboot.
  - Commands **with** `--permanent` write XML files under `/etc/firewalld/zones/` and **do not take effect live** until you run **`firewall-cmd --reload`** (or reboot).
  - Alternatively, you can test live rules first and persist all working runtime rules with `firewall-cmd --runtime-to-permanent`.

### Services, raw ports, and Rich Rules

| Firewalld mechanism | Syntax example | Best use |
|---|---|---|
| **Named service** | `--permanent --zone=internal --add-service=https` | Standard protocols defined in `/usr/lib/firewalld/services/*.xml` |
| **Explicit port/proto** | `--permanent --zone=internal --add-port=8081/tcp` | Custom application TCP/UDP ports |
| **Rich rule** | `--permanent --zone=internal --add-rich-rule='rule family="ipv4" source address="10.20.0.10" service name="ssh" accept'` | Source-IP restrictions, logging, rate limits, port forwarding, explicit drop/reject |

For **interface-to-zone persistence**, bind the zone inside the NetworkManager connection profile (`nmcli connection modify prod connection.zone internal && nmcli connection up prod`) or via `firewall-cmd --permanent --zone=internal --change-interface=ens192`.

## Hands-on RHEL 10 SSH lab: configure persistent `firewalld` rules

Open `https`, add the jump-host SSH rich rule permanently in the `internal` zone, and reload `firewalld` in the simulated RHEL 10 console. The fixture has no broad SSH service on the selected zone. On an existing host, audit that prerequisite before treating the rule as an exclusive allow.

```oca-lab
{
  "id": "rhcsa-l-8-1-firewalld-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Configure Persistent firewalld Service & Rich Rule",
  "prompt": "Apply the permanent HTTPS service, jump-host SSH rich rule, and reload firewalld (try 'firewall-cmd --get-active-zones' first).",
  "trademark": "Simulated Red Hat Enterprise Linux terminal. Red Hat and Red Hat Enterprise Linux are trademarks of Red Hat, Inc. OpenCert Academy is independent.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 simulation",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "welcome": "RHEL 10 simulation. Apply the permanent HTTPS service, jump-host SSH rich rule, and reload firewalld (try 'firewall-cmd --get-active-zones' first).",
  "files": {
    "/etc/firewalld/zones/internal.xml": "<zone>\n  <short>Internal</short>\n  <service name=\"cockpit\"/>\n</zone>\n"
  },
  "commands": {
    "firewall-cmd --get-active-zones": "internal\n  interfaces: ens192",
    "firewall-cmd --get-default-zone": "public",
    "firewall-cmd --permanent --zone=internal --add-service": "success",
    "firewall-cmd --permanent --zone=internal --add-rich-rule": "success",
    "firewall-cmd --reload": "success",
    "firewall-cmd --zone=internal --list-all": "internal (active)\n  target: default\n  interfaces: ens192\n  services: cockpit https\n  ports:\n  rich rules:\n\trule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept",
    "firewall-cmd --permanent --zone=internal --add-service=https": "success",
    "firewall-cmd --permanent --add-service=https --zone=internal": "success",
    "firewall-cmd --zone=internal --permanent --add-service=https": "success",
    "firewall-cmd --zone=internal --add-service=https --permanent": "success",
    "firewall-cmd --add-service=https --permanent --zone=internal": "success",
    "firewall-cmd --add-service=https --zone=internal --permanent": "success",
    "firewall-cmd --permanent --zone=internal --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept": "success",
    "firewall-cmd --permanent --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --zone=internal": "success",
    "firewall-cmd --zone=internal --permanent --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept": "success",
    "firewall-cmd --zone=internal --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --permanent": "success",
    "firewall-cmd --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --permanent --zone=internal": "success",
    "firewall-cmd --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --zone=internal --permanent": "success",
    "sudo firewall-cmd --get-active-zones": "internal\n  interfaces: ens192",
    "sudo firewall-cmd --get-default-zone": "public",
    "sudo firewall-cmd --permanent --zone=internal --add-service": "success",
    "sudo firewall-cmd --permanent --zone=internal --add-rich-rule": "success",
    "sudo firewall-cmd --reload": "success",
    "sudo firewall-cmd --zone=internal --list-all": "internal (active)\n  target: default\n  interfaces: ens192\n  services: cockpit https\n  ports:\n  rich rules:\n\trule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept",
    "sudo firewall-cmd --permanent --zone=internal --add-service=https": "success",
    "sudo firewall-cmd --permanent --add-service=https --zone=internal": "success",
    "sudo firewall-cmd --zone=internal --permanent --add-service=https": "success",
    "sudo firewall-cmd --zone=internal --add-service=https --permanent": "success",
    "sudo firewall-cmd --add-service=https --permanent --zone=internal": "success",
    "sudo firewall-cmd --add-service=https --zone=internal --permanent": "success",
    "sudo firewall-cmd --permanent --zone=internal --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept": "success",
    "sudo firewall-cmd --permanent --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --zone=internal": "success",
    "sudo firewall-cmd --zone=internal --permanent --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept": "success",
    "sudo firewall-cmd --zone=internal --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --permanent": "success",
    "sudo firewall-cmd --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --permanent --zone=internal": "success",
    "sudo firewall-cmd --add-rich-rule=rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept --zone=internal --permanent": "success"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Permanently allow the https service in the internal zone.",
      "hint": "Try: sudo firewall-cmd --permanent --zone=internal --add-service=https",
      "accept": [
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-permanent\\s+\\-\\-zone=internal\\s+\\-\\-add\\-service=https$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-permanent\\s+\\-\\-add\\-service=https\\s+\\-\\-zone=internal$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-zone=internal\\s+\\-\\-permanent\\s+\\-\\-add\\-service=https$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-zone=internal\\s+\\-\\-add\\-service=https\\s+\\-\\-permanent$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-add\\-service=https\\s+\\-\\-permanent\\s+\\-\\-zone=internal$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-add\\-service=https\\s+\\-\\-zone=internal\\s+\\-\\-permanent$"
      ],
      "success": "Wrote permanent https service rule to /etc/firewalld/zones/internal.xml.",
      "diagnostics": [
        {
          "match": "firewall-cmd\\s+--zone=internal\\s+--add-service=https$",
          "why": "Include --permanent so the rule survives reload and reboot."
        },
        {
          "match": "firewall-cmd\\s+--add-service=https$",
          "why": "Specify both --permanent and --zone=internal so the rule lands in the right zone permanently."
        }
      ]
    },
    {
      "id": "t2",
      "prompt": "Add a permanent rich rule in zone internal accepting service ssh from IPv4 source 10.20.0.10.",
      "hint": "Try: sudo firewall-cmd --permanent --zone=internal --add-rich-rule='rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept'",
      "accept": [
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-permanent\\s+\\-\\-zone=internal\\s+\\-\\-add\\-rich\\-rule='rule\\s+family=\"ipv4\"\\s+source\\s+address=\"10\\.20\\.0\\.10\"\\s+service\\s+name=\"ssh\"\\s+accept'$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-permanent\\s+\\-\\-add\\-rich\\-rule='rule\\s+family=\"ipv4\"\\s+source\\s+address=\"10\\.20\\.0\\.10\"\\s+service\\s+name=\"ssh\"\\s+accept'\\s+\\-\\-zone=internal$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-zone=internal\\s+\\-\\-permanent\\s+\\-\\-add\\-rich\\-rule='rule\\s+family=\"ipv4\"\\s+source\\s+address=\"10\\.20\\.0\\.10\"\\s+service\\s+name=\"ssh\"\\s+accept'$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-zone=internal\\s+\\-\\-add\\-rich\\-rule='rule\\s+family=\"ipv4\"\\s+source\\s+address=\"10\\.20\\.0\\.10\"\\s+service\\s+name=\"ssh\"\\s+accept'\\s+\\-\\-permanent$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-add\\-rich\\-rule='rule\\s+family=\"ipv4\"\\s+source\\s+address=\"10\\.20\\.0\\.10\"\\s+service\\s+name=\"ssh\"\\s+accept'\\s+\\-\\-permanent\\s+\\-\\-zone=internal$",
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-add\\-rich\\-rule='rule\\s+family=\"ipv4\"\\s+source\\s+address=\"10\\.20\\.0\\.10\"\\s+service\\s+name=\"ssh\"\\s+accept'\\s+\\-\\-zone=internal\\s+\\-\\-permanent$"
      ],
      "success": "Recorded the source-restricted SSH rich rule permanently in zone internal.",
      "diagnostics": [
        {
          "match": "--add-service=ssh",
          "why": "--add-service=ssh opens SSH to every IP in the zone. Use --add-rich-rule with source address=\"10.20.0.10\"."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Reload firewalld so both permanent rules become active in the runtime ruleset.",
      "hint": "Try: sudo firewall-cmd --reload",
      "accept": [
        "^(?:sudo\\s+)?firewall\\-cmd\\s+\\-\\-reload$"
      ],
      "success": "Reloaded firewalld: https and jump-host SSH rich rule are now live and boot-persistent.",
      "diagnostics": [
        {
          "match": "systemctl\\s+restart\\s+firewalld",
          "why": "Prefer 'sudo firewall-cmd --reload' to load permanent rules cleanly without dropping stateful connections."
        }
      ]
    }
  ]
}
```

## Verifying active zones, services, ports, and rich rules

Always inspect **both** active zones and the full `--list-all` output (which exposes services, ports, sources, and rich rules together, unlike `--list-services` alone):

```bash
sudo systemctl is-enabled firewalld
sudo firewall-cmd --get-active-zones
sudo firewall-cmd --zone=internal --list-all
sudo firewall-cmd --zone=internal --list-all --permanent
```

Remove the broad default `ssh` service from `internal` (`sudo firewall-cmd --permanent --zone=internal --remove-service=ssh && sudo firewall-cmd --reload`) once the jump-host rich rule is confirmed working, so only `10.20.0.10` can reach TCP 22. Before testing a risky SSH firewall lock-down remotely, keep an active administrative shell open (or verify jump-host connectivity from a second terminal) because `firewalld` permits established connections briefly while new TCP handshakes test the exact updated `nftables` rules immediately. Confirm `systemctl is-enabled firewalld` returns `enabled` so the hardened zone survives reboot.

## Prove that a narrow SSH allow is the only applicable allowance

The RHEL 10 firewalld guide advises reviewing the default zone configuration and its enabled services. A rich accept matching the jump host does not remove a broad `ssh` service that is already accepted in that zone. A default zone, source binding, or inter-zone policy can independently allow the same connection. Start by confirming which zone receives the client's actual address and which policy accepts the packet.

```console
$ firewall-cmd --get-active-zones
$ firewall-cmd --zone=internal --list-all
$ firewall-cmd --permanent --zone=internal --query-service=ssh
$ firewall-cmd --permanent --zone=internal --list-rich-rules
```

A positive broad service query means the restricted rich rule by itself will not establish the requested exclusive access. Plan the explicit removal of the broad service only after the narrow management path is prepared and independently verified, with an approved alternate console available. If a separate rule or policy matches SSH traffic, review the use and owner before removing it. In this example the IPv4 source address is the documented jump host of the teaching topology. Review the separate IPv6 policy and the address observed at the firewall if the path includes a proxy or translating router.

Test the saved zone before reload and record any runtime-only rule that someone else is using. Reload replaces the live rules with the current persistent view, which can discard an unrelated temporary exception. Avoid copying all active rules into permanent storage when they include emergency allowances or temporary test rules. A particular service configuration should move from temporary to persistent only after review and a test from the intended client.

After the reload, initiate new connections from authorized test origins. An established management connection can stay up through a normal reload and does not prove that the new rules admit another connection. Test both a fresh jump-host login and a new connection from an approved client expected to be denied. Compare the selected address family, interface, listener and destination for both checks. A timeout is not conclusive if the service never listened on that address. Keep the alternate management channel until the independent positive and negative checks pass.

For HTTPS, a zone-wide named service may be appropriate for the office subnet bound to that zone. Confirm which interfaces and sources share its policy before assuming the scope is limited to the intended office. Document the previous zone bindings, exact allowed service and tested client locations. Recheck the live and persistent zone after the approved persistence test. This produces separate evidence for reachability and policy rather than reporting completion based on a single rule listing.

:::predict Predict before checking: you run `sudo firewall-cmd --permanent --zone=public --add-port=8080/tcp`, test `curl http://server1:8080` from another host, and get `No route to host`. Why did the permanent rule not allow traffic?
Adding `--permanent` updates `/etc/firewalld/zones/public.xml` on disk without touching the live `nftables` runtime rules. You must run **`sudo firewall-cmd --reload`** before permanent rules activate.
:::

:::warning Common `firewalld` administration pitfalls
- **Adding runtime rules without `--permanent`**: rules pass immediate tests and disappear completely on `--reload` or EX200 grading reboot.
- **Adding `--permanent` rules without `--reload`**: rules stay dormant on disk and fail immediate connectivity checks.
- **Editing the `public` zone when `ens192` is bound to `internal`**: always run `firewall-cmd --get-active-zones` first to confirm which zone actually owns the interface.
- **Opening a custom port in `firewalld` while SELinux blocks the daemon from binding that port**: custom ports require **both** `firewall-cmd` and `semanage port` (covered in the SELinux lesson).
:::

:::exam-lens EX200 objective rhc-8.1 firewalld checklist
- Inspect active and default zones (`--get-active-zones`, `--get-default-zone`, `--list-all`) and bind zones persistently via NetworkManager (`connection.zone`) or `--permanent --change-interface`.
- Add/remove services (`--add-service`), ports (`--add-port=8081/tcp`), sources (`--add-source`), and **rich rules** (`--add-rich-rule`) using `--permanent` + `--reload`.
- Verify both runtime and `--permanent` outputs and confirm `firewalld.service` is enabled.
:::
