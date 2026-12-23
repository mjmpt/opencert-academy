---
id: rhcsa-l-6.2
exam: rhcsa
exam_version: "EX200 on Red Hat Enterprise Linux 10 (official exam page read 2026-12-11)"
objective_ids: [rhc-6.2]
lang: en
title: "Hostname resolution"
summary: "Configure hostname resolution through the hostname, /etc/hosts, DNS settings, and the name service switch order."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip manual page (man7.org)"
    checked: 2026-12-11
    expect: ["address", "show"]
  - url: https://www.redhat.com/en/services/training/ex200-red-hat-certified-system-administrator-rhcsa-exam
    title: "RHCSA exam EX200 (Red Hat)"
    checked: 2026-12-11
    expect: ["performance-based", "configurations must persist after reboot"]
  - url: https://docs.redhat.com/en/documentation/red_hat_enterprise_linux/10/html/configuring_and_managing_networking/configuring-the-order-of-dns-servers
    title: "RHEL 10 DNS ordering guide"
    checked: 2026-12-23
    expect:
      - "127.0.0.53"
  - url: https://man7.org/linux/man-pages/man1/getent.1.html
    title: "glibc name-service lookup manual"
    checked: 2026-12-23
    expect:
      - "ahostsv4"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief DNS & Identity Ticket: Misresolved Hostname After Server Relocation
After moving a RHEL 10 application server to a new subnet, remote clients connect by IP but fail by name, and the server resolves its own FQDN `appserver1.example.com` to its retired IP address. On Linux, name resolution flows through four stacked layers: the static hostname, `/etc/hosts`, the glibc Name Service Switch (`/etc/nsswitch.conf`), and NetworkManager-managed DNS servers in `/etc/resolv.conf`. You must repair every layer cleanly and prove resolution with layer-specific tools.
:::

## Setting the persistent static hostname with `hostnamectl`

RHEL tracks three hostname forms, of which the **static hostname** (stored in `/etc/hostname`) is the persistent boot identity:

- **`sudo hostnamectl set-hostname appserver1.example.com`** (or `hostnamectl hostname appserver1.example.com`): writes `/etc/hostname` and updates the live kernel hostname immediately.
- Verify with `hostnamectl` (`Static hostname:`) and `cat /etc/hostname`.
- Avoid running legacy `hostname appserver1.example.com` alone: it updates only the transient in-memory kernel name and reverts on reboot.

## Tracing the Linux name resolution order (`nsswitch.conf`)

When any Linux application resolves a hostname (via `getaddrinfo()`), glibc consults the **`hosts:`** line in **`/etc/nsswitch.conf`** from left to right:

```text
hosts:      files dns myhostname
```

- **`files`** reads the local names in `/etc/hosts`. In this example a successful local lookup can return before the DNS module is reached. NSS actions in brackets can alter the decision to continue.
- **`dns`** uses the resolver's DNS configuration, including nameservers and search domains from `/etc/resolv.conf`. NetworkManager manages this file by default on RHEL and can instead pass DNS settings to a configured resolver backend.
- **`myhostname`** is an optional NSS module that can resolve the local hostname from local addresses. It is consulted here only when the earlier modules have not satisfied the lookup.

### Why `getent hosts` and `dig` can disagree

- **`getent hosts <name>`** uses the exact **glibc NSS pipeline** (`/etc/nsswitch.conf` -> `/etc/hosts` -> DNS) that real applications use.
- **`dig <name>`** and **`host <name>`** query **DNS servers directly**, completely **bypassing `/etc/hosts`**.

If `dig appserver1.example.com` returns the new address `10.20.0.15` while `getent hosts appserver1.example.com` returns `10.10.0.15`, inspect `/etc/hosts` and the active NSS order. A successful local lookup can explain the result. Compare the same address family and resolver backend before attributing the difference to that one file.

## Save host entries and DNS settings

### Cleaning `/etc/hosts`

Keep loopback entries intact and update (or remove stale) local overrides cleanly:

```text
127.0.0.1   localhost localhost.localdomain localhost4 localhost4.localdomain4
::1         localhost localhost.localdomain localhost6 localhost6.localdomain6
10.20.0.15  appserver1.example.com appserver1
```

### Configuring DNS servers and search domains through `nmcli`

Never hand-edit `/etc/resolv.conf` on a NetworkManager-managed host: NetworkManager overwrites `/etc/resolv.conf` automatically whenever a connection activates or DHCP renews. Configure DNS inside the NetworkManager connection profile instead:

```bash
# Set primary and secondary DNS servers plus search domain on profile 'prod'
sudo nmcli connection modify prod ipv4.dns "10.20.0.53 10.20.0.54"
sudo nmcli connection modify prod ipv4.dns-search "example.com"

# If using DHCP (ipv4.method auto) but overriding DHCP-supplied DNS:
# sudo nmcli connection modify prod ipv4.ignore-auto-dns yes

# Apply changes immediately and verify generated /etc/resolv.conf
sudo nmcli connection up prod
cat /etc/resolv.conf
```

## Layer-by-layer verification workflow

```bash
# 1. Confirm persistent static hostname
hostnamectl --static && cat /etc/hostname

# 2. Check NSS lookup order
grep '^hosts:' /etc/nsswitch.conf

# 3. Check full application resolution path (NSS: /etc/hosts -> DNS)
getent hosts appserver1.example.com
getent hosts appserver1

# 4. Query DNS directly (bypasses /etc/hosts)
dig +short appserver1.example.com
dig +short @10.20.0.53 appserver1.example.com
```

When troubleshooting across both IPv4 and IPv6 environments, remember that `getent ahosts appserver1.example.com` returns every resolved IPv4 and IPv6 address returned by glibc NSS, whereas `getent hosts` stops at the first address family match in some configurations. On RHEL 10 systems running `systemd-resolved`, inspect per-link DNS routing and cache state via `resolvectl status` and flush stale negative cache entries with `resolvectl flush-caches`. Always document the static hostname (`/etc/hostname`), any intentional `/etc/hosts` entries, and the NetworkManager profile DNS settings (`nmcli -f ipv4.dns,ipv4.dns-search con show prod`), then confirm both short-name and FQDN lookups still succeed after a full reboot so no transient `hostname` or manual `/etc/resolv.conf` edit slips past verification.

- **Application and DNS queries disagree.** Read the matching line with `grep appserver1 /etc/hosts` and verify whether the files backend can satisfy this request.
- **Resolver settings revert after reboot.** Use `nmcli -f ipv4.dns,ipv4.ignore-auto-dns con show prod` to inspect the saved profile. Confirm the currently active connection before using those values to diagnose the resolver.
- **The hostname reverts after reboot.** Read `/etc/hostname` and compare it with `hostnamectl --static`.
- **The short name fails but the FQDN works.** Check the search domain with `grep '^search' /etc/resolv.conf`; also inspect per-link domains if the host uses a local stub.

## Inspect the resolver path that the application actually uses

The RHEL 10 DNS guide describes how NetworkManager can supply upstream servers to a local resolver. A nameserver line such as `127.0.0.53` can indicate a local systemd-resolved stub. Inspect the active configuration before assuming that local address is the real upstream server. When multiple profiles provide DNS, the backend and profile priority can affect which servers answer different names. Compare the intended interface, search domains, and address family against the resolver data recorded by the runtime.

```console
$ hostnamectl --static
$ getent ahostsv4 app01.example.com
$ nmcli -f GENERAL.CONNECTION,IP4.DNS,IP6.DNS device show ens160
```

The example shows the configured hostname, the IPv4 result from the local NSS path, and the NetworkManager's current DNS view for a named interface. Treat the hostname as a local identity setting. Changing it does not itself publish a DNS record, modify DHCP leases or update other clients' resolvers. If the local lookup differs from a direct DNS query, inspect `/etc/nsswitch.conf` and `/etc/hosts` before editing the network profile. Application lookups can come from sources other than the DNS server a diagnostic utility queried.

After a move, confirm both the canonical name and any aliases the service owner promised. Test from the client that saw the error and keep DNS propagation or local caching in mind when comparing results. Update the network ticket with the resolver backend, active profile and expected answer so a later network restart is verifiable.

Also verify that any new search domain behaves as intended for names without a suffix. A short-name lookup can return a different host if two approved domains contain the same label. Use the full service name for acceptance checks and maintain only the short alias behavior explicitly required by the ticket.

:::predict Predict before checking: on a RHEL 10 server using `ipv4.method auto` (DHCP), you run `nmcli connection modify prod ipv4.dns 10.20.0.53` and `nmcli con up prod`, yet `/etc/resolv.conf` still lists the DHCP server's old DNS IP alongside `10.20.0.53`. Why?
With `ipv4.method auto`, NetworkManager merges DHCP-provided DNS servers unless you explicitly set **`ipv4.ignore-auto-dns yes`** on the connection profile and reactivate it with `nmcli connection up prod`.
:::

:::warning Common RHEL hostname and DNS pitfalls
- **Editing `/etc/resolv.conf` directly**: NetworkManager regenerates `/etc/resolv.conf` on `nmcli con up` or reboot, wiping manual edits.
- **Using `dig` alone to verify `/etc/hosts` changes**: `dig` ignores `/etc/hosts` completely; always test local overrides with **`getent hosts <name>`**.
- **Leaving stale IP entries in `/etc/hosts` after subnet migrations**: because `files` precedes `dns` in `/etc/nsswitch.conf`, old `/etc/hosts` lines silently override authoritative DNS.
- **Deleting the `127.0.0.1 localhost` line**: breaks local daemons, mail queues, and Kerberos/TLS loopback checks.
:::

:::exam-lens EX200 objective rhc-6.2 hostname resolution checklist
- Set and verify persistent static hostnames with `hostnamectl set-hostname` and `/etc/hostname`.
- Manage `/etc/hosts` overrides and read `/etc/nsswitch.conf` (`hosts: files dns myhostname`).
- Configure persistent DNS servers (`ipv4.dns`, `ipv4.dns-search`, `ipv4.ignore-auto-dns`) through `nmcli connection modify` + `up`, and test NSS (`getent hosts`) separately from raw DNS (`dig` / `host`).
:::
