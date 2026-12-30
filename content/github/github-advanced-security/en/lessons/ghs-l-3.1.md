---
id: ghs-l-3.1
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-3.1]
lang: en
title: "Dependency graph, the GitHub Advisory Database, and SBOM exports"
summary: "Understand how GitHub builds the dependency graph from manifests, lockfiles, and the Dependency Submission API, matches packages against the GitHub Advisory Database, and exports SPDX SBOMs."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/about-the-dependency-graph
    title: "Dependency graph (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependency graph"]
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/exporting-a-software-bill-of-materials-for-your-repository
    title: "Exporting a software bill of materials for your repository (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Exporting a software bill of materials for your repository"]
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-alerts/about-dependabot-alerts
    title: "Dependabot alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot alerts", "GitHub Advisory Database"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Enterprise customer procurement questionnaire
An enterprise healthcare customer requests a machine-readable **Software Bill of Materials (SBOM)** for your Java and Node.js backend services before renewing their contract. When your release manager exports the SBOM from the Java repository, only 14 direct packages from `pom.xml` appear, missing 110 transitive libraries pulled in by Maven at build time. Meanwhile, the Node.js service exports every nested dependency cleanly. Understanding how GitHub builds the **dependency graph** explains the gap immediately.
:::

## How GitHub constructs the dependency graph

The **dependency graph** is the foundation for Dependabot alerts, Dependabot security updates, Dependency Review, and SBOM exports. Available across all GitHub plans (enabled by default on public repositories and opt-in at the repository or organization level for private repositories), it tracks two relationships for a repository's **default branch**:

- **Dependencies**: Upstream ecosystems, libraries, and GitHub Actions workflows that your repository relies on.
- **Dependents**: Public or internal repositories and packages on GitHub that depend on your repository (visible when your package is published and tracked).

GitHub populates the dependency graph using three distinct input mechanisms, each producing a different level of visibility into **direct** versus **transitive (indirect)** packages:

| Input source | Typical files or mechanism | Direct dependencies | Transitive dependencies | Exact pinned versions |
|---|---|---|---|---|
| **Manifest files alone** | `package.json`, `pom.xml`, `requirements.txt`, `pyproject.toml` | Yes | No (unless lockfile or build submission exists) | Often version ranges (`^4.18.0`) |
| **Lockfiles** | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `go.sum`, `Cargo.lock`, `poetry.lock` | Yes | Yes | Yes (exact resolved versions) |
| **Dependency Submission API** | CI workflow or build tool (Maven/Gradle plugins, Go/C++ detectors) posting dependency snapshots at build time | Yes | Yes (resolved during real build) | Yes (reflects build flags and OS matrix) |

Because `pom.xml` declares only direct dependencies and has no standard committed lockfile, GitHub's static parser alone sees only those 14 direct Java artifacts. Running a GitHub Actions workflow using a Maven or Gradle dependency submission action (or **automatic dependency submission** for supported ecosystems in GitHub Code Security) resolves the full Maven dependency tree during the build and submits a snapshot to GitHub's **Dependency Submission API**, bringing all 110 transitive dependencies into the graph.

:::exam-lens Why lockfiles and build snapshots determine alert accuracy
On GH-500, scenarios often ask why a repository receives a Dependabot alert for a vulnerable transitive library in Node.js or Go while a Maven or Gradle repository misses transitive vulnerabilities. Static parsing of `package-lock.json` or `go.sum` reveals transitive packages automatically, whereas ecosystems without committed lockfiles (such as Maven, Gradle, or C/C++ builds) require the **Dependency Submission API** during CI builds to capture transitive dependencies.
:::

## Matching packages in the GitHub Advisory Database

Once the dependency graph knows your package coordinates (ecosystem, package name, and version), GitHub continuously cross-references them against the **GitHub Advisory Database**. Unlike raw CVE feeds alone, the GitHub Advisory Database combines multiple vetted intelligence streams:

1. **GitHub-reviewed advisories**: Curated by GitHub security researchers with verified package names, exact affected version ranges, patched versions, CVSS scores, CWE classifications, and ecosystem-specific **GHSA** identifiers alongside standard **CVE** IDs.
2. **National Vulnerability Database (NVD) and vendor advisories**: Mapped to supported package ecosystems (`npm`, `pip`, `maven`, `nuget`, `rubygems`, `go`, `cargo`, `composer`, `pub`, `actions`, and more).
3. **Malware advisories**: Entries flagging malicious packages published to public registries (often assigned critical severity so teams pull them immediately).

Whenever GitHub adds or updates an advisory in the database, or whenever a push to the default branch modifies a manifest, lockfile, or submitted dependency snapshot, Dependabot re-evaluates the dependency graph without waiting for a scheduled CI job.

:::warning Forked and vendored code limitations
The dependency graph parses recognized package manifests, lockfiles, GitHub Actions workflow files (`.github/workflows/*.yml`), and Dependency Submission API snapshots. If a team copies a third-party C library or JavaScript bundle directly into `vendor/` without a manifest or build snapshot, the dependency graph will **not** inventory that vendored copy automatically.
:::

## Exporting SPDX Software Bills of Materials (SBOMs)

Compliance standards such as Executive Order 14028, FDA medical device guidelines, and enterprise procurement questionnaires increasingly require machine-readable **SBOMs**. GitHub exports any repository's dependency graph in the industry-standard **SPDX** (System Package Data Exchange) JSON format directly from the repository UI (**Insights** -> **Dependency graph** -> **Export SBOM**) or via the REST API.

Each exported SPDX document includes:

- **Document metadata**: `spdxVersion` (`SPDX-2.3`), creation timestamp, creator tool (`GitHub.com-Dependency-Graph`), and document namespace.
- **Packages array**: Every tracked dependency with its name, resolved `versionInfo`, declared/detected `licenseConcluded` or `licenseDeclared` (when available from registry metadata), and a **Package URL (`purl`)** external reference (for example, `pkg:npm/express@4.19.2`).
- **Relationships**: `DESCRIBES` and `DEPENDS_ON` edges linking the root repository package to direct and transitive components.

Remember that an SBOM is only as complete as the underlying dependency graph. If a repository omits lockfiles or build-time dependency submissions, its exported SPDX JSON omits transitive components as well. Exporting an SBOM also gives procurement and incident response teams a point-in-time inventory they can query offline during zero-day disclosures, such as searching all archived release SBOMs for a newly affected package name and version without re-cloning historical tags or rebuilding old container images. When evaluating SBOM completeness across an enterprise portfolio, verify that every compiled service generates a snapshot before release tagging.

:::predict Predict before checking: your repository uses `requirements.txt` with unpinned `>=` ranges and no lockfile, and `Dependabot` is enabled. Can GitHub export an SPDX SBOM, and what limitation appears inside the exported `packages` list?
GitHub **can** export an SPDX JSON SBOM from `requirements.txt`, because the static manifest parser still populates direct dependencies. However, without a lockfile or a Dependency Submission API build snapshot, the SBOM will list only the **direct** packages with declared constraint strings rather than exact resolved versions and **transitive** Python dependencies.
:::

## Inspecting the dependency graph and exporting SBOMs with the CLI

Platform and release engineers automate SBOM collection across release pipelines using `gh api` so every tagged release archives a verified SPDX artifact:

```bash
# Export a repository's current dependency graph as SPDX JSON
gh api /repos/octo-health/patient-portal/dependency-graph/sbom > sbom-patient-portal.spdx.json

# Summarize package count and sample PURLs from the exported SPDX SBOM
jq '{
  spdxVersion: .sbdxVersion // .sbom.spdxVersion,
  name: .sbom.name,
  packageCount: (.sbom.packages | length),
  samplePackages: (.sbom.packages[:5] | map({name: .name, version: .versionInfo, license: .licenseConcluded}))
}' sbom-patient-portal.spdx.json

# Check whether automatic dependency graph is enabled via repository metadata
gh api repos/octo-health/patient-portal \
  --jq '{dependency_graph: .security_and_analysis.dependency_graph.status}'
```

Notice that the REST endpoint `/repos/{owner}/{repo}/dependency-graph/sbom` wraps the SPDX payload under a top-level `.sbom` object. Unwrapping `.sbom` in release automation produces a standalone SPDX 2.3 JSON document ready for downstream compliance scanners or customer delivery portals.

## Fixing the healthcare procurement SBOM gap

To deliver complete SBOMs for both the Node.js and Java services before contract renewal:

- **Node.js service**: Keep `package-lock.json` committed and synchronized on `main`; GitHub's native parser already captures direct and transitive npm packages in the SPDX export.
- **Java service**: Add a GitHub Actions workflow step (or enable automatic dependency submission for Java if using GitHub Code Security) that resolves the Maven dependency tree during CI builds and posts snapshots via the **Dependency Submission API**.
- **Release archiving**: Run `gh api /repos/{owner}/{repo}/dependency-graph/sbom` in your release workflow to store the complete `.sbom` SPDX JSON alongside signed build artifacts.
