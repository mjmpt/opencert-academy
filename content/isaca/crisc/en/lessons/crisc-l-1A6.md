---
id: crisc-l-1A6
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1A6]
title: "Asset management: knowing what you have and what it is worth"
summary: "Shows how asset discovery, ownership, configuration baselines, continuous monitoring, and end-of-life handling give risk assessments a complete and current view of the estate."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["organizational asset management"]
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "NIST SP 800-137, Information Security Continuous Monitoring"
    checked: 2027-01-01
    expect:
      - "visibility into organizational assets, awareness of threats and vulnerabilities, and visibility into the effectiveness of deployed security controls"
      - "development of a continuous monitoring strategy and the implementation of a continuous monitoring program"
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "NIST SP 800-128, Security-Focused Configuration Management"
    checked: 2027-01-01
    expect:
      - "security-focused configuration management of information systems"
      - "configuration management concepts and principles"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "enterprise architecture (ea) a description of the fundamental underlying design of the business system components"
      - "data life cycle the sequence of steps that data go through"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Cobalt Retail Group's phantom server

A vulnerability scan at Cobalt Retail Group finds an unpatched server on the finance subnet. The configuration management database lists 1,840 servers; the scan sees 1,912. The extra 72 include the finance server, a test cluster built by a contractor, and several virtual machines created from templates that were never registered. The finance server holds a payment reconciliation service that the finance team depends on, and nobody can name its owner. The chief information security officer asks for an asset management plan before the next audit, which is in six weeks.

:::

## An asset inventory is a risk control, not a spreadsheet

Every risk decision depends on knowing what exists. You cannot assess the risk of a system you have not found, patch a device you cannot see, or retire data you cannot locate. The inventory is the first control in the asset management process because it determines whether every other control has a complete population to work on.

The ISACA glossary describes enterprise architecture as a description of the fundamental underlying design of the business system components, their relationships, and how they support the organization's objectives. Asset management is the operational layer beneath that description. The architecture says what should exist and how it fits. The inventory says what actually exists, where, and who owns it.

A list that is complete but unowned is only half useful. A list that has owners but misses 72 servers gives false comfort. The goal is both: completeness and accountability.

## What counts as an asset

Teams often treat the asset inventory as a list of servers. Risk work needs a wider view.

| Asset class | Attribute that matters for risk | Typical owner | Risk question it answers |
|---|---|---|---|
| Hardware and virtual machines | Location, criticality, patch level | Infrastructure team | What can be attacked or fail? |
| Applications and services | Business process supported, data held | Application owner | What business outcome depends on it? |
| Data and records | Classification, retention, privacy impact | Data steward | What would a loss or leak cost? |
| Accounts and identities | Privilege level, owner, last use | Identity team | Who can reach what? |
| Vendors and services | Contract, access, exit path | Supplier manager | What dependency sits outside the organization? |
| Facilities and network | Zone, redundancy, physical access | Facilities and network teams | What single point of failure exists? |

The columns show why a simple device list is not enough. The finance server in Cobalt's scan matters because of the process it supports and the data it holds, not because of its rack position.

## A worked example: reconciling three lists to find the gap

Cobalt has three sources of truth that disagree. The configuration management database comes from the service desk. The vulnerability scanner discovers hosts on the network. The finance team keeps its own list of systems that support month-end close. Reconciling them is the work.

1. Compare the scanner list with the configuration database. The 72 hosts missing from the database are either unmanaged or misrecorded. Each one needs a check.
2. For each missing host, find the business contact. The finance server traces to a reconciliation service that the finance team recognizes. The test cluster traces to a contractor who left.
3. Assign an owner and a criticality to each confirmed asset. If no owner can be found, treat the asset as unmanaged and isolate it until one is named.
4. Register the missing assets, retire the duplicates, and record the reason for any host that stays out of the database.
5. Add a discovery check to the monthly close so that new hosts are compared against the register before the next scan.

The last step is what turns a cleanup into a control. Without it, the gap returns as soon as a template is cloned.

## Configuration management keeps the inventory true

Knowing an asset exists is not the same as knowing what is on it. NIST SP 800-128 addresses security-focused configuration management of information systems. It assumes that information security is an integral part of an organization's overall configuration management, with a focus on the security settings that make a system trustworthy.

A configuration baseline is the approved state of a system: operating system version, patch level, services enabled, accounts present, and security settings. When a system drifts from the baseline, the drift is a risk event waiting for a trigger. A new service opened for a troubleshooting session and never closed is a small change with a long life.

The practical loop has four steps:

- Define the baseline for each asset class.
- Detect drift through scanning or configuration assessment.
- Approve or reject the change through the change process.
- Update the baseline when an approved change becomes permanent.

The inventory and the configuration baseline work together. The inventory answers what exists. The baseline answers what state it should be in. An asset with no baseline cannot be assessed for drift.

## Continuous monitoring turns the inventory into visibility

NIST SP 800-137 describes the development of a continuous monitoring strategy and the implementation of a continuous monitoring program. Its purpose includes visibility into organizational assets, awareness of threats and vulnerabilities, and visibility into the effectiveness of deployed security controls.

For asset management, continuous monitoring changes the question from "is the list complete today" to "how quickly does the list reflect reality". Three measures help:

- Time from asset connection to registration.
- Percentage of discovered assets with a named owner and criticality.
- Percentage of assets reporting a current configuration assessment.

These measures are more useful than a one-time completion percentage. A register that was 100 percent complete last quarter and 80 percent complete today tells you that the process is not keeping up.

## End of life: data, media, and retirement

Assets leave service, and the risk does not always leave with them. The ISACA glossary defines the data life cycle as the sequence of steps that data go through, beginning with collection or generation and ending with archiving or deletion at the end of useful life. Retirement is a step in that cycle, not an afterthought.

When Cobalt decommissions a server, the plan should answer four questions:

1. What data is on the asset, and where is it classified?
2. Is the data migrated, archived, or destroyed?
3. How is the media sanitized, and who verifies it?
4. Which access paths, certificates, and accounts are removed?

The fourth question is the one teams forget. A decommissioned server may still have a service account in the directory, a DNS record, or a firewall rule that keeps a path open. The asset is gone; the access remains. Close the access as part of the retirement record.

:::warning An inventory that only counts what the service desk knows

If your asset register is built from purchase orders and service tickets, it will miss everything that arrived through a contractor, a cloud console, or a template clone. Compare the register against network discovery at a regular interval and treat every unexplained host as an incident until an owner claims it. The alternative is a risk assessment that describes a smaller organization than the one you actually run.

:::

:::exam-lens Linking asset inventory completeness to risk visibility

Asset management feeds risk visibility only when the inventory is complete, and this objective turns on telling an asset inventory apart from a configuration baseline, a discovery scan, and a data retention list. A scenario may show an incomplete register, an unowned server, configuration drift, or a decommissioned device with live credentials. The priority is to establish completeness and ownership first, then keep the record true through configuration management and continuous monitoring. Common confusions include treating a discovery scan as the inventory, treating a configuration baseline as a one-time project, and treating decommissioning as a hardware task rather than a data and access task. A list with no owner is not an asset record for risk purposes.

:::

## Back to Cobalt's phantom server

Cobalt reconciles the lists in five working days. The finance server gets an owner, a criticality rating, and a patch window. The contractor's test cluster is isolated and then rebuilt under a registered template. The remaining hosts are either registered or documented as exceptions with a reason.

The scan and the register now run on the same monthly cycle, and the difference between them is reported to the risk committee as an open item. The register is not perfect. It is measured, owned, and improving, which is what an asset management control is supposed to look like.
