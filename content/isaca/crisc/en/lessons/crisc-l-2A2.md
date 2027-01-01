---
id: crisc-l-2A2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2A2]
title: "Threat modeling and reading the threat landscape"
summary: "Shows how to model threats against a specific system or data flow, how to use adversary knowledge bases such as MITRE ATT&CK, and how to keep a threat landscape review tied to decisions."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect:
      - "threat modeling and threat landscape"
      - "evaluate threats, vulnerabilities, and risk to create information system risk scenarios"
  - url: https://csrc.nist.gov/pubs/sp/800/154/ipd
    title: "NIST SP 800-154 (Draft), Guide to Data-Centric System Threat Modeling"
    checked: 2027-01-01
    expect:
      - "threat modeling is a form of risk assessment that models aspects of the attack and defense sides of a particular logical entity"
      - "data-centric system threat modeling"
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2027-01-01
    expect:
      - "adversary tactics and techniques based on real-world observations"
  - url: https://csrc.nist.gov/glossary/term/threat_modeling
    title: "NIST Glossary: threat modeling"
    checked: 2027-01-01
    expect:
      - "a form of risk assessment that models aspects of the attack and defense sides of a logical entity"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Water Authority's portal threat model

Meridian Water Authority serves 380,000 households. It is launching a customer portal that lets residents view usage, update bank details, and report leaks through a mobile app. A penetration test of the staging site found two low severity issues and the project board treats that as assurance. The risk manager points out that the test looked at the application after it was built, and nobody has examined how the portal connects to the billing platform and the identity provider. The board asks for a threat model before the launch date is confirmed.

:::

## Threat modeling begins with scope and boundaries

NIST SP 800-154 treats threat modeling as a kind of risk assessment. It looks at how attackers and defenders behave around one specific logical entity, whether the subject is a single data item, an application, a host machine, a system, or a wider environment. That list is a warning against modeling "the organization" in one sitting. Choose a boundary you can draw and defend.

For Meridian, the logical entity is the portal and the data it touches: resident identity data, usage history, bank account details, and payment tokens. The model starts with a data flow diagram. Show where data enters, where it is stored, which services read it, and where it leaves for the billing platform. Mark each trust boundary where the level of control or trust changes.

Data-centric threat modeling starts from the data: ask which data would matter if disclosed, altered, or unavailable, then trace its paths.

## A worked model for the Meridian portal

Work through the portal in four steps.

1. Draw the data flows and mark trust boundaries. Include the mobile app, the API gateway, the portal database, the billing adapter, the identity provider, and the payment processor.
2. For each flow, ask what an attacker would try to do to the data. The common questions are spoofing, tampering, disclosure, denial, repudiation, and elevation of privilege.
3. Record the controls that already exist on the flow, such as token validation, encryption, rate limiting, or logging.
4. Turn each gap into a threat statement with an actor, a path, and a consequence, then decide whether to treat, monitor, or accept it.

The table shows a trimmed result for three flows.

| Flow | Threat | Existing control | Gap and decision |
|---|---|---|---|
| Resident app to API gateway | Stolen session token used from another device | Token expiry after 30 minutes | No device binding; add anomaly check on bank detail changes |
| Portal API to billing adapter | Injected request changes another resident's account | Input validation on account number | Adapter trusts caller identity; add signed request and audit log |
| Portal to payment processor | Card data intercepted in transit | TLS between services | Tokenization not confirmed; require vendor evidence before launch |

The penetration test found two low issues in the user interface. The model found a trust gap between the portal and the billing adapter that no scanner would report.

## Using ATT&CK to test the model against real adversary behavior

MITRE ATT&CK catalogs the tactics and techniques that adversaries use, drawn from observations of real activity. Its value to a threat model is not a longer checklist. It is a way to ask how a motivated actor would move through the paths already drawn. Start with the actor and the asset, then pick the techniques that fit the path. Do not start with every technique in the matrix.

For Meridian, three paths deserve attention. An attacker could obtain a resident's credentials through a phishing page that copies the portal login. An attacker could use a valid API token to enumerate account numbers if the gateway does not limit requests. An attacker could move from a compromised vendor account into the billing adapter if the vendor has remote access. Each path maps to techniques in ATT&CK and produces a question about telemetry: would the organization see the login from a new device, the enumeration pattern, or the vendor session?

The output is a short list of detection and control gaps. ATT&CK describes observed adversary behavior, and the organization still judges whether it is plausible for its sector and controls.

## The threat landscape is a filter, not a news feed

A threat landscape review collects what is happening outside the organization: campaigns against the sector, new exploitation of products in use, changes in supplier risk, and credible reports about adversary groups. The review is only useful if it filters for relevance. A water utility with no public web applications does not need a briefing on web shell techniques unless its suppliers run web applications for it.

Build the filter from the organization's own facts: technologies and versions in use, suppliers with data or access, applicable geographies and regulators, and threats already seen in incident records. Read external reporting against those facts. A report that matches the technology but describes an actor with no interest in the sector is a lower priority than one that matches both.

Set a review cadence and trigger reviews when something changes: a new service, a merger, a major vendor change, or an incident in the sector. Record the date, sources, and assumptions.

## From model to risk scenarios and decisions

A threat model produces more than a diagram. It produces threat statements that can become risk scenarios. A scenario adds the business process, the likely consequence, and the estimate of frequency and impact. The model gives the path; the scenario gives the decision context.

Keep the two artifacts linked. When a new control is implemented, the threat statement records that the path is blocked or monitored. When the architecture changes, the model is revisited before the change is approved. The risk register entry can then cite the model version and the threats it covers.

NIST SP 800-154 treats threat modeling as part of risk assessment, not as a replacement for it. A model that never reaches a rating, a control choice, or a monitoring plan has stopped short.

## Common failures in threat modeling

The first failure is scope creep. A team tries to model every system and produces a diagram nobody reviews. Pick one service, one data flow, or one change.

The second failure is treating the model as a one-time deliverable. A model describes an architecture at a point in time. When a new partner API or cloud service appears, the trust boundaries change and the old model misleads.

The third failure is confusing the model with a penetration test or a vulnerability scan. Those activities look for weaknesses that exist now. The model looks at how an actor could combine weaknesses and legitimate functions into a path. A model that lives in a consultant's slide deck will not be updated, so assign it to the team that owns the service.

:::predict A team builds a threat model by listing every technique in an adversary knowledge base and marking each one as applicable. The model is 90 pages long, and no control decision has changed. What went wrong?

The team treated the knowledge base as a checklist instead of a reference. ATT&CK describes observed adversary tactics and techniques; it does not say which apply to a specific system. A useful model starts from the system's data flows and trust boundaries, then uses the knowledge base to test plausible paths. The team should cut the list to the paths that match its architecture and ask what controls or monitoring would detect them.

:::

:::exam-lens Separating threat modeling from scans and tests

Threat modeling is not vulnerability scanning, penetration testing, or generic risk assessment, and this objective turns on keeping those practices distinct. A scenario may describe a system design review, a threat landscape briefing, or a model that has gone stale. The method is to define the entity, map data flows and trust boundaries, use adversary knowledge to test plausible paths, and update the model when the environment changes. Common confusions include treating a threat as a vulnerability, treating ATT&CK as a control framework, and assuming a penetration test is a threat model. Another confusion is filtering the threat landscape by sector headline instead of by the organization's own technology and exposure.

:::

:::warning A model with no boundary

A threat model that tries to cover the whole enterprise produces a diagram that is too broad to challenge and too vague to update. Pick a logical entity with a clear owner and a clear set of data flows. If the diagram has no trust boundary, it cannot show where an attacker gains a foothold. If it has no owner, it will not be revised when the architecture changes.

:::

## Back to Meridian's launch review

The launch plan has four actions. The gateway adds an anomaly check for sessions from new devices and for bank-detail changes. It also limits account enumeration and alerts on unusual patterns. The billing adapter validates signed requests and keeps an audit log. The payment processor must provide tokenization evidence before the portal handles live card data.

The project board keeps the launch date only with these four conditions attached. The risk register names the model version, the gaps, and the owners responsible for addressing them.
