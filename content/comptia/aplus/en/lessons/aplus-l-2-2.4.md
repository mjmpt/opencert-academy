---
id: aplus-l-2-2.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.4]
lang: en
title: "Social engineering, threats and vulnerabilities"
summary: "How phishing, vishing, smishing, whaling, impersonation, tailgating, shoulder surfing and dumpster diving work, which technical threats (DoS, on-path, brute force, SQL injection, XSS, zero-day, supply chain) a technician should recognize, and how vulnerabilities such as unpatched and end-of-life systems create risk."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["social engineering"]
  - url: https://www.cisa.gov/secure-our-world/recognize-and-report-phishing
    title: "Recognize and report phishing (CISA)"
    checked: 2026-11-24
    expect: ["phishing"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3 Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance assistant receives a call from someone claiming to be the help desk: "We see malware on your PC, please read me the code from your authenticator app so we can clean it." Earlier, the CFO got an email that looked like it came from the CEO asking for an urgent wire transfer to a new supplier. The assistant hesitates and calls the real help desk. Your job is to explain what these attacks are, how to recognize them, and what the help desk does next.
:::

## What you need to know

### Social engineering attacks

Social engineering manipulates people rather than systems. Attackers use urgency, authority, fear, curiosity and helpfulness.

| Attack | How it works |
|---|---|
| Phishing | Fraudulent emails that lure users to click links, open attachments or give credentials |
| Spear phishing | Phishing aimed at a specific person, using personal details |
| Whaling | Spear phishing aimed at executives |
| Vishing | Voice phishing by phone call |
| Smishing | Phishing by SMS or messaging apps |
| QR code phishing | Malicious QR codes on posters, emails or parking meters |
| Business email compromise (BEC) | Impersonating executives or suppliers to redirect payments |
| Impersonation | Pretending to be IT, a vendor, a courier or a manager |
| Pretexting | Building a believable story to get information |
| Tailgating / piggybacking | Following someone through a secure door |
| Shoulder surfing | Watching someone type a password or PIN |
| Dumpster diving | Searching trash for documents and devices |
| Evil twin | Fake Wi-Fi access point copying a real network name |

### Technical threats

- **Denial of service (DoS)** and **distributed DoS (DDoS)**: overwhelm a service so legitimate users cannot reach it.
- **On-path attack** (formerly man-in-the-middle): intercepting traffic between two parties, for example on a rogue Wi-Fi.
- **Brute force** and **dictionary attacks**: guessing passwords; **password spraying** tries common passwords across many accounts.
- **Credential stuffing**: reusing passwords leaked from other sites.
- **SQL injection**: malicious input that changes a database query.
- **Cross-site scripting (XSS)**: injecting scripts into web pages viewed by others.
- **Zero-day**: an attack on a vulnerability with no available patch.
- **Supply chain attack**: compromising a vendor's software or update to reach its customers.
- **Insider threat**: a current or former employee misusing access.
- **Spoofing**: faking an email address, caller ID, IP or MAC address.

### Vulnerabilities

- **Unpatched systems** and **end-of-life (EOL) OSs** without security updates.
- **Non-compliant systems** that do not meet policy (no encryption, disabled antivirus).
- **Unprotected systems**: missing antivirus or firewall.
- **BYOD** devices outside management.
- **Default or weak passwords**, **open ports and services**, **misconfigurations**.

### Physical and insider threats

Not every threat comes through the inbox. Lost or stolen laptops, screens left signed in within shared spaces, documents left on printers and USB drives found in the car park are all ways data leaves an organization. A **USB drop attack** leaves infected drives where staff will find and plug them in out of curiosity; the rule is simple: never plug in unknown media, hand it to IT. **Insider threats** include careless staff as well as malicious ones: an employee who emails client files to a personal account to work at home creates the same exposure as an attacker. Clear policies, DLP rules and least-privilege access reduce both.

### Responding when someone has clicked

If a user clicked a phishing link or entered credentials, act quickly: reset the password, revoke sessions, review and reset MFA methods, check mailbox rules (attackers often add rules that forward or hide mail), scan the device, and search for the same message in other mailboxes. Record what happened in the incident ticket, including the time of the click and the time each step was completed.

## How it works in practice

**The vishing call.** The assistant did the right thing. The help desk:

```text
1. Confirms: the help desk never asks for MFA codes or passwords
2. Logs a security incident; records caller number, time and script used
3. Checks the account sign-in logs for MFA prompts or sign-ins from unknown locations
4. Warns staff through the security channel: "Calls claiming to be IT asking for codes are fake"
5. Reports the number to the phone provider if policy allows
```

**The CEO wire request.** The CFO checks the email headers and sees the "From" name is the CEO, but the reply-to is a look-alike domain. Policy says payment changes must be verified by a call to a known number. The CFO calls the CEO, who knows nothing about it. The help desk:

```text
- Reports the email with the "Report phishing" button
- Blocks the look-alike domain at the mail gateway
- Searches for the same email in other mailboxes and removes it
- Reviews DMARC settings so spoofing of the company's own domain is rejected
```

### Recognizing phishing

Signs: unexpected urgency, a mismatch between display name and address, look-alike domains (rn instead of m), generic greetings, requests for credentials or payment changes, links whose real target differs from the text (hover to check), and attachments with double extensions or macros. When in doubt, verify through a separate channel you already trust.

### Building a reporting culture

Users who report quickly limit damage. Make reporting easy (one button in the mail client, one phone number), thank people who report, including false alarms, and never shame someone who clicked. Run simulated phishing exercises followed by short training, and share real examples from the company's own mailboxes.

Share the outcome with the team so everyone learns from it.

### Worked example: turn a suspicious request into a contained incident

The assistant's call to the real help desk is a useful independent-channel check. The technician should record the caller's claimed identity, callback number, time and requested action without asking the user to engage further. A caller ID that appears familiar is not proof of identity. Tell the user not to disclose a password or MFA code, then follow the incident process to review sign-in records and notify the security owner. If the user already shared a code, treat that as a possible account exposure and use the approved process to revoke sessions, reset credentials and review MFA methods.

The payment email needs the same separation between a display name and verified authority. The CFO used a known telephone number from the firm's directory rather than the number or reply address in the email. That check established that the CEO had not made the request. The help desk can report the message, search for copies in other mailboxes, and apply the approved mail-gateway action. Preserve the message and relevant headers for the incident record. Do not reply to the suspicious message or click its link to test it. If payment details were changed or a transfer was started, escalate immediately through the firm's financial incident procedure.

For a user who clicked, entered credentials or opened an attachment, gather the time and exact action without blame. Ask whether credentials were typed, whether an MFA prompt was approved, and whether a file was opened. Follow the response plan for account protection and endpoint scanning, and check whether other recipients received the same message. A click alone does not prove compromise, but it is enough to report and assess. If the user is unsure, preserve the uncertainty rather than guessing.

At the end, document the evidence, containment, owner and next review time. Share a short warning through the approved security channel when other staff may be targeted. Thank the reporter and explain the safe next step. A reporting culture works when staff can raise a concern quickly without being blamed for an honest mistake.

Preserve the user's report in their own words where practical, and distinguish it from the technician's conclusions. Keep the report button, callback path and escalation owner easy to find in the ticket. This lets another analyst act on the evidence without reopening the suspicious link or relying on an unverified caller.

:::predict An employee entered a password after following a link, then immediately reported it. What should the help desk do first, and which details should it avoid trusting from the original message?
Use the approved account incident process from a separate trusted channel: secure the account, revoke sessions and review MFA, then assess the endpoint and other recipients. Do not trust the sender display name, reply address or phone number embedded in the message as identity proof.
:::

:::warning Common pitfalls
- **Help desk staff resetting passwords or MFA on a caller's word.** Verify identity through a known channel first.
- **Trusting caller ID or display names.** Both can be spoofed.
- **Blaming users who report late.** It discourages reporting.
- **Ignoring EOL systems** because "nothing has happened yet".
- **Holding doors for strangers** in secure areas.
:::

:::exam-lens Exam focus
- Identify social engineering attacks from scenarios: phishing variants, vishing, smishing, whaling, impersonation, tailgating, shoulder surfing, dumpster diving, evil twin.
- Recognize technical threats: DoS/DDoS, on-path, brute force, credential stuffing, SQL injection, XSS, zero-day, supply chain, insider, spoofing.
- Identify vulnerabilities: unpatched, EOL, non-compliant, unprotected, BYOD systems.
:::

## Summary

- Social engineering targets people; verification through a trusted channel defeats most of it.
- IT never needs your password or MFA code.
- Payment changes need out-of-band confirmation.
- Know the technical threats by name and behavior.
- Unpatched and EOL systems are the vulnerabilities attackers use most.
