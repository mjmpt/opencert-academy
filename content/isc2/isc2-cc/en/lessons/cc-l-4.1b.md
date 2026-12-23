---
id: cc-l-4.1b
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.1]
lang: en
title: "Network threats and defenses: DDoS, man-in-the-middle, malware, IDS and IPS"
summary: "The common attacks against networks and the hosts on them (denial of service, man-in-the-middle, spoofing, malware and side-channel tricks), and the defenses that detect or stop them: IDS, IPS, antimalware, filtering and monitoring."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/intrusion_detection_system
    title: "Intrusion detection system (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["intrusion detection system"]
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IDS alerts on port scanning and suspicious outbound traffic
On Black Friday, an online electronics shop's website slows to a crawl. Traffic is 40 times normal, from thousands of addresses. The same week, a sales rep at a hotel connects to free Wi-Fi called "Hotel_Guest_Free" and later finds their email password changed. And the endpoint tool on a warehouse PC reports a file encrypting shared drives. The security team must explain each attack to management and say which defenses would have stopped or detected it.
:::

## Distinguish DDoS, MitM, malware, IDS, and IPS behaviors

### Denial of service

A **denial-of-service (DoS)** attack tries to make a system unavailable by overwhelming it or exploiting a flaw. A **distributed denial-of-service (DDoS)** attack uses many sources, often a **botnet** of infected devices, which makes it hard to block by address. Types:

- **Volumetric**: flood the network link with traffic, such as UDP floods or amplification attacks that abuse open DNS or NTP servers.
- **Protocol**: exhaust server or firewall resources, such as a **SYN flood** that starts many TCP handshakes and never finishes them.
- **Application layer**: send many legitimate-looking requests, such as repeated searches on a shop website, to exhaust the application.

Defenses: **DDoS protection services** from providers or cloud platforms that absorb and filter traffic, **content delivery networks (CDNs)**, rate limiting, SYN cookies, extra capacity and a response plan with the internet provider.

### Man-in-the-middle and on-path attacks

In a **man-in-the-middle (MITM)** or **on-path** attack, the attacker secretly sits between two parties, reading or changing traffic. Examples:

- **Evil twin** Wi-Fi: a fake access point with a trusted-looking name.
- **ARP spoofing** (or poisoning): on a local network, the attacker claims another device's IP address so traffic goes through them.
- **DNS spoofing**: sending false DNS answers so users reach a fake site.
- **Session hijacking**: stealing a session token to take over a logged-in session.

Defenses: encryption with authentication (**TLS/HTTPS**, VPNs), certificate checks, HSTS on websites, **DNSSEC** where available, switch features against ARP spoofing, and user awareness about public Wi-Fi.

### Spoofing and other attacks

- **IP spoofing**: forging the source address of packets, often used in DDoS.
- **MAC spoofing**: changing a device's hardware address to bypass simple network access control.
- **Replay**: capturing valid traffic, such as an authentication message, and sending it again. Defended by timestamps, nonces and session tokens.
- **Password attacks** over the network: brute force, credential stuffing with leaked passwords, password spraying of common passwords across many accounts. Defended by MFA, lockout or throttling, and monitoring.

### Malware

**Malware** is software designed to harm. Types:

- **Virus**: attaches to files and spreads when they are run.
- **Worm**: spreads by itself across networks, without user action.
- **Trojan**: pretends to be useful software but contains malicious functions.
- **Ransomware**: encrypts data or steals it and demands payment.
- **Spyware** and **keyloggers**: secretly collect information.
- **Rootkit**: hides deep in the system to keep privileged access.
- **Botnet** agent: lets an attacker control the device remotely as part of a group.
- **Fileless malware**: runs in memory using built-in tools, leaving few files.

Defenses: antimalware and **endpoint detection and response (EDR)**, patching, least privilege, application allow lists, email and web filtering, network segmentation, and offline backups for ransomware.

### Intrusion detection and prevention

- An **intrusion detection system (IDS)** monitors traffic or host activity and **alerts** on suspicious behaviour. It is **detective** and usually placed to watch a copy of traffic.
- An **intrusion prevention system (IPS)** sits **inline** and can **block** malicious traffic in real time. It is **preventive**, but a false positive can block legitimate traffic.
- **Network-based** (NIDS/NIPS) watch network traffic; **host-based** (HIDS/HIPS) run on a single system.
- Detection methods: **signature-based** (known patterns, low false positives, misses new attacks) and **anomaly- or behaviour-based** (deviations from a baseline, can find new attacks, more false positives).

### Monitoring and logging

Firewalls, IDS/IPS, servers and endpoints produce logs. A **SIEM** collects and correlates them, so a pattern across several systems, such as many failed logins followed by a success from a new country, becomes one alert.

### AI in network attacks and defense

Attackers use AI to write convincing phishing and to automate scanning. Defenders use machine learning in anomaly detection and EDR. AI-based detection still needs tuning and human review.

### Side channels and physical network attacks

Some attacks do not need malware. An attacker can plug a small device into a free network port in a meeting room, or install a rogue Wi-Fi access point. Port security, NAC and regular wireless scans detect or block these.

```oca-lab
{
  "id": "cc-l-4-1b-firewall-policy",
  "type": "policy",
  "title": "Perimeter firewall rule evaluation",
  "prompt": "Enable the minimum rules so external clients can reach HTTPS (443) on the web gateway, while blocking legacy Telnet (23) and unapproved database access (5432) from the internet.",
  "trademark": "Browser simulation aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "rules": [
    {
      "id": "allow-https-web",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "allow-telnet-legacy",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "deny-telnet-edge",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": false
    },
    {
      "id": "deny-direct-db",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "External client connects to web gateway on TCP 443",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "expect": "ALLOW",
      "explain": "HTTPS traffic is explicitly permitted to the DMZ web gateway."
    },
    {
      "label": "External client attempts Telnet on TCP 23",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "expect": "DENY",
      "explain": "Enable deny-telnet-edge (or disable allow-telnet-legacy) to block plaintext administration."
    },
    {
      "label": "External client attempts direct database access on TCP 5432",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "expect": "DENY",
      "explain": "Direct internet traffic to internal databases must remain denied."
    }
  ]
}
```

## Tune detection and blocking rules at the network edge

The team's explanation to management:

```text
Black Friday slowdown: application-layer DDoS from a botnet
  Would have helped: cloud DDoS protection + CDN, rate limits on search,
                     WAF rules, prearranged plan with ISP
Hotel Wi-Fi: evil twin MITM; rep logged in to a fake webmail page
  Would have helped: always-on VPN on laptops, MFA on email, training
Warehouse PC: ransomware (trojan from a fake invoice attachment)
  Detected by: EDR (encryption behaviour), contained by isolating the PC
  Would have helped more: email attachment filtering, no admin rights,
                          segmented file shares, offline backups
Monitoring: IDS on the internet edge, IPS mode after tuning; SIEM rules
```

### Tuning the IPS

The network team first runs the new system in IDS mode for a month. They tune out false positives, such as a backup tool that looks like data exfiltration. Only then do they switch to IPS mode, blocking known exploit signatures inline.

### Testing the DDoS plan

They also run a planned test with their DDoS protection provider, confirming that traffic switches to the scrubbing service within minutes and that the shop stays reachable.

Evaluate network detection coverage for encrypted traffic and automated attacks that blend into normal HTTPS requests. Place sensors where they can observe meaningful north-south and east-west boundaries without creating unmanageable alert fatigue. Tune high-volume rules carefully, document known benign scanners, and link critical alerts directly to response playbooks so analysts know whether to block, isolate, or investigate further. Combining inline prevention for known high-confidence threats with monitored detection for anomalous behavior gives the operations team both immediate protection and historical evidence for deeper investigation.

:::predict What is the key operational difference between an IDS and an IPS?
An IDS passively monitors and alerts on suspicious activity, while an IPS sits inline and can actively block or drop malicious traffic.
:::

:::warning Avoid confusing passive detection with active prevention
- **Confusing IDS and IPS.** IDS alerts; IPS blocks inline.
- **Thinking a firewall alone stops DDoS.** Large floods saturate the link before the firewall.
- **Calling every malware a virus.** Know worm, trojan, ransomware and rootkit.
- **Assuming HTTPS sites are always safe.** A phishing site can have a valid certificate too.
- **Relying only on signatures**, which miss new attacks.
:::

:::exam-lens Choose the right defense for each network attack pattern
- Describe DoS and DDoS attacks and their defenses.
- Describe MITM attacks such as evil twin, ARP spoofing and DNS spoofing.
- Identify malware types by behaviour.
- Distinguish IDS from IPS, network-based from host-based, and signature from anomaly detection.

Key takeaways:

- DDoS uses many sources to overwhelm availability; cloud protection and CDNs help.
- MITM attackers sit between parties; encryption and authentication defend.
- Malware types differ by how they spread and what they do.
- IDS detects; IPS prevents inline. Signature and anomaly methods complement each other.
- A SIEM correlates logs from many sources into useful alerts.
:::
