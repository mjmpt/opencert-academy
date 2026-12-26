---
id: acnt-l-2.5
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-2.5]
lang: en
title: "Core services: DHCP, DNS, HTTP, SSH, FTP, LLDP, ICMP"
summary: "DHCP lends addresses with mask, gateway and DNS options. DNS turns names into records, usually over UDP port 53. HTTPS, SSH and FTP add TLS, encryption or separate data channels. ICMP reports errors and answers echo tests. LLDP announces neighbours on the local link only."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131.txt
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Dynamic Host Configuration Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "RFC 1035, Domain Names (IETF)"
    checked: 2026-12-09
    expect: ["Domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc9110.txt
    title: "RFC 9110, HTTP Semantics (IETF)"
    checked: 2026-12-09
    expect: ["HTTP Semantics"]
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "RFC 4251, Secure Shell (IETF)"
    checked: 2026-12-09
    expect: ["Secure Shell"]
  - url: https://www.rfc-editor.org/rfc/rfc959.txt
    title: "RFC 959, File Transfer Protocol (IETF)"
    checked: 2026-12-09
    expect: ["File Transfer Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc792.txt
    title: "RFC 792, Internet Control Message Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, LLDP (IEEE)"
    checked: 2026-12-09
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A branch office reports a blue Monday: laptops show no network name, websites refuse to load by name yet work by typed IP address, a file transfer to headquarters fails, and the technician cannot remote in to fix anything. Four services fail in four different ways, and each symptom names its own service. The technician works the list service by service instead of replacing the router on instinct.
:::

## What you need to know

### DHCP: addresses on loan

DHCP assigns IP configuration automatically. A client with no lease broadcasts DHCPDISCOVER, a server offers an address in DHCPOFFER, the client requests it in DHCPREQUEST, and the server acknowledges with DHCPACK, including subnet mask, default gateway, DNS server addresses and lease time. The four message pattern is DORA, worth memorising for the exam. Address pools, reservations by MAC address and relay agents that forward broadcasts across routers complete the practical picture. A laptop with an address in 169.254.0.0/16 has told you DHCP failed and self assigned a link local address. Renewal happens halfway through the lease by default, so a wrong lease time causes periodic outages. DHCP failures present as no usable address, wrong gateway or wrong DNS server, all visible in one ipconfig style output. In exam stems, the DISCOVER broadcast and the ACK contents are the facts tested most often.

### DNS: names to addresses

DNS translates human names into IP addresses and other records. A stub resolver on the client asks a recursive server, which walks the hierarchy from root to top level to authoritative servers and caches the answer with a TTL. Record types include A for IPv4, AAAA for IPv6, CNAME for aliases, MX for mail and PTR for reverse lookups. Queries usually ride UDP port 53 for speed, switching to TCP for large responses or zone transfers. The classic symptom pair decides DNS questions: name fails, IP address works, therefore the network path is fine and the resolver or records are broken. Reverse lookups, stale cache and wrong DNS server settings in DHCP options are the usual culprits. Exam stems love the distinction between the name service and the network path. If ping by IP succeeds and ping by name fails, answer DNS before touching cables, routes or firewalls.

### HTTP, SSH, FTP and ICMP in daily use

HTTP carries web requests and responses in plain text on TCP port 80, while HTTPS wraps HTTP in TLS on TCP port 443 for confidentiality and server authentication. SSH provides encrypted remote login and command execution on TCP port 22, replacing insecure Telnet, and can also tunnel other traffic. FTP transfers files using a control connection on TCP port 21 and separate data connections, with passive mode solving many firewall problems, though plain FTP sends credentials unencrypted. ICMP carries echo request and reply used by ping, plus destination unreachable and time exceeded error signals that make traceroute possible. Each service fails in a recognisable accent. HTTP faults show status codes and certificate warnings. SSH faults refuse port 22 or reject credentials. FTP faults connect the control channel then stall on data. ICMP faults return unreachable messages naming the unreachable device or network.

### LLDP and the supporting cast

LLDP lets neighbouring devices announce identity, port description, capabilities, VLANs and power needs on the local link, defined by IEEE 802.1AB. Administrators read LLDP neighbour tables to map topology, verify which switch port a device landed on, and confirm phone and access point details via LLDP-MED extensions. LLDP is link local only and never crosses a router, which is itself an exam point. The supporting cast rounds out management: SNMP polls and traps device health, NTP synchronises clocks so logs correlate, and syslog forwards log messages to a collector. A troubleshooting sequence that uses these services deliberately beats random testing. Check the DHCP lease first, then DNS resolution, then ICMP reachability, then application ports such as 443, 22 or 21, then read LLDP neighbours to confirm physical truth. That order works because each service depends on the layers beneath it, and failure at one level explains symptoms at every level above.

## How it works in practice

The technician runs the service checks in dependency order. The commands below are generic host checks, shown with the expected healthy result.

```text
Service checks in dependency order
 1. Address first:
    ipconfig /all        (Windows)  -> expect DHCP lease,
                                      gateway, DNS servers
    ip addr ; ip route    (Linux)
 2. Name resolution:
    nslookup example.com           -> expect an A record
    ping by name fails, ping by IP works -> DNS fault
 3. Reachability:
    ping gateway ; ping 203.0.113.5
    ICMP unreachable messages name the failing hop
 4. Application port:
    curl -I https://example.com    -> port 443 over TCP
    ssh admin@host                 -> port 22 over TCP
 LLDP neighbour table on the switch confirms
 which device sits on the physical port
```

The branch office checks land in order. One laptop class has a link local address, so DHCP never answered. Another class has correct addresses but nslookup fails, so DNS server settings are wrong in one scope. The file transfer failure traces to FTP data mode against the firewall. Each fix is smaller than the last because the dependency order cleared whole layers at once. Ordering checks by dependency is the transferable skill behind every service question.

### Comparison

| Service | Job | Transport and port | Telltale symptom |
| --- | --- | --- | --- |
| DHCP | Assign address, mask, gateway, DNS | UDP 67 and 68, DORA exchange | Address 169.254.x.x link local |
| DNS | Resolve names to addresses | UDP/TCP 53 | IP works, name fails |
| HTTP / HTTPS | Web content | TCP 80 / TCP 443 with TLS | Status codes, certificate warnings |
| SSH | Encrypted remote admin | TCP 22 | Port refusal, credential rejection |
| FTP | File transfer | TCP 21 control, data follows | Control connects, data stalls |
| ICMP | Errors and echo tests | IP protocol 1, ICMPv6 next header 58 | Unreachable and time exceeded notes |
| LLDP | Neighbour announcements | Link local multicast frames | Neighbour table shows port truth |

Symptom accents identify services faster than port memory. Learn the accent, then confirm with the port.

### Ticket evidence: address assignment versus name lookup
At a small branch, six laptops report that an internal time application is unavailable. Two laptops show an address, mask, gateway, and resolver that match the approved network plan. They can reach the application server by address, but name lookup returns no record. Four other laptops show an automatic private address and have no usable gateway. The first explanation is one failed DNS server because users describe the same application. That explains the two name failures but cannot explain why four devices never received normal settings. The evidence supports two faults: DHCP service or relay reachability for four machines, and a DNS record or resolver response issue affecting the other two.

Keep the layers and services separate. DHCP uses a client broadcast and server exchange to provide configuration, including address, lease, router, and DNS options. A valid lease is evidence that assignment worked at that moment; it does not prove the resolver has the correct application record. DNS maps names to records and may use UDP or TCP port 53 depending on the operation. ICMP echo can test a path, but it does not validate the application protocol. LLDP can help identify the connected switch port and neighbor, but it is link-local discovery and does not assign client addresses.

The ticket should have two device groups and two proof points. For four automatic-address clients, inspect lease state, VLAN, and relay path before renewal. For two correctly addressed clients, compare the queried name, resolver, and returned record against an approved working client. Do not point every laptop at a public resolver: internal names may only exist in the organization resolver, and policy may prohibit external DNS. Also avoid treating a successful lookup as proof of HTTP health. After the record is correct, verify the application response and certificate as separate checks. This sequencing prevents a DNS repair from masking a DHCP fault.

```oca-lab
{
  "id": "hpe3-u01-2-5-branch-services",
  "type": "branch",
  "title": "Separate address and name service faults",
  "start": "classify-clients",
  "nodes": {
    "classify-clients": {
      "prompt": "Four clients have automatic private addresses and no gateway. Two have valid leases and reach the service by IP, but name lookup fails. What is the first response?",
      "choices": [
        {"label": "Open separate DHCP path and DNS path investigations, using one representative from each group.", "next": "verify-service", "verdict": "best", "outcome": "Two independently testable failures are recorded.", "explain": "The addressless group lacks evidence of successful DHCP delivery. The leased group has a name-resolution symptom despite working IP reachability. Separate checks preserve both clues."},
        {"label": "Change every client to a public resolver and close the DHCP issue as a DNS outage.", "verdict": "avoid", "outcome": "Internal records and missing leases remain unaddressed.", "explain": "A resolver change cannot provide an address or gateway, and public DNS may not contain internal names or be permitted by policy."}
      ]
    },
    "verify-service": {
      "prompt": "The two valid clients query the approved resolver and receive no record. The four others still have no lease. Which next action preserves the evidence?",
      "choices": [
        {"label": "Check the internal record and resolver response for the leased clients, while checking VLAN and DHCP relay or server delivery for the others.", "verdict": "best", "outcome": "Each symptom is tested at its owning service boundary.", "explain": "A missing DNS record and absent DHCP lease call for different evidence and owners. Retest both groups after narrowly approved corrections."},
        {"label": "Reboot the branch router and treat any recovery as proof that DNS caused both symptoms.", "verdict": "avoid", "outcome": "A broad reset obscures which service failed.", "explain": "A transient recovery would not distinguish DHCP delivery from DNS data. Capture lease and query results before changing shared infrastructure."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Replacing network hardware for a name failure that ping by IP proves is DNS only.
- Ignoring the 169.254 link local address, which announces a DHCP failure plainly.
- Testing the web application before checking address, gateway and DNS assignment.
- Treating LLDP as routable management traffic instead of link local announcements.
- Forgetting FTP needs a data connection beyond the port 21 control channel.
:::

:::predict Four branch laptops have automatic private addresses and no gateway, while two others have valid leases and can reach the application by IP but fail name lookup. What two service paths should the administrator investigate?
Investigate DHCP delivery or relay reachability for the four clients, then investigate the approved DNS resolver and record for the two clients with valid leases. These are separate evidence groups. A single DNS change cannot supply missing addresses, and renewing a valid lease does not establish that the application name resolves.
:::

:::exam-lens Exam focus
- Recite the DHCP DORA exchange and the contents of the ACK.
- Diagnose name versus IP behaviour as a DNS test.
- Match HTTP, SSH, FTP and ICMP to ports, transports and symptoms.
- Use LLDP neighbour data to verify physical connections.
:::

## Summary

- DHCP lends addresses with mask, gateway and DNS options.
- DNS turns names into records, usually over UDP port 53.
- HTTPS, SSH and FTP add TLS, encryption or separate data channels.
- ICMP reports errors and answers echo tests.
- LLDP announces neighbours on the local link only.
