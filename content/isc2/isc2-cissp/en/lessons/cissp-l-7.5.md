---
id: cissp-l-7.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.5]
lang: en
title: "Apply resource protection"
summary: "Protecting media and other resources through their whole life: inventory, labeling, handling, transport, storage, and sanitization by clear, purge or destroy, including cryptographic erase."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-25
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/glossary/term/cryptographic_erase
    title: "Cryptographic erase (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["cryptographic erase"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital replaces 1,200 desktop PCs and 80 storage arrays. The recycling vendor offers free collection. A journalist later buys three used drives online and finds patient records on one of them, traced to a PC that was "wiped" by deleting files and reinstalling the operating system. The hospital also discovers that backup tapes are shipped to an offsite store by an ordinary courier in a box with no lock. The data protection officer orders a review of how media is handled from purchase to disposal. Resource protection is about exactly that: knowing where data-bearing media is, protecting it while it is in use and in transit, and making the data unrecoverable when the media leaves.

## What you need to know

### What counts as media

Media is anything that stores data: hard disk drives, solid state drives, USB drives, memory cards, backup tapes, optical discs, phones and tablets, printers and copiers with internal storage, network devices with configuration storage, and paper. Cloud storage is media too, though you cannot touch it.

### Media management

- **Inventory**: know which media exists, where it is and who is responsible, especially for removable and backup media.
- **Labeling**: mark media with its classification so handlers know the rules, without revealing sensitive content on the label.
- **Handling**: rules for who may use, copy or take media, matched to classification.
- **Storage**: locked, environmentally suitable storage; backup tapes need temperature and humidity control; offsite copies need equal protection.
- **Transport**: tracked, sealed containers, approved couriers, encryption of the data so a lost box is not a breach.
- **Removable media control**: block or restrict USB storage on endpoints, allow only encrypted approved devices where needed.

### Media protection techniques

Encryption is the most useful protection for media in use, in storage and in transit: full-disk encryption on laptops and servers, encrypted backups, and encrypted removable devices. Physical controls such as locked cabinets, tamper-evident seals and access logs add protection, and integrity checks such as hashes confirm backups have not changed.

### Sanitization: clear, purge, destroy

NIST SP 800-88 Rev. 1 defines three categories of sanitization:

| Method | What it does | Protects against | Typical use |
|---|---|---|---|
| **Clear** | Logical techniques, such as overwriting user-addressable storage with standard commands | Simple, non-invasive recovery with standard tools | Media reused inside the organization at the same classification |
| **Purge** | Physical or logical techniques that make recovery infeasible even with laboratory techniques, such as device sanitize commands, degaussing magnetic media, or cryptographic erase | State-of-the-art laboratory recovery | Media leaving organizational control or reused at a lower level |
| **Destroy** | Physical destruction: shredding, disintegrating, pulverizing, incinerating | Any recovery; media cannot be reused | Highly sensitive data, failed drives, media that cannot be purged |

Choice depends on the data's sensitivity, whether the media will be reused, and where it is going. Deleting files or formatting a drive is **not** sanitization; it leaves data recoverable.

### Media-specific points

- **Degaussing** erases magnetic media such as hard disks and tapes with a strong magnetic field. It usually leaves hard disks unusable. It does **not** work on SSDs or flash media.
- **SSDs and flash** use wear leveling and spare areas that overwriting cannot reach reliably. Use the vendor's sanitize commands or cryptographic erase, or destroy the device.
- **Cryptographic erase** deletes or replaces the encryption key of a self-encrypting drive or encrypted volume, leaving the data as unreadable ciphertext. It is fast and effective, but only if all data was encrypted with that key from the start and the key is truly removed.
- **Cloud**: you cannot physically sanitize provider disks. Rely on encryption with keys you control and destroy the keys, plus the provider's documented sanitization practices.

### Verification and records

Sanitization should be **verified**, for example by sampling sanitized media, and **documented** with a certificate or record listing the media, method, date, person and verification result. When a vendor sanitizes or destroys media, the contract should require this evidence, and high-risk data may justify witnessing destruction.

### Data remanence

**Data remanence** is the residual data left on media after attempts to erase it. All of the above exists to defeat it.

### Resources beyond media

Resource protection also covers other assets that hold or process data: hardware in use, licenses, and the systems that store backups. Backup repositories deserve special care, because attackers target them first in ransomware attacks. Keep at least one copy offline or immutable, restrict who can delete backups, and protect backup administrator accounts with phishing-resistant MFA.

## How it works in practice

### The hospital's new media policy

```text
Desktops being reused internally: Clear (overwrite) + verify sample of 5%
Desktops leaving the hospital: drives purged (sanitize command or crypto erase
  on self-encrypting drives); failed drives destroyed by shredding
Storage arrays: crypto erase of encrypted volumes, then drives shredded by a
  certified vendor; certificate of destruction per serial number; witness for
  arrays that held patient records
Backup tapes: encrypted; shipped in locked, tracked cases by a bonded courier;
  inventory reconciled monthly; degaussed and destroyed at end of life
USB storage: blocked by default; encrypted approved devices only for named staff
Copiers and printers: internal drives purged before lease return (in contract)
```

### Choosing a method, quick logic

```text
Will the media leave our control?          no  -> Clear may be enough (same classification)
                                           yes -> Purge or Destroy
Is it magnetic?                            yes -> degauss is a purge option
Is it SSD or flash?                        yes -> sanitize command, crypto erase, or destroy
Is the data highly sensitive or the device failed?  yes -> Destroy
```

## Common pitfalls

- **Treating delete or format as sanitization.** Data stays recoverable.
- **Degaussing SSDs.** It does not affect flash storage.
- **Overwriting SSDs and calling them clean.** Spare areas keep data; use purge methods.
- **Crypto erase on data that was not fully encrypted.** Unencrypted remnants remain.
- **No certificate from disposal vendors.** You cannot prove what happened to the media.
- **Forgetting copiers, phones and network devices.** They store data too.

## Exam focus

- Describe media management: inventory, labeling, handling, storage and transport.
- Distinguish clear, purge and destroy and choose one for a scenario.
- Know which methods work on magnetic media and which on SSDs and flash.
- Explain cryptographic erase, data remanence and the need for verification records.

## Summary

- Media includes disks, flash, tapes, paper and devices with internal storage.
- Inventory, label, handle, store and transport media according to classification.
- Encryption protects media throughout its life.
- NIST SP 800-88 defines clear, purge and destroy; deleting or formatting is not enough.
- Degaussing works on magnetic media only; SSDs need sanitize commands, crypto erase or destruction.
- Verify and document every sanitization.
