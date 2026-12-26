---
id: gail-l-1.4
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-1.4]
lang: en
title: "Google's foundation models: Gemini, Gemma, Veo, and multimodal use cases"
summary: "Choosing among Google's Gemini, Gemma, Veo, Lyria, and Embedding model families on Gemini Enterprise Agent Platform and designing effective multimodal prompts."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
    title: "Google models"
    checked: 2026-12-13
    expect: ["deep work in complex", "long-horizon coding and autonomous", "Generates full-length music tracks"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/open-models/use-gemma
    title: "Use Gemma open models"
    checked: 2026-12-13
    expect: ["available in several sizes", "Mobile devices and laptops", "trained with human language"]
  - url: https://gemma.ai/
    title: "Gemma Documentation"
    checked: 2026-12-13
    expect: ["Our most capable open models", "Quantization-Aware Training", "Tool calling"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/video/overview
    title: "Generate videos with Agent Platform"
    checked: 2026-12-13
    expect: ["Text to video", "First and last frames", "reproducible video outputs"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/design-multimodal-prompts
    title: "Design multimodal prompts"
    checked: 2026-12-13
    expect: ["Clear and detailed prompts", "Specify the output format", "degree of randomness"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
    title: "Content generation parameters"
    checked: 2026-12-13
    expect: ["custom values for token sampling parameters"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
    title: "Model versions and lifecycle"
    checked: 2026-12-13
    expect: ["gemini-live-2.5-flash-native-audio"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A consumer-goods and media company wants to standardize its foundation model portfolio across four distinct teams. Its legal group needs deep reasoning over massive vendor contracts. Its digital marketing team needs product imagery with consistent characters and short 1080p or 4K campaign videos generated from brand reference photos. Its customer service group wants a fast, low-cost chatbot and natural text-to-speech voice support. Finally, its field engineering unit needs a compact open model that runs locally on rugged laptops in disconnected warehouses. Leadership must match each use case to the right Google model family and set practical guidelines for multimodal prompting.
:::

## What you need to know

### Gemini: multimodal, long-context, and specialized variants

Gemini is Google's flagship family of multimodal foundation models designed to understand and generate across text, code, images, audio, and video. Within Gemini Enterprise Agent Platform, Gemini models span distinct capability and price tiers so teams never overpay for compute:

- **Frontier and Pro reasoning models.** `Gemini 4 Argon` and `Gemini 4 Carbon` excel at deep work in complex, real-world tasks. Argon supports long-output generation up to 1 million tokens. Defensive cybersecurity variants of `Gemini 4 Argon`, `Gemini 4 Carbon`, and `Gemini 4 Neon` are available by allowlist. Google documents a 1 million token context window for Gemini 4 Hydrogen and preview Gemini 3.1 Pro. Gemini 2.5 Pro was retired on October 20, 2026.
- **Workhorse and speed tiers.** `Gemini 3.8 Flash` is built for long-horizon coding and autonomous agents; `Gemini 4 Hydrogen` and `Gemini 3.5 Flash` deliver fast agentic execution and tool use; and `Gemini 3.1 Flash-Lite` and `Gemini 3.5 Flash-Lite` serve high-volume, latency-sensitive, cost-efficient traffic.
- **Live voice and speech models.** `Gemini 3.8 Live` supports real-time conversational audio interactions. The native-audio version of Gemini 2.5 Flash retired on December 13, 2026, so treat it as historical, while `Gemini 3.8 Flash TTS` and `Gemini 3.8 Flash-Lite TTS` provide expressive text-to-speech synthesis.
- **Gemini image models.** For visual creation and editing, Google provides `Gemini Nano Banana 2.1`, `Gemini 3.1 Flash Image`, `Gemini 3.1 Flash-Lite Image` (`Nano Banana 2 Lite`), `Gemini 3 Pro Image` (reasoning-enhanced composition, legible text rendering, and character consistency across up to 14 reference inputs), and `Gemini 2.5 Flash Image`, scheduled to retire on March 15, 2027. Google lists Gemini 3.1 Flash-Lite Image as its replacement. All Gemini models support over 100 languages.

When teams call Gemini with images, PDFs, audio, or video, prompt quality matters. Google's multimodal prompt design guidance recommends four practices: give clear and detailed instructions (for example, asking the model to parse times and cities into a list instead of broadly describing an airport board), include few-shot examples to lock in formatting, split complex visual reasoning tasks into step-by-step instructions, and specify Markdown or JSON output formats. For models that support sampling controls, Google suggests starting temperature at 0.4 for most use cases and reducing it if clear hallucinations occur. Defaults and available controls vary by model. Verify that the Agent Platform Service Agent holds `roles/storage.objectViewer` when reading `gs://` media inputs.

### Gemma: lightweight open-weights models for flexible deployment

Gemma is a family of lightweight, open-weight generative AI models built from the same research and technology as Gemini and intended for organizations that want direct control over weights, customization, or hosting location. Because Gemma is open-weight and available in several sizes, teams can deploy it on Gemini Enterprise Agent Platform, on Google Kubernetes Engine (via vLLM or JetStream), in Dataflow inference pipelines, or locally on laptops, desktops, and mobile devices using tools such as Ollama, llama.cpp, LM Studio, or Hugging Face Transformers.

Gemma models ship in pretrained (base, requiring tuning), instruction-tuned (ready for conversational prompts), and mix fine-tuned versions, alongside advanced capabilities like Quantization-Aware Training and tool calling:

- **General and multimodal Gemma.** `Gemma 4` (31B, 26B A4B, E4B, and E2B variants) supports text and image inputs across all variants plus audio on the compact E4B and E2B edge variants. `Gemma 3` offers a 128K context window with text and image input across over 140 languages, while `Gemma 3n` (E4B and E2B) adds video and audio input for low-resource devices.
- **Task-specific Gemma variants.** Google provides specialized open models including `CodeGemma` (code completion and generation), `PaliGemma` and `PaliGemma 2` (image captioning and visual Q&A), `ShieldGemma 2` (text and image safety evaluation), `TranslateGemma` (55-language translation), `FunctionGemma` (specialized function calling), `EmbeddingGemma` (embeddings), and healthcare-focused `MedGemma`, `MedSigLIP`, and `TxGemma`.

### Veo, Gemini Omni, Lyria, and Embeddings

For dedicated video, audio music, and vector retrieval workloads, Google complements Gemini and Gemma with focused model families on Gemini Enterprise Agent Platform:

- **Video generation (`Veo` and `Gemini Omni`).** `Veo 3.1 Generate`, `Veo 3.1 Fast`, and `Veo 3.1 Lite preview` create high-quality videos from text prompts and reference images at varying latency and cost tiers. `Gemini Omni 1.2 Flash` generates and conversationally edits videos from 3 to 15 seconds at 360p, 720p, 1080p, or 4K resolution alongside text responses. Key capabilities across Agent Platform Media Studio and APIs include Text to video, First frame image to video, First and last frames to video, generating from references, extending, editing, and upscaling videos, plus `generation_config.seed` for reproducible video outputs and custom billing `labels`.
- **Music and audio (`Lyria`).** `Lyria 3 Pro` (Preview) generates full-length music tracks from text and image prompts, `Lyria 3 Clip` (Preview) generates 30-second audio clips, and `Lyria 2` generates music from text prompts.
- **Embeddings (`Embeddings for Text` and `Multimodal Embeddings`).** Convert text and images into vectors for semantic search, classification, and clustering across over 100 languages.

### Matching a model family to a business use case

Selecting the right Google model family starts with four questions: Does the team need a managed API or local/self-hosted weights? What modalities go in and come out? How big is the context window? And does throughput require Flash-Lite cost efficiency or frontier reasoning?

| Model family | Modalities supported | Hosting and control model | Best-fit business use cases |
|---|---|---|---|
| Gemini (text and multimodal) | Text, code, image, audio, video, PDF input; text/audio output | Fully managed API on Agent Platform | Deep reasoning (1M context), autonomous agents, chatbots, live voice |
| Gemini Image models | Text and up to 14 reference images in; high-res image out | Fully managed API on Agent Platform | Product visuals, multi-turn campaign editing, character consistency |
| Gemma | Text, image, audio, video input (varies by variant); text/embedding out | Open weights on Agent Platform, GKE, or local edge devices | Offline laptop/mobile apps, custom PEFT tuning, specialized domain tasks |
| Veo and Gemini Omni | Text and reference frames/videos in; 360p to 4K video out | Managed Media Studio and APIs on Agent Platform | Marketing video clips, storyboard-to-video, upscaling and editing |
| Embeddings and Lyria | Text/image vectors (Embeddings); text/image to music (Lyria) | Managed APIs on Agent Platform | Semantic search and RAG (Embeddings); brand soundtracks (Lyria) |

## How it works in practice

The consumer-goods and media company assigns each of its four teams to a matching model family and tests a multimodal prompt refinement for its visual catalog review.

```text
Portfolio Assignment and Multimodal Prompt Refinement

1. Team-to-Model Mapping
   * Legal contract review       -> Gemini 4 Hydrogen (1M token context)
   * Marketing image + video     -> Gemini 3 Pro Image (up to 14 refs) + Veo 3.1 / Omni 1.2 Flash
   * Customer chat + voice agent -> Gemini 3.1 Flash-Lite + Gemini 3.8 Live / Flash TTS
   * Field engineer laptop tool  -> Gemma 4 E4B (instruction-tuned, local via Ollama/llama.cpp)

2. Multimodal Prompt Troubleshooting (packaging inspection photo)
   Initial prompt  : "Describe this product label."
   Problem         : Returns a generic paragraph instead of structured fields.
   Refined prompt  : "Parse the product name, net weight, and allergen list from this image
                      into JSON format. Think step by step if any text is partially obscured."
   Sampling config : Use only controls supported by the selected model; validate required JSON fields in the application.
   Storage check   : Grant roles/storage.objectViewer to Agent Platform Service Agent for gs:// URIs.
```

By matching each workload to its exact modality and hosting tier, the company avoids running heavy frontier models for high-volume chat while giving field engineers offline capability via Gemma 4 E4B.

:::predict The campaign needs a description of a supplied photo and a new video clip based on an approved storyboard. Can one image-understanding test qualify both tasks?
Test the photo description against visible details. Evaluate generated video separately for motion, consistency and compliance with the storyboard. Understanding a supplied image does not establish video generation capability.
:::

:::warning Common pitfalls
- **Using a flagship reasoning model for simple high-volume chat.** Frontier models like Gemini 4 Argon excel at complex legal or financial reasoning, whereas Flash-Lite models keep high-volume traffic fast and affordable.
- **Deploying pretrained Gemma without tuning.** Pretrained base Gemma variants are not trained for chat instructions; use instruction-tuned variants out of the box or fine-tune the pretrained base first.
- **Writing vague multimodal prompts.** Asking a model to simply describe an image yields prose; explicitly state required fields, JSON or Markdown format, and step-by-step reasoning.
- **Assuming sampling controls are supported by every model.** Check model-specific documentation before setting temperature, top-P, or top-K. Google documents models where custom sampling values are ignored.
- **Forgetting Cloud Storage IAM permissions for media files.** Multimodal `gs://` requests fail with HTTP 403 unless the Agent Platform Service Agent (and the caller for the Interactions API) has `roles/storage.objectViewer`.
:::

:::exam-lens Exam focus
- Know the Gemini tiers on Agent Platform: frontier/Pro models (up to 1 million token context, configurable thinking), Flash workhorse and Flash-Lite cost-efficient models, Live/TTS audio models, and Gemini image models.
- Understand Gemma as Google's family of lightweight open-weights models that run across Agent Platform, GKE, or local edge devices, including specialized variants like CodeGemma, PaliGemma, ShieldGemma 2, and MedGemma.
- Recognize Veo 3.1 and Gemini Omni 1.2 Flash for video generation, editing, and upscaling (plus `generation_config.seed` for reproducibility), Lyria for music generation, and Embeddings for semantic retrieval.
- Apply multimodal prompt design best practices: specific instructions, few-shot examples, task decomposition, output format rules, and model-specific sampling controls.
- Match business scenarios to model families based on modality, latency, cost, context length, and open-weights versus managed API requirements.
:::

## Summary

- Gemini provides managed multimodal models across frontier reasoning (up to 1M tokens), high-speed Flash-Lite tiers, real-time voice/TTS, and image generation/editing.
- Gemma delivers open-weight models in sizes ranging from edge devices (E2B/E4B) to server clusters (27B/31B), alongside domain variants for code, vision, safety, translation, and healthcare.
- Veo 3.1 and Gemini Omni 1.2 Flash generate, extend, edit, and upscale videos from text or reference frames, while Lyria creates music tracks and Embeddings power vector search.
- Effective multimodal prompts pair clear instructions, few-shot examples, step-by-step decomposition, and explicit output formats and use sampling controls only when the selected model supports them. Do not assume they guarantee deterministic output.
- Matching each business unit to the right model family optimizes cost, latency, data governance, and deployment flexibility across cloud and edge environments.
