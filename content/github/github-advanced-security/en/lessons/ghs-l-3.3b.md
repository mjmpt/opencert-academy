---
id: ghs-l-3.3b
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-3.3]
lang: en
title: "Advanced Dependabot version updates, grouping, cooldowns, and auto-triage"
summary: "Author production-ready .github/dependabot.yml files with grouped updates, release cooldowns, ignore rules, and private registries, and filter Dependabot alert noise with auto-dismiss and auto-triage rules."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-version-updates/about-dependabot-version-updates
    title: "Dependabot version updates (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot version updates", "dependabot.yml"]
  - url: https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference
    title: "Dependabot options reference (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot options reference", "package-ecosystem"]
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-alerts/about-dependabot-alerts
    title: "Dependabot alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot alerts", "GitHub Advisory Database"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tuesday PR noise and supply-chain compromise defense
Your platform team turned on basic Dependabot version updates across a monorepo containing an npm web app and 12 GitHub Actions workflows. Within one week, Dependabot opened 26 separate pull requests for minor patch releases, overwhelming CI runners and reviewers. Even worse, security architecture wants a buffer period so Dependabot never auto-proposes a newly published npm package within hours of release (reducing exposure to short-lived registry hijacks before maintainers yank bad releases), while keeping development-only Dependabot alert noise manageable.
:::

## Core structure of `.github/dependabot.yml`

**Dependabot version updates** keep packages and GitHub Actions current proactively, even when no known vulnerability exists. Unlike Dependabot security updates (which activate from a toggle), version updates are enabled only by committing `.github/dependabot.yml` on the repository's **default branch**.

Every `dependabot.yml` file requires `version: 2` and an `updates:` list where each entry declares three mandatory keys:

1. **`package-ecosystem`**: Package manager or ecosystem identifier (`npm`, `pip`, `maven`, `gomod`, `cargo`, `docker`, `terraform`, `github-actions`, and others).
2. **`directory`** (or **`directories`** list for monorepos): Location of the manifest or workflow files relative to repository root (for example `"/"`, `"/apps/web"`, or `["/services/auth", "/services/billing"]`).
3. **`schedule.interval`**: Cadence (`daily`, `weekly`, `monthly`, `quarterly`, `semiannually`, `yearly`, or `cron`), with optional `day`, `time`, and `timezone` keys.

Remember to add a dedicated `package-ecosystem: "github-actions"` block targeting `directory: "/"` so third-party workflow actions (such as `actions/checkout` or `actions/dependency-review-action`) stay patched alongside application libraries.

## Taming PR volume and supply-chain risk with `groups`, `cooldown`, and `ignore`

Unconfigured version updates generate one PR per outdated package. Mature teams combine `groups`, `cooldown`, `ignore`, and `open-pull-requests-limit` inside `.github/dependabot.yml` to turn 26 noisy PRs into one clean weekly bundle:

| `dependabot.yml` option | Purpose | Also affects security updates | Example behavior |
|---|---|---|---|
| **`groups`** | Combines multiple package updates into one grouped PR by pattern, dependency type, or update type | Yes (when `applies-to: security-updates` is set, or with grouped security updates) | Group all `minor` and `patch` npm updates into one weekly PR |
| **`cooldown`** | Delays opening version update PRs for newly published package versions | No (security patches must land promptly) | Wait 7 days (`default-days: 7`) before opening PRs for newly released versions |
| **`ignore`** | Skips specified packages or version ranges (`semver-major`, `semver-minor`, `semver-patch`) | Yes (for matching version ranges) | Ignore `version-update:semver-major` for `react` until planned sprint |
| **`open-pull-requests-limit`** | Caps maximum simultaneous open version-update PRs for an ecosystem entry (default 5) | No (security updates use a separate PR quota) | Set `open-pull-requests-limit: 10` or `0` to pause version PRs temporarily |
| **`allow`** | Restricts updates strictly to listed `dependency-name` or `dependency-type` (`direct`, `indirect`, `production`, `development`) | Yes | Update only `production` dependencies in a stability-sensitive service |
| **`registries`** | Authenticates against private npm, Maven, PyPI, or Docker registries using Dependabot secrets | Yes | Pull internal `@octo/*` packages from GitHub Packages or Artifactory |

Notice the **`cooldown`** option (`default-days`, `semver-major-days`, `semver-minor-days`, `semver-patch-days`, `include`, `exclude`): when an attacker compromises a maintainer's npm or PyPI account and publishes a poisoned patch version, malicious releases are frequently detected and unpublished within 24 to 72 hours. Setting a 5-day or 7-day `cooldown` on routine version updates prevents Dependabot from rushing an unvetted brand-new release into your PR queue, while **security updates** bypass cooldown delays so verified CVE fixes still arrive immediately.

:::exam-lens Knowing `applies-to` inside `groups` and `multi-ecosystem-groups`
On GH-500, pay close attention to `groups` configuration details:
- By default, a `groups` rule inside an `updates` entry applies to **`version-updates`** unless you explicitly set `applies-to: security-updates` (or enable grouped security updates).
- Top-level **`multi-ecosystem-groups`** lets you bundle cross-ecosystem updates (such as matching Docker base image and Python package bumps) into a single coordinated PR when an application spans multiple manifests.
- Setting **`open-pull-requests-limit: 0`** disables Dependabot **version updates** for that ecosystem while still allowing `.github/dependabot.yml` settings like `labels`, `assignees`, or `registries` to guide **security updates**.
:::

## Filtering Dependabot alert noise with auto-triage rules

Grouping reduces pull request noise, while **Dependabot auto-dismiss and auto-triage rules** reduce **alert** noise on the Security tab without turning off vulnerability scanning:

- **GitHub-curated preset rules**: Organizations can enable GitHub's built-in rule to automatically dismiss low-impact alerts (for example, specific vulnerabilities in development-only dependencies or alerts unlikely to affect standard usage) so teams focus on production risk.
- **Custom auto-triage rules** (available with **GitHub Code Security** at the organization level): Security managers define custom rules matching metadata fields such as **CVE/GHSA ID**, **CWE**, **severity**, **EPSS score**, **package name**, **ecosystem**, or **dependency scope** (`development` vs `runtime`). Matching alerts can be automatically dismissed (`tolerable_risk`, `not_used`, etc.) or flagged for priority attention, while remaining inspectable and reversible in the Security tab if context changes.

:::warning `ignore` in `dependabot.yml` vs auto-triage rules
Adding an `ignore` entry in `.github/dependabot.yml` does **not** dismiss or hide a Dependabot alert on the Security tab; it only stops Dependabot from raising an automated PR. Conversely, an organization **auto-triage rule** automatically dismisses matching **alerts** (which also prevents security update PRs for those dismissed alerts). Choose `ignore` when you want to track the vulnerability alert manually without automated PRs, and use auto-triage rules when your organization formally accepts or filters out a class of alerts.
:::

## Code lab: configuring grouped updates and cooldowns in `.github/dependabot.yml`

Complete the `.github/dependabot.yml` configuration below to monitor both `npm` (in `/apps/web`) and `github-actions` (in `/`) weekly, add a 7-day release `cooldown`, group minor/patch npm updates, and cap open npm pull requests at 5.

```oca-lab
{
  "id": "ghs-l-3-3b-dependabot-yml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/dependabot.yml",
  "title": "Configure grouped Dependabot version updates with a cooldown",
  "prompt": "Update .github/dependabot.yml so version is 2, npm monitors /apps/web weekly with a 7-day cooldown, minor/patch updates are grouped under npm-minor-patch, open-pull-requests-limit is 5, and github-actions is monitored weekly at /.",
  "trademark": "Illustrative configuration based on GitHub Dependabot documentation. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "starter": "version: TODO\nupdates:\n  - package-ecosystem: \"npm\"\n    directory: \"/apps/web\"\n    schedule:\n      interval: \"TODO\"\n    open-pull-requests-limit: TODO\n    cooldown:\n      default-days: TODO\n    groups:\n      npm-minor-patch:\n        update-types:\n          - \"minor\"\n          - \"patch\"\n  - package-ecosystem: \"TODO\"\n    directory: \"/\"\n    schedule:\n      interval: \"weekly\"\n",
  "hint": "Set version: 2, interval: \"weekly\", open-pull-requests-limit: 5, cooldown default-days: 7, and second package-ecosystem: \"github-actions\".",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with the required Dependabot v2 configuration value."
    }
  ],
  "tests": [
    {
      "name": "Sets Dependabot configuration version to 2",
      "mustMatch": "^version: +2 *\\r?$",
      "okMsg": "Top-level version: 2 matches the current Dependabot schema.",
      "failMsg": "Set version: 2 at the top of .github/dependabot.yml."
    },
    {
      "name": "Schedules weekly npm updates and caps open PRs at 5",
      "mustMatch": "interval: +[\"']?weekly[\"']?[\\s\\S]*open-pull-requests-limit: +5",
      "okMsg": "Weekly schedule and PR cap keep pull request volume predictable.",
      "failMsg": "Set schedule.interval to \"weekly\" and open-pull-requests-limit to 5."
    },
    {
      "name": "Adds a 7-day release cooldown on npm updates",
      "mustMatch": "cooldown:\\s*\\r?\\n\\s+default-days: +7",
      "okMsg": "7-day cooldown delays version PRs for newly published releases.",
      "failMsg": "Set cooldown default-days: 7."
    },
    {
      "name": "Includes github-actions package-ecosystem",
      "mustMatch": "package-ecosystem: +[\"']?github-actions[\"']?",
      "okMsg": "github-actions ecosystem keeps workflow action versions updated.",
      "failMsg": "Set the second package-ecosystem to \"github-actions\"."
    }
  ]
}
```

## Checking Dependabot update job status via CLI

After merging `.github/dependabot.yml` to `main`, verify that GitHub parsed the file without syntax errors and inspect open Dependabot PRs using the `gh` CLI:

```bash
# List open pull requests authored by Dependabot in the repository
gh pr list --repo octo-web/monorepo --author "app/dependabot" \
  --json number,title,headRefName,createdAt

# Verify .github/dependabot.yml is present on the default branch
gh api repos/octo-web/monorepo/contents/.github/dependabot.yml \
  --jq '{name: .name, path: .path, html_url: .html_url}'
```

Also inspect **Insights** -> **Dependency graph** -> **Dependabot** in the repository UI to see the timestamp of the last update check and any YAML parsing warnings or private registry authentication errors.

:::predict Predict before checking: you add `cooldown: { default-days: 7 }` to `.github/dependabot.yml` for `npm`, and two days later a security researcher publishes `lodash@4.17.21` to patch a newly disclosed critical CVE, triggering a Dependabot alert. Will `cooldown` delay Dependabot's security update PR for `lodash` for seven days?
No. **`cooldown` applies to Dependabot version updates**, not Dependabot security updates. Because `lodash` has an open Dependabot security alert and a patched version exists, Dependabot security updates raises the patch PR promptly without waiting out the 7-day version-update cooldown.
:::

## Bringing PR volume and alert noise under control

Returning to the Tuesday platform engineering request:

- **Bundle routine bumps**: Define `groups` for `minor` and `patch` updates across `npm` and `github-actions` on a `weekly` schedule, paired with `open-pull-requests-limit: 5`, collapsing 26 individual PRs into predictable weekly batches.
- **Buffer risky fresh releases**: Add `cooldown: { default-days: 7 }` so version updates wait a week before proposing newly published releases, while security updates remain unblocked.
- **Filter non-actionable alerts centrally**: Enable GitHub Code Security custom **auto-triage rules** at the organization level to auto-dismiss documented low-risk `development`-scope alerts while retaining audit visibility.
