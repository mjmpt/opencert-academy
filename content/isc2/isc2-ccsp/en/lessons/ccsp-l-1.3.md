---
id: ccsp-l-1.3
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-1.3]
lang: en
title: "Security concepts for the cloud: cryptography, identity, sanitization, network and virtualization security"
summary: "Core security concepts applied to cloud computing: cryptography and key management, identity and access control for users, privileged and service access, data sanitization including cryptographic erase, network security, virtualization and container security, common threats and security hygiene."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management"
    checked: 2026-11-24
    expect: ["key management"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "NIST SP 800-88 Rev. 1, Guidelines for Media Sanitization"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/125/final
    title: "NIST SP 800-125, Guide to Security for Full Virtualization Technologies"
    checked: 2026-11-24
    expect: ["virtualization"]
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "NIST SP 800-190, Application Container Security Guide"
    checked: 2026-11-24
    expect: ["container"]
  - url: https://csrc.nist.gov/glossary/term/cryptographic_erase
    title: "Cryptographic erase (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["cryptographic erase"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company's auditor asks four questions about its cloud platform: How are encryption keys protected and who can use them? How do you control administrator and service accounts? When you delete a customer's data on shared cloud storage you do not own, how do you prove it is gone? How do you secure the hypervisors and containers your workloads run on? The security lead knows the platform well but must answer in terms a CCSP auditor expects.
:::

## What you need to know

### Cryptography and key management

Encryption protects confidentiality and integrity at rest and in transit. In the cloud the key question is **who controls the keys**:

- **Provider-managed keys**: simplest, the provider handles everything.
- **Customer-managed keys** in the provider's key management service: the customer controls policies, rotation and revocation.
- **Customer-supplied or external keys**: keys held outside the provider (bring your own key, hold your own key, external key managers), for the highest separation.
- **Hardware security modules (HSMs)** protect keys in tamper-resistant hardware, often validated under FIPS 140.

NIST SP 800-57 describes key life-cycle management: generation, distribution, storage, use, rotation, archiving, revocation and destruction. Separation of duties applies: the people who administer keys should not be the people who administer the data.

### Identity and access control

Three kinds of access need control:

- **User access**: employees and customers, with strong authentication (MFA), federation and least privilege.
- **Privileged access**: administrators of the cloud tenancy and of systems, with just-in-time elevation, approval, session recording and separate admin accounts.
- **Service access**: applications and automation calling APIs, with workload identities, short-lived credentials and no long-lived keys in code.

### Data and media sanitization

Customers cannot physically destroy a provider's disks. NIST SP 800-88 describes sanitization methods: **clear** (overwrite), **purge** (stronger techniques, including **cryptographic erase**), and **destroy**. In the cloud, **cryptographic erase** is the practical method: data is encrypted, and destroying the keys renders it unrecoverable. Contracts should also describe how the provider sanitizes and destroys media at end of life.

### Network security

Cloud networks rely on software controls: **network security groups** and firewall rules per workload, **traffic inspection** (next-generation firewalls, IDS and IPS, often as virtual appliances or provider services), **segmentation** between tiers and tenants, private connectivity, and **geofencing** to restrict access or data by location.

### Virtualization security

- **Hypervisor security**: the hypervisor isolates tenants; its compromise affects every guest. Providers secure it; customers rely on assurance and on not running their own unpatched hypervisors.
- **Container security**: images from trusted sources, scanning, minimal base images, non-root execution, runtime isolation and orchestrator hardening (NIST SP 800-190).
- **Ephemeral computing and serverless**: short-lived resources reduce persistence for attackers but make forensics and logging harder; logs must leave the instance immediately.
- **Isolation**: between tenants, workloads and environments.

### Common threats and hygiene

Common cloud threats include misconfiguration, compromised credentials, insecure APIs, insider threats (customer or provider), account hijacking and data exfiltration. **Security hygiene** counters many of them: patching, secure **baselines**, **hardening**, and **immutable architecture**, where servers are replaced from a known-good image instead of being changed in place.

### Managing secrets and certificates

Keys are not the only secrets. Passwords, API tokens, connection strings and TLS certificates need the same discipline: store them in a secrets manager, never in code or images; give each workload access only to its own secrets; rotate them on a schedule and after any suspected exposure; and monitor certificate expiry so services do not fail or teach users to ignore warnings. Automated certificate issuance and renewal, combined with short certificate lifetimes, reduces both outages and the impact of a stolen certificate.

### Threats that are specific to the cloud

Some threats exist mainly because of cloud characteristics: abuse of the management plane (an attacker with console or API access can change everything), resource hijacking for cryptocurrency mining, data exposure through public storage links, and side-channel risks on shared hardware. Controls follow from them: protect the management plane with MFA and least privilege, alert on unusual resource creation and spending, block public sharing by policy, and rely on provider isolation assurance for shared hardware.

## How it works in practice

The security lead's answers:

1. **Keys**: customer-managed keys in the provider's KMS, HSM-backed for production data; key administrators are a separate security group; rotation yearly; key usage logged and reviewed.
2. **Access**: SSO with MFA for all users; administrators use separate accounts with just-in-time elevation approved by a second person; services use workload identities, and a policy blocks creation of long-lived access keys.
3. **Sanitization**: each customer's data is encrypted with a customer-specific key. Offboarding a customer means deleting their data and then destroying their key, which is cryptographic erase; the provider's media sanitization practices are covered in its audit report.
4. **Virtualization and containers**: the company uses the provider's managed Kubernetes; nodes come from a hardened image, containers run as non-root from scanned images, and nodes are replaced weekly (immutable infrastructure).

A key destruction record for offboarding:

```
Customer: ACME-0172
Data deletion: completed 2026-11-20 (storage buckets, database schema, backups expire 2026-12-20)
Key: projects/sec-keys/locations/eu/keyRings/tenants/cryptoKeys/acme-0172
Action: all key versions scheduled for destruction 2026-12-21 (after backup expiry)
Approved by: security-key-admins (two approvers)
```

### Why the order matters

Destroying a key before backups expire would make backups unreadable, which may be intended; destroying it too early before a legal hold is lifted would be a compliance failure. Sanitization through key destruction must therefore be coordinated with retention schedules and legal holds.

:::predict A customer’s backup retention ends after a legal hold is cleared; what must happen before the tenant key is destroyed?

Confirm that the hold is formally released and that the approved retention schedule has expired for every copy, including snapshots and backups. Then verify the deletion scope, obtain the required dual approval, and record the key destruction action and its evidence. Destroying the key earlier may make required records unavailable. Destroying it while an undeleted copy remains may leave an unclear sanitization claim. Key destruction is an effective cryptographic erase only when encryption covered the relevant data and no usable key copy remains. The provider’s media process and the customer’s logical deletion are separate evidence items, so the offboarding record should identify both.
:::

:::warning Common pitfalls
- **Same people control keys and data.** Separation of duties is lost. Split key administration from data administration.
- **Long-lived service credentials in code.** They leak and are rarely rotated. Use workload identities.
- **Expecting physical destruction of provider disks.** Use cryptographic erase and rely on provider assurance for media.
- **Logs kept only on ephemeral instances.** They disappear with the instance. Ship logs off immediately.
- **Mutable servers patched by hand.** Configuration drift grows. Prefer immutable rebuilds.
- **Treating the hypervisor as the customer's job in managed services.** It is the provider's; verify through assurance.
:::

:::exam-lens Exam focus
- Explain key management options, HSMs and key life cycle in cloud contexts.
- Distinguish user, privileged and service access and their controls.
- Apply sanitization methods, especially cryptographic erase, in the cloud.
- Describe network, virtualization, container, ephemeral and serverless security concepts.
- Identify common cloud threats and hygiene practices such as baselining and immutable architecture.
:::

## Summary

- Key control decides much of cloud data protection; separate key and data administrators.
- Manage user, privileged and service access with different controls.
- Cryptographic erase is the practical sanitization method in shared infrastructure.
- Software-defined networks need segmentation, inspection and geofencing.
- Hardening, patching and immutable infrastructure reduce common threats.
