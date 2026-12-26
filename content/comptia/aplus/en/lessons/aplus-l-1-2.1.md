---
id: aplus-l-1-2.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.1]
lang: en
title: "TCP, UDP, ports and the protocols a technician meets every day"
summary: "How TCP and UDP differ, what port numbers are, and which well-known ports belong to the services a support technician configures, filters and troubleshoots."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293 Transmission Control Protocol (TCP)"
    checked: 2026-11-24
    expect: ["transmission control protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc768
    title: "RFC 768 User Datagram Protocol"
    checked: 2026-11-24
    expect: ["user datagram protocol"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netstat
    title: "netstat (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["netstat"]
  - url: https://learn.microsoft.com/en-us/powershell/module/nettcpip/test-netconnection?view=windowsserver2025-ps
    title: "Test-NetConnection (Microsoft Learn)"
    checked: 2026-12-26
    expect: ["TcpTestSucceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A small accounting firm replaced its router over the weekend. On Monday, staff can browse the web, but the scanner cannot send email, nobody can connect to the remote desktop server from home, and the file share on the old NAS is unreachable from one branch. The new router's firewall allows only the most common ports by default. To fix it, you need to know which protocols use TCP or UDP, which port numbers they listen on, and how to confirm what is actually listening.
:::

## What you need to know

### Transport layer: TCP and UDP

Applications send data over IP using one of two main transport protocols.

**Transmission Control Protocol (TCP)** is connection-oriented. Before data flows, the two hosts perform a **three-way handshake** (SYN, SYN-ACK, ACK). TCP numbers every byte, acknowledges what arrives, retransmits what is lost, puts segments back in order and slows down when the network is congested (flow and congestion control). It is used where every byte matters: web pages, email, file transfer, remote sessions.

**User Datagram Protocol (UDP)** is connectionless. It sends datagrams without a handshake, acknowledgments or retransmission. That makes it lighter and faster, which suits short request and response exchanges (DNS, DHCP) and real-time traffic (voice, video, gaming) where late data is useless anyway. If reliability is needed, the application handles it.

| Feature | TCP | UDP |
|---|---|---|
| Connection setup | Three-way handshake | None |
| Reliability | Acknowledgments and retransmission | None at transport layer |
| Ordering | Guaranteed | Not guaranteed |
| Overhead | Higher (20-byte minimum header) | Lower (8-byte header) |
| Typical uses | HTTP/HTTPS, SSH, SMTP, RDP, SMB | DNS queries, DHCP, SNMP, VoIP, streaming |

### Ports and sockets

A **port** is a 16-bit number (0 to 65535) that identifies a service on a host. Ports 0 to 1023 are **well-known ports** assigned to standard services. A **socket** is the combination of IP address, protocol and port, for example 192.168.1.20 TCP 443. The client uses a random high **ephemeral port** as its source port and the server's well-known port as the destination.

### Ports to know

| Port | Protocol | Transport | Purpose |
|---|---|---|---|
| 20, 21 | FTP | TCP | File transfer (data, control), unencrypted |
| 22 | SSH / SFTP | TCP | Secure remote shell and file transfer |
| 23 | Telnet | TCP | Unencrypted remote terminal (avoid) |
| 25 | SMTP | TCP | Mail transfer between servers; relays |
| 53 | DNS | UDP and TCP | Name resolution (TCP for large responses and zone transfers) |
| 67, 68 | DHCP | UDP | Address assignment (server 67, client 68) |
| 80 | HTTP | TCP | Web, unencrypted |
| 110 | POP3 | TCP | Mail retrieval |
| 137 to 139 | NetBIOS over TCP/IP | UDP and TCP | Legacy Windows name and session services |
| 143 | IMAP | TCP | Mail retrieval with server-side folders |
| 161, 162 | SNMP | UDP | Device monitoring (162 for traps) |
| 389 | LDAP | TCP and UDP | Directory queries |
| 443 | HTTPS | TCP (and UDP for HTTP/3) | Encrypted web |
| 445 | SMB / CIFS | TCP | Windows file and printer sharing |
| 3389 | RDP | TCP and UDP | Remote Desktop |

Secure mail variants appear often in tickets: SMTP submission with STARTTLS on 587, SMTPS on 465, IMAPS on 993 and POP3S on 995. Clients normally use 587 to submit mail to their provider; port 25 is mainly for server-to-server relay and is often blocked by ISPs.

### Protocols in plain terms

- **FTP** sends credentials in clear text; prefer **SFTP** (over SSH) or FTPS.
- **SSH** replaced **Telnet** for remote command-line access because it encrypts the session.
- **SMTP** sends mail; **POP3** downloads and usually deletes it from the server; **IMAP** keeps mail on the server and syncs folders across devices.
- **DNS** turns names into IP addresses; **DHCP** gives hosts their IP settings.
- **HTTP/HTTPS** carry web traffic; HTTPS uses TLS for encryption.
- **SMB** shares files and printers on Windows networks; **RDP** gives a remote graphical desktop.
- **LDAP** queries directories such as Active Directory; **SNMP** monitors network devices.

## How it works in practice

Fix the accounting firm's tickets one by one.

**Scanner email.** The scanner is set to SMTP on port 25 to the provider's server, and the new router blocks outbound port 25. Change the scanner to SMTP submission on port 587 with STARTTLS and authentication, as the provider documents. Test by sending a scan to yourself.

**Remote desktop from home.** Opening TCP 3389 straight to the internet invites password-guessing attacks. The better fix is a VPN or a remote desktop gateway, then RDP inside the tunnel. Document the decision in the ticket.

**File share at the branch.** SMB uses TCP 445. Check that the site-to-site VPN allows 445 between subnets.

To confirm what a Windows server is listening on, use `netstat`:

```text
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:445      0.0.0.0:0    LISTENING    4
  TCP    0.0.0.0:3389     0.0.0.0:0    LISTENING    1212
  TCP    0.0.0.0:135      0.0.0.0:0    LISTENING    980
```

`-a` shows all connections and listening ports, `-n` shows numbers instead of names, and `-o` shows the process ID, which you can match in Task Manager. From a client, PowerShell can test a single TCP port:

```text
PS> Test-NetConnection fileserver01 -Port 445
TcpTestSucceeded : True
```

On Linux, `ss -tulpn` lists listening TCP and UDP sockets with process names.

### What the branch actually tested

The branch technician attaches the successful PowerShell result above. The ticket also includes a screenshot of an access denial for the payroll share. The test was run at headquarters, where the technician had a wired connection. The screenshot came from a branch laptop. The two records name the same server.

:::predict What can you conclude about the branch connection?
The test proves that the machine at headquarters reached the named server on TCP 445 at that time. The server listing shows a local listener. Neither record establishes which address the branch laptop resolved or whether it could reach that address. Ask the user to repeat the test from the affected laptop while connected to the usual branch network. Capture the target address and time alongside the result.
:::

If the branch reaches the expected address, test the exact share with the affected user's account. An administrator opening a different folder cannot reproduce that user's access. Record the operation that failed, such as listing the directory or opening one file. Close the ticket only after the user repeats that operation successfully.

```oca-lab
{
  "id": "aplus-l-1-2-1-share-path",
  "type": "branch",
  "title": "Trace a file share failure",
  "prompt": "Choose the next check before requesting a firewall change.",
  "trademark": "Original troubleshooting exercise. Windows and PowerShell are trademarks of Microsoft Corporation. OpenCert Academy is independent of Microsoft.",
  "start": "path",
  "nodes": {
    "path": {
      "prompt": "A branch laptop resolves fileserver01 to the expected address. TCP 445 fails there but succeeds at headquarters.",
      "choices": [
        {
          "label": "Compare the branch route and VPN policy for this destination.",
          "verdict": "best",
          "outcome": "The two sites use different paths.",
          "explain": "The server accepted a connection from headquarters. Check the branch path with the failed test time and destination.",
          "next": "file"
        },
        {
          "label": "Give the user write access to the folder.",
          "verdict": "avoid",
          "outcome": "The connection still fails.",
          "explain": "Changing folder permissions cannot establish a TCP connection."
        }
      ]
    },
    "file": {
      "prompt": "The path is repaired. TCP 445 now succeeds. The user can list the share but cannot open one report.",
      "choices": [
        {
          "label": "Replace the branch router.",
          "verdict": "avoid",
          "outcome": "A file-specific failure remains.",
          "explain": "The same client can already reach the share and list the directory."
        },
        {
          "label": "Check effective access to that report with the affected account.",
          "verdict": "best",
          "outcome": "The test matches the failed operation.",
          "explain": "Compare access to the report with a file the user can read. Verify the approved access level before changing permissions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Opening RDP or SMB to the internet.** Both are frequent attack targets. Use a VPN or gateway instead.
- **Assuming DNS is UDP only.** Large responses and zone transfers use TCP 53, so firewalls must allow both where needed.
- **Mixing up POP3 and IMAP.** POP3 downloads mail to one device; IMAP keeps it synchronized across devices.
- **Testing a UDP service with a TCP tool.** `Test-NetConnection -Port` tests TCP only; a UDP service such as SNMP needs a different check.
- **Using unencrypted protocols for convenience.** Telnet, FTP and HTTP expose credentials; choose SSH, SFTP and HTTPS.
:::

:::exam-lens Exam focus
- Compare TCP and UDP: connection-oriented versus connectionless, and which services use each.
- Match common services to their port numbers and transport protocol.
- Pick a secure replacement for an insecure protocol (SSH for Telnet, SFTP for FTP, HTTPS for HTTP).
- Use port knowledge to decide which firewall rule a service needs.
:::

## Summary

- TCP is reliable and ordered; UDP is fast and connectionless.
- Ports identify services; clients use ephemeral source ports.
- Learn the common ports: 20/21, 22, 23, 25, 53, 67/68, 80, 110, 137 to 139, 143, 161/162, 389, 443, 445, 3389.
- Use `netstat -ano` and `Test-NetConnection` to confirm what is listening and reachable.
- Prefer encrypted protocols and avoid exposing RDP and SMB directly to the internet.
