---
id: sp8-l-2.5b
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.5]
lang: en
title: "Indicators of network, application, cryptographic and password attacks"
summary: "How denial of service, DNS, wireless and on-path attacks, injection and forgery, downgrade and collision attacks, and password spraying appear in logs and traffic."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/techniques/T1110/
    title: "Brute Force, Technique T1110 (MITRE ATT&CK)"
    checked: 2026-11-24
    expect: ["Brute Force"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html
    title: "Input Validation Cheat Sheet (OWASP)"
    checked: 2026-11-24
    expect: ["input validation"]
  - url: https://attack.mitre.org/tactics/TA0004/
    title: "Privilege Escalation, Tactic TA0004 (MITRE ATT&CK)"
    checked: 2026-11-24
    expect: ["Privilege Escalation"]
  - url: https://docs.openssl.org/3.0/man1/openssl-s_client/
    title: "OpenSSL s_client command reference"
    checked: 2026-12-23
    expect: ["tls1_1"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "iproute2 ss command reference"
    checked: 2026-12-23
    expect: ["listening"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Four simultaneous Saturday alerts at a ticketing platform
During peak ticket sales on Saturday, an online retailer's SOC receives four separate alerts. At 10:00 checkout latency spikes under an 18 Gbps UDP flood from thousands of external IPs. At 11:30 identity logs capture one or two failed logins across 2,014 customer accounts from a small pool of addresses. At 14:00 the WAF blocks 220 GET requests containing `../../etc/passwd`. Shortly after, a customer at a concert venue reports that "free venue Wi-Fi" opened a captive portal asking for her ticket account password. The SOC lead must classify each attack and check whether the loud flood masked a quieter account takeover.
:::

## Network and wireless attack indicators

Network-layer attacks leave distinct signatures in flow records, packet captures, and wireless telemetry:

- **Distributed denial of service (DDoS)**: exhausts bandwidth, state tables, or CPU using traffic from many sources. **Reflected** floods spoof the victim's source IP toward third-party servers so replies strike the target. **Amplified** floods target UDP services (such as open DNS resolvers or NTP) whose responses are far larger than the initial request.
- **DNS attacks**: **cache poisoning** injects forged IP records into a resolver to redirect users; **domain hijacking** alters registrar DNS records; **DNS tunneling** exfiltrates data inside unusually long or high-entropy subdomain queries.
- **Wireless attacks**: an **evil twin** clones a legitimate SSID with a rogue captive portal to steal credentials; a **rogue access point** is any unauthorized AP wired onto the corporate LAN; **deauthentication frames** kick clients off legitimate APs so they auto-reconnect to the attacker.
- **On-path attack** (formerly man-in-the-middle): intercepts or modifies traffic between two endpoints, commonly via ARP spoofing on an unsegmented LAN.
- **Credential replay**: re-transmits captured session tokens or authentication handshakes to impersonate a user.

## Application, cryptographic, and password attack patterns

At the application layer, **injection** (SQL, command, LDAP) occurs when untrusted input executes as code; **OWASP's Input Validation Cheat Sheet** recommends strict allow-list validation of type, length, and format paired with parameterized APIs. **Buffer overflows** overwrite adjacent process memory with oversized inputs. **Directory traversal** uses sequences like `../` or `%2e%2e%2f` to escape web root folders. **Forgery** splits into two directions: **CSRF** abuses a logged-in user's browser to send unintended requests, while **SSRF** tricks a backend server into requesting internal metadata or private endpoints on the attacker's behalf. **Replay** attacks reuse captured requests; nonces, timestamps, and short token lifetimes defeat them.

Cryptographic attacks target protocol negotiation and hash strength. A **downgrade attack** forces peers to fall back from TLS 1.3 to older versions or weak ciphers; disabling deprecated protocols on servers stops it. A **collision** occurs when two distinct inputs yield the same hash digest, breaking signature trust (the reason MD5 and SHA-1 are retired). A **birthday attack** exploits probability theory to discover collisions in far fewer attempts than naive brute force.

Password attacks fall under MITRE ATT&CK **T1110 (Brute Force)**:

- **Brute force**: thousands of guesses aimed at **one account**, typically triggering account lockout quickly.
- **Password spraying**: one or two common passwords tried across **thousands of accounts** to stay safely below lockout thresholds.
- **Credential stuffing**: replaying leaked username/password pairs harvested from unrelated third-party breaches.

| Observed pattern | Attack type | Best log source |
|---|---|---|
| High-volume UDP replies from many resolvers | Reflected / amplified DDoS | Edge router, NetFlow, scrubbing center |
| 1 to 2 failures across 2,000+ accounts | Password spraying | IdP / SSO sign-in logs |
| Hundreds of failures on 1 account | Brute force | Directory or IdP audit logs |
| `../` or `%2e%2e%2f` in request paths | Directory traversal | WAF and web server access logs |
| `' OR 1=1` inside query parameters | SQL injection | WAF and application logs |
| TLS 1.3 client downgraded to TLS 1.0 | Protocol downgrade | Load balancer / TLS termination logs |
| Spoofed venue SSID with login prompt | Evil twin | Wireless IDS and user reports |

## Spotting subtle network and protocol abuse

Experienced SOC analysts look beyond single loud spikes to catch stealthier variants hiding inside normal operational traffic:

- **DNS tunneling indicators**: standard browser lookups produce short, readable hostnames queried once or twice per page load. Tunneling tools encode outbound file chunks inside long hexadecimal or Base32 subdomain labels (`a94f3c81e0b29d71.attacker.example`), driving abnormally high TXT or NULL query volumes toward a single newly registered domain.
- **ARP spoofing and on-path interception**: on a local VLAN, watch switch dynamic ARP inspection (DAI) logs or IDS sensors for duplicate IP-to-MAC bindings, sudden gratuitous ARP floods, or TLS certificate-mismatch warnings reported by multiple endpoints simultaneously.
- **Deauthentication storms**: legitimate Wi-Fi clients rarely disassociate dozens of times per minute. Wireless intrusion detection systems (WIDS) alert on spikes in spoofed 802.11 management deauthentication frames preceding an evil twin captive portal deployment.
- **Reflected amplification multipliers**: when evaluating a UDP flood, compare inbound packet size to source port. Replies originating from UDP port `53` (DNS), `123` (NTP), or `1900` (SSDP) sent to an address that never initiated requests confirm reflection. Enabling upstream ISP BCP 38 egress filtering and cloud scrubbing centers stops volumetric saturation before it fills your branch uplink.
- **Credential stuffing versus spraying**: stuffing uses real username/password pairs dumped from unrelated breaches, typically generating scattered IP rotation (often residential proxies) and higher immediate hit rates on accounts lacking MFA. Spraying tests a single seasonal password (`Winter2026`) across the entire corporate directory from one or a few hosts.

When investigating **cryptographic and application anomalies**, correlate client behavior with server enforcement logs. If a web load balancer negotiates TLS 1.0 despite a policy requiring TLS 1.2 or newer, check the selected listener and its minimum protocol configuration. A legacy negotiation can signal a configuration error. Correlate telemetry before attributing it to an attack. Likewise, audit source repositories and code-signing pipelines to confirm legacy MD5 or SHA-1 hashes have been retired in favor of SHA-256 or SHA-3, using a hash approved for the organization’s signing policy. Finally, pair WAF blocking rules for `../` traversal and SQLi patterns with application-layer allow lists so malicious payloads fail even if an edge rule is bypassed.

```oca-lab
{
  "id": "sp8-2-5b-net-triage-term",
  "type": "terminal",
  "title": "Read-only network and TLS triage checks",
  "prompt": "Run safe, read-only diagnostic commands (dig, openssl, curl, ss) to inspect DNS anomalies, TLS version negotiation, HTTP headers, and listening services.",
  "trademark": "Simulated CLI diagnostic output for OpenCert Academy Security+ (SY0-801) practice. CompTIA Security+ is a trademark of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cwd": "/home/soc",
  "files": {
    "/home/soc/notes.txt": "Ticket INC-4412: check DNS answer for tickets.example, TLS negotiation, WAF header response, and exposed listening ports.\n"
  },
  "tasks": [
    {
      "id": "t1",
      "prompt": "Query the A record for tickets.example to check for unexpected DNS hijacking or poisoning.",
      "hint": "Run dig tickets.example A",
      "accept": [
        "^dig\\s+tickets\\.example(\\s+A)?$",
        "^dig\\s+A\\s+tickets\\.example$"
      ],
      "output": ";; ANSWER SECTION:\ntickets.example.  60  IN  A  203.0.113.40\n;; Query time: 18 msec  SERVER: 192.0.2.53#53"
    },
    {
      "id": "t2",
      "prompt": "Check whether the simulated checkout listener rejects a client that offers only deprecated TLS 1.1.",
      "hint": "Run openssl s_client -connect tickets.example:443 -tls1_1",
      "accept": [
        "^openssl\\s+s_client\\s+-connect\\s+tickets\\.example:443\\s+-tls1_1$"
      ],
      "output": "CONNECTED(00000003)\nerror:0A00042E:SSL routines::tlsv1 alert protocol version\nno peer certificate available",
      "diagnostics": [
        {
          "match": "tls1_3",
          "why": "A normal TLS 1.3 connection does not test the minimum version. Use the specified simulated legacy client."
        }
      ]
    },
    {
      "id": "t3",
      "prompt": "Inspect HTTP response headers (no body) from the checkout endpoint.",
      "hint": "Run curl -I https://tickets.example/checkout",
      "accept": [
        "^curl\\s+-I\\s+https://tickets\\.example(/checkout)?$"
      ],
      "output": "HTTP/2 200\nstrict-transport-security: max-age=31536000; includeSubDomains\ncontent-security-policy: default-src 'self'\nx-content-type-options: nosniff"
    },
    {
      "id": "t4",
      "prompt": "Check listening TCP sockets on the bastion host to confirm no unexpected ports are open.",
      "hint": "Run ss -tln",
      "accept": [
        "^ss\\s+-[a-zA-Z]*t[a-zA-Z]*l[a-zA-Z]*n",
        "^ss\\s+-tuln"
      ],
      "output": "State  Recv-Q Send-Q Local Address:Port Peer Address:Port\nLISTEN 0      128    0.0.0.0:22         0.0.0.0:*\nLISTEN 0      128    127.0.0.1:8080     0.0.0.0:*"
    }
  ],
  "welcome": "Ticketing platform incident replay on soc-bastion. Compare the ticket service DNS, TLS policy, and HTTP response headers.",
  "hostTitle": "soc@soc-bastion:~",
  "promptText": "[soc@soc-bastion ~]$"
}
```

Compare the DNS address with a known-good answer from your approved resolver. In the simulated TLS response, the server sends a protocol version alert before presenting a certificate. On a real test, a local OpenSSL error such as `no protocols available` leaves the server policy unverified. Confirm you tested the intended listener before recording the result.

## Connecting the Saturday alerts

Attackers frequently launch noisy DDoS floods to pull SOC attention away from quieter intrusion attempts:

```text
10:00  DDoS: UDP flood from ~9,000 IPs hitting checkout VIP at 18 Gbps
       -> Enable upstream scrubbing and UDP rate limiting at edge
11:30  Spraying: 2,014 accounts, 1-2 tries each, password "Summer2026!"
       -> Block source IPs; verify MFA; check for successful logins
14:00  Traversal: GET /download?file=../../etc/passwd (220 WAF blocks)
       -> Confirm blocks; ticket developers to map numeric file IDs via allow list
16:10  Venue evil twin -> warn attendees; notify venue IT; reset victim password
```

Checking successful authentications during the 11:30 spraying window reveals **two compromised customer accounts**. The SOC revokes both active sessions immediately and forces password resets with MFA enrollment.

:::predict Why do classic account lockout thresholds (for example, lock after 5 failed tries) fail to stop password spraying?
Because the attacker tries only **1 or 2 common passwords per account** across thousands of usernames, never reaching the per-account threshold of 5 failures. Detecting spraying requires cross-account correlation alerts in the IdP/SIEM paired with **MFA** and banned-password lists.
:::

:::warning Never rely solely on a WAF to fix traversal or injection
A WAF provides fast temporary protection against `../../etc/passwd` or SQLi payloads, yet developers must still fix the root cause in application code using strict allow-list validation (such as mapping opaque IDs rather than accepting raw file paths) and parameterized queries.
:::

:::exam-lens What SY0-801 tests on sp8-2.5b
Distinguish **brute force**, **password spraying**, and **credential stuffing** from log patterns. Differentiate **CSRF** (browser victim) from **SSRF** (server victim), **reflected** from **amplified** DDoS, and **downgrade** from **collision/birthday** cryptographic attacks.
:::
