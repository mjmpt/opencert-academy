---
id: aplus-l-2-4.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.6]
lang: en
title: "Prohibited content, privacy, licensing and policy"
summary: "What a technician must do on finding prohibited content or a policy violation (first response, chain of custody, documentation), how licensing models and DRM work, and how privacy rules for PII, PHI and payment data affect daily support work."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3 Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://www.pcisecuritystandards.org/standards/
    title: "PCI Security Standards"
    checked: 2026-11-24
    expect: ["pci dss"]
  - url: https://www.microsoft.com/en-us/licensing/default
    title: "Microsoft Licensing"
    checked: 2026-11-24
    expect: ["licensing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

While moving a user's files to a new laptop, a technician notices a folder of images that appear to violate company policy and possibly the law. The same week, another technician finds a spreadsheet of customer card numbers on a shared desktop, and a manager asks the help desk to install a copy of a design application "from the CD we used at my old job". Each situation has rules about what to do, what not to do, and who to tell.

## What you need to know

### Incident response for prohibited content

When a technician finds prohibited content or activity (illegal material, policy violations, evidence of fraud):

1. **Identify** what you found, without opening more files or exploring further than needed.
2. **Report** through the proper channel: manager, security team, HR or legal, as the policy says. Do not discuss it with colleagues or the user.
3. **Preserve** the evidence: do not delete, copy, move or alter it. Leave the device as it is, or secure it if instructed.
4. **Chain of custody**: if the device is collected as evidence, document who handled it, when, and what was done, so it can be used in legal proceedings.
5. **Document** your actions with times and facts, not opinions.

Technicians do not investigate on their own. Altering evidence, even with good intentions, can make it unusable and may break the law.

### Licensing

| Model | Meaning |
|---|---|
| Per user | Each named user needs a license |
| Per device / per seat | Each device needs a license |
| Concurrent | A number of users at the same time |
| Subscription | Paid periodically; stops working when not renewed |
| Perpetual | Bought once for a version; updates may cost extra |
| Open source | Free to use under license terms (GPL, MIT, Apache) that may set conditions |
| Personal versus corporate use | Many "free" licenses are for personal use only; business use needs a commercial license |
| EULA | End-user license agreement: the legal terms of use |

**Digital rights management (DRM)** technically restricts copying or use of media and software. **Valid licenses** must be tracked: unlicensed use exposes the company to audits, fines and security risks from cracked software. Installing software from an old employer's media is not allowed: the license belongs to that employer.

### Regulated data

- **PII (personally identifiable information)**: names, addresses, ID numbers, email addresses and other data that identifies a person. Protected by data protection laws such as the EU GDPR.
- **PHI (protected health information)**: health records and related data; protected by health privacy laws in many countries.
- **PCI (payment card industry) data**: card numbers and related data; the PCI DSS standard sets security requirements for anyone who stores, processes or transmits them.
- **Government and export-controlled data**: classified or controlled information with handling rules.
- **Data retention requirements**: laws and policies that say how long to keep data and when to delete it.

Technicians handle this data indirectly when they fix devices and move files. Rules: access only what you need for the task, do not copy data to personal devices, report data found in the wrong place, and follow retention and disposal rules.

### Policies

Acceptable use policies (AUP), data handling policies, BYOD policies and privacy notices tell users and staff what is allowed. Technicians enforce technical controls and report violations; they do not make exceptions on their own.

### Software license audits

Vendors may audit how their software is used. Keep proof of purchase, license keys in a secure system, and an accurate software inventory, ideally collected by a discovery tool. Remove software from devices that no longer need it so licenses are freed for others.

## How it works in practice

```text
Prohibited images found during file transfer:
  - Stop the transfer; do not open more files; note the folder path and time
  - Call the IT manager / security lead as the policy states; do not tell the user
  - Leave the old laptop powered as instructed; hand it over with a chain of custody form:
    item, serial, from, to, date/time, signature, reason
  - Write factual notes in a restricted incident record (not the normal ticket queue)

Card numbers in a shared spreadsheet:
  - Report to the security team (possible PCI DSS violation)
  - Do not email the file or copy it; the data owner moves it to an approved system
    or deletes it as instructed; check backups and sync copies
  - Suggest a DLP rule that detects card numbers in documents

"Install from my old job's CD":
  - Decline politely; explain the license belongs to the other company
  - Raise a purchase request for a proper license or suggest an approved alternative
```

### Privacy during support sessions

During remote or on-site support, ask before viewing personal files or email, close windows that are not needed for the task, and do not take screenshots that show unrelated personal data. Remote support tools should show the user that a session is active and let them end it. Log sessions so there is a record of who accessed what.

When in doubt about what to do with sensitive data or content you come across, stop and ask your manager or the security team before acting. A short delay is always better than a well-meant action that destroys evidence, spreads regulated data further or breaks a license agreement. Record the question and the answer in the restricted record for later reference.

Keep policies, contacts and the reporting form easy to find for every technician.

## Common pitfalls

- **Investigating on your own** or showing colleagues what you found.
- **Deleting or moving evidence.**
- **Missing chain of custody records** for devices handed to investigators.
- **Installing software without a valid license**, or using personal licenses for business.
- **Emailing sensitive data** to "move it somewhere safe".

## Exam focus

- Apply the prohibited content response: identify, report through proper channels, preserve evidence, chain of custody, document.
- Explain licensing types, EULAs, DRM, open source, personal versus corporate use and license tracking.
- Identify regulated data: PII, PHI, PCI, government data, and retention requirements.
- Follow policies such as AUPs and privacy rules during support.

## Summary

- Found something prohibited: stop, report, preserve, document; do not investigate alone.
- Chain of custody keeps evidence usable.
- Every installed program needs a valid license for its use.
- PII, PHI and card data need special handling and reporting when misplaced.
- Access only the data your task needs.
