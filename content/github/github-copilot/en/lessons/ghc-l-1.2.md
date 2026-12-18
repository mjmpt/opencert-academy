---
id: ghc-l-1.2
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-1.2]
lang: en
title: "Validating AI-generated code and output"
summary: Validate GitHub Copilot code, tests, and explanations using functional checks, static analysis, dependency audits, and intent verification.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/tutorials/review-ai-generated-code
    title: "Review AI-generated code (GitHub Docs)"
    checked: 2026-12-18
    expect: ["start with functional checks", "codeql", "verify context and intent"]
  - url: https://docs.github.com/en/copilot/get-started/best-practices
    title: "Best practices for using GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["check copilot's work", "replace your expertise"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics startup speeds up feature delivery by adopting GitHub Copilot across its Python and TypeScript services. Two sprints later, an outage hits production: a Copilot-generated pagination helper compiles and passes basic happy-path tests, yet silently drops the last item when a page boundary aligns with an exact multiple of 25, and introduces a transitive dependency with a known vulnerability. The engineering lead asks you to establish a repeatable validation workflow that every developer must run before opening a pull request.

## What you need to know

### Why AI output always requires validation

GitHub Copilot generates plausible code by predicting token sequences conditioned on your prompt and surrounding context. It does not formally prove functional equivalence, check live production data distributions, or guarantee compliance with your internal architecture unless external tools verify the result. Even when Copilot uses agent mode to run a test command, the tests themselves might have been AI-generated and could mirror the same wrong assumption as the implementation.

Validation therefore protects four distinct dimensions of software quality:

1. **Functional correctness**: Does the code compile, handle boundary conditions, and satisfy business requirements rather than only the happy path?
2. **Architectural and contextual fit**: Does the change reuse existing repository abstractions, error types, and logging conventions rather than inventing parallel helpers?
3. **Security and dependency hygiene**: Does the snippet avoid injection flaws, hardcoded secrets, broken access control, or risky third-party libraries?
4. **Performance and maintainability**: Does the solution scale under realistic data volume without N+1 queries, memory leaks, or unreadable nesting?

### The multi-layer validation pipeline

GitHub recommends combining deterministic automated tools with structured human review, starting with fast functional checks before deeper architectural inspection.

- **Compiler, type checker, and linter**: Run strict type checking (`tsc --noEmit`, `mypy`, `go vet`) and project linters first. These tools catch hallucinated method signatures, unused variables, and type mismatches in seconds.
- **Automated unit and integration tests**: Never rely solely on tests written alongside the code without inspecting their assertions. Check boundary values (zero, negative, empty collections, off-by-one page sizes, null inputs) and confirm that failing states raise expected errors.
- **Static application security testing (SAST) and code quality**: Tools such as CodeQL and GitHub Code Quality detect taint flows (SQL injection, XSS, path traversal), maintainability issues, and coverage gaps that manual skimming often misses.
- **Dependency and secret scanning**: Tools like Dependabot and secret scanning flag newly introduced packages with known CVEs or hardcoded API keys before code reaches the default branch.
- **Intent and assumption review**: Ask whether the code solves the actual ticket requirement, whether hidden business assumptions were invented, and whether existing repository utilities already perform the same work.

### Using Copilot itself as a secondary reviewer

While Copilot must never be the sole validator of its own output, you can use Copilot Chat and Copilot code review to surface blind spots during validation. Prompting Copilot in a fresh chat thread to inspect a diff for missing edge cases, concurrency hazards, or security flaws forces the model to evaluate the code critically rather than justifying its earlier completion. Pairing that AI feedback with deterministic tools (tests, CodeQL, linters) gives you both rapid triage and verifiable proof.

| Validation layer | What it catches | Deterministic? | Primary tools / practice |
| --- | --- | --- | --- |
| Build and static types | Hallucinated APIs, wrong parameter types | Yes | Compiler, `tsc`, `mypy`, `eslint` |
| Unit and integration tests | Off-by-one logic, broken edge cases | Yes | `pytest`, `jest`, `go test`, Playwright |
| Security and dependency scans | Injection flaws, exposed keys, vulnerable packages | Yes | CodeQL, Dependabot, secret scanning |
| AI-assisted critique | Missing test scenarios, architectural drift | No (advisory) | Fresh Copilot Chat review, Copilot code review |
| Human peer review | Wrong business logic, silent assumptions, maintainability | Human judgment | Pull request review against requirements and README |

## How it works in practice

Use a structured two-stage validation workflow whenever accepting non-trivial Copilot suggestions or reviewing an agent-generated pull request.

Stage 1 runs deterministic local checks immediately after accepting or generating code:

```sh
# Run type checks, linter, and test suite with coverage
npx tsc --noEmit
npm run lint
npm test -- --coverage

# Check for newly added or vulnerable dependencies
npm audit --audit-level=moderate
```

Stage 2 verifies context, intent, and hidden assumptions using focused prompts in a clean Copilot Chat thread before requesting human peer review. Notice how each prompt asks for evidence and missing cases rather than asking "is this code good?":

```text
Review the diff in #file:src/pagination.ts against our API conventions in #file:docs/api-standards.md:
1. List every assumption this code makes about sort order, total count, and empty pages.
2. Identify boundary conditions (page=0, pageSize=1, exact multiple of pageSize, empty result) that are not covered by #file:tests/pagination.test.ts.
3. Check for any security or performance issues such as unbounded queries.
```

Once Copilot lists missing boundary cases, write or inspect the corresponding test assertions yourself and confirm the test fails if you deliberately break the off-by-one boundary. That proves the test actually verifies the invariant rather than rubber-stamping a bug.

## Common pitfalls

- **Trusting AI-generated tests without reading assertions**: If Copilot writes both a buggy function and unit tests that assert the buggy behavior, the test suite passes while production breaks. Always verify expected outputs from first principles.
- **Skipping CodeQL or dependency review for small diffs**: Even a five-line helper can introduce a regex denial-of-service pattern, an unescaped template, or an unvetted npm package.
- **Validating in the same cluttered chat thread**: Asking Copilot "did you make any mistakes?" inside the thread that just generated the code encourages confirmation bias. Open a clean session or use Copilot code review.
- **Checking only syntax and happy-path execution**: Code that runs cleanly on three sample records can fail on empty arrays, Unicode input, timezone shifts, or exact batch boundaries.
- **Confusing Copilot Chat security hints with full SAST**: Copilot Chat spots common patterns like `innerHTML` XSS, yet GitHub explicitly warns not to rely on chat alone for comprehensive security analysis.

## Exam focus

- Explain why generative AI output must be validated even when it compiles and looks idiomatic.
- Sequence the validation workflow: start with functional checks (build, tests, static analysis with CodeQL and Dependabot), then verify context, business intent, and architectural alignment.
- Recognize the limitation of validating AI code solely with AI-generated tests or in the same conversational thread.
- Identify which automated GitHub tools complement human review (CodeQL, Dependabot, secret scanning, GitHub Code Quality).

## Summary

- Generative AI predicts plausible code without verifying business logic, live dependencies, or runtime invariants, making validation mandatory.
- Effective validation starts with deterministic functional checks: compilation, linting, boundary-focused tests, CodeQL, and dependency audits.
- Engineers must verify context and intent to confirm the code follows project architecture and does not invent business assumptions.
- Copilot Chat and Copilot code review help uncover missing tests and subtle bugs, while deterministic CI gates and human reviewers provide the final guarantee.
