---
id: cissp-l-1.10
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.10]
lang: en
title: "Threat modeling: STRIDE, PASTA, attack trees and when to model"
summary: "What threat modeling is, the main methods and how a design review turns threats into requirements."
origin: ai-draft
sources:
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Threat_Modeling_Cheat_Sheet.html
    title: "Threat Modeling Cheat Sheet (OWASP)"
    checked: 2026-11-23
    expect: ["threat modeling", "stride"]
  - url: https://owasp.org/www-community/Threat_Modeling
    title: "Threat Modeling (OWASP Community)"
    checked: 2026-11-23
    expect: ["threat modeling"]
  - url: https://csrc.nist.gov/glossary/term/threat_modeling
    title: "Threat modeling (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["threat model"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fintech team is about to start building a mobile app that lets customers link bank accounts and move money. The product owner asks for a security review "before launch". The security manager proposes something earlier: a one-day threat modeling workshop during design, when changing the architecture still costs little. Developers are doubtful, because they assume modeling means long documents. The manager must show how a small, structured session finds real problems, produces a short list of actions and keeps the model up to date.
:::

## What you need to know

### What threat modeling is

Threat modeling is a structured way to identify what can go wrong with a system, decide what matters and plan defenses. It works best early, when design choices are still open. It is not a replacement for testing but it finds design flaws that testing often misses.

Four questions are widely used, for example in OWASP guidance:

1. What are we working on?
2. What can go wrong?
3. What are we going to do about it?
4. Did we do a good enough job?

### Step one: describe the system

Draw a data flow diagram (DFD) that shows:

- **External entities**: users, partners, other systems.
- **Processes**: code that does work.
- **Data stores**: databases, files, queues.
- **Data flows**: how data moves between them.
- **Trust boundaries**: lines where the level of trust changes, such as between the internet and the application, or between the app and the database. Most attacks cross a trust boundary.

Add assets (what an attacker wants) and entry points (where input enters).

### Step two: find threats

Several methods help structure the search.

| Method | Idea | Strength |
|---|---|---|
| STRIDE | Walk each element and ask about Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation of privilege | Easy checklist for developers |
| PASTA | Process for Attack Simulation and Threat Analysis, seven stages from business objectives to risk-centric analysis | Ties threats to business impact |
| DREAD | Rating scheme (damage, reproducibility, exploitability, affected users, discoverability) | Simple scoring, now considered subjective and less used |
| Attack trees | Root goal at the top, branches show ways to reach it | Shows paths and cheapest attacks |
| LINDDUN | Privacy-focused threat categories | Finds privacy threats |
| VAST | Scales modeling across large agile organizations | Fits automation |

STRIDE maps to security properties.

| STRIDE threat | Violated property | Typical mitigation |
|---|---|---|
| Spoofing | Authentication | Strong authentication, mutual TLS |
| Tampering | Integrity | Signing, hashing, input validation, access controls |
| Repudiation | Nonrepudiation | Audit logs, signatures |
| Information disclosure | Confidentiality | Encryption, access control, minimization |
| Denial of service | Availability | Rate limiting, redundancy, quotas |
| Elevation of privilege | Authorization | Least privilege, checks on the server side |

### Step three: decide what to do

For each credible threat pick a response: mitigate, transfer, avoid or accept, as in general risk management. Rank by risk, and turn the top ones into backlog items with owners. Mitigations can be design changes, code changes or operational controls.

### Step four: verify

Check that mitigations were built, test them and revisit the model when the design changes. Treat the model as a living document stored with the code or design.

### Related ideas

- **Attack surface**: the sum of entry points and exposed functions. Reducing it reduces threats.
- **Threat intelligence** feeds the likelihood side. Knowing which actors target banks tells you which threats to prioritize.
- **Abuse cases** describe how a malicious user would misuse a feature, the opposite of a use case.
- **Threat modeling for supply chain, cloud and machine learning systems** extends the same steps with extra trust boundaries, such as third-party libraries or training data sources.
- **Decomposition** is the act of breaking the system into pieces and levels of detail. Start at a high level and zoom into risky parts.

### Who takes part

Architects, developers, testers, operations and product owners. Security facilitates. The people who built the design know where it is fragile. A short, regular session with the whole team beats a long document written by one person.

## How it works in practice

### Modeling the fintech app

Elements and trust boundaries are listed in a short table.

| Element | Type | Boundary crossed |
|---|---|---|
| Mobile app | Process, runs on user device | Device to internet |
| API gateway | Process | Internet to backend |
| Account linking service | Process | Backend to bank partner API |
| Token vault | Data store | Backend internal |
| Transaction ledger | Data store | Backend internal |

Apply STRIDE to the flow "mobile app to API gateway to linking service".

| Threat | Finding | Mitigation | Priority |
|---|---|---|---|
| Spoofing | Attacker replays a stolen session token from another device | Bind tokens to device, short lifetime, step-up authentication for transfers | High |
| Tampering | Transfer amount changed in transit by a malicious proxy | TLS with certificate validation, server-side recalculation | High |
| Repudiation | User denies a transfer | Signed transaction confirmation, immutable audit log | Medium |
| Information disclosure | Bank tokens in app logs | Never log tokens, secrets scanning in CI | High |
| Denial of service | Login endpoint flooded | Rate limits, bot protection, scaling | Medium |
| Elevation of privilege | API trusts a role field from the client | Server derives role from the token, tested for object-level authorization | High |

### A simple attack tree

```
Goal: Move money from a victim account
 |-- Steal credentials
 |     |-- Phishing page
 |     |-- Malware on device
 |-- Hijack session
 |     |-- Steal token from logs
 |     |-- Replay token
 |-- Abuse API
       |-- Change account ID in request (object-level flaw)
       |-- Bypass transfer limit
```

The cheapest branch for an attacker is often a flaw in the API. That points to testing authorization first.

### Output and follow-up

Record each accepted risk with an owner. Create tickets for mitigations. Add tests for each high threat. Revisit when the design changes or a new feature touches a trust boundary. Keep the session short, around two hours for a feature and one day for a system.

:::predict Evidence: the mobile banking design has an external app, an identity service, a payment API, and a bank connection. The payment API accepts requests from the app and changes account balances. Which design boundary deserves a concrete review action first?
The team should map the app to payment API trust boundary, identify the balance change as a high impact operation, and verify that the server enforces authenticated identity, authorization for the specific account, and a valid transaction state. The diagram should show where data crosses from the customer device into services that hold authority. A client interface can guide a user, but it cannot be the final authority for a money movement. Record the expected checks as requirements and assign owners before implementation. Then revisit the model when the flow or service responsibilities change. A threat model is useful here because it turns a specific flow into testable design decisions instead of a broad request to “make the app secure.”
:::

```oca-lab
{
  "id": "cissp-110-model-branch",
  "type": "branch",
  "title": "Review a money movement flow",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The design shows a mobile app sending a transfer request to a payment API. The client supplies an account identifier and amount. What should the team verify at this trust boundary?",
      "choices": [
        {
          "label": "A client screen is enough because the user already signed in.",
          "verdict": "avoid",
          "outcome": "The design leaves an important check unverified.",
          "explain": "Client supplied data and controls need server validation."
        },
        {
          "label": "Require the service to authenticate the user and authorize the requested account before accepting a transfer.",
          "verdict": "best",
          "outcome": "The model names checks that belong on the service side.",
          "explain": "The boundary is where the service must enforce the decision.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The service checks identity and account access. What should the team record next?",
      "choices": [
        {
          "label": "Close the model because the API is behind a network boundary.",
          "verdict": "avoid",
          "outcome": "The business flow remains without a recorded review.",
          "explain": "A network boundary does not replace service level authorization."
        },
        {
          "label": "Document the expected authorization and transaction state checks as owned requirements.",
          "verdict": "best",
          "outcome": "The model becomes actionable and reviewable.",
          "explain": "Owners can implement and verify the design decisions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Modeling too late.** After release, changing the design is expensive.
- **Focusing on tools and diagrams rather than threats.** The goal is findings and actions.
- **Skipping trust boundaries.** Without them the analysis lacks structure.
- **Excluding the developers.** They know the real flows.
- **Never updating the model.** An outdated model gives false comfort.
- **Treating STRIDE categories as a score.** They list threat types, not severity.
:::

:::exam-lens Exam focus
- Match a described threat to the STRIDE category and its violated property.
- Know what PASTA, DREAD, attack trees and LINDDUN are for.
- Place threat modeling early in design and describe its inputs and outputs.
- Identify trust boundaries, entry points and assets on a diagram.
- Choose the mitigation that addresses the threat in the design, not a bolt-on afterthought.
:::

## Summary

- Threat modeling asks what we build, what can go wrong, what we do about it and whether it worked.
- Data flow diagrams with trust boundaries give structure.
- STRIDE, PASTA, attack trees and others provide methods to find threats.
- Rank threats by risk and turn them into actions with owners.
- Start early, involve builders and keep the model current.
- Mitigations map to the violated security property.
