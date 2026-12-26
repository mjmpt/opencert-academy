---
id: gail-l-3.2
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-3.2]
lang: en
title: "Prompt engineering foundations: zero-shot, few-shot, roles, chaining, and templates"
summary: "Core prompt engineering concepts on Gemini Enterprise Agent Platform, including zero-shot, one-shot, and few-shot prompting, role prompting via system instructions, task decomposition, and prompt templates."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/introduction-prompt-design
    title: "Introduction to prompting"
    checked: 2026-12-06
    expect: ["Prompt design", "prompt engineering"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-design-strategies
    title: "Overview of prompting strategies"
    checked: 2026-12-06
    expect: ["content and structure", "Prompt health checklist"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/few-shot-examples
    title: "Include few-shot examples"
    checked: 2026-12-06
    expect: ["zero-shot prompts", "few-shot prompts"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/system-instructions
    title: "Use system instructions"
    checked: 2026-12-06
    expect: ["System instructions", "persona or role"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/break-down-prompts
    title: "Break down complex tasks into simpler prompts"
    checked: 2026-12-06
    expect: ["Chain prompts", "Aggregate responses"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-templates
    title: "Use prompt templates"
    checked: 2026-12-06
    expect: ["replaceable variables", "prompt formats"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A telecom company's customer operations team built a single mega-prompt to read weekly survey transcripts, extract complaints, categorize them by billing or network outage, translate Spanish entries, and draft executive action plans. Results were erratic: JSON keys changed names between runs, summaries wandered off-tone, and adding extra instructions only made the model drop categories. During an operations review, the team lead needs to reorganize the workflow using structured prompt engineering techniques supported on Gemini Enterprise Agent Platform so non-technical analysts can test variations reliably.
:::

## What you need to know

### What prompt design and prompt engineering mean

A prompt is a natural language request sent to a language model to generate a response such as text, code, or structured data. **Prompt design** is the practice of crafting prompts that elicit the desired output, while **prompt engineering** is the iterative, test-driven process of updating prompts and evaluating responses until quality meets business goals.

According to Google Cloud guidance, two dimensions determine prompt effectiveness: **content and structure**. Content covers the four core prompt components: a required **task** (question or instruction), optional **system instructions**, optional **few-shot examples**, and optional **contextual information** (such as tables or documents). Structure covers how that content is ordered, labeled, and separated with delimiters (such as XML-style tags like `<INSTRUCTIONS>` or `<CONTEXT>`) so the model parses each piece cleanly. Even when every fact is present, poor ordering or missing delimiters often degrades accuracy.

### Zero-shot, one-shot, and few-shot prompting

Teams control how much guidance a model receives by choosing whether to include input-output examples inside the prompt:

- **Zero-shot prompts.** Ask the model to perform a task using clear instructions without any examples. Zero-shot works well for straightforward tasks where Gemini already understands the goal, such as basic classification or simple extraction.
- **One-shot prompts.** Include a single illustrative input-output example inside the prompt. Giving one concrete example anchors formatting conventions (such as lowercase JSON keys) without adding many tokens.
- **Few-shot prompts.** Include multiple prompt-response examples showing what a good response looks like. Few-shot examples are especially effective for enforcing consistent output formatting, phrasing, scoping, or nuanced tone.

When writing few-shot prompts, always pair examples with explicit instructions so the model does not infer unintended patterns. Use XML-like markup such as `<EXAMPLE>` to separate examples cleanly, keep formatting consistent across every example, and experiment with example count: too few examples fail to steer behavior, whereas too many examples can cause the model to overfit to the samples.

### Role prompting with system instructions

**System instructions** are directives processed by the model before any user input, passed in the dedicated `systemInstruction` parameter. Unlike text mixed inside a single user message, a system instruction applies across the entire request and persists across multiple conversation turns.

Businesses use system instructions for **role prompting** and policy control, including:

- **Defining a persona or role.** Instructing the model to act as a billing analyst, math tutor, or customer support specialist.
- **Setting output format, style, and tone.** Requiring Markdown tables, JSON output, concise wording, or a formal reading level.
- **Enforcing rules and language.** Specifying constraints (such as returning only code without commentary), injecting context like a knowledge cutoff, or ensuring the model replies in the same language as non-English queries.

Note an important security boundary: while system instructions help steer model behavior, they do not fully prevent jailbreaks or data leaks. Do not place secrets, credentials, or sensitive internal data inside system instructions, and pair them with safety filters and Model Armor when facing untrusted users.

### Breaking down tasks: chaining and parallel aggregation

Asking one prompt to extract facts, classify categories, translate text, and write recommendations in a single pass often overloads the model. Breaking complex workflows into focused subtasks improves controllability, debugging, and accuracy. Google Cloud documents two decomposition patterns:

- **Chain prompts (sequential).** Split a dependent workflow into ordered steps where the output of one prompt becomes the input to the next. For example, Prompt 1 extracts issues and sentiments from raw customer feedback, Prompt 2 classifies those extracted issues into JSON categories, and Prompt 3 generates tailored operational recommendations for each category.
- **Aggregate responses (parallel).** When subtasks do not depend on one another, run prompts in parallel and combine their results in a final aggregation prompt. For example, Prompt 1a summarizes store sales records while Prompt 1b summarizes streaming popularity, and Prompt 2 merges both outputs into a single purchasing recommendation.

### Reusable prompt templates and prompt hygiene

Once a prompt works well, teams often want to test how it behaves across dozens of product names, regions, or customer segments without rewriting prompts by hand. A **prompt template** is a reusable prompt containing replaceable variables wrapped in curly braces with no spaces inside the variable name (for example, `Do {animal_name} {animal_activity}?`). Templates let analysts test multiple data inputs systematically across consistent structures. Keep two documented limitations in mind: **system instructions are not supported as a replaceable variable in prompt templates**, and **prompt templates do not support multimodal prompts**.

| Technique | How it guides the model | Best business use case | Key watchout or limitation |
|---|---|---|---|
| Zero-shot | Task instructions only, no examples | Simple summaries, general Q&A, quick baseline tests | Output structure or keys may vary between runs |
| One-shot | Instructions plus one input-output example | Fixing a specific JSON schema or label format cheaply | A single example may not cover edge-case inputs |
| Few-shot | Instructions plus multiple XML-delimited examples | Nuanced tone, strict formatting, complex scoping | Too many examples can cause overfitting; adds tokens |
| Role prompting (system instructions) | Sets persona, tone, rules, and language via `systemInstruction` | Consistent brand voice across multi-turn chats | Does not stop jailbreaks; never store secrets inside |
| Prompt chaining | Splits a multi-step job into sequential or parallel prompts | Multi-stage pipelines (extract, classify, recommend) | Adds orchestration calls and end-to-end latency |
| Prompt templates | Replaces `{variable_name}` placeholders across test runs | Batch testing formats across varied business inputs | Cannot parameterize system instructions or multimodal files |

When prompts underperform, Google Cloud recommends checking a **prompt health checklist**: eliminate typos, grammar errors, and undefined jargon; replace vague qualifiers like "brief" with measurable constraints like "3 sentences or less"; remove conflicting, redundant, or irrelevant instructions; avoid overt manipulation or artificial pressure; and protect boundaries around untrusted user input to reduce prompt injection risk.

## How it works in practice

The telecom operations team replaces its single mega-prompt with a system instruction, a templated extraction prompt, and a three-step sequential chain:

```text
System Instruction (applies to every step):
"You are a telecom customer operations analyst. Respond accurately in JSON using lowercase keys."

Step 1: Prompt Template (Extract issues and sentiment)
"Extract main issues and sentiment from {feedback_batch}. Focus on service disruptions,
billing issues, and support interactions. Return a semicolon-separated list."

Step 2: Few-Shot Classification (input = Step 1 output)
"Classify each extracted issue into: service_reliability, pricing_concerns, support_quality.
<EXAMPLE>
INPUT: Dropped calls during evening commute; negative
OUTPUT: {"issue": "Dropped calls during evening commute", "category": "service_reliability"}
</EXAMPLE>
Input: {step_1_output}"

Step 3: Generate Recommendations (input = Step 2 JSON)
"For each category in {step_2_json}, write one specific operational action item."
```

Each step is small enough to inspect, debug, and test independently, while the template variables let analysts swap weekly regional feedback batches without editing core instructions.

:::predict A prompt extracts an account number, categorizes a complaint and drafts a reply. Replies address the wrong account even when the category is correct. Where should a checkpoint go?
Validate the extracted number against the authorized case before drafting. Stop on a mismatch. Test extraction separately from classification so a correct category cannot hide a bad identifier.
:::

```oca-lab
{
  "id": "gail-3.2-review",
  "type": "branch",
  "title": "Separate two prompt failures",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The transcript contains two account numbers. The case record matches neither. What should the workflow do?",
      "choices": [
        {
          "label": "Ask an authorized reviewer to resolve the mismatch.",
          "verdict": "best",
          "outcome": "Drafting waits for a verified case.",
          "explain": "The transcript alone cannot select a safe recipient.",
          "next": "second"
        },
        {
          "label": "Choose the last number mentioned.",
          "verdict": "avoid",
          "outcome": "The draft may refer to another account.",
          "explain": "Mention order is unrelated to authorization."
        }
      ]
    },
    "second": {
      "prompt": "The case is verified. The category still changes between runs for the same complaint. Which test isolates classification?",
      "choices": [
        {
          "label": "Rewrite the closing paragraph.",
          "verdict": "avoid",
          "outcome": "The upstream category remains unstable.",
          "explain": "The closing paragraph is generated after classification."
        },
        {
          "label": "Use fixed transcripts with reviewed labels and boundary examples.",
          "verdict": "best",
          "outcome": "The team can compare category errors directly.",
          "explain": "The test keeps the input and reference decisions stable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Cramming multiple distinct tasks into one prompt.** Combining extraction, classification, translation, and drafting in a single pass lowers accuracy; chain sequential steps or aggregate parallel steps instead.
- **Providing few-shot examples without clear instructions.** Without explicit rules, models can latch onto accidental patterns in examples rather than the intended logic.
- **Using spaces inside prompt template variables or trying to template multimodal inputs.** Variable names must omit spaces inside curly braces, and templates do not support system instructions or multimodal files.
- **Leaving output formats unspecified.** Asking for "structured data" without specifying JSON, Markdown, or XML causes inconsistent formatting that breaks downstream parsers.
- **Putting confidential data or emotional pressure in prompts.** System instructions do not block leaks on their own, and artificial threats or flattery worsen performance on modern foundation models.
:::

:::exam-lens Exam focus
- Define prompt design versus prompt engineering (iterative, test-driven refinement) and distinguish content from structure (ordering, labeling, delimiters).
- Differentiate zero-shot (no examples), one-shot (one example), and few-shot (multiple examples with XML-like markup and overfitting risk).
- Know what `systemInstruction` controls (persona or role, tone, format, rules, response language across turns) and why secrets do not belong there.
- Identify when to use sequential prompt chaining versus parallel response aggregation to break down complex workflows.
- Know prompt template syntax (`{variable_name}` without spaces) and its two documented limits (no system instruction variables, no multimodal support).
:::

## Summary

- Effective prompts combine complete content (task, context, optional system instructions and examples) with clear structure and delimiters.
- Zero-shot, one-shot, and few-shot prompting trade prompt length for tighter control over formatting, phrasing, and tone.
- Role prompting through `systemInstruction` sets persistent persona, format, and language rules across turns without replacing security controls.
- Breaking complex jobs into sequential prompt chains or parallel aggregated prompts makes outputs easier to debug and more accurate.
- Prompt templates reuse `{variable_name}` placeholders for systematic testing, while prompt health checks catch ambiguity, conflicting rules, and overloaded tasks.
