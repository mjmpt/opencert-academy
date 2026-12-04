---
id: sp8-l-5.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.3]
lang: en
title: "\"Third-party risk: vendor selection, agreements, monitoring and rules of engagement\""
summary: "How to choose suppliers safely, which contract types define obligations, how to keep watching vendors, and the limits you work within."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-24
    expect: ["testing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online learning platform wants to outsource customer support to a call center company in another country. The call center agents will see student names, emails and payment status. Procurement has a preferred supplier because it is the cheapest. The security team has two weeks to assess the supplier, agree on the right contract terms, and set up monitoring for the life of the contract. A year ago, a different vendor had a breach that exposed the platform's data, and nobody had the right to ask for its audit reports. Leadership wants to avoid a repeat.

## What you need to know

### Why third parties matter

Every supplier with access to your data or systems extends your attack surface. NIST SP 800-161 treats cybersecurity supply chain risk management as a discipline across the life of the relationship: before selection, in the contract, during operation and at exit. Regulators and customers usually hold you responsible for your vendors' failures with your data.

### Vendor assessment

- **Penetration testing**: ask for recent independent test results, or for permission to test what they host for you. SP 800-115 describes how security testing is planned and run.
- **Right-to-audit clause**: a contract term that lets you audit the vendor or request evidence. Without it, you depend on goodwill.
- **Evidence of internal audits**: the vendor's own audit reports and remediation tracking.
- **Independent assessments**: third-party audit reports or certifications that an independent auditor checked.
- **Supply chain analysis**: who are the vendor's own suppliers (fourth parties), and where is the data stored?

### Vendor selection

- **Due diligence**: research the vendor's security, finances, reputation, legal history and ability to deliver before signing.
- **Conflict of interest**: check that no one involved in the selection has a personal stake in the vendor.

### Agreement types

| Agreement | What it does | Typical use |
|---|---|---|
| Service-level agreement (SLA) | Measurable service targets and remedies | Uptime, response times, incident notice |
| Memorandum of agreement (MOA) | Formal agreement of responsibilities, often binding | Agencies or partners sharing a task |
| Memorandum of understanding (MOU) | Statement of shared intent, usually not legally binding | Early-stage cooperation |
| Master service agreement (MSA) | General terms for all future work | Long-term vendor relationship |
| Work order (WO) / statement of work (SOW) | Specific tasks, deliverables and schedule under an MSA | One project or service |
| Non-disclosure agreement (NDA) | Duty to keep information confidential | Before sharing details in due diligence |
| Business partners agreement (BPA) | Terms between business partners, such as profit and duties | Joint ventures, resellers |

### Vendor monitoring

Assessment at signing is not enough. Monitor through:

- Periodic **questionnaires** to update the vendor's security posture.
- Review of new audit reports each year.
- Security ratings and news of breaches.
- SLA reports, including incident notice times.
- Access reviews of any accounts the vendor holds in your systems.

### Rules of engagement

When you test or work with a vendor's environment, **rules of engagement** define what is allowed: scope, systems, times, methods, contacts and what to do if testing causes a problem. Testing a vendor's systems without written permission can be illegal, even if your data lives there.

### Tiering vendors by risk

Not every supplier needs the same depth of review. A sensible program sorts vendors into tiers by the data they handle, the access they hold and how critical their service is. A cleaning company with no system access gets a short questionnaire and an NDA. A cloud provider holding customer data gets the full assessment, an independent audit report, contract security terms and yearly review. A vendor whose outage would stop the business also needs an exit plan and, where possible, an alternative supplier. Tiering keeps the effort where the risk is, so the security team can review the vendors that matter properly instead of skimming all of them. Record the tier in the vendor inventory and review it when the scope of the service changes.

## How it works in practice

The security team's assessment and contract plan:

```text
Vendor: CallCo (support outsourcing)   Data: student PII, payment status (no card data)
Due diligence
  - Independent audit report (last 12 months): received, 2 exceptions noted
  - Pen test summary: received, critical findings closed
  - Questionnaire (120 questions): MFA for agents yes; DLP partial; clean desk yes
  - Fourth parties: telephony SaaS, CRM hosted in EU region
  - Conflict of interest check: none declared
Contract
  - NDA before sharing system details
  - MSA with security schedule: encryption, MFA, background checks, breach notice
    within 24 h, right to audit yearly, data return and deletion at exit
  - SOW: scope of support tasks, hours, staffing
  - SLA: answer 80% of calls in 60 s; security incident notice <= 24 h
Monitoring
  - Quarterly access review of agent accounts in our CRM
  - Annual questionnaire + new audit report
  - Alert if agent accounts log in from outside the agreed country
Exit
  - Disable all accounts on termination day; certificate of data deletion
```

### Comparing with the cheapest bid

The cheapest supplier refused a right-to-audit clause and had no independent report. The team does not block the choice alone. It records the risk in the register with the business owner, who decides to pay slightly more for the vendor that accepted the terms.

### Handling the old vendor lesson

The breach last year showed that without audit rights and breach notice terms, the platform learned about the incident from the news. Both are now standard terms in the security schedule for every vendor with access to personal data.

## Common pitfalls

- **Assessing once and never again.** Vendors change. Monitor through the contract term.
- **Signing without audit rights or breach notice terms.** You lose leverage when it matters.
- **Confusing MOU and MOA.** An MOU usually states intent. An MOA sets responsibilities more formally.
- **Ignoring fourth parties.** Your vendor's suppliers may hold your data too.
- **Testing a vendor's systems without written rules of engagement.** It may break the law and the contract.
- **Forgetting exit.** Plan data return, deletion and account removal from the start.

## Exam focus

- Choose vendor assessment methods: pen test evidence, right-to-audit, internal audit evidence, independent assessments, supply chain analysis.
- Explain due diligence and conflict of interest checks in vendor selection.
- Match agreement types to situations: SLA, MOA, MOU, MSA, SOW/WO, NDA, BPA.
- Describe ongoing vendor monitoring and questionnaires.
- Explain why rules of engagement are needed before testing.

## Summary

- Third parties extend your attack surface and your accountability.
- Assess vendors with evidence, not promises: audits, pen tests, independent reports.
- Due diligence and conflict of interest checks come before selection.
- Contracts define duties: SLA, MSA, SOW, NDA, MOA, MOU, BPA.
- Monitor vendors for the whole contract and plan the exit.
- Rules of engagement set the limits of any testing.
