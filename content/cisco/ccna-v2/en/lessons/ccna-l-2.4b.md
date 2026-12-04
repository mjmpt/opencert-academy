---
id: ccna-l-2.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: en
title: "ping, extended ping and traceroute: testing reachability and finding where a path breaks"
summary: "How to read ping and traceroute symbols, how to use extended ping to set the source, size and repeat count, and what ICMP and TTL tell you about the path."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc792
    title: "RFC 792, Internet Control Message Protocol"
    checked: 2026-11-23
    expect: ["Internet Control Message Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4443
    title: "RFC 4443, ICMPv6"
    checked: 2026-11-23
    expect: ["Internet Control Message Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

After a routing change, the branch can ping the headquarters server from the router, but users in the branch cannot reach it. Another time, small pings work and file transfers hang. You use ping with options and traceroute to separate a routing problem, a source address problem and an MTU problem.

## What you need to know

### ping and ICMP

`ping` sends ICMP Echo Request packets and waits for Echo Replies. ICMP (RFC 792 for IPv4, RFC 4443 for ICMPv6) carries control and error messages. On IOS the ping output uses one character per probe:

| Symbol | Meaning |
|---|---|
| `!` | Reply received |
| `.` | Timeout. No reply arrived |
| `U` | Destination unreachable received |
| `N` | Network unreachable |
| `P` | Port unreachable |
| `Q` | Source quench |
| `M` | Could not fragment (DF set and packet too large) |
| `?` | Unknown packet type |
| `&` | TTL exceeded |

A line of dots means the packet was lost, or a firewall or access list blocked ICMP. A `U` means a device in the path answered with an unreachable message, which is more useful because it tells you who objects.

### What a successful ping proves

A reply proves that routing works in both directions between the source address and the destination, that nothing in the path blocks ICMP, and that the destination is alive. It does not prove that TCP or UDP applications work.

### Extended ping

The simple `ping <address>` uses the outgoing interface address as the source. Many faults depend on the source address (an access list, a return route) so you test with other sources. **Extended ping** asks for options interactively, or you can use a one-line form on newer releases:

| Option | Why change it |
|---|---|
| Source address or interface | Test return routing and NAT from a given network |
| Repeat count | Send more than 5 probes to catch intermittent loss |
| Datagram size | Test MTU: large packets reveal fragmentation faults |
| Timeout | Wait longer on slow links |
| Set DF bit | Find the largest packet that crosses without fragmentation |
| Data pattern, sweep range | Test for pattern-dependent faults, find the MTU in one run |

### traceroute

`traceroute` (called `tracert` on Windows) sends probes with TTL 1, 2, 3 and so on. Each router decrements the TTL. The router that reduces it to zero drops the packet and answers with an ICMP Time Exceeded message, so you learn each hop. On IOS the probes are UDP by default to high ports, and the final destination answers with Port Unreachable. Windows uses ICMP echo.

Reading the result:

| Output | Meaning |
|---|---|
| A hop with `* * *` | That hop did not answer. It may filter these messages, and later hops may still work |
| Same hop repeating | A routing loop |
| Stops at a hop with `!H`, `!N` | That router returned host or network unreachable |
| Increasing time at one hop | A slow or congested link at that point |

## How it works in practice

The branch users cannot reach 10.100.5.20, but the router can.

```
BR1# ping 10.100.5.20
Type escape sequence to abort.
Sending 5, 100-byte ICMP Echos to 10.100.5.20, timeout is 2 seconds:
!!!!!
Success rate is 100 percent (5/5), round-trip min/avg/max = 21/24/31 ms
```

Now test as the users' network, with the source address of the LAN interface:

```
BR1# ping
Protocol [ip]:
Target IP address: 10.100.5.20
Repeat count [5]: 10
Datagram size [100]:
Timeout in seconds [2]:
Extended commands [n]: y
Source address or interface: 192.168.40.1
Type of service [0]:
Set DF bit in IP header? [no]:
Validate reply data? [no]:
Data pattern [0xABCD]:
Loose, Strict, Record, Timestamp, Verbose[none]:
Sweep range of sizes [n]:
Sending 10, 100-byte ICMP Echos to 10.100.5.20, timeout is 2 seconds:
Packet sent with a source address of 192.168.40.1
..........
Success rate is 0 percent (0/10)
```

The router interface address works and the LAN source fails. The destination has no route back to 192.168.40.0/24, probably because a route at headquarters was removed in the change. A one-line form does the same test: `ping 10.100.5.20 source 192.168.40.1 repeat 10`.

Trace the path from the LAN source:

```
BR1# traceroute 10.100.5.20 source 192.168.40.1
Type escape sequence to abort.
Tracing the route to 10.100.5.20
VRF info: (vrf in name/id, vrf out name/id)
  1 172.16.0.2 12 msec 11 msec 12 msec
  2 172.16.0.6 19 msec 19 msec 20 msec
  3 10.100.0.1 22 msec 22 msec 21 msec
  4  *  *  *
  5  *  *  *
```

The trace goes through three hops and then stops. Hop 3 (10.100.0.1) is the last router that answers. Its routing table is the next place to look:

```
HQ-R1# show ip route 192.168.40.0
% Network not in table
```

Adding the route (or fixing the redistribution) restores the return path.

### Finding an MTU problem

Small pings pass, and file transfers hang. Test with the DF bit and a large size:

```
BR1# ping 10.100.5.20 size 1500 df-bit
Sending 5, 1500-byte ICMP Echos to 10.100.5.20, timeout is 2 seconds:
Packet sent with the DF bit set
MMMMM
Success rate is 0 percent (0/5)
```

The `M` means a router needs to fragment but the DF bit forbids it. Reduce the size until the ping passes: 1400 may succeed and 1450 fail. A tunnel (GRE or IPsec) with a lower MTU is the usual cause. Fix by lowering the tunnel MTU or by clamping TCP MSS with `ip tcp adjust-mss`.

## Common pitfalls

- **Pinging only from the router.** The source address of the router may take a different return path from the users.
- **Concluding that a silent hop is broken.** Many routers do not answer Time Exceeded. Look at later hops.
- **Treating ICMP blocked as host down.** Firewalls often block ping on purpose. Test the real port.
- **Testing MTU without the DF bit.** Fragmentation hides the problem.
- **Leaving long extended pings running.** Press the escape sequence (Ctrl+Shift+6 then X) to stop.
- **Forgetting that traceroute shows the forward path only.** The return path can differ.

## Exam focus

- Interpret ping symbols and traceroute output and say where the path fails.
- Use extended ping to test with a given source address, size and DF bit.
- Explain how TTL and ICMP Time Exceeded make traceroute work.
- Pick ping or traceroute for the question: is it reachable, or where does it stop.

## Summary

- `!` is a reply, `.` is a timeout, `U` is unreachable, `M` means it could not fragment.
- Extended ping changes the source, size, count and DF bit.
- A ping that works from one source and fails from another points at routing or an access list.
- Traceroute increments TTL and reads ICMP Time Exceeded messages.
- Large pings with the DF bit find MTU faults.
