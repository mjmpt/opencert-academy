---
id: gail-l-3.3b
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-3.3]
lang: en
title: "Controlling model output with sampling parameters and safety filters"
summary: "How sampling parameters, stopping controls and configurable safety filters shape response length, randomness, format and content safety on Agent Platform."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
    title: "Content generation parameters"
    checked: 2026-12-13
    expect: ["Token sampling parameters", "Stopping parameters"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/adjust-parameter-values
    title: "Experiment with parameter values"
    checked: 2026-12-13
    expect: ["Maximum number of tokens", "recommended starting value"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/configure-safety-filters
    title: "Safety and content filters"
    checked: 2026-12-13
    expect: ["Configurable content filters", "Non-configurable safety filters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional health insurer builds two internal tools on the same Gemini deployment: a claims adjuster summarizer and an employee wellness chat assistant. During a monthly quality review, adjusters report that claim summaries phrase risk factors differently on every run and sometimes cut off mid-sentence. Meanwhile, the wellness team complains that its assistant sounds robotic and once gave a generic fallback reply, while legal asks how offensive or sensitive outputs are blocked before users see them. Nobody tuned the sampling parameters or safety filters for each workload.
:::

## What you need to know

### Token sampling parameters: Top-K, Top-P and temperature

Every generation request lets you tune how a model picks the next token from its vocabulary, though available parameters vary by model. On supported models, three sampling parameters work in sequence to balance predictability and creativity:

- **Top-K.** Limits selection to the K most probable next tokens. A `topK` of `1` always picks the single most probable token (greedy decoding), while `3` keeps the top three candidates. Lower values give less random responses; higher values allow more variety. On Gemini 3.5 Flash, `topK` is fixed at `64` and cannot be modified.
- **Top-P (nucleus sampling).** Further filters the candidate list from most probable to least probable until the sum of their probabilities reaches the `topP` threshold. For example, if tokens A, B, and C have probabilities `0.3`, `0.2`, and `0.1` and `topP` is `0.5`, the model considers only A or B and excludes C.
- **Temperature.** Controls the degree of randomness during sampling from the filtered pool. Gemini models support temperature values from `0.0` to `2.0`, with `1.0` as the default and recommended starting value. Setting temperature to `0` makes responses mostly deterministic by picking highest-probability tokens, which suits factual extraction or summarization, though minor variation is still possible. Higher temperatures produce more diverse or creative phrasing. If a model gives a response that is too generic, too short, or falls back unexpectedly, try raising temperature; if it enters infinite repetition, raising temperature to at least `0.1` can help.

Check your target model before passing custom sampling values. For Gemini 3.6 Flash and later models, custom values for `temperature`, `topP`, and `topK` are not supported and are ignored, while custom `frequencyPenalty` and `presencePenalty` values return an error.

### Length, stopping, penalty and format controls

Beyond sampling randomness, Agent Platform provides parameters to control output size, structure, and repetition:

- **Maximum output tokens (`maxOutputTokens`).** Caps the number of tokens generated in a response. One token equals roughly four characters, so 100 tokens correspond to roughly 60 to 80 words. For non-thinking models, a low limit keeps replies short. For thinking models, `maxOutputTokens` covers both internal thinking tokens and visible output tokens. If thinking uses the entire budget, generation stops with a `MAX_TOKENS` finish reason and returns empty or truncated text. To cut latency or token use without truncation on thinking models, lower the thinking level or budget rather than squeezing `maxOutputTokens`.
- **Stop sequences (`stopSequences`).** Case-sensitive strings that tell the model to stop immediately when encountered. Output truncates at the first occurrence.
- **Frequency and presence penalties.** On models prior to Gemini 3.6 Flash, values from `-2.0` up to (not including) `2.0` penalize tokens that appear repeatedly (`frequencyPenalty`) or have already appeared (`presencePenalty`), encouraging more varied wording.
- **Response MIME type (`responseMimeType`).** Enforces `text/plain` (default), `application/json` for structured output, or `text/x.enum` for classification schemas.
- **Candidate count and seed.** `candidateCount` (Preview for `generateContent`) returns multiple variations; you pay once for input tokens and for output tokens across all candidates. Fixing `seed` (Preview) makes a best effort to return consistent outputs across repeated calls, though determinism is not guaranteed if models or parameters change.

### Safety filters and blocking behavior

Safety filters act as a barrier that prevents harmful prompts or responses from passing through, though they do not steer model tone the way system instructions do. Agent Platform applies three distinct filter layers:

- **Non-configurable safety filters.** Always active to block severe harms such as child sexual abuse material (`PROHIBITED_CONTENT`) and Sensitive Personally Identifiable Information (`SPII`).
- **Configurable content filters.** Evaluate model responses across four harm categories: Hate Speech, Harassment, Sexually Explicit, and Dangerous Content. Each category receives both a probability score and a severity score from `0.0` to `1.0`, grouped into `NEGLIGIBLE`, `LOW`, `MEDIUM`, and `HIGH`. In the Gemini API, the default `SEVERITY` method evaluates both probability and severity, whereas `PROBABILITY` evaluates probability alone. Gemini API thresholds include `BLOCK_LOW_AND_ABOVE`, `BLOCK_MEDIUM_AND_ABOVE`, `BLOCK_ONLY_HIGH`, `OFF` (the default for `gemini-3.5-flash` and subsequent models), and `BLOCK_NONE` (returns scores without blocking so your app can apply custom rules). Console thresholds use different labels, and defaults can vary by interface, model, and version, so verify the setting for the API or console you use. In the Google Cloud console, thresholds use probability only (`Off`, `Block few`, `Block some`, `Block most`). Note that configurable content filters evaluate responses, not prompts.
- **Citation and jailbreak filters.** The Citation filter prevents lengthy replication of existing web text (`RECITATION`) and attaches source citations when needed. On `gemini-3-flash-preview`, an optional free Jailbreak classifier (Preview, off by default) can also block prompts attempting to bypass safety rules.

When a prompt is blocked, `promptFeedback.blockReason` explains why. When a response stops or is cleared (`Candidate.content` emptied), `finishReason` reports codes such as `STOP`, `MAX_TOKENS`, `SAFETY`, `RECITATION`, `SPII`, or `PROHIBITED_CONTENT`.

| Control | What it governs | Key values or options | Best workload match |
|---|---|---|---|
| Temperature | Randomness within sampled tokens | 0.0 to 2.0 (default 1.0) | Low for claims extraction, default for open chat |
| Top-P | Cumulative probability cutoff | 0.0 to 1.0 | Tighter values for focused, predictable wording |
| Top-K | Count of top candidate tokens | Integer (fixed at 64 on Gemini 3.5 Flash) | Lower values to narrow vocabulary choices |
| Max output tokens | Total generated token budget | Token count (100 tokens approx 60 to 80 words) | Sized above thinking plus visible answer needs |
| Stop sequences | Exact text triggers that halt output | Case-sensitive string list | Structured templates or single-turn dialogues |
| Configurable safety filters | Harm blocking on generated output | Four harm categories, severity or probability | Stricter thresholds for customer-facing chat |

## How it works in practice

The insurer splits its shared configuration into two workload profiles tested in Agent Studio and recorded in deployment templates.

```text
Workload Profile A: Claims Adjuster Summarizer (pre-3.6 model)
- temperature: 0.0 (minimize variation across claim reviews)
- topP: 0.85, topK: 20 (keep terminology focused)
- maxOutputTokens: 1200 (room for structured fields without MAX_TOKENS cutoff)
- responseMimeType: application/json (enforce machine-readable schema)
- safetySettings: BLOCK_MEDIUM_AND_ABOVE across all 4 harm categories
-> Result: Consistent JSON claim summaries; rare medical terms checked via testing

Workload Profile B: Employee Wellness Chat Assistant
- temperature: 1.0 (recommended starting value for natural replies)
- maxOutputTokens: 600 (thinking budget lowered so visible reply is not empty)
- stopSequences: ["END_TURN"]
- safetySettings: BLOCK_LOW_AND_ABOVE for Hate Speech and Harassment
-> Result: Conversational tone with strict blocking on harmful responses
```

When testing both profiles, the engineering lead also checks `finishReason` in logs so any `MAX_TOKENS` or `SAFETY` event triggers an alert rather than showing a blank screen to end users.

:::predict The insurer lowers sampling variability and now gets the same incorrect policy limit on every run. Has the change improved factual accuracy?
The output is more consistent, but the limit still fails the reference check. Compare the retrieved passage with the approved policy and validate the value against it. Measure consistency and accuracy separately.
:::

:::warning Common pitfalls
- **Passing legacy sampling parameters to newer models.** Gemini 3.6 Flash and later ignore custom `temperature`, `topP`, and `topK`, and return an error if `frequencyPenalty` or `presencePenalty` are sent.
- **Starving thinking models with low maxOutputTokens.** Because `maxOutputTokens` counts both thinking tokens and final text, a tight cap can produce empty responses with `finishReason` set to `MAX_TOKENS`.
- **Relying on temperature 0 or seed for strict determinism.** Even with `temperature` at `0` or a fixed `seed`, small output variations can still occur.
- **Assuming configurable content filters screen user prompts.** Configurable content filters check generated responses; pair them with system instructions, prompt checks, or dedicated security layers if incoming prompts are untrusted.
- **Leaving safety thresholds untested.** Overly strict thresholds can block benign medical or insurance terms, while `OFF` (the Gemini API default for `gemini-3.5-flash` and subsequent models) leaves configurable response blocking disabled unless explicitly set. Check the console or API settings for the specific model and version.
:::

:::exam-lens Exam focus
- Explain how Top-K, Top-P, and temperature interact during token selection and when to use lower versus higher values.
- Know what `maxOutputTokens` counts (including thinking tokens on thinking models), how `stopSequences` work, and what `responseMimeType` enforces.
- Distinguish non-configurable safety filters (`PROHIBITED_CONTENT`, `SPII`), configurable content filters (Hate Speech, Harassment, Sexually Explicit, Dangerous Content), and the Citation filter (`RECITATION`).
- Know the difference between `SEVERITY` and `PROBABILITY` blocking methods and the meaning of `finishReason` values such as `STOP`, `MAX_TOKENS`, and `SAFETY`.
:::

## Summary

- Top-K, Top-P, and temperature control randomness on models that support custom sampling, with `1.0` as the recommended default temperature.
- Gemini 3.6 Flash and later ignore custom sampling settings and reject penalty parameters, so check model support before tuning.
- `maxOutputTokens` caps response length and includes internal thinking tokens on thinking models, while `stopSequences` halt generation on exact strings.
- Non-configurable filters block CSAM and SPII automatically, while configurable filters let you tune thresholds across four harm categories.
- Always test parameter and filter combinations on real domain prompts and monitor `finishReason` and `promptFeedback` in production.
