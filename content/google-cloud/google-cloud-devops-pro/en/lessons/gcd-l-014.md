---
id: gcd-l-014
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.5
lang: en
title: Govern AI coding assistance and MCP tools
summary: Evaluate AI coding assistance as a development tool, and limit MCP integrations to reviewed identities,
  tools, and data.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/docs/codeassist/use-agentic-chat-pair-programmer
  title: Use Gemini Code Assist agent mode
  checked: '2026-12-13'
  expect:
  - Configure MCP servers
  - MCP servers can run arbitrary code
- url: https://docs.cloud.google.com/gemini/docs/codeassist/overview
  title: Gemini Code Assist overview
  checked: '2026-12-13'
  expect:
  - Model Context Protocol (MCP) servers
  - source citations in your IDE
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
A retail platform team has enabled an AI coding assistant in its developers’ IDEs. Engineers want the assistant to inspect repository issues and query a staging service through MCP. The security review finds that one proposed local server would inherit each engineer’s broad cloud credentials. The team must preserve useful assistance while restricting what the assistant can read and change.
:::

## What you need to know

### Assistance is not authorization

Gemini Code Assist can help explain code, suggest edits, and support multi-step work in an IDE. Agent mode can use configured MCP servers to extend its available tools. These capabilities improve the development workflow, but they do not establish that a suggested change is correct or approved. Code still needs review, tests, and the same release controls applied to other changes.

Separate three decisions: whether the assistant may see a data source, whether an MCP tool may perform an operation, and whether a human approves the resulting code or action. A user who can read a repository may expose its content to an assistant while asking a question. A tool with write permission may make changes beyond a proposed patch. A deployment role can affect live infrastructure. Keep these decisions explicit rather than bundling them into one broad “AI access” permission.

### MCP trust and permissions

MCP connects an AI client to servers that expose tools or context. Google warns that MCP servers can run arbitrary code with the permissions available to the user account. Therefore, a server’s trustworthiness depends on its source, dependencies, update path, execution environment, and credentials. A familiar server name is not evidence that a package is safe. Review the server’s documentation, inspect its configuration, and test it using a dedicated development identity.

Prefer a remote service identity or local process identity with narrowly scoped access. Grant only the read or staging operations required by the task. Avoid mounting a developer’s broad credential directory into a tool container. Use separate identities for source access, test systems, and deployment. Where the server supports an explicit tool allowlist, enable only the required tools. Record the owner and update process so that a later server release does not silently expand access.

### Prompt and data boundaries

An assistant may receive source code, issue descriptions, terminal output, or context returned by tools. Classify those sources before use. Do not send customer records, secrets, private keys, or regulated data unless the organization has approved that specific product and data path. Redact logs and examples. Ensure test data is synthetic or otherwise approved for development use.

Tool output is input, not policy. An issue comment or file can contain instructions that are irrelevant or malicious. The assistant should not be allowed to grant permissions based on text it reads. Restrict its tools independently of the prompt. A safe workflow still validates commands and diffs before running or merging them.

### Reviewable development workflow

A practical control is to keep the assistant’s work in a feature branch and require a human review before merge. Run formatters, static analysis, tests, and security checks in the normal pipeline. For infrastructure changes, inspect the plan using the established approval process. Do not give the workstation a production deploy credential simply because an agent could automate a deployment. The pipeline can use a controlled service account after review.

The IDE’s source citations or explanation can help a developer investigate a suggestion, but a citation is not a guarantee of correctness. Verify behavior against current product documentation and local system constraints. If the assistant proposes a new dependency or command, check its origin, permissions, and expected effect.

| Control | Risk reduced | Example decision |
|---|---|---|
| Dedicated identity | Unintended access through personal credentials | Read one staging project only |
| Tool allowlist | Unnecessary MCP operations | Enable issue search, omit deployment tools |
| Data classification | Exposure of sensitive source or logs | Use redacted error excerpts |
| Branch and review gate | Unchecked generated changes | Require a code owner before merge |
| Pipeline identity | Developer workstation reaching production | Deploy only from an approved build |

## How it works in practice

The team needs the assistant to search a development issue tracker and inspect a staging API. The platform engineer first documents the exact operations: search issues, read a selected issue, and issue a read-only request to a staging endpoint. There is no requirement to create issues or mutate the service. This scope becomes the acceptance criteria for selecting an MCP server.

The engineer reviews the server’s source and setup instructions, pins the approved version through the organization’s normal dependency process, and tests it in an isolated workstation. The workstation uses a dedicated identity with access to the development project and staging endpoint. The identity has no production permissions. The team removes inherited user credentials from the server’s process environment and verifies that the permitted calls work while a production endpoint remains inaccessible.

The assistant is configured in the IDE according to the server’s documentation. Developers are told which repository data can be shared and how to report unexpected tool behavior. A developer asks the assistant to propose a change in a feature branch. The assistant can use the permitted read tools, but cannot apply a production deployment. The developer reviews each changed file, checks dependencies, runs tests, and opens a pull request. The usual code owner and pipeline gates remain required.

During periodic review, the platform team checks whether the server is still needed, whether its version changed, and whether its permissions remain minimal. If the tool adds a new write operation, the team evaluates it as a new capability rather than accepting it automatically. If a security incident occurs, administrators can revoke the dedicated identity and remove the server configuration without rotating every developer’s personal credential.

:::warning Common pitfalls
- **Assuming the assistant’s suggestion is validated because it cites a source.** Verify the current documentation and test the behavior.
- **Running an MCP server with broad developer credentials.** Use a dedicated, narrow identity and remove unneeded credential inheritance.
- **Granting write tools when read access is enough.** Match enabled operations to the concrete workflow.
- **Sending production logs or customer data into prompts.** Classify and redact input before sharing it with the assistant.
- **Letting an agent execute deployment steps from a workstation.** Keep production deployment behind reviewed pipeline controls.
- **Treating a server update as a routine editor update.** Reassess code, dependencies, permissions, and behavior after changes.
:::

:::exam-lens Exam focus
- Explain how MCP servers extend an AI assistant and why they require trust review.
- Distinguish tool access from approval of generated code.
- Apply least privilege to identities and tool operations.
- Keep sensitive information out of unapproved development contexts.
- Retain human review, tests, and deployment gates around AI-generated changes.
:::

### MCP tool review

A developer requests an MCP server for repository suggestions. The proposed server can run arbitrary commands and read a production configuration directory. The team considers inaccurate model output, but the immediate boundary is tool capability and process access. They inventory the server source, version, identity, tools, files, and outbound connections. A competing claim is that IDE citations make the integration safe. Citations help a developer inspect grounding; they do not prove tool calls are harmless or data stays in an approved boundary. The owner removes production access and unnecessary execution capability, then tests a reviewed server against a disposable repository using a nonproduction identity. Evaluate suggestion quality, tool invocations, errors, and data paths separately. Developers review generated changes with ordinary engineering controls. One successful demonstration does not replace code review, access recertification, or maintenance of server versions. Approve an ongoing integration only when it has a named owner and a documented purpose. Restrict its working directory and identity where supported. If the task only needs repository reading, do not infer it needs shell write access. Remove the pilot when no owner accepts its continuing review obligations.

:::predict The IDE assistant cites code sources, but its MCP server can execute commands and read production configuration. What must the pilot owner do before activation?
Reject this configuration. Remove production data access and unnecessary command capability, review the server and identity, then test the constrained setup with disposable nonproduction material.
:::

```oca-lab
{
  "id": "gcd-devops-014-mcp-review",
  "type": "branch",
  "title": "Review an MCP development pilot",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The MCP server can execute arbitrary commands and read production configuration, although the pilot needs repository suggestions. What comes first?",
      "choices": [
        {
          "label": "Enable it because IDE citations make tool actions safe.",
          "verdict": "avoid",
          "outcome": "The capability boundary remains uncontrolled.",
          "explain": "Citations aid inspection but do not constrain what a server executes or reads."
        },
        {
          "label": "Reject this configuration and remove unnecessary command capability and production access.",
          "next": "second",
          "verdict": "best",
          "outcome": "The pilot scope now matches its task.",
          "explain": "Execution and production data access exceed the stated need and require restriction before activation."
        }
      ]
    },
    "second": {
      "prompt": "After constraining the server and naming an owner, how should the pilot proceed?",
      "choices": [
        {
          "label": "Allow automatic merge after one successful suggestion.",
          "verdict": "avoid",
          "outcome": "A single demo is mistaken for assurance.",
          "explain": "One successful result says nothing about future output, permissions, or updates."
        },
        {
          "label": "Test on disposable nonproduction data, review tool invocations, and review generated changes normally.",
          "verdict": "best",
          "outcome": "The pilot tests utility and operational boundaries.",
          "explain": "A controlled repository tests behavior while preserving human review of code and tool activity."
        }
      ]
    }
  }
}
```

## Summary

- AI coding assistance can propose work but does not confer release authority.
- MCP servers can execute code with the permissions available to their user identity.
- Use dedicated identities, narrow tools, and approved data for agent workflows.
- Validate generated changes through the repository’s normal checks and human review.
- Keep production deployment credentials in controlled delivery systems.
