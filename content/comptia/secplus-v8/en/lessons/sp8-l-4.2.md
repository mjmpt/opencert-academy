---
id: sp8-l-4.2
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.2]
lang: en
title: "\"Asset management: from planning and procurement to tracking and secure disposal\""
summary: "Why you cannot protect what you do not know you have, and the security steps at each stage of an asset's life."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A city government's IT team responded to a vulnerability alert for a remote management agent. The scanner found 230 vulnerable devices. The asset register listed 190. Forty devices nobody could place were found, including a server under a desk in the parks department and a set of laptops bought by the library with a grant. A week later, a reporter contacted the city: a used hard drive bought online contained property tax records. The CIO opens two tickets: fix the asset inventory, and fix disposal.

## What you need to know

### Why asset management is a security control

Every security process starts from a list of what exists. Patching, monitoring, backup, licensing and incident response all depend on knowing which devices, software and data the organization has, where they are and who owns them. SP 800-53 includes a system component inventory control (CM-8) for this reason. Unknown assets are not patched, not monitored and not backed up.

### Acquisition and procurement

Security begins before purchase:

- Buy through an approved process so every asset enters the register.
- Choose vendors with a security track record and a support life that covers your planned use. NIST SP 800-161 describes supply chain risk management practices, such as assessing suppliers and checking component origin.
- Prefer hardware and software that support current security features: TPM, secure boot, encryption, central management, regular updates.
- Record warranty and **end-of-support** dates at purchase.

The library's grant-funded laptops skipped procurement, so they never entered the register.

### Assignment and accounting

- **Ownership**: each asset has a named owner, a person or a department accountable for it.
- **Classification**: label the asset by the data it holds and its importance, so controls match the risk.
- **Location and user**: where it is and who uses it.

### Monitoring and asset tracking

- **Inventory**: the register of assets with attributes such as serial number, owner, location, OS version and classification.
- **Enumeration**: actively discovering what is on the network: network scans, DHCP and switch tables, EDR and MDM enrollment lists, cloud account APIs. Comparing these sources with the register finds gaps.
- **Software inventory**: what is installed, which versions, and whether it is licensed and supported. A **software bill of materials (SBOM)** lists the components inside a software product, which helps when a library flaw is announced.

### Disposal and decommissioning

When an asset leaves service:

- **Sanitization**: remove data so it cannot be recovered. NIST SP 800-88 describes clear, purge and destroy. The method depends on the media type and the data sensitivity.
- **Destruction**: physically destroy media that cannot be sanitized reliably, or that held highly sensitive data: shredding, disintegration, incineration.
- **Certification**: a record, often from the disposal vendor, that states what was done to which device by serial number. This is evidence for audits.
- **Data retention**: before wiping, confirm any data that must be kept under retention rules or a legal hold has been preserved.

| Stage | Security question | Example control |
|---|---|---|
| Procurement | Is it supportable and from a trusted source? | Approved vendor list, support life check |
| Assignment | Who owns it and how sensitive is it? | Owner and classification fields in register |
| Monitoring | Is the register still true? | Weekly enumeration vs. register comparison |
| Disposal | Can its data be recovered? | SP 800-88 sanitization with certificate |

### Software and license assets

Hardware is only half the inventory. Software assets include installed applications, operating system versions, browser extensions, SaaS subscriptions and cloud services that departments sign up for with a credit card. Each one can hold data and each one needs updates. A software inventory answers three questions during an incident: where is the vulnerable product installed, which version runs there, and who is responsible for it? License tracking helps security too. An application that nobody pays for any more often also gets no updates, and a SaaS account opened by a former employee may still hold company files. Review SaaS sign-ups through the expense system and the identity provider, so new services are found and given an owner.

### Data as an asset

Data also has an owner, a classification and a life cycle. The asset register should link systems to the data types they hold, so that when a laptop is lost or a server is retired, the team knows at once which data is affected and which retention or notification rules apply. This link is what turns a hardware list into a security tool.

## How it works in practice

### Fixing the inventory

The team builds a weekly comparison of four sources.

```text
Source                   Devices   In register   Not in register
-----------------------  -------   -----------   ---------------
Network scan (all VLANs)   2,914       2,850             64
EDR console                2,702       2,700              2
MDM (phones, tablets)        640         633              7
Cloud accounts (VMs)         188         150             38
Action: every "not in register" device gets an owner within 5 working days,
        or it is blocked by NAC and its cloud resources are stopped.
```

The server under the desk turns out to be an old permit system. It gets an owner, a classification (Confidential, holds citizen data) and a migration plan. The library laptops are enrolled in MDM and EDR.

### Fixing disposal

The old process was "IT deletes the files and gives the PC to the recycler". The new one:

```text
1. Asset marked "to retire" in register; owner confirms data retention needs.
2. Legal confirms no legal hold on the device.
3. Sanitize: SSDs -> cryptographic erase or vendor secure erase (purge);
   HDDs from Restricted systems -> shred.
4. Vendor provides certificate of sanitization listing serial numbers.
5. Register updated: status "disposed", certificate attached.
```

### Tracing the leaked drive

The serial number on the drive the reporter bought matches a tax office PC retired two years ago. The register shows no certificate for it, which confirms the gap.

## Common pitfalls

- **Trusting the register without checking.** Compare it with live discovery sources every week.
- **Letting departments buy outside procurement.** Those assets never enter the security processes.
- **Deleting files instead of sanitizing media.** Deleted data is easy to recover.
- **Forgetting cloud and virtual assets.** VMs and storage buckets are assets too.
- **No owner on an asset.** Nobody patches or retires it on time.

## Exam focus

- Explain why procurement, ownership and classification matter for security.
- Distinguish inventory from enumeration and use both to find unknown assets.
- Choose disposal steps: sanitization, destruction, certification, retention checks.
- Recognize end-of-support dates as a security factor at purchase.

## Summary

- You cannot protect assets you do not know about.
- Security starts at procurement with trusted vendors and supportable products.
- Every asset needs an owner and a classification.
- Enumeration from several sources keeps the inventory honest.
- Disposal needs sanitization or destruction, a certificate and a retention check.
