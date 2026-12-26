---
id: ccst-l-6.2
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-6.2]
lang: en
title: "Foundational security concepts"
summary: "Describe CIA confidentiality integrity availability, AAA, MFA, encryption, certificates, password complexity, identity stores, and common threats."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "Transport Layer Security Protocol Version 1.3 (RFC 8446)"
    checked: 2026-12-09
    expect: ["Transport Layer Security", "TLS 1.3"]
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "SSH Protocol Architecture (RFC 4251)"
    checked: 2026-12-09
    expect: ["Secure Shell", "transport layer"]
  - url: https://www.rfc-editor.org/rfc/rfc9110.txt
    title: "HTTP Semantics (RFC 9110)"
    checked: 2026-12-09
    expect: ["Hypertext Transfer Protocol", "HTTP semantics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Staff click a polished invoice link, a server rejects a valid certificate, and a locked account resets a password three times in one morning. Security concepts tangle in every user story. Confidentiality, integrity, and availability name what protection means. Authentication, authorisation, and accounting name the access machinery. Encryption and certificates carry identity and secrecy on wires. Phishing, malware, spam, and denial of service name the opposing forces. Entry level fluency means translating user panic into those terms calmly, then routing the incident without touching evidence carelessly.
:::

## What you need to know

### CIA goals for every control decision

Confidentiality means only authorised parties can read data. Encryption, access control, and physical security serve confidentiality. Integrity means data and systems remain accurate and unaltered except by authorised change. Hashing, signatures, change control, and backups serve integrity. Availability means authorised users can reach systems when needed. Redundancy, capacity planning, backups, and denial of service resistance serve availability. Controls often trade goals against each other. Aggressive account lockout protects confidentiality and integrity while risking availability during password attacks. Exam items name the goal a described control primarily serves.

Authentication answers who are you. Authorisation answers what may you do after identity proof. Accounting records what was done for audit and billing. The AAA triad structures identity systems from login servers to network access control. A successful login with denied file access is an authorisation boundary, not an authentication failure. Logs complete the triad by preserving evidence for investigations. Missing accounting turns incidents into unsupported memories.

Additional goals sometimes appear in extended lists, including non repudiation through signatures and auditability through logging. Entry level scope centres on the CIA three and the AAA three. Scenario wording maps controls to goals: encrypted file transfer serves confidentiality in transit. Digital signatures serve integrity and non repudiation. Load balancing and backups serve availability. Naming the goal prevents vague security word salad in answers.

### Identity machinery: passwords, MFA, stores, and certificates

Password complexity rules combine length, uniqueness, and resistance to guessing. Modern guidance favours long passphrases, screening against breached lists, rate limiting, and lockout or delay controls over ritual symbol rotation that drives reuse. Multi factor authentication adds a second proof class beyond knowledge, such as a possession authenticator app or hardware token, a biometric inherence factor, or a location signal in risk based designs. MFA blunts password theft and phishing reuse, although real time phishing proxies still harvest sessions and enrolment flows need protection.

Identity stores hold accounts and attributes. Local stores live on one device. Directory services centralise many systems with replication and group policy. Cloud identity providers federate sign in across applications with single sign on protocols. Each store governs provisioning, deprovisioning speed, password policy, and recovery paths. Orphaned accounts for departed staff are audit findings in every model. Help desk resets follow identity proofing rules because account recovery is the softest authentication door in most organisations.

Certificates bind public keys to identities through certificate authorities. TLS certificates authenticate web servers and encrypt sessions. Device certificates authenticate network access. Code signing certificates authenticate software publishers. Expiry, wrong names, untrusted issuers, and skewed clocks produce the familiar browser warnings. Certificate health is operational hygiene with renewal calendars and inventory. Encryption algorithms fall into symmetric designs for bulk secrecy with shared keys and asymmetric designs for key exchange and signatures. TLS combines both families in practice.

### Threats staff actually meet

Phishing messages impersonate trusted senders to harvest credentials, payments, or malware execution. Spam is bulk unsolicited mail that carries phishing and malware at scale. Modern lures use plausible invoices, delivery notices, shared document prompts, and executive impersonation. Harvested credentials feed account takeover, mailbox rules, and internal phishing waves. Reporting paths matter as much as filters. One click report buttons and preserved headers accelerate takedowns and other user warnings.

Malware covers viruses, worms, trojans, ransomware, spyware, and loaders delivered through attachments, downloads, removable media, and exploited services. Ransomware encrypts or steals data for extortion and converts availability and confidentiality failures into payment pressure. Defence layers endpoint detection, patching, least privilege, email filtering, backups tested by restoration, and network segmentation. Denial of service attacks flood bandwidth, services, or application resources to destroy availability. Volumetric floods target links. Protocol and application attacks target servers and state tables.

Incident first moves protect people and evidence. Disconnect a suspected compromised endpoint from reachable networks under policy direction. Preserve screens, times, sender addresses, and file hashes instead of deleting eagerly. Reset credentials through approved paths when compromise is plausible. Escalate to security owners with timeline facts. Help desk heroics that wipe logs destroy investigations. Exam scenarios reward containment plus evidence preservation over hurried local fixes.

## How it works in practice

Inspect a Windows certificate warning suspect by checking clock health and address data before blaming the web server.

```
Windows identity checks
ipconfig /all
w32tm /query /status
ping -n 4 gateway-name

Browser warning evidence to record
Certificate name shown
Issuer shown
Validity dates shown
Device clock date and time
```

DHCP supplied gateway and DNS data clear addressing basics. Clock status reveals skew that can make a valid certificate appear not yet valid or expired. Warning text fields identify name mismatch versus expiry versus trust failure. Each verdict routes work differently: time service repair, certificate renewal, DNS correction, or security escalation when impersonation is plausible. Identity machinery becomes visible through those four fields.

| Concept | Question answered | Example control | Goal served |
| --- | --- | --- | --- |
| Authentication | Who are you | Password plus MFA | Confidentiality gate |
| Authorisation | What may you do | Group permissions on shares | Least privilege access |
| Accounting | What happened | Centralised logs with timestamps | Investigation evidence |
| Encryption | Who can read content | TLS on port 443 | Confidentiality in transit |
| Certificates | Whose key is this | CA signed server identity | Integrity and trust |

### Respond to a suspected credential disclosure

Classify the event by what is known, not by what the user fears. The entered password and unexpected MFA approval are evidence that an account may be exposed. They do not prove which data was accessed or whether malware ran. Record the user's report, the message sender and time, the page address if safely available, the account involved, and the MFA event time. Preserve the message and relevant headers according to policy so security staff can investigate the lure and warn other users.

Contain through approved identity controls. Security staff can revoke sessions, reset or rotate credentials, confirm MFA enrollment, and check sign-in and audit records. If an endpoint may also be compromised, follow the endpoint response procedure and isolate it only as directed by policy. Avoid asking the user to revisit the page or forward the link through an unapproved channel. A help desk password reset alone may not invalidate active sessions or remove a malicious mailbox rule, so the identity owner should verify the account state after containment.

Explain the security goals in the ticket. Confidentiality may be at risk because someone could read account data. Integrity may be at risk if the account could change records or forwarding settings. Availability may be affected if the account is locked or service access is disrupted during response. Record what was actually checked, including session revocation and relevant account activity, and what remains unknown. This evidence-based handoff avoids both underreacting to a credential disclosure and overstating an unconfirmed breach.

:::predict A staff member entered a password into a suspicious invoice page and then approved an unexpected MFA prompt. What should the help desk do first under the incident process?
Escalate promptly, preserve the message and available evidence, and use the approved identity-response path to revoke or reset the exposed credentials and review active sessions. Do not delete the message or wipe the device before security staff preserve what they need. The event may affect confidentiality and integrity, while prompt containment helps protect availability and other accounts.
:::

```oca-lab
{
  "id": "ccst-net-credential-disclosure-response",
  "type": "branch",
  "title": "Contain a suspected credential disclosure and classify the evidence",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A staff member entered a password into a suspicious invoice page and approved an unexpected MFA prompt. What should the help desk do first?",
      "choices": [
        {
          "label": "Preserve the message and event times, escalate, and use the approved process to revoke or reset credentials and review sessions.",
          "verdict": "best",
          "outcome": "The incident owner can contain the possible account exposure while retaining evidence for investigation.",
          "explain": "The entered password and MFA approval justify prompt identity review, but do not prove which data was accessed. Preserve evidence and verify session and account state after containment.",
          "next": "second"
        },
        {
          "label": "Ask the user to delete the message and reboot, then wait for another report.",
          "verdict": "avoid",
          "outcome": "Useful message evidence may be lost while the exposed credential and any active session remain unaddressed.",
          "explain": "Do not destroy evidence or assume rebooting contains an identity incident. Preserve the message and escalate through the approved identity-response path."
        }
      ]
    },
    "second": {
      "prompt": "The sign-in record shows a successful identity check, but no evidence yet shows that the user opened the finance share. What should the responder conclude?",
      "choices": [
        {
          "label": "The successful login proves the finance data was copied, so report confirmed data theft.",
          "verdict": "avoid",
          "outcome": "The report overstates what the available sign-in evidence establishes.",
          "explain": "A successful identity event is not a record of file access or exfiltration. Review authorization and audit evidence, and label remaining facts as unknown."
        },
        {
          "label": "Authentication succeeded; check authorization and audit records before claiming data access.",
          "verdict": "best",
          "outcome": "The incident record separates proof of identity from permission to read the share and from evidence of actual use.",
          "explain": "Authentication answers who signed in. Authorization determines what the identity may access, and accounting records what happened. A successful sign-in alone does not prove a file was read."
        }
      ]
    }
  }
}
```

### Record the difference between confirmed and suspected impact

A good handoff separates an observed event from its possible consequences. The user reports entering a password and approving an unexpected prompt. The responder can confirm the account, message, prompt time, and sign-in events, but should not state that records were copied without evidence from the relevant audit source. Mark what has been preserved, which response actions are complete, who owns the investigation, and when the next review will occur. That precision supports the security team's decisions and avoids unnecessary alarm to other staff.

MFA is a second factor, not a guarantee that every prompt is legitimate. A user who approves an unexpected request should report it immediately even if the sign-in appears familiar. The identity team should review recent sessions and account changes, including forwarding or recovery settings where those records are available. If a credential reset is needed, use the approved identity process and confirm the old session no longer has access. Avoid collecting a user's password or asking them to send a one-time code to the help desk. Support staff should never become a new path for credential exposure.

After containment, translate the evidence into the CIA and AAA terms used in the ticket. An account login is authentication. Access to a particular file is authorization. A record showing that the file was opened is accounting evidence. Confidentiality is at risk when an unauthorized person may read information; integrity is at risk if they may alter it. Availability describes whether legitimate users can still use the service. Keeping those distinctions clear makes the incident report useful to both responders and auditors.

:::warning Common pitfalls
- Calling every login problem an authentication failure when authorisation denied access.
- Treating password complexity rituals as a substitute for MFA and leak screening.
- Deleting a suspicious message before headers and evidence are preserved.
- Blaming servers for certificate warnings caused by skewed client clocks.
- Reporting phishing by forwarding the lure without the reporting path.
:::

:::exam-lens Exam focus
- CIA names protection goals. AAA names access machinery.
- MFA adds a second proof class beyond passwords.
- Identity stores centralise accounts, groups, and recovery.
- Certificates bind keys to names through authorities.
- Phishing, malware, spam, and denial of service threaten different goals.
:::

## Summary

- Name the goal before praising a control.
- Authentication, authorisation, and accounting fail separately.
- Recovery flows deserve the same rigour as logins.
- Threat reports preserve evidence by design.
- Escalate compromise with timeline and artefacts intact.
