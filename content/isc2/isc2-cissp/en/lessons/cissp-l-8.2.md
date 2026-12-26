---
id: cissp-l-8.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-8.2]
lang: en
title: "Security controls in software development ecosystems"
summary: "Securing the whole development ecosystem: languages and libraries, tool sets and IDEs, runtimes, CI/CD pipelines, source code management and repositories, SOAR integration, and application security testing such as SAST, DAST, SCA and IAST."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/204/d/final
    title: "SP 800-204D, Software Supply Chain Security in DevSecOps CI/CD Pipelines (NIST)"
    checked: 2026-11-25
    expect: ["software supply chain"]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: 2026-11-25
    expect: ["source code analysis"]
  - url: https://csrc.nist.gov/glossary/term/software_composition_analysis
    title: "Software composition analysis (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["composition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company learns that an attacker gained access to its build server through a forgotten test account, inserted a few lines into the build script and shipped a backdoored update to customers. The application code was clean; the pipeline was not. A month later, a developer's laptop with a cloned repository and stored cloud keys is stolen. The CISO concludes that securing the application is not enough. The whole ecosystem that produces it, from the editor on a developer's laptop to the production deployment, must be secured, because attackers target the weakest point.
:::

## What you need to know

### The development ecosystem

The ecosystem includes everything used to write, build, test and deliver software: programming languages and their package ecosystems, libraries and frameworks, developer tools and IDEs, source code repositories, build and CI/CD systems, artifact repositories, runtime environments and the integrations between them. NIST SP 800-204D focuses on securing CI/CD pipelines as part of the **software supply chain**.

### Languages and libraries

- Choose languages and frameworks with good security features, such as memory safety, built-in output encoding and safe database access.
- Most code in a modern application comes from **third-party libraries**. **Software composition analysis (SCA)** identifies open source components and their known vulnerabilities and licenses.
- Pin dependency versions, use trusted package sources, watch for typosquatting and dependency confusion, and keep components updated.

### Tool sets and IDEs

Developer machines and IDEs hold source code and often credentials. Controls: managed, encrypted devices; vetted IDE plugins and extensions; secrets kept out of local files; pre-commit hooks that check for secrets; and security linters in the IDE that give early feedback.

### Source code management and repositories

Repositories are high-value assets. Controls:

- strong authentication with MFA for all users, and least-privilege access by repository;
- **branch protection**: no direct pushes to main branches; required reviews and passing checks before merge;
- **signed commits** where practical, to show who made a change;
- secrets scanning to find credentials in code and history;
- audit logs of access and changes.

### CI/CD pipelines

The pipeline builds, tests and deploys code automatically, often with powerful credentials. Controls:

- harden and patch build servers; use ephemeral build environments where possible;
- least-privilege, short-lived credentials for pipeline jobs, stored in a secrets manager;
- pipeline configuration stored as code and reviewed like application code;
- separate build, test and production stages with approvals for production;
- **artifact signing** and verification, so only artifacts built by the trusted pipeline are deployed;
- provenance records that show what source and steps produced each artifact.

### Runtime environments

Containers, virtual machines, serverless platforms and language runtimes need hardened base images, minimal packages, vulnerability scanning, least-privilege execution and runtime protection. **Runtime application self-protection (RASP)** tools can detect and block attacks from inside the running application.

### SOAR and security automation

Security orchestration, automation and response tools can be connected to the development ecosystem: for example, opening tickets in the developers' tracker when scanners find issues, revoking leaked keys automatically, or blocking a deployment when a critical vulnerability is announced in a component.

### Application security testing

| Tool type | How it works | Strengths | Limits |
|---|---|---|---|
| SAST (static) | Analyzes source or binary code without running it | Early, covers all code paths | False positives; misses runtime and configuration issues |
| DAST (dynamic) | Tests the running application from outside | Finds runtime and configuration issues | Needs a running app; limited code visibility |
| IAST (interactive) | Agent inside the running app observes code during tests | Accurate, fewer false positives | Needs instrumentation and good test coverage |
| SCA | Inventories third-party components and known vulnerabilities | Covers the largest part of modern code | Only known vulnerabilities |
| Secrets scanning | Finds credentials in code and history | Prevents a common breach cause | Needs fast rotation when found |

The OWASP source code analysis tools page lists many SAST tools and how to evaluate them. No single tool covers everything; combine them in the pipeline.

### Secrets and build integrity

Two problems cause many real incidents in development ecosystems. The first is secrets in the wrong place: API keys in source code, passwords in pipeline variables visible to every job, or tokens in container images. The fix is a secrets manager that injects short-lived credentials at run time, plus scanning of commits and images that blocks a push when a key pattern appears. The second is build integrity. If an attacker can change the build server, every release is compromised while the source looks clean. Isolated, ephemeral build runners, signed artifacts and a recorded provenance for each build let the release team prove that what ships came from reviewed code.

## How it works in practice

### The company's ecosystem controls after the incidents

```text
Repositories: SSO + phishing-resistant MFA; branch protection with 2 reviewers for
              main; signed commits for release branches; secrets scanning on push
Developers:   managed laptops with disk encryption; no long-lived cloud keys on
              laptops (short-lived tokens via SSO); approved IDE extension list
Pipeline:     build servers rebuilt from code weekly; test accounts removed; jobs
              use short-lived credentials from the vault; pipeline config changes
              need review; build steps produce signed artifacts with provenance
Testing:      SAST + SCA + secrets scan on every pull request; DAST nightly on staging;
              critical findings block merge unless approved by security
Deployment:   production only accepts artifacts signed by the release pipeline
Automation:   SOAR revokes any key found by secrets scanning and opens a ticket
```

### How the original attack would now fail

The forgotten test account no longer exists, build servers are rebuilt often, and any change to the build script needs a reviewed pull request. Even if an attacker altered a build, production would reject artifacts without a valid signature and provenance.

:::predict A build log contains a credential value after a pipeline failure. What is the immediate response?
Restrict access to the exposed log, revoke or rotate the credential through the approved secret process, and investigate where it was used. Remove the value from retained logs where policy permits, correct the pipeline to prevent future disclosure, and document the incident. A masked screen alone does not make the credential safe.
:::

A development ecosystem should make the trusted path easier to follow and the risky path visible. The company can define which repositories, build agents and artifact stores are approved, then assign owners to maintain those boundaries. Repository permissions should match job duties, and changes to pipeline definitions should receive review because those files control how software is built and released. Build logs need enough detail to support troubleshooting and investigation, while secret values must stay out of logs. A release artifact should be traceable to its source revision and build process so operators can identify what is running. Security testing belongs at useful points in the pipeline, with clear handling for findings that block a release or need an authorized exception. Runtime monitoring remains necessary because successful static checks cannot establish how an application behaves in production. Review the ecosystem after a team, tool or deployment model changes. This ties developer productivity to repeatable controls and gives responders a reliable account of the software supply path.

:::warning Common pitfalls
- **Securing the app but not the pipeline.** Attackers target build systems to reach every customer.
- **Long-lived secrets in code and pipelines.** Use secret managers and short-lived credentials.
- **Unreviewed dependency updates.** Malicious or vulnerable packages enter silently.
- **Relying on one testing tool.** SAST, DAST, SCA and IAST find different problems.
- **Direct pushes to main.** Branch protection and reviews stop single-person changes.
- **Ignoring developer endpoints and IDE plugins.** They hold code and credentials.
:::

:::exam-lens Exam focus
- Identify the parts of the development ecosystem and their main risks.
- Choose controls for repositories, CI/CD pipelines, libraries and runtimes.
- Compare SAST, DAST, IAST and SCA.
- Explain artifact signing, provenance and software supply chain security.
- Describe how security automation and SOAR can support development.
:::

## Summary

- The whole ecosystem, not just the code, is part of the attack surface.
- SCA manages third-party components; pin, update and source them carefully.
- Repositories need MFA, branch protection, reviews and secrets scanning.
- Pipelines need hardening, short-lived credentials, reviewed configuration and signed artifacts.
- Runtimes need hardened images and least privilege.
- Combine SAST, DAST, IAST, SCA and secrets scanning; automate responses where possible.
