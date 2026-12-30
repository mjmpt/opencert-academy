---
id: ghs-l-3.2
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-3.2]
lang: en
title: "Supply chain alerts, EPSS prioritization, Dependabot security updates, and campaigns"
summary: "Triage Dependabot alerts using CVSS, EPSS exploit prediction, and reachability analysis, automate minimal patches with Dependabot security updates, and coordinate remediation at scale via Security campaigns."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-alerts/about-dependabot-alerts
    title: "Dependabot alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot alerts", "GitHub Advisory Database"]
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-security-updates/about-dependabot-security-updates
    title: "Dependabot security updates (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot security updates", "dependabot.yml"]
  - url: https://docs.github.com/en/code-security/securing-your-organization/fixing-security-alerts-at-scale/about-security-campaigns
    title: "About security campaigns (GitHub Docs)"
    checked: 2026-12-30
    expect: ["About security campaigns"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday morning CVE flood across 60 microservices
Over the weekend, two new vulnerabilities entered the GitHub Advisory Database. Advisory A carries a CVSS score of 9.8 in an XML parser inside `devDependencies` used only by a documentation generator, with an EPSS score of 0.1%. Advisory B carries a CVSS score of 7.5 in an HTTP router running in production across 28 services, with an EPSS score of 84% and confirmed active exploitation in the wild. Treating CVSS severity alone as the triage queue sends engineers chasing the non-exploited dev tool first while leaving production APIs exposed.
:::

## How Dependabot alerts trigger and surface context

**Dependabot alerts** monitor your repository's default branch dependency graph and notify maintainers whenever a package version matches a known vulnerability in the **GitHub Advisory Database**. Alerts appear in the repository's **Security** tab and roll up into organization **Security Overview** views.

Each Dependabot alert captures the context engineers need before writing a fix:

- **Affected manifest or snapshot path**: Shows the exact `package-lock.json`, `go.sum`, or submitted build target introducing the dependency.
- **Advisory metadata**: Lists the **GHSA** and **CVE** identifiers, **CVSS** severity (`Critical`, `High`, `Moderate`, `Low`), **EPSS** score, affected range, and **first patched version**.
- **Dependency scope**: Indicates whether the package sits in `runtime` (production) or `development` (build/test-only) scope when the ecosystem lockfile preserves scope metadata.
- **Vulnerable calls / reachability**: For supported languages and advisories, GitHub analyzes whether your codebase actually imports and calls the vulnerable function rather than merely installing the parent package.

## Prioritizing with CVSS, EPSS, and reachability

Relying purely on CVSS causes severe alert fatigue because CVSS measures theoretical worst-case impact assuming the flaw is reachable and exploitable. Combining **CVSS**, **EPSS (Exploit Prediction Scoring System)**, **dependency scope**, and **reachability** focuses engineering hours on real risk:

| Prioritization signal | What it measures | Strengths | Limitations if used alone |
|---|---|---|---|
| **CVSS severity** | Intrinsic technical impact (confidentiality, integrity, availability) | Standardized baseline for compliance SLAs | Ignores whether exploits exist in the wild or if code is reachable |
| **EPSS probability and percentile** | Data-driven probability that a CVE will be exploited in the wild within 30 days | Highlights actively weaponized CVEs even at High (7.x) CVSS | Covers CVEs; newly published zero-days may spike quickly |
| **Dependency scope (`runtime` vs `dev`)** | Whether package ships to production or runs only in tests/tooling | Rapidly deprioritizes build-only tools | Some CI-executed dev packages still pose build-pipeline risk |
| **Reachability (vulnerable calls)** | Static check showing whether repo code invokes the vulnerable symbol | Cuts false urgency on unused transitive functions | Supported only for selected languages and advisories |

In the Monday morning scenario, Advisory B (`runtime`, CVSS 7.5, EPSS 84%) outranks Advisory A (`devDependencies`, CVSS 9.8, EPSS 0.1%) immediately. You can sort and filter Dependabot alerts directly in the GitHub UI or Security Overview using EPSS thresholds (such as `epss_percentage:>0.5` or sorting by EPSS) and scope (`scope:runtime`).

:::exam-lens Choosing Dependabot security updates vs version updates
On GH-500, keep **Dependabot security updates** and **Dependabot version updates** clearly separated:
- **Dependabot security updates** require **no `dependabot.yml` file** (though `dependabot.yml` options like `assignees`, `labels`, and `groups` can customize their PRs). They run automatically **only when an open Dependabot alert exists** and attempt to bump solely the vulnerable package to the **minimum patched version** to minimize breaking changes.
- **Dependabot version updates** require checking `.github/dependabot.yml` into the repository and open scheduled PRs to keep dependencies on the latest releases even when **zero vulnerabilities** exist.
:::

## Automating fixes with Dependabot security updates

When **Dependabot security updates** is enabled, GitHub responds to every new Dependabot alert by trying to open a pull request updating the affected manifest and lockfile to the lowest non-vulnerable version. Key mechanics to know for operations and exam questions:

- **Compatibility scores**: When Dependabot raises a security update PR, it displays a **compatibility score** calculated from CI test pass rates across public GitHub repositories that made the exact same version bump. A 99% compatibility score gives reviewers confidence to merge quickly.
- **Grouped security updates**: Instead of flooding a repository with 15 separate security PRs for one multi-package framework advisory, **grouped security updates** combine related patches into fewer pull requests (configured via organization Security Configurations or `.github/dependabot.yml`).
- **Transitive dependency updates**: If a vulnerable library is transitive, Dependabot checks whether updating a direct parent package pulls in the safe version, or updates the lockfile resolution directly when the parent's version constraint allows the patched version.
- **Automatic deactivation on inactive repos**: To conserve compute and avoid stale PR clutter, GitHub automatically deactivates Dependabot updates on repositories with no commits, PR interactions, or security updates merged over an extended inactivity period (such as 90 days without activity).

:::warning Why `dependabot.yml` alone does not disable security alerts
Adding `ignore` rules in `.github/dependabot.yml` stops Dependabot from opening **update pull requests** for ignored dependencies or major bumps, yet **Dependabot alerts** still open on the Security tab unless dismissed or handled by an **auto-triage rule**. Always remember that `dependabot.yml` controls pull request automation, not alert generation (aside from closing an alert automatically once a generated PR merges).
:::

## Coordinating large-scale remediation with Security campaigns

When an urgent advisory affects 28 production repositories owned by eight different teams, individual alert notifications get lost in email filters. **Security campaigns** (available on GitHub Team and Enterprise organizations with GitHub Code Security or Secret Protection) let security managers bundle targeted alerts into a tracked remediation campaign:

1. Filter open alerts across the organization (for example, `runtime` Dependabot alerts or high-EPSS alerts across production repositories) and select them to create a campaign with a clear **title**, **remediation guidance**, **campaign manager**, and **due date**.
2. GitHub notifies repository maintainers and displays the campaign progress bar inside each repository's Security tab and in **Security Overview**.
3. As teams merge Dependabot security update PRs, the alerts close as `fixed` automatically and the campaign completion percentage updates in real time without manual spreadsheet tracking.

:::predict Predict before checking: an organization configures `open-pull-requests-limit: 5` inside `.github/dependabot.yml` for `npm` version updates, and the repository currently has 5 open version-update PRs. A critical CVE hits `express` and raises a Dependabot alert. Will Dependabot security updates be blocked by that `open-pull-requests-limit`?
Dependabot **security updates** have their own separate pull request limit (up to 10 concurrent open security update PRs by default) independent of the `open-pull-requests-limit` configured for **version updates** in `dependabot.yml` (unless you override security update behavior carefully). However, if a security update PR fails to resolve cleanly due to incompatible parent constraints, you must upgrade the direct parent manually.
:::

## Querying EPSS and triggering security updates via the CLI

Security teams inspect high-EPSS open alerts across an organization and check Dependabot security update enablement with `gh api`:

```bash
# List open runtime Dependabot alerts in an org sorted by EPSS score descending
gh api --paginate "orgs/octo-cloud/dependabot/alerts?state=open&scope=runtime" \
  --jq '[.[] | {
    repo: .repository.name,
    pkg: .security_vulnerability.package.name,
    severity: .security_vulnerability.severity,
    epss_pct: (.security_advisory.epss.percentage // 0),
    patched: .security_vulnerability.first_patched_version.identifier
  }] | sort_by(-.epss_pct) | .[:10]'

# Enable Dependabot security updates on a specific repository
gh api --method PUT repos/octo-cloud/api-gateway/automated-security-fixes
```

Notice how `PUT /repos/{owner}/{repo}/automated-security-fixes` turns on Dependabot security updates programmatically across repositories that already have Dependabot alerts active.

## Resolving the Monday CVE flood

Applying EPSS-driven triage and automated updates resolves the 60-microservice alert wave cleanly:

- **Immediate action (Advisory B, CVSS 7.5, EPSS 84%, `runtime`)**: Query `/orgs/{org}/dependabot/alerts?state=open&scope=runtime`, verify **Dependabot security updates** is enabled on all 28 affected API repositories, and launch a **Security campaign** with a 48-hour due date so service owners prioritize and merge the minimal-version PRs with high compatibility scores.
- **Deferred action (Advisory A, CVSS 9.8, EPSS 0.1%, `dev`)**: Review whether the XML parser is invoked on untrusted input in CI; if not, schedule its patch during normal sprint dependency maintenance rather than paging production teams.
