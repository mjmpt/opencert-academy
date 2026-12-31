---
id: cisa-l-5A6
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A6]
title: "Audit information encryption controls"
summary: "A company encrypts customer files in storage, but the same administrative team can change the data and access the keys, and no one has tested key recovery."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Data Encryption"]
  - url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
    title: "Recommendation for Key Management: Part 1 General"
    checked: 2026-12-31
    expect: ["cryptographic key-management guidance", "cryptographic keying material"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A company encrypts customer files in storage. The same administrative team can change the data and access the keys, and no one has tested key recovery. Management points to the encryption setting as proof that the information is protected throughout its lifecycle.
:::

## Understand what encryption protects

Encryption transforms information so that it is not intelligible without appropriate cryptographic keys or mechanisms. It can help protect confidentiality in storage and transmission, but its value depends on correct implementation, key protection, endpoint security, access controls, and operational procedures. Encryption does not by itself ensure data integrity, prevent authorized misuse, or prove that a recipient should receive the information.

Identify the information, threat, location, and lifecycle stage. Data may be in transit between systems, stored on servers or devices, or held in backups and archives. Determine what the organization expects encryption to protect against. Full-disk encryption can help when a device is lost, but may not protect data from an authorized user or malicious process after a user signs in.

The scenario's claim that files are encrypted in storage leaves important questions. Are copies and exports covered? Who can decrypt them? Can an administrator read the data? How are files protected during transfer and while being processed? The auditor should define boundaries and test a sample rather than accept a product label.

## Review cryptographic design and use

Review approved algorithms, protocols, configurations, and criteria for selecting them. The organization should use current, appropriate cryptographic mechanisms based on risk and applicable requirements. Avoid inventing technical standards or assuming a vendor default is suitable. Compare actual configuration with approved architecture and authoritative guidance.

Check where encryption is applied and where plaintext exists. Applications may encrypt fields, storage layers may encrypt volumes, and transport mechanisms may protect network connections. Each approach has different exposure and operational tradeoffs. Determine whether data can be read in temporary files, logs, caches, exports, memory, or downstream systems.

Assess integrity needs separately. Encryption may be combined with mechanisms that detect alteration, but the auditor should verify what the selected method actually provides and how the application validates it. A file that is confidential but silently modified may still create a serious business risk.

## Govern key ownership and lifecycle

Key management covers creation, distribution, storage, access, use, backup, rotation or replacement, revocation, recovery, and destruction. Identify key custodians, system owners, administrators, and approval authorities. Ensure that responsibilities are assigned and that sensitive actions leave evidence.

Key access should be limited and monitored. Review whether keys are held separately from encrypted data where appropriate, whether administrative roles are separated, and whether a single person can both alter data and decrypt it without oversight. Evaluate separation in context: some systems require automated access, so service identity restrictions and monitoring may provide safeguards.

Assess key recovery and loss scenarios. If keys are unavailable, encrypted information may be unrecoverable. If recovery copies are broadly accessible, they can undermine protection. Review backup location, access, encryption, testing, and recovery authority. Confirm that procedures work during loss of the normal identity or management service.

Key rotation should have a defined rationale and process. Consider how old data, backups, replicas, and dependent services are handled when keys change. A rotation event can fail if applications still depend on old material or if archived data has no corresponding recovery path. Review evidence of completed changes and exceptions.

## Test implementation and operational evidence

Select systems and trace information from source through storage, transfer, backup, and authorized access. Inspect configuration, key policy, access records, change approvals, and monitoring. Where technically appropriate, verify that encryption is active and that unauthorized access is restricted. Use authorized testing procedures that do not expose or alter production data.

Compare the population of systems requiring encryption with actual configurations and inventories. Look for unencrypted exceptions, legacy applications, endpoints, exports, removable media, and supplier-held copies. Exceptions should document data, reason, duration, compensating safeguards, and risk acceptance.

Examine alerts and incidents involving failed encryption, key access, certificate expiration, decryption failures, or unusual administrative activity. Determine how teams investigate and restore service. An encryption control can create availability risk if expired certificates or inaccessible keys interrupt a business process. Monitoring and ownership should address both confidentiality and operational continuity.

| Audit question | Evidence | Risk if unanswered |
| --- | --- | --- |
| What data is covered? | Classification and system inventory | Important copies remain outside scope |
| Who can decrypt? | Key access policy and logs | Privileged access is unaccountable |
| Can data be recovered? | Tested key and backup recovery | Loss of key makes records unusable |
| Are exceptions governed? | Approval, rationale, review date | Temporary gaps become permanent |
| Does configuration match policy? | System settings and change records | Encryption claim is not implemented |

## Analyze the company example

The auditor should map the administrative team's capabilities. Determine whether it can change encrypted data, access decryption keys, or disable logging. Examine approvals and monitoring around those actions. The combination may be justified for operations, but the risk should be understood and reduced through independent review, restricted roles, or other controls suited to the system.

A key recovery exercise should include application owners and business validation. Confirm that the organization can restore access to selected records while preserving accountability. Document whether test conditions represent production and whether any key or data copies were excluded. Do not treat an untested recovery procedure as proven capability.

A conclusion should state which data and systems were sampled, what encryption protects, and where the controls depend on key governance. Recommendations may address coverage, key separation, access review, monitoring, recovery tests, or exception management. Follow-up should verify the technical configuration and the operating process.

## Evaluate operational recovery tradeoffs

Key recovery exercises should demonstrate both confidentiality safeguards and service continuity. Have the responsible owner select a representative encrypted data set, retrieve the appropriate key through the approved path, restore the information in a controlled environment, and verify that access is restricted to authorized roles. Document who approved the exercise and whether the recovered content matched expected records.

Review how staff respond when a key is suspected compromised. The process may require restricting use, issuing replacement material, re-encrypting data, updating dependent systems, and maintaining access to historical records. Confirm that responsibilities and sequence are clear. A rotation plan that does not account for archives can make older business records inaccessible.

:::exam-lens Follow key control as well as ciphertext
Evaluate coverage, configuration, key lifecycle, privileged access, recovery, monitoring, and exceptions. Encryption supports protection only when keys and operational dependencies are governed.
:::
