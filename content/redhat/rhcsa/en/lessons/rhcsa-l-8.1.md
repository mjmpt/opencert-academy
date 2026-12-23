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
  1. If a zone matches the packet's **source IP/CIDR** (`--add-source`), that zone wins immediately.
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

Open `https`, add the jump-host SSH rich rule permanently in the `internal` zone, and reload `firewalld` right at the RHEL 10 prompt:

```oca-lab
{
  "id": "rhcsa-l-8-1-firewalld-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Configure Persistent firewalld Service & Rich Rule",
  "prompt": "Apply the permanent HTTPS service, jump-host SSH rich rule, and reload firewalld (try 'firewall-cmd --get-active-zones' first).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/etc/firewalld/zones/internal.xml": "<zone>\n  <short>Internal</short>\n  <service name=\"cockpit\"/>\n</zone>\n"
  },
  "commands": {
    "firewall-cmd --get-active-zones": "internal\n  interfaces: ens192",
    "firewall-cmd --get-default-zone": "public",
    "firewall-cmd --permanent --zone=internal --add-service": "success",
    "firewall-cmd --permanent --zone=internal --add-rich-rule": "success",
    "firewall-cmd --reload": "success",
    "firewall-cmd --zone=internal --list-all": "internal (active)\n  target: default\n  interfaces: ens192\n  services: cockpit https\n  ports:\n  rich rules:\n\trule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Permanently allow the https service in the internal zone.",
      "hint": "Try: sudo firewall-cmd --permanent --zone=internal --add-service=https",
      "accept": [
        "^(sudo\\s+)?firewall-cmd\\s+.*--permanent.*--zone=internal.*--add-service=https",
        "^(sudo\\s+)?firewall-cmd\\s+.*--zone=internal.*--permanent.*--add-service=https",
        "^(sudo\\s+)?firewall-cmd\\s+.*--permanent.*--add-service=https.*--zone=internal"
      ],
      "success": "Wrote permanent https service rule to /etc/firewalld/zones/internal.xml.",
      "diagnostics": [
        { "match": "firewall-cmd\\s+--zone=internal\\s+--add-service=https$", "why": "Include --permanent so the rule survives reload and reboot." },
        { "match": "firewall-cmd\\s+--add-service=https$", "why": "Specify both --permanent and --zone=internal so the rule lands in the right zone permanently." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Add a permanent rich rule in zone internal accepting service ssh from IPv4 source 10.20.0.10.",
      "hint": "Try: sudo firewall-cmd --permanent --zone=internal --add-rich-rule='rule family=\"ipv4\" source address=\"10.20.0.10\" service name=\"ssh\" accept'",
      "accept": [
        "^(sudo\\s+)?firewall-cmd\\s+.*--permanent.*--zone=internal.*--add-rich-rule=.*10\\.20\\.0\\.10.*ssh.*accept",
        "^(sudo\\s+)?firewall-cmd\\s+.*--zone=internal.*--permanent.*--add-rich-rule=.*10\\.20\\.0\\.10.*ssh.*accept"
      ],
      "success": "Recorded the source-restricted SSH rich rule permanently in zone internal.",
      "diagnostics": [
        { "match": "--add-service=ssh", "why": "--add-service=ssh opens SSH to every IP in the zone. Use --add-rich-rule with source address=\"10.20.0.10\"." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Reload firewalld so both permanent rules become active in the runtime ruleset.",
      "hint": "Try: sudo firewall-cmd --reload",
      "accept": [
        "^(sudo\\s+)?firewall-cmd\\s+--reload$"
      ],
      "success": "Reloaded firewalld: https and jump-host SSH rich rule are now live and boot-persistent.",
      "diagnostics": [
        { "match": "systemctl\\s+restart\\s+firewalld", "why": "Prefer 'sudo firewall-cmd --reload' to load permanent rules cleanly without dropping stateful connections." }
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
