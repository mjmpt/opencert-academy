---
id: ccsp-l-4.5
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.5]
lang: en
title: "Using verified secure software: APIs, supply chain and third-party software"
summary: "How to use software you can trust in the cloud: securing APIs, supply chain management with vendor assessment, integrity, authenticity and licensing checks, SBOMs, and managing third-party and open-source software."
origin: ai-draft
sources:
  - url: https://owasp.org/API-Security/
    title: "OWASP API Security Project"
    checked: 2026-11-24
    expect: ["api security"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "NIST SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://www.cisa.gov/sbom
    title: "CISA Software Bill of Materials"
    checked: 2026-11-24
    expect: ["software bill of materials"]
  - url: https://www.rfc-editor.org/rfc/rfc6749
    title: "RFC 6749, The OAuth 2.0 Authorization Framework"
    checked: 2026-11-24
    expect: ["oauth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics SaaS company integrates with 200 customer systems through APIs, runs on containers built from public base images, uses 1,400 open-source packages and connects several third-party SaaS tools (monitoring, email, payments) to its production environment. A supply chain attack at a popular build tool, and a partner's leaked API key that was used to pull shipment data, convinced the board that "verified secure software" must become a program. The cloud security manager designs it.
:::

## What you need to know

### Securing APIs

APIs are the front door of cloud applications. Key practices, mapped to the OWASP API Security Top 10:

- **Authentication**: OAuth 2.0 with short-lived access tokens, OpenID Connect for user identity, mutual TLS for high-trust partners; API keys only to identify clients, not as sole authentication.
- **Authorization at object and function level**: check that the caller may access each specific object (broken object level authorization is the top API risk) and each function.
- **Input validation and schema enforcement**: validate requests against OpenAPI schemas; reject unexpected fields to prevent mass assignment.
- **Rate limiting and quotas** to prevent abuse and resource exhaustion.
- **Inventory**: know every API and version, including old and test endpoints, which attackers find.
- **Logging and monitoring** of API calls per client.
- **API gateways** centralize authentication, rate limiting and logging.

### Supply chain management

NIST SP 800-161 describes cybersecurity supply chain risk management (C-SCRM). For software:

- **Vendor assessment**: security practices, certifications, vulnerability handling, financial viability, location and subprocessors.
- **Integrity**: verify that software has not been altered: checksums, signed packages and container images, reproducible builds, provenance attestations (for example SLSA-style build provenance).
- **Authenticity**: confirm the software comes from the claimed source (signature verification against trusted keys, official registries).
- **Licensing**: check open-source licenses for obligations and conflicts, and track commercial licenses.
- **Software bill of materials (SBOM)**: a machine-readable list of components and versions in a product, which CISA promotes. SBOMs let you answer "are we affected?" within hours when a new vulnerability is disclosed.

### Third-party software management

- Keep an **inventory** of third-party and open-source components and SaaS integrations.
- Use **trusted repositories** (internal mirrors and proxies) with scanning, rather than pulling directly from the internet at build time.
- **Pin versions** and update deliberately; monitor for vulnerabilities with SCA tools.
- Limit **permissions of integrations**: a monitoring SaaS needs read access to metrics, not admin rights.
- Plan for **end of support** and abandoned projects.

### Verification before use

Before production use, software should pass: source and signature verification, vulnerability scanning, license review, configuration review and, for important vendors, a security assessment and contract terms (vulnerability notification, fix timelines, right to audit).

### Open-source risk in practice

Open-source components make up most of a modern application, so their risk is your risk. Look beyond known vulnerabilities: check whether a project is maintained (recent releases, active maintainers, a security policy), how widely it is used, and whether its own dependencies are healthy. Prefer well-maintained projects for critical functions, and plan replacements for abandoned ones. Watch for **typosquatting** (packages with names similar to popular ones) and **dependency confusion** (an attacker publishes a public package with the same name as an internal one), which internal registries with namespace rules prevent. When a critical component is maintained by very few people, consider supporting it or keeping a fork you can patch.

### API inventory and lifecycle

Old APIs are a common attack path. Keep an inventory with owners, versions, data handled and consumers; publish a deprecation policy; monitor traffic to deprecated versions; and remove them on schedule. Test APIs with the same rigor as user interfaces, including authorization tests for every object type.

## How it works in practice

The manager's program:

1. **API security**: all external APIs behind an API gateway with OAuth 2.0 client credentials and mutual TLS for large partners; per-client scopes limited to their own shipments (object-level checks in the services); rate limits per client; API inventory generated from gateway configuration; old v1 endpoints retired.
2. **Partner key incident**: API keys replaced by OAuth clients with 1-hour tokens; anomaly alerts when a client's request pattern changes.
3. **Build supply chain**: internal artifact repository proxies public registries with malware and vulnerability scanning; builds use pinned versions and produce SBOMs and signed provenance; deployment verifies image signatures.
4. **Open source**: SCA in every pipeline; license policy blocks strong copyleft licenses in distributed components unless legal approves.
5. **SaaS integrations**: review of each integration's permissions; the email provider's key limited to sending; quarterly access review of integrations.

Answering a new vulnerability disclosure with SBOMs:

```
Query: components named "xml-parser" with version < 4.2.1 across all SBOMs
Result: 3 services affected (shipment-import 2.8.0, label-service 1.4.2, billing-export 3.1.0)
Action: patched builds deployed within 26 hours; customers informed via advisory
```

### Contracts and vendor obligations

For commercial software and SaaS, contracts should require timely vulnerability notifications, patch timelines by severity, SBOMs or component lists on request, secure development practices, breach notification, and the right to assess. Review critical vendors yearly.

### Measuring supply chain health

Track the share of deployed images with verified signatures, the age of the oldest unpatched critical dependency, the number of components without known maintainers, and the time from disclosure to fix. These metrics show whether the program works.

:::predict A cloud team proposes a control that blocks every upload from unmanaged devices, including an approved field workflow. How should the security manager assess the proposal?
Assess the control against the data classification, user task and documented exception process before enabling it broadly. The block may reduce exposure, but it can also stop legitimate work and encourage unapproved workarounds if the field workflow has no supported path. Identify what data the workflow handles, whether managed devices or a sanctioned alternative are available, and what monitoring can detect policy violations. Pilot the rule with representative users, review blocked events and confirm the exception has an owner, scope and expiry. Keep the default protection for high-risk data and grant only a narrow, recorded exception when the business need is verified. Measure both policy coverage and operational impact, then adjust using observed evidence.
:::

:::warning Common pitfalls
- **API keys as the only authentication.** They leak and do not expire. Use OAuth tokens and mutual TLS.
- **Missing object-level checks.** Callers read others' data by changing IDs. Authorize every object.
- **Pulling packages directly from the internet at build time.** Malicious or changed packages enter builds. Use proxies with scanning.
- **No SBOMs.** You cannot tell quickly whether you are affected. Generate and store them.
- **Over-privileged SaaS integrations.** A compromised vendor reaches your data. Limit permissions.
- **Ignoring licenses.** Legal obligations surprise you later. Check licenses in the pipeline.

- **Trusting a signature without checking the signer.** A valid signature from an unknown key proves nothing. Verify against keys you trust for that publisher.
:::

:::exam-lens Exam focus
- Secure APIs with strong authentication, object-level authorization, validation, rate limiting and inventory.
- Manage the software supply chain: vendor assessment, integrity, authenticity, licensing and SBOMs.
- Manage third-party and open-source software with inventories, trusted repositories and least-privilege integrations.
:::

## Summary

- APIs need strong authentication and object-level authorization.
- Verify integrity and authenticity of every component before use.
- SBOMs make vulnerability response fast.
- Trusted repositories and SCA control open-source risk.
- Contracts and permissions limit third-party risk.
- Check maintenance health of open-source projects, guard against typosquatting and dependency confusion, and retire old APIs on schedule.
