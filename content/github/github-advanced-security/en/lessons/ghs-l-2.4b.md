---
id: ghs-l-2.4b
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-2.4]
lang: en
title: "Creating, testing, and managing custom secret patterns"
summary: "Build high-precision custom regex patterns for proprietary tokens, refine accuracy with before/after context and additional match requirements, validate with dry runs, and promote patterns to push protection."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/using-advanced-secret-scanning-and-push-protection-features/custom-patterns/defining-custom-patterns-for-secret-scanning
    title: "Defining custom patterns for secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Defining custom patterns for secret scanning"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
    title: "Secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Secret scanning", "entire Git history"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Push protection", "Partner patterns"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Internal billing token leak missed by partner detectors
Your platform team issues internal service tokens formatted as `OCTO_LIVE_` followed by 32 hexadecimal characters (for example, `OCTO_LIVE_9a4f...`). Because these tokens are proprietary to your company rather than issued by an external cloud vendor in GitHub's partner program, standard partner patterns do not recognize them. Last week a developer pasted one into a shared deployment script, and a first-attempt regex (`[A-Za-z0-9_]{42}`) generated 1,800 false positives on function names and commit hashes.
:::

## Scope levels for custom secret patterns

Custom patterns extend Secret Protection to proprietary credentials, internal signing keys, and custom environment strings. You can define custom patterns at three distinct hierarchy levels (available on repositories with **GitHub Secret Protection** enabled):

- **Repository level**: Created by Repository Admins under **Settings** -> **Advanced Security** -> **Secret Protection** -> **Custom patterns**. Applies strictly to that single repository.
- **Organization level**: Created by Organization Owners or Security Managers under organization **Settings** -> **Advanced Security** -> **Global settings** (or **Custom patterns**). Evaluates across all Secret Protection repositories in the organization.
- **Enterprise level**: Created by Enterprise Administrators under Enterprise **Code security** / **Secret Protection** policies, enforcing uniform detection across every organization in the enterprise.

Keep pattern scopes clean: define company-wide tokens like `OCTO_LIVE_` once at the **organization** or **enterprise** level rather than duplicating the regex across 120 repositories. Reserve repository-level patterns for single-app legacy secrets that would create noise elsewhere.

## Anatomy of a high-precision custom pattern

A naive regex matching arbitrary alphanumeric strings floods teams with false alerts. GitHub structures custom patterns into four distinct matching fields so you can anchor context and filter out placeholder values without writing fragile monolithic expressions:

| Pattern field | Purpose | Example for `OCTO_LIVE_` internal token |
|---|---|---|
| **Pattern name** | Human-readable label shown in alerts, `GH013` blocks, and API output | `Octo Internal Live Service Token` |
| **Secret format** | Regular expression matching the secret value itself | `OCTO_LIVE_[0-9a-f]{32}` |
| **Before secret** | Regex matching required text immediately preceding the secret (default `\A\|[^A-Za-z0-9_]`) | `(?:OCTO_TOKEN\|api_key)\s*[:=]\s*["']?` |
| **After secret** | Regex matching required text immediately following the secret (default `\z\|[^A-Za-z0-9_]`) | `["']?(?:\s\|$\|;)` |
| **Additional match requirements** | Secondary **Must match** or **Must not match** regexes tested against the candidate secret | Must not match: `^OCTO_LIVE_(?:0{32}\|deadbeef)` |

Separating **Before secret** and **After secret** from **Secret format** ensures the alert highlight and push-protection line match isolate the credential itself cleanly. Using **Additional match requirements** (`Must match` / `Must not match`) eliminates predictable placeholder strings such as `OCTO_LIVE_00000000000000000000000000000000` or documentation examples like `OCTO_LIVE_example...` without complicating the main regex.

:::exam-lens Bounded quantifiers and regex safety
GitHub evaluates custom patterns using a high-throughput linear-time regex engine (Hyperscan/RE2 style) across entire repository histories. Unbounded repetitions (`.*` or `.+` inside secret formats), arbitrary lookaheads/lookbehinds, or ambiguous nested quantifiers like `(a+)+` are rejected or fail validation. Always use **bounded quantifiers** (such as `{32}` or `{16,64}`), explicit character classes (`[0-9a-f]` instead of `.`), and simple non-backtracking groups.
:::

## Testing with dry runs and Copilot regex generation

Before publishing a custom pattern to generate live alerts or block pushes across an organization, run a **dry run**:

1. **Draft the regex (optionally with Copilot)**: In the GitHub Custom Patterns form, you can describe the secret format in plain text and supply sample matches so Copilot generates a starting regular expression, then review and tighten character classes yourself.
2. **Select representative test repositories**: Pick 3 to 10 repositories (including a high-traffic monorepo, a test-heavy repo, and the service repo that uses the token) and click **Save and dry run**.
3. **Inspect dry-run matches**: Dry runs scan historical commits **without creating visible alerts or notifying developers**. Review up to the returned sample matches: if you see UUIDs, build hashes, or unit-test placeholders, tighten **Before secret** or add a **Must not match** filter and re-run the dry run.
4. **Publish as alert-only first, then enable push protection**: Once dry-run precision looks clean, publish the pattern. Let it collect alerts for a few days; if zero noisy false positives appear, enable **Push protection** on that custom pattern so future commits containing `OCTO_LIVE_` tokens are blocked before landing.

:::warning Enabling push protection on an untested custom pattern
Toggling push protection immediately on a brand-new broad custom pattern can halt pushes across every developer in the organization when a documentation snippet or hash matches by accident. Always verify false-positive rates via **dry run** first, publish in alert mode to confirm real-world signal, and only then opt the pattern into push protection.
:::

## Code lab: authoring a clean custom pattern specification

Complete the illustrative custom pattern YAML specification below for the `OCTO_LIVE_` internal token so it uses exact bounded hex matching, requires a realistic assignment prefix, rejects all-zero placeholder tokens, and enables dry-run validation before push protection.

```oca-lab
{
  "id": "ghs-l-2-4b-custom-pattern",
  "type": "code",
  "lang": "yaml",
  "file": "custom-pattern-spec.yaml",
  "title": "Design a high-precision GitHub custom secret pattern",
  "prompt": "Update custom-pattern-spec.yaml to match OCTO_LIVE_ followed by exactly 32 lowercase hex digits, set before_secret to require an assignment key, exclude all-zero placeholders in must_not_match, and set dry_run: true.",
  "trademark": "Illustrative custom pattern specification modeling GitHub Secret Protection fields. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "starter": "name: Octo Internal Live Service Token\nscope: organization\nsecret_format: TODO_REGEX\nbefore_secret: TODO_BEFORE\nafter_secret: \"[\\\"']?(?:\\\\s|$)\"\nadditional_match_requirements:\n  must_not_match: \"TODO_PLACEHOLDER\"\ndry_run: false\npush_protection: false\n",
  "hint": "Set secret_format to OCTO_LIVE_[0-9a-f]{32}, before_secret to (?:OCTO_TOKEN|api_key)\\s*[:=]\\s*[\"']?, must_not_match to ^OCTO_LIVE_0{32}$, and dry_run: true.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with a concrete regex or boolean value."
    },
    {
      "match": "\\.\\*",
      "why": "Avoid unbounded .* wildcards in secret_format; use an explicit character class and {32} quantifier."
    }
  ],
  "tests": [
    {
      "name": "Uses bounded 32-char lowercase hex secret_format",
      "mustMatch": "^secret_format: +[\"']?OCTO_LIVE_\\[0-9a-f\\]\\{32\\}[\"']? *\\r?$",
      "okMsg": "secret_format matches OCTO_LIVE_ plus 32 lowercase hex characters.",
      "failMsg": "Set secret_format: OCTO_LIVE_[0-9a-f]{32}"
    },
    {
      "name": "Anchors before_secret to assignment context",
      "mustMatch": "^before_secret: +.*(?:OCTO_TOKEN|api_key).*[:=].*\\r?$",
      "okMsg": "before_secret reduces false positives by checking assignment context.",
      "failMsg": "Set before_secret to match OCTO_TOKEN or api_key followed by : or =."
    },
    {
      "name": "Excludes all-zero placeholder tokens in must_not_match",
      "mustMatch": "^ {2}must_not_match: +[\"']?\\^?OCTO_LIVE_0\\{32\\}\\$?[\"']? *\\r?$",
      "okMsg": "must_not_match filters out all-zero dummy tokens.",
      "failMsg": "Set must_not_match to ^OCTO_LIVE_0{32}$."
    },
    {
      "name": "Enables dry_run before activating push protection",
      "mustMatch": "^dry_run: +true *\\r?$",
      "okMsg": "dry_run is enabled so historical matches can be reviewed before alerting.",
      "failMsg": "Set dry_run: true to validate against sample repositories first."
    }
  ]
}
```

## Automating custom pattern inspection via the REST API

Organization administrators can list, inspect, and manage organization-level custom patterns programmatically using `gh api`:

```bash
# List custom secret patterns defined for an organization
gh api orgs/octo-platform/secret-scanning/custom-patterns \
  --jq '.[] | {id: .id, name: .name, version: .version, push_protection_enabled: .push_protection_enabled}'

# Inspect a specific custom pattern definition and its match rules
gh api orgs/octo-platform/secret-scanning/custom-patterns/42 \
  --jq '{name: .name, secret_format: .secret_format, before_secret: .before_secret, push_protection_enabled: .push_protection_enabled}'
```

Tracking `.version` and `.push_protection_enabled` in automation ensures security teams know which patterns are actively blocking pushes versus running in alert-only mode.

## Validating custom pattern quality across repositories

Treat custom secret patterns like production firewall rules: test specificity, measure match volume, and retire superseded expressions cleanly. Before publishing a rule at the organization or enterprise level, verify three checks on your staging sample. First, confirm that the regex cannot trigger catastrophic backtracking (ReDoS) by replacing unbounded quantifiers such as `.*` with bounded character classes and explicit lengths. Second, test at least five realistic positive strings alongside five lookalike negative fixtures (commit hashes, UUIDs, masked log lines, and documentation placeholders) so `before_secret` and `must_not_match` rules keep noise near zero. Third, record an internal owner team and rotation playbook URL for every custom pattern so developers who hit a push protection block know immediately how to revoke and replace an exposed internal credential instead of guessing at an exception.

:::predict Predict before checking: you define an organization custom pattern for `OCTO_LIVE_[0-9a-f]{32}` and publish it after a clean dry run, without enabling the push protection toggle on that custom pattern. A developer commits a matching token in a new branch and runs `git push`. What happens?
The push **succeeds** because push protection is not enabled on that custom pattern yet, and GitHub generates a **secret scanning alert** asynchronously on the repository's Security tab. To stop future commits containing `OCTO_LIVE_` tokens before they reach the repository, open the custom pattern settings and enable **Push protection** for that pattern.
:::

## Fixing the internal billing token gap

Applying custom pattern best practices eliminates both the missed leak and the 1,800 false positives:

- **Replace the generic regex with `OCTO_LIVE_[0-9a-f]{32}`** at the **organization** level so all service repositories share one authoritative rule.
- **Add `before_secret` / `after_secret` context** and a **`must_not_match` rule** for dummy zeros (`^OCTO_LIVE_0{32}$`) and known test prefixes.
- **Validate with a dry run** across representative repositories, publish in alert mode first to audit existing leaks, rotate any exposed tokens, and then promote the pattern to **push protection**.
