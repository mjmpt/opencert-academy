---
id: ccst-l-5.3b
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-5.3]
lang: en
title: "Reading ping and traceroute output like evidence"
summary: "Interpret ping statistics, time to live values, traceroute asterisks, and hop behaviour to localise faults and separate filtering from failure."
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
  - url: https://man7.org/linux/man-pages/man8/ping.8.html
    title: "ping(8) Linux manual page"
    checked: 2026-12-09
    expect: ["send ICMP ECHO_REQUEST to network hosts", "ICMP protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc792.txt
    title: "Internet Control Message Protocol (RFC 792)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol", "Echo Request"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two technicians stare at the same traceroute. One declares the third hop dead because asterisks follow it. The other opens the destination application successfully an hour later. Both feel certain. Output reading resolves the argument: traceroute probes expired at intermediate routers that may discard diagnostic messages while forwarding real traffic onward. Ping statistics level the same lesson from the opposite side. Round trip times, loss percentages, and time to live values form evidence sentences. Entry level diagnostic credibility comes from reading those sentences precisely instead of reacting to single dramatic lines.
:::

## What you need to know

### Ping output anatomy

Each reply line on Windows reports bytes, time, and TTL. Bytes is the echo payload size, default 32 bytes. Time is round trip duration in milliseconds, with sub millisecond local replies sometimes displayed as less than one millisecond in wording. TTL is the remaining hop count value carried in the reply packet. A TTL value near 255 suggests a same subnet or nearby source after few decrements. A TTL near 64 suggests a host initial value of 64 that crossed several routers. Initial TTL families commonly cluster around 64, 128, and 255 by operating system tradition, so reply TTL hints at distance and peer family without proving either.

Linux ping output adds per reply sequence numbers, ICMP sequence identifiers, and final statistics covering transmitted, received, packet loss percentage, and round trip minimum, average, maximum, and jitter style variance values in modern iputils reporting. Duplicate replies can appear on shared media quirks when sequence numbers repeat. Time to live expiry messages in pathname output reveal routing loops when the same hops cycle. Bounded counts with the count option keep ticket pastes short and comparable across runs.

Loss percentage needs sample discipline.100 percent loss in four probes during a filter policy is weak evidence. Intermittent loss at 25 percent across a hundred probes during a voice complaint is strong evidence. Record count, payload size, interval, target, and time window beside every statistic. Large payloads test fragmentation behaviour and path maximum transmission unit handling, which small defaults never reach. Ping with varied sizes belongs to engineer directed MTU hunts rather than first response routines.

### Traceroute mechanics and asterisks

Traceroute sends probes with increasing TTL or hop limit values. The first router decrements TTL to zero, discards the probe, and returns ICMP time exceeded carrying its address. Windows tracert sends ICMP echo style probes by default. Linux traceroute defaults to UDP probes toward high ports and accepts ICMP echo modes by option. Each round records up to three probe times per hop. The destination answers with echo reply or port unreachable depending on probe type, ending the trace. Hop addresses are router interfaces that chose to answer, often the inbound interface facing the prober.

Asterisks mean no response arrived within the timeout for that probe round. Causes include ICMP filtering or rate limiting at a router, asymmetric return paths whose replies die elsewhere, tunnels hiding interior hops, anycast and load balancing spreading probes across parallel paths, and genuine forwarding failure. Asterisks at intermediate hops followed by responding hops beyond prove forwarding continues past the silent hop for those probes. Silence beginning at a hop and persisting to the end localises a break near that boundary, subject to destination side filtering that can mimic the pattern.

MPLS and provider cores often hide interior hops because routers in the core forward label switched traffic without exposing hop by hop ICMP behaviour to customer probes. The trace then jumps from customer edge to far edge in one apparent step. Load balanced parallel paths can interleave different addresses at the same hop number across probe rounds. Paris style traceroute techniques hold flow identifiers constant to keep probes on one path. Entry level interpretation notes path variability instead of trusting a single blended trace.

### Localising faults and respecting filters

Combine rings with traces. Gateway ping failure plus trace death at hop one indicts local access. Remote ping failure with trace responding until a provider edge hop indicts the path beyond that edge or far side filtering. Destination responding in trace while ping by name fails indicts DNS after routing success. Application failure with full trace completion indicts ports, services, certificates, or identity after IP reachability suffices for echo and hop messages. Each combination narrows the owner list to named device boundaries.

Firewall doctrine governs humility. ICMP echo often receives low priority or drop policy at borders because scans abuse it. Time exceeded messages can be rate limited to protect control planes. A trace through a silent core to a responsive destination is normal internet weather. Conversely, a perfect trace to a host with a closed application port proves routing while the service remains broken. Echo layer success and application success are separate claims requiring separate tests, ideally a real connection to the real port.

Ticket prose should quote evidence in sentences. Trace reached provider edge at hop 6, then silence to timeout. Gateway echo replies averaged 2 ms with no loss in 50 probes. Destination name resolved to the expected address from the office resolver. Application port remained unanswered from two test hosts. Such sentences let the next engineer act without rerunning the morning. Dramatic single line claims waste visits. Measured summaries earn trust across organisations.

## How it works in practice

Run bounded ping rings and a Windows trace toward a remote server. Read TTL hints and hop behaviour line by line.

```
Windows bounded tests
ping -n 20 192.168.20.1
ping -n 20 10.30.5.25
tracert -d 10.30.5.25

Linux bounded tests
ping -c 20 192.168.20.1
traceroute 10.30.5.25
```

Twenty probe samples give loss context that four probes cannot. Gateway TTL values near the initial family suggest local origin. Remote replies arrive with decremented TTL values proving routed return paths. Trace hops list responding routers until the destination or a silent boundary. Asterisks before a responding destination are recorded as filtered hop behaviour rather than death. The ticket sentence names the last responding hop, sample sizes, and the application test that follows.

| Output feature | What it proves | What it does not prove | Safe ticket wording |
| --- | --- | --- | --- |
| Reply TTL value | Routed return with remaining hops | Exact device family alone | TTL 117 on replies suggests routed return |
| Loss percentage | Echo failure rate in sample | Application failure rate | 20 probes, 0 replies at time window |
| Asterisk hop then replies | Diagnostic silence at that hop | Forwarding death at that hop | Hop silent, path continued beyond |
| Trace silence to end | Break or filtering beyond last hop | Single guilty router identity | Last responding hop was number 6 |
| Full trace completion | IP path to destination exists | Service port open | Routing proven, service test separate |

### Interpret a silent intermediate hop

Asterisks describe missing replies to probes, not a direct observation that the router stopped forwarding customer traffic. When a later hop answers, those probes crossed the silent point far enough to reach that later device. This makes a dead-hop conclusion unsupported. The returning response may follow a different path, and a provider can also suppress diagnostic messages while forwarding ordinary traffic. The exact trace is evidence about the probes and their replies, not a complete map of every packet path.

Compare the result with a bounded trace from a known-good location or a later time if the ticket suggests a change. Keep the target, probe mode, and time window clear. If the destination answers and the real service works, the intermediate asterisks may be normal policy behaviour. If the destination and service both fail after a consistent boundary, escalate the relevant source, destination, protocol, and time to the team that owns that path. Avoid naming a specific router as the cause unless logs or a controlled test support that conclusion.

Ping statistics also need sample context. Four probes with one timeout give a coarse picture; they do not establish persistent loss. For a reported voice or interactive session issue, run a bounded test over a useful interval and record packet count, target, time, and loss. Keep separate statements for echo reachability, route probe behaviour, and application availability. This lets the next technician test the layer that remains uncertain rather than repeat a dramatic but ambiguous trace.

:::predict A trace from the office shows responses through hop 4, three asterisks at hop 5, and a response from hop 6; users can still open the destination service. What does the trace establish?
It establishes that the probes reached a responding hop beyond the silent hop, so hop 5 is not proven to be a forwarding failure. The router may filter or rate-limit time-exceeded replies, or probes may take different paths. Record the hop pattern and verify the actual service separately before assigning a fault.
:::

:::warning Common pitfalls
- Declaring an intermediate asterisk hop dead while later hops reply.
- Quoting loss from three probes as a measured outage rate.
- Treating reply TTL as a precise hop counter without initial value knowledge.
- Claiming application health from echo success alone.
- Blaming one provider router for end silence without far side tests.
:::

:::exam-lens Exam focus
- Ping replies carry size, time, and TTL per echo.
- Statistics need count and time window context.
- Traceroute increments TTL to expose hops.
- Asterisks mean unanswered probes, not proven death.
- MPLS cores and filters hide diagnostic replies legitimately.
:::

## Summary

- Combine rings, traces, and service tests as one argument.
- Last responding hop is the localisation unit.
- Echo proof and application proof stay separate.
- Sample size turns impressions into rates.
- Evidence sentences replace dramatic claims.
