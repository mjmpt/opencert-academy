---
id: ccst-l-1.5b
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-1.5]
lang: en
title: "Name and address services in depth: DNS and DHCP"
summary: "Deepen DNS and DHCP understanding including caches, record types, DORA exchange, leases, relay, and failure signatures."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "Domain Names Implementation and Specification (RFC 1035)"
    checked: 2026-12-09
    expect: ["Domain Name System", "resource records"]
  - url: https://www.rfc-editor.org/rfc/rfc2131.txt
    title: "Dynamic Host Configuration Protocol (RFC 2131)"
    checked: 2026-12-09
    expect: ["Dynamic Host Configuration Protocol", "subnet mask"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Windows Commands)"
    checked: 2026-12-09
    expect: ["Domain Name System (DNS)", "nslookup"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Windows Commands)"
    checked: 2026-12-09
    expect: ["subnet mask", "default gateway", "Dynamic Host Configuration Protocol (DHCP)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A branch laptop boots each morning into a small disaster. The address looks right, mail fails by name, and an old printer keeps a vanished network name in a shortcut. Three days of tickets point at three different culprits until somebody lines the evidence up: the laptop renewed its lease from a relay, the resolver cache held a stale answer, and the printer record pointed at a retired address. Name and address services fail quietly and argue through caches. Depth in DNS and DHCP turns those arguments into five minute verdicts with nslookup and lease views.
:::

## What you need to know

### DHCP exchange, leases, and relay behaviour

DHCP begins with a broadcast Discover from a client with no valid lease. Servers respond with Offer messages carrying a proposed address and parameters. The client broadcasts a Request selecting one offer and announcing its claim. The chosen server acknowledges with a lease containing address, mask, gateway options, DNS servers, lease time, and server identity. Initials DORA summarise the dance. Renewal requests normally occur unicast at half the lease lifetime, with rebinding broadcast later if renewal fails. Expiry returns the client to Discover behaviour and possible 169.254 fallback on IPv4 Windows systems.

Relay agents solve the broadcast boundary. A router or switch interface facing clients can forward DHCP broadcasts as unicast to a configured server, stamping circuit identity data that helps the server assign the correct scope. Without a relay, a central DHCP server cannot hear client broadcasts from other subnets, and those subnets starve despite a healthy server. Scope options differ per subnet, so relay placement and scope design travel together. Reservations bind a client hardware identity to a fixed offered address for printers, servers, and management interfaces that need stable names.

Lease evidence separates assignment faults from service faults. ipconfig /all on Windows shows DHCP enabled state, server address, lease obtained and expiry times. Linux dhclient or systemd network views expose similar grants. Duplicate address detection after allocation protects against conflicts, and conflict logs explain addresses withdrawn minutes after assignment. Server capacity exhaustion presents as new clients failing while renewals succeed, a signature that pool sizing reviews confirm from server statistics.

### DNS records, caches, and resolver paths

DNS zones hold records under names. A records map names to IPv4 addresses. AAAA records map names to IPv6 addresses. CNAME records alias names to canonical names and must not coexist with other data at the same node. MX records direct mail exchangers with preference values. PTR records support reverse mapping from addresses back to names. SRV records advertise services with ports for directory and collaboration systems. TXT records carry policy and verification text. Support tasks usually need A, AAAA, CNAME, MX, and PTR fluency plus recognition of SRV and TXT in service discovery stories.

Caches exist at stub resolvers, operating systems, browsers, and recursive servers. Each cached answer carries a time to live chosen by the authoritative zone. Negative answers for missing names are cached briefly according to zone policy. Stale success and stale failure therefore fix themselves on TTL schedules that frustrated users experience as randomness. Flushing a local cache is a diagnostic that proves cache involvement when the next lookup changes. Permanent fixes live at authoritative data, TTL choices, and resolver configuration.

Resolver selection shapes every query. DHCP may hand out organisational resolvers, router proxies, or public resolvers depending on design. Domain suffix search lists expand short names before querying. Hosts files override all DNS for listed names on each platform. Encrypted DNS transports change who can observe queries and which resolver answers, with enterprise policy controlling choices on managed fleets. nslookup against a named server bypasses local cache and suffix logic, which is why its server header line matters more than the answer alone during incidents.

### Failure signatures that separate the two services

DHCP failure signatures include 169.254 fallback addresses, duplicate address conflicts, correct addresses with wrong gateways from rogue servers, and leases from the wrong scope after moves. A rogue DHCP server on a LAN races the legitimate server and wins sometimes, explaining intermittent wrong gateways that follow no pattern. Switch features such as DHCP snooping counter rogue servers on managed networks. Scope exhaustion and relay misconfiguration remain the steady causes in documented designs.

DNS failure signatures include address success with name failure, wrong address answers from stale caches or hosts edits, slow resolution delays that vanish for IP targets, and single name failures that survive resolver changes. IPv6 AAAA answers can break dual stack clients when IPv6 paths are incomplete, producing delays while IPv4 would succeed instantly. Testing both families by name avoids declaring DNS healthy from an IPv4 only answer during IPv6 incidents.

Combined evidence order is fixed. Read the lease first to learn address, gateway, and configured resolvers. Ping gateway by address to prove local path. Ping target by address to prove routed path. Query the target name with nslookup against both the configured resolver and a known good resolver. Compare answers and record types. Each result exonerates one service and indicts the other with evidence a vendor or senior engineer can act on without repeating the visit.

## How it works in practice

Run the combined evidence order on a Windows laptop where mail by name fails while address tests pass.

```
Windows evidence order
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 203.0.113.25
nslookup mail.example-office.test
nslookup mail.example-office.test 192.168.20.53
ipconfig /displaydns
```

Lease output names the configured resolver. Gateway and target address replies clear DHCP assignment validity and routed reachability. Default nslookup exposes the answering server header for comparison with a direct query to the known resolver. The displaydns view shows cached answers and remaining TTL values. Divergent answers between paths indict cache or resolver selection. Identical wrong answers at a known good server indict authoritative zone data. DHCP is exonerated or indicted by lease fields before DNS theory begins.

| Signature | Likely service | Decisive test | Permanent fix direction |
| --- | --- | --- | --- |
| 169.254 address | DHCP | Lease view shows no grant | Server, relay, scope, cable path |
| Wrong gateway intermittently | DHCP rogue or scope error | Lease server identity review | Remove rogue, fix scopes and relays |
| IP ping works, name fails | DNS | nslookup versus address ping | Resolver data or cache correction |
| Name resolves wrongly | DNS cache or hosts file | Direct server query comparison | Authoritative data, flush as proof |
| Slow names, fast addresses | DNS family or path | A and AAAA queries | Resolver path and IPv6 completeness |

### Worked ticket review: distinguish a lease from a name record

The laptop's address looks right, but that only establishes what configuration it currently holds. Check the lease source and renewal time to confirm the relay delivered a current offer for the correct subnet. Then query the configured resolver for the mail service and compare the answer with the expected current record. A stale local cache can preserve an old result even after an authoritative record changed, so note whether a fresh lookup from another client or resolver differs. The printer shortcut is a separate record issue: if its name points to a retired address, clearing the laptop cache will not update the record owner or fix the printer's address. Coordinate the correction with whoever administers the zone, then verify the answer from the branch resolver after the relevant cache lifetime. Keep DHCP evidence and DNS evidence in distinct ticket fields, because successful renewal does not prove name resolution and a correct DNS answer does not prove the host has a valid lease. This avoids cycling through resets that erase evidence without fixing the source.

:::predict The branch laptop renewed through a relay, mail fails by name, and a printer shortcut resolves to a retired address; what should be checked independently?
Verify the laptop's lease source, subnet, and renewal state, then inspect the resolver's mail answer and the printer record separately. Compare stale cached results with a fresh query and confirm the corrected record propagates; a valid DHCP lease cannot repair DNS data.
:::

:::warning Common pitfalls
- Blaming DNS generators when the client never received a lease.
- Flushing caches repeatedly as a permanent cure for wrong authoritative data.
- Ignoring rogue DHCP servers behind intermittent wrong gateways.
- Testing IPv4 names only during dual stack delays.
- Letting printers drift addresses nightly instead of reserving leases.
:::

:::exam-lens Exam focus
- DORA summarises Discover Offer Request Acknowledgement.
- Relays carry DHCP broadcasts across routed boundaries.
- Reservations stabilise infrastructure addresses.
- Caches turn DNS answers into TTL timed evidence.
- nslookup against a named server separates cache from authority.
:::

## Summary

- Lease evidence comes before name evidence in order.
- Rogue assignment sources explain intermittent gateway faults.
- Record families matter in dual stack incidents.
- Direct queries prove resolver or zone faults.
- Reservations end renumbering confusion for fixed devices.
