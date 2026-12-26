---
id: cc-l-4.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.1]
lang: en
title: "Networking basics for security: models, addressing, ports and protocols"
summary: "The networking knowledge a security practitioner needs: the OSI and TCP/IP models, IPv4 and IPv6 addressing, common ports and their secure alternatives, and Wi-Fi security, with how firewalls and VPNs fit in."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual private network"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Firewall change ticket confuses encrypted and plaintext ports
A new SOC analyst at a regional internet retailer receives an alert: "Outbound TCP 23 from 10.20.4.17 to 203.0.113.50." The senior analyst asks three questions: which protocol uses that port, is that address internal or external, and at which layer would a firewall block it? The new analyst knows security concepts well but networking only a little. The senior analyst spends an afternoon explaining the networking basics every security role depends on.
:::

## Connect network models, addressing, ports, and protocols

### Why networking matters for security

Most attacks travel over networks. To read alerts, write firewall rules or understand an incident, you need to know how data moves: addresses, ports, protocols and the layers they belong to.

### The OSI model

The **OSI model** describes networking in seven layers, from physical signals to applications:

1. **Physical**: cables, radio signals, connectors.
2. **Data link**: frames on a local network, MAC addresses, switches, VLANs.
3. **Network**: IP addresses and routing between networks, routers.
4. **Transport**: end-to-end delivery with TCP or UDP, port numbers.
5. **Session**: setting up and managing sessions between applications.
6. **Presentation**: data formats, encoding, encryption and compression.
7. **Application**: protocols users and apps work with, such as HTTP, DNS and SMTP.

A memory aid from layer 1 up: "Please Do Not Throw Sausage Pizza Away".

### The TCP/IP model

The **TCP/IP model** is the practical model of the internet, with four layers: **network access** (link), **internet** (IP), **transport** (TCP/UDP) and **application**. It maps roughly to OSI layers 1-2, 3, 4 and 5-7.

### TCP and UDP

- **TCP** is connection-oriented and reliable. It sets up a connection with a **three-way handshake** (SYN, SYN-ACK, ACK), numbers data, acknowledges it and resends lost pieces. Used by web, email and file transfer.
- **UDP** is connectionless and fast, with no delivery guarantee. Used by DNS queries, streaming, voice and many games.

### IP addressing

- **IPv4** addresses are 32 bits, written as four numbers such as 192.168.1.10. There are about 4.3 billion, not enough for every device.
- **Private ranges** (RFC 1918) are used inside organizations and are not routed on the internet: **10.0.0.0/8**, **172.16.0.0/12** and **192.168.0.0/16**. **Network address translation (NAT)** maps private addresses to public ones at the edge.
- **IPv6** addresses are 128 bits, written in hexadecimal groups such as 2001:db8::1, giving an enormous address space. Security tools must handle IPv6 too, or attackers can use it as a blind spot.
- **Subnets** divide networks into smaller segments, which helps both routing and security.

The alert's 10.20.4.17 is an internal private address; 203.0.113.50 is external.

### Common ports and secure alternatives

Ports identify services at the transport layer. Well-known ports are 0 to 1023.

```text
Insecure / plain text            Secure alternative
FTP      20/21                   SFTP 22 (over SSH) or FTPS 990
Telnet   23                      SSH 22
HTTP     80                      HTTPS 443
SMTP     25 (server to server)   SMTP with STARTTLS 587 (submission)
POP3     110                     POP3S 995
IMAP     143                     IMAPS 993
SNMP v1/v2c 161                  SNMPv3
LDAP     389                     LDAPS 636
DNS      53                      DNS over TLS 853 / DNS over HTTPS 443
RDP      3389                    RDP behind VPN or gateway, with MFA
```

Telnet on port 23 sends everything, including passwords, in plain text. Outbound Telnet from a workstation is suspicious and should be investigated.

### Firewalls

A **firewall** enforces rules about which traffic may pass between networks. Types:

- **Packet-filtering**: allows or blocks by IP address, port and protocol (layers 3 and 4). Fast but simple.
- **Stateful**: tracks connections, so return traffic for an allowed connection is permitted automatically.
- **Application-level / next-generation firewall (NGFW)**: inspects application data (layer 7), identifies applications and users, and often includes intrusion prevention.
- **Web application firewall (WAF)**: protects web apps from attacks such as SQL injection.

Good practice is **deny by default**: block everything, then allow only what is needed.

### VPNs

A **virtual private network (VPN)** creates an encrypted tunnel over an untrusted network, such as the internet. Common uses are **remote access** (a laptop to the office) and **site-to-site** links between offices. Common technologies are **IPsec** and **TLS-based** VPNs.

### Wi-Fi security

- **WPA3** is the current standard and should be preferred; **WPA2** with AES is acceptable where WPA3 is not available.
- **WEP** and **WPA** (original) are broken and must not be used.
- **Enterprise mode** uses 802.1X with individual credentials per user, better than one shared passphrase.
- Separate **guest Wi-Fi** from internal networks.

### Name resolution and time

Two support protocols matter for security. **DNS** (port 53) turns names into addresses, so attackers abuse it for phishing domains and data exfiltration. **NTP** (port 123) keeps clocks in sync, which is needed to correlate logs during an investigation.

## Verify service ports and protocols during troubleshooting

The senior analyst walks through the alert:

```text
Alert: outbound TCP 23 from 10.20.4.17 -> 203.0.113.50
Layer 3: 10.20.4.17 is private (10.0.0.0/8), internal workstation
         203.0.113.50 represents the external destination in this example
Layer 4: TCP port 23 = Telnet, plain text remote login
Assessment: workstations should never Telnet to the internet;
            possible malware or misuse
Actions:
  1. Check firewall logs: was it allowed? (stateful rule set)
  2. Isolate 10.20.4.17 if unexplained; ask the endpoint team
  3. Rule change: deny outbound 23 by default; allow SSH 22 only
     from the admin jump host
```

### What the firewall rule review finds

The outbound rules allow "any to any" on several ports for historical reasons. The team replaces them with deny-by-default outbound rules and a short list of allowed services: web (80 and 443) through the proxy, DNS only to internal resolvers, and mail only from the mail server.

### Encrypting management traffic

The review also finds switches managed over Telnet and SNMPv2c. These are moved to SSH and SNMPv3 within a month.

When reviewing firewall or packet capture evidence during an incident, always check the transport protocol alongside the port number because TCP and UDP rules behave differently. Confirm whether the observed flow matches an approved baseline, including encrypted DNS, TLS certificate versions, and expected source subnets. Avoid copying unverified port numbers from old runbooks into production firewall tickets; confirm which socket the application actually listens on in the staging environment first. Clear documentation of business owner, direction, protocol, and port makes every network rule easier to audit and safely retire later.

:::predict An administrator allows TCP port 80 instead of TCP port 443 for a web portal requiring TLS. What happens to HTTPS clients?
HTTPS traffic over TCP 443 remains blocked unless the rule matches the encrypted service port and protocol.
:::

:::warning Avoid opening broad port ranges to fix one blocked app
- **Mixing up OSI layers**: IP is layer 3, TCP/UDP and ports are layer 4.
- **Thinking private addresses are secure.** They are just not routed on the internet.
- **Forgetting IPv6** in firewall rules and monitoring.
- **Allowing plain-text protocols** like Telnet, FTP and HTTP for sensitive data.
- **Treating a VPN as full protection.** It encrypts the tunnel; endpoints still need security.
:::

:::exam-lens Recognize common ports and protocols in security decisions
- Name the OSI layers and place common devices and protocols on them.
- Compare TCP and UDP and describe the three-way handshake.
- Recognize private IPv4 ranges and the basics of IPv6.
- Match common ports to protocols and choose secure alternatives.
- Describe firewall types, VPNs and Wi-Fi security standards.

Key takeaways:

- OSI has seven layers; TCP/IP has four.
- TCP is reliable and connection-based; UDP is fast and connectionless.
- 10/8, 172.16/12 and 192.168/16 are private IPv4 ranges.
- Prefer SSH, HTTPS, SFTP, LDAPS and SNMPv3 over plain-text protocols.
- Firewalls enforce rules; VPNs encrypt tunnels; WPA3 secures Wi-Fi.
:::
