---
id: cc-l-1.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.1]
lang: en
title: "\"Cybersecurity concepts: the CIA triad, authentication, non-repudiation and privacy\""
summary: "The goals every security control serves (confidentiality, integrity, availability), how authentication and non-repudiation tie actions to people, and how privacy limits what personal data an organization should hold."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/confidentiality
    title: "Confidentiality (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["authorized restrictions"]
  - url: https://csrc.nist.gov/glossary/term/integrity
    title: "Integrity (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["improper information modification"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["timely and reliable access"]
  - url: https://csrc.nist.gov/glossary/term/non_repudiation
    title: "Non-repudiation (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["non-repudiation"]
  - url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
    title: "Multi-factor authentication (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["multi-factor authentication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A dental clinic calls its IT contractor three times in one week. On Monday a receptionist emailed a patient list to the wrong address. On Wednesday someone changed the price of a treatment in the billing system and nobody can say who. On Friday the booking system was down for four hours because its only server failed. The clinic owner asks the contractor a fair question: "Are these three separate problems, or one?" The contractor's answer is both. Each call is a different security goal that failed, and each needs a different kind of fix.

## What you need to know

### The CIA triad

Almost every security decision serves one or more of three goals, often called the **CIA triad**.

- **Confidentiality**: information is disclosed only to people, processes or devices that are authorized to see it. NIST describes it as preserving authorized restrictions on access and disclosure. The Monday email broke confidentiality. Typical controls: encryption, access control lists, data labels, need-to-know rules and staff training.
- **Integrity**: information and systems are protected against improper modification or destruction, and changes can be detected. The Wednesday price change broke integrity. Typical controls: permissions, change approval, audit logs, hashes and digital signatures, input validation.
- **Availability**: authorized users have timely and reliable access to information and systems when they need it. The Friday outage broke availability. Typical controls: redundancy, backups, capacity planning, patching, protection against denial of service.

Security work is a balance. Locking every file behind three approvals protects confidentiality but hurts availability. Leaving everything open is convenient but hurts confidentiality and integrity. The right balance depends on the value of the information and the organization's risk tolerance.

### Authentication, authorization and accounting

Three related ideas often appear together.

- **Identification** is a claim: "I am user jsilva."
- **Authentication** proves the claim. Factors fall into three types: something you **know** (password, PIN), something you **have** (phone app, hardware token, smart card) and something you **are** (fingerprint, face, voice).
- **Authorization** decides what an authenticated identity may do, such as read patient records but not change prices.
- **Accounting** (or auditing) records what the identity did, so actions can be reviewed later.

### Multi-factor authentication

**Multi-factor authentication (MFA)** uses at least **two different factor types**. A password plus a one-time code from a phone app is MFA. A password plus a security question is still a single factor type, because both are things you know. MFA blocks most attacks that rely on stolen or guessed passwords, which is why it is one of the most effective controls a small organization can turn on.

### Non-repudiation

**Non-repudiation** means a person cannot credibly deny having performed an action, such as sending a message or approving a payment. It needs two things: **strong authentication** that ties the action to one person, and a **record that cannot be altered** without detection, such as a digital signature or a protected audit log. Shared accounts destroy non-repudiation, because any of several people could have acted. If the billing system had used named accounts and kept per-user change logs, the Wednesday question would have an answer in minutes.

### Privacy

**Privacy** is the right of individuals to control how their personal information is collected, used, shared and kept. Security and privacy overlap but are not the same:

- Security protects data from unauthorized access, change or loss.
- Privacy decides **what personal data you should collect at all, for what purpose, and for how long**.

Laws such as the EU General Data Protection Regulation (GDPR) and many national and state laws set rules for personal data: collect only what is needed (data minimization), tell people what you do with it, keep it no longer than necessary, and protect it. A clinic that stores patients' full bank details "just in case" has a privacy problem even if the database is well secured.

### AI and the triad

The 2026 outline spreads AI topics across all domains. The same three goals apply to AI systems:

- A chatbot that reveals another customer's records when asked cleverly breaks **confidentiality**.
- A training data set that an attacker poisoned, so the model gives wrong answers, breaks **integrity**.
- A model endpoint flooded with expensive requests until it stops responding breaks **availability**.

## How it works in practice

The contractor writes a one-page plan for the clinic, grouping fixes by goal:

```text
Confidentiality (Monday email)
  - Email client warns when sending outside the clinic domain
  - Patient lists sent only through the practice system's secure messaging
  - 30-minute training on handling patient data
Integrity (Wednesday price change)
  - Named accounts for every staff member; shared "reception" login removed
  - Price changes require manager approval and are logged with user and time
Availability (Friday outage)
  - Second server or cloud-hosted booking system with failover
  - Nightly backups, tested monthly by restoring to a test machine
Authentication
  - MFA on email and the practice management system
Privacy
  - Review which patient fields are stored; stop collecting bank details not needed
```

### Mapping each control back to a goal

When the owner asks why MFA is on the list, the contractor ties it to the triad. MFA protects confidentiality, because a stolen password alone no longer opens email. It also supports integrity and non-repudiation, because each action is tied to one verified person. Every control on the plan has at least one goal next to it. A control that serves no goal is a cost with no benefit.

### Measuring whether it worked

After three months the contractor checks: no misdirected patient emails reported, every price change has an approver in the log, and the booking system survived a test where the main server was switched off. Each goal now has evidence, not just a policy.

## Common pitfalls

- **Thinking encryption protects integrity on its own.** Encryption mainly protects confidentiality. Hashes and signatures detect changes.
- **Calling two passwords MFA.** The factors must be of different types.
- **Confusing authentication with non-repudiation.** Non-repudiation also needs a trustworthy, tamper-evident record.
- **Treating privacy as just security.** Privacy also asks whether the data should be collected at all.
- **Ignoring availability** because it seems like an operations issue. An outage is a security failure too.

## Exam focus

- Classify an incident or control by confidentiality, integrity or availability.
- Distinguish identification, authentication, authorization and accounting.
- Recognize true MFA and why it uses different factor types.
- Explain what non-repudiation needs and why shared accounts break it.
- Explain privacy as control over personal data, including data minimization.

## Summary

- Confidentiality, integrity and availability are the three core security goals.
- Authentication proves identity with factors you know, have or are.
- MFA combines at least two different factor types.
- Non-repudiation needs strong authentication plus a tamper-evident record.
- Privacy governs what personal data is collected, why, and for how long.
