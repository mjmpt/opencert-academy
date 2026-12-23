---
id: rhcsa-l-6.1
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-6.1]
lang: en
title: "IPv4 and IPv6 address configuration"
summary: "Configure IPv4 and IPv6 addresses on interfaces with NetworkManager and ip tools, persistently and at runtime."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip manual page (man7.org)"
    checked: 2026-12-11
    expect: ["address", "show"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss manual page (man7.org)"
    checked: 2026-12-11
    expect: ["socket", "statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Network Outage Ticket: Broken Dual-Stack Addressing on Production NIC
After a datacenter VLAN move, a RHEL 10 server lost production reachability. A previous operator ran `ip addr add` interactively, which restored ping temporarily until a reboot wiped it out. You must inspect live kernel addresses and routes, configure persistent static IPv4 (`10.20.0.15/24`, gateway `10.20.0.1`, DNS `10.20.0.53`) and static IPv6 (`2001:db8::15/64`) inside the NetworkManager connection profile `prod`, activate the profile cleanly, and verify dual-stack persistence across reboots.
:::

## Runtime kernel inspection vs persistent NetworkManager profiles

On RHEL 10, **`NetworkManager`** stores persistent keyfile connection profiles under **`/etc/NetworkManager/system-connections/*.nmconnection`**. Never rely on `ip addr add` or `ip route add` alone for permanent configuration: those modify kernel memory only and vanish at reboot.

| Layer | Inspection commands | Persistence |
|---|---|---|
| **Live kernel state** | `ip -br addr`, `ip route`, `ip -6 route` | Runtime only (lost on reboot) |
| **NetworkManager device & profile state** | `nmcli device status`, `nmcli connection show`, `nmcli connection show prod` | Persistent across reboots (when `connection.autoconnect yes`) |

### Setting method and companion properties together

| Protocol family | Static (`manual`) settings | Dynamic (`auto`) settings |
|---|---|---|
| **IPv4** | `ipv4.method manual`, `ipv4.addresses 10.20.0.15/24`, `ipv4.gateway 10.20.0.1`, `ipv4.dns 10.20.0.53` | `ipv4.method auto` (DHCPv4) |
| **IPv6** | `ipv6.method manual`, `ipv6.addresses 2001:db8::15/64`, `ipv6.gateway 2001:db8::1`, `ipv6.dns 2001:db8::53` | `ipv6.method auto` (SLAAC / DHCPv6), `link-local`, or `disabled` |

Use **`+ipv4.addresses`** (with a leading `+`) when **adding** a secondary IP to an existing profile without wiping the primary address, and `-ipv4.addresses` to remove one specific address. Remember that modifying a profile with `nmcli connection modify` writes to disk only: **changes do not take effect on the NIC until you run `nmcli connection up <name>`**.

### Understanding IPv6 link-local vs global scopes

Every IPv6-enabled interface automatically receives a link-local address in `fe80::/10` usable only on the local broadcast segment (requiring `%<iface>` when pinging, e.g., `ping -6 fe80::1%ens192`). Reaching remote subnets requires a **global unicast address** (such as `2001:db8::15/64`) paired with an IPv6 default route (`ip -6 route`).

## Hands-on RHEL 10 SSH lab: configure persistent IPv4 & IPv6 with `nmcli`

Inspect the profile, configure static IPv4 + IPv6 persistently on connection `prod`, and activate it directly at the RHEL 10 console below:

```oca-lab
{
  "id": "rhcsa-l-6-1-nmcli-term",
  "type": "terminal",
  "title": "RHEL 10 Console: Configure Dual-Stack Networking with nmcli",
  "prompt": "Configure static IPv4 and IPv6 on NetworkManager profile 'prod' and activate it (try 'nmcli connection show' or 'ip -br addr' first).",
  "trademark": "Browser-based RHEL 10 bash practice console. Red Hat and Red Hat Enterprise Linux are proprietary products and trademarks of Red Hat, Inc. OpenCert Academy is not affiliated with Red Hat, Inc.",
  "hostTitle": "admin@rhel10: ~ - bash (SSH)",
  "envBadge": "RHEL 10 bash",
  "promptText": "[admin@rhel10 ~]$",
  "cwd": "/home/admin",
  "files": {
    "/etc/NetworkManager/system-connections/prod.nmconnection": "[connection]\nid=prod\ntype=ethernet\ninterface-name=ens192\nautoconnect=true\n"
  },
  "commands": {
    "ip -br addr": "lo               UNKNOWN        127.0.0.1/8 ::1/128\nens192           UP             10.20.0.99/24 fe80::5054:ff:fe12:3456/64",
    "ip addr": "2: ens192: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500\n    inet 10.20.0.99/24 brd 10.20.0.255 scope global ens192\n    inet6 fe80::5054:ff:fe12:3456/64 scope link",
    "ip route": "default via 10.20.0.1 dev ens192 proto static metric 100\n10.20.0.0/24 dev ens192 proto kernel scope link src 10.20.0.15",
    "nmcli connection show": "NAME  UUID                                  TYPE      DEVICE\nprod  8b12a0f4-3c91-4f22-8e1a-1234567890ab  ethernet  ens192",
    "nmcli device status": "DEVICE  TYPE      STATE      CONNECTION\nens192  ethernet  connected  prod",
    "nmcli connection modify": "Updated persistent keyfile /etc/NetworkManager/system-connections/prod.nmconnection.",
    "nmcli con mod": "Updated persistent keyfile /etc/NetworkManager/system-connections/prod.nmconnection.",
    "nmcli connection up": "Connection successfully activated (D-Bus active path: /org/freedesktop/NetworkManager/ActiveConnection/2)",
    "nmcli con up": "Connection successfully activated (D-Bus active path: /org/freedesktop/NetworkManager/ActiveConnection/2)"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Modify connection 'prod' to set static IPv4 address 10.20.0.15/24, gateway 10.20.0.1, and ipv4.method manual.",
      "hint": "Try: sudo nmcli connection modify prod ipv4.addresses 10.20.0.15/24 ipv4.gateway 10.20.0.1 ipv4.method manual",
      "accept": [
        "^(sudo\\s+)?nmcli\\s+con(nection)?\\s+mod(ify)?\\s+prod\\s+.*ipv4\\.addresses\\s+10\\.20\\.0\\.15/24.*ipv4\\.gateway\\s+10\\.20\\.0\\.1.*ipv4\\.method\\s+manual",
        "^(sudo\\s+)?nmcli\\s+con(nection)?\\s+mod(ify)?\\s+prod\\s+.*ipv4\\.method\\s+manual.*ipv4\\.addresses\\s+10\\.20\\.0\\.15/24.*ipv4\\.gateway\\s+10\\.20\\.0\\.1"
      ],
      "success": "Saved static IPv4 address, gateway, and manual method into profile 'prod'.",
      "diagnostics": [
        { "match": "ip\\s+addr\\s+add", "why": "ip addr add is runtime-only and disappears on reboot. Persist it via nmcli connection modify prod ..." },
        { "match": "ipv4\\.addresses\\s+10\\.20\\.0\\.15\\s", "why": "Include the CIDR prefix length (/24): ipv4.addresses 10.20.0.15/24." }
      ]
    },
    {
      "id": "t2",
      "prompt": "Modify connection 'prod' to configure static IPv6 address 2001:db8::15/64 and ipv6.method manual.",
      "hint": "Try: sudo nmcli connection modify prod ipv6.addresses 2001:db8::15/64 ipv6.method manual",
      "accept": [
        "^(sudo\\s+)?nmcli\\s+con(nection)?\\s+mod(ify)?\\s+prod\\s+.*ipv6\\.addresses\\s+2001:db8::15/64.*ipv6\\.method\\s+manual",
        "^(sudo\\s+)?nmcli\\s+con(nection)?\\s+mod(ify)?\\s+prod\\s+.*ipv6\\.method\\s+manual.*ipv6\\.addresses\\s+2001:db8::15/64"
      ],
      "success": "Saved static IPv6 address 2001:db8::15/64 and manual method into profile 'prod'.",
      "diagnostics": [
        { "match": "2001:db8::15\\s", "why": "Include the IPv6 prefix length (/64): ipv6.addresses 2001:db8::15/64." }
      ]
    },
    {
      "id": "t3",
      "prompt": "Activate connection profile 'prod' so both saved IPv4 and IPv6 changes apply to ens192 immediately.",
      "hint": "Try: sudo nmcli connection up prod",
      "accept": [
        "^(sudo\\s+)?nmcli\\s+con(nection)?\\s+up\\s+prod$"
      ],
      "success": "Activated profile 'prod' cleanly on ens192.",
      "diagnostics": [
        { "match": "systemctl\\s+restart\\s+NetworkManager", "why": "Use 'sudo nmcli connection up prod' to reapply the modified profile cleanly without disrupting unrelated interfaces." }
      ]
    }
  ]
}
```

## Proving dual-stack configuration and `nmtui` fallback

In interactive console sessions, `sudo nmtui` offers a quick curses menu over the same NetworkManager keyfiles if you forget a property spelling. Always verify both layers afterward:

```bash
ip -br addr show ens192
ip route show
ip -6 route show
nmcli -f connection.autoconnect,ipv4.method,ipv4.addresses,ipv4.gateway,ipv4.dns,ipv6.method,ipv6.addresses connection show prod
ping -c 2 10.20.0.1
```

:::predict Predict before checking: you run `sudo nmcli connection modify prod ipv4.addresses 10.20.0.15/24 ipv4.method manual` and immediately run `ip addr show ens192`. Why does `ens192` still display the old IP address `10.20.0.99/24`?
`nmcli connection modify` writes the updated settings to `/etc/NetworkManager/system-connections/prod.nmconnection` on disk without applying them live. You must run **`sudo nmcli connection up prod`** to activate the modified profile on the interface immediately.
:::

:::warning Common RHEL networking pitfalls
- **Forgetting the `/prefix` length in `ipv4.addresses` or `ipv6.addresses`**: omitting `/24` or `/64` defaults to `/32` or `/128`, breaking subnet routing.
- **Using `ipv4.addresses` instead of `+ipv4.addresses` when adding a second IP**: without `+`, `nmcli` replaces all existing IPv4 addresses on the profile.
- **Leaving `connection.autoconnect` set to `no`**: the connection works now after `nmcli con up` and comes up disconnected after reboot.
- **Changing an IP over SSH without verifying the gateway**: modifying a remote host's active SSH interface to a wrong subnet locks you out; double-check CIDR and gateway before running `nmcli con up`.
:::

:::exam-lens EX200 objective rhc-6.1 IPv4 & IPv6 checklist
- Inspect live kernel networking (`ip -br addr`, `ip route`, `ip -6 route`, `nmcli device status`).
- Create and modify persistent NetworkManager profiles (`nmcli connection add / modify / up`, `ipv4.*`, `ipv6.*`, `+ipv4.addresses`, `connection.autoconnect yes`, `nmtui`).
- Verify addresses, gateways, DNS, and reboot persistence on both IPv4 and IPv6.
:::
