---
id: linux-l-5.3
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-5.3]
lang: en
title: "Troubleshooting network issues on Linux"
summary: "Isolate network failures across address, route, DNS, listener, and firewall layers with ip, ss, ping, and curl."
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

Users report that a names based application address stopped resolving this morning, while direct connection tests by IP address to the same server still succeed from the office network. The network ticket must walk the layers in order: interface address, default route, DNS resolver behaviour, listening socket, and firewall policy. The administrator has to produce evidence at each layer with ip address, ip route, resolver queries, ss, and curl tests, then state the single layer that failed. A second symptom on the same host, slow file transfers with rising interface drop counters, needs a separate hardware layer note so the DNS fix is not credited with solving a physical problem.

## What you need to know

### Core ideas for this ticket


**Layered isolation**: Network failures localise by layer: link and address, route, name resolution, transport listener, and filtering. Changing settings at a higher layer before proving lower layers wastes the window and trains wrong conclusions into tickets. Prove lower layers before higher ones.

**Address and link state**: ip link shows interface state and flags, ip address shows assigned addresses, and ip -s link adds packet and error counters. A down interface or rising drop counter is physical or driver evidence, not a DNS problem. Check link state and error counters first.

**Routing**: ip route shows connected and default routes, and a missing or wrong gateway breaks off subnet destinations while local tests pass. Route checks use the destination in the ticket, because a correct default route can still coexist with a wrong connected route. Match the route to the failing destination.

| Layer | Command | Failing sign |
|---|---|---|
| Link | ip -s link | DOWN or rising drops |
| Address | ip address | Wrong or missing prefix |
| Route | ip route | No default or wrong gateway |
| Name | dig or getent | Name fails, IP works |

### How the pieces fit together

**DNS tools**: resolvectl status where systemd-resolved runs, dig queries, and getent hosts test resolution through the configured path. Comparing a by name result with a by IP result isolates naming from transport in one step. Compare name and IP outcomes.

**Transport tests**: ping tests ICMP reachability, curl tests HTTP transaction, and ss shows local listeners, each answering a different layer. A listening socket on loopback only plus successful local curl is the classic rebuilt server symptom. Test the listener with ss and transaction with curl.

**Firewall layer**: After address, route, DNS, and listener pass, firewalld, nftables, or ufw policy explains selective source failures. Listing rules with the front end tool and nft cross check plus tests from allowed and denied sources closes the ticket. List firewall rules after lower layers pass.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Check interface addresses, ask the routing table for the path to a representative external address, test name resolution through the configured resolver, list the HTTPS listener, and attempt the named health transaction.

```bash
ip -brief address
ip route get 192.0.2.1
getent hosts appserver.example.org
ss -tlnp | grep 443
curl -sS -m 5 -o /dev/null -w '%{http_code}\n' https://appserver.example.org/health || true
```

The brief address view confirms the interface state and prefix in one screen, while ip route get answers which interface and gateway a specific destination would use, rather than dumping the whole table for interpretation. getent hosts exercises the same name service switch path applications use, so a failure there reproduces the user symptom without browser variables. ss proves whether a process binds the HTTPS port and on which address, separating listener faults from resolver faults. curl by name then fails exactly as users experience when DNS is broken, while the ticket note records that the identical test by IP address succeeded, which is the decisive isolation evidence. Only after those layers pass does the firewall listing become relevant, because an open port cannot help a name that never resolves. The drop counters from ip -s link stay in the ticket as a separate hardware layer observation for the slow transfer symptom, with its own follow up. Exam scenarios mirror this ticket structure: compare by name with by IP, prove the listener bound address, read the route for the actual destination, and resist firewall changes until lower layers are proven. Options that edit DNS when the listener is loopback only, or open ports when the default route is missing, are the intended distractors.

## Common pitfalls

- **Testing by IP only during a name failure.** The comparison is the diagnostic.
- **Checking the whole route table without a destination.** ip route get targets the failing path.
- **Blaming the firewall before the listener.** Loopback binds produce identical remote timeouts.
- **Ignoring link error counters.** Drops point at physical or driver layers.
- **Testing DNS with a tool applications do not use.** getent follows the configured name service path.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For troubleshooting network issues on linux, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Layered isolation: Prove lower layers before higher ones.
- Address and link state: Check link state and error counters first.
- Routing: Match the route to the failing destination.
- DNS tools: Compare name and IP outcomes.
- Transport tests: Test the listener with ss and transaction with curl.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
