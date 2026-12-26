---
id: sx-l-4.3
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-4.3]
lang: en
title: "Threat intelligence lifecycle, STIX/TAXII standards, and information sharing communities"
summary: "Operate a structured threat intelligence program using standardized exchange formats, clear sharing markings, and audience-aligned reporting."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-22
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/150/final
    title: "NIST SP 800-150, Guide to Cyber Threat Information Sharing"
    checked: 2026-12-22
    expect: ["cyber threat information sharing"]
  - url: https://www.first.org/tlp/
    title: "Traffic Light Protocol (TLP) (FIRST)"
    checked: 2026-12-22
    expect: ["Traffic Light Protocol"]
  - url: https://csrc.nist.gov/glossary/term/threat_intelligence
    title: "Threat intelligence (NIST CSRC glossary)"
    checked: 2026-12-22
    expect: ["threat"]
  - url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
    title: "Indicator of compromise (NIST CSRC glossary)"
    checked: 2026-12-22
    expect: ["indicator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An energy utility subscribes to five commercial threat feeds and participates in a sector Information Sharing and Analysis Center (ISAC). Every morning, thousands of raw IP addresses and domain indicators flow directly into the perimeter firewall blocklist without vetting or expiration. Last week, a shared cloud hosting address on an unreviewed feed broke a vendor billing integration for four hours, while executives complained that monthly threat briefings read like raw log dumps rather than risk decisions. You must formalize the threat intelligence lifecycle, adopt standardized exchange formats, enforce handling markings, and govern sharing trust across partners.
:::

## What you need to know

### The six stages of the threat intelligence lifecycle

Raw data is not intelligence. Threat intelligence becomes useful only after it is gathered for a specific question, normalized, validated, placed in context, and delivered to a consumer who can act on it. The standard intelligence lifecycle comprises six repeating stages:

1. **Planning and direction:** Establish concrete Priority Intelligence Requirements (PIRs) with stakeholders such as the CISO, SOC manager, vulnerability team, and business leaders. Examples include identifying which software products face active campaigns targeting energy utilities or what authentication patterns warrant priority monitoring.
2. **Collection:** Gather internal sources (SIEM logs, incident records, help-desk phishing reports) and external sources (open-source advisories, government alerts, commercial feeds, and ISAC exchanges).
3. **Processing:** Parse, deduplicate, normalize timestamps, remove malformed records, attach source reliability scores, and convert raw documents into structured machine-readable schemas.
4. **Analysis:** Correlate artifacts across internal exposure and historical context to evaluate relevance, confidence level, and operational impact. Distinguish confirmed facts from analytical judgments.
5. **Dissemination:** Deliver tailored products in the format each consumer needs, from automated firewall or SIEM watchlists to concise executive risk briefs.
6. **Feedback:** Measure whether delivered intelligence drove real defensive changes, reduced exposure, or created false blocks, then refine PIRs and feed quality scores.

### Aligning intelligence tiers to consumers

Organize outputs into three primary tiers so each audience receives actionable detail without noise. Strategic intelligence serves executives, boards, and risk committees, covering broad geopolitical, sector, and business-model trends that shape multi-year investment and resilience planning. Operational intelligence serves incident response leads, detection engineers, and threat hunters, summarizing campaign objectives, recurring behaviors, infrastructure patterns, and defensive readiness gaps. Tactical intelligence serves SOC analysts and automated security controls, delivering concrete indicators of compromise (IOCs) such as file hashes, domains, or IP addresses with short expiration windows and confidence ratings.

Never send unfiltered tactical indicator lists to executives, and never rely exclusively on strategic slide decks to configure SIEM alerts. Matching format, cadence, and shelf life to the consumer prevents wasted effort and unintended outages.

### Standardized exchange with STIX and TAXII

Consistent automation across diverse tools requires separating data format from transport protocol. Structured Threat Information Expression (STIX) defines a standardized JSON-based language for representing threat intelligence objects and their relationships. Rather than sharing isolated IP addresses inside spreadsheets, STIX connects indicators, observed behaviors, target contexts, mitigations, and provenance metadata in a coherent graph.

Trusted Automated Exchange of Indicator Information (TAXII) defines an HTTPS-based RESTful application protocol specifically for transporting STIX bundles between servers and clients. TAXII organizes exchanges into collections and channels with authentication, authorization, and polling or subscription controls. Together, STIX and TAXII let an ISAC, vendor, or internal security platform exchange vetted intelligence reliably without custom brittle parsers for each partner.

### Information sharing communities and Traffic Light Protocol (TLP)

No single organization observes every emerging threat first. Participating in sector-based ISACs, Information Sharing and Analysis Organizations (ISAOs), vendor trust groups, and government advisories spreads early warning across peers facing similar regulatory and operational realities. Effective sharing requires strong governance: sanitize internal hostnames and customer data before external release, obtain legal and privacy sign-off, and apply standardized handling restrictions.

The FIRST Traffic Light Protocol (TLP 2.0) governs who may receive shared information using four clear designations: `TLP:RED` restricts access strictly to the named individual participants in the specific exchange; `TLP:AMBER` limits sharing to the recipient organization and its clients on a need-to-know basis (with `TLP:AMBER+STRICT` restricting further to the recipient organization alone); `TLP:GREEN` permits sharing within the broader community or sector peers while prohibiting public posting; and `TLP:CLEAR` allows unrestricted public disclosure when copyright permits. Respecting TLP markings protects source trust and prevents legal or reputational damage.

### Comparison of threat intelligence tiers and exchange components

| Element | Primary audience or role | Typical content | Shelf life and governance |
|---|---|---|---|
| Strategic intelligence | Board, CISO, risk leadership | Sector risk trends, regulatory and business impact | Months to years; quarterly review |
| Operational intelligence | IR leads, architecture, detection teams | Campaign patterns, target profiles, control priorities | Weeks to months; tied to active assessments |
| Tactical intelligence | SOC, SIEM, proxy, endpoint controls | Context-rich indicators, hashes, domains, IPs | Hours to days; automated TTL expiry required |
| STIX (version 2.1 JSON) | Data representation schema | Structured objects, relationships, confidence, labels | Vendor-neutral standard for automated ingestion |
| TAXII (version 2.1 HTTPS) | Transport protocol | Authenticated API collections exchanging STIX bundles | Enforces access control and polling cadence |

## How it works in practice

The energy utility replaces direct firewall auto-blocking with a STIX/TAXII ingestion pipeline that scores feed confidence, checks shared-infrastructure allowlists, applies `TLP` handling tags, and expires indicators automatically.

Below is a sanitized STIX 2.1 JSON bundle illustrating how a vetted defensive indicator carries explicit valid-until timestamps, confidence scoring, handling markings, and a linked mitigation note rather than arriving as a bare IP address:

```json
{
  "type": "bundle",
  "id": "bundle--c0e6c7b4-8a1f-4e82-9a10-2b3d4e5f6a70",
  "objects": [
    {
      "type": "marking-definition",
      "spec_version": "2.1",
      "id": "marking-definition--f88d31f6-486f-44da-b317-01333bde0b82",
      "name": "TLP:AMBER",
      "definition_type": "tlp",
      "definition": { "tlp": "amber" }
    },
    {
      "type": "indicator",
      "spec_version": "2.1",
      "id": "indicator--12a3b4c5-d6e7-4f80-9a1b-2c3d4e5f6071",
      "created": "2026-12-22T09:00:00Z",
      "modified": "2026-12-22T09:00:00Z",
      "name": "Suspicious external callback domain",
      "description": "Shared via sector ISAC following confirmed phishing campaign",
      "pattern": "[domain-name:value = 'untrusted-example.invalid']",
      "pattern_type": "stix",
      "valid_from": "2026-12-22T09:00:00Z",
      "valid_until": "2027-01-05T09:00:00Z",
      "confidence": 80,
      "object_marking_refs": ["marking-definition--f88d31f6-486f-44da-b317-01333bde0b82"]
    }
  ]
}
```

Next, before pushing any incoming TAXII indicator into active blocking controls, the utility enforces a tiered policy configuration:

```yaml
ti_ingestion_policy:
  source_name: energy-sector-isac
  transport: taxii-2.1-https
  require_tls_verify: true
  default_action: monitor_only
  auto_block_requirements:
    min_confidence: 85
    allowed_types: ["file-hash", "domain-name"]
    exclude_shared_cdn_and_cloud_ips: true
    max_ttl_days: 14
    require_change_safelist_check: true
  handling_rules:
    tlp_red: "restrict-to-ir-named-leads"
    tlp_amber_strict: "internal-security-only-no-vendor-forwarding"
    tlp_amber: "internal-and-contracted-mssp-only"
    tlp_green: "sector-peers-no-public-posting"
```

After deploying this policy, raw indicators start in alert-only mode until confidence, safelist checks, and business-service collision checks pass. Quarterly feedback sessions retire feeds that generate zero unique detections or high false-positive rates, lowering licensing costs while improving alert quality.

:::predict A partner shares an indicator marked TLP:AMBER through the approved sector community. Your team wants to place it in a public customer bulletin, while a second analyst notes that the indicator is four months old and has no confidence or expiry field. What should happen first?
Keep the indicator within the sharing boundaries associated with its marking and confirm the community’s handling rules before wider distribution. Separately assess its age, source, confidence, context, and current relevance against your own telemetry. The marking does not establish that the indicator is accurate or current, and the missing expiry does not authorize public release. Ask the originating partner for context through the approved channel, record the assessment, and create an audience-appropriate internal product. Share externally only after the authorized owner confirms both handling permission and value.
:::

```oca-lab
{
  "id": "securityx-43-partner-indicator-handling",
  "type": "branch",
  "title": "Assess and share partner intelligence",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "A sector partner sends an indicator marked TLP:AMBER. It is four months old and includes no confidence or expiry field. A local proxy record from yesterday contains the same value. What should the analyst do first?",
      "choices": [
        {
          "label": "Publish the indicator publicly because local telemetry confirms it appeared once.",
          "verdict": "avoid",
          "outcome": "A single observation does not remove sharing limits or establish current meaning",
          "explain": "The partner's marking still governs handling, and one proxy match does not establish confidence, context, or continued relevance. Preserve the local event and assess it through approved internal channels."
        },
        {
          "label": "Keep the marking boundary, validate source context and local event details, and ask the partner for confidence and freshness information through the approved community channel.",
          "verdict": "best",
          "next": "share",
          "outcome": "Handling and analytic validity are checked separately",
          "explain": "The event is useful context, but its age and missing confidence require validation. The marking continues to constrain distribution while the team obtains context."
        }
      ]
    },
    "share": {
      "prompt": "The partner confirms the indicator remains under review and permits sharing with named community members only. Your own proxy event is confirmed as a match, but no other source has corroborated it. What product is appropriate?",
      "choices": [
        {
          "label": "Describe the indicator as a confirmed campaign signature in a public bulletin and omit the partner attribution.",
          "verdict": "avoid",
          "outcome": "The claim exceeds the evidence and breaks the agreed audience boundary",
          "explain": "One local match and a partner review do not establish a campaign. Removing attribution does not cancel the sharing restriction or improve confidence."
        },
        {
          "label": "Send a restricted internal note to authorized community recipients with the source, timestamp, match context, uncertainty, and handling marking.",
          "verdict": "best",
          "outcome": "Recipients receive useful evidence with its limits",
          "explain": "The report communicates the observed match without presenting it as confirmed broad activity. It respects the partner's sharing condition and gives recipients enough context to assess relevance."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Feeding unvetted external IP indicators straight into inline firewall blocklists, risking outages when shared cloud, CDN, or partner infrastructure overlaps. Score confidence and check business safelists before blocking.
- Treating threat indicators as permanent rules with no expiration date. Because infrastructure changes rapidly, enforce time-to-live (TTL) expiration and regular revalidation.
- Confusing STIX and TAXII roles. Remember that STIX defines the structured JSON data representation, while TAXII provides the HTTPS transport service.
- Skipping the planning and feedback stages of the intelligence lifecycle. Without PIRs and consumer feedback, teams buy overlapping feeds that fail to answer real risk questions.
- Sharing internal incident data externally without legal review, customer-data sanitization, or explicit TLP markings. One careless disclosure can erode partner trust and violate privacy obligations.
- Treating high-volume feed counts as proof of program maturity. Measure value by prevented incidents, updated detections, and informed risk decisions.
:::

:::exam-lens Exam focus
- Sequence and explain the six stages of the threat intelligence lifecycle, especially Priority Intelligence Requirements and feedback loops.
- Match strategic, operational, and tactical intelligence products to their appropriate stakeholders and decision horizons.
- Distinguish STIX (structured representation) from TAXII (automated transport protocol) in threat exchange architectures.
- Apply TLP 2.0 handling labels accurately (`TLP:RED`, `TLP:AMBER`, `TLP:AMBER+STRICT`, `TLP:GREEN`, `TLP:CLEAR`) when sharing across partners, MSSPs, and communities.
- Evaluate governance controls for external feeds and ISAC participation, including source reliability, sanitization, confidence thresholds, safelists, and indicator expiration.
:::

## Summary

- Threat intelligence turns raw internal and external observations into actionable decisions through planning, collection, processing, analysis, dissemination, and feedback.
- Strategic, operational, and tactical outputs serve executives, defense architects, and SOC automation respectively.
- STIX provides a machine-readable JSON schema for structured relationships, while TAXII transports STIX bundles over authenticated HTTPS APIs.
- Sector ISACs and sharing groups multiply early warning when governed by legal vetting, sanitization, and strict TLP 2.0 handling designations.
- Require confidence scoring, safelist validation, and automatic expiration before promoting tactical indicators to blocking controls.
