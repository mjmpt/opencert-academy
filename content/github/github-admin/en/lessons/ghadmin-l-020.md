---
id: ghadmin-l-020
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.4
lang: en
title: Configure vulnerability alerts, secret scanning, and CodeQL
summary: Choose and validate repository security features that detect vulnerable code, leaked credentials, and insecure
  dependencies.
origin: ai-draft
sources:
- url: https://docs.github.com/en/code-security/how-tos/find-and-fix-code-vulnerabilities/configure-code-scanning/configure-code-scanning
  title: Configuring default setup for code scanning
  checked: '2026-12-13'
  expect:
  - We recommend that you start using code scanning with default setup
  - This will trigger a workflow that tests the new, automatically generated configuration
  - the percentage of files scanned
- url: https://docs.github.com/en/code-security/concepts/secret-security/push-protection
  title: Push protection
  checked: '2026-12-13'
  expect:
  - Push protection is a secret scanning feature designed to prevent hardcoded credentials
  - Push protection is a secret scanning feature
  - remove any sensitive information
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A financial services engineering group has 40 GitHub repositories with different languages and ownership teams. An audit finds that several repositories have no code scanning configuration, and a developer accidentally commits a cloud credential to a test branch. The GitHub administrator needs a rollout that detects code weaknesses and secrets, blocks supported leaks before they land, and gives repository teams a clear way to validate coverage.
:::

## What you need to know

### Vulnerability alerts and code scanning

Code scanning analyzes source code for security issues and presents findings as code scanning alerts. CodeQL is GitHub’s semantic analysis engine for supported languages. Administrators can use default setup for a lower-maintenance configuration or advanced setup when the repository needs a workflow tailored to its build or analysis requirements. The choice should reflect language support, build needs, runner constraints, and who will maintain the configuration.

Default setup can create a configuration based on repository contents and run analysis when enabled. The administrator reviews the proposed languages and query suite before enabling it. An initial workflow tests the generated configuration. A green configuration switch alone is not proof that the intended languages were analyzed. Check the tool status information, timestamps, and percentage of files scanned. If a compiled language needs build support or the repository has a special workflow, evaluate whether advanced setup is more suitable.

Code scanning availability depends on repository visibility and product entitlement. Public repositories and eligible organization-owned repositories can use the feature, with private or internal repositories requiring the relevant GitHub Code Security entitlement. Check the current plan and repository eligibility before promising coverage across the estate. Enabling a feature in settings does not remediate findings; teams still need triage ownership and a merge or remediation process.

### Secret scanning and push protection

Secret scanning detects credentials that match supported patterns, and may also report other configured detection categories depending on the plan and settings. Secret scanning helps find exposed credentials in repository content. Push protection acts earlier: when it recognizes a supported secret on a covered push surface, it blocks the push and explains the detection. The contributor should remove the credential and retry with a safe value or a secret manager reference.

A block is a prevention control, not a guarantee that every credential is recognized. Pattern coverage varies, and a user may have a bypass path where policy permits. When someone bypasses repository push protection, GitHub can create an alert for that bypass. Administrators should define how such alerts are reviewed. If a real credential was exposed, remove it from code and revoke or rotate it at the issuing service. Deleting a line from the latest commit does not invalidate a credential that was already exposed.

Enable secret scanning and push protection at the right organizational or repository scope. For private or internal repositories, verify the product eligibility first. Test the rollout using safe, documented test procedures and never introduce a real secret to confirm detection. Give developers instructions for handling false positives and approved exceptions. Exceptions should be reviewed and documented rather than normalized as a routine bypass.

### Dependency vulnerability alerts

Dependabot alerts are related to vulnerable dependencies found in a repository’s dependency graph. They do not replace source-code scanning or secret scanning. The dependency graph is built from manifests and lockfiles GitHub can analyze. A missing or stale manifest can reduce the visibility of dependency risk. Administrators should treat the alert as a signal to investigate the package, affected version, and remediation path.

A security rollout combines several signals. CodeQL examines supported source code for vulnerable patterns. Secret scanning looks for exposed credential patterns. Dependabot alerts identify vulnerable dependency versions. Their findings appear in different alert views and have different remediation actions, so the response policy should name an owner for each category.

## How it works in practice

The security team first inventories repositories by visibility, language, and maintainer. It confirms which repositories are eligible for code scanning and secret protection. It then pilots default CodeQL setup in a representative repository with one supported interpreted language and one compiled language. The owner reviews the generated configuration, enables the selected languages and query suite, and checks that the initial analysis completes.

For repositories needing a custom build, the team evaluates advanced setup and assigns a maintained workflow. It documents who updates the workflow when actions, language versions, or build steps change. The team checks the latest scan timestamp and file coverage rather than counting only enabled repositories. Repositories with failed analyses or zero covered source files go into a remediation queue.

Next, the organization enables secret scanning and push protection for eligible repositories. A developer who tries to push a credential receives a block message. The safe response is to remove the credential from the commit, use a managed secret reference, and push again. If a supported credential was already pushed or push protection was bypassed, the repository security owner triages the alert and the credential owner rotates or revokes the value.

The rollout dashboard tracks repositories in four states: not eligible, enabled and healthy, enabled with analysis failure, or awaiting owner action. A weekly review checks new alerts and failed analyses. A separate exception register records the repository, control, rationale, approver, expiration or review date, and compensating measure. This lets administrators distinguish a known exception from an unnoticed coverage gap.

### Validate a rollout without leaking credentials

Use a test plan that checks settings, workflow results, alert routing, and documentation. Do not paste live credentials into a test repository. For code scanning, confirm the language and query configuration and inspect the tool status. For secret scanning, use vendor-provided safe testing guidance where available, or validate the configuration and access controls without creating a real secret. Record the outcome and the repository owner’s acknowledgement.

## Comparison

| Control | Detects or prevents | Administrator validation |
| --- | --- | --- |
| CodeQL code scanning | Vulnerable code patterns in supported languages | Confirm successful analysis, language coverage, and scan freshness |
| Secret scanning | Supported credential patterns in repository content | Confirm eligibility, enabled scope, and alert routing |
| Push protection | Blocks supported secret pushes before they reach the repository | Confirm policy and developer response procedure |
| Dependabot alerts | Vulnerable dependencies represented in the dependency graph | Confirm graph visibility and alert ownership |

### Evidence review: enabled scanning with incomplete coverage

The administrator’s rollout report shows that CodeQL default setup is enabled in a repository, but its latest analysis reports a low percentage of files scanned. The repository contains more than one language, and the team recently changed its build process. Separately, secret scanning reports a supported credential alert in a test branch, while Dependabot shows a vulnerable dependency alert. A manager proposes closing all three items after the CodeQL setting is switched on. The evidence shows configuration, coverage, and findings that need separate handling.

For the code scanning gap, the team checks the proposed languages, query suite, initial workflow result, and file coverage information. One explanation is that default setup did not include a language or files needed by the repository. Another is that the changed build process requires a tailored advanced setup. The owner reviews the analysis status and repository requirements before selecting a setup path. The current evidence does not justify claiming complete scanning from the enabled setting alone.

For the credential alert, the credential owner determines whether the value is real and whether it crossed a trusted boundary. If exposed, removing it from the branch is only code cleanup; the owner also revokes or rotates it at the issuing service and follows the incident process. The team does not use a real credential to test push protection. For the dependency alert, the package owner checks the affected dependency and remediation path. These tasks have different owners and different evidence of completion.

The final rollout record has one row per control and finding. Code scanning is marked healthy only after a successful analysis with understood coverage. Secret scanning records alert disposition and credential containment where applicable. Dependency work records an update or justified disposition. The dashboard can now communicate what the controls detected and what remains unresolved. It cannot convert an enabled setting into proof that the repository is secure, nor can a closed alert alone establish that an exposed credential is no longer usable.

:::predict ghadmin-l-020-predict What evidence must the administrator review before marking the enabled CodeQL default setup as adequate for this repository?
Review the initial workflow result, configured languages and query suite, analysis status, and percentage of files scanned against the repository’s languages and build needs. The enabled setting alone does not establish that the intended source was analyzed.
:::

:::warning Common pitfalls
- Assuming an enabled CodeQL configuration means every file was analyzed. Review scan status, language coverage, and errors.
- Switching setup modes without understanding that default setup can override an existing advanced configuration. Review the transition warning and preserve required workflow behavior.
- Treating push protection as universal secret detection. It covers supported patterns and surfaces, so maintain other prevention and response controls.
- Removing an exposed token without revoking it. Rotate or revoke any credential that may have left its trusted boundary.
- Using a real credential to test detection. Use safe validation methods that cannot expose production access.
- Treating dependency alerts as code scanning findings. Route them to package and dependency owners with an update or documented disposition.
:::

:::exam-lens Exam focus
- Match a security need to source-code scanning, secret scanning, push protection, or dependency alerts.
- Select default or advanced CodeQL setup based on repository language and configuration needs.
- Verify that analyses run and cover the intended code.
- Explain why push protection blocks a supported secret and how bypasses should be reviewed.
- Route a detected exposed credential to revocation or rotation, not only code cleanup.
:::

## Summary

- CodeQL code scanning, secret scanning, push protection, and Dependabot alerts address different risks.
- Default setup reduces configuration work, while advanced setup supports custom analysis needs.
- Verify scan success and coverage after enabling a feature.
- Push protection blocks supported secrets before a push reaches the repository.
- Rotate exposed credentials and give each alert type a clear response owner.
