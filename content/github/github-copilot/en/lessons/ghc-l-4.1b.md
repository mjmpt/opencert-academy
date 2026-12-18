---
id: ghc-l-4.1b
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-4.1]
lang: en
title: "Zero-shot and few-shot prompting techniques"
summary: Choose between zero-shot, one-shot, and few-shot prompting in GitHub Copilot to enforce custom formats, domain rules, and consistent test patterns.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
    title: "Prompt engineering for GitHub Copilot (GitHub Docs)"
    checked: 2026-12-18
    expect: ["give examples", "example input data", "unit tests"]
  - url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/
    title: "Introduction to prompt engineering with GitHub Copilot (Microsoft Learn)"
    checked: 2026-12-18
    expect: ["craft effective prompts", "prompt engineering", "copilot's responses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An integration engineer needs Copilot to parse legacy telecom billing strings into a strict internal JSON schema, and later asks Copilot to generate a standard SQL health-check helper. For the standard health check, a plain one-line prompt produces clean code immediately. For the custom billing parser, plain instructions repeatedly misclassify optional discount codes and date formats. You need to explain when **zero-shot prompting** is enough and how **one-shot** and **few-shot prompting** resolve format and edge-case ambiguity.

## What you need to know

### Zero-shot prompting

In **zero-shot prompting**, you describe the task directly without providing any input/output examples. The model relies solely on its pre-trained knowledge plus surrounding file context.

- **When zero-shot works well**: Standard programming idioms, common algorithms, well-known library calls (for example sorting objects, writing a standard HTTP health check, or explaining an error stack trace), or refactoring tasks where the existing code itself already demonstrates the project style.
- **Advantages**: Fast to write, consumes minimal tokens in the context window, and avoids biasing the model toward an unintended narrow edge case.
- **Limitations**: Fails when your organization uses proprietary formatting rules, non-obvious edge-case conventions, custom DSLs, or specific assertion styles that differ from generic public defaults.

### One-shot and few-shot prompting

In **one-shot** (single example) and **few-shot prompting** (typically two to five diverse examples), you embed representative input/output pairs, sample data transformations, or existing code implementations directly inside the prompt or active file before asking Copilot to generate the next item.

- **Why examples outperform prose**: Demonstrating exact edge cases (such as `05/02/24` vs `12-1-23` date parsing, or specific JSON field casing) removes ambiguity that takes paragraphs of prose to describe and cuts down prompt retries.
- **Choosing representative shots**: Include normal cases *and* tricky edge cases (empty values, optional suffixes, boundary formats) so the model does not overfit to a single happy-path structure.
- **Tests as few-shot specifications**: GitHub explicitly recommends using **unit tests as examples**. Writing or generating unit test cases first gives Copilot executable few-shot expectations before it writes the implementation.
- **Token budget trade-off**: Adding dozens of redundant examples wastes context-window tokens and can crowd out file context. Keep few-shot sets concise (often 2 to 5 distinct examples) and move permanent conventions into `.github/copilot-instructions.md` or `.prompt.md` templates.

### Applying zero-shot vs few-shot in inline editing and Chat

In **inline completions**, few-shot prompting often happens naturally in code: writing two `switch` cases, two unit tests, or two comment-example pairs above the cursor causes Copilot to match the exact pattern for the third and fourth items. In **Copilot Chat**, you supply examples explicitly inside the prompt or reference an existing exemplar file with `#file:tests/example.test.ts` so the newly generated module mirrors the team's conventions.

| Technique | Examples included | Token cost | Best suited for | Risk if misused |
| --- | --- | --- | --- | --- |
| Zero-shot | `0` | Lowest | Well-known tasks, boilerplate, code explanation, standard APIs | Ambiguous output format or wrong edge-case handling |
| One-shot | `1` | Low | Matching a clear existing template or single target schema | Model may overfit to that single sample's edge case |
| Few-shot | `2` to `5+` | Moderate | Custom parsers, strict JSON/log mapping, domain rules, unit tests | Bloated prompt or conflicting patterns if examples contradict |

## How it works in practice

Compare zero-shot and few-shot prompts on the scenario's two tasks.

First, for the standard **zero-shot** health-check endpoint in Go, no examples are needed because the task matches universal HTTP handler idioms:

```text
Write an HTTP handler named `HealthHandler` in Go that returns HTTP 200 with JSON `{"status":"ok"}` and `Content-Type: application/json`, and returns HTTP 503 if `db.PingContext(r.Context())` returns an error.
```

Second, for the **custom billing parser**, a zero-shot prompt leaves delimiter rules, optional discount codes, and currency scaling ambiguous. Switch to **few-shot prompting** by supplying concrete input/output pairs right in the prompt (or as inline comment examples above the function):

```text
Write a TypeScript function `parseBillingCode(raw: string): BillingLine` that parses legacy billing strings into strict objects.

Examples:
Input: "INV-2026-0041|USD|1995|DISC10"
Output: { invoiceId: "INV-2026-0041", currency: "USD", amountCents: 1995, discountCode: "DISC10" }

Input: "INV-2026-0042|EUR|500|"
Output: { invoiceId: "INV-2026-0042", currency: "EUR", amountCents: 500, discountCode: null }

Input: "CM-2026-0009|USD|-250|REFUND"
Output: { invoiceId: "CM-2026-0009", currency: "USD", amountCents: -250, discountCode: "REFUND" }

Throw an `InvalidBillingCodeError` if pipe count is not 3 or `amountCents` is not an integer.
```

Those three examples immediately clarify pipe-delimited structure, integer cents preservation, empty trailing fields mapping to `null`, and negative credit memos (`CM-`) without writing a 200-word specification.

Similarly, inside a unit test file, writing two concrete test methods acts as few-shot context for inline completions when adding a third edge case, or referencing `#file:src/routes/users.test.ts` in Chat provides a live one-shot template for testing a new route. You can also apply few-shot prompting inside inline code comments right above a function signature when working in an IDE without opening the Chat panel. By placing two brief input/output comment lines above `parseBillingCode`, Copilot immediately mirrors the field names, delimiter handling, and error convention in ghost text as you type the function body.

When you later standardize a few-shot prompt that the whole team repeats across sprints, save it inside `.github/prompts/` as a `.prompt.md` template rather than retyping the examples in every new chat session. That preserves consistency across engineers while keeping individual chat prompts short and fast.

## Common pitfalls

- **Using few-shot prompts with inconsistent examples**: If Example 1 returns `undefined` for missing fields and Example 2 returns `null`, Copilot produces unpredictable output.
- **Stuffing 20 nearly identical examples into a prompt**: Redundant examples burn tokens and dilute attention without teaching new edge cases; prefer 3 to 4 distinct boundary cases.
- **Sticking to zero-shot after two failed retries**: If Copilot misunderstands a custom date or CSV format twice, stop rephrasing adjectives and add concrete input/output examples.
- **Forgetting to include negative or error examples**: Showing only valid inputs causes Copilot to omit validation or invent silent fallbacks on malformed data.
- **Hardcoding real customer records as few-shot examples**: Always synthesize anonymized sample inputs when demonstrating formats in prompts.

## Exam focus

- Define and differentiate **zero-shot** (no examples, relies on pre-trained patterns + code context), **one-shot** (single reference example), and **few-shot** (multiple input/output examples) prompting.
- Choose the appropriate technique for a scenario: zero-shot for standard idioms vs few-shot for strict schemas, multi-format parsing, or custom team conventions.
- Recognize that providing **unit tests** or attaching an exemplar `#file` serves as effective few-shot/one-shot context.
- Understand the balance between example coverage (covering valid and error boundaries) and token context budget.

## Summary

- Zero-shot prompting instructs Copilot directly without examples and works best for well-known coding patterns and straightforward explanations.
- One-shot and few-shot prompting supply representative examples (inputs, outputs, code templates, or unit tests) to lock in custom formats and edge cases.
- Diverse, consistent examples covering both normal and failure cases give higher accuracy than long prose descriptions.
- Keep example sets concise so they fit comfortably alongside repository context in the model's token window.
