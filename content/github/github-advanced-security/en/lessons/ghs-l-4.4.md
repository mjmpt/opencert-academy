---
id: ghs-l-4.4
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-4.4]
lang: en
title: "Customizing CodeQL operations and troubleshooting scan failures"
summary: "Tune CodeQL memory, thread allocation, and dependency caching, and systematically diagnose empty databases, autobuild errors, and SARIF upload failures."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/code-scanning/troubleshooting-code-scanning
    title: "Troubleshooting code scanning analysis errors (GitHub Docs)"
    checked: 2026-12-30
    expect: ["troubleshooting code scanning analysis errors"]
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/customizing-your-advanced-setup-for-code-scanning
    title: "Workflow configuration options for code scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["workflow configuration options for code scanning"]
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/codeql-code-scanning-for-compiled-languages
    title: "CodeQL code scanning for compiled languages (GitHub Docs)"
    checked: 2026-12-30
    expect: ["codeql code scanning for compiled languages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Overnight build breakage after monorepo growth
A robotics company's C++ and Python monorepo grew past 900,000 lines of code, and overnight CodeQL runs started failing unpredictably. On Mondays, the C++ leg fails with `No source code was seen during the build` after a build-cache change; on Tuesdays, the JavaScript leg hits an out-of-memory error during query evaluation; and a custom third-party SARIF step fails with `413 Payload Too Large`. Resolving these operational errors requires targeted workflow tuning rather than disabling code scanning.
:::

## Tuning CodeQL performance and resource allocation

Large repositories stress CPU, memory, and disk I/O during both database extraction and QL query evaluation. Before splitting repositories or dropping queries, apply three workflow-level optimizations in `github/codeql-action`:

1. **Allocate memory and threads explicitly (`ram` and `threads`)**: By default, `github/codeql-action/analyze` reserves a conservative fraction of host memory and uses all logical cores. On standard 2-vCPU / 7 GB GitHub-hosted runners, large TypeScript or C++ databases can exhaust JVM heap or hit swap thrashing. Switching to larger GitHub-hosted runners (for example, 8-core / 32 GB) and explicitly tuning `ram` (in MB) and `threads` prevents out-of-memory kills while keeping thread contention bounded.
2. **Exclude generated, vendored, and test directories (`paths-ignore`)**: Configure `paths-ignore` inside a CodeQL config file (`.github/codeql/codeql-config.yml`) rather than only on the workflow trigger. Excluding `vendor/**`, `dist/**`, `third_party/**`, and generated protobuf outputs shrinks database size and query runtime dramatically without omitting application logic.
3. **Cache build dependencies, not the CodeQL database**: Use `actions/cache` (or `setup-java` / `setup-node` built-in caches) for Maven, Gradle, npm, and Cargo dependencies so `manual` or `autobuild` steps spend seconds restoring packages instead of minutes downloading them. Never reuse an old CodeQL database across different commits, because partial databases miss cross-file dataflow changes.

```yaml
- name: Initialize CodeQL
  uses: github/codeql-action/init@v3
  with:
    languages: c-cpp
    build-mode: manual
    ram: 24576
    threads: 4
    config-file: ./.github/codeql/codeql-config.yml

- name: Build without reusing stale object files
  run: |
    cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
    cmake --build build --clean-first

- name: Perform CodeQL Analysis
  uses: github/codeql-action/analyze@v3
  with:
    ram: 24576
    threads: 4
    upload-database: false
```

Notice the `--clean-first` flag on the CMake build. Why does incremental caching of compiled `.o` object files break CodeQL? Because CodeQL instruments compiler invocations during the build phase to capture source syntax and types. If a build tool skips recompiling `.cpp` files because cached `.o` artifacts already exist from an earlier workflow run, CodeQL never sees those source files.

:::warning Cached build outputs cause empty CodeQL databases
Caching compiled object directories (`build/`, `target/`, `.gradle/caches/build-cache`) across CI runs can cause `make`, `gradle`, or `cmake` to skip compilation entirely. When zero files compile during the CodeQL build window, `analyze` fails with **`No source code was seen during the build`**. Always run a clean build (or disable build-output caching for the CodeQL job while keeping dependency-download caches enabled).
:::

## Common failure modes and root causes

When a CodeQL or third-party scanning job fails, match the exact error signature to its underlying cause:

| Error symptom | Likely root cause | Corrective action |
|---|---|---|
| `No source code was seen during the build` | Build tool skipped compilation (cached `.o` files), wrong working directory, or unsupported compiler wrapper | Run a clean build (`--clean-first` / `mvn clean`), verify `build-mode: manual`, or test `build-mode: none` where supported |
| `We were unable to automatically build your code` | `autobuild` could not infer custom build scripts, private registry auth, or missing OS libraries | Install required OS dependencies, switch `build-mode` to `manual`, and invoke exact build commands |
| Out-of-memory (`Java heap space` / exit 137) | Codebase or query suite exceeds runner RAM | Move to larger runner, set `ram` and lower `threads`, exclude `dist/` and `vendor/` via `paths-ignore` |
| `SARIF file is too large` / HTTP 413 | Uncompressed upload or gzipped SARIF exceeds 10 MB | Compress SARIF with gzip before upload, split monorepo scans by directory and `category`, or filter noisy non-security rules |
| `Resource not accessible by integration` (HTTP 403) | Job missing `security-events: write` or running in an untrusted fork context | Add `security-events: write` under job `permissions` for trusted branch/PR runs |
| Database upload fails or times out on `analyze` | Network proxy, oversized database bundle, or GHES disk limits | Set `upload-database: false` if database artifact storage is not needed; verify runner outbound HTTPS access |

## Diagnostic workflows and troubleshooting lab

When logs do not immediately pinpoint a failure, enable **CodeQL debug logging** by passing `debug: true` to `github/codeql-action/init@v3` (or setting repository secret `ACTIONS_STEP_DEBUG` to `true`) and temporarily setting `upload: false` on `analyze@v3` to inspect the generated SARIF artifact locally with `actions/upload-artifact`. You can also verify what files CodeQL actually extracted using the `codeql database print-baseline` command on a downloaded database bundle.

Walk through the interactive troubleshooting decision tree below to diagnose a multi-symptom failure in the robotics monorepo.

```oca-lab
{
  "id": "ghs-l-4-4-troubleshoot-branch",
  "type": "branch",
  "title": "Diagnose failing CodeQL and SARIF scans",
  "prompt": "Two jobs failed overnight in the robotics monorepo. Pick the diagnostic action that fixes each root cause without weakening security coverage.",
  "trademark": "Browser simulation based on GitHub documentation. GitHub, CodeQL, and GitHub Advanced Security are trademarks of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "The C++ CodeQL job fails during analyze with: 'Error: No source code was seen during the build.' Looking at the YAML, actions/cache restores the ./build directory before cmake --build build runs. What is the correct fix?",
      "choices": [
        {
          "label": "Remove object caching on ./build (or pass --clean-first) so every C++ translation unit compiles while CodeQL is tracing",
          "next": "step2",
          "verdict": "best",
          "outcome": "Compiler tracing restored",
          "explain": "CodeQL observes compiler calls between init and analyze. Cached object files skip compilation, producing an empty database."
        },
        {
          "label": "Switch the C++ matrix leg to build-mode: autobuild while keeping the ./build cache enabled",
          "verdict": "avoid",
          "outcome": "Failure persists",
          "explain": "Even autobuild fails or misses files if pre-existing object files prevent the compiler from running, and custom CMake flags still need manual commands."
        },
        {
          "label": "Add continue-on-error: true to github/codeql-action/analyze@v3",
          "verdict": "avoid",
          "outcome": "Silent blind spot",
          "explain": "Ignoring analyze errors hides the empty database and leaves the C++ codebase unscanned."
        }
      ]
    },
    "step2": {
      "prompt": "Next, a third-party container scanner step uploads an uncompressed 38 MB SARIF file via REST API and receives HTTP 413 (SARIF file is too large). What should you change first?",
      "choices": [
        {
          "label": "Gzip-compress and base64-encode the SARIF payload (or use github/codeql-action/upload-sarif@v3), and split oversized components by distinct category",
          "verdict": "best",
          "outcome": "Payload accepted under 10 MB gzip limit",
          "explain": "GitHub enforces a 10 MB limit on gzip-compressed SARIF uploads. Compressing JSON typically shrinks 38 MB below 4 MB, and splitting by category keeps runs under 5,000 stored results."
        },
        {
          "label": "Leave the SARIF uncompressed and increase the workflow job timeout-minutes to 120",
          "verdict": "avoid",
          "outcome": "HTTP 413 continues",
          "explain": "Timeout settings do not change the 10 MB gzipped payload limit."
        },
        {
          "label": "Truncate the JSON array blindly to the first 100 entries regardless of severity",
          "verdict": "avoid",
          "outcome": "Critical alerts dropped",
          "explain": "Arbitrary truncation discards high-severity findings. Gzip first, then scope runs cleanly by component or severity."
        }
      ]
    }
  }
}
```

:::exam-lens Recognizing database extraction vs. query evaluation errors
On GH-500, distinguish **extraction failures** (`No source code was seen during the build`, `autobuild` failures, cached `.o` files, missing SDKs) from **query evaluation or upload failures** (`OutOfMemoryError`, timeout, `413 Payload Too Large` over 10 MB gzipped, `403` missing `security-events: write`). Extraction errors are fixed between `init` and `analyze` (clean build, `manual` mode, OS dependencies); evaluation and upload errors are fixed via runner sizing, `ram`/`threads`, `paths-ignore`, gzip compression, and job `permissions`.
:::

## Diagnostic checklist for recurring CodeQL and SARIF failures

When a repository begins failing intermittently across pull requests, work through the workflow logs in sequence rather than bumping timeouts blindly.

| Symptom in workflow logs | Likely root cause | Targeted remediation |
|---|---|---|
| `No source code was seen during the build` | Compiler skipped source files or build cache restored `.o` artifacts | Disable object caching during CodeQL runs or execute a clean build command between `init` and `analyze` |
| `Error: CodeQL database creation timed out` | Unfiltered generated directories, vendor bundles, or undersized runner CPU | Add `paths-ignore` entries in `codeql-config.yml` and split languages across parallel matrix jobs |
| `java.lang.OutOfMemoryError` during `analyze` | Default RAM allocation exhausted while evaluating deep dataflow queries | Move to a larger runner and pass explicit `ram` and `threads` values to `github/codeql-action/init@v3` |
| HTTP `413` or `Too many results` on upload | Uncompressed SARIF payload above 10 MB gzip limit or over 5,000 findings | Gzip-compress payloads via `upload-sarif@v3` and assign distinct `category` tags per scanner or module |
| HTTP `403 Resource not accessible by integration` | Missing workflow token scope or restricted branch rule | Grant `security-events: write` (and `contents: read`) at the job level and verify `actions: read` for private repos |

Logging the CodeQL CLI version, runner memory, and database size during each scheduled scan creates a reliable baseline so performance regressions surface immediately after a compiler upgrade, query pack bump, or new monorepo package import.

:::predict Predict before checking: your repository uses `build-mode: manual` for Java with `mvn test-compile`, and the workflow fails with `Java heap space` during the **Perform CodeQL Analysis** step (`analyze@v3`), not during Maven compilation. Which setting addresses the failure?
Adjusting **`ram`** (and moving to a runner with more memory, plus `paths-ignore` for generated sources) on `init@v3` and `analyze@v3`. Because Maven already succeeded, the CodeQL database was created; the OOM happened inside the CodeQL query evaluator during `analyze@v3`.
:::

Returning to the robotics monorepo, removing the stale object-file cache with `--clean-first`, upgrading the JavaScript/C++ runners with explicit `ram: 24576` and `paths-ignore` rules for generated files, and letting `upload-sarif@v3` gzip-compress third-party findings eliminates all three overnight failures without sacrificing coverage.
