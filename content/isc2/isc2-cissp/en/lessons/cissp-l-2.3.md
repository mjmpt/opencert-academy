---
id: cissp-l-2.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-2.3]
lang: en
title: "Provision information and assets securely"
summary: "Ownership, inventory and secure configuration when information and assets are issued and used."
origin: ai-draft
sources:
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls (CIS)"
    checked: 2026-11-23
    expect: ["controls"]
  - url: https://csrc.nist.gov/glossary/term/baseline_configuration
    title: "Baseline configuration (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["baseline"]
  - url: https://csrc.nist.gov/glossary/term/hardening
    title: "Hardening (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["hardening"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retailer opens 40 stores in a year. Each new store receives point-of-sale terminals, a router, a wireless access point and a tablet for managers. Stores are set up by whoever is available: some with default passwords, some with remote access left open for the installer, some missing from the asset list. A card brand audit finds a terminal with a vendor default password and a router no one knows about. At the same time, the cloud team spins up development environments in several accounts with no tags or owners. The security manager is asked to define how any new asset, physical, virtual, data or service, is provisioned securely from the start.
:::

## What you need to know

### What "provision securely" means

Provisioning is the work of obtaining, creating, configuring and handing over an asset for use. Secure provisioning ensures that the asset is authorized, inventoried, owned, hardened, classified and monitored from day one. It also covers information: creating a new dataset, copying data to a new system or onboarding a new SaaS application.

### Stages and controls

| Stage | Control |
|---|---|
| Request and approval | Business case, owner named, data classification stated, risk review for new services |
| Procurement | Security requirements in purchase specifications, approved suppliers, check supply chain integrity |
| Receipt | Inspect packaging, verify serial numbers, record in inventory, store securely |
| Build | Use trusted images and templates, apply hardened baseline, remove default accounts, patch, enable logging and endpoint protection |
| Identity and access | Unique accounts, least privilege, MFA for administration, secrets stored in a vault |
| Network | Place in the right segment, apply firewall rules, document connectivity |
| Registration | Add to asset inventory, configuration management database (CMDB) and monitoring |
| Acceptance | Verify configuration against the baseline, run vulnerability scan, accept in writing |
| Handover | Owner and custodian confirm responsibilities |

The CIS Critical Security Controls start with the inventory of enterprise assets and software and with secure configuration for the same reason: later controls depend on knowing what exists and starting from a safe state.

### Ownership and accountability

Every asset has an owner who accepts accountability for it. The owner is a business role. Operations staff are custodians. Information assets may have a separate data owner. When ownership is unclear, controls decay. For information, the owner decides classification, access rules and retention. For devices, the owner is usually the unit that uses them.

### Secure configuration and baselines

Use hardened baselines for each platform: remove unneeded software and services, change default credentials, set strong authentication, restrict remote administration, apply logging and time synchronization, and configure encryption. Industry benchmarks (CIS Benchmarks) and vendor guides provide starting points. Automate the baseline through images, infrastructure as code and configuration management tools. Version the templates.

### Secure provisioning in the cloud

- Use accounts or subscriptions per environment, with guardrails (organization-level policies) that block risky settings.
- Require tags for owner, data classification and cost center.
- Provision by code (infrastructure as code) reviewed like software.
- Store secrets in a managed vault, not in code.
- Use role-based and just-in-time access.
- Enable logging and automatic scanning on creation.

### Provisioning information

When creating or moving data, decide its classification, its location, who may access it, how it is protected in transit and at rest, how long it is kept and how copies are controlled. Test data should not be a copy of production personal data unless it is masked or the test environment has the same protections. Data copied to analytics or AI tools inherits its original classification.

### Provisioning for services and people

New SaaS applications go through a security review: data handled, authentication options (single sign-on, MFA), logging, location, certification, exit terms. Shadow IT is reduced by making the approved path quick. New accounts for staff and contractors follow the joiner process.

### Verification

Provisioning is not complete until a check shows the asset matches the baseline. Automated compliance scanning compares the live state to the template and raises exceptions. Periodic reconciliation compares the inventory to network discovery and purchasing data to find unmanaged assets.

## How it works in practice

### A store provisioning kit for the retailer

1. Procurement buys only from approved models with firmware signing and lifetime support.
2. A central team builds terminals from a signed image and sets device-specific certificates before shipping.
3. Routers are pre-configured with a unique admin password stored in the vault, remote management disabled and VPN to head office.
4. The kit's serial numbers are recorded in the inventory and tied to a store ID.
5. On installation, the store lead signs the receipt and the monitoring team confirms the devices appear.
6. A scan runs the first night, and any deviation opens a ticket.

An inventory record shows the data needed.

```
Asset:         POS-ST041-03
Type:          Payment terminal, model T-500
Serial:        T5-88421907
Owner:         Retail operations director
Custodian:     Store systems team
Location:      Store 41, lane 3
Baseline:      POS baseline v3.2 (hardened, P2PE enabled)
Network:       VLAN 30 (cardholder environment)
Status:        In service; first scan passed 2026-11-14
Retire by:     2031-11 (vendor support end)
```

### Cloud development environments

Add a guardrail policy that denies creation of resources without owner and classification tags, blocks public storage by default, and requires logging to a central account. Developers still launch environments in minutes, but each one is discoverable and has a responsible person.

```
Policy (conceptual):
  deny create if tag.owner is missing
  deny create if tag.data_class is missing
  deny public access on storage unless exception approved
  require log delivery to central security account
```

### Handling an unknown router

Network discovery finds the unrecognized router. The team identifies the store, confirms it was installed by a contractor, changes credentials, applies the baseline, adds it to the inventory and records a corrective action for the installer contract.

### Acceptance record for the store router

The store lead confirms the approved request and physical serial number. The systems team assigns the retail operations owner, records the device and location, applies the versioned router baseline, and stores the unique administrative credential in the approved vault. The team verifies management access, logging, network placement and baseline status before enabling production connectivity. Monitoring then reports the device against the same inventory identifier. Any failed check becomes an exception with an owner and due date, not an informal promise to fix it later.

:::predict A new store router appears in discovery, but has no inventory record, named owner or approved baseline. Should operations connect it to the production network?
No. Keep it isolated, identify the requester and owner, confirm approval and model, register its serial number, apply the approved hardened baseline, and verify configuration before acceptance. Then document its network placement and monitoring. Discovery is a signal to investigate, not authorization to use an unknown device.
:::

:::warning Common pitfalls
- **Skipping the inventory.** Unknown assets cannot be patched or monitored.
- **Default credentials.** They are the first thing attackers try.
- **No named owner.** Nobody feels accountable, so nobody maintains.
- **Copying production data into test.** Sensitive data in weaker environments creates breaches.
- **Provisioning without verification.** A baseline that is never checked is only an intention.
- **Treating cloud as separate.** The same rules apply with different tools.
:::

:::exam-lens Exam focus
- Identify steps that make provisioning secure: approval, inventory, ownership, baseline, access, verification.
- Know the roles of owner and custodian for assets and data.
- Select hardening actions and recognize that default settings are risky.
- Apply provisioning controls to cloud and SaaS as well as hardware.
- Choose answers that automate and verify rather than rely on manual memory.
:::

## Summary

- Secure provisioning makes every new asset authorized, owned, classified, hardened and monitored.
- Inventory and ownership are the foundation for later controls.
- Hardened baselines and automation reduce errors and drift.
- Information needs protection from the moment it is created or copied.
- Verify against the baseline and reconcile the inventory regularly.
- Make the approved path the fast path to limit shadow IT.
