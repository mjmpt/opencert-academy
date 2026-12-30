---
id: ghs-l-1.2
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-1.2]
lang: en
title: "Applying secure SDLC and prevention-first versus gate-based strategies"
summary: "Design shift-left controls across coding, pull requests, and merges by balancing prevention-first push and PR blocks against post-merge detection and gate-based workflows."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Push protection", "Partner patterns"]
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/about-dependency-review
    title: "Dependency review (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependency review", "pull request"]
  - url: https://docs.github.com/en/code-security/security-overview/about-security-overview
    title: "Security overview (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Security overview", "secret risk assessment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-incident engineering retrospective
During a quarterly release, a developer accidentally committed a staging database password on a feature branch, fixed it in a follow-up commit, and merged the pull request. Because the team only reviewed post-merge secret scanning alerts once a week, the credential remained inside Git history for five days before an incident responder noticed it. Meanwhile, a separate team configured strict blocking checks on every low-severity code lint warning, stalling urgent hotfixes and driving engineers to request admin overrides.
:::

## Mapping security controls to the SDLC

A **secure software development lifecycle (SDLC)** embeds verification into every developer stage instead of treating security as a manual audit right before production deployment. On GitHub, each stage maps to distinct mechanisms with different feedback latency and remediation cost:

1. **Authoring and local commit**: Developers configure `.gitignore`, pre-commit hooks, and IDE checks, and avoid placing tokens in source files, tests, or workflow definitions. Local hooks help catch mistakes early, yet they can be skipped with `--no-verify`, so organizations cannot rely on client-side checks alone.
2. **Push to remote (`git push`)**: **Push protection** evaluates commits server-side before references update on GitHub. Blocking a secret here prevents the credential from ever entering remote Git history, eliminating the need to rotate an exposed key or rewrite commit history with `git filter-repo`.
3. **Pull request and merge (`pull_request`)**: **CodeQL pull request scans**, **Dependency Review Action** checks, and **branch rulesets** inspect only the changes introduced by the branch before code lands on `main`. Blocking a merge when a pull request adds a critical-severity library or a high-severity SQL injection keeps `main` clean.
4. **Post-merge and continuous monitoring**: Scheduled **CodeQL** runs, historical **secret scanning**, and **Dependabot alerts** catch newly disclosed CVEs and newly added secret patterns in code that was safe at the time it merged.

Shifting security left lowers both engineering effort and incident blast radius. Removing a secret before `git push` succeeds takes thirty seconds; revoking a leaked production key, auditing cloud logs, purging Git history across developer clones, and closing an open incident ticket can take hours.

## Prevention-first versus gate-based strategies

Security architects choose between **prevention-first** controls (stopping risky changes before they enter a branch or repository) and **gate-based / detection** workflows (allowing commits or builds to proceed while flagging findings for review or blocking only at release gates). Neither model fits every codebase blindly; enforcing hard merge blocks on noisy uncalibrated rules destroys developer trust, while relying strictly on passive alerts leaves production branches exposed.

| Strategy dimension | Prevention-first controls | Gate-based and detection controls |
|---|---|---|
| **Primary mechanisms** | Push protection, PR Dependency Review hard-fail, branch rulesets requiring CodeQL PR checks | Post-merge secret alerts, scheduled CodeQL scans, Dependabot alerts, manual security review gates |
| **Execution point** | Before commit lands (`git push`) or before PR merges | After code enters branch, or at scheduled/release checkpoints |
| **Remediation cost** | Very low (secret never enters remote history; bad package never merged) | Moderate to high (requires key rotation, history cleanup, or hotfix PR) |
| **False-positive impact** | High friction if uncalibrated (blocks developer workflow immediately) | Low immediate friction, higher alert backlog if unreviewed |
| **Best fit** | High-confidence rules: partner secret tokens, critical CVEs, banned licenses, high-precision CodeQL queries | Exploratory rule packs, legacy debt cleanup, newly disclosed CVEs on existing dependencies |

:::exam-lens Choosing the right control for the risk
On GH-500, look for signals about **confidence** and **blast radius**. High-confidence checks with irreversible consequences, such as hardcoded partner API keys entering Git history, demand **prevention-first** blocking via push protection. Broad legacy technical debt or noisy informational rules should run in **detection/advisory** mode first (or scoped to new PR diffs only) while teams burn down existing alerts through security campaigns.
:::

## Enforcing pull request gates without blocking legacy debt

Teams adopting GitHub Code Security on a ten-year-old monolith often hesitate to enable required status checks because the repository already has 400 existing CodeQL alerts or 30 outdated packages. GitHub resolves this tension by evaluating **pull request diffs** rather than failing a PR for pre-existing issues on untouched lines:

- **CodeQL on pull requests**: By default, CodeQL pull request analysis reports and fails status checks based on **new alerts introduced in the pull request** (and alerts whose severity meets the configured threshold in the repository's CodeQL settings, such as `Critical and High` or `All`), rather than blocking a developer who is fixing an unrelated bug.
- **Dependency Review Action**: Inspects the delta between the base branch and head branch in `package-lock.json`, `pom.xml`, `go.sum`, or other manifests. A pull request fails only when the diff **adds or upgrades** a dependency carrying a disallowed vulnerability or license.
- **Repository rulesets**: Replace legacy branch protection rules with composable organization or repository **rulesets** that require specific status checks (such as `CodeQL` or `Dependency Review`) and code scanning alert thresholds before merging to protected branches like `main` or `release/*`.

Below is a practical GitHub Actions workflow pattern that enforces pre-merge security gates on `pull_request` while scoping failures to high/critical risks:

```yaml
name: PR Security Gates
on:
  pull_request:
    branches: [ main ]

permissions:
  contents: read
  pull-requests: write
  security-events: read

jobs:
  dependency-gate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      - name: Check added dependencies and licenses
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
```

:::warning Push protection bypasses without governance
Enabling push protection alone does not guarantee zero leaked secrets if every developer with write access can click **bypass** with no oversight. Pair prevention-first push protection with **delegated bypass** so routine pushes stay fast while exceptions require approval from designated security reviewers or teams.
:::

## Balancing friction and coverage across teams

When rolling out secure SDLC practices across an organization, measure both **preventive blocks** and **alert remediation velocity** in **Security Overview**:

- **Enablement coverage**: Track which repositories have push protection, Dependabot security updates, and CodeQL enabled, focusing first on internet-facing services and repositories holding regulated data.
- **Bypass rate and false positives**: In Security Overview's secret scanning metrics, monitor how often developers bypass push protection and why (`false_positive`, `used_in_tests`, or `will_fix_later`). A spike in `false_positive` bypasses on a custom pattern signals that the pattern needs tighter context rules before keeping it in blocking mode.
- **Mean time to remediate (MTTR)**: Compare how quickly teams close newly introduced alerts versus historical backlog alerts. If PR checks block new flaws cleanly while security campaigns target the top 20 legacy alerts per sprint, both velocity and security posture improve together.

:::predict Predict before checking: a team enables `actions/dependency-review-action@v4` with `fail-on-severity: high` on `pull_request`, and a developer opens a PR modifying `README.md` in a repository that already has 15 high-severity Dependabot alerts in `package-lock.json`. Will the Dependency Review job fail that PR?
No. Dependency Review evaluates the **dependency changes (delta)** introduced by the pull request relative to the target branch. Because `README.md` introduces no vulnerable manifest or lockfile changes, the PR check passes, keeping existing backlog debt decoupled from unrelated feature work.
:::

## Decision lab: selecting SDLC controls by workload

Use the decision tree below to choose the right balance between prevention-first blocks and gate-based detection across different engineering scenarios.

```oca-lab
{
  "id": "ghs-l-1-2-sdlc-strategy",
  "type": "branch",
  "title": "SDLC strategy selector for engineering teams",
  "prompt": "Evaluate each repository scenario and choose the GitHub control strategy that prevents real leaks without stalling unrelated engineering work.",
  "trademark": "Illustrative security workflow scenario based on GitHub documentation. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "start": "payments-repo",
  "nodes": {
    "payments-repo": {
      "prompt": "Scenario 1: A payments microservice had a staging token pushed to a feature branch and later removed in a second commit. Which control prevents the credential from ever entering remote Git history?",
      "choices": [
        {
          "label": "Enable GitHub Secret Protection with push protection on the repository.",
          "verdict": "best",
          "outcome": "Prevention-first secret blocking applied",
          "explain": "Push protection inspects pushes server-side before remote refs update, stopping partner and generic secrets before they enter Git history.",
          "next": "legacy-monolith"
        },
        {
          "label": "Schedule a weekly Security Overview review of post-merge secret scanning alerts.",
          "verdict": "avoid",
          "outcome": "Post-merge exposure remains",
          "explain": "Post-merge alerts detect leaked secrets only after the commit is already stored in Git history, requiring credential rotation and history cleanup."
        }
      ]
    },
    "legacy-monolith": {
      "prompt": "Scenario 2: A legacy Java monolith has 250 existing CodeQL alerts and 18 open Dependabot alerts. Leadership wants to block new high-severity flaws in pull requests without freezing all bug fixes today. What should you configure?",
      "choices": [
        {
          "label": "Require CodeQL PR analysis (blocking only new high/critical alerts) and Dependency Review Action on pull requests, while organizing legacy debt into a security campaign.",
          "verdict": "best",
          "outcome": "Delta-scoped PR gates paired with campaign remediation",
          "explain": "PR checks evaluate changes introduced by the PR diff, preventing regressions without blocking unrelated fixes, while security campaigns burn down existing alerts."
        },
        {
          "label": "Block every pull request in the repository whenever any open Dependabot or CodeQL alert exists on the default branch.",
          "verdict": "avoid",
          "outcome": "Development halts on unrelated backlog",
          "explain": "Blocking all PRs for pre-existing default-branch debt stalls urgent patches and pushes teams to disable checks."
        }
      ]
    }
  }
}
```

## Applying the lessons from the retrospective

Returning to the quarterly release incident, two concrete changes eliminate both failure modes:

- **Stop secrets at the door**: Enable **push protection** so a staging database password or API key is rejected before the first commit leaves the developer's workstation, rather than waiting days for a post-merge alert review.
- **Scope PR gates to diffs and high-signal severities**: Require CodeQL PR checks and `actions/dependency-review-action` at `high` or `critical` severity through repository rulesets, while managing lower-severity informational findings and historical debt through scheduled scans and security campaigns.
