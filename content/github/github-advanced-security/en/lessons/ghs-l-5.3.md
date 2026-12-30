---
id: ghs-l-5.3
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-5.3]
lang: en
title: "Customizing CodeQL query suites and language-specific analysis"
summary: "Select between default, security-extended, and security-and-quality suites, configure paths-ignore, query-filters, and custom CodeQL packs, and tune threat models."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/customizing-your-advanced-setup-for-code-scanning
    title: "Workflow configuration options for code scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["workflow configuration options for code scanning"]
  - url: https://docs.github.com/en/code-security/code-scanning/introduction-to-code-scanning/about-code-scanning-with-codeql
    title: "Code scanning with CodeQL (GitHub Docs)"
    checked: 2026-12-30
    expect: ["code scanning with codeql"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security"
    checked: 2026-12-30
    expect: ["study guide for exam gh-500"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tuning signal-to-noise in a legacy Python and Java codebase
An insurance engineering team runs CodeQL with the `security-and-quality` query suite across a 15-year-old Java and Python platform. Pull requests get flooded with dozens of non-security maintainability warnings and noisy findings inside `tests/fixtures/` and `legacy/vendor/`, causing developers to mute CodeQL notifications. Meanwhile, the security team wants stronger detection of weak cryptographic algorithms and local CLI command injection. Tailoring the CodeQL query suite, path filters, and threat models aligns alerts with real operational risk.
:::

## Comparing built-in CodeQL query suites

CodeQL ships three primary built-in query suites per language. Each suite trades off precision (low false positives) against recall (broader rule coverage) and maintainability diagnostics:

| Query suite | Included queries | False positive profile | Best operational fit |
|---|---|---|---|
| **`default`** | Core high-precision, high-severity security queries | Very low false positives | Initial organization rollouts, strict PR blocking gates |
| **`security-extended`** | All `default` queries plus lower-severity or medium-precision security queries | Moderate; catches subtle crypto, SSRF, and edge-case flaws | Security-sensitive services, AppSec-reviewed teams, campaigns |
| **`security-and-quality`** | All `security-extended` queries plus code quality, dead code, and maintainability checks | Higher alert volume; mixes quality defects with security flaws | Code health audits when non-security rules are not blocking PRs |

In **default setup**, you can toggle between `default` and `security-extended` directly in repository or organization settings without writing YAML. To run `security-and-quality`, filter individual rules, load custom `.ql` queries, or adjust path exclusions inside the CodeQL analyzer, switch to **advanced setup** and supply a configuration file (or pass `queries` / `packs` directly in `github/codeql-action/init@v3`).

## Configuring `.github/codeql/codeql-config.yml`

A dedicated CodeQL configuration file (commonly stored at `.github/codeql/codeql-config.yml` and referenced via `config-file: ./.github/codeql/codeql-config.yml` in `init@v3`) keeps query governance separate from CI runner mechanics. You can even reference a central configuration file stored in another private repository in the same organization (for example, `config-file: my-org/security-configs/.github/codeql/org-config.yml@main`) so dozens of repositories inherit consistent query rules.

Key configuration blocks include:

- **`queries` and `disable-default-queries`**: By default, specifying extra `queries` appends them alongside the `default` suite. Set `disable-default-queries: true` when replacing the default suite completely (for example, replacing `default` with `security-extended`, or running only a curated internal query pack). Note that `uses: security-extended` already includes the `default` queries, so setting `disable-default-queries: true` avoids running `default` queries twice or conflicting with exclusions.
- **`paths` and `paths-ignore`**: Controls which source paths CodeQL scans (for interpreted languages) or reports results from (for compiled languages). Note that for compiled languages, `paths-ignore` filters alerts during analysis rather than skipping compilation.
- **`query-filters`**: Includes or excludes specific queries by `id`, `tags`, `severity`, or `precision` (for example, excluding `py/weak-sensitive-data-hashing` on a non-security test module, or excluding all queries with tag `experimental`).
- **`packs`**: Pulls versioned CodeQL query packs or model extensions published to the GitHub Container Registry (`ghcr.io`), such as `my-org/custom-java-queries@1.2.0`.

```yaml
name: "Enterprise AppSec CodeQL Config"

disable-default-queries: true

queries:
  - uses: security-extended
  - uses: ./custom-queries/internal-auth.ql

paths:
  - src
  - services
paths-ignore:
  - "**/test/**"
  - "tests/fixtures/**"
  - "legacy/vendor/**"

query-filters:
  - exclude:
      id: java/overly-permissive-file-permissions
  - exclude:
      tags contain:
        - maintainability
```

:::exam-lens Knowing how `disable-default-queries` interacts with `queries`
If you add `uses: security-extended` under `queries:` without setting `disable-default-queries: true`, CodeQL runs both the implicit `default` suite and `security-extended` (and any `query-filters` excluding a `default` query still work, though redundant suite resolution happens). Worse, if you want to run *only* a custom internal query pack (`my-org/custom-pack`), omitting `disable-default-queries: true` continues running all built-in `default` queries too.
:::

Now configure a repository CodeQL config file in the browser workbench.

```oca-lab
{
  "id": "ghs-l-5-3-codeql-config",
  "type": "code",
  "lang": "yaml",
  "file": ".github/codeql/codeql-config.yml",
  "title": "Customize CodeQL query suite, path exclusions, and query filters",
  "prompt": "Update codeql-config.yml so CodeQL disables the implicit default suite, uses security-extended, ignores test/** files, and excludes the noisy query ID js/redundant-operation.",
  "trademark": "Browser simulation based on GitHub documentation. GitHub, CodeQL, and GitHub Advanced Security are trademarks of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "starter": "name: Custom CodeQL Config\ndisable-default-queries: TODO_DISABLE\nqueries:\n  - uses: TODO_SUITE\npaths-ignore:\n  - TODO_PATH\nquery-filters:\n  - exclude:\n      id: TODO_QUERY_ID\n",
  "hint": "Set disable-default-queries: true, uses: security-extended, paths-ignore: test/**, and id: js/redundant-operation.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with the required configuration value."
    }
  ],
  "tests": [
    {
      "name": "Disables implicit default queries",
      "mustMatch": "^disable-default-queries:\\s*true\\s*$",
      "okMsg": "Implicit default suite disabled.",
      "failMsg": "Set disable-default-queries: true."
    },
    {
      "name": "Enables security-extended query suite",
      "mustMatch": "^\\s+-\\s+uses:\\s*security-extended\\s*$",
      "okMsg": "security-extended suite selected.",
      "failMsg": "Set uses: security-extended under queries."
    },
    {
      "name": "Ignores test/** paths",
      "mustMatch": "^\\s+-\\s+[\"']?test/\\*\\*[\"']?\\s*$",
      "okMsg": "Test paths excluded from analysis.",
      "failMsg": "Add test/** under paths-ignore."
    },
    {
      "name": "Excludes js/redundant-operation",
      "mustMatch": "^\\s+id:\\s*js/redundant-operation\\s*$",
      "okMsg": "Noisy query ID filtered out.",
      "failMsg": "Set id: js/redundant-operation under query-filters exclude."
    }
  ]
}
```

## Threat models and language-specific analysis tuning

Beyond selecting queries, CodeQL models **which input sources are considered untrusted** using **threat models**. By default, CodeQL activates the **`remote`** threat model, treating network sockets, HTTP request headers, URL parameters, and external webhook payloads as untrusted taint sources.

For CLI tools, desktop clients, batch processors, or CI helpers that process untrusted local files, environment variables, or standard input, you can enable the **`local`** threat model in `github/codeql-action/init@v3` (or inside `codeql-config.yml`):

```yaml
- name: Initialize CodeQL with extended threat model
  uses: github/codeql-action/init@v3
  with:
    languages: java-kotlin, python
    threat-models: remote, local
    config-file: ./.github/codeql/codeql-config.yml
```

Enabling `local` alongside `remote` instructs CodeQL to trace command-line arguments (`sys.argv`, `args[]`), local file reads, and environment variables as potential attacker-controlled sources. Because `local` sources are benign in strictly isolated backend services, turn on `local` selectively on CLI utilities, parsers, and developer tools rather than globally across every web microservice.

For **language-specific framework coverage**, CodeQL relies on **model packs (data extensions)** to understand proprietary internal wrappers (for example, an in-house Java RPC framework or custom Python database helper). Rather than rewriting complex `.ql` queries, security teams author YAML data-extension models declaring custom `sourceModel`, `sinkModel`, and `summaryModel` signatures and publish them in a CodeQL extension pack, allowing standard `security-extended` queries to track taint cleanly across internal company SDKs.

In addition, **query packs** let AppSec teams package and version custom `.ql` rules and `.qll` libraries alongside a `qlpack.yml` manifest and publish them to GitHub Packages (`ghcr.io`). Referencing a published pack inside `codeql-config.yml` via `packs: [my-org/internal-auth-queries@1.4.0]` avoids duplicating raw `.ql` files across dozens of repositories and enables semantic version pinning across product lines.

:::warning Path filters do not stop CodeQL from running on workflow triggers
Remember the difference between `on.pull_request.paths-ignore` in `.github/workflows/codeql.yml` and `paths-ignore` inside `codeql-config.yml`. Putting `tests/fixtures/**` inside `codeql-config.yml` tells CodeQL to skip or filter findings from those directories while still executing the workflow and satisfying required PR status checks. Putting `paths-ignore` on the GitHub Actions workflow trigger skips the entire workflow run.
:::

## Governing custom query packs and rollout validation

Promoting a custom `.ql` query pack or modified `codeql-config.yml` across dozens of repositories carries the same operational risk as deploying a new WAF rule in blocking mode. Roll out detection changes in three controlled phases:

1. **Benchmark on representative repositories**: Run the candidate query pack against two or three active services with different frameworks, recording runtime overhead and alert volume against the baseline `security-extended` suite.
2. **Release via semantic version tags**: Publish query packs and extension packs to GitHub Packages (`ghcr.io`) using immutable tags so teams can pin known-good versions (`@1.4.0`) and roll back cleanly if a new rule introduces false positives.
3. **Measure signal-to-noise before enforcing gates**: Collect triage outcomes (`fixed` vs `false positive`) during an advisory window before adding the query category to a blocking repository ruleset.

This staged rollout preserves developer confidence in CodeQL checks while steadily expanding detection coverage for organization-specific frameworks and internal security invariants.

:::predict Predict before checking: your Java CLI tool reads untrusted `.xml` configuration files from disk (`Files.readString`) and passes values to an XML parser. Under default CodeQL settings (`threat-models: remote`), the XXE vulnerability is not flagged. Why, and what single change exposes it?
Under the default **`remote`** threat model, local filesystem reads are treated as trusted. Adding **`threat-models: remote, local`** (either in `init@v3` or `codeql-config.yml`) marks local file reads and CLI arguments as untrusted sources, allowing the existing XXE query to trace the taint path.
:::

Returning to the insurance engineering team, replacing `security-and-quality` with `security-extended` inside `.github/codeql/codeql-config.yml`, excluding `tests/fixtures/**` and `legacy/vendor/**`, filtering noisy maintainability tags, and enabling `local` threat modeling only on their CLI ingestion utilities restores developer trust while catching higher-risk flaws.
