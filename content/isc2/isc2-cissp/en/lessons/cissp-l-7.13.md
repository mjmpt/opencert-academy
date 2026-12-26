---
id: cissp-l-7.13
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.13]
lang: en
title: "Participate in business continuity planning and exercises"
summary: "How security supports business continuity: project scope and governance, the business impact analysis, recovery strategies, plan development, exercises and maintenance, and the security controls that must continue during a disruption."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/business_impact_analysis
    title: "Business impact analysis (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["business impact analysis"]
  - url: https://csrc.nist.gov/pubs/sp/800/84/final
    title: "SP 800-84, Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities (NIST)"
    checked: 2026-11-25
    expect: ["exercise"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A national food distributor's continuity plan was written by the facilities team and covers fires and floods at the head office. A pandemic-style scenario hits instead: 40 percent of warehouse staff are ill or isolating for three weeks, a key packaging supplier shuts down, and office staff work from home on personal devices because there are not enough laptops. Orders slip, and an attacker exploits the confusion with fake supplier invoices. The board asks the CISO to join the business continuity program and make sure that the next plan covers people, suppliers and technology, and keeps security working during the disruption.
:::

## What you need to know

### Business continuity and disaster recovery

**Business continuity (BC)** keeps critical business functions running during and after a disruption, at an acceptable level. **Disaster recovery (DR)** restores IT systems that support those functions. BC is wider: it covers people, facilities, suppliers, processes and communications as well as technology. DR plans are one part of the BC program.

### Governance and scope

A BC program needs **senior management support**, a sponsor, a program owner and a defined scope (which sites, processes and scenarios). Security professionals contribute to the program team alongside business units, facilities, HR, legal, IT and communications.

### Business impact analysis

The **business impact analysis (BIA)** analyzes business functions and the effect a disruption would have on them. Steps:

1. Identify business functions and processes, with their owners.
2. Determine the impact of disruption over time: financial, operational, legal and regulatory, reputational, and harm to people.
3. Set the **maximum tolerable downtime (MTD)** for each function and derive **RTO** and **RPO** for supporting systems.
4. Identify dependencies: IT systems, data, people, skills, suppliers, facilities.
5. Rank functions by criticality.

Security adds key inputs: which data is sensitive, which controls are mandatory by law even in a crisis, and which dependencies (such as the identity provider or key management) every other system relies on.

### Risk assessment for continuity

Alongside the BIA, a risk assessment identifies the threats most likely to disrupt the business: natural events, utility failures, cyberattacks such as ransomware, supplier failure, pandemics and loss of key staff. Many plans now use **scenario-agnostic** approaches that plan for loss of a resource (site, staff, IT, supplier) rather than for every possible cause.

### Recovery strategies

| Resource lost | Example strategies |
|---|---|
| Site | Alternate offices, work from home, mutual arrangements |
| People | Cross-training, documented procedures, succession plans, temporary staff |
| IT systems | DR sites, cloud recovery, manual workarounds |
| Suppliers | Second sources, stock buffers, contract clauses for continuity |
| Data | Backups, replication, offline copies |

### Plan development

The BC plan documents roles, activation criteria, procedures for continuing critical functions, contact lists, communications plans and the link to DR, crisis management and incident response plans. Plans are concise, action-oriented and available when normal systems are not.

### Security during a disruption

Disruptions create security gaps that attackers exploit:

- Staff working from new places on unfamiliar devices.
- Emergency processes that skip normal approvals, such as urgent supplier payments.
- Overloaded helpdesks that reset passwords without proper checks.
- Phishing and fraud that imitate crisis communications.

Security planning keeps critical controls in place: pre-approved secure remote access options, a supply of managed devices or secure virtual desktops, payment verification that stays mandatory, identity verification for helpdesk resets, and monitoring that continues at the alternate site.

### Exercises and maintenance

Plans are exercised with tabletops, functional exercises and full tests, as described in NIST SP 800-84. Exercises check plans, train staff and reveal gaps. The program is maintained: plans are reviewed at least annually, after major changes and after real events, with version control and distribution to the people who need them.

### Crisis management and the link to other plans

A serious disruption needs a crisis management team of senior leaders who make strategic decisions, approve external statements and set priorities, while BC and DR teams handle the operational work. The plans must point to each other: the incident response plan may trigger the BC plan, which may trigger the DR plan. Clear triggers and handovers prevent two teams from working on the same problem while a third problem goes unattended.

## How it works in practice

### The food distributor's improved BC plan, security parts

```text
BIA results (top functions):
  Order intake          MTD 24 h   depends on: ERP, identity, call center, EDI
  Warehouse dispatch    MTD 12 h   depends on: WMS, staff, trucks, packaging supplier
  Supplier payments     MTD 5 days depends on: ERP finance, bank portal, approvals

Security requirements added to the plan:
  Remote work: 300 virtual desktops on standby; no personal devices for ERP access
  Payments: call-back verification on any bank detail change, even in a crisis
  Helpdesk: identity check script for resets; extra staff trained in advance
  Communications: staff told that crisis messages come only from one channel
  Monitoring: SIEM and EDR coverage confirmed for virtual desktops and alternate site
  Suppliers: second packaging supplier qualified; security review done in advance

Exercise schedule: tabletop each quarter (rotating scenarios: ransomware,
  staff shortage, supplier failure); annual functional exercise
```

### A tabletop inject that tests security

```text
Inject at T+2 h: "Accounts payable receives an email from the packaging supplier's
CEO asking to pay an urgent invoice to a new bank account to keep supply flowing."
Expected response: follow the call-back procedure; do not pay; report to security.
```

:::predict The distributor has only two weeks of managed laptop stock, while staff shortages and a supplier closure may last three weeks. Which continuity action should the program prioritize before activation?
The program should identify which warehouse and order functions must continue, allocate managed devices to those roles, and agree on a safe fallback for the remaining staff. It should confirm the fallback with operations, security, and the supplier owner. Personal devices should not become an improvised default because they may lack approved identity, monitoring, and data controls. The BIA should record the staffing and device dependencies, the business impact of losing each function, and the time available before that impact becomes unacceptable. Recovery targets should reflect those business decisions, not the capacity of whichever system is easiest to restore. The next exercise should test the device shortage and supplier outage together, including who can approve alternate sourcing and how staff receive verified instructions. A successful exercise produces owners and deadlines for gaps, then checks them at the next review. For example, the service owner can reserve the remaining devices for dispatch staff and arrange an approved loan pool for the third week. Record who will collect each loaner and confirm that it can run the dispatch application before the stock runs out. If a supplier cannot meet that date, escalate the shortfall while another option is still available.
:::

:::warning Common pitfalls
- **Treating BC as an IT or facilities project only.** It needs every business function.
- **Skipping the BIA.** Without it, priorities and RTOs are guesses.
- **Planning only for site loss.** Staff, supplier and cyber scenarios are just as likely.
- **Dropping security controls in a crisis.** Attackers exploit exactly those gaps.
- **Plans nobody exercises.** Exercises find the gaps before a real event does.
- **Outdated plans.** Review after changes and at least annually.
:::

:::exam-lens Exam focus
- Distinguish business continuity from disaster recovery.
- Describe the steps and outputs of a BIA, including MTD, RTO and RPO.
- Recommend recovery strategies for loss of sites, people, IT and suppliers.
- Explain how security supports BC and which controls must continue during a disruption.
- Describe BC exercises and plan maintenance.
:::

## Summary

- BC keeps critical functions running; DR restores the IT that supports them.
- The program needs senior support, a defined scope and cross-functional participation.
- The BIA ranks functions and sets MTD, RTO and RPO from impact over time.
- Plan for the loss of resources: sites, people, IT, data and suppliers.
- Keep security controls working during disruptions; attackers target crises.
- Exercise plans regularly and keep them current.
