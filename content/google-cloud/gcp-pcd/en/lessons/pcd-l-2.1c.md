---
id: pcd-l-2.1c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.1]
lang: en
title: "Use IDE and AI assistance with reviewable code changes"
summary: "Configure Cloud Code and AI coding assistance around repository context, tests, privacy, and human review."
origin: ai-draft
sources:
  - url: https://cloud.google.com/code/docs
    title: "Cloud Code documentation"
    checked: 2026-12-19
    expect: ["Cloud Code", "IDE"]
  - url: https://cloud.google.com/gemini/docs/codeassist/overview
    title: "Gemini Code Assist overview"
    checked: 2026-12-19
    expect: ["Gemini Code Assist", "code completions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software team adopts an IDE extension that can generate code and explain Kubernetes manifests. A developer accepts a generated retry loop that retries every error, including invalid credentials, and the service begins hammering a downstream API. The engineering manager wants developers to use assistance productively while preserving security review, tests, and clear responsibility for generated changes.
:::

## What you need to know

### IDE integrations reduce context switching

Cloud Code provides tools and integrations for developing applications that use Google Cloud, including support in common IDE workflows. Depending on the environment, it can help with Cloud Run and Kubernetes development, local testing, deployment, and configuration editing. An IDE integration does not make deployment choices automatically correct. Developers still need to understand the target runtime, identity, network, and resource limits.

Use the IDE to improve feedback, not to hide the build process. Keep application configuration, container definitions, Kubernetes manifests, and deployment settings in source control. Use repeatable commands so a teammate or CI system can reproduce the same test and build outside the IDE. If the editor adds generated files, review them like any other code.

### AI assistance is a suggestion source, not an authority

Gemini Code Assist can provide code completions and other development assistance in supported IDEs and workflows. A suggestion may be incomplete, use an outdated API, or misunderstand the application's constraints. Review generated code for correctness, security, licensing requirements, and project conventions before accepting it.

Use relevant repository context to improve suggestions, but avoid sending secrets, customer data, or sensitive code to tools unless the organization's policy and product configuration permit it. Do not paste production logs with tokens or personally identifying information into a prompt. Redact examples and use synthetic data for debugging.

Generated code needs the same tests as human-written code. For a retry loop, test transient and permanent errors separately, enforce a maximum attempt count, and use backoff where the service contract recommends it. For generated IAM or network configuration, inspect every principal, permission, and ingress path. A plausible code block is not evidence that the resource exists or behaves as described.

### Tool permissions should match the task

IDE tools may interact with local source, terminals, cloud resources, or deployment services. Grant the user and tool only the permissions needed. Separate read-only inspection from mutation. Before allowing an IDE to deploy, confirm which project, region, account, and resource it will target. An extension that can run shell commands operates with the user's local permissions.

The team should maintain code review and CI gates. Tests catch behavior; linters catch style and some risky patterns; security scanning checks dependencies and artifacts. Reviewers assess architecture and data handling. No single gate replaces the others. Record human ownership for changes, including AI-assisted changes, so incident response has a responsible engineer.

| Development aid | Useful for | Required check |
|---|---|---|
| Cloud Code IDE tooling | Cloud-native configuration and local workflow | Reproduce builds and deploys outside the editor |
| Code completion | Boilerplate and common code patterns | Review APIs, error paths, and security |
| AI explanation | Understanding unfamiliar configuration | Verify claims against official documentation |
| Generated tests | Expanding test cases | Check that assertions test intended requirements |
| Deployment integration | Short feedback loop | Confirm target identity and permissions before mutation |

## How it works in practice

The team documents supported IDE plugins and minimum versions. Repository instructions provide build, test, and deployment commands. Developers use synthetic examples when asking for code suggestions. They run formatters, static analysis, and tests locally, then open a review with the generated diff and any relevant design rationale.

For retry behavior, the reviewer checks that the code distinguishes transient service failures from invalid requests and permission errors. The test suite verifies that permanent failures are not retried indefinitely. For infrastructure suggestions, a second reviewer checks that the service account is narrowly scoped and that public ingress is intentional. CI runs the same checks from a clean environment.

```python
def should_retry(status_code):
    # Example policy only. Use the actual dependency's documented error model.
    return status_code in {429, 500, 502, 503, 504}

for attempt in range(max_attempts):
    response = call_dependency()
    if response.ok:
        break
    if not should_retry(response.status_code):
        raise PermanentRequestError(response.status_code)
    wait_with_bounded_backoff(attempt)
```

This example shows explicit retry classification and a bound. It is not a universal HTTP retry policy. The team verifies the dependency's idempotency and retry-after behavior. If a request is not safe to repeat, the application uses an idempotency token or does not retry automatically.

The release engineer checks active project and identity before any deployment action. Production deployment runs through the reviewed pipeline with a dedicated identity. The team captures IDE and AI tool configuration in internal guidance without assuming every suggestion is correct. After incidents involving generated code, the team updates tests and review guidance to prevent the same failure class.

The team also reviews generated changes for licensing and dependency implications. An assistant can suggest a package that is not approved or a copied code pattern whose source is unclear. Use the organization's dependency policy and run software composition analysis before release. If a suggestion introduces a new framework or cloud service, ask whether the operational burden is justified and whether an official supported client already exists.

AI assistance may produce a test that mirrors the implementation rather than the user requirement. Reviewers should derive test cases from the acceptance criteria and failure modes, then compare the generated assertions with those expectations. Keep a test that would fail if the original bug returns. This makes AI-assisted changes accountable to observable behavior instead of the plausibility of the generated explanation.

:::warning Common pitfalls
- **Accepting generated code without understanding it.** Review assumptions and failure behavior before merge.
- **Retrying every error.** Separate transient from permanent failures and cap attempts.
- **Pasting secrets or private customer data into prompts.** Use approved settings and synthetic examples.
- **Relying on IDE-only deployment state.** Reproduce the workflow in CI from source control.
- **Letting an extension deploy with broad user rights.** Confirm target and reduce permissions.
- **Treating generated tests as complete.** Verify that they assert the required behavior and edge cases.
:::

:::exam-lens Exam focus
- Identify how IDE integrations support cloud-native development.
- Explain why generated code still requires review and testing.
- Apply privacy and least-privilege practices to developer tools.
- Distinguish transient retry behavior from permanent errors.
- Keep builds and deployments reproducible outside an individual IDE.
:::

### Evidence review

AI assistance belongs inside the same review boundary as other code changes. A plausible completion can still use a deprecated API, mishandle an error, or assume a permission that production does not grant. Ask the tool for a narrow change, inspect the diff, and compare the result with official product documentation and repository conventions. Do not treat generated tests as independent evidence when they merely repeat the implementation assumption. Derive tests from user-visible acceptance criteria and failure cases. Keep prompts free of credentials, customer records, and internal material not approved for the configured service. Review any suggested dependency for licensing, maintenance, and deployment impact. IDE assistance can accelerate exploration, but production changes should remain traceable to a source revision, reviewer, and reproducible build.

:::predict A generated client call compiles and its test passes, but the official API reference shows the method returns a long-running operation. What should the reviewer verify before accepting the change?
Check that the code handles operation completion, errors, and timeouts according to the documented API behavior. Compilation and a narrow generated test do not verify asynchronous semantics. Add requirement-based tests and retain human review.
:::

## Summary

- IDE integrations can shorten cloud development feedback loops.
- AI assistance produces suggestions that must be checked against requirements and official docs.
- Generated code needs ordinary security review and tests.
- Protect sensitive data and limit tool permissions.
- Keep production releases in a reproducible, reviewed pipeline.
