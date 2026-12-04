---
id: aplus-l-2-4.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.1]
lang: en
title: "Documentation and support systems: tickets, asset management and knowledge bases"
summary: "How ticketing systems, asset inventories, knowledge bases, network diagrams, standard operating procedures and acceptable use policies support IT work, and what a good ticket contains from intake to closure."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128 Guide for Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls"
    checked: 2026-11-24
    expect: ["cis controls"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A growing marketing agency's IT support has been "whoever is free answers the phone". Nobody knows how many laptops the company owns, the same Wi-Fi problem has been solved four times by four people, and a former employee still has a laptop at home. The new IT coordinator wants a ticketing system, an asset list and a knowledge base set up this month. This lesson explains what each one is for and how to use them well.

## What you need to know

### Ticketing systems

A ticket records a request or problem from first contact to resolution. A good ticket contains:

- **User information**: name, contact details, department, location.
- **Device information**: asset tag, hostname, OS.
- **Description**: clear problem statement, the user's own words, when it started, steps to reproduce, error messages and screenshots.
- **Category** (hardware, software, network, account, security) and **subcategory**.
- **Severity and priority**: based on impact (how many people, how critical) and urgency.
- **Escalation levels**: tier 1 (help desk), tier 2 (specialists), tier 3 (engineers or vendors).
- **Progress notes**: what was checked and done, with times.
- **Resolution**: the fix, cause and confirmation from the user.
- **Closure**: user informed, ticket closed, knowledge article linked or created.

**Service level agreements (SLAs)** set response and resolution targets per priority.

### Incident, request, problem and change

| Type | Meaning | Example |
|---|---|---|
| Incident | Something broken or degraded | Printer offline |
| Service request | Something new or standard | New laptop for a hire |
| Problem | Root cause behind repeated incidents | Wi-Fi drops caused by AP firmware |
| Change | Planned modification | Firewall rule update |

### Asset management

An **asset inventory** lists hardware and software: asset tag, serial number, model, purchase date, warranty, assigned user, location, OS, status (in use, in stock, in repair, disposed). A **configuration management database (CMDB)** adds relationships and configuration. Asset management supports:

- Knowing what you own and who has it.
- Warranty claims and planned replacement.
- Security: you cannot protect what you do not know about.
- **Procurement life cycle**: request, approval, purchase, deployment, maintenance, retirement, disposal.

Asset tags (labels or barcodes) and discovery tools keep the inventory current.

### Knowledge base and documentation

- **Knowledge base (KB) articles**: short, searchable answers to common problems, for technicians (internal) or users (self-service).
- **Standard operating procedures (SOPs)**: step-by-step instructions for routine tasks such as onboarding, offboarding and backups.
- **Network diagrams** and **IP plans**: physical and logical layout.
- **Incident reports**: what happened, impact, cause, actions.
- **Policies**: **acceptable use policy (AUP)**, password policy, regulatory compliance requirements.
- **New user setup and end-user termination checklists**.

### Writing good documentation

Write for the next person: short steps, screenshots where they help, the date and version, and an owner who keeps it current. Store it where it can be found, not on one person's laptop.

### Priority in practice

Priority is a combination of impact and urgency. A CEO's broken mouse is low impact and low urgency, even if the person is senior; a payroll server down on payday is high on both. Some organizations allow VIP handling, but it should be a written rule, not a habit. When several tickets compete, resolve the one that stops the most people or the most important process first, and tell waiting users when to expect help.

### Onboarding and offboarding

New user setup checklists cover account creation, group memberships, licenses, a configured device, MFA enrollment, access to shared resources and a short security briefing. End-user termination checklists cover disabling the account on time, revoking sessions and MFA, transferring files and mailbox, removing licenses, collecting devices and badges, wiping or reassigning devices and updating the asset list. Both should be triggered by HR, not by someone remembering to call IT.

### Regulatory documents

Some organizations must keep records for regulators: data protection records, payment card compliance evidence, health data access logs. Technicians support this by keeping tickets, asset records and change logs accurate, because auditors often ask for them as proof that controls work.

## How it works in practice

Set up the agency's basics:

```text
Ticketing:
  - Single intake: email to support@ and a portal; phone calls become tickets
  - Categories: Hardware, Software, Network, Accounts, Security, Request
  - Priority matrix: impact (1 user / team / company) x urgency (can wait / blocking)
  - SLA: P1 response 15 min, P2 1 hour, P3 4 hours, P4 next business day
Asset inventory:
  - Tag every laptop and monitor; record serial, model, user, warranty end
  - Discovery agent reports hardware and software automatically
  - Offboarding checklist includes "collect laptop, update asset status"
Knowledge base:
  - First articles: Wi-Fi connection fix, printer setup, MFA reset procedure, VPN setup
  - Every closed ticket with a reusable fix gets a KB link or a new article
```

A good ticket note looks like this:

```text
2026-11-24 09:42  Called user. Laptop LT-0231 (Win 11 Pro). Wi-Fi "Agency-Staff" connects,
                  no internet. ipconfig: 169.254.x.x. Other users OK.
09:48             DHCP scope full (KB-014). Shortened lease to 8h, extended scope. Renewed.
09:51             User confirms browsing works. Linked KB-014. Closing.
```

### Measuring support

Ticket data shows where time goes: the most common categories, repeat issues, time to resolve and SLA performance. Review it monthly. Repeat incidents point to problems worth fixing at the root, and common requests may deserve self-service guides. Asset data shows devices nearing end of warranty, which feeds the replacement budget.

Review the checklists every year with HR and team leads.

## Common pitfalls

- **Tickets with only "fixed it".** Record the cause and steps.
- **Phone fixes with no ticket.** Work done but invisible, and no history for next time.
- **Inventory updated once a year.** Use discovery tools and checklists so it stays current.
- **Knowledge articles that never get updated.** Give each an owner and review date.
- **No offboarding checklist.** Devices and access go missing.

## Exam focus

- Describe ticketing system elements: user and device information, description, categories, severity, escalation, progress notes, resolution and closure.
- Explain asset management: inventory, asset tags, procurement life cycle, warranty, assigned users, CMDB.
- Know document types: KB articles, SOPs, network diagrams, incident reports, AUPs, new user and termination checklists, regulatory compliance documents.

## Summary

- Every request and fix belongs in a ticket with clear notes.
- Priority comes from impact and urgency; SLAs set targets.
- Asset inventories track what you own, who has it and its warranty.
- Knowledge articles and SOPs make fixes repeatable.
- Onboarding and offboarding checklists protect devices and access.
