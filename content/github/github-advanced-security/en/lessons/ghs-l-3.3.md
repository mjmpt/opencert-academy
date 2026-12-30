---
id: ghs-l-3.3
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-3.3]
lang: en
title: "Dependency Review, pre-merge checks, and license compliance validation"
summary: "Inspect manifest and lockfile diffs in pull requests with Dependency Review and enforce severity, package, scope, and SPDX license gates using actions/dependency-review-action."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/about-dependency-review
    title: "Dependency review (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependency review", "pull request"]
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/about-the-dependency-graph
    title: "Dependency graph (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependency graph"]
  - url: https://docs.github.com/en/code-security/getting-started/github-security-features
    title: "GitHub security features (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub security features", "Available for all GitHub plans"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Legal and AppSec escalation after a pull request merge
A frontend engineer added a single PDF-rendering npm package in a pull request, and the lockfile diff spanned 1,400 lines. No reviewer scrolled through `package-lock.json` line by line, so the pull request merged into `main`. Two days later, Dependabot raised two high-severity alerts on transitive sub-packages, and Legal discovered one nested dependency carried an **AGPL-3.0** license incompatible with the company's proprietary SaaS distribution policy.
:::

## Shifting supply chain visibility into pull requests

Dependabot alerts protect `main` **after** a manifest change lands, which forces teams into post-merge hotfixes or legal rework. **Dependency review** (free on public repositories on GitHub.com and included with **GitHub Code Security** for private and internal organization repositories) moves supply chain inspection directly into the pull request review workflow.

Whenever a pull request modifies a supported manifest or lockfile, GitHub computes a structured **dependency diff** between the base branch and the head branch and surfaces a **Dependency review** panel inside the pull request **Files changed** tab. Reviewers see:

- **Added, removed, and updated packages** across both **direct** and **indirect (transitive)** dependencies inside lockfiles.
- **Known vulnerabilities** mapped from the GitHub Advisory Database with severity badges.
- **License metadata** (SPDX identifiers such as `MIT`, `Apache-2.0`, `BSD-3-Clause`, `GPL-3.0`, or `UNKNOWN`).
- **Package maturity signals**: Release date/age (helping reviewers spot brand-new or suspicious typosquatting packages) and number of dependent projects using that version.

Visual diffs help human reviewers, yet humans still overlook warnings under deadline pressure. Pairing Dependency Review with automated CI enforcement turns advisory metadata into a mandatory merge gate.

| Capability | Dependency review (PR UI rich diff) | `actions/dependency-review-action` | Post-merge Dependabot alerts |
|---|---|---|---|
| **Execution timing** | Interactive view on PR `Files changed` tab | Automated GitHub Actions check on `pull_request` | Continuous monitoring on default branch |
| **Blocks merge automatically** | No (informational UI for reviewers) | Yes (when paired with branch protection / ruleset required check) | No (alerts after merge) |
| **Checks vulnerability severity** | Displays all known advisories | Configurable threshold (`fail-on-severity`) | Reports all matching advisories |
| **Enforces SPDX license rules** | Displays detected licenses | Enforces `deny-licenses` or `allow-licenses` | Does not check licenses |
| **Evaluates transitive lockfile deltas** | Yes | Yes (plus Dependency Submission API snapshots for compiled builds) | Yes |

:::exam-lens Prerequisite for Dependency Review and license policy rules
On GH-500, verify two architectural prerequisites before recommending Dependency Review:
1. The **Dependency graph** must be enabled on the repository (and **GitHub Code Security** licensed for private/internal repositories).
2. In `actions/dependency-review-action`, **`allow-licenses` and `deny-licenses` are mutually exclusive**: you cannot specify both inputs in the same step. Choose an allowlist (`allow-licenses`) for strict regulated products that permit only `MIT`, `Apache-2.0`, or `BSD-3-Clause`, or a denylist (`deny-licenses`) when only specific copyleft licenses such as `GPL-3.0` and `AGPL-3.0` are prohibited.
:::

## Automating enforcement with `actions/dependency-review-action`

To turn dependency review into a required status check, add a GitHub Actions workflow triggered on `pull_request` and require that check inside a repository **ruleset** or branch protection rule. Notice the `permissions` block and key configuration inputs:

```yaml
name: Dependency Review Gate
on:
  pull_request:
    branches: [ main, "release/*" ]

permissions:
  contents: read
  pull-requests: write

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Enforce vulnerability, license, and package policies
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          fail-on-scopes: runtime
          deny-licenses: GPL-3.0, AGPL-3.0, LGPL-3.0
          deny-packages: pkg:npm/event-stream, pkg:npm/ua-parser-js@0.7.29
          warn-only: false
          comment-summary-in-pr: on-failure
```

Understanding how each input behaves prevents false assumptions during rollout:

- **`fail-on-severity`**: Fails the check if any added or updated dependency introduces a vulnerability at or above the chosen threshold (`low`, `moderate`, `high`, or `critical`).
- **`fail-on-scopes`**: Controls whether checks fail only on `runtime` dependencies or also on `development` dependencies (default evaluates `runtime`). Note that if a lockfile lacks scope metadata, packages are typically treated conservatively as `runtime`.
- **`deny-licenses` vs `allow-licenses`**: Checks detected SPDX license strings. Use **`allow-licenses`** when Legal requires explicit approval of unknown or custom licenses (`UNKNOWN` packages fail an `allow-licenses` check unless exempted via `allow-dependencies-licenses`).
- **`deny-packages` and `deny-groups`**: Block known compromised packages or specific npm/Maven namespaces by Package URL (`purl`) even before a CVE is assigned.
- **`comment-summary-in-pr`**: Posts a concise markdown table directly on the PR (`always`, `on-failure`, or `never`), requiring `pull-requests: write` permission in the workflow token. For forked public repository PRs where `pull-requests: write` is restricted on untrusted forks, set `comment-summary-in-pr: never` or guard comment steps explicitly.
- **`warn-only: true`**: Useful during week one of adoption to collect policy violations and post PR comments without blocking merges while teams clear noisy `UNKNOWN` license metadata or document existing license exceptions in `allow-dependencies-licenses`.
- **`external-dependency-submission-wait-timeout`**: When combining `actions/dependency-review-action` with a separate build job or workflow submitting Maven/Gradle snapshots via the Dependency Submission API, configure the action to wait for the head commit's dependency snapshot before comparing against the base branch.

## Handling compiled builds via Dependency Review API and Submission API

In Java (Maven/Gradle), C/C++, or Rust projects that do not commit resolved lockfiles (or when conditional build flags change dependencies), static manifest diffs in a pull request cannot see transitive packages. GitHub supports combining two APIs in CI:

1. In the PR workflow, build the project and submit the head commit's resolved dependency snapshot to the **Dependency Submission API** (using an ecosystem action such as `gradle/actions/dependency-submission` or `advanced-security/maven-dependency-submission-action`).
2. Compare that submitted snapshot against the base branch's dependency graph using the **Dependency Review REST API** (`GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}`) or `actions/dependency-review-action` configured to wait for / read submitted snapshots.

:::warning Fork PR token limitations with `actions/dependency-review-action`
When a contributor opens a pull request from an external **fork** on a public repository, GitHub provides a read-only `GITHUB_TOKEN` to `pull_request` workflows for security. Setting `comment-summary-in-pr: on-failure` or `always` will fail to post the PR comment with a 403 permission error unless guarded or disabled for fork PRs, even though the dependency comparison check itself succeeds with `contents: read`.
:::

## Testing the Dependency Review REST API with the CLI

Platform engineers can test branch-to-branch dependency comparisons directly from the terminal using `gh api` before enforcing a workflow gate:

```bash
# Compare dependencies between main and a feature branch using the Dependency Review API
gh api "repos/octo-web/storefront/dependency-graph/compare/main...feature/pdf-export" \
  --jq '.[] | {
    change: .change_type,
    pkg: .package_url,
    license: .license,
    vulns: ([.vulnerabilities[]?.severity] | join(","))
  }'
```

Inspecting `.change_type` (`added`, `removed`), `.license`, and `.vulnerabilities` confirms exactly what `actions/dependency-review-action` sees on the pull request delta.

:::predict Predict before checking: a developer opens a PR upgrading `express` from `4.17.1` (which had a known moderate vulnerability) to `4.19.2` (patched), while `package-lock.json` still contains an untouched existing `high` vulnerability in an unrelated package `lodash` already on `main`. Your workflow runs `actions/dependency-review-action@v4` with `fail-on-severity: high`. Will the PR fail?
No. The Dependency Review compare engine evaluates only **changed** dependencies introduced in the PR diff (`4.19.2` of `express`). Because `lodash` was already present at that exact version on `main` and was not added or updated in this PR, the Dependency Review check passes.
:::

## Preventing future license and transitive surprises

Returning to the post-merge Legal and AppSec escalation:

- **Enable Dependency Review and add `actions/dependency-review-action@v4`** to every repository workflow on `pull_request`, setting `fail-on-severity: high` and `deny-licenses: GPL-3.0, AGPL-3.0` (or an explicit `allow-licenses` policy approved by Legal).
- **Require the `dependency-review` job status check** in an organization repository ruleset targeting `main` and `release/*` so no oversized lockfile diff can merge without automated transitive vulnerability and license verification.
