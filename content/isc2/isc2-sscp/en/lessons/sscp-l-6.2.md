---
id: sscp-l-6.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.2]
lang: en
title: "Network attacks: reconnaissance, spoofing, denial of service and interception"
summary: "Network attacks follow paths from reconnaissance through exploitation to sustained harm. Spoofing and man in the middle attacks subvert address, name or session trust. Denial of service exhausts bandwidth, connections or application resources. Eavesdropping succeeds where traffic lacks encryption or physical protection. Defence pairs attack understanding with segmentation, filtering, monitoring and rate limits."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Intrusion Detection and Prevention Systems"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines on Firewalls and Firewall Policy"]
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "RFC 1035, Domain Names (IETF)"
    checked: 2026-12-10
    expect: ["Domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc793.txt
    title: "RFC 793, Transmission Control Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Transmission Control Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Users report that a busy ordering portal loads slowly at peak times, security logs show repeated connection attempts from many addresses, and one manager insists the slowdown is a distributed attack while developers blame a database query. The duty analyst must separate capacity pain from hostile traffic using packet and flow evidence before anyone buys emergency mitigation. This lesson explains major network attack families, their observable footprints, and the defensive responses matched to each footprint.
:::

## What you need to know

### Reconnaissance and scanning

Attackers map targets before striking. Port scans discover open services, banner grabbing identifies software versions, and DNS enumeration lists hosts and mail servers. Host discovery probes ranges for live systems. Footprints include many short connections to sequential ports, unusual destinations from one source, and queries for records the organisation does not normally publish. Scans are noisy but useful intelligence for fixing exposure: forgotten test services, management interfaces facing the internet, and stale subdomains managed by nobody. Defence starts with minimising exposed services, filtering management paths, monitoring scan patterns and alerting on enumeration bursts. Exam stems about slow probes, version banners or host lists point to reconnaissance. Treat scan evidence as attacker preparation, verify what services are truly exposed, and close unnecessary doors rather than celebrating the firewall that logged the attempt.

### Spoofing and man in the middle attacks

Spoofing forges identity at some layer. IP spoofing fakes source addresses, ARP poisoning redirects local traffic through an attacker machine, DNS spoofing plants false name answers, and rogue access points impersonate trusted wireless networks. Man in the middle attacks intercept communication between parties by subverting routing, name resolution, certificates or wireless association, then reading or altering traffic that lacks end to end protection. Footprints include sudden gateway MAC changes, certificate warnings, duplicate addresses and traffic paths taking impossible detours. Defences layer where trust is checked: switched network protections against ARP abuse, authenticated DNS where supported, certificate validation discipline, encrypted transport with verified endpoints, and monitoring for address binding changes. Exam stems mentioning redirected logins, fake gateways or warning banners point here. The fix authenticates the path or endpoint, rather than merely encrypting to whoever answers.

### Denial of service and resource exhaustion

Denial of service attacks exhaust some resource users need. Volumetric floods saturate links, protocol attacks exhaust connection tables with half open handshakes, application floods consume server workers with expensive requests, and amplification attacks trick reflectors into multiplying traffic toward victims. Distributed attacks marshal many sources, defeating simple source blocks. Slow portals at peak hours may instead be capacity, database locks or inefficient queries, which is why flow evidence matters before mitigation purchases. Defence applies at the right layer: upstream provider filtering and content delivery absorption for volume, SYN cookies and connection limits for protocol exhaustion, request rate limiting and caching for application floods, and closing open reflectors you operate. Availability engineering such as redundancy and graceful degradation bounds harm during attacks. Exam options should match defence layer to attack layer. Blocking one address against a distributed flood, or buying bandwidth for an application bug, fails that match.

### Interception, injection and port abuse

Passive eavesdropping reads unencrypted traffic on shared media, compromised switches or rogue wireless. Active injection inserts packets or alters streams, exploiting weak session checks. Redirect and session hijacking steal authenticated conversations where tokens are exposed or predictable. Switch port abuse includes MAC flooding that degrades switches into hubs, rogue DHCP servers handing false gateways, and spanning tree manipulation creating loops or black holes. Defences include encryption for sensitive flows, port security limiting learned addresses, DHCP snooping with trusted uplinks, dynamic ARP inspection where supported, and monitoring configuration changes on network devices. Each defence maps to a layer where trust was assumed. Exam stems mentioning credentials crossing open wireless, sudden new DHCP servers or switches flooding unknown destinations point to these families. Authenticate infrastructure services, encrypt sensitive traffic, and alert on topology changes that quiet networks should never produce.

## How it works in practice

The analyst separates slow legitimate traffic from hostile patterns in flow records. The extract below shows the evidence used for the portal decision.

```text
Flow review extract, ordering portal at peak time
Legitimate peak pattern:
  Many short HTTPS sessions from customer address ranges
  Response times tracked database lock waits, worst at checkout queries
Hostile pattern also present:
  Repeated connection attempts to 22, 23 and 3389 from rotating addresses
  No successful sign in, attempts stopped at filtering rules
Packet sample notes from capture at portal edge:
  09:41:02 source varied dest portal:443 flags SYN packets large volume
  09:41:03 source varied dest portal:443 flags ACK packets matching replies
  Conclusion: portal slowness tracked database waits, scan noise was separate
Actions: database query fixed, management ports confirmed closed externally, alerts kept
```

Evidence split the incident into two problems with different owners. Customers legitimately hammered checkout queries, while scanners probed closed management ports from rotating addresses. Buying flood mitigation for the portal would have left the database bug untouched, and tuning the database alone would have left the exposure questions unasked. Matching defence to layer prevented both errors. For the exam, name the attack family from its footprint, verify with flow or packet evidence, and choose mitigation at the layer being exhausted or deceived. Capacity pain and hostile traffic can coexist and usually need separate fixes.

### Comparison

| Attack family | Observable footprint | Layer matched defence |
| --- | --- | --- |
| Reconnaissance scan | Sequential port probes and banner requests | Minimise exposed services and alert on enumeration |
| Spoofing or interception | Gateway changes, certificate warnings, detoured traffic | Authenticate endpoints and infrastructure services |
| Volumetric denial of service | Link saturation from many sources | Upstream filtering, absorption capacity and redundancy |
| Protocol exhaustion | Half open connections consuming tables | SYN protections, timeouts and connection limits |
| Application flood | Expensive requests consuming workers | Rate limits, caching and application efficiency fixes |

Footprints name the family, and layer matching names the defence. Flow and packet evidence separate capacity faults from hostile traffic before spending.

:::predict A monitoring alert reports a sudden increase in traffic to the public portal. The marketing team launched a campaign at the same time. What would help distinguish legitimate demand from a service availability incident?
Compare completed transactions, failure rates, response times and traffic patterns with earlier campaigns. Ask the service owner for the expected audience and timing. A higher request count alone cannot identify intent. If users are losing service, invoke the availability response procedure while the team evaluates the cause. Preserve the relevant monitoring interval so responders can correlate changes across the provider and application layers.
:::

:::warning Common pitfalls
- Buying volumetric mitigation for slowdowns actually caused by database locks or queries.
- Blocking one source address against distributed attacks with rotating infrastructure.
- Encrypting traffic to an unauthenticated endpoint while interception redirects sessions.
- Celebrating firewall logs of scans while exposed management services stay open.
- Ignoring rogue DHCP, ARP poisoning or switch flooding as mere network oddities.
:::

:::exam-lens Exam focus
- Recognise reconnaissance footprints and close exposed services they reveal.
- Identify spoofing, man in the middle and interception from trust failures.
- Classify denial of service by exhausted layer and match mitigation there.
- Use flow and packet evidence to separate attacks from capacity faults.
- Harden switch and name infrastructure against redirection and rogue services.
:::

## Summary

- Network attacks follow paths from reconnaissance through exploitation to sustained harm.
- Spoofing and man in the middle attacks subvert address, name or session trust.
- Denial of service exhausts bandwidth, connections or application resources.
- Eavesdropping succeeds where traffic lacks encryption or physical protection.
- Defence pairs attack understanding with segmentation, filtering, monitoring and rate limits.
