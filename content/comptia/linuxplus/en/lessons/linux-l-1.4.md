---
id: linux-l-1.4
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-1.4]
lang: en
title: "Network services and configuration on a Linux server"
summary: "Configure interfaces and addresses, read routes and DNS settings, and verify server services with ss, ip, and configuration files."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip manual page (man7.org)"
    checked: 2026-12-09
    expect: ["address", "show"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss manual page (man7.org)"
    checked: 2026-12-09
    expect: ["socket", "statistics"]
  - url: https://man7.org/linux/man-pages/man1/curl.1.html
    title: "curl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["URL"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html#FILTER
    title: "iproute2 ss socket filter expressions"
    checked: 2026-12-23
    expect:
      - "sport"
  - url: https://manpages.ubuntu.com/manpages/noble/man8/netplan-try.8.html
    title: "Netplan try reference"
    checked: 2026-12-23
    expect:
      - "make sure to verify if the network configuration has in fact been reverted"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A rebuilt service is only reachable locally
A server rebuild passes its local health checks, yet users on another subnet cannot reach the application. The engineer can ping the gateway from the server and can load the application locally with curl, but remote tests time out. The ticket asks for the interface address and prefix, the default route, the DNS resolver setting, and proof that the application is listening on the expected address rather than only on loopback. A firewall change window is scheduled later that week, so the network notes must separate addressing problems from filtering problems before anyone opens a port.
:::

## Addresses, routes, resolvers and listeners

### Addressing and name lookup

**Interfaces and addresses**: A network interface such as ens160 or eth0 carries one or more layer 3 addresses, each written as an address with a prefix length such as 192.0.2.10/24. The prefix defines which addresses are on link and reached directly, and ip address shows the configured state without interpretation. Read the address and prefix together from ip address output.

**Default route and gateway**: The default route points to the gateway that forwards traffic for destinations outside the local subnet. ip route shows the route table, and a missing default route produces exactly the symptom in this ticket: local access works while remote access fails. Check ip route default before blaming the application.

**DNS resolution**: Clients resolve names through resolvers listed in /etc/resolv.conf, often managed by systemd-resolved, NetworkManager, or netplan depending on the distribution. A correct address with a wrong resolver fails by name while succeeding by IP address, which is a useful diagnostic split. Test by name and by IP address to isolate DNS.

| Check | Command | Healthy sign |
|---|---|---|
| Address | ip -brief address | Expected address and prefix on interface |
| Route | ip route | default via gateway on interface |
| DNS | cat /etc/resolv.conf | Reachable resolver listed |
| Listener | ss -tlnp | Bound address matches design |

### Socket bindings and application checks

**Listening sockets**: A server proves it is ready by binding a socket to an address and port, shown by ss -tlnp. Binding to 127.0.0.1 serves only local clients, while 0.0.0.0 or a specific interface address serves network clients, subject to firewall rules. Use ss -tlnp to state the bound address, not only the port.

**Configuration persistence**: Modern distributions persist network settings through netplan YAML on Ubuntu, NetworkManager keyfiles, or ifcfg style files on RHEL family systems, and the renderer or service in use must match the files present. Editing a file for a network manager that is not running has no effect. Name the active network manager before editing its files.

**Address assignment**: Addresses arrive statically from configuration or dynamically from DHCP, and the source matters during troubleshooting because a DHCP lease can change or expire. ip address timestamps and journal messages from the network service show when an address was obtained. Ask whether the address is static or leased before assuming it persists.

## Locate the bind fault before editing the network

Run these checks in order on the rebuilt server. Each command answers one layer of the ticket, and together they separate addressing, routing, naming, listening, and application response.

```bash
ip -brief address
ip route
cat /etc/resolv.conf
ss -tlnp | grep -E 'State|8080'
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/health
```

The brief address view confirms the interface holds 192.0.2.10/24, the route table shows the default path through the gateway, and the server resolver file gives a view of its naming configuration. The ss output is the decisive line for remote access: if the application listens only on 127.0.0.1 port 8080, local curl succeeds exactly as reported while remote clients cannot connect at all, and no firewall change will fix a loopback bind. If ss shows 0.0.0.0 or the interface address, attention moves to the gateway and firewall layers. A status code from local curl proves that an HTTP server answered. Check whether the status is the expected successful response and whether it came from the intended application. Recording the bound address in the ticket prevents a common wasted cycle in which a port is opened repeatedly while the service still listens on loopback.

### Separate the specific socket from the address configuration

The iproute2 `ss` filter language lets you ask about the listening socket directly, without matching unrelated text containing the port number. The terminal exercise uses a simulated IPv4 socket with loopback scope. Once you identify that binding, ask the application's owner which address and exposure the service should use. Confirm the scope before changing a firewall or an application listener. For example, an external API should use a documented service address, and an API fronted by a local reverse proxy may legitimately keep its loopback listener.

```console
$ ss -ltn 'sport = :8080'
```

If the route or interface really needs changing and Netplan manages the host, read the current YAML configuration and the selected renderer before applying any edits. Netplan's `try` workflow temporarily applies the proposed configuration and asks for confirmation within a timeout. Its own documentation warns that a cancellation or timeout can leave some configuration unreverted. Keep console access, verify the on-disk files and current routes after cancelling, and only confirm a staged change after testing management connectivity.

For endpoint verification, use a test client on the same approved network as the affected user. Check the service's name with the client's actual resolver, then make an allowed request and inspect the returned status code. The local test can be successful while the external request takes a different virtual host or reaches a stale address. Record both test origins and the expected service address. When the loopback binding is intentional, test the reverse proxy's documented client URL and inspect its backend connection before considering changes to address assignment.

```oca-lab
{
  "id": "linuxplus-1-4-service-bind",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Identify which address owns port 8080",
  "prompt": "Read-only terminal simulation of an IPv4 service bound to loopback.",
  "promptText": "[learner@service-bind ~]$",
  "hostTitle": "learner@service-bind:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation of an IPv4 service bound to loopback.",
  "commands": {
    "ss -ltn sport = :8080": "State  Recv-Q Send-Q Local Address:Port Peer Address:Port\nLISTEN 0      128        127.0.0.1:8080      0.0.0.0:*"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Filter listening TCP sockets by local port 8080.",
      "hint": "Use ss -ltn followed by the quoted sport filter shown above.",
      "accept": [
        "^ss\\s+\\-ltn\\s+'sport\\s+=\\s+:8080'$"
      ]
    }
  ]
}
```

## Bind address and resolver evidence mistakes

- **Checking only the port number in ss output.** The bound address decides who can connect, so 127.0.0.1 and 0.0.0.0 are very different results.
- **Blaming DNS when IP access also fails.** Test both forms and let the split locate the layer.
- **Editing netplan configuration on a NetworkManager host.** Match the file format to the manager that is actually running.
- **Forgetting the default route.** Local and gateway tests can pass while every off subnet destination fails.
- **Opening firewall ports before proving the listener.** A closed port and a loopback bind produce similar timeouts for remote users.

:::exam-lens Match the check to the observed failure
Relate a listening socket to its address and family. A localhost health response and a successful external request provide different evidence.
:::

## Verify the listener from an approved client

- Interfaces and addresses: Read the address and prefix together from ip address output.
- Default route and gateway: Check ip route default before blaming the application.
- DNS resolution: Test by name and by IP address to isolate DNS.
- Listening sockets: Use ss -tlnp to state the bound address, not only the port.
- Configuration persistence: Name the active network manager before editing its files.
