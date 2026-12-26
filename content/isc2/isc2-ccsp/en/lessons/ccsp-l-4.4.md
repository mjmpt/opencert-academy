---
id: ccsp-l-4.4
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.4]
lang: en
title: "Cloud software assurance and validation"
summary: "How to test cloud software for security: functional and non-functional testing in CI/CD, security testing methods (black box, white box, SAST, DAST, IAST, SCA), quality assurance and abuse case testing."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/218/final
    title: "NIST SP 800-218, SSDF"
    checked: 2026-11-24
    expect: ["secure software development framework"]
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "NIST SP 800-115, Technical Guide to Information Security Testing and Assessment"
    checked: 2026-11-24
    expect: ["security testing"]
  - url: https://owasp.org/www-project-application-security-verification-standard/
    title: "OWASP ASVS"
    checked: 2026-11-24
    expect: ["asvs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An e-commerce company deploys to production 30 times a day. Its last penetration test, six months ago, found an injection flaw that had been in production for weeks, and a vulnerable open-source library was exploited at a competitor. The CTO wants security testing that keeps up with continuous delivery without blocking every release. The cloud security manager must design the testing approach.
:::

## What you need to know

### Functional and non-functional testing

- **Functional testing** checks what the software does (features, business rules), including **security functions** such as login, authorization and input validation.
- **Non-functional testing** checks qualities: performance, scalability, availability, resilience and security properties.
- In **CI/CD**, automated tests run on every change: unit, integration, contract and end-to-end tests, plus security scans, with results deciding whether the pipeline continues.

### Security testing methods

| Method | How it works | Strengths | Limits |
|---|---|---|---|
| Black box | Tester has no knowledge of internals, tests from outside | Realistic attacker view | Misses hidden paths |
| White box | Tester has full access to code and design | Thorough coverage | Requires expertise and time |
| Gray box | Partial knowledge | Balance | Depends on scope |
| SAST (static) | Analyzes source or binaries without running them | Early, finds code patterns like injection | False positives, no runtime context |
| DAST (dynamic) | Tests the running application from outside | Finds runtime and configuration issues | Needs a running environment, later in the cycle |
| IAST (interactive) | Agents inside the running app observe behavior during tests | Precise findings with code location | Language and agent support |
| SCA (software composition analysis) | Inventories open-source components and finds known vulnerabilities and license issues | Catches vulnerable libraries | Only known issues |
| Penetration testing | Skilled testers attempt to exploit the system | Finds complex chains | Periodic, costly |

NIST SP 800-115 describes planning and conducting security testing and assessment.

### Quality assurance

QA ensures software meets requirements, including security requirements: test plans, coverage targets, defect tracking, and release criteria. Security defects are tracked like other defects with severity-based fix times.

### Abuse case testing

**Abuse cases** (misuse cases) describe how an attacker or a careless user could misuse a feature: "a user changes the price parameter in the checkout request", "an attacker replays a coupon code", "a bot creates thousands of accounts". Tests based on abuse cases check that the system resists them. They complement use cases and are derived from threat models.

### Testing cloud configuration and infrastructure

Application tests are not enough in the cloud; the infrastructure that runs the application needs testing too:

- **IaC scanning** of templates before deployment finds public storage, open security groups, missing encryption and wildcard permissions.
- **Policy-as-code** in the pipeline enforces organization rules (allowed regions, required tags, approved images).
- **Posture management** scans the running environment for drift from the intended configuration.
- **Container image scanning** finds vulnerable packages and misconfigurations before images reach registries used for production.
- **Secrets detection** in repositories, images and build logs.

Treat findings from these tools like application defects, with severity-based fix times and owners.

### Testing in production safely

Some issues only appear in production: real traffic patterns, real integrations and real data volumes. Safe practices include canary releases with monitoring of error and security signals, bug bounty programs for internet-facing systems, continuous external attack surface scans, and runtime protection that detects exploitation attempts. Production testing must respect agreed scopes and must never use real customer accounts without consent.

### Evidence for auditors

Keep test evidence automatically: pipeline logs with scan results per release, penetration test reports with remediation records, and dashboards of open findings by severity and age. This evidence also helps answer customer security questionnaires quickly.

## How it works in practice

The manager's testing design:

1. **On every commit**: SAST with rules tuned to the company's languages; SCA blocking libraries with critical known vulnerabilities; secret scanning; IaC checks.
2. **On every merge to main**: unit and integration tests including security function tests (authorization tests generated from a role matrix).
3. **Nightly in staging**: DAST against the deployed application with authenticated scans; IAST agents in staging during integration test runs.
4. **Abuse case suite**: 40 abuse cases from the threat model automated as API tests (price tampering, coupon replay, account enumeration, mass account creation).
5. **Quarterly**: gray-box penetration tests focused on new features and high-risk flows; yearly full test.
6. **Gates**: critical findings block deployment; high findings must be fixed within 7 days; exceptions approved by the security manager with a date.

An abuse case test:

```python
def test_checkout_rejects_client_side_price():
    cart = create_cart(user, items=[{"sku": "TV-55", "qty": 1}])
    payload = {"cart_id": cart.id, "items": [{"sku": "TV-55", "qty": 1, "price": 1.00}]}
    resp = client.post("/checkout", json=payload, headers=auth(user))
    assert resp.status_code == 200
    order = get_order(resp.json()["order_id"])
    assert order.total == catalog_price("TV-55")   # server ignores client-supplied price
```

Within three months, the median time from a vulnerable library disclosure to a fixed deployment falls from 40 days to 4.

### Tuning and ownership

Automated tools produce noise. Assign owners to tune rules, suppress confirmed false positives with justification, and review trends. Developers trust tools that are accurate; inaccurate ones are bypassed.

:::predict The service owner finds that a shared admin account made a production change, but the ticket names no individual and the log retains only seven days. What is the next control decision?
The owner should require individual accountable identities for routine administration and preserve the change record in the central audit system for the approved retention period. The current record cannot reliably attribute the action or support later review. First correlate the change window, deployment record and available provider logs to determine what changed and whether it was authorized. Then remove shared routine access, define a monitored emergency path, and ensure the log captures actor, time, target, action and result. Test retrieval with the people who investigate incidents, and confirm the store is protected from the same administrators whose activity it records. Do not claim attribution beyond the evidence available; document the retention gap and remediation owner.
:::

:::warning Common pitfalls
- **Only annual penetration tests.** Vulnerabilities live for months. Add continuous automated testing.
- **Only SAST.** It misses runtime and configuration issues. Combine SAST, DAST, IAST and SCA.
- **Ignoring open-source components.** Known vulnerabilities in libraries are a common attack path. Use SCA.
- **Testing only happy paths.** Attackers do the unexpected. Add abuse cases.
- **Gates that block for every low finding.** Teams bypass them. Gate on severity and fix SLAs.
- **No tuning.** False positives erode trust. Tune and track.

- **Testing the application but not the infrastructure.** Misconfigured storage and permissions bypass secure code. Scan templates and running environments too.
:::

:::exam-lens Exam focus
- Combine functional and non-functional testing in CI/CD.
- Compare black box, white box, SAST, DAST, IAST, SCA and penetration testing.
- Apply QA practices and severity-based fix times to security defects.
- Use abuse case testing derived from threat models.
:::

## Summary

- Test security functions and qualities continuously in the pipeline.
- Each testing method finds different problems; combine them.
- SCA addresses the large risk of vulnerable dependencies.
- Abuse cases test how features can be misused.
- Tune tools and gate releases on meaningful severity.
- Test infrastructure and configuration as well as code, and keep evidence automatically.
- Combine canary monitoring, bug bounties and external scans for production.
- Track findings by severity and age.
