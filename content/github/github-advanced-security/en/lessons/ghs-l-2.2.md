---
id: ghs-l-2.2
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-2.2]
lang: en
title: "Preventing secret exposure with push protection and validity checks"
summary: "Block hardcoded credentials before they reach remote repositories using push protection, understand what triggers blocks across CLI and web edits, and prioritize active leaks with partner validity checks."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Push protection", "Partner patterns"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
    title: "Secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Secret scanning", "entire Git history"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Afternoon push rejection on the release branch
At 15:10, a backend engineer runs `git push origin feature/webhook-sync` and GitHub rejects the push with `GH013: Repository rule violations found` and a URL pointing to a secret detected in `config/webhooks.json`. The engineer considers clicking the bypass link to ship faster, while the security lead notices two older secret alerts in the same repository marked `active` versus `inactive`. Understanding exactly when push protection blocks, when bypasses create alerts, and what validity checks prove keeps the credential out of Git history.
:::

## How push protection stops leaks before they land

**Push protection** moves secret detection from post-merge alerting to pre-receive prevention. When enabled on a repository (or enabled at the user level for pushes to public repositories), GitHub inspects every incoming push object before updating branch or tag references. If a commit contains a supported secret, GitHub aborts the push and prints:

- The **secret type** (such as a GitHub personal access token, AWS access key, or Stripe key).
- The exact **commit SHA**, **file path**, and **line number** inside the push payload.
- Remediation instructions explaining how to remove the secret and amend or rebase the commit, plus a unique **bypass URL** (governed by repository bypass rules or delegated bypass).

Push protection evaluates commits across three entry points:

1. **Git CLI / IDE pushes** over HTTPS or SSH (`git push`).
2. **GitHub web interface edits**, file creations, and file uploads.
3. **API-driven commits** and automated tool pushes unless the actor holds an explicit delegated bypass exemption.

Because the rejected commits never update remote refs, no secret scanning alert is generated when the developer removes the token locally and re-pushes. Removing a token from a single commit or amending `HEAD` before pushing eliminates key rotation overhead altogether.

## What patterns push protection can block

Not every secret pattern runs in push protection by default. Because blocking a push interrupts a developer immediately, GitHub restricts push protection to patterns with high precision and low false-positive rates, or patterns explicitly opted into blocking:

| Control | Timing | Secret types evaluated | Action when a secret matches |
|---|---|---|---|
| **Push protection (partner patterns)** | Pre-receive (before push completes) | Supported partner tokens in GitHub's partner program | Blocks push; user must remove secret or request/execute bypass |
| **Push protection (generic patterns)** | Pre-receive (when generic scanning and push protection are enabled) | Structured non-provider secrets (private keys, DB connection strings) | Blocks push when enabled in repository/organization configuration |
| **Push protection (custom patterns)** | Pre-receive (only if explicitly enabled per custom pattern) | Organization/repo/enterprise regex patterns | Alerts only by default; blocks push once author promotes pattern to push protection |
| **Historical secret scanning** | Asynchronous (post-push / rescan) | All enabled partner, generic, AI, and custom patterns | Generates open alert on Security tab; does not revert push |
| **Validity checks** | On-demand or automatic partner check | Supported partner tokens (e.g., GitHub, AWS, Azure, Slack, Google) | Queries partner API to report `active`, `inactive`, or `unknown` status |

:::exam-lens What happens to non-HEAD commits in a multi-commit push
Suppose a developer commits a Stripe secret key in commit `A`, notices the mistake, deletes the key in commit `B`, and then runs `git push` sending both `A` and `B` together. Push protection scans **every commit in the push**, not only the final tree at `B`. GitHub blocks the entire push because commit `A` would enter the repository's Git history. The developer must squash or interactively rebase (`git rebase -i`) to remove the secret from commit `A` before pushing.
:::

## Understanding validity checks for faster triage

When historical secret scanning uncovers dozens of alerts, teams struggle to distinguish live production credentials from keys rotated three years ago. **Validity checks** solve this prioritization problem by verifying whether a detected partner credential is still live against the issuing provider's validation endpoint without developers manually testing credentials in production scripts.

GitHub reports three validity states on supported secret alerts:

- **`active`**: The provider confirmed the credential is currently valid and usable. Treat `active` alerts as immediate P0/P1 incidents requiring key revocation and access-log inspection.
- **`inactive`**: The provider confirmed the credential has been revoked, expired, or disabled. While you still document and close the alert (typically as `revoked` after verifying no replacement key shares the same pattern), inactive keys do not present active exploitation risk.
- **`unknown`**: GitHub could not verify validity, either because the partner does not yet participate in validity checks, the pattern is a generic or custom pattern without a validation endpoint, or a transient provider error occurred.

Administrators can enable **automatic validity checks** at the repository or organization level (so GitHub checks supported tokens automatically upon detection) and also click **Check validity** (or call the REST API) for an on-demand re-check after rotating a secret at the cloud provider.

:::warning Relying on `unknown` as safe, or bypassing push protection casually
An `unknown` validity status never means a secret is harmless; custom internal tokens and generic database passwords always show `unknown` because GitHub has no external endpoint to verify them. Similarly, if a developer bypasses push protection using **"It's used in tests"** or **"I'll fix it later"**, GitHub allows the push through **and immediately creates an alert** (or logs the bypass event in Security Overview and the audit log) so security teams retain visibility.
:::

## Fixing a blocked push cleanly and checking validity via CLI

When push protection blocks a local push, never use a bypass just to save two minutes. Instead, strip the credential from the offending commit(s), move the value into an environment variable or GitHub Actions secret, and re-push. The terminal sequence below shows a real `GH013` block, history cleanup on the unpushed commit, and querying alert validity via `gh api`:

```text
remote: error: GH013: Repository rule violations found for refs/heads/feature/webhook-sync.
remote: Review all findings at https://github.com/octo-fintech/billing/security/secret-scanning/unblock-secret/...
remote:
remote:       [GitHub Personal Access Token]
remote:        locations:
remote:          - commit: 9f4c21a8e7b1d302...
remote:            path: config/webhooks.json:14
```

To remediate locally before the secret ever reaches GitHub:

```bash
# 1. Remove the secret from config/webhooks.json (use env var reference instead)
# 2. If the secret was in the latest unpushed commit, amend it; if earlier, rebase interactively
git add config/webhooks.json
git commit --amend --no-edit
git push origin feature/webhook-sync

# 3. After enabling validity checks, list all open alerts that are confirmed active
gh api "repos/octo-fintech/billing/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, type: .secret_type_display_name, validity: .validity, created: .created_at}'

# 4. Trigger an on-demand validity check via API after rotating a specific alert's token
gh api --method POST repos/octo-fintech/billing/secret-scanning/alerts/18/check-validity
```

Note that `git commit --amend` works only when the secret lives in the most recent unpushed commit. If the secret appeared two commits back in an unpushed series of three commits, `git rebase -i origin/main` lets you `edit` that specific commit, remove the secret, and replay the remaining commits cleanly.

:::predict Predict before checking: push protection blocks a push containing a secret in `tests/mock_auth.py`. The developer clicks the bypass URL and chooses **It's used in tests**. Does GitHub create a secret scanning alert or suppress it?
GitHub **creates a secret scanning alert** (closed/resolved or tracked according to the bypass reason and repository settings) and records the bypass in the **audit log** and Security Overview bypass metrics. Choosing **"I'll fix it later"** opens an **open** secret scanning alert immediately so security reviewers can track remediation. Only removing the secret before pushing avoids creating a secret record in Git history.
:::

## Wrapping up the afternoon push incident

Back on `feature/webhook-sync`, the backend engineer should **not** click the bypass link for a real webhook token:

- **Amend or rebase locally**: Remove the token from `config/webhooks.json`, replace it with a runtime environment variable, amend commit `9f4c21a8e7b1d302`, and push cleanly. No credential ever enters GitHub, so no rotation is needed.
- **Triage the two existing alerts by validity**: Run an on-demand or automatic validity check on the repository's older alerts. Immediately revoke the `active` credential at its provider, verify the `inactive` alert was already disabled, and resolve both alerts with accurate closure reasons.
