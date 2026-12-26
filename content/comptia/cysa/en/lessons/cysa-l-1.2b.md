---
id: cysa-l-1.2b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.2]
lang: en
title: "Application, identity, email and cloud indicators"
summary: "Reading web logs, authentication logs, mail headers and cloud sign-ins to spot injection, credential attacks, phishing and account takeover."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-11-23
    expect: ["web application security risks"]
  - url: https://attack.mitre.org/techniques/T1566/
    title: "Phishing, technique T1566 (MITRE ATT&CK)"
    checked: 2026-11-23
    expect: ["phishing"]
  - url: https://www.rfc-editor.org/rfc/rfc7489
    title: "RFC 7489, DMARC (IETF)"
    checked: 2026-11-23
    expect: ["dmarc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Three alerts arrive within ten minutes. The web application firewall flags a burst of requests with `' OR 1=1` in a search parameter. The identity provider reports a successful sign-in for a finance user from a country the company does not operate in, minutes after the same user signed in from the head office. A third ticket forwards an email that looks like a shipping notice and asks for a login. They come from three tools and one adversary might be behind all of them. You need to read each artifact on its own terms and decide which deserves attention first.
:::

## What you need to know

### Application indicators

Applications leave their own traces, different from host or network clues.

- **Injection attempts.** SQL injection, command injection and cross-site scripting show up as syntax in parameters: quotes, `UNION SELECT`, `;`, `../`, `<script>`. The OWASP Top 10 lists injection and other risk categories that guide what to hunt for.
- **Error pages with detail.** Stack traces or database errors in responses show an attacker is probing and that your application leaks information.
- **Unusual response sizes.** A normal search returns a few KB. A response of 8 MB to the same endpoint suggests data dumping.
- **New accounts or privilege changes** inside the application outside the normal admin workflow.
- **Outbound connections from the server.** A web server that suddenly makes outbound requests to the internet may have a webshell or server-side request forgery in play.
- **Service interruption and log gaps.** Crashes after crafted input hint at memory corruption. A gap in the log may be log tampering or an agent failure.
- **Odd authentication patterns.** Credential stuffing (many accounts, one source, a few attempts each) and password spraying (one password, many accounts) look different from brute force (one account, many passwords).

### Identity and cloud indicators

Most intrusions now involve a stolen identity at some point.

- **Impossible travel.** Two sign-ins for the same user from distant places in less time than travel allows. Beware false positives from VPN exit points and mobile carriers.
- **New device or new user agent** for a long-standing user.
- **MFA fatigue.** Many push prompts denied, then one approved.
- **Mailbox rules.** An inbox rule that forwards mail externally or deletes security notices, created right after a suspicious sign-in.
- **Token or key misuse.** An access key used from an unfamiliar IP, or an OAuth app granted wide permissions.
- **Privilege changes in the control plane.** A new role assignment, a policy change that disables logging, a snapshot shared with an outside account.

### Email indicators

- **Header mismatches.** The visible `From:` differs from the `Return-Path` or `Reply-To`.
- **Authentication results.** SPF, DKIM and DMARC results appear in the `Authentication-Results` header. DMARC (RFC 7489) lets the domain owner say what to do when messages fail alignment. A failure on a message claiming to be from your own CEO is a strong clue.
- **Look-alike domains.** `paypa1.com`, `micros0ft-support.net`, or a unicode homograph.
- **Obfuscated links.** URL shorteners, redirectors, encoded parameters and a display text that does not match the real destination.
- **Attachment types.** Macro-enabled Office files, ISO or LNK files, password-protected archives. ATT&CK groups these under Phishing (T1566).
- **Urgency and pressure.** Social engineering is an indicator too, even though no log records it. A caller asking for an MFA reset with urgency is a leading signal.

## How it works in practice

**Alert 1, the web request.** The WAF log line:

```text
203.0.113.77 [23/Nov/2026:09:41:12 +0000] "GET /search?q=widgets'%20OR%201=1-- HTTP/1.1" 200 8423917 "-" "sqlmap/1.8"
```

Three details matter. The payload `' OR 1=1--` is classic SQL injection. The User-Agent identifies sqlmap, an automated tool. The status is 200 and the response is 8,423,917 bytes. A 200 with an enormous body means the injection may have worked. Check application logs for the same time, look at the database query log, and ask whether the endpoint uses parameterized queries.

**Alert 2, the sign-in.** From the identity provider:

```text
2026-11-23T09:12:40Z user=ana.silva result=success ip=198.51.100.23 country=PT device=corp-laptop mfa=push
2026-11-23T09:44:05Z user=ana.silva result=success ip=203.0.113.88 country=RO device=unknown mfa=push
```

32 minutes apart, two countries, a new device. The second sign-in needed a push approval. Check the MFA logs for repeated denied prompts before that approval, check mailbox rules created after 09:44, and look at what the session accessed.

```text
index=idp user=ana.silva earliest=-24h
| stats count(eval(result="failure")) as fails count(eval(mfa_result="denied")) as denied by ip
```

**Alert 3, the email.** Read the headers, not the body.

```text
Authentication-Results: mx.corp.example; spf=fail smtp.mailfrom=billing@parcel-track.example;
 dkim=none; dmarc=fail header.from=corp.example
From: "Accounts Payable" <ap@corp.example>
Return-Path: <billing@parcel-track.example>
```

The `From` shows your own domain, the `Return-Path` shows another, SPF fails, DKIM is missing and DMARC fails. If your policy was `p=none`, the gateway delivered it anyway. Search for other recipients, check who clicked, and block the sender domain and URL.

**Tie them together.** If the phishing link points to a fake login page and Ana's sign-in from Romania followed within the hour, alerts 2 and 3 are likely one intrusion. The web injection may be unrelated opportunistic scanning. Priority: contain Ana's session and reset credentials first, then handle the injection.

### Triage table

| Indicator | Confidence alone | Best confirming evidence |
| --- | --- | --- |
| SQL syntax in a URL | Low (scanners hit everything) | 200 response with large body, DB errors, unusual queries |
| Impossible travel | Medium | New device, denied MFA prompts, mailbox rule |
| SPF and DMARC fail on internal domain | High for spoofing | Click and credential entry evidence |
| New inbox forwarding rule | High | Sign-in preceding it from a new IP |
| Burst of failed logons, then success | High | Same source for all attempts |

### Worked example: linking identity and email evidence

At 09:44, the identity provider records a successful sign-in from an unfamiliar device. The user reports approving a push shortly before the event. An email delivered earlier that morning claims to come from Accounts Payable, but its envelope sender differs from the visible sender and its authentication results fail. Treat these as related leads, not a proven chain. Preserve the message with complete headers and record the original identity event fields. Ask the identity team to review the session, device registration, MFA prompt history, and resources accessed after sign-in. Search mailbox audit records for forwarding rules, delegate changes, or application consent created in the same period. If evidence confirms unauthorized access, follow the account containment procedure and document each action. If the user was traveling or using a managed secure access service, location alone may be misleading; device and session details still need review. The case record should distinguish confirmed observations from the suspected connection between the message and sign-in.

:::predict Evidence: the identity log shows a new device and a geographically distant successful sign-in after the user approved a push, while the message headers fail SPF and DMARC for a claimed internal sender. Which event gets immediate priority?
Review the session and MFA history, then contain the account session under the response plan while preserving the original email. The sign-in and mail evidence may be connected, but verify access and mailbox changes before asserting the relationship.
:::

:::warning Common pitfalls
- **Alerting only on failures.** The dangerous event is the success after many failures, or the success from a new place.
- **Trusting the visible From address.** Always read the authentication results and the envelope sender.
- **Treating every scanner hit as an attack on you.** Internet-facing apps see injection strings constantly. Look at the response, not the request alone.
- **Forgetting the post-compromise step.** Mailbox rules, new app consents and new API keys are how attackers stay in after a password reset.
- **Over-trusting geolocation.** VPNs and mobile carriers produce false impossible travel. Corroborate with device and session data.
- **Not preserving the message.** Export the original email with headers before the gateway purges it.
:::

:::exam-lens Exam focus
- Identify application attack indicators from log lines and decide whether the attack succeeded.
- Distinguish brute force, password spraying and credential stuffing from their patterns.
- Read email authentication results and header fields to recognize spoofing and phishing.
- Spot identity compromise signals and the persistence actions that follow.
- Prioritize alerts by likely impact and by linkage between them.
:::

## Summary

- Application indicators sit in request payloads, response sizes, errors and unexpected outbound connections.
- Identity indicators include impossible travel, new devices, MFA fatigue and new mailbox rules.
- Email analysis relies on headers and authentication results rather than on the visible sender.
- Confidence rises when separate sources agree.
- Linking alerts into one story decides the order of response.
