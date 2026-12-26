---
id: cysa-l-1.4
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.4]
lang: en
title: "Threat intelligence and threat hunting"
summary: "Threat actor types, intelligence sources and confidence, sharing communities, and how a hypothesis-driven hunt works."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/150/final
    title: "SP 800-150, Guide to Cyber Threat Information Sharing (NIST)"
    checked: 2026-11-23
    expect: ["cyber threat information sharing"]
  - url: https://csrc.nist.gov/glossary/term/threat_intelligence
    title: "Threat intelligence (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["threat"]
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-23
    expect: ["tactics"]
  - url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
    title: "Indicator of compromise (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["indicator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A national CERT bulletin says a ransomware affiliate is hitting regional hospitals through a VPN appliance flaw, and lists twelve IP addresses and three file hashes. You work for a regional hospital group. Your manager asks two questions: "Are we in this bulletin?" and "How do we know what to do with it?" Threat intelligence is only useful when it changes a decision. This lesson covers what intelligence is, where it comes from, how it is rated and shared, and how it feeds the next lesson on hunting.
:::

## What you need to know

### Types of intelligence

Intelligence is information that has been collected, processed and analyzed to support a decision. It comes at different levels for different readers.

| Level | Reader | Typical content | Shelf life |
| --- | --- | --- | --- |
| Strategic | Executives, board | Who targets our sector, trends, risk to the business | Months to years |
| Operational | SOC leads, IR managers | Campaign details, adversary goals and timing | Weeks to months |
| Tactical | Analysts, hunters | Adversary techniques and procedures (TTPs), tools | Months |
| Technical | Detection engineers | IP addresses, domains, hashes, URLs (IOCs) | Hours to days |

Technical indicators age fastest. An attacker changes an IP address in minutes. A technique, such as using PowerShell to download a payload, is much costlier to change. This is why mature teams prefer detections built on behavior over lists of indicators.

### Sources

- **Open source (OSINT).** Vendor blogs, researcher reports, social media, paste sites, public breach data.
- **Government and national CERTs.** CISA advisories and its Known Exploited Vulnerabilities catalog, for example.
- **Information sharing communities.** Sector ISACs and ISAOs let peers share what they see in similar environments.
- **Commercial feeds and providers.** Curated, often with context and confidence ratings.
- **Internal telemetry.** Your own alerts, incident records and honeypots are the most relevant intelligence you will ever get.
- **Dark web and closed forums.** Useful for leaked credentials and sale of access, but sensitive to collect and handle.

### Quality and handling

- **Confidence and reliability.** Rate how much you trust the source and the information separately. A trusted source can pass on a bad guess.
- **Timeliness and relevance.** An indicator for a threat that targets another sector or product you do not run is low priority.
- **Traffic Light Protocol (TLP).** A set of labels (such as TLP:RED, AMBER, GREEN, CLEAR) that tell the recipient how far a document may be shared. Respect the label.
- **Sharing standards.** STIX describes intelligence objects and TAXII transports them between systems. NIST SP 800-150, Guide to Cyber Threat Information Sharing, covers how to build sharing relationships, including the legal and trust side.
- **Threat intelligence platform (TIP).** Collects feeds, deduplicates, scores and pushes indicators to the SIEM, EDR and firewalls.

### The intelligence cycle

1. **Requirements.** What decisions do we need to inform? ("Which ransomware groups target healthcare in our region?")
2. **Collection.** Gather from the sources above.
3. **Processing.** Normalize formats, remove duplicates, translate.
4. **Analysis.** Judge relevance, confidence and implications.
5. **Dissemination.** Deliver in the right form to each reader.
6. **Feedback.** Did it help? Adjust the requirements.

### Frameworks that structure intelligence

MITRE ATT&CK catalogs adversary tactics and techniques from real observations and gives a common vocabulary: tactics are the goals (Initial Access, Execution, Persistence and so on) and techniques are the ways of reaching them. Threat reports increasingly cite technique IDs, such as T1566 for Phishing, so you can compare them against your detection coverage.

## How it works in practice

You triage the bulletin in four steps.

**1. Decide relevance.** Do you run the named VPN appliance? Check the asset inventory.

```text
index=assets product="*vpn*" vendor="ExampleNet"
| stats values(version) by host
```

You have two gateways on an affected version. Relevance is high.

**2. Search for indicators in the past.** Intelligence is retrospective as well as predictive. Search 90 days of logs for the twelve IPs and three hashes.

```text
index=fw OR index=vpn earliest=-90d
  (dest_ip IN (203.0.113.10, 203.0.113.11, 198.51.100.77) OR src_ip IN (203.0.113.10, 203.0.113.11, 198.51.100.77))
| stats count min(_time) as first max(_time) as last by src_ip dest_ip
```

One hit: 198.51.100.77 authenticated to the VPN 19 days ago. That is a lead you should open an incident for now. It may be a fluke or a compromise, but it matches the campaign.

**3. Extract behavior.** The report describes the adversary using a legitimate remote tool, adding a local admin and deleting shadow copies. Those are TTPs. You turn them into detections: a new local administrator created within an hour of a VPN login, `vssadmin delete shadows` executed by a non-backup process, an unapproved remote management tool installed.

**4. Push and tune.** Load the technical IOCs into the SIEM watchlist and the firewall block list with an expiry (30 days), mark them with the source and confidence, and schedule a review. Do not block a shared CDN address because a feed listed it once.

### Assessing a feed

| Question | Good sign | Warning sign |
| --- | --- | --- |
| Who produced it? | Known vendor or CERT with a method | Anonymous list |
| How old are indicators? | Dated and expired | Never aged out |
| Context supplied? | Campaign, TTPs, confidence | Bare IP list |
| False positive rate? | Tested against your logs | Hits on your CDN and cloud provider |
| Share rules? | TLP label | None |

:::predict A CERT bulletin names a VPN appliance version found in the asset inventory, and one listed address appears in an authentication log from 19 days ago. What should the analyst conclude and do first?
The bulletin is relevant and the log match is a lead, not proof of compromise. Open a case, preserve the event and surrounding VPN records, validate the address and timestamp, and check whether the account and source match an approved connection. Search related authentication and endpoint telemetry for the same period. Record the source, confidence, and any limits in log coverage. If corroborating activity appears, follow the incident process. If it does not, retain the match as an investigated observation and continue monitoring. Do not treat every listed address as a confirmed adversary or block a shared service address without checking its role and impact. Expire temporary indicator controls and review them against updated intelligence.
:::

:::warning Common pitfalls
- **Treating IOC lists as intelligence.** A list of IP addresses is data. Intelligence ties it to a threat, a confidence and a decision.
- **Blocking without expiry.** Indicators go stale and addresses get reassigned. Old blocks break business traffic.
- **Ignoring the sharing label.** Passing TLP:RED material to a vendor is a breach of trust that closes feeds to you.
- **Only looking forward.** Compromises often predate the bulletin. Search history.
- **Collecting without requirements.** A feed nobody asked for burdens analysts with irrelevant alerts.
- **Believing high-confidence labels without checking.** Test a sample of indicators against your own telemetry.
:::

:::exam-lens Exam focus
- Distinguish strategic, operational, tactical and technical intelligence by audience and content.
- Evaluate a source for reliability, timeliness and relevance.
- Explain sharing mechanisms and constraints such as TLP, STIX and TAXII, and ISACs.
- Turn a report into actions: search the past, add detections, update blocks, brief stakeholders.
- Describe the intelligence cycle and where feedback fits.
:::

## Summary

- Intelligence supports decisions; raw indicators alone do not.
- Behavior-based intelligence (TTPs) lasts longer than IPs and hashes.
- Rate source reliability and information confidence, and respect TLP.
- Always search past telemetry for new indicators.
- Use expiry and review for blocks, and feed lessons back into requirements.
