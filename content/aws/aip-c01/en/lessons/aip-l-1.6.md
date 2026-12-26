---
id: aip-l-1.6
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.6]
lang: en
title: "Prompt engineering foundations for foundation models on Amazon Bedrock"
summary: "Structuring prompt components, few-shot examples, step-by-step reasoning, output indicators, reusable templates and inference parameters for consistent model outputs."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-engineering-guidelines.html
    title: "Prompt engineering concepts"
    checked: 2026-12-06
    expect: ["few-shot prompting", "Prompt template"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/design-a-prompt.html
    title: "Design a prompt"
    checked: 2026-12-06
    expect: ["Use output indicators", "Control the model response"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-professional-01/ai-professional-01-domain1.html
    title: "Content Domain 1: Foundation Model Integration, Data Management, and Compliance"
    checked: 2026-12-06
    expect: ["chain-of-thought instruction patterns", "output format specifications"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A financial operations team built a prototype ticket triage tool on Amazon Bedrock to classify incoming customer emails and extract account numbers and dates. In early tests, the foundation model returned long conversational paragraphs instead of structured fields, guessed categories that were not in the team's taxonomy, and invented dates when an email omitted them. Developers tried tweaking the wording ad hoc against five sample emails, which broke accuracy on another batch of tickets. You need to redesign the prompts using structured components, explicit output indicators, few-shot examples, step-by-step reasoning for complex tickets, reusable templates, and a disciplined testing split before tuning inference parameters.
:::

## What you need to know

### Prompt components and instruction placement

Prompt engineering optimizes textual input sent to a Large Language Model (LLM) so the model produces the desired output across tasks such as classification, summarization, question answering, and code generation. A well-formed prompt combines one or more distinct components depending on your use case and available data:

- **Task or instruction.** Tells the LLM explicitly what action to perform, such as summarizing text in one sentence or classifying an email into named categories.
- **Context of the task.** Supplies background about the domain or input source, such as stating that the text is a customer review or an excerpt from a policy document.
- **Demonstration examples.** Paired input and output examples that calibrate formatting and decision boundaries.
- **Input text.** The target passage, record, or question the model operates on.

For best results on Amazon Bedrock LLMs, write simple, clear, and complete instructions that remove ambiguity. In classification tasks, name the exact candidate labels explicitly rather than asking the model to "classify the text" in the abstract; without explicit choices, the model tends to emit a free-form summary instead of a category label. Place the question, instruction, and answer choices at the end of the prompt after any long context passage so the model stays focused on what to extract or decide.

Separator characters such as `\n` also change model behavior. For Anthropic Claude models accessed through raw API calls rather than the playground, wrap the prompt using `\n\nHuman:` and `\n\nAssistant:` newline delimiters. For Amazon Titan Text models, append `\n` at the end of the prompt and separate classification options with `\n` so the model selects cleanly from the listed options. Because API calls are stateless, models do not recall prior prompts unless you include the previous interaction inside the current prompt.

### Zero-shot vs. few-shot prompting and delimiters

When instructions alone do not reliably enforce your tone, schema, or edge-case behavior, add paired input and desired output examples inside the prompt. This technique is known as **few-shot prompting** or in-context learning, where each "shot" is one paired demonstration.

- **Zero-shot prompting.** No input-output examples are included. This uses fewer input tokens and works well for straightforward sentiment or simple extraction when instructions and labels are unambiguous.
- **Few-shot prompting.** Includes multiple paired examples before the real input. For simpler tasks such as text classification, 3 to 5 examples often suffice, while harder tasks such as question answering without context benefit from more examples. Selecting examples that are semantically similar to real-world inputs further improves results.

When building few-shot prompts for Anthropic Claude models, enclose each demonstration inside `<example></example>` tags and use distinct inner delimiters such as `H:` and `A:` instead of `Human:` and `Assistant:`. Leave off the final `A:` on the real query and end with `Assistant:` so the model generates the final answer without confusing examples with the live conversation turn.

| Technique | When to choose it | Key formatting practice | Primary trade-off |
|---|---|---|---|
| Zero-shot prompting | Simple tasks with explicit instructions and label lists | Put instruction and choices at the end | Lowest token cost, lower control on subtle formatting |
| Few-shot prompting | Ambiguous boundaries or strict output styles | Use 3 to 5 semantically similar examples; wrap Claude examples in `<example>` tags with `H:` and `A:` | Higher accuracy and format adherence at higher input token cost |
| Chain-of-thought prompting | Multi-step arithmetic, logic, or complex reasoning | Ask Titan to "Think step-by-step" or have Claude confirm step-by-step reasoning | Better reasoning accuracy, higher output token count and latency |
| Output indicators and defaults | Structured parsing or preventing low-confidence hallucinations | Specify XML tags, length limits, and a fallback such as `"I don't know."` | Predictable downstream parsing; may still require validation |

### Chain-of-thought reasoning, output indicators and defaults

When basic prompting fails on complex multi-step tasks, instruct the model to build toward the answer step by step (a chain-of-thought instruction pattern). On Amazon Titan models, adding the phrase `Think step-by-step to come up with the right answer.` guides the model to lay out intermediate calculations before stating the final result. On Anthropic Claude models, explicitly asking the model to solve the problem step by step (for example, `Assistant: Can I think step-by-step?\nHuman: Yes, please do.\nAssistant:`) prompts structured intermediate reasoning.

To control structure and prevent hallucinations:

- **Use output indicators.** State exact length or format constraints in the prompt, such as asking for a summary in one phrase, asking the model to output only a year, or instructing it to return values inside `<name></name>` and `<year></year>` XML tags. Without explicit output indicators, models default to verbose prose.
- **Provide a default output.** Instruct the model what to return when it lacks confidence or information, such as responding `"I don't know."` if it cannot verify an answer. This reduces confident-sounding but incorrect completions.
- **Refine with modifiers.** Add domain/input specifications (where the text came from), task specifications (exact goal), label descriptions (definitions of each category), and output specifications. When prompt refinement alone cannot stop hallucinations, supplement prompting with Retrieval Augmented Generation (RAG) or evaluate a different model.

### Prompt templates, generalization and inference parameters

A **prompt template** defines a reusable recipe with exchangeable placeholders marked by double curly braces (`{{ }}`) for instructions, few-shot examples, context, and runtime input. Strip the curly brace markers when substituting runtime values so they do not appear in the final prompt text sent to the model.

To avoid overfitting prompts to a handful of familiar tickets, split your sample dataset into two subsets: a **development** set for trying prompt edits and observing response changes, and a small **hold-out test** set reserved solely for verifying the final candidate prompt on unseen inputs.

Once the prompt structure generalizes well, tune inference parameters to control determinism and length:

- **Temperature (0 to 1).** Controls creativity. Set `temperature = 0` (lower values) for deterministic extraction and classification; raise it for varied or creative outputs.
- **Maximum generation length / maximum new tokens.** Caps generated tokens to save cost and prevent rambling on short tasks like classification.
- **Top-p.** Filters candidate tokens by cumulative probability; values below `1.0` restrict choices to higher-probability tokens for more stable completions.
- **End token / end sequence.** Stops generation when a specified token sequence is emitted.
- **Model-specific parameters.** Anthropic Claude models add `Top-k`, while AI21 Labs Jurassic models add presence, count, frequency, and special token penalties.

## How it works in practice

The financial operations team can implement a reusable Python builder for their triage prompt template that combines domain context, `<example>` few-shot delimiters, explicit XML output indicators, a fallback default output, and instruction placement at the end of the prompt.

```python
PROMPT_TEMPLATE = """Human: You are assisting a financial operations team with ticket triage.
Analyze the customer email and extract the category, account identifier, and incident year.
Choose exactly one category from:
a) billing_dispute
b) card_replacement
c) account_access

If the year is not stated in the email, output unknown inside the <year></year> tag.
Return your answer strictly using <category></category>, <account></account>, and <year></year> tags.

Here are some examples.
<example>
H: My card was charged twice for order 8821 on account ACCT-402 in 2025.
A: <category>billing_dispute</category> <account>ACCT-402</account> <year>2025</year>
</example>
<example>
H: I lost my corporate debit card for account ACCT-915 and need a replacement shipped.
A: <category>card_replacement</category> <account>ACCT-915</account> <year>unknown</year>
</example>

Email text:
{{INPUT_EMAIL}}

Classify the email and extract the fields above.
Assistant:"""


def build_triage_prompt(email_text: str) -> str:
    clean_email = email_text.strip()
    return PROMPT_TEMPLATE.replace("{{INPUT_EMAIL}}", clean_email)


sample_email = "I cannot sign in to account ACCT-771 since my password reset failed in 2026."
rendered_prompt = build_triage_prompt(sample_email)
print(rendered_prompt)
```

Notice how `{{INPUT_EMAIL}}` acts as a clean template placeholder replaced before invocation, examples are isolated in `<example>` tags with `H:` and `A:` markers, choices are listed explicitly with `\n` separators, and the final task directive sits at the bottom right before `Assistant:`. During inference, the team pairs this prompt with `temperature = 0` and a low maximum token limit on their hold-out test set before promoting the prompt.

:::predict A ticket classifier emits a paragraph instead of one of the approved labels, and its few-shot examples use different categories from the current queue; what should the prompt owner revise first?
Name the allowed labels, define the classification task directly, and place the instruction and choices after the ticket text. Replace the mismatched demonstrations with examples that use the same categories and resemble current tickets. The paragraph suggests the output contract is underspecified, while the stale examples teach a conflicting boundary. Start with a zero-shot prompt after making the labels explicit; add a small set of relevant examples only if testing shows that cases remain ambiguous. State the expected output shape and a fallback for insufficient evidence, then validate the response before downstream routing. Increasing example count without aligning the categories would reinforce the wrong decisions and add token cost.
:::

```oca-lab
{
  "id": "aip16-branch-01",
  "type": "branch",
  "title": "Triage an uncertain ticket",
  "start": "labels",
  "nodes": {
    "labels": {
      "prompt": "A ticket says the user cannot sign in, but gives no error code. The classifier returns a paragraph. What should the prompt owner do first?",
      "choices": [
        {
          "label": "Ask for a more detailed paragraph about the ticket.",
          "verdict": "avoid",
          "outcome": "The response still may not fit the routing field.",
          "explain": "The task needs a category, not more prose."
        },
        {
          "label": "Specify the approved labels and require one label as output.",
          "verdict": "best",
          "outcome": "The response has a clear classification contract.",
          "explain": "Named choices reduce free-form output.",
          "next": "evidence"
        }
      ]
    },
    "evidence": {
      "prompt": "A test ticket still falls between two categories. The existing examples use an old queue. What should be tested next?",
      "choices": [
        {
          "label": "Add relevant paired examples using the current category definitions.",
          "verdict": "best",
          "outcome": "The model sees examples that match the active boundary.",
          "explain": "Few-shot examples should resemble the real task."
        },
        {
          "label": "Keep the old examples and add several unrelated examples.",
          "verdict": "avoid",
          "outcome": "The prompt continues teaching stale boundaries.",
          "explain": "Example quantity does not repair category mismatch."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Placing instructions above long context passages.** Models lose focus on early directives when followed by dense text. Put the question, instruction, and classification choices at the end.
- **Using `Human:` and `Assistant:` inside few-shot examples.** Repeating main conversation delimiters inside demonstration examples confuses Anthropic Claude models; use `H:` and `A:` inside `<example></example>` tags instead.
- **Omitting explicit category names or output indicators.** Asking a model to "classify" or "summarize" without naming categories, length limits, or XML tags produces inconsistent prose.
- **Tuning prompts on the entire sample dataset.** Without a held-out test set, prompt edits overfit to development examples and fail on unseen production inputs.
- **Leaving default high temperature on extraction tasks.** High temperature introduces unnecessary randomness; use `temperature = 0` when you need repeatable, deterministic fields.
:::

:::exam-lens Exam focus
- Know the four core prompt components (task/instruction, context, demonstration examples, input text) and why placing instructions and answer choices at the end improves accuracy.
- Remember model-specific formatting rules documented in Bedrock guidelines: `\n\nHuman: ... \n\nAssistant:` and `<example>` tags with `H:`/`A:` for Claude; trailing `\n` and newline-separated options for Titan; stateless API calls requiring prior turns in the prompt.
- Distinguish zero-shot from few-shot prompting (3 to 5 examples for simple classification, semantically similar examples for better accuracy) and know how chain-of-thought prompts ("Think step-by-step") improve complex reasoning.
- Know how to verify generalization using a development set and a hold-out test set, and understand what Temperature, Top-p, Maximum new tokens, End sequence, and model-specific parameters (`Top-k` on Claude, penalties on AI21 Jurassic) control.
:::

## Summary

- Effective prompts combine clear instructions, relevant context, optional demonstration examples, and input text, with instructions placed at the end.
- Explicit output indicators (such as XML tags or single-phrase limits) and default fallback answers reduce formatting errors and low-confidence hallucinations.
- Few-shot prompting with 3 to 5 semantically similar examples calibrates classification and extraction without model fine-tuning.
- Chain-of-thought instructions prompt models to reason step by step on complex multi-step tasks.
- Reusable prompt templates use `{{ }}` placeholders, are validated on a hold-out test set, and are paired with tuned inference parameters such as low temperature and token caps.
