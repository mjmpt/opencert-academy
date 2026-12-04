---
id: sp8-l-5.5
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.5]
lang: en
title: "\"Audits and assessments: data gathering, engagement types, penetration testing and frameworks\""
summary: "How audits are scoped and run, internal versus external assessments, penetration test types and reconnaissance, and reference models such as MITRE ATT&CK."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-24
    expect: ["testing"]
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-24
    expect: ["ATT&CK"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A payment software company sells to banks. Its largest customer requires an independent audit report every year and an annual penetration test. The board's audit committee also wants an internal self-assessment before the external auditors arrive, so there are no surprises. The security manager must plan all three: the internal assessment, the external audit, and a penetration test whose scope and type fit the customer's requirement, without disrupting production during the busy end-of-year period.

## What you need to know

### Why audits and assessments

Audits and assessments give independent evidence that controls exist and work. Customers, regulators and boards rely on them because they cannot check everything themselves. NIST SP 800-115 describes the planning, techniques and reporting of security testing and assessment.

### Attestation

An **attestation** is a formal statement that something is true. Management may attest that controls are in place. An independent auditor may attest to management's description after testing. The value of an attestation depends on who makes it and how much testing supports it.

### Internal assessments

- **Compliance assessments**: checking controls against a policy, standard or regulation.
- **Audit committee**: a board committee that oversees internal and external audits and follows up on findings.
- **Self-assessments**: teams review their own controls with a checklist or questionnaire. Cheap and frequent, but less independent.

### External assessments

- **Regulatory** audits and **examinations**: carried out by or for a regulator.
- **Assessments** by consultants: may be advisory rather than formal.
- **Independent third-party audit**: an outside auditor tests controls and issues a report that customers can rely on.

### Data gathering

Auditors collect evidence through interviews, document review, observation, sampling of records (such as access requests), and technical testing. Evidence should be traceable: what was tested, when, by whom, and the result.

### Penetration testing

A penetration test simulates an attack to find exploitable weaknesses.

- **Physical**: testing doors, badges and reception procedures.
- **Offensive**: red team style, attacking to reach goals.
- **Defensive**: blue team view, testing detection and response.
- **Integrated**: combining offensive and defensive teams, often called purple teaming, so findings improve defenses directly.

By knowledge given to the testers:

| Environment | Testers know | Pros | Cons |
|---|---|---|---|
| Known (white box) | Full details, credentials, diagrams | Thorough, efficient | Less like a real outsider |
| Partially known (gray box) | Some details, such as a user account | Balances realism and depth | Scope must be clear |
| Unknown (black box) | Nothing beyond the target name | Realistic outsider view | Slower, may miss deep issues |

### Reconnaissance

- **Passive reconnaissance**: gathering information without touching the target's systems: public records, DNS data, job ads, social media, certificate logs.
- **Active reconnaissance**: interacting with the target: port scans, banner grabbing, vulnerability scans. Detectable, and needs authorization.

### Frameworks for testing

**MITRE ATT&CK** is a knowledge base of adversary tactics and techniques based on real-world observations. Testers use it to plan realistic attack paths, and defenders use it to map which techniques they can detect. Reports that map findings to ATT&CK techniques are easier to act on.

### Rules of engagement

Every test needs written authorization: scope (in and out), dates and times, methods allowed, contacts, data handling, and stop conditions. SP 800-115 stresses planning and coordination before testing.

### Writing and using the report

An audit or test report is only useful if people act on it. A good report has an executive summary in plain language, a clear scope, the methods used, and findings rated by risk with evidence and a recommended fix. Each finding should be reproducible, so the owner can confirm it and later prove it is fixed. Management responds to each finding with an owner, an action and a due date. The audit committee tracks open findings until they close. Findings that repeat from year to year are a governance problem, not a technical one, and the committee should ask why the earlier fix did not hold.

### Timing and independence

Schedule assessments so that findings can be fixed before the formal audit, and keep testers independent from the teams they test. An internal auditor who reports to the audit committee, not to IT, can raise uncomfortable findings freely.

## How it works in practice

The security manager's annual plan:

```text
Q3  Internal self-assessment against customer control list (85 controls)
    Owners answer + attach evidence; internal audit samples 20 controls
    Result: 6 gaps -> remediation tickets, report to audit committee
Q4  Penetration test (external firm)
    Type: partially known; testers get 1 customer-level account and API docs
    Scope in: payment API, customer portal, VPN
    Scope out: production database direct access, third-party payment network
    Window: weekdays 20:00-06:00 UTC, no testing 15 Dec to 5 Jan
    Methods: active recon and exploitation; no DoS; no social engineering
    Stop condition: any sign of production data change -> halt, call contact
    Mapping: findings mapped to ATT&CK techniques
Q1  Independent third-party audit; evidence from Q3/Q4 reused where accepted
```

### Why partially known

The customer wants to know what an attacker with a stolen customer login could do. A partially known test with one account fits that question better than an unknown test that might spend days on reconnaissance, or a fully known test that does not reflect an attacker's view.

### Turning findings into action

The pen test report lists eleven findings. Each is mapped to an ATT&CK technique and to a control in the customer's list. Two are high: an API endpoint that returns other customers' data when an ID is changed, and a missing rate limit on login. Both are fixed and retested before the external audit.

## Common pitfalls

- **Testing without written authorization.** Even internal testers need signed rules of engagement.
- **Treating a self-assessment as independent.** Customers and regulators often require third-party evidence.
- **Choosing the test type without a question in mind.** Decide what you want to learn, then pick known, partially known or unknown.
- **Active reconnaissance against systems out of scope.** It may break contracts and laws.
- **Filing the report without retesting fixes.** Validation closes the loop.

## Exam focus

- Distinguish attestation, internal assessments and external audits.
- Explain the role of the audit committee and self-assessments.
- Choose penetration test types: physical, offensive, defensive, integrated; known, partially known, unknown.
- Compare passive and active reconnaissance.
- Explain how MITRE ATT&CK supports testing and reporting.

## Summary

- Audits and assessments provide evidence that controls work.
- Internal assessments prepare for external, independent audits.
- Pen tests vary by approach and by how much testers know.
- Passive recon does not touch the target. Active recon does and needs authorization.
- ATT&CK maps findings to real attacker techniques.
- Always test under written rules of engagement and retest fixes.
