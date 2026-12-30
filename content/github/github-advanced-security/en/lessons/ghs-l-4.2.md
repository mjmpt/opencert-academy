---
id: ghs-l-4.2
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-4.2]
lang: en
title: "Enabling Code Security with GitHub Actions and external CI"
summary: "Select between default setup, advanced GitHub Actions workflows, and external CI SARIF uploads, and configure required token permissions for Code Security."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/code-scanning/enabling-code-scanning/configuring-default-setup-for-code-scanning
    title: "Configuring default setup for code scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["configuring default setup for code scanning"]
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/customizing-your-advanced-setup-for-code-scanning
    title: "Workflow configuration options for code scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["workflow configuration options for code scanning"]
  - url: https://docs.github.com/en/code-security/code-scanning/integrating-with-code-scanning/using-code-scanning-with-your-existing-ci-system
    title: "Using code scanning with your existing CI system (GitHub Docs)"
    checked: 2026-12-30
    expect: ["using code scanning with your existing ci system"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Standardizing code scanning across mixed CI estates
A retail engineering group manages 180 repositories on GitHub Enterprise Cloud. Roughly 140 microservices build directly in GitHub Actions, 25 legacy C# services require custom build steps in GitHub Actions, and 15 regulated payment services still compile inside an isolated Jenkins cluster that cannot migrate to Actions runners this quarter. The security team needs CodeQL coverage across all three groups without forcing a single rigid build pipeline.
:::

## Default setup vs. advanced setup vs. external CI

GitHub Code Security provides three deployment paths for CodeQL analysis: **default setup**, **advanced setup** via a committed workflow file, and **external CI** using the standalone CodeQL CLI. Selecting the right model depends on repository language requirements, build complexity, and whether GitHub Actions can host the build.

**Default setup** is the fastest zero-workflow option. From repository **Settings > Code security** (or in bulk at the organization level), GitHub automatically detects supported languages in the repository, selects a query suite (`default` or `security-extended`), enables threat models if desired, and runs CodeQL analysis on GitHub Actions without adding a `.github/workflows/*.yml` file. For compiled languages, default setup uses `build-mode: none` where supported (C/C++, C#, Java, Rust) so it does not require custom build scripts. GitHub automatically updates the underlying CodeQL engine and adapts when new languages appear in the codebase.

**Advanced setup** generates and commits `.github/workflows/codeql.yml` to the repository. Use advanced setup whenever you need custom build commands, matrix configurations with mixed build modes, custom `.ql` query packs, `paths-ignore` filters, specific runner labels (such as `runs-on: [self-hosted, linux]`), or third-party SARIF uploads. You cannot run both default setup and an advanced CodeQL Actions workflow simultaneously on the same repository; enabling advanced setup disables default setup for CodeQL.

**External CI** uses the standalone **CodeQL CLI** (downloaded as a release bundle or preinstalled on Jenkins, Azure Pipelines, CircleCI, or GitLab CI agents) to build the database locally, run analysis, and upload the resulting SARIF file to GitHub over HTTPS. This path preserves existing on-premises toolchains, specialized hardware runners, and air-gapped artifact mirrors while still centralizing alerts in GitHub.

| Deployment option | Workflow file in repo | Build customization | Runner location | Typical use case |
|---|---|---|---|---|
| **Default setup** | None (managed by GitHub) | Query suite (`default` / `security-extended`) and language toggles only | GitHub-hosted or configured org runners | Rapid rollouts across standard repos |
| **Advanced setup** | Yes (`.github/workflows/codeql.yml`) | Full YAML control, custom build steps, custom packs, third-party SARIF | GitHub Actions (`ubuntu-latest`, self-hosted) | Complex builds, custom queries, monorepo categories |
| **External CI** | Managed in Jenkins / Azure DevOps / etc. | Full native CI pipeline control via `codeql` CLI | External CI agents | Regulated or legacy build farms outside GitHub Actions |

:::exam-lens Default vs. advanced setup decision triggers
On GH-500, look for three cues that rule out **default setup**: custom compilation flags or private artifact registry authentication during build, custom CodeQL queries or `.github/codeql/codeql-config.yml` files, and non-default scan schedules or path exclusions. Any of those requires **advanced setup** (or external CI with the CodeQL CLI).
:::

## Anatomy of an advanced CodeQL Actions workflow

An advanced CodeQL workflow runs three primary stages inside a job: repository checkout and tool initialization, source extraction or compilation, and database analysis plus SARIF upload.

```yaml
name: "CodeQL"

on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "30 2 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ubuntu-latest
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: javascript-typescript
            build-mode: none

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

Pay close attention to the **`permissions`** block at the workflow or job level. When a repository restricts the default `GITHUB_TOKEN` to read-only permissions (a standard security hardening baseline), CodeQL jobs fail at upload unless you explicitly grant:

- **`security-events: write`**: Required to upload SARIF analysis results to the repository's Code Security alert store.
- **`contents: read`**: Required by `actions/checkout` to read source files in private or internal repositories.
- **`actions: read`**: Required in private repositories so `github/codeql-action/init` can verify workflow state and retrieve configuration details.

:::warning Least-privilege token permissions on forked pull requests
Pull requests originating from public **forks** run with a read-only `GITHUB_TOKEN` and cannot write to `security-events` in the upstream repository. GitHub handles fork-based PR analysis safely without granting write tokens to untrusted PR branches; avoid using `pull_request_target` with untrusted checkouts to bypass this boundary, because doing so exposes repository secrets and write tokens to arbitrary fork code.
:::

Now practice repairing an incomplete CodeQL workflow file in the browser workbench.

```oca-lab
{
  "id": "ghs-l-4-2-workflow-yaml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/workflows/codeql.yml",
  "title": "Fix permissions and CodeQL actions in codeql.yml",
  "prompt": "Update the workflow so the analyze job grants security-events: write, initializes CodeQL with github/codeql-action/init@v3 for python, and completes analysis with github/codeql-action/analyze@v3.",
  "trademark": "Browser simulation based on GitHub documentation. GitHub, CodeQL, and GitHub Advanced Security are trademarks of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "starter": "name: CodeQL\non:\n  push:\n    branches: [main]\njobs:\n  analyze:\n    runs-on: ubuntu-latest\n    permissions:\n      contents: read\n      security-events: TODO\n    steps:\n      - uses: actions/checkout@v4\n      - name: Initialize CodeQL\n        uses: TODO_INIT\n        with:\n          languages: python\n      - name: Perform CodeQL Analysis\n        uses: TODO_ANALYZE\n",
  "hint": "Replace TODO with write, TODO_INIT with github/codeql-action/init@v3, and TODO_ANALYZE with github/codeql-action/analyze@v3.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace all TODO placeholders with valid permission and action references."
    }
  ],
  "tests": [
    {
      "name": "Grants security-events: write permission",
      "mustMatch": "^\\s+security-events:\\s*write\\s*$",
      "okMsg": "Job token can upload SARIF results to GitHub Code Security.",
      "failMsg": "Set security-events: write under permissions."
    },
    {
      "name": "Initializes CodeQL with init@v3",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/init@v3\\s*$",
      "okMsg": "CodeQL initialization step configured.",
      "failMsg": "Set uses: github/codeql-action/init@v3 on the Initialize CodeQL step."
    },
    {
      "name": "Analyzes database with analyze@v3",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/analyze@v3\\s*$",
      "okMsg": "CodeQL analysis and SARIF upload step configured.",
      "failMsg": "Set uses: github/codeql-action/analyze@v3 on the Perform CodeQL Analysis step."
    }
  ]
}
```

## Integrating external CI systems with the CodeQL CLI

When builds run inside Jenkins, Azure Pipelines, or an on-premises build server, you replace the GitHub Actions wrapper with the **CodeQL CLI** (`codeql`). The CLI mirrors the exact three phases of the Actions workflow:

1. **Create the database (`codeql database create`)**: For interpreted languages (`python`, `javascript-typescript`, `ruby`), no build command is needed. For compiled languages, pass `--command` wrapping your native build script so CodeQL traces compiler invocations.
2. **Analyze the database (`codeql database analyze`)**: Run the target query suite (such as `codeql/java-queries:codeql-suites/java-security-extended.qls`) and output `--format=sarif-latest`.
3. **Upload SARIF (`codeql github upload-results`)**: Authenticate with a GitHub App installation token or personal access token having `security_events` scope (or `code-scanning` write permission on a fine-grained token) and pass the exact `--commit`, `--ref`, and `--repository` metadata.

```bash
# 1. Create a CodeQL database while running the external Maven build
codeql database create codeql-db-java \
  --language=java-kotlin \
  --source-root=. \
  --command="mvn clean package -DskipTests"

# 2. Analyze the database and write a SARIF 2.1.0 file
codeql database analyze codeql-db-java \
  codeql/java-queries:codeql-suites/java-security-extended.qls \
  --format=sarif-latest \
  --output=java-results.sarif

# 3. Upload results to GitHub Code Security
codeql github upload-results \
  --repository=retail-org/payments-core \
  --ref="refs/heads/main" \
  --commit="$(git rev-parse HEAD)" \
  --sarif=java-results.sarif \
  --github-auth-stdin < /run/secrets/ghas-token
```

Passing `--github-auth-stdin` keeps credentials out of process command lines and Jenkins console logs. Note also that the `--ref` value must match the exact Git ref format expected by GitHub (`refs/heads/<branch>` for branch pushes, or `refs/pull/<pr_number>/merge` for pull request validation) so alerts map cleanly onto pull request diffs.

:::predict Predict before checking: your Jenkins pipeline builds a pull request branch locally and runs `codeql github upload-results` with `--ref=refs/heads/feature/checkout` instead of `refs/pull/412/merge`, while the PR targets `main`. Where do the alerts appear?
The alerts are recorded against the `feature/checkout` branch rather than as **pull request checks** on PR #412. To populate pull request annotations and trigger PR status checks from an external CI system, upload results against `refs/pull/<number>/merge` (or the PR head ref configured for the pull request analysis) matching the commit SHA evaluated by GitHub.
:::

Returning to the retail engineering group, the team enables **default setup** across the 140 standard microservices in minutes, commits **advanced setup** `.github/workflows/codeql.yml` files with `security-events: write` for the 25 custom C# services, and configures Jenkins on the 15 regulated payment services to run the **CodeQL CLI** and publish SARIF via `codeql github upload-results`.
