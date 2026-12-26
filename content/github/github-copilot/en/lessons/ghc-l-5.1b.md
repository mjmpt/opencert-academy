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

:::brief Scenario
A retail platform team maintains two high-friction artifacts: a 15-year-old Perl CLI utility that validates inventory text files and a legacy Python 2/Flask monolith that must migrate incrementally to TypeScript without halting weekly feature releases. At the same time, QA needs realistic JSON and SQL seed datasets covering international addresses, edge-case dates, and boundary order totals without ever touching production customer data. You need a safe workflow for generating sample data and modernizing legacy systems with GitHub Copilot.
:::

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

### Worked diagnostic: keep generated fixtures inside the schema

Generated sample data is useful only when it tests the intended interface. The example request has a defined shape, currency expectations, order categories, and invalid cases. Separate valid records from deliberately malformed records so a test does not accidentally use a negative quantity as an ordinary order. Give every fixture a clear role, such as a valid USD order, a valid EUR order, a missing optional field, or an invalid currency string. Assert which records should be accepted and which should produce a validation error.

For legacy translation, create a small synthetic golden set before asking for a rewrite. Include ordinary input, empty input, a missing path, and a binary-file case if the existing utility handles files. Compare exit status, standard output, standard error, and resulting data, not just whether the new program compiles. Preserve path checks and ordering where callers rely on them. If output format or error behavior should change, document the change and update expected fixtures deliberately.

Modernization is easier in small steps. First ask for a translation that preserves current behavior, then run the golden set. Only after parity is established should the team consider a separate cleanup. This makes regressions attributable. Keep fixtures synthetic and avoid copying customer names, account identifiers, or production records into prompts.

:::predict Evidence: a generated fixture marked valid contains quantity -2, but the request reserves negative quantities for malformed-input coverage. The test passes because it only checks that JSON parses. What should the reviewer do?
Do not treat parsing as schema validation. Move the negative quantity into an explicitly invalid fixture, assert the intended validation result, and add a genuinely valid record with a positive quantity. Check the full required schema and expected outcomes before using the fixture to judge a translation or implementation.
:::

```oca-lab
{
  "id": "ghc-5-1b-legacy-parity",
  "type": "branch",
  "title": "Preserve legacy behavior during translation",
  "prompt": "Synthetic migration evidence: a legacy utility returns rows in input order, reports a missing file on standard error with a nonzero exit status, and skips binary input. Its translation compiles, but its test checks one ordinary text file. Choose the next review step, then parity evidence.",
  "trademark": "Illustrative GitHub Copilot workflow exercise using synthetic team evidence.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The translation compiles but has one ordinary-file test. What should happen before modernization?",
      "choices": [
        {
          "label": "Approve it because compilation proves equivalent behavior.",
          "verdict": "avoid",
          "outcome": "Compilation does not compare observable outputs or failure cases.",
          "explain": "Use parity evidence, not compilation alone."
        },
        {
          "label": "Rewrite the interface and error messages before capturing old behavior.",
          "verdict": "avoid",
          "outcome": "Changing the contract first makes translation parity harder to determine.",
          "explain": "Separate translation from intentional changes."
        },
        {
          "label": "Build a synthetic golden set for ordinary, empty, missing-path, and binary cases.",
          "verdict": "best",
          "outcome": "The set exercises the stated behaviors before cleanup begins.",
          "explain": "Define expected behavior for each case first.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The golden set is ready. Which comparison gives meaningful parity evidence?",
      "choices": [
        {
          "label": "Compare only successful exit on the ordinary file.",
          "verdict": "avoid",
          "outcome": "That misses output order, errors, and missing and binary cases.",
          "explain": "A happy path cannot establish parity."
        },
        {
          "label": "Compare source length and variable names.",
          "verdict": "avoid",
          "outcome": "Textual similarity does not establish equivalent behavior.",
          "explain": "Compare outcomes, not code appearance."
        },
        {
          "label": "Compare exit status, stdout, stderr, and resulting data for each case.",
          "verdict": "best",
          "outcome": "The comparison covers observable behavior listed in the synthetic evidence.",
          "explain": "Use identical fixtures for both versions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Pasting real production rows to ask for "more sample data like this"**: Copying production PII or financial logs into chat creates privacy and compliance exposure; prompt from schemas and synthetic constraints instead.
- **Attempting a big-bang rewrite in a single prompt or PR**: Giant rewrites mix architectural changes with translation bugs and become impossible for humans to review safely.
- **Mixing redesign with translation**: Changing business logic or API shapes while translating languages breaks parity tests and hides regressions.
- **Forgetting edge-case security checks during legacy translation**: Legacy scripts often contain bespoke path-traversal or binary checks; verify every defensive guard survives translation.
- **Modernizing without end-to-end tests in place**: Without automated integration tests gating merges, subtle behavior drift reaches production unnoticed.
:::

:::exam-lens Exam focus
- Know how to prompt Copilot for **synthetic sample data** using schemas and boundary constraints without exposing real PII.
- Understand best practices for **code translation** (preserve exact functionality, error semantics, and security checks; verify with parity tests).
- Recall GitHub's incremental **legacy modernization** principles: `REWRITE_PLAN.md`, **"translate first, redesign later"**, small piece-by-piece PRs with thin wrappers, automated CI tests, and branch rulesets.
:::

## Summary

- Generate test fixtures, JSON mocks, and SQL seeds directly from schemas and edge-case rules using purely synthetic values.
- Translate standalone legacy scripts by specifying strict behavioral parity, target-language idioms, and automated side-by-side verification.
- Modernize large legacy codebases incrementally: translate first, keep behavior identical behind thin wrappers, and gate every PR on automated tests and human review.
