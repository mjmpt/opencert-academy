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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online ticket seller has a rough Saturday. At 10:00 the checkout page slows to a crawl while traffic triples, mostly UDP packets from thousands of addresses. At 11:30 the identity team sees failed logins for 2,000 different accounts, each with only one or two attempts. At 14:00 the web application firewall logs requests containing `../../etc/passwd`. And a customer reports that the public Wi-Fi at a venue showed a login page asking for her ticket account password. The SOC lead must label each event, decide whether they are connected, and choose the response for each.

## What you need to know

### Network attacks

- **Distributed denial of service (DDoS)**: many systems flood a target to exhaust bandwidth, connections or application resources. **Reflected** attacks send requests with the victim's spoofed address to third-party servers, which reply to the victim. **Amplified** attacks pick services whose replies are much larger than the requests, such as open DNS resolvers. Signs: traffic spikes from many sources, many small requests that cause large replies, and service slowdowns.
- **DNS attacks**: poisoning a resolver's cache to send users to a fake site, hijacking a domain's registration, or using DNS as a tunnel to move data out. Signs: unexpected changes in DNS answers, very long or random-looking query names.
- **Wireless attacks**: an **evil twin** access point copies a real network name. A **rogue access point** is an unauthorized device on the network. **Deauthentication** frames knock users off so they reconnect to the attacker. The venue's fake login page fits an evil twin with a captive portal.
- **On-path attack** (formerly man-in-the-middle): the attacker sits between two parties and reads or changes traffic. ARP spoofing on a LAN is one method.
- **Credential replay**: captured authentication data is sent again to log in as the victim.
- **Malicious code** delivered over the network, such as exploit traffic that drops a payload.

### Application attacks

- **Injection**: input is treated as code: SQL, command, LDAP or other. OWASP's input validation guidance recommends allow-list validation of type, length and format, combined with safe APIs such as parameterized queries.
- **Buffer overflow**: too much input overwrites memory.
- **Replay**: a valid request or token is captured and sent again. Nonces, timestamps and short token lifetimes stop it.
- **Privilege escalation**: a user or process gains rights it should not have. ATT&CK groups these techniques under tactic TA0004.
- **Forgery**: **cross-site request forgery (CSRF)** tricks a logged-in browser into sending a request the user did not intend. **Server-side request forgery (SSRF)** tricks a server into calling internal addresses for the attacker.
- **Directory traversal**: input such as `../` walks out of the intended folder to read other files, like the WAF logs on Saturday.

### Cryptographic attacks

- **Downgrade**: the attacker forces two parties to use an older, weaker protocol or cipher. Disabling old versions on the server defeats it.
- **Collision**: two different inputs that produce the same hash. Collisions break integrity checks and signatures that rely on that hash. This is why MD5 and SHA-1 are retired for security use.
- **Birthday attack**: a collision search that uses the statistics of the birthday problem, so finding some collision takes far fewer attempts than finding a specific match.

### Password attacks

MITRE ATT&CK technique T1110 (Brute Force) covers these methods.

- **Brute force**: many guesses against one account. Signs: many failures for one user, then lockout.
- **Password spraying**: a few common passwords tried against many accounts. Each account sees only one or two failures, so lockout rarely triggers. Signs: failures spread across many users from a small set of sources, like the 11:30 event.
- **Credential stuffing**: username and password pairs leaked from another site are tried on yours.

| Event pattern | Likely attack | Key log source |
|---|---|---|
| Many sources, UDP flood, slow site | Reflected or amplified DDoS | Edge router, DDoS service |
| Many accounts, 1 to 2 failures each | Password spraying | Identity provider sign-in logs |
| Many failures on one account, lockout | Brute force | Directory or IdP logs |
| `../` or `%2e%2e%2f` in URLs | Directory traversal | WAF and web server logs |
| `' OR 1=1` in parameters | SQL injection | WAF, application logs |
| Client offered TLS 1.3 but session used old version | Downgrade | TLS termination logs |
| Fake captive portal on venue Wi-Fi | Evil twin | Wireless IDS, user reports |

## How it works in practice

The SOC lead writes the day's timeline and response.

```text
10:00  DDoS: UDP from ~9,000 IPs to checkout VIP, 18 Gbps peak
       -> Enable upstream DDoS scrubbing, rate limit UDP at edge
11:30  Spraying: 2,014 accounts, 1-2 failures each, 37 source IPs, password "Summer2026!"
       -> Block sources, enforce MFA on all customer logins, notify affected users
14:00  Traversal: GET /download?file=../../etc/passwd (WAF blocked, 220 tries)
       -> Confirm block, ticket dev team to validate file parameter against allow list
16:10  Evil twin report at venue -> notify venue, post warning, rotate the user's password
```

### Are they connected?

The DDoS and the spraying started 90 minutes apart. Attackers sometimes use a flood as a distraction while they try something quieter. The lead checks whether any spraying source also took part in the flood and whether any account logged in successfully during the spraying window. Two accounts did. Those sessions are revoked and the accounts reviewed.

### Fixing the traversal at the source

The WAF blocked the requests, but the parameter should never accept a path. The developers change the code to accept only a file ID from an allow list and map it to a file on the server, instead of taking a file name from the user.

## Common pitfalls

- **Relying on lockout to stop spraying.** Spraying stays under the lockout threshold. Use MFA and detection across accounts.
- **Fixing injection only at the WAF.** The WAF helps, but the code must validate input and use safe APIs.
- **Missing the distraction.** A loud DDoS can hide a quiet intrusion. Watch other logs during a flood.
- **Leaving old protocol versions enabled "for compatibility".** That is what downgrade attacks need.
- **Confusing CSRF and SSRF.** CSRF abuses the user's browser. SSRF abuses the server.

## Exam focus

- Identify network attacks from traffic patterns: DDoS (reflected, amplified), DNS attacks, evil twin, on-path, replay.
- Identify application attacks from log entries: injection, traversal, forgery, privilege escalation, buffer overflow.
- Explain downgrade, collision and birthday attacks.
- Distinguish brute force, password spraying and credential stuffing by their sign-in patterns.

## Summary

- Reflected and amplified DDoS use third-party servers to multiply traffic.
- Evil twins and rogue access points target wireless users.
- Injection, traversal and forgery show up as odd input in application and WAF logs.
- Downgrade attacks need old protocols. Collisions break weak hashes.
- Spraying spreads guesses across many accounts to avoid lockout.
