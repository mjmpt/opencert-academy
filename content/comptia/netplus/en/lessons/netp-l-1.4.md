---
id: netp-l-1.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: en
title: "Common ports and protocols"
summary: "The port numbers and transport protocols for the services every network technician must know, and how to find them on a live system."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9110
    title: "RFC 9110, HTTP Semantics (IETF)"
    checked: 2026-11-23
    expect: ["method"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, SSH Transport Layer Protocol (IETF)"
    checked: 2026-11-23
    expect: ["transport"]
  - url: https://www.rfc-editor.org/rfc/rfc5321
    title: "RFC 5321, Simple Mail Transfer Protocol (IETF)"
    checked: 2026-11-23
    expect: ["smtp"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---


## Scenario

A new firewall policy is being written for a small data center. The security team gives the network technician a list of applications: a web portal, an SFTP drop for suppliers, mail relay, a monitoring system, a directory service and a database. For every line the firewall needs a protocol (TCP or UDP) and a port. A wrong number either breaks the application or opens a hole. The technician has to know the common ports from memory and confirm the unfamiliar ones on a live system.

## What you need to know

### How ports work

A port is a 16-bit number (0 to 65535) at Layer 4 that identifies an application on a host. The Internet Assigned Numbers Authority (IANA) groups them:

- **Well-known ports** 0 to 1023, assigned to standard services.
- **Registered ports** 1024 to 49151, registered by vendors.
- **Dynamic or ephemeral ports** 49152 to 65535, used by clients as source ports (many operating systems use slightly different ranges).

A **socket** is the combination of IP address, protocol and port. A server **listens** on a port, a client connects from a random ephemeral port, so every connection is identified by the four values source IP, source port, destination IP and destination port.

### The essential port table

| Port | Protocol | Service | Notes |
|---|---|---|---|
| 20, 21 | TCP | FTP data, control | Clear text, avoid |
| 22 | TCP | SSH, SCP, SFTP | Encrypted remote shell and file transfer |
| 23 | TCP | Telnet | Clear text, replace with SSH |
| 25 | TCP | SMTP | Server to server mail |
| 53 | UDP and TCP | DNS | TCP for zone transfers and large answers |
| 67, 68 | UDP | DHCP server, client | |
| 69 | UDP | TFTP | No authentication |
| 80 | TCP | HTTP | |
| 110 | TCP | POP3 | Clear text mail retrieval |
| 123 | UDP | NTP | |
| 143 | TCP | IMAP | |
| 161, 162 | UDP | SNMP agent, trap | v3 adds security |
| 389 | TCP and UDP | LDAP | Directory queries |
| 443 | TCP | HTTPS | HTTP over TLS (and QUIC uses UDP 443) |
| 445 | TCP | SMB | Windows file sharing |
| 514 | UDP | Syslog | Often TCP 514 or 6514 (TLS) |
| 587 | TCP | SMTP submission | Client to mail server, with STARTTLS |
| 636 | TCP | LDAPS | LDAP over TLS |
| 993, 995 | TCP | IMAPS, POP3S | Mail retrieval over TLS |
| 1433 | TCP | Microsoft SQL Server | |
| 1521 | TCP | Oracle database | |
| 3306 | TCP | MySQL / MariaDB | |
| 3389 | TCP | Remote Desktop (RDP) | |
| 5060, 5061 | TCP and UDP | SIP, SIP over TLS | VoIP signaling |

Secure replacements follow a pattern: Telnet to SSH, FTP to SFTP or FTPS, HTTP to HTTPS, LDAP to LDAPS, SNMPv1 or v2c to SNMPv3.

### TCP versus UDP

| Feature | TCP | UDP |
|---|---|---|
| Connection | Handshake first | None |
| Reliability | Acknowledged, retransmitted | Best effort |
| Ordering | Sequenced | Not guaranteed |
| Overhead | 20 bytes minimum header | 8 bytes |
| Typical use | Web, mail, file transfer, SSH | DNS queries, DHCP, voice, video, NTP, SNMP |

TCP also provides flow control through the window and congestion control. An application may combine both: DNS uses UDP for ordinary queries and TCP when the answer is too big for one datagram.

### IP protocol numbers

Not every protocol uses ports. Layer 3 protocols are identified by the protocol number in the IP header: ICMP is 1, TCP is 6, UDP is 17, GRE is 47, ESP is 50, AH is 51, and OSPF is 89. A firewall that must allow IPsec needs to allow protocol 50 (ESP) as well as UDP 500 (IKE) and UDP 4500 (NAT traversal).

### Finding ports on a live system

You can ask the operating system what is listening. On Windows use `netstat -ano` and on Linux `ss -tuln`.

## How it works in practice

Build the firewall rule table for the list the security team supplied.

| Application | Allow from | To | Protocol/port |
|---|---|---|---|
| Web portal | Internet | web servers | TCP 443 |
| Supplier SFTP | Supplier IPs | SFTP server | TCP 22 |
| Mail relay | Internet | mail gateway | TCP 25 |
| Monitoring | Monitoring server | all devices | UDP 161 (SNMP), ICMP |
| Directory | Servers | Domain controllers | TCP/UDP 389, TCP 636 |
| Database | App servers | DB server | TCP 1433 |

Then verify what each server actually listens on. On a Windows web server:

```
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:443     0.0.0.0:0   LISTENING   4
  TCP    0.0.0.0:3389    0.0.0.0:0   LISTENING   1020
  TCP    0.0.0.0:445     0.0.0.0:0   LISTENING   4
```

Port 3389 and 445 are open on all interfaces. Neither is on the list for this server, so they should be restricted or closed. On Linux:

```
$ ss -tuln
Netid State  Local Address:Port
tcp   LISTEN 0.0.0.0:22
tcp   LISTEN 0.0.0.0:443
udp   UNCONN 0.0.0.0:123
```

To test reachability from another machine without an application client:

```
$ nc -zv 10.30.4.20 1433
Connection to 10.30.4.20 1433 port [tcp/ms-sql-s] succeeded!
PS C:\> Test-NetConnection 10.30.4.20 -Port 1433
```

UDP is harder to test because there is no handshake. A silent port may be open or filtered.

The default names on Windows and Linux map numbers to services in the `services` file (`C:\Windows\System32\drivers\etc\services` or `/etc/services`), which is why tools print `ms-sql-s` instead of `1433`.

## Common pitfalls

- **Mixing the secure and clear text ports.** 143 versus 993, 110 versus 995, 389 versus 636, and 80 versus 443 differ in encryption.
- **Forgetting that DNS uses TCP too.** Blocking TCP 53 breaks large responses and zone transfers.
- **Opening ports "just in case".** Every open port is attack surface. Allow only what the application needs.
- **Memorising only names.** The exam gives a number and asks for the service, or the reverse.
- **Assuming the port proves the service.** Anything can run on any port. A packet capture or banner shows the real protocol.
- **Forgetting protocol numbers.** ESP and GRE have no ports. Filtering "port 50" makes no sense.

## Exam focus

- Match a service to its port and transport protocol, including the secure variant.
- Choose TCP or UDP for an application based on its need for reliability.
- Recognize protocol numbers such as ESP, AH, GRE and ICMP.
- Write or interpret a simple allow rule for a described service.
- Use netstat or ss to determine what is listening.

## Summary

- Ports 0 to 1023 are well known, and clients use high ephemeral ports.
- Know SSH 22, DNS 53, DHCP 67 and 68, HTTP 80, HTTPS 443, SMB 445, RDP 3389, SNMP 161, NTP 123 and syslog 514.
- TCP gives reliable ordered delivery, UDP gives low overhead.
- Secure protocols often use a different port from their clear text twin.
- Layer 3 protocols such as ICMP, ESP, AH and GRE use protocol numbers instead of ports.
