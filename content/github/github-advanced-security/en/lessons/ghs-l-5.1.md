---
id: ghs-l-5.1
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-5.1]
lang: en
title: "Mapping CVE, CWE, and GitHub Advisory Database remediation workflows"
summary: "Distinguish CVE, CWE, and GHSA identifiers, use reviewed GitHub Advisory Database metadata for triage, and coordinate repository security advisories through private forks."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/security-advisories/working-with-global-security-advisories-from-the-github-advisory-database/about-the-github-advisory-database
    title: "GitHub Advisory database (GitHub Docs)"
    checked: 2026-12-30
    expect: ["github advisory database"]
  - url: https://docs.github.com/en/code-security/code-scanning/managing-code-scanning-alerts/about-code-scanning-alerts
    title: "Code scanning alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["code scanning alerts"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security"
    checked: 2026-12-30
    expect: ["study guide for exam gh-500"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident postmortem on misclassified advisories
During a quarterly vulnerability review, an application security team receives two alerts on the same day: a Dependabot alert referencing `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) in a Java logging dependency, and a CodeQL alert tagged `CWE-502` (`java/unsafe-deserialization`) in an internal serialization helper. Junior engineers try to look up a CVE patch for the internal helper and ignore the GHSA identifier because they assume only CVE IDs matter. Separating weakness classes from published package vulnerabilities aligns both remediation tracks immediately.
:::

## Distinguishing CVE, CWE, and GHSA identifiers

Security alerts across GitHub Code Security and Supply Chain Security rely on three complementary classification standards. Treating them as interchangeable causes delays when routing fixes between library upgrades and first-party source patches.

- **CVE (Common Vulnerabilities and Exposures)**: A standardized identifier (such as `CVE-2024-3094`) assigned by a CVE Numbering Authority (CNA) to a **specific vulnerability in a specific published software package or product**. Dependabot alerts and third-party container scanners reference CVEs because a vendor or maintainer releases a patched package version.
- **CWE (Common Weakness Enumeration)**: A taxonomy of **underlying software weakness classes** (such as `CWE-89` for SQL Injection, `CWE-79` for Cross-Site Scripting, or `CWE-502` for Deserialization of Untrusted Data). CodeQL rules tag alerts with CWE IDs because first-party custom application code rarely has a public CVE; developers fix the code pattern directly rather than bumping an upstream package.
- **GHSA (GitHub Security Advisory)**: GitHub's native identifier (such as `GHSA-xxxx-xxxx-xxxx`) inside the **GitHub Advisory Database**. Every GitHub-tracked package advisory receives a GHSA ID, whether or not a CVE has been issued yet. Many advisories carry both a GHSA ID and a mapped CVE ID, plus CWE tags describing the flaw category.

| Identifier | Scope | Primary GitHub source | Typical remediation action |
|---|---|---|---|
| **CVE** | Specific flaw in a released third-party or open-source artifact | Dependabot alerts, Advisory Database | Upgrade dependency to patched version or apply vendor workaround |
| **CWE** | General coding weakness pattern across languages | CodeQL alerts, SARIF rules, Advisory metadata | Refactor first-party code (parameterize queries, validate input, remove unsafe sinks) |
| **GHSA** | Canonical advisory record in the GitHub Advisory Database | Dependabot alerts, Repository Security Advisories | Track ecosystem affected ranges, patched versions, and CVSS/EPSS context |

:::exam-lens Mapping identifiers to GitHub tools
On GH-500 questions, a **CWE** tag attached to custom application code points to **CodeQL / Code Security** remediation (code edits and Autofix). A **CVE** or **GHSA** record mapped to a manifest or lockfile (`pom.xml`, `package-lock.json`) points to **Dependabot / Supply Chain Security** (version bumps and security updates).
:::

## Inside the GitHub Advisory Database

The **GitHub Advisory Database** aggregates vulnerability intelligence from the National Vulnerability Database (NVD), ecosystem feeds (npm, PyPI, Maven, NuGet, RubyGems, Go, Rust, Composer, Actions, Swift, Erlang, and others), maintainer-published repository advisories, and GitHub's security curation team.

GitHub divides global advisories into two tiers:

1. **GitHub-reviewed advisories**: Curated and verified by GitHub security analysts for accuracy, exact affected semantic version ranges, patched versions, CWE mappings, and CVSS scores. **Only GitHub-reviewed advisories generate Dependabot alerts** on repositories using the dependency graph. This curation prevents noisy unverified feeds from flooding engineering teams with false alarms.
2. **Unreviewed advisories**: Automated entries imported from external sources such as NVD (often including non-ecosystem software, OS packages, or incomplete version metadata) that have not completed GitHub analyst review. They remain searchable in the global database and via API for threat intelligence, without automatically firing Dependabot alerts.

Each reviewed advisory exposes structured remediation context:

- **Ecosystem and package coordinates** (for example, `npm`, `maven`, `pip`, `go`) alongside exact **affected version ranges** and **first patched version**.
- **CVSS vector and severity** (`Critical`, `High`, `Medium`, `Low`), supplemented in Dependabot by **EPSS (Exploit Prediction Scoring System)** probability and **known exploited vulnerability** context so teams prioritize reachable, actively targeted flaws over low-probability theoretical issues.
- **Malware classification**: GitHub-reviewed advisories also flag malicious packages (often assigned GHSA IDs directly without waiting for a traditional CVE) so teams immediately remove compromised dependencies rather than looking for a harmless patch upgrade.

```bash
# Query a reviewed advisory directly with the GitHub CLI
gh api /advisories/GHSA-jfh8-c2jp-5v3q \
  --jq '{ghsa_id, cve_id, severity, cwes: [.cwes[].cwe_id], vulnerabilities: [.vulnerabilities[] | {package: .package.name, patched: .first_patched_version}]}'
```

## End-to-end remediation workflows across alerts and advisories

Resolving vulnerabilities consistently requires connecting detection signals to coordinated fixes across private repositories and upstream open-source projects.

For **internal first-party code and downstream consumers**, teams follow a unified four-stage remediation loop:

1. **Detect and enrich**: Combine CodeQL alerts (CWE-tagged first-party flaws), Dependabot alerts (GHSA/CVE dependency exposures), and Secret Protection alerts inside the repository **Security** tab and organization **Security Overview**.
2. **Contextualize**: For dependencies, inspect whether the vulnerable package lives in production runtime dependencies or dev-only test tooling (`scope`), check EPSS exploit likelihood, and verify whether a patched version exists. For CodeQL findings, trace the **Show paths** dataflow graph from source to sink.
3. **Remediate**: Apply Dependabot security updates (automated pull requests bumping to `first_patched_version`), or apply Copilot Autofix / manual code refactoring for CodeQL CWE findings.
4. **Verify and close**: Merge once CI tests and Code Security PR checks pass, confirming the alert transitions to `fixed` on the default branch.

When your organization **maintains an open-source package or shared internal library** and receives a vulnerability report, publishing an unpatched bug in a public issue exposes downstream users before a fix exists. Instead, GitHub provides **Repository Security Advisories** and **Private Vulnerability Reporting**:

1. **Enable Private Vulnerability Reporting**: Allows external researchers to submit structured draft advisories privately under **Security > Advisories** instead of opening public GitHub issues.
2. **Collaborate in a temporary private fork**: Maintainers open a **temporary private fork** directly from the draft advisory. Collaborators develop, test, and peer-review the patch privately without leaking commits or branch names on the public repository.
3. **Request a CVE (if authorized CNA)**: Maintainers can request a CVE identifier directly from GitHub (acting as a CNA) inside the draft advisory form before disclosure.
4. **Publish and trigger downstream alerts**: Merging the private fork into the public repository and clicking **Publish advisory** discloses the fix, publishes the **GHSA** into the GitHub Advisory Database, and automatically notifies downstream repositories via Dependabot alerts once GitHub reviews the record.

:::warning Avoid disclosing zero-day patches in public PRs before advisory coordination
Opening a public pull request titled "Fix SQL injection in auth middleware" before releasing a patched version or preparing a security advisory alerts attackers scanning public commit streams. Use a **temporary private fork** attached to a draft Repository Security Advisory until the patched artifact is ready to ship.
:::

:::predict Predict before checking: a researcher reports a critical vulnerability in your public npm library via Private Vulnerability Reporting. You create a temporary private fork from the draft advisory and push a fix there. Can uninvited repository forks or public contributors see your commits in that temporary private fork?
**No.** A temporary private fork is visible only to repository administrators, security managers with advisory permissions, and explicitly invited collaborators on that draft advisory. Its commits remain isolated from public forks and commit feeds until you merge and publish the advisory.
:::

Returning to the quarterly review postmortem, the team routes `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) to a Dependabot security update PR using the GitHub-reviewed advisory's patched version, and assigns the `CWE-502` CodeQL alert to the backend team to replace unsafe Java deserialization with strict type allowlists.
