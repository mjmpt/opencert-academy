---
id: ghf-l-018
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.2
lang: en
title: Distinguish Copilot assistance, agents, and model choice
summary: Compare code suggestions, chat modes, autonomous agent tasks, and model selection while keeping human review
  over generated changes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/using-github-copilot/copilot-chat/asking-github-copilot-questions-in-your-ide
  title: Asking GitHub Copilot questions in your IDE
  checked: '2026-12-13'
  expect:
  - give you code suggestions, explain code, generate unit tests
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-agent-mode
  title: Using agent mode in your IDE
  checked: '2026-12-13'
  expect:
  - Give Copilot a task and let it work autonomously
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/change-the-chat-model
  title: Changing the AI model for GitHub Copilot Chat
  checked: '2026-12-13'
  expect:
  - Changing the AI model for GitHub Copilot Chat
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
A development team is preparing a patch for a customer-reported date parsing defect. A developer asks for an explanation of the existing function, wants candidate tests, and then needs help implementing a multi-file change. The team also has access to more than one Copilot model and must decide when to change the model and how to review the resulting work.
:::

## What you need to know

### Code assistance supports focused developer tasks

GitHub Copilot can suggest code while a developer works, answer questions about code, explain a selection, generate unit tests, and suggest fixes. In an IDE, Copilot Chat can use the project context and references shown in its response. A developer can ask what a function does, request an example, or ask for a candidate test case. The response is assistance, not proof that the code is correct or safe.

A focused interaction works best when the developer identifies the relevant file or behavior and states the expected result. The developer then checks the response against project conventions and runs the normal validation steps. Generated code may misunderstand an edge case, use an unavailable API, or omit an important condition. The human remains responsible for confirming behavior, licensing and security implications, and whether the change belongs in the codebase.

### Ask, Agent, and Plan modes do different work

Ask mode is optimized for questions and suggestions. It is suitable when the developer wants to understand behavior, explore approaches, or get help with a coding task while retaining direct control over edits. It does not imply that Copilot should make a broad change on its own.

Agent mode accepts a task and can work through it autonomously in the editor. GitHub documents that an agent can break a coding task into steps, use tools to read files, edit code, and run commands, then self-correct when something goes wrong. This broader capability can help with a bounded change that spans files. It also means the proposed diff and commands require careful review. The agent's ability to run a command does not make every command appropriate for a production environment.

Plan mode focuses on producing a detailed implementation plan before changes are made. It is useful when requirements need to be decomposed and checked for completeness. A plan is an aid to reasoning, not an applied change. A developer can review the proposed steps, correct assumptions, then decide whether to implement them with a tool or manually.

The chat mode selector and available capabilities can depend on the editor and organization or enterprise policy. If a mode is missing, verify access and administrator policy instead of assuming that every Copilot surface has identical controls.

### Model selection changes the model used for chat

Copilot Chat supports choosing among available AI models in supported clients. The model selector lets a user change which model handles a chat interaction. Availability can vary by plan, client, and organization policy, and model offerings can change. Do not rely on a fixed list in procedural training unless it is checked against the current product documentation.

Model choice is separate from the task mode. Ask, Agent, and Plan describe how the interaction is conducted. The selected model is the underlying model for supported chat work. A different model may respond differently, but model selection does not grant extra repository permissions or remove the need for review. Users should follow their organization's approved model and data policies when working with private code.

### Keep the review boundary clear

Treat Copilot output as a proposed contribution. Inspect changed files, generated tests, command output, and any dependencies. Confirm that tests cover the reported defect and that they fail before the fix when practical. Review for accidental secrets, unrelated edits, unsafe shell commands, and changes that weaken validation. For agent work, review the complete diff rather than only the final summary. For chat suggestions, test the code in its real project context.

| Capability | Typical purpose | Human review focus |
|---|---|---|
| Inline suggestions | Complete code while editing | Check context, correctness, and style |
| Ask mode | Explain, answer, and suggest | Validate facts and suggested snippets |
| Plan mode | Break work into implementation steps | Check scope, dependencies, and omissions |
| Agent mode | Carry out a bounded task using tools | Inspect edits, commands, tests, and side effects |
| Model selection | Choose an available model for chat | Follow availability and data policies |

## How it works in practice

For the date parsing defect, start with a narrow Ask prompt: describe the input format, expected timezone behavior, and relevant function. Ask Copilot to identify edge cases and propose tests. Review the cases against the bug report, then add or adapt tests in the project's style. Do not paste customer data if the organization's policy prohibits it.

If the defect crosses a parser, validation helper, and tests, use Plan mode to request a sequence of changes. Confirm that the plan includes invalid input, boundary dates, and compatibility requirements. Correct assumptions before asking Agent mode to implement the bounded plan. Keep the task limited to the defect and specify which files or behavior must remain stable.

After the agent finishes, inspect the diff. Confirm that it changed only intended files, that tests reflect the requirement, and that no credentials or unrelated generated files appeared. Review each command the agent ran and rerun the standard test and static analysis commands in the trusted project environment. If the code needs a different supported model, use the model selector and repeat the review. A passing test suite is evidence about tested cases, not a guarantee of overall correctness.

:::predict An assistant proposes a change across three files and reports that tests passed. One file changes access rules outside the requested task. What should the reviewer do before merging?
Inspect the full diff, remove or justify the unrelated change and verify the relevant tests on the final revision. Selecting a different model would not establish that the access change belongs in this pull request.
:::

:::warning Common pitfalls
- Treating a plausible suggestion as verified code. Check it in the project and run relevant validation.
- Using Agent mode for a vague goal. Define scope, expected behavior, and boundaries before delegating the task to the tool.
- Confusing Plan mode with implementation. A plan describes steps; review and execution are separate decisions.
- Assuming model choice changes access rights. Model selection does not replace repository permissions or organization policies.
- Reviewing only an agent's summary. Inspect the complete diff and commands that affected the workspace.
- Sharing sensitive source or customer information without policy review. Use only approved clients and data handling rules.
:::

:::exam-lens Exam focus
- Recognize common Copilot code assistance such as suggestions, explanations, tests, and fixes.
- Distinguish Ask, Agent, and Plan modes by their purpose.
- Identify Agent mode as tool-using autonomous work that can edit files and run commands.
- Understand model selection as choice among available chat models, subject to client and policy.
- Keep human review and testing in the development process.
:::

## Summary

- Copilot provides suggestions and chat assistance for code tasks.
- Ask mode answers and suggests, Plan mode outlines work, and Agent mode can perform a task with tools.
- Model selection concerns the model used for chat, not repository authorization.
- Availability depends on supported clients, plans, and organization policies.
- Developers must inspect generated changes and validate them in context.
