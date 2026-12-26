---
id: aif-l-2.1
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-2.1]
lang: en
title: "Generative AI concepts: tokens, embeddings, transformers, the FM lifecycle and token pricing"
summary: "The building blocks of GenAI (tokens, chunking, embeddings, vectors, transformers, multi-modal and diffusion models), the foundation model lifecycle, how token-based pricing works, and what context engineering means."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
    title: "AIF-C01 exam guide, Domain 2 (AWS)"
    checked: 2026-11-24
    expect: ["token-based pricing", "context engineering", "diffusion models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock?"
    checked: 2026-11-24
    expect: ["amazon bedrock", "foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
    title: "How content chunking works for knowledge bases (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["chunking"]
  - url: https://aws.amazon.com/bedrock/pricing/
    title: "Amazon Bedrock pricing"
    checked: 2026-11-24
    expect: ["input tokens"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A software company's support team wants an assistant that answers customer questions from 4,000 pages of product manuals. The finance controller has seen the first invoice from a two-week pilot and asks why the bill tripled when the team "only added the manuals to the prompt". The engineering manager also hears words like "tokens", "embeddings" and "context window" in every meeting and cannot explain them to finance. She opens a ticket for the cloud architect: "Explain the GenAI basics, how we are billed, and how we can control cost without hurting quality."
:::

## What you need to know

### Tokens

A **token** is the unit of text a language model reads and writes. It is often a word or part of a word, plus punctuation. A rough rule for English is that a token is around three quarters of a word, but each model has its own tokenizer, so counts differ between models. Every request has **input tokens** (the prompt, including any instructions and documents you paste in) and **output tokens** (the model's answer).

Each model has a **context window**: the maximum number of tokens it can consider in one request, input and output together. Longer context lets you include more material, but costs more and can make the model slower.

### Chunking

Large documents do not fit in a prompt, and sending all of them every time is wasteful. **Chunking** splits documents into smaller pieces, for example a few hundred tokens each, often with some overlap. Each chunk can then be indexed and only the relevant chunks are sent to the model. Amazon Bedrock Knowledge Bases offers chunking strategies such as fixed-size, hierarchical and semantic chunking.

### Embeddings and vectors

An **embedding** is a list of numbers (a **vector**) that represents the meaning of a piece of text, an image or other data. An **embeddings model** produces it. Texts with similar meaning get vectors that are close together, even if they share no words. "How do I reset my password?" and "I forgot my login" end up near each other. Vectors are stored in a **vector database** and searched by similarity. This is how a system finds the right manual chunk for a question.

### Transformers, LLMs and foundation models

- A **transformer** is the neural network architecture behind modern LLMs. Its key idea, **attention**, lets the model weigh how much every token in the input relates to every other token, so it captures context over long text.
- A **large language model (LLM)** is a transformer trained on huge amounts of text to predict the next token. That simple objective, at scale, gives it the ability to answer, summarize, translate and write code.
- A **foundation model (FM)** is a large model pre-trained on broad data that can be adapted to many tasks. LLMs are one kind of FM.
- A **multi-modal model** accepts or produces more than one kind of data, such as text and images together: describe a photo, or answer a question about a chart.
- A **diffusion model** generates images (and other media) by learning to remove noise step by step. It starts from random noise and refines it into an image that matches the text prompt.

### Prompt engineering in one line

**Prompt engineering** is designing the input (instructions, context, examples, format) so the model gives useful output. It is covered in depth in domain 3.

### Typical GenAI use cases

Text, image, video and audio generation; summarization; AI assistants and chatbots; translation; code generation; customer service agents; semantic search; recommendation engines.

### The foundation model lifecycle

| Stage | What happens |
|---|---|
| Data selection | Choose and clean large, diverse training data |
| Model selection | Pick an architecture or an existing FM that fits the task |
| Pre-training | Train on broad unlabeled data (very expensive, done by model providers) |
| Fine-tuning | Adapt the model with smaller task or domain data |
| Evaluation | Test quality, safety and cost against benchmarks and your own data |
| Deployment | Make it available through an API or endpoint |
| Feedback | Collect user ratings and errors to improve prompts, data or the model |

### Token-based pricing

Most managed FMs, including on-demand models in Amazon Bedrock, are billed **per token**, with separate prices for input tokens and output tokens. Output tokens usually cost more per token than input tokens. That has direct effects:

- **Long prompts cost money on every call.** Pasting a 30,000-token manual into each question bills 30,000 input tokens per question.
- **Long answers cost more and take longer.** Output is generated token by token, so latency grows with answer length.
- **Bigger models usually cost more per token** and respond more slowly than smaller ones.

### Context engineering

**Context engineering** is deciding what goes into the model's context window for each request: the system instructions, the relevant retrieved chunks, conversation history, tool results and the user's question. Good context engineering gives the model exactly what it needs and nothing more. It improves accuracy (less noise, fewer contradictions), lowers cost (fewer input tokens) and lowers latency.

## How it works in practice

The architect pulls token counts from the pilot logs and compares two designs.

```text
Pilot design A: whole manual section pasted into every prompt
  System instructions          800 tokens
  Pasted manual sections    28,000 tokens
  Question                      60 tokens
  Answer                       400 tokens
  Per question: 28,860 input + 400 output
  Questions per day: 3,000
  Daily input tokens:  86,580,000
  Daily output tokens:  1,200,000

Design B: chunk + embed manuals, send only top 5 relevant chunks
  System instructions          800 tokens
  Retrieved chunks (5 x 300) 1,500 tokens
  Question                      60 tokens
  Answer (capped)              300 tokens
  Per question: 2,360 input + 300 output
  Daily input tokens:   7,080,000
  Daily output tokens:    900,000
  Plus: one-time embeddings for 4,000 pages, small daily cost for new pages
```

Design B cuts daily input tokens by more than 90 percent. Because only relevant chunks go in, the model also has less unrelated text to get confused by, so answers improve.

### Explaining it to finance

The architect sends the controller three points. The bill grew because each question carried a large slice of the manuals as input tokens. The fix is retrieval: store the manuals as embeddings, find the few chunks that match each question, and send only those. The team will also cap answer length and use a smaller model for simple questions, which cuts output cost and latency.

### Checking quality

Before switching, the team runs 200 real past questions through both designs and has two support engineers grade the answers. Design B scores the same or better on 93 percent of them, at a fraction of the cost.

:::predict The support team pasted 28,000 tokens of text from support manuals into each of 3,000 daily requests, while the pilot's relevant answers usually came from a few sections. Which design should the architect recommend, and why?
Use retrieval over chunked manuals and send only relevant chunks with the question. That keeps repeated input smaller, lowers token charges and latency, and gives the model context tied to the support request. The team should compare retrieval quality and token totals on the same questions before replacing the pilot.
:::

:::warning Common pitfalls
- **Treating tokens as words.** Token counts depend on the tokenizer; estimate with the model's own counts from logs.
- **Ignoring output tokens.** They are usually priced higher per token and drive latency.
- **Stuffing the context window.** More context is not always better. Irrelevant text raises cost and can lower accuracy.
- **Confusing embeddings with the generated answer.** Embeddings are vectors used for search and similarity; they are not text for users.
- **Mixing up diffusion and transformer models.** Diffusion models are the common choice for image generation by denoising; transformers dominate text.
:::

:::exam-lens Exam focus
- Define tokens, chunking, embeddings, vectors, transformers, LLMs, FMs, multi-modal and diffusion models.
- Recognize GenAI use cases such as summarization, assistants, translation, code generation and search.
- Put the FM lifecycle stages in order, from data selection to feedback.
- Explain how per-token pricing for input and output affects cost and latency.
- Describe context engineering and why it improves quality and cost.
:::

## Summary

- Tokens are the billing and processing unit; input and output are counted separately.
- Chunking and embeddings let you find and send only the relevant pieces of large documents.
- Transformers use attention and power LLMs; diffusion models generate images from noise.
- The FM lifecycle runs from data and model selection through pre-training, fine-tuning, evaluation and deployment to feedback.
- Context engineering puts the right information, and only that, in each request.
