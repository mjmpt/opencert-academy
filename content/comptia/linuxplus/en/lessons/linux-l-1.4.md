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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A server rebuild passes its local health checks, yet users on another subnet cannot reach the application. The engineer can ping the gateway from the server and can load the application locally with curl, but remote tests time out. The ticket asks for the interface address and prefix, the default route, the DNS resolver setting, and proof that the application is listening on the expected address rather than only on loopback. A firewall change window is scheduled later that week, so the network notes must separate addressing problems from filtering problems before anyone opens a port.

## What you need to know

### Core ideas for this ticket


**Interfaces and addresses**: A network interface such as ens160 or eth0 carries one or more layer 3 addresses, each written as an address with a prefix length such as 192.0.2.10/24. The prefix defines which addresses are on link and reached directly, and ip address shows the configured state without interpretation. Read the address and prefix together from ip address output.

**Default route and gateway**: The default route points to the gateway that forwards traffic for destinations outside the local subnet. ip route shows the route table, and a missing default route produces exactly the symptom in this ticket: local access works while remote access fails. Check ip route default before blaming the application.

**DNS resolution**: Clients resolve names through resolvers listed in /etc/resolv.conf, often managed by systemd-resolved, NetworkManager, or netplan depending on the distribution. A correct address with a wrong resolver fails by name while succeeding by IP address, which is a useful diagnostic split. Test by name and by IP address to isolate DNS.

| Check | Command | Healthy sign |
|---|---|---|
| Address | ip -brief address | Expected address and prefix on interface |
| Route | ip route | default via gateway on interface |
| DNS | cat /etc/resolv.conf | Reachable resolver listed |
| Listener | ss -tlnp | Bound address matches design |

### How the pieces fit together

**Listening sockets**: A server proves it is ready by binding a socket to an address and port, shown by ss -tlnp. Binding to 127.0.0.1 serves only local clients, while 0.0.0.0 or a specific interface address serves network clients, subject to firewall rules. Use ss -tlnp to state the bound address, not only the port.

**Configuration persistence**: Modern distributions persist network settings through netplan YAML on Ubuntu, NetworkManager keyfiles, or ifcfg style files on RHEL family systems, and the renderer or service in use must match the files present. Editing a file for a network manager that is not running has no effect. Name the active network manager before editing its files.

**Address assignment**: Addresses arrive statically from configuration or dynamically from DHCP, and the source matters during troubleshooting because a DHCP lease can change or expire. ip address timestamps and journal messages from the network service show when an address was obtained. Ask whether the address is static or leased before assuming it persists.

Exam questions on this topic reward sequencing. First identify what is actually broken, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they restart a service to fix a permission error, edit a file that is regenerated at boot, or check a listening socket to prove a client connection works. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.

### Reading output and choosing safely

Read output literally. Fields such as SIZE, USE%, STATE, enabled, active, and LISTEN each answer a narrow question, and none of them answers the others. A healthy looking percentage can hide an inode problem, an active service can still return application errors, and a bound socket proves only that one address and port were claimed. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Run these checks in order on the rebuilt server. Each command answers one layer of the ticket, and together they separate addressing, routing, naming, listening, and application response.

```bash
ip -brief address
ip route
cat /etc/resolv.conf
ss -tlnp | grep -E 'State|8080'
curl -sS -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/health
```

The brief address view confirms the interface holds 192.0.2.10/24, the route table shows the default path through the gateway, and resolv.conf names the resolver the clients will use. The ss output is the decisive line for remote access: if the application listens only on 127.0.0.1 port 8080, local curl succeeds exactly as reported while remote clients cannot connect at all, and no firewall change will fix a loopback bind. If ss shows 0.0.0.0 or the interface address, attention moves to the gateway and firewall layers. The local curl health check with a written status code proves the application layer itself answers, so the ticket can state that the remaining fault is transport related. Recording the bound address in the ticket prevents a common wasted cycle in which a port is opened repeatedly while the service still listens on loopback.

## Common pitfalls

- **Checking only the port number in ss output.** The bound address decides who can connect, so 127.0.0.1 and 0.0.0.0 are very different results.
- **Blaming DNS when IP access also fails.** Test both forms and let the split locate the layer.
- **Editing netplan configuration on a NetworkManager host.** Match the file format to the manager that is actually running.
- **Forgetting the default route.** Local and gateway tests can pass while every off subnet destination fails.
- **Opening firewall ports before proving the listener.** A closed port and a loopback bind produce similar timeouts for remote users.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For network services and configuration on a linux server, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Interfaces and addresses: Read the address and prefix together from ip address output.
- Default route and gateway: Check ip route default before blaming the application.
- DNS resolution: Test by name and by IP address to isolate DNS.
- Listening sockets: Use ss -tlnp to state the bound address, not only the port.
- Configuration persistence: Name the active network manager before editing its files.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
