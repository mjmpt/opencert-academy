---
id: sp8-l-4.1b
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.1]
lang: en
title: "\"Mitigating controls: endpoint protection, email security and application security\""
summary: "How EDR, XDR and host protections defend devices, how SPF, DKIM and DMARC protect email, and which secure coding and runtime controls protect applications."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-endpoint
    title: "Microsoft Defender for Endpoint (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["endpoint detection and response"]
  - url: https://www.rfc-editor.org/rfc/rfc7489
    title: "RFC 7489, DMARC (IETF)"
    checked: 2026-11-24
    expect: ["DMARC"]
  - url: https://www.rfc-editor.org/rfc/rfc7208
    title: "RFC 7208, Sender Policy Framework (IETF)"
    checked: 2026-11-24
    expect: ["Sender Policy Framework"]
  - url: https://www.rfc-editor.org/rfc/rfc6376
    title: "RFC 6376, DomainKeys Identified Mail (IETF)"
    checked: 2026-11-24
    expect: ["DomainKeys Identified Mail"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html
    title: "Session Management Cheat Sheet (OWASP)"
    checked: 2026-11-24
    expect: ["cookie"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An accounting firm's finance director almost paid a 48,000 USD invoice that came from an address that looked exactly like the firm's CEO. The message passed the spam filter. In the same week, an EDR alert showed a macro in a fake invoice trying to start PowerShell on a junior accountant's laptop, and a penetration tester reported that the client portal's session cookie could be read by scripts in the browser. The IT manager has three tickets: stop people from spoofing the firm's domain, make sure endpoint alerts lead to action, and fix the portal's session handling.

## What you need to know

### Endpoint protection

- **Antivirus** matches known malicious files. It is a baseline, not a full defense.
- **Endpoint detection and response (EDR)** records process, file, network and registry activity on each device, detects suspicious behavior and lets responders act: isolate the device, kill a process, collect files. Microsoft describes Defender for Endpoint as an enterprise endpoint security platform that prevents, detects, investigates and responds to advanced threats, with EDR as one of its capabilities.
- **Extended detection and response (XDR)** correlates signals across endpoints, email, identity and cloud, so one incident appears as one story rather than many alerts.
- **Host-based intrusion prevention (HIPS)** blocks suspicious actions on the host, such as an Office app starting a script engine.
- **Host-based firewall** limits inbound and outbound connections per device.
- **File integrity monitoring (FIM)** alerts when critical files change, such as system binaries or web server content.
- **User behavior analytics (UBA)** learns normal behavior for accounts and flags unusual patterns, such as mass downloads.

### Email security

Email was designed without sender authentication. Three DNS-based standards add it:

- **Sender Policy Framework (SPF)**, RFC 7208: the domain publishes a TXT record listing which servers may send mail for it. Receivers check the connecting server against that list.
- **DomainKeys Identified Mail (DKIM)**, RFC 6376: the sending server signs messages with a private key. The public key is published in DNS under a selector. Receivers verify the signature, which also proves the signed parts were not changed.
- **Domain-based Message Authentication, Reporting and Conformance (DMARC)**, RFC 7489: the domain publishes a policy saying what receivers should do when a message fails SPF and DKIM alignment with the visible From domain: `none` (monitor), `quarantine` or `reject`. It also asks receivers to send reports.

**Alignment** matters. SPF and DKIM can pass for a different domain than the one the user sees. DMARC checks that the passing domain matches the From address.

An **email gateway** adds filtering for malware, links and attachments, and often sandboxing. Even with all of this, a message from a look-alike domain can pass every check, because it is authentic for the attacker's domain. Process controls, such as calling back on payment changes, cover that gap.

### Application security

- **Input validation**: accept only expected type, length and format, on the server side.
- **Secure cookies**: OWASP recommends the `Secure` attribute (sent only over HTTPS), `HttpOnly` (not readable by scripts) and `SameSite` (limits cross-site sending) for session cookies.
- **Session management**: random, long session IDs, new ID after login, timeouts, server-side invalidation at logout.
- **Static code analysis (SAST)**: scans source code for flaws before release. **Dynamic analysis (DAST)** tests the running application.
- **Code signing**: proves software comes from the publisher and was not changed.
- **Sandboxing**: runs untrusted code or files in an isolated environment, such as an email gateway detonating attachments.

### Mobile solutions

**Mobile device management (MDM)** enforces settings, apps and wiping. Deployment models: **BYOD** (bring your own device, lowest company control), **COPE** (corporate-owned, personally enabled), **CYOD** (choose your own device from an approved list). Corporate-owned devices allow more control.

| Problem | Control | Layer |
|---|---|---|
| Spoofed From address with your domain | SPF + DKIM + DMARC reject | Email (DNS) |
| Macro starts PowerShell | HIPS / attack surface reduction rule, EDR | Endpoint |
| Session cookie read by injected script | HttpOnly and Secure cookie attributes | Application |
| Unknown change to web server files | File integrity monitoring | Server |
| Same attacker in mail, endpoint and identity | XDR correlation | Cross-domain |

## How it works in practice

### Ticket 1: email authentication

The IT manager publishes the records step by step, starting with monitoring.

```text
example-firm.com.        TXT "v=spf1 include:spf.mailprovider.example -all"
sel1._domainkey.example-firm.com. TXT "v=DKIM1; k=rsa; p=MIIBIjANBg...IDAQAB"
_dmarc.example-firm.com. TXT "v=DMARC1; p=none; rua=mailto:dmarc@example-firm.com"
```

After two weeks of reports show that only the mail provider and the billing platform send as the firm, the billing platform is added to SPF and signs with DKIM. Then the policy moves to `p=quarantine`, and a month later to `p=reject`. Messages spoofing the exact domain are now rejected by receivers that honor DMARC.

### Ticket 2: endpoint alerts

The EDR alert showed `WINWORD.EXE` starting `powershell.exe` with an encoded command. The response playbook now says: isolate the device from the EDR console, collect the document and the command line, check whether other devices opened the same file, and block the file hash. An attack surface reduction rule that blocks Office apps from creating child processes is turned on in audit mode first, then in block mode.

### Ticket 3: portal session cookie

The developers change the cookie:

```text
Set-Cookie: portal_sid=8f2c...; Secure; HttpOnly; SameSite=Lax; Path=/
```

They also issue a new session ID after login and invalidate it on the server at logout. A SAST rule is added to the pipeline to flag cookies set without these attributes.

### The look-alike domain

The near-miss invoice came from `examp1e-firm.com`. DMARC cannot stop it, because it is a different domain. The firm adds a rule that tags external mail with a banner, blocks newly registered domains at the gateway, and requires a phone callback to a known number for any payment change.

## Common pitfalls

- **Publishing DMARC at reject on day one.** Legitimate senders you forgot will fail. Start at `none`, read reports, then tighten.
- **Thinking SPF alone stops spoofing.** SPF checks the envelope sender, not the From address the user sees. DMARC alignment closes that gap.
- **Collecting EDR alerts without a response playbook.** Detection without action is only logging.
- **Validating input only in the browser.** Attackers skip the browser. Validate on the server.
- **Setting session cookies without HttpOnly and Secure.** Scripts and plain HTTP can then expose them.

## Exam focus

- Compare antivirus, EDR, XDR, HIPS, host firewall, FIM and UBA.
- Explain what SPF, DKIM and DMARC each check, and why DMARC needs alignment.
- Choose application controls: input validation, secure cookies, SAST, DAST, code signing, sandboxing.
- Compare mobile deployment models: BYOD, COPE, CYOD.

## Summary

- EDR records and responds on devices. XDR correlates across email, identity and cloud.
- SPF lists allowed servers, DKIM signs messages, DMARC sets policy and requires alignment.
- Look-alike domains need process controls such as callbacks.
- Secure, HttpOnly and SameSite cookie attributes protect sessions.
- SAST checks code, DAST tests the running app, sandboxes run untrusted content safely.
