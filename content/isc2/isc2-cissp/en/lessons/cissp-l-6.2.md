---
id: cissp-l-6.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-6.2]
lang: en
title: "Conduct security control testing"
summary: "The main control testing techniques: vulnerability assessment, penetration testing, log reviews, synthetic transactions, code review, misuse cases, coverage analysis, interface testing, breach and attack simulation and compliance checks."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-25
    expect: ["information security testing"]
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["penetration"]
  - url: https://owasp.org/www-project-web-security-testing-guide/
    title: "Web Security Testing Guide (OWASP)"
    checked: 2026-11-25
    expect: ["testing guide"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare provider launches a patient portal next month. The project manager asks the security team for "a pen test" before go-live. The security lead explains that one test cannot answer every question. A penetration test shows what an attacker could do in a few days, but it will not prove that logs are reviewed, that the portal stays up at night, that the code is free of injection flaws or that the configuration matches the hardening standard. She proposes a set of techniques, each chosen for what it can show, and a plan to run them in the four weeks left.
:::

## What you need to know

### Vulnerability assessment

A **vulnerability assessment** identifies known weaknesses, usually with automated scanners that compare systems against vulnerability databases and configuration checks. Scans can be **unauthenticated** (the outside view) or **authenticated** (with credentials, finding missing patches and weak settings more reliably). Scanners produce false positives, so results need validation and prioritization. Assessment finds and ranks weaknesses; it does not exploit them.

### Penetration testing

A **penetration test** simulates an attacker who tries to exploit weaknesses to reach defined goals. NIST SP 800-115 describes phases: **planning** (scope, rules of engagement), **discovery** (information gathering and vulnerability analysis), **attack** (exploitation, privilege escalation, lateral movement) and **reporting**. Knowledge levels:

| Test type | Tester knowledge | Simulates |
|---|---|---|
| Black box (zero knowledge) | Nothing beyond the target name | External attacker |
| Gray box (partial knowledge) | Some documentation or a user account | Attacker with a foothold or insider with limited access |
| White box (full knowledge) | Architecture, code, credentials | Thorough review in limited time |

Staff awareness also varies: in a **blind** test the testers know little; in a **double-blind** test the defenders also do not know a test is running, which tests detection and response. **Red team** exercises go further, pursuing objectives over weeks with stealth, while a **blue team** defends and a **purple team** approach shares results in real time to improve detection.

### Log reviews

Reviewing logs tests whether monitoring controls work: are the right events logged, are they collected centrally, are alerts triggered and does someone act on them? A log review after a penetration test is especially useful: did anyone notice?

### Synthetic transactions and real user monitoring

**Synthetic transactions** are scripted actions run on a schedule against a system, such as signing in and booking an appointment every five minutes, to check availability, performance and correct function. **Real user monitoring** observes actual user sessions. Synthetic tests catch problems at night and before users do; real user monitoring shows what users truly experience.

### Code review and testing

- **Manual code review**: people read code, often focused on security-sensitive parts.
- **Static application security testing (SAST)**: tools analyze source or binary code without running it.
- **Dynamic application security testing (DAST)**: tools test the running application from outside.
- **Fuzzing**: sending malformed or random inputs to find crashes and unexpected behavior.

The OWASP Web Security Testing Guide gives a structured method for testing web applications.

### Misuse case testing

A **use case** describes how a legitimate user achieves a goal. A **misuse case** describes how an attacker would abuse the same function, such as changing a patient ID in a URL to see another patient's record. Tests derived from misuse cases check that the application resists those abuses.

### Test coverage analysis

**Coverage analysis** measures how much of the system the tests exercise: code paths, functions, requirements or interfaces. A report that says "no issues found" means little if tests covered only 30 percent of the code.

### Interface testing

Systems meet at interfaces: user interfaces, APIs, network interfaces, database connections and physical interfaces. **Interface testing** checks that each enforces authentication, authorization and input validation, and handles errors safely. APIs often have weaker controls than the user interface in front of them.

### Breach and attack simulation

**Breach and attack simulation (BAS)** tools run safe, automated attack techniques continuously against the environment to check whether controls detect and block them. They complement periodic penetration tests with frequent, repeatable checks.

### Compliance checks

**Compliance checks** compare configurations and processes against a required baseline, such as a hardening benchmark, a regulation or an internal standard. They answer "do we meet the rule?", which is not the same as "are we secure?", but both matter.

## How it works in practice

### The portal test plan

```text
Week 1  Authenticated vulnerability scan of portal servers; compliance check
        against the hardening baseline; SAST on the portal code
Week 2  DAST of the staging portal; API interface tests (authz on every endpoint);
        misuse case tests: change patient ID, replay booking, bypass MFA step
Week 3  Gray-box penetration test by external firm with a test patient account;
        SOC not told the exact time (tests detection)
Week 4  Log review: which test actions produced alerts? Fix gaps; retest findings;
        synthetic transaction monitors deployed for sign-in and booking
```

### Matching technique to question

| Question | Technique |
|---|---|
| Which known flaws exist? | Vulnerability assessment |
| What could an attacker achieve? | Penetration test |
| Would we notice? | Log review, double-blind test, BAS |
| Is the service working right now? | Synthetic transactions |
| Is the code safe? | Code review, SAST, DAST, fuzzing |
| Can a user abuse a feature? | Misuse case testing |
| Did we test enough? | Coverage analysis |
| Do we meet the standard? | Compliance checks |

### Reading a mixed test result

The portal team receives three results from the same release candidate. An authenticated scan reports an outdated component on the web tier. A synthetic sign-in succeeds every five minutes, and the code review finds that one API handler has no test covering its authorization decision. These results answer different questions. The scan identifies a known weakness that needs validation and prioritization. The synthetic transaction demonstrates that the monitored path is currently available, but it does not establish that every API operation is protected. The coverage gap means the team cannot use the review's clean result as evidence for that handler. The lead records the component finding for validation, adds an authorized test for the API decision, and keeps the sign-in monitor. No single result substitutes for the others. The release decision can then rely on distinct evidence for exposure, service health and test coverage rather than a broad claim that the portal was tested.

:::predict The portal's scheduled sign-in succeeds, but the code coverage report shows that the patient-record API authorization branch was not exercised. Can the team conclude that the API is protected?
No. The synthetic transaction proves that the monitored sign-in path worked at that time, not that every API authorization path rejects an unauthorized request. Add a scoped interface or misuse-case test for that branch, review the result, and retain the transaction monitor for availability evidence.
:::

:::warning Common pitfalls
- **Treating a scan as a penetration test.** Scans find known issues; pen tests show impact.
- **Testing only the user interface.** APIs behind it often lack checks.
- **Ignoring detection.** A test nobody noticed is itself a finding.
- **Reporting "no findings" without coverage data.** Low coverage hides problems.
- **Running intrusive tests in production without approval.** Follow rules of engagement.
- **Equating compliance with security.** Passing a checklist does not mean resisting attackers.
:::

:::exam-lens Exam focus
- Distinguish vulnerability assessment from penetration testing.
- Know penetration test phases and black, gray and white box approaches.
- Choose synthetic transactions, log review, code review, misuse cases or interface testing for a need.
- Explain coverage analysis, breach and attack simulation and compliance checks.
:::

## Summary

- Vulnerability assessments find and rank known weaknesses; penetration tests exploit them to show impact.
- Black, gray and white box tests differ in tester knowledge; double-blind tests also check detection.
- Log reviews and BAS check whether monitoring works.
- Synthetic transactions test availability and function on a schedule.
- SAST, DAST, fuzzing, misuse cases and interface tests cover application security.
- Coverage analysis shows how much was tested; compliance checks show rule conformance.
