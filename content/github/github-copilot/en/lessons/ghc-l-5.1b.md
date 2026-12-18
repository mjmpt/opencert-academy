---
id: ghc-l-5.1b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-5.1]
lang: en
title: "Generating sample data and modernizing legacy code"
summary: Generate synthetic sample datasets safely and modernize or translate legacy codebases incrementally with GitHub Copilot and test guardrails.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/tutorials/automate-workflows/modernize-legacy-code
    title: "Rewrite a large app in a new language with AI (GitHub Docs)"
    checked: 2026-12-18
    expect: ["rewrite_plan.md", "translate first, redesign later", "github actions tests"]
  - url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/translate-code
    title: "Translating code to a different programming language (GitHub Docs)"
    checked: 2026-12-18
    expect: ["translate code", "perl", "typescript"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retail platform team maintains two high-friction artifacts: a 15-year-old Perl CLI utility that validates inventory text files and a legacy Python 2/Flask monolith that must migrate incrementally to TypeScript without halting weekly feature releases. At the same time, QA needs realistic JSON and SQL seed datasets covering international addresses, edge-case dates, and boundary order totals without ever touching production customer data. You need a safe workflow for generating sample data and modernizing legacy systems with GitHub Copilot.

## What you need to know

### Generating realistic sample data safely

Developers and testers frequently lose hours hand-crafting JSON payloads, CSV fixtures, or database seed scripts. GitHub Copilot excels at generating structured synthetic data when prompted with a clear schema and boundary requirements:

- **Privacy-first synthetic generation**: Never paste real customer PII, production dumps, or confidential financial records into prompts to create test fixtures. Instead, supply only your **schema** (TypeScript interface, SQL `CREATE TABLE`, JSON Schema, or OpenAPI definition) and ask Copilot to synthesize fictional records.
- **Covering boundary cases in fixtures**: Prompt explicitly for tricky shapes: empty optional fields, multi-byte UTF-8 characters, leap-day timestamps, zero or maximum numeric limits, and malformed rows for negative tests.
- **Consistency across formats**: Copilot can generate matching SQL `INSERT` seeds, JSON mock responses, and CSV test files from the same entity definition in one step.

### Translating standalone legacy code

For self-contained utilities (for example, migrating a legacy Perl or Bash script into Python or TypeScript because few engineers maintain the older language), Copilot translates syntax and semantics rapidly when given clear parity requirements:

1. **Preserve exact behavior and error semantics**: Explicitly instruct Copilot that inputs, exit codes, error messages, and edge-case handling (such as binary-file detection or path validation) must remain identical.
2. **Adopt target-language idioms and typing**: Ask for strict types (TypeScript interfaces, Python type hints) and standard library equivalents rather than line-by-line literal syntax ports that ignore target-language safety.
3. **Verify parity with side-by-side tests**: Run both the legacy script and translated script against identical valid and invalid fixtures and diff stdout, stderr, and exit codes.

### Modernizing large legacy applications incrementally

Rewriting a large production codebase all at once ("big bang rewrite") almost always stalls or breaks shipping features. GitHub's documented modernization workflow uses an **incremental, test-gated approach**:

- **Translate first, redesign later**: Keep external APIs, behavior, and algorithms identical during migration so you do not mix behavioral redesign with language translation.
- **Use a structured plan file (`REWRITE_PLAN.md`)**: Track modules to convert, target conventions, and explicit rules ("rewrite only the assigned piece; replace the old implementation with a thin wrapper calling the new code").
- **Enforce automated CI and branch rulesets**: Existing end-to-end and integration tests in GitHub Actions run on every pull request, and branch protection rulesets block merges until tests pass and a human engineer reviews the diff.
- **Handle deprecated frameworks and versions**: When upgrading framework versions (for instance, Java 8 to Java 21 or .NET Framework to modern .NET), pair IDE/agent workflows with explicit target version constraints in `.github/copilot-instructions.md`.

| Task | Scope | Key Copilot strategy | Essential safeguard |
| --- | --- | --- | --- |
| Sample data generation | Fixtures, SQL seeds, mock APIs | Provide schema + boundary criteria (`null`, UTF-8, max values) | Never supply production PII; validate against schema |
| Single-file code translation | Legacy Perl, Bash, or Python 2 script | Demand exact behavioral parity + idiomatic target types | Side-by-side golden test comparison (stdout/exit code) |
| Large app modernization | Multi-module monolith migration | Incremental pieces via `REWRITE_PLAN.md` + thin wrappers | End-to-end CI test suite + branch rulesets + human review |

## How it works in practice

First, generate safe synthetic sample data from a schema without exposing any real customer records:

```text
Using the schema in #file:db/schema/orders.sql, generate 8 SQL INSERT statements and matching JSON API test fixtures.
Include:
- 2 normal multi-line-item orders in USD and EUR.
- 2 orders with null optional discount codes and UTF-8 customer names (no real names; use fictional placeholders).
- 2 boundary orders: one with total_cents = 0 and one at maximum integer price.
- 2 malformed JSON payloads (negative quantity, invalid ISO currency) for negative validation tests.
```

Second, translate a legacy script while keeping parity checks tight:

```text
Convert #file:scripts/legacy_count.pl from Perl to TypeScript (Node.js 22 with strict types).
Requirements:
- Preserve exact path-validation checks, binary-file rejection, and stdout/error messages.
- Use Node `fs/promises` and `path` modules instead of external npm packages.
- Write a verification shell script that runs both the Perl script and compiled TypeScript version on 4 test files (missing, binary, empty, multi-line) and compares outputs.
```

Third, for a multi-module legacy rewrite, commit a `REWRITE_PLAN.md` at the repository root so Copilot agents or developers convert one small module per pull request:

```markdown
# Rewrite plan: Python to TypeScript

## Rules
- Translate first, redesign later: preserve API payloads, status codes, and edge-case rounding.
- Rewrite one module per PR; keep a thin compatibility wrapper until callers migrate.
- Do not mix unrelated bug fixes or schema changes into translation PRs.
- Every PR must pass `npm test` and existing end-to-end integration checks before human review.
```

By isolating each migrated piece behind a thin wrapper and running existing integration tests on every PR, the team ships new features continuously while shrinking legacy code safely.

## Common pitfalls

- **Pasting real production rows to ask for "more sample data like this"**: Copying production PII or financial logs into chat creates privacy and compliance exposure; prompt from schemas and synthetic constraints instead.
- **Attempting a big-bang rewrite in a single prompt or PR**: Giant rewrites mix architectural changes with translation bugs and become impossible for humans to review safely.
- **Mixing redesign with translation**: Changing business logic or API shapes while translating languages breaks parity tests and hides regressions.
- **Forgetting edge-case security checks during legacy translation**: Legacy scripts often contain bespoke path-traversal or binary checks; verify every defensive guard survives translation.
- **Modernizing without end-to-end tests in place**: Without automated integration tests gating merges, subtle behavior drift reaches production unnoticed.

## Exam focus

- Know how to prompt Copilot for **synthetic sample data** using schemas and boundary constraints without exposing real PII.
- Understand best practices for **code translation** (preserve exact functionality, error semantics, and security checks; verify with parity tests).
- Recall GitHub's incremental **legacy modernization** principles: `REWRITE_PLAN.md`, **"translate first, redesign later"**, small piece-by-piece PRs with thin wrappers, automated CI tests, and branch rulesets.

## Summary

- Generate test fixtures, JSON mocks, and SQL seeds directly from schemas and edge-case rules using purely synthetic values.
- Translate standalone legacy scripts by specifying strict behavioral parity, target-language idioms, and automated side-by-side verification.
- Modernize large legacy codebases incrementally: translate first, keep behavior identical behind thin wrappers, and gate every PR on automated tests and human review.
