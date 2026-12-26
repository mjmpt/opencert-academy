---
id: ccst-l-1.2
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-1.2]
lang: en
title: "Bandwidth, throughput, latency, and delay"
summary: "Separate bandwidth from throughput and explain latency, delay, jitter, speed tests, and Iperf results."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc768.txt
    title: "User Datagram Protocol (RFC 768)"
    checked: 2026-12-09
    expect: ["User Datagram Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9293.txt
    title: "Transmission Control Protocol (RFC 9293)"
    checked: 2026-12-09
    expect: ["Transmission Control Protocol", "three-way handshake"]
  - url: https://man7.org/linux/man-pages/man8/ping.8.html
    title: "ping(8) Linux manual page"
    checked: 2026-12-09
    expect: ["send ICMP ECHO_REQUEST to network hosts", "ICMP protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A clinic reports that its internet speed test shows 300 Mbit/s download, yet staff say the scheduling application feels slow during busy periods. Files eventually arrive, but screens freeze for two seconds at a time. The ticket contains no errors and no packet loss warning. The technician must explain why a high speed test result can coexist with poor user experience. The answer lies in separating capacity from achieved rate, and rate from responsiveness. Bandwidth describes a ceiling. Throughput describes the rate actually delivered. Latency and delay describe time. Jitter describes variation in that time. A fast but variable path can still feel broken.
:::

## What you need to know

### Bandwidth is capacity, throughput is outcome

Bandwidth is the maximum data rate a link or path can carry, usually measured in bits per second with prefixes such as kbit/s, Mbit/s, or Gbit/s. A 1 Gbit/s Ethernet link has a bandwidth of one billion bits per second before overhead and contention. Throughput is the rate actually achieved for a specific transfer over a specific interval. Throughput is always at or below the smallest bandwidth along the path, and overheads, retransmissions, server limits, disk speed, and competing traffic pull it lower. When a question gives a link speed and an observed transfer rate, the observed rate is throughput.

Goodput is a stricter term for useful application data only, excluding protocol headers and retransmissions. Entry level items may use throughput loosely, but the distinction matters when a large file transfer fills a fast link yet an administrator still reports lower useful rate. Headers consume capacity. TCP retransmissions consume capacity while delivering nothing new. A path can be busy and still deliver modest goodput. Naming the metric prevents false conclusions from a link light or a negotiated interface speed.

Bits and bytes cause avoidable errors. Network rates use bits per second. File sizes on disk often use bytes. One byte equals eight bits. A 100 Mbit/s link cannot move a 100 MB file in one second. It moves at most 12.5 MB per second before overhead. Download managers showing MB per second beside a Mbit per second specification are describing the same transfer in different units. Always convert before comparing a speed test with a file copy timer.

### Latency, delay, round trip time, and jitter

Latency is the time taken for data to travel from source to destination. Delay is often used as a synonym in entry level material, although engineers sometimes split delay into processing, queuing, transmission, and propagation parts. Round trip time measured by ping includes the return trip, so it is roughly twice the one way trip plus processing at both ends. A ping to a local gateway often returns in under a few milliseconds. A ping across a continent can take tens or hundreds of milliseconds. Voice and interactive remote desktop suffer when latency grows, even if throughput stays high.

Jitter is variation in latency between successive packets. Steady 50 ms delay can be easier to handle than delay swinging between 5 ms and 120 ms, because jitter buffers and conversation timing expect predictable arrival. Packet loss is a separate metric. Playback, voice, and video calls degrade first from jitter and loss, while a bulk file transfer mainly suffers from lower throughput and retransmission time. Exam items that mention choppy voice with a fast speed test usually point to jitter or loss rather than bandwidth.

Delay also has a physical floor. Signals travel through fiber at roughly two thirds of light speed in vacuum, and electronics add processing time. Queuing delay grows when a router output buffer fills faster than the link drains it. Bufferbloat describes large queues that keep throughput high while latency balloons under load. A speed test run on an idle path may show low latency. The same test started while uploads saturate the link can show much higher latency. Conditions matter as much as numbers.

### Speed tests and Iperf answer different questions

A browser speed test usually measures throughput to a provider test server, often over multiple parallel TCP connections, and reports download, upload, and a ping based latency figure. It answers a consumer question about the access link under test conditions. It does not prove that a particular office server, VPN tunnel, or application performs well. Results vary with the chosen test server, the time of day, Wi-Fi quality, device capability, and whether the test uses one stream or many parallel streams.

Iperf measures throughput between two endpoints under controlled conditions. A server runs iperf3 in server mode and a client runs tests with chosen duration, direction, parallel streams, and sometimes UDP datagrams with a target rate. Iperf on the LAN can isolate whether a slow transfer is caused by the local network or by the internet path. Iperf to a branch office can compare two directions separately. UDP tests can report jitter and loss directly, which TCP tests hide through retransmission and congestion control.

Interpretation requires discipline. Run the same test from the same endpoint, to the same peer, at a similar load, and record stream count and duration. A single TCP stream can be limited by round trip time and window size on a long path even when capacity remains. Several parallel streams can fill the path and show capacity more clearly. Compare wired against Wi-Fi from the same client. Compare LAN tests against internet tests. Change one variable at a time and write the result in the ticket so the next technician can reproduce it.

## How it works in practice

You suspect the clinic access link. Run a wired Iperf test between the clinic PC and a local server, then repeat toward a branch peer.

```
On the test server
iperf3 -s

On the clinic PC to the local server for 10 seconds
iperf3 -c 192.168.10.25 -t 10

Reverse direction test
iperf3 -c 192.168.10.25 -t 10 -R
```

A result near 940 Mbit/s to the local server proves the wired LAN path can carry gigabit traffic after normal overhead. A result of 60 Mbit/s to the branch peer with the reverse test near 300 Mbit/s points to an asymmetric path or a constrained segment in one direction. A browser speed test cannot give that directional, peer specific evidence. If LAN Iperf is fast and internet tests are slow, escalate with evidence about the provider path. If both are slow from one PC but fast from another, investigate that endpoint, its cable, negotiated interface speed, and local background traffic.

| Metric | What it describes | Unit | Typical tool |
| --- | --- | --- | --- |
| Bandwidth | Maximum capacity of a link | bit/s | Interface specification |
| Throughput | Achieved transfer rate | bit/s | Iperf, file copy timer |
| Latency | Travel time one way or round trip | ms | Ping |
| Jitter | Variation in delay | ms | UDP Iperf, voice tools |
| Packet loss | Share of packets not delivered | percent | Ping, UDP Iperf |

### Worked ticket review: treat the speed test as one measurement

The 300 Mbit/s result reports capacity achieved by that test at that moment. It does not show that the scheduling application's individual requests have short or stable round-trip times during the busy period. The two-second freezes suggest the technician should compare responsiveness and variation while reproducing the user transaction. Record when the delay occurs, the client connection, destination, and whether other users are affected. A latency check can show response-time changes; jitter describes how much delay varies between samples. A throughput tool such as Iperf can measure a controlled path between endpoints, but its result is not an application transaction and should not be presented as one. Compare a quiet period with the reported busy window, and keep the endpoints and test duration consistent. If throughput remains high while latency or jitter rises, the evidence explains why a file can eventually arrive while interactive screens pause. If both measurements look normal but the scheduling request remains slow, collect application-side timing and route the ticket to the service owner. Do not equate a single download result with end-to-end user experience.

:::predict The clinic speed test reports 300 Mbit/s, yet scheduling screens pause for two seconds during busy periods; which measurements should be compared before blaming bandwidth?
Reproduce the same application transaction in quiet and busy periods, recording latency and its variation, then use a controlled Iperf test between fixed endpoints to check path throughput. The download result shows one capacity outcome, not the responsiveness of each application request.
:::
```oca-lab
{
  "id": "ccst-12-clinic-throughput-latency",
  "type": "branch",
  "title": "Separate clinic capacity from interactive delay",
  "start": "symptom",
  "nodes": {
    "symptom": {
      "prompt": "The clinic's speed test shows 300 Mbit/s, but scheduling screens pause for two seconds at lunch. What should the technician establish first?",
      "choices": [
        {
          "label": "Repeat a defined scheduling transaction at busy and quiet times and record response delay and variation.",
          "verdict": "best",
          "outcome": "The ticket gains comparable evidence about the delay users actually experience.",
          "explain": "A speed-test download reports a throughput result for that test. Matching the application transaction across periods helps test the latency and jitter symptom.",
          "next": "compare"
        },
        {
          "label": "Treat the 300 Mbit/s result as proof the application and network are healthy.",
          "verdict": "avoid",
          "outcome": "The reported user pause remains unexplained despite the one bulk transfer measurement.",
          "explain": "Capacity and throughput do not state how quickly or consistently an interactive request completes. Measure the symptom itself."
        }
      ]
    },
    "compare": {
      "prompt": "The application transaction is slow at lunch. What second check can help distinguish path throughput from application responsiveness?",
      "choices": [
        {
          "label": "Run Iperf between the same controlled endpoints and compare throughput without presenting it as an application timing.",
          "verdict": "best",
          "outcome": "The team can compare a path-rate measurement with the separately recorded application delay.",
          "explain": "Iperf measures throughput between endpoints. Keeping that result distinct from application latency prevents a bulk test from being mistaken for user experience."
        },
        {
          "label": "Run a different download test from another location and use its peak number as the application response time.",
          "verdict": "avoid",
          "outcome": "Different endpoints and a bulk transfer cannot explain the timing of the scheduling request.",
          "explain": "A useful comparison keeps endpoints and conditions controlled. Application response time and throughput are separate measurements."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Reporting link speed as achieved speed when a transfer clearly runs slower.
- Comparing MB per second with Mbit per second without the eightfold conversion.
- Blaming bandwidth for choppy voice when jitter and loss are the real defects.
- Trusting one browser speed test to a distant server as proof about a local application.
- Changing test server, stream count, and device at once, which makes results incomparable.
:::

:::exam-lens Exam focus
- Bandwidth is capacity, throughput is achieved rate, and goodput counts useful data only.
- Latency is time, jitter is variation in time, and loss is missing packets.
- Ping round trip time is not one way latency.
- Iperf tests a chosen peer and direction, unlike a generic browser speed test.
- Parallel streams and test duration must be recorded for fair comparison.
:::

## Summary

- Capacity sets a ceiling, achieved rate sits below it, and responsiveness is measured in time.
- Convert bytes to bits by multiplying by eight before comparing rates.
- Jitter and loss harm voice and interactive work even when throughput looks strong.
- Iperf can isolate LAN, branch, and internet paths with repeatable settings.
- Write test peer, direction, streams, and duration into the ticket.
