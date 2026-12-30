---
id: ghs-l-2.4
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-2.4]
lang: en
title: "Delegated bypass policies, alert recipients, and path exclusions"
summary: "Configure role-based and delegated bypass policies for push protection, route alerts to additional security recipients, and suppress noisy test directories with .github/secret_scanning.yml."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/using-advanced-secret-scanning-and-push-protection-features/delegated-bypass-for-push-protection/about-delegated-bypass-for-push-protection
    title: "Delegated bypass for push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Delegated bypass for push protection", "Requests expire after 7 days"]
  - url: https://docs.github.com/en/code-security/secret-scanning/using-advanced-secret-scanning-and-push-protection-features/excluding-folders-and-files-from-secret-scanning
    title: "Excluding folders and files from secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Excluding folders and files from secret scanning", "secret_scanning.yml"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Push protection", "Partner patterns"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Compliance audit and noisy CI monorepo ticket
Two teams come to your platform security desk on the same afternoon. Compliance demands that regular developers in the `core-banking` repository stop bypassing push protection without peer security sign-off, while a nightly data-migration bot must not stall. Meanwhile, the QA team in a separate `e2e-suite` monorepo gets flooded with secret alerts whenever integration specs commit synthetic mock tokens inside `fixtures/mock-keys/`. Both teams need targeted controls without disabling Secret Protection.
:::

## Governing push protection with delegated bypass

By default, push protection lets any collaborator with write access bypass a block by clicking the unblock URL and choosing a reason. In regulated organizations, self-bypass leaves a compliance gap because one person can both introduce a secret and waive the guard.

**Delegated bypass for push protection** (available on organization-owned repositories on GitHub Team or Enterprise with GitHub Secret Protection enabled) replaces self-service overrides with an approval workflow:

- **Direct bypass list**: Designates who retains authority to approve requests and bypass blocks directly. **Organization owners** and **security managers** always belong to the bypass group, alongside any teams, default roles, or custom roles you add to the bypass list (as well as users assigned a custom role holding `"Review and manage secret scanning bypass requests"`).
- **Review cycle for everyone else**: Any contributor outside the bypass list who receives a `GH013` block can submit a bypass request with a justification (`false_positive`, `used_in_tests`, or `will_fix_later` plus notes). Designated reviewers inspect the request in the repository's Security settings or alert review queue and either approve or deny. Unresolved bypass requests **expire after 7 days**, requiring a fresh request if the push still needs an exception.
- **Exemptions for trusted automation**: High-frequency non-human actors such as repository mirror bots, migration pipelines, or release automation accounts can be added to the **exemption list** so their commits skip push protection altogether instead of blocking automated runs.

| Bypass control model | Who can bypass immediately | How non-privileged contributors proceed | Best use case |
|---|---|---|---|
| **Standard push protection (no delegation)** | Any user with `Write` access | Clicks bypass link and selects reason immediately | Early adoption phase when gathering baseline false-positive metrics |
| **Delegated bypass (bypass list + review)** | Org owners, security managers, listed roles/teams | Submits bypass request; expires after 7 days if unapproved | Production and regulated repositories needing separation of duties |
| **Delegated bypass exemptions** | Exempted bot or service accounts skip evaluation | N/A (applies only to named non-human/automation actors) | Automated migration tooling or verified service accounts |

:::exam-lens Delegated bypass covers web edits too
Remember that delegated bypass does not apply solely to `git push` from a terminal. It enforces the exact same review workflow on files **created, edited, or uploaded through the GitHub web interface**. Also watch for the **7-day expiration** window on pending bypass requests and the distinction between the **bypass list** (can approve/bypass) and **exemptions** (skips push protection completely).
:::

## Routing notifications to additional alert recipients

By default, GitHub notifies repository administrators, organization owners, and security managers when secret scanning raises an alert. In large engineering organizations, however, a platform repository administrator might not know which microservice team owns a rotated partner key, or a dedicated SOC mailbox team may need instant notifications without holding full Repository Admin privileges.

Secret Protection supports configuring **additional alert recipients** per repository (up to five users or teams per repository in repository settings under **Advanced Security** -> **Secret Protection**):

- Adding a team or user as an alert recipient grants them notification and visibility into secret alerts for that repository without elevating them to full Repository Admin.
- Combine alert recipients with a custom repository role granting `View secret scanning alerts` when the recipient team should inspect alert locations in the UI without modifying repository branch rules or webhooks.

:::warning Don't confuse alert recipients with bypass approvers
Adding a team to **additional alert recipients** ensures they get notified when an alert opens, but it does **not** automatically give them permission to approve **delegated bypass requests**. Bypass approval requires membership in the **bypass list** (or Organization Owner, Security Manager, or a custom role with `"Review and manage secret scanning bypass requests"`).
:::

## Excluding folders and files with `.github/secret_scanning.yml`

When a repository legitimately contains synthetic keys, mock payloads, or third-party vendor fixtures used solely for automated testing, triaging repeated alerts wastes security hours. Instead of turning off Secret Protection for the entire repository, add a `.github/secret_scanning.yml` file on the **default branch**:

```yaml
# .github/secret_scanning.yml
paths-ignore:
  - "fixtures/mock-keys/**"
  - "docs/examples/*.md"
  - "tests/testdata/synthetic_*.json"
```

Understanding how `.github/secret_scanning.yml` behaves prevents misconfigurations:

1. **Default branch placement**: GitHub reads `.github/secret_scanning.yml` from the repository's **default branch** (such as `main`), not from unmerged feature branches.
2. **Automatic closure status**: Any secret matched inside an ignored path is **automatically closed as `ignored by configuration`** rather than remaining an open alert.
3. **Webhook suppression**: Alerts closed by `paths-ignore` do **not** trigger `secret_scanning_alert` or `secret_scanning_alert_location` webhook events, preventing downstream SIEM or Slack alert noise.
4. **Push protection alignment**: Directories excluded via `secret_scanning.yml` are also excluded from push protection checks once configured on the default branch, letting QA engineers commit approved mock fixtures without tripping `GH013` blocks.
5. **No wild-card over-reach**: Never place broad patterns like `**/*.json` or `src/**` inside `paths-ignore`. Overly broad exclusions silently hide real production secrets committed alongside configuration files.

:::predict Predict before checking: a developer creates a PR on branch `feature/qa-tests` that adds `.github/secret_scanning.yml` ignoring `tests/mocks/**` AND adds a mock AWS key inside `tests/mocks/sample.env` in the same PR. Will push protection ignore the mock key during that `git push`?
No. GitHub reads `.github/secret_scanning.yml` from the repository's **default branch** (`main`). Until `.github/secret_scanning.yml` is merged onto the default branch first, push protection on `feature/qa-tests` still evaluates `tests/mocks/sample.env` and blocks the push. Merge `.github/secret_scanning.yml` to the default branch before pushing mock fixtures.
:::

## Verifying exclusions and bypass status with the GitHub CLI

Administrators audit `.github/secret_scanning.yml` presence across repositories and inspect whether closed alerts were closed by configuration or by human dismissal:

```bash
# Verify .github/secret_scanning.yml exists on the default branch of e2e-suite
gh api repos/octo-qa/e2e-suite/contents/.github/secret_scanning.yml \
  --jq '{name: .name, path: .path, sha: .sha}'

# Inspect resolved secret scanning alerts and group by resolution reason
gh api --paginate "repos/octo-qa/e2e-suite/secret-scanning/alerts?state=resolved" \
  --jq 'group_by(.resolution) | map({resolution: .[0].resolution, count: length})'

# Review audit log entries for push protection bypass events in an organization
gh api "orgs/octo-banking/audit-log?phrase=action:secret_scanning_push_protection" \
  --jq '.[] | {actor: .actor, action: .action, repo: .repo, reason: .bypass_reason, created_at: .created_at}'
```

Checking the organization audit log for `secret_scanning_push_protection` events confirms who approved bypasses, which exempted service accounts skipped checks, and whether any team is overusing `will_fix_later`.

## Resolving both afternoon requests

Both teams get narrow, auditable governance without weakening secret hygiene:

- **`core-banking` compliance rule**: Enable **Delegated bypass** on push protection, restrict the bypass list to Security Managers and the AppSec lead team, require all feature developers to submit bypass requests (7-day expiry), and add only the verified `nightly-migration-bot` account to the **exemptions** list. Add the Core Banking on-call team as an **additional alert recipient** so alerts reach owners immediately.
- **`e2e-suite` noisy fixtures**: Merge `.github/secret_scanning.yml` onto `main` first with a tightly scoped `paths-ignore` entry for `"fixtures/mock-keys/**"`. Future mock fixtures inside that directory close silently as `ignored by configuration` without firing webhooks or blocking QA pushes, while the rest of the repository remains protected.
