---
id: cissp-l-1.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.4]
lang: en
title: "Legal, regulatory and compliance issues: privacy, breaches, intellectual property, transborder data"
summary: "The legal issues a CISSP must recognize: privacy laws such as GDPR, breach notification, intellectual property, licensing, import and export rules, and data crossing borders."
origin: ai-draft
sources:
  - url: https://commission.europa.eu/law/law-topic/data-protection_en
    title: "Data protection (European Commission)"
    checked: 2026-11-23
    expect: ["data protection"]
  - url: https://www.nist.gov/privacy-framework
    title: "Privacy Framework (NIST)"
    checked: 2026-11-23
    expect: ["privacy framework"]
  - url: https://csrc.nist.gov/glossary/term/personally_identifiable_information
    title: "Personally identifiable information (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["personally identifiable information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company headquartered in Canada runs its customer support platform in Ireland, stores backups in the United States and sells to retail clients in Germany and Brazil. A former engineer leaves for a competitor and takes source code. At the same time a misconfigured storage bucket exposes customer contact details. The general counsel asks the security manager three questions in one meeting: which laws apply, whom must the company notify and by when, and how do we protect our own intellectual property. The manager's job is not to give legal advice but to map obligations, involve counsel and make sure the controls and procedures satisfy them.
:::

## What you need to know

### Why a holistic view

Information security obligations come from several directions at once: criminal and civil law, privacy and data protection law, sector rules, contracts, and industry standards. Laws apply by location of the organization, the data subject, the data or the service. A holistic view means you identify all of these together and resolve conflicts with legal counsel, instead of treating each country or rule in isolation. A CISSP is expected to know the concepts and to recognize when to call a lawyer, not to interpret statutes.

### Legal systems

| System | Core idea | Examples |
|---|---|---|
| Civil (code) law | Written statutes are the main source; judges apply codes | Most of continental Europe, Latin America |
| Common law | Precedent from court decisions shapes the law | United States, United Kingdom, Canada (outside Quebec) |
| Religious law | Rules derive from religious texts | Several Middle Eastern countries |
| Customary law | Local tradition recognized as law | Parts of Africa and Asia |
| Mixed systems | Combination of the above | Many countries |

Within common law countries, law is further grouped into criminal (the state prosecutes, proof beyond reasonable doubt), civil (private parties, balance of probabilities) and administrative or regulatory law (agencies enforce rules).

### Computer crime and cross-border cooperation

Computer misuse laws exist in almost every country. The Council of Europe Budapest Convention on Cybercrime is the main international treaty to align offences and speed cooperation. Cross-border investigations still depend on mutual legal assistance, so evidence collection can be slow. Attribution and jurisdiction are hard when an attacker, a victim and a server sit in three countries.

### Intellectual property

| Type | Protects | Notes |
|---|---|---|
| Copyright | Original expression, including source code | Automatic on creation in most countries |
| Patent | Inventions, for a limited time | Requires application and disclosure |
| Trademark | Names, logos and marks used in trade | Registered and renewed |
| Trade secret | Confidential business information | Protected only while kept secret, so access control and agreements matter |
| Licensing | Rights to use someone else's IP | Includes open source licenses and software license terms |

For security managers, trade secrets and copyright drive most controls: confidentiality agreements, data loss prevention, monitoring of departing staff, and license compliance audits to avoid piracy claims.

### Privacy and data protection

Privacy law governs personal data, also called personally identifiable information (PII) or personal data. Key ideas shared by many regimes:

- Lawful, fair and transparent processing with a stated purpose.
- Data minimization and limited retention.
- Rights of individuals such as access and correction.
- Security of processing and breach notification duties.
- Restrictions on moving data to other countries unless safeguards exist.

The General Data Protection Regulation (GDPR) in the European Union applies to organizations offering goods or services to people in the EU, even if the organization is elsewhere. Brazil's LGPD, California's CCPA and CPRA, and many other national laws follow similar patterns. HIPAA covers health data held by US covered entities and their business associates. PCI DSS is not law but a contractual industry standard for card data. SOX influences financial reporting controls in US listed companies.

### Cross-border data flows

Moving personal data between jurisdictions needs a lawful transfer mechanism, such as an adequacy decision, standard contractual clauses or binding corporate rules in the EU model. Data localization laws may require copies or processing inside a country. A security manager tracks where data is stored, processed and backed up, and who can access it from abroad.

### Breach notification

Many laws require notice to a regulator, to affected individuals or both, within a stated time. GDPR sets a 72-hour window to notify the supervisory authority after becoming aware of a personal data breach where the breach is likely to result in risk. Other laws set different clocks and thresholds. The practical lesson is to prepare: know the clocks, have a legal-led decision path and keep contact details for regulators ready.

### Contracts and industry standards

Contract terms bind the organization as strongly as some laws. Customer contracts may require specific controls, audit rights, breach notice within 24 hours or particular encryption. Industry standards like PCI DSS create duties through merchant agreements and carry fines from card brands.

## How it works in practice

### Building an obligations register

A simple register keeps the whole picture visible. For the Canadian company it might start like this.

| Obligation source | Applies because | Key duties | Owner | Control or evidence |
|---|---|---|---|---|
| GDPR | Customers and data subjects in Germany and Ireland | Lawful basis, 72-hour regulator notice, transfer safeguards | DPO | Records of processing, breach runbook, SCCs on file |
| LGPD | Brazilian customers | Rights handling, incident notice | DPO | Request tracking, notice template |
| PIPEDA and provincial law | Canadian headquarters | Safeguards, breach records | Privacy officer | Breach log |
| Customer contracts | Retail clients | Encryption, 24-hour notice | Account security lead | Evidence packs |
| Trade secret law | Source code | Reasonable secrecy measures | Engineering director | NDAs, repo access reviews, DLP |

### Applying the register to the two events

For the departing engineer, preserve evidence (access logs, repository history, device images) under chain of custody, review the employment agreement and NDA, and let counsel decide on civil action or a police report. For the exposed bucket, scope the data, decide with counsel who must be told in which country and by when, fix the configuration, and document the decision. The manager's output is a timeline and a set of facts, not a legal opinion.

```
T+0h   Exposure discovered by scanner alert
T+1h   Bucket locked, snapshot of logs preserved
T+4h   Counsel and DPO engaged, data fields identified
T+24h  Scope: 18,000 contact records, EU residents present
T+48h  Decision: notify Irish authority; individual notice drafted
T+70h  Notification submitted (inside 72h clock)
```

:::predict Evidence: customer support operates in Ireland, backups sit in the United States, customers live in Germany and Brazil, and a storage exposure contains contact details. Who should determine notification duties and what should security do first?
The security manager should preserve the facts, identify the affected data and locations, contain the exposure, and promptly involve privacy counsel and the organization’s incident process. Counsel should determine applicable law, reporting thresholds, recipients, and deadlines from verified facts. The manager should not assume that the company’s headquarters alone decides which rules apply, or promise a notification time before the relevant obligations are checked. The same disciplined process helps distinguish a suspected exposure from confirmed access and supports accurate communications. Keep a timeline, record decisions, and coordinate notices through authorized owners so that affected people receive consistent and supportable information.
:::

```oca-lab
{
  "id": "cissp-104-privacy-branch",
  "type": "branch",
  "title": "Coordinate a cross-border exposure response",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A support bucket exposed customer contact details. The storage region and affected records are still being confirmed. What should the security manager do first?",
      "choices": [
        {
          "label": "Announce a fixed notification deadline based only on headquarters location.",
          "verdict": "avoid",
          "outcome": "The statement may be incomplete or inaccurate.",
          "explain": "Data, people, and service locations can affect applicable rules."
        },
        {
          "label": "Preserve the timeline, contain access, and involve privacy counsel with the confirmed facts.",
          "verdict": "best",
          "outcome": "Containment and legal assessment proceed from a reliable record.",
          "explain": "Facts and affected locations inform applicable duties.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Counsel confirms more than one jurisdiction may apply. How should the response team prepare notices?",
      "choices": [
        {
          "label": "Send the same unreviewed message to every customer and regulator immediately.",
          "verdict": "avoid",
          "outcome": "Recipients may receive unsupported or conflicting claims.",
          "explain": "Notification must match verified facts and legal requirements."
        },
        {
          "label": "Use counsel-approved obligations and verified incident facts to coordinate notices through authorized owners.",
          "verdict": "best",
          "outcome": "Communications can be accurate and consistent.",
          "explain": "Recipients and timing should follow the applicable requirements."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Giving legal advice.** Describe facts and obligations, route interpretation to counsel.
- **Assuming one country's law applies.** Data subject location, service location and contracts can bring several laws into play.
- **Overlooking contracts.** A customer clause can be stricter than the law.
- **Forgetting intellectual property controls.** Departing staff and contractors take trade secrets unless access ends promptly and agreements exist.
- **Missing the breach clock.** Start timing when you become aware, and prepare the notice template in advance.
- **Ignoring backups and vendors in data maps.** Data copies in other countries create transfer duties.
:::

:::exam-lens Exam focus
- Identify which type of law or legal system a scenario involves and who enforces it.
- Match intellectual property types to what they protect and the controls needed.
- Recognize privacy principles, cross-border transfer restrictions and breach notification duties.
- Distinguish laws from industry standards and contract obligations such as PCI DSS.
- Choose the answer that involves legal counsel, preserves evidence and documents decisions.
:::

## Summary

- Obligations come from criminal, civil and administrative law, privacy rules, contracts and industry standards.
- Know the main legal systems and that cross-border investigations rely on cooperation.
- Intellectual property types need different protections, with trade secrets depending on active secrecy.
- Privacy laws share principles: purpose, minimization, rights, security and notification.
- Cross-border transfers need an approved mechanism and a data location map.
- Keep an obligations register, involve counsel and track notification deadlines.
