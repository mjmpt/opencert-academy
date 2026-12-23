---
id: lfcs-l-009
exam: lfcs
exam_version: No version identifier published on the current official pages checked
objective_ids:
- lfcs-networking-1
lang: en
title: Restore predictable addressing and name resolution
summary: Diagnose a server with working link state but incorrect addressing, routes, or DNS, then make the repair
  persistent through its network manager.
origin: ai-draft
sources:
- url: https://www.networkmanager.dev/docs/api/latest/nm-settings-nmcli.html
  title: NetworkManager nm-settings-nmcli reference
  checked: 2026-12-13
  expect:
  - Enables the configuration of static IPv4 addresses on the interface
  - automatically configured name servers and search domains are ignored
- url: https://freedesktop.org/software/systemd/man/latest/resolved.conf.html
  title: systemd-resolved configuration
  checked: 2026-12-13
  expect:
  - systemd-resolved will read /etc/hosts
  - per-link DNS servers
- url: https://www.freedesktop.org/software/systemd/man/257/resolvectl.html
  title: "resolvectl manual, systemd 257"
  checked: '2026-12-23'
  expect:
  - "global and per-link DNS settings"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief A new address and stale DNS
A small medical billing office moves an application server to a reserved address after a switch replacement. The server can reach its gateway, but staff cannot resolve the internal application name, and a reboot returns the old DHCP lease. You have console access and must identify which layer is wrong before changing the persistent profile.
:::

## Live addressing, routes and resolver configuration

### Separate the layers

An interface can be administratively up without having a usable address. An address can be valid while the route table sends off-subnet traffic to the wrong gateway. IP connectivity can work while DNS fails. Test these separately instead of treating “the network is down” as a single condition.

Start with `ip link` and `ip address`. The first reports interface state and link properties; the second shows assigned addresses and prefix lengths. A prefix length defines which destinations are on-link. For example, `192.0.2.34/24` treats `192.0.2.0` through `192.0.2.255` as the local subnet. A mistaken `/16` changes the host's route decision for many destinations.

Use `ip route` to inspect the kernel routing table. A default route is used when no more specific route matches. Confirm its next hop is reachable on the connected network. A route displayed in the table is not proof that the upstream router has a working path; it only describes the local forwarding decision.

### Address assignment and persistence

Linux hosts commonly receive addresses dynamically or use a static address. Dynamic Host Configuration Protocol (DHCP) can supply an address, prefix, gateway, DNS servers, and search domains. A static setup must provide the values that the local design requires. NetworkManager's `ipv4.method` value `auto` enables automatic IPv4 configuration. `manual` enables static configuration and requires at least one address and prefix. The profile, rather than a temporary `ip address add` command, is normally the persistent source of truth on a NetworkManager host.

Do not assume that every Linux system uses NetworkManager. Some hosts use systemd-networkd, distribution-specific configuration, or another manager. Determine the active owner before editing files. Two services attempting to configure the same interface can overwrite or race with each other. Check `systemctl is-active NetworkManager` and `systemctl is-active systemd-networkd` where appropriate, and inspect `nmcli device status` if NetworkManager is active.

IPv6 is a separate address family. A host may receive a link-local address automatically and also obtain global addressing through Router Advertisements or DHCPv6, depending on network policy and client configuration. An IPv6 link-local address is useful on its local link, but it does not replace a routable address for reaching remote networks. Check `ip -6 address` and `ip -6 route` independently from IPv4. Avoid disabling IPv6 as a first response to an IPv4 problem.

### Name resolution is not routing

A resolver translates names into addresses. `/etc/hosts` can provide local static mappings. DNS servers answer queries for names in their zones, while a search domain can help qualify a single-label name. The resolver configuration path depends on the system. On a system using systemd-resolved, `/etc/resolv.conf` may point to a stub resolver, while per-link DNS data is maintained by resolved and its network manager integration. Reading that file alone may not reveal every effective per-link setting.

Use `getent ahosts app.internal.example` to exercise the system name service path that applications generally use. Compare it with `resolvectl status` on systems running systemd-resolved. Test an IP address separately with `ping` or `ip route get`. A successful ping to a known address plus a failed lookup points toward resolution, while both failing may indicate addressing, routing, firewall, or remote service trouble. ICMP can be filtered, so treat a failed ping as evidence rather than a definitive diagnosis.

Search domains can create surprising results. A short name such as `app` may be tried as `app.office.example`, depending on resolver configuration. Fully qualified names reduce ambiguity during diagnosis. Never “fix” a name resolution symptom by hard-coding an address into `/etc/hosts` unless the intended design calls for a local static mapping. Such an entry can hide a DNS repair and become stale.

### Compare repair methods

| Method | Best fit | Persistence and caution |
| --- | --- | --- |
| DHCP through the active manager | Addressing is centrally assigned | The manager renews configuration; check which DHCP options were received |
| NetworkManager profile with `manual` | A host needs a planned static address | Store address, prefix, gateway, and DNS in the profile; verify no address conflict |
| `ip address` or `ip route` command | A short diagnostic or temporary change | Runtime-only changes may disappear on reconnect or reboot |
| `/etc/hosts` entry | A deliberate small local override | Local to one host and easy to leave stale; does not repair DNS service |

## Validate the branch network profile

A help-desk ticket says the server `ledger01` should use `192.0.2.45/24`, gateway `192.0.2.1`, and resolver `192.0.2.53`. The sample profile is named `Wired connection 1`. First record current state and confirm the interface name. Do not copy these documentation addresses into a production network; they are reserved examples.

```text
nmcli device status
nmcli connection show
ip -4 address
ip -4 route
ip -6 address
ip -6 route
resolvectl status
```

If the correct profile is managed by NetworkManager, configure the intended values in that profile. A connection change may briefly interrupt remote access. Use an out-of-band console or an approved maintenance window before activating it on a remote server.

```text
sudo nmcli connection modify "Wired connection 1" \
  ipv4.method manual \
  ipv4.addresses 192.0.2.45/24 \
  ipv4.gateway 192.0.2.1 \
  ipv4.dns 192.0.2.53 \
  ipv4.ignore-auto-dns yes
sudo nmcli connection up "Wired connection 1"
```

The `ignore-auto-dns` setting prevents DNS data supplied automatically from being combined with the explicit resolver list when IPv4 method is automatic. In this example the method is manual, but being explicit about the profile's DNS intent makes review clearer. Confirm that the command changed the intended connection, not a similarly named inactive profile.

Check the resulting state at each layer:

```text
ip -4 address show dev enp1s0
ip -4 route
ip route get 198.51.100.20
getent ahosts ledger.internal.example
resolvectl status
```

The interface name in the first command is an example; substitute the name reported by `nmcli device status`. Confirm the prefix and gateway. Confirm that the route lookup chooses the expected next hop. Confirm the resolver and lookup using the fully qualified internal name. If the address works but the name does not, examine DNS reachability, search domains, resolver integration, and zone records rather than changing the default route.

For an IPv6-only symptom, use the same staged approach with `ip -6 address`, `ip -6 route`, and a resolver test. Router Advertisement behavior and DHCPv6 behavior are not interchangeable. Preserve the network's intended IPv6 method; do not add a guessed gateway or public DNS server simply to make a local test pass.

On a host running systemd-resolved, systemd 257 documents `resolvectl status LINK` for inspecting DNS settings specific to a link. Use it after profile activation to check which DNS server and routing domain reached the resolver. A routing domain prefixed by `~` controls DNS query routing without adding a suffix to short name lookups. A host whose resolver is managed by another service needs that service's inspection tool. The terminal exercise uses simulated interface settings.

```oca-lab
{
  "id": "lfcs-009-branch",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Inspect DNS for the changed interface",
  "prompt": "Read-only terminal simulation with a short excerpt of the resolver status.",
  "promptText": "[learner@branch ~]$",
  "hostTitle": "learner@branch:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation with a short excerpt of the resolver status.",
  "tasks": [
    {
      "id": "link-dns",
      "prompt": "Display systemd-resolved status for enp1s0.",
      "hint": "Run resolvectl status with the interface name.",
      "accept": [
        "^resolvectl\\s+status\\s+enp1s0$"
      ]
    }
  ],
  "commands": {
    "resolvectl status enp1s0": "Link 2 (enp1s0)\n    Current DNS Server: 192.0.2.53\n           DNS Servers: 192.0.2.53\n            DNS Domain: ~example.test"
  }
}
```

## Profile activation and resolver risks

- **Changing the live address before checking the manager.** Identify the owner of the interface and change its persistent profile.
- **Treating a DNS failure as an IP failure.** Test an address, route, and name separately.
- **Assuming the default route is the only route that matters.** A more specific route may direct the target elsewhere.
- **Using a short hostname during diagnosis.** Test a fully qualified name to avoid search-list ambiguity.
- **Editing `/etc/resolv.conf` on a managed system.** Inspect the resolver integration first; a generated file may be replaced.
- **Disabling IPv6 to silence an unrelated error.** Inspect IPv6 addresses and routes on their own merits.

:::exam-lens Address, route and lookup decisions
- Distinguish interface state, address assignment, routing, and name resolution.
- Choose dynamic or static configuration based on the stated network requirement.
- Recognize why a runtime address command may not survive reconnection.
- Diagnose IPv4 and IPv6 independently while preserving the configured method.
- Validate resolver behavior through the system's actual name service path.
:::

## Prove the branch host is reachable

- Verify the active network manager before editing configuration.
- Inspect addresses and routes separately for IPv4 and IPv6.
- A valid address does not prove that the default route or DNS is correct.
- Keep persistent configuration in the manager that owns the interface.
- Use fully qualified names and test system resolution as applications do.
