---
id: ghs-l-5.5
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-5.5]
lang: en
title: "Shifting left with preventive security across push, PR, and dependency layers"
summary: "Combine Secret Protection push protection, pull request CodeQL and Dependency Review checks, and continuous Dependabot automation into a layered prevention-first SDLC."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["push protection"]
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/about-dependency-review
    title: "Dependency review (GitHub Docs)"
    checked: 2026-12-30
    expect: ["dependency review"]
  - url: https://docs.github.com/en/code-security/code-scanning/managing-code-scanning-alerts/triaging-code-scanning-alerts-in-pull-requests
    title: "Triaging code scanning alerts in pull requests (GitHub Docs)"
    checked: 2026-12-30
    expect: ["triaging code scanning alerts in pull requests"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Breaking the post-merge remediation cycle
A fast-moving e-commerce team previously relied on weekly post-merge scans and monthly manual audit spreadsheets. Every Monday, engineers spent hours rotating leaked cloud keys from Git history, reverting pull requests that pulled GPL-licensed or vulnerable npm packages, and patching SQL injections already deployed to staging. Redesigning their SDLC around layered prevention-first checks stops secrets at `git push` and catches vulnerable code and dependencies inside the pull request before merge.
:::

## Prevention-first vs. detect-and-remediate-later

Traditional security programs scan `main` after code merges and file Jira tickets days or weeks later. By then, leaked credentials already reside in Git history and shared forks, vulnerable dependencies have entered staging builds, and developers have moved on to other features.

**Shift-left (prevention-first) security** moves detection as close to code authoring as possible across three enforcement checkpoints:

1. **Push time (`git push` / web editor commit)**: Blocks hardcoded credentials before they ever enter remote Git history.
2. **Pull request time (pre-merge)**: Evaluates code diff vulnerabilities, introduced dependency CVEs, and license compliance before code lands on protected branches.
3. **Continuous base-branch monitoring**: Catches newly disclosed CVEs and new CodeQL query detections in existing code and opens automated remediation pull requests.

| SDLC checkpoint | Preventive GitHub feature | What it stops before reaching `main` | Developer remediation speed |
|---|---|---|---|
| **Push / commit** | Secret Protection **Push Protection** (and custom patterns) | API tokens, cloud keys, private keys, custom internal secrets | Immediate local removal and `git commit --amend` before remote history stores the secret |
| **Pull request (code)** | **Code Security (CodeQL)** + **Copilot Autofix** + severity ruleset | Newly introduced injection, XSS, auth, and path flaws | Minutes via inline PR annotation and one-click Autofix suggestion |
| **Pull request (deps)** | **Dependency Review** (`dependency-review-action`) | Newly added vulnerable packages and disallowed open-source licenses | Minutes via swapping package version in PR before merge |
| **Default branch (post-merge)** | **Dependabot security updates** + scheduled CodeQL + **Security campaigns** | Zero-day CVEs disclosed after merge and newly added CodeQL rules | Automated Dependabot PRs and campaign Autofix batches |

## Layer 1: Preventing secret leaks at push time

Once a secret lands in a Git commit on a shared remote branch, deleting it in a later commit does not revoke it; anyone who fetched the history still holds the credential, forcing full credential rotation and history rewriting.

**Push Protection** (part of GitHub Secret Protection) inspects commits synchronously during `git push`, web UI edits, and API file writes against GitHub partner patterns and **configured custom patterns** (when enabled for push protection). When a match occurs:

- GitHub rejects the push before the commit reaches the remote branch.
- The terminal output identifies the exact file, line number, and secret type (for example, `Amazon AWS Access Key ID` or a custom internal signing token), along with a one-time URL if a bypass workflow is permitted.
- If **delegated bypass** is active, developers cannot self-approve exceptions; a Security Manager reviews the justification before permitting a push (for example, an intentional unit-test fixture string).

:::exam-lens Why Push Protection beats post-merge secret scanning
Post-merge secret scanning detects leaked credentials **after** the commit is already stored in remote history, requiring immediate key revocation and rotation. **Push Protection** prevents the secret from entering the remote repository in the first place, eliminating costly incident-response rotations for accidental developer commits.
:::

## Layer 2: Pre-merge CodeQL and Dependency Review gates

At the pull request boundary, two complementary checks inspect **only the net security delta** introduced by the PR without holding developers hostage to unrelated legacy debt:

1. **Pull request Code Security checks**: Running CodeQL (and third-party SARIF tools) on `pull_request` analyzes the PR merge commit and compares findings against the base branch. Combined with a **code scanning protection ruleset** (`High or higher` for security alerts), any newly introduced flaw blocks merge and presents **Copilot Autofix** inline so the author resolves it inside the same PR.
2. **Dependency Review and `actions/dependency-review-action`**: Inspects changes to manifest and lockfiles (`package-lock.json`, `pom.xml`, `go.mod`, `requirements.txt`, `Cargo.lock`) in the pull request diff. Every PR displays a rich **Dependency Review** diff in the **Files changed** tab highlighting added, updated, or removed packages and any known **GitHub Advisory Database** CVEs.

Enforcing Dependency Review as a hard pre-merge gate requires adding the **`actions/dependency-review-action`** workflow and marking its check as required in repository rulesets:

```yaml
name: "Dependency Review"

on:
  pull_request:
    branches: ["main"]

permissions:
  contents: read

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Repository
        uses: actions/checkout@v4

      - name: Dependency Review
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
          comment-summary-in-pr: always
```

This workflow rejects pull requests that introduce any dependency version with a `high` or `critical` vulnerability (`fail-on-severity: high`) or any package carrying a restricted copyleft license (`deny-licenses`), while posting a clear summary comment directly on the PR. Notice that you can also use `allow-licenses` instead of `deny-licenses` (mutually exclusive) when legal policy mandates an explicit allowlist such as `MIT, Apache-2.0, BSD-3-Clause`.

:::warning Required status checks need consistent triggers
If you mark `dependency-review` or `CodeQL` as a **required status check** in a repository ruleset or branch protection rule, ensure the workflow triggers on `pull_request` targeting `main` without skipping non-manifest PRs via `on.pull_request.paths`. The `dependency-review-action` completes in seconds on PRs with no manifest edits, keeping merge checks satisfied cleanly.
:::

## Layer 3: Continuous post-merge resilience

Preventive push and PR gates stop **known** secrets and vulnerabilities at entry time, yet code that passed cleanly in January can become vulnerable in March when a new CVE is published in the GitHub Advisory Database or a new CodeQL query ships.

Closing that post-merge window completes the shift-left loop:

- **Dependabot alerts and security updates**: Continuously cross-references the dependency graph against newly reviewed GHSA records and automatically opens targeted PRs bumping vulnerable packages to patched versions.
- **Dependabot version updates with `groups`**: Keeps dependencies fresh proactively via `.github/dependabot.yml` schedules and groups minor/patch bumps into batched PRs so security updates apply smoothly without breaking major APIs.
- **Scheduled CodeQL runs**: Weekly or nightly `schedule` triggers re-evaluate `main` against updated CodeQL query packs, surfacing newly detectable patterns into **Security campaigns** where Agentic or Copilot Autofix accelerates remediation.

When designing `.github/dependabot.yml` for Layer 3 resilience, group related dependencies into single batched PRs (for example, grouping `@aws-sdk/*` minor and patch updates weekly) and configure `open-pull-requests-limit` thoughtfully so engineering teams review fewer, well-tested dependency PRs instead of dozens of fragmented alerts. Combined with push protection at Layer 1 and PR checks at Layer 2, continuous base-branch automation prevents technical debt from compounding silently.

:::predict Predict before checking: an engineer adds a new dependency `"evil-utils": "1.0.2"` (known `Critical` CVE and `AGPL-3.0` license) to `package.json` and `package-lock.json` in a PR targeting `main`. Secret Protection Push Protection passes, and CodeQL finds zero issues in the application's `.js` files. Which shift-left control stops this PR before merge?
**Dependency Review (`actions/dependency-review-action`)** paired with a required status check in the repository ruleset. Push Protection only checks for secrets, and CodeQL analyzes source code rather than third-party package license or advisory metadata. Dependency Review inspects the manifest diff and fails the PR on both `fail-on-severity` and `deny-licenses`.
:::

Returning to the e-commerce engineering team, turning on **Push Protection** across all repositories, pairing **CodeQL PR rulesets** with **Copilot Autofix**, enforcing `actions/dependency-review-action` for High+ CVEs and restricted licenses, and keeping **Dependabot security updates** active on `main` eliminates post-merge credential rotations and catches risky changes before review finishes.
