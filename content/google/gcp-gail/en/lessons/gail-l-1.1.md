---
id: gail-l-1.1
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-1.1]
lang: en
title: "Core generative AI concepts: models, prompting, tuning, and learning types"
summary: "Foundational definitions for artificial intelligence, machine learning, natural language processing, foundation models, prompt engineering, and model customization on Google Cloud."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/beginners-guide
    title: "Generative AI beginner's guide"
    checked: 2026-12-06
    expect: ["field of machine learning", "called multimodal models", "safety filters to block prompts"]
  - url: https://docs.cloud.google.com/docs/ai-ml
    title: "AI and ML"
    checked: 2026-12-06
    expect: ["natural language understanding technologies", "Gemini Enterprise Agent Platform"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
    title: "Introduction to tuning"
    checked: 2026-12-06
    expect: ["Parameter-efficient tuning", "Supervised fine-tuning", "Reinforcement learning fine-tuning", "Preference tuning"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/introduction-prompt-design
    title: "Introduction to prompting"
    checked: 2026-12-06
    expect: ["process of creating prompts", "called prompt engineering", "System instructions", "Few-shot examples"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional retail bank holds a quarterly product steering meeting to review three internal AI proposals. The compliance team wants an assistant that answers policy questions in plain English. The call center wants a tool that classifies incoming support notes and writes structured summaries. The marketing group wants an engine that creates product banner images for seasonal campaigns. During the discussion, two sponsors disagree on how to build these tools. One director insists that every project needs months of custom model training from scratch. Another assumes that writing a single prompt will solve every formatting error and hallucination. Before approving budgets, the steering committee needs shared definitions for AI, machine learning, generative AI, foundation models, prompt engineering, and model tuning.
:::

## What you need to know

### Artificial intelligence, machine learning, and generative AI

Leaders often treat AI, machine learning, and generative AI as interchangeable terms, but each sits inside a distinct scope. Artificial intelligence is the broad discipline of building systems that perform tasks associated with human intelligence, such as reasoning, visual perception, or language understanding. Machine learning (ML) is a subset of AI in which systems learn patterns from data instead of following only hand-coded rules. Natural language processing (NLP) focuses on understanding, interpreting, and generating human language, which Google Cloud supports through services like Cloud Natural Language API as well as modern generative models.

Generative AI (gen AI) is a field of machine learning that develops and uses ML models for generating new content. Rather than only predicting a label or score from existing records, a generative model produces novel outputs such as text, code, images, audio, or video. On Google Cloud, teams build, deploy, and manage both traditional ML models and generative AI applications inside Gemini Enterprise Agent Platform. Understanding where a business problem sits in this hierarchy prevents teams from forcing a generative model onto a simple rule-based workflow or mistaking a prompt change for full model retraining.

### Foundation models, LLMs, multimodal models, and diffusion models

Modern generative AI relies on foundation models, which are large pretrained models designed to perform general tasks across many domains. On Gemini Enterprise Agent Platform, foundation models are accessible through managed APIs and can be explored in Model Garden. Two common categories appear on the certification exam:

- **Large language models (LLMs).** Generative AI models are often called LLMs because of their large size and ability to understand and generate natural language. They power conversational assistants, document drafting, summarization, and code generation.
- **Multimodal models.** Models that work with multiple modalities of data are called multimodal models. Depending on their training data, they can accept and generate combinations of text, images, videos, audio, and documents. Google provides the Gemini family of generative AI models specifically designed for multimodal use cases.
- **Diffusion models.** Conceptually, diffusion models are generative architectures commonly used for media creation, such as generating images by iteratively refining random noise into coherent visuals guided by a prompt.

Out of the box, foundation models only know what was in their training data and may produce unexpected or offensive output. On Gemini Enterprise Agent Platform, turning a general foundation model into a reliable enterprise application requires three supporting capabilities described in Google Cloud documentation: grounding (connecting responses to external data or web search to reduce hallucinations, alongside RAG and function calling for external APIs), citation checks (recording source metadata when text closely matches a source), and safety filters (blocking prompts or responses that exceed safety category thresholds and returning a fallback response).

### Prompt engineering versus model customization

The generative AI workflow typically starts with prompting. A prompt is a natural language request sent to a model to elicit a response, and it can include text, images, audio, video, or documents. Prompt design is the process of creating prompts that elicit the desired response, while prompt engineering refers to the iterative process of repeatedly updating prompts and assessing the model's outputs. A well-structured prompt organizes up to four components:

- **Task (required).** The question or instruction telling the model what to produce.
- **System instructions (optional).** Rules passed in the `systemInstruction` parameter before user input to set persona, tone, and topic boundaries.
- **Few-shot examples (optional).** Input-output demonstrations inside the prompt that show the model what getting the answer right looks like.
- **Contextual information (optional).** Reference text or tables that the model uses when generating its response.

Prompt design requires minimal setup and works well for rapid prototyping or when labeled data is scarce. Teams can store and refine prompts using Agent Studio's prompt management tool and the prompt optimizer. However, when prompts grow very long with many few-shot examples, or when the model still misses strict formatting and domain syntax, teams move to model tuning on Gemini Enterprise Agent Platform. Model tuning adapts a foundation model's behavior using a training dataset (typically 100 labeled examples or more) so the model performs specific tasks consistently without lengthy instructions. Removing long prompt instructions and few-shot examples reduces input token counts, which lowers inference latency and cost.

Note that the exam guide also mentions prompt tuning alongside prompt engineering as a customization concept. On Gemini Enterprise Agent Platform, Google documents parameter-efficient tuning (also called adapter tuning, which updates a relatively small subset of parameters for faster, lower-cost adaptation) and full fine-tuning (which updates all model parameters for highly complex tasks at higher compute cost).

### Machine learning approaches: supervised, unsupervised, and reinforcement

Business leaders must also distinguish the three core ML learning paradigms and see how they apply to modern Gemini customization:

- **Supervised learning.** Models learn from labeled datasets where each input is paired with the desired output. In generative AI, Gemini Enterprise Agent Platform supports supervised fine-tuning (SFT), which trains on hundreds to thousands of labeled input-output demonstrations. SFT works best for strict output formatting, classification, sentiment analysis, entity extraction, simple summarization, and domain-specific tone.
- **Unsupervised learning.** Conceptually, unsupervised learning finds hidden structure, groupings, or patterns in unlabeled data without predefined answers, such as clustering customer feedback by topic.
- **Reinforcement learning.** Models learn through trial-and-error exploration guided by feedback or reward scores rather than fixed labels. On Gemini Enterprise Agent Platform, reinforcement learning fine-tuning (RLFT) generates candidate reasoning traces and responses (at MINIMAL or HIGH thinking level), scores them on a [-1, 1] scale using up to 16 weighted reward functions (string match, Gemini-based autorater, Python code execution in a sandbox, or a custom Cloud Run verifier), and updates a parameter-efficient LoRA adapter. RLFT generalizes from dozens to a few hundred prompts and excels at multi-step reasoning and verifiable tasks like code or SQL generation.

Agent Platform also offers preference tuning, which builds on supervised fine-tuning by optimizing pairwise human preferences (chosen versus rejected responses) for subjective helpfulness or conversational style, as well as continuous tuning across checkpoints (`SFT -> SFT`, `SFT -> RLFT`, and `RLFT -> RLFT`).

| Approach or method | Training signal used | Typical dataset size | Best business fit |
|---|---|---|---|
| Prompt engineering | Natural language task, instructions, examples | Zero to a few inline examples | Rapid prototyping, general tasks, scarce labeled data |
| Supervised fine-tuning (SFT) | Labeled input-output pairs | Hundreds to thousands of examples | Classification, entity extraction, strict output formats |
| Preference tuning | Pairwise chosen vs. rejected responses | Hundreds to thousands of pairs | Subjective tone, helpfulness, conversational alignment |
| Reinforcement learning fine-tuning (RLFT) | Programmatic or autorater reward scores | Dozens to a few hundred prompts | Multi-step reasoning, code or SQL verification, domain rules |

## How it works in practice

Returning to the retail bank's steering meeting, the committee evaluates each proposal in order rather than jumping straight to model training. For the call center classification and summary tool, the team begins with prompt engineering in Agent Studio using system instructions and three few-shot examples. After testing 200 historical tickets, the team sees inconsistent JSON formatting and high token costs from long prompts, so it graduates to supervised fine-tuning on Gemini Enterprise Agent Platform using 500 labeled ticket summaries.

```text
Bank Proposal Review: Prompt Design -> Evaluation -> Tuning Decision

Step 1: Start with structured prompt design (call center classifier)
  System instruction : "You are a banking support classifier. Return JSON only."
  Few-shot examples  : 3 labeled ticket -> category + summary pairs
  Task               : Classify and summarize the incoming support note.

Step 2: Measure baseline before spending on training
  Result on 200 tickets : 84% format compliance; long prompt adds latency.
  Action                : Collect 500 verified input-output examples.

Step 3: Select customization method by task need
  Call center JSON formatting -> Supervised fine-tuning (SFT, adapter tuning)
  Policy Q&A over bank manuals -> Prompt design + Grounding/RAG (no tuning first)
  Marketing banner visuals     -> Multimodal image generation model via API
```

For the compliance policy assistant, the committee rejects fine-tuning because policies change monthly; grounding and RAG give the model current source documents without retraining weights. For marketing banners, the team selects a managed visual generation workflow rather than training a custom model.

:::predict The bank changes a category name each week. A model still returns last week's label, although the ticket summary is accurate. What should the team test before scheduling a training run?
Supply the current label set and a few representative examples. Validate the returned category against that list on held-out tickets. Track summary accuracy separately so a formatting fix cannot conceal a loss of meaning.
:::

:::warning Common pitfalls
- **Starting with fine-tuning before testing prompts.** Prompt design is faster, requires no training job, and sets a clear baseline to measure whether tuning is actually needed.
- **Confusing knowledge gaps with style gaps.** Model tuning teaches syntax, tone, and task structure, whereas grounding and RAG supply up-to-date external facts.
- **Expecting quantity to fix noisy labels.** Google Cloud tuning guidance stresses that high-quality, well-labeled data matching production prompt formats outperforms larger, inconsistent datasets.
- **Ignoring full fine-tuning compute costs.** Updating all model parameters demands far more compute for both training and serving than parameter-efficient adapter tuning.
- **Skipping safety filters in production prototypes.** Even well-tuned models can receive unexpected inputs or produce sensitive text, so built-in safety filters and fallback responses remain mandatory.
:::

:::exam-lens Exam focus
- Know the hierarchy connecting AI, machine learning, natural language processing, and generative AI.
- Distinguish LLMs (text-focused natural language models), multimodal models (such as Gemini processing text, images, audio, and video), and diffusion models.
- Recognize the four prompt components (task, system instructions, few-shot examples, contextual information) and why prompt engineering precedes model tuning.
- Differentiate supervised fine-tuning (labeled input-output examples), preference tuning (pairwise human feedback), and reinforcement learning fine-tuning (reward functions and reasoning traces), plus unsupervised learning conceptually.
- Remember how parameter-efficient adapter tuning lowers cost and latency by shortening prompts and updating only a small subset of parameters.
:::

## Summary

- Artificial intelligence is the broad field, machine learning learns patterns from data, and generative AI creates new content across text, code, images, audio, and video.
- Foundation models like Gemini provide general multimodal capabilities through managed APIs, supported by grounding, RAG, function calling, citation checks, and safety filters.
- Prompt engineering iteratively refines tasks, system instructions, few-shot examples, and context before teams invest in customization.
- Model tuning on Gemini Enterprise Agent Platform includes parameter-efficient adapter tuning and full fine-tuning, reducing prompt length, inference latency, and cost.
- Supervised fine-tuning learns from labeled demonstrations, preference tuning aligns subjective quality, reinforcement learning fine-tuning optimizes multi-step reasoning via rewards, and unsupervised learning discovers structure without labels.
