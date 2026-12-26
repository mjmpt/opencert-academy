---
id: ghc-l-2.2
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.2]
lang: en
title: "GitHub Copilot CLI setup, features, and commands"
summary: Install, authenticate, and operate GitHub Copilot CLI across Linux, macOS, and Windows using core subcommands and custom workflows.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli
    title: "GitHub Copilot CLI (GitHub Docs)"
    checked: 2026-12-18
    expect: ["interactive interface", "programmatic interface", "shift + tab"]
  - url: https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli
    title: "Installing GitHub Copilot CLI (GitHub Docs)"
    checked: 2026-12-18
    expect: ["@github/copilot", "winget install github.copilot", "brew install --cask copilot-cli"]
  - url: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
    title: "GitHub Copilot CLI command reference (GitHub Docs)"
    checked: 2026-12-18
    expect: ["copilot init", "copilot mcp", "copilot config"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A DevOps team manages Kubernetes manifests, CI pipelines, and bash deployment scripts primarily over SSH and terminal multiplexers rather than inside a graphical IDE. They ask for a standardized setup guide to roll out GitHub Copilot CLI across developer laptops (macOS, Windows PowerShell, and Ubuntu Linux), authenticate cleanly, connect custom instructions and MCP servers, and know which CLI subcommands replace manual terminal lookups.
:::

## What you need to know

### What GitHub Copilot CLI is and how it benefits developers

GitHub Copilot CLI is a standalone, terminal-native AI coding agent (`copilot`) included across all GitHub Copilot plans (including Copilot Free, Student, Pro, Pro+, Max, Business, and Enterprise, subject to org/enterprise policy). Rather than forcing terminal-heavy engineers to switch into a browser or IDE, Copilot CLI runs directly in the shell to answer codebase questions, plan implementations, edit files, run build and test commands, and interact with GitHub issues and pull requests.

Key benefits include:

- **Zero editor switching**: Works in Linux shells, macOS Terminal, Windows PowerShell, WSL, and over SSH or IDE integrated terminals.
- **Two execution models**: Supports both conversational **interactive sessions** (`copilot`) and single-shot **programmatic automation** (`copilot -p "..."`) for scripts and CI pipelines.
- **Built-in GitHub integration and extensibility**: Connects with custom instructions (`copilot init`), MCP servers (`copilot mcp`), plugins (`copilot plugin`), agent skills (`copilot skill`), and dynamic workflows (`copilot workflow run`).

### Platform prerequisites and installation steps

Copilot CLI supports Linux, macOS (macOS 14 or later; Ventura 13.5+ best effort), and Windows (PowerShell 5.1 or newer PowerShell, plus WSL). On Linux, OpenSSL runtime libraries (`libssl` and `libcrypto` for OpenSSL 3 or matching OpenSSL 1.1.1) are required. If you receive Copilot through an organization or enterprise, your administrator must keep the **Copilot CLI** policy enabled (note that this is separate from the GitHub Copilot app policy).

GitHub provides four official installation methods:

1. **npm (all platforms, requires Node.js 22 or later)**: `npm install -g @github/copilot` (if `~/.npmrc` sets `ignore-scripts=true`, override with `npm_config_ignore_scripts=false npm install -g @github/copilot`).
2. **WinGet (Windows)**: `winget install GitHub.Copilot`.
3. **Homebrew (macOS and Linux)**: `brew install --cask copilot-cli`.
4. **Install script (macOS and Linux)**: `curl -fsSL https://gh.io/copilot-install | bash` (or `wget -qO- https://gh.io/copilot-install | bash`), with optional `PREFIX` or `VERSION` environment variables.

To authenticate, run `copilot login` from the shell (with optional `--host HOST` for GHE.com environments) or enter `/login` inside an interactive session to complete OAuth. Windows and macOS also support eligible Microsoft Entra sign-in or custom model providers (BYOK).

### Key CLI subcommands and interactive capabilities

Outside an interactive session, the `copilot` binary exposes dedicated subcommands for configuration, customization, and updates:

- `copilot`: Launches the interactive terminal UI, which cycles via `Shift + Tab` among three modes: default **ask/execute mode**, **plan mode** (analyzes requirements and builds a plan before editing), and **Autopilot mode** (executes multi-step tasks autonomously).
- `copilot config [KEY] [VALUE]`: Reads or updates CLI settings non-interactively.
- `copilot init`: Generates Copilot custom instructions tailored to the current repository.
- `copilot mcp`: Manages Model Context Protocol server configurations from the command line.
- `copilot plugin` and `copilot skill`: Lists, installs, enables, disables, or removes plugins and agent skills.
- `copilot completion SHELL`: Prints tab-completion scripts for `bash`, `zsh`, or `fish`.
- `copilot update` / `copilot version`: Updates the binary or checks version status.
- `copilot app`: Deep-links the current directory into a new session in the GitHub Copilot desktop app.
- `copilot help [TOPIC]`: Displays focused help for `billing`, `config`, `commands`, `environment`, `logging`, `monitoring`, `permissions`, `providers`, and `sandbox`.

| Installation / command | Target platform or scope | Primary purpose |
| --- | --- | --- |
| `npm install -g @github/copilot` | Linux, macOS, Windows (Node.js 22+) | Cross-platform npm installation |
| `winget install GitHub.Copilot` | Windows | Native Windows package installation |
| `brew install --cask copilot-cli` | macOS and Linux | Homebrew cask installation |
| `curl -fsSL https://gh.io/copilot-install \| bash` | macOS and Linux | Official shell installer (supports `PREFIX` and `VERSION`) |
| `copilot login` / `/login` | All platforms | OAuth authentication (`--host` for GHE.com) |
| `copilot init` | Repository root | Scaffolds repository custom instructions |
| `copilot mcp` | CLI environment | Configures external MCP tools and data sources |

## How it works in practice

Walk through a complete Linux/macOS developer setup and initial repository onboarding from the terminal:

```sh
# 1. Install GitHub Copilot CLI via the official script or npm
curl -fsSL https://gh.io/copilot-install | bash

# 2. Verify installation and enable bash tab completion
copilot version
copilot completion bash >> ~/.bashrc

# 3. Authenticate with GitHub via OAuth
copilot login

# 4. Initialize repository custom instructions and inspect CLI settings
cd ~/repos/platform-infra
copilot init
copilot config
```

Once authenticated, inspect help topics before starting team automation:

```sh
# Review permission rules and sandbox controls
copilot help permissions
copilot help sandbox

# Check configured custom instructions and MCP servers in the repo
copilot instruction
copilot mcp
```

Running `copilot instruction` lists all custom instruction sources discovered for the current working directory (user-level, `.github/copilot-instructions.md`, and path-specific rules), confirming that terminal sessions follow the exact same standards as the IDE.

### Separate installation, authentication, and permission checks

A working installation is only the first checkpoint. After installing with an approved method for the operating system, verify that the executable is on the expected command path and use `copilot version` to capture the installed version. If the command does not start, check the prerequisites listed for that platform, such as the documented Node.js requirement for npm or the OpenSSL runtime dependency on Linux. Avoid repeatedly running different installers until you have identified which prerequisite or policy blocks the first attempt.

Authentication is a distinct step from installation. Use the supported login flow for the GitHub host that owns the developer's account. In an organization-managed environment, confirm that the relevant Copilot CLI policy is enabled; a separate Copilot app policy should not be assumed to enable the CLI. Do not paste an OAuth token into a troubleshooting ticket or shell history. If authentication fails, record the host, client version, and non-sensitive error text, then ask the administrator to confirm entitlement and policy.

Before using the CLI against a team repository, inspect its directory trust prompt and decide whether the files and commands in that directory are within the operator's authority. Use the interactive interface for a task that benefits from questions and human review. Use a programmatic prompt only when the pipeline can provide all required context and capture a bounded result. Both approaches can produce incorrect output; automation does not turn a natural-language request into a deterministic build step.

Help topics and command references are safer than guessing at an unfamiliar subcommand. `copilot help` can direct the operator to documentation for permissions, configuration, or sandboxing. Check custom instructions and MCP configuration only after the team has approved the relevant sources and integrations. A configured server may expose additional data or actions, so the owner should understand what it can access. Finish onboarding by recording the installed version, authentication host, policy state, repository instructions source, and the least-privilege permission mode used for the test.

:::predict Evidence: the Ubuntu laptop has the CLI executable installed but `copilot login` fails, while the team has an organization-managed seat and an administrator-controlled Copilot CLI policy. What should the operator verify next?
Answer: record the non-sensitive client version and error, confirm platform prerequisites and the correct GitHub host, and ask the administrator to verify entitlement and the separate CLI policy before reinstalling.
:::

:::warning Common pitfalls
- **Installing with Node.js older than 22 or blocked npm scripts**: Using `npm install -g @github/copilot` on an older Node runtime or with `ignore-scripts=true` in `~/.npmrc` breaks installation unless corrected.
- **Confusing the Copilot CLI policy with the GitHub Copilot app policy**: Organizations control `Copilot CLI` and `The GitHub Copilot app` with separate policies; enabling one does not automatically enable the other.
- **Skipping Linux OpenSSL runtime dependencies**: Missing `libssl`/`libcrypto` packages on minimal Linux containers prevents the CLI binary from starting.
- **Using Microsoft Entra sign-in on Linux**: Microsoft Entra authentication for Copilot CLI is supported only on Windows and macOS; Linux environments use GitHub OAuth or supported token/provider paths.
- **Ignoring `copilot help permissions` before running scripts**: Failing to configure or understand tool-approval rules leads to unexpected interactive prompts or blocked automation in scripts.
:::

:::exam-lens Exam focus
- Define GitHub Copilot CLI and distinguish its interactive mode (`copilot` with ask/execute, plan, and Autopilot modes) from its programmatic mode (`copilot -p`).
- Know the official installation paths (`npm install -g @github/copilot` requiring Node.js 22+, `winget install GitHub.Copilot`, `brew install --cask copilot-cli`, and the `gh.io/copilot-install` script) and Linux OpenSSL prerequisite.
- Match CLI subcommands (`copilot login`, `copilot init`, `copilot config`, `copilot mcp`, `copilot plugin`, `copilot skill`, `copilot update`) to their tasks.
- Recognize that organization/enterprise administrators can disable Copilot CLI independently via policy.
:::

## Summary

- GitHub Copilot CLI brings agentic coding, codebase exploration, and GitHub task execution directly to Linux, macOS, and Windows terminals.
- Installation works via npm (Node.js 22+), WinGet, Homebrew, or the official install script, followed by `copilot login`.
- Key subcommands manage configuration (`config`), custom instructions (`init`, `instruction`), MCP servers (`mcp`), plugins (`plugin`), skills (`skill`), and updates (`update`).
- Interactive mode supports ask/execute, plan, and Autopilot modes toggled with `Shift + Tab`, while programmatic mode supports non-interactive scripts.
