---
id: ghc-l-4.1
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-4.1]
lang: en
title: "Prompt structure, context determination, and crafting best practices"
summary: Structure Copilot prompts effectively, understand how editors and workspaces determine context automatically, and apply prompt crafting best practices.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
    title: "Prompt engineering for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["start general, then get specific", "break complex tasks into simpler tasks", "context"]
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/repository-indexing
    title: "Repository indexing for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["index", "copilot", "context"]
  - url: https://docs.github.com/en/copilot/get-started/best-practices
    title: "Best practices for using GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["be specific about your requirements", "provide examples", "coding practices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A junior developer asks Copilot Chat to "fix my data importer", while only having `README.md` open in the editor. Copilot responds with a generic Python script using `pandas`, even though the project is a Go microservice using `encoding/csv` and custom retry helpers defined in two closed files. You need to teach the team how Copilot determines context automatically, how to structure prompts from broad intent to concrete constraints, and which daily prompt-crafting habits yield accurate code on the first pass.
:::

## What you need to know

### How GitHub Copilot determines context

A prompt is never evaluated in isolation; Copilot combines your explicit words or comment with implicit **context** collected from your environment:

- **Inline suggestions in the IDE**: Copilot inspects code **before and after** the cursor (Fill-in-the-Middle), the **current filename and file extension**, **neighboring open tabs** (matching relevant symbols and types), and **project structure / imports** (subject to content exclusions). Keeping related interface or model files open in adjacent tabs dramatically improves completion quality.
- **Copilot Chat in the IDE**: In addition to open files and active text selections, Chat incorporates conversation history, workspace/repository **indexing** (semantic code search across your project), explicit `#` context variables (`#file`, `#selection`), and active custom instructions.
- **GitHub.com and Copilot CLI**: Context comes from the active repository, pull request diff, issue body, Copilot Space sources, `@path` file references, and discovered `copilot-instructions.md` or `AGENTS.md` files.

### Anatomy and structure of an effective prompt

GitHub documents a clear pattern for structuring prompts across inline comments, Chat, CLI, and agents:

1. **Start general, then get specific**: Open with a concise one-sentence goal describing *what* you want to build or solve, then list specific requirements (inputs, return types, error behavior, libraries, performance limits).
2. **Put critical requirements at the beginning and end**: LLMs give extra weight to instructions at the start and end of a prompt, so place non-negotiable constraints there rather than burying them in the middle of a long paragraph.
3. **Break complex tasks into smaller steps**: Instead of requesting an entire multi-module feature in one giant prompt, decompose it into single-responsibility functions or sequential sub-tasks.
4. **Describe intent through good coding practices**: Meaningful function names (`parseInvoiceCsvRow` instead of `process`), clear parameter types, and top-level docstrings act as high-signal context for inline completions.

### Prompt-crafting best practices

- **Provide explicit input/output examples or unit tests**: Showing expected inputs, edge cases, and return shapes eliminates ambiguity faster than abstract prose.
- **Reference exact files and symbols**: Use `#file:path/to/file` in IDE Chat or `@path` in Copilot CLI instead of letting the model guess filenames or schemas.
- **State desired libraries and patterns positively**: Specify "Use Go standard library `encoding/csv` and return wrapped errors with `fmt.Errorf`" rather than leaving technology choices open.
- **Iterate incrementally**: Generate a small helper, verify it with tests, and refine via focused follow-ups rather than regenerating 300 lines at once.

| Context signal or practice | Applies to | What it tells Copilot | Developer action |
| --- | --- | --- | --- |
| Prefix + suffix around cursor (FIM) | Inline suggestions | Immediate syntax, types, and expected return flow | Write clean signatures, types, and comments before cursor |
| Neighboring open tabs | Inline suggestions & Chat | Domain structs, interfaces, and helper patterns | Open relevant `types`/`models` tabs; close unrelated files |
| Workspace / repository indexing | IDE Chat, Agents, GitHub.com | Cross-file architecture and existing utilities | Keep workspace indexed; mention symbols or `#file` |
| General goal -> specific constraints | Chat, CLI, Agent prompts | Scope first, exact guardrails at start/end | Lead with objective, bullet constraints, name allowed libs |
| Task decomposition | Inline & Chat | Clear single-responsibility target per step | Split multi-step workflows into sequential functions |

## How it works in practice

Rewrite the junior developer's vague request ("fix my data importer") using strong context setup and structured prompting in both inline coding and Chat.

First, for **inline completions**, open `internal/importer/types.go` in an adjacent tab so Copilot sees the exact `InvoiceRow` struct, then write a descriptive signature and comment inside `internal/importer/csv.go`:

```go
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
)

// ParseInvoices reads CSV rows from r using the header row (id,amount_cents,currency).
// It skips empty lines, rejects negative amounts, and returns all valid InvoiceRow records.
func ParseInvoices(r io.Reader) ([]InvoiceRow, error) {
```

Because `ParseInvoices` states the exact package (`encoding/csv`), parameter (`io.Reader`), struct (`InvoiceRow` from the open tab), and failure rules (skip empty lines, reject negative amounts), inline ghost text immediately aligns with your Go codebase.

Second, for **Copilot Chat**, attach the relevant files explicitly and structure the prompt from general goal to specific requirements:

```text
Update #file:internal/importer/csv.go to support streaming large CSV files without loading the full file into memory.

Requirements:
- Use Go standard library `encoding/csv` and match error wrapping style in #file:internal/importer/errors.go.
- Process rows one at a time via a callback `func(InvoiceRow) error` and stop immediately on callback error.
- Reject negative `amount_cents` or non-3-letter `currency` codes with a descriptive row-numbered error.
- Do not add external third-party dependencies.
```

Notice how the prompt opens with the high-level goal, pins exact files with `#file`, specifies constraints clearly, and repeats critical dependency boundaries at the end.

### Make the context request inspectable

A prompt can be specific while still leaving the model without the files that define the project contract. In the importer scenario, `README.md` may explain the service but cannot supply a closed helper’s exact signature or the `InvoiceRow` fields. Open those files in the IDE or attach them explicitly in Chat, then state which existing behavior should be reused. Avoid asking Copilot to infer a private interface from a package name or a broad description of the feature.

Before accepting a generated change, compare its imports and types with the referenced files. Check that the requested error behavior matches repository conventions and that no external dependency appeared when the prompt prohibited one. A well-structured request reduces ambiguity, but the result still needs review and tests. When the task spans multiple concerns, ask for one stage at a time: identify the data contract, implement row processing, add error cases, then write or run tests. This makes it easier to locate which requirement a later edit failed to preserve.

:::predict Copilot proposes a `pandas` importer after seeing only `README.md`; the repository uses Go `encoding/csv` and a retry helper in a closed file. What context change and prompt structure would address both mismatches?

**Answer:** Open or explicitly attach the relevant Go interface and retry-helper files, then state the goal followed by concrete input, error, dependency, and return constraints. Keep non-negotiable requirements at the prompt boundaries and decompose the importer into reviewable steps.
:::

:::warning Common pitfalls
- **Closing relevant interface/schema tabs before prompting**: Relying on inline completions while `types.go` or `schema.prisma` is closed forces Copilot to guess field names from memory.
- **Writing vague one-line prompts like "make this better"**: Without target metrics (latency, readability, error handling) or language constraints, Copilot picks arbitrary defaults.
- **Asking for an entire subsystem in one prompt**: Monolithic prompts produce brittle, half-integrated code; decomposing into sequential steps produces cleaner, testable units.
- **Burying critical security or API constraints in the middle of a wall of text**: Place must-follow constraints at the start and end of the prompt.
- **Using generic function names like `handleData(x)`**: Poor naming starves the model of intent cues; strong names and type annotations guide completions automatically.
:::

:::exam-lens Exam focus
- Identify how Copilot determines context across surfaces (code before/after cursor via FIM, filename/extension, neighboring open tabs, project structure, workspace/repository indexing, `#file`/`@` references, custom instructions).
- Know the recommended prompt structure: **start general, then get specific**, place key requirements at the **beginning and end**, break complex tasks into simpler sub-tasks, and provide examples.
- Recognize why opening relevant neighbor files and using descriptive identifiers improve inline completions without changing Chat settings.
:::

## Summary

- Copilot gathers context automatically from surrounding code (FIM), active filenames, open editor tabs, workspace indexes, and explicit file references.
- Well-structured prompts lead with a general objective, follow with concrete constraints, and place critical rules at the start and end.
- Decomposing complex tasks into small steps and naming functions and types clearly produces higher-precision code.
- Closing unrelated tabs and keeping key schema or interface files open prevents context noise during inline coding.
