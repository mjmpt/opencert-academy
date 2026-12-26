---
id: ghc-l-3.1b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-3.1]
lang: en
title: "Input processing, prompt building, proxy filtering, and post-processing"
summary: Follow GitHub Copilot's inbound and outbound processing pipeline, from context gathering and FIM prompt building through Azure proxy, toxicity, security, and public-code filters.
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
    title: "GitHub Copilot user prompt process flow (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["fill-in-the-middle", "proxy filter", "post-processing"]
  - url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
    title: "Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)"
    checked: 2026-12-18
    expect: ["150 characters", "suggestions matching public code", "near match"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An application security architect is reviewing how GitHub Copilot transforms a few lines of TypeScript in an open editor into a completion. She wants to know what happens before the prompt reaches the LLM (how prefix and suffix code are assembled, what stops prompt-extraction attacks, and whether PII or offensive text is scrubbed) and what happens after the LLM responds (how insecure code or public-repo duplicates are caught before reaching the developer's screen). You need to trace both the inbound and outbound pipelines accurately.
:::

## What you need to know

### Inbound flow: context gathering and prompt building

Before any request hits an AI model, the Copilot client and backend build a structured prompt across three inbound stages:

1. **Context collection and secure HTTPS transmission**: Whether triggered by typing in an editor or submitting a chat question, the client sends the request over encrypted HTTPS. Simultaneously, Copilot gathers local context signals:
   - Code **before and after** the cursor position.
   - The **filename and file type/extension** of the active file.
   - Snippets from **adjacent open tabs** in the IDE (excluding any files blocked by content exclusions).
   - **Project structure, file paths, and detected languages/frameworks**.
2. **Fill-in-the-Middle (FIM) pre-processing**: Instead of predicting strictly from text *above* the cursor, Copilot uses **Fill-in-the-Middle (FIM)** to incorporate both the preceding prefix and the following suffix code around the cursor. This prevents completions from duplicating closing braces, return statements, or cleanup logic that already exists below the cursor.
3. **Prompt construction**: System instructions, repository custom instructions (when active), conversation history or chat mentions, and gathered file context are assembled within the target model's token budget.

### Inbound proxy filtering and toxicity/privacy screening

Once assembled, the prompt passes through a **proxy server** before reaching the LLM:

- **Proxy filter (anti-abuse and prompt security)**: The proxy inspects traffic to block prompt-hacking attempts designed to manipulate the system into revealing internal instructions or model generation internals.
- **Toxicity filtering**: Content-filtering algorithms scan inbound text to block hate speech, offensive language, or harmful material before intent extraction and generation proceed.
- **Personal data filtering**: Inbound filters actively screen out personal data (such as names, physical addresses, or identification numbers) to protect user privacy before LLM inference.

### Code generation and outbound post-processing

After passing inbound filters, the prompt reaches the selected LLM (or routed model), which generates candidate completions or chat tokens. Before any byte renders in the IDE, the response passes through **outbound post-processing**:

1. **Outbound toxicity filter**: Removes any harmful or offensive generated output.
2. **Code quality and security checks**: The proxy applies post-processing checks to catch common security flaws and bugs, such as cross-site scripting (XSS) or SQL injection patterns.
3. **Matching public code filter (optional policy)**: When enabled (`Block`), Copilot compares code suggestions and roughly **150 characters** of surrounding code against public repositories on GitHub. Matches or near matches are **truncated or discarded** before reaching the user. When set to `Allow` (or in tools where `Block` is unsupported), matching public code is annotated with repository and license references instead.
4. **Delivery and feedback loop**: Only suggestions surviving every check are formatted and delivered to the client. Subsequent user actions (accept, edit, dismiss) feed operational telemetry and improve suggestion relevance.

| Pipeline stage | Direction | Where it runs | Primary responsibility |
| --- | --- | --- | --- |
| Context gathering & FIM | Inbound | Client IDE / prompt builder | Collect prefix, suffix, filename, open tabs; apply Fill-in-the-Middle |
| Proxy filter | Inbound | GitHub’s Azure tenant or another model provider | Block prompt-extraction/hacking attempts and validate traffic |
| Toxicity & personal data filter | Inbound | Copilot safety pipeline | Screen hate speech, abusive input, and personal data (names, addresses, IDs) |
| LLM inference | Core | Hosted Copilot model endpoints | Generate candidate tokens conditioned on prompt and context |
| Post-processing quality & public-code check | Outbound | Copilot proxy / safety layer | Screen XSS/SQLi, toxicity, and ~150-char public code matches; discard or truncate failures |

## How it works in practice

Consider a developer editing `src/orders/lookup.ts` inside VS Code with `src/orders/types.ts` open in an adjacent tab. Look at what is in the editor at the cursor position (`|`):

```typescript
import { OrderRecord } from "./types";

export async function findOrderByCustomer(db: Database, customerId: string): Promise<OrderRecord | null> {
  // Query orders table safely for this customerId
  |
  if (!row) {
    return null;
  }
  return mapRowToOrder(row);
}
```

Trace how the inbound and outbound pipeline handles this completion request:

1. **Context gathering & FIM**: Copilot collects the prefix (`findOrderByCustomer` signature and comment), the suffix (`if (!row) { return null; } return mapRowToOrder(row);`), the filename (`lookup.ts`), and `OrderRecord` definitions from the adjacent tab `types.ts`. Because of FIM, Copilot sees `row` is expected right before `if (!row)`.
2. **Proxy & toxicity/PII filtering**: The assembled prompt travels over HTTPS to GitHub's Azure proxy, which verifies it contains no prompt-injection exploits, hate speech, or raw personal data.
3. **LLM inference**: The model generates `const row = await db.queryOne("SELECT * FROM orders WHERE customer_id = $1", [customerId]);`.
4. **Outbound post-processing**:
   - Toxicity and security filters check the suggestion (parameterized `$1` passes; a naive `"SELECT ... " + customerId` SQL concatenation would be flagged).
   - If the organization enforces **Suggestions matching public code = Block**, the ~150-character duplication detector verifies the snippet does not match a public GitHub file; if it matched, the suggestion is discarded.
5. **Delivery**: Only the clean parameterized statement appears as ghost text right above `if (!row)`.

:::predict A TypeScript completion includes the prefix and suffix around the cursor; the generated SQL uses a parameter placeholder, and the organization has public-code matching set to Block. What evidence describes the checks before code appears in the editor?

**Answer:** The inbound pipeline gathers context and applies proxy and safety filtering before inference. Outbound processing checks the candidate for harmful content, common security patterns, and the configured public-code match; only a surviving suggestion is delivered.
:::

:::warning Common pitfalls
- **Assuming Copilot only reads lines above the cursor**: Because Copilot uses Fill-in-the-Middle (FIM), code *below* the cursor strongly shapes completions; stale or contradictory code below the cursor degrades suggestions.
- **Relying on outbound filters as a complete SAST replacement**: Outbound security checks catch common patterns like SQLi or XSS, yet they cannot replace CodeQL, Dependabot, or full integration testing.
- **Expecting inbound PII filters to catch every internal secret or API key**: Content filters target common personal data formats, not every proprietary token or config string; use content exclusions and secret scanning.
- **Leaving unrelated files open in adjacent editor tabs**: Because neighboring tabs feed context gathering, unrelated scripts pollute the prompt unless closed or excluded.
- **Misunderstanding what happens when a suggestion fails outbound filtering**: Failed segments are truncated or discarded silently rather than shown with a warning banner.
:::

:::exam-lens Exam focus
- Sequence the **inbound** pipeline: HTTPS transmission and context gathering (before/after cursor, filename, open tabs, project structure) with **Fill-in-the-Middle (FIM)** -> **proxy filter** -> **toxicity and personal data filtering** -> **LLM code generation**.
- Sequence the **outbound** pipeline: **post-processing** (toxicity removal, code quality/security checks for XSS/SQLi, optional ~150-character **matching public code** filter that discards or truncates matches) -> **delivery and feedback loop**.
- Explain what **Fill-in-the-Middle (FIM)** solves (incorporating both prefix and suffix code around the cursor).
- Recognize why prompt-hacking attempts are blocked at the Azure proxy layer before hitting the model.
:::

## Summary

- Copilot's inbound pipeline gathers local context, applies Fill-in-the-Middle (FIM) pre-processing, and sends prompts over HTTPS to a proxy.
- Inbound proxy and safety filters block prompt manipulation, hate speech, and personal data before LLM inference.
- Outbound post-processing screens generated code for toxicity, common vulnerabilities like XSS and SQL injection, and optional ~150-character matches against public GitHub code.
- Suggestions failing outbound checks are truncated or discarded before reaching the developer's editor.
