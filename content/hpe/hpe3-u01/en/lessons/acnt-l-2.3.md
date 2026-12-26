---
id: acnt-l-2.3
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-2.3]
lang: en
title: "The TCP three way handshake"
summary: "TCP opens with SYN, SYN ACK, then ACK. Each SYN consumes one sequence number. Both directions confirm send and receive counters. Missing or refused segments localise the fault precisely. UDP has no handshake."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc793.txt
    title: "RFC 793, Transmission Control Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Transmission Control Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc768.txt
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-12-09
    expect: ["User Datagram Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A help desk ticket says a laptop can ping the database server yet the application times out before login. The packet capture shows a single SYN leaving the laptop and no reply at all. The technician recognises the pattern immediately: if step one of the TCP handshake gets no answer, no session exists, and the fault sits with reachability of the port, a firewall rule, or the service itself, not with the application login code.
:::

## What you need to know

### Why TCP needs a handshake

TCP provides reliable, ordered, end to end delivery. Before data flows, both ends must agree on initial sequence numbers and confirm they can reach each other and receive in both directions. The three way handshake does that agreement exchange. The client sends SYN with its initial sequence number. The server replies SYN ACK with its own initial sequence number plus an acknowledgement of the client value. The client sends a final ACK acknowledging the server value. Only then does the connection count as established and data segments flow. Three segments are used instead of two so that both sides confirm sending and receiving separately, which protects against old duplicated connection requests from earlier sessions. Each direction gets its own sequence space, so the conversation is really two coordinated streams. The handshake also carries options such as maximum segment size and window scaling in modern implementations. For the exam, the essential model is flags plus sequence arithmetic: SYN consumes one sequence number, and ACK values point at the next byte expected.

### Reading the three segments

Segment one: client to server, SYN flag set, sequence number X, no data. The client now counts as half open, because it has sent its opening value and waits. Segment two: server to client, SYN and ACK flags set, sequence number Y, acknowledgement number X plus one. The server confirms receipt of the client opening and offers its own opening value. Segment three: client to server, ACK flag set, sequence number X plus one, acknowledgement number Y plus one. Both sides now hold confirmed send and receive counters, and the client may attach data to this third segment in modern stacks. A capture question usually asks which segment contains the first data, which flag combination appears on the server reply, or what acknowledgement number the client sends. The arithmetic pattern is testable: every SYN consumes one number, every ACK names the next expected byte. Write X and Y values beside each segment in your notes and the questions become bookkeeping instead of memory tests.

### Teardown and connection states

Closing mirrors opening discipline. One side sends FIN with its sequence number, the other acknowledges it, the second side sends its own FIN when ready, and the first side acknowledges that. Four segments result because each direction closes separately, unlike the three segment open where the server combines its SYN and ACK. States in textbooks include LISTEN on the server waiting, SYN SENT on the client, SYN RECEIVED on the server after the reply, and ESTABLISHED on both after the final ACK. TIME WAIT lingers on the side that closes first, protecting against stray delayed segments. Exam stems use these states to ask what a host is waiting for. SYN SENT means waiting for the server SYN ACK, so a timeout there points at the server, the path, or a firewall. ESTABLISHED means the handshake completed, so later faults belong to data, ports for other services, or the application layer. UDP has no handshake at all, which makes it the contrast answer whenever a stem mentions connectionless transport.

### Failure patterns in captures

Four capture patterns cover most tickets and exam stems. One: SYN with no reply, meaning the server is down, the port is closed with silent drop, or a firewall blocks the path. Two: SYN answered by RST, meaning the host is reachable but nothing listens on that port, a refusal rather than a timeout. Three: SYN and SYN ACK exchange with no final client ACK, meaning the return path or a stateful device breaks the sequence. Four: handshake completes, then RST mid session, meaning the service crashed or a device reset the flow. Reading the pattern aloud, segment by segment, replaces guessing. The laptop ticket showed pattern one: one SYN, silence, application timeout. The fix list therefore started at server availability and firewall policy for that port. Learn to narrate a capture in flags and sequence numbers before proposing any fix, because the correct repair depends entirely on which segment never arrived.

## How it works in practice

The capture is annotated with sequence values so the arithmetic is visible. Initial values X and Y are chosen by each stack at connection start.

```text
Client 192.168.1.10:52341 -> Server 203.0.113.5:443
 1. flags SYN, seq = X          (client initial value)
 2. flags SYN+ACK, seq = Y, ack = X+1   (server initial value)
 3. flags ACK, seq = X+1, ack = Y+1     (client confirms)
 Established: data segments may flow both ways

Failure reads:
 SYN only, no reply    -> port blocked or service down
 SYN answered by RST   -> reachable, nothing listening
 No third segment      -> return path or stateful break
 RST after ESTABLISHED -> service crash or reset device
```

Annotating X and Y takes ten seconds on paper and removes all doubt about acknowledgement values. In the ticket, segment one had no segment two at all, so the diagnosis was a blocked or absent service on port 443. No password reset or browser reinstall was relevant. Handshake literacy converts a timeout message, which says almost nothing, into a precise statement about which direction failed.

### Comparison

| Segment | Flags | Sequence field | Acknowledgement field |
| --- | --- | --- | --- |
| 1 Client SYN | SYN | X | None |
| 2 Server SYN ACK | SYN and ACK | Y | X plus 1 |
| 3 Client ACK | ACK | X plus 1 | Y plus 1 |
| Data after open | ACK, usually PSH on push | Next free byte number | Next expected byte |

SYN consumes one sequence number. That single fact generates every acknowledgement value in the table.

:::warning Common pitfalls
- Expecting data before the third segment completes the handshake.
- Reading a missing SYN ACK as an application fault instead of a reachability or port fault.
- Confusing an RST refusal with a silent timeout on a blocked port.
- Forgetting that each direction carries its own sequence space.
- Treating UDP as if it also performs a three way handshake.
:::

:::exam-lens Exam focus
- Order the SYN, SYN ACK and ACK segments with flags and values.
- Compute acknowledgement numbers from initial sequence values.
- Read failure patterns from which segment is missing or refused.
- Contrast TCP connection setup with connectionless UDP.
:::

### Case review: distinguish silence, refusal, and a completed open

A service desk ticket says a workstation cannot open a database session, but name resolution and a ping to the database host succeed. The capture shows three connection attempts at regular intervals. Each attempt contains a SYN from the workstation to the expected server address and port, with no SYN ACK or RST returning. That is silence, not a refusal. A reachable host that has no listener often returns a reset, while a firewall or an unavailable return path may silently discard traffic. Ping success proves only that an ICMP exchange succeeded under the current policy. It does not prove that the database TCP port is reachable.

The competing explanations should be tested with low-impact, authorized checks. Confirm the configured destination address and port against the service owner’s record. Ask the server administrator to verify the service state and listening socket from the host. Review the approved firewall rule and its counters for the client subnet, destination, and port. Compare a working client from the same VLAN and a known-good client from another permitted segment. If the server is listening and the firewall counter shows denied connection attempts from the affected subnet, policy scope is the likely cause. If the server has no listener and local service status shows stopped, a host-side service issue is stronger. This evidence is more useful than repeatedly restarting the client application.

If the capture instead shows SYN followed by RST, the host or an intervening device actively rejected the attempt. Confirm which device generated the reset by checking TTL, interface captures, and server logs; a reset alone does not identify its source with certainty. If SYN, SYN ACK, and the final ACK all appear, the transport connection opened. A later login error then belongs to a higher stage such as credentials, application policy, or data exchange. Keep the stages separate so a working handshake is not misreported as a successful application transaction.

Sequence values provide a consistency check. If the client sends SYN with initial sequence X, the server’s SYN ACK acknowledges X plus one and carries its own initial sequence Y. The client’s final ACK acknowledges Y plus one. SYN consumes a sequence number even though it carries no application byte. These values help identify missing or unexpected segments, but they do not reveal why a segment was lost. Use them with timestamps, direction, interface location, and device logs. UDP offers no comparable opening handshake, so a missing UDP response must be analyzed through the application protocol and path evidence rather than by expecting SYN flags.

:::predict A client sends repeated SYN segments to a server, receives no reply, and can ping that host. Has TCP opened, and what should be checked next?
TCP has not opened because the SYN ACK and final ACK are absent. Verify the destination port, server listener state, and relevant firewall counters with the service and network administrators.
:::

## Summary

- TCP opens with SYN, SYN ACK, then ACK.
- Each SYN consumes one sequence number.
- Both directions confirm send and receive counters.
- Missing or refused segments localise the fault precisely.
- UDP has no handshake.
