---
id: cbr-l-4.3
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.3]
lang: en
title: "Deep packet inspection, packet filtering and stateful firewalls"
summary: "How stateless packet filtering, stateful inspection and deep packet inspection decide what to allow, what each can and cannot detect, their performance and visibility trade-offs, and what their logs tell an analyst."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/deep_packet_inspection
    title: "Deep packet inspection (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["packet"]
  - url: https://csrc.nist.gov/glossary/term/stateful_inspection
    title: "Stateful inspection (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["stateful"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-25
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturer's branch offices connect to headquarters through routers with simple access lists. An incident review found that malware on a branch PC reached the internet over TCP port 443, carrying its command traffic in a custom protocol that was not HTTPS at all. The ACL allowed it because it only checked the port. The network architect proposes replacing the branch routers' ACLs with stateful firewalls, and the security architect argues for next-generation firewalls with deep packet inspection. The SOC lead is asked to explain the difference to the budget committee, including what the SOC would see in each case.
:::

## What you need to know

### Stateless packet filtering

A **packet filter** examines each packet on its own, against rules based on header fields: source and destination IP address, protocol, and source and destination port (and sometimes TCP flags). It keeps **no memory** of previous packets. Router access control lists are the classic example.

- **Strengths**: very fast, simple, cheap; useful at network edges to drop obviously unwanted traffic.
- **Weaknesses**: cannot tell whether a packet belongs to a legitimate conversation, so return traffic needs broad rules (for example, allowing all inbound TCP from high ports); easy to fool with spoofed packets or crafted flags; no knowledge of applications or content.

### Stateful inspection

A **stateful firewall** tracks the **state of each connection** in a state table: the 5-tuple, TCP state (SYN sent, established, closing), sequence numbers and timeouts. NIST describes stateful inspection as examining packets in the context of the connection they belong to. An outbound connection creates a state entry, and return packets are allowed only if they match an existing entry.

- **Strengths**: blocks unsolicited inbound packets that do not belong to an allowed session, prevents many spoofing and TCP flag tricks, simpler rule sets ("allow outbound web, return traffic automatic"), logs connection start and end with byte counts.
- **Weaknesses**: still decides on headers and state, not content. Malware tunneling a custom protocol over an allowed port passes. State tables can be exhausted by floods.

### Deep packet inspection (DPI)

**Deep packet inspection** examines the **payload** (application data) of packets, not only headers, and often reassembles streams to understand the application protocol. It is used in next-generation firewalls, IPS, application control and some proxies.

- **What it can do**: identify applications regardless of port (detect SSH on port 443), check that traffic on a port really follows the expected protocol, match IPS signatures in payloads, filter URLs and file types, detect malware in transfers, and apply data loss rules.
- **Weaknesses**: needs more processing power, can add latency; blind to encrypted payloads unless the device decrypts TLS; privacy and legal considerations; more complex to tune.

### Comparison

| Feature | Packet filter | Stateful firewall | DPI / NGFW |
|---|---|---|---|
| Looks at | Headers per packet | Headers + connection state | Headers, state and payload |
| Remembers sessions | No | Yes | Yes |
| Knows the application | No (port only) | No (port only) | Yes |
| Detects protocol misuse on allowed port | No | No | Yes |
| Handles return traffic | Broad rules needed | Automatically | Automatically |
| Performance cost | Lowest | Low to moderate | Highest |
| Encrypted payloads | n/a | n/a | Blind unless decrypting |
| Typical logs | Permit/deny per rule | Connection built/teardown, bytes, NAT | Application, user, threat, URL, file verdict |

### What the SOC sees from each

- **Packet filter logs** (if enabled): a line per matched rule with addresses and ports. Useful for denied scans; little context.
- **Stateful firewall logs**: connection start, end, duration, bytes in each direction, NAT mapping. Useful for timelines and data volumes.
- **DPI / NGFW logs**: application identified, user, URL category, IPS signature matches, file names and verdicts. Useful for understanding what the traffic actually was.

### Next-generation firewalls in the SOC

Most current enterprise firewalls combine all three methods in one device and add application identification, user identity from the directory and threat signatures. For an analyst this means a single log line may carry the five-tuple, the connection state, the application name, the user and a threat verdict. Read each field for what it is: a "deny" from a port rule says nothing about content, while a "threat detected" verdict comes from DPI and should name the signature that matched. When TLS is not decrypted, the firewall sees only metadata such as the server name and certificate, so content-based verdicts are not possible for that traffic.

## How it works in practice

The SOC lead replays the branch malware incident against each option.

```text
Malware C2: custom binary protocol over TCP 443 from branch PC 10.30.1.25 to 203.0.113.90

Option A: router ACL (current)
  access-list 110 permit tcp 10.30.1.0 0.0.0.255 any eq 443
  Result: PERMITTED. ACL sees TCP to port 443 only.
  SOC visibility: none (ACL logging off for permits)

Option B: stateful firewall
  Rule: allow branch_lan -> any tcp/443
  Result: PERMITTED. Valid TCP handshake, established state, port allowed.
  SOC visibility: "Built outbound TCP 10.30.1.25:50112 -> 203.0.113.90:443"
                  "Teardown TCP ... duration 0:04:58 bytes 18,440"
                  (repeated every 5 minutes -> beaconing visible in logs)

Option C: NGFW with DPI
  Rule: allow branch_lan -> any application=ssl, web-browsing
  DPI: traffic on 443 is not TLS (no valid ClientHello) -> application=unknown-tcp
  Result: BLOCKED by policy "deny unknown-tcp to internet"
  SOC visibility: "app=unknown-tcp dst_port=443 action=deny rule=block-unknown src_user=branch\pc25"
```

### Interpreting the replay

The ACL let the malware through and left no trace. The stateful firewall also let it through, but its connection logs would have shown a regular five-minute pattern that a SIEM beaconing rule could catch. DPI recognized that the traffic on port 443 was not TLS and blocked it, logging the user and application. The SOC lead recommends NGFWs at branches, with TLS inspection limited by policy, and notes that the stateful logs are still valuable for timelines.

### Packet filters still have a place

Simple ACLs remain useful on core routers and internet edges to drop obviously bad traffic early (for example, spoofed private source addresses arriving from the internet), protecting the more expensive inspection devices behind them.

### Check what the inspection point could see
Two teams disagree about a blocked file. The perimeter record shows a permitted encrypted connection. A gateway report names the attachment and the policy that blocked delivery. Confirm where the approved gateway processes the decrypted content and whether the two records describe the same request. A permitted transport session can carry a request that the application gateway subsequently rejects. If neither system has access to the decrypted content, a claim about a specific attachment needs another source, such as a mail delivery record.

:::predict The firewall permits an established HTTPS session, while deep packet inspection flags a suspicious request body inside it. Why can the stateful rule and DPI result differ?
Stateful filtering evaluates connection state and headers, while DPI examines application content; the request can belong to a valid session yet contain suspicious content.
:::

:::warning Common pitfalls
- **Assuming port equals application.** Attackers tunnel other protocols over 80 and 443.
- **Thinking stateful means content-aware.** Stateful firewalls track sessions, not payloads.
- **Expecting DPI to see inside TLS without decryption.** It sees metadata only unless it decrypts.
- **Disabling permit logging everywhere.** Connection logs are often the only record of C2.
- **Ignoring performance.** Full DPI on high-speed links needs capacity planning.
:::

:::exam-lens Exam focus
- Compare packet filtering, stateful inspection and deep packet inspection.
- Explain what each can detect and what it misses.
- Identify which technology produced a given log and what it shows.
- Recognize protocol misuse on allowed ports as a DPI use case.
:::

## Summary

- Packet filters check headers per packet with no memory.
- Stateful firewalls track connections and allow only matching return traffic.
- DPI examines payloads to identify applications and threats.
- Each step adds visibility and processing cost.
- Encrypted traffic limits DPI unless decryption is used.
