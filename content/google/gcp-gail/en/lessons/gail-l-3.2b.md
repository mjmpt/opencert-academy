---
id: gail-l-3.2b
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-3.2]
lang: en
title: "Advanced prompting: step-by-step reasoning, multimodal inputs, and prompt iteration"
summary: "Improving complex accuracy with step-by-step reasoning, designing and troubleshooting multimodal prompts, pairing reasoning with function calling, and iterating systematically."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/explain-reasoning
    title: "Instruct the model to explain its reasoning"
    checked: 2026-12-13
    expect: ["Think step by step", "thinking process"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/design-multimodal-prompts
    title: "Design multimodal prompts"
    checked: 2026-12-13
    expect: ["multimodal inputs", "Troubleshoot a multimodal prompt"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tools/function-calling
    title: "Introduction to function calling"
    checked: 2026-12-13
    expect: ["Multimodal function calling", "thought signatures"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-design-strategies
    title: "Overview of prompting strategies"
    checked: 2026-12-13
    expect: ["Prompt iteration strategies", "Incorrect Chain of Thought"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
    title: "Content generation parameters"
    checked: 2026-12-13
    expect: ["custom values for token sampling parameters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail logistics company piloted a multimodal Gemini workflow to inspect warehouse shelf photos and flag low-stock SKUs for reorder. In early tests, the model gave wrong stock counts, misread pallet labels, and occasionally invented reorder quantities when asked to check shelf images and trigger inventory tools in one step. The operations director asks how to fix the prompt without retraining a model, how to diagnose whether failures come from misreading images or faulty math, and how to connect visual reasoning safely to external inventory APIs.
:::

## What you need to know

### Chain-of-thought and step-by-step reasoning

For challenging logic, word problems, or ambiguous text, asking a model for a direct final answer often produces shallow or wrong predictions. **Chain-of-thought (CoT) prompting** instructs the model to explain its reasoning step by step before stating the final answer. Walking through intermediate steps improves accuracy and nuance, and lets reviewers inspect how the model reached its conclusion.

Google Cloud documentation highlights two practical rules for reasoning prompts:

- **Separate reasoning from the final answer.** Ask the model to output structured JSON or XML-delimited sections (for example, a `think` array for intermediate steps and an `answer` field for the final conclusion) so downstream applications can parse the verdict cleanly.
- **Keep reasoning before the final conclusion.** Avoid **Incorrect Chain of Thought (CoT) order**, where few-shot examples show the final structured answer before the step-by-step reasoning. The model needs to generate its reasoning tokens first so those steps inform the final answer.

Note also that when using models with built-in **Thinking** capabilities, explicit step-by-step instructions can sometimes be unnecessary or less effective than letting native Thinking generate reasoning steps. Teams should test both approaches against evaluation metrics.

### Designing and troubleshooting multimodal prompts

Gemini models accept **multimodal inputs** including text, images, audio, video, and PDFs. Because visual and audio inputs carry rich detail, underspecified prompts lead to generic summaries or missed facts. Effective multimodal prompt design applies five core practices:

- **Use specific instructions.** Instead of "describe this image," tell the model exactly which fields to extract (such as parsing times and cities from an airport board).
- **Add multimodal few-shot examples.** Show sample image-to-output pairs so the model learns exact formatting rules, such as returning only a city name rather than city plus country.
- **Split complex visual and reasoning tasks.** For visual math or counting problems, break the prompt into sequential substeps (parse the formula or count items first, then calculate) or explicitly ask the model to think step by step.
- **Specify the output format.** Request Markdown tables or JSON objects for structured extraction.
- **Focus on the relevant part of an image.** Tell the model which printed table, box label, or region matters most, and ask it to describe the image before answering.

When a multimodal prompt fails, teams must determine whether the model misunderstood the media or failed the downstream reasoning. Diagnostic prompting isolates the root cause: first ask the model "Describe what is in this image" to check perception, then add "Please explain why" to expose reasoning errors. For models that support custom sampling parameters, Google Cloud suggests starting multimodal prompts at temperature 0.4, lowering temperature if hallucinations occur, and tuning `top-P` (default 1.0) to control token randomness. Check model support before using these settings. When referencing Cloud Storage (`gs://`) media inputs, ensure the Agent Platform Service Agent (and the caller for the Interactions API) has the `roles/storage.objectViewer` role.

### Reasoning with external tools through function calling

Advanced enterprise prompts often pair multi-step reasoning with external tool execution. Through **function calling**, Gemini models can inspect text, images, videos, audio, or PDFs (**multimodal function calling**) and decide when an external tool is needed to fetch live data or trigger an action. For Gemini 3 and later models, applications can even include images and PDFs inside `functionResponse` payloads sent back to the model.

To keep multi-step tool reasoning accurate across turns, Google Cloud recommends:

- **Preserve thought signatures.** When a model returns a function call alongside reasoning, retain and pass back **thought signatures** (or use stateful `previous_interaction_id` in the Interactions API) so the model preserves its reasoning state across tool turns.
- **Use supported sampling settings and a focused tool set.** On models that support custom sampling, use a low temperature when reliable tool arguments matter. Check the target model before setting sampling parameters. Keep only relevant tools active; Google suggests a maximum of 10 to 20 and describes this as guidance, not a hard platform limit. Write clear function descriptions and schemas.
- **Validate impactful actions.** Always confirm with a human user before executing functions that update a database or place orders.

### Systematic prompt iteration and the prompt health checklist

Effective prompt engineering relies on structured iteration rather than guesswork. Google Cloud's **prompt iteration strategies** organize troubleshooting around a clear **prompt health checklist**:

| Issue area | What to inspect during iteration | Recommended fix |
|---|---|---|
| Writing clarity | Typos, awkward grammar, undefined acronyms, vague words like "brief" | Fix spelling, define jargon, set measurable limits (e.g., 3 sentences or less) |
| Instructions and examples | Overt manipulation, conflicting rules, redundant or irrelevant text | Remove emotional pressure; audit for contradictions; pair examples with rules |
| Reasoning order | Examples that put final answers before thinking steps | Place step-by-step reasoning before the final structured answer |
| Prompt and system design | Overloaded single-pass tasks, non-standard formats, missing edge-case rules | Break into subtasks; output JSON/Markdown/YAML; handle missing inputs explicitly |
| Security and multimodal access | Unsanitized user text inside prompts; HTTP 403 on `gs://` inputs | Wrap untrusted input with safeguards; grant `roles/storage.objectViewer` |

Testing one change at a time against fixed evaluation cases ensures teams know whether wording, visual focus, reasoning structure, or parameter adjustments actually improved results.

## How it works in practice

The logistics team applies diagnostic prompting and step-by-step iteration to fix its warehouse shelf inspection prompt:

```text
Version 1 (Failing Prompt):
"Check this shelf photo and reorder anything low."
-> Failure: Model miscounted cartons and guessed SKU thresholds.

Diagnostic Check (Isolate Perception vs. Reasoning):
"Describe what is in this image, focusing on the printed SKU labels and carton count."
-> Result: Model read SKU-402 correctly but counted stacked boxes twice.

Version 2 (Multimodal Step-by-Step + Tool Use):
System instruction: "You are a warehouse inventory auditor."
Generation configuration for a model that supports custom temperature: `temperature: 0`.
Prompt:
"1. Identify every visible SKU label on the front row of the shelf photo.
 2. Count visible cartons per SKU step by step before stating totals.
 3. Return counts in JSON with 'think' and 'counts' fields.
 4. Call lookup_reorder_threshold(sku) for each SKU before suggesting any order."
-> Application executes lookup_reorder_threshold, returns functionResponse + thought signature.
-> Human supervisor confirms any proposed purchase order before database write.
```

Separating visual inspection, step-by-step counting, external threshold lookup, and human approval eliminates guessed reorder quantities.

:::predict A parcel image shows a torn carton. The accompanying note says the seal is intact, but the seal is out of frame. Which claim can the assistant make from the image?
Describe the visible tear and mark seal status as unverified. Attribute the separate statement to the note. Request a second view if the decision depends on seal condition.
:::

:::warning Common pitfalls
- **Putting the final answer before reasoning in CoT examples.** Reversed examples teach the model to commit to an answer before thinking through the steps.
- **Skipping visual diagnostics when multimodal prompts fail.** Tweaking wording blindly wastes time when the real bug is misreading a cropped label or lacking Cloud Storage read permissions.
- **Leaving temperature high during structured extraction or tool calls.** High randomness increases hallucinations and malformed tool arguments; test a lower temperature if the model supports custom sampling.
- **Dropping thought signatures between multi-turn function calls.** Omitting thought signatures breaks continuity in models that rely on preserved reasoning across tool steps.
- **Using emotional pressure or conflicting rules during iteration.** Flattery or threats harm modern model quality, and contradictory instructions confuse tool selection and formatting.
:::

:::exam-lens Exam focus
- Know how explaining reasoning step by step (chain-of-thought) improves accuracy on complex tasks, why reasoning must precede the final answer, and how to separate thinking steps in JSON or XML.
- Understand multimodal prompt design best practices: specific instructions, visual few-shot examples, splitting visual and calculation steps, image focus, and diagnostic prompting ("Describe what is in this image" plus "Please explain why").
- Recognize multimodal function calling, the role of thought signatures across tool turns, model-specific sampling controls for tool calls, and human validation before database writes.
- Apply Google Cloud's prompt iteration strategies: fix typos and ambiguity, remove overt manipulation, resolve conflicting rules, and split overloaded prompts.
- Remember Cloud Storage `gs://` access requirements (`roles/storage.objectViewer`) and sampling parameter adjustments (temperature and `top-P`) for multimodal troubleshooting.
:::

## Summary

- Instructing a model to think step by step before giving a structured final answer improves accuracy and exposes errors on complex logic tasks.
- Multimodal prompts succeed when instructions are specific, visual tasks are split into smaller steps, output formats are explicit, and diagnostics separate perception errors from reasoning errors.
- Multimodal function calling lets models combine media understanding with external tool execution while preserving thought signatures and requiring confirmation for high-impact writes.
- Systematic prompt iteration uses a structured health checklist to fix writing flaws, reversed reasoning order, overloaded tasks, and parameter settings.
