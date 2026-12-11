---
id: encor-l-4.4
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-4.4]
lang: en
title: "IP SLA configuration and verification for path performance"
summary: "['IP SLA generates scheduled synthetic probes with stored results.', 'Operation type selection follows the measurement question being asked.', 'Responders enable path and one way measurement detail.', 'Thresholds convert crossings into logs or controlled reactions.', 'Timestamped samples align path quality with application complaint windows.']"
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5357.txt
    title: "RFC 5357, A Two-Way Active Measurement Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Two-Way Active Measurement Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2330.txt
    title: "RFC 2330, Framework for IP Performance Metrics (IETF)"
    checked: 2026-12-10
    expect: ["Framework for IP Performance Metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A distribution center reports slow application response every afternoon, yet interface counters show no errors and a single ping test looks normal. Management wants continuous evidence for delay, jitter and loss per path so a provider escalation rests on measurements rather than complaints. The engineer deploys IP SLA ICMP echo operations from the branch to headquarters and to the application server, with scheduled frequency and threshold logging. The lesson covers operation types, responder behavior, result interpretation and reaction thresholds.

## What you need to know

### IP SLA creates synthetic measurements from the device

IP Service Level Agreements let a Cisco device generate controlled probe traffic and record results by operation. An ICMP echo operation sends probes to a target and records success, round trip time and timestamps. UDP echo and jitter operations measure delay variation for voice like traffic. TCP connect operations measure application port reachability and connection setup behavior. DNS and HTTP operations measure name or application response components on supporting platforms. The exam expects students to match operation type to question: echo for basic reachability timing, jitter for voice sensitive variation, TCP connect for service port availability and path echo for hop by hop delay information with responder support. Each operation runs on a schedule with a frequency and lifecycle, so measurement continues while users work. That continuity is the difference from a manually typed ping during an incident. Averages over a window survive the quiet moment problem that closes so many afternoon fault tickets as unreproducible

### Responders and paths change what is measured

Some operations benefit from an IP SLA responder on the target device, which timestamps arrival and departure for one way delay measurement. Without a responder, the source infers round trip behavior from response timing. Path operations use responder support at hops to report per hop delay and loss components. Configuration therefore has a source side operation definition and, where needed, a responder enablement on the target. Verification reads operation state, latest return code, RTT statistics and hop statistics. A return code that reports timeout means probes did not receive timely responses under operation rules. A return code that reports reachability failure points at routing or target availability. Exam reading questions place those codes beside normal forwarding evidence so students do not confuse an operation failure with proof that user traffic failed on every path. The measured path is the path between the selected source interface and target under current routing. Source interface selection therefore belongs in the design record, because a different egress interface can measure a different provider path

### Thresholds turn measurements into reactions

An IP SLA operation alone stores numbers. A reaction configuration watches threshold crossing for metrics such as RTT, jitter or loss and can log an event, send a syslog message or trigger an Embedded Event Manager applet. Threshold types include immediate crossing, consecutive samples and average crossing over a window, depending on platform syntax. The exam objective asks students to configure and verify IP SLA, so the expected pattern includes operation creation, schedule, result verification and reaction awareness. Threshold selection is an operational judgment: a voice path may react at jitter values that a bulk transfer path tolerates. Poor thresholds create alert storms that train operators to ignore IP SLA output. Sound thresholds tie to application service level expectations documented with the application owner. Verification after configuration runs the operation manually once, reads the latest results, waits for scheduled samples and confirms that a simulated threshold crossing produces the intended log line without triggering unintended automation

### Interpreting results during provider disputes

Provider escalation fails when evidence consists of one screenshot from one laptop. IP SLA evidence succeeds when timestamps, operation definitions and destination addresses are recorded over the complaint window. RTT averages with maximum spikes, loss percentages and jitter samples can be aligned with application tickets and interface counters. A path that shows rising delay before loss explains application timeouts that users describe as slowness. A path with stable delay and zero loss during the complaint window redirects investigation toward server response, local queueing or application behavior. The measurement source and target matter in that conclusion: branch router to headquarters server probes do not measure the final server application transaction. Exam stems test that scope discipline by asking what IP SLA can and cannot prove. It can prove network path behavior between measurement endpoints under probe conditions. It cannot prove why an application server response was slow after packet delivery. Stating that boundary makes the evidence stronger in a provider meeting because the claim matches the measurement design

## How it works in practice

The branch router measures ICMP echo delay to the headquarters application server every sixty seconds. The IOS XE fragments create the operation, schedule it and read the accumulated statistics.

```text
BR1(config)# ip sla 10
BR1(config-ip-sla)# icmp-echo 10.44.10.20
BR1(config-ip-sla-echo)# frequency 60
BR1(config-ip-sla-echo)# timeout 5000
BR1(config)# ip sla schedule 10 life forever start-time now
BR1# show ip sla statistics 10
Number of successes: 47
Number of failures: 2
Round trip time(ms): 41/48/96
BR1# show ip sla configuration 10 | include Type
```

The statistics line carries the investigation value. Forty seven successes against two failures during the window, with average round trip time near the afternoon complaint period, supports a path quality problem rather than a total outage. The maximum spike to 96 milliseconds explains intermittent application stalls that a single manual ping at a quiet moment would miss. The team aligns those samples with the help desk ticket times and exports the operation definition into the provider escalation, including source device, target address, frequency and timeout so the provider can reproduce the same measurement endpoints.

A threshold reaction is then added for jitter sensitive operations toward the voice gateway, with logging only for the first change window. The team does not attach an automated remediation applet until the threshold behavior has been observed for several days. That staged restraint is the operational point of the lesson. Measurement first, reaction second and automation third, with verification at each stage, keeps IP SLA as evidence rather than another untested trigger in the network.

### Comparison

| Operation type | Measures | Typical exam use |
| --- | --- | --- |
| ICMP echo | Reachability and round trip time to a target | Basic path delay evidence over time |
| UDP jitter | Delay variation for voice like probes | Voice quality complaint investigation |
| TCP connect | Port reachability and connection timing | Application service availability checks |
| Path echo with responders | Per hop delay and loss components | Locating the hop where delay appears |

## Common pitfalls

- Declaring a path healthy from one manual ping when scheduled IP SLA samples show afternoon spikes.
- Expecting one way delay accuracy without enabling a responder on the target device.
- Setting thresholds so low that routine variation creates an unusable alert storm.
- Attaching an EEM remediation applet before observing threshold behavior over several days.
- Claiming server application slowness is proven when probes only measure network delivery to the server address.

## Exam focus

- Match operation type to reachability, jitter, TCP connect or per hop path questions.
- Configure operation, frequency, timeout, schedule and responder where required.
- Read statistics for successes, failures, average delay and maximum delay.
- Add threshold reactions only with application based values and verified logging.

## Summary

- IP SLA generates scheduled synthetic probes with stored results.
- Operation type selection follows the measurement question being asked.
- Responders enable path and one way measurement detail.
- Thresholds convert crossings into logs or controlled reactions.
- Timestamped samples align path quality with application complaint windows.
