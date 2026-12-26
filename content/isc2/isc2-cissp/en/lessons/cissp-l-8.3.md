---
id: cissp-l-8.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-8.3]
lang: en
title: "Assess the effectiveness of software security"
summary: "How to judge whether software security works: verification against standards such as OWASP ASVS, auditing and logging of changes, risk analysis and mitigation, and metrics that show improvement over time."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-application-security-verification-standard/
    title: "Application Security Verification Standard (OWASP ASVS)"
    checked: 2026-11-25
    expect: ["verification standard"]
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "SP 800-218, Secure Software Development Framework (SSDF) (NIST)"
    checked: 2026-11-25
    expect: ["secure software development framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A government agency outsources development of a citizen benefits portal. The supplier says the application is "secure by design" and passes its own scans. The agency's CISO is asked to sign off before launch. She does not want to rely on assurances. She needs evidence: which security requirements the portal meets, how changes to the code are controlled and recorded, which risks remain and who has accepted them. She also wants measures that will show, after launch, whether software security is improving or declining. This lesson covers how to assess the effectiveness of software security.
:::

## What you need to know

### Effectiveness, not activity

Running scanners and holding reviews are activities. Effectiveness means the software actually resists attacks and that weaknesses are found and fixed in time. An assessment looks for evidence that security requirements are met, that processes catch problems, and that remaining risk is understood and accepted by the right people.

### Verification against a standard

A **verification standard** turns "secure" into a list of testable requirements. The **OWASP Application Security Verification Standard (ASVS)** provides requirements for web applications and services, grouped by area such as authentication, session management, access control, input validation, cryptography, error handling and logging, and data protection. It defines **levels** of increasing rigor: the lowest for basic assurance, a middle level for most applications that handle sensitive data, and the highest for critical applications. An organization picks the level by risk and uses the requirements as acceptance criteria and as a test plan.

### Evidence sources

| Evidence | What it shows |
|---|---|
| Security requirements traceability | Each requirement is linked to design, code and tests |
| Test results (SAST, DAST, SCA, penetration test) | Known weaknesses found and their status |
| Code review records | Changes reviewed by qualified people |
| Threat models | Risks considered in design and how they were treated |
| Vulnerability management data | Time to fix, open findings by severity |
| Supplier attestations against SSDF practices | Supplier process maturity |

The NIST SSDF is often used to ask suppliers how they develop software: how they protect code, review changes, test and respond to vulnerabilities.

### Auditing and logging of changes

Software effectiveness depends on controlled change. Assessors check:

- every change to code and configuration is tracked in version control with author, time and reason;
- changes are reviewed and approved before release, with separation between the author and approver;
- deployments are logged and linked to approved changes and specific builds;
- production cannot be changed outside the pipeline, or such changes are detected and investigated.

Applications themselves should log security-relevant events, such as sign-ins, failed authorization, changes to sensitive data and administrative actions, in a way that supports investigation without logging secrets or excessive personal data.

### Risk analysis and mitigation

Assessment results feed **risk analysis**: for each weakness, how likely is exploitation, and what is the impact? Options are to **mitigate** (fix the code, add a control), **transfer** (contract or insurance, where appropriate), **avoid** (remove the feature) or **accept** (with documented approval by an authorized owner). Remaining risks at release are listed with owners and review dates.

### Metrics over time

Useful software security metrics include:

- vulnerability density (findings per size of code or per release);
- time to remediate by severity;
- percentage of releases passing security gates without exceptions;
- recurrence: the same weakness type reappearing;
- coverage of security testing across applications and code.

Trends matter more than single values.

### Who performs the assessment

Independence matters when judging effectiveness. Developers testing their own code tend to test what they expected to build, not what an attacker would try. A layered approach works well: developers run unit tests and SAST in the pipeline, an internal application security team performs design reviews and targeted testing, and an independent tester or auditor performs the final assessment for high-risk releases. Each layer reports in a form the next one can use, so findings are not lost between teams.

### From findings to decisions

An assessment ends with a decision, not only a report. Each finding gets a severity, an owner and a target date. Findings that cannot be fixed before release go through formal risk acceptance by someone with the authority to accept that risk, with a compensating control and a review date recorded. A finding that is accepted without an owner or a date is not managed; it is simply forgotten. Tracking the age of open findings and the number of accepted risks per system shows management whether the process is working or whether risk is building up quietly.

## How it works in practice

### The benefits portal sign-off

```text
Standard:  ASVS middle level chosen (portal handles personal and financial data)
Evidence requested from supplier:
  * requirement-to-test traceability for all ASVS items in scope
  * SAST, SCA and DAST reports with open findings and fix dates
  * independent penetration test report (agency-appointed tester)
  * version control and pipeline logs showing review before every merge
  * SSDF self-attestation with supporting documents
Results:
  * 92% of ASVS requirements verified; 6 partially met, 2 not met
  * not met: account lockout notification; audit log of admin data exports
  * pen test: one high finding (IDOR on document download), fixed and retested
Risk decision:
  * 2 unmet items: fix before launch (admin export log) or accept with
    compensating monitoring for 60 days (lockout notification), accepted by
    the program director, review date set
Post-launch metrics: monthly report on open findings, time to fix, recurring types
```

### A change audit sample

The CISO's team samples 25 merges to the main branch and confirms each had a different reviewer from the author, passing checks and a linked ticket. One merge bypassed review during an outage; it is recorded as an emergency change and reviewed afterward.

:::predict The benefits portal reports that all security scans ran, but the assessment sample finds unresolved high findings with no owner or retest evidence. What conclusion is supported?
The evidence supports that scanning occurred, not that the findings were effectively managed. Record the gaps, assign accountable owners and due dates, assess residual risk, and require retest evidence after fixes. Report scan activity separately from remediation and verified outcomes.
:::

An assessment should distinguish evidence of control design from evidence of operating effectiveness. A written rule may require independent review, but sampled merge records show whether reviews actually occurred and whether exceptions were handled. Likewise, a scanner report can show findings at a point in time, while remediation tickets and retest results show how the organization responded. Define the population and sampling method so another reviewer can reproduce the assessment. Record evidence dates because a report from before a major release may no longer describe the current service. Findings should state the condition, supporting evidence, impact and accountable owner. Recommendations should be practical and linked to a risk treatment decision. A partially met requirement may need more evidence, a corrective action or a formally accepted residual risk. Metrics help compare periods, but the team should interpret changes in scope and severity before drawing conclusions. A rising count may reflect better detection, while a falling count may reflect missing coverage. The assessment report should explain the basis for its conclusions.

:::warning Common pitfalls
- **Accepting supplier claims without evidence.** Ask for traceability, test results and logs.
- **Counting scans instead of results.** Measure fixes, time and recurrence.
- **No defined standard.** Without testable requirements, "secure" cannot be verified.
- **Ignoring change control evidence.** Uncontrolled changes undo tested security.
- **Logging secrets or too much personal data.** Logs then become a risk themselves.
- **Risk acceptance by the wrong person.** The accountable owner must accept residual risk.
:::

:::exam-lens Exam focus
- Explain how a verification standard such as ASVS supports assessment.
- Identify evidence that shows software security is effective.
- Describe auditing and logging of code and configuration changes.
- Apply risk analysis and treatment to software findings.
- Choose metrics that show software security trends.
:::

## Summary

- Effectiveness means real resistance to attack and timely fixing, not activity.
- ASVS gives testable requirements at levels chosen by risk.
- Evidence includes traceability, test results, code review and change records.
- Every change is tracked, reviewed, approved and linked to a deployment.
- Residual risks are treated or accepted by accountable owners with review dates.
- Track vulnerability density, time to fix, gate pass rates and recurrence over time.
