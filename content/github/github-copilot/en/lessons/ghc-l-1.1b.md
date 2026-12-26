---
id: ghc-l-1.1b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-1.1]
lang: en
title: "Ethical AI usage, potential harms, and mitigation strategies"
summary: Identify ethical risks, potential harms across assistive and agentic workflows, and layered mitigations when deploying GitHub Copilot.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/risks-and-mitigations
    title: "Risks and mitigations for GitHub Copilot cloud agent (GitHub Docs)"
    checked: 2026-12-18
    expect: ["unvalidated code can introduce vulnerabilities", "codeql", "secret scanning"]
  - url: https://docs.github.com/en/copilot/responsible-use/agents
    title: "Application card: GitHub Copilot Agents (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot cloud agent", "ephemeral", "fairness"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fintech platform team enables GitHub Copilot Chat and Copilot cloud agent on an internal payments repository. During a security review, the compliance officer asks three hard questions: what stops Copilot from echoing GPL-licensed code from public repositories into proprietary services, what prevents an autonomous agent from pushing broken code straight to `main`, and how the team avoids junior developers rubber-stamping AI output without understanding it. You need to map each potential harm to concrete technical and process mitigations.
:::

## What you need to know

### Ethical and responsible AI usage across surfaces

Responsible usage depends on how much autonomy you give the AI surface. GitHub distinguishes between assistive features (inline completions and chat, where you inspect and apply every snippet) and agentic features (IDE agent mode, Copilot CLI, and Copilot cloud agent, where Copilot plans multi-step edits, invokes tools, and creates branches or pull requests). Ethical usage means matching the level of oversight to the blast radius of the surface.

- **Preserve human intent and skill**: Copilot accelerates boilerplate, test scaffolding, and codebase exploration, while engineers retain architectural judgment and domain accountability.
- **Respect licensing and privacy boundaries**: Teams must prevent confidential secrets from entering prompts and avoid unintentionally copying license-incompatible public code into commercial repositories.
- **Limit agent authority**: Autonomous tools should operate under least privilege, inside isolated environments, and behind branch protections and approval gates.

### Potential harms of generative AI in software delivery

When teams adopt AI coding assistants without guardrails, harms appear across security, legal compliance, operational stability, and engineering culture.

- **Security vulnerabilities and secret exposure**: Models trained on public code can suggest SQL injection, cross-site scripting (XSS), weak hashing, or insecure deserialization. Conversely, developers pasting production credentials or customer records into chat prompts create data-leakage risk.
- **Intellectual property and license overlap**: Because foundation models memorize common patterns from public repositories, a long completion can resemble open-source code covered by copyleft or restrictive licenses.
- **Over-reliance and automation bias**: Developers can develop a false sense of confidence when an AI tool produces well-formatted code quickly, leading to shallow reviews and degraded debugging ability during an outage.
- **Unintended repository or system mutations**: Agentic tools that execute shell commands, edit multiple files, or push commits can modify sensitive configuration files, run destructive commands, or introduce vulnerable dependencies if left unconstrained.
- **Prompt injection through untrusted content**: When an agent reads external issues, web pages, or untrusted repository files, hidden instructions embedded in that data can try to redirect the agent's actions.

### Layered mitigation strategies

GitHub combines platform-level safeguards with customer-configurable controls. Understanding which layer addresses which harm is central to GH-300.

- **Public code matching filter**: Enabling the block policy compares code suggestions and roughly 150 characters of surrounding code against public GitHub repositories and suppresses matches or near matches.
- **Content exclusions**: Organization owners and repository administrators exclude sensitive files (such as environment configs, key material paths, or regulated modules) so Copilot ignores them for inline completions, chat context, and code review.
- **Built-in agent security validation**: By default, Copilot cloud agent runs CodeQL for security issues, checks newly introduced dependencies against the GitHub Advisory Database for malware and High or Critical CVSS vulnerabilities, runs secret scanning for exposed tokens or keys, and gets a second opinion from Copilot code review before completing a pull request.
- **Access and branch restrictions for cloud agent**: Only users with repository write access can trigger Copilot cloud agent; comments from users without write access are never shown to the agent. The agent can push only to a single `copilot/` branch (or an existing pull request branch when mentioned there) and remains subject to branch protections and required status checks.
- **Sandboxed execution and credential limits**: Cloud agent runs in an ephemeral, firewalled environment with restricted token permissions. Local surfaces like Copilot CLI require explicit directory trust and tool-execution approvals unless scoped rules allow specific commands.

| Potential harm | Example failure mode | Built-in GitHub mitigation | Customer configuration / team mitigation |
| --- | --- | --- | --- |
| Insecure generated code | Suggestion uses string concatenation in SQL | Toxicity and quality filters; cloud agent CodeQL and secret scanning | Mandatory CI CodeQL, unit tests, and human PR review |
| License / IP overlap | Long completion matches public copyleft repo | Public code matching detector (~150 chars) | Set `Suggestions matching public code` to `Block` |
| Unauthorized repo push | External contributor triggers agent via issue comment | Write-access check; single `copilot/` branch limit; branch protection | Enforce rulesets requiring human approval before merge |
| Sensitive data exposure | Developer opens secrets file while using Copilot | Zero retention for Business/Enterprise IDE completions; CLI trust prompt | Configure content exclusions and OS file permissions |
| Destructive local command | Agent runs unintended shell command in terminal | Interactive tool approval prompts and local sandboxing | Keep manual approval on; avoid `--allow-all` outside sandboxes |

## How it works in practice

To harden a team rollout like the fintech scenario, combine organization policy controls, repository rulesets, and local CLI guardrails.

First, verify your organization policy posture on GitHub.com under **Organization Settings > Copilot > Policies**:

1. Set **Suggestions matching public code** to **Blocked** to suppress completions matching public repositories.
2. Configure **Content exclusion** rules at the organization or repository level for sensitive paths such as `config/secrets/**`, `*.pem`, and `compliance/**`.
3. Keep **Copilot cloud agent** security validation enabled so CodeQL, dependency advisory checks, and secret scanning run before pull requests are handed back to engineers.

Second, enforce repository branch rulesets so no agent or developer can bypass human review:

```yaml
# Conceptual branch ruleset checklist for main
require_pull_request_before_merging: true
required_approving_review_count: 2
dismiss_stale_pull_request_approvals_on_push: true
require_code_owner_reviews: true
require_status_checks_to_pass:
  - build-and-unit-tests
  - codeql-analysis
  - dependency-review
```

Third, when developers run GitHub Copilot CLI locally, avoid broad auto-approval flags and restrict allowed tools to read-only or test commands:

```sh
# Allow only read-only git inspection and pytest without blanket shell access
copilot -p "Summarize recent auth changes and run the unit tests" \
  --allow-tool='shell(git log)' \
  --allow-tool='shell(pytest)'
```

This keeps the agent productive while ensuring destructive shell commands or network calls still require explicit approval or remain blocked.

### Match each harm to a control and an owner

A useful mitigation plan names both the control and the person who checks it. Content exclusions can reduce the chance that selected repository paths are included in GitHub-controlled Copilot context, but they do not replace repository permissions, operating-system access controls, or a secret manager. The repository owner maintains the rule; the security owner decides which paths are sensitive; and developers verify the status indicator when they work in an excluded file. A secret that should never be committed still needs prevention and remediation controls outside Copilot.

For code that resembles public material, distinguish the public code matching setting from a legal review. The filter can suppress matching or near-matching suggestions when the organization chooses the block setting, but it is not a license analysis of every line in a pull request. Authors should inspect unfamiliar long completions, confirm the origin and license of dependencies, and use the organization's process when a similarity or provenance concern remains. A reviewer should not infer that a snippet is safe simply because it passed a filter.

Agent permissions also need more than a prompt asking the agent to be careful. A cloud agent pull request remains subject to branch rules and required human review. A local agent should run with only the needed directory and tool access, with approvals for commands that can change files or contact external systems. CodeQL, dependency checks, and secret scanning provide additional signals where enabled, but they do not prove that business logic meets the ticket. Human review still covers intent, data handling, and operational impact.

Finally, address automation bias as a workflow problem. Ask the author to explain a change without relying on the generated summary, split broad changes into reviewable units, and require tests that exercise failure paths as well as successful use. When an agent reads issues or other untrusted text, treat those materials as input data rather than authority to override repository policy. The team should verify each proposed action against the issue and the permission boundary before approving it.

:::predict Evidence: a fintech agent proposes a long code completion similar to public material and asks to push directly to `main`; the repository requires human review. Which controls address provenance and change authority?
Answer: enable the approved public-code matching block policy, inspect unfamiliar code and dependencies, and keep the agent on a protected pull-request path with human approval before merge.
:::

```oca-lab
{
  "id": "ghc-l-1.1b-mitigation-review",
  "type": "branch",
  "title": "Review controls for an agent pull request",
  "prompt": "Use the synthetic fintech review evidence. Keep provenance checks and repository authority separate.",
  "start": "provenance",
  "nodes": {
    "provenance": {
      "prompt": "The proposed completion is unusually long and resembles public code. The team has a public-code matching policy and a dependency review gate. What should happen before accepting it?",
      "choices": [
        {
          "label": "Use the approved block policy, inspect the unfamiliar completion and dependency provenance, and route remaining licensing concerns through the team process.",
          "verdict": "best",
          "outcome": "The suggestion is reviewed with the controls available to the team.",
          "explain": "A matching filter is a safeguard, not a complete license analysis.",
          "next": "merge"
        },
        {
          "label": "Assume the filter performed a complete license review and merge without inspecting the diff.",
          "verdict": "avoid",
          "outcome": "Potentially relevant provenance concerns remain unchecked.",
          "explain": "A filter does not replace review of long or unfamiliar code."
        },
        {
          "label": "Add the suggested dependency immediately because the agent named it confidently.",
          "verdict": "avoid",
          "outcome": "The package origin and need remain unverified.",
          "explain": "Verify the package and dependency change before adding it."
        }
      ]
    },
    "merge": {
      "prompt": "The agent now proposes pushing directly to `main`, but the repository requires pull requests and human approval. What is the correct boundary?",
      "choices": [
        {
          "label": "Temporarily bypass branch rules because automated scans passed.",
          "verdict": "avoid",
          "outcome": "The required human review is removed from the change.",
          "explain": "Passing automated checks does not satisfy a human approval rule."
        },
        {
          "label": "Keep the work on the permitted pull-request path and require the normal human review and status checks before merge.",
          "verdict": "best",
          "outcome": "The agent contribution remains subject to repository governance.",
          "explain": "Agent output does not assume the maintainer’s approval responsibility."
        },
        {
          "label": "Ask the agent to certify that the code is legally and operationally safe.",
          "verdict": "avoid",
          "outcome": "The author and reviewer responsibilities remain unassigned.",
          "explain": "The assistant cannot take organizational accountability."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming content exclusions replace OS permissions**: Content exclusions are a Copilot guardrail, not a filesystem security boundary, and third-party MCP servers or indirect IDE symbol hover info can still expose context.
- **Disabling cloud agent validation checks to save time**: Turning off CodeQL or secret scanning on cloud agent pull requests removes the automated safety net that catches hardcoded keys and vulnerable dependencies.
- **Using `--allow-all` (`--yolo`) on a developer workstation**: Granting unrestricted tool, path, and URL access outside an isolated sandbox lets a misunderstood prompt or prompt injection modify files or reach external endpoints unchecked.
- **Treating Copilot code review as a replacement for human sign-off**: By default, Copilot leaves a `Comment` review rather than `Approve`, and human maintainers must still verify business logic and regulatory fit.
- **Ignoring automation bias in code reviews**: Approving large AI-generated pull requests quickly because tests pass without reading edge-case logic or security assumptions.
:::

:::exam-lens Exam focus
- Match ethical AI risks (security vulnerabilities, license overlap, automation bias, prompt injection, unauthorized commits) to their corresponding mitigations.
- Recall the specific built-in protections of Copilot cloud agent: write-access trigger enforcement, single `copilot/` branch push restriction, ephemeral firewalled execution, CodeQL, GitHub Advisory Database checks, and secret scanning.
- Understand that Copilot cloud agent's security validation runs without requiring a separate GitHub Advanced Security or GitHub Secret Protection license.
- Know the difference between assistive human-in-the-loop review and agentic autonomy boundaries.
:::

## Summary

- Ethical Copilot adoption pairs human accountability with least-privilege controls scaled to assistive vs agentic surfaces.
- Major AI harms include insecure code, license overlap, secret leakage, automation bias, and unintended agent mutations.
- GitHub mitigates cloud agent risks through write-access gating, single-branch push limits, ephemeral firewalled environments, CodeQL, dependency checks, and secret scanning.
- Organizations reinforce built-in safeguards with public code blocking, content exclusions, scoped CLI tool permissions, and mandatory human PR approvals.
