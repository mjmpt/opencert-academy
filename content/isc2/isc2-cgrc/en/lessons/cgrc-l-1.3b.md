---
id: cgrc-l-1.3b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-1.3]
lang: en
title: "Privacy and security requirements: aligning both duty sets"
summary: "Privacy duties govern personal data across its lifecycle and affect individuals directly. Integrated catalogs help security and privacy share control language. Minimization, retention and rights handling are testable controls. Vendor processing needs contractual use limits and deletion proof. Trade offs require documented joint decisions by accountable owners."
origin: ai-draft
sources:
  - url: https://www.nist.gov/privacy-framework
    title: "Privacy Framework (NIST)"
    checked: 2026-12-10
    expect: ["privacy framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "SP 800-122, Guide to Protecting the Confidentiality of Personally Identifiable Information (NIST)"
    checked: 2026-12-10
    expect: ["personally identifiable information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An online learning provider wants to add proctoring software that records faces, screens and room audio during exams. Marketing promises fraud prevention. Students fear constant surveillance. The security team proposes encryption and access controls. The privacy lead asks about lawful purpose, notice, retention of recordings and deletion rights. Neither set of controls alone resolves the case. The provider needs one requirement set where security measures also respect privacy duties.
:::

## What you need to know

### Security and privacy requirements overlap but are not identical

Security requirements protect systems and information from unauthorized access, change and loss. Privacy requirements govern personal information across collection, use, sharing, retention and disposal, including effects on individuals. Many controls serve both goals, such as access limitation and logging. Some requirements pull apart, such as detailed monitoring for security versus minimization for privacy. CGRC work states both duty sets explicitly so trade offs become decisions instead of silent defaults.

SP 800-53 Rev. 5 integrates privacy controls into the same catalog used for security, which helps programs avoid parallel control universes. The NIST Privacy Framework adds governance and communication outcomes for personal data actions. Use those structures to ask consistent questions: what personal data, for what purpose, under whose authority, shared with whom, kept how long and protected how strongly. A requirement register that cannot answer those questions is incomplete for privacy bearing systems.

### Purposes, minimization and retention as controls

Purpose specification limits collection to stated goals. Minimization keeps personal data to what those goals require. Retention schedules delete or de identify data when purposes end. Each principle translates into testable controls: data inventories, collection forms limited to approved fields, masking in lower environments and disposal certificates. Exam scenarios reward those concrete mechanisms over general promises to respect privacy.

Rights handling turns principles into operations. People may request access, correction, deletion or explanations depending on applicable law and contract. Processes need intake channels, identity verification, timelines, escalation and records. Security controls support rights handling through authentication and audit trails, while privacy owners set the rules. Plan rights operations before launch. Improvised handling after complaints creates legal exposure and inconsistent answers.

### Third parties and shared duties

Proctoring software introduces a vendor that processes biometric and behavioral data. Due diligence must cover subprocessors, retention by the vendor, training or model use restrictions and breach notification duties. Contracts should prohibit secondary use beyond the contracted purpose and require return or deletion at exit. Shared responsibility matrices help only when duties are specific, monitored and tied to evidence. A vendor logo in a proposal proves nothing about data handling.

Privacy impact assessment is the disciplined way to surface these issues before procurement. It maps data flows, assesses necessity and proportionality, identifies risks to individuals and records mitigations. For CGRC candidates, the assessment is also evidence that governance worked. File it with the authorization or compliance package and revisit it when features, vendors or purposes change.

### Proctoring: security that respects privacy duties

Proctoring software concentrates the security and privacy tension in one purchase. The security view wants rich signals: faces, screens, room audio and behavioral logs to detect fraud. The privacy view asks whether each signal is necessary, announced, retained briefly and deletable on request. Encryption and access controls, the security team proposal, protect whatever is collected without deciding whether collection itself is justified. A joint review must answer the collection question first.

Purpose and minimization work element by element. Screen recording during the exam may be necessary, while continuous room audio before and after may not be. Retention differs by element too: a flagged three minute clip under appeal has a different justification from a semester of full recordings kept just in case. Writing those distinctions into requirements turns a shouting match about surveillance into a configuration decision with owners and review dates.

Third parties decide whether the paper duties survive contact with operations. Vendor limits on use, sharing, subprocessors and deletion, backed by audit rights, belong in the contract before deployment. Without them, recordings collected for exam integrity can drift into product training or support browsing. The exam treats vendor reuse of personal data as a privacy failure even when the tool itself was encrypted and access controlled.

Objective 1.3 decision pattern: derive applicability from data type, sector, jurisdiction and contract before spending effort, then rank duties by legal, contractual and voluntary force. Crosswalks show overlap, never equivalence, so mark partial coverage and test the deltas. Privacy and security requirements get stated together with trade offs named, because encryption alone never answers purpose, minimization or retention questions. Version the applicability record and list its change triggers on the cover.

## How it works in practice

Run the proctoring decision as a joint security and privacy review.

1. Inventory every personal data element collected by the proctoring flow.
2. State purpose, lawful basis route and necessity for each element, and cut elements that fail the test.
3. Set retention periods, student notice content and rights handling procedures.
4. Contract vendor limits on use, sharing, subprocessors and deletion, with audit rights.
5. Approve a reduced configuration with mitigations, or reject features that proportionality cannot justify.

```text
PRIVACY REQUIREMENT SET (excerpt)
Data elements: Face image, screen capture, room audio, exam responses
Purpose: Identity verification and exam integrity during proctored test
Excluded: Continuous room scan before and after test (not necessary)
Retention: Recordings 30 days, then verified deletion
Access: Proctor staff role only, logged, no instructor bulk export
Vendor terms: No secondary use, listed subprocessors, deletion at exit
Review: Privacy impact assessment renewed on feature change
```

Run the proctoring decision as an inventory exercise. List every personal data element, state the purpose and necessity for each, and cut elements that fail the test before discussing safeguards. Set retention periods, student notice content and rights handling, then contract vendor limits with deletion proof. Approve a reduced configuration with mitigations, or reject features that proportionality cannot justify. The order matters: minimize first, protect second, sign third.

### Comparison

| Duty | Security view | Privacy view |
| --- | --- | --- |
| Collect | Gather enough signals to detect fraud | Collect only what the purpose needs |
| Monitor | Log activity for investigation | Limit scope, announce monitoring, retain briefly |
| Share | Give support teams access | Share on need to know with purpose recorded |
| Delete | Protect backups from tampering | Erase on schedule and prove disposal |

The comparison table is the negotiation agenda. Collect, monitor, share and delete each have a security pull toward more data and a privacy pull toward less. Strong CGRC answers name both pulls and resolve each row with a documented configuration, not with seniority. When a stem offers only encryption or only a consent banner, it is offering half a requirement set. Choose the option that states both duty sets and the trade off chosen.

:::warning Common pitfalls
- Buying security tools first and asking privacy questions after signature. Assess impact before procurement.
- Keeping recordings indefinitely because storage is cheap. Retention needs a purpose and an end date.
- Letting vendors reuse customer personal data for product training without explicit permission.
- Treating consent banners as a complete privacy program. Rights handling and minimization still apply.
- Resolving security versus privacy tension by seniority instead of documented risk decision.
:::

:::exam-lens Exam focus
- State security and privacy requirements together and name trade offs.
- Apply purpose, minimization, retention and rights mechanisms concretely.
- Assess third parties for data use limits, subprocessors and deletion duties.
- Use impact assessment results as governance evidence in the package.
:::

## Summary

- Privacy duties govern personal data across its lifecycle and affect individuals directly.
- Integrated catalogs help security and privacy share control language.
- Minimization, retention and rights handling are testable controls.
- Vendor processing needs contractual use limits and deletion proof.
- Trade offs require documented joint decisions by accountable owners.

:::predict A proctoring service records face, screen and room audio. Encryption is planned, but purpose, notice, retention and deletion are undecided. Which review is needed before deployment?
Conduct a joint privacy and security assessment covering purpose, necessity, notice, access, retention, deletion, vendor terms and safeguards before deciding whether the processing is justified.
:::

```oca-lab
{
  "id": "cgrc-privacy-proctoring-review",
  "title": "Proctoring privacy review",
  "type": "branch",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A vendor proposes recording faces, screens and room audio during remote assessments. What should happen before procurement approval?",
      "choices": [
        {
          "label": "Assess purpose, necessity, notice, access, retention and deletion with privacy and security owners.",
          "verdict": "best",
          "next": "govern",
          "outcome": "The reviewers can challenge unnecessary collection before signing.",
          "explain": "Protection controls do not establish that collection is justified or proportionate."
        },
        {
          "label": "Treat encryption as sufficient approval for collection.",
          "verdict": "avoid",
          "outcome": "The need to collect room audio remains unexamined.",
          "explain": "Encryption does not resolve purpose, minimization or retention duties."
        }
      ]
    },
    "govern": {
      "prompt": "The institution permits recording for a limited review period. What evidence should the vendor provide?",
      "choices": [
        {
          "label": "Contractual use limits, access terms and verifiable deletion evidence.",
          "verdict": "best",
          "outcome": "The institution can check compliance with the agreed retention period.",
          "explain": "Specific terms and evidence make vendor processing reviewable."
        },
        {
          "label": "A general assurance that recordings are handled responsibly.",
          "verdict": "avoid",
          "outcome": "The assurance gives no way to confirm deletion.",
          "explain": "A broad assurance cannot establish actual handling or deletion."
        }
      ]
    }
  }
}
```
