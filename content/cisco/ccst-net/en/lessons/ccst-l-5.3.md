---
id: ccst-l-5.3
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-5.3]
lang: en
title: "Diagnostic commands and result interpretation"
summary: "Run ping, ipconfig or ip, tracert or traceroute, and nslookup and interpret results including firewall influence on ICMP."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Windows Commands)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol", "ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Windows Commands)"
    checked: 2026-12-09
    expect: ["tracert", "Internet Control Message Protocol (ICMP) Echo Request"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Windows Commands)"
    checked: 2026-12-09
    expect: ["Domain Name System (DNS)", "nslookup"]
  - url: https://man7.org/linux/man-pages/man8/ping.8.html
    title: "ping(8) Linux manual page"
    checked: 2026-12-09
    expect: ["send ICMP ECHO_REQUEST to network hosts", "ICMP protocol"]
  - url: https://man7.org/linux/man-pages/man8/ip-address.8.html
    title: "ip-address(8) Linux manual page"
    checked: 2026-12-09
    expect: ["protocol address management", "ip address command"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A ticket says the intranet is down from one office. The browser shows a name error, a colleague insists the server pinged fine yesterday, and nobody recorded which address was pinged. Four small commands end the confusion in minutes when run in sequence. ipconfig or ip reveals local addressing. ping tests echo reachability in expanding rings. tracert reveals routed hops. nslookup interrogates DNS directly. Firewall policy sits behind every silence, because ICMP echo can be filtered while real services pass. Interpretation discipline decides whether a command result informs or misleads.
:::

## What you need to know

### Address commands first: ipconfig and ip

Windows ipconfig without switches shows IPv4 and IPv6 addresses, subnet masks, and default gateways per adapter. ipconfig /all adds DHCP state, lease acquisition and expiry, DNS servers, MAC address, and connection specific suffix detail. Linux ip address show lists interfaces with link state, addresses, prefix lengths, and flags. ip route show reveals connected routes and the default route with its gateway and metric. macOS Terminal route and ifconfig views mirror the same facts. Address evidence must precede reachability theory because most rings in the test sequence depend on it.

Read link state language carefully. An interface down or dormant state invalidates every higher test on that adapter. A DOWN carrier flag on Linux hints at cable or radio association failure. Windows media disconnected wording carries the same meaning. A 169.254 address proves association without DHCP success. Duplicate address warnings in event logs explain addresses that vanish under conflict rules. Fix the local adapter facts before punting the fault to servers or providers.

Multiple adapters multiply trap doors. A laptop with Wi-Fi, Ethernet, dock Ethernet, and VPN virtual adapters holds several addresses and possibly several default routes with metrics. Traffic follows the best metric route, which may ride the VPN unexpectedly. Recording per adapter data and active routes prevents arguing from the wrong interface output. The command session belongs in the ticket verbatim when the fault is subtle.

### Echo and path commands: ping and tracert

Ping sends ICMP echo requests and reports replies, time in milliseconds, time to live values, and loss statistics. Windows ping defaults to four echoes with a 32 byte payload. Linux ping runs until stopped unless a count limits it, and the -c count form appears in ticket examples because bounded output pastes cleanly. Test in rings: gateway first, then same subnet host, then remote address by number, then remote host by name. Each success clears a larger scope. Each failure localises the break to the segment between the last success and first failure.

Tracert on Windows and traceroute on Linux discover routed hops by sending probes with increasing time to live values. Each router that expires a probe returns an ICMP time exceeded message revealing its address. Asterisks mean no reply arrived before timeout, which can reflect filtering, rate limiting, asymmetric return paths, or genuine loss. The last responding hop before silence marks the approximate break. Routes can differ by direction, so traceroute from the far side often tells the clearer story. MPLS provider cores may hide hops entirely.

Firewall influence haunts both tools. Many firewalls drop or rate limit ICMP echo and time exceeded messages while permitting TCP services. A silent ping with a working HTTPS page usually means echo filtering, not network death. Conversely a perfect ping with a broken application points at a port, service, DNS, certificate, or authentication fault above echo layer. Ping proves ICMP handling plus IP reachability for that protocol. It never proves application health by itself.

### Name interrogation: nslookup and resolver logic

nslookup queries a DNS server directly and reports the answering server plus returned records. It bypasses local resolver cache behaviour, which makes it decisive when caches lie. Ask for A records for IPv4, AAAA records for IPv6, MX records for mail routing, and PTR style reverse questions available in each implementation. Compare the DNS server used by nslookup defaults against the server configured in ipconfig /all output. A rogue or stale resolver answer explains browser failures while direct queries to the correct server succeed.

Operating system resolver caches add a second layer. Windows ipconfig /displaydns shows cached answers with time to live values. Flushing is a test, never a permanent cure, because wrong authoritative data returns on the next query. Hosts files override DNS on every platform and remain a favourite prank and legacy fault source. Search suffix rules can rewrite short names into fully qualified names unexpectedly. Each layer is tested by asking the next layer directly.

Record types target symptoms. Repeated name failure for one host with other names resolving points at that record or its zone data. All names failing points at resolver configuration, local DNS reachability, or network path to the resolver. Wrong address answers point at cache poisoning controls, hosts edits, or server data errors. The ticket should paste the exact nslookup session including the server header. Future analysis depends on knowing which server answered.

## How it works in practice

Run the expanding ring sequence from a Windows desk toward a branch server, then repeat the address view on Linux for comparison.

```
Windows ring sequence
ipconfig /all
ping 192.168.20.1
ping 192.168.20.25
ping 10.30.5.25
ping biancafiles
nslookup biancafiles
tracert 10.30.5.25

Linux address ring
ip address show
ping -c 4 192.168.20.1
```

Rings succeed outward until one boundary fails. Address view clears addressing. Gateway and same subnet replies clear local delivery. Remote address silence combined with tracert stopping at a named hop localises routing. Name failure after address success isolates DNS, confirmed by the nslookup server header. Firewall filtered echo remains the alternative explanation for remote silence, so the final test is the real service connection by address or name in the browser. Command order turns four tools into one decision tree.

| Command | Layer or service tested | Decisive success | Classic misread |
| --- | --- | --- | --- |
| ipconfig or ip address | Address assignment | Sane address, mask, gateway | 169.254 accepted as normal |
| ping gateway | Local link and first hop | Replies in milliseconds | Local success misread as internet proof |
| ping by address | IP reachability | Replies end to end | Echo filtered mistaken for down |
| tracert | Routed path hops | Hop list to destination | Asterisks misread as one dead router |
| nslookup | DNS server data | Answer with server header | Cache assumed equal to server truth |

### Trace a DNS failure in one office

Start with the exact workstation, affected adapter, and name from the ticket. An address command can show whether the workstation has an address, prefix, default gateway, and DNS server on the interface in use. If multiple adapters are active, record each separately and inspect the route selection. A correct address on an unused dock adapter does not explain traffic leaving over Wi-Fi or a VPN. Fixing an address based on the wrong adapter output can create a second fault.

The gateway reply narrows the issue: local addressing and one part of the local path are working. It does not show that the resolver is reachable or returning the correct record. The unexpected `nslookup` answer is a more direct clue. Record the server header and response, compare the configured resolver with an approved known-good server, then inspect cached answers and local overrides. A cache flush can be a controlled test, but it is not a durable fix if the resolver continues to return incorrect data. Do not edit hosts files or DNS settings until the source of the mismatch is identified.

After name resolution is corrected, test the actual service by its expected name and port. A successful ping is not a substitute for an application connection because echo traffic and the service use different protocols and policies. If the address works but the name does not, keep the investigation with DNS. If the correct address resolves but the application still fails, record the service result and route the ticket to the owner of the next boundary. This sequence gives each team concrete evidence instead of a broad claim that the network is down.

:::predict One office reports that `files.example.test` fails in a browser. `ipconfig /all` shows an address and gateway, the gateway responds, and `nslookup` against the configured resolver returns an unexpected address. What should the technician verify next?
Compare the configured resolver's answer with an approved authoritative or known-good resolver, record the answering server and exact result, and check the host's resolver cache and hosts-file overrides before changing settings. Gateway success establishes local IP reachability, not correct DNS data. Test the real service only after the name result is understood.
:::

```oca-lab
{
  "id": "ccst-net-dns-diagnostic-sequence",
  "type": "branch",
  "title": "Resolve the name failure before testing the service",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The office workstation reaches its gateway, but `nslookup` for `files.example.test` returns an unexpected address from the configured resolver. What should the technician check before editing the host?",
      "choices": [
        {
          "label": "Flush the cache and change the address on the workstation immediately.",
          "verdict": "avoid",
          "outcome": "The change may hide the symptom briefly while leaving an incorrect resolver answer in place.",
          "explain": "A cache flush is a controlled test, not a diagnosis. Confirm the resolver, cache, and hosts-file evidence before altering addressing or name settings."
        },
        {
          "label": "Compare the configured resolver with an approved known-good answer and inspect local cache or hosts-file overrides.",
          "verdict": "best",
          "outcome": "The technician can identify whether the unexpected result comes from DNS data or a local override before changing settings.",
          "explain": "Gateway reachability does not prove DNS correctness. Record the answering server and result, then compare the record and local resolution layers before applying a change.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The name now resolves to the approved address, but the browser still cannot open the site. Which check best isolates the remaining layer?",
      "choices": [
        {
          "label": "Test the actual service connection by its expected name and port, and capture the error and time.",
          "verdict": "best",
          "outcome": "The technician can hand off a service-layer result after confirming name resolution.",
          "explain": "With the approved address resolved, the next evidence should test the application path rather than repeat the name or echo check."
        },
        {
          "label": "Repeat ping until the server returns an echo reply.",
          "verdict": "avoid",
          "outcome": "The team still does not know whether the application service accepts the required connection.",
          "explain": "ICMP echo is separate from the web service. Test the real service by its expected name and port, then record the application result and time."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Pinging a name first and blaming DNS when association never worked.
- Treating filtered ICMP silence as proof the server is down.
- Ignoring which adapter and default route the host actually used.
- Reading one tracert hop as the whole routed truth.
- Flushing caches as a fix without asking the server directly.
:::

:::exam-lens Exam focus
- Address commands establish scope before reachability tests.
- Ping in rings localises breaks between successes.
- Tracert reveals hops and approximate break points.
- nslookup bypasses cache and names the answering server.
- Firewalls filter ICMP while services may still pass.
:::

## Summary

- Sequence beats tool count in diagnosis.
- Local ring failures stay local in interpretation.
- Remote silence needs a real service test beside echo tests.
- DNS evidence must name the server and record type.
- Paste bounded command output into tickets.
