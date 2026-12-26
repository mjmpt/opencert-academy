---
id: sscp-l-5.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-5.1]
lang: en
title: "Why cryptography is required and what it must achieve"
summary: "Cryptography protects confidentiality, integrity, authenticity and non repudiation for data and sessions. Legal, contractual and risk duties often mandate encryption for sensitive information. Algorithm and key choices must resist current attack costs and retire weak primitives. Cryptographic failures usually come from key management and implementation, not broken maths. Requirements state purpose, data classes, lifetimes and approved algorithms before tools are chosen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/131/a/r2/final
    title: "NIST SP 800-131A Rev. 2, Transitioning Cryptographic Algorithms (NIST)"
    checked: 2026-12-10
    expect: ["Transitioning the Use of Cryptographic Algorithms and Key Lengths"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)"
    checked: 2026-12-10
    expect: ["Recommendation for Key Management"]
  - url: https://csrc.nist.gov/glossary/term/encryption
    title: "NIST glossary, encryption (NIST)"
    checked: 2026-12-10
    expect: ["encryption"]
  - url: https://csrc.nist.gov/glossary/term/integrity
    title: "NIST glossary, integrity (NIST)"
    checked: 2026-12-10
    expect: ["integrity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A health app vendor encrypts its database but sends session tokens over plain connections from older partner clinics, stores backup keys beside the backups, and lets developers choose home grown ciphers for each feature. A client security review asks why cryptography requirements exist beyond buying a library, and which failures matter most. This lesson explains the security services cryptography provides, the duties that mandate it, and the requirement questions that must be answered before implementation.
:::

## What you need to know

### Security services cryptography provides

Cryptography transforms data and messages so defined security services hold against defined adversaries. Confidentiality hides content from unauthorised readers through encryption. Integrity detects alteration through hashes and message authentication codes, and authenticated encryption combines both in modern designs. Authenticity proves origin or identity through signatures and authenticated channels. Non repudiation makes denial hard by binding an action to a private key holder, supporting disputes over approvals and transactions. Availability is rarely a direct cryptographic service, and encryption without backup can harm availability when keys are lost. Each service needs the matching primitive: encryption for secrecy, hashing for fingerprints of data, signatures for origin proof, and key exchange for establishing shared secrets over open networks. Exam stems announce the needed service with plain verbs: keep secret, prove unchanged, prove who sent it, or prove agreement. Match the verb to the primitive before discussing algorithms. Choosing encryption to prove origin, or hashing to hide content, fails that first test.

### Duties and risk reasons for requiring it

Requirements come from law, contract, regulation and risk analysis together. Personal data duties expect encryption and pseudonymisation as appropriate safeguards, payment rules mandate protected transmission and storage, and client contracts often specify algorithms, key lengths and audit evidence. Risk analysis adds cases where law is silent: trade secrets on shared networks, authentication traffic crossing untrusted links, backups leaving the building, and firmware whose authenticity decides device trust. Cryptography also enables controls beyond secrecy, such as signed updates that defeat supply chain tampering and sealed logs that support investigations. Requirements must be precise enough to test. Vague statements such as use encryption fail audits, while testable statements name data classes, environments, approved algorithms, minimum key sizes, certificate practices and key custody duties. Exam answers should trace each cryptographic requirement to a duty or a risk path, then demand evidence such as configuration exports and key management records. Untraceable cryptography consumes effort while mandated paths stay exposed.

### Strength, agility and retirement

Cryptographic strength is a moving target. Attackers gain compute, researchers publish breaks, and standards bodies retire algorithms and key lengths that no longer resist plausible adversaries. Requirement documents therefore specify approved algorithms from current standards, minimum security strengths, and a migration path when guidance changes. Algorithm agility means systems can swap primitives without redesign, a property modern protocols build through negotiation of cipher suites. Agility must be fenced by policy, since negotiation downgrade attacks force peers back to weak options when servers accept them. Deprecated designs such as home grown ciphers, unsalted fast hashes for passwords and obsolete transports fail reviews even if nobody has exploited this instance yet. Evidence includes configuration showing only approved suites, certificate lifetimes short enough to limit exposure, and an inventory of where each algorithm runs. Exam stems plant retired primitives like familiar shortcuts. Choose current standard algorithms, enforce minimums, plan migration, and treat agility without floors as a downgrade invitation.

### Where cryptography usually fails

Real failures rarely break sound mathematics. They exploit key management, random generation, implementation errors and protocol misuse. Keys stored beside encrypted data protect nothing. Weak random generators make predictable secrets. Custom protocols omit authentication, inviting man in the middle attacks. Passwords hashed with fast unsalted functions fall quickly after database theft. Certificates accepted without verification turn TLS into decoration. Requirements therefore cover the full life cycle: generate keys with approved randomness, store them in protected custody separate from data, rotate and retire on schedule, revoke compromised material, and destroy keys when retention ends. Backup and recovery of keys need dual control so availability survives staff loss without single person omnipotence. Audits test these behaviours through custody records and configuration evidence. Exam answers that name weak maths while ignoring custody, randomness and verification usually miss the planted failure. Sound algorithms in undisciplined custody are a locked door with the key taped beside it.

## How it works in practice

The vendor writes testable cryptography requirements for the health app. The extract below maps each service to approved mechanisms and custody duties.

```text
Cryptography requirements extract, health app
Data at rest, patient records:
  Service: confidentiality plus integrity
  Mechanism: approved authenticated encryption, keys in managed key store
  Custody: keys separate from backups, dual control for key export
Data in transit, clinic connections:
  Service: confidentiality, integrity and server authenticity
  Mechanism: TLS 1.2 or newer with approved cipher suites only, certificates verified
  Requirement: plain connections refused, downgrade suites disabled
Passwords and tokens:
  Passwords hashed with slow salted password function, breached lists screened
  Session tokens random with at least 128 bits, expire and rotate on sign in risk
Updates:
  Service: authenticity of code origin
  Mechanism: vendor signatures verified on device before install
```

Requirements now name the service first and the mechanism second, which is the order auditors test. Custody separation and verification duties appear beside algorithms because that is where failures happen. Downgrade suites are explicitly disabled, showing agility fenced by floors. Password handling uses a dedicated slow function rather than generic encryption or fast hashing. For the exam, translate every cryptography stem into which service is needed, which duty mandates it, which approved mechanism provides it, and how keys are generated, stored, rotated and revoked. Elegant mathematics with neglected custody fails.

### Comparison

| Needed service | Primitive family | Typical requirement |
| --- | --- | --- |
| Hide content | Encryption, symmetric for bulk data | Approved authenticated encryption for records at rest |
| Detect alteration | Hashes and message authentication codes | Integrity checks on files, backups and messages |
| Prove origin | Digital signatures and verified TLS | Signed updates and authenticated server channels |
| Agree a secret remotely | Key exchange protocols | TLS handshake derives fresh session keys |
| Deny later repudiation | Signatures with controlled private keys | Approvals bound to protected signing keys |

Name the service from the verb in the stem, then match the primitive. Custody, randomness and verification decide whether sound maths survives contact with operations.

:::predict The archive encrypts payroll files, but authorized readers cannot tell whether a file came from payroll or another department. What additional requirement should the design record?
Require verifiable origin and integrity for the released file. Encryption addresses disclosure, while the receiving team also needs a trusted association between the file and its publisher.
:::

:::warning Common pitfalls
- Using encryption to prove origin or hashing to hide content, mismatching service and primitive.
- Accepting home grown ciphers or retired algorithms because no exploit is known yet.
- Storing keys beside the data or backups they protect.
- Leaving downgrade suites enabled so agility becomes a forced weakening path.
- Writing vague encryption requirements that auditors cannot test against configurations.
:::

:::exam-lens Exam focus
- Match confidentiality, integrity, authenticity and non repudiation verbs to primitives.
- Trace cryptography duties to law, contract, regulation and specific risk paths.
- Specify approved algorithms, minimum strengths and migration retirement paths.
- Require disciplined key generation, custody, rotation, revocation and destruction.
- Fence algorithm negotiation with minimum suites to block downgrade attacks.
:::

## Summary

- Cryptography protects confidentiality, integrity, authenticity and non repudiation for data and sessions.
- Legal, contractual and risk duties often mandate encryption for sensitive information.
- Algorithm and key choices must resist current attack costs and retire weak primitives.
- Cryptographic failures usually come from key management and implementation, not broken maths.
- Requirements state purpose, data classes, lifetimes and approved algorithms before tools are chosen.
