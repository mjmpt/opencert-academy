---
id: ccst-l-1.5
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-1.5]
lang: en
title: "Applications and protocols"
summary: "Describe TCP UDP FTP SFTP TFTP HTTP HTTPS DHCP DNS ICMP and NTP by function transport port and reliability."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9293.txt
    title: "Transmission Control Protocol (RFC 9293)"
    checked: 2026-12-09
    expect: ["Transmission Control Protocol", "three-way handshake"]
  - url: https://www.rfc-editor.org/rfc/rfc768.txt
    title: "User Datagram Protocol (RFC 768)"
    checked: 2026-12-09
    expect: ["User Datagram Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9110.txt
    title: "HTTP Semantics (RFC 9110)"
    checked: 2026-12-09
    expect: ["Hypertext Transfer Protocol", "HTTP semantics"]
  - url: https://www.rfc-editor.org/rfc/rfc959.txt
    title: "File Transfer Protocol (RFC 959)"
    checked: 2026-12-09
    expect: ["File Transfer Protocol", "data connection"]
  - url: https://www.rfc-editor.org/rfc/rfc2131.txt
    title: "Dynamic Host Configuration Protocol (RFC 2131)"
    checked: 2026-12-09
    expect: ["Dynamic Host Configuration Protocol", "subnet mask"]
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "Domain Names Implementation and Specification (RFC 1035)"
    checked: 2026-12-09
    expect: ["Domain Name System", "resource records"]
  - url: https://www.rfc-editor.org/rfc/rfc792.txt
    title: "Internet Control Message Protocol (RFC 792)"
    checked: 2026-12-09
    expect: ["Internet Control Message Protocol", "Echo Request"]
  - url: https://www.rfc-editor.org/rfc/rfc5905.txt
    title: "Network Time Protocol Version 4 (RFC 5905)"
    checked: 2026-12-09
    expect: ["Network Time Protocol", "synchronization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A user reports that the shared drive works, web pages load slowly, the printer clock drifts by minutes, and a new laptop shows an address beginning with 169.254. Five complaints sound unrelated until protocol names sort them. The shared drive uses file services over TCP. Web pages use HTTP over TCP, secured as HTTPS. Time drift points at NTP. An address in 169.254.0.0/16 signals DHCP failure and local automatic addressing. Each protocol has a job, a transport, and common ports. Entry level support is largely recognising which named service owns the symptom.
:::

## What you need to know

### Transport choices: TCP reliability versus UDP speed

TCP provides a connection oriented, reliable byte stream. Endpoints complete a three way handshake, sequence numbers order the stream, acknowledgements confirm receipt, lost segments are retransmitted, and flow and congestion controls pace sending. TCP suits web traffic, file transfer, email submission, secure shell, and any service where missing bytes corrupt the result. The cost is overhead and head of line waiting: one lost segment can delay later data until retransmission arrives because the receiving application expects bytes in order.

UDP provides connectionless datagrams with no handshake, no retransmission, and no ordering guarantee. Header size is small and latency is predictable, which suits DNS queries, DHCP, NTP, streaming media, voice, and online games. Applications that need reliability over UDP must build it themselves or tolerate occasional loss. DNS mostly uses UDP port 53 for short queries and switches to TCP for large responses or zone transfers. DHCP offers and requests ride UDP broadcast. NTP uses UDP port 123 with timestamps exchanged in both directions.

A useful exam reflex pairs each application with its transport. FTP, SFTP, HTTP, HTTPS, SSH, and SMTP run over TCP. DNS, DHCP, TFTP, SNMP queries, NTP, RTP media, and ICMP driven tools feel datagram like, with ICMP itself sitting beside IP rather than inside TCP or UDP. TFTP is the instructive exception among file transfer names: despite a file transfer job, it rides UDP port 69 and trades features for simplicity, which is why it appears in device boot and configuration contexts.

### File transfer and web protocols

FTP is an older file transfer protocol using TCP port 21 for control and separate data connections. It sends credentials and file contents without encryption unless an explicit secure variant is added. SFTP is a different protocol with a similar name. SFTP runs as a subsystem of SSH over TCP port 22 and encrypts credentials and data. FTPS wraps FTP in TLS and is a third variant. Exam options exploit the near identical names. Match the security property: plain FTP exposes data, SFTP secures file transfer inside SSH, FTPS secures FTP with certificates.

HTTP is the web transfer protocol defined by semantics for requests and responses, methods such as GET and POST, status codes, and headers. Plain HTTP uses TCP port 80 and carries content readable by any device on the path. HTTPS wraps HTTP in TLS over TCP port 443, authenticating the server with a certificate and encrypting the exchange. A certificate warning in a browser points at HTTPS identity problems, not at Ethernet faults. Redirects from port 80 to port 443 are normal site behaviour, while a blocked port 443 rule produces connection failure after DNS and routing succeed.

File transfer support tasks follow protocol ports. A firewall permitting port 22 but blocking port 21 breaks FTP while SFTP works. Passive versus active FTP data connections complicate firewall rules because data channels use additional ports and direction. TFTP needs no authentication and no encryption, so its remaining niche is trusted local device provisioning. Help desk guidance should never send production credentials through plain FTP or TFTP when SFTP or HTTPS managed transfer is available.

### Infrastructure protocols behind every symptom

DHCP assigns IP address, subnet mask, default gateway, and DNS server addresses to clients automatically. The classic exchange is Discover, Offer, Request, Acknowledgement, often taught as DORA. A client that fails to obtain a lease may configure a link local 169.254 address on IPv4. That address reaches only local link peers, if at all, and it explains a laptop that appears cabled yet reaches nothing beyond its own segment. Renewal timers normally refresh leases before expiry, so intermittent address loss can follow DHCP server or relay faults.

DNS turns names into addresses and holds many record types. A records and AAAA records return IPv4 and IPv6 addresses. CNAME records alias one name to another. MX records name mail servers. PTR records support reverse lookups. Browsers cache answers, operating systems cache answers, and servers cache answers, each with a time to live. A ping by IP address that succeeds while a ping by name fails isolates DNS. A ping by name that resolves to the wrong address points at cache, hosts file edits, or misconfigured resolver settings.

ICMP carries errors and diagnostic messages beside IP. Echo Request and Echo Reply power ping. Time Exceeded messages help traceroute reveal hops. Destination Unreachable codes explain network, host, and port problems. Firewalls often limit ICMP, so silence is weak evidence. NTP keeps clocks aligned using UDP port 123 and hierarchical servers called strata. Clock skew breaks certificate validation, log correlation, authentication claims, and file timestamps. A computer minutes fast can reject valid HTTPS certificates because the browser believes the certificate is not yet valid or already expired.

## How it works in practice

From a Windows laptop, test name resolution, echo traffic, and address assignment. Results separate DNS, ICMP handling, and DHCP state.

```
Windows checks
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 printer.local
nslookup fileserver
w32tm /query /status
```

The gateway ping tests local IP reachability. The printer.local ping tests the name plus the resolved address. nslookup asks a DNS server directly and shows which server answered, separating resolver cache problems from server data problems. ipconfig /all shows whether DHCP supplied the address, gateway, and DNS server, or whether the adapter fell back to 169.254. The clock query reveals synchronisation state, which matters when HTTPS certificates appear invalid. One ticket, four protocols, four separate verdicts.

| Service | Transport | Common port | Core job |
| --- | --- | --- | --- |
| HTTP | TCP | 80 | Plain web transfer |
| HTTPS | TCP with TLS | 443 | Encrypted web transfer |
| FTP | TCP | 21 control | Older file transfer |
| SFTP | TCP SSH | 22 | Encrypted file transfer |
| TFTP | UDP | 69 | Simple local file transfer |
| DHCP | UDP | 67 and 68 | Address assignment |
| DNS | UDP mostly, TCP when needed | 53 | Name resolution |
| ICMP | Beside IP | No port | Errors and echo |
| NTP | UDP | 123 | Clock synchronisation |

### Worked ticket review: match each symptom to its service

The 169.254 address is the strongest clue that the laptop did not obtain its normal DHCP configuration, so first inspect link state and lease details rather than trying to repair the printer or web browser. The shared drive and web pages use TCP-based application protocols, but their performance can have different causes; a slow page is not by itself proof that TCP is broken. The printer clock points to NTP configuration or reachability, and its time should be compared with the configured time source. Confirm the shared-drive name resolves and that the file service endpoint is reachable before testing a user permission. For web access, distinguish DNS lookup from connecting to the HTTPS service. Write down which protocol and expected service owns each check. A protocol name narrows a fault domain, but the technician still needs an observed result at that boundary. This sequence stops unrelated symptoms from being bundled into one vague “network” incident and gives the next support team a reproducible record.

:::predict A new laptop has a 169.254 address, the printer clock is wrong, and users report slow pages; which symptom should be investigated first and why?
Start with the laptop's DHCP lease and link evidence because 169.254.0.0/16 indicates local automatic addressing after normal configuration was not obtained. Track printer time against NTP separately, and split web name lookup from HTTPS connection timing rather than treating all three as one fault.
:::

:::warning Common pitfalls
- Confusing SFTP with FTPS, or assuming FTP encrypts traffic.
- Treating ICMP as a TCP or UDP service with a port number.
- Calling a 169.254 address a routed internet address.
- Blaming web servers for certificate errors caused by skewed clocks.
- Reading a failed ping as proof that DNS is broken when the IP ping also fails.
:::

:::exam-lens Exam focus
- TCP is reliable and ordered. UDP is connectionless and low overhead.
- FTP is plain TCP file transfer, SFTP is SSH file transfer over port 22, TFTP is UDP port 69.
- HTTP port 80 is plain, HTTPS port 443 adds TLS.
- DHCP supplies address data. DNS supplies names. ICMP supplies errors and echo. NTP supplies time.
- Know ports 53, 67 and 68, 69, 80, 123, 443, and 22 cold.
:::

## Summary

- Protocol recognition maps symptoms to owners quickly.
- IP ping success with name failure isolates DNS.
- DHCP failure often leaves a 169.254 link local address.
- Clock health underlies HTTPS and log trust.
- File transfer security depends on FTP versus SFTP versus FTPS.
