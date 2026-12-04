---
id: cdl-l-5.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: en
title: "\"Cloud security fundamentals: threats, cloud versus on-premises security, the CIA triad and encryption\""
summary: "Common threats and their business impact, how security responsibilities change in the cloud, control, compliance, confidentiality, integrity and availability, key security terms, and encryption at rest, in transit and in use."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["at rest"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in transit"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in use"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional chain of pharmacies is moving its prescription system to Google Cloud. Last year a phishing email led to ransomware on a store PC, and the pharmacies were closed for two days. The board now asks the new CISO three questions before approving the move: "What threats are we really facing? Is the cloud safer or riskier than our server room? And how is customer data protected when it is stored, sent and used?"

## What you need to know

### Threats and their business impact

The exam guide lists threats a cloud leader should recognize. For each, think about the business effect, not only the technical one.

| Threat | What it is | Business impact |
|---|---|---|
| DDoS | Floods a service with traffic so real users cannot reach it | Lost sales, outage, reputation damage |
| Ransomware | Malware that encrypts data and demands payment | Downtime, ransom, data loss |
| Cryptomining | Attackers use your compute to mine cryptocurrency | Huge unexpected bills, slower systems |
| Malware and viruses | Malicious software that steals, damages or spies | Data theft, fraud, cleanup cost |
| Phishing | Fake messages trick people into giving credentials or running malware | Account takeover, entry point for ransomware |
| Misconfiguration | Settings that expose resources, such as a public storage bucket | Data breach, fines |
| Unsecured third-party systems | A supplier's weak system becomes your entry point | Breach through the supply chain |
| Physical damage | Fire, flood or theft affecting hardware | Outage, data loss |
| LLM attacks | Prompt injection, data leakage or misuse of AI models | Wrong or harmful AI output, exposed data |

Many breaches in the cloud come from misconfiguration and stolen credentials, not from breaking the provider's infrastructure.

### Cloud security versus on-premises security

On premises, the organization is responsible for everything: buildings, hardware, networks, operating systems, applications, data and people. In the cloud, responsibility is **shared**. The provider secures the underlying infrastructure (datacenters, hardware, the global network and the services it runs). The customer secures what it puts in the cloud and how it configures it: identities and access, data, application code and service settings.

The cloud also changes the tools. Controls are defined in software, can be applied consistently to every project, and are logged by default. The provider employs large security teams and patches infrastructure continuously. The flip side is that a single wrong setting can expose data to the internet, so configuration discipline matters more.

### Control, compliance and the CIA triad

The guide lists five ideas that define a cloud security model:

- **Control**: the organization decides who can access what, where data lives and how keys are managed.
- **Compliance**: meeting laws, regulations and standards, such as health privacy rules for prescriptions, and being able to prove it.
- **Confidentiality**: only authorized people and systems can read the data.
- **Integrity**: data is accurate and has not been changed without authorization. A prescription dose must not be altered.
- **Availability**: systems and data are usable when needed. A pharmacy cannot fill prescriptions during an outage.

Confidentiality, integrity and availability together are called the **CIA triad**.

### Key terms

- **Data loss prevention (DLP)**: discovering, classifying and protecting sensitive data so it does not leak. Google Cloud's Sensitive Data Protection does this.
- **Privileged access**: accounts with powerful rights, such as administrators. They need the strongest protection and the closest monitoring.
- **Least privilege**: give each person or service only the access needed for its task, and no more.
- **Zero-trust architecture**: never trust a request just because it comes from inside the network; verify identity, device and context for every request.
- **Security by default**: products ship with secure settings already on, such as encryption, so customers are protected without extra steps.
- **Security posture**: the overall security status of an organization, including its controls, configurations and known risks.
- **Cyber resilience**: the ability to keep operating and recover quickly during and after an attack.
- **Firewall**: a control that allows or blocks network traffic based on rules.
- **Encryption** turns readable data (plaintext) into unreadable ciphertext using a key. **Decryption** reverses it with the right key.

### Encryption in three states

- **At rest**: data stored on disk or in a database. Google Cloud encrypts customer data at rest by default, with no action needed. Customers can also manage their own keys, for example with Cloud Key Management Service.
- **In transit**: data moving across a network. Google encrypts and authenticates data in transit at one or more network layers when it leaves physical boundaries Google controls, and uses TLS for traffic to Google services.
- **In use**: data being processed in memory. **Confidential Computing** keeps data encrypted even while it is processed, using hardware-based protection, so not even the host can read it.

| State | Example | Protection on Google Cloud |
|---|---|---|
| At rest | Prescription records in Cloud SQL | Default encryption at rest; customer-managed keys optional |
| In transit | Store app sending a prescription | TLS and Google's encryption in transit |
| In use | Analytics job processing records | Confidential Computing |

## How it works in practice

The CISO answers the board with a one-page risk map.

```text
Risk                        Control                                   Owner
Phishing -> ransomware      2-step verification for all staff,        IT
                            email filtering, backups kept separately
Misconfigured bucket        org policy: block public access;          Cloud team
                            Security Command Center findings reviewed
Cryptomining on stolen keys least privilege, no long-lived keys,      Cloud team
                            budget alerts on sudden spend
DDoS on the patient portal  Cloud Armor at the edge                   Cloud team
Data leak of prescriptions  Sensitive Data Protection scans,          Data owner
                            encryption at rest (default)
Physical damage             multi-zone deployment, backups in         Cloud team
                            another region
Prompt injection (chatbot)  Model Armor screening prompts and output  AI team
```

### Is the cloud safer?

The CISO's answer is honest: the provider's infrastructure is better protected than the pharmacy's server room, and encryption is on by default. The pharmacy still owns identities, access and configuration. The move is safer if those customer duties are done well, and riskier if they are ignored.

### Applying the CIA triad

For prescriptions, integrity is critical: a changed dose can harm a patient. Audit logs record every change, and only pharmacists can write records. Availability is critical too: the system runs in multiple zones. Confidentiality is protected by encryption and least privilege.

## Common pitfalls

- **Assuming the provider secures everything.** Customers still own identities, access, data and configuration.
- **Ignoring misconfiguration.** It is one of the most common causes of cloud breaches.
- **Mixing up integrity and confidentiality.** Confidentiality is about who can read; integrity is about whether data was changed.
- **Forgetting data in use.** Encryption at rest and in transit does not protect data in memory; Confidential Computing does.
- **Treating zero trust as a product.** It is an approach: verify every request, every time.
- **Leaving AI out of the threat model.** Chatbots and agents add risks such as prompt injection.

## Exam focus

- Recognize common threats, including LLM attacks, and their business impact.
- Explain how security responsibility differs between cloud and on premises.
- Define control, compliance, confidentiality, integrity and availability.
- Define DLP, privileged access, least privilege, zero trust, security by default, posture, resilience, firewall and encryption.
- Explain encryption at rest, in transit and in use.

## Summary

- Threats range from DDoS and ransomware to misconfiguration and LLM attacks.
- In the cloud, the provider secures the infrastructure; the customer secures its data, access and settings.
- The CIA triad: confidentiality, integrity, availability; plus control and compliance.
- Least privilege and zero trust limit what an attacker can reach.
- Google Cloud encrypts data at rest by default and protects data in transit.
- Confidential Computing protects data while it is processed.
