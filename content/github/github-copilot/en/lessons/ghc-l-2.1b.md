---
id: ghc-l-2.1b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.1]
lang: en
title: "Configuring content exclusions in the IDE and repository settings"
summary: Configure repository and organization content exclusions using fnmatch patterns, verify IDE status indicators, and understand exclusion boundaries.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/content-exclusion
    title: "Content exclusion for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["inline suggestions will not be available", "filesystem security boundary", "third-party mcp servers"]
  - url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
    title: "Excluding content from GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["fnmatch", "paths to exclude in this repository", "repositories owned by an organization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A financial services engineering team stores production Terraform state overrides, customer-specific compliance mappings, and legacy signing configs inside an organization-owned repository. Security requires that GitHub Copilot never read those files when generating inline completions, chat answers, or pull request code reviews. A developer asks whether creating a `.copilotignore` file in the repository is enough, and another reports that Copilot still shows type hints derived from an excluded file in VS Code. You need to configure exclusions properly and explain how they work in the IDE.
:::

## What you need to know

### Where content exclusions are configured and who controls them

Content exclusion is a **Copilot Business** and **Copilot Enterprise** feature (not available on individual Free, Pro, Pro+, or Max plans). Exclusions are configured on GitHub.com rather than in an ad hoc repository dotfile:

- **Repository-level exclusions**: Configured by repository administrators under **Repository Settings > Copilot > Content exclusion**. Repository exclusions apply only to repositories owned by an organization with Copilot enabled, never to personal repositories, and affect every Copilot user working in that repository.
- **Organization-level exclusions**: Configured by organization owners under **Organization Settings > Copilot > Content exclusion**. Organization rules apply to every user who receives a Copilot seat from that organization, even across repositories where they work. Inherited organization or enterprise exclusions appear in read-only gray boxes on the repository's Content exclusion page and cannot be removed by repository admins.

Because exclusions use `fnmatch`-style path patterns (case-insensitive) stored in GitHub settings, teams manage them centrally with audit visibility instead of relying on developers to maintain local ignore files. Changes can take up to roughly 30 minutes to propagate to active IDE sessions.

### How content exclusions behave inside the IDE

When a developer opens a file matched by a content exclusion rule in a supported IDE (VS Code, Visual Studio, JetBrains IDEs, Xcode, Eclipse, or when using Copilot CLI, the Copilot app, or Copilot in the cloud):

1. **Inline suggestions are suppressed** while editing the excluded file.
2. **Excluded content is withheld from context** for inline suggestions in *other* open files (normally Copilot reads adjacent open tabs for context; excluded tabs are skipped).
3. **Copilot Chat and agents exclude the file** from answers and tool-based reads inside GitHub-controlled Copilot tools.
4. **Copilot code review skips the file** during pull request reviews on GitHub.com.
5. **Visual indicator in the IDE**: The Copilot status bar icon displays a diagonal slash through it whenever the active file is excluded. Hovering over the icon displays a tooltip explaining which repository or organization rule caused the exclusion.

Note that some legacy or lightweight editors such as Vim/Neovim and Azure Data Studio do not support content exclusion enforcement.

### Crucial boundaries and limitations

Exam GH-300 specifically tests what content exclusions *cannot* guarantee:

- **Not a filesystem security boundary**: Content exclusion is an application guardrail inside GitHub-controlled Copilot clients, not an operating-system access control or secret vault. Users who should not read a file must be restricted via repository permissions or OS permissions.
- **Indirect IDE semantic leakage**: An IDE's language server (IntelliSense, Pylance, TypeScript server) can extract symbol types, docstrings, or hover signatures from an excluded file and surface them indirectly as metadata when the developer works in an unexcluded file.
- **Third-party MCP servers and tools**: Third-party Model Context Protocol servers or non-GitHub clients are not guaranteed to honor GitHub Copilot content exclusions.
- **Indirect command/script access by agents**: When an IDE agent, Copilot CLI, or the Copilot app runs shell commands, Copilot blocks direct tool reads and checks identifiable file paths in commands before execution, yet complex scripts or piped commands could still read local files indirectly unless OS sandboxing or repository structure separates secrets.

| Scope / aspect | Repository-level exclusion | Organization-level exclusion |
| --- | --- | --- |
| Configured by | Repository administrator | Organization owner |
| Applies to | Organization-owned repo for all Copilot users working in it | All users holding a Copilot seat from the organization |
| Personal repos covered? | No (even if user has org-assigned seat) | Yes, for users whose seat is from that org |
| Can repo admin override? | Yes, for repo-defined rules | No; inherited org rules are read-only in repo settings |
| Plan requirement | Copilot Business or Copilot Enterprise | Copilot Business or Copilot Enterprise |

## How it works in practice

To protect the financial team's sensitive paths, configure exclusions using `fnmatch` notation in GitHub settings rather than an unsupported local ignore file.

In **Repository Settings > Copilot > Content exclusion**, enter one quoted pattern per line under **Paths to exclude in this repository** (comments begin with `#`):

```yaml
# Exclude all Terraform state and override files anywhere in the repo
- "*.tfstate"
- "*.tfstate.*"
- "override.tf"

# Exclude everything under /infra/secrets/ and /compliance/mappings/
- "/infra/secrets/**"
- "/compliance/mappings/**"

# Exclude any file whose name starts with secret
- "secret*"
```

Wait for policy sync (or reload the IDE window / restart the Copilot session) and verify enforcement in VS Code or JetBrains:

1. Open `/infra/secrets/prod.tfvars`.
2. Inspect the bottom status bar: confirm the Copilot icon shows a diagonal slash.
3. Hover over the slashed icon to verify the tooltip names the repository or organization exclusion policy.
4. Open an unexcluded file such as `src/billing.ts` alongside the excluded tab and test a Chat prompt asking about values inside `prod.tfvars` to confirm Copilot cannot access that file's contents.

If sensitive credentials sit in `.env` files or keystores, combine content exclusions with `.gitignore`, GitHub push protection, and secret managers so sensitive data never enters version control at all.

### Verify an exclusion without treating it as access control

An exclusion rule is useful only when the pattern matches the intended repository path and the active Copilot surface honors the rule. Start by confirming whether the rule is repository-level or inherited from an organization, and identify the administrator who can change it. Then compare the literal file path with the configured pattern. A broad pattern can exclude more files than intended; a narrow pattern can leave a sibling secret file in scope. Review the resulting list with the security owner instead of guessing from the filename alone.

After a policy change, allow the documented propagation period and refresh the IDE session if necessary. Open an excluded file and inspect the Copilot status indicator and its explanatory tooltip. Then test a harmless question in an unexcluded file that would require the excluded content. The expected behavior is that Copilot does not use the excluded file as context. Do not put an actual secret into the test prompt. A negative test should verify the boundary without copying the sensitive value into another place.

Keep the limitation visible to developers. Content exclusion does not prevent an authorized user or a process from reading a file through the filesystem. It also cannot guarantee that third-party tools or every IDE semantic feature will omit indirect metadata. A person who must not see a file needs repository or operating-system permissions that deny access. Credentials should be stored in an approved secret manager and removed from source control if they were committed.

For agents and scripts, use a separate sandbox or permission boundary when a local process must not read protected files. Exclusion rules are not a safe reason to grant broad shell, path, or URL permissions. Before closing the ticket, record the configured pattern, owning administrator, test file path, IDE indicator result, and any known boundary that the team must communicate. This makes the control reviewable without recording protected file contents.

:::predict Evidence: organization policy excludes `/infra/secrets/**`, the IDE shows no exclusion indicator on `infra/secrets/prod.tfvars`, and the repository owner asks whether a local ignore file can replace the policy. What should be checked first?
Answer: verify the path pattern and inherited organization or repository setting in GitHub settings, allow policy propagation and refresh the IDE, then inspect the status indicator; a local ignore file is not the configured control.
:::

:::warning Common pitfalls
- **Creating a `.copilotignore` file expecting GitHub enforcement**: GitHub Copilot content exclusion is configured in GitHub repository, organization, or enterprise settings, not via an ad hoc `.copilotignore` file.
- **Trying to configure repo exclusions on a personal repository**: Repository-level content exclusion only works on repositories owned by an organization with Copilot enabled.
- **Assuming excluded files block third-party MCP servers**: Third-party MCP tools run outside GitHub's content exclusion guarantees; restrict MCP registries and servers separately.
- **Leaving secrets in an excluded file on disk while running agents with broad shell access**: A shell command executed by an agent might inspect local directories indirectly unless sandboxed or kept out of the workspace.
- **Forgetting that IDE language servers still parse excluded files**: Type definitions and hover metadata from an excluded file can leak indirectly when referenced by unexcluded files.
:::

:::exam-lens Exam focus
- Know that content exclusion requires Copilot Business or Copilot Enterprise and is configured in GitHub settings using case-insensitive `fnmatch` patterns.
- Distinguish repository-level exclusions (org-owned repos, all Copilot users in that repo) from organization-level exclusions (all org-assigned Copilot seat holders, non-overridable by repo admins).
- Identify the four effects of exclusion (no inline completions in the file, excluded from context of other files, excluded from chat/agent tool reads, skipped by Copilot code review) and the IDE status bar slash indicator.
- Explain why content exclusions are not an OS/filesystem security boundary (indirect IDE type/hover info, third-party MCP servers, unsupported editors like Vim/Neovim).
:::

## Summary

- Content exclusions instruct GitHub Copilot to ignore matching files for inline suggestions, cross-file context, chat, agents, and Copilot code review.
- Rules use case-insensitive `fnmatch` path patterns in repository or organization settings on Copilot Business and Enterprise plans.
- Supported IDEs show a diagonal slash over the Copilot status icon and display the governing policy on hover.
- Content exclusion is a guardrail rather than a security boundary; pair it with repository permissions, secret managers, and MCP governance.
