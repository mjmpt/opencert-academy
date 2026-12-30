---
id: ghs-l-4.2b
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-4.2]
lang: en
title: "Configuring matrix builds, scan frequency, and compiled languages"
summary: "Design multi-language CodeQL matrix strategies, balance push, pull request, and scheduled scan cadences, and choose between none, autobuild, and manual build modes."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/codeql-code-scanning-for-compiled-languages
    title: "CodeQL code scanning for compiled languages (GitHub Docs)"
    checked: 2026-12-30
    expect: ["codeql code scanning for compiled languages"]
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/customizing-your-advanced-setup-for-code-scanning
    title: "Workflow configuration options for code scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["workflow configuration options for code scanning"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-language backend build delays
A logistics company maintains a monorepo containing a Go routing engine, a C++ telemetry parser with custom CMake flags, a Java billing API, and a TypeScript web portal. A single-job sequential CodeQL workflow took 48 minutes per pull request, timed out whenever the C++ `autobuild` heuristic picked the wrong preset, and failed to analyze Go after a developer switched every language to `build-mode: none`. Splitting the pipeline into a per-language matrix with explicit build modes and tuned triggers fixes both coverage and speed.
:::

## Designing language matrix strategies

In GitHub Actions, a **strategy matrix** fans out CodeQL extraction and analysis across parallel runners, one per language (or per monorepo component). Because each language builds its own CodeQL database independently, parallelizing via `matrix` cuts wall-clock pull request duration from the sum of all languages down to the duration of the slowest single language.

Two settings govern matrix reliability:

- **`fail-fast: false`**: Always set `fail-fast: false` on a CodeQL matrix. By default, GitHub Actions cancels every remaining matrix job as soon as one job fails. If a broken C++ build header causes the `c-cpp` matrix leg to fail, `fail-fast: false` ensures the Go, Java, and TypeScript security scans still complete and report pull request results.
- **`matrix.include` with per-language `build-mode`**: Instead of a flat `language: [c-cpp, go, java-kotlin, javascript-typescript]` list, `matrix.include` lets you pair each language with its exact `build-mode` (`none`, `autobuild`, or `manual`) and conditional build steps.

You can also separate **monorepo subprojects** inside a matrix by passing a unique `category` value to `github/codeql-action/analyze@v3` (for example, `category: "/language:${{ matrix.language }}/service:${{ matrix.service }}"`). Distinct categories prevent parallel jobs for the same language from overwriting each other's alerts on the same commit.

## Build modes for compiled languages: none, autobuild, and manual

Interpreted languages (`javascript-typescript`, `python`, `ruby`) always extract directly from source files without compilation (`build-mode: none`). Compiled languages (`c-cpp`, `csharp`, `go`, `java-kotlin`, `rust`, `swift`) rely on compiler observation or source-only extractors depending on the chosen `build-mode`.

| Build mode | How database is built | Supported compiled languages | Tradeoffs and operational fit |
|---|---|---|---|
| **`none`** | Source-only extraction without invoking a compiler | `c-cpp`, `csharp`, `java-kotlin`, `rust` (plus interpreted languages; **not** `go`, `swift`, or `kotlin`) | Fastest setup; skips custom build toolchains, but misses generated code, preprocessor macro expansions, and unresolved external types |
| **`autobuild`** | CodeQL detects standard build tools (`mvn`, `gradle`, `dotnet`, `go build`, `cmake`) and compiles automatically | All compiled languages | Zero custom script when project layout is standard; fails on custom build scripts, private auth registries, or multi-target CMake presets |
| **`manual`** | You run exact compile commands between `init` and `analyze` | All compiled languages | Highest analysis accuracy for complex builds and generated code; requires updating YAML when build flags change |

Know the exact language boundaries for `build-mode: none`. While `none` works for Java, C#, C/C++, and Rust, **`go`, `swift`, and `kotlin` do not support `build-mode: none`** in CodeQL workflows and require `autobuild` or `manual` compilation. In a `java-kotlin` repository that mixes Java and Kotlin source files, selecting `build-mode: none` leaves Kotlin files unanalyzed or incomplete, whereas `autobuild` or `manual` compiles both.

:::exam-lens Choosing build modes for compiled code
When an exam question describes a C/C++ or Java project whose `autobuild` step fails because it requires proprietary SDK environment variables, private NuGet/Maven feeds, or custom CMake flags, the correct fix is switching `build-mode` to **`manual`** and adding explicit build steps between `init` and `analyze`. If a repository uses standard Java or C# without needing generated-code inspection and wants zero build maintenance, **`none`** is valid; for Go or Swift, **`autobuild`** or **`manual`** is mandatory.
:::

Here is a complete multi-language matrix workflow solving the logistics monorepo requirements:

```yaml
name: "CodeQL Matrix"

on:
  push:
    branches: ["main", "release/*"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "15 3 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ${{ matrix.os }}
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: c-cpp
            build-mode: manual
            os: ubuntu-latest
          - language: go
            build-mode: autobuild
            os: ubuntu-latest
          - language: java-kotlin
            build-mode: none
            os: ubuntu-latest
          - language: javascript-typescript
            build-mode: none
            os: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Build C++ telemetry parser
        if: matrix.language == 'c-cpp'
        run: |
          sudo apt-get update && sudo apt-get install -y cmake ninja-build
          cmake -S telemetry -B build -G Ninja -DENABLE_TELEMETRY=ON
          cmake --build build

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

Notice how `if: matrix.language == 'c-cpp'` isolates the custom CMake step to the C++ runner while letting `go` rely on CodeQL's built-in `autobuild` (handled automatically inside `analyze@v3` when `build-mode: autobuild` is passed to `init@v3`) and letting `java-kotlin` and `javascript-typescript` extract without compilation.

:::warning Do not combine autobuild with manual steps
If you specify `build-mode: autobuild` (or omit `build-mode` in older v2/v3 templates that invoke `github/codeql-action/autobuild@v3`) AND also add manual compilation commands in the same job, CodeQL either duplicates work or fails when `autobuild` conflicts with custom build artifacts. Match `build-mode: manual` strictly with explicit build steps, and `build-mode: autobuild` without manual build steps.
:::

## Defining scan frequency and event triggers

CodeQL scan cadence balances **developer feedback speed** against **runner minute consumption** and **newly published query coverage**. Standard workflows combine three triggers:

1. **`pull_request` (branches: `["main"]`)**: Scans the merge commit (`refs/pull/<n>/merge`) on every pull request targeting protected branches. This catches newly introduced vulnerabilities before merge and enables inline pull request annotations and Copilot Autofix suggestions.
2. **`push` (branches: `["main", "release/*"]`)**: Scans commits landed directly on default and release branches so the repository's baseline alert state stays synchronized and closed alerts transition to `fixed`.
3. **`schedule` (`cron`)**: Runs periodically (typically once a week or nightly on active repos) against the default branch. Why scan unchanged code on a schedule? Because GitHub continuously ships **new and improved CodeQL queries** in action bundles. A scheduled scan re-analyzes existing code with updated queries, discovering newly detectable vulnerability patterns even when no application code changed that week.

| Trigger | What gets scanned | Primary security goal | Frequency guidance |
|---|---|---|---|
| **`pull_request`** | Merge commit against target branch | Block new vulnerabilities before merge | Every PR to protected branches; optionally scope with `paths` / `paths-ignore` for docs |
| **`push`** | Default and release branches | Maintain accurate baseline alert state (`open` / `fixed`) | Every push to `main` and release branches |
| **`schedule`** | Default branch (`HEAD`) | Apply newly released CodeQL queries to existing code | Weekly (default) or nightly for high-criticality repos |

Be careful with `paths-ignore` when using `schedule`. Cron-triggered `schedule` events ignore `paths` and `paths-ignore` filters at the GitHub Actions workflow trigger level (unlike `push` and `pull_request`), meaning scheduled runs still execute and check the full codebase with updated CodeQL queries. Meanwhile, adding `paths-ignore: ["**/*.md", "docs/**"]` to `push` and `pull_request` avoids burning runner minutes when technical writers update documentation, **except** if repository branch protection or rulesets require the CodeQL status check to pass on every PR: skipping the workflow via `paths-ignore` leaves a required status check in a perpetual `Expected` state and blocks documentation PRs from merging.

:::predict Predict before checking: your branch protection rule requires the `Analyze (javascript-typescript)` check to pass on every pull request to `main`. You add `paths-ignore: ['docs/**']` under `on.pull_request` in `codeql.yml`, and a developer opens a PR editing only `docs/architecture.md`. Can the PR merge?
**No.** When `paths-ignore` prevents the workflow from triggering on the PR, the required status check never runs and stays permanently pending (`Expected: Waiting for status to be reported`), blocking merge. For repositories with required CodeQL status checks, either remove `paths-ignore` from `on.pull_request` or use a lightweight path-filtering step inside the job rather than skipping the workflow trigger entirely.
:::

With `fail-fast: false`, per-language `build-mode` pairs (`manual` for C++, `autobuild` for Go, `none` for Java and TypeScript), and balanced `push`, `pull_request`, and `schedule` triggers, the logistics team cuts pull request scan time from 48 minutes to under 12 minutes while analyzing all four languages reliably.
