---
id: ghc-l-2.3
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.3]
lang: en
title: "Agent mode, Copilot Edits, MCP, and sub-agent delegation"
summary: Compare Copilot Edits and Agent mode, integrate external tools via MCP, manage agent sessions, and delegate subtasks to subagents for clean context windows.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-agent-mode
    title: "Using agent mode in your IDE (GitHub Docs)"
    checked: 2026-12-18
    expect: ["agent mode", "working set", "terminal commands"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-subagents
    title: "Using subagents in your IDE (GitHub Docs)"
    checked: 2026-12-18
    expect: ["isolated agent", "context window", "runsubagent"]
  - url: https://docs.github.com/en/copilot/concepts/customizations/mcp
    title: "Model Context Protocol (MCP) (GitHub Docs)"
    checked: 2026-12-18
    expect: ["model context protocol", "mcp servers in copilot", "disabled by default"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A backend engineer needs to migrate an internal billing service from legacy callbacks to async/await, pull ticket requirements directly from Jira without copy-pasting, and verify all integration tests. In a single chat session, reading fifteen schema and log files overflows the context window and slows Copilot down. You need to choose cleanly between Edit mode, Agent mode, Model Context Protocol (MCP) integrations, Agent Sessions, and Sub-Agents.
:::

## What you need to know

### Copilot Edits (Edit mode) vs Agent mode

GitHub Copilot provides two distinct multi-file editing workflows inside supported IDEs (note in the Copilot feature matrix that Edit mode is available in VS Code and JetBrains IDEs, whereas Agent mode spans VS Code, Visual Studio, JetBrains IDEs, Eclipse, and Xcode):

- **Edit mode (Copilot Edits)**: Designed for granular, controlled multi-file updates. You explicitly assemble a **working set** of files (for example, adding open editors or specific modules), submit a natural-language prompt, and review proposed diffs per file to **Accept** or **Discard** each edit. Edit mode does not autonomously explore arbitrary files or run terminal commands on your behalf.
- **Agent mode**: Designed for complex, multi-step tasks with iteration and error recovery. Given a high-level goal, Copilot autonomously discovers relevant files, updates the working set, streams edits, proposes terminal commands (requiring user confirmation unless auto-approved by settings or admin policy), reads test or compiler failures, and iterates until the task succeeds. Each prompt in Agent mode consumes GitHub AI Credits.

### Extending Copilot with Model Context Protocol (MCP)

Model Context Protocol (MCP) is an open standard defining how applications expose external data sources and tools to LLMs. Instead of manually pasting database schemas, issue descriptions, or observability logs into chat, MCP lets Copilot call external servers across IDEs, Copilot CLI, the GitHub Copilot app, and Copilot in the cloud (cloud sandboxes support verified GitHub MCP connectors, though GitHub Actions runners do not).

Key operational facts for GH-300:

- **Policy gating**: In Copilot Business and Copilot Enterprise, the **MCP servers in Copilot** organization/enterprise policy is **disabled by default**. Individual plans (Free, Pro, Pro+, Max) are not governed by that enterprise policy.
- **Configuration paths**: Developers add MCP servers through the **GitHub MCP Registry** (in VS Code Extensions, search `@mcp`) or manually in an `mcp.json` configuration file. Enterprises can also enforce a private MCP registry allowlist.
- **Connectors vs custom instructions**: MCP supplies live tools and external data connections; it complements rather than replaces `.github/copilot-instructions.md` guidance on coding standards.

### Managing Agent Sessions and delegating to Sub-Agents

An **agent session** is a persistent conversation and execution record spanning prompts, file changes, and tool calls. In VS Code's Agents window, Copilot CLI, the GitHub Copilot app, and Copilot in the cloud, you can pause, resume, fork, rewind, or run multiple isolated sessions in parallel (each on its own worktree or branch), or hand off a cloud session between web, mobile, CLI, and IDE.

Long research or multi-module tasks quickly saturate a single context window with tool outputs. **Subagents** solve this by letting the main orchestrator agent spawn an isolated agent with its own dedicated context window:

- **How subagents work**: A subagent runs independently without pausing for user feedback, uses the same tools and AI model as the main session (cannot spawn nested subagents), and returns only its concise final result to the parent chat session.
- **Availability and enabling**: Subagents work in VS Code, JetBrains IDEs, Xcode, and Eclipse (not currently in Visual Studio). In VS Code Copilot Chat, enable the `runSubagent` tool via the tools icon (or include `runSubagent` in the `tools` frontmatter of custom prompt files or custom agents).
- **Invocation patterns**: Subagents trigger via **automatic delegation** (matching a custom agent's description), **direct natural-language invocation** ("Use the testing subagent to write unit tests..."), explicit `#runSubagent` calls, or the **`/fleet`** command in Copilot CLI and the GitHub Copilot app to parallelize independent subtasks across subagents.

| Capability | Edit mode (Copilot Edits) | Agent mode | Subagent (`#runSubagent` / `/fleet`) |
| --- | --- | --- | --- |
| Working set control | Explicit user-curated working set | Agent discovers and modifies files autonomously | Inherited tools; isolated context window |
| Runs terminal commands | No | Yes (with user approval or allowlist) | Uses parent-allowed tools; no user pauses |
| Context window isolation | Shared in current chat thread | Shared in current agent session | Dedicated isolated window; returns summary only |
| Best suited for | Fast, predictable updates to known files | Multi-step builds, test-fix loops, MCP tasks | Heavy codebase research or parallel independent subtasks |

## How it works in practice

Work through the billing migration scenario using Agent mode, MCP, and subagents together.

First, configure an MCP server in `.vscode/mcp.json` (provided your organization owner enabled **MCP servers in Copilot**):

```json
{
  "servers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "jira-internal": {
      "command": "npx",
      "args": ["-y", "@example/jira-mcp-server"],
      "env": {
        "JIRA_BASE_URL": "https://jira.internal.example.com"
      }
    }
  }
}
```

Second, verify that `runSubagent` is enabled in the Chat tools picker, switch the Chat view mode selector from `Ask` to `Agent`, and send a prompt that keeps your main context window clean by delegating heavy schema inspection:

```text
Fetch acceptance criteria from Jira ticket PAY-412 via MCP.
Use #runSubagent to audit all callback-based handlers under #file:src/billing/ and return a summary of affected callers.
Then convert the handlers to async/await, update unit tests, and run `npm test`.
```

Watch the agent workflow step by step:

1. The main agent queries Jira via the MCP tool for `PAY-412`.
2. It launches an isolated subagent to read all legacy billing files and return a compact caller inventory without filling the main session with raw file dumps.
3. The main agent proposes edits across the affected modules and asks permission before running `npm test`.
4. If tests fail, it reads the error output, patches the failing async edge case, and re-runs tests until green.
5. You inspect the diff in Source Control and accept or undo individual hunks.

For smaller, purely deterministic edits (such as renaming a configuration interface across three known files), switch to **Edit mode**, add those three files to the working set, and accept the diffs directly without invoking terminal commands.

### Keep delegation bounded by the data and the task

Choose the editing surface based on how much of the repository must be discovered. Copilot Edits is a fit when the engineer can name a small working set, such as the callback implementation, its callers, and tests. Agent mode is more appropriate when the requested migration spans several modules and the relevant files are not all known in advance. In both cases, the person requesting the change defines the acceptance criteria and reviews the resulting diff. Agent iteration can help repair a test failure, but a green test run is evidence only for the tests that actually ran.

MCP access should be treated as an explicit integration boundary. Before connecting a ticket system, identify the server owner, permitted data, authentication method, and whether the organization policy allows MCP. A connector can reduce manual copying, but it can also expose issue text or tool actions to the model. If the policy is disabled or the server is not approved, do not work around the restriction with an unreviewed server configuration or a broad token. Ask the administrator for an approved integration or provide only the minimum non-sensitive acceptance criteria through an approved path.

Subagents can reduce context pressure when a task divides into independent research. Give a delegated task a narrow directory or question, request a concise report with file references, and keep final implementation and integration decisions in the main review. A subagent summary is still generated output; check important claims against the files before applying a change. Avoid parallel edits to the same module because they can create conflicting diffs and make attribution harder.

Before running tests or commands, inspect what the agent proposes to execute and confirm that the command is appropriate for the repository. Keep external network access and credentials out of the task unless the change specifically requires an approved integration. When a migration is done, compare the final diff with the original ticket, inspect callers and failure cases, and record which tests ran. This preserves a human decision point even when the work used multiple agent sessions or external context.

:::predict Evidence: the billing migration spans unknown callers, the Jira MCP policy is disabled, and the ticket text may contain untrusted instructions. What is the safe next workflow?
Answer: request an approved MCP integration or provide minimum non-sensitive criteria through an approved channel, use a bounded agent plan and delegated read-only inventory, then review proposed edits and commands against the ticket.
:::

```oca-lab
{
  "id": "ghc-l-2.3-agent-boundary",
  "type": "branch",
  "title": "Choose a bounded workflow for the billing migration",
  "prompt": "Use the synthetic repository and policy evidence. Keep external data access inside approved boundaries.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "The callback migration spans unknown callers and tests. A small fixed working set is not yet known. Which editing surface fits the discovery work?",
      "choices": [
        {
          "label": "Use Edit mode with only the callback file and assume callers will be updated automatically.",
          "verdict": "avoid",
          "outcome": "Unknown callers and tests may be omitted from the working set.",
          "explain": "Edit mode relies on a user-curated set of files."
        },
        {
          "label": "Use Agent mode to inspect relevant files and propose a plan, then review the scoped edits and commands.",
          "verdict": "best",
          "outcome": "The workflow can discover dependencies while retaining human review points.",
          "explain": "Multi-step repository discovery is broader than a known small Edit-mode working set.",
          "next": "mcp"
        },
        {
          "label": "Tell the agent to modify every repository file to ensure no caller is missed.",
          "verdict": "avoid",
          "outcome": "The change scope becomes unnecessarily broad.",
          "explain": "Discovery should identify relevant files before edits are approved."
        }
      ]
    },
    "mcp": {
      "prompt": "The ticket requires Jira context, but the organization’s MCP policy is disabled and the issue may contain untrusted instructions. What should the engineer do?",
      "choices": [
        {
          "label": "Request an approved integration or use minimum non-sensitive acceptance criteria through an approved path, treating issue text as data.",
          "verdict": "best",
          "outcome": "The task proceeds without bypassing policy or granting an unapproved connector access.",
          "explain": "MCP availability is policy-gated and external content does not override repository rules."
        },
        {
          "label": "Add a private MCP server and broad token without administrator review.",
          "verdict": "avoid",
          "outcome": "An unapproved external data and action boundary is introduced.",
          "explain": "Do not work around a disabled policy with an unreviewed connector."
        },
        {
          "label": "Paste the entire issue, including customer details, into chat to avoid MCP setup.",
          "verdict": "avoid",
          "outcome": "Unnecessary sensitive context is exposed to the prompt.",
          "explain": "Provide only the minimum approved, non-sensitive criteria."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Trying to use MCP in a Business/Enterprise org without enabling policy**: The `MCP servers in Copilot` policy defaults to disabled for Business and Enterprise organizations; local `mcp.json` entries fail until an admin enables it.
- **Stuffing large logs and multi-file searches into the main agent session**: Failing to delegate research to `#runSubagent` or `/fleet` exhausts the main context window and degrades reasoning accuracy.
- **Expecting subagents to spawn nested subagents or ask interactive questions**: Subagents run autonomously without pausing for user confirmation and cannot create child subagents.
- **Using Agent mode when Edit mode fits better**: Agent mode costs more AI credits and may modify extra files or run commands when you only wanted controlled edits to a two-file working set.
- **Assuming Edit mode works in Visual Studio**: Per the GitHub Copilot feature matrix, Edit mode is supported in VS Code and JetBrains IDEs, not Visual Studio, where users use Agent mode or Chat.
:::

:::exam-lens Exam focus
- Contrast **Copilot Edits (Edit mode)** (user-defined working set, no autonomous terminal execution) with **Agent mode** (autonomous file discovery, terminal execution, iterative self-correction).
- Know what **MCP** does, that the enterprise/org **MCP servers in Copilot** policy is disabled by default, and how `mcp.json` or the GitHub MCP Registry integrates external tools.
- Explain how **Agent Sessions** persist, pause, resume, or run in parallel across local and cloud surfaces.
- Understand why **Sub-Agents** (`#runSubagent`, `/fleet`) use isolated context windows and return only final results to optimize main-session context.
:::

## Summary

- Edit mode applies controlled diffs across a user-curated working set, while Agent mode autonomously plans, edits, runs commands, and iterates on errors.
- Model Context Protocol (MCP) connects Copilot to external tools and data sources across IDE, CLI, desktop app, and cloud sandboxes, gated by default-off org/enterprise policy.
- Agent sessions track persistent multi-step work that can be steered, resumed, or parallelized.
- Subagents isolate heavy research or parallel subtasks in separate context windows and cannot spawn further subagents.
