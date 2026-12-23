---
id: cc-l-5.4
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.4]
lang: en
title: "Asset protection: inventory, ownership, physical security and secure handling"
summary: "How an organization protects its assets: building and maintaining an inventory, assigning owners, valuing and classifying assets, protecting them physically (sites, rooms, devices), and handling them securely from purchase to disposal."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/asset
    title: "Asset (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["asset"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["cybersecurity framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retired server drives await secure decommissioning
An engineering consultancy cannot answer a client's audit question: "How many laptops hold our project data, and where are they?" Finance has a purchase list, IT has a directory of computers, and the facilities team has a separate list of building access badges. During the audit, a laptop is found in a taxi with no record of who it belonged to, and the server room door is propped open with a fire extinguisher. The managing director asks the security officer to bring asset protection under control.
:::

## Protect assets with inventory, ownership, physical controls, and disposal

### What an asset is

An **asset** is anything of value to the organization: hardware (laptops, servers, phones, network devices), software and licences, data, cloud resources, facilities, people and even reputation. You cannot protect what you do not know you have, so asset management is the foundation of many other controls. The NIST Cybersecurity Framework places asset management early in its **Identify** function.

### Asset inventory

An **inventory** lists assets with key details:

- Unique identifier (asset tag, serial number).
- Type, model and configuration.
- **Owner** (accountable person or team) and **user** (who uses it day to day).
- Location (physical or cloud region).
- Classification of data it holds and its criticality.
- Status (in stock, in use, in repair, disposed) and dates.

Inventories should be **automated** where possible, using discovery tools, endpoint management and cloud APIs, and **reconciled** regularly against purchases and network scans. Unknown devices on the network, or **shadow IT** such as unapproved cloud services, are a risk.

### Ownership and value

Each asset needs an **owner** who decides its classification, approves access and accepts risks. Assets are valued by their importance to the business (cost to replace, impact if lost or exposed). Value and classification decide how much protection an asset gets.

### Physical security

Physical controls protect assets from theft, damage and unauthorized access.

- **Site and perimeter**: fences, lighting, gates, guards, signs (deterrent).
- **Building entry**: badge readers, reception, visitor sign-in and escort, **mantraps** (two doors where only one opens at a time) to stop tailgating.
- **Secure areas**: server rooms and records rooms locked with access limited to named people, logged entry, cameras and alarms on doors held open.
- **Environmental controls**: fire detection and suppression suitable for electronics, temperature and humidity control, flood sensors, UPS and generators.
- **Device security**: cable locks, locked cabinets, clean desk policy, screen privacy filters, locked screens when unattended.

Physical security also covers **people safety**: life safety comes first, so doors must allow exit in emergencies (fail-safe), while some security doors stay locked on power failure (fail-secure).

### Secure handling across the asset life cycle

1. **Acquisition**: buy from trusted suppliers, check integrity, register in the inventory before use.
2. **Deployment**: configure from a secure baseline, encrypt, assign owner and user.
3. **Use and maintenance**: patch, monitor, track repairs. Repair vendors must follow data handling rules; remove or wipe drives if needed.
4. **Movement**: track transfers between people and sites; use secure transport for sensitive media.
5. **Loss or theft**: report immediately; remote lock or wipe; assess data exposure.
6. **Retirement**: sanitize or destroy storage, update the inventory, keep certificates.

### Mobile devices and remote work

Laptops and phones leave the building. **Mobile device management (MDM)** can enforce encryption, screen locks and updates, locate devices and wipe them remotely. Staff should know how to report a lost device quickly.

### Media handling

Removable media (USB drives, external disks, backup tapes) should be labelled with their classification, encrypted, stored securely and logged when moved. Many organizations restrict or block USB storage by policy and technical control.

### Critical asset lists

Not every asset is equal. Organizations keep a short list of **critical assets**: the systems and data whose loss would stop the business or cause severe harm. For the consultancy these might be the project file server, the email service and the finance system. Critical assets get the strongest controls, the shortest recovery targets in the business impact analysis and the first attention in an incident. The list links asset management to continuity planning and risk assessment.

### Supply chain and hardware integrity

Assets can be compromised before they arrive. Buying hardware and software from authorized suppliers, checking that packaging is intact and verifying software downloads with published hashes or signatures reduce the risk of tampered devices or malicious updates.

### Software and licence assets

Software is an asset too. Tracking installed software and licences helps find unapproved or unsupported programs that no longer receive security updates, and avoids legal risk from unlicensed copies.

```oca-lab
{
  "id": "cc-l-5-4-asset-disposal",
  "type": "branch",
  "title": "Select a secure disposal path for retired storage",
  "prompt": "A finance team retires three encrypted drives that once held confidential payroll records. Decide how to handle them.",
  "trademark": "Browser simulation aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "The drives contain confidential data and will never be reused. What should guide the disposal step?",
      "choices": [
        {
          "label": "Follow the data classification policy with approved sanitization or physical destruction and retain proof",
          "next": "inventory",
          "verdict": "best",
          "outcome": "Confidential data is rendered unrecoverable with an auditable record",
          "explain": "Disposal strength must match data sensitivity and produce verifiable evidence."
        },
        {
          "label": "Format the drives quickly and place them in standard office recycling",
          "verdict": "avoid",
          "outcome": "Confidential payroll records remain potentially recoverable",
          "explain": "Standard formatting does not securely sanitize sensitive storage media."
        }
      ]
    },
    "inventory": {
      "prompt": "The destruction vendor provides a certificate of destruction. What closes the asset lifecycle?",
      "choices": [
        {
          "label": "Update the asset inventory record and attach the destruction certificate for audit retention",
          "verdict": "best",
          "outcome": "Asset ownership, disposal status, and compliance evidence stay aligned",
          "explain": "Accurate inventory records prove retired assets are no longer exposed or unaccounted for."
        },
        {
          "label": "Leave the drives marked Active in the inventory spreadsheet",
          "verdict": "avoid",
          "outcome": "Auditors cannot reconcile physical assets against documented records",
          "explain": "Asset inventories must reflect the true lifecycle state through decommissioning."
        }
      ]
    }
  }
}
```

## Match sanitization method to media sensitivity and reuse

The security officer's plan:

```text
Inventory
  - Single asset register; endpoint management feeds laptops automatically
  - Asset tags on all hardware; monthly reconciliation: purchases vs register
    vs devices seen on network
  - Cloud resources listed via provider APIs; owner tag required
Ownership: every asset has owner + user; project data classification noted
Physical
  - Server room: badge access for 4 named people, entry log, camera,
    door alarm if held open > 30 s (extinguisher removed)
  - Reception sign-in, visitor badges, escorts; clean desk checks monthly
Devices
  - MDM on laptops and phones: encryption, PIN, remote wipe, locate
  - Lost device: report to IT within 1 hour; remote wipe; incident ticket
Retirement: certified wipe or shredding; certificate linked to asset record
```

### Answering the client

Two months later, the register shows 142 laptops, of which 37 have the client's project folder synced, with users and last check-in times. The taxi laptop is matched by serial number to a former employee; its disk was encrypted, so the incident is closed as a loss with no data exposure.

### Finding shadow IT

Reconciliation finds nine devices on the network that are not in the register, including a personal NAS a team bought to share large files. It is replaced by an approved, managed share.

Treat portable media, loaner laptops, IoT sensors, and badge-access infrastructure as part of the same asset inventory as production servers. Attach clear ownership metadata, physical location, and data sensitivity classification so missing or stolen devices trigger the right response without delay. Combine physical barriers, visitor escort logs, and clean-desk habits with technical protections like full-disk encryption and remote wipe capability. Reconciling physical asset counts against directory and endpoint management records during routine audits catches forgotten equipment before it becomes an unmanaged entry point.

:::predict Why is emptying the operating system recycle bin insufficient before donating a retired office laptop?
Simple deletion usually leaves data recoverable on the storage medium; proper sanitization or destruction is required before reuse or disposal.
:::

:::warning Avoid discarding retired devices with simple file deletion
- **Separate lists** in finance, IT and facilities that never match.
- **Assets without owners.**
- **Forgetting cloud and software assets** in the inventory.
- **Strong digital controls but weak physical ones**, such as open server room doors.
- **Updating the inventory only once a year.**
:::

:::exam-lens Pick physical controls and disposal methods for each asset
- Explain why an asset inventory is foundational and what it records.
- Describe asset ownership, valuation and classification.
- Describe physical security controls for sites, rooms and devices.
- Describe secure handling across the asset life cycle, including loss and disposal.

Key takeaways:

- Assets include hardware, software, data, cloud resources, facilities and people.
- An accurate, automated, reconciled inventory underpins other controls.
- Owners decide classification and accept risk.
- Physical controls layer perimeter, entry, secure areas, environment and devices.
- Handle assets securely from purchase to sanitized disposal.
:::
