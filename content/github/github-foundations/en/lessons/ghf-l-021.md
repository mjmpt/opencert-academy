---
id: ghf-l-021
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.5
lang: en
title: Use github.dev for lightweight repository edits
summary: Compare the browser editor with Codespaces to decide when lightweight file edits need no remote compute.
origin: ai-draft
sources:
- url: https://docs.github.com/en/codespaces/the-githubdev-web-based-editor
  title: Using VS Code for the Web from GitHub (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The editor doesn’t clone the repository
  - The editor doesn’t clone the repository
- url: https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
  title: What are GitHub Codespaces? (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - connect to your codespaces from your browser
  - A codespace is a development environment that's hosted in the cloud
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
A release manager spots a typo in a deployment guide while reviewing a pull request from a tablet. The correction is a short Markdown edit, and no build or test needs to run. The manager wants to prepare the change in a browser but must know when that editor is insufficient for real development work.
:::

## What you need to know

### Browser editing and remote compute solve different problems

Opening a repository at `github.dev` starts VS Code for the Web, a lightweight editor that runs in the browser. It supports repository navigation, file editing, syntax highlighting, search, and source control actions. A user can open it with the period key while viewing a repository or pull request, or change the host in the URL from `github.com` to `github.dev`.

The editor runs in the browser sandbox. It does not clone the repository to a local working directory, and edits remain in browser local storage until committed. That detail matters during incident response or when switching devices: uncommitted browser work is not a durable shared change. Commit regularly, and confirm the commit appears on the intended branch.

VS Code for the Web is appropriate when the task is reading, reviewing, or making a small edit that does not require execution. It does not provide an integrated terminal or associated compute. A contributor cannot use it to run a local test suite, compile an application, or debug a process that requires project dependencies.

### Codespaces adds a configured development machine

GitHub Codespaces creates a cloud-hosted environment on a virtual machine with a development container. That environment has compute and a terminal where a developer can build, run, and debug an application. A repository's dev container configuration can provide the expected runtime and tools, though provisioning may take a few minutes.

The two experiences can both connect a user to repository work, but their purpose differs. A web editor is immediate and lightweight. Codespaces supplies a remote development machine. Choose based on whether the work requires execution, not on whether the user happens to be in a browser. Codespaces is also available through Visual Studio Code and GitHub CLI, so it is not restricted to browser-based use.

### Source control is still important

The browser editor provides a Source Control view for staging and committing edits. The documentation explains that work is saved in browser local storage until committed. Therefore an edit is not equivalent to a pull request or a pushed commit. Follow the repository's review process, and make sure the branch and destination are correct before committing or creating a pull request.

A lightweight editing environment also has extension limits. Only web compatible extensions appear and can be installed. If a workflow depends on an extension that requires a native process, or on custom compilers and services, use Codespaces or a local development environment instead.

## How it works in practice

For the guide typo, the release manager opens the pull request on GitHub and presses `.`. The browser opens VS Code for the Web. They edit the Markdown file, inspect the diff in Source Control, stage the file, enter a commit message, and commit to the appropriate branch. The repository's normal review process then handles whether that change is merged.

If the same change also modifies a code example and must pass a formatter, the manager should use Codespaces or a local environment. A Codespace can open the same repository and branch, provide a terminal, and run the project's commands. If the project has a dev container, that configuration can prepare the expected tools. This gives the reviewer evidence that the actual code executes, not merely that the text looks correct.

## Comparison

| Capability | VS Code for the Web at github.dev | GitHub Codespaces |
| --- | --- | --- |
| Start | Opens quickly from a repository or pull request | Provisions or resumes a cloud environment |
| Compute | No associated compute | Dedicated virtual machine and container |
| Terminal and running code | No integrated terminal for project execution | Terminal can build, run, and debug |
| Extensions | Web compatible subset | Most Visual Studio Code Marketplace extensions |
| Suitable task | Review or lightweight file edit | Development that needs tools, execution, or debugging |

Before editing, identify the task's required evidence. A documentation typo may only need a reviewed diff. A code fix generally needs test output from an environment capable of running the tests. This prevents a convenient editor from being mistaken for a complete development workstation.

### Protect the change through the normal workflow

The web editor lowers the effort required to make a small edit, but the repository's collaboration controls still matter. The user should inspect the diff for unrelated modifications, confirm the branch, and follow any required pull request review. A file edit in an editor is not approval. A commit records a change, while branch protection and review rules determine how that change proceeds toward the default branch.

Browser local storage is a temporary working location. If the browser profile is cleared, the device is replaced, or the user moves to another browser, uncommitted changes may not be available. The safe habit is to commit useful work before leaving the session. For a larger change, a pull request gives reviewers a durable place to discuss the proposed edits and the checks that should pass.

The web editor is useful for documentation, small configuration changes, and inspecting source. It can support more than one file edit, but task size alone is not the deciding factor. The deciding question is whether the work requires tools unavailable in the browser. Editing several Markdown pages may remain lightweight. Changing a program and validating its behavior requires a terminal and runtime, so use Codespaces or another development machine.

There is a useful recovery path when the wrong editor was chosen. Preserve any committed work, then open the same repository or pull request in Codespaces to continue with a terminal. Conversely, if a Codespace is unavailable or takes time to provision, a small non-executable edit can often be prepared in the web editor. The tools can complement each other as long as the branch and commit history remain clear.

A practical decision checklist asks: must I run code, use a terminal, install a native extension, or debug a process? If yes, choose Codespaces or local development. If the task is inspection or a small edit, github.dev is usually sufficient. Then ask whether the work has been committed and reviewed. This separates editor convenience from change control.

### Worked diagnostic: choose the editor boundary from the work

The release manager's tablet task is a small Markdown correction and does not require a build. github.dev fits that lightweight browser edit. If the same change requires running the test suite, inspecting a local database, or using a runtime toolchain, the browser editor alone does not provide the project's complete development environment. The manager should move to a codespace or another supported local workflow for that work, rather than assuming a saved edit has passed validation.

Before committing, confirm the edited file and review the diff. Follow the repository's branch and pull request process even when the change is small. A quick browser edit reduces setup friction; it does not bypass review, checks, or repository permissions. Keep the distinction between editing convenience and compute needs explicit in team guidance.

:::predict Evidence: a manager on a tablet needs to fix one typo in a deployment guide; no build or test is required. A second ticket asks the same manager to run the repository's command-line integration suite. Which editor boundary fits each task?
Use github.dev for the small Markdown correction because it requires only lightweight browser editing. Use a codespace or another supported development environment for the integration suite, which needs project runtime and command-line execution. Review and validate each change according to repository policy.
:::

:::warning Common pitfalls
- Choosing github.dev for a task that needs a terminal. Use Codespaces or a local environment for execution.
- Assuming browser edits are committed automatically. Review and commit the diff.
- Closing the tab before committing. Local browser storage is not a substitute for a saved repository commit.
- Expecting every desktop extension to work in the browser. Check whether the extension supports web execution.
- Treating a Codespace as only an editor. It supplies remote compute and a terminal as well.
:::

:::exam-lens Exam focus
- Select github.dev for lightweight edits and repository browsing.
- Select Codespaces when the task needs a terminal, compute, build, run, or debugging.
- Recognize that browser work is stored locally until committed.
- Compare startup speed and extension support with the compute available in Codespaces.
:::

## Summary

- github.dev is VS Code for the Web, a lightweight browser editor.
- It does not provide associated compute or a project terminal.
- Uncommitted work remains in browser local storage until committed.
- Codespaces provides a remote virtual machine and development container.
- Match the environment to the need to execute, test, or debug code.
