---
id: ghc-l-4.2
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-4.2]
lang: en
title: "Prompt engineering principles for accuracy and performance"
summary: Apply core prompt engineering principles including specificity, decomposition, positive constraints, role framing, and model selection to optimize Copilot performance.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
    title: "Prompt engineering for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["break complex tasks", "specific requirements", "positive"]
  - url: https://docs.github.com/en/copilot/concepts/models/overview
    title: "Models in GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["model choice", "low latency", "complex reasoning"]
  - url: https://docs.github.com/en/copilot/get-started/best-practices
    title: "Best practices for using GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["specific persona", "prompt engineering", "break down complex tasks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering team finds that Copilot Chat often gives slow, sprawling explanations or ignores subtle performance and error-handling requirements on database migration tasks. One developer writes prompts full of negative rules ("don't use slow loops, don't write messy code, don't omit errors") while another uses a heavy reasoning model for every minor syntax check, exhausting monthly AI credits early in the sprint. You need to apply core prompt engineering principles that improve both output accuracy and execution efficiency.
:::

## What you need to know

### Core prompt engineering principles

Prompt engineering is the systematic design of inputs so GitHub Copilot produces accurate, concise, and verifiable responses with minimal back-and-forth retries (and fewer wasted tokens or AI credits):

1. **Clarity and specificity**: Replace subjective adjectives ("fast", "clean", "secure") with concrete engineering criteria ("use O(1) dictionary lookup", "validate inputs with Zod", "return HTTP 422 on validation failure").
2. **Task decomposition (divide and conquer)**: Large multi-concern prompts overload attention and increase error rates. Break a feature into sequential stages: design data structures, generate core logic, add edge-case error handling, then write tests.
3. **Positive framing over negative-only prohibitions**: Telling an LLM only what *not* to do ("do not use recursion", "do not use deprecated libraries") still leaves dozens of unwanted choices. State positively what it *should* use ("implement iteratively using a stack and Python standard library `collections.deque`").
4. **Role and persona framing**: Assigning a focused engineering persona ("Act as a senior PostgreSQL DBA reviewing this migration for lock contention and zero-downtime safety") biases Copilot toward domain-appropriate edge cases, terminology, and review rigor.
5. **Explicit output format and verification hooks**: Specify whether you want a unified diff, a numbered checklist, a single TypeScript function without prose, or unit tests ready to paste, reducing response bloat and token waste.

### Selecting the right model and effort for performance

In GitHub Copilot, model choice directly impacts **speed, cost (AI credits), and answer quality**:

- **Low-latency / lightweight models**: Best for inline completions, quick syntax questions, boilerplate generation, and straightforward single-file edits where sub-second turnaround matters.
- **Complex reasoning models**: Best for multi-file architectural planning, subtle concurrency debugging, security audits, or complex refactors where deeper chain-of-thought reasoning prevents costly mistakes.
- **Auto model selection / Copilot Fusion**: Lets Copilot select or route between models automatically based on task characteristics and administrator-allowed models, avoiding manual guesswork while respecting plan and policy limits.

Pairing concise, well-scoped prompts with an appropriate model lowers token consumption per turn, speeds up responses, and stretches monthly AI credit allowances across the team.

| Principle | Weak prompt habit | Engineered prompt practice | Performance / quality benefit |
| --- | --- | --- | --- |
| Specificity | "Optimize this database query" | "Eliminate the N+1 query by joining `orders` and `items` with an index on `order_id`" | Direct, accurate SQL without guesswork |
| Decomposition | "Build full auth, RBAC, and audit UI" | Step 1: session middleware -> Step 2: RBAC guard -> Step 3: unit tests | Fewer hallucinations; testable increments |
| Positive framing | "Don't use unsafe DOM APIs or old JS" | "Use `textContent` and ES2022 modules with strict TypeScript types" | Unambiguous target implementation |
| Role framing | "Check this migration" | "Act as a PostgreSQL DBA checking for table-lock risks during zero-downtime deploy" | Surfaces lock/backfill hazards immediately |
| Output constraints | Unconstrained open-ended question | "Return only a unified diff and 3 bulleted verification commands" | Shorter response, lower token and credit usage |

## How it works in practice

Apply these five principles together to engineer a high-performance prompt for reviewing and optimizing a database backfill script.

Instead of a vague negative prompt ("Don't lock production tables or make this slow"), write a structured prompt with persona, positive constraints, decomposed scope, and compact output formatting:

```text
Act as a senior PostgreSQL engineer focused on zero-downtime production migrations.

Task: Refactor #file:migrations/2026_backfill_invoices.sql to backfill `tenant_uuid` on the 40M-row `invoices` table safely.

Requirements:
1. Update rows in batches of 5,000 ordered by primary key `id`, committing between batches.
2. Add a `CONCURRENTLY` index creation statement for `idx_invoices_tenant_uuid` outside any transaction block.
3. Include a brief 100ms sleep between batches to limit replication lag.

Output format:
- Provide the updated SQL script in one code block.
- Follow with a 3-bullet verification checklist (lock impact, idempotency, rollback plan).
```

Check why this performs well across all metrics:

- **Single-pass accuracy**: Positive specifications (`batches of 5,000`, `CONCURRENTLY`, `100ms` pause) eliminate 3 or 4 follow-up clarification turns.
- **Right-sized response**: Asking for one SQL block plus 3 bullets keeps the model output compact, saving both reading time and token budget.
- **Iterative follow-up**: Once the SQL script looks right, step 2 in the decomposed workflow asks Copilot to write a small idempotency verification query or dry-run wrapper rather than cramming both into one prompt.

Finally, store recurring engineered prompts in `.github/prompts/*.prompt.md` so the entire team reuses refined templates instead of reinventing prompt wording on every ticket. Combining a clear role, positive target constraints, decomposed steps, and an explicit output format routinely cuts follow-up turns in half, improves accuracy on complex migrations, and preserves monthly AI credits for harder debugging work. When evaluating whether a prompt performed well, check whether Copilot satisfied every constraint on the first pass without inventing unrequested abstractions or violating repository conventions.

### Verify prompt quality by checking the requested constraints

After Copilot returns a migration change, inspect whether the output follows the specific instructions rather than judging it by confident prose. For the backfill, check the batch size, stable ordering, transaction boundaries, index statement placement, and pause between batches. Then review the requested verification items independently: an answer that mentions rollback in a checklist has not necessarily implemented an idempotent backfill. Ask for a focused follow-up when a required item is missing instead of accepting an attractive but incomplete summary.

The selected model and effort are part of the task setup, not evidence that the result is correct. A faster model may suit a narrow syntax check; a more involved migration review may justify a more capable reasoning option if the administrator permits it. In either case, keep output constraints proportional to the work and use repository conventions as context. Measure success by whether the generated artifact satisfies the stated requirements and passes the team’s review and verification process, not by a broad claim that prompt wording guarantees first-pass accuracy.

:::predict A migration prompt says “make it fast and safe,” but the task is a 40-million-row backfill and the answer lacks batching or rollback detail. What prompt changes make the requested output testable without adding unnecessary work?

**Answer:** State concrete batch size, ordering, transaction or commit behavior, and required output format; divide implementation and verification into steps. Ask for the specific checks the team needs, such as lock impact, idempotency, and rollback, rather than relying on vague adjectives.
:::

:::warning Common pitfalls
- **Using only negative instructions ("don't use X")**: Telling an LLM what to avoid without telling it what to use invites alternative anti-patterns and wastes tokens.
- **Burning high-cost reasoning models on trivial formatting or syntax questions**: Reserve heavy reasoning models for planning, multi-file debugging, and architecture; use auto selection or faster models for routine coding.
- **Asking for five deliverables in one huge prompt**: Compounding schema design, API code, frontend markup, and tests in one turn degrades attention on every individual piece.
- **Leaving output format unconstrained**: Without format guidance, chat responses often include redundant boilerplate tutorials that inflate token usage and scroll past key code.
- **Ignoring team prompt reuse**: Solving a hard prompting problem once in private chat without saving it to `.github/prompts/` forces teammates to repeat trial-and-error credits.
:::

:::exam-lens Exam focus
- Apply the core **prompt engineering principles**: clarity/specificity, decomposition into smaller tasks, positive instruction framing, role/persona framing, and explicit output constraints.
- Understand how **model selection** (low-latency vs complex reasoning vs Auto/Copilot Fusion) balances response speed, accuracy, and AI credit consumption.
- Recognize why engineering concise, high-signal prompts reduces round-trips and improves first-pass accuracy.
:::

## Summary

- Effective prompt engineering replaces vague wishes and negative-only rules with specific, positively framed requirements and clear output formats.
- Decomposing complex engineering tasks into sequential steps prevents context overload and produces more reliable code.
- Role framing steers Copilot toward domain-specific priorities such as database lock safety or security hardening.
- Matching task complexity to the right model (low-latency, reasoning, or Auto) optimizes both latency and AI credit efficiency.
