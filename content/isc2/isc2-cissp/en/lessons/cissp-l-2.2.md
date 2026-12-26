---
id: cissp-l-2.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-2.2]
lang: en
title: "Establish information and asset handling requirements"
summary: "Marking, labeling, storage, transfer and destruction rules that follow from classification."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/security_label
    title: "Security label (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["label"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-23
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/glossary/term/media_sanitization
    title: "Media sanitization (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["sanitization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A law firm sends a courier with an encrypted laptop to a client site. The courier leaves it on a train. In a different incident, a paralegal prints settlement documents and leaves them on a shared printer overnight, and a facilities contractor throws a box of old case files into general waste. All three events involve information that was labeled correctly but handled wrongly. The firm's classification scheme exists, yet nobody wrote down what each label means for storage, transport, sharing, printing and disposal. The security manager is asked to define those handling requirements and make them easy to follow.
:::

## What you need to know

### From label to rules

Classification says how sensitive information is. Handling requirements say what people and systems must do at each stage because of that label. A good set answers: who may access, where it may be stored, how it must be protected in transit and at rest, who may copy or print it, how it is shared, how long it is kept and how it is destroyed.

### Stages of handling

| Stage | Questions the rule answers |
|---|---|
| Creation and marking | Must it be labeled? Who sets the label? |
| Storage | Approved locations, encryption required, physical locking, backups |
| Access | Who qualifies, approval path, logging |
| Use | Screen privacy, no use on personal devices, no discussion in public places |
| Transmission | Approved channels, encryption, secure file transfer, addressing checks |
| Copying and printing | Allowed or prohibited, secure print release, watermarks |
| Transport of media | Tamper-evident packaging, tracked couriers, two-person handover |
| Sharing with third parties | Contract, NDA, data processing terms, minimum necessary |
| Archival and retention | Retention period, storage conditions |
| Disposal | Sanitization method, verification, certificate of destruction |

### Example handling matrix

| Control | Public | Internal | Confidential | Restricted |
|---|---|---|---|---|
| Label required | No | Optional | Yes | Yes, plus banner |
| Storage encryption | No | Recommended | Required | Required with managed keys |
| Email outside the company | Allowed | Allowed to business contacts | Only encrypted, to named recipients | Prohibited except via approved portal |
| Printing | Free | Free | Secure release | Prohibited or logged |
| Removable media | Allowed | Company-approved only | Encrypted only | Prohibited |
| Disposal | Normal | Shred | Cross-cut shred, wipe | Witnessed destruction, certificate |

Matrices like this turn policy into something staff can follow at a glance.

### Media protection and sanitization

Media are anything that can hold data: disks, tapes, USB drives, phones, printers with storage, paper, and cloud volumes. NIST SP 800-88 describes sanitization levels:

| Method | What it does | When it fits |
|---|---|---|
| Clear | Overwrites user-addressable storage with standard commands, protects against simple recovery | Media that will be reused inside the organization at similar sensitivity |
| Purge | Makes recovery infeasible even with laboratory techniques, for example cryptographic erase, block erase or degaussing for magnetic media | Media leaving organizational control or reused at lower sensitivity |
| Destroy | Physical destruction such as shredding, disintegration or incineration | Highest sensitivity, failed or unsupported media |

The choice depends on the data's sensitivity, media type and whether the media will leave your control. SSDs and flash behave differently from magnetic disks, so naive overwrite may leave data in remapped blocks. Cryptographic erase, which destroys the encryption key for an encrypted device, is effective if encryption was in place and keys were managed properly. Always verify the result and keep a record.

### Data remanence

Remanence is residual data that remains after deletion. Deleting a file only removes a pointer. Formatting does not always erase. This is why disposal rules need approved sanitization methods and verification.

### Handling in the cloud and with third parties

Handling rules extend to cloud services and suppliers. Contracts state where data lives, who can access it, how it is returned and how it is deleted at exit. Customers keep accountability for classification and for choosing services that meet the label's requirements.

### Making rules usable

Rules should be short, tied to the label and supported by tools: default encryption, data loss prevention (DLP), secure print, approved sharing portals, and automatic expiry for external links. The easiest path should be the compliant path.

## How it works in practice

### Fixing the law firm's three incidents

| Incident | Missing requirement | New rule | Support |
|---|---|---|---|
| Laptop lost on a train | Rules for transport and encryption | Confidential or Restricted data only on encrypted, managed devices; no leaving devices unattended; report loss within one hour | Full disk encryption, remote wipe, travel briefing |
| Printouts left overnight | Secure printing | Secure release printing for Confidential and above | Badge-release printers, daily sweep |
| Paper in general waste | Disposal requirements | Locked bins and cross-cut shredding by vetted vendor, certificate on pickup | Contract terms, pickup log |

### Sanitization decision for retiring drives

```
Media:         Server SSD, held client case data (Restricted)
Leaving org?:  Yes, returned to leasing company
Encryption:    Full-device encryption with keys held in company KMS
Decision:      Purge by cryptographic erase (destroy key), then
               vendor-supported secure erase command
Verification:  Attempt read of sampled blocks; record result
Record:        Asset ID, date, method, operator, witness, certificate
```

If the drive were failed and could not run commands, the method would be destruction, with a certificate from the vendor.

### Assessing a handling process

Test with a sample: pick ten Confidential documents and trace their lifecycle. Where were they stored, who had access, how were they shared and what happened to old copies? Record gaps and fix process or tooling.

:::predict A retired SSD held client files and is leaving the firm's control. The asset record says encryption was enabled, but the key history is missing. Which sanitization decision is defensible?
Do not rely on cryptographic erase without evidence that encryption and key handling were effective. Hold the SSD for an approved method suitable to its media and sensitivity, use a qualified provider if needed, and retain verification and destruction records. A successful command alone is not proof when the prerequisite is unknown.
:::
```oca-lab
{
  "id": "cissp-2-2-media-exit",
  "type": "branch",
  "title": "Choose a defensible media exit process",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A client-data SSD is leaving the firm, but the asset record cannot confirm encryption or key control. Which action is supportable?",
      "choices": [
        {
          "label": "Select an approved sanitization method for the media and sensitivity, then verify and record it.",
          "verdict": "best",
          "outcome": "The exit decision does not depend on an unverified encryption assumption.",
          "explain": "Cryptographic erase requires confidence in encryption and key management.",
          "next": "second"
        },
        {
          "label": "Delete the files and return the SSD to the supplier.",
          "verdict": "avoid",
          "outcome": "Recoverable data may remain on the device.",
          "explain": "File deletion is not verified media sanitization."
        }
      ]
    },
    "second": {
      "prompt": "The selected sanitization service returns a completion certificate but no device serial number. What should the custodian do?",
      "choices": [
        {
          "label": "Reconcile the certificate to the asset and obtain evidence identifying the processed device.",
          "verdict": "best",
          "outcome": "The record can show which media was sanitized and when.",
          "explain": "Evidence must connect the approved method to the specific asset."
        },
        {
          "label": "Close the asset record because a certificate was issued.",
          "verdict": "avoid",
          "outcome": "The certificate cannot establish that this SSD was processed.",
          "explain": "A record without asset linkage does not verify the disposition."
        }
      ]
    }
  }
}
```
### Making the disposal record complete

The custodian links the work order to the SSD asset identifier, serial number, data classification, approved method, operator and date. The provider returns a certificate that identifies the same device and method. The custodian checks the result against the firm's verification requirement, records any exception, and closes the asset only after the evidence is complete. If the media cannot be processed or verified, it remains controlled until an approved alternative is arranged. This gives the firm a traceable disposition record rather than a disposal claim based only on a vendor invoice.

:::warning Common pitfalls
- **Labels without rules.** People need to know what to do differently.
- **Rules nobody can follow.** If the secure path is slow, staff take shortcuts.
- **Trusting delete or format.** Use approved sanitization and verify.
- **Forgetting copiers, printers and phones.** They store data too.
- **Using the same method for every medium.** SSDs, tapes and paper need different methods.
- **No evidence.** Keep certificates and logs of destruction.
:::

:::exam-lens Exam focus
- Select handling requirements appropriate to a classification level and a lifecycle stage.
- Choose between clear, purge and destroy based on sensitivity and whether media leaves your control.
- Recognize data remanence and why deletion is not sanitization.
- Know that cryptographic erase depends on proper encryption and key destruction.
- Pick controls that make secure handling the easy choice.
:::

## Summary

- Handling requirements turn classification labels into concrete rules.
- Rules cover storage, access, transfer, copy, transport, sharing and disposal.
- A matrix per label makes the rules visible and testable.
- NIST SP 800-88 defines clear, purge and destroy.
- Verify and record sanitization, especially for media that leaves your control.
- Support the rules with tools so the safe route is also the easy route.
