---
id: cbr-l-2.7
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.7]
lang: en
title: "Social engineering attacks, including those made with generative AI"
summary: "The main social engineering attacks (phishing, spear phishing, whaling, vishing, smishing, pretexting, baiting, tailgating, business email compromise), how generative AI changes them (fluent lures, voice and video deepfakes, scale), and how a SOC detects and responds."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/techniques/T1566/
    title: "Phishing, technique T1566 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["phishing"]
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["social engineering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance clerk at a construction company receives an email from the CFO asking her to pay an urgent supplier invoice to a new bank account. Ten minutes later, her phone rings: the voice sounds exactly like the CFO, apologizes for the rush and confirms the request. She starts the payment. Her manager stops it at the approval step because the supplier's bank details changed without the normal verification letter. The SOC is asked to investigate: was this really the CFO, and how did the attacker know about the supplier and the CFO's voice?
:::

## What you need to know

### What social engineering is

**Social engineering** is manipulating people into revealing information, granting access or taking actions that help an attacker. It exploits human tendencies: trust in authority, urgency, fear, curiosity, helpfulness, and the wish to avoid conflict. It bypasses many technical controls, because the victim acts with their own legitimate access.

### Common attacks

| Attack | Channel | Description |
|---|---|---|
| Phishing | Email (mass) | Generic lures with malicious links or attachments to steal credentials or deliver malware |
| Spear phishing | Email (targeted) | Tailored to a person or team using researched details |
| Whaling | Email (executives) | Spear phishing aimed at senior leaders |
| Business email compromise (BEC) | Email | Impersonating or taking over an executive or supplier account to redirect payments |
| Vishing | Voice calls | Phone calls pretending to be IT, a bank or a manager |
| Smishing | SMS and messaging apps | Text messages with links or callback numbers |
| Pretexting | Any | A made-up story (auditor, new IT contractor) that justifies the request |
| Baiting | Physical or online | Infected USB sticks or "free" downloads |
| Tailgating / piggybacking | Physical | Following an authorized person through a secured door |
| Watering hole | Web | Compromising a site the targets often visit |

MITRE ATT&CK lists phishing (spearphishing attachment, link, via service, and voice) as an initial access technique.

### Manual versus generative AI social engineering

Traditional attacks were limited by the attacker's language skills and time. Generative AI changes that:

- **Fluent, tailored text at scale**: AI writes convincing emails in any language and tone, without the spelling mistakes users were trained to spot, and can personalize thousands of messages from public data.
- **Voice cloning**: a few seconds of recorded speech (from a webinar or social media video) can be enough to imitate someone's voice on a call, as in the scenario.
- **Video deepfakes**: fake video of executives in meetings or messages.
- **Chat-based pretexting**: AI chatbots can hold long, believable conversations with victims.
- **Faster reconnaissance**: summarizing public information about an organization and its people.

The defenses shift from "spot the bad grammar" to **verifying requests through a separate, trusted channel** and enforcing process controls that do not depend on recognizing a voice or a writing style.

### Defenses

- **Process controls**: payment changes require verification by calling a known number from the supplier file, dual approval, and waiting periods.
- **Technical controls**: email authentication (SPF, DKIM, DMARC), external-sender banners, link and attachment sandboxing, MFA (phishing-resistant where possible), lookalike domain monitoring.
- **Awareness**: training that covers AI-generated lures and voice cloning, phishing simulations, an easy "report phishing" button.
- **Physical controls**: badge readers, anti-tailgating doors, visitor escorts.
- **Detection**: email security alerts, mailbox rule monitoring, sign-ins from unusual locations, new inbox forwarding rules.

### Reporting culture

The fastest detector of social engineering is often a suspicious employee. Make reporting easy (one button in the mail client, one phone number for calls) and thank people who report, even when the message turns out to be harmless. A report from the first recipient lets the SOC search for the same message in every mailbox and remove it before others click. Blame discourages reporting, and late reports cost far more than false alarms.

## How it works in practice

The SOC investigates the payment attempt.

```text
Investigation: attempted BEC with voice impersonation (INC-5172)

Email
  From display: "Dana Ruiz (CFO)" <dana.ruiz@constructco-group[.]com>
  Real domain: constructco.com   Lookalike: constructco-group.com (registered 6 days ago)
  SPF/DKIM: pass for the lookalike domain (attacker controls it); DMARC for real domain not applicable
  Reply-To: payments.dana@freemail[.]example
  Content: references real supplier "Northline Steel" and real invoice number format

Phone call
  Caller ID: spoofed CFO mobile number
  CFO was on a flight at the time (travel system) -> call was not from the CFO
  CFO's voice publicly available: 40-minute conference keynote video

How did they know the supplier?
  Search mail logs: Northline Steel invoices sent to a shared AP mailbox
  Sign-in logs for AP mailbox: successful sign-in from new country 3 weeks ago (legacy protocol, no MFA)
  Mailbox rule created: forward messages containing "invoice" to external address
```

### Conclusions

The email came from a lookalike domain, not the CFO's account. The voice on the call was almost certainly AI-cloned from the public keynote; the CFO was in the air. The attacker learned the supplier details by compromising the shared accounts payable mailbox three weeks earlier and forwarding invoice emails. The manual approval step, which required the supplier's verification letter, stopped the payment.

### Actions

Remove the forwarding rule, reset the mailbox credentials, disable legacy authentication, enforce MFA on all mailboxes, block the lookalike domain, alert staff about voice impersonation, and add a rule: any bank detail change is verified by calling the supplier on the number in the vendor master file, never a number in the email.

:::warning Common pitfalls
- **Training users only to spot typos.** AI lures are fluent; teach verification instead.
- **Trusting a familiar voice or caller ID.** Both can be faked; call back on a known number.
- **Treating DKIM and SPF pass as legitimacy.** They pass for an attacker's own lookalike domain.
- **Ignoring the earlier compromise.** BEC often follows a quiet mailbox takeover; check rules and sign-ins.
- **Relying only on technology.** Process controls such as dual approval stop many attacks that pass the filters.
:::

:::predict MAIL-064 was delivered with a clean gateway verdict; the attachment was opened, macros were disabled, and no child process or outbound session appears in endpoint records. The sender domain conflicts with the supplier profile. What is the supported conclusion?
The message has a sender identity discrepancy and merits phishing handling, but the supplied telemetry does not show macro execution or a follow-on connection. Preserve and report the message through the approved workflow, confirm the supplier identity, and avoid describing the attachment as executed malware without evidence.
:::

:::exam-lens Exam focus
- Identify phishing, spear phishing, whaling, vishing, smishing, pretexting, baiting, tailgating and BEC from a scenario.
- Describe how generative AI changes social engineering (fluent lures, voice and video deepfakes, scale).
- Recommend defenses: verification through a separate channel, email authentication, MFA, awareness and process controls.
:::

### Evidence review and competing explanations

The service desk escalates case MAIL-064 after a user reports a suspicious attachment that was delivered despite a clean gateway verdict. The email gateway records sender, recipient, message identifier, attachment hash, and delivery action. Endpoint telemetry shows that the file was opened, but the application control record indicates that its macro content was disabled by policy. A clean gateway verdict means the configured inspection did not identify a known issue; it does not prove the file harmless. Conversely, opening the document does not prove malicious execution. The analyst checks the hash against the approved internal reputation source, reviews the endpoint child-process timeline, and asks the user whether the document was expected through the business workflow. The sender display name resembles a supplier, while the authenticated sending domain does not match the supplier record. This discrepancy makes impersonation a credible explanation, but it needs message-header evidence and supplier confirmation. The response is to preserve the original message and endpoint records, report the mismatch, and follow the organization's mail quarantine process. Avoid forwarding the attachment casually because that can spread it and break evidence handling. A useful case note distinguishes delivery, user interaction, execution, and network contact. Each is a separate event with a separate source.

## Summary

- Social engineering manipulates people to bypass technical controls.
- Attacks span email, voice, SMS, physical entry and web.
- Generative AI makes lures fluent and personalized and enables voice and video impersonation.
- Verification through a trusted second channel defeats many attacks, including deepfakes.
- Investigate for an earlier compromise that gave the attacker their inside knowledge.
