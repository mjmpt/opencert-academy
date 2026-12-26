---
id: ghc-l-3.2b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-3.2]
lang: en
title: "Limitations of LLMs and GitHub Copilot"
summary: Understand architectural and practical limitations of large language models and GitHub Copilot, including context bounds, training cutoffs, rare stacks, and non-determinism.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/context-management
    title: "Managing context for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["context window", "measured in tokens", "accumulates"]
  - url: https://docs.github.com/en/copilot/responsible-use/chat
    title: "Application card: GitHub Copilot Chat (GitHub Docs)"
    checked: 2026-12-18
    expect: ["not designed to answer non-coding questions", "primary supported language", "english"]
  - url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/5-github-copilot-large-language-models
    title: "GitHub Copilot Large Language Models (LLMs) (Microsoft Learn)"
    checked: 2026-12-18
    expect: ["large language models", "fine-tuning", "training data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A platform team rolls out GitHub Copilot to two groups: a web frontend squad using TypeScript and React, and an embedded firmware squad using an internal proprietary C dialect plus a newly released RTOS SDK from last month. The frontend squad sees strong suggestions, while the firmware squad reports invented API functions, inconsistent answers across runs, and Copilot forgetting requirements mentioned 20 messages earlier in a long debugging thread. You need to explain the concrete technical limitations of LLMs and Copilot and how teams work around them.
:::

## What you need to know

### Token context window constraints

An LLM has no infinite working memory. Every interaction fits inside a fixed **context window** measured in **tokens** (short words or sub-word fragments). That single budget holds four competing components:

1. **System instructions and tool schemas**: Always present, consuming a fixed baseline of tokens before you type anything.
2. **User prompts and custom instructions**: Your current request plus repository or personal instructions.
3. **Model responses**: Every explanation and code block Copilot generated earlier in the thread.
4. **Tool calls and outputs**: File reads, terminal logs, search results, and MCP responses, which can consume thousands of tokens in one step.

When a long chat or agent session approaches the model's context window ceiling, older messages fall out or get compacted, causing Copilot to "forget" constraints from the start of the conversation. Users can inspect capacity with `/context` in Copilot CLI / Copilot app or via the context indicator circle in VS Code Chat.

### Knowledge cutoffs, training bias, and rare languages

Because foundation LLMs are trained on snapshots of public text and code up to a training cutoff date:

- **New SDKs and fast-moving APIs**: Frameworks or major version upgrades released after a model's training cutoff are missing from parametric memory unless supplied via current docs, MCP tools, Copilot Spaces, or open reference files.
- **Language and framework skew**: Languages heavily represented in open-source repositories (Python, JavaScript, TypeScript, Go, C#, C++, Ruby, Java) achieve higher accuracy than proprietary DSLs, mainframe languages, or brand-new internal libraries.
- **Outdated or insecure priors**: Models may default to legacy patterns (for example older library v1 syntax or unparameterized demos) that appeared frequently in historical public code.

### Cross-repository blind spots and static reasoning

- **Limited visibility outside active context**: Inline suggestions only see the active file and neighboring open tabs; they do not automatically scan separate repositories or private internal wikis unless you explicitly connect them via workspace indexing, Copilot Spaces, `@` references, or MCP servers.
- **Probabilistic prediction vs runtime verification**: An LLM predicts plausible next tokens; it cannot mathematically prove concurrency safety, measure actual database query latency, or know live production state unless an agent executes real tests or queries through approved tools.
- **Non-determinism**: Even with identical context, probabilistic sampling can yield different variable names, error handling, or edge-case behavior across runs.
- **Scope boundaries of Copilot Chat**: Copilot Chat is engineered for software development, coding, debugging, and repository workflows rather than non-coding general knowledge, and its primary supported language is **English**.

| Limitation category | Root cause in LLM / Copilot | Observable symptom | Practical mitigation |
| --- | --- | --- | --- |
| Fixed context window | System, history, and tool logs share finite token budget | Copilot drops early constraints in long threads | Run `/new` on topic switch; check `/context`; use subagents |
| Training data cutoff | Model weights reflect pre-cutoff public corpora | Copilot invents or uses old SDK methods | Paste current docs, use `#file`, MCP, or Copilot Spaces |
| Rare / proprietary stack | Sparse representation in public training data | Syntax errors or hallucinated helper calls | Provide few-shot examples and `.github/copilot-instructions.md` |
| Cross-repo blind spots | Inline completions only inspect local editor context | Duplicate helpers instead of shared org library | Index workspace, link Spaces, or add MCP docs server |
| Non-determinism | Probabilistic token sampling | Different code quality on repeated runs | Enforce deterministic tests, linters, and prompt files |

## How it works in practice

Overcome the firmware squad's limitations by matching each root cause to an explicit context or workflow control rather than blaming the model.

First, eliminate training-cutoff and proprietary-API hallucinations by supplying authoritative local signatures inside `.github/instructions/firmware.instructions.md`:

```markdown
---
applyTo: "firmware/**/*.c"
---
- Target RTOS SDK v4.2 only.
- Use `rtos_mutex_acquire(handle, timeout_ms)` instead of deprecated `osMutexWait`.
- Never dynamically allocate heap memory (`malloc`/`free`) inside interrupt handlers.
- Follow the error-return convention in `include/rtos_status.h`.
```

Second, keep long debugging sessions inside healthy token bounds:

```text
# In Copilot CLI or Copilot app, inspect how full the context window is
/context

# When switching from SPI driver debugging to bootloader layout, start fresh
/new
```

In VS Code, watch the small context-window circle near the Chat input box. Whenever a large stack trace or build log fills most of the window, delegate log parsing to a subagent (`#runSubagent`) or open a fresh thread with only the minimal failing function and `#file:include/rtos_status.h` attached.

Third, remember that Copilot Chat is not a general-purpose oracle outside software development and works most reliably with clear English technical prompts (while preserving product and code identifiers accurately).

### Turn a model limitation into a reviewable workflow

The frontend group and firmware group have different evidence available. A widely represented TypeScript and React stack can still receive incorrect suggestions, while a proprietary C dialect and a recent RTOS SDK give the model less familiar material to predict from. In either case, reviewers should compare the suggestion with repository interfaces and tests instead of treating fluency as evidence. For the firmware task, the source of truth is the versioned SDK reference and the project’s documented allocation and return-value rules.

Keep the prompt small enough to preserve those rules. Attach the failing function, the relevant header, and the concise compiler or test error. If the context indicator is nearly full, summarize the relevant state and start a focused thread rather than carrying unrelated logs forward. After implementation, run the project’s deterministic tests and static checks. This workflow addresses context loss and training gaps without claiming that a model can certify concurrency, memory safety, or live device behavior by itself.

:::predict In a long firmware chat, the context indicator is nearly full after several build logs, and Copilot forgets an early RTOS constraint. The SDK was released last month and is absent from the open files. Which two limitations are visible, and what should the team supply?

**Answer:** The finite context window can drop early constraints, and training-cutoff or rare-API gaps can produce invented SDK calls. Start a focused thread with minimal evidence and provide the current authoritative SDK signatures in an applicable instruction file or open reference, then verify behavior with tests.
:::

```oca-lab
{
  "id": "ghc-l-3.2b-firmware-context-recovery",
  "type": "branch",
  "title": "Restore the missing firmware context",
  "prompt": "Use the context-window and SDK evidence to choose a bounded next step.",
  "trademark": "Illustrative GitHub Copilot administration and workflow exercise using synthetic evidence.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The context indicator is nearly full after several long build logs. Copilot has dropped the early requirement to avoid heap allocation in interrupt handlers. Which action best restores the constraint before the next request?",
      "choices": [
        {
          "label": "Keep appending more logs to the same conversation so the old requirement is repeated in history.",
          "verdict": "avoid",
          "outcome": "More history competes for the same finite context budget and does not reliably restore the missing constraint.",
          "explain": "Reduce accumulated context and restate the important requirement in the active request."
        },
        {
          "label": "Ask Copilot to infer the constraint from the proprietary SDK name.",
          "verdict": "avoid",
          "outcome": "The lesson’s rare-language and private-library limits mean the model may not know that rule from the name.",
          "explain": "Supply the authoritative constraint and interface explicitly."
        },
        {
          "label": "Start a focused thread with the failing function and relevant status header, and restate the no-allocation constraint.",
          "verdict": "best",
          "outcome": "The new request carries a small relevant context and makes the critical rule explicit.",
          "explain": "A fresh, minimal context helps when long history has displaced an early requirement.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The new SDK’s current signature is not present in the model’s training snapshot or open context. What should the team add before asking for implementation?",
      "choices": [
        {
          "label": "A longer natural-language request that says the API is obvious.",
          "verdict": "avoid",
          "outcome": "Calling an unavailable or proprietary API obvious does not supply its signature or contract.",
          "explain": "Attach the actual reference or examples rather than relying on assertion."
        },
        {
          "label": "A prompt asking for a confident answer without mentioning the SDK version.",
          "verdict": "avoid",
          "outcome": "Confidence does not resolve version uncertainty or establish that a guessed call exists.",
          "explain": "State the target SDK and provide its current supported interface."
        },
        {
          "label": "The current authoritative API signature and applicable local instructions, then tests for the expected behavior.",
          "verdict": "best",
          "outcome": "The prompt receives current evidence and the implementation still has to pass deterministic checks.",
          "explain": "Provide current references for cutoff gaps and verify runtime behavior independently."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Staying in a single 50-turn chat thread across multiple features**: Accumulated build logs and old code snippets push initial rules out of the context window and inflate AI credit usage.
- **Assuming Copilot automatically knows private company libraries in other repos**: Unless connected via Spaces, MCP, or open tabs, Copilot has zero visibility into separate repositories.
- **Expecting identical answers from identical prompts**: Non-determinism means prompt files and custom instructions guide style, while automated tests must verify behavior every time.
- **Using Copilot Chat for non-coding business or legal advice**: Copilot Chat is explicitly scoped away from non-coding topics and cannot substitute for legal, compliance, or domain specialists.
- **Ignoring model selection when tackling deep reasoning vs fast completion**: Picking a small, fast completion model for complex multi-file architecture reasoning increases errors, whereas heavy reasoning models add latency to simple edits.
:::

:::exam-lens Exam focus
- Identify the components that compete inside a **token context window** (system instructions, tool schemas, user prompts, model responses, tool outputs) and why long sessions degrade accuracy.
- Explain **training data cutoffs**, **language/framework skew**, **cross-repository blind spots**, and **non-determinism**.
- Recognize Copilot Chat's intended scope (coding tasks, English as primary supported language) and why LLMs cannot verify runtime behavior without executing tests or tools.
- Select the right workaround for each limitation (`/new` or `/context` for window exhaustion, few-shot examples or custom instructions for rare SDKs, Spaces or MCP for external context).
:::

## Summary

- Every Copilot model operates within a fixed token context window shared across instructions, conversation history, and tool results.
- LLMs have training cutoffs, produce stronger results in widely represented languages, and behave non-deterministically.
- Without explicit context (open files, Spaces, indexing, MCP, or custom instructions), Copilot cannot see external repositories or brand-new SDKs.
- Developers compensate for LLM limits through concise context management, examples, scoped subagents, and deterministic automated tests.
