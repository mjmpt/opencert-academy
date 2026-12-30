---
id: ghs-l-6.2
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-6.2]
lang: en
title: "Configuring default setups, custom security configurations, and inheritance"
summary: "Apply GitHub recommended and custom security configurations, manage default assignments for new repositories, and control inheritance and enforcement overrides."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/securing-your-organization/enabling-security-features-in-your-organization/creating-a-custom-security-configuration
    title: "Creating a custom security configuration (GitHub Docs)"
    checked: 2026-12-30
    expect: ["creating a custom security configuration"]
  - url: https://docs.github.com/en/code-security/securing-your-organization/enabling-security-features-in-your-organization/applying-a-custom-security-configuration
    title: "Applying a custom security configuration (GitHub Docs)"
    checked: 2026-12-30
    expect: ["applying a custom security configuration"]
  - url: https://docs.github.com/en/code-security/code-scanning/enabling-code-scanning/configuring-default-setup-for-code-scanning-at-scale
    title: "Configuring default setup for code scanning at scale (GitHub Docs)"
    checked: 2026-12-30
    expect: ["configuring default setup for code scanning at scale"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Repository drift across 250 engineering repositories
An enterprise platform team previously enabled security features manually on a repository-by-repository basis. Within six months, 40 newly created repositories launched without Push Protection, 18 repositories had Dependabot security updates switched off by local maintainers, and 12 repositories running custom C++ builds broke when someone accidentally tried to overwrite their advanced CodeQL workflows. Standardizing on **GitHub security configurations** with explicit defaults and inheritance rules prevents configuration drift without breaking custom pipelines.
:::

## GitHub recommended vs. custom security configurations

A **security configuration** is a reusable template of enablement settings covering Supply Chain Security, Code Security, and Secret Protection that organization or enterprise owners attach to repositories in bulk.

GitHub provides two configuration types under **Organization Settings > Code security > Configurations**:

1. **GitHub recommended configuration**: A built-in, non-editable baseline maintained by GitHub. It enables dependency graph, Dependabot alerts, Dependabot security updates, CodeQL default setup (standard `default` query suite), secret scanning, and push protection without locking (`Enforce`) settings against repository-level changes. Use *GitHub recommended* when onboarding standard repositories quickly without custom governance rules.
2. **Custom security configurations**: Authorable templates where administrators specify exact toggles for each security feature, choose query suites (`default` vs. `security-extended`) and threat models for CodeQL default setup, enable **delegated alert dismissal** or **delegated bypass**, enable non-provider/generic secret detection, and choose whether to **Enforce** those settings.

| Configuration feature | GitHub recommended | Custom security configuration |
|---|---|---|
| **Editable toggles** | No (managed baseline by GitHub) | Yes (full control per feature: `Enabled`, `Disabled`, or `Not set`) |
| **Enforcement locking** | Not enforced (repo admins can change local settings) | Configurable (`Enforce` locks managed settings against repo-admin overrides) |
| **CodeQL query suite choice** | Standard `default` suite | Select `default` or `security-extended`, plus `remote` / `local` threat model |
| **Delegated workflows** | Uses standard defaults | Explicitly configure delegated push bypass and delegated alert dismissal |
| **Default assignment for new repos** | Can be set as org default | Can be set as org default separately for **public** and **private/internal** repos |

## Setting defaults and handling `"Not set"` inheritance

Each custom security configuration lets you set every individual capability to one of three states:

- **`Enabled`**: Turns the feature on for every attached repository (for CodeQL default setup, configures default setup unless advanced setup is handled cleanly according to your overwrite setting).
- **`Disabled`**: Turns the feature off on every attached repository.
- **`Not set`**: Leaves the feature's current repository setting completely untouched.

Using **`Not set`** strategically is essential in heterogeneous organizations. Suppose 200 repositories use CodeQL default setup, while 15 C++ repositories run custom `.github/workflows/codeql.yml` advanced setups. If you attach an enforced configuration with **Code scanning default setup: `Enabled`** indiscriminately, you either conflict with or disable advanced workflows depending on scope. Instead, create two configurations:

1. **`Tier-1 Standard Apps`** (set as default for new private/internal repos): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: Enabled (`security-extended`)**.
2. **`Tier-1 Custom Build Apps`** (applied explicitly to the 15 C++ repos): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: `Not set`** (leaving the custom `.github/workflows/codeql.yml` files intact while still locking Secret Protection and Dependabot).

```json
{
  "name": "Tier-1 Custom Build Apps",
  "description": "Enforces Secret Protection and Dependabot while preserving custom CodeQL workflows",
  "enforcement": "enforced",
  "dependency_graph": "enabled",
  "dependabot_alerts": "enabled",
  "dependabot_security_updates": "enabled",
  "code_scanning_default_setup": "not_set",
  "secret_scanning": "enabled",
  "secret_scanning_push_protection": "enabled",
  "secret_scanning_validity_checks": "enabled"
}
```

:::exam-lens How `"Not set"` and `"Enforced"` interact
On GH-500, remember two rules about **Enforced** configurations:
1. Only fields explicitly set to **`Enabled`** or **`Disabled`** are locked by enforcement; any field set to **`Not set`** remains under repository administrator control.
2. When you mark a configuration as the **default for newly created repositories** (configured separately for **public** repositories vs. **private and internal** repositories), every new repo automatically inherits that configuration at creation time, eliminating the gap where a first push happens before security features are turned on.
:::

## Applying configurations and default setup at scale

When enabling CodeQL **default setup** across dozens or hundreds of repositories at once (either via a security configuration or via **Bulk actions** in **Security Overview > Coverage**), GitHub runs an automated preflight eligibility check on each repository:

- GitHub inspects the repository's detected languages.
- If a repository contains only **unsupported languages** or already uses an **advanced setup** CodeQL workflow, GitHub reports why default setup could not apply cleanly instead of silently failing builds.
- Where eligible, GitHub provisions default setup with your chosen query suite (`default` or `security-extended`) and threat model (`remote` or `remote, local`), immediately queuing initial baseline scans.

You can also inspect and create custom configurations programmatically via the GitHub REST API before rolling them out across business units:

```bash
# Create an organization custom security configuration via GitHub CLI
gh api -X POST /orgs/acme-org/code-security/configurations \
  -f name="Tier-1 Standard Apps" \
  -f description="Enforced Secret Protection, Dependabot, and CodeQL default setup" \
  -f dependency_graph="enabled" \
  -f dependabot_alerts="enabled" \
  -f dependabot_security_updates="enabled" \
  -f code_scanning_default_setup="enabled" \
  -f secret_scanning="enabled" \
  -f secret_scanning_push_protection="enabled" \
  -f secret_scanning_validity_checks="enabled" \
  -f enforcement="enforced"
```

When rolling out default setup at scale from **Security Overview > Coverage**, filter repositories by language coverage, active status, or visibility first. Excluding archived repositories and repositories with unsupported languages keeps your rollout diagnostics focused on actionable build failures rather than noisy eligibility warnings.

## Resolving conflicts with existing advanced workflows

A frequent rollout question is what happens when an organization enables **Code scanning default setup** through a security configuration on a repository that already runs a custom `.github/workflows/codeql.yml` workflow. By design, a repository cannot run both CodeQL default setup and an advanced CodeQL workflow simultaneously because the two mechanisms would compete over the same CodeQL alert store.

When applying a configuration that sets `code_scanning_default_setup` to `enabled`, GitHub checks for existing advanced setup configurations. Unless an administrator explicitly chooses to overwrite advanced setups (or detaches the old workflow file), GitHub preserves custom workflows or skips conflicting repositories and reports the conflict status in the rollout summary. For organizations maintaining a mix of standard microservices and specialized compiled applications, maintaining two dedicated custom configurations (`Enabled` for standard apps, `Not set` for custom-workflow repos) gives predictable inheritance without accidentally wiping out hand-tuned C++ or custom query pipelines.

You can also enforce **enterprise security configurations** created at the enterprise level and pushed down to member organizations. An enterprise-owned configuration ensures every organization across the company starts from the same vetted security baseline, while letting organization owners manage local non-enforced settings or assign org-specific configurations where enterprise policy permits.

:::warning Enforced configurations override local repository toggles
Once an **Enforced** custom security configuration is attached to a repository, repository administrators see those controls grayed out in **Settings > Code security** with a notice indicating management by an organization or enterprise configuration. To grant an individual repository a temporary exception (for instance, disabling Dependabot security updates on an archived service), you must either detach that repository into a separate exception configuration or set the specific field to `Not set` in the enforced template.
:::

:::predict Predict before checking: your organization creates a custom configuration named `Baseline-Dev` with `Push protection: Enabled`, `Code scanning default setup: Not set`, and `Enforcement: Enforced`, and sets it as the default for new private repositories. A new repository `billing-worker` is created, and a Repository Admin opens Settings to turn off Push Protection and enable CodeQL default setup. Which action succeeds?
Turning off Push Protection is **blocked** because Push Protection is explicitly `Enabled` inside an `Enforced` configuration. Enabling CodeQL default setup **succeeds** because `code_scanning_default_setup` is `Not set` in `Baseline-Dev`, leaving repository admins free to configure CodeQL locally.
:::

Returning to the 250-repository engineering estate, the platform team assigns an enforced custom configuration as the **default for all newly created private and internal repositories**, applies the standard configuration across 235 microservices, and applies a second enforced configuration with `code_scanning_default_setup: not_set` to the 15 custom C++ repositories so their advanced workflows stay untouched while Secret Protection and Dependabot remain locked.
