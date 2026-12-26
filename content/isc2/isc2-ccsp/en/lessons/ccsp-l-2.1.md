---
id: ccsp-l-2.1
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.1]
lang: en
title: "Cloud data concepts: life cycle, dispersion and data flows"
summary: "How data behaves in the cloud: the data life cycle phases, data dispersion across storage nodes and locations, and mapping data flows between services, regions and parties as the basis for protection."
origin: ai-draft
sources:
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
  - url: https://csrc.nist.gov/pubs/sp/800/144/final
    title: "NIST SP 800-144, Guidelines on Security and Privacy in Public Cloud Computing"
    checked: 2026-11-24
    expect: ["privacy"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A marketing technology company stores customer profiles for European retailers. A data protection authority asks one of its clients where a specific shopper's data is stored, which systems process it and which other companies receive it. The company's architects find the answer harder than expected: profile data sits in a database, copies are in a data lake, cached in a CDN, replicated across zones, sent to an email provider and to an analytics partner, and kept in backups in another region. The cloud security lead must map the data properly.
:::

## What you need to know

### The data life cycle

The cloud data life cycle (create, store, use, share, archive, destroy) gives a structure for asking where data is and which controls apply in each phase. In the cloud, data often goes through several phases at once: a record is stored, used by an application and shared with an API consumer at the same time.

### Data dispersion

**Data dispersion** is the way cloud storage spreads data: an object may be split into fragments, encoded with erasure coding and stored across many disks, racks or zones, so the loss of some fragments does not lose data. Dispersion improves durability and availability, but has security consequences:

- Data exists in many physical places, which matters for location rules.
- Deletion must reach every copy and fragment; customers rely on the provider's processes and cryptographic erase.
- Replication to other zones or regions can cross borders if not configured carefully.

### Data flows

A **data flow** describes how data moves between components, services, locations and parties. Mapping flows means listing for each dataset:

- Source and destination (system, service, region).
- Transport and protection (TLS, VPN, private connectivity).
- Purpose and legal basis (for personal data).
- Parties involved (provider, subprocessors, partners).
- Copies created (caches, backups, logs, analytics).

**Data flow diagrams** help identify trust boundaries, where data crosses from one control domain to another, and where controls such as encryption, DLP or contracts are needed.

### Why it matters

You cannot protect, classify, retain, delete or report on data you cannot find. Regulations require records of processing and responses to data subject requests; incident responders need to know what data a breached system held; and contracts with providers must cover every location where data ends up.

### Questions to build a data map

A practical way to start is a short interview with each system owner:

- Which personal or sensitive data does your system receive, from where, and why?
- Where is it stored, including caches, search indexes, logs and backups?
- Which services or companies does it send data to, and in which regions?
- Who can access it, including support staff and providers?
- How long is it kept, and how is it deleted?

Combine the answers with automated discovery and with network and audit logs, which show flows people forget. Store the map where privacy, security and engineering teams can all see it, and assign an owner per dataset. This map becomes the foundation for classification, retention, incident scoping and responses to regulators.

### Cross-border flows

When data crosses borders, record the legal mechanism that allows it (for example adequacy decisions or contractual clauses under the GDPR) and any local storage requirements. Replication settings, CDN caching and support access from other countries can all create transfers that nobody intended.

## How it works in practice

The security lead's data mapping for the shopper profile:

| Copy | Location | Purpose | Protection | Retention |
|---|---|---|---|---|
| Profile database | Region A, three zones | Application | Encryption at rest, access control | Active customer plus 2 years |
| Data lake | Region A | Analytics | Encryption, pseudonymized IDs | 3 years |
| CDN cache | Global edge | Speed for images only (no personal data) | Cache rules exclude profile endpoints | Minutes |
| Backups | Region B (same jurisdiction) | Recovery | Encryption, immutable | 35 days |
| Email provider | Provider's EU region | Campaign emails | Contract, TLS, minimal fields (email, first name) | Per contract |
| Analytics partner | Partner's cloud | Attribution reports | Aggregated, no direct identifiers | 12 months |
| Application logs | Region A | Troubleshooting | IDs masked | 30 days |

The mapping finds two problems: application logs contained full email addresses, and the CDN cached a profile API endpoint for logged-in users. Both are fixed: logs mask emails, and the CDN rule excludes authenticated API paths.

A simple flow diagram description in the design repository:

```
[Retailer app] --TLS--> [API gateway] --> [Profile service] --> [Profile DB (Region A)]
                                              |--> [Event stream] --> [Data lake (Region A, pseudonymized)]
                                              |--> [Email provider (EU), fields: email, first_name]
[Data lake] --aggregates--> [Analytics partner]
Trust boundaries: company/provider, company/email provider, company/partner
```

The lead can now answer the authority's question in a day, with the list of locations, processors and retention periods.

### Keeping the map current

Data maps go stale as engineers add features. Tie updates to change management: any new data store, export or third-party integration needs a data flow update before release. Automated data discovery tools can find personal data in unexpected stores and alert the team.

:::predict The profile map shows email addresses in application logs and authenticated profile responses cached at the CDN; which correction should come first?

Stop the unintended exposure paths: update logging to mask direct identifiers and prevent the CDN from caching authenticated profile endpoints. Then inspect access and cache evidence to determine the affected period and records, and update the data map with the actual copies and recipients. The database location alone is not a complete answer to the authority. Logs, caches, backups, analytics exports, and processors all belong in the map. Assign owners and retention periods to each, and require a data-flow review when a service or destination changes. This makes future subject requests and incident scoping answerable from maintained evidence. The inventory should also name the system owner who can answer questions about each copy. For the CDN, confirm cache invalidation and expiry behavior rather than assuming a configuration change removes content immediately. For logs, verify that masking is applied before records reach downstream analysis tools. Keep evidence of those checks with the data map so the response team can state what was corrected and what period may still require review.
:::

```oca-lab
{
  "id": "ccsp-211-branch",
  "type": "branch",
  "title": "Close a data-map gap",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A data subject request arrives, and the profile map omits logs and CDN caches. What should the lead do?",
      "choices": [
        {
          "label": "Inventory the copies, flows, locations, recipients, and retention.",
          "verdict": "best",
          "outcome": "The map can now support a complete response and scope.",
          "explain": "A database-only view misses dispersed copies and processors.",
          "next": "second"
        },
        {
          "label": "Answer from the primary database record alone.",
          "verdict": "avoid",
          "outcome": "The response can omit additional personal data copies.",
          "explain": "Caches, logs, backups, and exports are part of the flow."
        }
      ]
    },
    "second": {
      "prompt": "A new analytics partner is added next month. When should the map be updated?",
      "choices": [
        {
          "label": "Before release, document purpose, fields, region, safeguards, and retention.",
          "verdict": "best",
          "outcome": "The change has an owner and traceable data flow.",
          "explain": "Change management keeps data maps current."
        },
        {
          "label": "After the first annual audit.",
          "verdict": "avoid",
          "outcome": "The map will be stale during the intervening period.",
          "explain": "New destinations need review before data flows begin."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Mapping only primary databases.** Copies in caches, logs, backups and analytics are missed.
- **Ignoring dispersion and replication.** Data may be in more places, and regions, than expected.
- **No trust boundaries.** Controls are missing where data leaves your control.
- **Personal data in logs.** Logs spread data widely. Mask or minimize.
- **Stale maps.** New features create new flows. Update maps through change management.
- **Assuming deletion is simple.** Every copy and fragment must be covered.

- **Maps kept only by the security team.** Engineers do not know they exist and do not update them. Make data owners responsible for their entries.
:::

:::exam-lens Exam focus
- Apply the data life cycle phases to cloud data.
- Explain data dispersion and its impact on location, durability and deletion.
- Map data flows, trust boundaries and parties.
- Use data maps for compliance, incident response and retention.
:::

## Summary

- The data life cycle structures controls from creation to destruction.
- Dispersion spreads data across many places for durability, with location and deletion consequences.
- Data flow maps show sources, destinations, protections and parties.
- Copies in caches, logs, backups and partners must be included.
- Keep maps current through change management.
- Build the data map from owner interviews, discovery tools and logs, and record cross-border transfers.
