---
id: cissp-l-8.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-8.5]
lang: en
title: "Define and apply secure coding guidelines and standards"
summary: "Common source code weaknesses, secure coding practices such as input validation, output encoding and parameterized queries, secure API design, and software-defined security, turned into standards developers can follow and tools can check."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10 (OWASP)"
    checked: 2026-11-25
    expect: ["web application security risks"]
  - url: https://owasp.org/API-Security/
    title: "OWASP API Security Project (OWASP)"
    checked: 2026-11-25
    expect: ["api security"]
  - url: https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html
    title: "Input Validation Cheat Sheet (OWASP)"
    checked: 2026-11-25
    expect: ["input validation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail company's three development teams each write code their own way. A security review of their applications finds SQL built by string concatenation in one team's code, user input written straight into web pages in another, and an API that returns any customer's order when you change the order number in the URL. The head of engineering asks the security architect to write one secure coding standard for all teams, short enough to be read, specific enough to be checked by tools, and backed by examples. This lesson covers the common weaknesses, the practices that prevent them and how to turn them into a standard.
:::

## What you need to know

### Why a standard

Developers make the same mistakes everywhere because the same patterns are easy to get wrong. A **secure coding standard** states rules for the languages and frameworks in use, gives safe patterns and examples, and is enforced by code review and automated tools. The OWASP Top 10 is an awareness document about the most critical web application security risks and is a common starting point, though it is not a complete standard by itself.

### Common source code weaknesses

| Weakness | What goes wrong | Prevention |
|---|---|---|
| Injection (SQL, command, LDAP) | Untrusted input is treated as code | Parameterized queries, safe APIs, input validation |
| Cross-site scripting (XSS) | Untrusted input is rendered in a browser as script | Context-aware output encoding, templating that escapes by default, content security policy |
| Broken access control | Users act outside their permissions, such as reading others' records | Server-side authorization checks on every request, deny by default |
| Cryptographic failures | Weak or missing encryption, poor key handling | Approved algorithms and libraries, TLS, key management |
| Insecure design | Missing security controls by design | Threat modeling, secure design patterns |
| Security misconfiguration | Defaults, verbose errors, open storage | Hardened configurations, automated checks |
| Vulnerable components | Outdated libraries with known flaws | SCA, update policy |
| Authentication failures | Weak passwords, broken session handling | Proven frameworks, MFA, secure session management |
| Integrity failures | Untrusted updates or deserialization | Signed artifacts, safe deserialization |
| Server-side request forgery | Server fetches attacker-chosen URLs | Allow lists for outbound requests, network controls |

Other classic weaknesses include **buffer overflows** in memory-unsafe languages, **race conditions** (time-of-check to time-of-use), **hard-coded credentials**, **improper error handling** that leaks details, and **backdoors** left in code.

### Input validation

The OWASP Input Validation Cheat Sheet recommends validating input as early as possible, on the server side, using **allow lists** that define what is acceptable (type, length, format, range) rather than trying to block known bad patterns. Validation reduces risk but does not replace output encoding and parameterized queries; it is one layer.

### Output encoding

Data written into HTML, JavaScript, URLs or other contexts must be encoded for that specific context, so that the browser treats it as data, not code. Modern frameworks do much of this by default; the standard should forbid bypassing it without review.

### Secure API design

APIs expose application logic directly. The OWASP API Security Project highlights risks such as **broken object level authorization** (accessing objects by changing an ID, as in the scenario), broken authentication, excessive data exposure, lack of rate limiting and improper inventory of API versions. Controls:

- authorize every request for every object on the server side;
- authenticate with standard protocols (OAuth 2.0 and OpenID Connect);
- return only the fields needed;
- apply rate limits and quotas;
- validate input against a schema;
- keep an inventory of all API versions and retire old ones.

### Secure coding practices

Beyond specific weaknesses, general practices apply: least privilege for code and service accounts, fail securely (errors deny access), avoid security by obscurity, use proven libraries rather than writing your own cryptography, keep secrets in secret managers, log security events without sensitive data, and keep code simple and reviewed.

### Software-defined security

**Software-defined security** means security controls are defined and enforced in code and configuration: policy as code, infrastructure as code with security checks, automated guardrails in pipelines, and security groups defined in templates. The coding standard extends to this code too: it is reviewed, tested and version-controlled like application code.

### Making the standard work

- Keep it short and specific to the stack; link to detailed guides.
- Give "do this, not that" examples.
- Enforce rules with linters and SAST rules in the IDE and pipeline.
- Train developers and use security champions.
- Review and update it as frameworks and threats change.

## How it works in practice

### Extracts from the retail company's standard

```text
Rule DB-1: All database access uses parameterized queries or the ORM's safe APIs.
           String concatenation with user input in queries fails the build (SAST rule).

  Not allowed:  query("SELECT * FROM orders WHERE id = " + orderId)
  Required:     query("SELECT * FROM orders WHERE id = ?", [orderId])

Rule WEB-2: Use the framework's auto-escaping templates. Raw HTML output requires
            a security review comment and approval.

Rule API-1: Every endpoint that takes an object ID checks that the caller may access
            that object. Tests must include a cross-user access test.

Rule IN-1:  Validate all input server-side against an allow list (type, length,
            format, range). Client-side checks are for usability only.

Rule SEC-3: No secrets in code or config files. Use the secret manager. Secrets
            scanning blocks commits.

Rule IAC-1: Infrastructure templates must pass policy checks (no public storage,
            encryption on, no open admin ports) before merge.
```

### Fixing the three findings

The SQL concatenation is replaced with parameterized queries and blocked by a new SAST rule. The XSS is fixed by switching to auto-escaping templates. The API flaw is fixed with an object-level authorization check, and a cross-user test is added to the test suite so it cannot return.

:::predict The retail API passes static analysis, but the new order endpoint has no test showing that one customer cannot retrieve another customer's order. What is the correct review result?
The authorization requirement remains unverified. Add and run a cross-customer access test against the endpoint, confirm the server denies unauthorized access, and record the result for the release. A clean static scan does not establish object-level authorization.
:::

A coding rule should describe the unsafe condition, the required safe pattern and how a reviewer can verify it. For example, a rule about customer records can require an authorization check at the service boundary and a test using a second user's account. A rule about database access can name the approved query interface and block unsafe concatenation in automated analysis. Teams should state where an exception is allowed, who approves it and what compensating control applies. Otherwise developers may create informal bypasses under schedule pressure. Training should use examples from the team's framework so the safe approach is practical in daily work. Automated checks catch repeatable patterns, while review remains important for design and business logic. A passing tool result cannot prove that the correct user may access a particular record. The standard also needs a maintenance owner who reviews framework changes, recurring defects and tool effectiveness. This keeps rules current and prevents a checklist from becoming a substitute for engineering judgment.

:::warning Common pitfalls
- **Relying on input filtering alone.** Use parameterized queries and output encoding as well.
- **Block lists of bad characters.** Attackers find bypasses; use allow lists.
- **Authorization only in the user interface.** APIs must check every request server-side.
- **Writing your own cryptography.** Use vetted libraries and standard algorithms.
- **Standards nobody can check.** Make rules testable by tools and reviews.
- **Forgetting infrastructure and policy code.** Software-defined security needs the same discipline.
:::

:::exam-lens Exam focus
- Identify common source code weaknesses and their prevention.
- Explain input validation with allow lists, output encoding and parameterized queries.
- Describe secure API design, especially object-level authorization.
- Explain software-defined security and policy as code.
- Describe how to create, enforce and maintain a secure coding standard.
:::

## Summary

- A secure coding standard gives clear, checkable rules for the stack in use.
- Injection, XSS, broken access control and vulnerable components are leading weaknesses.
- Validate input with allow lists, encode output for its context and use parameterized queries.
- APIs need server-side authorization for every object, standard authentication and rate limits.
- Software-defined security treats policies and infrastructure as reviewed, tested code.
- Enforce the standard with training, reviews, linters and pipeline checks.
