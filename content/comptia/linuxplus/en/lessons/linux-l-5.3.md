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
  - url: https://man7.org/linux/man-pages/man1/curl.1.html#--resolve
    title: "curl request-specific resolver entries"
    checked: 2026-12-23
    expect:
      - "Provide a custom address for a specific host and port"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A healthy HTTPS listener cannot be reached by name
Users report that a names based application address stopped resolving this morning, while direct connection tests by IP address to the same server still succeed from the office network. The network ticket must walk the layers in order: interface address, default route, DNS resolver behaviour, listening socket, and firewall policy. The administrator has to produce evidence at each layer with ip address, ip route, resolver queries, ss, and curl tests, then state the single layer that failed. A second symptom on the same host, slow file transfers with rising interface drop counters, needs a separate hardware layer note so the DNS fix is not credited with solving a physical problem.
:::

## Name lookup, routes and client connection evidence

### Link and routing data

**Layered isolation**: Network failures localise by layer: link and address, route, name resolution, transport listener, and filtering. Changing settings at a higher layer before proving lower layers wastes the window and trains wrong conclusions into tickets. Prove lower layers before higher ones.

**Address and link state**: ip link shows interface state and flags, ip address shows assigned addresses, and ip -s link adds packet and error counters. A down interface or rising drop counter is physical or driver evidence, not a DNS problem. Check link state and error counters first.

**Routing**: ip route shows connected and default routes, and a missing or wrong gateway breaks off subnet destinations while local tests pass. Route checks use the destination in the ticket, because a correct default route can still coexist with a wrong connected route. Match the route to the failing destination.

| Layer | Command | Failing sign |
|---|---|---|
| Link | ip -s link | DOWN or rising drops |
| Address | ip address | Wrong or missing prefix |
| Route | ip route | No default or wrong gateway |
| Name | dig or getent | Name fails, IP works |

### DNS, sockets and application requests

**DNS tools**: resolvectl status where systemd-resolved runs, dig queries, and getent hosts test resolution through the configured path. Comparing a by name result with a by IP result isolates naming from transport in one step. Compare name and IP outcomes.

**Transport tests**: ping tests ICMP reachability, curl tests HTTP transaction, and ss shows local listeners, each answering a different layer. A listening socket on loopback only plus successful local curl is the classic rebuilt server symptom. Test the listener with ss and transaction with curl.

**Firewall layer**: After address, route, DNS, and listener pass, firewalld, nftables, or ufw policy explains selective source failures. Listing rules with the front end tool and nft cross check plus tests from allowed and denied sources closes the ticket. List firewall rules after lower layers pass.

## Test the same hostname with a controlled address override

Check interface addresses, ask the routing table for the path to a representative external address, test name resolution through the configured resolver, list the HTTPS listener, and attempt the named health transaction.

```bash
ip -brief address
ip route get 192.0.2.1
getent hosts appserver.example.org
ss -tlnp | grep 443
curl -sS -m 5 -o /dev/null -w '%{http_code}\n' https://appserver.example.org/health
```

The brief address view confirms the interface state and prefix in one screen, while ip route get answers which interface and gateway a specific destination would use, rather than dumping the whole table for interpretation. getent hosts exercises the configured NSS path on that client, which is useful when the application uses the system resolver, so a failure there reproduces the user symptom without browser variables. ss proves whether a process binds the HTTPS port and on which address, separating listener faults from resolver faults. curl by name then fails exactly as users experience when DNS is broken, while the ticket note records that an authorized request with the same hostname and working endpoint can help isolate resolution. Only after those layers pass does the firewall listing become relevant, because an open port cannot help a name that never resolves. The drop counters from ip -s link stay in the ticket as a separate hardware layer observation for the slow transfer symptom, with its own follow up. Exam scenarios mirror this ticket structure: compare by name with by IP, prove the listener bound address, read the route for the actual destination, and resist firewall changes until lower layers are proven. Options that edit DNS when the listener is loopback only, or open ports when the default route is missing, are the intended distractors.

### Keep the hostname constant when isolating DNS

An HTTPS request made by literal IP can select a different virtual host and may fail certificate hostname verification for reasons unrelated to routing. The curl manual documents `--resolve` as a command-specific hostname and port mapping. It can select the approved test address while preserving the original HTTPS hostname for certificate verification and virtual host selection. This is a scoped diagnostic for the owned teaching service below. TLS verification remains enabled.

```console
$ curl --max-time 5 https://appserver.example.org/health
$ curl --max-time 5 --resolve appserver.example.org:443:192.0.2.20 https://appserver.example.org/health
```

If only the second request succeeds with the expected response, compare the normal resolver result with the approved target. A proxy in the request path can perform its own resolution, so confirm whether the command is connecting directly from the client network before interpreting the result. Inspect the local name service configuration and the resolver chosen for that client. An application in a container or separate network namespace can use different DNS settings from the surrounding shell.

Check for multiple A or AAAA records when the fault is intermittent. A valid IPv4 address does not establish that the configured IPv6 path works or that every announced backend is currently prepared. On a representative endpoint, use the same hostname and intended port for each authorized address. Record timestamps and which client received which answer. Compare the results with the service's known DNS and certificate configuration before changing routes or firewall rules.

After repairing name resolution, remove the diagnostic override and repeat the request with normal configuration. An override remaining in a test command can mask the fact that normal clients still see stale or incorrect DNS. Verify from the affected application or managed client subnet, then record the resolved address, request status, and which resolver change explains the improvement.

```oca-lab
{
  "id": "linuxplus-5-3-dns-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Compare normal lookup with an authorized DNS override",
  "prompt": "Terminal simulation of an owned HTTPS service. The address and name are illustrative.",
  "promptText": "[learner@dns-check ~]$",
  "hostTitle": "learner@dns-check:~",
  "envBadge": "Simulation",
  "welcome": "Terminal simulation of an owned HTTPS service. The address and name are illustrative.",
  "commands": {
    "curl --max-time 5 https://appserver.example.org/health": "curl: (6) Could not resolve host: appserver.example.org",
    "curl --max-time 5 --resolve appserver.example.org:443:192.0.2.20 https://appserver.example.org/health": "{\"status\":\"ok\"}"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Attempt the standard HTTPS request from the affected client.",
      "hint": "Use the first curl command above.",
      "accept": [
        "^curl\\s+\\-\\-max\\-time\\s+5\\s+https://appserver\\.example\\.org/health$"
      ]
    },
    {
      "id": "check-2",
      "prompt": "Retest the hostname against the approved service IP without disabling certificate validation.",
      "hint": "Use curl --resolve with the host, port and documentation address.",
      "accept": [
        "^curl\\s+\\-\\-max\\-time\\s+5\\s+\\-\\-resolve\\s+appserver\\.example\\.org:443:192\\.0\\.2\\.20\\s+https://appserver\\.example\\.org/health$"
      ]
    }
  ]
}
```

## Invalid IP-only TLS comparisons and misleading checks

- **Testing by IP only during a name failure.** The comparison is the diagnostic.
- **Checking the whole route table without a destination.** ip route get targets the failing path.
- **Blaming the firewall before the listener.** Loopback binds produce identical remote timeouts.
- **Ignoring link error counters.** Drops point at physical or driver layers.
- **Testing DNS with a tool applications do not use.** getent follows the configured name service path.

:::exam-lens Isolate resolution without changing verification
Compare the same HTTPS hostname through normal DNS and a controlled address override. Preserve certificate checks and finish with an ordinary client request.
:::

## Confirm normal lookup and endpoint response

- Layered isolation: Prove lower layers before higher ones.
- Address and link state: Check link state and error counters first.
- Routing: Match the route to the failing destination.
- DNS tools: Compare name and IP outcomes.
- Transport tests: Test the listener with ss and transaction with curl.
