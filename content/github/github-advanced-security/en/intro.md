---
exam: github-advanced-security
lang: en
level: Associate
summary: "GitHub Advanced Security (GH-500): Secret Protection, push protection, supply chain security with Dependabot and Dependency Review, CodeQL code scanning, security operations, and enterprise governance."
audience: "For DevSecOps engineers, security administrators, and developers who secure repositories, pipelines, and software supply chains on GitHub."
goal: "Show that you can configure GitHub Secret Protection and GitHub Code Security, prevent credential leaks, manage dependency and CodeQL alerts, prioritize remediation at scale, and govern security policies across organizations and enterprises."
topics:
  - "GitHub Security suites, licensing, secure SDLC strategies, alert lifecycle, and access governance"
  - "Secret Protection: secret scanning, push protection, validity checks, delegated bypass, exclusions, and custom patterns"
  - "Supply chain security: dependency graph, SBOM exports, Dependabot alerts and updates, Dependency Review, and security policies"
  - "Code Security: CodeQL and third-party SARIF scanning, workflow configuration, triage, and automation"
  - "Security operations and administration: EPSS prioritization, security campaigns, Security Overview, and custom security configurations"
origin: ai-draft
status: draft
sources:
  - url: https://learn.microsoft.com/en-us/credentials/certifications/github-advanced-security/
    title: "GitHub Advanced Security Certifications (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["GitHub Advanced Security"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["Study guide for Exam GH-500"]
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "About GitHub Advanced Security (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub Code Security", "GitHub Secret Protection"]
---
This course covers all six domains of the GitHub Advanced Security exam (GH-500) in 28 lessons. Each lesson starts from a realistic engineering or security operations incident, such as an exposed partner token in a pull request, a transitive vulnerability in a production lockfile, or a custom security configuration rollout across hundreds of repositories, and walks through the GitHub UI, YAML configurations, and CLI workflows that solve it. Broad objectives are split into focused sub-lessons, marked with a `b` suffix, so every configuration file, regex rule, and governance policy gets dedicated examples and comparison tables. The practice pool holds 75 scenario practice questions modeled on the 100 minute exam with a passing scaled score of 700/1000. This course is available in English, Spanish, Brazilian Portuguese, Korean, and Japanese.
