---
id: cissp-l-5.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-5.1]
lang: en
title: "Control physical and logical access to assets"
summary: "Access control for information, systems, devices, facilities and applications, built on subjects and objects, identification to accountability, least privilege, and one identity lifecycle for physical and logical access."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/access_control
    title: "Access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["access control"]
  - url: https://csrc.nist.gov/glossary/term/physical_access_control
    title: "Physical access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["physical access"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An internal audit at a logistics company tests leaver processing. It picks ten contractors who left in the last quarter. For seven of them, the VPN account was disabled on time. But four of the ten still have working badges for the data center, and two can still log in to the warehouse management application, which uses its own local accounts. The badge system belongs to facilities, the VPN to IT, and the application to the warehouse team. None of them compares lists. The CISO's response plan must cover access to every kind of asset and tie it to one identity lifecycle, so that "leaver" means the same thing in every system.
:::

## What you need to know

### Subjects, objects and access

Access control decides whether a **subject** may perform an action on an **object**. A subject is an active entity: a person, a process, a device or a service. An object is a passive resource: a file, a database table, a server, an application function, a room. The action might be read, write, execute, delete, open or enter. NIST defines access control as the process of granting or denying specific requests to obtain and use information and related services, and to enter specific physical facilities. That definition already covers both worlds: logical and physical.

### The access control chain

Every access decision relies on four steps, often shortened to **IAAA**:

| Step | Question | Examples |
|---|---|---|
| Identification | Who do you claim to be? | Username, badge number, certificate subject |
| Authentication | Can you prove it? | Password plus authenticator app, badge plus PIN, fingerprint |
| Authorization | What may you do? | Group membership, role, door access level |
| Accountability | Can we trace what you did? | Logs, audit trails, camera footage |

Accountability depends on unique identities. Shared accounts and shared badges break the chain, because a log entry no longer points to one person.

### Asset types and their controls

The exam groups assets into five types. Each needs access control, but the mechanisms differ.

- **Information**: file and folder permissions, database grants, row-level security, encryption with controlled keys, digital rights management that follows a document, and labels that drive handling rules.
- **Systems**: logins to servers, cloud consoles, hypervisors and network devices; control of local administrator rights; privileged access management for administrators.
- **Devices**: authentication of the device itself with certificates or 802.1X, mobile device management that enforces encryption and screen locks, port security on switches, and control of removable media.
- **Facilities**: badges, PINs, biometrics, guards, visitor registration, escort rules and access control vestibules for sensitive rooms.
- **Applications**: roles and permissions inside the application, API keys and tokens, session timeouts and protection of administrative functions.

### Least privilege and need to know

**Least privilege** means a subject gets only the permissions needed for its task, and only for as long as needed. **Need to know** adds a data angle: even someone with the right clearance or role sees only the information required for the current work. Both apply to doors as much as to files: a cleaner needs access to offices at night but not to the server room.

### Physical and logical access converge

Organizations increasingly feed one authoritative identity source, usually driven by HR records, into both IT systems and the physical access system. When the HR record ends, the badge and the accounts end together. Some use one credential for both, such as a smart card that opens doors and signs in to workstations. Convergence also improves detection: a VPN login from abroad for a person who badged into the office ten minutes earlier is a strong alert.

### Centralized and decentralized administration

| Model | How it works | Benefit | Risk |
|---|---|---|---|
| Centralized | One team or system manages access for many resources | Consistency, fast revocation, clear audit | Bottleneck; single point of failure |
| Decentralized | Each system owner manages its own access | Local knowledge, speed | Inconsistency, orphaned accounts |
| Hybrid | Central identity, local permission decisions by owners | Balance of both | Needs clear responsibilities |

The audit scenario shows the decentralized risk: three teams, three lists, no single leaver event.

## How it works in practice

### The CISO's plan

```text
1. Authoritative source: HR system feeds the identity platform for employees;
   vendor management system feeds it for contractors (with end dates).
2. Connected targets: directory and SSO, VPN, badge system, warehouse app
   (moved to SSO; local accounts removed except one emergency account).
3. Leaver event: contract end date or HR termination disables identity ->
   all connected accounts and badges disabled within one hour.
4. Monthly reconciliation: compare badge holders and app accounts with the
   identity platform; any account without an owner is disabled.
5. Logging: badge events and logins to the SIEM; alert on access after
   termination date and on impossible combinations of badge and remote login.
```

### Mapping each asset type to its control owner

| Asset type | Example | Control | Owner |
|---|---|---|---|
| Information | Customer contracts share | Group-based permissions from roles | Data owner (sales director) |
| Systems | Warehouse servers | PAM with named admin accounts | IT operations |
| Devices | Handheld scanners | Device certificates, MDM | IT end-user team |
| Facilities | Data center | Badge plus PIN, vestibule | Facilities security |
| Applications | Warehouse management | SSO roles, no local users | Application owner |

:::predict HR records show that a warehouse supervisor left yesterday, but the badge system and warehouse application still show active access. What should the identity team do first?
Treat the HR record as the authoritative leaver event and disable the person’s central identity immediately. Revoke active sessions and disable connected accounts, including the warehouse application and badge credential. Preserve the records needed for audit and follow the organization’s evidence retention process. Then reconcile the connected systems to learn why the normal workflow did not complete. The incident record should capture the event time, systems checked, actions taken, responsible operators, and any access observed after termination. Do not solve the mismatch by deleting all records or by assuming the badge reader is current. The identity platform can coordinate revocation, but each target needs a confirmed result because connectors can fail or accounts can exist locally. Assign an owner and due date to fix the failed connection, then test the leaver path with an approved test identity. A successful test should show both prompt disablement and a traceable result in each connected system.
:::

```oca-lab
{
  "id": "cissp-5-1-lifecycle-branch-v1",
  "type": "branch",
  "title": "Resolve an access lifecycle gap",
  "start": "disable",
  "nodes": {
    "disable": {
      "prompt": "HR confirms an employee left, but the warehouse app still shows an active account. What should the identity team do?",
      "choices": [
        {"label": "Disable the central identity, revoke sessions, and verify the app account is disabled.", "verdict": "best", "outcome": "Access is contained and the connector failure is traceable.", "explain": "The authoritative leaver event should trigger revocation across connected targets.", "next": "repair"},
        {"label": "Wait for the next monthly access review.", "verdict": "avoid", "outcome": "The former employee keeps access while the review is pending.", "explain": "Periodic review does not replace prompt leaver processing."}
      ]
    },
    "repair": {
      "prompt": "The application connector failed to disable the account. What should the team do after manual containment?",
      "choices": [
        {"label": "Close the ticket because the central identity is disabled.", "verdict": "avoid", "outcome": "A local application account may remain active without an owner.", "explain": "Central status does not prove that every target completed revocation."},
        {"label": "Assign an owner, correct the connector, and test the leaver workflow.", "verdict": "best", "outcome": "The underlying failure is addressed and checked with evidence.", "explain": "A controlled test confirms the lifecycle across connected systems."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Managing physical and logical access in separate silos.** Leavers keep badges or accounts; connect both to one identity source.
- **Allowing shared accounts or badges.** They destroy accountability.
- **Forgetting application-local accounts.** Apps outside SSO are where orphaned accounts hide.
- **Granting access "just in case".** Excess rights violate least privilege and grow over time.
- **Ignoring contractors' end dates.** Contractors need end dates in the identity system so access expires automatically.
- **Logging without review.** Accountability needs someone to look at the logs and act.
:::

:::exam-lens Exam focus
- Explain subjects, objects and the identification, authentication, authorization and accountability chain.
- Choose access controls for information, systems, devices, facilities and applications.
- Apply least privilege and need to know to physical and logical access.
- Explain the benefit of converging physical and logical access on one identity lifecycle.
- Compare centralized and decentralized access administration.
:::

## Summary

- Access control governs subjects acting on objects, in both IT and physical spaces.
- Identification, authentication, authorization and accountability form one chain.
- Each asset type has its own mechanisms, but the same principles.
- Least privilege and need to know limit both rights and data exposure.
- One authoritative identity source should drive badges and accounts together.
- Unique identities and reviewed logs make accountability real.
